// Copyright © 2025 Cisco Systems, Inc. and its affiliates.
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
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/xmldot"
)

const yangTestACLPath = "/Cisco-IOS-XE-native:native/ip/access-list/Cisco-IOS-XE-acl:standard[name=TFY-ACL]"

func yangItem(values map[string]string) types.Map {
	elements := make(map[string]attr.Value, len(values))
	for k, v := range values {
		elements[k] = types.StringValue(v)
	}
	return types.MapValueMust(types.StringType, elements)
}

func yangItemValues(t *testing.T, item types.Map) map[string]string {
	t.Helper()
	var values map[string]string
	if diags := item.ElementsAs(context.Background(), &values, false); diags.HasError() {
		t.Fatalf("reading item: %v", diags)
	}
	return values
}

// yangReply wraps the content of <data> the way a get-config reply arrives.
func yangReply(data string) xmldot.Result {
	return xmldot.Get("<rpc-reply><data>"+data+"</data></rpc-reply>", "rpc-reply")
}

func yangACLReply(entries string) xmldot.Result {
	return yangReply(`<native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><ip><access-list>` +
		`<standard xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-acl"><name>TFY-ACL</name>` + entries +
		`</standard></access-list></ip></native>`)
}

func readYangList(t *testing.T, path, listName, key string, items []map[string]string, res xmldot.Result) []map[string]string {
	t.Helper()
	data := Yang{
		Path:       types.StringValue(path),
		Attributes: types.MapValueMust(types.StringType, map[string]attr.Value{}),
		Lists:      []YangList{{Name: types.StringValue(listName), Key: types.StringValue(key), Values: types.ListNull(types.StringType)}},
	}
	for _, item := range items {
		data.Lists[0].Items = append(data.Lists[0].Items, yangItem(item))
	}
	data.fromBodyXML(context.Background(), res)
	got := make([]map[string]string, 0, len(data.Lists[0].Items))
	for _, item := range data.Lists[0].Items {
		got = append(got, yangItemValues(t, item))
	}
	return got
}

func assertYangItems(t *testing.T, label string, got, want []map[string]string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s:\n got:  %v\n want: %v", label, got, want)
	}
}

// TestYangFromBodyXML_ListItemsReadTheirOwnEntry is the #770 reproduction: with more than
// one entry in the list, every item used to read back as the first entry, key included.
func TestYangFromBodyXML_ListItemsReadTheirOwnEntry(t *testing.T) {
	items := []map[string]string{
		{"sequence": "10", "remark": "first-entry"},
		{"sequence": "20", "remark": "second-entry"},
		{"sequence": "30", "remark": "third-entry"},
	}
	res := yangACLReply(`<access-list-seq-rule><sequence>10</sequence><remark>first-entry</remark></access-list-seq-rule>` +
		`<access-list-seq-rule><sequence>20</sequence><remark>second-entry</remark></access-list-seq-rule>` +
		`<access-list-seq-rule><sequence>30</sequence><remark>third-entry</remark></access-list-seq-rule>`)
	got := readYangList(t, yangTestACLPath, "access-list-seq-rule", "sequence", items, res)
	assertYangItems(t, "three entries", got, items)
}

func TestYangFromBodyXML_ListItems(t *testing.T) {
	entry := func(seq, inner string) string {
		return "<access-list-seq-rule><sequence>" + seq + "</sequence>" + inner + "</access-list-seq-rule>"
	}

	t.Run("device order differs from config order", func(t *testing.T) {
		items := []map[string]string{{"sequence": "30", "remark": "c"}, {"sequence": "10", "remark": "a"}}
		res := yangACLReply(entry("10", "<remark>a</remark>") + entry("20", "<remark>b</remark>") + entry("30", "<remark>c</remark>"))
		assertYangItems(t, "reordered", readYangList(t, yangTestACLPath, "access-list-seq-rule", "sequence", items, res), items)
	})

	t.Run("nested attribute paths", func(t *testing.T) {
		items := []map[string]string{
			{"sequence": "10", "permit/std-ace/host-address": "10.0.0.1"},
			{"sequence": "20", "permit/std-ace/host-address": "10.0.0.2"},
		}
		res := yangACLReply(entry("10", "<permit><std-ace><host-address>10.0.0.1</host-address></std-ace></permit>") +
			entry("20", "<permit><std-ace><host-address>10.0.0.2</host-address></std-ace></permit>"))
		assertYangItems(t, "nested", readYangList(t, yangTestACLPath, "access-list-seq-rule", "sequence", items, res), items)
	})

	t.Run("item missing on the device reads back empty", func(t *testing.T) {
		items := []map[string]string{{"sequence": "10", "remark": "a"}, {"sequence": "40", "remark": "gone"}}
		res := yangACLReply(entry("10", "<remark>a</remark>") + entry("20", "<remark>b</remark>"))
		want := []map[string]string{{"sequence": "10", "remark": "a"}, {"sequence": "", "remark": ""}}
		assertYangItems(t, "missing", readYangList(t, yangTestACLPath, "access-list-seq-rule", "sequence", items, res), want)
	})

	t.Run("one entry", func(t *testing.T) {
		items := []map[string]string{{"sequence": "10", "remark": "a"}}
		res := yangACLReply(entry("10", "<remark>a</remark>"))
		assertYangItems(t, "single", readYangList(t, yangTestACLPath, "access-list-seq-rule", "sequence", items, res), items)
	})

	t.Run("composite key", func(t *testing.T) {
		items := []map[string]string{
			{"name": "VAM1", "value": "20", "action": "drop"},
			{"name": "VAM2", "value": "10", "action": "forward"},
			{"name": "VAM1", "value": "10", "action": "forward"},
		}
		res := yangReply(`<native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><vlan>` +
			`<access-map xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-vlan"><name>VAM1</name><value>10</value><action>forward</action></access-map>` +
			`<access-map xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-vlan"><name>VAM1</name><value>20</value><action>drop</action></access-map>` +
			`<access-map xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-vlan"><name>VAM2</name><value>10</value><action>forward</action></access-map>` +
			`</vlan></native>`)
		got := readYangList(t, "/Cisco-IOS-XE-native:native/vlan", "Cisco-IOS-XE-vlan:access-map", "name,value", items, res)
		assertYangItems(t, "composite", got, items)
	})
}

// TestYangFromBodyXML_ListScalesLinearly guards against the per-item lookup coming back: it
// scanned the list once per item, which took 18 s for 250 items and over 2 min for 500.
func TestYangFromBodyXML_ListScalesLinearly(t *testing.T) {
	const n = 1000
	var entries strings.Builder
	items := make([]map[string]string, 0, n)
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&entries, "<access-list-seq-rule><sequence>%d</sequence><remark>r%d</remark></access-list-seq-rule>", i*10, i)
		items = append(items, map[string]string{"sequence": fmt.Sprint(i * 10), "remark": fmt.Sprintf("r%d", i)})
	}
	res := yangACLReply(entries.String())
	start := time.Now()
	got := readYangList(t, yangTestACLPath, "access-list-seq-rule", "sequence", items, res)
	elapsed := time.Since(start)
	assertYangItems(t, "1000 entries", got, items)
	if elapsed > 2*time.Second {
		t.Errorf("reading %d items took %s, want well under 2s", n, elapsed)
	}
}
