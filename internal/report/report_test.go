package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"testing"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

func TestReportsAndIntegrity(t *testing.T) {
	raw := "host db-private.internal ip 192.0.2.4 IPv6 2001:db8::15 <script>alert(1)</script>"
	sample := h.Sample{
		Time: time.Date(2026, 12, 8, 13, 0, 0, 0, time.FixedZone("+03", 3*3600)),
		OS:   "windows/amd64", Zone: "+03", Hypervisor: h.Detection{Kind: h.ESXi},
		Diagnostics: []h.Diagnostic{
			{Command: "VMware Tools stat swap", Result: "tool failed", PrivateOutput: raw},
			{Command: "VMware Tools stat memlimit", Result: "ok", PrivateOutput: "4294967295 MB"},
		},
	}
	assessment := analysis.Assessment{Severity: analysis.Unknown}
	evidence := Build(sample, assessment, "v1.0.0", false)
	for _, format := range []string{"json", "markdown", "html"} {
		t.Run(format, func(t *testing.T) {
			data, err := Render(format, evidence)
			if err != nil {
				t.Fatal(err)
			}
			for _, secret := range []string{"192.0.2.4", "2001:db8::15", "db-private.internal"} {
				if bytes.Contains(data, []byte(secret)) {
					t.Fatal("identifier leaked")
				}
			}
			if !strings.Contains(html.UnescapeString(string(data)), "+03:00") || !bytes.Contains(data, []byte("4294967295 MB")) {
				t.Fatal("timestamp or safe raw evidence was lost")
			}
			if format == "json" {
				var envelope struct {
					Report json.RawMessage
					SHA256 string
				}
				if err := json.Unmarshal(data, &envelope); err != nil {
					t.Fatal(err)
				}
				if envelope.SHA256 != fmt.Sprintf("%x", sha256.Sum256(envelope.Report)) {
					t.Fatal("JSON digest mismatch")
				}
				return
			}
			marker := "\n**SHA-256:**"
			if format == "html" {
				marker = "<footer>"
			}
			body, checksum, found := strings.Cut(string(data), marker)
			if !found || !strings.Contains(checksum, fmt.Sprintf("%x", sha256.Sum256([]byte(body)))) {
				t.Fatal("document digest mismatch")
			}
		})
	}
	html, err := Render("html", Build(sample, assessment, "v1.0.0", true))
	if err != nil || !bytes.Contains(html, []byte("db-private.internal")) || bytes.Contains(html, []byte("<script>")) {
		t.Fatalf("explicit raw output is not correctly escaped: %v", err)
	}
}
