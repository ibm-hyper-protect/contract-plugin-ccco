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

package initdata

import (
	"fmt"

	"github.com/ibm-hyper-protect/contract-plugin-ccco/common"
	pkgInitdata "github.com/ibm-hyper-protect/contract-plugin-ccco/pkg/initdata"
	"github.com/spf13/cobra"
)

const (
	ParameterName             = "initdata"
	ParameterShortDescription = "Gzip and Encoded initdata annotation"
	ParameterLongDescription  = `Gzip and Encoded initdata annotation`

	InputFlagName        = "in"
	InputFlagDescription = "Path of Signed and Encrypted contract (use '-' for standard input)"

	SehdrBinFlagName        = "sehdr"
	SehdrBinFlagDescription = "Path to SE header binary file (.bin) for baremetal solution"

	OutputFlagName        = "out"
	OutputFlagDescription = "Path to save Gzipped and encoded initdata value"

	ExtraRootCertsFlagName        = "extra_root_certificates"
	ExtraRootCertsFlagDescription = "Path(s) to PEM certificate file(s) to embed as extra_root_certificates in cdh.toml (can be specified multiple times)"
)

// emptyParameterErrMessage is the error text contract-cli reports for an empty required value.
const emptyParameterErrMessage = "required parameter is empty"

// ValidateInput validates inputs and retrieves flag values for initdata.
func ValidateInput(cmd *cobra.Command) (string, string, string, []string, error) {
	inputData, err := cmd.Flags().GetString(InputFlagName)
	if err != nil {
		return "", "", "", nil, err
	}

	if inputData == "" {
		err := fmt.Errorf("Error: required flag '--in' is missing")
		common.SetMandatoryFlagError(cmd, err)
	}

	// Validate stdin input
	common.ValidateStdinInput(cmd, inputData)

	sehdrBinPath, err := cmd.Flags().GetString(SehdrBinFlagName)
	if err != nil {
		return "", "", "", nil, err
	}

	outputPath, err := cmd.Flags().GetString(OutputFlagName)
	if err != nil {
		return "", "", "", nil, err
	}

	extraRootCertPaths, err := cmd.Flags().GetStringArray(ExtraRootCertsFlagName)
	if err != nil {
		return "", "", "", nil, err
	}

	return inputData, sehdrBinPath, outputPath, extraRootCertPaths, nil
}

// GenerateInitdata orchestrates file/stdin reading and calls CccoInitdata.
func GenerateInitdata(inputDataPath, sehdrBinPath string, extraRootCertPaths []string) (string, bool, error) {
	inputData, err := common.ReadDataFromFileOrStdin(inputDataPath)
	if err != nil {
		return "", false, err
	}

	var sehdrBase64 string
	isBaremetal := false
	if sehdrBinPath != "" {
		sehdrBase64, err = common.ReadBinaryFileAsBase64(sehdrBinPath)
		if err != nil {
			return "", false, err
		}
		if sehdrBase64 == "" {
			return "", false, fmt.Errorf("unable to encode SE header binary to base64: %s", emptyParameterErrMessage)
		}
		isBaremetal = true
	}

	var extraRootCerts []string
	for _, certPath := range extraRootCertPaths {
		if certPath == "" {
			continue
		}
		if !common.CheckFileFolderExists(certPath) {
			return "", false, fmt.Errorf("the extra root certificate path doesn't exist: %s", certPath)
		}
		certData, err := common.ReadDataFromFile(certPath)
		if err != nil {
			return "", false, fmt.Errorf("unable to read extra root certificate file %s: %w", certPath, err)
		}
		extraRootCerts = append(extraRootCerts, certData)
	}

	gzipInitdata, _, _, err := pkgInitdata.CccoInitdata(inputData, sehdrBase64, extraRootCerts)
	if err != nil {
		return "", false, err
	}
	return gzipInitdata, isBaremetal, nil
}

// PrintInitdata prints the generated gzipped initdata to file or stdout.
func PrintInitdata(gzippedData, outputPath string, isBaremetal bool) error {
	if outputPath != "" {
		err := common.WriteDataToFile(outputPath, gzippedData)
		if err != nil {
			return err
		}
		if isBaremetal {
			fmt.Println("Successfully generated gzipped initdata annotation for baremetal solution")
		} else {
			fmt.Println("Successfully generated gzipped initdata annotation for peerpod solution")
		}
	} else {
		fmt.Println(gzippedData)
	}
	return nil
}
