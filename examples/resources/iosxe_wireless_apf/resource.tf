resource "iosxe_wireless_apf" "example" {
  rf_network                                        = "NAC-TEST"
  probe_limit                                       = 10
  probe_limit_interval                              = 1000
  load_balance_ap_method_rf                         = true
  client_onboarding_event                           = true
  mgmt_via_wireless                                 = true
  security_dot1x_eapol_key_timeout                  = 2000
  security_dot1x_eapol_key_retries                  = 3
  security_dot1x_group_key_interval                 = 7200
  security_dot1x_max_login_ignore_identity_response = true
  fra_interval                                      = 4
  priming_controller                                = true
  tag_persistency                                   = true
}
