resource "iosxe_wireless_rf_profile" "example" {
  name                           = "S2-RF-5GHz-Test"
  band                           = "dot11-5-ghz-band"
  description                    = "5GHz RF Profile"
  data_rate_1m                   = "apf-tx-rate-supported"
  data_rate_2m                   = "apf-tx-rate-supported"
  data_rate_5_5m                 = "apf-tx-rate-supported"
  data_rate_11m                  = "apf-tx-rate-supported"
  data_rate_6m                   = "apf-tx-rate-basic"
  data_rate_9m                   = "apf-tx-rate-unsupported"
  data_rate_12m                  = "apf-tx-rate-basic"
  data_rate_18m                  = "apf-tx-rate-basic"
  data_rate_24m                  = "apf-tx-rate-basic"
  data_rate_36m                  = "apf-tx-rate-basic"
  data_rate_48m                  = "apf-tx-rate-basic"
  data_rate_54m                  = "apf-tx-rate-basic"
  band_select_client_rssi        = -85
  band_select_client_mid_rssi    = -75
  band_select_cycle_count        = 3
  band_select_cycle_threshold    = 300
  band_select_expire_dual_band   = 80
  band_select_expire_suppression = 30
  mcs_rates = [
    {
      index  = 15
      enable = false
    }
  ]
  dca_allowed_channels = [
    {
      channel = 36
    }
  ]
  coverage_data_rssi_threshold         = -75
  coverage_voice_rssi_threshold        = -75
  coverage_level_global                = 5
  load_balancing_window                = 7
  load_balancing_denial                = 5
  max_clients                          = 100
  tx_power_v1_threshold                = -65
  tx_power_max                         = 20
  tx_power_min                         = 7
  trap_threshold_clients               = 20
  trap_threshold_interference          = 15
  trap_threshold_noise                 = -60
  trap_threshold_utilization           = 70
  high_density_rx_sop_threshold        = "rrm-ewlc-rxsensop-threshold-custom"
  high_density_rx_sop_threshold_custom = -79
  dca_removed_channels = [
    {
      channel = 100
    }
  ]
  channel_foreign       = false
  channel_chan_width    = "rf-dca-chan-width-20-mhz"
  channel_zero_wait_dfs = true
}
