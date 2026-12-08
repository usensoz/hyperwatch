package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/usensoz/hyperwatch/internal/config"
)

func parse(command string, args []string, out io.Writer) (options, error) {
	opts := options{settings: config.Defaults(), format: "text", limit: 20}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		fmt.Fprintf(out, "Usage: hyperwatch %s [options]\n\n", command)
		flags.SetOutput(out)
		flags.PrintDefaults()
		flags.SetOutput(io.Discard)
	}

	if command == "report" {
		opts.format = "markdown"
		flags.BoolVar(&opts.private, "include-identifiers", false, "include unredacted VMware Tools output")
		flags.StringVar(&opts.format, "format", opts.format, "json, markdown or html")
	} else {
		flags.StringVar(&opts.format, "format", opts.format, "text or json (watch emits newline-delimited JSON)")
	}
	flags.String("config", "", "read defaults from a JSON configuration file")
	if command != "history" {
		t := &opts.settings.Thresholds
		flags.Float64Var(&t.BalloonWarning, "balloon-warning", t.BalloonWarning, "balloon warning threshold in percent")
		flags.Float64Var(&t.BalloonCritical, "balloon-critical", t.BalloonCritical, "balloon critical threshold in percent")
		flags.Float64Var(&t.GuestWarning, "guest-warning", t.GuestWarning, "guest utilization warning threshold in percent")
		flags.Float64Var(&t.GuestCritical, "guest-critical", t.GuestCritical, "guest utilization critical threshold in percent")
		flags.Uint64Var(&t.SwapWarning, "swap-warning", t.SwapWarning, "hypervisor swap warning threshold in MiB")
		flags.Uint64Var(&t.SwapCritical, "swap-critical", t.SwapCritical, "hypervisor swap critical threshold in MiB")
		flags.StringVar(&opts.settings.CommandTimeout, "command-timeout", opts.settings.CommandTimeout, "timeout for each VMware command")
		flags.StringVar(&opts.settings.Toolbox, "vmware-toolbox", opts.settings.Toolbox, "absolute path to a trusted VMware Toolbox binary")
	}
	if command == "history" || command == "watch" {
		flags.StringVar(&opts.settings.HistoryDir, "history-dir", opts.settings.HistoryDir, "directory containing watch logs")
		flags.StringVar(&opts.settings.LogFormat, "log-format", opts.settings.LogFormat, "persisted history format (json or csv)")
		flags.IntVar(&opts.settings.Keep, "keep", opts.settings.Keep, "number of rotated history files to retain or read")
	}
	if command == "watch" {
		flags.StringVar(&opts.settings.Interval, "interval", opts.settings.Interval, "time between samples")
		flags.Int64Var(&opts.settings.RotateBytes, "rotate-bytes", opts.settings.RotateBytes, "maximum bytes per log segment")
		flags.IntVar(&opts.count, "count", 0, "stop after this many samples (0 runs continuously)")
		flags.BoolVar(&opts.noLog, "no-log", false, "display samples without saving history")
	}
	if command == "history" {
		flags.IntVar(&opts.limit, "limit", opts.limit, "maximum recent rows to display (0 shows statistics only)")
	}

	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}

	if path := flags.Lookup("config").Value.String(); path != "" {
		settings, err := config.Load(path)
		if err != nil {
			return opts, err
		}
		// Capture explicit values, install config defaults, then reapply CLI
		// flags to the same addresses within opts.settings.
		overrides := make(map[string]string)
		flags.Visit(func(f *flag.Flag) { overrides[f.Name] = f.Value.String() })
		opts.settings = settings
		for name, value := range overrides {
			if err := flags.Set(name, value); err != nil {
				return opts, err
			}
		}
	}

	formats := "text json"
	if command == "report" {
		formats = "json markdown html"
	}
	validFormat := false
	for _, format := range strings.Fields(formats) {
		validFormat = validFormat || opts.format == format
	}
	if !validFormat {
		return opts, fmt.Errorf("invalid format %q; choose %s", opts.format, formats)
	}
	if opts.count < 0 || opts.limit < 0 || opts.limit > 10000 {
		return opts, errors.New("count must be nonnegative and history limit must be between 0 and 10000")
	}
	return opts, nil
}
