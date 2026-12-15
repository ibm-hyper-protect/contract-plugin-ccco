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
	"strings"
	"testing"

	"github.com/ibm-hyper-protect/contract-plugin-ccco/lib/sealedsecret"
	"github.com/stretchr/testify/assert"
)

const (
	sampleSealedSecretInput = "value123"
)

// TestSealedSecretCmd_EnvType_SingleOut tests --out with a single file;
// sealed secret goes to that file, keys default to sealed_decryption.pem / sealed_verification.pem.
func TestSealedSecretCmd_EnvType_SingleOut(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "sealed-secret-env-output.txt")

	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)

	rootCmd.SetArgs([]string{sealedsecret.ParameterName, "--in", sampleSealedSecretInput, "--type", "env", "--out", outputPath})
	err := rootCmd.Execute()
	assert.NoError(t, err)

	sealedContent, err := os.ReadFile(outputPath)
	assert.NoError(t, err)
	assert.NotEmpty(t, string(sealedContent))

	decryptionContent, err := os.ReadFile(filepath.Join(tmpDir, sealedsecret.DefaultDecryptionKeyFileName))
	assert.NoError(t, err)
	assert.NotEmpty(t, string(decryptionContent))

	verificationContent, err := os.ReadFile(filepath.Join(tmpDir, sealedsecret.DefaultVerificationKeyFileName))
	assert.NoError(t, err)
	assert.NotEmpty(t, string(verificationContent))
}

// TestSealedSecretCmd_WorkloadType_ThreeOut tests --out with 3 comma-separated file paths.
func TestSealedSecretCmd_WorkloadType_ThreeOut(t *testing.T) {
	tmpDir := t.TempDir()
	sealedPath := filepath.Join(tmpDir, "my_sealed.txt")
	decryptPath := filepath.Join(tmpDir, "my_decryption.pem")
	verifyPath := filepath.Join(tmpDir, "my_verification.pem")
	outFlag := sealedPath + "," + decryptPath + "," + verifyPath

	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)

	rootCmd.SetArgs([]string{sealedsecret.ParameterName, "--in", sampleSealedSecretInput, "--type", "workload", "--out", outFlag})
	err := rootCmd.Execute()
	assert.NoError(t, err)

	sealedContent, err := os.ReadFile(sealedPath)
	assert.NoError(t, err)
	assert.NotEmpty(t, string(sealedContent))

	decryptionContent, err := os.ReadFile(decryptPath)
	assert.NoError(t, err)
	assert.NotEmpty(t, string(decryptionContent))

	verificationContent, err := os.ReadFile(verifyPath)
	assert.NoError(t, err)
	assert.NotEmpty(t, string(verificationContent))
}

// TestSealedSecretCmd_CommandProperties tests command properties
func TestSealedSecretCmd_CommandProperties(t *testing.T) {
	assert.NotNil(t, sealedSecretCmd)
	assert.Equal(t, sealedsecret.ParameterName, sealedSecretCmd.Use)
	assert.Equal(t, sealedsecret.ParameterShortDescription, sealedSecretCmd.Short)
	assert.Equal(t, sealedsecret.ParameterLongDescription, sealedSecretCmd.Long)
}

// TestSealedSecretCmd_Flags tests if all required flags are present
func TestSealedSecretCmd_Flags(t *testing.T) {
	flags := []string{
		sealedsecret.InputFlagName,
		sealedsecret.TypeFlagName,
		sealedsecret.OutputFlagName,
		sealedsecret.EncryptionKeyFlagName,
		sealedsecret.SigningKeyFlagName,
	}

	for _, flagName := range flags {
		flag := sealedSecretCmd.Flags().Lookup(flagName)
		assert.NotNil(t, flag, "Expected flag '%s' to be present", flagName)
	}
}

// TestSealedSecretCmd_FlagShorthands tests that flags don't have shorthands (using PersistentFlags)
func TestSealedSecretCmd_FlagShorthands(t *testing.T) {
	inputFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.InputFlagName)
	assert.NotNil(t, inputFlag)
	assert.Equal(t, "", inputFlag.Shorthand)

	typeFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.TypeFlagName)
	assert.NotNil(t, typeFlag)
	assert.Equal(t, "", typeFlag.Shorthand)

	outputFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.OutputFlagName)
	assert.NotNil(t, outputFlag)
	assert.Equal(t, "", outputFlag.Shorthand)

	encKeyFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.EncryptionKeyFlagName)
	assert.NotNil(t, encKeyFlag)
	assert.Equal(t, "", encKeyFlag.Shorthand)

	signKeyFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.SigningKeyFlagName)
	assert.NotNil(t, signKeyFlag)
	assert.Equal(t, "", signKeyFlag.Shorthand)
}

// TestSealedSecretCmd_FlagDefaults tests flag default values
func TestSealedSecretCmd_FlagDefaults(t *testing.T) {
	inputFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.InputFlagName)
	assert.NotNil(t, inputFlag)
	assert.Equal(t, "", inputFlag.DefValue)

	typeFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.TypeFlagName)
	assert.NotNil(t, typeFlag)
	assert.Equal(t, "", typeFlag.DefValue)

	outputFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.OutputFlagName)
	assert.NotNil(t, outputFlag)
	assert.Equal(t, "", outputFlag.DefValue)

	encKeyFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.EncryptionKeyFlagName)
	assert.NotNil(t, encKeyFlag)
	assert.Equal(t, "", encKeyFlag.DefValue)

	signKeyFlag := sealedSecretCmd.Flags().Lookup(sealedsecret.SigningKeyFlagName)
	assert.NotNil(t, signKeyFlag)
	assert.Equal(t, "", signKeyFlag.DefValue)
}

// The sealed-secret subcommand must refuse to run outside contract-cli.
func TestSealedSecretCmd_WithoutHandshake(t *testing.T) {
	t.Setenv(HandshakeEnvVar, "")

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{sealedsecret.ParameterName, "--in", sampleSealedSecretInput, "--type", "env"})

	err := rootCmd.Execute()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "this plugin must be run through contract-cli")
}

// Help for the sealed-secret subcommand must show the full invocation users type
// and split mandatory and optional flags like the built-in contract-cli command.
func TestSealedSecretCmd_HelpUsageAndFlags(t *testing.T) {
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{sealedsecret.ParameterName, "--help"})

	assert.NoError(t, rootCmd.Execute())
	help := buf.String()
	assert.Contains(t, help, "contract-cli ccco sealed-secret [flags]")

	mandatory, optional, found := strings.Cut(help, "Optional Flags:")
	assert.True(t, found, "help must have an Optional Flags section")
	for _, flag := range []string{"--in", "--type"} {
		assert.Contains(t, mandatory, flag)
	}
	for _, flag := range []string{"--out", "--encryptionkey", "--signingkey"} {
		assert.Contains(t, optional, flag)
	}
}
