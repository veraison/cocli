// Copyright 2021-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/veraison/corim/corim"
	"github.com/veraison/corim/cotl"
	"github.com/veraison/corim/cots"
)

var (
	corimExtractCorimFile *string
	corimExtractOutputDir *string
)

var corimExtractCmd = NewCorimExtractCmd()

func NewCorimExtractCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "extract",
		Short: "extract, as-is, CoSWIDs, CoMIDs, CoTSs and CoTLs found in a CoRIM and save them to disk",
		Long: `extract, as-is, CoSWIDs, CoMIDs, CoTSs and CoTLs found in a CoRIM and save them to disk

	Extract the contents of the CoRIM corim.cbor to the current directory
	
	  cocli corim extract --file=corim.cbor

	Extract the contents of the CoRIM yet-another-corim.cbor and store them to
	directory my-dir.  Note that my-dir must exist.
	
	  cocli corim extract --file=yet-another-corim.cbor \
	    				--output-dir=my-dir
	`,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkCorimExtractArgs(); err != nil {
				return err
			}

			return extract(*corimExtractCorimFile, corimExtractOutputDir)
		},
	}

	corimExtractCorimFile = cmd.Flags().StringP("file", "f", "", "a CoRIM file (in CBOR format)")
	corimExtractOutputDir = cmd.Flags().StringP("output-dir", "o", ".", "folder to which CoSWIDs, CoMIDs, CoTSs and CoTLs are saved")

	return cmd
}

func checkCorimExtractArgs() error {
	if corimExtractCorimFile == nil || *corimExtractCorimFile == "" {
		return errors.New("no CoRIM supplied")
	}

	return nil
}

func extract(corimFile string, outputDir *string) error {
	u, _, err := loadCorim(corimFile)
	if err != nil {
		return err
	}

	baseDir := "."
	if outputDir != nil {
		baseDir = *outputDir
	}

	for i, e := range u.Tags {
		var (
			outputFile string
		)

		// split tag from data
		switch e.Number {
		case corim.ComidTag:
			outputFile = filepath.Join(baseDir, fmt.Sprintf("%06d-comid.cbor", i))

			if err = afero.WriteFile(fs, outputFile, e.Content, 0644); err != nil {
				fmt.Printf(">> error saving CoMID tag at index %d: %v\n", i, err)
			}
		case corim.CoswidTag:
			outputFile = filepath.Join(baseDir, fmt.Sprintf("%06d-coswid.cbor", i))

			if err = afero.WriteFile(fs, outputFile, e.Content, 0644); err != nil {
				fmt.Printf(">> error saving CoSWID tag at index %d: %v\n", i, err)
			}
		case cots.CotsTag:
			outputFile = filepath.Join(baseDir, fmt.Sprintf("%06d-cots.cbor", i))

			if err = afero.WriteFile(fs, outputFile, e.Content, 0644); err != nil {
				fmt.Printf(">> error saving CoTS tag at index %d: %v\n", i, err)
			}
		case cotl.CotlTag:
			outputFile = filepath.Join(baseDir, fmt.Sprintf("%06d-cotl.cbor", i))

			if err = afero.WriteFile(fs, outputFile, e.Content, 0644); err != nil {
				fmt.Printf(">> error saving CoTL tag at index %d: %v\n", i, err)
			}
		default:
			fmt.Printf(">> unmatched CBOR tag: %x\n", e.Content)
		}
	}

	return nil
}

func init() {
	corimCmd.AddCommand(corimExtractCmd)
}
