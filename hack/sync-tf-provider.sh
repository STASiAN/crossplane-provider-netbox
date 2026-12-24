#!/usr/bin/env bash
# Copies the Go sources of the e-breuninger/netbox Terraform provider into
# third_party/terraform-provider-netbox so that it can be embedded in the
# controller (upjet no-fork mode). The upstream provider keeps its code under
# internal/, which Go forbids importing from another module, hence the copy.
#
# A tag can be moved upstream, so the version is pinned to a commit: the tag
# must resolve to the SHA recorded for it in
# third_party/terraform-provider-netbox/COMMIT ("<version> <commit SHA>").
#
# To upgrade, find the commit of the new tag:
#   git ls-remote https://github.com/e-breuninger/terraform-provider-netbox \
#       'refs/tags/v<version>*'
# (for an annotated tag take the "^{}" line), review what it brings and
# record it before syncing:
#   echo "<version> <commit SHA>" > third_party/terraform-provider-netbox/COMMIT
#
# Usage: hack/sync-tf-provider.sh <version without the leading v>
set -euo pipefail

VERSION="${1:?usage: $0 <terraform provider version>}"
REPO="${TERRAFORM_PROVIDER_REPO:-https://github.com/e-breuninger/terraform-provider-netbox}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="${ROOT}/third_party/terraform-provider-netbox"
UPSTREAM_MODULE="github.com/e-breuninger/terraform-provider-netbox"
LOCAL_MODULE="$(cd "${ROOT}" && go list -m)/third_party/terraform-provider-netbox"

PIN="${DEST}/COMMIT"

if [[ ! -f "${PIN}" ]]; then
    echo "error: ${PIN} is missing, see the header of $0" >&2
    exit 1
fi
read -r PINNED_VERSION EXPECTED_COMMIT _ < "${PIN}" || true
if [[ "${PINNED_VERSION}" != "${VERSION}" ]]; then
    echo "error: ${PIN} pins version '${PINNED_VERSION}', not ${VERSION}:" \
        "record the commit of v${VERSION} there, see the header of $0" >&2
    exit 1
fi
if [[ ! "${EXPECTED_COMMIT}" =~ ^[0-9a-f]{40}$ ]]; then
    echo "error: ${PIN} does not hold a full commit SHA for ${VERSION}" >&2
    exit 1
fi

TMP="$(mktemp -d)"
trap 'rm -rf "${TMP}"' EXIT

git clone -q -c advice.detachedHead=false --depth 1 --branch "v${VERSION}" "${REPO}" "${TMP}/src"

# Checked before anything is copied.
ACTUAL_COMMIT="$(git -C "${TMP}/src" rev-parse HEAD)"
if [[ "${ACTUAL_COMMIT}" != "${EXPECTED_COMMIT}" ]]; then
    echo "error: v${VERSION} of ${REPO} is at ${ACTUAL_COMMIT}," \
        "expected ${EXPECTED_COMMIT} (${PIN}): the tag has moved or the pin is wrong" >&2
    exit 1
fi

rm -rf "${DEST}/internal"
mkdir -p "${DEST}"
cp "${TMP}/src/LICENSE" "${DEST}/LICENSE"
(cd "${TMP}/src" && find internal -name '*.go' ! -name '*_test.go') |
	while read -r f; do
		mkdir -p "${DEST}/$(dirname "${f}")"
		sed "s|\"${UPSTREAM_MODULE}/internal/|\"${LOCAL_MODULE}/internal/|g" "${TMP}/src/${f}" > "${DEST}/${f}"
	done
echo "${VERSION}" > "${DEST}/VERSION"
echo "synced ${UPSTREAM_MODULE} v${VERSION} (${ACTUAL_COMMIT}) into ${DEST}"
