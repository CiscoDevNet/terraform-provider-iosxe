resource "iosxe_wireless_ap_location" "example" {
  name        = "S3-LOC-TEST"
  description = "NAC test location"
  tag_policy  = "S3-PT-LOC"
  tag_site    = "S3-ST-LOC"
  tag_rf      = "S3-RT-LOC"
  aps = [
    {
      mac = "00:53:00:03:00:01"
    }
  ]
}
