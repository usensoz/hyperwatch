# HyperWatch

**Your allocated RAM is not necessarily your available RAM.**

HyperWatch is a local, read-only virtualization and memory diagnostic CLI for Windows and Linux. It measures what the guest can observe and produces evidence for hosting-provider support. It has no account, telemetry, API keys or cloud requirement.

## Quick start

Download the archive for your OS and architecture from [GitHub Releases](https://github.com/usensoz/hyperwatch/releases). Extract it and run `./hyperwatch` on Linux or `.\hyperwatch.exe` in PowerShell.

```text
hyperwatch scan
hyperwatch status --format json
hyperwatch watch --interval 30s
hyperwatch watch --interval 10s --log-format csv
hyperwatch history --log-format csv
hyperwatch report --format markdown
hyperwatch report --format html
hyperwatch report --format json
hyperwatch version
hyperwatch --help
```

Redirect report output to a file. On Windows Server 2012 R2, use **cmd.exe** to preserve the exact output bytes for the checksum.

```bat
hyperwatch.exe report --format html > hyperwatch-report.html
```

Pass `--help` after a command to see its flags. A JSON config file is optional. See [configuration](docs/configuration.md) for precedence, threshold flags and storage paths.

## What it measures

HyperWatch identifies VMware ESXi, VMware Workstation, Microsoft Hyper-V, KVM/QEMU and VirtualBox using guest-visible evidence. It reports generic VMware when the product is ambiguous, bare metal when supported indicators agree, and unknown when evidence is insufficient. Nested virtualization and masked firmware can affect detection.

| Measurement | Source |
| --- | --- |
| Configured guest RAM | Firmware memory inventory, when visible inside the guest |
| Guest-visible and available RAM | `GlobalMemoryStatusEx` on Windows, `/proc/meminfo` on Linux |
| VMware reservation, limit, ballooning and hypervisor swap | VMware Tools or open-vm-tools Toolbox |
| VMware memory shares | Toolbox when exposed, or VMware Guest SDK where supported |

Firmware-reported capacity can differ from OS-visible memory. A reservation is a separate VMware setting. HyperWatch uses configured capacity as the ratio denominator and labels guest-visible RAM as an estimate when used as a fallback. It interprets the VMware limit value `4294967295 MB` as **Unlimited**. The guest's swap or page file is distinct from VMware hypervisor swap.

The project classifies unavailable and unsupported measurements explicitly. This release provides guest memory pressure analysis on the other detected platforms. It does not retrieve their host-side reservations, balloons or swap. Linux virtual machines may restrict access to SMBIOS tables. Inside a Linux container, OS-visible RAM may reflect the enclosing host or VM and is not a cgroup limit.

## Severity and exit codes

Default warning and critical thresholds are 10% and 30% for ballooning, 85% and 95% for guest utilization, and 1 MiB and 512 MiB for VMware swap. Thresholds are inclusive. A zero VMware reservation is a configuration warning and does not establish overselling or misconduct. Ballooning and hypervisor swapping show reclamation. Identifying the host-side cause requires provider-side evidence.

| Exit | Meaning |
| ---: | --- |
| 0 | Healthy snapshot, or successful report, watch, history, help or version command |
| 1 | Operational error |
| 2 | Invalid arguments or configuration |
| 3 | Warning snapshot |
| 4 | Critical snapshot |
| 5 | Unknown snapshot because available signals did not establish health or a threshold breach |

`scan` and `status` use snapshot exit codes. `report` writes the severity into the document and exits successfully when it generates the requested report. `watch` records severity transitions, recovery, and session peaks. `history` streams retained log segments and summarizes measured values without counting missing readings as zero.

## Case study

The [published VMware ballooning case study](https://github.com/usensoz/technical-articles/blob/1302a109d299da7afb34559bdbb7e4f981f846b3/README.md) supplies the anonymized [test fixtures](tests/testdata).

| VMware statistic | Before | After |
| --- | ---: | ---: |
| Limit | 20,480 MiB | Unlimited |
| Reservation | 0 MiB | 20,480 MiB |
| Ballooned | 13,311 MiB (64.995%) | 0 MiB |
| Hypervisor swap | 1,032 MiB | 0 MiB |

The integration test replays the Toolbox values, verifies the critical condition, and verifies recovery when the post-remediation VMware values and healthy guest readings are available. Guest OS readings in that test are synthetic. See [architecture](docs/architecture.md) for the report integrity format and collection limitations.

## Platforms and builds

Release targets are Windows `amd64`, `386` and `arm64`, and Linux `amd64`, `386` and `arm64`. Windows Server 2012 R2 is the compatibility target for the Windows `amd64` build. Runtime tests on legacy Windows and an actual ESXi guest require access to those environments. See [Go 1.20 release notes](https://go.dev/doc/go1.20#windows) and the [Go Windows support matrix](https://go.dev/wiki/Windows).

The build uses **Go 1.20.14**. That toolchain is outside upstream security support. The default build is dependency-free and has no network functionality. Linux has an optional `vmware_guestlib` build tag for native shares. See [contributing](CONTRIBUTING.md) for the exact commands.

Hosted release assets include `SHA256SUMS.txt`. Compare the archive's digest with the listed value using `sha256sum` on Linux or `certutil -hashfile <archive> SHA256` on Windows Server 2012 R2.

MIT © 2026 [Umut Şensöz](https://zelrah.dev)

## Support

If you find my work useful, you can support the continued development of this project on [Buy Me a Coffee](https://buymeacoffee.com/usensoz).
