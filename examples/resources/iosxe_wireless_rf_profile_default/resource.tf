resource "iosxe_wireless_rf_profile_default" "example" {
  band                    = "dot11-2-dot-4-ghz-band"
  name                    = "default_rf_24gh"
  data_rate_1m            = "apf-tx-rate-unsupported"
  data_rate_2m            = "apf-tx-rate-unsupported"
  data_rate_5_5m          = "apf-tx-rate-unsupported"
  data_rate_11m           = "apf-tx-rate-unsupported"
  data_rate_6m            = "apf-tx-rate-supported"
  data_rate_9m            = "apf-tx-rate-unsupported"
  data_rate_12m           = "apf-tx-rate-basic"
  data_rate_18m           = "apf-tx-rate-unsupported"
  data_rate_24m           = "apf-tx-rate-basic"
  data_rate_36m           = "apf-tx-rate-unsupported"
  data_rate_48m           = "apf-tx-rate-unsupported"
  data_rate_54m           = "apf-tx-rate-unsupported"
  rx_sop_threshold        = "rrm-ewlc-rxsensop-threshold-custom"
  rx_sop_threshold_custom = -79
  dca_allowed_channels = [
    {
      channel = 2
    }
  ]
  dca_removed_channels = [
    {
      channel = 11
    }
  ]
  channel_foreign = false
  tx_power_max    = 11
  tx_power_min    = 8
}
