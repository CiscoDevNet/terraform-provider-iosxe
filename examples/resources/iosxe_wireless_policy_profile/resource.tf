resource "iosxe_wireless_policy_profile" "example" {
  policy_profile_name   = "S2-PP-CORP"
  description           = "S2 Corporate users"
  status                = true
  vlan                  = "100"
  aaa_override          = true
  nac                   = true
  nac_type              = "nac-support-radius"
  session_timeout       = 3600
  idle_timeout          = 600
  exclusionlist_timeout = 180
  dhcp_tlv_caching      = true
  http_tlv_caching      = true
  ipv4_flow_monitors_input = [
    {
      name = "S2-AVC-MON-IN"
    }
  ]
  ipv4_flow_monitors_output = [
    {
      name = "S2-AVC-MON-OUT"
    }
  ]
  ipv6_flow_monitors_input = [
    {
      name = "S2-AVC6-MON-IN"
    }
  ]
  ipv6_flow_monitors_output = [
    {
      name = "S2-AVC6-MON-OUT"
    }
  ]
  autoqos_mode       = "autoqos-voice"
  ipv4_dhcp_required = true
  ipv4_arp_proxy     = true
  radius_profiling   = true
  accounting_interim = false
  exclusionlist      = false
  multicast_vlan     = 200
  mobility_anchors = [
    {
      ip       = "192.0.2.10"
      priority = "export-anchor-primary"
    }
  ]
}
