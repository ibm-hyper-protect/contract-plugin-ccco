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

package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ibm-hyper-protect/contract-plugin-ccco/lib/initdata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleSignedContractPath = "../samples/ccco/signed-encrypt-ccco.yaml"

func TestInitdataCmd_WithoutHandshake(t *testing.T) {
	// Handshake environment variable is not set
	t.Setenv(HandshakeEnvVar, "")

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{initdata.ParameterName, "--in", sampleSignedContractPath})

	err := rootCmd.Execute()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "this plugin must be run through contract-cli")
}
func TestCheckHandshake_Scenarios(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"unset", "", true},
		{"wrong value", "0", true},
		{"valid", HandshakeEnvVal, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(HandshakeEnvVar, tt.value)
			err := CheckHandshake()
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "this plugin must be run through contract-cli")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestInitdataCmd_WithHandshake_Success(t *testing.T) {
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "out_initdata.txt")

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{
		initdata.ParameterName,
		"--in", sampleSignedContractPath,
		"--out", outPath,
		"--extra_root_certificates", writeTestCertPEM(t, "root-ca-1"),
	})

	err := rootCmd.Execute()
	require.NoError(t, err)

	assert.FileExists(t, outPath)
}

// Help for the initdata subcommand must show the full invocation users type.
func TestInitdataCmd_HelpUsageLine(t *testing.T) {
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{initdata.ParameterName, "--help"})

	require.NoError(t, rootCmd.Execute())
	assert.Contains(t, buf.String(), "contract-cli ccco initdata [flags]")
}

// Flag names and the mandatory/optional split must match the built-in contract-cli command.
func TestInitdataCmd_HelpFlags(t *testing.T) {
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{initdata.ParameterName, "--help"})

	require.NoError(t, rootCmd.Execute())
	help := buf.String()
	mandatory, optional, found := strings.Cut(help, "Optional Flags:")
	require.True(t, found, "help must have an Optional Flags section")
	assert.Contains(t, mandatory, "--in")
	for _, flag := range []string{"--out", "--sehdr", "--extra_root_certificates"} {
		assert.Contains(t, optional, flag)
	}
}
