#!/bin/bash
# Copyright 2026 Contributors to the Veraison project.
# SPDX-License-Identifier: Apache-2.0
#
# Generates the example CoMIDs, CoTS and CoRIMs used in the README from their JSON
# templates. cocli is built from this source tree rather than taken from the
# PATH, as an installed version may use an incompatible CoRIM format.
set -euo pipefail

THIS_DIR=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "${TEMP_DIR}"' EXIT

COCLI=${TEMP_DIR}/cocli
KEY=${THIS_DIR}/keys/ec-p256.jwk
CORIM_DIR=${THIS_DIR}/corim

echo "building cocli"
go build -C "${THIS_DIR}/.." -o "${COCLI}" .

comids=(
	comid-cca-mult-refval
	comid-cca-realm-refval
	comid-cca-refval
	comid-dice-refval
	comid-psa-iakpub
	comid-psa-integ-iakpub
	comid-psa-refval
)

for case in "${comids[@]}"; do
	echo "generating ${case}.cbor"

	"${COCLI}" comid create --template "${THIS_DIR}/comid/templates/${case}.json" \
		--output-dir "${THIS_DIR}/comid" > /dev/null
done

echo "generating vendor.cbor"
"${COCLI}" cots create --environment "${THIS_DIR}/cots/templates/env/vendor.json" \
	--tafile "${THIS_DIR}/cots/shared_ta.ta" \
	--output "${THIS_DIR}/cots/vendor.cbor" > /dev/null

echo "generating corim-full.cbor"
"${COCLI}" corim create --template "${CORIM_DIR}/templates/corim-full.json" \
	--comid "${THIS_DIR}/comid/comid-psa-refval.cbor" \
	--coswid "${THIS_DIR}/coswid/1.cbor" \
	--cots "${THIS_DIR}/cots/vendor.cbor" \
	--output "${CORIM_DIR}/corim-full.cbor" > /dev/null

echo "generating unsigned-corim.cbor"
cp "${CORIM_DIR}/corim-full.cbor" "${CORIM_DIR}/unsigned-corim.cbor"

# note: ECDSA signatures are randomised, so the signed files change on every run
echo "generating signed-corim.cbor"
"${COCLI}" corim sign --file "${CORIM_DIR}/unsigned-corim.cbor" --key "${KEY}" \
	--meta "${CORIM_DIR}/templates/meta-full.json" \
	--output "${CORIM_DIR}/signed-corim.cbor" > /dev/null

# the signature is the last item in COSE_Sign1, so zero its last 8 bytes
echo "generating signed-corim-bad-signature.cbor"
size=$(wc -c < "${CORIM_DIR}/signed-corim.cbor")
{
	head -c "$((size - 8))" "${CORIM_DIR}/signed-corim.cbor"
	head -c 8 /dev/zero
} > "${CORIM_DIR}/signed-corim-bad-signature.cbor"

echo "done."
