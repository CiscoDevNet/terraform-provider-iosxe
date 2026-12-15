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

package helpers

import (
	"strings"
	"testing"
)

func TestLeafListNeedsMove(t *testing.T) {
	tests := []struct {
		name         string
		plan, state  []string
		expectedMove bool
	}{
		{"same order", []string{"a", "b", "c"}, []string{"a", "b", "c"}, false},
		{"new entry: no state", []string{"c", "b", "a"}, nil, false},
		{"reordered", []string{"c", "b", "a"}, []string{"a", "b", "c"}, true},
		{"append only", []string{"a", "b", "c"}, []string{"a", "b"}, false},
		{"new value first", []string{"c", "a", "b"}, []string{"a", "b"}, true},
		{"new value in the middle", []string{"a", "c", "b"}, []string{"a", "b"}, true},
		{"value removed, rest in order", []string{"a", "c"}, []string{"a", "b", "c"}, false},
		{"value removed, rest reordered", []string{"c", "a"}, []string{"a", "b", "c"}, true},
		{"several added, in order after kept ones", []string{"b", "d", "e"}, []string{"a", "b"}, false},
		{"all values replaced", []string{"x", "y"}, []string{"a", "b"}, false},
		{"emptied", nil, []string{"a", "b"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LeafListNeedsMove(tt.plan, tt.state); got != tt.expectedMove {
				t.Errorf("LeafListNeedsMove(%v, %v) = %v, want %v", tt.plan, tt.state, got, tt.expectedMove)
			}
		})
	}
}

func TestLeafListInsertXML(t *testing.T) {
	got := leafListInsertXML("address-ordered", []string{"192.0.2.3", "192.0.2.1", "a&b"})
	want := `<address-ordered xmlns:yang="urn:ietf:params:xml:ns:yang:1" yang:insert="first">192.0.2.3</address-ordered>` +
		`<address-ordered xmlns:yang="urn:ietf:params:xml:ns:yang:1" yang:insert="after" yang:value="192.0.2.3">192.0.2.1</address-ordered>` +
		`<address-ordered xmlns:yang="urn:ietf:params:xml:ns:yang:1" yang:insert="after" yang:value="192.0.2.1">a&amp;b</address-ordered>`
	if got != want {
		t.Errorf("leafListInsertXML:\n got %s\nwant %s", got, want)
	}

	got = leafListInsertXML("Cisco-IOS-XE-bgp:asn-nn", []string{"1:1"})
	if !strings.HasPrefix(got, `<asn-nn xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-bgp" xmlns:yang=`) {
		t.Errorf("leafListInsertXML with a namespace prefix: %s", got)
	}
}

func TestLeafListMoveXML(t *testing.T) {
	got := LeafListMoveXML("/native/route-map[name='RM1']/route-map-without-order-seq[seq_no='10']/set/ip/next-hop/address-ordered", []string{"192.0.2.2", "192.0.2.1"})
	for _, want := range []string{
		"<name>RM1</name>",
		"<seq_no>10</seq_no>",
		`yang:insert="first">192.0.2.2</address-ordered>`,
		`>192.0.2.1</address-ordered>`,
		`yang:value="192.0.2.2"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("edit is missing %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "<set><ip><next-hop><address-ordered") || strings.Count(got, "<address-ordered") != 2 {
		t.Errorf("values must be the only content of next-hop:\n%s", got)
	}
	if LeafListMoveXML("/native/x/y", nil) != "" {
		t.Errorf("no values must give no edit")
	}
}

func TestXPathPredicate(t *testing.T) {
	tests := []struct{ key, value, want string }{
		{"seq_no", "10", "[seq_no='10']"},
		{"name", "it's", `[name="it's"]`},
		{"name", `say "hi"`, `[name='say "hi"']`},
	}
	for _, tt := range tests {
		got, err := XPathPredicate(tt.key, tt.value)
		if err != nil || got != tt.want {
			t.Errorf("XPathPredicate(%q, %q) = %s, %v, want %s", tt.key, tt.value, got, err, tt.want)
		}
	}
	if got, err := XPathPredicate("name", `it's "x"`); err == nil {
		t.Errorf("a value with both quotes must be an error, got %s", got)
	}
	// A double-quoted predicate must address the same entry as SetFromXPath with a plain value
	got := LeafListMoveXML("/native/route-map[name=\"it's\"]/route-map-without-order-seq[seq_no='10']/set/ip/next-hop/address-ordered", []string{"192.0.2.1"})
	if !strings.Contains(got, "<name>it&apos;s</name>") {
		t.Errorf("double-quoted key value not written as the key:\n%s", got)
	}
}
