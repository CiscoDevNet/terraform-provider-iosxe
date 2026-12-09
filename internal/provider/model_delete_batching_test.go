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

// Tests for the batched removals in the generated addDeletedItemsXML, addDeletePathsXML and bulk
// deleteAllXML. Each one compares against a reference that builds the same xPaths in the order the
// generator used to and applies them with one helpers.RemoveFromXPath call each. The reference is
// quadratic, so it only runs at small sizes; larger sizes check the structure directly.

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CiscoDevNet/terraform-provider-iosxe/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-netconf"
	"github.com/netascode/xmldot"
)

// canonicalXML renders s with attributes sorted and empty-element tags expanded. RemoveFromXPath
// does not keep the order of xmlns and operation consistent, so only that is normalized.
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

// sequentialRemove applies xPaths with one RemoveFromXPath call each, as the generated code did.
func sequentialRemove(body string, xPaths []string) string {
	b := netconf.NewBody(body)
	for _, p := range xPaths {
		b = helpers.RemoveFromXPath(b, p)
	}
	return helpers.CleanupRedundantRemoveOperations(b).Res()
}

func assertSameXML(t *testing.T, label, got, want string) {
	t.Helper()
	if canonicalXML(t, got) != canonicalXML(t, want) {
		t.Errorf("%s: batched output differs from sequential\n sequential: %s\n batched:    %s", label, want, got)
	}
}

// --- Keyed getXPath() + kept-entry leaf removal + whole-entry removal -----------------------------

func aclEntry(seq int, log types.Bool) AccessListExtendedEntries {
	return AccessListExtendedEntries{
		Sequence:        types.Int64Value(int64(seq)),
		AceRuleAction:   types.StringValue("permit"),
		AceRuleProtocol: types.StringValue("ip"),
		SourceAny:       types.BoolValue(true),
		DestinationAny:  types.BoolValue(true),
		Log:             log,
	}
}

// aclPlanAndState returns n entries in state, all logging. The plan keeps every other entry, with
// log unset, so removals in kept entries and removals of whole entries alternate.
func aclPlanAndState(n int) (plan, state *AccessListExtended, xPaths []string) {
	plan = &AccessListExtended{Name: types.StringValue("ACL1")}
	state = &AccessListExtended{Name: types.StringValue("ACL1")}
	for i := 1; i <= n; i++ {
		state.Entries = append(state.Entries, aclEntry(i*10, types.BoolValue(true)))
		entry := fmt.Sprintf("%s/access-list-seq-rule[sequence='%d']", state.getXPath(), i*10)
		if i%2 == 1 {
			plan.Entries = append(plan.Entries, aclEntry(i*10, types.BoolNull()))
			xPaths = append(xPaths, entry+"/ace-rule/log")
		} else {
			xPaths = append(xPaths, entry)
		}
	}
	return plan, state, xPaths
}

func TestDeleteBatching_AccessListExtended_AddDeletedItemsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int{2, 4, 40} {
		plan, state, xPaths := aclPlanAndState(n)
		body := plan.toBodyXML(ctx, *plan)
		got := plan.addDeletedItemsXML(ctx, *state, body)
		assertSameXML(t, fmt.Sprintf("n=%d", n), got, sequentialRemove(body, xPaths))
		if c := strings.Count(got, "<access-list-seq-rule"); c != n {
			t.Errorf("n=%d: got %d access-list-seq-rule elements, want %d\n%s", n, c, n, got)
		}
	}
}

func TestDeleteBatching_AccessListExtended_AddDeletedItemsXML_AtScale(t *testing.T) {
	ctx := context.Background()
	const n = 4094
	plan, state, _ := aclPlanAndState(n)
	body := plan.toBodyXML(ctx, *plan)
	start := time.Now()
	got := plan.addDeletedItemsXML(ctx, *state, body)
	t.Logf("n=%d: addDeletedItemsXML took %v", n, time.Since(start))

	seqs := map[string]int{}
	helpers.GetFromXPath(xmldot.Get(got, "native.ip.access-list.extended"), "access-list-seq-rule").ForEach(func(_ int, e xmldot.Result) bool {
		seqs[e.Get("sequence").String()]++
		return true
	})
	if len(seqs) != n {
		t.Errorf("got %d distinct sequences, want %d", len(seqs), n)
	}
	for s, c := range seqs {
		if c != 1 {
			t.Errorf("sequence %s appears %d times, want 1", s, c)
		}
	}
	if c := strings.Count(got, `<log operation="remove"></log>`); c != n/2 {
		t.Errorf("got %d log removals, want %d", c, n/2)
	}
	if c := strings.Count(got, `<access-list-seq-rule operation="remove">`); c != n/2 {
		t.Errorf("got %d whole-entry removals, want %d", c, n/2)
	}
}

func TestDeleteBatching_AccessListExtended_AddDeletePathsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int{1, 2, 40} {
		_, state, _ := aclPlanAndState(n)
		var xPaths []string
		for _, e := range state.Entries {
			xPaths = append(xPaths, fmt.Sprintf("%s/access-list-seq-rule[sequence='%d']", state.getXPath(), e.Sequence.ValueInt64()))
		}
		assertSameXML(t, fmt.Sprintf("n=%d", n), state.addDeletePathsXML(ctx, ""), sequentialRemove("", xPaths))
	}

	_, state, _ := aclPlanAndState(4094)
	got := state.addDeletePathsXML(ctx, "")
	if c := strings.Count(got, `<access-list-seq-rule operation="remove">`); c != 4094 {
		t.Errorf("n=4094: got %d entry removals, want 4094", c)
	}
}

// --- Keyed getXPath() + container before leaf-lists -----------------------------------------------

func stringList(values []string) types.List {
	elems := make([]attr.Value, len(values))
	for i, v := range values {
		elems[i] = types.StringValue(v)
	}
	return types.ListValueMust(types.StringType, elems)
}

func numbers(from, to int) []string {
	var s []string
	for i := from; i < to; i++ {
		s = append(s, strconv.Itoa(i))
	}
	return s
}

// classMapPlanAndState removes the second half of two leaf-lists below <match>; the plan keeps the
// first half, which toBodyXML writes into the body.
func classMapPlanAndState(n int) (plan, state *ClassMap, xPaths []string) {
	plan = &ClassMap{Name: types.StringValue("CM1"), Prematch: types.StringValue("match-all"),
		MatchDscp: stringList(numbers(0, n/2)), MatchIpDscp: stringList(numbers(0, n/2))}
	state = &ClassMap{Name: types.StringValue("CM1"), Prematch: types.StringValue("match-all"),
		MatchDscp: stringList(numbers(0, n)), MatchIpDscp: stringList(numbers(0, n))}
	// Attributes are processed in reverse order: match/ip/dscp before match/dscp.
	for _, v := range numbers(n/2, n) {
		xPaths = append(xPaths, state.getXPath()+"/match/ip/dscp[.="+v+"]")
	}
	for _, v := range numbers(n/2, n) {
		xPaths = append(xPaths, state.getXPath()+"/match/dscp[.="+v+"]")
	}
	return plan, state, xPaths
}

func TestDeleteBatching_ClassMap_AddDeletedItemsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int{4, 30} {
		plan, state, xPaths := classMapPlanAndState(n)
		body := plan.toBodyXML(ctx, *plan)
		got := plan.addDeletedItemsXML(ctx, *state, body)
		assertSameXML(t, fmt.Sprintf("n=%d", n), got, sequentialRemove(body, xPaths))
		if c := strings.Count(got, "<match>"); c != 1 {
			t.Errorf("n=%d: got %d <match> elements, want 1\n%s", n, c, got)
		}
	}

	// toBodyXML still appends leaf-list values one at a time, so the plan is kept small here.
	plan, state, _ := classMapPlanAndState(1200)
	got := plan.addDeletedItemsXML(ctx, *state, plan.toBodyXML(ctx, *plan))
	if c := strings.Count(got, "<match>"); c != 1 {
		t.Errorf("n=1200: got %d <match> elements, want 1", c)
	}
	if c := strings.Count(got, `<dscp operation="remove">`); c != 1200 {
		t.Errorf("n=1200: got %d dscp removals, want 1200 (600 per leaf-list)", c)
	}
}

func TestDeleteBatching_ClassMap_AddDeletePathsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	_, state, _ := classMapPlanAndState(40)
	var xPaths []string
	for _, v := range numbers(0, 40) {
		xPaths = append(xPaths, state.getXPath()+"/match/ip/dscp[.="+v+"]")
	}
	for _, v := range numbers(0, 40) {
		xPaths = append(xPaths, state.getXPath()+"/match/dscp[.="+v+"]")
	}
	xPaths = append(xPaths, state.getXPath()+"/prematch")
	assertSameXML(t, "n=40", state.addDeletePathsXML(ctx, ""), sequentialRemove("", xPaths))
}

// --- Nested lists (cpredicates) ------------------------------------------------------------------

// staticRoutesPlanAndState has routes routes in state, each with next hops hops; the plan keeps
// every other route and, in each kept route, every other next hop with its tag unset.
func staticRoutesPlanAndState(routes, hops int) (plan, state *StaticRoutesVRF, xPaths []string) {
	plan = &StaticRoutesVRF{Vrf: types.StringValue("VRF1")}
	state = &StaticRoutesVRF{Vrf: types.StringValue("VRF1")}
	for r := 0; r < routes; r++ {
		prefix := fmt.Sprintf("198.51.100.%d", r)
		route := fmt.Sprintf("%s/ip-route-interface-forwarding-list[prefix='%s'][mask='255.255.255.255']", state.getXPath(), prefix)
		stateRoute := StaticRoutesVRFRoutes{Prefix: types.StringValue(prefix), Mask: types.StringValue("255.255.255.255")}
		planRoute := stateRoute
		planRoute.NextHops = nil
		for h := 0; h < hops; h++ {
			nh := fmt.Sprintf("Tunnel%d", h)
			stateRoute.NextHops = append(stateRoute.NextHops, StaticRoutesVRFRoutesNextHops{NextHop: types.StringValue(nh), Tag: types.Int64Value(100)})
			if r%2 == 0 {
				if h%2 == 0 {
					planRoute.NextHops = append(planRoute.NextHops, StaticRoutesVRFRoutesNextHops{NextHop: types.StringValue(nh)})
					xPaths = append(xPaths, fmt.Sprintf("%s/fwd-list[fwd='%s']/tag", route, nh))
				} else {
					xPaths = append(xPaths, fmt.Sprintf("%s/fwd-list[fwd='%s']", route, nh))
				}
			}
		}
		state.Routes = append(state.Routes, stateRoute)
		if r%2 == 0 {
			plan.Routes = append(plan.Routes, planRoute)
		} else {
			xPaths = append(xPaths, route)
		}
	}
	return plan, state, xPaths
}

func TestDeleteBatching_StaticRoutesVRF_AddDeletedItemsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	for _, size := range [][2]int{{2, 2}, {4, 4}, {6, 4}} {
		plan, state, xPaths := staticRoutesPlanAndState(size[0], size[1])
		body := plan.toBodyXML(ctx, *plan)
		got := plan.addDeletedItemsXML(ctx, *state, body)
		assertSameXML(t, fmt.Sprintf("routes=%d hops=%d", size[0], size[1]), got, sequentialRemove(body, xPaths))
	}

	// One kept route with 1500 next hops: half keep the hop and unset its tag, half are removed.
	const hops = 1500
	plan, state, _ := staticRoutesPlanAndState(1, hops)
	got := plan.addDeletedItemsXML(ctx, *state, plan.toBodyXML(ctx, *plan))
	if c := strings.Count(got, "<ip-route-interface-forwarding-list"); c != 1 {
		t.Errorf("got %d route elements, want 1", c)
	}
	if c := strings.Count(got, "<fwd-list"); c != hops {
		t.Errorf("got %d fwd-list elements, want %d", c, hops)
	}
	if c := strings.Count(got, `<tag operation="remove"></tag>`); c != hops/2 {
		t.Errorf("got %d tag removals, want %d", c, hops/2)
	}
	if c := strings.Count(got, `<fwd-list operation="remove">`); c != hops/2 {
		t.Errorf("got %d next-hop removals, want %d", c, hops/2)
	}
}

// --- Bulk ----------------------------------------------------------------------------------------

// vlansPlanAndState has VLANs 1..n in state, all named; the plan keeps the odd ones unnamed.
func vlansPlanAndState(n int) (plan, state *VLANs) {
	plan = &VLANs{Items: map[string]VLANsItems{}}
	state = &VLANs{Items: map[string]VLANsItems{}}
	for i := 1; i <= n; i++ {
		key := strconv.Itoa(i)
		state.Items[key] = VLANsItems{Name: types.StringValue(fmt.Sprintf("VLAN%d", i))}
		if i%2 == 1 {
			plan.Items[key] = VLANsItems{}
		}
	}
	return plan, state
}

// The removals of kept items are still made per item, through the single resource; the whole-item
// removals are batched after them, so they now come after the kept items instead of between them.
// The list is keyed, so the order of its entries does not matter to the device.
func TestDeleteBatching_VLANs_AddDeletedItemsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int{2, 4, 40} {
		plan, state := vlansPlanAndState(n)
		body := plan.toBodyXML(ctx, *plan)
		got := plan.addDeletedItemsXML(ctx, *state, body)

		want := body
		var xPaths []string
		for _, key := range state.itemKeys() {
			stateSingle := state.toSingle(key, state.Items[key])
			if planItem, ok := plan.Items[key]; ok {
				planSingle := plan.toSingle(key, planItem)
				want = planSingle.addDeletedItemsXML(ctx, stateSingle, want)
			} else {
				xPaths = append(xPaths, stateSingle.getXPath())
			}
		}
		assertSameXML(t, fmt.Sprintf("n=%d", n), got, sequentialRemove(want, xPaths))
	}
}

func TestDeleteBatching_VLANs_DeleteAllXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int{1, 2, 40} {
		_, state := vlansPlanAndState(n)
		var xPaths []string
		for _, key := range state.itemKeys() {
			xPaths = append(xPaths, state.getItemXPath(key))
		}
		assertSameXML(t, fmt.Sprintf("n=%d", n), state.deleteAllXML(ctx, ""), sequentialRemove("", xPaths))
	}

	_, state := vlansPlanAndState(4094)
	start := time.Now()
	got := state.deleteAllXML(ctx, "")
	t.Logf("n=4094: deleteAllXML took %v", time.Since(start))
	if c := strings.Count(got, `<vlan-list xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-vlan" operation="remove">`); c != 4094 {
		t.Errorf("n=4094: got %d namespaced vlan-list removals, want 4094", c)
	}
}
