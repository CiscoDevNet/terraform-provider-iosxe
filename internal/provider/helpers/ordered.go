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
	"encoding/xml"
	"fmt"
	"sort"
	"strings"

	"github.com/netascode/go-netconf"
	"github.com/netascode/xmldot"
)

// Helpers for list attributes with the "ordered" definition option, which
// map to YANG lists that are "ordered-by user". IOS-XE evaluates the entries
// of such a list in the order they were added, so the provider has to read
// that order back and be able to change it.

// ListKeyOrderXML returns the position of every entry of list (a GetFromXPath
// result for the list itself) in the order the device returned them, keyed
// like CollectListItemsXMLNormalized (normalize may be nil).
func ListKeyOrderXML(list xmldot.Result, keyNames []string, normalize []func(string) string) map[string]int {
	order := make(map[string]int)
	i := 0
	list.ForEach(func(_ int, match xmldot.Result) bool {
		keyParts := make([]string, len(keyNames))
		for k, kn := range keyNames {
			keyParts[k] = match.Get(removeNamespacePrefix(kn)).String()
		}
		key := NormalizedCompositeKey(normalize, keyParts...)
		if _, ok := order[key]; !ok {
			order[key] = i
			i++
		}
		return true
	})
	return order
}

// SortByDeviceOrder reorders items, in place, into the order given by order
// (from ListKeyOrderXML). Items whose key is not in order (not on the device)
// keep their relative order and move after the ones that are.
func SortByDeviceOrder[T any](items []T, key func(T) string, order map[string]int) {
	sort.SliceStable(items, func(a, b int) bool {
		pa, okA := order[key(items[a])]
		pb, okB := order[key(items[b])]
		switch {
		case okA && okB:
			return pa < pb
		default:
			return okA && !okB
		}
	})
}

// OrderedReAddKeys works out how to bring the device order of a list in line with the plan.
// planKeys and stateKeys are the entry keys in plan order and in state (device) order. It
// returns the keys that have to be deleted before the planned entries are sent again, and
// whether the first planned entry, which is not on the device yet, has to be added before
// that delete. Both are empty when no entry has to move.
//
// IOS-XE appends entries that are added to an ordered-by user list and keeps existing
// entries where they are, whatever their position in the request. The planned entries that
// lead the plan and are already on the device in that relative order can stay; every other
// planned entry that is on the device is deleted and re-added by the normal update, which
// then appends them in plan order. Entries that are only added at the end, and entries that
// are removed, need nothing extra.
//
// The delete never leaves the list empty, which IOS-XE refuses for some lists (for example
// an AS path access list): at least the first planned entry stays. When that entry is new,
// it is added first (addFirst), so it is the entry that stays.
func OrderedReAddKeys(planKeys, stateKeys []string) (reAdd []string, addFirst bool) {
	pos := make(map[string]int, len(stateKeys))
	for i, k := range stateKeys {
		pos[k] = i
	}
	kept, last := 0, -1
	if len(planKeys) > 0 {
		if _, ok := pos[planKeys[0]]; !ok {
			// the new first entry is appended, after everything that is on the device
			addFirst, kept, last = true, 1, len(stateKeys)
		}
	}
	for kept < len(planKeys) {
		p, ok := pos[planKeys[kept]]
		if !ok || p < last {
			break
		}
		last = p
		kept++
	}
	for _, k := range planKeys[kept:] {
		if _, ok := pos[k]; ok {
			reAdd = append(reAdd, k)
		}
	}
	if len(reAdd) == 0 {
		return nil, false
	}
	return reAdd, addFirst
}

// LeafListNeedsMove reports whether the values of an ordered-by user leaf-list are on the device
// in another order than planned once the normal update has run. stateValues are the values in
// device order before the update. IOS-XE keeps the values that stay where they are and appends
// the added ones in the order they are sent (plan order), so only that resulting order is
// compared with the plan.
func LeafListNeedsMove(planValues, stateValues []string) bool {
	planned := make(map[string]bool, len(planValues))
	for _, v := range planValues {
		planned[v] = true
	}
	onDevice := make(map[string]bool, len(stateValues))
	after := make([]string, 0, len(planValues))
	for _, v := range stateValues {
		if planned[v] && !onDevice[v] {
			after = append(after, v)
		}
		onDevice[v] = true
	}
	for _, v := range planValues {
		if !onDevice[v] {
			after = append(after, v)
			onDevice[v] = true
		}
	}
	if len(after) != len(planValues) {
		return true
	}
	for i := range after {
		if after[i] != planValues[i] {
			return true
		}
	}
	return false
}

// leafListInsertXML returns the leaf-list values as elements that move each value into plan
// order with yang:insert (RFC 7950): the first value first, every other one after the value
// before it. All values must already be on the device: IOS-XE honours yang:insert for values
// it has, and appends a new value whatever its yang:insert, while NETCONF then reports the
// requested position (IOS-XE 17.15.1a and 17.18.3a).
func leafListInsertXML(element string, values []string) string {
	name, attrs := element, ""
	if i := strings.Index(element, ":"); i != -1 {
		name = element[i+1:]
		attrs = ` xmlns="` + namespaceForPrefix(element[:i]) + `"`
	}
	var b strings.Builder
	for i, v := range values {
		b.WriteString("<" + name + attrs + ` xmlns:yang="urn:ietf:params:xml:ns:yang:1"`)
		if i == 0 {
			b.WriteString(` yang:insert="first">`)
		} else {
			b.WriteString(` yang:insert="after" yang:value="`)
			xml.EscapeText(&b, []byte(values[i-1]))
			b.WriteString(`">`)
		}
		xml.EscapeText(&b, []byte(v))
		b.WriteString("</" + name + ">")
	}
	return b.String()
}

// LeafListMoveXML returns an edit that moves the values of the ordered-by user leaf-list at
// xPath (an absolute path to the leaf-list, with the key predicates of its parent list entry)
// into the order of values, or "" if there are no values. See leafListInsertXML for the
// conditions. Every call builds its own body: SetRawFromXPath does not tell entries of a list
// apart by their keys when the body already has one, so the moves of two entries must not
// share a body.
func LeafListMoveXML(xPath string, values []string) string {
	if len(values) == 0 {
		return ""
	}
	xPath = strings.TrimSuffix(xPath, "/")
	i := strings.LastIndex(xPath, "/")
	if i <= 0 {
		return ""
	}
	return SetRawFromXPath(netconf.Body{}, xPath[:i], leafListInsertXML(xPath[i+1:], values)).Res()
}

// XPathPredicate returns the predicate [key='value'] that selects a list entry by one key. The
// value is quoted with double quotes if it contains a single quote. XPath 1.0 has no escape
// for a value that contains both, and the predicate parser does not support concat(), so that
// is an error.
func XPathPredicate(key, value string) (string, error) {
	single, double := strings.Contains(value, "'"), strings.Contains(value, `"`)
	switch {
	case single && double:
		return "", fmt.Errorf("the value %q of key %q contains both single and double quotes, which cannot be quoted in an XPath predicate", value, key)
	case single:
		return "[" + key + `="` + value + `"]`, nil
	default:
		return "[" + key + "='" + value + "']", nil
	}
}
