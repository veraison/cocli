// Copyright 2021-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/afero"
	"github.com/veraison/corim/corim"
	"github.com/veraison/corim/cotl"
	"github.com/veraison/corim/cots"
	"github.com/veraison/swid"
)

// loadCorim returns the CoRIM in file. Meta is nil if the CoRIM is unsigned.
func loadCorim(file string) (*corim.UnsignedCorim, *corim.Meta, error) {
	data, err := afero.ReadFile(fs, file)
	if err != nil {
		return nil, nil, fmt.Errorf("error loading CoRIM from %s: %w", file, err)
	}

	if bytes.HasPrefix(data, corim.UnsignedCorimTag) {
		var u corim.UnsignedCorim

		if err = u.FromCBOR(data); err != nil {
			return nil, nil, fmt.Errorf("error decoding CoRIM from %s: %w", file, err)
		}

		// unlike FromCOSE, FromCBOR does not validate
		if err = u.Valid(); err != nil {
			return nil, nil, fmt.Errorf("error validating CoRIM from %s: %w", file, err)
		}

		return &u, nil, nil
	}

	var s corim.SignedCorim

	if err = s.FromCOSE(data); err != nil {
		return nil, nil, fmt.Errorf("error decoding CoRIM from %s: %w", file, err)
	}

	return &s.UnsignedCorim, &s.Meta, nil
}

// loadCotl returns the CoTL in file. Decoding includes structural validation.
func loadCotl(file string) (*cotl.ConciseTlTag, error) {
	data, err := afero.ReadFile(fs, file)
	if err != nil {
		return nil, fmt.Errorf("error loading CoTL from %s: %w", file, err)
	}

	tl, err := cotl.NewConciseTlTagFromCBOR(data)
	if err != nil {
		return nil, fmt.Errorf("error decoding CoTL from %s: %w", file, err)
	}

	return tl, nil
}

func filesList(files, dirs []string, ext string) []string {
	var l []string

	for _, file := range files {
		if _, err := fs.Stat(file); err == nil {
			if filepath.Ext(file) == ext {
				l = append(l, file)
			}
		}
	}

	for _, dir := range dirs {
		filesInfo, err := afero.ReadDir(fs, dir)
		if err != nil {
			continue
		}

		for _, fileInfo := range filesInfo {
			if !fileInfo.IsDir() && filepath.Ext(fileInfo.Name()) == ext {
				l = append(l, filepath.Join(dir, fileInfo.Name()))
			}
		}
	}

	return l
}

type FromCBORLoader interface {
	FromCBOR([]byte) error
}

func printJSONFromCBOR(fcl FromCBORLoader, cbor []byte, heading string) error {
	if err := fcl.FromCBOR(cbor); err != nil {
		return fmt.Errorf("CBOR decoding failed: %w", err)
	}

	return printJSON(fcl, heading)
}

func printJSON(v interface{}, heading string) error {
	indent := "  "
	j, err := json.MarshalIndent(v, "", indent)
	if err != nil {
		return fmt.Errorf("JSON encoding failed: %w", err)
	}

	fmt.Println(heading)
	fmt.Println(string(j))

	return nil
}

func printComidWithExtensions(cbor []byte, profile *corim.Profile, heading string) error {
	var (
		err error
		j   []byte
	)
	c, err := corim.UnmarshalComidFromCBOR(cbor, profile)
	if err != nil {
		return fmt.Errorf("error decoding CoMID from CBOR: %w", err)
	}

	indent := "  "
	if j, err = json.MarshalIndent(c, "", indent); err != nil {
		return fmt.Errorf("JSON encoding failed: %w", err)
	}

	fmt.Println(heading)
	fmt.Println(string(j))
	return nil
}

func printComid(cbor []byte, profile *corim.Profile, heading string) error {
	return printComidWithExtensions(cbor, profile, heading)
}

func printCoswid(cbor []byte, heading string) error {
	return printJSONFromCBOR(&swid.SoftwareIdentity{}, cbor, heading)
}

func printCots(cbor []byte, heading string) error {
	return printJSONFromCBOR(&cots.ConciseTaStore{}, cbor, heading)
}

func printCotl(cbor []byte, heading string) error {
	tl, err := cotl.NewConciseTlTagFromCBOR(cbor)
	if err != nil {
		return err
	}

	// the decoded timestamps are in local time
	v := &tl.TlValidity
	v.NotAfter = v.NotAfter.UTC()
	if v.NotBefore != nil {
		nb := v.NotBefore.UTC()
		v.NotBefore = &nb
	}

	return printJSON(tl, heading)
}

// parseTimestamp accepts RFC 3339 timestamps and Unix seconds. Fractions of a
// second are rejected because they are lost when encoding to CBOR, and years
// after 9999 because they cannot be displayed as RFC 3339.
func parseTimestamp(s string) (time.Time, error) {
	s = strings.TrimSpace(s)

	var ts time.Time

	if secs, err := strconv.ParseInt(s, 10, 64); err == nil {
		ts = time.Unix(secs, 0)
	} else if ts, err = time.Parse(time.RFC3339, s); err != nil {
		return time.Time{}, fmt.Errorf("%q is neither an RFC 3339 timestamp nor Unix seconds", s)
	}

	ts = ts.UTC()

	if ts.Nanosecond() != 0 {
		return time.Time{}, fmt.Errorf("%q has a fraction of a second", s)
	}

	if ts.Year() < 0 || ts.Year() > 9999 {
		return time.Time{}, fmt.Errorf("the year of %q is not between 0 and 9999", s)
	}

	return ts, nil
}

func makeFileName(dirName, baseName, ext string) string {
	return filepath.Join(
		dirName,
		filepath.Base(
			strings.TrimSuffix(
				baseName,
				filepath.Ext(baseName),
			),
		)+ext,
	)
}
