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

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccIosxeVoiceServiceVoIPMidcall covers the two removals IOS-XE refuses in one
// edit-config: `no midcall-signaling passthru` and `no allow-connections sip to sip`.
// Step 3 drops both in one apply (update) and the post-test destroy removes both
// again (delete). midcall passthru is added in its own apply after sip-to-sip,
// because setting both in one apply crashed IOSd on 17.15.1a.
func TestAccIosxeVoiceServiceVoIPMidcall(t *testing.T) {
	if os.Getenv("C8000V") == "" {
		t.Skip("skipping test, set environment variable C8000V")
	}
	const name = "iosxe_voice_service_voip.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccIosxeVoiceServiceVoIPMidcallConfig(false),
				Check:  resource.TestCheckResourceAttr(name, "allow_connections_sip_to_sip", "true"),
			},
			{
				Config: testAccIosxeVoiceServiceVoIPMidcallConfig(true),
				Check:  resource.TestCheckResourceAttr(name, "sip_midcall_signaling_passthru", "true"),
			},
			{
				Config: `resource "iosxe_voice_service_voip" "test" {}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "allow_connections_sip_to_sip"),
					resource.TestCheckNoResourceAttr(name, "sip_midcall_signaling_passthru"),
				),
			},
			{
				Config: testAccIosxeVoiceServiceVoIPMidcallConfig(false),
			},
			{
				Config: testAccIosxeVoiceServiceVoIPMidcallConfig(true),
				Check:  resource.TestCheckResourceAttr(name, "sip_midcall_signaling_passthru", "true"),
			},
		},
	})
}

func testAccIosxeVoiceServiceVoIPMidcallConfig(midcall bool) string {
	config := `resource "iosxe_voice_service_voip" "test" {` + "\n"
	config += `	mode_border_element = true` + "\n"
	config += `	allow_connections_sip_to_sip = true` + "\n"
	if midcall {
		config += `	sip_midcall_signaling_passthru = true` + "\n"
	}
	config += `}` + "\n"
	return config
}
