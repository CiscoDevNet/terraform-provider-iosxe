// Copyright © 2025 Cisco Systems, Inc. and its affiliates.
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
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNormalizeMACAddress(t *testing.T) {
	tests := map[string]string{
		"02:00:00:5E:33:0A": "02:00:00:5e:33:0a",
		"02:00:00:5e:33:0a": "02:00:00:5e:33:0a",
		"0200.005E.330A":    "0200.005e.330a",
		"":                  "",
	}
	for in, want := range tests {
		if got := NormalizeMACAddress(in); got != want {
			t.Errorf("NormalizeMACAddress(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMACNormalizationModifier(t *testing.T) {
	tests := []struct {
		name, config, state, want string
	}{
		{"same address in another case keeps state", "02:00:00:5E:33:0A", "02:00:00:5e:33:0a", "02:00:00:5e:33:0a"},
		{"genuine change plans config", "02:00:00:5E:33:0B", "02:00:00:5e:33:0a", "02:00:00:5E:33:0B"},
		{"create passes config through", "02:00:00:5E:33:0A", "", "02:00:00:5E:33:0A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := types.StringNull()
			if tt.state != "" {
				state = types.StringValue(tt.state)
			}
			req := planmodifier.StringRequest{ConfigValue: types.StringValue(tt.config), StateValue: state, PlanValue: types.StringValue(tt.config)}
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			UseMACNormalization().PlanModifyString(context.Background(), req, resp)
			if resp.PlanValue.ValueString() != tt.want {
				t.Errorf("plan = %q, want %q", resp.PlanValue.ValueString(), tt.want)
			}
		})
	}
}
