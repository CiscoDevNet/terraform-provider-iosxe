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
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// IOS-XE refuses `no midcall-signaling passthru` in the same edit-config as
// `no allow-connections sip to sip`, so sip_midcall_signaling_passthru is
// delete_first: its removal goes in an edit-config of its own, before the rest.

const midcallRemove = `<midcall-signaling><passthru operation="remove"></passthru></midcall-signaling>`

func voiceServiceVoIPWithMidcall(midcall types.Bool) VoiceServiceVoIP {
	return VoiceServiceVoIP{
		ModeBorderElement:           types.BoolValue(true),
		AllowConnectionsSipToSip:    types.BoolValue(true),
		SipMidcallSignalingPassthru: midcall,
	}
}

func TestVoiceServiceVoIPDeleteFirstPathsXML(t *testing.T) {
	ctx := context.Background()

	state := voiceServiceVoIPWithMidcall(types.BoolValue(true))
	first := state.addDeleteFirstPathsXML(ctx, "")
	if !strings.Contains(first, midcallRemove) {
		t.Errorf("first edit-config does not remove midcall passthru: %s", first)
	}
	if strings.Contains(first, "allow-connections") || strings.Contains(first, "border-element") {
		t.Errorf("first edit-config removes more than midcall passthru: %s", first)
	}
	if rest := state.addDeletePathsXML(ctx, ""); !strings.Contains(rest, "allow-connections") {
		t.Errorf("main edit-config does not remove allow-connections: %s", rest)
	}

	state = voiceServiceVoIPWithMidcall(types.BoolNull())
	if first := state.addDeleteFirstPathsXML(ctx, ""); first != "" {
		t.Errorf("midcall passthru not in state, want no first edit-config, got: %s", first)
	}

	// A presence container set to false is not on the device, so there is nothing to remove first.
	state = voiceServiceVoIPWithMidcall(types.BoolValue(false))
	if first := state.addDeleteFirstPathsXML(ctx, ""); first != "" {
		t.Errorf("midcall passthru false in state, want no first edit-config, got: %s", first)
	}
}

func TestVoiceServiceVoIPDeletedFirstItemsXML(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		state, plan types.Bool
		want        bool
	}{
		{"dropped from the plan", types.BoolValue(true), types.BoolNull(), true},
		{"turned off", types.BoolValue(true), types.BoolValue(false), true},
		{"kept", types.BoolValue(true), types.BoolValue(true), false},
		{"turned on", types.BoolNull(), types.BoolValue(true), false},
		{"already off", types.BoolValue(false), types.BoolNull(), false},
		{"never set", types.BoolNull(), types.BoolNull(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := voiceServiceVoIPWithMidcall(tt.state)
			plan := voiceServiceVoIPWithMidcall(tt.plan)
			plan.AllowConnectionsSipToSip = types.BoolNull()
			first := plan.addDeletedFirstItemsXML(ctx, state, "")
			if got := strings.Contains(first, midcallRemove); got != tt.want {
				t.Errorf("first edit-config removes midcall passthru = %v, want %v: %s", got, tt.want, first)
			}
			if !tt.want && first != "" {
				t.Errorf("want no first edit-config, got: %s", first)
			}
			if strings.Contains(first, "allow-connections") {
				t.Errorf("first edit-config removes allow-connections, which belongs in the main edit-config: %s", first)
			}
		})
	}
}
