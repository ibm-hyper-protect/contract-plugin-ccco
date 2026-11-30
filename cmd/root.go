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
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const (
	toolName             = "contract-plugin-ccco"
	toolShortDescription = "CCCO plugin for IBM Confidential Computing contract-cli"
	toolLongDescription  = `contract-plugin-ccco provides commands and tooling for IBM Confidential Computing Containers for Red Hat OpenShift Container Platform (CCCO).

Documentation: https://ibm-hyper-protect.github.io/contract-cli/`

	// HandshakeEnvVar is the environment variable injected by contract-cli on dispatch.
	HandshakeEnvVar = "CONTRACT_CLI_PLUGIN"
	// HandshakeEnvVal is the expected value of HandshakeEnvVar.
	HandshakeEnvVal = "1"
)

var (
	rootCmd = &cobra.Command{
		Use:   "ccco",
		Short: toolShortDescription,
		Long:  toolLongDescription,
		// The plugin only runs through contract-cli, so usage lines show the full invocation
		// (e.g. "contract-cli ccco initdata [flags]") instead of the bare plugin name.
		Annotations: map[string]string{cobra.CommandDisplayNameAnnotation: "contract-cli ccco"},
		Version:     cliVersion,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return CheckHandshake()
		},
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%s version %s %s %s\nRelease: %s\n", toolName, cliVersion, cliOsName, cliOsArch, cliBuildDate)
		},
	}

	cliVersion   = "dev"
	cliOsName    = "unknown"
	cliOsArch    = "unknown"
	cliBuildDate = "unknown"
)

// CheckHandshake returns an error unless the plugin was started by contract-cli.
// main() calls it first so that --version and --help are rejected as well;
// Cobra skips PersistentPreRunE for those flags.
func CheckHandshake() error {
	if os.Getenv(HandshakeEnvVar) != HandshakeEnvVal {
		return fmt.Errorf("this plugin must be run through contract-cli")
	}
	return nil
}

// Execute executes the root command.
func Execute() {
	rootCmd.Root().CompletionOptions.DisableDefaultCmd = true

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// SetVersionInfo sets CLI metadata from build parameters.
func SetVersionInfo(version, osName, osArch, buildDate string) {
	cliVersion = version
	cliOsName = osName
	cliOsArch = osArch
	cliBuildDate = buildDate

	rootCmd.Version = fmt.Sprintf("%s %s %s build %s", version, osName, osArch, buildDate)
}
