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
	"strings"
	"testing"
	"time"

	"github.com/netascode/go-netconf"
)

func sequentialAppend[T string | int](body netconf.Body, xPath string, values []T) netconf.Body {
	for _, v := range values {
		body = AppendFromXPath(body, xPath, v)
	}
	return body
}

func assertAppendMatches[T string | int](t *testing.T, label, start, xPath string, values []T) {
	t.Helper()
	want := sequentialAppend(netconf.NewBody(start), xPath, values).Res()
	got := AppendFromXPathMulti(netconf.NewBody(start), xPath, values).Res()
	if got != want {
		t.Errorf("%s: batched output differs from sequential\n sequential: %s\n batched:    %s", label, want, got)
	}
}

func intRange(n int) []int {
	values := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		values = append(values, i)
	}
	return values
}

// TestAppendFromXPathMulti_MatchesSequential pins byte-for-byte equivalence with calling
// AppendFromXPath once per value, which is what the generated code did before.
func TestAppendFromXPathMulti_MatchesSequential(t *testing.T) {
	const ospf = "/Cisco-IOS-XE-native:native/router/Cisco-IOS-XE-ospf:router-ospf/ospf/process-id[id='1']/passive-interface/interface"
	strs := []string{"Vlan10", "Vlan20", "GigabitEthernet1/0/1", "Loopback0"}

	cases := []struct {
		name   string
		start  string
		xPath  string
		values []string
	}{
		{"absolute path, empty body", "", ospf, strs},
		{"absolute path, other leaves in the parent", "<native xmlns=\"http://cisco.com/ns/yang/Cisco-IOS-XE-native\"><router><router-ospf xmlns=\"http://cisco.com/ns/yang/Cisco-IOS-XE-ospf\"><ospf><process-id><id>1</id><passive-interface><default/></passive-interface><router-id>1.1.1.1</router-id></process-id></ospf></router-ospf></router></native>", ospf, strs},
		{"keyed parent with siblings, target is the second", "<native xmlns=\"http://cisco.com/ns/yang/Cisco-IOS-XE-native\"><router><router-ospf xmlns=\"http://cisco.com/ns/yang/Cisco-IOS-XE-ospf\"><ospf><process-id><id>2</id></process-id><process-id><id>1</id><router-id>1.1.1.1</router-id></process-id><process-id><id>3</id></process-id></ospf></router-ospf></router></native>", ospf, strs},
		{"keyed parent that does not exist yet, siblings present", "<native xmlns=\"http://cisco.com/ns/yang/Cisco-IOS-XE-native\"><router><router-ospf xmlns=\"http://cisco.com/ns/yang/Cisco-IOS-XE-ospf\"><ospf><process-id><id>2</id></process-id></ospf></router-ospf></router></native>", ospf, strs},
		{"same-named elements already present, other leaf after them", "<a><b><c>x</c><c>y</c><d>z</d></b></a>", "/a/b/c", strs},
		{"special characters are escaped", "", "/a/b/c", []string{`a&b`, `<x>`, `"q"`, `it's`}},
		{"single-segment path, empty body", "", "interface-list", strs},
		{"single-segment path, other root elements", "<name>X</name><mode>m</mode>", "interface-list", strs},
		{"single-segment path, same-named elements between other roots", "<name>X</name><interface-list>a</interface-list><mode>m</mode>", "interface-list", strs},
		{"multi-segment relative path in a nested body", "<seq>10</seq>", "transport/input/input", []string{"ssh", "telnet"}},
		{"empty string falls back", "", "/a/b/c", []string{"x", "", "y"}},
		{"duplicate values", "", "/a/b/c", []string{"x", "x", "y"}},
		{"one value", "", "/a/b/c", []string{"x"}},
		{"no values", "<a/>", "/a/b/c", nil},
	}
	for _, c := range cases {
		assertAppendMatches(t, c.name, c.start, c.xPath, c.values)
	}

	intCases := []struct {
		name   string
		start  string
		xPath  string
		values []int
	}{
		{"int values, single-segment", "<id>1</id>", "vlan-ids", intRange(50)},
		{"int values, absolute path", "", "/native/vlan/filter[word='F']/vlan-lists", intRange(50)},
		{"int value 0", "", "/a/b/c", []int{0, 1, 0}},
	}
	for _, c := range intCases {
		assertAppendMatches(t, c.name, c.start, c.xPath, c.values)
	}
}

// TestAppendFromXPathMulti_MatchesSequentialLarge checks a list past xmldot's 1000-result cap.
// Kept at 1500 because the sequential reference is quadratic.
func TestAppendFromXPathMulti_MatchesSequentialLarge(t *testing.T) {
	assertAppendMatches(t, "1500 values, single-segment", "<id>1</id>", "vlan-ids", intRange(1500))
	assertAppendMatches(t, "1500 values, absolute path", "", "/native/vlan/filter[word='F']/vlan-lists", intRange(1500))
}

// TestAppendFromXPathMulti_ScalesLinearly guards against the per-value write coming back on
// the paths generated code uses: 4094 values took about 27 s (absolute path) and 1.7 s
// (single-segment path) with one AppendFromXPath call per value.
func TestAppendFromXPathMulti_ScalesLinearly(t *testing.T) {
	const ospf = "/native/router/router-ospf/ospf/process-id[id='1']/passive-interface/interface"
	cases := []struct {
		name, start, xPath, element string
	}{
		{"absolute path", "", "/native/vlan/filter[word='F']/vlan-lists", "<vlan-lists>"},
		{"single-segment path", "<id>1</id>", "vlan-ids", "<vlan-ids>"},
		{"keyed parent with siblings", "<native><router><router-ospf><ospf><process-id><id>2</id></process-id><process-id><id>1</id></process-id></ospf></router-ospf></router></native>", ospf, "<interface>"},
	}
	values := intRange(4094)
	for _, c := range cases {
		start := time.Now()
		body := AppendFromXPathMulti(netconf.NewBody(c.start), c.xPath, values)
		elapsed := time.Since(start)
		if got := strings.Count(body.Res(), c.element); got != len(values) {
			t.Errorf("%s: got %d %s elements, want %d", c.name, got, c.element, len(values))
		}
		if elapsed > 2*time.Second {
			t.Errorf("%s: 4094 values took %s, want well under 2s", c.name, elapsed)
		}
	}
}

func TestLastRootElementEnd(t *testing.T) {
	cases := []struct {
		xml  string
		name string
		want int
	}{
		{"", "c", -1},
		{"<a>1</a>", "c", -1},
		{"<c>1</c>", "c", 8},
		{"<c>1</c><d>2</d><c>3</c><d/>", "c", 24},
		{"<c><c>nested</c></c><d/>", "c", 20},
		{"<x:c xmlns:x=\"u\">1</x:c>", "c", 24},
		{"<!-- <c>no</c> --><c/>", "c", 22},
		{"<c>1</c><d>", "c", -1},
	}
	for _, c := range cases {
		if got := lastRootElementEnd(c.xml, c.name); got != c.want {
			t.Errorf("lastRootElementEnd(%q, %q) = %d, want %d", c.xml, c.name, got, c.want)
		}
	}
}
