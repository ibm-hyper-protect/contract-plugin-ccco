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
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/ibm-hyper-protect/contract-plugin-ccco/lib/imagespec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const imageSpecHelperEnv = "CCCO_TEST_IMAGESPEC_SUBPROCESS"

// pushImageSpecTestImage starts an in-process registry and pushes a small image to it.
func pushImageSpecTestImage(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(registry.New())
	t.Cleanup(srv.Close)

	img, err := mutate.Config(empty.Image, v1.Config{
		User:         "26",
		Env:          []string{"PGUSER=postgres"},
		Entrypoint:   []string{"/entrypoint.sh"},
		ExposedPorts: map[string]struct{}{"5432/tcp": {}, "22/tcp": {}},
	})
	require.NoError(t, err)

	refStr := strings.TrimPrefix(srv.URL, "http://") + "/ns/postgres-test:v1"
	ref, err := name.ParseReference(refStr)
	require.NoError(t, err)
	require.NoError(t, remote.Write(ref, img))
	return refStr
}

// resetImageSpecFlags clears flag values after the test; Cobra keeps them between Execute calls.
// A leftover --help would make later runs skip PersistentPreRunE (the handshake check).
func resetImageSpecFlags(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		if f := imageSpecCmd.Flags().Lookup("help"); f != nil {
			_ = f.Value.Set("false")
			f.Changed = false
		}
		for _, f := range []string{
			imagespec.InputFlagName, imagespec.OutputFlagName, imagespec.UserFlagName,
			imagespec.PassFlagName, imagespec.ContainerNameFlagName,
		} {
			_ = imageSpecCmd.PersistentFlags().Set(f, "")
		}
	})
}

// runImageSpec executes the command and returns what it wrote to the real stdout.
func runImageSpec(t *testing.T, args ...string) string {
	t.Helper()
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)
	resetImageSpecFlags(t)

	r, w, err := os.Pipe()
	require.NoError(t, err)
	orig := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	rootCmd.SetArgs(append([]string{imagespec.ParameterName}, args...))
	execErr := rootCmd.Execute()

	require.NoError(t, w.Close())
	os.Stdout = orig
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, execErr)
	return string(out)
}

// stdout must be pure YAML, identical to the built-in contract-cli image-spec: no "Image user:" line.
func TestImageSpecCmd_Stdout(t *testing.T) {
	ref := pushImageSpecTestImage(t)

	out := runImageSpec(t, "--in", ref)

	assert.True(t, strings.HasPrefix(out, "# image user: postgres\n"), "stdout must start with the YAML header comment, got:\n%s", out)
	assert.NotContains(t, out, "Image user:")
	assert.Contains(t, out, "name: postgres-test")
	assert.Contains(t, out, "runAsUser: 26")
	assert.Contains(t, out, "containerPort: 22")
	assert.Contains(t, out, "containerPort: 5432")
}

func TestImageSpecCmd_ContainerName(t *testing.T) {
	ref := pushImageSpecTestImage(t)

	out := runImageSpec(t, "--in", ref, "--container-name", "custom")

	assert.Contains(t, out, "name: custom")
}

func TestImageSpecCmd_OutFile(t *testing.T) {
	ref := pushImageSpecTestImage(t)
	outPath := filepath.Join(t.TempDir(), "pod.yaml")

	stdout := runImageSpec(t, "--in", ref, "--out", outPath)

	assert.Equal(t, "Successfully wrote pod YAML template to "+outPath+"\n", stdout)
	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(data), "# image user: postgres\n"))
	assert.Contains(t, string(data), "name: postgres-test")
}

// The command logs and exits non-zero on failure, so run it in a subprocess.
func TestImageSpecCmd_Errors(t *testing.T) {
	if os.Getenv(imageSpecHelperEnv) == "1" {
		args := strings.Fields(os.Getenv("CCCO_TEST_ARGS"))
		rootCmd.SetArgs(append([]string{imagespec.ParameterName}, args...))
		_ = rootCmd.Execute()
		return
	}

	tests := []struct {
		name string
		args string
		want string
	}{
		{"missing --in", "", "required flag '--in' is missing"},
		{"invalid image reference", "--in :::bad:::", "failed to generate image spec"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := exec.Command(os.Args[0], "-test.run=^TestImageSpecCmd_Errors$")
			c.Env = append(os.Environ(),
				imageSpecHelperEnv+"=1",
				"CCCO_TEST_ARGS="+tt.args,
				HandshakeEnvVar+"="+HandshakeEnvVal,
			)
			var stderr bytes.Buffer
			c.Stderr = &stderr
			err := c.Run()

			var exitErr *exec.ExitError
			require.ErrorAs(t, err, &exitErr, "command must exit non-zero")
			assert.NotEqual(t, 0, exitErr.ExitCode())
			assert.Contains(t, stderr.String(), tt.want)
		})
	}
}

func TestImageSpecCmd_WithoutHandshake(t *testing.T) {
	t.Setenv(HandshakeEnvVar, "")
	resetImageSpecFlags(t)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{imagespec.ParameterName, "--in", "example.com/img:v1"})

	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "this plugin must be run through contract-cli")
}

// Help for the image-spec subcommand must show the full invocation users type.
func TestImageSpecCmd_HelpUsageLine(t *testing.T) {
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)
	resetImageSpecFlags(t)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{imagespec.ParameterName, "--help"})

	require.NoError(t, rootCmd.Execute())
	assert.Contains(t, buf.String(), "contract-cli ccco image-spec [flags]")
}

// Flag names and the mandatory/optional split must match the built-in contract-cli command.
func TestImageSpecCmd_HelpFlags(t *testing.T) {
	t.Setenv(HandshakeEnvVar, HandshakeEnvVal)
	resetImageSpecFlags(t)

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{imagespec.ParameterName, "--help"})

	require.NoError(t, rootCmd.Execute())
	mandatory, optional, found := strings.Cut(buf.String(), "Optional Flags:")
	require.True(t, found, "help must have an Optional Flags section")
	assert.Contains(t, mandatory, "--in")
	for _, flag := range []string{"--out", "--username", "--password", "--container-name"} {
		assert.Contains(t, optional, flag)
	}
}
