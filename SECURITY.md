# Security policy

The latest stable HyperWatch release is maintained. The legacy Go 1.20.14 toolchain is outside upstream security support. HyperWatch uses local read-only probes and does not run a network service.

Report a suspected vulnerability privately via [Umut Şensöz’s website](https://zelrah.dev). Include the HyperWatch version, OS and architecture, sanitized reproduction steps, and expected impact. Use a redacted evidence report and keep identifying information out of any public issue.

Run VMware Tools from a trusted installation. The `--vmware-toolbox` override is intended for a trusted local executable. Keep the configuration and history directory under your control. HyperWatch limits the duration and size of diagnostic command output and does not require administrator or root permissions.
