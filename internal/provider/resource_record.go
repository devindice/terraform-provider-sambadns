package provider

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// normalizeIPv6 expands an IPv6 address to its full form for comparison
// e.g., "2001:db8::1" -> "2001:0db8:0000:0000:0000:0000:0000:0001"
func normalizeIPv6(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ip // Return as-is if not a valid IP
	}
	// Check if it's IPv6 (To16 returns 16 bytes for both, but To4 returns nil for IPv6)
	if parsed.To4() != nil {
		return ip // It's IPv4, return as-is
	}
	// Expand to full IPv6 format
	ipv6 := parsed.To16()
	if ipv6 == nil {
		return ip
	}
	// Format as 8 groups of 4 hex digits
	return fmt.Sprintf("%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x",
		ipv6[0], ipv6[1], ipv6[2], ipv6[3],
		ipv6[4], ipv6[5], ipv6[6], ipv6[7],
		ipv6[8], ipv6[9], ipv6[10], ipv6[11],
		ipv6[12], ipv6[13], ipv6[14], ipv6[15])
}

// valuesEquivalent reports whether two record values are the same modulo
// server-side formatting differences:
// - AAAA: IPv6 short form vs expanded form
// - CNAME: with/without trailing dot (FQDN format)
func valuesEquivalent(recordType, a, b string) bool {
	switch strings.ToUpper(recordType) {
	case "AAAA":
		return normalizeIPv6(a) == normalizeIPv6(b)
	case "CNAME":
		// Normalize trailing dots - DNS returns FQDN with dot, users often omit it
		return strings.TrimSuffix(a, ".") == strings.TrimSuffix(b, ".")
	default:
		return a == b
	}
}

// suppressValueDiff handles format differences between config and DNS server response
func suppressValueDiff(k, old, new string, d *schema.ResourceData) bool {
	recordType := strings.ToUpper(d.Get("type").(string))
	if recordType != "AAAA" && recordType != "CNAME" {
		return false
	}
	return valuesEquivalent(recordType, old, new)
}

func resourceRecord() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a DNS record via samba-tool (MS-DNSP RPC). Supports wildcard records.",

		CreateContext: resourceRecordCreate,
		ReadContext:   resourceRecordRead,
		UpdateContext: resourceRecordUpdate,
		DeleteContext: resourceRecordDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
			if v, ok := d.GetOk("values"); ok && v.(*schema.Set).Len() > 0 {
				recordType := strings.ToUpper(d.Get("type").(string))
				if recordType != "A" && recordType != "AAAA" {
					return fmt.Errorf("values is only supported for A and AAAA records (multi-value RRsets); %s records must use value", recordType)
				}
			}
			return nil
		},

		Schema: map[string]*schema.Schema{
			"dns_server": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "DNS server hostname (e.g., dns.example.com).",
			},
			"zone": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "DNS zone name (e.g., example.com).",
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Record name. Use * for wildcards (e.g., *.myapp, *.sub.myapp).",
			},
			"type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
				ValidateFunc: validation.StringInSlice([]string{
					"A", "AAAA", "CNAME", "TXT", "MX", "PTR", "SRV", "NS",
				}, true),
				StateFunc:   func(v interface{}) string { return strings.ToUpper(v.(string)) },
				Description: "Record type (A, AAAA, CNAME, TXT, MX, PTR, SRV, NS).",
			},
			"value": {
				Type:             schema.TypeString,
				Optional:         true,
				ExactlyOneOf:     []string{"value", "values"},
				DiffSuppressFunc: suppressValueDiff,
				Description:      "Record value. For A: IP address, CNAME: FQDN, MX: priority hostname, etc. Exactly one of value or values must be set.",
			},
			"values": {
				Type:         schema.TypeSet,
				Optional:     true,
				MinItems:     1,
				Elem:         &schema.Schema{Type: schema.TypeString},
				ExactlyOneOf: []string{"value", "values"},
				Description: "All values of the RRset on this name/type, e.g. one IP per node " +
					"for a round-robin A record. This is the RFC-valid way to publish a " +
					"multi-node cluster name (multiple A records on one name), unlike " +
					"multiple CNAMEs which RFC 1034 §3.6.2 forbids. Only A and AAAA. " +
					"The resource owns the whole RRset: values added outside Terraform " +
					"show up as drift.",
			},
			"ttl": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Time to live in seconds. Defaults to zone default (typically 3600).",
			},
		},
	}
}

// buildID creates a unique resource ID
func buildID(server, zone, name, recordType string) string {
	return fmt.Sprintf("%s/%s/%s/%s", server, zone, name, strings.ToUpper(recordType))
}

// parseID extracts components from resource ID
func parseID(id string) (server, zone, name, recordType string, err error) {
	parts := strings.SplitN(id, "/", 4)
	if len(parts) != 4 {
		return "", "", "", "", fmt.Errorf("invalid ID format: %s (expected server/zone/name/type)", id)
	}
	return parts[0], parts[1], parts[2], parts[3], nil
}

// configuredValues returns the list of values to manage, whether the config
// uses the single value attribute or the multi-value values set.
func configuredValues(value string, values *schema.Set) []string {
	if values != nil && values.Len() > 0 {
		list := make([]string, 0, values.Len())
		for _, v := range values.List() {
			list = append(list, v.(string))
		}
		return list
	}
	if value != "" {
		return []string{value}
	}
	return nil
}

func resourceRecordCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*apiClient).client

	record := DNSRecord{
		Server: d.Get("dns_server").(string),
		Zone:   d.Get("zone").(string),
		Name:   d.Get("name").(string),
		Type:   strings.ToUpper(d.Get("type").(string)),
	}

	for _, v := range configuredValues(d.Get("value").(string), d.Get("values").(*schema.Set)) {
		record.Value = v
		if err := c.CreateRecord(record); err != nil {
			return diag.FromErr(fmt.Errorf("failed to create record (value %s): %w", v, err))
		}
	}

	d.SetId(buildID(record.Server, record.Zone, record.Name, record.Type))

	// Read back to get computed values like TTL
	return resourceRecordRead(ctx, d, m)
}

func resourceRecordRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*apiClient).client

	server, zone, name, recordType, err := parseID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	records, err := c.QueryRecordAll(server, zone, name, recordType)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to query record: %w", err))
	}

	if len(records) == 0 {
		// Record doesn't exist, remove from state
		d.SetId("")
		return nil
	}

	d.Set("dns_server", records[0].Server)
	d.Set("zone", records[0].Zone)
	d.Set("name", records[0].Name)
	d.Set("type", records[0].Type)
	d.Set("ttl", records[0].TTL)

	// Multi-value mode when the state/config uses values, or on import of a
	// name that already holds several records.
	multiMode := d.Get("values").(*schema.Set).Len() > 0 ||
		(d.Get("value").(string) == "" && len(records) > 1)

	if multiMode {
		vals := make([]interface{}, 0, len(records))
		for _, r := range records {
			vals = append(vals, r.Value)
		}
		d.Set("values", schema.NewSet(schema.HashString, vals))
		d.Set("value", "")
	} else {
		// Single-value mode: report the stored form of our value if it is
		// still present; otherwise the first record, which surfaces the drift.
		current := d.Get("value").(string)
		found := records[0].Value
		for _, r := range records {
			if valuesEquivalent(recordType, r.Value, current) {
				found = r.Value
				break
			}
		}
		d.Set("value", found)
	}

	return nil
}

// containsEquivalent reports whether list holds a value equivalent to want.
func containsEquivalent(recordType string, list []string, want string) bool {
	for _, v := range list {
		if valuesEquivalent(recordType, v, want) {
			return true
		}
	}
	return false
}

func resourceRecordUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*apiClient).client

	if d.HasChange("value") || d.HasChange("values") {
		server := d.Get("dns_server").(string)
		zone := d.Get("zone").(string)
		name := d.Get("name").(string)
		recordType := strings.ToUpper(d.Get("type").(string))

		oldValue, newValue := d.GetChange("value")
		oldValues, newValues := d.GetChange("values")
		oldList := configuredValues(oldValue.(string), oldValues.(*schema.Set))
		newList := configuredValues(newValue.(string), newValues.(*schema.Set))
		multiMode := oldValues.(*schema.Set).Len() > 0

		// Delete values that are no longer configured, using the stored form
		// (query output can differ in format from the configured value).
		for _, v := range oldList {
			if containsEquivalent(recordType, newList, v) {
				continue
			}
			stored, found, err := c.ResolveStoredValue(server, zone, name, recordType, v, multiMode)
			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to query record for update: %w", err))
			}
			if !found {
				continue // already gone
			}
			oldRecord := DNSRecord{
				Server: server,
				Zone:   zone,
				Name:   name,
				Type:   recordType,
				Value:  stored,
			}
			if err := c.DeleteRecord(oldRecord); err != nil {
				return diag.FromErr(fmt.Errorf("failed to delete old record (value %s): %w", stored, err))
			}
		}

		// Create newly configured values
		for _, v := range newList {
			if containsEquivalent(recordType, oldList, v) {
				continue
			}
			newRecord := DNSRecord{
				Server: server,
				Zone:   zone,
				Name:   name,
				Type:   recordType,
				Value:  v,
			}
			if err := c.CreateRecord(newRecord); err != nil {
				return diag.FromErr(fmt.Errorf("failed to create new record (value %s): %w", v, err))
			}
		}
	}

	return resourceRecordRead(ctx, d, m)
}

func resourceRecordDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(*apiClient).client

	server := d.Get("dns_server").(string)
	zone := d.Get("zone").(string)
	name := d.Get("name").(string)
	recordType := strings.ToUpper(d.Get("type").(string))

	multiMode := d.Get("values").(*schema.Set).Len() > 0
	for _, v := range configuredValues(d.Get("value").(string), d.Get("values").(*schema.Set)) {
		// Resolve the actual stored value (may differ in format from config)
		stored, found, err := c.ResolveStoredValue(server, zone, name, recordType, v, multiMode)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to query record for deletion: %w", err))
		}
		if !found {
			continue // already gone
		}
		record := DNSRecord{
			Server: server,
			Zone:   zone,
			Name:   name,
			Type:   recordType,
			Value:  stored,
		}
		if err := c.DeleteRecord(record); err != nil {
			return diag.FromErr(fmt.Errorf("failed to delete record (value %s): %w", stored, err))
		}
	}

	d.SetId("")
	return nil
}
