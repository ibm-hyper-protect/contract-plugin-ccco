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
  - [rego-generator](#rego-generator)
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

### rego-generator

Generate an Open Policy Agent (OPA) Rego policy from a Kubernetes resource. The policy contains `allow_image()` and `allow_command()` rules for the container images and commands in the pod spec, and can be used with the Kata Agent Policy to enforce security policies for confidential containers.

Use `--format` to control what is written to stdout or to file:

| `--format` | stdout | with `--out` |
|------------|--------|--------------|
| `base64` *(default)* | prints the Base64 policy only | writes `<stem>_base64` only |
| `text` | prints the plain Rego policy only | writes `<stem>.rego` only |
| `both` | prints both | writes both files |

No separate Base64 encoding step is required.

#### Usage

```bash
contract-cli ccco rego-generator [flags]
```

#### Flags

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--in` | string | Yes | Path to Kubernetes pod YAML file (use `-` for standard input) |
| `--out` | string | No | Path to save the generated output. Used as a file name stem; prints to stdout if not specified |
| `--format` | string | No | `base64` (default) writes only the Base64-encoded policy, `text` only the plain Rego policy, `both` writes both |
| `-h, --help` | - | No | Display help information |

#### Supported Resource Types

| Kind | Pod spec location |
|------|-------------------|
| `Pod` | directly |
| `Deployment` | `spec.template` |
| `StatefulSet` | `spec.template` |
| `DaemonSet` | `spec.template` |
| `CronJob` | `spec.jobTemplate.spec.template` |

#### Output Files

Files written when `--out policy` is specified (stem `policy`):

| `--format` | Files written |
|------------|---------------|
| `base64` *(default)* | `policy_base64` |
| `text` | `policy.rego` |
| `both` | `policy.rego` + `policy_base64` |

The `policy_base64` value maps directly to `confidential-containers.regoValidator.policy` in the contract workload section.

#### Examples

**Print the Base64-encoded policy to stdout:**
```bash
contract-cli ccco rego-generator --in pod.yaml
```

**Print the plain Rego policy:**
```bash
contract-cli ccco rego-generator --in pod.yaml --format text
```

**Write both outputs to files:**
```bash
contract-cli ccco rego-generator --in pod.yaml --format both --out policy
# creates policy.rego and policy_base64
```

**Using standard input:**
```bash
cat pod.yaml | contract-cli ccco rego-generator --in -
```

**End-to-end: generate the policy and embed it in a contract workload section:**
```bash
# Step 1 - generate the Base64 policy file (default format)
contract-cli ccco rego-generator --in pod.yaml --out policy
# Output:
#   Successfully generated Rego policy (base64): policy_base64

# Step 2 - read the ready-to-use Base64 value (no manual encoding needed)
POLICY_B64=$(cat policy_base64)

# Step 3 - use it in the contract workload YAML under confidential-containers.regoValidator.policy
cat <<EOF > workload.yaml
type: workload
confidential-containers:
  regoValidator:
    policy: ${POLICY_B64}
EOF
```

#### Output Format

The command outputs a complete OPA v1 Rego policy including:
- `CreateContainerRequest` - wiring rule that requires both `allow_image` and `allow_command`
- OCP baseline `allow_image` / `allow_command` - admits the Kata pause/infra containers
- Per-container `allow_image()` rules - an anchored regex per unique image
- Per-container `allow_command()` rules - strict (with `count(args)` and per-index checks) for containers with an explicit `command` / `args`, permissive (image only) for ENTRYPOINT-only containers
- Named script validator functions for multi-line shell script arguments

#### Notes

- Supported resource kinds: `Pod`, `Deployment`, `StatefulSet`, `DaemonSet` and `CronJob`. For all but `Pod`, the pod template (`spec.template`) is used
- With `--out`, `--format text` writes `<out>.rego` (an `--out` that already ends in `.rego` is used as is) and `--format base64` writes `<out>_base64`
- The `Base64` output is the standard Base64 encoding of the plain Rego policy
- Images are matched by an anchored regular expression, so only the exact image reference in the pod spec is allowed
- The command is identical to the built-in `contract-cli rego-generator`; only the invocation prefix changes (`contract-cli ccco rego-generator ...`)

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
| `unsupported resource kind: <kind> (supported: Pod, Deployment, StatefulSet, DaemonSet, CronJob)` | The input to `rego-generator` is a different Kubernetes kind. Pass one of the supported kinds |
| `missing or invalid 'spec.template' field in <kind>` | The Deployment, StatefulSet or DaemonSet given to `rego-generator` has no pod template. For a CronJob the missing field is reported as `spec.jobTemplate.spec.template` |
| `failed to generate Rego policy: pod spec contains no containers with a valid image` | No container in the resource has a non-empty `image` |
