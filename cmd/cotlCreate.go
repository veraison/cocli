// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/veraison/corim/corim"
	"github.com/veraison/corim/cotl"
)

var (
	cotlCreateID         *string
	cotlCreateTagVersion *uint
	cotlCreateTags       []string
	cotlCreateNotBefore  *string
	cotlCreateNotAfter   *string
	cotlCreateOutputFile *string
)

var cotlCreateCmd = NewCotlCreateCmd()

func NewCotlCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "create a CBOR-encoded CoTL activating the supplied tags",
		Long: `create a CBOR-encoded CoTL activating the supplied tags

	Create a CoTL with tag ID my-cotl, activating two tags until the start of 2100.
	Since no explicit output file is set, the CoTL is saved to cotl.cbor in the
	current directory.

	  cocli cotl create --id=my-cotl \
	                   --tag=123e4567-e89b-12d3-a456-426614174000 \
	                   --tag=component-fw \
	                   --not-after=2100-01-01T00:00:00Z

	Create version 2 of the same CoTL with an explicit start of validity, and save
	it to my-cotl.cbor. Timestamps are either RFC 3339 or Unix seconds.

	  cocli cotl create --id=my-cotl \
	                   --tag-version=2 \
	                   --tag=component-fw \
	                   --not-before=1767225600 \
	                   --not-after=2100-01-01T00:00:00Z \
	                   --output=my-cotl.cbor
	`,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkCotlCreateArgs(); err != nil {
				return err
			}

			err := createCotl(*cotlCreateID, *cotlCreateTagVersion, cotlCreateTags,
				*cotlCreateNotBefore, *cotlCreateNotAfter, *cotlCreateOutputFile)
			if err != nil {
				return err
			}
			fmt.Printf(">> created %q\n", *cotlCreateOutputFile)

			return nil
		},
	}

	cotlCreateID = cmd.Flags().StringP("id", "i", "", "tag ID of the CoTL (UUID or text)")
	cotlCreateTagVersion = cmd.Flags().Uint("tag-version", 0, "tag version of the CoTL (omitted if 0)")

	cmd.Flags().StringArrayVarP(
		&cotlCreateTags, "tag", "t", []string{}, "ID of a tag activated by the CoTL (UUID or text)",
	)

	cotlCreateNotBefore = cmd.Flags().String("not-before", "", "start of the validity period (RFC 3339 or Unix seconds)")
	cotlCreateNotAfter = cmd.Flags().String("not-after", "", "end of the validity period (RFC 3339 or Unix seconds)")
	cotlCreateOutputFile = cmd.Flags().StringP("output", "o", "cotl.cbor", "name of the generated CoTL file")

	return cmd
}

func checkCotlCreateArgs() error {
	if cotlCreateID == nil || *cotlCreateID == "" {
		return errors.New("no CoTL ID supplied")
	}

	if len(cotlCreateTags) == 0 {
		return errors.New("no tags supplied")
	}

	if cotlCreateNotAfter == nil || *cotlCreateNotAfter == "" {
		return errors.New("no end of validity (--not-after) supplied")
	}

	return nil
}

func createCotl(id string, version uint, tags []string, notBefore, notAfter, outputFile string) error {
	identity, err := cotl.NewTagIdentityMap(id)
	if err != nil {
		return fmt.Errorf("invalid CoTL ID %q: %w", id, err)
	}

	if version > 0 {
		identity.TagVersion = &version
	}

	list := make([]cotl.TagIdentityMap, 0, len(tags))
	for _, tag := range tags {
		t, err := cotl.NewTagIdentityMap(tag)
		if err != nil {
			return fmt.Errorf("invalid tag %q: %w", tag, err)
		}
		list = append(list, *t)
	}

	var validity corim.Validity

	if validity.NotAfter, err = parseTimestamp(notAfter); err != nil {
		return fmt.Errorf("invalid --not-after: %w", err)
	}

	if notBefore != "" {
		nb, err := parseTimestamp(notBefore)
		if err != nil {
			return fmt.Errorf("invalid --not-before: %w", err)
		}
		validity.NotBefore = &nb
	}

	tl := cotl.ConciseTlTag{
		TagIdentity: *identity,
		TagsList:    list,
		TlValidity:  validity,
	}

	// ToCBOR also validates
	data, err := tl.ToCBOR()
	if err != nil {
		return fmt.Errorf("error encoding CoTL to CBOR: %w", err)
	}

	if err = afero.WriteFile(fs, outputFile, data, 0644); err != nil {
		return fmt.Errorf("error saving CoTL to file %s: %w", outputFile, err)
	}

	return nil
}

func init() {
	cotlCmd.AddCommand(cotlCreateCmd)
}
