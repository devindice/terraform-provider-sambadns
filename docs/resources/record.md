---
page_title: "sambadns_record Resource - sambadns"
description: |-
  Manages a DNS record, or every A or AAAA record on one name, via samba-tool.
---

# sambadns_record (Resource)

Manages a DNS record via `samba-tool`. Supports wildcard names.

A resource is identified by server, zone, name and type. Use **one resource per name and type**. To put several addresses on one name, list them all in `values` on a single resource; do not declare several resources for the same name and type.

## Example Usage

### A record

```terraform
resource "sambadns_record" "web" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "web"
  type       = "A"
  value      = "192.0.2.10"
}
```

### Several addresses on one name

```terraform
resource "sambadns_record" "cluster" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "myapp"
  type       = "A"
  values     = ["192.0.2.11", "192.0.2.12", "192.0.2.13"]
}
```

The resource owns every A record on `myapp`. An address added to the name outside Terraform shows up as a change on the next plan and is removed on apply.

### CNAME record

```terraform
resource "sambadns_record" "www" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "www"
  type       = "CNAME"
  value      = "web.example.com"
}
```

### Wildcard CNAME

```terraform
resource "sambadns_record" "wildcard" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "*.myapp"
  type       = "CNAME"
  value      = "loadbalancer.example.com"
}
```

### AAAA record

```terraform
resource "sambadns_record" "ipv6" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "ipv6host"
  type       = "AAAA"
  value      = "2001:db8::1"
}
```

### MX record

```terraform
resource "sambadns_record" "mail" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "@"
  type       = "MX"
  value      = "mail.example.com 10"
}
```

### TXT record

```terraform
resource "sambadns_record" "spf" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "@"
  type       = "TXT"
  value      = "v=spf1 -all"
}
```

## Schema

### Required

- `dns_server` (String) DNS server hostname, for example `dc01.example.com`. Changing this creates a new resource.
- `zone` (String) DNS zone name, for example `example.com`. Changing this creates a new resource.
- `name` (String) Record name within the zone. Use `@` for the zone itself and `*` for wildcards, for example `*.myapp`. Changing this creates a new resource.
- `type` (String) Record type: `A`, `AAAA`, `CNAME`, `TXT`, `MX`, `PTR`, `SRV` or `NS`. Changing this creates a new resource.

Exactly one of `value` and `values` must be set.

### Optional

- `value` (String) The record value. For `A` and `AAAA` an IP address, for `CNAME` a host name, for `MX` `hostname priority`.
- `values` (Set of String) Every value on this name and type. `A` and `AAAA` only. Available from version 1.0.3.
- `ttl` (Number) Read from the server. The provider does not set a TTL when it creates a record; records get the zone's default.

### Read-Only

- `id` (String) `dns_server/zone/name/type`.

## Value formats

- **AAAA**: short and expanded forms of an address in `value` are treated as equal.
- **CNAME**: a trailing dot on `value` is ignored, so `web.example.com` and `web.example.com.` are equal.
- **MX**: `hostname priority`, for example `mail.example.com 10`.

## Behaviour to know about

- **Changing a value** deletes the old record and creates the new one. With `values`, only the addresses that changed are added or removed.
- **A record that already exists** with the same value is taken over on create without an error. If the name holds a different value and the type allows only one (a CNAME, for example), create fails.
- **A record changed outside Terraform** shows as a change on the next plan.

## Import

Import uses the resource ID, `dns_server/zone/name/type`:

```shell
terraform import sambadns_record.web "dc01.example.com/example.com/web/A"
terraform import sambadns_record.wildcard "dc01.example.com/example.com/*.myapp/CNAME"
```

If the name holds several records of that type, they are imported into `values`.
