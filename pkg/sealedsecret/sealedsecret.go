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
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	csecrets "github.com/ibm-hyper-protect/contract-plugin-ccco/common/secrets"
)

// CccoSealedSecret seals secret for the "workload" or "env" contract section.
// encryptionKey and signingKey are optional PEM private keys; a key pair is generated for each one left empty.
//
// Returns: sealed secret, decryption key (private PEM), verification key (public PEM),
// SHA-256 of the input secret, SHA-256 of the sealed secret.
func CccoSealedSecret(secret, secretType, encryptionKey, signingKey string) (string, string, string, string, string, error) {
	var err error
	if secret == "" {
		return "", "", "", "", "", fmt.Errorf("secret cannot be empty")
	}

	if secretType != "workload" && secretType != "env" {
		return "", "", "", "", "", fmt.Errorf("invalid secret type: must be 'workload' or 'env'")
	}

	var encPubKey, encPrivKey, signPubKey, signPrivKey []byte

	if encryptionKey != "" {
		encPrivKey = []byte(encryptionKey)
		encPubKey, err = csecrets.ExtractPublicKeyFromPrivateNative(encPrivKey)
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("failed to extract public key from encryption private key: %w", err)
		}
	} else {
		encPubKey, encPrivKey, err = csecrets.GenerateRSAKeyPairNative()
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("failed to generate encryption key pair: %w", err)
		}
	}

	if signingKey != "" {
		signPrivKey = []byte(signingKey)
		signPubKey, err = csecrets.ExtractPublicKeyFromPrivateNative(signPrivKey)
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("failed to extract public key from signing private key: %w", err)
		}
	} else {
		signPubKey, signPrivKey, err = csecrets.GenerateRSAKeyPairNative()
		if err != nil {
			return "", "", "", "", "", fmt.Errorf("failed to generate signing key pair: %w", err)
		}
	}

	sealed, err := csecrets.EncryptSecretNative(secret, encPubKey, signPrivKey, secretType)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("failed to encrypt secret: %w", err)
	}

	inputSha := computeSha256(secret)
	encryptedSha := computeSha256(sealed)

	return sealed, string(encPrivKey), string(signPubKey), inputSha, encryptedSha, nil
}

// computeSha256 returns the hex SHA-256 of data.
func computeSha256(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}
