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
	"strings"
	"testing"
	"time"

	"github.com/netascode/go-netconf"
)

const joinParent = "/Cisco-IOS-XE-native:native/ip/route"

func routeXPath(i int) string {
	return fmt.Sprintf("%s/ip-route-interface-forwarding-list[prefix=10.%d.0.0][mask=255.255.0.0]", joinParent, i)
}

// routeBody builds one route on its own, with a nested list and a namespaced container.
func routeBody(i int) netconf.Body {
	path := routeXPath(i)
	body := SetFromXPath(netconf.Body{}, path+"/prefix", fmt.Sprintf("10.%d.0.0", i))
	body = SetFromXPath(body, path+"/mask", "255.255.0.0")
	body = SetRawFromXPathMulti(body, path+"/fwd-list", []string{fmt.Sprintf("<fwd>192.0.2.%d</fwd>", i)})
	return SetFromXPath(body, path+"/Cisco-IOS-XE-test:extra/value", "x")
}

func TestJoinListItemBodies(t *testing.T) {
	const n = 3
	paths := make([]string, n)
	bodies := make([]netconf.Body, n)
	for i := range bodies {
		paths[i] = routeXPath(i + 1)
		bodies[i] = routeBody(i + 1)
	}
	got, ok := JoinListItemBodies(joinParent, paths, bodies)
	if !ok {
		t.Fatal("JoinListItemBodies returned false")
	}

	// The content around the routes once, as in the first body, and every route as built on its own.
	first := bodies[0].Res()
	start := strings.Index(first, "<ip-route-interface-forwarding-list>")
	end := strings.LastIndex(first, "</ip-route-interface-forwarding-list>") + len("</ip-route-interface-forwarding-list>")
	var want strings.Builder
	want.WriteString(first[:start])
	for _, b := range bodies {
		s := b.Res()
		want.WriteString(s[strings.Index(s, "<ip-route-interface-forwarding-list>") : strings.LastIndex(s, "</ip-route-interface-forwarding-list>")+len("</ip-route-interface-forwarding-list>")])
	}
	want.WriteString(first[end:])
	if got.Res() != want.String() {
		t.Errorf("joined body:\n got:  %s\n want: %s", got.Res(), want.String())
	}
	if c := strings.Count(got.Res(), `xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-test"`); c != n {
		t.Errorf("got %d namespaced containers with xmlns, want %d", c, n)
	}
}

func TestJoinListItemBodies_ZeroAndOne(t *testing.T) {
	if got, ok := JoinListItemBodies(joinParent, nil, nil); !ok || got.Res() != "" {
		t.Errorf("no items: got %q, %v", got.Res(), ok)
	}
	one := routeBody(1)
	if got, ok := JoinListItemBodies(joinParent, []string{routeXPath(1)}, []netconf.Body{one}); !ok || got.Res() != one.Res() {
		t.Errorf("one item: got %q, %v", got.Res(), ok)
	}
}

// Element names that differ between items, as in iosxe_interface_ethernets, keep their order.
func TestJoinListItemBodies_DifferentElementNames(t *testing.T) {
	paths := []string{
		"/Cisco-IOS-XE-native:native/interface/GigabitEthernet[name=1/0/1]",
		"/Cisco-IOS-XE-native:native/interface/TenGigabitEthernet[name=1/1/1]",
	}
	bodies := make([]netconf.Body, len(paths))
	for i, p := range paths {
		bodies[i] = SetFromXPath(netconf.Body{}, p+"/description", fmt.Sprintf("d%d", i))
	}
	got, ok := JoinListItemBodies("/Cisco-IOS-XE-native:native/interface", paths, bodies)
	want := `<native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><interface>` +
		`<GigabitEthernet><name>1/0/1</name><description>d0</description></GigabitEthernet>` +
		`<TenGigabitEthernet><name>1/1/1</name><description>d1</description></TenGigabitEthernet>` +
		`</interface></native>`
	if !ok || got.Res() != want {
		t.Errorf("got %q, %v\nwant %q", got.Res(), ok, want)
	}
}

// Bodies that cannot be joined safely make the caller fall back to a shared body.
func TestJoinListItemBodies_Fallback(t *testing.T) {
	outside := SetFromXPath(routeBody(2), "/Cisco-IOS-XE-native:native/hostname", "h")
	empty := SetFromXPath(netconf.Body{}, joinParent+"/static", "x")
	twice := SetFromXPath(routeBody(2), routeXPath(3)+"/prefix", "10.3.0.0")
	cases := []struct {
		name   string
		paths  []string
		bodies []netconf.Body
	}{
		{"entry also writes outside its element", []string{routeXPath(1), routeXPath(2)}, []netconf.Body{routeBody(1), outside}},
		{"entry missing", []string{routeXPath(1), routeXPath(2)}, []netconf.Body{routeBody(1), empty}},
		{"two entries in one body", []string{routeXPath(1), routeXPath(2)}, []netconf.Body{routeBody(1), twice}},
		{"parent missing", []string{routeXPath(1), routeXPath(2)}, []netconf.Body{routeBody(1), {}}},
		{"lengths differ", []string{routeXPath(1)}, []netconf.Body{routeBody(1), routeBody(2)}},
	}
	for _, c := range cases {
		if got, ok := JoinListItemBodies(joinParent, c.paths, c.bodies); ok {
			t.Errorf("%s: got %q, want a fallback", c.name, got.Res())
		}
	}
}

func TestJoinListItemBodies_ScalesLinearly(t *testing.T) {
	const n = 4094
	paths := make([]string, n)
	bodies := make([]netconf.Body, n)
	for i := range bodies {
		paths[i] = routeXPath(i + 1)
		bodies[i] = routeBody(i + 1)
	}
	start := time.Now()
	got, ok := JoinListItemBodies(joinParent, paths, bodies)
	elapsed := time.Since(start)
	if !ok || strings.Count(got.Res(), "<ip-route-interface-forwarding-list>") != n {
		t.Fatalf("joined %d routes: ok=%v", n, ok)
	}
	if elapsed > time.Second {
		t.Errorf("joining %d bodies took %v", n, elapsed)
	}
}
