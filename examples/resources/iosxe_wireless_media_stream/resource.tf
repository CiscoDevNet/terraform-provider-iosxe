resource "iosxe_wireless_media_stream" "example" {
  multicast_direct = true
  groups = [
    {
      name             = "NAC-MS-TEST"
      start_ip_address = "239.10.10.1"
      end_ip_address   = "239.10.10.20"
      max_bandwidth    = 2000
      violation        = 1
    }
  ]
}
