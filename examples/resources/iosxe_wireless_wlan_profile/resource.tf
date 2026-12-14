resource "iosxe_wireless_wlan_profile" "example" {
  profile_name                    = "S1-CORP-PSK"
  wlan_id                         = 10
  ssid                            = "S1-CORP-PSK"
  wlan_status                     = true
  broadcast_ssid                  = false
  ccx_aironet_ie                  = true
  peer_blocking                   = "p2p-blocking-action-drop"
  security_wpa_akm_dot1x          = false
  security_wpa_akm_psk            = true
  security_wpa_akm_ft_psk         = true
  security_pmf                    = "apf-vap-pmf-optional"
  security_wpa_psk_key_format     = "key-hex"
  security_wpa_psk_key_encryption = "clear"
  security_wpa_psk_key            = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
  security_web_auth               = true
  security_ft                     = "dot11r-enabled"
  security_ft_over_the_ds         = true
  load_balance                    = true
  wmm                             = "apf-vap-wme-required"
  radio_policies = [
    {
      band = "dot11-5-ghz-band"
    }
  ]
  bss_transition                 = false
  bss_max_idle                   = false
  dms                            = false
  assisted_roaming_neighbor_list = false
  okc                            = false
  chd                            = false
  channel_scan_defer_priority_0  = true
  channel_scan_defer_priority_1  = true
  channel_scan_defer_priority_2  = true
  channel_scan_defer_priority_3  = true
  channel_scan_defer_priority_4  = true
  channel_scan_defer_priority_5  = false
  channel_scan_defer_priority_6  = false
  channel_scan_defer_priority_7  = true
  dot11ax_target_waketime        = true
  dot11ax_twt_broadcast_support  = true
  media_stream_multicast_direct  = true
  multicast_buffer_enable        = true
  multicast_buffer_value         = 45
}
