#!/bin/sh
# Builds the offline desktop packages of OpenCert Academy: one archive per
# operating system and CPU, each holding the oca binary, the course content,
# the exam data, the licenses and a start script. Pure Go (no cgo), so every
# target builds from one Linux or macOS machine.
#
#   sh app/deploy/desktop.sh            all targets
#   VERSION=1.0.0 sh app/deploy/desktop.sh
#   KEEP_STAGE=1 sh app/deploy/desktop.sh   keep the unpacked trees for installers.sh
#
# Output: app/dist/desktop/OpenCertAcademy-<version>-<os>-<cpu>.zip|.tar.gz,
# SHA256SUMS and VERSION. Windows gets a .zip; macOS and Linux get .tar.gz,
# which keeps the executable bit. installers.sh turns the kept trees into
# setup programs and packages.
set -eu
export PATH=/usr/local/go/bin:$PATH
command -v go >/dev/null || { echo "Go not found (install Go 1.27 or newer)" >&2; exit 1; }
cd "$(dirname "$0")/../.."
ROOT=$(pwd)
VERSION=${VERSION:-$(date -u +%Y.%m.%d)}
OUT="$ROOT/app/dist/desktop"
TARGETS=${TARGETS:-"windows/amd64 windows/arm64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64"}

rm -rf "$OUT"
mkdir -p "$OUT/stage"
echo "$VERSION" >"$OUT/VERSION"

# One read-only course tree per job. The outer installers and archives
# compress it, so store the original bytes and avoid double compression.
python3 - "$OUT/stage/content.zip" <<'PYTHON'
from pathlib import Path
import sys
import zipfile

with zipfile.ZipFile(sys.argv[1], "w") as archive:
    for source in sorted(Path("content").rglob("*")):
        if source.suffix.lower() not in {".md", ".yaml", ".yml"}:
            continue
        if any(part.startswith("_") for part in source.parts[:-1]):
            continue
        if source.is_file() and not source.is_symlink():
            archive.write(source, source.as_posix())
    if not archive.filelist:
        raise SystemExit("no course content to package")
PYTHON

build_target() {
	target=$1
	os=${target%/*}
	arch=${target#*/}
	case $os in
	windows) label=windows exe=OpenCertAcademy.exe ;;
	darwin) label=macos exe=opencert-academy ;;
	linux) label=linux exe=opencert-academy ;;
	*) echo "unknown OS $os" >&2; exit 1 ;;
	esac
	case $arch in
	amd64) cpu=x64 ;;
	arm64) cpu=arm64 ;;
	*) echo "unknown CPU $arch" >&2; exit 1 ;;
	esac
	name="OpenCertAcademy-$VERSION-$label-$cpu"
	dir="$OUT/stage/$name/OpenCertAcademy"
	mkdir -p "$dir/data"
	echo "building $name"
	(cd app && CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "$dir/$exe" ./cmd/oca)

	# Only what the app reads: the registry, the exam files, the paths and the
	# content tree (lesson and question templates excluded).
	cp data/exam-registry.yaml data/paths.yaml "$dir/data/"
	cp -R data/exams "$dir/data/"
	cp "$OUT/stage/content.zip" "$dir/data/content.zip"
	cp LICENSE "$dir/LICENSE.txt"
	cp content/LICENSE "$dir/CONTENT-LICENSE.txt"
	cp app/deploy/desktop/README.txt "$dir/README.txt"

	case $os in
	windows)
		(cd "$OUT/stage/$name" && python3 -m zipfile -c "$OUT/$name.zip" OpenCertAcademy/)
		;;
	darwin)
		cp app/deploy/desktop/start.sh "$dir/Start OpenCert Academy.command"
		chmod 755 "$dir/$exe" "$dir/Start OpenCert Academy.command"
		tar -C "$OUT/stage/$name" -czf "$OUT/$name.tar.gz" OpenCertAcademy
		;;
	linux)
		cp app/deploy/desktop/start.sh "$dir/start.sh"
		chmod 755 "$dir/$exe" "$dir/start.sh"
		tar -C "$OUT/stage/$name" -czf "$OUT/$name.tar.gz" OpenCertAcademy
		;;
	esac
}

# Targets are independent (each builds into its own stage folder), so build
# them in parallel; a release job normally builds two targets at once.
pids=""
for target in $TARGETS; do
	build_target "$target" &
	pids="$pids $!"
done
fail=0
for pid in $pids; do
	wait "$pid" || fail=1
done
[ "$fail" = 0 ] || { echo "one or more targets failed to build" >&2; exit 1; }

rm -f "$OUT/stage/content.zip"
[ "${KEEP_STAGE:-}" = 1 ] || rm -rf "$OUT/stage"
cd "$OUT"
if command -v sha256sum >/dev/null; then
	sha256sum OpenCertAcademy-* >SHA256SUMS
else
	shasum -a 256 OpenCertAcademy-* >SHA256SUMS
fi
ls -l
