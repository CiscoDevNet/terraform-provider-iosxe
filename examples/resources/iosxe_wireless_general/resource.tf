resource "iosxe_wireless_general" "example" {
  mfp                                  = true
  mfp_ap_impersonation                 = true
  ap_upgrade_staggered                 = "ap-staggered-upgrade-percent-5"
  ap_upgrade_staggered_client_deauth   = false
  ap_upgrade_staggered_client_steering = false
  disable_client_ipv6                  = true
  feature_usage                        = true
  network_assurance                    = true
  network_assurance_url                = "https://assurance.example.com"
  network_assurance_icap_server_port   = 2000
  multicast                            = true
  multicast_mode                       = true
  multicast_group_ipv4_address         = "239.1.1.1"
  multicast_non_ip                     = true
  broadcast                            = true
  exclusionlist = [
    {
      mac         = "00:00:00:00:00:01"
      description = "NAC-TEST"
    }
  ]
}
