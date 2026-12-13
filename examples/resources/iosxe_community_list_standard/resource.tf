resource "iosxe_community_list_standard" "example" {
  name = "CLS1"
  entries = [
    {
      entry = "permit 65000:501"
    }
  ]
}
