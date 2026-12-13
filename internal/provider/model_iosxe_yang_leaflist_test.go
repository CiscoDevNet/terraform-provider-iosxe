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
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const yangTestRouteMapPath = "/Cisco-IOS-XE-native:native/route-map[name=TFY-RM]/Cisco-IOS-XE-route-map:route-map-without-order-seq[seq_no=10]"

const yangTestLeafListName = "match/ip/address/access-list-ordered"

func yangLeafListModel(values ...string) Yang {
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	return Yang{
		Path: types.StringValue(yangTestRouteMapPath),
		Attributes: types.MapValueMust(types.StringType, map[string]attr.Value{
			"seq_no": types.StringValue("10"), "operation": types.StringValue("permit"),
		}),
		Lists: []YangList{{Name: types.StringValue(yangTestLeafListName), Key: types.StringValue(""), Values: types.ListValueMust(types.StringType, elements)}},
	}
}

func yangLeafListValues(t *testing.T, data Yang) []string {
	t.Helper()
	var values []string
	if diags := data.Lists[0].Values.ElementsAs(context.Background(), &values, false); diags.HasError() {
		t.Fatalf("reading values: %v", diags)
	}
	return values
}

func TestYangToBodyXMLLeafList(t *testing.T) {
	body := yangLeafListModel("TFY-A", "TFY-B").toBodyXML(context.Background())
	for _, want := range []string{"<seq_no>10</seq_no>", "<operation>permit</operation>",
		"<access-list-ordered>TFY-A</access-list-ordered>", "<access-list-ordered>TFY-B</access-list-ordered>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body is missing %s: %q", want, body)
		}
	}
	if strings.Index(body, ">TFY-A<") > strings.Index(body, ">TFY-B<") {
		t.Fatalf("values must keep their order: %s", body)
	}
}

func TestYangToBodyXMLSingleLeafListValue(t *testing.T) {
	body := yangLeafListModel("TFY-A").toBodyXML(context.Background())
	if !strings.Contains(body, "<access-list-ordered>TFY-A</access-list-ordered>") || !strings.Contains(body, "<operation>permit</operation>") {
		t.Fatalf("body is missing the value or the attributes: %q", body)
	}
}

func yangRouteMapReply(values ...string) string {
	acls := ""
	for _, v := range values {
		acls += "<access-list-ordered>" + v + "</access-list-ordered>"
	}
	return `<native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><route-map><name>TFY-RM</name>` +
		`<route-map-without-order-seq xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-route-map"><seq_no>10</seq_no><operation>permit</operation>` +
		`<match><ip><address>` + acls + `</address></ip></match></route-map-without-order-seq></route-map></native>`
}

func TestYangFromBodyXMLLeafList(t *testing.T) {
	for _, tc := range []struct {
		name   string
		device []string
		want   []string
	}{
		{"two values", []string{"TFY-A", "TFY-B"}, []string{"TFY-A", "TFY-B"}},
		{"single value", []string{"TFY-A"}, []string{"TFY-A"}},
		{"device order", []string{"TFY-B", "TFY-A"}, []string{"TFY-B", "TFY-A"}},
		{"none on the device", nil, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := yangLeafListModel("TFY-A", "TFY-B")
			data.fromBodyXML(context.Background(), yangReply(yangRouteMapReply(tc.device...)))
			got := yangLeafListValues(t, data)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") || len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
