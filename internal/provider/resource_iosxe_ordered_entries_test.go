// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Entries of ordered-by user lists ("ordered" option in the definition). IOS-XE evaluates them
// in order and keeps existing entries where they are when a request lists them in another order.
// Each step changes the order, and the data source, which reads the list as the device returns
// it, must show the configured order. The plan check after each step fails if the device kept
// the previous order, because the resource reads the entries in device order.

func testAccCommunityListStandardOrderConfig(entries ...string) string {
	items := make([]string, 0, len(entries))
	for _, e := range entries {
		items = append(items, fmt.Sprintf("{ entry = %q }", e))
	}
	return testAccIosxeCommunityListStandardPrerequisitesConfig + fmt.Sprintf(`
resource "iosxe_community_list_standard" "test" {
	name       = "CLS1"
	entries    = [%s]
	depends_on = [iosxe_yang.PreReq0]
}

data "iosxe_community_list_standard" "test" {
	name       = "CLS1"
	depends_on = [iosxe_community_list_standard.test]
}
`, strings.Join(items, ", "))
}

func testAccCheckOrderedEntries(name, attribute string, values ...string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(name, "entries.#", fmt.Sprint(len(values)))}
	for i, v := range values {
		checks = append(checks, resource.TestCheckResourceAttr(name, fmt.Sprintf("entries.%d.%s", i, attribute), v))
	}
	return resource.ComposeTestCheckFunc(checks...)
}

func TestAccIosxeCommunityListStandardEntryOrder(t *testing.T) {
	steps := [][]string{
		{"permit 65000:501", "permit 65000:502", "deny 65000:503"},
		// move the last entry to the top
		{"deny 65000:503", "permit 65000:501", "permit 65000:502"},
		// add an entry in the middle
		{"deny 65000:503", "permit 65000:504", "permit 65000:501", "permit 65000:502"},
		// remove one and swap two
		{"deny 65000:503", "permit 65000:502", "permit 65000:501"},
		// add a new entry at the top
		{"permit 65000:505", "deny 65000:503", "permit 65000:502", "permit 65000:501"},
	}
	var testSteps []resource.TestStep
	for _, entries := range steps {
		testSteps = append(testSteps, resource.TestStep{
			Config: testAccCommunityListStandardOrderConfig(entries...),
			Check: resource.ComposeTestCheckFunc(
				testAccCheckOrderedEntries("iosxe_community_list_standard.test", "entry", entries...),
				testAccCheckOrderedEntries("data.iosxe_community_list_standard.test", "entry", entries...),
			),
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    testSteps,
	})
}

func testAccASPathAccessListOrderConfig(regexes ...string) string {
	items := make([]string, 0, len(regexes))
	for _, r := range regexes {
		items = append(items, fmt.Sprintf("{ action = \"permit\", regex = %q }", r))
	}
	return fmt.Sprintf(`
resource "iosxe_as_path_access_list" "test" {
	name    = 10
	entries = [%s]
}

data "iosxe_as_path_access_list" "test" {
	name       = 10
	depends_on = [iosxe_as_path_access_list.test]
}
`, strings.Join(items, ", "))
}

func TestAccIosxeASPathAccessListEntryOrder(t *testing.T) {
	steps := [][]string{
		{"^100$", "^200$", "^300$"},
		{"^300$", "^100$", "^200$"},
		{"^300$", "^400$", "^100$", "^200$"},
		// add a new entry at the top: IOS-XE refuses an AS path access list without entries
		{"^500$", "^200$", "^100$"},
	}
	testAccASPathAccessListOrderTest(t, steps)
}

// Regular expressions with bracket classes are list keys too, and must survive the delete
// predicates: add, reorder and remove them. A separate test keeps the number of quick NETCONF
// sessions per test low.
func TestAccIosxeASPathAccessListBracketEntryOrder(t *testing.T) {
	testAccASPathAccessListOrderTest(t, [][]string{
		{"^500$", "_6500[0-9]_", "^[0-9]+$"},
		{"^[0-9]+$", "_6500[0-9]_", "^500$"},
		{"_6500[0-9]_"},
	})
}

func testAccASPathAccessListOrderTest(t *testing.T, steps [][]string) {
	var testSteps []resource.TestStep
	for _, regexes := range steps {
		testSteps = append(testSteps, resource.TestStep{
			Config: testAccASPathAccessListOrderConfig(regexes...),
			Check: resource.ComposeTestCheckFunc(
				testAccCheckOrderedEntries("iosxe_as_path_access_list.test", "regex", regexes...),
				testAccCheckOrderedEntries("data.iosxe_as_path_access_list.test", "regex", regexes...),
			),
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    testSteps,
	})
}
