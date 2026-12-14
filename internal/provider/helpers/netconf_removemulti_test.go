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
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/netascode/go-netconf"
	"github.com/netascode/xmldot"
)

// TestRemoveFromXPathMulti_MatchesSequential verifies that batching many
// RemoveFromXPath calls into a single RemoveFromXPathMulti call produces the
// same set of VLAN/priority elements, each still marked operation="remove",
// as calling RemoveFromXPath once per item (the pre-fix behavior).
func TestRemoveFromXPathMulti_MatchesSequential(t *testing.T) {
	const n = 50

	var sequential netconf.Body
	var xPaths []string
	for i := 0; i < n; i++ {
		xPath := fmt.Sprintf("/native/spanning-tree/vlan[id='%d']/priority", i)
		xPaths = append(xPaths, xPath)
		sequential = RemoveFromXPath(sequential, xPath)
	}

	var batched netconf.Body
	batched = RemoveFromXPathMulti(batched, xPaths)

	seqXML := sequential.Res()
	batchedXML := batched.Res()

	seqCount := xmldot.Get(seqXML, "native.spanning-tree.vlan.#").Int()
	batchedCount := xmldot.Get(batchedXML, "native.spanning-tree.vlan.#").Int()

	if seqCount != int64(n) {
		t.Fatalf("sequential: got %d vlan elements, want %d", seqCount, n)
	}
	if batchedCount != int64(n) {
		t.Fatalf("batched: got %d vlan elements, want %d", batchedCount, n)
	}

	seqIds := map[string]bool{}
	batchedIds := map[string]bool{}
	for i := int64(0); i < seqCount; i++ {
		id := xmldot.Get(seqXML, fmt.Sprintf("native.spanning-tree.vlan.%d.id", i)).String()
		op := xmldot.Get(seqXML, fmt.Sprintf("native.spanning-tree.vlan.%d.priority.@operation", i)).String()
		if op != "remove" {
			t.Errorf("sequential: vlan id=%s priority operation = %q, want %q", id, op, "remove")
		}
		seqIds[id] = true
	}
	for i := int64(0); i < batchedCount; i++ {
		id := xmldot.Get(batchedXML, fmt.Sprintf("native.spanning-tree.vlan.%d.id", i)).String()
		op := xmldot.Get(batchedXML, fmt.Sprintf("native.spanning-tree.vlan.%d.priority.@operation", i)).String()
		if op != "remove" {
			t.Errorf("batched: vlan id=%s priority operation = %q, want %q", id, op, "remove")
		}
		batchedIds[id] = true
	}

	for id := range seqIds {
		if !batchedIds[id] {
			t.Errorf("batched output missing vlan id=%s present in sequential output", id)
		}
	}
	for id := range batchedIds {
		if !seqIds[id] {
			t.Errorf("batched output has extra vlan id=%s not present in sequential output", id)
		}
	}

	t.Logf("✓ %d-item batched removal matches %d sequential RemoveFromXPath calls", n, n)
}

// TestRemoveFromXPathMulti_EmptyAndSingle checks the trivial fallback paths.
func TestRemoveFromXPathMulti_EmptyAndSingle(t *testing.T) {
	var body netconf.Body

	body = RemoveFromXPathMulti(body, nil)
	if body.Res() != "" {
		t.Errorf("empty input: got non-empty body %q", body.Res())
	}

	body = RemoveFromXPathMulti(body, []string{"/native/spanning-tree/vlan[id='10']/priority"})
	op := xmldot.Get(body.Res(), "native.spanning-tree.vlan.priority.@operation").String()
	if op != "remove" {
		t.Errorf("single-item input: priority operation = %q, want %q", op, "remove")
	}
}

// TestRemoveFromXPathMulti_MixedShapes checks that xPaths without a list-key
// predicate (nothing to batch) are still handled correctly alongside ones
// that do share a batchable parent.
func TestRemoveFromXPathMulti_MixedShapes(t *testing.T) {
	var body netconf.Body

	xPaths := []string{
		"/native/spanning-tree/vlan[id='10']/priority",
		"/native/spanning-tree/vlan[id='20']/priority",
		"/native/spanning-tree/logging",
	}
	body = RemoveFromXPathMulti(body, xPaths)
	xml := body.Res()

	vlanCount := xmldot.Get(xml, "native.spanning-tree.vlan.#").Int()
	if vlanCount != 2 {
		t.Errorf("got %d vlan elements, want 2", vlanCount)
	}
	loggingOp := xmldot.Get(xml, "native.spanning-tree.logging.@operation").String()
	if loggingOp != "remove" {
		t.Errorf("logging operation = %q, want %q", loggingOp, "remove")
	}
}

// TestRemoveFromXPathMulti_NamespacesPastWildcardCap is a regression test for a
// device-rejecting bug: xmldot's counted/indexed sibling queries capped at
// 1000 results before xmldot v0.6.0, so backfilling xmlns via
// augmentNamespaces left every list element past the 1000th without a
// namespace. IOS-XE then resolved those against the parent (native) namespace
// and failed the whole edit-config with "unknown-element" on <vlan>. Fragments
// now carry an inline xmlns.
//
// Note this only reproduces with namespace-prefixed xPaths, which is why the
// bare-path tests above did not catch it.
func TestRemoveFromXPathMulti_NamespacesPastWildcardCap(t *testing.T) {
	const stNs = `<vlan xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-spanning-tree">`

	// 4094 is the real-world worst case: a full VLAN range being un-declared.
	for _, n := range []int{999, 1000, 1001, 2000, 4094} {
		xPaths := make([]string, 0, n)
		for i := 0; i < n; i++ {
			xPaths = append(xPaths,
				fmt.Sprintf("/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan[id='%d']/priority", i))
		}

		var body netconf.Body
		body = RemoveFromXPathMulti(body, xPaths)
		res := body.Res()

		if got := strings.Count(res, "<vlan"); got != n {
			t.Errorf("n=%d: got %d vlan elements, want %d", n, got, n)
		}
		if got := strings.Count(res, stNs); got != n {
			t.Errorf("n=%d: got %d vlan elements carrying xmlns, want %d (%d would be silently rejected by the device)",
				n, got, n, n-got)
		}
		if got := strings.Count(res, `<priority operation="remove">`); got != n {
			t.Errorf("n=%d: got %d priority remove operations, want %d", n, got, n)
		}
	}
}

// TestRemoveFromXPathMulti_MatchesSequentialWithNamespaces pins byte-for-byte
// equivalence with the legacy per-item path on namespaced input, at sizes below
// the 1000 cap where that path is still correct. Kept small because the legacy
// path is quadratic.
func TestRemoveFromXPathMulti_MatchesSequentialWithNamespaces(t *testing.T) {
	for _, n := range []int{1, 2, 50} {
		xPaths := make([]string, 0, n)
		for i := 0; i < n; i++ {
			xPaths = append(xPaths,
				fmt.Sprintf("/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan[id='%d']/priority", i))
		}

		var sequential netconf.Body
		for _, p := range xPaths {
			sequential = RemoveFromXPath(sequential, p)
		}
		var batched netconf.Body
		batched = RemoveFromXPathMulti(batched, xPaths)

		if sequential.Res() != batched.Res() {
			t.Errorf("n=%d: batched output differs from sequential\n sequential: %s\n batched:    %s",
				n, sequential.Res(), batched.Res())
		}
	}
}

// stVlanBody returns a body with spanning-tree VLAN entries for ids, as written by toBodyXML for
// VLANs that stay declared.
func stVlanBody(ids []int) netconf.Body {
	var b strings.Builder
	b.WriteString(`<native xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"><spanning-tree><mode xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-spanning-tree">pvst</mode>`)
	for _, id := range ids {
		fmt.Fprintf(&b, `<vlan xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-spanning-tree"><id>%d</id><max-age>10</max-age></vlan>`, id)
	}
	b.WriteString(`</spanning-tree></native>`)
	return netconf.NewBody(b.String())
}

// TestRemoveFromXPathMulti_MergesIntoExistingEntries checks that removals below a list entry the
// body already sets (a VLAN that stays declared while its priority is unset) are merged into that
// element instead of appending a second element with the same key, matching RemoveFromXPath.
func TestRemoveFromXPathMulti_MergesIntoExistingEntries(t *testing.T) {
	existing := []int{}
	for i := 0; i < 50; i++ {
		existing = append(existing, i)
	}
	// Half of the removals target existing entries, half are new.
	var xPaths []string
	for i := 25; i < 75; i++ {
		xPaths = append(xPaths, fmt.Sprintf("/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan[id='%d']/priority", i))
	}

	sequential := stVlanBody(existing)
	for _, p := range xPaths {
		sequential = RemoveFromXPath(sequential, p)
	}
	batched := RemoveFromXPathMulti(stVlanBody(existing), xPaths)

	for name, body := range map[string]netconf.Body{"sequential": sequential, "batched": batched} {
		res := body.Res()
		ids := map[string]int{}
		GetFromXPath(xmldot.Get(res, "native.spanning-tree"), "vlan").ForEach(func(_ int, v xmldot.Result) bool {
			ids[v.Get("id").String()]++
			return true
		})
		if len(ids) != 75 {
			t.Errorf("%s: got %d distinct vlan ids, want 75", name, len(ids))
		}
		for id, count := range ids {
			if count != 1 {
				t.Errorf("%s: vlan id=%s appears %d times, want 1", name, id, count)
			}
		}
		if got := strings.Count(res, "<max-age>10</max-age>"); got != 50 {
			t.Errorf("%s: got %d max-age leaves, want 50 (existing content must be kept)", name, got)
		}
		if got := strings.Count(res, `<priority operation="remove">`) + strings.Count(res, `<priority operation="remove"/>`); got != 50 {
			t.Errorf("%s: got %d priority remove operations, want 50\n%s", name, got, res)
		}
	}
}

// TestRemoveFromXPathMulti_MergesWithinBatch checks that several removals below the same list entry
// share one element, e.g. removing multiple vlan-ids from one MST instance.
func TestRemoveFromXPathMulti_MergesWithinBatch(t *testing.T) {
	const prefix = "/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:mst/configuration/instance"
	xPaths := []string{
		prefix + "[id='1']/vlan-ids[.=10]",
		prefix + "[id='2']/vlan-ids[.=20]",
		prefix + "[id='1']/vlan-ids[.=11]",
		prefix + "[id='1']/vlan-ids[.=12]",
	}

	res := RemoveFromXPathMulti(netconf.Body{}, xPaths).Res()

	instances := map[string][]string{}
	GetFromXPath(xmldot.Get(res, "native.spanning-tree.mst.configuration"), "instance").ForEach(func(_ int, inst xmldot.Result) bool {
		id := inst.Get("id").String()
		GetFromXPath(inst, "vlan-ids").ForEach(func(_ int, v xmldot.Result) bool {
			instances[id] = append(instances[id], v.String())
			return true
		})
		return true
	})
	if got := strings.Count(res, "<instance"); got != 2 {
		t.Errorf("got %d instance elements, want 2\n%s", got, res)
	}
	if got := strings.Join(instances["1"], ","); got != "10,11,12" {
		t.Errorf("instance 1 vlan-ids = %s, want 10,11,12\n%s", got, res)
	}
	if got := strings.Join(instances["2"], ","); got != "20" {
		t.Errorf("instance 2 vlan-ids = %s, want 20\n%s", got, res)
	}
	if got := strings.Count(res, `<vlan-ids operation="remove">`); got != 4 {
		t.Errorf("got %d vlan-ids remove operations, want 4\n%s", got, res)
	}
}

// TestRemoveFromXPathMulti_WholeEntryAlreadyInBody checks that removing a whole list entry that
// the body also contains still marks the existing element, without adding a duplicate.
func TestRemoveFromXPathMulti_WholeEntryAlreadyInBody(t *testing.T) {
	const prefix = "/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan"
	res := RemoveFromXPathMulti(stVlanBody([]int{10, 20}), []string{
		prefix + "[id='10']",
		prefix + "[id='30']",
	}).Res()

	if got := strings.Count(res, "<vlan"); got != 3 {
		t.Errorf("got %d vlan elements, want 3\n%s", got, res)
	}
	if got := strings.Count(res, `operation="remove"`); got != 2 {
		t.Errorf("got %d remove operations, want 2\n%s", got, res)
	}
}

// TestRemoveFromXPathMulti_MergesIntoLargeList checks the merge past 1000 entries and that it stays
// linear: every one of 4094 declared VLANs has its priority removed.
func TestRemoveFromXPathMulti_MergesIntoLargeList(t *testing.T) {
	const n = 4094
	ids := make([]int, n)
	xPaths := make([]string, n)
	for i := range ids {
		ids[i] = i + 1
		xPaths[i] = fmt.Sprintf("/Cisco-IOS-XE-native:native/spanning-tree/Cisco-IOS-XE-spanning-tree:vlan[id='%d']/priority", i+1)
	}

	res := RemoveFromXPathMulti(stVlanBody(ids), xPaths).Res()

	if got := strings.Count(res, "<vlan "); got != n {
		t.Errorf("got %d vlan elements, want %d", got, n)
	}
	if got := strings.Count(res, `<max-age>10</max-age><priority operation="remove"></priority></vlan>`); got != n {
		t.Errorf("got %d vlan elements with the priority removal merged in, want %d", got, n)
	}
}

// BenchmarkRemoveFromXPath_Sequential and BenchmarkRemoveFromXPathMulti_Batched
// demonstrate the O(n^2) vs O(n) difference directly. Run with:
//
//	go test ./internal/provider/helpers/... -bench RemoveFromXPath -benchtime=1x -run ^$
func BenchmarkRemoveFromXPath_Sequential(b *testing.B) {
	sizes := []int{100, 200, 400}
	for _, n := range sizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				var body netconf.Body
				for j := 0; j < n; j++ {
					body = RemoveFromXPath(body, fmt.Sprintf("/native/spanning-tree/vlan[id='%d']/priority", j))
				}
			}
		})
	}
}

func BenchmarkRemoveFromXPathMulti_Batched(b *testing.B) {
	sizes := []int{100, 200, 400, 1000, 4094}
	for _, n := range sizes {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			xPaths := make([]string, n)
			for j := 0; j < n; j++ {
				xPaths[j] = fmt.Sprintf("/native/spanning-tree/vlan[id='%d']/priority", j)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var body netconf.Body
				body = RemoveFromXPathMulti(body, xPaths)
			}
		})
	}
}

// canonicalXML renders s with attributes sorted and empty-element tags expanded, so outputs that
// differ only in attribute order (which RemoveFromXPath itself does not keep consistent) compare
// equal. Child order is kept.
func canonicalXML(t testing.TB, s string) string {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader("<root>" + s + "</root>"))
	var out strings.Builder
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("invalid XML: %v\n%s", err, s)
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			attrs := make([]string, 0, len(tok.Attr))
			for _, a := range tok.Attr {
				name := a.Name.Local
				if a.Name.Space != "" {
					name = a.Name.Space + ":" + name
				}
				attrs = append(attrs, fmt.Sprintf(" %s=%q", name, a.Value))
			}
			sort.Strings(attrs)
			fmt.Fprintf(&out, "<%s%s>", tok.Name.Local, strings.Join(attrs, ""))
		case xml.EndElement:
			fmt.Fprintf(&out, "</%s>", tok.Name.Local)
		case xml.CharData:
			out.WriteString(string(tok))
		}
	}
	return out.String()
}

// sequentialRemove is the pre-batching behaviour: one RemoveFromXPath call per xPath.
func sequentialRemove(body string, xPaths []string) string {
	b := netconf.NewBody(body)
	for _, p := range xPaths {
		b = RemoveFromXPath(b, p)
	}
	return CleanupRedundantRemoveOperations(b).Res()
}

// assertMatchesSequential checks that RemoveFromXPathMulti gives the same XML as the per-item loop.
// Callers must put at least two same-shape xPaths below one parent, or nothing is batched.
func assertMatchesSequential(t *testing.T, body string, xPaths []string) string {
	t.Helper()
	want := sequentialRemove(body, xPaths)
	got := RemoveFromXPathMulti(netconf.NewBody(body), xPaths).Res()
	if canonicalXML(t, got) != canonicalXML(t, want) {
		t.Errorf("batched output differs from sequential\n sequential: %s\n batched:    %s", want, got)
	}
	return got
}

const (
	nativeNs = `xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-native"`
	cmXPath  = "/Cisco-IOS-XE-native:native/policy/Cisco-IOS-XE-policy:class-map[name='CM1']"
	aclXPath = "/Cisco-IOS-XE-native:native/ip/access-list/Cisco-IOS-XE-acl:extended[name='ACL1']"
)

// TestRemoveFromXPathMulti_KeyedParentWithContainer covers a keyed parent (class-map[name=CM1])
// with a container (match) between it and the removed leaf-list entries: all removals belong in one
// <match>, with or without the planned config already in the body.
func TestRemoveFromXPathMulti_KeyedParentWithContainer(t *testing.T) {
	bodies := map[string]string{
		"empty": "",
		"toBodyXML": `<native ` + nativeNs + `><policy><class-map xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-policy">` +
			`<name>CM1</name><prematch>match-all</prematch><match><dscp>af21</dscp></match></class-map></policy></native>`,
	}
	for name, body := range bodies {
		for _, n := range []int{2, 50} {
			var xPaths []string
			for i := 0; i < n; i++ {
				xPaths = append(xPaths, fmt.Sprintf(cmXPath+"/match/dscp[.=%d]", i))
			}
			res := assertMatchesSequential(t, body, xPaths)
			if got := strings.Count(res, "<match>"); got != 1 {
				t.Errorf("%s n=%d: got %d <match> elements, want 1\n%s", name, n, got, res)
			}
			if got := strings.Count(res, `<dscp operation="remove">`); got != n {
				t.Errorf("%s n=%d: got %d dscp removals, want %d", name, n, got, n)
			}
		}
	}
}

// aclBody returns an extended ACL as toBodyXML writes it for the kept entries seqs.
func aclBody(seqs []int) string {
	var b strings.Builder
	b.WriteString(`<native ` + nativeNs + `><ip><access-list><extended xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-acl"><name>ACL1</name>`)
	for _, s := range seqs {
		fmt.Fprintf(&b, `<access-list-seq-rule><sequence>%d</sequence><ace-rule><action>permit</action><protocol>ip</protocol><any/><dst-any/></ace-rule></access-list-seq-rule>`, s)
	}
	b.WriteString(`</extended></access-list></ip></native>`)
	return b.String()
}

// aclRemovals unsets log on the kept entries and removes the entries in removed, interleaved per
// entry as addDeletedItemsXML generates them.
func aclRemovals(kept, removed []int) []string {
	var xPaths []string
	for i := 0; i < len(kept) || i < len(removed); i++ {
		if i < len(kept) {
			xPaths = append(xPaths, fmt.Sprintf(aclXPath+"/access-list-seq-rule[sequence='%d']/ace-rule/log", kept[i]))
		}
		if i < len(removed) {
			xPaths = append(xPaths, fmt.Sprintf(aclXPath+"/access-list-seq-rule[sequence='%d']", removed[i]))
		}
	}
	return xPaths
}

func seqRange(from, to, step int) []int {
	var s []int
	for i := from; i <= to; i += step {
		s = append(s, i)
	}
	return s
}

// TestRemoveFromXPathMulti_KeptEntryLeaves covers removals inside list entries the body already
// holds (an ACE that stays while its log flag is unset) next to whole-entry removals: they must be
// merged into the existing entry, not added as a second entry with the same sequence.
func TestRemoveFromXPathMulti_KeptEntryLeaves(t *testing.T) {
	for _, n := range []int{2, 30} {
		kept := seqRange(10, 10*n, 10)
		removed := seqRange(10*n+10, 20*n, 10)
		xPaths := aclRemovals(kept, removed)

		res := assertMatchesSequential(t, aclBody(kept), xPaths)
		if got := strings.Count(res, "<access-list-seq-rule"); got != 2*n {
			t.Errorf("n=%d: got %d access-list-seq-rule elements, want %d\n%s", n, got, 2*n, res)
		}
		if got := strings.Count(res, `<log operation="remove">`); got != n {
			t.Errorf("n=%d: got %d log removals, want %d", n, got, n)
		}

		// Same removals with nothing in the body (Delete of a single attribute).
		assertMatchesSequential(t, "", xPaths)
	}
}

// TestRemoveFromXPathMulti_SubContainer covers removals below a container of a list entry: one
// <sub> per entry, merged into the one the body already holds.
func TestRemoveFromXPathMulti_SubContainer(t *testing.T) {
	const p = "/Cisco-IOS-XE-native:native/l"
	t.Run("empty body", func(t *testing.T) {
		xPaths := []string{p + "[id='1']/sub/a", p + "[id='1']/sub/b", p + "[id='2']/sub/a", p + "[id='2']/sub/b"}
		res := assertMatchesSequential(t, "", xPaths)
		if got := strings.Count(res, "<sub>"); got != 2 {
			t.Errorf("got %d <sub> elements, want 2\n%s", got, res)
		}
	})
	t.Run("toBodyXML body", func(t *testing.T) {
		body := `<native ` + nativeNs + `><l><id>1</id><sub><c>1</c></sub></l><l><id>2</id><sub><c>2</c></sub></l></native>`
		xPaths := []string{p + "[id='1']/sub/a", p + "[id='2']/sub/a"}
		res := assertMatchesSequential(t, body, xPaths)
		if got := strings.Count(res, "<sub>"); got != 2 {
			t.Errorf("got %d <sub> elements, want 2\n%s", got, res)
		}
	})
	t.Run("empty-element tag in body", func(t *testing.T) {
		body := `<native ` + nativeNs + `><l><id>1</id><sub/></l><l><id>2</id></l></native>`
		xPaths := []string{p + "[id='1']/sub/a", p + "[id='2']/sub/a"}
		assertMatchesSequential(t, body, xPaths)
	})
}

// TestRemoveFromXPathMulti_NestedLists covers a list inside a list entry (cpredicates in the
// generated code): leaves of kept nested entries, whole nested entries and whole outer entries.
func TestRemoveFromXPathMulti_NestedLists(t *testing.T) {
	const p = "/Cisco-IOS-XE-native:native/router/Cisco-IOS-XE-bgp:bgp[id='64496']/address-family/vrf"
	body := `<native ` + nativeNs + `><router><bgp xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-bgp"><id>64496</id><address-family>` +
		`<vrf><name>A</name><neighbor><id>192.0.2.1</id><activate/></neighbor><neighbor><id>192.0.2.2</id><activate/></neighbor></vrf>` +
		`<vrf><name>B</name><neighbor><id>192.0.2.1</id><activate/></neighbor></vrf>` +
		`</address-family></bgp></router></native>`
	xPaths := []string{
		p + "[name='A']/neighbor[id='192.0.2.1']/description",
		p + "[name='A']/neighbor[id='192.0.2.2']/description",
		p + "[name='A']/neighbor[id='192.0.2.3']",
		p + "[name='A']/neighbor[id='192.0.2.4']",
		p + "[name='B']/neighbor[id='192.0.2.1']/description",
		p + "[name='B']/neighbor[id='192.0.2.5']",
		p + "[name='C']",
		p + "[name='D']",
	}
	for name, b := range map[string]string{"empty": "", "toBodyXML": body} {
		res := assertMatchesSequential(t, b, xPaths)
		if got := strings.Count(res, "<vrf>") + strings.Count(res, "<vrf "); got != 4 {
			t.Errorf("%s: got %d vrf elements, want 4\n%s", name, got, res)
		}
		if got := strings.Count(res, "<neighbor"); got != 6 {
			t.Errorf("%s: got %d neighbor elements, want 6\n%s", name, got, res)
		}
	}
}

// TestRemoveFromXPathMulti_ExistingElements covers merging into what the body holds: an existing
// operation is replaced and key values are compared unescaped.
func TestRemoveFromXPathMulti_ExistingElements(t *testing.T) {
	body := `<native ` + nativeNs + `><l operation="merge"><id>1</id><x>1</x></l>` +
		`<l><id>a &amp; b</id></l><leaf>x &lt; y</leaf></native>`
	xPaths := []string{
		"/Cisco-IOS-XE-native:native/l[id='1']",
		"/Cisco-IOS-XE-native:native/l[id='a & b']/x",
		"/Cisco-IOS-XE-native:native/l[id='3']/x",
		"/Cisco-IOS-XE-native:native/leaf[.='x < y']",
	}
	res := assertMatchesSequential(t, body, xPaths)
	if got := strings.Count(res, "<l>") + strings.Count(res, "<l "); got != 3 {
		t.Errorf("got %d <l elements, want 3\n%s", got, res)
	}
	if strings.Contains(res, "merge") {
		t.Errorf("existing operation not replaced\n%s", res)
	}
}

// TestRemoveFromXPathMulti_RedundantOperations covers a removal below a removed element, in the same
// call or already in the body. RemoveFromXPath cleans these up on every call; the batched output
// has to match it without the caller running CleanupRedundantRemoveOperations.
func TestRemoveFromXPathMulti_RedundantOperations(t *testing.T) {
	const (
		trap     = "/Cisco-IOS-XE-native:native/logging/trap"
		severity = trap + "/severity"
		seq      = aclXPath + "/access-list-seq-rule[sequence='10']"
	)
	cases := map[string]struct {
		before []string // removed with RemoveFromXPath first
		xPaths []string
	}{
		"parent then child in one call":     {xPaths: []string{trap, severity}},
		"child then parent in one call":     {xPaths: []string{severity, trap}},
		"child in body, parent removed":     {before: []string{severity}, xPaths: []string{trap}},
		"parent in body, child removed":     {before: []string{trap}, xPaths: []string{severity}},
		"list leaf in body, entry removed":  {before: []string{seq + "/ace-rule/action"}, xPaths: []string{seq}},
		"unrelated removal in body is kept": {before: []string{severity}, xPaths: []string{seq}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			b := netconf.Body{}
			for _, p := range c.before {
				b = RemoveFromXPath(b, p)
			}
			assertMatchesSequential(t, b.Res(), c.xPaths)
		})
	}

	// RemoveFromXPath leaves an empty <ace-rule> under the removed entry here; nothing is added.
	t.Run("list entry in body, leaf removed", func(t *testing.T) {
		body := RemoveFromXPath(netconf.Body{}, seq)
		got := RemoveFromXPathMulti(body, []string{seq + "/ace-rule/action"}).Res()
		if got != body.Res() {
			t.Errorf("got  %s\nwant %s", got, body.Res())
		}
	})
}

// TestMergeRemovals_SkipsNonElements checks the scanner directly with input xmldot cannot parse
// (so RemoveFromXPath has no reference output): comments, CDATA and a quoted ">" in an attribute.
func TestMergeRemovals_SkipsNonElements(t *testing.T) {
	content := `<!-- <l><id>1</id></l> --><l a="x>y"><id>1</id><![CDATA[<l>]]></l><?pi <l>?><l><id>2</id></l>`
	root := &removeNode{}
	root.insert(splitXPathSegments("l[id='1']/x"))
	root.insert(splitXPathSegments("l[id='2']"))
	needsCleanup := false
	got := mergeRemovals(content, root.children, &needsCleanup)
	want := `<!-- <l><id>1</id></l> --><l a="x>y"><id>1</id><![CDATA[<l>]]><x operation="remove"></x></l><?pi <l>?><l operation="remove"><id>2</id></l>`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// TestRemoveFromXPathMulti_LargeACL removes 1500 entries and unsets a leaf on 1500 kept ones. The
// sequential loop is far too slow for this size, so the structure is checked directly.
func TestRemoveFromXPathMulti_LargeACL(t *testing.T) {
	const n = 1500
	kept := seqRange(1, n, 1)
	removed := seqRange(n+1, 2*n, 1)
	res := RemoveFromXPathMulti(netconf.NewBody(aclBody(kept)), aclRemovals(kept, removed)).Res()

	seqs := map[string]int{}
	GetFromXPath(xmldot.Get(res, "native.ip.access-list.extended"), "access-list-seq-rule").ForEach(func(_ int, e xmldot.Result) bool {
		seqs[e.Get("sequence").String()]++
		return true
	})
	if len(seqs) != 2*n {
		t.Errorf("got %d distinct sequences, want %d", len(seqs), 2*n)
	}
	for s, c := range seqs {
		if c != 1 {
			t.Errorf("sequence %s appears %d times, want 1", s, c)
		}
	}
	if got := strings.Count(res, `<dst-any/><log operation="remove"></log></ace-rule>`); got != n {
		t.Errorf("got %d log removals merged into kept entries, want %d", got, n)
	}
	if got := strings.Count(res, `<access-list-seq-rule operation="remove">`); got != n {
		t.Errorf("got %d whole-entry removals, want %d", got, n)
	}
	if got := strings.Count(res, "<extended "); got != 1 {
		t.Errorf("got %d <extended> elements, want 1", got)
	}
}

// TestRemoveFromXPathMulti_ScalesLinearly guards against a quadratic regression: four times the
// entries must take well under sixteen times as long.
func TestRemoveFromXPathMulti_ScalesLinearly(t *testing.T) {
	run := func(n int) time.Duration {
		kept := seqRange(1, n, 1)
		xPaths := aclRemovals(kept, seqRange(n+1, 2*n, 1))
		body := netconf.NewBody(aclBody(kept))
		start := time.Now()
		RemoveFromXPathMulti(body, xPaths)
		return time.Since(start)
	}
	run(500) // warm up
	small, large := run(1000), run(4000)
	t.Logf("n=1000: %v, n=4000: %v", small, large)
	if large > 10*small && large > 200*time.Millisecond {
		t.Errorf("4x the entries took %.1fx as long (n=1000: %v, n=4000: %v)", float64(large)/float64(small), small, large)
	}
}

// BenchmarkRemoveFromXPath_ACL and BenchmarkRemoveFromXPathMulti_ACL compare the per-item loop
// with the batched call on the shape addDeletedItemsXML generates for an ACL. The per-item loop is
// quadratic (about two minutes at n=400), so it stops there. Run with:
//
//	go test ./internal/provider/helpers/ -bench _ACL -benchtime=1x -run '^$'
func BenchmarkRemoveFromXPath_ACL(b *testing.B) {
	for _, n := range []int{100, 200, 400} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			kept := seqRange(1, n/2, 1)
			body, xPaths := aclBody(kept), aclRemovals(kept, seqRange(n/2+1, n, 1))
			for i := 0; i < b.N; i++ {
				sequentialRemove(body, xPaths)
			}
		})
	}
}

func BenchmarkRemoveFromXPathMulti_ACL(b *testing.B) {
	for _, n := range []int{100, 200, 400, 1000, 4094} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			kept := seqRange(1, n/2, 1)
			body, xPaths := aclBody(kept), aclRemovals(kept, seqRange(n/2+1, n, 1))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				RemoveFromXPathMulti(netconf.NewBody(body), xPaths)
			}
		})
	}
}

// TestSetRawFromXPathMulti_SingleSegment checks the batched form nested lists use (a path relative
// to the parent entry's body) against one SetRawFromXPath call per value.
func TestSetRawFromXPathMulti_SingleSegment(t *testing.T) {
	values := []string{"<fwd>Tunnel1</fwd><tag>2</tag>", "", "<fwd>Tunnel2</fwd>", "<fwd>Tunnel3</fwd>"}
	for _, start := range []string{"", "<prefix>192.0.2.0</prefix><mask>255.255.255.0</mask>", "<a><fwd-list>x</fwd-list></a><c/>", "<fwd-list><fwd>Tunnel0</fwd></fwd-list>"} {
		for _, xPath := range []string{"fwd-list", "Cisco-IOS-XE-x:fwd-list", "fwd-list[fwd='Tunnel9']"} {
			want := netconf.NewBody(start)
			for _, v := range values {
				want = SetRawFromXPath(want, xPath, v)
			}
			got := SetRawFromXPathMulti(netconf.NewBody(start), xPath, values)
			if got.Res() != want.Res() {
				t.Errorf("start=%q xPath=%q:\n got  %s\n want %s", start, xPath, got.Res(), want.Res())
			}
		}
	}
}
