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

// Tests for the bulk toBodyXML, which builds each item into a body of its own and joins the bodies
// once, instead of building all items into one shared body, one item after the other. Each item is
// compared with the same item built on its own; a larger size checks the structure and the time.

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-netconf"
)

// fillAttributes sets the attributes of the struct v points to, so that the item writes the leaves
// it can. Nested lists get two entries, filled the same way. seed varies the values between items.
// With stride above 1, only every stride-th attribute is set, starting at an offset that moves with
// seed, so that stride items together still set every attribute.
func fillAttributes(v reflect.Value, seed, stride int) {
	for i := 0; i < v.NumField(); i++ {
		if (i+seed)%stride != 0 {
			continue
		}
		f := v.Field(i)
		switch f.Interface().(type) {
		case types.String:
			f.Set(reflect.ValueOf(types.StringValue(fmt.Sprintf("s%d-%d", seed, i))))
		case types.Int64:
			f.Set(reflect.ValueOf(types.Int64Value(int64(seed*100 + i))))
		case types.Bool:
			f.Set(reflect.ValueOf(types.BoolValue((seed+i)%3 != 0)))
		case types.List:
			f.Set(reflect.ValueOf(types.ListValueMust(types.StringType, []attr.Value{
				types.StringValue(fmt.Sprintf("10.%d.0.1", seed)), types.StringValue(fmt.Sprintf("10.%d.0.2", seed)),
			})))
		default:
			if f.Kind() == reflect.Slice && f.Type().Elem().Kind() == reflect.Struct {
				s := reflect.MakeSlice(f.Type(), 2, 2)
				for j := 0; j < 2; j++ {
					fillAttributes(s.Index(j), seed*10+j, 1)
				}
				f.Set(s)
			}
		}
	}
}

// bulkItems returns n items for the keys from key, every fourth one with only its key set. offset
// shifts the values, so that two calls with different offsets give the same keys with other values.
func bulkItems[T any](n, stride, offset int, key func(i int) string) map[string]T {
	items := make(map[string]T, n)
	for i := 1; i <= n; i++ {
		var item T
		if i%4 != 0 {
			fillAttributes(reflect.ValueOf(&item).Elem(), i+offset, stride)
		}
		items[key(i)] = item
	}
	return items
}

type singleBodyModel[S any] interface {
	addToBodyXML(context.Context, S, netconf.Body) netconf.Body
}

type bulkBodyModel[B any, I any, S singleBodyModel[S]] interface {
	toBodyXML(context.Context, B) string
	itemKeys() []string
	getXPath() string
	toSingle(string, I) S
}

// bulkBodyCase checks one bulk resource's toBodyXML for n items, with or without a config.
type bulkBodyCase struct {
	name      string
	minStride int // fill only every minStride-th attribute or fewer, to keep large items quick
	run       func(t *testing.T, n, stride int, withConfig bool)
}

// newBulkBodyCase compares toBodyXML with each item built on its own, through the bulk resource
// with only that item: every item has to hold exactly that content, at its own path. sharedOK
// marks the resources for which the shared body the generated code used to build was right, so
// toBodyXML has to match it as well. For the others, the shared body put content of the second and
// later items, such as nested list entries and containers, into the first item, and left out xmlns
// on their namespaced containers.
func newBulkBodyCase[B bulkBodyModel[B, I, S], I any, S singleBodyModel[S]](name string, sharedOK bool, minStride int, mk func(map[string]I) B, key func(int) string) bulkBodyCase {
	return bulkBodyCase{name, minStride, func(t *testing.T, n, stride int, withConfig bool) {
		ctx := context.Background()
		label := fmt.Sprintf("%s n=%d stride=%d config=%v", name, n, stride, withConfig)
		items := bulkItems[I](n, stride, 0, key)
		configItems := map[string]I{}
		if withConfig {
			configItems = items
		}
		data, config := mk(items), mk(configItems)
		got := data.toBodyXML(ctx, config)

		if sharedOK || n <= 1 {
			body := netconf.Body{}
			for _, key := range data.itemKeys() {
				body = data.toSingle(key, items[key]).addToBodyXML(ctx, config.toSingle(key, configItems[key]), body)
			}
			want, _ := body.String()
			assertSameXML(t, label, got, want)
		}

		// The body holds the content around the items of the first item built on its own, and
		// then every item, in key order, exactly as built on its own.
		parent := xPathNames(data.getXPath())
		gotAround, gotItems := splitBulkBody(t, got, parent)
		if len(gotItems) != n {
			t.Fatalf("%s: got %d items, want %d: %s", label, len(gotItems), n, got)
		}
		for i, key := range data.itemKeys() {
			alone := map[string]I{key: items[key]}
			aloneConfig := map[string]I{}
			if withConfig {
				aloneConfig = alone
			}
			wantAround, wantItems := splitBulkBody(t, mk(alone).toBodyXML(ctx, mk(aloneConfig)), parent)
			if len(wantItems) != 1 {
				t.Fatalf("%s: item %s built on its own has %d items", label, key, len(wantItems))
			}
			if i == 0 && gotAround != wantAround {
				t.Errorf("%s: content around the items differs\n alone:  %s\n joined: %s", label, wantAround, gotAround)
			}
			if gotItems[i] != wantItems[0] {
				t.Errorf("%s: item %s differs from the item built on its own\n alone:  %s\n joined: %s", label, key, wantItems[0], gotItems[i])
			}
		}
	}}
}

// xmlNode is a parsed element, for comparing bodies without the helpers under test.
type xmlNode struct {
	name     string
	start    string // canonical start tag, attributes sorted
	text     string
	children []*xmlNode
}

func (n *xmlNode) canonical() string {
	var b strings.Builder
	b.WriteString(n.start)
	b.WriteString(n.text)
	for _, c := range n.children {
		b.WriteString(c.canonical())
	}
	b.WriteString("</" + n.name + ">")
	return b.String()
}

func parseXMLTree(t testing.TB, s string) *xmlNode {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader("<root>" + s + "</root>"))
	var stack []*xmlNode
	var root *xmlNode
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
			n := &xmlNode{name: tok.Name.Local, start: fmt.Sprintf("<%s%s>", tok.Name.Local, strings.Join(attrs, ""))}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.children = append(p.children, n)
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(tok)
			}
		}
	}
	return root
}

// xPathNames returns the element names of an XPath, without predicates and namespace prefixes.
func xPathNames(xPath string) []string {
	var names []string
	depth := 0
	var cur strings.Builder
	for _, r := range strings.TrimPrefix(xPath, "/") + "/" {
		switch {
		case r == '[':
			depth++
		case r == ']':
			depth--
		case depth > 0:
		case r == '/':
			name := cur.String()
			if i := strings.Index(name, ":"); i != -1 {
				name = name[i+1:]
			}
			names = append(names, name)
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	return names
}

// splitBulkBody returns the body without the children of the element at the parent path, and
// those children, each in canonical form.
func splitBulkBody(t testing.TB, body string, parent []string) (around string, items []string) {
	t.Helper()
	root := parseXMLTree(t, body)
	n := root
	for _, name := range parent {
		var next *xmlNode
		for _, c := range n.children {
			if c.name == name {
				if next != nil {
					t.Fatalf("more than one %s in %s", name, body)
				}
				next = c
			}
		}
		if next == nil {
			return root.canonical(), nil
		}
		n = next
	}
	for _, c := range n.children {
		items = append(items, c.canonical())
	}
	n.children = nil
	return root.canonical(), items
}

func bulkBodyCases() []bulkBodyCase {
	numbered := func(format string) func(int) string {
		return func(i int) string { return fmt.Sprintf(format, i) }
	}
	return []bulkBodyCase{
		newBulkBodyCase("vlans", true, 1, func(m map[string]VLANsItems) VLANs { return VLANs{Items: m} }, strconv.Itoa),
		newBulkBodyCase("vlan_configurations", true, 1, func(m map[string]VLANConfigurationsItems) VLANConfigurations {
			return VLANConfigurations{Items: m}
		}, strconv.Itoa),
		newBulkBodyCase("wireless_ap_tags", true, 1, func(m map[string]WirelessAPTagsItems) WirelessAPTags { return WirelessAPTags{Items: m} }, numbered("aaaa.bbbb.%04x")),
		// Two element names under the same parent, interleaved by key.
		newBulkBodyCase("interface_ethernets", false, 6, func(m map[string]InterfaceEthernetsItems) InterfaceEthernets {
			return InterfaceEthernets{Items: m}
		}, func(i int) string {
			if i%2 == 0 {
				return fmt.Sprintf("TenGigabitEthernet;1/1/%d", i)
			}
			return fmt.Sprintf("GigabitEthernet;1/0/%d", i)
		}),
		newBulkBodyCase("vrfs", false, 3, func(m map[string]VRFsItems) VRFs { return VRFs{Items: m} }, numbered("VRF%d")),
		newBulkBodyCase("static_routes", false, 1, func(m map[string]StaticRoutesItems) StaticRoutes { return StaticRoutes{Items: m} }, numbered("10.%d.0.0;255.255.0.0")),
		newBulkBodyCase("static_routes_vrfs", false, 1, func(m map[string]StaticRoutesVRFsItems) StaticRoutesVRFs {
			return StaticRoutesVRFs{Items: m}
		}, numbered("VRF%d")),
		newBulkBodyCase("interface_loopbacks", false, 3, func(m map[string]InterfaceLoopbacksItems) InterfaceLoopbacks {
			return InterfaceLoopbacks{Items: m}
		}, strconv.Itoa),
		newBulkBodyCase("interface_bdis", false, 1, func(m map[string]InterfaceBDIsItems) InterfaceBDIs { return InterfaceBDIs{Items: m} }, strconv.Itoa),
		newBulkBodyCase("interface_port_channels", false, 6, func(m map[string]InterfacePortChannelsItems) InterfacePortChannels {
			return InterfacePortChannels{Items: m}
		}, strconv.Itoa),
		newBulkBodyCase("interface_port_channel_subinterfaces", false, 3, func(m map[string]InterfacePortChannelSubinterfacesItems) InterfacePortChannelSubinterfaces {
			return InterfacePortChannelSubinterfaces{Items: m}
		}, numbered("10.%d")),
		newBulkBodyCase("interface_tunnels", false, 3, func(m map[string]InterfaceTunnelsItems) InterfaceTunnels { return InterfaceTunnels{Items: m} }, strconv.Itoa),
		newBulkBodyCase("interface_vlans", false, 3, func(m map[string]InterfaceVLANsItems) InterfaceVLANs { return InterfaceVLANs{Items: m} }, strconv.Itoa),
	}
}

func TestBulkToBodyXML_MatchesItemsBuiltAlone(t *testing.T) {
	for _, c := range bulkBodyCases() {
		for _, stride := range []int{1, 3, 6} {
			if stride < c.minStride || (stride == 6 && c.minStride < 6) {
				continue
			}
			for _, n := range []int{0, 1, 2, 3, 5} {
				for _, withConfig := range []bool{true, false} {
					c.run(t, n, stride, withConfig)
				}
			}
		}
	}
}

// At 4094 VLANs, the most a switch has, the body holds every VLAN once, in key order, and is built
// in well under a second. Building it into one shared body took minutes.
func TestBulkToBodyXML_VLANs_AtScale(t *testing.T) {
	ctx := context.Background()
	const n = 4094
	data := VLANs{Items: map[string]VLANsItems{}}
	for i := 1; i <= n; i++ {
		data.Items[strconv.Itoa(i)] = VLANsItems{Name: types.StringValue(fmt.Sprintf("VLAN%d", i))}
	}
	start := time.Now()
	body := data.toBodyXML(ctx, data)
	elapsed := time.Since(start)
	if got := strings.Count(body, "<vlan-list"); got != n {
		t.Fatalf("got %d vlan-list entries, want %d", got, n)
	}
	last := -1
	for _, key := range data.itemKeys() {
		idx := strings.Index(body, fmt.Sprintf("<id>%s</id><name>VLAN%s</name>", key, key))
		if idx <= last {
			t.Fatalf("VLAN %s missing or out of order", key)
		}
		last = idx
	}
	if elapsed > 5*time.Second {
		t.Errorf("toBodyXML took %v for %d VLANs", elapsed, n)
	}
	t.Logf("toBodyXML: %d VLANs in %v", n, elapsed)
}
