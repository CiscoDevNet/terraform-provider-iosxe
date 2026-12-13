resource "iosxe_wireless_country" "example" {
  countries = [
    {
      country_code = "us"
    }
  ]
}
