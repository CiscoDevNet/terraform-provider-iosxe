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

// Tests for the bulk addDeletedItemsXML, which adds the removals of each kept item to a body that
// holds only that item. Each one compares against adding them to the whole body, item after item,
// as the generated code did; a larger size checks the time directly.

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/CiscoDevNet/terraform-provider-iosxe/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-netconf"
)

type singleDeletePtr[S any] interface {
	*S
	getXPath() string
	addDeletedItemsXML(context.Context, S, string) string
	addDeletePathsXML(context.Context, string) string
}

type bulkDeletePtr[B any, I any, S any] interface {
	*B
	toBodyXML(context.Context, B) string
	itemKeys() []string
	toSingle(string, I) S
	getXPath() string
	itemKeyNames() []string
	itemResultKey(string) string
	addDeletedItemsXML(context.Context, B, string) string
	addDeletePathsXML(context.Context, string) string
}

type bulkDeleteCase struct {
	name string
	run  func(t *testing.T, n int)
}

// newBulkDeleteCase builds a state with n+2 items and a plan with the first n of them, each
// setting only some of the state's attributes, and compares the body addDeletedItemsXML returns
// with adding the removals to the whole body. noDelete marks resources whose items are not
// deleted, only their attributes.
func newBulkDeleteCase[B any, I any, S any, PB bulkDeletePtr[B, I, S], PS singleDeletePtr[S]](name string, stride int, noDelete bool, mk func(map[string]I) B, items func(B) map[string]I, key func(int) string) bulkDeleteCase {
	return bulkDeleteCase{name, func(t *testing.T, n int) {
		ctx := context.Background()
		label := fmt.Sprintf("%s n=%d", name, n)
		state := mk(bulkItems[I](n+2, stride, 0, key))
		planItems := bulkItems[I](n+2, stride*2, 0, key)
		delete(planItems, key(n+1))
		delete(planItems, key(n+2))
		plan := mk(planItems)
		body := PB(&plan).toBodyXML(ctx, plan)

		got := PB(&plan).addDeletedItemsXML(ctx, state, body)

		// With one kept item, the whole body is that item's body, so adding the removals to it as
		// the generated code did is the reference. Where removed items only have their attributes
		// removed, those go into the whole body too, so that only holds without them.
		removed := func(want string, stateSingle S) (string, []string) {
			if noDelete {
				return PS(&stateSingle).addDeletePathsXML(ctx, want), nil
			}
			return want, []string{PS(&stateSingle).getXPath()}
		}
		if n <= 1 && !noDelete {
			want := body
			var removePaths []string
			for _, key := range PB(&state).itemKeys() {
				stateSingle := PB(&state).toSingle(key, items(state)[key])
				if planItem, ok := planItems[key]; ok {
					planSingle := PB(&plan).toSingle(key, planItem)
					want = PS(&planSingle).addDeletedItemsXML(ctx, stateSingle, want)
					continue
				}
				var paths []string
				want, paths = removed(want, stateSingle)
				removePaths = append(removePaths, paths...)
			}
			if len(removePaths) > 0 {
				want = helpers.RemoveFromXPathMulti(netconf.NewBody(want), removePaths).Res()
			}
			assertSameXML(t, label, got, want)
		}

		// Each kept item has to be the same as with its removals added to it as the only item, and
		// the removed items follow, as RemoveFromXPathMulti adds them.
		parent := xPathNames(PB(&plan).getXPath())
		_, gotItems := splitBulkBody(t, got, parent)
		var wantItems []string
		var removePaths []string
		noDeleteBody := ""
		for _, key := range PB(&state).itemKeys() {
			stateSingle := PB(&state).toSingle(key, items(state)[key])
			planItem, ok := planItems[key]
			if !ok {
				var paths []string
				noDeleteBody, paths = removed(noDeleteBody, stateSingle)
				removePaths = append(removePaths, paths...)
				continue
			}
			alone := mk(map[string]I{key: planItem})
			aloneBody := PB(&alone).toBodyXML(ctx, alone)
			aloneState := mk(map[string]I{key: items(state)[key]})
			_, one := splitBulkBody(t, PB(&alone).addDeletedItemsXML(ctx, aloneState, aloneBody), parent)
			wantItems = append(wantItems, one...)
		}
		if len(removePaths) > 0 {
			noDeleteBody = helpers.RemoveFromXPathMulti(netconf.NewBody(noDeleteBody), removePaths).Res()
		}
		if noDeleteBody != "" {
			_, rest := splitBulkBody(t, noDeleteBody, parent)
			wantItems = append(wantItems, rest...)
		}
		if len(gotItems) != len(wantItems) {
			t.Fatalf("%s: got %d items, want %d\n%s", label, len(gotItems), len(wantItems), got)
		}
		for i := range wantItems {
			if gotItems[i] != wantItems[i] {
				t.Errorf("%s: item %d differs from the item on its own\n alone:  %s\n joined: %s", label, i, wantItems[i], gotItems[i])
			}
		}

		// Every kept item is changed on its own, so none falls back to the whole body.
		if n == 0 {
			return
		}
		split, ok := helpers.SplitListItemBodies(body, PB(&plan).getXPath(), PB(&plan).itemKeyNames())
		if !ok {
			t.Fatalf("%s: SplitListItemBodies failed on %s", label, body)
		}
		for _, key := range PB(&plan).itemKeys() {
			itemKey := PB(&plan).itemResultKey(key)
			itemBody, ok := split.Body(itemKey)
			if !ok {
				t.Errorf("%s: item %s not found by its key %q", label, key, itemKey)
				continue
			}
			planSingle := PB(&plan).toSingle(key, planItems[key])
			stateSingle := PB(&state).toSingle(key, items(state)[key])
			if !split.Set(itemKey, PS(&planSingle).addDeletedItemsXML(ctx, stateSingle, itemBody)) {
				t.Errorf("%s: item %s could not be changed on its own", label, key)
			}
		}
	}}
}

func bulkDeleteCases() []bulkDeleteCase {
	numbered := func(format string) func(int) string {
		return func(i int) string { return fmt.Sprintf(format, i) }
	}
	return []bulkDeleteCase{
		newBulkDeleteCase[VLANs, VLANsItems, VLAN](
			"vlans", 1, false, func(m map[string]VLANsItems) VLANs { return VLANs{Items: m} },
			func(b VLANs) map[string]VLANsItems { return b.Items }, strconv.Itoa),
		newBulkDeleteCase[VLANConfigurations, VLANConfigurationsItems, VLANConfiguration](
			"vlan_configurations", 1, false, func(m map[string]VLANConfigurationsItems) VLANConfigurations { return VLANConfigurations{Items: m} },
			func(b VLANConfigurations) map[string]VLANConfigurationsItems { return b.Items }, strconv.Itoa),
		newBulkDeleteCase[WirelessAPTags, WirelessAPTagsItems, WirelessAPTag](
			"wireless_ap_tags", 1, false, func(m map[string]WirelessAPTagsItems) WirelessAPTags { return WirelessAPTags{Items: m} },
			func(b WirelessAPTags) map[string]WirelessAPTagsItems { return b.Items }, numbered("aaaa.bbbb.%04x")),
		newBulkDeleteCase[InterfaceEthernets, InterfaceEthernetsItems, InterfaceEthernet](
			"interface_ethernets", 6, true, func(m map[string]InterfaceEthernetsItems) InterfaceEthernets { return InterfaceEthernets{Items: m} },
			func(b InterfaceEthernets) map[string]InterfaceEthernetsItems { return b.Items }, func(i int) string {
				if i%2 == 0 {
					return fmt.Sprintf("TenGigabitEthernet;1/1/%d", i)
				}
				return fmt.Sprintf("GigabitEthernet;1/0/%d", i)
			}),
		newBulkDeleteCase[VRFs, VRFsItems, VRF](
			"vrfs", 3, false, func(m map[string]VRFsItems) VRFs { return VRFs{Items: m} },
			func(b VRFs) map[string]VRFsItems { return b.Items }, numbered("VRF%d")),
		newBulkDeleteCase[StaticRoutes, StaticRoutesItems, StaticRoute](
			"static_routes", 1, false, func(m map[string]StaticRoutesItems) StaticRoutes { return StaticRoutes{Items: m} },
			func(b StaticRoutes) map[string]StaticRoutesItems { return b.Items }, numbered("10.%d.0.0;255.255.0.0")),
		newBulkDeleteCase[StaticRoutesVRFs, StaticRoutesVRFsItems, StaticRoutesVRF](
			"static_routes_vrfs", 1, false, func(m map[string]StaticRoutesVRFsItems) StaticRoutesVRFs { return StaticRoutesVRFs{Items: m} },
			func(b StaticRoutesVRFs) map[string]StaticRoutesVRFsItems { return b.Items }, numbered("VRF%d")),
		newBulkDeleteCase[InterfaceLoopbacks, InterfaceLoopbacksItems, InterfaceLoopback](
			"interface_loopbacks", 3, false, func(m map[string]InterfaceLoopbacksItems) InterfaceLoopbacks { return InterfaceLoopbacks{Items: m} },
			func(b InterfaceLoopbacks) map[string]InterfaceLoopbacksItems { return b.Items }, strconv.Itoa),
		newBulkDeleteCase[InterfaceBDIs, InterfaceBDIsItems, InterfaceBDI](
			"interface_bdis", 1, false, func(m map[string]InterfaceBDIsItems) InterfaceBDIs { return InterfaceBDIs{Items: m} },
			func(b InterfaceBDIs) map[string]InterfaceBDIsItems { return b.Items }, strconv.Itoa),
		newBulkDeleteCase[InterfacePortChannels, InterfacePortChannelsItems, InterfacePortChannel](
			"interface_port_channels", 6, false, func(m map[string]InterfacePortChannelsItems) InterfacePortChannels {
				return InterfacePortChannels{Items: m}
			},
			func(b InterfacePortChannels) map[string]InterfacePortChannelsItems { return b.Items }, strconv.Itoa),
		newBulkDeleteCase[InterfacePortChannelSubinterfaces, InterfacePortChannelSubinterfacesItems, InterfacePortChannelSubinterface](
			"interface_port_channel_subinterfaces", 3, false, func(m map[string]InterfacePortChannelSubinterfacesItems) InterfacePortChannelSubinterfaces {
				return InterfacePortChannelSubinterfaces{Items: m}
			},
			func(b InterfacePortChannelSubinterfaces) map[string]InterfacePortChannelSubinterfacesItems {
				return b.Items
			}, numbered("10.%d")),
		newBulkDeleteCase[InterfaceTunnels, InterfaceTunnelsItems, InterfaceTunnel](
			"interface_tunnels", 3, false, func(m map[string]InterfaceTunnelsItems) InterfaceTunnels { return InterfaceTunnels{Items: m} },
			func(b InterfaceTunnels) map[string]InterfaceTunnelsItems { return b.Items }, strconv.Itoa),
		newBulkDeleteCase[InterfaceVLANs, InterfaceVLANsItems, InterfaceVLAN](
			"interface_vlans", 3, false, func(m map[string]InterfaceVLANsItems) InterfaceVLANs { return InterfaceVLANs{Items: m} },
			func(b InterfaceVLANs) map[string]InterfaceVLANsItems { return b.Items }, strconv.Itoa),
	}
}

// deletePathsCase checks the bulk addDeletePathsXML, used on destroy when items are not deleted
// whole: each item has to have the removals it has as the only item.
func newBulkDeletePathsCase[B any, I any, S any, PB bulkDeletePtr[B, I, S], PS singleDeletePtr[S]](name string, stride int, mk func(map[string]I) B, items func(B) map[string]I, key func(int) string) bulkDeleteCase {
	return bulkDeleteCase{name, func(t *testing.T, n int) {
		ctx := context.Background()
		label := fmt.Sprintf("%s addDeletePathsXML n=%d", name, n)
		state := mk(bulkItems[I](n, stride, 0, key))
		got := PB(&state).addDeletePathsXML(ctx, "")
		parent := xPathNames(PB(&state).getXPath())
		var wantItems []string
		for _, key := range PB(&state).itemKeys() {
			alone := mk(map[string]I{key: items(state)[key]})
			if aloneBody := PB(&alone).addDeletePathsXML(ctx, ""); aloneBody != "" {
				_, one := splitBulkBody(t, aloneBody, parent)
				wantItems = append(wantItems, one...)
			}
		}
		if got == "" {
			if len(wantItems) != 0 {
				t.Errorf("%s: empty body, want %d items", label, len(wantItems))
			}
			return
		}
		_, gotItems := splitBulkBody(t, got, parent)
		if len(gotItems) != len(wantItems) {
			t.Fatalf("%s: got %d items, want %d\n%s", label, len(gotItems), len(wantItems), got)
		}
		for i := range wantItems {
			if gotItems[i] != wantItems[i] {
				t.Errorf("%s: item %d differs from the item on its own\n alone:  %s\n joined: %s", label, i, wantItems[i], gotItems[i])
			}
		}
	}}
}

func TestBulkAddDeletePathsXML_MatchesItemsAlone(t *testing.T) {
	numbered := func(format string) func(int) string {
		return func(i int) string { return fmt.Sprintf(format, i) }
	}
	cases := []bulkDeleteCase{
		newBulkDeletePathsCase[InterfaceEthernets, InterfaceEthernetsItems, InterfaceEthernet](
			"interface_ethernets", 6, func(m map[string]InterfaceEthernetsItems) InterfaceEthernets { return InterfaceEthernets{Items: m} },
			func(b InterfaceEthernets) map[string]InterfaceEthernetsItems { return b.Items }, func(i int) string {
				if i%2 == 0 {
					return fmt.Sprintf("TenGigabitEthernet;1/1/%d", i)
				}
				return fmt.Sprintf("GigabitEthernet;1/0/%d", i)
			}),
		newBulkDeletePathsCase[VLANs, VLANsItems, VLAN](
			"vlans", 1, func(m map[string]VLANsItems) VLANs { return VLANs{Items: m} },
			func(b VLANs) map[string]VLANsItems { return b.Items }, strconv.Itoa),
		newBulkDeletePathsCase[StaticRoutes, StaticRoutesItems, StaticRoute](
			"static_routes", 1, func(m map[string]StaticRoutesItems) StaticRoutes { return StaticRoutes{Items: m} },
			func(b StaticRoutes) map[string]StaticRoutesItems { return b.Items }, numbered("10.%d.0.0;255.255.0.0")),
		newBulkDeletePathsCase[InterfaceLoopbacks, InterfaceLoopbacksItems, InterfaceLoopback](
			"interface_loopbacks", 3, func(m map[string]InterfaceLoopbacksItems) InterfaceLoopbacks { return InterfaceLoopbacks{Items: m} },
			func(b InterfaceLoopbacks) map[string]InterfaceLoopbacksItems { return b.Items }, strconv.Itoa),
		newBulkDeletePathsCase[InterfaceBDIs, InterfaceBDIsItems, InterfaceBDI](
			"interface_bdis", 1, func(m map[string]InterfaceBDIsItems) InterfaceBDIs { return InterfaceBDIs{Items: m} },
			func(b InterfaceBDIs) map[string]InterfaceBDIsItems { return b.Items }, strconv.Itoa),
	}
	for _, c := range cases {
		for _, n := range []int{0, 1, 3} {
			c.run(t, n)
		}
	}
}

func TestBulkAddDeletedItemsXML_MatchesWholeBody(t *testing.T) {
	for _, c := range bulkDeleteCases() {
		for _, n := range []int{0, 1, 3} {
			c.run(t, n)
		}
	}
}

// At 4094 VLANs, the most a switch has, removing the name of every second VLAN takes well under a
// second. Adding the removals to the whole body took 25 s for 200 of 400.
func TestBulkAddDeletedItemsXML_VLANs_AtScale(t *testing.T) {
	ctx := context.Background()
	const n = 4094
	plan := VLANs{Items: map[string]VLANsItems{}}
	state := VLANs{Items: map[string]VLANsItems{}}
	for i := 1; i <= n; i++ {
		key := strconv.Itoa(i)
		state.Items[key] = VLANsItems{Name: types.StringValue(fmt.Sprintf("VLAN%d", i))}
		if i%2 == 1 {
			plan.Items[key] = VLANsItems{}
		} else {
			plan.Items[key] = VLANsItems{Name: types.StringValue(fmt.Sprintf("VLAN%d", i))}
		}
	}
	body := plan.toBodyXML(ctx, plan)
	start := time.Now()
	got := plan.addDeletedItemsXML(ctx, state, body)
	elapsed := time.Since(start)

	split, ok := helpers.SplitListItemBodies(got, plan.getXPath(), plan.itemKeyNames())
	if !ok {
		t.Fatal("SplitListItemBodies failed")
	}
	for _, key := range plan.itemKeys() {
		itemBody, ok := split.Body(plan.itemResultKey(key))
		if !ok {
			t.Fatalf("VLAN %s missing", key)
		}
		removed := helpers.GetFromXPath(bulkResponse(itemBody), "data"+plan.getItemXPath(key)+"/name").Raw == ""
		if i, _ := strconv.Atoi(key); (i%2 == 1) != removed {
			t.Fatalf("VLAN %s: name removed %v in %s", key, removed, itemBody)
		}
	}
	if elapsed > 5*time.Second {
		t.Errorf("addDeletedItemsXML took %v for %d VLANs", elapsed, n)
	}
	t.Logf("addDeletedItemsXML: %d VLANs, %d kept with a removal, in %v", n, n/2, elapsed)
}
