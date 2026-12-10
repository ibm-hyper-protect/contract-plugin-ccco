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

The `pkg/initdata` package exposes the logic behind `contract-cli ccco initdata` as a public Go API. It is a migration of `contract.CccoInitdata` from [contract-go](https://github.com/ibm-hyper-protect/contract-go) and keeps the same signature, return values, error messages and output bytes.

For the command-line interface, see the [Command Reference](../../docs/README.md).

## Table of Contents

- [Installation](#installation)
- [CCCO Functions](#ccco-functions)
  - [CccoInitdata](#cccoinitdata)

## Installation

```bash
go get github.com/ibm-hyper-protect/contract-plugin-ccco
```

```go
import "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
```

The package has no external dependencies beyond the Go standard library and does not require OpenSSL.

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
