// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"io"
	"os"
	"testing"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/veraison/corim/comid"
	"github.com/veraison/corim/corim"
	"github.com/veraison/corim/cotl"
)

const testCotlJSON = `{
  "tag-identity": {
    "tag-id": "my-cotl"
  },
  "tags-list": [
    {
      "tag-id": "123e4567-e89b-12d3-a456-426614174000"
    }
  ],
  "tl-validity": {
    "not-after": "2100-01-01T00:00:00Z"
  }
}
`

// captureStdout returns what f prints. The output must fit in the pipe buffer.
func captureStdout(t *testing.T, f func()) string {
	r, w, err := os.Pipe()
	require.NoError(t, err)

	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()

	f()

	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)

	return string(out)
}

// setupCotlFs replaces the file system with an in-memory one holding testCotl
// in cotl/ok.cbor and an unparsable file in bad.cbor.
func setupCotlFs(t *testing.T) {
	fs = afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fs, "cotl/ok.cbor", testCotl, 0644))
	require.NoError(t, afero.WriteFile(fs, "bad.cbor", badCBOR, 0644))
	require.NoError(t, afero.WriteFile(fs, "min-tmpl.json", minimalCorimTemplate, 0644))
}

func runCmd(cmd *cobra.Command, args ...string) error {
	// a nil slice would make cobra fall back to os.Args
	cmd.SetArgs(append([]string{}, args...))
	return cmd.Execute()
}

func Test_CotlCreateCmd_bad_args(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{"unknown argument", []string{"--unknown-argument=val"}, "unknown flag: --unknown-argument"},
		{"no id", nil, "no CoTL ID supplied"},
		{"no tags", []string{"--id=a"}, "no tags supplied"},
		{"no not-after", []string{"--id=a", "--tag=b"}, "no end of validity (--not-after) supplied"},
		{
			"bad not-after", []string{"--id=a", "--tag=b", "--not-after=soon"},
			`invalid --not-after: "soon" is neither an RFC 3339 timestamp nor Unix seconds`,
		},
		{
			"bad not-before", []string{"--id=a", "--tag=b", "--not-after=2", "--not-before=soon"},
			`invalid --not-before: "soon" is neither an RFC 3339 timestamp nor Unix seconds`,
		},
		{
			"fraction of a second", []string{"--id=a", "--tag=b", "--not-after=2100-01-01T00:00:00.5Z"},
			`invalid --not-after: "2100-01-01T00:00:00.5Z" has a fraction of a second`,
		},
		{
			"milliseconds", []string{"--id=a", "--tag=b", "--not-after=4102444800000"},
			`invalid --not-after: the year of "4102444800000" is not between 0 and 9999`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupCotlFs(t)
			assert.EqualError(t, runCmd(NewCotlCreateCmd(), tt.args...), tt.expected)
		})
	}
}

func Test_CotlCreateCmd_inverted_validity(t *testing.T) {
	setupCotlFs(t)

	err := runCmd(NewCotlCreateCmd(), "--id=a", "--tag=b", "--not-before=2", "--not-after=1")
	assert.ErrorContains(t, err, "invalid tl-validity")

	exists, err := afero.Exists(fs, "cotl.cbor")
	require.NoError(t, err)
	assert.False(t, exists)
}

// Test_CotlCreateCmd_matches_cotl_cli does not use testCotl, because the key
// order of the generated test vectors is random.
func Test_CotlCreateCmd_matches_cotl_cli(t *testing.T) {
	for _, notAfter := range []string{"2100-01-01T00:00:00Z", "4102444800"} {
		setupCotlFs(t)

		require.NoError(t, runCmd(NewCotlCreateCmd(),
			"--id=my-cotl",
			"--tag=123e4567-e89b-12d3-a456-426614174000",
			"--not-after="+notAfter,
		))

		actual, err := afero.ReadFile(fs, "cotl.cbor")
		require.NoError(t, err)
		assert.Equal(t, comid.MustHexDecode(t,
			"d901fc582aa300a100676d792d636f746c0181a10050123e4567e89b12d3a4"+
				"5642661417400002a101c11af4865700",
		), actual)
	}
}

func Test_CotlCreateCmd_all_options(t *testing.T) {
	setupCotlFs(t)

	require.NoError(t, runCmd(NewCotlCreateCmd(),
		"--id=my-cotl", "--tag-version=2", "--tag=a", "--tag=b",
		"--not-before=1000", "--not-after=2000", "--output=out.cbor",
	))

	data, err := afero.ReadFile(fs, "out.cbor")
	require.NoError(t, err)

	tl, err := cotl.NewConciseTlTagFromCBOR(data)
	require.NoError(t, err)

	assert.Equal(t, "my-cotl (version 2)", tl.TagIdentity.String())
	require.Len(t, tl.TagsList, 2)
	assert.Equal(t, "a", tl.TagsList[0].String())
	assert.Equal(t, "b", tl.TagsList[1].String())
	require.NotNil(t, tl.TlValidity.NotBefore)
	assert.Equal(t, int64(1000), tl.TlValidity.NotBefore.Unix())
	assert.Equal(t, int64(2000), tl.TlValidity.NotAfter.Unix())
}

func Test_CotlDisplayCmd(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{"unknown argument", []string{"--unknown-argument=val"}, "unknown flag: --unknown-argument"},
		{"no files", nil, "no files supplied"},
		{"no files found", []string{"--file=unknown", "--dir=unsure"}, "no files found"},
		{"invalid CBOR", []string{"--file=bad.cbor"}, "1/1 display(s) failed"},
		{"valid file", []string{"--file=cotl/ok.cbor"}, ""},
		{"valid dir", []string{"--dir=cotl"}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupCotlFs(t)

			err := runCmd(NewCotlDisplayCmd(), tt.args...)
			if tt.expected == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.expected)
			}
		})
	}
}

func Test_CotlValidateCmd(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{"unknown argument", []string{"--unknown-argument=val"}, "unknown flag: --unknown-argument"},
		{"no files", nil, "no files supplied"},
		{"no files found", []string{"--file=unknown", "--dir=unsure"}, "no files found"},
		{
			"bad now", []string{"--dir=cotl", "--now=soon"},
			`invalid --now: "soon" is neither an RFC 3339 timestamp nor Unix seconds`,
		},
		{"invalid CBOR", []string{"--dir=cotl", "--file=bad.cbor"}, "1/2 validation(s) failed"},
		{"valid now", []string{"--dir=cotl"}, ""},
		{"last valid second", []string{"--dir=cotl", "--now=4102444800"}, ""},
		{"expired", []string{"--dir=cotl", "--now=4102444801"}, "1/1 validation(s) failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupCotlFs(t)

			err := runCmd(NewCotlValidateCmd(), tt.args...)
			if tt.expected == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.expected)
			}
		})
	}
}

func Test_CotlDisplayCmd_output(t *testing.T) {
	setupCotlFs(t)

	out := captureStdout(t, func() {
		require.NoError(t, runCmd(NewCotlDisplayCmd(), "--file=cotl/ok.cbor"))
	})
	assert.Equal(t, ">> [cotl/ok.cbor]\n"+testCotlJSON, out)
}

func Test_CotlDisplayCmd_not_before_in_utc(t *testing.T) {
	setupCotlFs(t)

	require.NoError(t, runCmd(NewCotlCreateCmd(),
		"--id=a", "--tag=b", "--not-before=2030-01-01T01:00:00+01:00", "--not-after=2100-01-01T00:00:00Z"))

	out := captureStdout(t, func() {
		require.NoError(t, runCmd(NewCotlDisplayCmd(), "--file=cotl.cbor"))
	})
	assert.Contains(t, out, `"not-before": "2030-01-01T00:00:00Z"`)
}

func Test_CotlValidateCmd_warnings(t *testing.T) {
	setupCotlFs(t)

	require.NoError(t, runCmd(NewCotlCreateCmd(),
		"--id=my-cotl", "--tag=a", "--tag=a", "--not-before=1000", "--not-after=2000",
	))

	out := captureStdout(t, func() {
		require.NoError(t, runCmd(NewCotlValidateCmd(), "--file=cotl.cbor", "--now=0"))
	})
	assert.Equal(t, `[warning] "cotl.cbor": CoTL is not yet valid (not-before is in the future)
[warning] "cotl.cbor": duplicate tag-id in tags-list: a
[valid] "cotl.cbor"
`, out)
}

func Test_CorimCreateCmd_with_a_bad_cotl(t *testing.T) {
	setupCotlFs(t)

	err := runCmd(NewCorimCreateCmd(), "--template=min-tmpl.json", "--cotl=bad.cbor")
	assert.ErrorContains(t, err, "error decoding CoTL from bad.cbor: ")
}

func Test_Corim_cotl_round_trip(t *testing.T) {
	for _, arg := range []string{"--cotl=cotl/ok.cbor", "--cotl-dir=cotl"} {
		t.Run(arg, func(t *testing.T) {
			setupCotlFs(t)

			require.NoError(t, runCmd(NewCorimCreateCmd(),
				"--template=min-tmpl.json", arg, "--output=corim.cbor"))

			u, _, err := loadCorim("corim.cbor")
			require.NoError(t, err)
			require.Len(t, u.Tags, 1)
			assert.Equal(t, cotl.CotlTag, u.Tags[0].Number)

			expected, err := cotl.NewConciseTlTagFromCBOR(testCotl)
			require.NoError(t, err)
			actual, err := cotl.NewConciseTlTagFromCBOR(u.Tags[0].Content)
			require.NoError(t, err)
			assert.Equal(t, expected, actual)

			out := captureStdout(t, func() {
				require.NoError(t, runCmd(NewCorimDisplayCmd(), "--file=corim.cbor", "--show-tags"))
			})
			assert.Contains(t, out, ">> [ 0 ]\n"+testCotlJSON)
			require.NoError(t, runCmd(NewCorimExtractCmd(), "--file=corim.cbor"))

			// extracted CoTLs can be fed back to the cotl and corim commands
			require.NoError(t, runCmd(NewCotlValidateCmd(), "--file=000000-cotl.cbor", "--now=0"))
			require.NoError(t, runCmd(NewCorimCreateCmd(),
				"--template=min-tmpl.json", "--cotl=000000-cotl.cbor", "--output=again.cbor"))

			first, err := afero.ReadFile(fs, "corim.cbor")
			require.NoError(t, err)
			again, err := afero.ReadFile(fs, "again.cbor")
			require.NoError(t, err)
			assert.Equal(t, first, again)
		})
	}
}

func Test_displayTags_malformed_cotl(t *testing.T) {
	out := captureStdout(t, func() {
		displayTags([]corim.Tag{{Number: cotl.CotlTag, Content: badCBOR}}, nil)
	})
	assert.Contains(t, out, "skipping malformed CoTL tag at index 0")
}

func Test_Corim_signed_with_cotl(t *testing.T) {
	setupCotlFs(t)
	require.NoError(t, afero.WriteFile(fs, "signed.cbor", testSignedCorimValidWithCotl, 0644))
	require.NoError(t, afero.WriteFile(fs, "key.jwk", testECKey, 0644))

	require.NoError(t, runCmd(NewCorimVerifyCmd(), "--file=signed.cbor", "--key=key.jwk"))
	require.NoError(t, runCmd(NewCorimDisplayCmd(), "--file=signed.cbor", "--show-tags"))
	require.NoError(t, runCmd(NewCorimExtractCmd(), "--file=signed.cbor"))
	require.NoError(t, runCmd(NewCotlValidateCmd(), "--file=000000-cotl.cbor", "--now=0"))
}

func Test_Cotlme_cotl(t *testing.T) {
	expected, err := testCotlme.ReadFile("testcases/cotlme/cotl.cbor")
	require.NoError(t, err)

	setupCotlFs(t)
	require.NoError(t, runCmd(NewCotlCreateCmd(),
		"--id=r-list", "--tag=tag-r1", "--not-after=2100-01-01T00:00:00Z"))

	actual, err := afero.ReadFile(fs, "cotl.cbor")
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func Test_Cotlme_signed_corim(t *testing.T) {
	for _, curve := range []string{"p256", "p384", "p521"} {
		t.Run(curve, func(t *testing.T) {
			signed, err := testCotlme.ReadFile("testcases/cotlme/signed-corim-" + curve + ".cbor")
			require.NoError(t, err)
			key, err := testCotlme.ReadFile("testcases/cotlme/" + curve + ".jwk")
			require.NoError(t, err)

			tampered := append([]byte{}, signed...)
			tampered[len(tampered)-3] ^= 0xaa

			setupCotlFs(t)
			require.NoError(t, afero.WriteFile(fs, "signed.cbor", signed, 0644))
			require.NoError(t, afero.WriteFile(fs, "tampered.cbor", tampered, 0644))
			require.NoError(t, afero.WriteFile(fs, "key.jwk", key, 0644))
			require.NoError(t, afero.WriteFile(fs, "wrong.jwk", testECKey, 0644))

			assert.NoError(t, runCmd(NewCorimVerifyCmd(), "--file=signed.cbor", "--key=key.jwk"))
			assert.ErrorContains(t,
				runCmd(NewCorimVerifyCmd(), "--file=tampered.cbor", "--key=key.jwk"),
				"verification error")
			assert.Error(t, runCmd(NewCorimVerifyCmd(), "--file=signed.cbor", "--key=wrong.jwk"))

			require.NoError(t, runCmd(NewCorimExtractCmd(), "--file=signed.cbor"))
			require.NoError(t, runCmd(NewCotlValidateCmd(), "--file=000000-cotl.cbor", "--now=0"))
		})
	}
}
