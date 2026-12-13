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

// Hand-written acceptance test for adding and removing multiple items of the iosxe_vlans bulk
// resource (not generated).

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testVLANsResource = "iosxe_vlans.test"
	testVLANsID1      = "3101"
	testVLANsID2      = "3102"
	testVLANsID3      = "3103"
	testVLANsIDOOB    = "3199"
)

// testAccIosxeVLANsUnmanagedConfig creates a VLAN outside of iosxe_vlans, standing in for a VLAN
// configured out of band.
func testAccIosxeVLANsUnmanagedConfig() string {
	return fmt.Sprintf(`
resource "iosxe_yang" "unmanaged" {
  path = "/Cisco-IOS-XE-native:native/vlan/Cisco-IOS-XE-vlan:vlan-list[id=%s]"
  attributes = {
    id   = "%s"
    name = "UNMANAGED"
  }
}
`, testVLANsIDOOB, testVLANsIDOOB)
}

func testAccIosxeVLANsBulkConfig(items string) string {
	return testAccIosxeVLANsUnmanagedConfig() + fmt.Sprintf(`
resource "iosxe_vlans" "test" {
  items = {
%s
  }
  depends_on = [iosxe_yang.unmanaged]
}
`, items)
}

const testVLANsItemsInitial = `
    "3101" = {
      name = "BULK-1"
    }
    "3102" = {
      name = "BULK-2"
    }
`

// VLAN 3103 added, VLAN 3101 renamed.
const testVLANsItemsAdded = `
    "3101" = {
      name = "BULK-1-RENAMED"
    }
    "3102" = {
      name = "BULK-2"
    }
    "3103" = {
      name = "BULK-3"
    }
`

// VLAN 3102 removed, name removed from VLAN 3101.
const testVLANsItemsRemoved = `
    "3101" = {
    }
    "3103" = {
      name = "BULK-3"
    }
`

func TestAccIosxeVLANsBulk(t *testing.T) {
	if os.Getenv("C9000V") == "" {
		t.Skip("skipping test, set environment variable C9000V")
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckVLANsDestroyed(testVLANsID1, testVLANsID2, testVLANsID3, testVLANsIDOOB),
		Steps: []resource.TestStep{
			// Create two items in one apply, next to a VLAN managed outside the bulk resource.
			{
				Config: testAccIosxeVLANsBulkConfig(testVLANsItemsInitial),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testVLANsResource, "items.%", "2"),
					resource.TestCheckResourceAttr(testVLANsResource, "items."+testVLANsID1+".name", "BULK-1"),
					resource.TestCheckResourceAttr(testVLANsResource, "items."+testVLANsID2+".name", "BULK-2"),
					resource.TestCheckNoResourceAttr(testVLANsResource, "items."+testVLANsIDOOB+".name"),
					testAccCheckVLANName(testVLANsID1, "BULK-1"),
					testAccCheckVLANName(testVLANsID2, "BULK-2"),
				),
			},
			// The unmanaged VLAN causes no drift.
			{
				Config:   testAccIosxeVLANsBulkConfig(testVLANsItemsInitial),
				PlanOnly: true,
			},
			// Add one item and change an attribute of another item in place.
			{
				Config: testAccIosxeVLANsBulkConfig(testVLANsItemsAdded),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testVLANsResource, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("iosxe_yang.unmanaged", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testVLANsResource, "items.%", "3"),
					resource.TestCheckResourceAttr(testVLANsResource, "items."+testVLANsID1+".name", "BULK-1-RENAMED"),
					resource.TestCheckResourceAttr(testVLANsResource, "items."+testVLANsID3+".name", "BULK-3"),
					testAccCheckVLANName(testVLANsID1, "BULK-1-RENAMED"),
					testAccCheckVLANName(testVLANsID2, "BULK-2"),
					testAccCheckVLANName(testVLANsID3, "BULK-3"),
				),
			},
			{
				Config:   testAccIosxeVLANsBulkConfig(testVLANsItemsAdded),
				PlanOnly: true,
			},
			// Remove one item and one attribute of another item; the unmanaged VLAN is untouched.
			{
				Config: testAccIosxeVLANsBulkConfig(testVLANsItemsRemoved),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testVLANsResource, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("iosxe_yang.unmanaged", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testVLANsResource, "items.%", "2"),
					resource.TestCheckNoResourceAttr(testVLANsResource, "items."+testVLANsID1+".name"),
					resource.TestCheckResourceAttr(testVLANsResource, "items."+testVLANsID3+".name", "BULK-3"),
					testAccCheckVLANsDestroyed(testVLANsID2),
					testAccCheckVLANName(testVLANsID1, ""),
					testAccCheckVLANName(testVLANsID3, "BULK-3"),
					testAccCheckVLANName(testVLANsIDOOB, "UNMANAGED"),
				),
			},
			// The reduced configuration is stable.
			{
				Config:   testAccIosxeVLANsBulkConfig(testVLANsItemsRemoved),
				PlanOnly: true,
			},
			// Import reads every VLAN below vlan-list, including the unmanaged one.
			{
				ResourceName:      testVLANsResource,
				ImportState:       true,
				ImportStateIdFunc: func(*terraform.State) (string, error) { return "", nil },
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					for _, id := range []string{testVLANsID1, testVLANsID3, testVLANsIDOOB} {
						found := false
						for key := range states[0].Attributes {
							if strings.HasPrefix(key, "items."+id+".") {
								found = true
								break
							}
						}
						if !found {
							return fmt.Errorf("imported state is missing item %s", id)
						}
					}
					return nil
				},
			},
			// Destroy only the bulk resource: the unmanaged VLAN survives.
			{
				Config: testAccIosxeVLANsUnmanagedConfig(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVLANsDestroyed(testVLANsID1, testVLANsID3),
					testAccCheckVLANName(testVLANsIDOOB, "UNMANAGED"),
				),
			},
		},
	})
}

// testAccVLANGet returns whether the VLAN exists on the device and its name ("" if unset).
func testAccVLANGet(id string) (bool, string, error) {
	r, err := testAccWirelessAPCfgGet(fmt.Sprintf("/Cisco-IOS-XE-native:native/vlan/Cisco-IOS-XE-vlan:vlan-list[id=%s]", id))
	if err != nil || !r.Exists() {
		return false, "", err
	}
	return true, r.Get("name").String(), nil
}

// testAccCheckVLANName verifies that the VLAN exists on the device with the given name; an empty
// name means the name leaf must be absent.
func testAccCheckVLANName(id, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		exists, got, err := testAccVLANGet(id)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("vlan %s does not exist on the device", id)
		}
		if got != name {
			return fmt.Errorf("vlan %s has name %q on the device, expected %q", id, got, name)
		}
		return nil
	}
}

func testAccCheckVLANsDestroyed(ids ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, id := range ids {
			exists, _, err := testAccVLANGet(id)
			if err != nil {
				return err
			}
			if exists {
				return fmt.Errorf("vlan %s still exists on the device", id)
			}
		}
		return nil
	}
}
