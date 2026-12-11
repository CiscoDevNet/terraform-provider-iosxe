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
	"net"
	"strconv"
	"strings"
)

// NormalizeIPv6Address normalizes an IPv6 address or prefix to its canonical form.
// Handles both bare addresses (e.g., "2001:DB8::1") and CIDR notation (e.g., "2001:DB8::/32").
// IPv4-mapped values (e.g., "::FFFF:FFFF:FFFF") keep their IPv6 form and use the dotted
// notation IOS-XE stores ("::ffff:255.255.255.255").
// Returns IPv4 values, and any input that cannot be parsed, unchanged.
func NormalizeIPv6Address(val string) string {
	if val == "" {
		return val
	}

	// Check if the value contains a prefix length (CIDR notation)
	if addr, prefix, found := strings.Cut(val, "/"); found {
		ip, network, err := net.ParseCIDR(val)
		if err != nil {
			return val
		}
		if !strings.Contains(addr, ":") {
			// IPv4 prefix: keep the previous behavior
			if !ip.Equal(network.IP) {
				return ip.String() + "/" + prefix
			}
			return network.String()
		}
		// If the original had host bits set (e.g., "2001:db8::1/64"), preserve them
		if !ip.Equal(network.IP) {
			return formatIPv6(ip) + "/" + prefix
		}
		// Pure network prefix. For an IPv4-mapped prefix, net.ParseCIDR returns a
		// 4-byte network and a mask relative to IPv4, so add the 96 mapped bits back.
		ones, bits := network.Mask.Size()
		if bits == 8*net.IPv4len {
			ones += 8 * (net.IPv6len - net.IPv4len)
		}
		return formatIPv6(network.IP) + "/" + strconv.Itoa(ones)
	}

	// Bare address. net.ParseIP also parses IPv4, so leave values without ':' unchanged.
	if !strings.Contains(val, ":") {
		return val
	}
	ip := net.ParseIP(val)
	if ip == nil {
		return val
	}
	return formatIPv6(ip)
}

// formatIPv6 returns the canonical text of an IPv6 address. net.IP.String prints an
// IPv4-mapped address as bare IPv4, so the "::ffff:" prefix is added back.
func formatIPv6(ip net.IP) string {
	if v4 := ip.To4(); v4 != nil {
		return "::ffff:" + v4.String()
	}
	return ip.String()
}
