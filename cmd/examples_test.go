// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests check that cocli works with the examples under data/.

// useExampleFiles lets commands read the real files, keeping writes in memory.
func useExampleFiles(t *testing.T) {
	t.Helper()

	saved := fs
	t.Cleanup(func() { fs = saved })
	fs = afero.NewCopyOnWriteFs(afero.NewOsFs(), afero.NewMemMapFs())
}

func Test_Examples_create(t *testing.T) {
	useExampleFiles(t)

	cmd := NewComidCreateCmd()
	cmd.SetArgs([]string{"--template-dir=../data/comid/templates"})
	require.NoError(t, cmd.Execute())

	// CoRIM template -> a CoMID that is valid for its profile
	for corim, comid := range map[string]string{
		"corim-cca":          "comid-cca-refval",
		"corim-cca-realm":    "comid-cca-realm-refval",
		"corim-full":         "comid-psa-refval",
		"corim-mini":         "comid-dice-refval",
		"corim-normal-world": "comid-normal-world-refval",
	} {
		cmd := NewCorimCreateCmd()
		cmd.SetArgs([]string{
			"--template=../data/corim/templates/" + corim + ".json",
			"--comid=" + comid + ".cbor",
		})
		assert.NoError(t, cmd.Execute(), corim)
	}
}

func Test_Examples_verify(t *testing.T) {
	useExampleFiles(t)

	key := "--key=../data/keys/ec-p256.jwk"

	cmd := NewCorimVerifyCmd()
	cmd.SetArgs([]string{"--file=../data/corim/signed-corim.cbor", key})
	assert.NoError(t, cmd.Execute())

	cmd = NewCorimVerifyCmd()
	cmd.SetArgs([]string{"--file=../data/corim/signed-corim-bad-signature.cbor", key})
	assert.ErrorContains(t, cmd.Execute(), "verification error")
}
