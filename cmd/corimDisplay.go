// Copyright 2021-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/veraison/corim/corim"
	"github.com/veraison/corim/cotl"
	"github.com/veraison/corim/cots"
)

var (
	corimDisplayCorimFile *string
	corimDisplayShowTags  *bool
)

var corimDisplayCmd = NewCorimDisplayCmd()

func NewCorimDisplayCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "display",
		Short: "display the content of a CoRIM as JSON",
		Long: `display the content of a CoRIM as JSON

	Display the contents of the CoRIM corim.cbor 
	
	  cocli corim display --file corim.cbor

	Display the contents of the CoRIM yet-another-corim.cbor and
	also unpack any embedded CoMID, CoSWID, CoTS and CoTL
	
	  cocli corim display --file yet-another-corim.cbor --show-tags
	`,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkCorimDisplayArgs(); err != nil {
				return err
			}

			return display(*corimDisplayCorimFile, *corimDisplayShowTags)
		},
	}

	corimDisplayCorimFile = cmd.Flags().StringP("file", "f", "", "a CoRIM file (in CBOR format)")
	corimDisplayShowTags = cmd.Flags().BoolP("show-tags", "v", false, "display embedded tags")

	return cmd
}

func checkCorimDisplayArgs() error {
	if corimDisplayCorimFile == nil || *corimDisplayCorimFile == "" {
		return errors.New("no CoRIM supplied")
	}

	return nil
}

func display(corimFile string, showTags bool) error {
	u, meta, err := loadCorim(corimFile)
	if err != nil {
		return err
	}

	if meta != nil {
		metaJSON, err := json.MarshalIndent(meta, "", "  ")
		if err != nil {
			return fmt.Errorf("error encoding CoRIM Meta from %s: %w", corimFile, err)
		}

		fmt.Println("Meta:")
		fmt.Println(string(metaJSON))
	}

	corimJSON, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return fmt.Errorf("error encoding CoRIM from %s: %w", corimFile, err)
	}

	fmt.Println("CoRIM:")
	fmt.Println(string(corimJSON))

	if showTags {
		fmt.Println("Tags:")
		displayTags(u.Tags, u.Profile)
	}

	return nil
}

// displayTags processes and displays embedded tags within a CoRIM.
func displayTags(tags []corim.Tag, p *corim.Profile) {
	for i, t := range tags {
		hdr := fmt.Sprintf(">> [ %d ]", i)

		switch t.Number {
		case corim.ComidTag:
			if err := printComid(t.Content, p, hdr); err != nil {
				fmt.Printf(">> skipping malformed CoMID tag at index %d: %v\n", i, err)
			}
		case corim.CoswidTag:
			if err := printCoswid(t.Content, hdr); err != nil {
				fmt.Printf(">> skipping malformed CoSWID tag at index %d: %v\n", i, err)
			}
		case cots.CotsTag:
			if err := printCots(t.Content, hdr); err != nil {
				fmt.Printf(">> skipping malformed CoTS tag at index %d: %v\n", i, err)
			}
		case cotl.CotlTag:
			if err := printCotl(t.Content, hdr); err != nil {
				fmt.Printf(">> skipping malformed CoTL tag at index %d: %v\n", i, err)
			}
		default:
			fmt.Printf(">> unmatched CBOR tag: %d\n", t.Number)
		}
	}
}

func init() {
	corimCmd.AddCommand(corimDisplayCmd)
}
