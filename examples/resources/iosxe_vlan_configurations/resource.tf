resource "iosxe_vlan_configurations" "example" {
  items = {
    "123" = {
      evpn_instance_legacy     = 123
      evpn_instance_vni_legacy = 10123
    }
  }
}
