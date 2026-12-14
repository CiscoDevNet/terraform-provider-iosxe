resource "iosxe_static_routes" "example" {
  items = {
    "5.5.5.5;255.255.255.255" = {
      next_hops = [
        {
          next_hop  = "6.6.6.6"
          distance  = 10
          global    = false
          name      = "Route1"
          permanent = true
          tag       = 100
        }
      ]
    }
  }
}
