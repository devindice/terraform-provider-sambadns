---
page_title: "sambadns Provider"
description: |-
  Manage DNS records on Windows (Active Directory) and Samba DNS servers with samba-tool, including wildcard records.
---

# sambadns Provider

Manages DNS records on Windows (Active Directory) and Samba DNS servers by running `samba-tool dns` from the machine where Terraform runs. `samba-tool` speaks the MS-DNSP RPC protocol directly, so no WinRM or SSH connection to the server is needed, and wildcard records work.

## Requirements

- `samba-tool` on the machine that runs Terraform (package `samba-common-bin` on Debian and Ubuntu).
- Network access from that machine to the DNS server over RPC.
- An Active Directory account allowed to manage DNS records.

## Example Usage

```terraform
terraform {
  required_providers {
    sambadns = {
      source  = "devindice/sambadns"
      version = "~> 1.0"
    }
  }
}

provider "sambadns" {
  username = "terraform@EXAMPLE.COM"
  password = var.sambadns_password
}

resource "sambadns_record" "web" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "web"
  type       = "A"
  value      = "192.0.2.10"
}
```

## Authentication

Give the username with its realm, for example `terraform@EXAMPLE.COM`.

Both settings can come from the environment instead of the configuration. When an environment variable is set, it takes precedence over the value in the provider block.

- `SAMBADNS_USERNAME`
- `SAMBADNS_PASSWORD`

The provider passes the credentials to `samba-tool` on its command line, so they are visible in the process list of the machine running Terraform while a command runs. Run Terraform on a machine you trust.

## Schema

### Required

- `username` (String) Username for `samba-tool`, including the realm. Can also be set with `SAMBADNS_USERNAME`.
- `password` (String, Sensitive) Password for `samba-tool`. Can also be set with `SAMBADNS_PASSWORD`.
