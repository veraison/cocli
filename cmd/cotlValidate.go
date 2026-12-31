// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	cotlValidateFiles []string
	cotlValidateDirs  []string
	cotlValidateNow   *string
)

var cotlValidateCmd = NewCotlValidateCmd()

func NewCotlValidateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "validate one or more CBOR-encoded CoTL(s)",
		Long: `validate one or more CBOR-encoded CoTL(s)

	A CoTL is invalid if it is malformed or has expired. A CoTL that is not valid
	yet, or that lists the same tag more than once, only triggers a warning.

	Validate the CoTL in file cotl.cbor.

	  cocli cotl validate --file=cotl.cbor

	Validate CoTLs in files c1.cbor, c2.cbor and any cbor file in the cotls/
	directory, as of the start of 2030.

	  cocli cotl validate --file=c1.cbor --file=c2.cbor --dir=cotls \
	                     --now=2030-01-01T00:00:00Z
	`,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkCotlValidateArgs(); err != nil {
				return err
			}

			now := time.Now()
			if *cotlValidateNow != "" {
				var err error
				if now, err = parseTimestamp(*cotlValidateNow); err != nil {
					return fmt.Errorf("invalid --now: %w", err)
				}
			}

			filesList := filesList(cotlValidateFiles, cotlValidateDirs, ".cbor")
			if len(filesList) == 0 {
				return errors.New("no files found")
			}

			errs := 0
			for _, file := range filesList {
				warnings, err := validateCotl(file, now)
				for _, w := range warnings {
					fmt.Printf("[warning] %q: %s\n", file, w)
				}
				if err != nil {
					fmt.Printf("[invalid] %q: %v\n", file, err)
					errs++
					continue
				}
				fmt.Printf("[valid] %q\n", file)
			}

			if errs != 0 {
				return fmt.Errorf("%d/%d validation(s) failed", errs, len(filesList))
			}
			return nil
		},
	}

	cmd.Flags().StringArrayVarP(
		&cotlValidateFiles, "file", "f", []string{}, "a CoTL file (in CBOR format)",
	)

	cmd.Flags().StringArrayVarP(
		&cotlValidateDirs, "dir", "d", []string{}, "a directory containing CoTL files (in CBOR format)",
	)

	cotlValidateNow = cmd.Flags().String(
		"now", "", "validate as of this time instead of the current one (RFC 3339 or Unix seconds)",
	)

	return cmd
}

// validateCotl returns the warnings raised by the CoTL in file, and an error if
// it is not valid at the supplied time.
func validateCotl(file string, now time.Time) ([]string, error) {
	tl, err := loadCotl(file)
	if err != nil {
		return nil, err
	}

	report := tl.ValidateAt(now)
	if !report.Valid() {
		return report.Warnings, errors.New(strings.Join(report.Errors, "; "))
	}

	return report.Warnings, nil
}

func checkCotlValidateArgs() error {
	if len(cotlValidateFiles) == 0 && len(cotlValidateDirs) == 0 {
		return errors.New("no files supplied")
	}
	return nil
}

func init() {
	cotlCmd.AddCommand(cotlValidateCmd)
}
