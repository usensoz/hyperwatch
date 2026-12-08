# Architecture

| Package | Role |
| --- | --- |
| `cmd/hyperwatch` | Commands, flag parsing, output and terminal refresh |
| `internal/config` | JSON configuration and validation |
| `internal/detection` | SMBIOS, firmware and x86 CPUID classification |
| `internal/hypervisor` | Measurement, availability and detection data types |
| `internal/collectors` | Guest memory and VMware guest statistics |
| `internal/probe` | Bounded local process execution |
| `internal/analysis` | Ratios, threshold policy and inference |
| `internal/monitor` | Sampling, transitions and streaming statistics |
| `internal/storage` | Rotation, writer locks and retained history |
| `internal/report` | Redaction and static evidence rendering |

## Collection and availability

Windows uses kernel APIs and firmware registry values available on Server 2012 R2. Linux reads procfs, sysfs and SMBIOS when permissions allow. The x86 CPUID signature supplements firmware evidence. On ARM64, detection depends on firmware and exposed device-tree identifiers. A Hyper-V-compatible CPU signature on its own cannot distinguish a guest from a physical Windows system with Hyper-V or VBS enabled.

VMware Toolbox commands are local guest calls. HyperWatch uses `vmware-checkvm -p` where installed to distinguish Workstation and ESXi. Successful ESX-only memory stats also identify ESXi. Workstation and non-VMware platforms have no comparable host-memory collection in this release. Missing Tools, failed probes and unavailable metrics remain visible in the output.

HyperWatch looks for VMware Tools under standard installation paths and on an absolute PATH entry. Standard open-vm-tools Toolbox releases do not expose shares as a public `stat` subcommand. HyperWatch can use the official Guest SDK on Windows and on Linux builds compiled with `-tags vmware_guestlib` when the library is installed. Stock Linux release binaries stay free of cgo dependencies. The SDK shares call runs in a separate timed process. Memory quantities use bytes internally and MiB/GiB in human-readable output, corresponding to VMware's binary `MB` figures.

A virtual machine can change between sequential Toolbox calls. Treat a sample as a short collection window. Individual metric states, source labels and the report show what was available. Guest memory pressure is independent of host-side causation. For a VMware healthy result, guest utilization, ballooning percentage, hypervisor swap, reservation and limit must all be available. Bare-metal health can be assessed from guest memory alone. Zero reservation can trigger a warning by itself. A recovery event requires a healthy observation after a warning or critical condition, even if intervening samples are unknown.

## Integrity and redaction

Reports include the local timestamp with numeric UTC offset, timezone abbreviation, OS, hypervisor evidence, raw VMware replies where safe, and technical recommendations. Recognized raw replies are deliberately narrow. Free-form command output can contain IP addresses, hostnames and other identifiers, so it is replaced in default reports. Use `report --include-identifiers` only when you intend to disclose the unredacted Toolbox output. The report does not collect hostnames, IP addresses, usernames or hardware serial numbers as inventory fields.

The SHA-256 digest detects accidental changes. Anyone who can modify the report can also recompute it.

| Format | Bytes included in SHA-256 |
| --- | --- |
| JSON | The exact bytes of the `report` object value, from its opening `{` through its closing `}` |
| Markdown | All starting bytes before the newline that introduces the final `**SHA-256:**` line |
| HTML | All starting bytes before the final `<footer>SHA-256:` element |

Keep the original emitted bytes for verification. An editor, pretty printer or shell can change encoding, line endings or whitespace.

## References

- [VMware Tools documentation](https://techdocs2-prod.adobecqms.net/content/dam/broadcom/techdocs/us/en/pdf/vmware/vsphere/vmware-tools/vmware-tools-11-1-0.pdf)
- [open-vm-tools Toolbox stat implementation](https://github.com/vmware/open-vm-tools/blob/master/open-vm-tools/toolbox/toolboxcmd-stat.c)
- [VMware vSphere Guest API](https://developer.broadcom.com/xapis/vsphere-guest-api/latest/)
- [Broadcom VMware platform identification](https://knowledge.broadcom.com/external/article/342553/determining-the-vmware-platform-on-which.html)
