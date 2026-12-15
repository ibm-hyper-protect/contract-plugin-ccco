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
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCccoSealedSecretWorkload tests sealing a workload secret.
func TestCccoSealedSecretWorkload(t *testing.T) {
	sealedSecret, decryptionKey, verificationKey, inputSha, encryptedSha, err := CccoSealedSecret("test-secret", "workload", "", "")
	assert.NoError(t, err, "Failed to seal secret")

	assert.True(t, strings.HasPrefix(sealedSecret, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")

	parts := strings.Split(sealedSecret, ".")
	assert.Equal(t, 4, len(parts), "Expected 4 parts in sealed secret (sealed.header.payload.signature)")

	assert.NotEmpty(t, decryptionKey, "Decryption key is empty")
	assert.NotEmpty(t, verificationKey, "Verification key is empty")

	assert.Contains(t, decryptionKey, "BEGIN", "Decryption key not in PEM format")
	assert.Contains(t, verificationKey, "BEGIN PUBLIC KEY", "Verification key not in PEM format")

	assert.NotEmpty(t, inputSha, "Input SHA is empty")
	assert.NotEmpty(t, encryptedSha, "Encrypted SHA is empty")
	assert.Equal(t, 64, len(inputSha), "Input SHA should be 64 characters (SHA-256 hex)")
	assert.Equal(t, 64, len(encryptedSha), "Encrypted SHA should be 64 characters (SHA-256 hex)")
}

// TestCccoSealedSecretEnv tests sealing an environment secret.
func TestCccoSealedSecretEnv(t *testing.T) {
	sealedSecret, _, _, _, _, err := CccoSealedSecret("test-secret", "env", "", "")
	assert.NoError(t, err, "Failed to seal secret")

	assert.True(t, strings.HasPrefix(sealedSecret, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")

	parts := strings.Split(sealedSecret, ".")
	assert.Equal(t, 4, len(parts), "Expected 4 parts in sealed secret")
}

// TestCccoSealedSecretEmptySecret tests that empty secrets are rejected.
func TestCccoSealedSecretEmptySecret(t *testing.T) {
	_, _, _, _, _, err := CccoSealedSecret("", "workload", "", "")
	assert.Error(t, err, "Expected error for empty secret")
	assert.Contains(t, err.Error(), "empty", "Expected error message to mention 'empty'")
}

// TestCccoSealedSecretInvalidType tests that invalid secret types are rejected.
func TestCccoSealedSecretInvalidType(t *testing.T) {
	_, _, _, _, _, err := CccoSealedSecret("test", "invalid", "", "")
	assert.Error(t, err, "Expected error for invalid secret type")
	assert.Contains(t, err.Error(), "invalid secret type", "Expected error message to mention 'invalid secret type'")
}

// TestCccoSealedSecretDifferentSecrets tests that different secrets produce different results.
func TestCccoSealedSecretDifferentSecrets(t *testing.T) {
	sealed1, decKey1, _, inputSha1, encSha1, err := CccoSealedSecret("secret1", "workload", "", "")
	assert.NoError(t, err, "Failed to seal first secret")

	sealed2, decKey2, _, inputSha2, encSha2, err := CccoSealedSecret("secret2", "workload", "", "")
	assert.NoError(t, err, "Failed to seal second secret")

	// Sealed secrets should be different
	assert.NotEqual(t, sealed1, sealed2, "Different secrets produced identical sealed secrets")

	// Keys should be different (freshly generated each time)
	assert.NotEqual(t, decKey1, decKey2, "Different calls produced identical decryption keys")

	// Input SHAs should be different
	assert.NotEqual(t, inputSha1, inputSha2, "Different secrets produced identical input SHAs")

	// Encrypted SHAs should be different
	assert.NotEqual(t, encSha1, encSha2, "Different secrets produced identical encrypted SHAs")
}

// TestCccoSealedSecretLongSecret tests sealing a longer secret.
func TestCccoSealedSecretLongSecret(t *testing.T) {
	longSecret := strings.Repeat("This is a long secret. ", 100)
	sealedSecret, _, _, _, _, err := CccoSealedSecret(longSecret, "workload", "", "")
	assert.NoError(t, err, "Failed to seal long secret")
	assert.True(t, strings.HasPrefix(sealedSecret, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")
}

// TestCccoSealedSecretSpecialCharacters tests sealing secrets with special characters.
func TestCccoSealedSecretSpecialCharacters(t *testing.T) {
	specialSecrets := []string{
		"password!@#$%^&*()",
		"key with spaces",
		"unicode: 你好世界",
		"newlines\nand\ttabs",
		`{"json": "value"}`,
	}

	for _, secret := range specialSecrets {
		t.Run(secret, func(t *testing.T) {
			sealedSecret, _, _, _, _, err := CccoSealedSecret(secret, "workload", "", "")
			assert.NoError(t, err, "Failed to seal secret with special characters")
			assert.True(t, strings.HasPrefix(sealedSecret, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")
		})
	}
}

// BenchmarkCccoSealedSecret benchmarks the complete seal secret operation.
func BenchmarkCccoSealedSecret(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _, _, _, _, err := CccoSealedSecret("benchmark-secret", "workload", "", "")
		assert.NoError(b, err, "Failed to seal secret")
	}
}

// TestDecryptWithGoCrypto demonstrates that sealed secrets created with native Go crypto
// can be decrypted using Go's crypto packages (AES-256-GCM + RSA-OAEP-SHA512).
func TestDecryptWithGoCrypto(t *testing.T) {
	originalSecret := "my-test-password-123"

	sealedSecret, decryptionKeyPEM, _, inputSha, encryptedSha, err := CccoSealedSecret(originalSecret, "workload", "", "")
	assert.NoError(t, err, "Failed to seal secret")

	expectedInputSha := computeSha256(originalSecret)
	assert.Equal(t, expectedInputSha, inputSha, "Input SHA doesn't match")

	expectedEncryptedSha := computeSha256(sealedSecret)
	assert.Equal(t, expectedEncryptedSha, encryptedSha, "Encrypted SHA doesn't match")

	parts := strings.Split(sealedSecret, ".")
	assert.Equal(t, 4, len(parts), "Invalid sealed secret format")
	assert.Equal(t, "sealed", parts[0], "Invalid sealed secret format")

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	assert.NoError(t, err, "Failed to decode payload")

	// Define envelope structure for decryption
	type envelope struct {
		Version       string `json:"version"`
		Type          string `json:"type"`
		KeyID         string `json:"key_id"`
		EncryptedKey  string `json:"encrypted_key"`
		EncryptedData string `json:"encrypted_data"`
		WrapType      string `json:"wrap_type"`
		IV            string `json:"iv"`
		Provider      string `json:"provider"`
	}

	var env envelope
	err = json.Unmarshal(payloadBytes, &env)
	assert.NoError(t, err, "Failed to unmarshal envelope")

	assert.Equal(t, "A256GCM", env.WrapType, "Expected wrap_type A256GCM")

	encryptedAESKey, err := base64.StdEncoding.DecodeString(env.EncryptedKey)
	assert.NoError(t, err, "Failed to decode encrypted AES key")

	block, _ := pem.Decode([]byte(decryptionKeyPEM))
	assert.NotNil(t, block, "Failed to parse PEM block")

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS1 format
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		assert.NoError(t, err, "Failed to parse private key")
	}

	rsaPrivateKey, ok := privateKey.(*rsa.PrivateKey)
	assert.True(t, ok, "Not an RSA private key")

	aesKey, err := rsa.DecryptPKCS1v15(rand.Reader, rsaPrivateKey, encryptedAESKey)
	assert.NoError(t, err, "Failed to decrypt AES key")

	encryptedData, err := base64.StdEncoding.DecodeString(env.EncryptedData)
	assert.NoError(t, err, "Failed to decode encrypted data")

	iv, err := base64.StdEncoding.DecodeString(env.IV)
	assert.NoError(t, err, "Failed to decode IV")

	block2, err := aes.NewCipher(aesKey)
	assert.NoError(t, err, "Failed to create AES cipher")

	gcm, err := cipher.NewGCM(block2)
	assert.NoError(t, err, "Failed to create GCM")

	// GCM decrypt (nonce is the IV, ciphertext includes auth tag)
	decryptedData, err := gcm.Open(nil, iv, encryptedData, nil)
	assert.NoError(t, err, "Failed to decrypt data with GCM")

	decryptedSecret := string(decryptedData)

	assert.Equal(t, originalSecret, decryptedSecret, "Decrypted secret doesn't match original")
}

// TestVerifySignatureWithGoCrypto demonstrates signature verification using Go crypto.
func TestVerifySignatureWithGoCrypto(t *testing.T) {
	sealedSecret, _, verificationKeyPEM, _, _, err := CccoSealedSecret("test-secret", "workload", "", "")
	assert.NoError(t, err, "Failed to seal secret")

	parts := strings.Split(sealedSecret, ".")
	assert.Equal(t, 4, len(parts), "Invalid JWS format")

	signatureBytes, err := base64.RawURLEncoding.DecodeString(parts[3])
	assert.NoError(t, err, "Failed to decode signature")

	block, _ := pem.Decode([]byte(verificationKeyPEM))
	assert.NotNil(t, block, "Failed to parse PEM block")

	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	assert.NoError(t, err, "Failed to parse public key")

	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	assert.True(t, ok, "Not an RSA public key")

	// Per JWS spec, signature is computed over: BASE64URL(header) || '.' || BASE64URL(payload)
	signingInput := parts[1] + "." + parts[2]

	hashed := sha512.Sum512([]byte(signingInput))
	err = rsa.VerifyPKCS1v15(rsaPublicKey, crypto.SHA512, hashed[:], signatureBytes)
	assert.NoError(t, err, "Signature verification failed")
}

// TestCccoSealedSecretWithProvidedKeys tests sealing with user-provided encryption and signing keys as strings.
func TestCccoSealedSecretWithProvidedKeys(t *testing.T) {
	_, encPrivKey, err := generateRSAKeyPairNative()
	assert.NoError(t, err, "Failed to generate encryption key pair")

	_, signPrivKey, err := generateRSAKeyPairNative()
	assert.NoError(t, err, "Failed to generate signing key pair")

	sealedSecret, decryptionKey, _, _, _, err := CccoSealedSecret("test-secret", "workload", string(encPrivKey), string(signPrivKey))
	assert.NoError(t, err, "Failed to seal secret with provided keys")

	assert.True(t, strings.HasPrefix(sealedSecret, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")

	assert.Equal(t, string(encPrivKey), decryptionKey, "Returned decryption key doesn't match provided encryption key")

	parts := strings.Split(sealedSecret, ".")
	assert.Equal(t, 4, len(parts), "Expected 4 parts in sealed secret")
}

// TestCccoSealedSecretWithPartialKeys tests that providing only one key generates the other.
func TestCccoSealedSecretWithPartialKeys(t *testing.T) {
	_, encPrivKey, err := generateRSAKeyPairNative()
	assert.NoError(t, err, "Failed to generate encryption key pair")

	sealed1, decKey1, verKey1, _, _, err := CccoSealedSecret("test-secret", "workload", string(encPrivKey), "")
	assert.NoError(t, err, "Failed to seal secret with partial keys")

	assert.True(t, strings.HasPrefix(sealed1, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")

	assert.Equal(t, string(encPrivKey), decKey1, "Returned decryption key doesn't match provided encryption key")

	assert.NotEmpty(t, verKey1, "Verification key should have been generated but is empty")

	_, signPrivKey, err := generateRSAKeyPairNative()
	assert.NoError(t, err, "Failed to generate signing key pair")

	sealed2, decKey2, _, _, _, err := CccoSealedSecret("test-secret", "env", "", string(signPrivKey))
	assert.NoError(t, err, "Failed to seal secret with partial keys")

	assert.True(t, strings.HasPrefix(sealed2, "sealed."), "Sealed secret doesn't have 'sealed.' prefix")

	assert.NotEmpty(t, decKey2, "Decryption key should have been generated but is empty")
}

// Helper function to generate RSA key pair for testing
func generateRSAKeyPairNative() (publicKeyPEM, privateKeyPEM []byte, err error) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	privKeyBytes := x509.MarshalPKCS1PrivateKey(privKey)
	privateKeyPEM = pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privKeyBytes,
	})

	pubKeyBytes, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	publicKeyPEM = pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	})

	return publicKeyPEM, privateKeyPEM, nil
}
