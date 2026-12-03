resource "iosxe_wireless_exclusion_list" "example" {
  mac_address = "02:00:00:00:00:01"
  description = "Managed by Terraform"
}
