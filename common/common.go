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
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// CheckFileFolderExists checks if a file or directory exists.
func CheckFileFolderExists(folderFilePath string) bool {
	_, err := os.Stat(folderFilePath)
	return !os.IsNotExist(err)
}

// ReadDataFromFile reads data from the specified file path.
func ReadDataFromFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// GetDataFromFile reads the file at the given path, returning an empty string when the path is empty.
func GetDataFromFile(filePath string) (string, error) {
	if filePath == "" {
		return "", nil
	}
	return ReadDataFromFile(filePath)
}

// ReadDataFromStdin reads data from standard input.
func ReadDataFromStdin() (string, error) {
	content, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", fmt.Errorf("unable to read input from standard input: %w", err)
	}
	return string(content), nil
}

// ReadDataFromFileOrStdin reads input data from stdin when inputPath is "-" or from the filesystem otherwise.
func ReadDataFromFileOrStdin(inputPath string) (string, error) {
	if inputPath == "-" {
		return ReadDataFromStdin()
	}
	if !CheckFileFolderExists(inputPath) {
		return "", fmt.Errorf("the contract path doesn't exist")
	}
	return ReadDataFromFile(inputPath)
}

// ReadBinaryFileAsBase64 reads a binary file from disk and encodes it as Base64 string.
func ReadBinaryFileAsBase64(binPath string) (string, error) {
	if !CheckFileFolderExists(binPath) {
		return "", fmt.Errorf("the SE header binary file path doesn't exist")
	}
	binBytes, err := os.ReadFile(binPath)
	if err != nil {
		return "", fmt.Errorf("unable to read SE header binary file: %w", err)
	}
	return base64.StdEncoding.EncodeToString(binBytes), nil
}

// IsStdinAvailable checks if stdin has data available (piped or redirected).
func IsStdinAvailable() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) == 0
}

// ValidateStdinInput validates stdin vs flag conflicts.
func ValidateStdinInput(cmd *cobra.Command, inputData string) {
	if inputData == "-" && !IsStdinAvailable() {
		err := fmt.Errorf("Error: '--in -' specified but no standard input data detected. Pipe data to standard input or use a file path instead")
		SetMandatoryFlagError(cmd, err)
	}

	if inputData != "-" && IsStdinAvailable() {
		err := fmt.Errorf("Error: standard input data detected but --in specifies a file path '%s'. Use '--in -' to read from standard input or remove piped input to read from file", inputData)
		SetMandatoryFlagError(cmd, err)
	}
}

// WriteDataToFile writes data to a file securely (0600 mode).
func WriteDataToFile(filePath, data string) error {
	_ = os.Remove(filePath)

	dataFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to create file - %v", err)
	}
	defer dataFile.Close()

	_, err = dataFile.WriteString(data)
	if err != nil {
		return fmt.Errorf("failed to write data - %v", err)
	}

	return nil
}

// SetCustomHelpTemplate formats the Cobra help output according to IBM contract-cli guidelines.
func SetCustomHelpTemplate(cmd *cobra.Command, requiredFlags map[string]bool) {
	cmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()

		fmt.Fprintln(out, "Usage:")
		fmt.Fprintf(out, "  %s [flags]\n\n", cmd.CommandPath())

		maxLen := 0
		cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if len(f.Name) > maxLen {
				maxLen = len(f.Name)
			}
		})

		printFlags := func(mandatory bool) {
			cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
				if requiredFlags[f.Name] != mandatory {
					return
				}
				padding := maxLen - len(f.Name) + 2
				fmt.Fprintf(out, "  --%s%s%s\n", f.Name, strings.Repeat(" ", padding), f.Usage)
			})
		}

		fmt.Fprintln(out, "Mandatory Flags:")
		printFlags(true)

		fmt.Fprintln(out, "\nOptional Flags:")
		printFlags(false)
	})
}

// SetCustomErrorTemplate customizes Cobra flag error handling to print command usage.
func SetCustomErrorTemplate(cmd *cobra.Command) {
	cmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		SetMandatoryFlagError(cmd, err)
		return nil
	})

	cmd.SilenceUsage = true
}

// SetMandatoryFlagError prints missing flag error and exits.
func SetMandatoryFlagError(cmd *cobra.Command, err error) {
	out := cmd.ErrOrStderr()
	fmt.Fprintln(out, err)
	fmt.Fprintln(out)
	cmd.Usage()
	os.Exit(1)
}
