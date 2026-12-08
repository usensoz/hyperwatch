package report

const markdownBody = `# HyperWatch diagnostic report

- **Timestamp:** {{.Timestamp}} ({{.Measurement.Zone}})
- **Operating system:** {{.Measurement.OS}}
- **Hypervisor:** {{.Measurement.Hypervisor.Kind}}
- **Detection evidence:** {{.Measurement.Hypervisor.Evidence}}
- **HyperWatch version:** {{.Version}}
- **Raw output redacted:** {{.Redacted}}

## Verified measurements

| Metric | Value | Availability | Source or reason |
| --- | ---: | --- | --- |
{{range .Rows}}| {{.Name}} | {{.Value}} | {{.State}} | {{.Source}}{{.Reason}} |
{{end}}
## Calculated statistics

| Statistic | Value |
| --- | --- |
| Ballooned memory | {{pct .Assessment.BalloonPercent}} |
| Reserved memory | {{pct .Assessment.ReservedPercent}} |
| Guest memory utilization | {{pct .Assessment.GuestUtilization}} |
| VMware ratio denominator | {{basis .Assessment.RatioBasis}} |
| Hypervisor swapping | {{.Assessment.Swapping}} |

Firmware-reported capacity and guest-visible RAM describe capacity from inside the guest. A physical memory reservation is a separate VMware setting.

## Severity assessment

**{{.Assessment.Severity}}**

Thresholds (warning / critical): ballooning {{.Assessment.Thresholds.BalloonWarning}}% / {{.Assessment.Thresholds.BalloonCritical}}%, guest utilization {{.Assessment.Thresholds.GuestWarning}}% / {{.Assessment.Thresholds.GuestCritical}}%, hypervisor swap {{.Assessment.Thresholds.SwapWarning}} MiB / {{.Assessment.Thresholds.SwapCritical}} MiB.

{{range .Assessment.Findings}}- **{{.Level}}** — {{.Text}}
{{else}}No threshold or configuration findings recorded.
{{end}}
## Inferred cause

{{if .Assessment.PossibleCause}}{{.Assessment.PossibleCause}}{{else}}No specific host-side cause inferred from the available measurements.{{end}}

## Technical recommendations

{{range .Assessment.Recommendations}}- {{.}}
{{else}}No immediate action indicated by the available measurements.
{{end}}
## Raw diagnostic output

{{range .Measurement.Diagnostics}}**{{.Command}}** ({{.Result}})

{{if .Output}}{{indent .Output}}{{else}}    (no command output){{end}}

{{else}}No VMware Tools command output available.
{{end}}`

const htmlBody = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>HyperWatch diagnostic report</title>
<style>
body{margin:0;color:#171717;background:#fff;font:16px/1.5 system-ui,sans-serif}
main{max-width:880px;margin:2rem auto;padding:0 1rem;overflow-wrap:anywhere}
h1{line-height:1.2} h2{border-bottom:1px solid #bbb;padding-bottom:.3rem}
table{border-collapse:collapse;width:100%} th,td{text-align:left;padding:.4rem;border-bottom:1px solid #ddd}
pre{white-space:pre-wrap;background:#f3f3f3;padding:.75rem} footer{margin-top:2rem;font-size:.9rem}
</style>
</head>
<body>
<main>
<h1>HyperWatch diagnostic report</h1>
<dl>
<dt>Timestamp</dt><dd>{{.Timestamp}} ({{.Measurement.Zone}})</dd>
<dt>Operating system</dt><dd>{{.Measurement.OS}}</dd>
<dt>Hypervisor</dt><dd>{{.Measurement.Hypervisor.Kind}}</dd>
<dt>Detection evidence</dt><dd>{{.Measurement.Hypervisor.Evidence}}</dd>
<dt>HyperWatch version</dt><dd>{{.Version}}</dd>
<dt>Raw output redacted</dt><dd>{{.Redacted}}</dd>
</dl>
<h2>Verified measurements</h2>
<table><thead><tr><th>Metric</th><th>Value</th><th>Availability</th><th>Source or reason</th></tr></thead>
<tbody>{{range .Rows}}<tr><th scope="row">{{.Name}}</th><td>{{.Value}}</td><td>{{.State}}</td><td>{{.Source}}{{.Reason}}</td></tr>{{end}}</tbody>
</table>
<h2>Calculated statistics</h2>
<dl>
<dt>Ballooned memory</dt><dd>{{pct .Assessment.BalloonPercent}}</dd>
<dt>Reserved memory</dt><dd>{{pct .Assessment.ReservedPercent}}</dd>
<dt>Guest memory utilization</dt><dd>{{pct .Assessment.GuestUtilization}}</dd>
<dt>VMware ratio denominator</dt><dd>{{basis .Assessment.RatioBasis}}</dd>
<dt>Hypervisor swapping</dt><dd>{{.Assessment.Swapping}}</dd>
</dl>
<p>Firmware-reported capacity and guest-visible RAM describe capacity from inside the guest. A physical memory reservation is a separate VMware setting.</p>
<h2>Severity assessment</h2>
<p><strong>{{.Assessment.Severity}}</strong></p>
<p>Thresholds (warning / critical): ballooning {{.Assessment.Thresholds.BalloonWarning}}% / {{.Assessment.Thresholds.BalloonCritical}}%, guest utilization {{.Assessment.Thresholds.GuestWarning}}% / {{.Assessment.Thresholds.GuestCritical}}%, hypervisor swap {{.Assessment.Thresholds.SwapWarning}} MiB / {{.Assessment.Thresholds.SwapCritical}} MiB.</p>
{{if .Assessment.Findings}}<ul>{{range .Assessment.Findings}}<li><strong>{{.Level}}</strong> — {{.Text}}</li>{{end}}</ul>{{else}}<p>No threshold or configuration findings recorded.</p>{{end}}
<h2>Inferred cause</h2>
<p>{{if .Assessment.PossibleCause}}{{.Assessment.PossibleCause}}{{else}}No specific host-side cause inferred from the available measurements.{{end}}</p>
<h2>Technical recommendations</h2>
{{if .Assessment.Recommendations}}<ul>{{range .Assessment.Recommendations}}<li>{{.}}</li>{{end}}</ul>{{else}}<p>No immediate action indicated by the available measurements.</p>{{end}}
<h2>Raw diagnostic output</h2>
{{range .Measurement.Diagnostics}}<h3>{{.Command}}</h3><p>{{.Result}}</p><pre>{{if .Output}}{{.Output}}{{else}}(no command output){{end}}</pre>
{{else}}<p>No VMware Tools command output available.</p>{{end}}`
