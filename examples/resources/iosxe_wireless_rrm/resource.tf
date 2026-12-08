resource "iosxe_wireless_rrm" "example" {
  band                       = "dot11-5-ghz-band"
  channel_dca_anchor_time    = 3
  channel_dca_interval       = 1
  channel_dca_sensitivity    = "dca-threshold-high"
  channel_dca_chan_width_max = "dca-ewlc-chan-width-cap-20-mhz"
  channel_load               = true
  channel_noise              = false
  txpower_mode               = "rrm-run-once"
  coverage                   = false
  monitor_measurement        = 600
}
