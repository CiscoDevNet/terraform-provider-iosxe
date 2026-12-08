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

	"github.com/netascode/go-netconf"
	"github.com/netascode/xmldot"
)

// --- SetRawFromXPathMulti (write path) ------------------------------------

// TestSetRawFromXPathMulti_MatchesSequential pins byte-for-byte equivalence
// with the pre-fix behaviour of calling SetRawFromXPath once per list item.
// Kept small because the sequential path is quadratic.
func TestSetRawFromXPathMulti_MatchesSequential(t *testing.T) {
	const xPath = "/native/spanning-tree/vlan"

	for _, n := range []int{1, 2, 50} {
		values := make([]string, 0, n)
		for i := 0; i < n; i++ {
			values = append(values, fmt.Sprintf("<id>%d</id><priority>32768</priority>", i))
		}

		var sequential netconf.Body
		for _, v := range values {
			sequential = SetRawFromXPath(sequential, xPath, v)
		}

		var batched netconf.Body
		batched = SetRawFromXPathMulti(batched, xPath, values)

		if sequential.Res() != batched.Res() {
			t.Errorf("n=%d: batched output differs from sequential\n sequential: %s\n batched:    %s",
				n, sequential.Res(), batched.Res())
		}
	}
}

// TestSetRawFromXPathMulti_MatchesSequentialWithNamespaces does the same on
// namespace-prefixed paths, at sizes below 1000 where the sequential path
// produces correct output on every xmldot version.
func TestSetRawFromXPathMulti_MatchesSequentialWithNamespaces(t *testing.T) {
	const xPath = "/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan"

	for _, n := range []int{1, 2, 50} {
		values := make([]string, 0, n)
		for i := 0; i < n; i++ {
			values = append(values, fmt.Sprintf("<id>%d</id><priority>32768</priority>", i))
		}

		var sequential netconf.Body
		for _, v := range values {
			sequential = SetRawFromXPath(sequential, xPath, v)
		}

		var batched netconf.Body
		batched = SetRawFromXPathMulti(batched, xPath, values)

		if sequential.Res() != batched.Res() {
			t.Errorf("n=%d: batched output differs from sequential\n sequential: %s\n batched:    %s",
				n, sequential.Res(), batched.Res())
		}
	}
}

// TestSetRawFromXPathMulti_EmptyAndSingle covers the trivial fallback paths:
// an empty slice, a slice of only empty strings (which SetRawFromXPath treats
// as a no-op), and a single value.
func TestSetRawFromXPathMulti_EmptyAndSingle(t *testing.T) {
	const xPath = "/native/spanning-tree/vlan"

	var body netconf.Body
	body = SetRawFromXPathMulti(body, xPath, nil)
	if body.Res() != "" {
		t.Errorf("empty input: got non-empty body %q", body.Res())
	}

	body = netconf.Body{}
	body = SetRawFromXPathMulti(body, xPath, []string{"", "", ""})
	if body.Res() != "" {
		t.Errorf("all-empty input: got non-empty body %q", body.Res())
	}

	body = netconf.Body{}
	body = SetRawFromXPathMulti(body, xPath, []string{"<id>10</id>"})
	if got := xmldot.Get(body.Res(), "native.spanning-tree.vlan.id").String(); got != "10" {
		t.Errorf("single-item input: vlan id = %q, want %q", got, "10")
	}
}

// TestSetRawFromXPathMulti_SkipsEmptyValues verifies that empty entries mixed
// in with real ones are dropped rather than emitted as empty elements, so the
// result matches what a sequential run (which no-ops on empty) would produce.
func TestSetRawFromXPathMulti_SkipsEmptyValues(t *testing.T) {
	const xPath = "/native/spanning-tree/vlan"
	values := []string{"<id>1</id>", "", "<id>2</id>", "", "<id>3</id>"}

	var sequential netconf.Body
	for _, v := range values {
		sequential = SetRawFromXPath(sequential, xPath, v)
	}

	var batched netconf.Body
	batched = SetRawFromXPathMulti(batched, xPath, values)

	if sequential.Res() != batched.Res() {
		t.Errorf("batched output differs from sequential\n sequential: %s\n batched:    %s",
			sequential.Res(), batched.Res())
	}
	if got := xmldot.Get(batched.Res(), "native.spanning-tree.vlan.#").Int(); got != 3 {
		t.Errorf("got %d vlan elements, want 3", got)
	}
}

// TestSetRawFromXPathMulti_PreservesExistingContent verifies the single
// combined write appends to whatever is already at the parent path rather than
// replacing it — the sequential path appends, so the batched one must too.
func TestSetRawFromXPathMulti_PreservesExistingContent(t *testing.T) {
	var body netconf.Body
	body = SetRawFromXPath(body, "/native/spanning-tree/mode", "rapid-pvst")
	body = SetRawFromXPathMulti(body, "/native/spanning-tree/vlan",
		[]string{"<id>1</id>", "<id>2</id>"})

	res := body.Res()
	if got := xmldot.Get(res, "native.spanning-tree.mode").String(); got != "rapid-pvst" {
		t.Errorf("pre-existing sibling lost: mode = %q, want %q", got, "rapid-pvst")
	}
	if got := xmldot.Get(res, "native.spanning-tree.vlan.#").Int(); got != 2 {
		t.Errorf("got %d vlan elements, want 2", got)
	}
}

// TestSetRawFromXPathMulti_SingleSegmentFallback checks the documented
// fallback: single-segment paths are not batched and must still behave
// exactly like a sequential run.
func TestSetRawFromXPathMulti_SingleSegmentFallback(t *testing.T) {
	const xPath = "/vlan"
	values := []string{"<id>1</id>", "<id>2</id>", "<id>3</id>"}

	var sequential netconf.Body
	for _, v := range values {
		sequential = SetRawFromXPath(sequential, xPath, v)
	}

	var batched netconf.Body
	batched = SetRawFromXPathMulti(batched, xPath, values)

	if sequential.Res() != batched.Res() {
		t.Errorf("single-segment fallback differs from sequential\n sequential: %s\n batched:    %s",
			sequential.Res(), batched.Res())
	}
}

// TestSetRawFromXPathMulti_NamespacesPastWildcardCap is a regression test for
// the device-rejecting bug described in #619: augmentNamespaces discovers
// siblings through xmldot's counted/indexed queries, which capped at 1000
// results before xmldot v0.6.0, so backfilling left every element past the
// 1000th without an xmlns. IOS-XE resolved those against the parent (native)
// namespace and failed the whole edit-config with "unknown-element".
// SetRawFromXPathMulti embeds the xmlns into each fragment instead.
//
// This only reproduces with namespace-prefixed xPaths, which is why the
// bare-path tests above do not catch it.
func TestSetRawFromXPathMulti_NamespacesPastWildcardCap(t *testing.T) {
	const xPath = "/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan"
	const stNs = `<vlan xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-spanning-tree">`

	// 4094 is the real-world worst case: a full VLAN range being declared.
	for _, n := range []int{999, 1000, 1001, 2000, 4094} {
		values := make([]string, 0, n)
		for i := 0; i < n; i++ {
			values = append(values, fmt.Sprintf("<id>%d</id><priority>32768</priority>", i))
		}

		var body netconf.Body
		body = SetRawFromXPathMulti(body, xPath, values)
		res := body.Res()

		if got := strings.Count(res, "<vlan"); got != n {
			t.Errorf("n=%d: got %d vlan elements, want %d", n, got, n)
		}
		if got := strings.Count(res, stNs); got != n {
			t.Errorf("n=%d: got %d vlan elements carrying xmlns, want %d (%d would be silently rejected by the device)",
				n, got, n, n-got)
		}
	}
}

// --- CollectListItemsXML (read path) --------------------------------------

// buildVlanScope returns the inner content of a <spanning-tree> element
// holding n vlan entries — the shape updateFromBodyXML works with, since
// GetFromXPath(...).Raw yields an element's children, not the element itself.
func buildVlanScope(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(fmt.Sprintf("<vlan><id>%d</id><priority>32768</priority></vlan>", i))
	}
	return b.String()
}

// listIn returns the GetFromXPath result for path inside raw, the way
// generated read code passes a list to CollectListItemsXML.
func listIn(raw, path string) xmldot.Result {
	return GetFromXPath(xmldot.Get("<root>"+raw+"</root>", "root"), path)
}

// vlanParentResult wraps buildVlanScope output so it can be queried the way
// generated read code queries a get-config reply.
func vlanParentResult(n int) xmldot.Result {
	return xmldot.Get("<spanning-tree>"+buildVlanScope(n)+"</spanning-tree>", "spanning-tree")
}

// TestCollectListItemsXML_MatchesForEachScan compares the map built by a
// single walk against the per-item ForEach linear scan the generated read code
// used to perform, at a size where that scan is still correct.
func TestCollectListItemsXML_MatchesForEachScan(t *testing.T) {
	const n = 50
	parent := vlanParentResult(n)
	items := CollectListItemsXML(GetFromXPath(parent, "vlan"), []string{"id"})

	if len(items) != n {
		t.Fatalf("collected %d items, want %d", len(items), n)
	}

	for i := 0; i < n; i++ {
		want := fmt.Sprintf("%d", i)

		// Legacy behaviour: a fresh linear scan for every item in state.
		var legacy xmldot.Result
		GetFromXPath(parent, "vlan").ForEach(func(_ int, v xmldot.Result) bool {
			if v.Get("id").String() == want {
				legacy = v
				return false
			}
			return true
		})

		got := items[CompositeKey(want)]
		if got.Get("id").String() != want {
			t.Errorf("id=%s: collected item id = %q, want %q", want, got.Get("id").String(), want)
		}
		if got.Get("priority").String() != legacy.Get("priority").String() {
			t.Errorf("id=%s: collected priority = %q, legacy scan priority = %q",
				want, got.Get("priority").String(), legacy.Get("priority").String())
		}
	}
}

// TestCollectListItemsXML_PastWildcardCap is the read-path counterpart to the
// namespace regression on the write path. Before xmldot v0.6.0, the array
// GetFromXPath collects for ForEach was capped at 1000 elements, so every item
// past the 1000th was silently absent, its state was dropped and the resource
// reported a perpetual diff (#619). This pins that CollectListItemsXML returns
// every item, and fails if xmldot is moved back below v0.6.0.
func TestCollectListItemsXML_PastWildcardCap(t *testing.T) {
	for _, n := range []int{999, 1000, 1001, 1500, 4094} {
		parent := vlanParentResult(n)

		items := CollectListItemsXML(GetFromXPath(parent, "vlan"), []string{"id"})
		if len(items) != n {
			t.Errorf("n=%d: collected %d items, want %d", n, len(items), n)
		}

		// Spot-check the last entry, which is the one the cap would drop.
		last := fmt.Sprintf("%d", n-1)
		if got := items[CompositeKey(last)].Get("id").String(); got != last {
			t.Errorf("n=%d: last item id = %q, want %q", n, got, last)
		}
	}
}

// TestCollectListItemsXML_CompositeKeys verifies that lists keyed on more than
// one leaf are indexed on the combination, not just the first key.
func TestCollectListItemsXML_CompositeKeys(t *testing.T) {
	raw := `<host>` +
		`<ip-address>10.0.0.1</ip-address><community-or-user>public</community-or-user><version>2c</version>` +
		`</host><host>` +
		`<ip-address>10.0.0.1</ip-address><community-or-user>private</community-or-user><version>3</version>` +
		`</host>`

	items := CollectListItemsXML(listIn(raw, "host"), []string{"ip-address", "community-or-user"})

	if len(items) != 2 {
		t.Fatalf("collected %d items, want 2", len(items))
	}
	if got := items[CompositeKey("10.0.0.1", "public")].Get("version").String(); got != "2c" {
		t.Errorf("public host version = %q, want %q", got, "2c")
	}
	if got := items[CompositeKey("10.0.0.1", "private")].Get("version").String(); got != "3" {
		t.Errorf("private host version = %q, want %q", got, "3")
	}
}

// TestCollectListItemsXML_NestedPath covers the multi-segment form, where the
// element is reached through one or more container segments first.
func TestCollectListItemsXML_NestedPath(t *testing.T) {
	raw := "<mst><configuration>" +
		"<instance><id>1</id><vlan-ids>1-100</vlan-ids></instance>" +
		"<instance><id>2</id><vlan-ids>101-200</vlan-ids></instance>" +
		"</configuration></mst>"

	items := CollectListItemsXML(listIn(raw, "mst/configuration/instance"), []string{"id"})
	if len(items) != 2 {
		t.Fatalf("collected %d items, want 2", len(items))
	}
	if got := items[CompositeKey("2")].Get("vlan-ids").String(); got != "101-200" {
		t.Errorf("instance 2 vlan-ids = %q, want %q", got, "101-200")
	}
}

// TestCollectListItemsXML_AbsentAndEmpty checks the not-found paths return an
// empty map rather than panicking or looping forever.
func TestCollectListItemsXML_AbsentAndEmpty(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		path string
	}{
		{"missing element", buildVlanScope(3), "mst"},
		{"missing container", buildVlanScope(3), "mst/configuration/instance"},
		{"empty document", "", "vlan"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items := CollectListItemsXML(listIn(tc.raw, tc.path), []string{"id"})
			if len(items) != 0 {
				t.Errorf("collected %d items, want 0", len(items))
			}
		})
	}
}

// TestCompositeKey checks that distinct key tuples do not collide when their
// concatenations would otherwise be ambiguous.
func TestCompositeKey(t *testing.T) {
	if CompositeKey("ab", "c") == CompositeKey("a", "bc") {
		t.Error("CompositeKey collides on ambiguous splits")
	}
	if CompositeKey("10") != CompositeKey("10") {
		t.Error("CompositeKey is not deterministic")
	}
	if strings.ContainsAny(CompositeKey("a", "b"), "/.:-") {
		t.Error("CompositeKey separator overlaps characters valid in list key values")
	}
}

// --- Benchmarks -----------------------------------------------------------

// BenchmarkSetRawFromXPath_Sequential and BenchmarkSetRawFromXPathMulti_Batched
// demonstrate the O(n^2) vs O(n) difference on the write path. Run with:
//
//	go test ./internal/provider/helpers/... -bench SetRawFromXPath -benchtime=1x -run ^$
func BenchmarkSetRawFromXPath_Sequential(b *testing.B) {
	for _, n := range []int{100, 500, 1000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			values := make([]string, n)
			for j := 0; j < n; j++ {
				values[j] = fmt.Sprintf("<id>%d</id><priority>32768</priority>", j)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var body netconf.Body
				for _, v := range values {
					body = SetRawFromXPath(body, "/native/spanning-tree/vlan", v)
				}
			}
		})
	}
}

func BenchmarkSetRawFromXPathMulti_Batched(b *testing.B) {
	for _, n := range []int{100, 500, 1000, 4094} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			values := make([]string, n)
			for j := 0; j < n; j++ {
				values[j] = fmt.Sprintf("<id>%d</id><priority>32768</priority>", j)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var body netconf.Body
				body = SetRawFromXPathMulti(body, "/native/spanning-tree/vlan", values)
			}
		})
	}
}

func BenchmarkCollectListItemsXML(b *testing.B) {
	for _, n := range []int{100, 500, 1000, 4094} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			parent := vlanParentResult(n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				CollectListItemsXML(GetFromXPath(parent, "vlan"), []string{"id"})
			}
		})
	}
}

// --- CollectListItemsXML below a keyed parent (bulk read path) ------------

// loopbackReply returns a get-config reply holding one Loopback per name, each
// with its own IPv6 prefix list. Bulk resources hand a reply like this, with
// every instance in it, to each item's updateFromBodyXML.
func loopbackReply(names ...string) xmldot.Result {
	var b strings.Builder
	b.WriteString("<rpc-reply><data><native><interface>")
	for _, name := range names {
		b.WriteString("<Loopback><name>" + name + "</name><ipv6><address>")
		b.WriteString("<prefix-list><prefix>2001:DB8:" + name + "::/64</prefix><eui-64/></prefix-list>")
		b.WriteString("<prefix-list><prefix>2002:DB8:" + name + "::/64</prefix></prefix-list>")
		b.WriteString("</address></ipv6></Loopback>")
	}
	b.WriteString("</interface></native></data></rpc-reply>")
	return xmldot.Get(b.String(), "rpc-reply")
}

// TestCollectListItemsXML_SiblingInstances pins the bulk read path: with several
// Loopback siblings in the reply, each item must read its own nested list.
// GetFromXPath on the keyed parent alone returns every sibling as an array with
// an empty Raw, which used to make every nested list read back empty.
func TestCollectListItemsXML_SiblingInstances(t *testing.T) {
	for _, names := range [][]string{{"201"}, {"200", "201"}, {"200", "201", "202"}} {
		res := loopbackReply(names...)
		for _, name := range names {
			items := CollectListItemsXML(
				GetFromXPath(res, "data/native/interface/Loopback[name="+name+"]/ipv6/address/prefix-list"),
				[]string{"prefix"},
			)
			if len(items) != 2 {
				t.Fatalf("%d instances, Loopback%s: collected %d items, want 2", len(names), name, len(items))
			}
			first := items[CompositeKey("2001:DB8:"+name+"::/64")]
			if !first.Exists() || !first.Get("eui-64").Exists() {
				t.Errorf("%d instances, Loopback%s: first prefix missing or without eui-64", len(names), name)
			}
			if second := items[CompositeKey("2002:DB8:"+name+"::/64")]; !second.Exists() || second.Get("eui-64").Exists() {
				t.Errorf("%d instances, Loopback%s: second prefix missing or with eui-64", len(names), name)
			}
		}
	}
}

// TestCollectListItemsXML_SiblingPastWildcardCap checks that a list below a
// keyed parent with siblings is read in full past 1000 entries.
func TestCollectListItemsXML_SiblingPastWildcardCap(t *testing.T) {
	const n = 1500
	reply := "<rpc-reply><data><native><spanning-tree><id>a</id>" + buildVlanScope(n) +
		"</spanning-tree><spanning-tree><id>b</id>" + buildVlanScope(3) + "</spanning-tree></native></data></rpc-reply>"
	res := xmldot.Get(reply, "rpc-reply")

	items := CollectListItemsXML(GetFromXPath(res, "data/native/spanning-tree[id=a]/vlan"), []string{"id"})
	if len(items) != n {
		t.Errorf("collected %d items, want %d", len(items), n)
	}
	items = CollectListItemsXML(GetFromXPath(res, "data/native/spanning-tree[id=b]/vlan"), []string{"id"})
	if len(items) != 3 {
		t.Errorf("second instance: collected %d items, want 3", len(items))
	}
}

// TestCollectListItemsXML_Missing returns an empty map when the list is absent.
func TestCollectListItemsXML_Missing(t *testing.T) {
	res := loopbackReply("200", "201")
	if items := CollectListItemsXML(GetFromXPath(res, "data/native/interface/Loopback[name=999]/ipv6/address/prefix-list"), []string{"prefix"}); len(items) != 0 {
		t.Errorf("collected %d items for a missing instance, want 0", len(items))
	}
}

// TestCollectListItemsXMLNormalized checks that keys with a normalize option
// match a device value in another form, on both the collect side and the
// lookup side, and that keys without one are still compared as is.
func TestCollectListItemsXMLNormalized(t *testing.T) {
	raw := `<prefix-list><prefix>2001:DB8::1/64</prefix><anycast/></prefix-list>` +
		`<prefix-list><prefix>2001:db8:0:1::1/64</prefix><eui-64/></prefix-list>`
	normalize := []func(string) string{NormalizeIPv6Address}

	items := CollectListItemsXMLNormalized(listIn(raw, "prefix-list"), []string{"prefix"}, normalize)
	if len(items) != 2 {
		t.Fatalf("collected %d items, want 2", len(items))
	}
	if !items[NormalizedCompositeKey(normalize, "2001:db8::1/64")].Get("anycast").Exists() {
		t.Errorf("lowercase lookup missed the uppercase device entry")
	}
	if !items[NormalizedCompositeKey(normalize, "2001:DB8:0:1:0:0:0:1/64")].Get("eui-64").Exists() {
		t.Errorf("uncompressed uppercase lookup missed the compressed device entry")
	}

	// A nil normalizer leaves that key compared exactly
	mixed := []func(string) string{nil, NormalizeMACAddress}
	raw = `<entry><name>A</name><mac>00:53:00:00:00:AA</mac><x>1</x></entry>`
	items = CollectListItemsXMLNormalized(listIn(raw, "entry"), []string{"name", "mac"}, mixed)
	if !items[NormalizedCompositeKey(mixed, "A", "00:53:00:00:00:aa")].Get("x").Exists() {
		t.Errorf("normalized MAC lookup missed the entry")
	}
	if items[NormalizedCompositeKey(mixed, "a", "00:53:00:00:00:aa")].Exists() {
		t.Errorf("key without a normalizer matched in another case")
	}

	// No normalizers is the same as CompositeKey
	if NormalizedCompositeKey(nil, "a", "b") != CompositeKey("a", "b") {
		t.Errorf("NormalizedCompositeKey(nil, ...) differs from CompositeKey")
	}
}
