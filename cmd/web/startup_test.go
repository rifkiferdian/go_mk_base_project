package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestStartupBannerUsesConfiguredPort(t *testing.T) {
	for _, tc := range []struct{ address, url string }{
		{"127.0.0.1:8084", "http://127.0.0.1:8084"},
		{"0.0.0.0:9000", "http://localhost:9000"},
		{"[::]:8080", "http://localhost:8080"},
		{"[::1]:3000", "http://[::1]:3000"},
	} {
		var out bytes.Buffer
		writeStartupBanner(&out, tc.address)
		for _, expected := range []string{"APRESI", tc.address, tc.url, "JANGAN TUTUP TERMINAL", "Ctrl+C"} {
			if !strings.Contains(out.String(), expected) {
				t.Fatalf("address %s: banner missing %q", tc.address, expected)
			}
		}
	}
}
