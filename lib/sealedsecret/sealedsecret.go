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

package sealedsecret

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ibm-hyper-protect/contract-plugin-ccco/common"
	"github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/sealedsecret"
	"github.com/spf13/cobra"
)

const (
	ParameterName             = "sealed-secret"
	ParameterShortDescription = "Generate sealed secret for CCCO"
	ParameterLongDescription  = `Generate a sealed secret for IBM Confidential Computing Containers for Red Hat Openshift Container Platform.

Creates a sealed secret that can be used in workload or environment sections
of your contract. The secret can be provided as a string or read from a file.`

	InputFlagName        = "in"
	InputFlagDescription = "Secret for sealing (provide as string or file path, use '-' for standard input)"

	TypeFlagName        = "type"
	TypeFlagDescription = "Type of secret: 'env' for env section of contract or 'workload' for workload section of contract"

	OutputFlagName        = "out"
	OutputFlagDescription = "Comma-separated output paths (1 or 3 values). With 1 value: <sealed-secret-file> (key files default to sealed_decryption.pem and sealed_verification.pem). With 3 values: <sealed-secret-file>,<decryption-key-file>,<verification-key-file>. Omit to print JSON to stdout."

	DefaultDecryptionKeyFileName   = "sealed_decryption.pem"
	DefaultVerificationKeyFileName = "sealed_verification.pem"

	EncryptionKeyFlagName        = "encryptionkey"
	EncryptionKeyFlagDescription = "Path to RSA private key for encryption (optional, generates new key if not provided)"

	SigningKeyFlagName        = "signingkey"
	SigningKeyFlagDescription = "Path to RSA private key for signing (optional, generates new key if not provided)"
)

// ValidateInput validates and returns the sealed-secret flags.
func ValidateInput(cmd *cobra.Command) (string, string, string, string, string, error) {
	inputData, err := cmd.Flags().GetString(InputFlagName)
	if err != nil {
		return "", "", "", "", "", err
	}

	if inputData == "" {
		err := fmt.Errorf("Error: required flag '--in' is missing")
		common.SetMandatoryFlagError(cmd, err)
	}

	common.ValidateStdinInput(cmd, inputData)

	secretType, err := cmd.Flags().GetString(TypeFlagName)
	if err != nil {
		return "", "", "", "", "", err
	}

	if secretType == "" {
		err := fmt.Errorf("Error: required flag '--type' is missing")
		common.SetMandatoryFlagError(cmd, err)
	}

	if secretType != "env" && secretType != "workload" {
		err := fmt.Errorf("Error: invalid value for '--type'. Must be 'env' or 'workload'")
		common.SetMandatoryFlagError(cmd, err)
	}

	outputPath, err := cmd.Flags().GetString(OutputFlagName)
	if err != nil {
		return "", "", "", "", "", err
	}

	encryptionKeyPath, err := cmd.Flags().GetString(EncryptionKeyFlagName)
	if err != nil {
		return "", "", "", "", "", err
	}

	signingKeyPath, err := cmd.Flags().GetString(SigningKeyFlagName)
	if err != nil {
		return "", "", "", "", "", err
	}

	return inputData, secretType, outputPath, encryptionKeyPath, signingKeyPath, nil
}

// GenerateSealedSecret reads the secret (stdin, file or literal) and optional key files, then seals it.
// Returns: sealed secret, decryption key, verification key, input SHA-256, sealed SHA-256.
func GenerateSealedSecret(inputDataPath, secretType, encryptionKeyPath, signingKeyPath string) (string, string, string, string, string, error) {
	var inputData string
	var err error

	if inputDataPath == "-" {
		inputData, err = common.ReadDataFromStdin()
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("unable to read input from standard input: %w", err)
		}
	} else {
		if common.CheckFileFolderExists(inputDataPath) {
			inputData, err = common.ReadDataFromFile(inputDataPath)
			if err != nil {
				return "", "", "", "", "", fmt.Errorf("unable to read input from file: %w", err)
			}
		} else {
			inputData = inputDataPath
		}
	}

	var encryptionKeyContent string
	if encryptionKeyPath != "" {
		encKeyStr, err := common.GetDataFromFile(encryptionKeyPath)
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("failed to read encryption key from file: %w", err)
		}
		encryptionKeyContent = encKeyStr
	}

	var signingKeyContent string
	if signingKeyPath != "" {
		signKeyStr, err := common.GetDataFromFile(signingKeyPath)
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("failed to read signing key from file: %w", err)
		}
		signingKeyContent = signKeyStr
	}

	sealedSecret, decryptionKey, verificationKey, inputSecretSha, encryptedSecretSha, err := sealedsecret.CccoSealedSecret(
		inputData,
		secretType,
		encryptionKeyContent,
		signingKeyContent,
	)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("failed to seal secret: %w", err)
	}

	return sealedSecret, decryptionKey, verificationKey, inputSecretSha, encryptedSecretSha, nil
}

// SealedSecretOutput is the JSON printed to stdout when --out is not set.
type SealedSecretOutput struct {
	SealedSecret    string `json:"sealed_secret"`
	DecryptionKey   string `json:"decryption_key"`
	VerificationKey string `json:"verification_key"`
}

// Output writes the sealed secret and keys to the files given by outputPath
// (see splitOutputPaths), or prints them as JSON when outputPath is empty.
// Keys are written with escaped newlines.
func Output(sealedSecret, decryptionKeyPEM, verificationKeyPEM, outputPath string) error {
	decryptionKeyFormatted := formatKeyWithEscapedNewlines(decryptionKeyPEM)
	verificationKeyFormatted := formatKeyWithEscapedNewlines(verificationKeyPEM)

	if outputPath != "" {
		sealedValuePath, decryptionKeyPath, verificationKeyPath, err := splitOutputPaths(outputPath)
		if err != nil {
			return err
		}

		if err := common.WriteDataToFile(sealedValuePath, sealedSecret); err != nil {
			return fmt.Errorf("failed to write sealed secret to file: %w", err)
		}
		if err := common.WriteDataToFile(decryptionKeyPath, decryptionKeyFormatted); err != nil {
			return fmt.Errorf("failed to write decryption key to file: %w", err)
		}
		if err := common.WriteDataToFile(verificationKeyPath, verificationKeyFormatted); err != nil {
			return fmt.Errorf("failed to write verification key to file: %w", err)
		}

		fmt.Printf("Sealed value written to:               %s\n", sealedValuePath)
		fmt.Printf("Decryption key written to:  (private)  %s\n", decryptionKeyPath)
		fmt.Printf("Verification key written to: (public)  %s\n", verificationKeyPath)
	} else {
		out := SealedSecretOutput{
			SealedSecret:    sealedSecret,
			DecryptionKey:   decryptionKeyFormatted,
			VerificationKey: verificationKeyFormatted,
		}
		jsonBytes, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal output to JSON: %w", err)
		}
		fmt.Println(string(jsonBytes))
	}

	return nil
}

// splitOutputPaths parses --out: either "<sealed>" (keys use the default file names in the same
// directory) or "<sealed>,<decryption-key>,<verification-key>". Any other count is an error.
func splitOutputPaths(outputPath string) (sealedValuePath, decryptionKeyPath, verificationKeyPath string, err error) {
	parts := strings.Split(outputPath, ",")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}

	switch len(parts) {
	case 1:
		sealedValuePath = parts[0]
		dir := filepath.Dir(parts[0])
		decryptionKeyPath = filepath.Join(dir, DefaultDecryptionKeyFileName)
		verificationKeyPath = filepath.Join(dir, DefaultVerificationKeyFileName)
	case 3:
		sealedValuePath = parts[0]
		decryptionKeyPath = parts[1]
		verificationKeyPath = parts[2]
	default:
		err = fmt.Errorf("--out accepts 1 or 3 comma-separated values, got %d", len(parts))
	}
	return
}

// formatKeyWithEscapedNewlines replaces newlines with the literal "\n" so a key fits on one line.
func formatKeyWithEscapedNewlines(key string) string {
	return strings.ReplaceAll(key, "\n", "\\n")
}
