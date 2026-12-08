resource "iosxe_wireless_dot11_band" "example" {
  band                                               = "dot11-2-dot-4-ghz-band"
  edca_parameters                                    = "edca-fastlane"
  edca_parameters_client_load_based                  = false
  cac_voice_acm                                      = true
  cac_voice_max_bandwidth                            = 50
  cac_voice_sip                                      = true
  cac_media_stream_acm                               = true
  cac_media_stream_max_bandwidth                     = 10
  media_stream_multicast_direct                      = true
  media_stream_multicast_direct_admission_besteffort = true
  media_stream_video_redirect                        = true
  rrm_tpc_tpcv1_chan_aware                           = true
  rrm_channel_cleanair_event                         = true
  tsm                                                = true
  dtpc                                               = false
  cleanair_device                                    = false
  cleanair_alarm_air_quality                         = true
  cleanair_alarm_device                              = true
  cleanair_device_inv                                = false
  cleanair_alarm_device_inv                          = true
  cleanair_device_jammer                             = false
  cleanair_alarm_device_jammer                       = true
  cleanair_device_nonstd                             = false
  cleanair_alarm_device_nonstd                       = true
}
