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

package helpers

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/netascode/xmldot"
)

func listItemsResponse(entries string) xmldot.Result {
	return xmldot.Get(`<rpc-reply><data><native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><interface>`+
		entries+`</interface></native></data></rpc-reply>`, "rpc-reply")
}

const listItemsParent = "data/Cisco-IOS-XE-native:native/interface"

func TestListItemResults(t *testing.T) {
	res := listItemsResponse(
		`<GigabitEthernet><name>1/0/1</name><description>a</description></GigabitEthernet>` +
			`<GigabitEthernet><name>1/0/2</name><description>b</description></GigabitEthernet>` +
			`<Loopback><name>1</name><description>c</description></Loopback>` +
			`<Tunnel><description>no key</description></Tunnel>`)
	items := ListItemResults(res, listItemsParent, []string{"name"})

	keys := make([]string, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if want := "GigabitEthernet;1/0/1 GigabitEthernet;1/0/2 Loopback;1"; strings.Join(keys, " ") != want {
		t.Fatalf("keys %v, want %s", keys, want)
	}

	// Each result holds only its entry, at the same path as in the response.
	for key, want := range map[string]string{"GigabitEthernet;1/0/1": "a", "GigabitEthernet;1/0/2": "b", "Loopback;1": "c"} {
		path := strings.SplitN(key, ";", 2)
		xPath := fmt.Sprintf("%s/%s[name=%s]", listItemsParent, path[0], path[1])
		if got := GetFromXPath(items[key], xPath+"/description").String(); got != want {
			t.Errorf("%s: description %q, want %q", key, got, want)
		}
		if n := GetFromXPath(items[key], listItemsParent+"/"+path[0]).Array(); len(n) != 1 {
			t.Errorf("%s: result holds %d %s entries, want 1", key, len(n), path[0])
		}
	}
}

func TestListItemResults_CompositeKey(t *testing.T) {
	res := xmldot.Get(`<rpc-reply><data><native><ip><route>`+
		`<ip-route-interface-forwarding-list><prefix>10.1.0.0</prefix><mask>255.255.0.0</mask><fwd-list><fwd>192.0.2.1</fwd></fwd-list></ip-route-interface-forwarding-list>`+
		`<ip-route-interface-forwarding-list><prefix>10.1.0.0</prefix><mask>255.255.255.0</mask><fwd-list><fwd>192.0.2.2</fwd></fwd-list></ip-route-interface-forwarding-list>`+
		`</route></ip></native></data></rpc-reply>`, "rpc-reply")
	items := ListItemResults(res, "data/Cisco-IOS-XE-native:native/ip/route", []string{"prefix", "mask"})
	key := ListItemKey("ip-route-interface-forwarding-list", "10.1.0.0", "255.255.255.0")
	path := "data/native/ip/route/ip-route-interface-forwarding-list[prefix=10.1.0.0][mask=255.255.255.0]/fwd-list/fwd"
	if got := GetFromXPath(items[key], path).String(); got != "192.0.2.2" {
		t.Errorf("next hop %q, want 192.0.2.2 (items: %d)", got, len(items))
	}
}

// Keys that more than one entry has are left out, so the caller looks them up as before.
func TestListItemResults_DuplicateKey(t *testing.T) {
	res := listItemsResponse(
		`<Loopback><name>1</name><description>a</description></Loopback>` +
			`<Loopback><name>1</name><description>b</description></Loopback>` +
			`<Loopback><name>2</name></Loopback>`)
	items := ListItemResults(res, listItemsParent, []string{"name"})
	if _, ok := items["Loopback;1"]; ok || len(items) != 1 {
		t.Errorf("got %d items, Loopback;1 present: %v; want only Loopback;2", len(items), ok)
	}
}

func TestListItemResults_Empty(t *testing.T) {
	if items := ListItemResults(listItemsResponse(""), listItemsParent, []string{"name"}); len(items) != 0 {
		t.Errorf("empty list: got %d items", len(items))
	}
	res := listItemsResponse(`<Loopback><name>1</name></Loopback>`)
	if items := ListItemResults(res, "data/Cisco-IOS-XE-native:native/vrf", []string{"name"}); len(items) != 0 {
		t.Errorf("missing parent: got %d items", len(items))
	}
	if items := ListItemResults(res, "data/Cisco-IOS-XE-native:native/interface[name=x]", []string{"name"}); len(items) != 0 {
		t.Errorf("parent with predicate: got %d items", len(items))
	}
}

func TestListItemKey(t *testing.T) {
	if got := ListItemKey("Cisco-IOS-XE-vlan:vlan-list", "10"); got != "vlan-list;10" {
		t.Errorf("got %q", got)
	}
	if got := ListItemKey("ip-route-interface-forwarding-list", "10.0.0.0", "255.0.0.0"); got != "ip-route-interface-forwarding-list;10.0.0.0;255.0.0.0" {
		t.Errorf("got %q", got)
	}
}

func TestListItemResults_ScalesLinearly(t *testing.T) {
	const n = 4094
	var entries strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&entries, `<Vlan><name>%d</name><description>d%d</description></Vlan>`, i, i)
	}
	res := listItemsResponse(entries.String())
	start := time.Now()
	items := ListItemResults(res, listItemsParent, []string{"name"})
	elapsed := time.Since(start)
	if len(items) != n {
		t.Fatalf("got %d items, want %d", len(items), n)
	}
	if elapsed > 2*time.Second {
		t.Errorf("ListItemResults took %v for %d entries", elapsed, n)
	}
}
