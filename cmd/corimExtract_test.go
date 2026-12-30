// Copyright 2021-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/veraison/corim/comid"
	"github.com/veraison/corim/corim"
)

func Test_CorimExtractCmd_unknown_argument(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{"--unknown-argument=val"}
	cmd.SetArgs(args)

	err := cmd.Execute()
	assert.EqualError(t, err, "unknown flag: --unknown-argument")
}

func Test_CorimExtractCmd_mandatory_args_missing_corim_file(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--output-dir=ignore.d/",
	}
	cmd.SetArgs(args)

	err := cmd.Execute()
	assert.EqualError(t, err, "no CoRIM supplied")
}

func Test_CorimExtractCmd_non_existent_corim_file(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--file=nonexistent.cbor",
	}
	cmd.SetArgs(args)

	fs = afero.NewMemMapFs()

	err := cmd.Execute()
	assert.EqualError(t, err, "error loading CoRIM from nonexistent.cbor: open nonexistent.cbor: file does not exist")
}

func Test_CorimExtractCmd_bad_signed_corim(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--file=bad.txt",
	}
	cmd.SetArgs(args)

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "bad.txt", []byte("hello!"), 0644)
	require.NoError(t, err)

	err = cmd.Execute()
	assert.EqualError(t, err, "error decoding CoRIM from bad.txt: failed CBOR decoding for COSE-Sign1 signed CoRIM: cbor: invalid COSE_Sign1_Tagged object")
}

func Test_CorimExtractCmd_invalid_signed_corim(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--file=invalid.cbor",
	}
	cmd.SetArgs(args)

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "invalid.cbor", testSignedCorimInvalid, 0644)
	require.NoError(t, err)

	err = cmd.Execute()
	assert.EqualError(t, err, `error decoding CoRIM from invalid.cbor: failed CBOR decoding of unsigned CoRIM: input too short`)
}

func Test_CorimExtractCmd_ok_save_to_default_dir(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--file=ok.cbor",
	}
	cmd.SetArgs(args)

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "ok.cbor", testSignedCorimValid, 0644)
	require.NoError(t, err)

	err = cmd.Execute()
	assert.NoError(t, err)

	_, err = fs.Stat("000000-comid.cbor")
	assert.NoError(t, err)

}

func Test_CorimExtractCmd_ok_save_to_non_default_dir(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--file=ok.cbor",
		"--output-dir=my-dir/",
	}
	cmd.SetArgs(args)

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "ok.cbor", testSignedCorimValid, 0644)
	require.NoError(t, err)

	err = cmd.Execute()
	assert.NoError(t, err)

	_, err = fs.Stat("my-dir/000000-comid.cbor")
	assert.NoError(t, err)
}

func Test_CorimExtractCmd_with_cots_ok_save_to_default_dir(t *testing.T) {
	cmd := NewCorimExtractCmd()

	args := []string{
		"--file=ok.cbor",
	}
	cmd.SetArgs(args)

	fs = afero.NewMemMapFs()
	err := afero.WriteFile(fs, "ok.cbor", testSignedCorimValidWithCots, 0644)
	require.NoError(t, err)

	err = cmd.Execute()
	assert.NoError(t, err)

	_, err = fs.Stat("000000-cots.cbor")
	assert.NoError(t, err)

}

func Test_CorimExtractCmd_unsigned_corim_ok(t *testing.T) {
	var s corim.SignedCorim
	require.NoError(t, s.FromCOSE(testSignedCorimValidWithCots))
	require.Len(t, s.UnsignedCorim.Tags, 1)

	unsigned, err := s.UnsignedCorim.ToCBOR()
	require.NoError(t, err)

	fs = afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fs, "ok.cbor", unsigned, 0644))

	cmd := NewCorimExtractCmd()
	cmd.SetArgs([]string{"--file=ok.cbor"})
	require.NoError(t, cmd.Execute())

	actual, err := afero.ReadFile(fs, "000000-cots.cbor")
	require.NoError(t, err)
	assert.Equal(t, s.UnsignedCorim.Tags[0].Content, actual)
}

func Test_CorimExtractCmd_bad_unsigned_corim(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected string
	}{
		{
			name:     "missing tags",
			data:     testCorimInvalid,
			expected: `error decoding CoRIM from bad.cbor: missing mandatory field "Tags" (1)`,
		},
		{
			name: "empty tags",
			// {0: h'5C57E8F446CD421B91C908CF93E13CFC', 1: []}
			data: comid.MustHexDecode(nil,
				"d901f5a200505c57e8f446cd421b91c908cf93e13cfc0180",
			),
			expected: "error validating CoRIM from bad.cbor: tags validation failed: no tags",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewCorimExtractCmd()
			cmd.SetArgs([]string{"--file=bad.cbor"})

			fs = afero.NewMemMapFs()
			require.NoError(t, afero.WriteFile(fs, "bad.cbor", tt.data, 0644))

			assert.EqualError(t, cmd.Execute(), tt.expected)
		})
	}
}
