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

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// netconfTrailingWhitespaceTrimModifier implements the plan modifier for trimming trailing whitespace
type netconfTrailingWhitespaceTrimModifier struct{}

// UseNetconfTrailingWhitespaceTrimming returns a plan modifier that prevents drift caused by
// trailing whitespace differences in NETCONF responses.
//
// IOS-XE NETCONF responses often include trailing whitespace on each line of multi-line
// strings (like banners). This whitespace differs from the original configuration,
// causing Terraform to detect false drift on subsequent plan/apply cycles.
//
// This plan modifier normalizes both the config value and state value by trimming
// trailing whitespace from each line before comparison. If the normalized values
// match, the state value is preserved to prevent unnecessary drift.
//
// Usage in schema:
//
//	"banner": schema.StringAttribute{
//	    PlanModifiers: []planmodifier.String{
//	        helpers.UseNetconfTrailingWhitespaceTrimming(),
//	    },
//	},
func UseNetconfTrailingWhitespaceTrimming() planmodifier.String {
	return netconfTrailingWhitespaceTrimModifier{}
}

// Description returns a human-readable description of the plan modifier.
func (m netconfTrailingWhitespaceTrimModifier) Description(_ context.Context) string {
	return "Normalizes trailing whitespace differences in NETCONF responses to prevent drift."
}

// MarkdownDescription returns a markdown description of the plan modifier.
func (m netconfTrailingWhitespaceTrimModifier) MarkdownDescription(_ context.Context) string {
	return "Normalizes trailing whitespace differences in NETCONF responses to prevent drift."
}

// PlanModifyString implements the plan modification logic.
func (m netconfTrailingWhitespaceTrimModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// When attribute is not configured, explicitly set to null so that
	// Computed attributes don't remain "unknown" after apply.
	if req.ConfigValue.IsNull() {
		resp.PlanValue = types.StringNull()
		return
	}
	if req.ConfigValue.IsUnknown() {
		return
	}

	// Do nothing on CREATE (no prior state). Terraform Core requires plan == config
	// for Optional+Computed attributes when no prior state exists. The first apply
	// will store the raw config value; subsequent reads will normalize from the device,
	// and the drift-prevention logic below will handle idempotency.
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	// Normalize both values by trimming leading/trailing whitespace from each line.
	// IOS-XE strips this whitespace on the round-trip regardless of protocol.
	configNormalized := TrimNetconfTrailingWhitespace(req.ConfigValue.ValueString())
	stateNormalized := TrimNetconfTrailingWhitespace(req.StateValue.ValueString())

	// If normalized values match, use the state value to prevent drift
	if configNormalized == stateNormalized {
		resp.PlanValue = req.StateValue
		return
	}

	// Values are genuinely different (real config change or drift recovery).
	// Return the raw config value so Terraform's plan validation passes —
	// it requires planned value == config value when changing.
	resp.PlanValue = req.ConfigValue
}

// asnNormalizationModifier implements a plan modifier that normalizes BGP AS numbers
// to prevent false drift caused by asdot vs asplain notation differences.
type asnNormalizationModifier struct{}

// UseAsnNormalization returns a plan modifier that prevents drift caused by
// BGP AS number notation differences (asdot vs asplain).
//
// When a device has `bgp asnotation dot` configured, NETCONF returns ASNs in
// asdot format (e.g., "64111.56369") rather than asplain (e.g., "4201634865").
// This plan modifier normalizes both values to asplain before comparison,
// preventing unnecessary drift or ForceNew replacement.
func UseAsnNormalization() planmodifier.String {
	return asnNormalizationModifier{}
}

func (m asnNormalizationModifier) Description(_ context.Context) string {
	return "Normalizes BGP AS number representations (asdot vs asplain) to prevent drift."
}

func (m asnNormalizationModifier) MarkdownDescription(_ context.Context) string {
	return "Normalizes BGP AS number representations (asdot vs asplain) to prevent drift."
}

func (m asnNormalizationModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.ConfigValue.IsNull() {
		resp.PlanValue = types.StringNull()
		return
	}
	if req.ConfigValue.IsUnknown() {
		return
	}

	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	configNormalized := NormalizeASN(req.ConfigValue.ValueString())
	stateNormalized := NormalizeASN(req.StateValue.ValueString())

	if configNormalized == stateNormalized {
		resp.PlanValue = req.StateValue
		return
	}

	resp.PlanValue = req.ConfigValue
}

// normalizationModifier implements a plan modifier that compares the configured and the state
// value in canonical form, to prevent false drift when the device stores a value in another form
// than the one configured (for example in another case).
type normalizationModifier struct {
	normalize   func(string) string
	description string
}

// UseNormalization returns a plan modifier that keeps the state value when it is the same as the
// configured value after normalize, so a value the device stores in another form (for example
// lowercase) does not show a change. normalize must return its input unchanged for a value it
// cannot parse.
func UseNormalization(normalize func(string) string, description string) planmodifier.String {
	return normalizationModifier{normalize: normalize, description: description}
}

// UseIPv6Normalization returns a plan modifier that prevents drift caused by
// IPv6 address representation differences.
//
// IOS-XE may return IPv6 addresses in a different case or compression format
// than what was configured (e.g., "2001:DB8::/32" vs "2001:db8::/32").
//
// Usage in schema:
//
//	"ip": schema.StringAttribute{
//	    PlanModifiers: []planmodifier.String{
//	        helpers.UseIPv6Normalization(),
//	    },
//	},
func UseIPv6Normalization() planmodifier.String {
	return UseNormalization(NormalizeIPv6Address, "Normalizes IPv6 address representations to prevent drift from case or compression differences.")
}

// UseMACNormalization returns a plan modifier that prevents drift caused by the case of a MAC
// address. IOS-XE stores MAC addresses in lowercase (e.g., "02:00:00:5e:33:0a" for a configured
// "02:00:00:5E:33:0A").
func UseMACNormalization() planmodifier.String {
	return UseNormalization(NormalizeMACAddress, "Normalizes the case of MAC addresses to prevent drift.")
}

func (m normalizationModifier) Description(_ context.Context) string {
	return m.description
}

func (m normalizationModifier) MarkdownDescription(_ context.Context) string {
	return m.description
}

func (m normalizationModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.ConfigValue.IsNull() {
		resp.PlanValue = types.StringNull()
		return
	}
	if req.ConfigValue.IsUnknown() {
		return
	}

	// On CREATE (no prior state), pass through unchanged.
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	if m.normalize(req.ConfigValue.ValueString()) == m.normalize(req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
		return
	}

	resp.PlanValue = req.ConfigValue
}
