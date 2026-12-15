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
	"fmt"
	"testing"

	"github.com/CiscoDevNet/terraform-provider-iosxe/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-netconf"
)

// toBodyXML writes the values of a leaf-list in one batched call. The paths of iosxe_yang come
// from the user, so these cases check that the body is the same as one AppendFromXPath call per
// value for path shapes the generated resources do not use as well: a namespace prefix on the
// final segment, a final segment under a keyed list, no leading "/", and empty values.
func TestYangToBodyXMLLeafListBatchedMatchesPerValue(t *testing.T) {
	many := make([]string, 0, 400)
	for i := 0; i < 400; i++ {
		many = append(many, fmt.Sprintf("TFY-%d", i))
	}
	for _, tc := range []struct {
		name, path, leafList string
		values               []string
	}{
		{"keyed path", yangTestRouteMapPath, yangTestLeafListName, []string{"TFY-A", "TFY-B", "TFY-C"}},
		{"prefixed final segment", yangTestRouteMapPath, "match/ip/address/Cisco-IOS-XE-route-map:access-list-ordered", []string{"TFY-A", "TFY-B"}},
		{"final segment under a keyed list", "/Cisco-IOS-XE-native:native/vlan", "Cisco-IOS-XE-vlan:group[name=TFY-VG]/vlan-list", []string{"10", "20", "30"}},
		{"no leading slash", "Cisco-IOS-XE-native:native/ip/dhcp", "excluded-address/low-address-list", []string{"192.0.2.1", "192.0.2.2"}},
		{"empty value first", yangTestRouteMapPath, yangTestLeafListName, []string{"", "TFY-A", "TFY-B"}},
		{"empty value later", yangTestRouteMapPath, yangTestLeafListName, []string{"TFY-A", "", "TFY-B"}},
		{"special characters and duplicates", yangTestRouteMapPath, yangTestLeafListName, []string{"a&b", "<x>", `q"uote`, "it's", "a&b"}},
		{"single value", yangTestRouteMapPath, yangTestLeafListName, []string{"TFY-A"}},
		{"many values", yangTestRouteMapPath, yangTestLeafListName, many},
	} {
		t.Run(tc.name, func(t *testing.T) {
			elements := make([]attr.Value, 0, len(tc.values))
			for _, v := range tc.values {
				elements = append(elements, types.StringValue(v))
			}
			data := Yang{
				Path:       types.StringValue(tc.path),
				Attributes: types.MapValueMust(types.StringType, map[string]attr.Value{}),
				Lists:      []YangList{{Name: types.StringValue(tc.leafList), Key: types.StringValue(""), Values: types.ListValueMust(types.StringType, elements)}},
			}
			got := data.toBodyXML(context.Background())

			want := netconf.Body{}
			for _, v := range tc.values {
				want = helpers.AppendFromXPath(want, tc.path+"/"+tc.leafList, v)
			}
			if got != want.Res() {
				t.Fatalf("body differs from one AppendFromXPath call per value:\n got: %s\nwant: %s", got, want.Res())
			}
		})
	}
}

// In real use the leaf-list goes into a body that already holds the attributes and the lists
// written before it, so check that too: one attribute under the same path, then two leaf-lists.
func TestYangToBodyXMLLeafListBatchedIntoExistingBody(t *testing.T) {
	strs := func(values ...string) types.List {
		elements := make([]attr.Value, 0, len(values))
		for _, v := range values {
			elements = append(elements, types.StringValue(v))
		}
		return types.ListValueMust(types.StringType, elements)
	}
	first := []string{"TFY-P1", "TFY-P2", "TFY-P3"}
	second := []string{"TFY-A", "TFY-B", "TFY-C", "TFY-D"}
	data := Yang{
		Path:       types.StringValue(yangTestRouteMapPath),
		Attributes: types.MapValueMust(types.StringType, map[string]attr.Value{"operation": types.StringValue("permit")}),
		Lists: []YangList{
			{Name: types.StringValue("match/ip/address/prefix-list"), Key: types.StringValue(""), Values: strs(first...)},
			{Name: types.StringValue(yangTestLeafListName), Key: types.StringValue(""), Values: strs(second...)},
		},
	}
	got := data.toBodyXML(context.Background())

	want := helpers.SetFromXPath(netconf.Body{}, yangTestRouteMapPath+"/operation", "permit")
	for _, v := range first {
		want = helpers.AppendFromXPath(want, yangTestRouteMapPath+"/match/ip/address/prefix-list", v)
	}
	for _, v := range second {
		want = helpers.AppendFromXPath(want, yangTestRouteMapPath+"/"+yangTestLeafListName, v)
	}
	if got != want.Res() {
		t.Fatalf("body differs from one AppendFromXPath call per value:\n got: %s\nwant: %s", got, want.Res())
	}
}
