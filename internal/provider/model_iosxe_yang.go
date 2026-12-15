// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"sort"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-iosxe/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-netconf"
	"github.com/netascode/xmldot"
)

type Yang struct {
	Device     types.String `tfsdk:"device"`
	Id         types.String `tfsdk:"id"`
	Path       types.String `tfsdk:"path"`
	Delete     types.Bool   `tfsdk:"delete"`
	Attributes types.Map    `tfsdk:"attributes"`
	Lists      []YangList   `tfsdk:"lists"`
}

type YangList struct {
	Name   types.String `tfsdk:"name"`
	Key    types.String `tfsdk:"key"`
	Items  []types.Map  `tfsdk:"items"`
	Values types.List   `tfsdk:"values"`
}

type YangDataSourceModel struct {
	Device     types.String `tfsdk:"device"`
	Id         types.String `tfsdk:"id"`
	Path       types.String `tfsdk:"path"`
	Attributes types.Map    `tfsdk:"attributes"`
}

// yangDataXPath returns the XPath of a node below a user-supplied YANG path inside a
// get-config reply (<data>...</data>). The path may be given with or without a leading
// "/", and both forms must resolve to the same node.
func yangDataXPath(yangPath string, relPath ...string) string {
	xPath := "data/" + strings.TrimPrefix(yangPath, "/")
	for _, p := range relPath {
		xPath += "/" + p
	}
	return xPath
}

// missingYangListKeys returns the keys of a list that an item does not set. Multiple keys
// are separated by a comma, as in toBodyXML and fromBodyXML.
func missingYangListKeys(key string, item map[string]string) []string {
	var missing []string
	for _, k := range strings.Split(key, ",") {
		if _, ok := item[k]; !ok {
			missing = append(missing, k)
		}
	}
	return missing
}

func (data Yang) toBodyXML(ctx context.Context) string {
	body := netconf.Body{}

	var attributes map[string]string
	data.Attributes.ElementsAs(ctx, &attributes, false)

	for attr, value := range attributes {
		body = helpers.SetFromXPath(body, data.Path.ValueString()+"/"+attr, value)
	}
	for i := range data.Lists {
		if len(data.Lists[i].Items) > 0 {
			// The entries are appended in one batched call: one SetRawFromXPath call per entry
			// re-reads every entry added before it, which is O(n^2) in the number of entries.
			fragments := make([]string, 0, len(data.Lists[i].Items))
			for ii := range data.Lists[i].Items {
				var listAttributes map[string]string
				data.Lists[i].Items[ii].ElementsAs(ctx, &listAttributes, false)
				attrs := netconf.Body{}

				// Get key(s) for this list
				keys := strings.Split(data.Lists[i].Key.ValueString(), ",")

				// First, set all key attributes in order
				for _, key := range keys {
					if value, ok := listAttributes[key]; ok {
						attrs = helpers.SetFromXPath(attrs, key, value)
					}
				}

				// Then, set all non-key attributes
				for attr, value := range listAttributes {
					// Skip if this is a key attribute (already set above)
					isKey := false
					for _, key := range keys {
						if attr == key {
							isKey = true
							break
						}
					}
					if !isKey {
						attrs = helpers.SetFromXPath(attrs, attr, value)
					}
				}

				fragments = append(fragments, attrs.Res())
			}
			body = helpers.SetRawFromXPathMulti(body, data.Path.ValueString()+"/"+data.Lists[i].Name.ValueString(), fragments)
		} else if len(data.Lists[i].Values.Elements()) > 0 {
			var values []string
			data.Lists[i].Values.ElementsAs(ctx, &values, false)
			// All values in one batched call, as the generated resources write leaf-lists: one
			// AppendFromXPath call per value re-reads the body built so far, which is O(n^2)
			// in the number of values. The result is the same, and paths the batched call
			// cannot handle fall back to the per-value calls.
			body = helpers.AppendFromXPathMulti(body, data.Path.ValueString()+"/"+data.Lists[i].Name.ValueString(), values)
		}
	}

	return body.Res()
}

func (data *Yang) fromBodyXML(ctx context.Context, res xmldot.Result) {

	// Parse attributes
	attributes := data.Attributes.Elements()
	for attr := range attributes {
		value := helpers.GetFromXPath(res, yangDataXPath(data.Path.ValueString(), attr))
		if !value.Exists() || value.String() == "" {
			attributes[attr] = types.StringValue("")
		} else {
			attributes[attr] = types.StringValue(value.String())
		}
	}
	data.Attributes = types.MapValueMust(types.StringType, attributes)

	// Parse lists
	for i := range data.Lists {
		keys := strings.Split(data.Lists[i].Key.ValueString(), ",")
		listName := data.Lists[i].Name.ValueString()

		if len(data.Lists[i].Items) > 0 {
			// Complex list items with multiple attributes. Read the list once and look each
			// item up by its key(s). Looking items up with a key predicate on the list path
			// returned every sibling when the list had more than one entry, so every item
			// read back as the first one (#770), and cost a scan of the list per item.
			listItems := helpers.CollectListItemsXML(helpers.GetFromXPath(res, yangDataXPath(data.Path.ValueString(), listName)), keys)
			for ii := range data.Lists[i].Items {
				// Get key values from plan
				var keyValues []string
				for _, key := range keys {
					v, _ := data.Lists[i].Items[ii].Elements()[key].ToTerraformValue(ctx)
					var keyValue string
					v.As(&keyValue)
					keyValues = append(keyValues, keyValue)
				}

				// Find the matching list item in XML response; an item that is not on the
				// device reads back with empty attributes
				itemResult := listItems[helpers.CompositeKey(keyValues...)]

				// Parse attributes from the matched item
				itemAttributes := data.Lists[i].Items[ii].Elements()
				for attr := range itemAttributes {
					value := helpers.GetFromXPath(itemResult, attr)
					if !value.Exists() || value.String() == "" {
						itemAttributes[attr] = types.StringValue("")
					} else {
						itemAttributes[attr] = types.StringValue(value.String())
					}
				}
				data.Lists[i].Items[ii] = types.MapValueMust(types.StringType, itemAttributes)
			}
		} else if len(data.Lists[i].Values.Elements()) > 0 {
			// Simple leaf-list values
			// A single value comes back as one element, not an array. When the
			// device has none, read an empty list so the plan shows them missing.
			listResult := helpers.GetFromXPath(res, yangDataXPath(data.Path.ValueString(), listName))
			values := make([]attr.Value, 0)
			if listResult.Exists() {
				for _, v := range listResult.Array() {
					values = append(values, types.StringValue(v.String()))
				}
			}
			data.Lists[i].Values = types.ListValueMust(data.Lists[i].Values.ElementType(ctx), values)
		}
	}
}

// yangItemPredicates returns the key predicates of a list item, for example
// "[sequence='10']" or "[name='a'][value='b']". It returns false when the item
// does not set every key, or sets one to "".
func yangItemPredicates(keys []string, item map[string]string) (string, bool) {
	predicates := ""
	for _, key := range keys {
		value, ok := item[key]
		if !ok || value == "" {
			return "", false
		}
		predicates += "[" + key + "='" + value + "']"
	}
	return predicates, true
}

func sortedYangKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// yangStringMap converts a Terraform string map. A null or unknown map is empty.
// It returns false when an element can't be converted (for example a null
// element), so the caller can skip removals rather than remove what it can't see.
func yangStringMap(ctx context.Context, m types.Map) (map[string]string, bool) {
	values := map[string]string{}
	if m.IsNull() || m.IsUnknown() {
		return values, true
	}
	if diags := m.ElementsAs(ctx, &values, false); diags.HasError() {
		return nil, false
	}
	return values, true
}

// addDeletedItemsXML adds a remove operation to body for everything in state
// that the plan no longer has: top-level attributes, list items (matched by
// their key values), attributes of a kept list item, leaf-list values, and
// every item or value of a list that was removed from lists. Without it an
// update only merges the plan, and whatever was removed from the
// configuration stays on the device.
//
// It fails safe: when the plan or the state of a scope can't be read (for
// example a map with a null element), that scope removes nothing.
func (data *Yang) addDeletedItemsXML(ctx context.Context, state Yang, body string) string {
	b := netconf.NewBody(body)
	base := state.Path.ValueString()

	planAttributes, planOK := yangStringMap(ctx, data.Attributes)
	stateAttributes, stateOK := yangStringMap(ctx, state.Attributes)
	if planOK && stateOK {
		for _, attr := range sortedYangKeys(stateAttributes) {
			if _, ok := planAttributes[attr]; !ok {
				b = helpers.RemoveFromXPath(b, base+"/"+attr)
			}
		}
	}

	for i := range state.Lists {
		name := state.Lists[i].Name.ValueString()
		var planList *YangList
		for j := range data.Lists {
			if data.Lists[j].Name.ValueString() == name {
				planList = &data.Lists[j]
				break
			}
		}

		if len(state.Lists[i].Items) > 0 {
			// A changed key definition can't be matched item by item.
			if planList != nil && planList.Key.ValueString() != state.Lists[i].Key.ValueString() {
				continue
			}
			keys := strings.Split(state.Lists[i].Key.ValueString(), ",")
			planItems := map[string]map[string]string{}
			readable := true
			if planList != nil {
				for _, item := range planList.Items {
					values, ok := yangStringMap(ctx, item)
					if !ok {
						readable = false
						break
					}
					if predicates, ok := yangItemPredicates(keys, values); ok {
						planItems[predicates] = values
					}
				}
			}
			if !readable {
				continue
			}
			var removedItems []string
			for _, item := range state.Lists[i].Items {
				stateValues, ok := yangStringMap(ctx, item)
				if !ok {
					continue
				}
				predicates, ok := yangItemPredicates(keys, stateValues)
				if !ok {
					continue
				}
				itemPath := base + "/" + name + predicates
				planValues, found := planItems[predicates]
				if !found {
					removedItems = append(removedItems, itemPath)
					continue
				}
				for _, attr := range sortedYangKeys(stateValues) {
					isKey := false
					for _, key := range keys {
						if attr == key {
							isKey = true
							break
						}
					}
					if _, ok := planValues[attr]; !ok && !isKey {
						b = helpers.RemoveFromXPath(b, itemPath+"/"+attr)
					}
				}
			}
			b = helpers.RemoveFromXPathMulti(b, removedItems)
		} else if len(state.Lists[i].Values.Elements()) > 0 {
			var stateValues, planValues []string
			if diags := state.Lists[i].Values.ElementsAs(ctx, &stateValues, false); diags.HasError() {
				continue
			}
			if planList != nil && !planList.Values.IsNull() && !planList.Values.IsUnknown() {
				if diags := planList.Values.ElementsAs(ctx, &planValues, false); diags.HasError() {
					continue
				}
			}
			kept := make(map[string]bool, len(planValues))
			for _, v := range planValues {
				kept[v] = true
			}
			var removedValues []string
			for _, v := range stateValues {
				if !kept[v] {
					removedValues = append(removedValues, base+"/"+name+"[.="+v+"]")
				}
			}
			b = helpers.RemoveFromXPathMulti(b, removedValues)
		}
	}

	return b.Res()
}
