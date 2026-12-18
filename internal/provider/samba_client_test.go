package provider

import "testing"

const multiAOutput = `  Name=app, Records=3, Children=0
    A: 192.0.2.11 (flags=f0, serial=110, ttl=900)
    A: 192.0.2.12 (flags=f0, serial=110, ttl=900)
    A: 192.0.2.13 (flags=f0, serial=110, ttl=900)
`

func TestParseQueryOutputAllMultiA(t *testing.T) {
	records, err := parseQueryOutputAll(multiAOutput, "dns", "example.com", "app", "A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 records, got %d", len(records))
	}
	want := []string{"192.0.2.11", "192.0.2.12", "192.0.2.13"}
	for i, w := range want {
		if records[i].Value != w {
			t.Errorf("record %d: expected %s, got %s", i, w, records[i].Value)
		}
		if records[i].TTL != 900 {
			t.Errorf("record %d: expected ttl 900, got %d", i, records[i].TTL)
		}
	}
}

const cnameOutput = `  Name=app-backend, Records=1, Children=0
    CNAME: app-01.example.com. (flags=f0, serial=42, ttl=900)
`

func TestParseQueryOutputAllSingleCNAME(t *testing.T) {
	records, err := parseQueryOutputAll(cnameOutput, "dns", "example.com", "app-backend", "CNAME")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].Value != "app-01.example.com." {
		t.Errorf("unexpected value: %s", records[0].Value)
	}
}

func TestParseQueryOutputAllMissingType(t *testing.T) {
	if _, err := parseQueryOutputAll(cnameOutput, "dns", "example.com", "app-backend", "A"); err == nil {
		t.Fatal("expected error for missing record type")
	}
}

func TestValuesEquivalent(t *testing.T) {
	cases := []struct {
		recordType, a, b string
		want             bool
	}{
		{"A", "10.0.0.1", "10.0.0.1", true},
		{"A", "10.0.0.1", "10.0.0.2", false},
		{"CNAME", "host.example.com.", "host.example.com", true},
		{"AAAA", "2001:db8::1", "2001:0db8:0000:0000:0000:0000:0000:0001", true},
		{"TXT", `"a"`, "'a'", false},
	}
	for _, c := range cases {
		if got := valuesEquivalent(c.recordType, c.a, c.b); got != c.want {
			t.Errorf("valuesEquivalent(%s, %q, %q) = %v, want %v", c.recordType, c.a, c.b, got, c.want)
		}
	}
}
