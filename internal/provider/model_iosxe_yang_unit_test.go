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
	"reflect"
	"testing"
)

func TestYangDataXPath(t *testing.T) {
	tests := []struct {
		path string
		rel  []string
		want string
	}{
		{"/Cisco-IOS-XE-native:native/banner/login", nil, "data/Cisco-IOS-XE-native:native/banner/login"},
		{"Cisco-IOS-XE-native:native/banner/login", nil, "data/Cisco-IOS-XE-native:native/banner/login"},
		{"/Cisco-IOS-XE-native:native/banner/login", []string{"banner"}, "data/Cisco-IOS-XE-native:native/banner/login/banner"},
		{"Cisco-IOS-XE-native:native/banner/login", []string{"banner"}, "data/Cisco-IOS-XE-native:native/banner/login/banner"},
		{"openconfig-interfaces:interfaces", []string{"interface[name='Loopback1']"}, "data/openconfig-interfaces:interfaces/interface[name='Loopback1']"},
	}
	for _, tt := range tests {
		if got := yangDataXPath(tt.path, tt.rel...); got != tt.want {
			t.Errorf("yangDataXPath(%q, %q) = %q, want %q", tt.path, tt.rel, got, tt.want)
		}
	}
}

func TestMissingYangListKeys(t *testing.T) {
	tests := []struct {
		key  string
		item map[string]string
		want []string
	}{
		{"name", map[string]string{"name": "RM1"}, nil},
		{"name", map[string]string{"description": "x"}, []string{"name"}},
		{"prefix,mask", map[string]string{"prefix": "198.51.100.0", "mask": "255.255.255.0"}, nil},
		{"prefix,mask", map[string]string{"prefix": "198.51.100.0"}, []string{"mask"}},
		{"prefix,mask", map[string]string{}, []string{"prefix", "mask"}},
	}
	for _, tt := range tests {
		if got := missingYangListKeys(tt.key, tt.item); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("missingYangListKeys(%q, %v) = %v, want %v", tt.key, tt.item, got, tt.want)
		}
	}
}
