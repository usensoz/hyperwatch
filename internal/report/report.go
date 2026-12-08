// Package report renders diagnostic evidence and attaches an integrity digest.
package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	"github.com/usensoz/hyperwatch/internal/collectors"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
)

type Evidence struct {
	Schema      int                 `json:"schema_version"`
	Version     string              `json:"hyperwatch_version"`
	Redacted    bool                `json:"redacted"`
	Measurement h.Sample            `json:"verified_measurements"`
	Assessment  analysis.Assessment `json:"assessment"`
}

type view struct {
	Evidence
	Rows      []row
	Timestamp string
}

type row struct {
	Name   string
	Value  string
	State  h.Availability
	Source string
	Reason string
}

func Build(sample h.Sample, assessment analysis.Assessment, version string, includeIdentifiers bool) Evidence {
	diagnostics := make([]h.Diagnostic, 0, len(sample.Diagnostics))
	for _, entry := range sample.Diagnostics {
		if includeIdentifiers {
			entry.Output = entry.PrivateOutput
		} else {
			entry.Output = collectors.SafeRaw(entry.Command, entry.PrivateOutput)
			if entry.PrivateOutput == "" {
				entry.Output = collectors.SafeRaw(entry.Command, entry.Output)
			}
		}
		entry.PrivateOutput = ""
		diagnostics = append(diagnostics, entry)
	}
	sample.Diagnostics = diagnostics
	return Evidence{Schema: 1, Version: version, Redacted: !includeIdentifiers, Measurement: sample, Assessment: assessment}
}

func Render(format string, e Evidence) ([]byte, error) {
	if format == "json" {
		payload, err := json.Marshal(e)
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256(payload)
		return []byte(fmt.Sprintf("{\n  \"report\": %s,\n  \"sha256\": \"%x\"\n}\n", payload, digest)), nil
	}

	display := view{Evidence: e, Timestamp: e.Measurement.Time.Format(time.RFC3339Nano)}
	for _, metric := range h.Metrics {
		value := e.Measurement.Metrics[metric.Key]
		display.Rows = append(display.Rows, row{metric.Label, MetricValue(value), value.State, value.Source, value.Reason})
	}
	var buf bytes.Buffer
	var err error
	switch format {
	case "markdown":
		err = markdownReport.Execute(&buf, display)
	case "html":
		err = htmlReport.Execute(&buf, display)
	default:
		return nil, fmt.Errorf("unknown report format %q", format)
	}
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(buf.Bytes())
	if format == "markdown" {
		fmt.Fprintf(&buf, "\n**SHA-256:** `%x`\n", digest)
	} else {
		fmt.Fprintf(&buf, "<footer>SHA-256: <code>%x</code></footer>\n</main>\n</body>\n</html>\n", digest)
	}
	return buf.Bytes(), nil
}

func MetricValue(m h.Metric) string {
	switch {
	case m.State == h.Unlimited:
		return "Unlimited"
	case m.Value == nil:
		return "—"
	case m.Unit == "bytes":
		return Bytes(*m.Value)
	default:
		return fmt.Sprintf("%d %s", *m.Value, m.Unit)
	}
}

func Bytes(value uint64) string {
	const gib = 1 << 30
	if value >= gib {
		return fmt.Sprintf("%.2f GiB", float64(value)/gib)
	}
	return fmt.Sprintf("%.2f MiB", float64(value)/(1<<20))
}

func Percent(value *float64) string {
	if value == nil {
		return "Unavailable"
	}
	return fmt.Sprintf("%.2f%%", *value)
}

func ratioBasis(value string) string {
	switch value {
	case h.Configured:
		return "Firmware-reported configured capacity"
	case h.GuestTotal:
		return "Guest-visible RAM (estimate)"
	default:
		return "Unavailable"
	}
}

func indentLines(value string) string {
	return "    " + strings.ReplaceAll(value, "\n", "\n    ")
}

var markdownReport = texttemplate.Must(texttemplate.New("markdown").Funcs(texttemplate.FuncMap{
	"pct": Percent, "basis": ratioBasis, "indent": indentLines,
}).Parse(markdownBody))

var htmlReport = template.Must(template.New("html").Funcs(template.FuncMap{
	"pct": Percent, "basis": ratioBasis,
}).Parse(htmlBody))
