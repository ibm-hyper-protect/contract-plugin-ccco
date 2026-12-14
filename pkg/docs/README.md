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

# Contract CLI Plugin for CCCO - API Documentation

## Introduction

The `pkg/initdata` and `pkg/rego` packages expose the logic behind `contract-cli ccco initdata` and `contract-cli ccco rego-generator` as a public Go API. They are migrations of `contract.CccoInitdata` and `rego.GenerateRegoPolicy` from [contract-go](https://github.com/ibm-hyper-protect/contract-go) and keep the same signatures, return values, error messages and output bytes.

For the command-line interface, see the [Command Reference](../../docs/README.md).

## Table of Contents

- [Installation](#installation)
- [CCCO Functions](#ccco-functions)
  - [CccoInitdata](#cccoinitdata)
- [Rego Functions](#rego-functions)
  - [GenerateRegoPolicy](#generateregopolicy)

## Installation

```bash
go get github.com/ibm-hyper-protect/contract-plugin-ccco
```

```go
import "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
```

```go
import "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/rego"
```

`pkg/initdata` has no external dependencies beyond the Go standard library. `pkg/rego` additionally uses `k8s.io/api` and `sigs.k8s.io/yaml` to parse pod specs. Neither requires OpenSSL.

## CCCO Functions

### CccoInitdata

Generates gzipped and encoded initdata string. Supports both peerpod and baremetal solutions, and optionally embeds extra root certificates into the `cdh.toml` section.

**Package:** `github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata`

**Signature:**
```go
func CccoInitdata(contract, encodedHdrBin string, extraRootCerts []string) (string, string, string, error)
```

**Parameters:**

| Parameter | Type | Required/Optional | Description |
|-----------|------|-------------------|-------------|
| `contract` | `string` | Required | Signed and encrypted YAML contract |
| `encodedHdrBin` | `string` | Optional | Base64-encoded SE header for baremetal solution. Pass empty string `""` for peerpod solution |
| `extraRootCerts` | `[]string` | Optional | PEM-encoded root certificate strings to embed in the `cdh.toml` `extra_root_certificates` array. Pass `nil` or an empty slice when not needed |

**Returns:**

| Return | Type | Description |
|--------|------|-------------|
| Gzipped & Encoded String | `string` | Initdata string gzipped and base64-encoded |
| Input Checksum | `string` | SHA256 of the original contract |
| Output Checksum | `string` | SHA256 of the gzipped & encoded initdata string |
| Error | `error` | Error if validation, compression, or encoding fails |

**Example 1: Peerpod Solution (Without SE Header)**
```go
package main

import (
    "fmt"
    "log"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
)

func main() {
    contractYAML := `...your signed and encrypted contract...`

    // Pass empty string for encodedHdrBin and nil for extraRootCerts
    encodedString, inputHash, outputHash, err := initdata.CccoInitdata(
        contractYAML,
        "", // No SE header for peerpod deployment
        nil, // No extra root certificates
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Gzipped & Encoded initdata string is generated!\n")
    fmt.Printf("Input SHA256: %s\n", inputHash)
    fmt.Printf("Output SHA256: %s\n", outputHash)
}
```

**Example 2: Baremetal Solution (With SE Header)**
```go
package main

import (
    "fmt"
    "log"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
)

func main() {
    contractYAML := `...your signed and encrypted contract...`

    // Base64-encoded SE header for baremetal deployment
    encodedHdrBin := "VGVzdCBiYXNlNjQgaGVkZXIgb2YgaW1hZ2UgZ2V0dGluZyB1c2VkCg=="

    encodedString, inputHash, outputHash, err := initdata.CccoInitdata(
        contractYAML,
        encodedHdrBin, // Provide base64-encoded SE header for baremetal deployment
        nil,           // No extra root certificates
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Gzipped & Encoded initdata string with SE header is generated!\n")
    fmt.Printf("Input SHA256: %s\n", inputHash)
    fmt.Printf("Output SHA256: %s\n", outputHash)
}
```

**Example 3: With Extra Root Certificates**
```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
)

func main() {
    contractYAML := `...your signed and encrypted contract...`

    // Read PEM certificate files
    cert1, err := os.ReadFile("/path/to/root-ca1.pem")
    if err != nil {
        log.Fatal(err)
    }
    cert2, err := os.ReadFile("/path/to/root-ca2.pem")
    if err != nil {
        log.Fatal(err)
    }

    encodedString, inputHash, outputHash, err := initdata.CccoInitdata(
        contractYAML,
        "",   // No SE header (peerpod)
        []string{string(cert1), string(cert2)},
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Initdata with extra root certificates generated!\n")
    fmt.Printf("Input SHA256: %s\n", inputHash)
    fmt.Printf("Output SHA256: %s\n", outputHash)
    _ = encodedString
}
```

**Supported Platforms:**
- CCCO (IBM Confidential Computing Containers for Red Hat OpenShift Container Platform).
- Supports both Peerpod and Baremetal Solutions.

**Output Sections:**

A single TOML template is rendered. The `encodedHdrBin` and `extraRootCerts` parameters decide which sections it contains:

| `encodedHdrBin` | `extraRootCerts` | Sections rendered |
|-----------------|------------------|-------------------|
| empty | nil / empty | Standard TOML (no sehdr, no cdh.toml) |
| provided | nil / empty | TOML with `boot: \| sehdr:` section |
| empty | provided | TOML with `cdh.toml` and `aa.toml` containing `extra_root_certificates` array |
| provided | provided | TOML with both `boot: \| sehdr:` and `cdh.toml`/`aa.toml` sections |

When `extraRootCerts` is provided the generated `initdata.toml` uses `algorithm = "sha384"` and includes a `cdh.toml` entry inside `[data]` with the certificates formatted as a comma-separated TOML array of multi-line strings, plus an empty `aa.toml` entry. The generated TOML is valid for any number of certificates.

**Input Restrictions:**

The contract, SE header and certificates are embedded in TOML strings without escaping, so input containing the delimiter of its string is rejected:

| Input | Must not contain |
|-------|------------------|
| `contract` | `'''` |
| `encodedHdrBin` | `'''` |
| each `extraRootCerts` entry | `'''` or `"""` |

Quotes shorter than the delimiter (for example a single `'` or `""`) are allowed. Valid PEM certificates and signed contracts never contain these sequences.

**Common Errors:**
- `"required parameter is empty"` - Contract parameter is empty
- `"... must not contain ..."` - The contract, SE header or a certificate contains a TOML string delimiter (see Input Restrictions)
- `"failed while parsing the template toml"` - Error while parsing the initdata TOML template
- `"failed while creating initdata.toml"` - Failed while rendering the encrypted contract into the template
- `"failed while gzipping initdata"` - Failed while compressing the initdata.toml content

## Rego Functions

### GenerateRegoPolicy

Generates an OPA v1 Rego policy for the Kata Agent from a Kubernetes Pod YAML. The container images and commands of the pod (init containers included) are turned into `allow_image()` and `allow_command()` rules, which are inserted into the policy template and wired into `CreateContainerRequest`. An OCP baseline rule for the Kata pause/infra containers is included automatically.

**Package:** `github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/rego`

**Signature:**
```go
func GenerateRegoPolicy(podYAML string, templatePath string) (policy, podYAMLBase64, policyBase64 string, err error)
```

**Parameters:**

| Parameter | Type | Required/Optional | Description |
|-----------|------|-------------------|-------------|
| `podYAML` | `string` | Required | Kubernetes pod spec in YAML format. Only the `Pod` kind is parsed directly; Deployment, StatefulSet, DaemonSet and CronJob are handled by the `contract-cli ccco rego-generator` command, which extracts the pod template before calling this function. Must not be empty or blank |
| `templatePath` | `string` | Optional | Path to a custom Rego template. Pass `""` to use the embedded default template. A custom template should contain the insertion marker comment of the default template; otherwise the generated rules are appended to the end |

**Returns:**

| Return | Type | Description |
|--------|------|-------------|
| Policy | `string` | The generated Rego policy |
| Pod YAML Base64 | `string` | Standard Base64 encoding of `podYAML` |
| Policy Base64 | `string` | Standard Base64 encoding of the generated policy |
| Error | `error` | Error if the input is empty, unparseable, has no container with an image, or the template cannot be read |

**Rule Generation Logic:**

| Container spec | `allow_image()` | `allow_command()` |
|----------------|-----------------|-------------------|
| No `command` / `args` | anchored regex for the image | permissive (image only, no argument constraint) |
| `command` and/or `args` (single line) | anchored regex for the image | strict: `count(args) == N` plus a per-index `args[i] == "..."` check |
| `command` and/or `args` (multi-line script) | anchored regex for the image | strict: a named validator function is extracted for the script argument |

**Insertion order in the generated policy:**

1. `CreateContainerRequest` wiring rule - links `allow_image` and `allow_command` to the OCI input
2. OCP baseline `allow_image` - admits the Kata pause/infra containers (digest-pinned)
3. Pod `allow_image` rules - one per unique image (deduplicated)
4. OCP baseline `allow_command` - permissive for the pause/infra containers
5. Pod `allow_command` rules - strict or permissive per container
6. Script validators - one named function per multi-line script argument

**Example 1: Generate a policy from a pod YAML file:**
```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/rego"
)

func main() {
    podYAML, err := os.ReadFile("pod.yaml")
    if err != nil {
        log.Fatal(err)
    }

    policy, podYAMLBase64, policyBase64, err := rego.GenerateRegoPolicy(string(podYAML), "")
    if err != nil {
        log.Fatalf("Failed to generate policy: %v", err)
    }

    fmt.Println("Generated Policy: ", policy)
    fmt.Println("Pod YAML (Base64): ", podYAMLBase64)
    fmt.Println("Policy (Base64):  ", policyBase64)
}
```

**Example 2: Save the policy to a file:**
```go
package main

import (
    "log"
    "os"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/rego"
)

func main() {
    podYAML, err := os.ReadFile("pod.yaml")
    if err != nil {
        log.Fatal(err)
    }

    policy, _, _, err := rego.GenerateRegoPolicy(string(podYAML), "")
    if err != nil {
        log.Fatalf("Failed to generate policy: %v", err)
    }

    if err := os.WriteFile("policy.rego", []byte(policy), 0600); err != nil {
        log.Fatal(err)
    }
}
```

**Example 3: Use a custom Rego template:**
```go
policy, _, _, err := rego.GenerateRegoPolicy(string(podYAML), "/path/to/custom-template.rego")
if err != nil {
    log.Fatal(err)
}
```

The custom template should contain the generator marker at the insertion point:
```
# --- generator inserts CreateContainerRequest, allow_image, and allow_command rules here ---
```

If the marker is missing, the generated rules are appended to the end of the template.

**Example 4: Use the Base64 outputs for contract embedding:**
```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/rego"
)

func main() {
    podYAML, err := os.ReadFile("pod.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // All three return values are useful for contract workflows
    policy, podYAMLBase64, policyBase64, err := rego.GenerateRegoPolicy(string(podYAML), "")
    if err != nil {
        log.Fatalf("Failed to generate policy: %v", err)
    }

    // policyBase64 can be embedded directly in a contract workload section
    fmt.Println("Embed this under confidential-containers.regoValidator.policy in your contract:")
    fmt.Printf("  policy: %s\n", policyBase64)

    // podYAMLBase64 is the audit record of what input produced this policy
    fmt.Println("Input audit record (pod YAML Base64):", podYAMLBase64)

    _ = policy
}
```

**Behavior:**
- Container images are matched with an anchored, regex-escaped pattern, and duplicate images produce a single `allow_image` rule
- A container without `command` or `args` gets a permissive `allow_command` rule (image only); otherwise the argument count and each argument are checked
- A multi-line shell script argument is extracted into a named validator function
- `CreateContainerRequest` always requires both `allow_image` and `allow_command`

**Common Errors:**
- `"required parameter is empty"` - `podYAML` is empty or blank
- `"failed to unmarshal pod YAML"` - The input is not valid YAML for a Pod
- `"failed to read template"` - `templatePath` cannot be read
- `"pod spec contains no containers with a valid image"` - No container has a non-empty image
