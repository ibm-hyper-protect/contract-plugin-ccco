<!--
Copyright (c) 2026 IBM Corp.
All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
-->

# Contract CLI Plugin for CCCO - Command Reference

## Introduction

`contract-plugin-ccco` is a [Contract CLI](https://github.com/ibm-hyper-protect/contract-cli) plugin for IBM Confidential Computing Containers for Red Hat OpenShift Container Platform (CCCO). This document is the reference for every command the plugin provides: usage, flags and examples.

For the Go API that backs these commands, see the [Public API documentation](../pkg/docs/README.md).

## Table of Contents

- [Installation](#installation)
- [Invoking the Plugin](#invoking-the-plugin)
- [Commands](#commands)
  - [initdata](#initdata)
- [Releases and Updates](#releases-and-updates)
- [Troubleshooting](#troubleshooting)

## Installation

```bash
# Latest release
contract-cli plugin install github.com/ibm-hyper-protect/contract-plugin-ccco

# A specific release
contract-cli plugin install github.com/ibm-hyper-protect/contract-plugin-ccco@v1.0.0

# A local build
make build
contract-cli plugin install ./build/contract-plugin-ccco
```

`contract-cli` picks the release asset `contract-plugin-ccco-<os>-<arch>[.exe]` that matches your platform and verifies it against the SHA-256 digest in the release's `checksums.txt`. The binary is installed to `~/.contract-cli/plugins/contract-plugin-ccco`.

Useful follow-up commands:

```bash
contract-cli plugin list              # show installed plugins and versions
contract-cli plugin update ccco       # update to the latest release
contract-cli plugin uninstall ccco    # remove the plugin
```

See the [Plugin Developer Guide](https://github.com/ibm-hyper-protect/contract-cli/blob/main/docs/plugins.md) for the full installation rules, including `--insecure`.

## Invoking the Plugin

Plugin commands run under the `ccco` sub-command of `contract-cli`:

```bash
contract-cli ccco <command> [flags]
```

The plugin binary cannot be run directly. `contract-cli` sets the `CONTRACT_CLI_PLUGIN=1` environment variable when it dispatches, and the plugin exits with `Error: this plugin must be run through contract-cli` if the variable is missing.

## Commands

### initdata
Create initdata annotation from signed and encrypted contract for IBM Confidential Computing Containers for Red Hat OpenShift Container Platform. Supports both Peer Pod and Baremetal solutions, and optionally embeds extra root certificates into the `cdh.toml` section.

#### Usage

```bash
contract-cli ccco initdata [flags]
```

#### Flags

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--in` | string | Yes | Path to signed & encrypted contract YAML file (use `-` for standard input) |
| `--sehdr` | string | No | Path to SE header binary file (.bin) for baremetal solution |
| `--extra_root_certificates` | string (repeatable) | No | Path to a PEM certificate file to embed in `cdh.toml` `extra_root_certificates`. Can be specified multiple times for multiple certs |
| `--out` | string | No | Path to store gzipped & encoded initdata value |
| `-h, --help` | - | No | Display help information |

#### Examples

**Create initdata for Peer Pod solution:**
```bash
contract-cli ccco initdata --in signed_encrypted_contract.yaml
```

**Create initdata for Baremetal solution with SE header binary:**
```bash
contract-cli ccco initdata \
  --in signed_encrypted_contract.yaml \
  --sehdr se-header.bin \
  --out initdata.txt
```

**Embed a single extra root certificate:**
```bash
contract-cli ccco initdata \
  --in signed_encrypted_contract.yaml \
  --extra_root_certificates root-ca.pem \
  --out initdata.txt
```

**Embed multiple extra root certificates:**
```bash
contract-cli ccco initdata \
  --in signed_encrypted_contract.yaml \
  --extra_root_certificates root-ca1.pem \
  --extra_root_certificates root-ca2.pem \
  --out initdata.txt
```

**Baremetal with SE header and extra root certificates:**
```bash
contract-cli ccco initdata \
  --in signed_encrypted_contract.yaml \
  --sehdr se-header.bin \
  --extra_root_certificates root-ca1.pem \
  --extra_root_certificates root-ca2.pem \
  --out initdata.txt
```

**Using standard input:**
```bash
cat signed_encrypted_contract.yaml | contract-cli ccco initdata --in -
```

#### Notes

- With `--sehdr`, the command generates initdata for baremetal solution
- Without `--sehdr`, the command generates initdata for Peer Pod solution
- The SE header binary file is automatically encoded to base64 before being included in the initdata
- When `--extra_root_certificates` is provided, the certificates are embedded in a `cdh.toml` entry inside the initdata with an `aa.toml` entry included automatically
- `--extra_root_certificates` can be specified multiple times to include more than one certificate
- The contract, SE header and certificates are embedded in TOML strings without escaping, so the command fails with a `must not contain` error if any of them contains `'''` (certificates also must not contain `"""`). Valid PEM certificates and signed contracts never do
- Output is gzipped and base64 encoded, ready to use as an initdata annotation

#### Migrating from `contract-cli initdata`

The command, flags and output are identical to the built-in `contract-cli initdata`. Only the invocation prefix changes:

| Before | After |
|--------|-------|
| `contract-cli initdata ...` | `contract-cli ccco initdata ...` |

Sample inputs and the expected outputs are in [`samples/ccco/`](../samples/ccco).

---

## Releases and Updates

Every merge to `main` that contains a releasable conventional commit (`feat:`, `fix:`, ...) produces a new GitHub release automatically. Each release carries:

| Asset | Description |
|-------|-------------|
| `contract-plugin-ccco-linux-amd64`, `-arm64`, `-s390x`, `-ppc64le` | Linux binaries |
| `contract-plugin-ccco-darwin-amd64`, `-arm64` | macOS binaries |
| `contract-plugin-ccco-windows-amd64.exe`, `-arm64.exe` | Windows binaries |
| `checksums.txt` | SHA-256 digests of the binaries above |

The binary prints its version on a single line when invoked through `contract-cli`, and `contract-cli plugin list` displays it.

See [MAINTAINERS.md](../MAINTAINERS.md) for the release process.

## Troubleshooting

| Symptom | Cause and fix |
|---------|---------------|
| `Error: this plugin must be run through contract-cli` | The binary was run directly. Use `contract-cli ccco ...` |
| `contract-cli` reports an unknown command `ccco` | The plugin is not installed. Run `contract-cli plugin list`, then install it |
| Install fails with a checksum error | `checksums.txt` is missing from the release or does not list your platform's asset. Do not use `--insecure` unless you trust the source |
| `required parameter is empty` | The contract read from `--in` was empty |
| `unable to encode SE header binary to base64: required parameter is empty` | The file given to `--sehdr` is empty |
