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
	"log"

	"github.com/ibm-hyper-protect/contract-plugin-ccco/common"
	"github.com/ibm-hyper-protect/contract-plugin-ccco/lib/regogenerator"
	"github.com/spf13/cobra"
)

// regoGeneratorCmd represents the rego-generator command
var regoGeneratorCmd = &cobra.Command{
	Use:   regogenerator.ParameterName,
	Short: regogenerator.ParameterShortDescription,
	Long:  regogenerator.ParameterLongDescription,
	Run: func(cmd *cobra.Command, args []string) {
		inputPath, outputPath, format, err := regogenerator.ValidateInput(cmd)
		if err != nil {
			log.Fatal(err)
		}

		policy, policyBase64, err := regogenerator.Process(inputPath)
		if err != nil {
			log.Fatal(err)
		}

		err = regogenerator.Output(outputPath, format, policy, policyBase64)
		if err != nil {
			log.Fatal(err)
		}
	},
}

// init registers the rego-generator command and its flags
func init() {
	rootCmd.AddCommand(regoGeneratorCmd)

	requiredFlags := map[string]bool{
		regogenerator.InputFlagName: true,
	}

	regoGeneratorCmd.PersistentFlags().String(regogenerator.InputFlagName, "", regogenerator.InputFlagDescription)
	regoGeneratorCmd.PersistentFlags().String(regogenerator.OutputFlagName, "", regogenerator.OutputFlagDescription)
	regoGeneratorCmd.PersistentFlags().String(regogenerator.FormatFlagName, regogenerator.FormatBase64, regogenerator.FormatFlagDescription)

	common.SetCustomHelpTemplate(regoGeneratorCmd, requiredFlags)
	common.SetCustomErrorTemplate(regoGeneratorCmd)
}
