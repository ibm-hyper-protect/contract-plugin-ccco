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

The `pkg/initdata` and `pkg/sealedsecret` packages expose the logic behind `contract-cli ccco initdata` and `contract-cli ccco sealed-secret` as a public Go API. They are migrations of `contract.CccoInitdata` and `secrets.CccoSealedSecret` from [contract-go](https://github.com/ibm-hyper-protect/contract-go) and keep the same signatures, return values and error messages.

For the command-line interface, see the [Command Reference](../../docs/README.md).

## Table of Contents

- [Installation](#installation)
- [CCCO Functions](#ccco-functions)
  - [CccoInitdata](#cccoinitdata)
  - [CccoSealedSecret](#cccosealedsecret)

## Installation

```bash
go get github.com/ibm-hyper-protect/contract-plugin-ccco
```

```go
import "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
import "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/sealedsecret"
```

The packages have no external dependencies beyond the Go standard library and do not require OpenSSL.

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

### CccoSealedSecret

Encrypts a secret using AES-256-GCM with RSA key wrapping and RSA-SHA512 signing for CCCO workload or environment configurations. The output is in JWS compact serialization format (`sealed.<header>.<payload>.<signature>`) and can be pasted into a contract.

**Package:** `github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/sealedsecret`

**Signature:**
```go
func CccoSealedSecret(secret, secretType, encryptionKey, signingKey string) (string, string, string, string, string, error)
```

**Parameters:**

| Parameter | Type | Required/Optional | Description |
|-----------|------|-------------------|-------------|
| `secret` | `string` | Required | The plaintext secret to encrypt |
| `secretType` | `string` | Required | Either `"workload"` or `"env"`. Determines the key IDs used in the sealed secret |
| `encryptionKey` | `string` | Optional | RSA private key for encryption, as a PEM string (PKCS#1 or PKCS#8). Pass `""` to generate a new 2048-bit key |
| `signingKey` | `string` | Optional | RSA private key for signing, as a PEM string (PKCS#1 or PKCS#8). Pass `""` to generate a new 2048-bit key |

**Secret Types:**

| Value | Key IDs Used |
|-------|--------------|
| `"workload"` | `workload_decrypt`, `workload_verify` |
| `"env"` | `env_decrypt`, `env_verify` |

**Returns:**

| Return | Type | Description |
|--------|------|-------------|
| Sealed Secret | `string` | The encrypted secret in JWS compact serialization format |
| Decryption Private Key | `string` | RSA private key for decryption (PEM). **Store it securely**: it is needed to decrypt the secret |
| Verification Public Key | `string` | RSA public key for signature verification (PEM) |
| Input Checksum | `string` | SHA-256 hash of the input plaintext secret |
| Output Checksum | `string` | SHA-256 hash of the sealed secret |
| Error | `error` | Error if encryption fails or inputs are invalid |

**Example 1: Generate new keys:**
```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/sealedsecret"
)

func main() {
    sealed, decryptionKey, verificationKey, inputHash, outputHash, err := sealedsecret.CccoSealedSecret(
        "my-database-password",
        "workload",
        "", // generate a new encryption key
        "", // generate a new signing key
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(sealed)
    fmt.Printf("Input SHA256: %s\nOutput SHA256: %s\n", inputHash, outputHash)

    // The decryption key is private: restrict its permissions.
    if err := os.WriteFile("decryption-key.pem", []byte(decryptionKey), 0600); err != nil {
        log.Fatal(err)
    }
    if err := os.WriteFile("verification-key.pem", []byte(verificationKey), 0644); err != nil {
        log.Fatal(err)
    }
}
```

**Example 2: Use existing keys:**
```go
encKey, err := os.ReadFile("encryption.pem")
if err != nil {
    log.Fatal(err)
}
signKey, err := os.ReadFile("signing.pem")
if err != nil {
    log.Fatal(err)
}

sealed, _, _, _, _, err := sealedsecret.CccoSealedSecret("value123", "env", string(encKey), string(signKey))
```

When you pass your own `encryptionKey`, the same key is returned as the Decryption Private Key. If you pass only one of the two keys, a new key is generated for the other.

**Common Errors:**
- `"secret cannot be empty"` - The secret is empty
- `"invalid secret type: must be 'workload' or 'env'"` - `secretType` is neither value
- `"failed to extract public key from encryption private key"` - `encryptionKey` is not a valid RSA private key in PEM format
- `"failed to extract public key from signing private key"` - `signingKey` is not a valid RSA private key in PEM format
- `"failed to generate encryption key pair"` / `"failed to generate signing key pair"` - Key generation failed
- `"failed to encrypt secret"` - Encryption or signing failed
