resource "iosxe_interface_ethernets" "example" {
  items = {
    "GigabitEthernet;3" = {
      mtu                            = 1600
      bandwidth                      = 1000000
      description                    = "My Interface Description"
      shutdown                       = false
      ip_proxy_arp                   = false
      ip_redirects                   = false
      ip_unreachables                = false
      ipv4_address                   = "15.1.1.1"
      ipv4_address_mask              = "255.255.255.252"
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
      source_template = [
        {
          template_name = "TEMP1"
          merge         = false
        }
      ]
      ipv6_enable             = true
      ipv6_mtu                = 1300
      ipv6_nd_ra_suppress_all = true
      ipv6_address_dhcp       = true
      ipv6_link_local_addresses = [
        {
          address    = "fe80::9656:d028:8652:66b6"
          link_local = true
        }
      ]
      ipv6_addresses = [
        {
          prefix = "2001:DB8::/32"
          eui_64 = true
        }
      ]
      crypto_map                     = "CMAP1"
      arp_timeout                    = 300
      spanning_tree_link_type        = "point-to-point"
      bpduguard_enable               = false
      bpduguard_disable              = false
      spanning_tree_portfast         = true
      spanning_tree_portfast_disable = false
      spanning_tree_portfast_trunk   = true
      spanning_tree_portfast_edge    = false
      negotiation_auto               = false
      ip_flow_monitors = [
        {
          name      = "MON1"
          direction = "input"
        }
      ]
      load_interval                            = 30
      snmp_trap_link_status                    = false
      logging_event_link_status_enable         = false
      cdp_enable                               = true
      cdp_tlv_location                         = false
      cdp_tlv_server_location                  = false
      ip_nat_inside                            = true
      ip_verify_unicast_source_reachable_via   = "rx"
      ip_verify_unicast_source_allow_self_ping = true
      ip_verify_unicast_source_allow_default   = true
      carrier_delay_msec                       = 250
      hold_queues = [
        {
          direction    = "in"
          queue_length = 50
        }
      ]
      ip_igmp_version                                           = 3
      access_session_monitor                                    = true
      storm_control_broadcast_level_rising_threshold            = 10.5
      storm_control_broadcast_level_falling_threshold           = 8.5
      storm_control_broadcast_level_bps_rising_threshold        = "10k"
      storm_control_broadcast_level_bps_falling_threshold       = "8k"
      storm_control_broadcast_level_pps_rising_threshold        = "10k"
      storm_control_broadcast_level_pps_falling_threshold       = "8k"
      storm_control_multicast_level_rising_threshold            = 10.5
      storm_control_multicast_level_falling_threshold           = 8.5
      storm_control_multicast_level_bps_rising_threshold        = "10k"
      storm_control_multicast_level_bps_falling_threshold       = "8k"
      storm_control_multicast_level_pps_rising_threshold        = "10k"
      storm_control_multicast_level_pps_falling_threshold       = "8k"
      storm_control_unicast_level_rising_threshold              = 10.5
      storm_control_unicast_level_falling_threshold             = 8.5
      storm_control_unicast_level_bps_rising_threshold          = "10k"
      storm_control_unicast_level_bps_falling_threshold         = "8k"
      storm_control_unicast_level_pps_rising_threshold          = "10k"
      storm_control_unicast_level_pps_falling_threshold         = "8k"
      storm_control_unknown_unicast_level_rising_threshold      = 10.5
      storm_control_unknown_unicast_level_falling_threshold     = 8.5
      storm_control_unknown_unicast_level_bps_rising_threshold  = "10k"
      storm_control_unknown_unicast_level_bps_falling_threshold = "8k"
      storm_control_unknown_unicast_level_pps_rising_threshold  = "10k"
      storm_control_unknown_unicast_level_pps_falling_threshold = "8k"
      storm_control_action_shutdown                             = true
      storm_control_action_trap                                 = true
    }
  }
}
