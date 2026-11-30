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
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testContractPath = "../../samples/ccco/signed-encrypt-ccco.yaml"

func TestValidateInput_Success(t *testing.T) {
	tmpDir := t.TempDir()
	testOutputPath := filepath.Join(tmpDir, "test_initdata_output.txt")

	cmd := &cobra.Command{}
	cmd.Flags().String(InputFlagName, testContractPath, "")
	cmd.Flags().String(SehdrBinFlagName, "", "")
	cmd.Flags().String(OutputFlagName, testOutputPath, "")
	cmd.Flags().StringArray(ExtraRootCertsFlagName, []string{}, "")

	inputData, sehdrBinPath, outputPath, extraCerts, err := ValidateInput(cmd)

	assert.NoError(t, err)
	assert.Equal(t, testContractPath, inputData)
	assert.Equal(t, "", sehdrBinPath)
	assert.Equal(t, testOutputPath, outputPath)
	assert.Empty(t, extraCerts)
}

func TestValidateInput_WithoutOutputPath(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String(InputFlagName, testContractPath, "")
	cmd.Flags().String(SehdrBinFlagName, "", "")
	cmd.Flags().String(OutputFlagName, "", "")
	cmd.Flags().StringArray(ExtraRootCertsFlagName, []string{}, "")

	inputData, sehdrBinPath, outputPath, extraCerts, err := ValidateInput(cmd)

	assert.NoError(t, err)
	assert.Equal(t, testContractPath, inputData)
	assert.Equal(t, "", sehdrBinPath)
	assert.Equal(t, "", outputPath)
	assert.Empty(t, extraCerts)
}

func TestValidateInput_FlagErrors(t *testing.T) {
	cmd := &cobra.Command{}
	// Flags not registered
	_, _, _, _, err := ValidateInput(cmd)
	assert.Error(t, err)
}

func TestGenerateInitdata_Success(t *testing.T) {
	result, isBaremetal, err := GenerateInitdata(testContractPath, "", nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.False(t, isBaremetal)
	assert.IsType(t, "", result)
}

func TestGenerateInitdata_InvalidPath(t *testing.T) {
	tmpDir := t.TempDir()
	testInvalidPath := filepath.Join(tmpDir, "file_not_exists.yaml")

	result, isBaremetal, err := GenerateInitdata(testInvalidPath, "", nil)

	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.False(t, isBaremetal)
	assert.Contains(t, err.Error(), "doesn't exist")
}

func TestGenerateInitdata_EmptyPath(t *testing.T) {
	result, isBaremetal, err := GenerateInitdata("", "", nil)

	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.False(t, isBaremetal)
	assert.Contains(t, err.Error(), "doesn't exist")
}

// The command does not validate the contract format; it only gzips and encodes the content.
func TestGenerateInitdata_CorruptedContract(t *testing.T) {
	tmpDir := t.TempDir()
	contractPath := filepath.Join(tmpDir, "corrupted_contract_initdata.yaml")
	require.NoError(t, os.WriteFile(contractPath, []byte("invalid: yaml: content: ["), 0600))

	result, isBaremetal, err := GenerateInitdata(contractPath, "", nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.False(t, isBaremetal)
}

func TestGenerateInitdata_EmptyContract(t *testing.T) {
	tmpDir := t.TempDir()
	contractPath := filepath.Join(tmpDir, "empty_contract_initdata.yaml")
	require.NoError(t, os.WriteFile(contractPath, []byte(""), 0600))

	result, isBaremetal, err := GenerateInitdata(contractPath, "", nil)

	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.False(t, isBaremetal)
}

func TestGenerateInitdata_NonYamlFile(t *testing.T) {
	tmpDir := t.TempDir()
	textPath := filepath.Join(tmpDir, "test_text_file.txt")
	require.NoError(t, os.WriteFile(textPath, []byte("This is just plain text, not a contract"), 0600))

	result, isBaremetal, err := GenerateInitdata(textPath, "", nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.False(t, isBaremetal)
}

func TestGenerateInitdata_AbsolutePath(t *testing.T) {
	absPath, err := filepath.Abs(testContractPath)
	require.NoError(t, err)

	result, isBaremetal, err := GenerateInitdata(absPath, "", nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.False(t, isBaremetal)
}

func TestGenerateInitdata_WithSehdrBin_Success(t *testing.T) {
	tmpDir := t.TempDir()
	testSehdrBinPath := filepath.Join(tmpDir, "test_sehdr.bin")

	testBinaryData := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}
	err := os.WriteFile(testSehdrBinPath, testBinaryData, 0600)
	require.NoError(t, err)

	result, isBaremetal, err := GenerateInitdata(testContractPath, testSehdrBinPath, nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.True(t, isBaremetal)
}

func TestGenerateInitdata_WithSehdrBin_InvalidPath(t *testing.T) {
	tmpDir := t.TempDir()
	testInvalidBinPath := filepath.Join(tmpDir, "invalid_sehdr.bin")

	result, isBaremetal, err := GenerateInitdata(testContractPath, testInvalidBinPath, nil)

	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.False(t, isBaremetal)
	assert.Contains(t, err.Error(), "doesn't exist")
}

// An empty SE header file must be rejected, not silently turned into peerpod output.
func TestGenerateInitdata_WithSehdrBin_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	sehdrPath := filepath.Join(tmpDir, "empty_sehdr.bin")
	require.NoError(t, os.WriteFile(sehdrPath, []byte{}, 0600))

	result, isBaremetal, err := GenerateInitdata(testContractPath, sehdrPath, nil)

	require.Error(t, err)
	assert.Equal(t, "", result)
	assert.False(t, isBaremetal)
	assert.Contains(t, err.Error(), "required parameter is empty")
}

func TestGenerateInitdata_WithSehdrBin_LargeBinary(t *testing.T) {
	tmpDir := t.TempDir()
	sehdrPath := filepath.Join(tmpDir, "large_sehdr.bin")
	largeBinaryData := make([]byte, 1024)
	for i := range largeBinaryData {
		largeBinaryData[i] = byte(i % 256)
	}
	require.NoError(t, os.WriteFile(sehdrPath, largeBinaryData, 0600))

	result, isBaremetal, err := GenerateInitdata(testContractPath, sehdrPath, nil)

	assert.NoError(t, err)
	assert.True(t, isBaremetal)
	assert.Greater(t, len(result), 100)
}

func TestValidateInput_WithSehdrBin(t *testing.T) {
	tmpDir := t.TempDir()
	sehdrPath := filepath.Join(tmpDir, "test_sehdr.bin")
	outPath := filepath.Join(tmpDir, "out.txt")

	cmd := &cobra.Command{}
	cmd.Flags().String(InputFlagName, testContractPath, "")
	cmd.Flags().String(SehdrBinFlagName, sehdrPath, "")
	cmd.Flags().String(OutputFlagName, outPath, "")
	cmd.Flags().StringArray(ExtraRootCertsFlagName, []string{}, "")

	inputData, sehdrBinPath, outputPath, extraCerts, err := ValidateInput(cmd)

	assert.NoError(t, err)
	assert.Equal(t, testContractPath, inputData)
	assert.Equal(t, sehdrPath, sehdrBinPath)
	assert.Equal(t, outPath, outputPath)
	assert.Empty(t, extraCerts)
}

func TestValidateInput_WithExtraRootCerts(t *testing.T) {
	tmpDir := t.TempDir()
	certPath := filepath.Join(tmpDir, "root_ca.pem")
	outPath := filepath.Join(tmpDir, "out.txt")

	cmd := &cobra.Command{}
	cmd.Flags().String(InputFlagName, testContractPath, "")
	cmd.Flags().String(SehdrBinFlagName, "", "")
	cmd.Flags().String(OutputFlagName, outPath, "")
	cmd.Flags().StringArray(ExtraRootCertsFlagName, []string{certPath}, "")

	inputData, sehdrBinPath, outputPath, extraCerts, err := ValidateInput(cmd)

	assert.NoError(t, err)
	assert.Equal(t, testContractPath, inputData)
	assert.Equal(t, "", sehdrBinPath)
	assert.Equal(t, outPath, outputPath)
	assert.Equal(t, []string{certPath}, extraCerts)
}

func TestGenerateInitdata_WithMultipleExtraRootCerts(t *testing.T) {
	certs := []string{writeTestCertPEM(t, "root-ca-1"), writeTestCertPEM(t, "root-ca-2")}
	result, isBaremetal, err := GenerateInitdata(testContractPath, "", certs)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.False(t, isBaremetal)
}

func TestGenerateInitdata_WithSehdrBinAndExtraRootCerts(t *testing.T) {
	tmpDir := t.TempDir()
	sehdrPath := filepath.Join(tmpDir, "test_sehdr.bin")
	require.NoError(t, os.WriteFile(sehdrPath, []byte{0x00, 0x01, 0x02, 0x03}, 0600))

	result, isBaremetal, err := GenerateInitdata(testContractPath, sehdrPath, []string{writeTestCertPEM(t, "root-ca-1")})

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.True(t, isBaremetal)
}

func TestGenerateInitdata_WithExtraRootCerts_Success(t *testing.T) {
	result, isBaremetal, err := GenerateInitdata(testContractPath, "", []string{writeTestCertPEM(t, "root-ca-1")})

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.False(t, isBaremetal)
}

func TestGenerateInitdata_WithExtraRootCerts_InvalidPath(t *testing.T) {
	tmpDir := t.TempDir()
	invalidCertPath := filepath.Join(tmpDir, "non_existent_cert.pem")

	result, isBaremetal, err := GenerateInitdata(testContractPath, "", []string{invalidCertPath})

	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.False(t, isBaremetal)
	assert.Contains(t, err.Error(), "the extra root certificate path doesn't exist")
}

func TestPrintInitdata_ToStdout(t *testing.T) {
	err := PrintInitdata("sample-initdata-data", "", false)
	assert.NoError(t, err)
}

func TestPrintInitdata_ToFile(t *testing.T) {
	tmpDir := t.TempDir()
	testOutputFile := filepath.Join(tmpDir, "output.txt")

	err := PrintInitdata("sample-initdata-data", testOutputFile, false)
	assert.NoError(t, err)

	content, err := os.ReadFile(testOutputFile)
	require.NoError(t, err)
	assert.Equal(t, "sample-initdata-data", string(content))

	// Baremetal
	err = PrintInitdata("sample-baremetal-initdata", testOutputFile, true)
	assert.NoError(t, err)
}
