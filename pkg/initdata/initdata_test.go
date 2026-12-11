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
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	sampleSignedContractPath  = "../../samples/ccco/signed-encrypt-ccco.yaml"
	sampleBase64EncodedHeader = "aGVsbG8gd29ybGQ=" // "hello world" in base64

	// Same values contract-go's CccoInitdata tests use.
	contractGoBase64Header  = "VGVzdCBiYXNlNjQgaGVkZXIgb2YgaW1hZ2UgZ2V0dGluZyB1c2VkCg=="
	signedContractInputSha  = "1b6ee574d6061896c23fad0711d1a89b8d9b7748506ab089201db1335605daea"
	goldenPeerpodInitdata   = "../../samples/ccco/gzipped-initdata"
	goldenBaremetalInitdata = "../../samples/ccco/baremetal-gzipped-initdata"
)

// decodeInitdata helper decodes base64 and ungzips the initdata string to raw TOML.
func decodeInitdata(t *testing.T, encoded string) string {
	t.Helper()
	gzData, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err, "failed to decode base64 initdata")

	gzReader, err := gzip.NewReader(bytes.NewReader(gzData))
	require.NoError(t, err, "failed to create gzip reader")
	defer gzReader.Close()

	decompressed, err := io.ReadAll(gzReader)
	require.NoError(t, err, "failed to decompress gzip initdata")

	return string(decompressed)
}

func TestCccoInitdata_Peerpod_Success(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)
	contractStr := string(contractBytes)

	encoded, inSha, outSha, err := CccoInitdata(contractStr, "", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
	assert.NotEmpty(t, inSha)
	assert.NotEmpty(t, outSha)

	toml := decodeInitdata(t, encoded)
	assert.Contains(t, toml, `algorithm = "sha384"`)
	assert.Contains(t, toml, `version = "0.1.0"`)
	assert.Contains(t, toml, `[data]`)
	assert.Contains(t, toml, `"contract.yaml"`)
	assert.Contains(t, toml, contractStr)
	assert.NotContains(t, toml, `sehdr:`)
	assert.NotContains(t, toml, `"cdh.toml"`)
	assert.NotContains(t, toml, `"aa.toml"`)
}

func TestCccoInitdata_Baremetal_WithHdr(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)
	contractStr := string(contractBytes)

	encoded, inSha, outSha, err := CccoInitdata(contractStr, sampleBase64EncodedHeader, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
	assert.NotEmpty(t, inSha)
	assert.NotEmpty(t, outSha)

	toml := decodeInitdata(t, encoded)
	assert.Contains(t, toml, `algorithm = "sha384"`)
	assert.Contains(t, toml, `version = "0.1.0"`)
	assert.Contains(t, toml, `[data]`)
	assert.Contains(t, toml, `"contract.yaml"`)
	assert.Contains(t, toml, `boot: |`)
	assert.Contains(t, toml, `sehdr: `+sampleBase64EncodedHeader)
	assert.NotContains(t, toml, `"cdh.toml"`)
}

func TestCccoInitdata_WithExtraRootCerts(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)
	contractStr := string(contractBytes)

	cert1Bytes, err := os.ReadFile(writeTestCertPEM(t, "root-ca-1"))
	require.NoError(t, err)
	cert2Bytes, err := os.ReadFile(writeTestCertPEM(t, "root-ca-2"))
	require.NoError(t, err)

	encoded, _, _, err := CccoInitdata(contractStr, "", []string{string(cert1Bytes), string(cert2Bytes)})
	require.NoError(t, err)

	toml := decodeInitdata(t, encoded)
	assert.Contains(t, toml, `algorithm = "sha384"`)
	assert.Contains(t, toml, `"cdh.toml" = '''`)
	assert.Contains(t, toml, `socket = "unix:///run/confidential-containers/cdh.sock"`)
	assert.Contains(t, toml, `[kbc]`)
	assert.Contains(t, toml, `name = "offline_fs_kbc"`)
	assert.Contains(t, toml, `url = "http://example.io:8080"`)
	assert.Contains(t, toml, `[image]`)
	assert.Contains(t, toml, `authenticated_registry_credentials_uri = "file:///etc/auth.json"`)
	assert.Contains(t, toml, `extra_root_certificates = [`)
	assert.Contains(t, toml, string(cert1Bytes))
	assert.Contains(t, toml, string(cert2Bytes))
	assert.Contains(t, toml, `"aa.toml" = '''`)
}

func TestCccoInitdata_WithHdrAndExtraRootCerts(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)
	contractStr := string(contractBytes)

	cert1Bytes, err := os.ReadFile(writeTestCertPEM(t, "root-ca-1"))
	require.NoError(t, err)

	encoded, _, _, err := CccoInitdata(contractStr, sampleBase64EncodedHeader, []string{string(cert1Bytes)})
	require.NoError(t, err)

	toml := decodeInitdata(t, encoded)
	assert.Contains(t, toml, `sehdr: `+sampleBase64EncodedHeader)
	assert.Contains(t, toml, `"cdh.toml" = '''`)
	assert.Contains(t, toml, string(cert1Bytes))
}

func TestCccoInitdata_EmptyContract(t *testing.T) {
	_, _, _, err := CccoInitdata("", "", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required parameter is empty")
}

// A whitespace-only contract is accepted, exactly like contract-go's CccoInitdata
// that the built-in contract-cli initdata command uses.
func TestCccoInitdata_WhitespaceContractAccepted(t *testing.T) {
	encoded, _, _, err := CccoInitdata("   \n\t", "", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, encoded)
}

// The gzip header carries no timestamp, so the output is deterministic.
func TestCccoInitdata_Deterministic(t *testing.T) {
	first, _, _, err := CccoInitdata("contract: data", "", nil)
	require.NoError(t, err)
	second, _, _, err := CccoInitdata("contract: data", "", nil)
	require.NoError(t, err)
	assert.Equal(t, first, second)
}

// Without certs, neither cdh.toml, aa.toml nor extra_root_certificates may appear.
func TestCccoInitdata_WithoutCertsHasNoCdhToml(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)

	encoded, _, _, err := CccoInitdata(string(contractBytes), "", nil)
	require.NoError(t, err)

	toml := decodeInitdata(t, encoded)
	assert.Contains(t, toml, `version = "0.1.0"`)
	assert.NotContains(t, toml, `"cdh.toml"`)
	assert.NotContains(t, toml, `"aa.toml"`)
	assert.NotContains(t, toml, `extra_root_certificates`)
}

// An empty (non-nil) cert slice behaves like nil: no cdh.toml section.
func TestCccoInitdata_EmptyCertSliceHasNoCdhToml(t *testing.T) {
	encoded, _, _, err := CccoInitdata("contract: data", "", []string{})
	require.NoError(t, err)
	assert.NotContains(t, decodeInitdata(t, encoded), `"cdh.toml"`)
}

// Header plus two certs: every section is present and both certs appear verbatim.
func TestCccoInitdata_WithHdrAndTwoExtraRootCerts(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)
	cert1, err := os.ReadFile(writeTestCertPEM(t, "root-ca-1"))
	require.NoError(t, err)
	cert2, err := os.ReadFile(writeTestCertPEM(t, "root-ca-2"))
	require.NoError(t, err)

	encoded, _, _, err := CccoInitdata(string(contractBytes), contractGoBase64Header, []string{string(cert1), string(cert2)})
	require.NoError(t, err)

	toml := decodeInitdata(t, encoded)
	assert.Contains(t, toml, `sehdr: `+contractGoBase64Header)
	assert.Contains(t, toml, `"cdh.toml"`)
	assert.Contains(t, toml, `"aa.toml"`)
	assert.Contains(t, toml, string(cert1))
	assert.Contains(t, toml, string(cert2))
}

// The input checksum is the SHA-256 of the contract (same value contract-go asserts), and the
// output checksum is the SHA-256 of the returned initdata string.
func TestCccoInitdata_Checksums(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)

	for name, hdr := range map[string]string{"peerpod": "", "baremetal": contractGoBase64Header} {
		t.Run(name, func(t *testing.T) {
			encoded, inSha, outSha, err := CccoInitdata(string(contractBytes), hdr, nil)
			require.NoError(t, err)
			assert.Equal(t, signedContractInputSha, inSha)
			assert.Equal(t, computeSha256(encoded), outSha)
		})
	}
}

// Output must stay byte-identical to the golden samples shipped in samples/ccco, which were
// produced by contract-go. A diff here means the migrated API drifted from the original.
func TestCccoInitdata_MatchesGoldenSamples(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)

	tests := []struct {
		name, hdr, goldenPath string
	}{
		{"peerpod", "", goldenPeerpodInitdata},
		{"baremetal", contractGoBase64Header, goldenBaremetalInitdata},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			golden, err := os.ReadFile(filepath.Clean(tt.goldenPath))
			require.NoError(t, err)

			encoded, _, _, err := CccoInitdata(string(contractBytes), tt.hdr, nil)
			require.NoError(t, err)
			assert.Equal(t, string(golden), encoded)
		})
	}
}

// The caller's cert slice is read-only input.
func TestCccoInitdata_DoesNotMutateInput(t *testing.T) {
	certs := []string{"cert-a", "cert-b"}
	_, _, _, err := CccoInitdata("contract: data", "", certs)
	require.NoError(t, err)
	assert.Equal(t, []string{"cert-a", "cert-b"}, certs)
}

// The initdata must be valid TOML, and its embedded cdh.toml must parse with every cert
// preserved in order, for 1, 2 and 3 certs, with and without the SE header.
func TestCccoInitdata_ExtraRootCertsParseAsTOML(t *testing.T) {
	contractBytes, err := os.ReadFile(filepath.Clean(sampleSignedContractPath))
	require.NoError(t, err)

	for _, hdr := range []string{"", contractGoBase64Header} {
		for _, count := range []int{1, 2, 3} {
			name := fmt.Sprintf("hdr=%t/certs=%d", hdr != "", count)
			t.Run(name, func(t *testing.T) {
				certs := make([]string, count)
				for i := range certs {
					pem, err := os.ReadFile(writeTestCertPEM(t, fmt.Sprintf("root-ca-%d", i+1)))
					require.NoError(t, err)
					certs[i] = string(pem)
				}

				encoded, _, _, err := CccoInitdata(string(contractBytes), hdr, certs)
				require.NoError(t, err)

				var initdata struct {
					Data map[string]string `toml:"data"`
				}
				require.NoError(t, toml.Unmarshal([]byte(decodeInitdata(t, encoded)), &initdata))
				require.Contains(t, initdata.Data, "cdh.toml")

				var cdh struct {
					Image struct {
						ExtraRootCertificates []string `toml:"extra_root_certificates"`
					} `toml:"image"`
				}
				require.NoError(t, toml.Unmarshal([]byte(initdata.Data["cdh.toml"]), &cdh))

				require.Len(t, cdh.Image.ExtraRootCertificates, count)
				for i, cert := range certs {
					assert.Equal(t, strings.TrimSpace(cert), strings.TrimSpace(cdh.Image.ExtraRootCertificates[i]))
				}
			})
		}
	}
}

// Input containing the TOML string delimiter it is embedded in must be rejected rather than
// producing invalid or altered TOML.
func TestCccoInitdata_RejectsTomlDelimiters(t *testing.T) {
	tests := []struct {
		name, contract, hdr string
		certs               []string
	}{
		{"contract with literal delimiter", "a: b'''\n[evil]", "", nil},
		{"header with literal delimiter", "contract: data", "aa'''bb", nil},
		{"cert with basic delimiter", "contract: data", "", []string{"ok", `x"""y`}},
		{"cert with literal delimiter", "contract: data", "", []string{"x'''y"}},
		{"cert with backslash", "contract: data", "", []string{`ab\ncd`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := CccoInitdata(tt.contract, tt.hdr, tt.certs)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "must not contain")
		})
	}
}

// Quotes short of the delimiter are still valid TOML and must keep working.
func TestCccoInitdata_AllowsQuotesShortOfDelimiter(t *testing.T) {
	encoded, _, _, err := CccoInitdata(`a: 'x' ''y'' "z"`, "", []string{`c "" ''`})
	require.NoError(t, err)

	var initdata struct {
		Data map[string]string `toml:"data"`
	}
	require.NoError(t, toml.Unmarshal([]byte(decodeInitdata(t, encoded)), &initdata))
}
