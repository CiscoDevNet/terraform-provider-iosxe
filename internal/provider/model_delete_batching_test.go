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
// deleteAllXML, and for the batched list bodies in the spanning-tree and yang models. Each one
// compares against a reference that builds the same xPaths or entries in the order the code used to
// and applies them with one helpers call each. The reference is quadratic, so it only runs at small
// sizes; larger sizes check the structure directly.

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

// --- Nested lists with single and composite keys -------------------------------------------------

func bgpVRFModel(vrfs, networks int, routeMap bool) BGPAddressFamilyIPv4VRF {
	m := BGPAddressFamilyIPv4VRF{Asn: types.StringValue("64496"), AfName: types.StringValue("unicast")}
	for v := 1; v <= vrfs; v++ {
		vrf := BGPAddressFamilyIPv4VRFVrfs{Name: types.StringValue(fmt.Sprintf("VRF-%d", v))}
		for n := 1; n <= networks; n++ {
			net := BGPAddressFamilyIPv4VRFVrfsIpv4UnicastNetworks{Network: types.StringValue(fmt.Sprintf("198.51.100.%d", n))}
			netMask := BGPAddressFamilyIPv4VRFVrfsIpv4UnicastNetworksMask{
				Network: types.StringValue(fmt.Sprintf("203.0.113.%d", n)),
				Mask:    types.StringValue("255.255.255.255"),
			}
			if routeMap {
				net.RouteMap = types.StringValue("RM-OUT")
				netMask.RouteMap = types.StringValue("RM-OUT")
			}
			vrf.Ipv4UnicastNetworks = append(vrf.Ipv4UnicastNetworks, net)
			vrf.Ipv4UnicastNetworksMask = append(vrf.Ipv4UnicastNetworksMask, netMask)
		}
		m.Vrfs = append(m.Vrfs, vrf)
	}
	return m
}

// bgpVRFRemovals returns the xPaths the generator used to remove one at a time when going from
// state to plan, in the same order. Both have their VRFs and networks numbered from 1, so a VRF or
// network is kept when its number is within the plan's counts.
func bgpVRFRemovals(plan, state BGPAddressFamilyIPv4VRF) []string {
	var xPaths []string
	for i, vrf := range state.Vrfs {
		vrfPath := fmt.Sprintf("%s/vrf[name='%s']", state.getXPath(), vrf.Name.ValueString())
		if i >= len(plan.Vrfs) {
			xPaths = append(xPaths, vrfPath)
			continue
		}
		kept := len(plan.Vrfs[i].Ipv4UnicastNetworks)
		for j, net := range vrf.Ipv4UnicastNetworks {
			p := fmt.Sprintf("%s/ipv4-unicast/network/no-mask[number='%s']", vrfPath, net.Network.ValueString())
			if j >= kept {
				xPaths = append(xPaths, p)
			} else if !net.RouteMap.IsNull() && plan.Vrfs[i].Ipv4UnicastNetworks[j].RouteMap.IsNull() {
				xPaths = append(xPaths, p+"/route-map")
			}
		}
		for j, net := range vrf.Ipv4UnicastNetworksMask {
			p := fmt.Sprintf("%s/ipv4-unicast/network/with-mask[number='%s'][mask='%s']", vrfPath, net.Network.ValueString(), net.Mask.ValueString())
			if j >= kept {
				xPaths = append(xPaths, p)
			} else if !net.RouteMap.IsNull() && plan.Vrfs[i].Ipv4UnicastNetworksMask[j].RouteMap.IsNull() {
				xPaths = append(xPaths, p+"/route-map")
			}
		}
	}
	return xPaths
}

// Kept VRFs lose the route-map of their kept networks and the rest of their networks; the other
// VRFs are removed whole.
func TestDeleteBatching_BGPAddressFamilyIPv4VRF_AddDeletedItemsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	state := bgpVRFModel(4, 6, true)
	plan := bgpVRFModel(2, 3, false)
	body := plan.toBodyXML(ctx, plan)
	got := plan.addDeletedItemsXML(ctx, state, body)
	assertSameXML(t, "vrfs=4 networks=6", got, sequentialRemove(body, bgpVRFRemovals(plan, state)))

	// 2880 nested entries in state: 960 kept with their route-map removed, the rest removed.
	state = bgpVRFModel(6, 240, true)
	plan = bgpVRFModel(4, 120, false)
	got = plan.addDeletedItemsXML(ctx, state, plan.toBodyXML(ctx, plan))
	for _, c := range []struct {
		s    string
		want int
	}{
		{"<vrf>", 4},
		{`<vrf operation="remove">`, 2},
		{`<no-mask operation="remove">`, 4 * 120},
		{`<with-mask operation="remove">`, 4 * 120},
		{`<route-map operation="remove"></route-map>`, 2 * 4 * 120},
	} {
		if n := strings.Count(got, c.s); n != c.want {
			t.Errorf("got %d %s, want %d", n, c.s, c.want)
		}
	}
}

// --- Hand-written models -------------------------------------------------------------------------

func spanningTreeDisabledVlans(from, to int) SpanningTree {
	var st SpanningTree
	for i := from; i <= to; i++ {
		st.DisabledVlans = append(st.DisabledVlans, SpanningTreeDisabledVlans{Id: types.StringValue(strconv.Itoa(i))})
	}
	return st
}

// sequentialDisabledVlans builds a body with one SetRawFromXPath call per VLAN, as the spanning-tree
// model did.
func sequentialDisabledVlans(st SpanningTree, from, to int) string {
	b := netconf.Body{}
	for i := from; i <= to; i++ {
		id := helpers.SetFromXPath(netconf.Body{}, "id", strconv.Itoa(i))
		b = helpers.SetRawFromXPath(b, st.getXPath()+"/Cisco-IOS-XE-spanning-tree:vlan", id.Res())
	}
	s, _ := b.String()
	return s
}

func TestDeleteBatching_SpanningTree_DisabledVlans_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	state := spanningTreeDisabledVlans(10, 34)
	got := state.getDisabledVlansXMLBodies(ctx)
	assertSameXML(t, "CreateBody", got.CreateBody, sequentialDisabledVlans(state, 10, 34))
	var xPaths []string
	for i := 10; i <= 34; i++ {
		xPaths = append(xPaths, fmt.Sprintf("%s/Cisco-IOS-XE-spanning-tree:vlan[id='%d']", state.getXPath(), i))
	}
	assertSameXML(t, "DeleteBody", got.DeleteBody, sequentialRemove("", xPaths))

	plan := spanningTreeDisabledVlans(10, 19)
	assertSameXML(t, "restore body", plan.getRemovedDisabledVlansXMLBody(ctx, state), sequentialDisabledVlans(plan, 20, 34))

	const n = 1200
	const vlan = `<vlan xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-spanning-tree">`
	state = spanningTreeDisabledVlans(1, n)
	got = state.getDisabledVlansXMLBodies(ctx)
	if c := strings.Count(got.CreateBody, vlan); c != n {
		t.Errorf("CreateBody: got %d vlan elements, want %d", c, n)
	}
	if c := strings.Count(got.DeleteBody, `<vlan xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-spanning-tree" operation="remove">`); c != n {
		t.Errorf("DeleteBody: got %d vlan removals, want %d", c, n)
	}
	empty := SpanningTree{}
	if c := strings.Count(empty.getRemovedDisabledVlansXMLBody(ctx, state), vlan); c != n {
		t.Errorf("restore body: got %d vlan elements, want %d", c, n)
	}
}

func yangVlanList(n int) Yang {
	items := make([]types.Map, 0, n)
	for i := 1; i <= n; i++ {
		items = append(items, types.MapValueMust(types.StringType, map[string]attr.Value{
			"id":   types.StringValue(strconv.Itoa(i)),
			"name": types.StringValue(fmt.Sprintf("ITEM-%d", i)),
		}))
	}
	return Yang{
		Path:       types.StringValue("/Cisco-IOS-XE-native:native/vlan"),
		Attributes: types.MapNull(types.StringType),
		Lists: []YangList{{
			Name:   types.StringValue("Cisco-IOS-XE-vlan:vlan-list"),
			Key:    types.StringValue("id"),
			Items:  items,
			Values: types.ListNull(types.StringType),
		}},
	}
}

func TestDeleteBatching_Yang_ToBodyXML_Lists_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	y := yangVlanList(25)
	want := netconf.Body{}
	for i := 1; i <= 25; i++ {
		item := helpers.SetFromXPath(netconf.Body{}, "id", strconv.Itoa(i))
		item = helpers.SetFromXPath(item, "name", fmt.Sprintf("ITEM-%d", i))
		want = helpers.SetRawFromXPath(want, y.Path.ValueString()+"/Cisco-IOS-XE-vlan:vlan-list", item.Res())
	}
	assertSameXML(t, "n=25", y.toBodyXML(ctx), want.Res())

	const n = 1200
	if c := strings.Count(yangVlanList(n).toBodyXML(ctx), `<vlan-list xmlns="http://cisco.com/ns/yang/Cisco-IOS-XE-vlan">`); c != n {
		t.Errorf("n=%d: got %d vlan-list elements, want %d", n, c, n)
	}
}

// --- iosxe_line: hand-written delete paths -------------------------------------------------------

func stringSet(values ...string) types.Set {
	elems := make([]attr.Value, len(values))
	for i, v := range values {
		elems[i] = types.StringValue(v)
	}
	return types.SetValueMust(types.StringType, elems)
}

// lineState has an aux, two vty ranges and a console, each with leaves, sets and (on vty 5)
// access classes. vty 0 is left out: a list key of 0 counts as empty, and such entries are skipped.
func lineState() Line {
	return Line{
		Aux: []LineAux{{First: types.StringValue("0"), Stopbits: types.StringValue("1"), Monitor: types.BoolValue(true),
			ExecTimeoutMinutes: types.Int64Value(10)}},
		Vty: []LineVty{
			{First: types.Int64Value(5), Last: types.Int64Value(15), TransportInput: stringSet("ssh", "telnet"),
				TransportOutput: stringSet("ssh"), LoggingSynchronous: types.BoolValue(true),
				AccessClasses: []LineVtyAccessClasses{
					{Direction: types.StringValue("in"), AccessList: types.StringValue("ACL-IN"), VrfAlso: types.BoolValue(true)},
					{Direction: types.StringValue("out"), AccessList: types.StringValue("ACL-OUT")},
				}},
			{First: types.Int64Value(16), Last: types.Int64Value(31), LoggingSynchronous: types.BoolValue(true)},
		},
		Console: []LineConsole{{First: types.StringValue("0"), LoggingSynchronous: types.BoolValue(true),
			ExecTimeoutMinutes: types.Int64Value(15), TransportOutput: stringSet("telnet")}},
	}
}

// The xPaths are listed in the order the hand-written code builds them: aux, vty, console, and
// within each entry in the order of its checks. An aux entry is never removed whole (#468).
func TestDeleteBatching_Line_AddDeletedItemsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	state := lineState()
	line := state.getXPath()

	// Every entry is kept except vty 16; the kept ones lose some leaves, set values and an access class.
	plan := Line{
		Aux: []LineAux{{First: types.StringValue("0"), Stopbits: types.StringValue("1")}},
		Vty: []LineVty{{First: types.Int64Value(5), Last: types.Int64Value(15), TransportInput: stringSet("ssh"),
			AccessClasses: []LineVtyAccessClasses{{Direction: types.StringValue("in"), AccessList: types.StringValue("ACL-IN")}}}},
		Console: []LineConsole{{First: types.StringValue("0"), ExecTimeoutMinutes: types.Int64Value(15)}},
	}
	body := plan.toBodyXML(ctx, plan)
	assertSameXML(t, "entries kept", plan.addDeletedItemsXML(ctx, state, body), sequentialRemove(body, []string{
		line + "/aux[first='0']/monitor",
		line + "/aux[first='0']/exec-timeout/minutes",
		line + "/vty[first='5']/transport/output/output[.=ssh]",
		line + "/vty[first='5']/logging/synchronous",
		line + "/vty[first='5']/transport/input/input[.=telnet]",
		line + "/vty[first='5']/access-class/acccess-list[direction='in']/vrf-also",
		line + "/vty[first='5']/access-class/acccess-list[direction='out']",
		line + "/vty[first='16']",
		line + "/console[first='0']/transport/output/output[.=telnet]",
		line + "/console[first='0']/logging/synchronous",
	}))

	// aux and console are dropped from the plan: aux loses its leaves, console is removed whole.
	plan = Line{Vty: plan.Vty}
	body = plan.toBodyXML(ctx, plan)
	assertSameXML(t, "aux and console dropped", plan.addDeletedItemsXML(ctx, state, body), sequentialRemove(body, []string{
		line + "/aux[first='0']/stopbits",
		line + "/aux[first='0']/monitor",
		line + "/aux[first='0']/exec-timeout/minutes",
		line + "/vty[first='5']/transport/output/output[.=ssh]",
		line + "/vty[first='5']/logging/synchronous",
		line + "/vty[first='5']/transport/input/input[.=telnet]",
		line + "/vty[first='5']/access-class/acccess-list[direction='in']/vrf-also",
		line + "/vty[first='5']/access-class/acccess-list[direction='out']",
		line + "/vty[first='16']",
		line + "/console[first='0']",
	}))
}

// On destroy only the aux leaves are removed.
func TestDeleteBatching_Line_AddDeletePathsXML_MatchesSequential(t *testing.T) {
	ctx := context.Background()
	state := lineState()
	line := state.getXPath()
	assertSameXML(t, "destroy", state.addDeletePathsXML(ctx, ""), sequentialRemove("", []string{
		line + "/aux[first='0']/stopbits",
		line + "/aux[first='0']/monitor",
		line + "/aux[first='0']/exec-timeout/minutes",
	}))
}
