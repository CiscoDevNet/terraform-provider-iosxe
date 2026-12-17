---
subcategory: ""
page_title: "Changelog"
description: |-
    Changelog
---

# Changelog

## Unreleased

- Add `access_session_monitor`, `storm_control_action_shutdown`, `storm_control_action_trap` and the storm-control level attributes to `iosxe_interface_port_channel` and `iosxe_interface_port_channels` resources and the `iosxe_interface_port_channel` data source: `storm_control_<type>_level_rising_threshold` and `storm_control_<type>_level_falling_threshold` in percent, with `_bps_` and `_pps_` variants, for `broadcast`, `multicast`, `unicast` and `unknown_unicast`
- Fix float attributes of `iosxe_eem` and `iosxe_template` being sent with one decimal, so an EEM `maxrun` of `0.125` was sent as `0.1`, and their ranges in validators and docs being 10 to 1000 times too wide. Float attributes in nested lists and in bulk resources are now validated too
- Fix slow applies for `values` of `lists` in `iosxe_yang` with many values, as for the generated resources: building the payload grew quadratically with the number of values, so 4094 values took about 16 seconds before anything was sent to the device. It now takes a few milliseconds
- Fix slow applies for leaf-list attributes with many values. Building the payload grew quadratically with the number of values, so `vlan_lists` of `iosxe_vlan_filter` or `iosxe_vlan_group` with all 4094 VLANs took about 27 seconds on every create or update before anything was sent to the device. It now takes a few milliseconds
- Fix `set_ip_next_hop_address` of `iosxe_route_map` resource and data source losing its order: it now uses the `set/ip/next-hop/address-ordered` YANG leaf-list, which keeps the order given, as `set ip next-hop` does. It used the deprecated `set/ip/next-hop/address` leaf-list, which IOS-XE returns sorted, so more than one next hop in any other order showed a change on every plan. IOS-XE uses the first reachable next hop, so the order now applies as written. A change of order is applied too: IOS-XE keeps existing next hops where they are and appends added ones, so after the normal update the provider moves the next hops that are out of place with `yang:insert`, without removing any
- BREAKING CHANGE: Change `set_ip_global_next_hop_address`, `set_ip_default_next_hop_address` and `set_ip_default_global_next_hop_address` of `iosxe_route_map` resource and data source from lists to sets. IOS-XE sorts these next hops itself (`set ip global next-hop`, `set ip default next-hop`, `set ip default global next-hop`), so their order has no effect, and more than one next hop in another order showed a change on every plan. Configurations that set them as lists need no change; expressions that index into them do
- BREAKING CHANGE: Fix `iosxe_route_map` NETCONF/RESTCONF `unknown-element` errors on IOS-XE 17.18+ by moving four attributes off YANG leaves that are obsolete in 17.18: `match_tags` (`match/tag/tag_value` → `match/tag/tag-val`, now a set of strings), `set_tag` (`set/tag/tag-val` → `set/tag-val`, now a string), `set_ipv6_address` (`set/ipv6/address/prefix-list` → `set/ipv6/address/plist`, now a single string), and `set_ipv6_default_global_next_hop` (`set/ipv6/default/global/next-hop` → `set/ipv6/default/global/next-hop-address`, now a list of strings). The previous YANG paths are preserved as `match_tags_legacy`, `set_tag_legacy`, `set_ipv6_address_legacy`, and `set_ipv6_default_global_next_hop_legacy` for IOS-XE 17.15 and earlier
- BREAKING CHANGE: Change `match_tags`, `match_tags_legacy`, `match_as_paths`, `match_local_preferences`, `match_ip_address_access_lists`, `match_ip_address_prefix_lists`, `match_ip_next_hop_access_lists`, `match_ip_next_hop_prefix_lists`, `match_community_lists`, `match_extcommunity_lists`, `set_communities` and `set_extcomunity_rt` of `iosxe_route_map` resource and data source from lists to sets. Their order has no effect, and IOS-XE returns several of them in its own order (sorted numerically for tags, AS-path lists and local preferences, and as text for communities), so a plan with more than one value never settled. Configurations that set them as lists need no change; expressions that index into them, such as `match_tags[0]`, do
- Fix slow updates that remove many list entries. Removals were added to the payload one at a time, which grew quadratically: removing 200 of 400 entries of `iosxe_access_list_extended` took about 2.5 minutes on a Cat9kv. They are now sent in one batch, which took 13 seconds
- Document on `iosxe_voice_service_voip` that IOS-XE turns off `supplementary_service_sip_moved_temporarily`, `supplementary_service_sip_handle_replaces` and `supplementary_service_sip_refer` when `voice service voip` is configured over NETCONF and they are not set, although they are on by default
- Add `sip_midcall_signaling_passthru` attribute to `iosxe_voice_service_voip` resource and data source. IOS-XE refuses its removal in the same edit-config as `allow_connections_sip_to_sip`, so the provider removes it in an edit-config of its own first
- Fix `iosxe_yang` with a leaf-list in `lists` (`values`): create and update sent an empty edit-config, so nothing was configured, including the resource's `attributes`. A leaf-list with a single value is now also read back, and values missing on the device are shown as a change
- Fix `iosxe_yang` leaving removed configuration on the device: an update now also removes the attributes, list items, attributes of kept list items and leaf-list values that are no longer configured, and every item of a list removed from `lists`. This also applies with `delete = false`, which affects only destroy. Before, an update only merged the configured values
- Fix `iosxe_yang` reading every item of a list back as the first item when the list has more than one, which showed a change on every plan for the other items. Reading large lists is also faster: 500 items took over 2 minutes and now take a few milliseconds
- Add `delete_mode` attribute to `iosxe_prefix_list` resource. With `delete_mode = "attributes"`, destroy removes only the configured prefix-list entries and descriptions and keeps other IPv4 prefix lists on the device; the default `all` still removes the whole `ip prefix-list` configuration
- Add `delete_mode` attribute to `iosxe_ipv6_prefix_list` resource. With `delete_mode = "attributes"`, destroy removes only the configured prefix-list entries and descriptions and keeps other IPv6 prefix lists on the device; the default `all` still removes the whole `ipv6 prefix-list` configuration
- Add `iosxe_voice_service_voip` resource and data source for the global `voice service voip` CUBE/SBC block (mode border-element, allow-connections, address-hiding, media/rtcp, redirect ip2ip, gcid, emergency, HA redundancy-group, trusted IP address list, fax protocol, and the full `sip` sub-block: transport, early-offer, header/error/referto pass-through, asserted-id, srtp negotiate, local registrar, sip-profiles, etc.)
- Add `iosxe_sip_ua` resource and data source for the global `sip-ua` block (TCP/UDP/TLS transport, retry and signaling timers, connection-reuse, reason-header override, crypto signaling default and remote-addr tls-profile, digest authentication, registration credentials with password encryption type, and primary/secondary/dhcp registrar configuration)
- BREAKING CHANGE: `iosxe_community_list_standard` resource and data source now use the `ip-community-list/community-list/standard` YANG list, and `permit_entries` and `deny_entries` are replaced by an ordered `entries` list with one `entry` per line (for example `permit 65000:501 no-export`). The previous `ip/community-list/standard` list is obsolete in IOS-XE 17.15.1 and deprecated in 17.18.1, a NETCONF delete through it removed nothing, so destroying the resource left the list on the device, and it split each entry into separate permit and deny values, losing the order and the grouping of communities. IOS-XE sorts the communities of a line by numeric value, so write them in that order. Existing state upgrades without errors; set `entries` and apply once
- BREAKING CHANGE: `levels` of `iosxe_privilege` resource, and `commands` of each level, are now required. A `privilege <mode>` entry, or a level, without commands configures nothing. IOS-XE 17.18 refuses an empty mode ("Device refused one or more commands"), and accepts an empty level over NETCONF without configuring it, then refuses to delete it
- Fix deleting a list entry whose key contains brackets, for example the regular expression `_6500[0-9]_` of an `iosxe_as_path_access_list`, `iosxe_community_list_expanded` or `iosxe_large_community_list_expanded` entry. The key was cut at the first `]` in the NETCONF delete, so the delete matched nothing and removing the entry left it on the device
- Follow the device order of `entries` of `iosxe_community_list_standard`, `iosxe_community_list_expanded`, `iosxe_large_community_list_expanded` and `iosxe_as_path_access_list` resources, and apply a change of order. IOS-XE evaluates these lists top down and keeps existing entries where they are when a request lists them in another order, so a reordered list was neither shown in the plan nor applied. The provider now deletes the entries from the first one out of place and adds them again in order, in a separate edit, so the moved entries are briefly absent. With `auto_commit = false` both edits are committed together and IOS-XE may keep the previous order. The first plan after upgrading can show order differences that were already on the device
- Fix `iosxe_tacacs` after an import on IOS-XE 17.18, where the first plan replaced the server. 17.18 does not return `encryption` when the key is unencrypted (`0`), so it was missing from the imported state, and a change to `encryption` forced a replacement. Changing `encryption` is now an in-place update (the key is sent with it), and `encryption` is no longer compared after import
- Fix `iosxe_community_list_expanded` resource and data source on IOS-XE 17.18, which refused every edit (`unknown-element`). The resource used the `ip/community-list` YANG container, which IOS-XE 17.15 deprecates and 17.18 makes obsolete; it now uses `ip/ip-community-list/community-list`, which 17.15 has as well. As that YANG list requires, `name` must now contain a non-digit character (numbered lists are a separate YANG list)
- Document on `process_ids.ipv4_areas.instance` and `process_ids.ipv6_areas.instance` of `iosxe_interface_ospfv3` that IOS-XE 17.18 does not return the default instance (`64` and `0`), so setting the default shows a change on every plan, and test them with non-default values
- Fix the `iosxe_interface_tunnel` acceptance test on IOS-XE 17.18: the helper address now uses a VRF other than the interface VRF, as the YANG model intends, because 17.18 drops `vrf <name>` from `ip helper-address` when it is the interface's own VRF, and `bfd_enable` and `logging_event_link_status_enable` are tested with their non-default value `false`, because 17.18 drops the default `true` from the NETCONF datastore when it rebuilds the interface after `vrf_forwarding` is set. Document this on `helper_addresses.vrf`, and document on `arp_timeout` of `iosxe_interface_tunnel` and `iosxe_interface_loopback` that IOS-XE does not keep `arp timeout` in the running configuration of these interfaces
- Add an 8-character limit to `standby_list.authentication_word` and `standby_list.authentication_text` of `iosxe_interface_hsrp` resource, which IOS-XE enforces ("Maximum text authentication string length is 8"), and test `authentication_word`, the form that reads back unchanged, instead of `authentication_text`
- Document on `authentication_local_pre_share`, `authentication_local_rsa_sig` and `authentication_local_ecdsa_sig` of `iosxe_crypto_ikev2_profile` that only one local authentication method can be set, and test only `authentication_local_pre_share`. The test set two, which IOS-XE replaced with the last one, so the data source test's attribute delete was refused ("specified local authentication type not configured")

## 1.3.0

- BREAKING CHANGE: `groups.v3_security` of `iosxe_snmp_server` resource and data source now uses the `security-level-list-config` YANG list, and the new `groups.v3_security_context` list uses `security-level-list-context`. `v3_security.context_node` is removed; configure security levels with a context in `v3_security_context` (`security_level` and `context`). IOS-XE 17.15 deprecates the `security-level-list` YANG list the attribute used, and the device no longer returns `access-config` there, so `access_acl_name`, `access_standard_acl` and `access_ipv6_acl` showed a change on every plan
- BREAKING CHANGE: Change `console.transport_output`, `vty.transport_input` and `vty.transport_output` of `iosxe_line` resource and data source from Lists to Sets. IOS-XE stores the protocols in its own order (for example `transport output telnet ssh`), although the YANG leaf-lists are `ordered-by user`, so a list in any other order planned a change on every run
- Document on `vlan_based_auto_route_target` of `iosxe_evpn_instance` that IOS-XE refuses `false` in the same edit that adds the import and export route targets, so the route targets must be applied first and `false` set in a later apply
- Add `key_bit` attribute (`crypto ipsec transform-set <name> esp-aes 256`) to `iosxe_crypto_ipsec_transform_set` resource and data source, the key size of `esp-aes`, `esp-gcm` and `esp-gmac`. Make `esp_hmac` optional, as IOS-XE does not allow it with `esp-gcm` and `esp-gmac`
- Add `nhrp` attribute (`mpls nhrp`) to `iosxe_interface_mpls` resource and data source. IOS-XE refuses `mpls nhrp` in the same edit that adds `ip nhrp network-id`, so `mpls_nhrp` of `iosxe_interface_tunnel` cannot be set in the apply that adds `ip_nhrp_network_id`; with `iosxe_interface_mpls` depending on the tunnel, `mpls nhrp` is written in a separate edit and both apply in one run
- Correct the `iosxe_interface_tunnel` and `iosxe_interface_tunnels` resource note and document `mpls_nhrp`: `mpls nhrp` requires `ip_nhrp_network_id`, not GRE multipoint mode, `tunnel_key` is not affected, and a second apply does not help while the network ID is not on the device
- Fix removing `ip_router_isis` from `iosxe_interface_loopback`, `iosxe_interface_tunnel`, `iosxe_interface_vlan`, `iosxe_interface_port_channel` and `iosxe_interface_port_channel_subinterface` and their bulk resources. The provider deleted only the `isis/tag` leaf, and the device refused the empty `ip/router/isis` container left behind with "router isis must be configured first". It now deletes the container, as `iosxe_interface_ethernet` already does
- Document on `standby_list.authentication_text` of `iosxe_interface_hsrp` that IOS-XE stores it as `authentication_word` once it rebuilds its NETCONF datastore from the running configuration (after a `sync-from` or a `configure replace`, for example), so the next plan adds it again, and recommend `authentication_word`, which reads back unchanged
- Fix `standby_list.tracks` of `iosxe_interface_hsrp` with `shutdown` and no `decrement`, which the device refused because `decrement` defaulted to `10` and was sent as well. `decrement` no longer has a default; the device still decrements by 10 when neither is set. Document that `decrement` and `shutdown` cannot be combined
- Fix IPv6 addresses, prefixes and wildcard bits in `entries` of `iosxe_access_list_ipv6` (`source_host`, `source_prefix`, `source_address`, `source_wildcard_bits` and the `destination_` equivalents), which showed a change on every plan when configured in upper case, because IOS-XE stores host addresses, addresses and wildcard bits in lower case. They are now normalized, so a value that differs only in case or IPv6 compression shows no change. IPv4-mapped addresses (for example `::FFFF:FFFF:FFFF` or `::FFFF:0:0/96`), here and in every other attribute that normalizes IPv6 addresses, now normalize to the dotted form that IOS-XE stores (`::ffff:255.255.255.255`); they were left unnormalized, and prefixes were converted to IPv4 (`0.0.0.0/0`)
- Fix `tunnel_mode_ipsec_ipv4` of `iosxe_interface_tunnel` and `iosxe_interface_tunnels`, which made the NETCONF server of IOS-XE 17.15.1a stop responding when the attribute was removed or set to `false`, or the resource was destroyed with `delete_mode = "attributes"`. The attribute now uses the `tunnel/mode/ipsec/ipv4-mode` YANG node instead of the deprecated `tunnel/mode/ipsec/ipv4`
- Fix the example of `standby_list.mac_address` of `iosxe_interface_hsrp`, which was a reserved HSRP virtual MAC address that the device refuses, and document that it cannot be combined with `use_bia`
- Fix values of `normalize: ipv6` attributes (IPv6 addresses and prefixes) read from the device: the configured form is kept on refresh when the device returns the same address in another case or compression, and list items keyed by such an attribute are matched, so they no longer show a change on every plan
- Accept MAC addresses in either case in `identifier_types.system_mac` of `iosxe_evpn_ethernet_segment`. The device stores MAC addresses in lowercase, so an uppercase MAC showed a change on every plan
- Add `iosxe_snmp` resource and data source for the global `snmp` configuration, with the `ifindex_persist` attribute (`snmp ifmib ifindex persist`). On IOS-XE 17.15, `ifindex_persist` of `iosxe_snmp_server` (`snmp-server ifindex persist`) is accepted by the device but not stored, so it shows a change on every plan; use the new attribute instead
- Fix the upper bound of `band_select_client_rssi`, `coverage_data_rssi_threshold`, `coverage_voice_rssi_threshold` and `tx_power_v1_threshold` of `iosxe_wireless_rf_profile`, which accepted positive values
- Document on `iosxe_wireless_wlan_profile` that the C9800 CLI refuses the FT PSK and FT 802.1X AKMs with FT adaptive, which NETCONF accepts
- Add `iosxe_wireless_ap_location` resource and data source for C9800 AP locations (`ap location name`): description, policy, site and RF tags, and the APs of the location
- Add `iosxe_wireless_rrm` resource and data source for the global RRM settings of a C9800 band (`ap dot11 { 24ghz | 5ghz | 6ghz } rrm`): DCA anchor time, interval, sensitivity and maximum width, load and noise inputs, TPC mode, Coverage Hole Detection and monitor measurement interval
- Add `iosxe_wireless_rrm_group` resource and data source for the RF grouping mode of a C9800 band (`rrm group-mode`)
- Add `iosxe_wireless_media_stream` resource and data source for the global C9800 Media Stream setting (`wireless media-stream multicast-direct`)
- Add `iosxe_wireless_media_stream_group` resource and data source for C9800 Media Stream groups (`wireless media-stream group`); changing the address range of a group recreates it, because the controller does not allow it to be changed
- Add `iosxe_interface_bdis`, `iosxe_interface_loopbacks`, `iosxe_interface_port_channels`, `iosxe_interface_port_channel_subinterfaces`, `iosxe_interface_tunnels`, `iosxe_interface_vlans`, `iosxe_static_routes`, `iosxe_static_routes_vrfs`, `iosxe_vlans`, `iosxe_vlan_configurations` and `iosxe_vrfs` bulk resources
- Add `iosxe_wireless_general` resource and data source for the controller-wide C9800 settings in `general-cfg-data`: management frame protection, staggered AP upgrade, client IPv6, feature usage, network assurance, the static client exclusion list, and multicast and broadcast forwarding (`multicast`, `multicast_mode`, `multicast_group_ipv4_address`, `multicast_non_ip`, `broadcast`)
- Add `iosxe_wireless_apf` resource and data source for the controller-wide C9800 client and AP settings: RF network name, probe limit, AP load balancing, client onboarding events, management via wireless, 802.1X EAPOL timers, FRA interval, priming controller and AP tag persistency (`tag_persistency`)
- Add `iosxe_wireless_country` resource and data source for the countries a C9800 is configured for (`wireless country`)
- Add `iosxe_wireless_location` resource and data source for the C9800 NMSP settings (`nmsp enable`, `nmsp notification interval rssi rfid`)
- Add `iosxe_wireless_rogue` resource and data source for the C9800 network assurance rogue events (`wireless wps rogue network-assurance enable`)
- Add `iosxe_wireless_rfid` resource and data source for the C9800 RFID tag RSSI expiry (`location expiry tags`)
- Add `iosxe_wireless_dot11_band` resource and data source for the controller-wide 802.11 settings of a C9800 band (`ap dot11 { 24ghz | 5ghz | 6ghz }`): EDCA profile, voice admission control, Traffic Stream Metrics, DTPC, CleanAir reporting and alarms, the CleanAir channel event and channel-aware TPCv1 (`rrm_channel_cleanair_event`, `rrm_tpc_tpcv1_chan_aware`), and Media Stream admission control and multicast direct (`cac_media_stream_acm`, `cac_media_stream_max_bandwidth`, `media_stream_multicast_direct`, `media_stream_multicast_direct_admission_besteffort`, `media_stream_video_redirect`)
- Add `iosxe_wireless_rf_profile_default` resource and data source for the global 802.11 data rates, RX-SOP threshold, DCA channels, channel width, foreign AP and zero-wait DFS settings, and transmit power limits of a C9800 band (`dca_allowed_channels`, `dca_removed_channels`, `channel_foreign`, `channel_chan_width`, `channel_zero_wait_dfs`, `tx_power_max`, `tx_power_min`), stored in the controller's default RF profile; destroying it keeps the data rates as configured
- Add `method_authentication` and `method_authorization` attributes to `iosxe_wireless_mesh_profile` resource and data source
- Add `ipv6_flow_monitors_input`, `ipv6_flow_monitors_output`, `autoqos_mode`, `ipv4_dhcp_required`, `ipv4_arp_proxy`, `radius_profiling`, `accounting_interim`, `exclusionlist`, `multicast_vlan`, `service_policy_client_input` and `service_policy_client_output` attributes to `iosxe_wireless_policy_profile` resource and data source
- Add `cisco_dna_grpc`, `sensor_environments`, `preferred_mode` and `packet_capture` attributes to `iosxe_wireless_ap_join_profile` resource and data source
- Add `iosxe_wireless_ap_packet_capture_profile` resource and data source for C9800 AP packet capture profiles (`wireless profile ap packet-capture`)
- Add `high_density_rx_sop_threshold`, `high_density_rx_sop_threshold_custom`, `dca_removed_channels`, `channel_foreign`, `channel_chan_width`, `channel_zero_wait_dfs`, `channel_chan_width_minimum`, `channel_chan_width_maximum`, `channel_psc`, `dot11ax_multi_bssid_profile`, `dot11ax_6ghz_feature`, `dot11ax_bcast_probe_response_interval`, `mcs_rates`, `band_select_client_mid_rssi` and `trap_threshold_utilization` (`trap-threshold utilization`) attributes to `iosxe_wireless_rf_profile` resource and data source
- Update `rd` of `iosxe_vrf` in place instead of replacing the VRF, as IOS-XE changes, adds and removes a route distinguisher on an existing VRF over NETCONF
- Fix `iosxe_yang` resource and data source reading nothing back when `path` has no leading `/` (for example `Cisco-IOS-XE-native:native/banner/login`). The write succeeded, but every plan showed a diff
- Fix `iosxe_yang` rejecting lists with a composite key (`key = "prefix,mask"`) with "Key 'prefix,mask' is missing in list item". Each comma-separated key is now checked on its own
- Add `crypto_map` attribute (`crypto map <tag>`) to `iosxe_interface_ethernet`, `iosxe_interface_ethernets`, `iosxe_interface_tunnel`, `iosxe_interface_port_channel` and `iosxe_interface_vlan` resources and data sources. Tunnel and Port-channel interfaces accept only GDOI crypto maps
- Add `iosxe_privilege` resource and data source for `privilege <mode> level <level> <command>`, one resource per mode. IOS-XE refuses a NETCONF delete of a single command or level, so destroying the resource deletes the whole mode and any change to `levels` recreates it. Each command then returns to its default level, and the device keeps an explicit default-level line (for example `privilege exec level 1 ping`). After `terraform import`, the first plan replaces the mode unless `levels` lists every entry on the device, including the parent commands IOS-XE adds (for example `show` for `show interfaces`)
- Fix documentation links to work on both the Terraform and OpenTofu registries
- Improve documentation page titles and descriptions
- Add `iosxe_interface_vrrp` resource and data source for VRRPv3 interface-level configuration (`vrrp <group> address-family ipv4|ipv6`). One resource manages both address families of a group: IPv4 primary and secondary virtual addresses, IPv6 link-local primary address and prefixes, and per-family priority, preempt delay, advertisement timer, description, object tracking with priority decrement or shutdown, and shutdown. Setting or removing a family's primary address adds or removes that family, and destroying the resource removes the group
- Add `iosxe_fhrp` resource and data source for global FHRP version configuration (`fhrp version vrrp v3`). Destroying it returns the device to `v2`, which deletes every VRRPv3 group, so make `iosxe_interface_vrrp` resources depend on it
- Add `stub_receive_only`, `stub_static` and `stub_redistributed` attributes (`eigrp stub receive-only`, `eigrp stub static`, `eigrp stub redistributed`) to `iosxe_eigrp` and `iosxe_eigrp_vrf` resources and data sources
- Add `security_wpa_akm_dot1x_sha256`, `security_wpa_akm_owe`, `security_wpa_akm_suite_b`, `security_wpa_akm_suite_b_192`, `security_wpa_akm_sae_ext_key`, `security_wpa_akm_ft_sae_ext_key` (the AKMs that the GCMP128 and GCMP256 ciphers require), `security_wpa_wpa2`, `security_wpa`, `security_pmf`, `radio_policies`, `bss_transition`, `bss_max_idle`, `dms`, `assisted_roaming_neighbor_list`, `okc`, `chd`, `channel_scan_defer_priority_0` to `channel_scan_defer_priority_7`, `dot11ax_target_waketime`, `dot11ax_twt_broadcast_support`, `media_stream_multicast_direct`, `multicast_buffer_enable` and `multicast_buffer_value` attributes to `iosxe_wireless_wlan_profile` resource and data source
- Add `load` attribute to `iosxe_wireless_site_tag` resource and data source (`load <0-1000>` site load estimate)
- Add `iosxe_wireless_multi_bssid_profile` resource and data source for `wireless profile multi-bssid` (802.11ax and 802.11be Multi-BSSID profiles)
- Add `ip_ssh_server_algorithm_encryption`, `ip_ssh_server_algorithm_mac`, `ip_ssh_server_algorithm_kex`, and `ip_ssh_server_algorithm_authentication` attributes to `iosxe_system` resource and data source for SSH server algorithm selection (`ip ssh server algorithm ...`). Requires IOS-XE 17.16.1 or later
- Add `iosxe_wireless_mobility` resource and data source for C9800 mobility: local group name (`wireless mobility group name`), mobility MAC address, keepalive interval and count, DSCP, and the mobility group members (`wireless mobility group member`, with public IP, SSC hash and data link encryption). Destroying it returns the settings to their defaults and deletes the managed members
- Add `iosxe_wireless_ap_tag` resource and data source, and the bulk `iosxe_wireless_ap_tags` resource, for C9800 static per-AP tag assignment (`ap <mac>` with `policy-tag`, `site-tag` and `rf-tag`). `iosxe_wireless_ap_tags` is the first bulk resource outside `native`: it manages only the AP MAC addresses in `items` and leaves entries configured outside Terraform untouched
- Add `iosxe_wireless_ap_filter` resource and data source for C9800 AP filters (`ap filter name` with `ap name-regex` and `tag policy|site|rf`)
- Add `iosxe_wireless_ap_filter_priority` resource and data source for C9800 AP filter priorities (`ap filter priority <0-1023> filter-name <name>`), backed by `ap-rule-priority-cfg-entries`. Destroy removes only the managed priorities
- Add `iosxe_wireless_ap_tag_source_priority` resource and data source for the configurable C9800 AP tag source priorities 2 and 3 (`ap tag-source-priority <2-3> source <filter|ap>`). Priorities 0, 1 and 4 are fixed by the device and not exposed. Because the controller rejects any single edit that assigns one source to two priorities, swapping the two sources is applied in two edit-config operations (with a best-effort restore of the previous table if the second one fails), a duplicate priority or source is rejected at plan time, and destroy restores the factory order
- Fix malformed NETCONF for lists whose entry element and key leaf share a name when two or more entries are configured, such as `ip_hosts_vrf.hosts` in `iosxe_system` with several hosts in one VRF. The leaves after the first entry's key were emitted outside the entry, and the device rejected the edit-config with `unknown-element`

## 1.2.0

- Bump `go-netconf` dependency to v0.7.0 and `xmldot` to v0.6.0. NETCONF replies with lists longer than 1000 elements are no longer truncated, the document size limit rises from 10 MB to 100 MB, and a reply or edit-config that exceeds a limit now fails with an error instead of silently returning or sending incomplete data. `scrapligo` is back on v1.4.3, which fixes the intermittent connection errors on the first operation of a new NETCONF session that led to the v0.6.2 downgrade
- Add `iosxe_eap_profile` resource and data source for `eap profile` (description, allowed EAP methods and PKI trustpoint). `method_fast` maps to `method/fast-config`, not the obsolete `method/fast` leaf
- Add `iosxe_parameter_map_webauth_global` resource and data source for the global web authentication parameter map (`parameter-map type webauth global`) and its `virtual-ip ipv4` / `virtual-ip ipv6` addresses. Configuring it converts the device to IBNS 2.0 session management, which cannot be undone from the CLI
- Add `iosxe_voice_dspfarm_profile` resource and data source for `dspfarm profile`. Destroying it always removes the whole profile, because the mandatory `type` cannot be removed on its own.
- Add `iosxe_sccp` resource and data source for `sccp` (DSPfarm control protocol).
- Add `iosxe_voice_card` resource and data source for `voice-card`.
- Add `iosxe_voice_port` resource and data source for `voice-port`.
- Add `iosxe_voice_trunk_group` resource and data source for `voice class trunk group`.
- Add `iosxe_card` resource and data source for `card type` (NIM/module provisioning).
- Add `iosxe_controller` resource and data source for `controller` T1/E1, including T1 `tx-framing` and E1 `e1-framing` and PRI group timeslots.
- Add `iosxe_redundancy_application_group` resource and data source for `redundancy application redundancy group` (RG inter-chassis HA), including priority/failover, timers, control/data interfaces, preempt, and tracked-object decrements.
- Add RG redundancy attributes (`redundancy rii` and `redundancy group` virtual-IP) to the `iosxe_interface_ethernet` resource and data source.
- Add `iosxe_voice_register_global` resource and data source for `voice register global` (max-dn, max-pool, system message, secure security-policy).
- Add `iosxe_voice_register_pool` resource and data source for `voice register pool`, covering network device identity, call-forward (B2BUA), DTMF relay, CoR lists, and translation-profile bindings.
- Add `iosxe_voice_class_tenant` resource and data source for `voice class tenant`, including SIP registrar options (primary/secondary registrar, expires, scheme and `refresh-ratio`), registration credentials, and digest authentication. Password attributes expose the companion encryption-type (`0`/`6`/`7`) so type-6 secrets import and re-apply correctly.
- Add `iosxe_dial_peer_voice` resource and data source for `dial-peer voice`, covering session protocol/target, codec, destination pattern, VAD, SRTP, and translation-profile bindings. Destroying it always removes the whole dial-peer, because IOS-XE refuses removing a SIP dial-peer's session attributes individually.
- Add `iosxe_voice_translation_rule` resource and data source for `voice translation-rule`.
- Add `iosxe_voice_translation_profile` resource and data source for `voice translation-profile`.
- Add `iosxe_voice_class_codec` resource and data source for `voice class codec` codec preference lists
- Add `iosxe_voice_class_dpg` resource and data source for `voice class dpg` dial-peer groups
- Add `iosxe_voice_class_server_group` resource and data source for `voice class server-group` SIP server groups
- Add `iosxe_voice_class_e164_pattern_map` resource and data source for `voice class e164-pattern-map` E.164 pattern maps
- Add `iosxe_voice_class_uri` resource and data source for `voice class uri` inbound/outbound URI classification
- Add `iosxe_voice_class_media` resource and data source for `voice class media` media policies
- Add `iosxe_voice_class_stun_usage` resource and data source for `voice class stun-usage` (ICE / firewall-traversal)
- Add `iosxe_voice_class_sip_options_keepalive` resource and data source for `voice class sip-options-keepalive` dial-peer monitoring
- Add `iosxe_voice_class_sip_profiles` resource and data source for `voice class sip-profiles` SIP/SDP header normalization rules (request/response header modify, add, remove, copy)
- Add `iosxe_voice_class_sip_hdr_passthrulist` resource and data source for `voice class sip-hdr-passthrulist` pass-through header lists
- Add `iosxe_voice_class_sip_copylist` resource and data source for `voice class sip-copylist` header copy lists
- Add `iosxe_voice_class_sip_event_list` resource and data source for `voice class sip-event-list` SIP event lists
- Add `iosxe_voice_class_tls_profile` resource and data source for `voice class tls-profile` (trustpoint, cipher list, SNI, CN/SAN validation) used by CUBE SIP-TLS
- Add `iosxe_voice_class_srtp_crypto` resource and data source for `voice class srtp-crypto` cipher-suite preference lists
- Add `iosxe_voice_class_tls_cipher` resource and data source for `voice class tls-cipher` cipher lists referenced by `voice class tls-profile`
- BREAKING CHANGE: Replace `ip_nhrp_maps.nbma_ipv4` with the nested list `ip_nhrp_maps.nbma_ipv4s` (keyed on `ipv4`, matching `ip_nhrp_nhs.nbma_ipv4s`) in `iosxe_interface_tunnel` resource and data source. In YANG, `map/dest-ipv4/nbma-ipv4` is a list keyed on `nbma-ipv4`; modelling it as a single value meant changing the NBMA address left the old entry on the device (causing perpetual plan drift) and removing it failed with `invalid-value`. `nbma_ipv4s` is required on each `ip_nhrp_maps` entry because IOS-XE rejects a map without an NBMA address. Existing configurations must change `nbma_ipv4 = "X"` to `nbma_ipv4s = [{ ipv4 = "X" }]`
- Fix `iosxe_bgp_neighbor`, `iosxe_bgp_ipv6_unicast_neighbor`, and the other BGP neighbor resources when the neighbor IPv6 address is not in canonical lowercase form (e.g. `2001:DB8::1`). IOS-XE stores the key in lowercase and NETCONF key matching is case-sensitive, so import failed with "Cannot import non-existent remote object" and a created neighbor was planned for creation again on the next run. The key is now normalized in the resource path, ID, and import
- Add `pqc_mlkem512`, `pqc_mlkem768`, `pqc_mlkem1024`, and `pqc_optional` attributes to `iosxe_crypto_ikev2_proposal` resource and data source
- Add `set_pfs` attribute to `iosxe_crypto_ipsec_profile` resource and data source
- Fix BGP resources when the AS number notation differs between Terraform and the device. IOS-XE keys a BGP process by the AS in the notation it was created with, so adopting an existing asdot process without import failed with `too many /native/router/ios-bgp:bgp`, and toggling `asnotation_dot` on a managed process dropped every BGP resource from state. BGP resources now read and write under whichever notation (`1.1` or `65537`) the device stores, so both cases settle as ordinary updates
- Make `ssid` required on `iosxe_wireless_wlan_profile` and `band` required on `iosxe_wireless_rf_profile`; the C9800 rejects a WLAN profile without an SSID and an RF profile without a band
- Fix `terraform destroy` failing on the C9800's built-in wireless objects (`default-site-tag`, `default-rf-tag`, `default-policy-profile`, `default-policy-tag`, `default-ap-profile`, `default-rf-profile-6ghz` and the six pre-configured `*_Client_Density_*` RF profiles), which the controller refuses to delete. Destroying one now removes only the attributes Terraform configured, the same as the matching `no` commands, and leaves the object in place; `status` and `band` on `default-rf-profile-6ghz` are left as-is so destroy never disables it, and the read-only pre-configured RF profiles are only removed from state. Add the `builtin_objects`, `builtin_readonly_objects` and `builtin_keep` definition options that implement this
- Add `iosxe_interface_hsrp` resource and data source for HSRP (Hot Standby Router Protocol) interface-level standby configuration, including version selection, BFD, delay timers, MAC refresh, use-bia, redirect settings, and per-group configuration with virtual IPv4/IPv6 addresses, priority, preemption with delay options, hello/hold timers (seconds and milliseconds), plain text and MD5 authentication, object tracking with priority decrement or shutdown, virtual MAC address, redundancy naming, and group following
- Add `interface_name`, `interface_protocol`, and `interface_routing` attributes to `iosxe_system` resource and data source `track_objects` list for interface object tracking configuration (`track <num> interface <name> line-protocol` and `track <num> interface <name> ip routing`)
- Add `asnotation_dot` attribute to `iosxe_bgp` resource and data source for `bgp asnotation dot` configuration, enabling asdot notation for 4-byte BGP AS numbers
- Add `ip_nhrp_nhs.nbma_ipv4s`, `ip_nhrp_map_multicast_dynamic`, and `ip_nhrp_map_multicast_nbma_ipv4` attributes to `iosxe_interface_tunnel` resource and data source for NHRP NHS NBMA address and dynamic multicast map support
- Add `iosxe_wireless_system` resource and data source
- Add `iosxe_wireless_policy_profile` resource and data source for C9800 wireless policy profile configuration, including AAA override, NAC, session/idle timeouts, exclusion list timeout, VLAN assignment, ACLs, QoS service policies, static IP mobility, DHCP/HTTP TLV caching, AVC flow monitors, and mobility anchors
- Add `iosxe_wireless_policy_tag` resource and data source for C9800 wireless policy tag configuration, mapping WLAN profiles to policy profiles
- Add `iosxe_wireless_rf_tag` resource and data source for C9800 RF tags mapping 2.4 GHz, 5 GHz, and 6 GHz RF profiles
- Add `iosxe_wireless_site_tag` resource and data source
- Add `iosxe_wireless_flex_profile` resource and data source for C9800 FlexConnect profiles, including description, native VLAN, ARP caching, fallback radio shut, AP image predownload, VLAN name to VLAN ID mappings and policy ACLs. `default-flex-profile` is treated as a built-in object: destroying it removes only the configured attributes and leaves the profile in place
- Add `iosxe_wireless_mesh_profile` resource and data source for C9800 mesh profiles, including description, convergence method, multicast mode, range and security mode. `default-mesh-profile` is treated as a built-in object: destroying it removes only the configured attributes and leaves the profile in place
- Add wireless YANG model support (wlan, rf, site, flex, mesh, general, ap profiles)
- Add `iosxe_wireless_wlan_profile` resource and data source for managing C9800 WLAN profiles
- Add `iosxe_wireless_rf_profile` resource and data source
- Add `iosxe_wireless_ap_join_profile` resource and data source for C9800 AP join profiles
- Add `iosxe_crypto_gdoi` resource and data source for GET VPN GDOI group configuration (`crypto gdoi group`), including key server (server local address, rekey, SA IPsec, redundancy, PFS, G-IKEv2) and group member (client protocol gdoi/gikev2, bypass-policy, PFS, fail-close revert, recovery-check interval, registration interface, rekey encryption/hash ciphers, transform-sets, transport-encrypt-key, status active-sa track)
- Add `iosxe_crypto_map_gdoi` resource and data source for GET VPN crypto map GDOI binding (`crypto map <name> <seq> gdoi / set group <group>`)
- Add `authentication_local_rsa_sig`, `authentication_remote_rsa_sig`, `authentication_local_ecdsa_sig`, `authentication_remote_ecdsa_sig`, `pki_trustpoints`, and `match_certificate_maps` attributes to `iosxe_crypto_ikev2_profile` resource and data source for PKI certificate-based authentication support
- Add `af_interfaces` attribute to `iosxe_eigrp` and `iosxe_eigrp_vrf` resources and data sources for EIGRP named mode per-interface address-family controls (`af-interface`), including `passive_interface` and `split_horizon`
- Fix nil pointer dereference when invoking actions by setting `ActionData` in the provider `Configure` method
- Fix `iosxe_route_map` `set_communities` returning decimal community values instead of `AA:NN` notation on read, causing perpetual plan drift. The normalization added in 1.0.0 was not applied due to a code generator regression
- BREAKING CHANGE: Remove all community `_legacy` attributes (`set_communities_legacy`, `set_communities_additive_legacy`, `set_community_none_legacy`, `set_community_list_delete_legacy`, `set_community_list_standard_legacy`, `set_community_list_expanded_legacy`, `set_community_list_name_legacy`, `match_community_lists_legacy`, `match_extcommunity_lists_legacy`) from `iosxe_route_map` resource and data source. The gen-1 attributes used the `set/community/...` YANG path (obsolete since IOS-XE 17.15). The gen-2 `set_communities` and `set_communities_additive` attributes used the deprecated `community-list` YANG leaf, which cannot round-trip on 17.15 devices (writes to `community-list` but reads back under `community-list-v2`, causing perpetual drift). The `set_communities` attribute now targets the `community-list-v2` YANG leaf instead, so it requires IOS-XE 17.15 or later; attribute names are unchanged
- Add `re_originate_route_type5` attribute to `profiles` list in `iosxe_evpn` resource and data source for L2VPN EVPN profile `re-originate route-type5` configuration
- Add `stub_connected` and `stub_summary` attributes to `iosxe_eigrp` and `iosxe_eigrp_vrf` resources and data sources for EIGRP stub routing advertisement control (`eigrp stub connected summary`)
- Fix BGP resources triggering spurious destroy-recreate on import when the device uses `bgp asnotation dot` (asdot ASN format). A new `normalize_asn` plan modifier normalizes asdot and asplain representations to the same value before comparison
- Document that destroying `iosxe_eigrp` or `iosxe_eigrp_vrf` removes only the address family and leaves the `router eigrp <name>` instance on the device, since address families can share it. Their acceptance tests now remove the instance afterwards

## 1.1.1

- Bump `go-netconf` dependency to v0.6.2, reverting a transitive `scrapligo` dependency bump to v1.4.1 that caused intermittent connection errors on the first operation of a new NETCONF session against some IOS-XE devices

## 1.1.0

- Add `iosxe_interface_ethernets` bulk resource, managing all ethernet interfaces of a device through an `items` map keyed by `<type>;<name>` (e.g. `"GigabitEthernet;3"`), requiring a single NETCONF read and write operation regardless of the number of interfaces. See the [bulk resources guide](https://registry.terraform.io/providers/CiscoDevNet/iosxe/latest/docs/guides/bulk_resources) for details.
- Add `police_cir_exceed_transmit` attribute to `iosxe_policy_map` resource and data source for `police cir ... exceed-action transmit` use cases such as CoPP `class-default`
- Fix `iosxe_snmp_server` `hosts`, `vrf_hosts`, and `snmp_communities` list attributes to no longer attempt drift detection during refresh, since they are keyed in part by a write-only attribute (e.g. `community_or_user`) that can never be read back from the device; only changes made through Terraform config are applied to these lists going forward

## 1.0.0

- BREAKING CHANGE: Consolidate `iosxe_device_tracking_policy` into `iosxe_device_tracking` as a `policies` list attribute
- BREAKING CHANGE: Consolidate `iosxe_dhcp_pool` and `iosxe_ipv6_dhcp_pool` into `iosxe_dhcp` as `pools` and `ipv6_pools` list attributes
- BREAKING CHANGE: Consolidate `iosxe_evpn_profile` into `iosxe_evpn` as a `profiles` list attribute
- BREAKING CHANGE: Remove RESTCONF protocol support. The provider now exclusively uses NETCONF over SSH. Remove `protocol`, `url` provider attributes and `IOSXE_URL`, `IOSXE_PROTOCOL` environment variables from your configuration.
- BREAKING CHANGE: Remove `detector_rpc_max_sessions` attribute from `iosxe_eem` resource and data source
- BREAKING CHANGE: Drop support for IOS-XE 17.12
- Add `iosxe_interface_vrrp_v2` resource and data source for legacy VRRPv2 (RFC 3768) interface-level configuration, including primary/secondary virtual IPv4 addresses, priority, preempt delay, advertisement timers, plaintext authentication, description, object tracking with priority decrement, and shutdown
- Add `iosxe_eigrp` resource and data source for EIGRP named mode global IPv4 unicast address-family configuration (`router eigrp <name>` / `address-family ipv4 unicast autonomous-system <asn>`)
- Add `iosxe_eigrp_vrf` resource and data source for EIGRP named mode VRF IPv4 unicast address-family configuration (`router eigrp <name>` / `address-family ipv4 unicast vrf <vrf> autonomous-system <asn>`)
- Add `tunnel_key`, `tunnel_mode_gre_multipoint`, `ip_nhrp_authentication`, `ip_nhrp_network_id`, `ip_nhrp_nhs`, `ip_nhrp_maps`, `ip_nhrp_redirect`, `ip_nhrp_shortcut`, and `mpls_nhrp` attributes to `iosxe_interface_tunnel` resource and data source for DMVPN/NHRP configuration
- Add `iosxe_access_list_ipv6` resource and data source for named IPv6 access-list configuration (`ipv6 access-list`), including sequence entries, remarks, prefix/host/FQDN/object-group matching, single/range/multi-port matching, TCP flags, and ICMPv6 message types
- Add `iosxe_large_community_list_expanded` resource and data source
- Add `ip_verify_unicast_source_reachable_via`, `ip_verify_unicast_source_allow_self_ping`, and `ip_verify_unicast_source_allow_default` attributes to `iosxe_interface_ethernet`, `iosxe_interface_vlan`, `iosxe_interface_loopback`, and `iosxe_interface_port_channel` resources and data sources for uRPF (`ip verify unicast source reachable-via`) configuration
- Add `ao_keychain`, `ao_include_tcp_options`, and `ao_accept_mismatch_connections` attributes to `iosxe_bgp_neighbor` and `iosxe_bgp_peer_session_template` resources and data sources for TCP Authentication Option (TCP-AO) support
- Fix `iosxe_route_map` RESTCONF 400 error (`unknown element: description`) on IOS-XE 17.18+ by replacing the obsolete `description` leaf with the `descriptions` list structure. The old attribute is preserved as `description_legacy` for backward compatibility with IOS-XE 17.12 and earlier
- Add `service` support to `iosxe_object_group` resource and data source for service object groups including TCP, UDP, TCP-UDP port configurations with operators, ranges, source/destination combinations, protocol flags, ICMP types, and group nesting
- Add `iosxe_qos` resource and data source for global QoS configuration, including the `queue_softmax_multiplier` attribute for queue soft buffer maximum tuning on Catalyst 9000 series
- Add `iosxe_switch` resource and data source for StackWise member provisioning (`switch <number> provision <model>`)
- Add `mac_address_table_aging_time` attribute to `iosxe_system` resource and data source
- Add `password_level`, `password_type`, and `password` attributes to `iosxe_line` aux entries for line aux password configuration
- Add `power_redundancy_mode_combined`, `power_supply_autolc_shutdown`, and `power_supply_autolc_priority` attributes to `iosxe_system` resource and data source for chassis power redundancy mode and automatic linecard power management
- Add `binding_reachable_lifetime` attribute to `iosxe_device_tracking` resource and data source for configuring the default maximum time a binding entry remains in REACHABLE state (`device-tracking binding reachable-lifetime`)
- Add `default_information_originate_metric`, `default_information_originate_metric_type`, `default_information_originate_route_map`, `redistribute_static_metric`, `redistribute_static_metric_type`, `redistribute_static_route_map`, `redistribute_static_tag`, `redistribute_static_nssa_only`, `redistribute_connected_metric`, `redistribute_connected_metric_type`, `redistribute_connected_route_map`, `redistribute_connected_tag`, `redistribute_connected_nssa_only`, `redistribute_ospf`, `distribute_list_in_access_lists`, and `distribute_list_out_access_lists` attributes to `iosxe_ospf` and `iosxe_ospf_vrf` resources and data sources
- Add `voice_vlan` attribute to `iosxe_interface_switchport` resource and data source
- Add `console` attribute to `iosxe_aaa_authorization` resource and data source
- Add `iosxe_stackwise_virtual` resource and data source for global StackWise Virtual configuration (`stackwise-virtual`), including domain ID and dual-active detection PAgP trust channel-group
- Add `iosxe_interface_stackwise_virtual` resource and data source for interface-level StackWise Virtual configuration, including SVL link assignment and dual-active detection interface marking
- Fix `iosxe_aaa` resource attempting to delete the `new_model` attribute on update or destroy. IOS-XE does not permit removal of `aaa new-model` once configured (`no aaa new-model` is rejected by the device with active AAA dependents); the leaf is now marked `no_delete: true`
- Add `bpduguard_enable`, `bpduguard_disable`, `spanning_tree_portfast`, `spanning_tree_portfast_disable`, `spanning_tree_portfast_trunk`, and `spanning_tree_portfast_edge` attributes to `iosxe_interface_port_channel` resource and data source
- Fix perpetual `terraform plan` drift on `iosxe_route_map` `set_communities` where IOS-XE returns decimal integers instead of the configured `AA:NN` notation by normalizing community values on read
- Add `monitor_session` resource and data source with support for configuration of local SPAN sessions
- Fix `iosxe_banner` "Provider produced invalid plan" error when recovering from device drift (out-of-band configuration changes)
- Add `iosxe_ospfv3`, `iosxe_ospfv3_address_family_ipv4_vrf` and `iosxe_ospfv3_address_family_ipv6_vrf` resources and data sources
- Add `match_flow_cts_destination_group_tag` and `match_flow_cts_source_group_tag` to `iosxe_flow_record` resource and data source
- Add `process_ids` attribute to `iosxe_interface_ospfv3` resource and data source
- Add `ipv6_unicast_aggregate_addresses`, `ipv6_unicast_admin_distances`, `ipv6_unicast_distance_bgp_external`, `ipv6_unicast_distance_bgp_internal`, `ipv6_unicast_distance_bgp_local`, `ipv6_unicast_maximum_paths_ebgp`, `ipv6_unicast_maximum_paths_ibgp`, `ipv6_unicast_router_id_ip`, `ipv6_unicast_router_id_loopback` attributes to `iosxe_bgp_address_family_ipv6_vrf` resource and data source
- Add `ipv6_unicast_aggregate_addresses`, `ipv6_unicast_admin_distances`, `ipv6_unicast_distance_bgp_external`, `ipv6_unicast_distance_bgp_internal`, `ipv6_unicast_distance_bgp_local`, `ipv6_unicast_maximum_paths_ebgp`, `ipv6_unicast_maximum_paths_ibgp` attributes to `iosxe_bgp_address_family_ipv6` resource and data source

## 0.18.0

- BREAKING CHANGE: Rename `authenticate_using_authc_list` and `authenticate_using_authz_list` attributes of `iosxe_policy_map_event` resource and data source (targeting the deprecated `authenticate/using/aaa` container) to `authenticate_using_aaa_authc_list_legacy` and `authenticate_using_aaa_authz_list_legacy`
- Add `iosxe_ipv6_local_pool` resource and data source for IPv6 local address pool configuration (`ipv6 local pool`), including pool name, start prefix address, assigned prefix length, and pool group
- Add `iosxe_ipv6_dhcp_pool` resource and data source for IPv6 DHCP pool configuration (`ipv6 dhcp pool`), including prefix delegation (pool and per-prefix), address allocation, DNS servers, domain names, vendor-specific options with suboptions, link addresses, SNTP servers, bootfile URL, information refresh, and import options
- Add `iosxe_dhcp_pool` resource and data source for DHCP server pool configuration, including pool name, network/host settings, default routers, DNS servers, lease duration, DHCP options, next servers, domain name, bootfile, utilization marks, and VRF association. DHCP option IP addresses use `ip` (`ip-ordered`, 17.15+) and `ip_legacy` (`ip-new`, pre-17.15) attributes to handle the YANG deprecation of `ip-new` in favor of `ip-ordered`
- Add `iosxe_key_chain` resource and data source for key chain management (`key chain`), including keys with cryptographic algorithms (hmac-sha-256, hmac-sha-512, md5, etc.), key strings, accept/send lifetimes, and support for TCP AO and MACsec key chain modes
- Add `iosxe_zone_security` resource and data source for Zone-Based Firewall zone definitions (`zone security <name>`, `description`)
- Add `iosxe_zone_pair_security` resource and data source
- Add `iosxe_object_group` resource and data source with FQDN (`object-group fqdn`) and network (`object-group network`) object group support, including name, description, nested group references, host entries, network addresses, address ranges, and regex FQDN patterns
- Add `iosxe_ipv6_prefix_list` resource and data source
- Add `iosxe_parameter_map` resource and data source
- Add `authenticate_using_authc_list` and `authenticate_using_authz_list` attributes to `iosxe_policy_map_event` resource and data source for the non-deprecated AAA method list leaves (`authenticate/using/authc-list`, `authenticate/using/authz-list`)
- Add `ipv6_dhcp_servers`, `ipv6_dhcp_client_pd`, `ipv6_dhcp_client_pd_rapid_commit`, `ipv6_dhcp_relay_destinations`, `ipv6_dhcp_relay_trust`, and `ipv6_dhcp_relay_option_vpn` attributes to `iosxe_interface_ethernet`, `iosxe_interface_vlan`, `iosxe_interface_loopback`, `iosxe_interface_tunnel`, `iosxe_interface_port_channel`, and `iosxe_interface_port_channel_subinterface` resources and data sources for IPv6 DHCPv6 server binding (`ipv6 dhcp server`), client prefix-delegation (`ipv6 dhcp client pd`), and relay configuration (`ipv6 dhcp relay`)
- Add `bandwidth`, `tunnel_bandwidth_transmit`, `tunnel_bandwidth_receive`, `service_policy_input`, and `service_policy_output` attributes to `iosxe_interface_tunnel` resource and data source
- Add minimum version documentation (IOS-XE >= 17.16.1) to `passive_interface_disable_*` attributes on `iosxe_ospf` and `iosxe_ospf_vrf` resources
- Add `service_policy` attribute to `iosxe_policy_map` resource and data source for attaching a child service-policy under a policy-map class action (`service-policy <name>`)
- Add `class_type`, `policy_action`, `policy_log`, and `policy_parameter_map` attributes to `iosxe_policy_map` resource and data source for Zone-Based Firewall (ZBF) inspect policy-map class configuration
- Add `match_access_group_index_legacy` and `match_access_group_index_list` attributes to `iosxe_class_map` resource and data source for matching on numbered ACLs (`match access-group <1-199 | 1300-2699>`)
- Add `match_protocol` and `match_class_map` attributes to `iosxe_class_map` resource and data source for Zone-Based Firewall (ZBF) inspect class-map configuration
- Add `mtu` attribute to `iosxe_interface_port_channel` resource and data source
- Add `ip_mtu` attribute to `iosxe_interface_loopback`, `iosxe_interface_vlan`, `iosxe_interface_port_channel_subinterface`, and `iosxe_interface_bdi` resources and data sources
- Add `zone_member_security` attribute to `iosxe_interface_ethernet`, `iosxe_interface_loopback`, `iosxe_interface_vlan`, `iosxe_interface_tunnel`, `iosxe_interface_port_channel`, `iosxe_interface_port_channel_subinterface`, and `iosxe_interface_bdi` resources and data sources for ZBF interface zone assignment
- Add `authentication_key_chain`, `authentication_message_digest`, and `authentication_null` attributes to `iosxe_interface_ospf` resource and data source for OSPF interface authentication mode selection (key-chain, message-digest, or null)
- Add `evpn_ethernet_segments_legacy` attribute to `iosxe_interface_port_channel` resource and data source for IOS-XE 17.12 compatibility. The legacy attribute uses the pre-17.15 YANG path (`evpn/ethernet-segment`) while the existing `evpn_ethernet_segments` attribute targets the 17.15+ path (`evpn/ethernet-segment-choice`).
- Add `source_port_equal_2` through `source_port_equal_10` attributes to `iosxe_access_list_extended` resource and data source
- Add `ipv4_unicast_redistribute_connected_route_map`, `ipv4_unicast_redistribute_connected_metric`, `ipv4_unicast_redistribute_static_route_map`, and `ipv4_unicast_redistribute_static_metric` attributes to `iosxe_bgp_address_family_ipv4` resource and data source
- Add `ipv6_unicast_redistribute_connected_route_map`, `ipv6_unicast_redistribute_connected_metric`, `ipv6_unicast_redistribute_static_route_map`, and `ipv6_unicast_redistribute_static_metric` attributes to `iosxe_bgp_address_family_ipv6` resource and data source
- Add `ipv4_unicast_redistribute_connected_route_map`, `ipv4_unicast_redistribute_connected_metric`, `ipv4_unicast_redistribute_static_route_map`, and `ipv4_unicast_redistribute_static_metric` attributes to `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- Add `ipv6_unicast_redistribute_connected_route_map`, `ipv6_unicast_redistribute_connected_metric`, `ipv6_unicast_redistribute_static_route_map`, and `ipv6_unicast_redistribute_static_metric` attributes to `iosxe_bgp_address_family_ipv6_vrf` resource and data source
- Add `data_glean_log_only`, `data_glean_recovery_dhcp`, `data_glean_recovery_ndp`, `prefix_glean`, `prefix_glean_only`, `destination_glean_log_only`, `destination_glean_recovery_dhcp`, `protocol_arp`, `protocol_arp_prefix_list`, `protocol_dhcp4`, `protocol_dhcp4_prefix_list`, `protocol_dhcp6`, `protocol_dhcp6_prefix_list`, `protocol_ndp`, `protocol_ndp_prefix_list`, `tracking_enable`, `tracking_enable_reachable_lifetime_seconds`, `tracking_enable_reachable_lifetime_infinite`, `tracking_disable`, `tracking_disable_stale_lifetime`, `limit_address_count`, `security_level_glean`, `security_level_guard`, `security_level_inspect`, and `medium_type_wireless` attributes to `iosxe_device_tracking_policy` resource and data source
- Add `relay_bootp_ignore` attribute to `iosxe_dhcp` resource and data source
- Add `lifetime`, `match_address_local_interface_loopback`, and `match_address_local_interface_loopback_legacy` attributes to `iosxe_crypto_ikev2_profile` resource and data source. The `match_address_local_interface_loopback` attribute is a list targeting the 17.18+ `interface-options-local` YANG path. The `match_address_local_interface_loopback_legacy` attribute is a scalar for pre-17.18 compatibility using the deprecated `interface-options` path.
- Add `set_pfs_group`, `set_security_association_lifetime_seconds`, and `set_security_association_lifetime_seconds_legacy` attributes to `iosxe_crypto_ipsec_profile` resource and data source
- Add `v3_auth_sha2` attribute to `iosxe_snmp_server` resource and data source for SNMPv3 user SHA-2 authentication (SHA-256, SHA-384, SHA-512)
- Fix missing NETCONF namespace declaration on intermediate XML elements when `AppendFromXPath` is the first function to create a container with a namespace-prefixed path. This caused `unknown-element` errors for any leaf-list attribute under an augmented container (e.g., `set_communities` in `iosxe_route_map` under `Cisco-IOS-XE-bgp:bgp-route-map-set`) when no sibling scalar attribute was also configured.
- Fix panic in route-map (and other list-entry resources) when adding a new entry before an existing one that contains list-type match/set attributes. The `getDeletedItems` (RESTCONF) and `addDeletedItemsXML` (NETCONF) functions had swapped loop indices when comparing list element values between state and plan.

## 0.17.0

- Add `source_fqdn_group` and `destination_fqdn_group` attributes to `iosxe_access_list_extended` resource and data source
- Add `ipv4_address_dhcp` attribute to `iosxe_interface_ethernet`, `iosxe_interface_loopback`, `iosxe_interface_vlan`, `iosxe_interface_port_channel`, `iosxe_interface_port_channel_subinterface`, and `iosxe_interface_tunnel` resources and data sources
- Add `match_result_type_success` attribute to `iosxe_class_map` resource and data source
- BREAKING CHANGE: Remove the `auto_qos_voip` attribute from the `iosxe_interface_ethernet`, `iosxe_interface_port_channel`, and `iosxe_interface_port_channel_subinterface` resources and data sources. This attribute was never functional, as the corresponding YANG leaf is a choice leaf that requires selection from the existing `auto_qos_voip_cisco_phone`, `auto_qos_voip_cisco_softphone`, and `auto_qos_voip_trust` attributes.
- Fix incorrect xpaths for microsecond interval attributes (`interval_microseconds`, `interval_microseconds_both`, `interval_microseconds_min_tx`, `interval_microseconds_min_rx`, `interval_microseconds_multiplier`) in `iosxe_bfd_template_multi_hop` resource and data source. The xpaths were missing the `ms-unit` container, causing `unknown-element` errors over NETCONF.
- Add `bfd`, `dead_interval`, `hello_interval`, `mtu_ignore`, and `priority` attributes to `iosxe_interface_ospfv3` resource and data source
- Fix `iosxe_line` resource to delete individual aux line sub-attributes on destroy instead of attempting to remove the entire aux entry, which the device refuses since `line aux 0` is a permanent fixture
- Add `iosxe_bgp_bmp_server` resource and data source
- Add `ip_flow_monitors` and `ipv6_flow_monitors` attributes to `iosxe_interface_tunnel` resource and data source
- Add `iosxe_device_tracking` resource and data source
- Add `iosxe_device_tracking_policy` resource and data source
- Add `ip_flow_monitors` and `ipv6_flow_monitors` attributes to `iosxe_interface_port_channel` and `iosxe_interface_port_channel_subinterface` resources and data sources
- Fix banner whitespace normalization for both RESTCONF and NETCONF read paths, and mark banner attributes as `Computed` to prevent idempotency issues with leading/trailing whitespace
- BREAKING CHANGE: Remove `feature_name`, `feature_port_bulk`, `feature_port_onegig`, `feature_port_b_6xonegig`, and `feature_port_tengig` attributes from `iosxe_license` resource and data source. These mapped to YANG leafs with no backing CLI on any supported platform.
- Add `ip_sftp_username`, `ip_sftp_password_encryption`, and `ip_sftp_password` attributes to `iosxe_system` resource and data source
- Add static NAT support (inside and outside source static) to `iosxe_nat` resource and data source

## 0.16.0

- BREAKING CHANGE: Remove `wait_start_*` attributes from `iosxe_aaa_accounting` resource and data source (`connections` and `execs` blocks). IOS-XE silently converts `wait-start` to `start-stop` on all supported versions, causing Terraform idempotency issues. Use the equivalent `start_stop_*` attributes instead.
- Expose attributes with sensitive values also as write-only attributes
- Fix issue with NETCONF sibling element handling when removing multiple elements from YANG lists (e.g., removing multiple VLAN priorities or helper addresses)
- Mark `trunk_allowed_vlans_add`, `trunk_allowed_vlans_except`, and `trunk_allowed_vlans_remove` attributes of `iosxe_interface_switchport` resource as write-only to avoid drift detection
- BREAKING CHANGE: Rename `authentication_meticulous_sha_1keychain` to `authentication_meticulous_sha_1_keychain` in `iosxe_bfd_template_multi_hop` resource and data source
- Fix incorrect xpath for `authentication_meticulous_sha_1_keychain` attribute in `iosxe_bfd_template_multi_hop` resource and data source
- Fix `iosxe_spanning_tree` resource to not remove VLANs from STP when VLANs are removed from resource configuration
- Add `disabled_vlans` attribute to `iosxe_spanning_tree` resource and data source for explicitly disabling STP on specific VLANs
- Fix `iosxe_interface_ethernet` resource to delete ISIS container on destroy instead of only the tag leaf
- Add `police_target_bitrate_exceed_drop`, `police_cir`, `police_bc`, `police_be`, `police_pir`, `police_pir_be`, `police_cir_conform_transmit`, `police_cir_exceed_drop`, `police_rate_percent`, `queue_buffers_ratio`, and `set_dscp` attributes to `iosxe_policy_map` resource and data source
- Fix idempotency issue with multi-line banners over NETCONF caused by trailing whitespace differences

## 0.15.0

- BREAKING CHANGE: Change default protocol from RESTCONF to NETCONF. Existing users can set `protocol = "restconf"` to maintain current behavior. See [migration guide](https://registry.terraform.io/providers/CiscoDevNet/iosxe/latest/docs/guides/netconf#migration-to-netconf-from-versions--0150) for details.
- Add support for type `FiftyGigabitEthernet` to various interface resources
- Add `ip_nat_inside` and `ip_nat_outside` attributes to `iosxe_interface_tunnel`, `iosxe_interface_loopback`, `iosxe_interface_vlan`, `iosxe_interface_port_channel`, and `iosxe_interface_port_channel_subinterface` resources and data sources

## 0.14.6

- Do not read `pac_key_encryption` attribute of `iosxe_radius` resource and data source to avoid drift detection
- Do not read `encryption` attribute of `iosxe_snmp_server` resource and data source to avoid drift detection
- Do not read `secret_encryption` attribute of `iosxe_username` resource and data source to avoid drift detection

## 0.14.5

- Various fixes related to creating and reading NETCONF payloads

## 0.14.4

- Remove SBOM from GitHub Releases

## 0.14.3

- Fix SBOM creation process

## 0.14.0

- Add `mld_snooping` and `mld_snooping_querier` attributes to the `iosxe_system` resource and data sources
- Add `iosxe_interface_bdi` resource and data sources
- Add `service_instances` attribute to `iosxe_interface_ethernet` resource and data sources
- Add `iosxe_bridge_domain` resource and data sources
- Add `trunk_allowed_vlans_all`, `trunk_allowed_vlans_none`, `trunk_allowed_vlans_add`, `trunk_allowed_vlans_except`, and `trunk_allowed_vlans_remove` attributes to `iosxe_interface_switchport` resource and data source using non-deprecated YANG vlan-v2 paths
- Add `trunk_allowed_vlans_legacy` and `trunk_allowed_vlans_none_legacy` attributes to `iosxe_interface_switchport` resource and data source for backward compatibility with deprecated YANG paths
- Add `icmp_echo_frequency` attribute to `iosxe_sla` resource and data source
- Add `iosxe_commit` action
- Add `iosxe_save_config` action
- Add `igmp_snooping_querier`, `igmp_snooping_querier_version`, `igmp_snooping_querier_max_response_time`, and `igmp_snooping_querier_timer_expiry` attributes to `iosxe_system` resource and data source
- BREAKING CHANGE: Rename `buffered_size` attribute of `iosxe_logging` resource to `buffered_size_legacy`
- BREAKING CHANGE: Rename `buffered_severity` attribute of `iosxe_logging` resource to `buffered_severity_legacy`
- Add `buffered_size` and `buffered_severity` attributes to `iosxe_logging` resource and data source
- Add `vnids` attribute to `iosxe_vrf` resource and data source
- Add `iosxe_evpn_profile` resource and data source
- Add `ip_tcp_path_mtu_discovery`, `ip_tcp_mss` and `ip_tcp_window_size` attributes to `iosxe_system` resource and data source

## 0.13.0

- Add `stopbits` attribute to `iosxe_line` resource and data source
- Add `ipv4_evpn_mcast_*` and `ipv6_evpn_mcast_*` attributes to `iosxe_vrf` resource and data source
- Add `ipv4_import_map`, `ipv4_export_map`, `ipv6_import_map` and `ipv6_export_map` attributes to `iosxe_vrf` resource and data source
- Add `inherit_peer_policy` attribute to `iosxe_bgp_ipv4_unicast_neighbor` and `iosxe_bgp_l2vpn_evpn_neighbor` resources and data source
- Add `network_point_to_point` attribute to `iosxe_interface_isis` resource and data source
- Add device level `protocol` provider attribute
- Add `enable_traps_bgp_cbgp2_state_changes` and `enable_traps_bgp_cbgp2_threshold_prefix` attributes to `iosxe_snmp_server` resource and data source
- Add `tunnel_protection_ipsec_profile_legacy` attribute to `iosxe_interface_tunnel` resource and data source
- Add `destination_ip_vrf` attribute to `iosxe_flow_exporter` resource and data source
- Add `collect_interface_input` attribute to `iosxe_flow_record` resource and data source
- Add `ip_tcp_adjust_mss` attribute to `iosxe_interface_tunnel` resource and data source
- Add `match_cos` attribute to `iosxe_class_map` resource and data source

## 0.12.0

- Add `iosxe_l2_vfi` resource and data source
- Add `ip_local_proxy_arp` attribute to `iosxe_interface_vlan` resource and data source
- Add `iosxe_crypto` resource and data source
- Add `rd_auto` attribute to `iosxe_vrf` resource and data source
- Add `ipv6_multicast_routing` attribute to `iosxe_system` resource and data source
- Add `iosxe_mpls` resource and data source
- Add `iosxe_bgp_address_family_vpnv4` resource and data source
- Add `iosxe_bgp_address_family_vpnv6` resource and data source
- Add `ipv4_mdt_*` attributes to `iosxe_vrf` resource and data source
- Add `event_syslog_*` attributes to `iosxe_eem` resource and data source

## 0.11.0

- Fix `iosxe_yang` resource payload ordering with NETCONF, [link](https://github.com/CiscoDevNet/terraform-provider-iosxe/issues/372)
- Add `ip_igmp_version` attribute to `iosxe_interface_ethernet`, `iosxe_interface_loopback`, `iosxe_interface_port_channel`, `iosxe_interface_port_channel_subinterface`, `iosxe_interface_tunnel`, and `iosxe_interface_vlan` resources and data sources
- Add `ip_default_gateway` attribute to `iosxe_system` resource and data source for default gateway configuration on non-routing devices
- Add `device_classifier` attribute to `iosxe_system` resource and data source for endpoint device classification
- Add `table_maps` attribute to `iosxe_system` resource and data source for QoS table map configuration with DSCP/CoS value translation
- Enhance `set_communities` attribute documentation in `iosxe_route_map` to clarify support for well-known BGP community values (internet, local-AS, no-advertise, no-export, gshut)
- Add `route_map` attribute to `iosxe_bgp_l2vpn_evpn_neighbor` resource and data source
- Add `import_path_selection_all` and `ipv4_unicast_aggregate_addresses.summary_only` attributes to `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- BREAKING CHANGE: Rename `evpn_instance` to `evpn_instance_legacy` and `evpn_instance_vni` to `evpn_instance_vni_legacy` in `iosxe_vlan_configuration` resource and data source
- Add `evpn_instance`, `evpn_instance_vni`, and `evpn_instance_protected` attributes to `iosxe_vlan_configuration` resource and data source
- Add `evpn_instance_profile` and `evpn_instance_profile_protected` attributes to `iosxe_vlan_configuration` resource and data source
- Add `ttl` attribute to `iosxe_flow_exporter` resource and data source
- Add `match_routing_vrf_input`, `match_vxlan_vnid`, `match_vxlan_vtep_input`, and `match_vxlan_vtep_output` attributes to `iosxe_flow_record` resource and data source
- Add `register_source_interface_loopback` attributes to `iosxe_pim` resource and data source
- Add `iosxe_bgp_address_family_ipv4_mvpn` resource and data source
- Add `iosxe_bgp_ipv4_mvpn_neighbor` resource and data source
- Add `vlan_based_multicast_advertise` attribute to `iosxe_evpn_instance` resource and data source
- Add `multicast_advertise` attribute to `iosxe_evpn` resource and data source
- Add `carrier_delay_msec` and `hold_queues` attributes to `iosxe_interface_ethernet` resource and data source
- Add `iosxe_pim_ipv6` resource and data source
- Add `iosxe_interface_pim_ipv6` resource and data source
- Add `iosxe_multicast` resource and data source
- Add `deadtime` attribute to AAA group server radius in `iosxe_aaa` resource and data source
- Add `key_encryption`, `automate_tester_ignore_auth_port`, and `automate_tester_idle_time` attributes to `iosxe_radius` resource and data source
- Add `authentication_mac_move_permit` and `authentication_mac_move_deny_uncontrolled` attributes to `iosxe_system` resource and data source
- Add `dot1x` and `dot1x_default_*`  attributes to `iosxe_aaa_accounting` resource and data source
- BREAKING CHANGE: Rename `iosxe_tacacs_server` resource and data source to `iosxe_tacacs`
- Add `port` attribute to `iosxe_tacacs` resource and data source
- BREAKING CHANGE: Add new `iosxe_tacacs_server` resource and data source
- Add `enable_default_group_legacy`, `enable_default_enable_legacy`, `enable_default_line_legacy` and `enable_default_none_legacy` attributes to `iosxe_aaa_authentication` resource and data source
- Add `iosxe_isis` resource and data source
- Add `iosxe_interface_isis` resource and data source
- Add `ip_router_isis` attribute to `iosxe_interface_ethernet`, `iosxe_interface_loopback`, `iosxe_interface_port_channel_subinterface`, `iosxe_interface_port_channel`, `iosxe_interface_tunnel` and `iosxe_interface_vlan` resources and data sources

## 0.10.2

- Fix issue with incorrect reading of lists via NETCONF
- Add lock polling for NETCONF honoring the `lock_release_timeout` provider configuration attribute
- Fully serialize NETCONF operations

## 0.10.1

- Fix error when trying to delete resources via NETCONF which no longer exist
- Add `dot1x_timeout_quiet_period`, `dot1x_timeout_supp_timeout`, `dot1x_timeout_ratelimit_period`, and `dot1x_timeout_server_timeout` attributes to `iosxe_template` resource and data source
- Fix `iosxe_commit` resource to also allow saving the configuration if RESTCONF is used

## 0.10.0

- Add experimental support for [NETCONF](https://registry.terraform.io/providers/CiscoDevNet/iosxe/latest/docs/guides/netconf) with `protocol` provider attribute, including support for applying changes to the candidate configuration and committing them as a single transaction
- Add `iosxe_commit` resource
- Introduce universal `host` provider attribute and deprecate `url` attribute
- BREAKING CHANGE: Rename `iosxe_restconf` resource and data source to `iosxe_yang`
- BREAKING CHANGE: Rename `update_source_loopback` attribute of `iosxe_bgp_neighbor` and `iosxe_bgp_ipv4_unicast_vrf_neighbor` resources and data sources to `update_source_interface_loopback`
- Add `logging` and `vlans` attributes to `iosxe_spanning_tree` resource and data source
- Add `ipv4_unicast_router_id_ip` attribute to `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- Add `flooding_suppression_address_resolution_disable` attribute to `iosxe_evpn` resource and data source
- Add `authentication_event_*` attributes to `iosxe_interface_ethernet` resource and data source
- Add `iosxe_evpn_ethernet_segment` resource and data source for managing L2VPN EVPN Ethernet Segment configuration
- Add `evpn_ethernet_segments` attribute to `iosxe_interface_ethernet` and `iosxe_interface_port_channel` resources and data sources
- Add `ip_domain_lookup_nsap`, `ip_domain_lookup_recursive`, and `ip_domain_lookup_vrfs` attributes to `iosxe_system` resource and data source
- Add `inherit_peer_session` attribute to `iosxe_bgp_neighbor` resource and data source
- Add `iosxe_bgp_peer_session_template` resource and data source
- Add `set_ip_next_hop_unchanged` attribute to `iosxe_route_map` resource and data source
- Add `bgp_nexthop_trigger_delay` and `rewrite_evpn_rt_asn` attributes to `iosxe_bgp_address_family_l2vpn` resource and data source
- Add `ip_routing_protocol_purge_interface`, `ip_ssh_bulk_mode` and `ip_ssh_bulk_mode_window_size` attributes to `iosxe_system` resource and data source
- Add `logging_count`, `persistent_*` and `rate_limit_*` attributes to `iosxe_logging` resource and data source
- Add `iosxe_bgp_peer_policy_template` resource and data source
- Add `ip_dhcp_relay_information_option_vpn_id` attribute to `iosxe_interface_ethernet` and `iosxe_interface_vlan` resources and data sources
- Add `local_routing` attribute to `iosxe_interface_nve` resource and data source
- Add `ipv4_unicast_maximum_paths_ebgp` and `ipv4_unicast_maximum_paths_ibgp` attributes to the `iosxe_bgp_address_family_ipv4` and `iosxe_bgp_address_family_ipv4_vrf` resources and data sources
- Add more `source_*` attributes to `iosxe_flow_exporter` resource and data source
- Add `match_ipv4_ttl` and `match_datalink_*` attributes to `iosxe_flow_record` resource and data source
- Add `ipv4_route_replicate` attribute to `iosxe_vrf` resource and and data source
- Add `ip_cef_load_sharing_algorithm_include_ports_source`, `ip_cef_load_sharing_algorithm_include_ports_destination`, `ipv6_cef_load_sharing_algorithm_include_ports_source`, `ipv6_cef_load_sharing_algorithm_include_ports_destination`, and `port_channel_load_balance` attributes to `iosxe_system` resource and data source
- Add `router_id_ip`, `bgp_graceful_restart`, and `bgp_update_delay` to `iosxe_bgp` resource and data source
- Add `multi_area_ids` attribute to `iosxe_interface_ospf` resource and data source
- Add `log_adjacency_changes`, `log_adjacency_changes_detail`, `nsf_cisco`, `nsf_cisco_enforce_global`, `nsf_ietf`, `nsf_ietf_restart_interval`, `max_metric_router_lsa_*`, `fast_reroute_per_prefix_enable_prefix_priority`, `redistribute_static_subnets` and `redistribute_connected_subnets` attributes to `iosxe_ospf` and `iosxe_ospf_vrf` resources and data sources

## 0.9.3

- Extend list of transient error patterns

## 0.9.2

- Enhance database synchronization detection

## 0.9.1

- Add `passive_interface_disable_*` attributes to `iosxe_ospf` and `iosxe_ospf_vrf` resources and data sources
- Fix issue with destroying `iosxe_interface_ethernet` resources
- Change route target attributes of `iosxe_vrf` from type "List" to "Set"
- Add `role_based_enforcement` attributes to `iosxe_cts`
- Add `tftp_source_interface_*` attributes to `iosxe_system` resource and data source
- Add `hash` attribute to `iosxe_crypto_pki` resource and data source
- Add `snooping_information_option`, `snooping_information_option_allow_untrusted` and `snooping_information_option_format_remote_id_string` attributes to `iosxe_dhcp` resource and data source
- Add `mac_address` attribute to `iosxe_interface_vlan` resource and data source
- Add `raw` attribute to `iosxe_cli` resource

## 0.9.0

- Fix issue with configuration of track objects using `iosxe_system` resource
- Add `iosxe_platform` resource and data source
- Fix issue with `access_session_mac_move_deny` attribute of `iosxe_system` resource
- Fix issue with `diagnostic_bootup_level` attribute of `iosxe_system` resource
- Add `lock_release_timeout` provider configuration attribute
- Extend request timeout for `iosxe_spanning_tree` resource
- Add `iosxe_eem` resource and data source
- Add `selected_devices` provider configuration attribute

## 0.8.1

- Add `ip_nbar_classification_dns_classify_by_domain` attribute to `iosxe_system` resource and data source
- Add `iosxe_nat` resource and data source
- Add `session_timeout`, `stopbits`, `first`, `exec_timeout_minutes`, `exec_timeout_seconds`, `monitor`, `escape_character`, `logging_synchronous`, `transport_output_all`, `transport_output_none`, and `transport_output` attributes for console, aux and vty to `iosxe_line` resource and data source
- Add `console` attribute to `iosxe_logging` resource and data source
- Add `burst`, `iburst` and `periodic` attributes to `iosxe_ntp` resource and data source
- Add `dhcp_config` attribute to `iosxe_service` resource and data source
- Add `iosxe_sla` resource and data source
- Add `ipv4_unicast_admin_distances`, `ipv4_unicast_distance_bgp_external`, `ipv4_unicast_distance_bgp_internal` and `ipv4_unicast_distance_bgp_local` attributes to `iosxe_iosxe_bgp_address_family_ipv4` resource and data source
- Add `ipv4_unicast_admin_distances`, `ipv4_unicast_distance_bgp_external`, `ipv4_unicast_distance_bgp_internal` and `ipv4_unicast_distance_bgp_local` attributes to `iosxe_iosxe_bgp_address_family_ipv4_vrf` resource and data source
- Add `track_objects`, `ip_multicast_route_limit`, `ip_domain_list_names`, `ip_domain_list_vrf_domain`, `ip_domain_list_vrf`, `ethernet_cfm_alarm_config_delay`, `ethernet_cfm_alarm_config_reset`, `standby_redirects_enable_disable`, `standby_redirects` and `security_passwords_min_length` attributes to `iosxe_system` resource and data source
- Add `guest_vlan_supplicant`, `critical_eapol` and `critical_eapol_block` attributes to `iosxe_dot1x` resource and data source
- Mark password and key attributes as sensitive and do not read them from the device

## 0.8.0

- BREAKING CHANGE: Combine `iosxe_msdp` and `iosxe_msdp_vrf` resources and data sources into single `iosxe_msdp` resource and data source
- BREAKING CHANGE: Combine `iosxe_pim` and `iosxe_pim_vrf` resources and data sources into single `iosxe_pim` resource and data source
- BREAKING CHANGE: Rename `iosxe_static_route_vrf` resource and data source to `iosxe_static_routes_vrf`
- BREAKING CHANGE: Combine `iosxe_snmp_server`, `iosxe_snmp_server_group` and `iosxe_snmp_server_user` resources and data sources into single `iosxe_snmp_server` resource and data source
- Change`permit_entries` and `deny_entries` attributes of `iosxe_community_list_standard` resource and data source from Lists to Sets
- Add `accept_agreement`, `accept_end`, `accept_user`, `udi_pid`, `udi_sn`, `feature_name`, `feature_port_bulk`, `feature_port_onegig`, `feature_port_b_6xonegig`, and `feature_port_tengig` attributes to `iosxe_license` resource and data source
- Add `enable_traps_bgp`, `enable_traps_cbgp2`, `enable_traps_ospfv3_errors`, `enable_traps_ospfv3_state_change`, `vrf_hosts`, `ip_address`, `vrf`, `community_or_user`, `version`, `encryption`, and `security_level` attributes to `iosxe_snmp_server` resource and data source
- Add `level`, `list_name`, `action_type`, `broadcast`, `group_broadcast`, `group_logger`, `group1_group`, `group2_group`, `group3_group`, `group4_group`, `name`, `default`, `none`, `start_stop_broadcast`, `start_stop_logger`, `start_stop_group1`, `start_stop_group2`, `start_stop_group3`, `start_stop_group4`, `stop_only_broadcast`, `stop_only_logger`, `stop_only_group1`, `stop_only_group2`, `stop_only_group3`, `stop_only_group4`, `wait_start_broadcast`, `wait_start_logger`, `wait_start_group1`, `wait_start_group2`, `wait_start_group3`, `wait_start_group4`, `name`, `none`, `start_stop_broadcast`, `start_stop_logger`, `start_stop_group1`, `start_stop_group2`, `start_stop_group3`, `start_stop_group4`, `stop_only_broadcast`, `stop_only_logger`, `stop_only_group1`, `stop_only_group2`, `stop_only_group3`, `stop_only_group4`, `wait_start_broadcast`, `wait_start_logger`, `wait_start_group1`, `wait_start_group2`, `wait_start_group3`, and `wait_start_group4` attributes to `iosxe_aaa_accounting` resource and data source
- Add `enable_default_group1_cache`, `enable_default_group1_enable`, `enable_default_group1_group`, `enable_default_group1_line`, `enable_default_group1_none`, `enable_default_group2_cache`, `enable_default_group2_enable`, `enable_default_group2_group`, `enable_default_group2_line`, `enable_default_group2_none`, `enable_default_group3_cache`, `enable_default_group3_enable`, `enable_default_group3_group`, `enable_default_group3_line`, `enable_default_group3_none`, `enable_default_group4_cache`, `enable_default_group4_enable`, `enable_default_group4_group`, `enable_default_group4_line`, and `enable_default_group4_none` attributes to `iosxe_aaa_authentication` resource and data source
- Add `level`, `list_name`, `a1_group`, `a1_local`, `a1_if_authenticated`, `a1_none`, `a1_radius`, `a1_tacacs`, `a2_group`, `a2_local`, `a2_if_authenticated`, `a2_none`, `a2_radius`, `a2_tacacs`, `a3_group`, `a3_local`, `a3_if_authenticated`, `a3_none`, `a3_radius`, `a3_tacacs`, `a4_group`, `a4_local`, `a4_if_authenticated`, `a4_none`, `a4_radius`, `a4_tacacs`, `name`, `group1_cache`, `group1_group`, `group1_radius`, and `group1_tacacs` attributes to `iosxe_aaa_authorization` resource and data source
- Add `vrf`, `local_authentication_type`, `local_authorization`, and `local_auth_max_fail_attempts` attributes to `iosxe_aaa` resrouce and data source
- Add `icmp_named_msg_type`, `destination_port_equal_2`, `destination_port_equal_3`, `destination_port_equal_4`, `destination_port_equal_5`, `destination_port_equal_6`, `destination_port_equal_7`, `destination_port_equal_8`, `destination_port_equal_9`, `destination_port_equal_10`, `icmp_msg_type`, and `icmp_msg_code` attributes to `iosxe_access_list_extended` resource and data source
- Add `iosxe_access_list_role_based` resource and data source
- Add `filter_lists_cdp` attribute to `iosxe_device_sensor` resource and data source
- Add `match_access_group_name`, `match_ip_dscp`, and `match_ip_precedence` attributes to `iosxe_class_map` resource and data source
- Add `police_target_bitrate_conform_transmit`, `police_target_bitrate_exceed_transmit`, `police_target_bitrate`, `police_target_bitrate_conform_burst_byte`, and `police_target_bitrate_excess_burst_byte` attributes to `iosxe_policy_map` resource and data source
- Add `cdp_enable`, `cdp_tlv_app`, `cdp_tlv_location`, `cdp_tlv_server_location`, `ip_nat_inside`, and `ip_nat_outside` attributes to `iosxe_interface_ethernet` resource and data source
- Add `negotiation_auto` attribute to `iosxe_interface_port_channel` resource and data source
- Add `ip_hosts`, `ip_hosts_vrf`, `name`, `ips`, `vrf`, `hosts`, `subscriber_templating`, `call_home_contact_email`, `call_home_cisco_tac_1_profile_active`, `call_home_cisco_tac_1_destination_transport_method`, `ip_ftp_passive`, `tftp_source_interface_gigabit_ethernet`, `tftp_source_interface_loopback`, `version`, and `multilink_ppp_bundle_name` attributes to `iosxe_system` resource and data source
- Add `role_based_enforcement_logging_interval`, `role_based_enforcement_vlan_lists`, `role_based_permissions_default_acl_name`, `sgt`, `sxp_connection_peers_ipv4`, `sxp_connection_peers_ipv4_vrf`, `sxp_default_password`, `sxp_default_password_type`, `sxp_enable`, `sxp_listener_hold_max_time`, `sxp_listener_hold_min_time`, `sxp_retry_period` and `sxp_speaker_hold_time` attributes to `iosxe_cts` resource and data source
- Add `http_url_cert` attribute to `iosxe_crypto_ikev2` resource and data source

## 0.7.1

- Change type of `transport_input` attribute of `iosxe_line` resource and data source from `String` to `List of String`
- Add `ip_ssh_version_legacy`, `ip_ssh_time_out` and `ip_ssh_authentication_retries` attributes to `iosxe_system` resource and data source
- Add subinterface option to `iosxe_interface_mpls`, `iosxe_interface_ospf`, `iosxe_interface_ospfv3` and `iosxe_interface_pim` resources and data sources

## 0.7.0

- BREAKING CHANGE: Integrate `iosxe_logging_ipv4_host_transport` resource and data source into `iosxe_logging` resource and data source
- BREAKING CHANGE: Integrate `iosxe_logging_ipv6_host_transport` resource and data source into `iosxe_logging` resource and data source
- BREAKING CHANGE: Integrate `iosxe_logging_ipv4_host_vrf_transport` resource and data source into `iosxe_logging` resource and data source
- BREAKING CHANGE: Integrate `iosxe_logging_ipv6_host_vrf_transport` resource and data source into `iosxe_logging` resource and data source
- BREAKING CHANGE: Refactor import logic of resources to use list of attributes instead of YANG paths
- Add support for specifying device name in import identifier
- Add `filter_spec_dhcp_excludes`, `filter_spec_lldp_excludes`, `filter_spec_cdp_includes`, `tlv_name_system_capabilities` attributes to `iosxe_device_sensor` resource and data source
- Extend timeout to wait for device configuration database lock release, [link](https://github.com/CiscoDevNet/terraform-provider-iosxe/issues/201)
- BREAKING CHANGE: Rename `set_isakmp_profile_ikev2_profile_ikev2_profile_case_ikev2_profile` to `set_ikev2_profile` of `iosxe_crypto_ipsec_profile` resource and data source
- BREAKING CHANGE: Rename `set_isakmp_profile_ikev2_profile_isakmp_profile_case_isakmp_profile` to `set_isakmp_profile` of `iosxe_crypto_ipsec_profile` resource and data source
- Add `timezone`, `timezone_offset_hours`, `timezone_offset_minutes` attributes to `iosxe_clock` resource and data source
- Change `update_source_loopback` attribute of `iosxe_bgp_neighbor` resource and data source from `String` to `Number`
- Change `update_source_loopback` attribute of `iosxe_bgp_ipv4_unicast_vrf_neighbor` resource and data source from `String` to `Number`
- Add `enable_traps_aaa_server`, `enable_traps_vdsl2line`, `enable_traps_adslline`, `enable_traps_pki`, `enable_traps_alarm_type`, `enable_traps_casa`, `enable_traps_cnpd`, `enable_traps_dial`, `enable_traps_dlsw`, `enable_traps_ds1`, `enable_traps_dsp_card_status`, `enable_traps_dsp_oper_state`, `enable_traps_entity_sensor`, `enable_traps_entity_state`, `enable_traps_entity_qfp_mem_res_thresh`, `enable_traps_entity_qfp_throughput_notif`, `enable_traps_ether_oam`, `enable_traps_ethernet_cfm_alarm`, `enable_traps_ethernet_cfm_cc_config`, `enable_traps_ethernet_cfm_cc_cross_connect`, `enable_traps_ethernet_cfm_cc_loop`, `enable_traps_ethernet_cfm_cc_mep_down`, `enable_traps_ethernet_cfm_cc_mep_up`, `enable_traps_ethernet_cfm_cc_crosscheck_mep_missing`, `enable_traps_ethernet_cfm_cc_crosscheck_mep_unknown`, `enable_traps_ethernet_cfm_cc_crosscheck_service_up`, `enable_traps_ethernet_evc_create`, `enable_traps_ethernet_evc_delete`, `enable_traps_ethernet_evc_status`, `enable_traps_firewall_serverstatus`, `enable_traps_frame_relay_config_only`, `enable_traps_frame_relay_config_subif_configs`, `enable_traps_frame_relay_subif_count`, `enable_traps_frame_relay_subif_interval`, `enable_traps_frame_relay_config_bundle_mismatch`, `enable_traps_frame_relay_multilink_bundle_mismatch`, `enable_traps_ip_local_pool`, `enable_traps_isdn_call_information`, `enable_traps_isdn_chan_not_avail`, `enable_traps_isdn_ietf`, `enable_traps_isdn_layer2`, `enable_traps_l2tun_session`, `enable_traps_l2tun_tunnel`, `enable_traps_l2tun_pseudowire_status`, `enable_traps_pimstdmib_neighbor_loss`, `enable_traps_pimstdmib_invalid_register`, `enable_traps_pimstdmib_invalid_join_prune`, `enable_traps_pimstdmib_rp_mapping_change`, `enable_traps_pimstdmib_interface_election`, `enable_traps_pfr`, `enable_traps_pppoe`, `enable_traps_resource_policy`, `enable_traps_rsvp`, `enable_traps_vrrp`, `enable_traps_sonet`, `enable_traps_srp`, `enable_traps_voice` attributes to `iosxe_snmp_server` resource and data source
- Add `next_hops_with_track` attribute to `iosxe_static_route` and `iosxe_static_route_vrf` resources and data sources
- Fix idempotency issue with `key` and `pac_key` attributes of `iosxe_radius` resource
- BREAKING CHANGE: Rename `trap_source_x` attributes of `iosxe_ntp` resource and data source to `source_x`

## 0.6.1

- Add `cisp_enable`, `access_session_mac_move_deny`, `diagnostic_bootup_level`, `memory_free_low_watermark_processor`, `archive_path`, `archive_maximum`, `archive_write_memory`, `archive_time_period`, `archive_log_config_logging_enable`, `archive_log_config_logging_size`, `redundancy`, `redundancy_mode`, `transceiver_type_all_monitoring`, `ip_forward_protocol_nd`, `ip_scp_server_enable`, `ip_ssh_version`, `control_plane_service_policy_input`, `pnp_profiles` attributes to `iosxe_system` resource and data source
- Add `ip_ssh_source_interface_x` attributes to `iosxe_system` resource and data source
- Add `ip_domain_lookup_source_interface_x` attributes to `iosxe_system` resource and data source
- Add `recovery_cause_oam_remote_failure`, `recovery_cause_mrp_miscabling` attributes to `iosxe_errdisable` resource and data source
- Add `enable_traps_mvpn`, `enable_traps_lisp`, `enable_traps_mpls`, `enable_traps_mpls_rfc` attributes to `iosxe_snmp_server` resource and data source
- Add `anycast_gateway_mac_auto` attribute to `iosxe_evpn` resource and data source
- Add `mtu`, `ipv6_flow_monitors`, `ip_nbar_protocol_discovery` attributes to `iosxe_interface_ethernet` resource and data source
- Add `auto_cost_reference_bandwidth`, `passive_interface` attributes to `iosxe_ospf` and `iosxe_ospf_vrf` resources and data sources
- Add `match_application_name`, `match_flow_observation_point`, `match_ipv4_version`, `collect_connection_initiator`, `collect_connection_new_connections`, `collect_connection_server_counter_bytes_network_long`, `collect_connection_server_counter_packets_long`, `collect_datalink_mac_source_address_input`, `collect_flow_direction`, `match_ipv6_destination_address`, `match_ipv6_source_address`, `match_ipv6_version`, `match_ipv6_protocol`, `match_connection_client_ipv4_address`, `match_connection_server_ipv4_address`, `match_connection_client_ipv6_address`, `match_connection_server_ipv6_address`, `match_connection_server_transport_port` attributes to `iosxe_flow_record` resource and data source
- Add `export_protocol`, `option_interface_table_timeout`, `option_vrf_table_timeout`, `option_sampler_table`, `option_application_table_timeout`, `option_application_attributes_timeout` attributes to `iosxe_flow_exporter` resource and data source
- Add `cache_timeout_inactive` attribute to `iosxe_flow_monitor` resource and data source
- Add `device_tracking`, `device_tracking_attached_policies` attributes to `iosxe_interface_ethernet` and `iosxe_interface_port_channel` resources and data sources
- Add `ip_tacacs_source_interface_x`, `ip_radius_source_interface_x` attributes to `iosxe_system` resource and data source
- Add `iosxe_spanning_tree` resource and data source
- Add `iosxe_device_sensor` resource and data source
- Add `iosxe_crypto_pki` resource and data source
- Add `boot_system_flash_files`, `boot_system_bootfiles`, `enable_secret` attributes to `iosxe_system` resource and data source
- Add `iosxe_license` resource and data source
- Add `iosxe_lldp` resource and data source

## 0.6.0

- BREAKING_CHANGE: Drop support for IOS-XE 17.9
- Add `esp-192-aes` and `esp-256-aes` options to `iosxe_crypto_ipsec_transform_set` resource and data source
- Make `v3_auth_algorithm` attribute of `iosxe_snmp_server_user` resource and data source optional
- Add `TLSv1.3` option to `ip_http_tls_version` attribute of `iosxe_system` resource and data source
- BREAKING_CHANGE: Rename `snooping_vlans` to `snooping_vlans_legacy` and add `snooping_vlans` attribute to `iosxe_dhcp` resource and data source to support versions >= `17.14`
- BREAKING_CHANGE: Rename `match_route_type_local` to `match_route_type_local_legacy` and add `match_route_type_local` attribute to `iosxe_route_map` resource and data source to support versions >= `17.15`
- BREAKING_CHANGE: Remove `delete_mode` attribute from `iosxe_snmp_server_user` resource
- BREAKING_CHANGE: Rename `inspection_filters.vlan` attribute of `iosxe_arp` resource and data source to `inspection_filters.vlans`
- BREAKING CHANGE: Rename `vlan_based_auto_route_target` to `vlan_based_auto_route_target_legacy` and add `vlan_based_auto_route_target` attribute to `iosxe_evpn_instance` resource and data source to support versions >= `17.15`
- BREAKING CHANGE: Rename `vlan_based_route_target_import` to `vlan_based_route_target_import_legacy` and add `vlan_based_route_target_import` attribute to `iosxe_evpn_instance` resource and data source to support versions >= `17.15`
- BREAKING CHANGE: Rename `vlan_based_route_target` attribute to `vlan_based_route_target_legacy` of `iosxe_evpn_instance` resource and data source
- BREAKING CHANGE: Rename `vlan_based_route_target_both` attribute to `vlan_based_route_target_both_legacy` of `iosxe_evpn_instance` resource and data source
- BREAKING CHANGE: Rename `vlan_based_route_target_export` attribute to `vlan_based_route_target_export_legacy` of `iosxe_evpn_instance` resource and data source
- BREAKING CHANGE: Rename `vlan_based_route_target_import` attribute to `vlan_based_route_target_import_legacy` of `iosxe_evpn_instance` resource and data source
- Add `vlan_based_route_target_exports` attribute to `iosxe_evpn_instance` resource and data source to support versions >= `17.15`
- Add `vlan_based_route_target_imports` attribute to `iosxe_evpn_instance` resource and data source to support versions >= `17.15`
- Add `vtp_mode_client`, `vtp_mode_off`, `vtp_mode_server`, `vtp_mode_transparent` attributes to `iosxe_vtp` resource and data source
- Add `bpduguard_enable`, `bpduguard_disable`, `spanning_tree_portfast`, `spanning_tree_portfast_disable` and `spanning_tree_portfast_edge` attributes to `iosxe_interface_ethernet` resource and data source
- BREAKING CHANGE: Rename `trap_source_hundred_gig_e` attribute to `trap_source_hundred_gigabit_ethernet` of `iosxe_ntp` resource and data source
- Add `ip_name_servers` and `ip_name_servers_vrf` attributes to `iosxe_system` resource and data source

## 0.5.10

- Fix update issue with `iosxe_restconf` resource and empty `attributes` map
- Fix issue with `iosxe_restconf` validation, [link](https://github.com/CiscoDevNet/terraform-provider-iosxe/issues/223)
- Fix issue with `iosxe_interface_ethernet` resource blocking the device database, [link](https://github.com/CiscoDevNet/terraform-provider-iosxe/issues/201)

## 0.5.9

- Fix idempotency issue with `secret` attribute of `iosxe_username` resource
- Add `tunnel_vrf` attribute to `iosxe_interface_tunnel` resource and data source
- Add `ip_http_secure_active_session_modules`, `ip_http_max_connections` and `ip_http_active_session_modules` attributes to `iosxe_system` resource and data source
- Fix idempotency issue with `key` attribute of `iosxe_tacacs_server` resource
- Add `encryption` attribute to `iosxe_tacacs_server` resource and data source
- Add `trusted_keys` attribute to `iosxe_ntp` resource and data source

## 0.5.8

- Fix import of resources
- Add `managed` flag to provider device configuration to allow temporarily skipping a device due to maintenance

## 0.5.7

- Add `Tunnel` interface type to `iosxe_interface_pim` resource and data source
- Add `ip_mtu` attribute to `iosxe_interface_tunnel` resources and data sources

## 0.5.6

- Add support for descriptions to `iosxe_prefix_list` resource and data source
- Add `advertisement_interval` attribute to `iosxe_bgp_ipv4_unicast_vrf_neighbor` resource and data source
- Add `iosxe_flow_record` resource and data source
- Add `iosxe_flow_exporter` resource and data source
- Add `iosxe_flow_monitor` resource and data source
- Add `ip_flow_monitors` attribute to `iosxe_interface_ethernet` resource and data source
- Add `negotiation_auto` attribute to `iosxe_interface_ethernet` resource and data source
- BREAKING CHANGE: Rename `ianctivity_timer` attribute to `inactivity_timer` of `iosxe_service_template` resource and data source
- Add `Tunnel` option to `iosxe_interface_ospf` and `iosxe_interface_ospfv3` resource and data source
- Add `logging_event_link_status_enable` and `snmp_trap_link_status` attributes to `iosxe_interface_ethernet`, `iosxe_interface_port_channel`, `iosxe_interface_tunnel` resources and data sources
- Add `load_interval` attribute to `iosxe_interface_ethernet`, `iosxe_interface_port_channel`, `iosxe_interface_tunnel`, `iosxe_interface_vlan` resources and data sources

## 0.5.5

- Add `bandwidth` attribute to `iosxe_interface_ethernet` resource and data source
- Add `speed_nonegotiate` attribute to `iosxe_interface_ethernet` resource and data source
- Add `service_policy_input` and `service_policy_output` attributes to `iosxe_interface_ethernet` resource and data source
- Add `classes` and `description` attributes to `iosxe_policy_map` resource and data source
- Add `match_dscp` attribute to `iosxe_class_map` resource and data source

## 0.5.4

- Add `next_hop_self` and `next_hop_self_all` attributes to `iosxe_bgp_ipv4_unicast_vrf_neighbor` resource and data source
- Add `set_as_path_replace_any` and `set_as_path_replace_as` attributes to `iosxe_route_map` resource and data source
- Add `ip_http` attributes to `iosxe_system` resource and data source

## 0.5.3

- Add `ipv4_unicast_router_id_loopback` attribute to `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- Add `ha_mode_graceful_restart` attribute to `iosxe_bgp_ipv4_unicast_vrf_neighbor` resource and data source
- Add `dot1x` attribute to `iosxe_aaa_authentication` resource and data source
- Add `identities` attribute to `iosxe_aaa_accounting` resource and data source

## 0.5.2

- Add `speed` options to `iosxe_interface_ethernet` resource and data source
- Add more source interface type options to `iosxe_aaa` resource and data source
- Add `ipv4_unicast_aggregate_addresses` attribute to `iosxe_bgp_address_family_ipv4` and `iosxe_bgp_address_family_ipv4_vrf` resources and data sources
- Add `soft_reconfiguration` attribute to `iosxe_bgp_ipv4_unicast_neighbor`, `iosxe_bgp_ipv4_unicast_vrf_neighbor`, `iosxe_bgp_ipv6_unicast_neighbor` and `iosxe_bgp_l2vpn_evpn_neighbor` resources and data sources
- Add `fall_over_bfd` attribute to `iosxe_bgp_neighbor` and `iosxe_bgp_ipv4_unicast_vrf_neighbor` resources and data sources
- Add `iosxe_as_path_access_list` resource and data source
- Add `default_originate` and `default_originate_route_map` attributes to `iosxe_bgp_ipv4_unicast_neighbor`, `iosxe_bgp_ipv4_unicast_vrf_neighbor` and `iosxe_bgp_ipv6_unicast_neighbor` resources and data sources
- Add `ip_bgp_community_new_format` attribute to `iosxe_system` resource and data source
- Add `community_list_standard` resource and data source
- Add `community_list_expanded` resource and data source
- Add `authentication`, `mab` and `dot1x` attributes to `iosxe_interface_ethernet` resource and data source
- Add `authorization_exec` and `transport_input` attributes to `iosxe_line` resource and data source
- Add `a2`, `a3` and `a4` attributes to `iosxe_aaa_authorization` resource and data source

## 0.5.1

- Add `iosxe_vlan_filter` resource and data source
- Add `iosxe_vlan_group` resource and data source
- Add `iosxe_save_config` resource
- Add `iosxe_cli` resource

## 0.5.0

- Add `iosxe_errdisable` resource and data source
- Add `iosxe_line` resource and data source
- Add `spanning_tree_link_type` and `ip_dhcp_snooping_trust` attributes to `iosxe_interface_port_channel` resource and data source
- Add `compress_config`, `sequence_numbers` and `call_home` attributes to `iosxe_service` resource and data source
- Add `hosts`, `system_shutdown` and `enable_traps_*` attributes to `iosxe_snmp_server` resource and data source
- BREAKING CHANGE: Rename `advertise_l2vpn_evpn` attribute to `ipv4_unicast_advertise_l2vpn_evpn` of `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- BREAKING CHANGE: Rename `redistribute_connected` attribute to `ipv4_unicast_redistribute_connected` of `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- BREAKING CHANGE: Rename `redistribute_static` attribute to `ipv4_unicast_redistribute_static` of `iosxe_bgp_address_family_ipv4_vrf` resource and data source
- Add `ipv4_unicast_redistribute_connected` attribute to `iosxe_bgp_address_family_ipv4` resource and data source
- Add `ipv4_unicast_redistribute_static` attribute to `iosxe_bgp_address_family_ipv4` resource and data source
- BREAKING CHANGE: Rename `advertise_l2vpn_evpn` attribute to `ipv6_unicast_advertise_l2vpn_evpn` of `iosxe_bgp_address_family_ipv6_vrf` resource and data source
- BREAKING CHANGE: Rename `redistribute_connected` attribute to `ipv6_unicast_redistribute_connected` of `iosxe_bgp_address_family_ipv6_vrf` resource and data source
- BREAKING CHANGE: Rename `redistribute_static` attribute to `ipv6_unicast_redistribute_static` of `iosxe_bgp_address_family_ipv6_vrf` resource and data source
- Add `ipv6_unicast_redistribute_connected` attribute to `iosxe_bgp_address_family_ipv6` resource and data source
- Add `ipv6_unicast_redistribute_static` attribute to `iosxe_bgp_address_family_ipv6` resource and data source
- When removing attributes from a resource (or setting them to `null`) which were previously set, the corresponding configuration will be removed from the device
- Add `ip_radius_source_interface_loopback` attribute to `iosxe_aaa` resources and data sources
- BREAKING CHANGE: Rename `group_tacacsplus` attribute to `group_server_tacacsplus` of `iosxe_aaa` resource and data source
- BREAKING CHANGE: Rename `servers` attribute to `server_names` of `iosxe_aaa` resource and data source
- Add `a1_group` and `a2_local` attributes to `iosxe_aaa_authorization` resources and data sources
- Add `arp_timeout` attribute to `iosxe_interface_tunnel` resources and data sources
- Add `iosxe_service_template` resource and data source
- Add `iosxe_vlan_access_map` resource and data source
- Add `dot1x_timeout_tx_period` and `service_policy_type_control_subscriber` attributes to `iosxe_template` resources and data sources
- When removing elements from a list attribute, the corresponding configuration on the device will be updated accordingly

## 0.4.0

- Fix issue when using `tunnel_destination_ipv4` or `tunnel_mode_ipsec_ipv4` attributes of `iosxe_interface_tunnel` resource
- Add `iosxe_static_route_vrf` resource and data source
- Make `lists.key` attribute of `iosxe_restconf` resource mandatory
- Fix issue with nested `lists.items` attributes of `iosxe_restconf` resource
- Add `iosxe_radius` resource and data source
- Add `iosxe_bfd_template_single_hop` resource and data source
- Add `iosxe_cdp` resource and data source
- Add `cluster_id` ,`fall_over` ,`disable_connected_check`, `local_as`, `log_neighbor_changes`, `password`, `timers`, `ttl_security` attributes to `iosxe_bgp_ipv4_unicast_vrf_neighbor` resource and data source
- Add `iosxe_tacacs_server` resource and data source
- Add `iosxe_bfd` resource and data source
- Add BFD attributes to `iosxe_interface_ethernet`, `iosxe_interface_port_channel`, `iosxe_interface_port_channel_subinterface`, `iosxe_interface_tunnel` and `iosxe_interface_vlan` resources and data sources
- BREAKING CHANGE: Rename `unreachables` attribute to `ip_unreachables` of `iosxe_interface_ethernet`, `iosxe_interface_port_channel`, `iosxe_interface_port_channel_subinterface`, `iosxe_interface_tunnel`, `iosxe_interface_loopback` and `iosxe_interface_vlan` resources and data sources
- BREAKING CHANGE: Rename `multicast_routing` attribute to `ip_multicast_routing` of `iosxe_system` resource and data source
- BREAKING CHANGE: Rename `multicast_routing_distributed` attribute to `ip_multicast_routing_distributed` of `iosxe_system` resource and data source
- Add `ipv6` attributes to `iosxe_interface_ethernet`, `iosxe_interface_port_channel` `iosxe_interface_vlan` `iosxe_interface_loopback` and `iosxe_interface_port_channel_subinterface` resources and data sources
- Add `iosxe_bfd_template_multi_hop` resource and data source
- Add `disable_connected_check`, `fall_over`, `local_as`, `log_neighbor_changes`, `password`, `timers` and `ttl_security` attributes to `iosxe_bgp_neighbor` resource and data source
- Add `ttl_security` and `process_ids` attributes to `iosxe_interface_ospf` resource and data source
- BREAKING CHANGE: Remove `iosxe_interface_ospf_process` resource and data source, functionality moved to `iosxe_interface_ospf` resource and data source
- Add `iosxe_arp` resource and data source
- Add `iosxe_class_map` resource and data source
- BREAKING CHANGE: Rename `ipv6_address_prefix_list` attribute to `ipv6_addresses` of `iosxe_interface_tunnel` resource and data source
- Add `snooping_information_option_format_remote_id_hostname` attribute to `iosxe_dhcp` resource and data source
- Add `iosxe_dot1x` resource and data source
- Add `arp_timeout`, `spanning_tree_link_type` and `spanning_tree_portfast_trunk` attribute to `iosxe_interface_ethernet` resource and data source
- Add `message_digest_keys` attribute to `iosxe_interface_ospf` resource and data source
- Add `areas` and `passive_interface_default` attributes to `iosxe_ospf_vrf` resource and data source
- Add `iosxe_policy_map` resource and data source
- Add `iosxe_policy_map_event` resource and data source
- Add `accounting_port`, `pac_key` and `automate_tester` attributes to `iosxe_radius` resource and data source
- Add `arp_timeout` attribute to `iosxe_interface_loopback` resource and data source
- Add `ip_arp_inspection` and `ip_dhcp_snooping` attributes to `iosxe_interface_ethernet` resource and data source
- Add `arp_timeout` and `ip_arp_inspection` attributes to `iosxe_interface_port_channel` and `iosxe_interface_port_channel_subinterface` resources and data sources
- Add `areas` attribute to `iosxe_ospf` resource and data source
- Add `iosxe_udld` resource and data source
- Add `iosxe_vtp` resource and data source
- BREAKING CHANGE: Rename `neighbor` attribute to `neighbors` of `iosxe_ospf` resource and data source
- BREAKING CHANGE: Rename `network` attribute to `networks` of `iosxe_ospf` resource and data source
- BREAKING CHANGE: Rename `summary_address` attribute to `summary_addresses` of `iosxe_ospf` resource and data source
- Add `ipv4_unicast_networks_mask` and `ipv4_unicast_networks` attribute to `iosxe_bgp_address_family_ipv4` and `iosxe_bgp_address_family_ipv4_vrf` resources and data sources
- Add `ipv6_unicast_networks` attribute to `iosxe_bgp_address_family_ipv6` and `iosxe_bgp_address_family_ipv6_vrf` resources and data sources

## 0.3.3

- Add `iosxe_aaa` resource and data source
- Add `iosxe_aaa_accounting` resource and data source
- Add `iosxe_aaa_authorization` resource and data source
- Add `iosxe_interface_mpls` resource and data source
- Add `iosxe_interface_ospfv3` resource and data source
- Add `iosxe_interface_tunnel` resource and data source
- Add `iosxe_crypto_ipsec_transform_set` resource and data source
- Add `iosxe_aaa_authentication` resource and data source
- Add `iosxe_crypto_ikev2` resource and data source
- Add `iosxe_crypto_ikev2_proposal` resource and data source
- Add `iosxe_crypto_ipsec_profile` resource and data source
- Add `iosxe_radius_server` resource and data source

## 0.3.2

- Add `auto_qos` attributes to `iosxe_interface_ethernet`, `iosxe_interface_port_channel` and `iosxe_interface_port_channel_subinterface` resources and data sources
- Add `spanning_tree_guard` attribute to `iosxe_interface_ethernet` and `iosxe_interface_port_channel` resources and data sources
- Add `trust_device` attribute to `iosxe_interface_ethernet`, `iosxe_interface_port_channel` and `iosxe_interface_port_channel_subinterface` resources and data sources
- Add `trunk_allowed_vlans_none` attribute to `iosxe_interface_switchport` and `iosxe_template` resources and data sources
- Add `trunk_allowed_vlans_all` attribute to `iosxe_template` resource and data source
- Add `ebgp_multihop` attributes to `iosxe_bgp_neighbor` and `iosxe_bgp_ipv4_unicast_vrf_neighbor` resources and data sources

## 0.3.1

- Fix issue with deletion of servers and peers of `iosxe_ntp` resource

## 0.3.0

- BREAKING CHANGE: Completely revamped the provider based on `github.com/netascode/terraform-provider-iosxe` codebase, replacing all existing resources and data sources
- BREAKING CHANGE: Remove `attributes` map of list items in `iosxe_restconf` resource

## 0.1.1

## 0.1.0

- Initial release

