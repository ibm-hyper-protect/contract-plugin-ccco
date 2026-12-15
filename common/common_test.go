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

package common

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckFileFolderExists(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	assert.False(t, CheckFileFolderExists(testFile))

	err := os.WriteFile(testFile, []byte("hello"), 0600)
	require.NoError(t, err)

	assert.True(t, CheckFileFolderExists(testFile))
	assert.True(t, CheckFileFolderExists(tmpDir))
}

func TestReadWriteDataToFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "write_test.txt")
	testData := "sample-data-to-write"

	err := WriteDataToFile(testFile, testData)
	require.NoError(t, err)

	readData, err := ReadDataFromFile(testFile)
	require.NoError(t, err)
	assert.Equal(t, testData, readData)
}

func TestReadDataFromFileOrStdin(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "read_test.txt")
	testData := "data-from-file"

	err := os.WriteFile(testFile, []byte(testData), 0600)
	require.NoError(t, err)

	content, err := ReadDataFromFileOrStdin(testFile)
	require.NoError(t, err)
	assert.Equal(t, testData, content)

	_, err = ReadDataFromFileOrStdin(filepath.Join(tmpDir, "non_existent.txt"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "the contract path doesn't exist")
}

func TestReadBinaryFileAsBase64(t *testing.T) {
	tmpDir := t.TempDir()
	testBinFile := filepath.Join(tmpDir, "test.bin")
	binData := []byte("hello world")

	err := os.WriteFile(testBinFile, binData, 0600)
	require.NoError(t, err)

	b64, err := ReadBinaryFileAsBase64(testBinFile)
	require.NoError(t, err)
	assert.Equal(t, "aGVsbG8gd29ybGQ=", b64)

	_, err = ReadBinaryFileAsBase64(filepath.Join(tmpDir, "non_existent.bin"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SE header binary file path doesn't exist")
}

func TestSetCustomHelpTemplate(t *testing.T) {
	cmd := &cobra.Command{
		Use:   "testcmd",
		Short: "Test command short desc",
	}
	cmd.Flags().String("mandatory-flag", "", "Mandatory flag usage")
	cmd.Flags().String("optional-flag", "", "Optional flag usage")

	requiredFlags := map[string]bool{
		"mandatory-flag": true,
	}

	SetCustomHelpTemplate(cmd, requiredFlags)

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Help()

	output := buf.String()
	assert.Contains(t, output, "Usage:")
	assert.Contains(t, output, "Mandatory Flags:")
	assert.Contains(t, output, "--mandatory-flag")
	assert.Contains(t, output, "Optional Flags:")
	assert.Contains(t, output, "--optional-flag")
}

func TestGetDataFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "get_data.txt")
	require.NoError(t, os.WriteFile(testFile, []byte("file-data"), 0600))

	content, err := GetDataFromFile(testFile)
	require.NoError(t, err)
	assert.Equal(t, "file-data", content)

	content, err = GetDataFromFile("")
	require.NoError(t, err)
	assert.Equal(t, "", content)

	_, err = GetDataFromFile(filepath.Join(tmpDir, "missing.txt"))
	assert.Error(t, err)
}
