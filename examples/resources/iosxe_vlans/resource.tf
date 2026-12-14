resource "iosxe_vlans" "example" {
  items = {
    "123" = {
      name     = "Vlan123"
      shutdown = false
    }
  }
}
