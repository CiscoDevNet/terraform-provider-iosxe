resource "iosxe_access_list_ipv6" "example" {
  name = "V6ACL1"
  entries = [
    {
      sequence             = 10
      ace_rule_action      = "permit"
      ace_rule_protocol    = "tcp"
      source_address       = "2001:DB8::"
      source_wildcard_bits = "::FFFF:FFFF:FFFF:FFFF"
      destination_any      = true
    }
  ]
}
