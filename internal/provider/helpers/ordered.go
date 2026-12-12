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
	"sort"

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
