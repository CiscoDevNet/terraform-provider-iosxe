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

import "strings"

// NormalizeMACAddress returns the canonical form of a MAC address, as IOS-XE stores it: lowercase,
// in the separator format it was given (for example "02:00:00:5e:33:0a" or "0200.005e.330a").
// The separator format is not converted, because the YANG pattern of each leaf already restricts
// it to the one the device uses.
func NormalizeMACAddress(val string) string {
	return strings.ToLower(val)
}
