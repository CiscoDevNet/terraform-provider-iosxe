resource "iosxe_static_routes_vrfs" "example" {
  items = {
    "VRF1" = {
      routes = [
        {
          prefix = "6.6.6.6"
          mask   = "255.255.255.255"
          next_hops = [
            {
              next_hop  = "7.7.7.7"
              distance  = 10
              global    = false
              name      = "Route1"
              permanent = true
              tag       = 100
            }
          ]
        }
      ]
    }
  }
}
