---
page_title: "sambadns_record Data Source - sambadns"
description: |-
  Reads an existing DNS record via samba-tool.
---

# sambadns_record (Data Source)

Reads an existing DNS record via `samba-tool` without managing it. The read fails if the record does not exist.

If the name holds several records of the requested type, `value` is the first one the server returns.

## Example Usage

```terraform
data "sambadns_record" "existing" {
  dns_server = "dc01.example.com"
  zone       = "example.com"
  name       = "web"
  type       = "A"
}

output "web_ip" {
  value = data.sambadns_record.existing.value
}
```

## Schema

### Required

- `dns_server` (String) DNS server hostname, for example `dc01.example.com`.
- `zone` (String) DNS zone name, for example `example.com`.
- `name` (String) Record name to look up.
- `type` (String) Record type: `A`, `AAAA`, `CNAME`, `TXT`, `MX`, `PTR`, `SRV` or `NS`.

### Read-Only

- `id` (String) `dns_server/zone/name/type`.
- `value` (String) The record value.
- `ttl` (Number) Time to live in seconds.
