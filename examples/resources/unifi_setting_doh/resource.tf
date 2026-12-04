resource "unifi_setting_doh" "example" {
  # Valid options: "off", "auto", "manual", "custom"
  state        = "manual"
  server_names = ["cloudflare", "google"]

  # Specify the site (optional, defaults to site configured in provider, otherwise "default")
  # site = "default"
}
