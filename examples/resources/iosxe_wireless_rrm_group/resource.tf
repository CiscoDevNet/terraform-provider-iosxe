resource "iosxe_wireless_rrm_group" "example" {
  band       = "dot11-5-ghz-band"
  group_mode = "rrm-leader"
}
