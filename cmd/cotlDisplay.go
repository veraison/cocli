// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	cotlDisplayFiles []string
	cotlDisplayDirs  []string
)

var cotlDisplayCmd = NewCotlDisplayCmd()

func NewCotlDisplayCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "display",
		Short: "display one or more CBOR-encoded CoTL(s) in human readable (JSON) format",
		Long: `display one or more CBOR-encoded CoTL(s) in human readable (JSON) format.
		You can supply individual CoTL files or directories containing CoTL files

	Display CoTL in cotl.cbor 
	
	  cocli cotl display --file=cotl.cbor

	`,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkCotlDisplayArgs(); err != nil {
				return err
			}

			filesList := filesList(cotlDisplayFiles, cotlDisplayDirs, ".cbor")
			if len(filesList) == 0 {
				return errors.New("no files found")
			}

			errs := 0
			for _, file := range filesList {
				if err := displayCotlFile(file); err != nil {
					fmt.Printf(">> failed displaying %q: %v\n", file, err)
					errs++
					continue
				}
			}

			if errs != 0 {
				return fmt.Errorf("%d/%d display(s) failed", errs, len(filesList))
			}
			return nil
		},
	}

	cmd.Flags().StringArrayVarP(
		&cotlDisplayFiles, "file", "f", []string{}, "a CoTL file (in CBOR format)",
	)

	cmd.Flags().StringArrayVarP(
		&cotlDisplayDirs, "dir", "d", []string{}, "a directory containing CoTL files (in CBOR format)",
	)

	return cmd
}

func displayCotlFile(file string) error {
	var (
		data []byte
		err  error
	)

	if data, err = afero.ReadFile(fs, file); err != nil {
		return fmt.Errorf("error loading CoTL from %s: %w", file, err)
	}

	// use file name as heading
	return printCotl(data, ">> ["+file+"]")
}

func checkCotlDisplayArgs() error {
	if len(cotlDisplayFiles) == 0 && len(cotlDisplayDirs) == 0 {
		return errors.New("no files supplied")
	}

	return nil
}

func init() {
	cotlCmd.AddCommand(cotlDisplayCmd)
}
