resource "unifi_setting_mdns" "example" {
  # Valid options: "all", "some", "none"
  enabled_for             = "some"
  enabled_for_network_ids = [unifi_network.iot.id, unifi_network.personal.id]

  # Specify the site (optional, defaults to site configured in provider, otherwise "default")
  # site = "default"
}
