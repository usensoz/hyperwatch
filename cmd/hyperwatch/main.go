package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/usensoz/hyperwatch/internal/analysis"
	"github.com/usensoz/hyperwatch/internal/collectors"
	"github.com/usensoz/hyperwatch/internal/config"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/report"
	"github.com/usensoz/hyperwatch/internal/storage"
)

var version = "dev"

const help = `HyperWatch — Your allocated RAM is not necessarily your available RAM.

Usage: hyperwatch <command> [options]

  scan      Detect the hypervisor and collect a detailed snapshot
  status    Collect a snapshot with a concise assessment
  watch     Sample continuously, display status and save local history
  report    Generate a diagnostic report in JSON, Markdown or HTML
  history   Summarize retained watch logs and recent samples
  version   Print the HyperWatch version

Use hyperwatch <command> --help for command options.
`

type options struct {
	settings config.Settings
	format   string
	count    int
	limit    int
	noLog    bool
	private  bool
}

type snapshot struct {
	Measurement h.Sample            `json:"measurement"`
	Assessment  analysis.Assessment `json:"assessment"`
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == collectors.SharesProbeArgument {
		os.Exit(collectors.RunSharesProbe(os.Args[2], os.Stdout))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, out, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, err := io.WriteString(out, help)
		return result(stderr, 0, err)
	}
	command := args[0]
	switch command {
	case "version":
		return versionCommand(args[1:], out, stderr)
	case "scan", "status", "report", "watch", "history":
	default:
		fmt.Fprintf(stderr, "hyperwatch: unknown command %q\n", command)
		return 2
	}

	opts, err := parse(command, args[1:], out)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "hyperwatch:", err)
		return 2
	}
	interval, timeout, err := opts.settings.Validate()
	if err != nil {
		fmt.Fprintln(stderr, "hyperwatch:", err)
		return 2
	}
	store := storage.Store{
		Dir: opts.settings.HistoryDir, Format: opts.settings.LogFormat,
		RotateBytes: opts.settings.RotateBytes, Keep: opts.settings.Keep,
	}
	if (command == "history" || (command == "watch" && !opts.noLog)) && store.Dir == "" {
		fmt.Fprintln(stderr, "hyperwatch: no default history directory; specify --history-dir")
		return 2
	}
	if command == "history" {
		return result(stderr, 0, showHistory(out, store, opts.format, opts.limit))
	}

	collector := collectors.New(timeout, opts.settings.Toolbox)
	if command == "watch" {
		return result(stderr, 0, watch(ctx, &collector, interval, store, opts, out))
	}

	sample := collector.Collect(ctx)
	if ctx.Err() != nil {
		return result(stderr, 0, ctx.Err())
	}
	assessment := analysis.Evaluate(sample, opts.settings.Thresholds)
	if command == "report" {
		evidence := report.Build(sample, assessment, version, opts.private)
		contents, err := report.Render(opts.format, evidence)
		if err == nil {
			_, err = out.Write(contents)
		}
		return result(stderr, 0, err)
	}
	if opts.format == "json" {
		if command == "status" {
			sample.Diagnostics = nil
		}
		err = json.NewEncoder(out).Encode(snapshot{sample, assessment})
	} else {
		err = writeSnapshot(out, sample, assessment, command == "scan")
	}
	return result(stderr, severityCode(assessment.Severity), err)
}

func result(stderr io.Writer, code int, err error) int {
	if err != nil {
		fmt.Fprintln(stderr, "hyperwatch:", err)
		return 1
	}
	return code
}

func severityCode(severity analysis.Severity) int {
	switch severity {
	case analysis.Healthy:
		return 0
	case analysis.Warning:
		return 3
	case analysis.Critical:
		return 4
	default:
		return 5
	}
}

func versionCommand(args []string, out, stderr io.Writer) int {
	flags := flag.NewFlagSet("version", flag.ContinueOnError)
	flags.SetOutput(stderr)
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || (*format != "text" && *format != "json") {
		fmt.Fprintln(stderr, "hyperwatch: use version [--format text|json]")
		return 2
	}
	if *format == "json" {
		return result(stderr, 0, json.NewEncoder(out).Encode(map[string]string{"version": version}))
	}
	_, err := fmt.Fprintf(out, "HyperWatch %s\n", version)
	return result(stderr, 0, err)
}
