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

package imagespec

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testRegUser = "tester"
	testRegPass = "s3cret"
)

// startTestRegistry starts an in-process OCI registry. When requireAuth is true,
// every request must carry the basic-auth credentials above.
// It returns the registry host (127.0.0.1:port) which go-containerregistry reaches over plain HTTP.
func startTestRegistry(t *testing.T, requireAuth bool) string {
	t.Helper()
	var handler http.Handler = registry.New()
	if requireAuth {
		inner := handler
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, p, ok := r.BasicAuth()
			if !ok || u != testRegUser || p != testRegPass {
				w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			inner.ServeHTTP(w, r)
		})
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return strings.TrimPrefix(srv.URL, "http://")
}

// pushTestImage pushes an empty image carrying cfg to host/repo:tag and returns the reference.
func pushTestImage(t *testing.T, host, repo string, cfg v1.Config, auth *remote.Option) string {
	t.Helper()
	img, err := mutate.Config(empty.Image, cfg)
	require.NoError(t, err)

	refStr := host + "/" + repo + ":v1"
	ref, err := name.ParseReference(refStr)
	require.NoError(t, err)

	var opts []remote.Option
	if auth != nil {
		opts = append(opts, *auth)
	}
	require.NoError(t, remote.Write(ref, img, opts...))
	return refStr
}

func testImageConfig() v1.Config {
	return v1.Config{
		User:         "26",
		Env:          []string{"PGUSER=postgres", "PATH=/usr/bin"},
		Entrypoint:   []string{"/entrypoint.sh"},
		Cmd:          []string{"run"},
		WorkingDir:   "/data",
		ExposedPorts: map[string]struct{}{"5432/tcp": {}, "22/tcp": {}},
	}
}

func TestCccoGenerateImageSpec_Anonymous(t *testing.T) {
	host := startTestRegistry(t, false)
	ref := pushTestImage(t, host, "ns/postgres-test", testImageConfig(), nil)

	out, user, inSha, outSha, err := CccoGenerateImageSpec(ref, "", "", "")
	require.NoError(t, err)

	assert.Equal(t, "postgres", user)
	assert.True(t, strings.HasPrefix(out, "# image user: postgres\n"))
	assert.Contains(t, out, "name: postgres-test")
	assert.Contains(t, out, "image: "+ref)
	assert.Contains(t, out, "runAsUser: 26")
	assert.Contains(t, out, "workingDir: /data")
	assert.Contains(t, out, "containerPort: 22")
	assert.Contains(t, out, "containerPort: 5432")
	assert.Equal(t, computeSha256(ref), inSha)
	assert.Len(t, outSha, 64)

	// A second run must produce byte-identical output and checksum.
	out2, _, _, outSha2, err := CccoGenerateImageSpec(ref, "", "", "")
	require.NoError(t, err)
	assert.Equal(t, out, out2)
	assert.Equal(t, outSha, outSha2)
}

// With an empty containerName the name is derived from the last path element of the repository.
func TestCccoGenerateImageSpec_DefaultContainerName(t *testing.T) {
	host := startTestRegistry(t, false)
	ref := pushTestImage(t, host, "deep/ns/my-service", testImageConfig(), nil)

	out, _, _, _, err := CccoGenerateImageSpec(ref, "", "", "")
	require.NoError(t, err)
	assert.Contains(t, out, "name: my-service")
}

func TestCccoGenerateImageSpec_ContainerNameOverride(t *testing.T) {
	host := startTestRegistry(t, false)
	ref := pushTestImage(t, host, "ns/app", testImageConfig(), nil)

	out, _, _, _, err := CccoGenerateImageSpec(ref, "custom", "", "")
	require.NoError(t, err)
	assert.Contains(t, out, "name: custom")
}

func TestCccoGenerateImageSpec_BasicAuth(t *testing.T) {
	host := startTestRegistry(t, true)
	pushAuth := remote.WithAuth(basicAuth(testRegUser, testRegPass))
	ref := pushTestImage(t, host, "ns/private", testImageConfig(), &pushAuth)

	out, user, _, _, err := CccoGenerateImageSpec(ref, "", testRegUser, testRegPass)
	require.NoError(t, err)
	assert.Equal(t, "postgres", user)
	assert.Contains(t, out, "name: private")
}

func TestCccoGenerateImageSpec_BasicAuth_WrongPassword(t *testing.T) {
	host := startTestRegistry(t, true)
	pushAuth := remote.WithAuth(basicAuth(testRegUser, testRegPass))
	ref := pushTestImage(t, host, "ns/private", testImageConfig(), &pushAuth)

	_, _, _, _, err := CccoGenerateImageSpec(ref, "", testRegUser, "wrong")
	assert.ErrorContains(t, err, "failed to fetch image")
}

func TestCccoGenerateImageSpec_AnonymousAgainstPrivateRegistry(t *testing.T) {
	host := startTestRegistry(t, true)
	pushAuth := remote.WithAuth(basicAuth(testRegUser, testRegPass))
	ref := pushTestImage(t, host, "ns/private", testImageConfig(), &pushAuth)

	_, _, _, _, err := CccoGenerateImageSpec(ref, "", "", "")
	assert.ErrorContains(t, err, "failed to fetch image")
}

func TestCccoGenerateImageSpec_ImageNotFound(t *testing.T) {
	host := startTestRegistry(t, false)
	_, _, _, _, err := CccoGenerateImageSpec(host+"/ns/missing:v1", "", "", "")
	assert.ErrorContains(t, err, "failed to fetch image")
}

func basicAuth(user, pass string) authn.Authenticator {
	return &authn.Basic{Username: user, Password: pass}
}
