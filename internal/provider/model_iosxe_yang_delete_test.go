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
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/xmldot"
)

func yangItems(items ...map[string]string) []types.Map {
	out := make([]types.Map, 0, len(items))
	for _, item := range items {
		out = append(out, yangItem(item))
	}
	return out
}

func yangAttributes(values map[string]string) types.Map {
	elements := make(map[string]attr.Value, len(values))
	for k, v := range values {
		elements[k] = types.StringValue(v)
	}
	return types.MapValueMust(types.StringType, elements)
}

func yangValues(values ...string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	return types.ListValueMust(types.StringType, elements)
}

func yangItemList(name, key string, items ...map[string]string) YangList {
	return YangList{Name: types.StringValue(name), Key: types.StringValue(key), Items: yangItems(items...), Values: types.ListNull(types.StringType)}
}

func yangValueList(name string, values ...string) YangList {
	return YangList{Name: types.StringValue(name), Key: types.StringNull(), Values: yangValues(values...)}
}

// yangUpdateBody returns the edit-config body an update from state to plan sends.
func yangUpdateBody(plan, state Yang) string {
	ctx := context.Background()
	return plan.addDeletedItemsXML(ctx, state, plan.toBodyXML(ctx))
}

// yangRemoved returns the elements of body marked operation="remove" that have the given name.
func yangRemoved(t *testing.T, body, element string) []string {
	t.Helper()
	var removed []string
	for _, part := range strings.Split(body, "<"+element+" ")[1:] {
		if strings.HasPrefix(part, `operation="remove"`) || strings.Contains(strings.SplitN(part, ">", 2)[0], `operation="remove"`) {
			removed = append(removed, strings.SplitN(part, "</"+element+">", 2)[0])
		}
	}
	return removed
}

func TestYangUpdateRemovesDroppedListItem(t *testing.T) {
	state := Yang{Path: types.StringValue(yangTestACLPath), Attributes: yangAttributes(map[string]string{"name": "TFY-ACL"}),
		Lists: []YangList{yangItemList("access-list-seq-rule", "sequence",
			map[string]string{"sequence": "10", "remark": "first-entry"},
			map[string]string{"sequence": "20", "remark": "second-entry"},
			map[string]string{"sequence": "30", "remark": "third-entry"})}}
	plan := state
	plan.Lists = []YangList{yangItemList("access-list-seq-rule", "sequence",
		map[string]string{"sequence": "10", "remark": "first-entry"},
		map[string]string{"sequence": "20", "remark": "second-changed"})}

	body := yangUpdateBody(plan, state)
	removed := yangRemoved(t, body, "access-list-seq-rule")
	if len(removed) != 1 || !strings.Contains(removed[0], "<sequence>30</sequence>") {
		t.Fatalf("want only entry 30 removed, got %v in %s", removed, body)
	}
	if !strings.Contains(body, "<remark>second-changed</remark>") {
		t.Fatalf("the kept entry must still be merged: %s", body)
	}
}

func TestYangUpdateRemovesDroppedItemAttribute(t *testing.T) {
	state := Yang{Path: types.StringValue(yangTestACLPath), Attributes: yangAttributes(map[string]string{"name": "TFY-ACL"}),
		Lists: []YangList{yangItemList("access-list-seq-rule", "sequence", map[string]string{"sequence": "10", "remark": "first-entry"})}}
	plan := state
	plan.Lists = []YangList{yangItemList("access-list-seq-rule", "sequence", map[string]string{"sequence": "10"})}

	body := yangUpdateBody(plan, state)
	if len(yangRemoved(t, body, "access-list-seq-rule")) != 0 {
		t.Fatalf("a kept item must not be removed: %s", body)
	}
	if len(yangRemoved(t, body, "remark")) != 1 {
		t.Fatalf("want the dropped remark removed: %s", body)
	}
}

func TestYangUpdateRemovesDroppedAttribute(t *testing.T) {
	path := "/Cisco-IOS-XE-native:native/banner/login"
	state := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{"banner": "hello"})}
	plan := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{})}

	if got := yangRemoved(t, yangUpdateBody(plan, state), "banner"); len(got) != 1 {
		t.Fatalf("want banner removed, got %v", got)
	}
}

func TestYangUpdateRemovesDroppedLeafListValue(t *testing.T) {
	path := "/Cisco-IOS-XE-native:native/vlan/Cisco-IOS-XE-vlan:filter[word=TFY]"
	state := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{"word": "TFY"}),
		Lists: []YangList{yangValueList("vlan-lists", "10", "20", "30")}}
	plan := state
	plan.Lists = []YangList{yangValueList("vlan-lists", "10", "30")}

	body := yangUpdateBody(plan, state)
	removed := yangRemoved(t, body, "vlan-lists")
	if len(removed) != 1 || !strings.Contains(removed[0], ">20") {
		t.Fatalf("want only value 20 removed, got %v in %s", removed, body)
	}
}

func TestYangUpdateRemovesWholeList(t *testing.T) {
	state := Yang{Path: types.StringValue(yangTestACLPath), Attributes: yangAttributes(map[string]string{"name": "TFY-ACL"}),
		Lists: []YangList{yangItemList("access-list-seq-rule", "sequence",
			map[string]string{"sequence": "10", "remark": "a"},
			map[string]string{"sequence": "20", "remark": "b"})}}
	plan := state
	plan.Lists = nil

	if got := yangRemoved(t, yangUpdateBody(plan, state), "access-list-seq-rule"); len(got) != 2 {
		t.Fatalf("want both entries removed, got %v", got)
	}
}

func TestYangUpdateCompositeKey(t *testing.T) {
	path := "/Cisco-IOS-XE-native:native/TFY"
	state := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{}),
		Lists: []YangList{yangItemList("entry", "name,value",
			map[string]string{"name": "a", "value": "1", "note": "x"},
			map[string]string{"name": "a", "value": "2", "note": "y"})}}
	plan := state
	plan.Lists = []YangList{yangItemList("entry", "name,value", map[string]string{"name": "a", "value": "1", "note": "x"})}

	removed := yangRemoved(t, yangUpdateBody(plan, state), "entry")
	if len(removed) != 1 || !strings.Contains(removed[0], "<value>2</value>") {
		t.Fatalf("want only (a, 2) removed, got %v", removed)
	}
}

func TestYangUpdateNoChangeRemovesNothing(t *testing.T) {
	state := Yang{Path: types.StringValue(yangTestACLPath), Attributes: yangAttributes(map[string]string{"name": "TFY-ACL"}),
		Lists: []YangList{yangItemList("access-list-seq-rule", "sequence",
			map[string]string{"sequence": "10", "remark": "a"},
			map[string]string{"sequence": "20", "remark": "b"})}}

	body := yangUpdateBody(state, state)
	if strings.Contains(body, `operation="remove"`) {
		t.Fatalf("an unchanged update must not remove anything: %s", body)
	}
	// The body still parses as XML with both entries.
	if n := xmldot.Get(body, "native.ip.access-list.standard.access-list-seq-rule.#").Int(); n != 2 {
		t.Fatalf("want 2 entries in the body, got %d: %s", n, body)
	}
}

func TestYangUpdateNullAttributeRemovesNothing(t *testing.T) {
	path := "/Cisco-IOS-XE-native:native"
	state := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{"hostname": "R1", "ip/domain/name": "example.com"})}
	plan := Yang{Path: types.StringValue(path), Attributes: types.MapValueMust(types.StringType, map[string]attr.Value{
		"hostname":       types.StringValue("R1"),
		"ip/domain/name": types.StringNull(),
	})}

	if body := yangUpdateBody(plan, state); strings.Contains(body, `operation="remove"`) {
		t.Fatalf("a plan map that can't be read must not remove anything: %s", body)
	}
}

func TestYangUpdateUnknownAttributesRemovesAll(t *testing.T) {
	path := "/Cisco-IOS-XE-native:native/banner/login"
	state := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{"banner": "hello"})}
	plan := Yang{Path: types.StringValue(path), Attributes: types.MapUnknown(types.StringType)}

	if got := yangRemoved(t, yangUpdateBody(plan, state), "banner"); len(got) != 1 {
		t.Fatalf("attributes removed from config must be removed, got %v", got)
	}
}

func TestYangUpdateKeyValueChange(t *testing.T) {
	state := Yang{Path: types.StringValue(yangTestACLPath), Attributes: yangAttributes(map[string]string{"name": "TFY-ACL"}),
		Lists: []YangList{yangItemList("access-list-seq-rule", "sequence", map[string]string{"sequence": "10", "remark": "a"})}}
	plan := state
	plan.Lists = []YangList{yangItemList("access-list-seq-rule", "sequence", map[string]string{"sequence": "15", "remark": "a"})}

	body := yangUpdateBody(plan, state)
	removed := yangRemoved(t, body, "access-list-seq-rule")
	if len(removed) != 1 || !strings.Contains(removed[0], "<sequence>10</sequence>") {
		t.Fatalf("want entry 10 removed, got %v in %s", removed, body)
	}
	if !strings.Contains(body, "<sequence>15</sequence>") {
		t.Fatalf("want entry 15 merged: %s", body)
	}
}

func TestYangUpdateKeyDefinitionChangeRemovesNoItems(t *testing.T) {
	path := "/Cisco-IOS-XE-native:native/TFY"
	state := Yang{Path: types.StringValue(path), Attributes: yangAttributes(map[string]string{}),
		Lists: []YangList{yangItemList("entry", "name", map[string]string{"name": "a", "value": "1"})}}
	plan := state
	plan.Lists = []YangList{yangItemList("entry", "name,value", map[string]string{"name": "a", "value": "1"})}

	if body := yangUpdateBody(plan, state); strings.Contains(body, `operation="remove"`) {
		t.Fatalf("a changed key definition must not remove items: %s", body)
	}
}

func TestYangUpdateRemovesManyItems(t *testing.T) {
	var items []map[string]string
	for i := 1; i <= 500; i++ {
		items = append(items, map[string]string{"sequence": strconv.Itoa(i * 10), "remark": "r"})
	}
	state := Yang{Path: types.StringValue(yangTestACLPath), Attributes: yangAttributes(map[string]string{"name": "TFY-ACL"}),
		Lists: []YangList{yangItemList("access-list-seq-rule", "sequence", items...)}}
	plan := state
	plan.Lists = nil

	start := time.Now()
	body := yangUpdateBody(plan, state)
	if got := len(yangRemoved(t, body, "access-list-seq-rule")); got != 500 {
		t.Fatalf("want 500 entries removed, got %d", got)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("removing 500 entries took %s", d)
	}
}
