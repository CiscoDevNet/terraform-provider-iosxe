resource "iosxe_interface_tunnels" "example" {
  items = {
    "90" = {
      description             = "My Interface Description"
      shutdown                = false
      ip_proxy_arp            = false
      ip_redirects            = false
      ip_unreachables         = false
      vrf_forwarding          = "VRF1"
      ipv6_enable             = true
      ipv6_mtu                = 1300
      ipv6_nd_ra_suppress_all = true
      ipv6_address_dhcp       = true
      ipv6_link_local_addresses = [
        {
          address    = "fe80::9656:d028:8652:66ba"
          link_local = true
        }
      ]
      ipv6_addresses = [
        {
          prefix = "2005:DB8::/32"
          eui_64 = true
        }
      ]
      tunnel_destination_ipv4        = "2.2.2.2"
      crypto_map                     = "CMAP1"
      arp_timeout                    = 300
      ipv4_address                   = "10.2.1.1"
      ipv4_address_mask              = "255.255.255.0"
      ip_mtu                         = 1200
      ip_dhcp_relay_source_interface = "Loopback100"
      ip_access_group_in_enable      = true
      ip_access_group_in             = "1"
      ip_access_group_out_enable     = true
      ip_access_group_out            = "1"
      helper_addresses = [
        {
          address = "10.10.10.10"
          global  = false
          vrf     = "VRF1"
        }
      ]
      bfd_template                     = "bfd_template1"
      bfd_enable                       = true
      bfd_local_address                = "1.2.3.4"
      load_interval                    = 30
      snmp_trap_link_status            = false
      logging_event_link_status_enable = true
      tunnel_vrf                       = "VRF1"
      ip_igmp_version                  = 3
      ip_tcp_adjust_mss                = 1400
      bandwidth                        = 1000000
      tunnel_bandwidth_transmit        = 1000
      tunnel_bandwidth_receive         = 1000
    }
  }
}
