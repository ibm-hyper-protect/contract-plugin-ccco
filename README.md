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

# Contract CLI Plugin for CCCO

[![Build & Test](https://github.com/ibm-hyper-protect/contract-plugin-ccco/actions/workflows/build.yml/badge.svg)](https://github.com/ibm-hyper-protect/contract-plugin-ccco/actions/workflows/build.yml)
[![Release](https://github.com/ibm-hyper-protect/contract-plugin-ccco/actions/workflows/release.yml/badge.svg)](https://github.com/ibm-hyper-protect/contract-plugin-ccco/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/ibm-hyper-protect/contract-plugin-ccco?include_prereleases)](https://github.com/ibm-hyper-protect/contract-plugin-ccco/releases/latest)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

A [Contract CLI](https://github.com/ibm-hyper-protect/contract-cli) plugin for IBM Confidential Computing Containers for Red Hat OpenShift Container Platform (CCCO).

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Usage](#usage)
- [Using as a Go Library](#using-as-a-go-library)
- [Documentation](#documentation)
- [Development](#development)
- [Releases](#releases)
- [Related Projects](#related-projects)
- [Contributing](#contributing)
- [License](#license)
- [Support](#support)

## Overview

This plugin adds CCCO-specific commands to `contract-cli`. Once installed, they are available under the `ccco` sub-command:

```bash
contract-cli ccco <command> [flags]
```

The plugin follows the [Contract CLI Plugin Developer Guide](https://github.com/ibm-hyper-protect/contract-cli/blob/main/docs/plugins.md). It is a standalone binary, named `contract-plugin-ccco`, that `contract-cli` discovers in `~/.contract-cli/plugins/` and dispatches to. It cannot be run directly.

### What is IBM Confidential Computing?

IBM Confidential Computing services protect data in use by leveraging the IBM Secure Execution for Linux feature on IBM Z and LinuxONE hardware. Each deployment is configured through a **contract** — an encrypted YAML definition file that specifies workload, environment, and attestation settings.

## Features

- **`initdata`** — Generate the gzipped and Base64-encoded initdata annotation from a signed and encrypted contract
  - Peer Pod and Baremetal solutions
  - Optional embedding of extra root certificates into `cdh.toml`
  - Reads the contract from a file or standard input
- **`sealed-secret`** — Generate a sealed secret for the `env` or `workload` section of a contract
  - AES-256-GCM encryption with RSA key wrapping and RSA-SHA512 signing
  - Generates new key pairs, or uses your own `--encryptionkey` and `--signingkey`
  - Prints JSON to standard output, or writes the sealed secret and keys to files
- **Go library** — The same logic is available to Go programs through `pkg/initdata` and `pkg/sealedsecret`
- **Prebuilt binaries** for Linux (amd64, arm64, s390x, ppc64le), macOS (amd64, arm64) and Windows (amd64, arm64), each published with a SHA-256 checksum and a CycloneDX SBOM

## Installation

### Prerequisites

[Contract CLI](https://github.com/ibm-hyper-protect/contract-cli) with plugin support must be installed first.

### Install the plugin

```bash
contract-cli plugin install github.com/ibm-hyper-protect/contract-plugin-ccco
```

`contract-cli` downloads the binary matching your OS and architecture from the latest GitHub release, verifies it against the `checksums.txt` published with that release, and installs it into `~/.contract-cli/plugins/`.

### Verify the installation

```bash
contract-cli plugin list
```

### Update or remove

```bash
contract-cli plugin update ccco
contract-cli plugin uninstall ccco
```

### Install from a local build

```bash
make build
contract-cli plugin install ./build/contract-plugin-ccco
```

## Quick Start

**Peer Pod solution:**

```bash
contract-cli ccco initdata --in signed_encrypted_contract.yaml
```

**Baremetal solution (with SE header):**

```bash
contract-cli ccco initdata \
  --in signed_encrypted_contract.yaml \
  --sehdr se-header.bin \
  --out initdata.txt
```

**With extra root certificates:**

```bash
contract-cli ccco initdata \
  --in signed_encrypted_contract.yaml \
  --extra_root_certificates root-ca1.pem \
  --extra_root_certificates root-ca2.pem \
  --out initdata.txt
```

**From standard input:**

```bash
cat signed_encrypted_contract.yaml | contract-cli ccco initdata --in -
```

**Seal a secret for the `workload` section of a contract:**

```bash
contract-cli ccco sealed-secret --in "my-database-password" --type workload --out sealed_secret.txt
```

## Usage

### initdata

```bash
contract-cli ccco initdata [flags]
```

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--in` | string | Yes | Path to signed & encrypted contract YAML file (use `-` for standard input) |
| `--sehdr` | string | No | Path to SE header binary file (.bin) for baremetal solution |
| `--extra_root_certificates` | string (repeatable) | No | Path to a PEM certificate file to embed in `cdh.toml` `extra_root_certificates`. Can be specified multiple times for multiple certs |
| `--out` | string | No | Path to store gzipped & encoded initdata value |
| `-h, --help` | - | No | Display help information |

See the [command reference](docs/README.md) for details.

### sealed-secret

```bash
contract-cli ccco sealed-secret [flags]
```

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--in` | string | Yes | Secret for sealing (provide as string or file path, use `-` for standard input) |
| `--type` | string | Yes | Type of secret: `env` for the env section of a contract or `workload` for the workload section |
| `--out` | string | No | 1 or 3 comma-separated output file paths: `<sealed-secret>[,<decryption-key>,<verification-key>]`. Omit to print JSON to stdout |
| `--encryptionkey` | string | No | Path to an RSA private key for encryption (a new key is generated if not provided) |
| `--signingkey` | string | No | Path to an RSA private key for signing (a new key is generated if not provided) |
| `-h, --help` | - | No | Display help information |

See the [command reference](docs/README.md) for details.

## Using as a Go Library

The command logic is exposed as public Go packages:

```go
import (
    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/sealedsecret"
)

encoded, inputSHA256, outputSHA256, err := initdata.CccoInitdata(contractYAML, "", nil)

sealed, decryptionKey, verificationKey, inputSHA256, outputSHA256, err := sealedsecret.CccoSealedSecret("my-secret", "workload", "", "")
```

`initdata.CccoInitdata` has the same signature and behavior as `contract.CccoInitdata`, and `sealedsecret.CccoSealedSecret` as `secrets.CccoSealedSecret`, in [contract-go](https://github.com/ibm-hyper-protect/contract-go). See the [API documentation](pkg/docs/README.md).

## Documentation

| Document | Description |
|----------|-------------|
| [Command Reference](docs/README.md) | Usage, flags and examples for every plugin command |
| [Public API](pkg/docs/README.md) | Go API reference for `pkg/initdata` and `pkg/sealedsecret` |
| [Plugin Developer Guide](https://github.com/ibm-hyper-protect/contract-cli/blob/main/docs/plugins.md) | How `contract-cli` plugins are built, named, released and installed |
| [Contributing](CONTRIBUTING.md) | How to contribute |
| [Maintainers](MAINTAINERS.md) | Release process |

## Development

### Prerequisites

- Go 1.27.4 or later
- [GoReleaser](https://goreleaser.com/) (only for `make snapshot` / `make release-local`)

### Make targets

| Target | Description |
|--------|-------------|
| `make build` | Build `build/contract-plugin-ccco` |
| `make test` | Run tests with coverage |
| `make test-race` | Run tests with the race detector and coverage (needs a C toolchain, as used in CI) |
| `make fmt` | Format the code |
| `make tidy` | Run `go mod tidy` |
| `make snapshot` | Build all release binaries locally without publishing |
| `make clean` | Remove build artifacts |

### Running the plugin locally

`contract-cli` sets `CONTRACT_CLI_PLUGIN=1` when it dispatches to a plugin, and the plugin refuses to run without it. To test the binary through `contract-cli`, install it from the local path as shown in [Installation](#install-from-a-local-build).

### Project layout

```
main.go              Entry point; checks the contract-cli handshake
cmd/                 Cobra command definitions: one file per command, plus the root command
lib/                 CLI-facing logic for each command: flag validation, file I/O, output
pkg/                 Public Go API, importable by other projects
common/              Code shared by all commands, such as help and error templates
samples/             Sample inputs and expected outputs
docs/                Command reference
pkg/docs/            Public API reference
```

| Directory | Purpose |
|-----------|---------|
| `cmd/` | Defines the Cobra commands and their flags, and wires them to the logic in `lib/`. It holds no business logic. |
| `lib/` | Implementation of each command. It validates flags, reads files or standard input, calls the public API in `pkg/`, and prints the result. |
| `pkg/` | The public Go API. It takes plain values and returns plain values, with no flag or file handling, so other Go programs can import it directly. |
| `common/` | Helpers shared by all commands, so their help and error output stay consistent. |

Each command has a sub-package of the same name under `lib/` and `pkg/` (for example `lib/initdata/` and `pkg/initdata/`). To add a command, put its Cobra definition in `cmd/`, its CLI logic in `lib/<command>/`, and, if it should be reusable from Go, its API in `pkg/<command>/`.

## Releases

Releases are automated. A pull request merged to `main` with a conventional commit title (`feat:`, `fix:`, ...) triggers [semantic-release](https://semantic-release.gitbook.io/), which tags the release and updates `CHANGELOG.md`. [GoReleaser](https://goreleaser.com/) then builds the per-platform binaries and attaches them, with `checksums.txt` and a CycloneDX SBOM per binary (generated with [Syft](https://github.com/anchore/syft)), to the GitHub release.

Release assets are named as `contract-cli` expects:

```
contract-plugin-ccco-<os>-<arch>[.exe]
contract-plugin-ccco-<os>-<arch>[.exe].sbom.cdx.json
checksums.txt
```

`contract-cli` installs only the binary and verifies it against `checksums.txt`; the SBOM files are for supply-chain consumers and are not used by the installer.

See [MAINTAINERS.md](MAINTAINERS.md) for the full process.

## Related Projects

| Project | Description |
|---------|-------------|
| [contract-cli](https://github.com/ibm-hyper-protect/contract-cli) | Command-line tool that hosts this plugin |
| [contract-go](https://github.com/ibm-hyper-protect/contract-go) | Go library for contract management and cryptographic operations |

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request. Branch names, PR titles and commits must follow the conventions described there.

## License

This project is licensed under the Apache License 2.0. See the license header in each file or <https://www.apache.org/licenses/LICENSE-2.0>.

## Support

- **Bugs and feature requests:** [open an issue](https://github.com/ibm-hyper-protect/contract-plugin-ccco/issues/new/choose)
- **Questions about `contract-cli` plugins:** see the [Plugin Developer Guide](https://github.com/ibm-hyper-protect/contract-cli/blob/main/docs/plugins.md)
