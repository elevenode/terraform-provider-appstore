terraform {
  required_providers {
    appstore = {
      source  = "elevenode/appstore"
    }
  }
}

provider "appstore" { }

resource "appstore_bundle_identifier" "this" {
  name       = "Terraform Test Bundle Identifier"
  identifier = "com.elevenode.test.workflow"
  capabilities = ["APPLE_ID_AUTH"]
}

resource "appstore_provisioning_profile" "this" {
  name       = "Terraform Test Provisioning Profile"
  bundle_identifier_id = appstore_bundle_identifier.this.id
  type = "IOS_APP_STORE"
  certificate_ids = [data.appstore_certificate.by_id.id]
}

data "appstore_certificate" "by_id" {
  id = "4XCGTCVKZ7"
}

data "appstore_certificate" "by_serial_number" {
  serial_number = data.appstore_certificate.by_id.serial_number
}