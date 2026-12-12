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
	"reflect"
	"testing"

	"github.com/netascode/xmldot"
)

func TestOrderedReAddKeys(t *testing.T) {
	cases := []struct {
		name     string
		plan     []string
		state    []string
		want     []string
		addFirst bool
	}{
		{"same order", []string{"a", "b", "c"}, []string{"a", "b", "c"}, nil, false},
		{"append at end", []string{"a", "b", "c"}, []string{"a", "b"}, nil, false},
		{"remove one", []string{"a", "c"}, []string{"a", "b", "c"}, nil, false},
		{"swap last two", []string{"a", "c", "b"}, []string{"a", "b", "c"}, []string{"b"}, false},
		{"move last to top", []string{"c", "a", "b"}, []string{"a", "b", "c"}, []string{"a", "b"}, false},
		{"move first to end", []string{"b", "c", "a"}, []string{"a", "b", "c"}, []string{"a"}, false},
		{"insert in the middle", []string{"a", "x", "b", "c"}, []string{"a", "b", "c"}, []string{"b", "c"}, false},
		{"insert at start", []string{"x", "a"}, []string{"a"}, []string{"a"}, true},
		{"new list", []string{"a", "b"}, nil, nil, false},
		{"replace all", []string{"x", "y"}, []string{"a", "b"}, nil, false},
		{"remove and reorder", []string{"c", "a"}, []string{"a", "b", "c"}, []string{"a"}, false},
		{"reverse", []string{"c", "b", "a"}, []string{"a", "b", "c"}, []string{"b", "a"}, false},
		{"unmanaged entries in state order", []string{"b", "d"}, []string{"a", "b", "c", "d"}, nil, false},
	}
	for _, c := range cases {
		got, addFirst := OrderedReAddKeys(c.plan, c.state)
		if !reflect.DeepEqual(got, c.want) || addFirst != c.addFirst {
			t.Errorf("%s: OrderedReAddKeys(%v, %v) = %v, %v, want %v, %v", c.name, c.plan, c.state, got, addFirst, c.want, c.addFirst)
		}
	}
}

func TestSortByDeviceOrder(t *testing.T) {
	items := []string{"a", "missing1", "b", "c", "missing2"}
	order := map[string]int{"c": 0, "a": 1, "b": 2}
	SortByDeviceOrder(items, func(s string) string { return s }, order)
	want := []string{"c", "a", "b", "missing1", "missing2"}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("SortByDeviceOrder = %v, want %v", items, want)
	}
}

func TestListKeyOrderXML(t *testing.T) {
	xml := `<data><l><k>c</k><v>1</v></l><l><k>a</k><v>2</v></l><l><k>b</k><v>3</v></l></data>`
	res := GetFromXPath(xmldot.Get(xml, "data"), "l")
	got := ListKeyOrderXML(res, []string{"k"}, nil)
	want := map[string]int{"c": 0, "a": 1, "b": 2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListKeyOrderXML = %v, want %v", got, want)
	}
}
