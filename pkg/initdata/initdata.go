// Copyright (c) 2026 IBM Corp.
// All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package initdata

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"text/template"
	"time"
)

// CCCO initdata.toml file template without sehdr bin.
const tomlTemplate = `
algorithm = "sha384"
version = "0.1.0"

[data]
"contract.yaml" = '''{{ .Contract }}'''
`

// CCCO initdata.toml file template with sehdr bin.
const tomlTemplateWithHdr = `
algorithm = "sha384"
version = "0.1.0"

[data]
"contract.yaml" = '''{{ .Contract }}
boot: |
    sehdr: {{ .HdrBin }}'''
`

// CCCO initdata.toml file template without sehdr bin but with extra root certificates.
const tomlTemplateWithCerts = `
algorithm = "sha384"
version = "0.1.0"

[data]
"contract.yaml" = '''{{ .Contract }}'''
"cdh.toml" = '''
socket = "unix:///run/confidential-containers/cdh.sock"

[kbc]
name = "offline_fs_kbc"
url = "http://example.io:8080"

[image]
authenticated_registry_credentials_uri = "file:///etc/auth.json"
extra_root_certificates = [{{ range .ExtraRootCertificates }}"""
{{ . }}
"""{{ end }}
]
'''
"aa.toml" = '''
'''
`

// CCCO initdata.toml file template with sehdr bin and extra root certificates.
const tomlTemplateWithHdrAndCerts = `
algorithm = "sha384"
version = "0.1.0"

[data]
"contract.yaml" = '''{{ .Contract }}
boot: |
    sehdr: {{ .HdrBin }}'''
"cdh.toml" = '''
socket = "unix:///run/confidential-containers/cdh.sock"

[kbc]
name = "offline_fs_kbc"
url = "http://example.io:8080"

[image]
authenticated_registry_credentials_uri = "file:///etc/auth.json"
extra_root_certificates = [{{ range .ExtraRootCertificates }}"""
{{ . }}
"""{{ end }}
]
'''
"aa.toml" = '''
'''
`

// tomlTemplateData structure to hold template variables.
type tomlTemplateData struct {
	Contract              string
	HdrBin                string
	ExtraRootCertificates []string
}

// CccoInitdata generates gzipped and Base64-encoded initdata for IBM Confidential Computing
// Containers for Red Hat OpenShift Container Platform (CCCO) peer pod and baremetal deployments.
//
// Parameters:
//   - contract: Signed and encrypted contract string (YAML format). Must not be empty.
//   - encodedHdrBin: Optional Base64-encoded SE header binary string. Pass "" for peerpod.
//   - extraRootCerts: Optional list of PEM-encoded certificate strings to embed as extra_root_certificates in cdh.toml.
//
// Returns:
//   - Gzipped and Base64-encoded initdata string.
//   - SHA256 hash of the input contract (input checksum).
//   - SHA256 hash of the encoded initdata string (output checksum).
//   - Error if the contract is empty, template parsing fails, or compression fails.
func CccoInitdata(contract, encodedHdrBin string, extraRootCerts []string) (string, string, string, error) {
	if contract == "" {
		return "", "", "", fmt.Errorf("required parameter is empty")
	}

	templateData := tomlTemplateData{
		Contract:              contract,
		HdrBin:                encodedHdrBin,
		ExtraRootCertificates: extraRootCerts,
	}

	var selectedTemplate string
	hasCerts := len(extraRootCerts) > 0

	if encodedHdrBin != "" && hasCerts {
		selectedTemplate = tomlTemplateWithHdrAndCerts
	} else if encodedHdrBin != "" {
		selectedTemplate = tomlTemplateWithHdr
	} else if hasCerts {
		selectedTemplate = tomlTemplateWithCerts
	} else {
		selectedTemplate = tomlTemplate
	}

	tmpl, err := template.New("toml").Parse(selectedTemplate)
	if err != nil {
		return "", "", "", fmt.Errorf("failed while parsing the template toml %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, templateData); err != nil {
		return "", "", "", fmt.Errorf("failed while creating initdata.toml %w", err)
	}

	tomlString := buf.String()
	compressedBytes, err := gzipInitdataString(tomlString)
	if err != nil {
		return "", "", "", fmt.Errorf("failed while gzipping initdata %w", err)
	}

	encodedString := base64.StdEncoding.EncodeToString(compressedBytes)
	return encodedString, computeSha256(contract), computeSha256(encodedString), nil
}

// gzipInitdataString compresses the TOML string using standard gzip with zeroed ModTime for determinism.
func gzipInitdataString(tomlString string) ([]byte, error) {
	var buf bytes.Buffer
	gzipWriter, err := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	gzipWriter.Header.ModTime = time.Time{}

	if _, err := gzipWriter.Write([]byte(tomlString)); err != nil {
		return nil, err
	}

	if err := gzipWriter.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// computeSha256 calculates the SHA256 hex digest of a string.
func computeSha256(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}
