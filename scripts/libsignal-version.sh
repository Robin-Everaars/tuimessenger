#!/bin/sh
# Prints the libsignal version (e.g. v0.106.1) that the mautrix-signal in go.mod is built against: libsignalgo
# calls signal_ffi_version_0_106_1() so linking any other version fails. The libsignal workflow builds that one.
set -eu
cd "$(dirname "$0")/.."
go mod download go.mau.fi/mautrix-signal
dir=$(go list -m -f '{{.Dir}}' go.mau.fi/mautrix-signal)
v=$(sed -n 's/.*signal_ffi_version_\([0-9]*\)_\([0-9]*\)_\([0-9]*\)().*/v\1.\2.\3/p' "$dir/pkg/libsignalgo/version.go")
if [ -z "$v" ]; then
	echo "no signal_ffi_version_X_Y_Z() call in $dir/pkg/libsignalgo/version.go" >&2
	exit 1
fi
echo "$v"
