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
	"os"
	"path/filepath"
	"testing"

	"github.com/ibm-hyper-protect/contract-plugin-ccco/lib/regogenerator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testRegoGeneratorPodFile = "../samples/ccco/sample-pod.yaml"

// runRegoGenerator executes rego-generator through the root command with the handshake set.
func runRegoGenerator(t *testing.T, args ...string) error {
	t.Helper()
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(append([]string{regogenerator.ParameterName}, args...))
	return rootCmd.Execute()
}

func TestRegoGeneratorCmd_WithoutHandshake(t *testing.T) {
	t.Setenv(HandshakeEnvVar, "")

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{regogenerator.ParameterName, "--in", testRegoGeneratorPodFile})

	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "this plugin must be run through contract-cli")
}

// Default format is base64: only the _base64 file is written.
func TestRegoGeneratorCmd_Success(t *testing.T) {
	outputStem := filepath.Join(t.TempDir(), "policy")

	require.NoError(t, runRegoGenerator(t, "--in", testRegoGeneratorPodFile, "--out", outputStem))

	_, err := os.Stat(outputStem + "_base64")
	assert.NoError(t, err, "_base64 file must be created with default format")
	_, err = os.Stat(outputStem + ".rego")
	assert.True(t, os.IsNotExist(err), "plain .rego file must not be created with default format=base64")
}

func TestRegoGeneratorCmd_FormatText(t *testing.T) {
	outputStem := filepath.Join(t.TempDir(), "policy")

	require.NoError(t, runRegoGenerator(t, "--in", testRegoGeneratorPodFile, "--out", outputStem, "--format", "text"))

	content, err := os.ReadFile(outputStem + ".rego")
	require.NoError(t, err)
	assert.Contains(t, string(content), "package agent_policy")
	assert.Contains(t, string(content), "allow_image")
	assert.Contains(t, string(content), "docker\\\\.io/library/nginx:latest")
	assert.Contains(t, string(content), "docker\\\\.io/library/redis:alpine")
	assert.Contains(t, string(content), "quay\\\\.io/prometheus/busybox:latest")
	assert.Contains(t, string(content), "docker\\\\.io/library/postgres:15-alpine")

	_, err = os.Stat(outputStem + "_base64")
	assert.True(t, os.IsNotExist(err), "_base64 file must not be created for format=text")
}

func TestRegoGeneratorCmd_FormatBase64(t *testing.T) {
	outputStem := filepath.Join(t.TempDir(), "policy")

	require.NoError(t, runRegoGenerator(t, "--in", testRegoGeneratorPodFile, "--out", outputStem, "--format", "base64"))

	b64Content, err := os.ReadFile(outputStem + "_base64")
	require.NoError(t, err)
	assert.NotEmpty(t, string(b64Content))

	_, err = os.Stat(outputStem + ".rego")
	assert.True(t, os.IsNotExist(err), "plain .rego file must not be created for format=base64")
}

func TestRegoGeneratorCmd_FormatBoth(t *testing.T) {
	outputStem := filepath.Join(t.TempDir(), "policy")

	require.NoError(t, runRegoGenerator(t, "--in", testRegoGeneratorPodFile, "--out", outputStem, "--format", "both"))

	content, err := os.ReadFile(outputStem + ".rego")
	require.NoError(t, err)
	assert.Contains(t, string(content), "package agent_policy")
	assert.Contains(t, string(content), "allow_image")

	b64Content, err := os.ReadFile(outputStem + "_base64")
	require.NoError(t, err)
	assert.NotEmpty(t, string(b64Content))
}

func TestRegoGeneratorCmd_CommandProperties(t *testing.T) {
	assert.Equal(t, regogenerator.ParameterName, regoGeneratorCmd.Use)
	assert.NotEmpty(t, regoGeneratorCmd.Short)
	assert.NotEmpty(t, regoGeneratorCmd.Long)

	formatFlag := regoGeneratorCmd.PersistentFlags().Lookup(regogenerator.FormatFlagName)
	require.NotNil(t, formatFlag, "--format flag must be registered")
	assert.Equal(t, regogenerator.FormatBase64, formatFlag.DefValue, "--format default must be 'base64'")
	assert.NotNil(t, regoGeneratorCmd.PersistentFlags().Lookup(regogenerator.InputFlagName))
	assert.NotNil(t, regoGeneratorCmd.PersistentFlags().Lookup(regogenerator.OutputFlagName))
}
