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
  - [image-spec](#image-spec)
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

### image-spec

Fetch OCI image metadata from a container registry and generate a Kubernetes pod YAML template with the correct env, entrypoint, user, and port overrides for use with the `registryMapping` feature of confidential-containers workload contracts.

The command first prints `Image user: <value>` and then the YAML, which starts with the comment `# image user: <value>`. For numeric UIDs the generated spec includes a `securityContext.runAsUser` entry (and `runAsGroup` when the image uses `UID:GID`). For named users (e.g. `nobody`) the securityContext is omitted and the name is surfaced only in the header comment. When the image declares no user at all the comment reads `# image user: no user specified`. If a numeric UID image also sets an environment variable whose name contains `USER` and whose value looks like a username (e.g. `PGUSER=postgres`), that username is shown in the header comment, while `runAsUser` keeps the numeric UID.

#### Usage

```bash
contract-cli ccco image-spec [flags]
```

#### Flags

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--in` | string | Yes | Fully-qualified image reference to inspect (e.g. `quay.io/fedora/fedora:38`) |
| `--out` | string | No | Path to write the generated pod YAML template (prints to stdout when omitted) |
| `--username` | string | No | Registry username for private image access |
| `--password` | string | No | Registry password / API key for private image access |
| `--container-name` | string | No | Container name in the generated pod spec (default: derived from image name) |
| `-h, --help` | - | No | Display help information |

#### Examples

**Public image with a numeric UID (the unprivileged nginx image uses UID 101):**
```bash
contract-cli ccco image-spec --in docker.io/nginxinc/nginx-unprivileged:stable-alpine
```

Output:
```
Image user: 101
# image user: 101
spec:
    containers:
        - name: nginx-unprivileged
          image: docker.io/nginxinc/nginx-unprivileged:stable-alpine
          securityContext:
            runAsUser: 101
            allowPrivilegeEscalation: false
          env:
            - name: PATH
              value: /usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
            - name: NGINX_VERSION
              value: 1.30.6
            - name: PKG_RELEASE
              value: "1"
            - name: DYNPKG_RELEASE
              value: "1"
            - name: NJS_VERSION
              value: 1.0.2
            - name: NJS_RELEASE
              value: "1"
          command:
            - /docker-entrypoint.sh
          args:
            - nginx
            - -g
            - daemon off;
          workingDir: /
          ports:
            - containerPort: 8080
              protocol: TCP
```

**Image with `UID:GID` (the Kubernetes pause image uses 65535:65535):**
```bash
contract-cli ccco image-spec --in registry.k8s.io/pause:3.9
```

Output:
```
Image user: 65535:65535
# image user: 65535:65535
spec:
    containers:
        - name: pause
          image: registry.k8s.io/pause:3.9
          securityContext:
            runAsUser: 65535
            runAsGroup: 65535
            allowPrivilegeEscalation: false
          env:
            - name: PATH
              value: /usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
          command:
            - /pause
          workingDir: /
```

**Image with a named user (e.g. the Prometheus image runs as user "nobody"):**
```bash
contract-cli ccco image-spec --in quay.io/prometheus/prometheus:latest
```

Output:
```
Image user: nobody
# image user: nobody
spec:
    containers:
        - name: prometheus
          image: quay.io/prometheus/prometheus:latest
          env:
            - name: PATH
              value: /usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
          command:
            - /bin/prometheus
          args:
            - --config.file=/etc/prometheus/prometheus.yml
            - --storage.tsdb.path=/prometheus
          workingDir: /prometheus
          ports:
            - containerPort: 9090
              protocol: TCP
```

> **Note:** No `securityContext` is emitted for named users because Kubernetes `runAsUser` requires an integer. You must resolve the UID manually (e.g. for `nobody` the UID is typically `65534`) and set it in your pod spec.

**Image with no user declared:**
```bash
contract-cli ccco image-spec --in quay.io/fedora/fedora:38
```

Output:
```
Image user: no user specified
# image user: no user specified
spec:
    containers:
        - name: fedora
          image: quay.io/fedora/fedora:38
          env:
            - name: DISTTAG
              value: f38container
            - name: FGC
              value: f38
            - name: container
              value: oci
          args:
            - /bin/bash
```

**Private registry:**
```bash
contract-cli ccco image-spec \
  --in us.icr.io/my-ns/my-app:latest \
  --container-name my-app \
  --username iamapikey \
  --password <API_KEY>
```

**Save output to file:**
```bash
contract-cli ccco image-spec \
  --in quay.io/sclorg/postgresql-15-c9s:latest \
  --out postgres-pod.yaml
```

#### Migrating from `contract-cli image-spec`

The command, flags and output are identical to the built-in `contract-cli image-spec`. Only the invocation prefix changes:

| Before | After |
|--------|-------|
| `contract-cli image-spec ...` | `contract-cli ccco image-spec ...` |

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
| `failed to generate image spec for "<ref>": failed to parse image reference` | The value of `--in` is not a valid image reference |
| `failed to generate image spec for "<ref>": failed to fetch image` | The registry is unreachable or the image needs credentials. Check the reference, network access, and `--username` / `--password` |
