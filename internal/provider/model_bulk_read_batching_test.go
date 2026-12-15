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

// Tests for the bulk updateFromBodyXML and fromBodyXML, which read each item from a result that
// holds only that item. Each one compares against reading every item from the whole response, as
// the generated code did; a larger size checks the time directly.

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/CiscoDevNet/terraform-provider-iosxe/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/xmldot"
)

type singleReadPtr[S any] interface {
	*S
	getXPath() string
	updateFromBodyXML(context.Context, xmldot.Result)
	fromBodyXML(context.Context, xmldot.Result)
}

type bulkReadPtr[B any, I any, S any] interface {
	*B
	toBodyXML(context.Context, B) string
	itemKeys() []string
	toSingle(string, I) S
	toItem(S) I
	getXPath() string
	itemKeyNames() []string
	itemResultKey(string) string
	updateFromBodyXML(context.Context, xmldot.Result)
	fromBodyXML(context.Context, xmldot.Result)
}

// bulkResponse wraps a body as get-config returns it.
func bulkResponse(body string) xmldot.Result {
	return xmldot.Get("<rpc-reply><data>"+body+"</data></rpc-reply>", "rpc-reply")
}

type bulkReadCase struct {
	name      string
	minStride int
	run       func(t *testing.T, n, stride int)
}

// newBulkReadCase builds a device response with n items and reads it into a state with the same
// items, other values and one item more, which the device doesn't have. updateFromBodyXML has to
// give the same items as reading each one from the whole response, and drop the extra one.
// fromBodyXML has to read every item of the response, each the same as from the whole response.
func newBulkReadCase[B any, I any, S any, PB bulkReadPtr[B, I, S], PS singleReadPtr[S]](name string, minStride int, mk func(map[string]I) B, items func(B) map[string]I, key func(int) string) bulkReadCase {
	return bulkReadCase{name, minStride, func(t *testing.T, n, stride int) {
		ctx := context.Background()
		label := fmt.Sprintf("%s n=%d stride=%d", name, n, stride)
		device := mk(bulkItems[I](n, stride, 0, key))
		res := bulkResponse(PB(&device).toBodyXML(ctx, device))

		// Every item is found by its key, so none falls back to the whole response.
		found := helpers.ListItemResults(res, "data"+PB(&device).getXPath(), PB(&device).itemKeyNames())
		if len(found) != n {
			t.Errorf("%s: ListItemResults found %d items, want %d", label, len(found), n)
		}
		for _, key := range PB(&device).itemKeys() {
			if _, ok := found[PB(&device).itemResultKey(key)]; !ok {
				t.Errorf("%s: item %s not found by its key %q", label, key, PB(&device).itemResultKey(key))
			}
		}

		// The offset is a multiple of every stride, so the state sets the same attributes.
		want := mk(bulkItems[I](n+1, stride, 600, key))
		wantItems := items(want)
		for _, key := range PB(&want).itemKeys() {
			single := PB(&want).toSingle(key, wantItems[key])
			if !helpers.GetFromXPath(res, "data"+PS(&single).getXPath()).Exists() {
				delete(wantItems, key)
				continue
			}
			PS(&single).updateFromBodyXML(ctx, res)
			wantItems[key] = PB(&want).toItem(single)
		}
		got := mk(bulkItems[I](n+1, stride, 600, key))
		PB(&got).updateFromBodyXML(ctx, res)
		if len(items(got)) != n {
			t.Errorf("%s: updateFromBodyXML kept %d items, want %d", label, len(items(got)), n)
		}
		for key, w := range wantItems {
			if g := items(got)[key]; !reflect.DeepEqual(g, w) {
				t.Errorf("%s: updateFromBodyXML item %s\n whole response: %+v\n own result:     %+v", label, key, w, g)
			}
		}

		var imported B
		PB(&imported).fromBodyXML(ctx, res)
		if len(items(imported)) != n {
			t.Errorf("%s: fromBodyXML read %d items, want %d", label, len(items(imported)), n)
		}
		for key, g := range items(imported) {
			var empty I
			single := PB(&imported).toSingle(key, empty)
			PS(&single).fromBodyXML(ctx, res)
			if w := PB(&imported).toItem(single); !reflect.DeepEqual(g, w) {
				t.Errorf("%s: fromBodyXML item %s\n whole response: %+v\n own result:     %+v", label, key, w, g)
			}
		}
	}}
}

func bulkReadCases() []bulkReadCase {
	numbered := func(format string) func(int) string {
		return func(i int) string { return fmt.Sprintf(format, i) }
	}
	return []bulkReadCase{
		newBulkReadCase[VLANs, VLANsItems, VLAN](
			"vlans", 1, func(m map[string]VLANsItems) VLANs { return VLANs{Items: m} },
			func(b VLANs) map[string]VLANsItems { return b.Items }, strconv.Itoa),
		newBulkReadCase[VLANConfigurations, VLANConfigurationsItems, VLANConfiguration](
			"vlan_configurations", 1, func(m map[string]VLANConfigurationsItems) VLANConfigurations { return VLANConfigurations{Items: m} },
			func(b VLANConfigurations) map[string]VLANConfigurationsItems { return b.Items }, strconv.Itoa),
		newBulkReadCase[WirelessAPTags, WirelessAPTagsItems, WirelessAPTag](
			"wireless_ap_tags", 1, func(m map[string]WirelessAPTagsItems) WirelessAPTags { return WirelessAPTags{Items: m} },
			func(b WirelessAPTags) map[string]WirelessAPTagsItems { return b.Items }, numbered("aaaa.bbbb.%04x")),
		newBulkReadCase[InterfaceEthernets, InterfaceEthernetsItems, InterfaceEthernet](
			"interface_ethernets", 6, func(m map[string]InterfaceEthernetsItems) InterfaceEthernets { return InterfaceEthernets{Items: m} },
			func(b InterfaceEthernets) map[string]InterfaceEthernetsItems { return b.Items }, func(i int) string {
				if i%2 == 0 {
					return fmt.Sprintf("TenGigabitEthernet;1/1/%d", i)
				}
				return fmt.Sprintf("GigabitEthernet;1/0/%d", i)
			}),
		newBulkReadCase[VRFs, VRFsItems, VRF](
			"vrfs", 3, func(m map[string]VRFsItems) VRFs { return VRFs{Items: m} },
			func(b VRFs) map[string]VRFsItems { return b.Items }, numbered("VRF%d")),
		newBulkReadCase[StaticRoutes, StaticRoutesItems, StaticRoute](
			"static_routes", 1, func(m map[string]StaticRoutesItems) StaticRoutes { return StaticRoutes{Items: m} },
			func(b StaticRoutes) map[string]StaticRoutesItems { return b.Items }, numbered("10.%d.0.0;255.255.0.0")),
		newBulkReadCase[StaticRoutesVRFs, StaticRoutesVRFsItems, StaticRoutesVRF](
			"static_routes_vrfs", 1, func(m map[string]StaticRoutesVRFsItems) StaticRoutesVRFs { return StaticRoutesVRFs{Items: m} },
			func(b StaticRoutesVRFs) map[string]StaticRoutesVRFsItems { return b.Items }, numbered("VRF%d")),
		newBulkReadCase[InterfaceLoopbacks, InterfaceLoopbacksItems, InterfaceLoopback](
			"interface_loopbacks", 3, func(m map[string]InterfaceLoopbacksItems) InterfaceLoopbacks { return InterfaceLoopbacks{Items: m} },
			func(b InterfaceLoopbacks) map[string]InterfaceLoopbacksItems { return b.Items }, strconv.Itoa),
		newBulkReadCase[InterfaceBDIs, InterfaceBDIsItems, InterfaceBDI](
			"interface_bdis", 1, func(m map[string]InterfaceBDIsItems) InterfaceBDIs { return InterfaceBDIs{Items: m} },
			func(b InterfaceBDIs) map[string]InterfaceBDIsItems { return b.Items }, strconv.Itoa),
		newBulkReadCase[InterfacePortChannels, InterfacePortChannelsItems, InterfacePortChannel](
			"interface_port_channels", 6, func(m map[string]InterfacePortChannelsItems) InterfacePortChannels {
				return InterfacePortChannels{Items: m}
			},
			func(b InterfacePortChannels) map[string]InterfacePortChannelsItems { return b.Items }, strconv.Itoa),
		newBulkReadCase[InterfacePortChannelSubinterfaces, InterfacePortChannelSubinterfacesItems, InterfacePortChannelSubinterface](
			"interface_port_channel_subinterfaces", 3, func(m map[string]InterfacePortChannelSubinterfacesItems) InterfacePortChannelSubinterfaces {
				return InterfacePortChannelSubinterfaces{Items: m}
			},
			func(b InterfacePortChannelSubinterfaces) map[string]InterfacePortChannelSubinterfacesItems {
				return b.Items
			}, numbered("10.%d")),
		newBulkReadCase[InterfaceTunnels, InterfaceTunnelsItems, InterfaceTunnel](
			"interface_tunnels", 3, func(m map[string]InterfaceTunnelsItems) InterfaceTunnels { return InterfaceTunnels{Items: m} },
			func(b InterfaceTunnels) map[string]InterfaceTunnelsItems { return b.Items }, strconv.Itoa),
		newBulkReadCase[InterfaceVLANs, InterfaceVLANsItems, InterfaceVLAN](
			"interface_vlans", 3, func(m map[string]InterfaceVLANsItems) InterfaceVLANs { return InterfaceVLANs{Items: m} },
			func(b InterfaceVLANs) map[string]InterfaceVLANsItems { return b.Items }, strconv.Itoa),
	}
}

func TestBulkReads_MatchWholeResponse(t *testing.T) {
	for _, c := range bulkReadCases() {
		for _, stride := range []int{1, 3, 6} {
			if stride < c.minStride || (stride == 6 && c.minStride < 6) {
				continue
			}
			for _, n := range []int{0, 1, 2, 3, 5} {
				c.run(t, n, stride)
			}
		}
	}
}

// At 4094 VLANs, the most a switch has, a refresh and an import read every VLAN in well under a
// second. Reading each VLAN from the whole response took minutes at a few hundred.
func TestBulkReads_VLANs_AtScale(t *testing.T) {
	ctx := context.Background()
	const n = 4094
	device := VLANs{Items: map[string]VLANsItems{}}
	state := VLANs{Items: map[string]VLANsItems{}}
	for i := 1; i <= n; i++ {
		device.Items[strconv.Itoa(i)] = VLANsItems{Name: types.StringValue(fmt.Sprintf("VLAN%d", i))}
		state.Items[strconv.Itoa(i)] = VLANsItems{Name: types.StringValue("old")}
	}
	res := bulkResponse(device.toBodyXML(ctx, device))

	start := time.Now()
	state.updateFromBodyXML(ctx, res)
	update := time.Since(start)
	start = time.Now()
	var imported VLANs
	imported.fromBodyXML(ctx, res)
	read := time.Since(start)

	for _, got := range []VLANs{state, imported} {
		if len(got.Items) != n {
			t.Fatalf("got %d VLANs, want %d", len(got.Items), n)
		}
		for key, item := range got.Items {
			if want := "VLAN" + key; item.Name.ValueString() != want {
				t.Fatalf("VLAN %s: name %q, want %q", key, item.Name.ValueString(), want)
			}
		}
	}
	if update > 5*time.Second || read > 5*time.Second {
		t.Errorf("updateFromBodyXML took %v and fromBodyXML %v for %d VLANs", update, read, n)
	}
	t.Logf("%d VLANs: updateFromBodyXML %v, fromBodyXML %v", n, update, read)
}
