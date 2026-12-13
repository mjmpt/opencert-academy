#!/bin/sh
# Builds installers from the trees that desktop.sh keeps with KEEP_STAGE=1:
#
#   KEEP_STAGE=1 sh app/deploy/desktop.sh
#   sh app/deploy/installers.sh nsis deb rpm   (on Linux)
#   sh app/deploy/installers.sh dmg            (on macOS: hdiutil, lipo, codesign)
#
# nsis  Windows setup programs for x64 and Arm64 (needs makensis). A per-user
#       install: no administrator prompt, Start menu and desktop shortcuts, an
#       entry in Apps and Features. Progress in %APPDATA% stays on uninstall.
# deb   Debian and Ubuntu packages for amd64 and arm64 (needs dpkg-deb).
# rpm   Fedora, RHEL and openSUSE packages for x86_64 and aarch64 (needs rpmbuild).
# dmg   One macOS disk image with a universal (Apple silicon and Intel) app.
#
# Packages install to /opt/opencert-academy with a launcher in /usr/bin and a
# menu entry. Every installer holds the same files as the portable archive.
# Output goes next to the archives in app/dist/desktop/; SHA256SUMS is rebuilt.
set -eu
cd "$(dirname "$0")/../.."
ROOT=$(pwd)
OUT="$ROOT/app/dist/desktop"
STAGE="$OUT/stage"
DESK="$ROOT/app/deploy/desktop"
[ -d "$STAGE" ] || { echo "no $STAGE: run KEEP_STAGE=1 sh app/deploy/desktop.sh first" >&2; exit 1; }
VERSION=$(cat "$OUT/VERSION")
# Package managers want a plain dotted number: 2026.12.08.7 stays as it is.
PKGVER=$(echo "$VERSION" | tr -c '0-9.\n' '.')
MAINTAINER="mjmpt <364977587+mjmpt@users.noreply.github.com>"
HOMEPAGE="https://opencertacademy.org/"
SUMMARY="Free lessons and practice exams for IT certifications, offline"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

tree() { echo "$STAGE/OpenCertAcademy-$VERSION-$1/OpenCertAcademy"; }

desktop_entry() {
	cat <<EOF
[Desktop Entry]
Type=Application
Name=OpenCert Academy
GenericName=IT certification training
Comment=$SUMMARY
Exec=opencert-academy
Icon=opencert-academy
Terminal=true
Categories=Education;
Keywords=certification;exam;training;IT;cloud;security;
EOF
}

# Lays out /opt, /usr/bin, the menu entry and the icons under $1.
linux_root() {
	src=$1 root=$2
	mkdir -p "$root/opt" "$root/usr/bin" "$root/usr/share/applications" \
		"$root/usr/share/icons/hicolor/scalable/apps" "$root/usr/share/icons/hicolor/512x512/apps"
	cp -R "$src" "$root/opt/opencert-academy"
	rm -f "$root/opt/opencert-academy/start.sh"
	ln -s /opt/opencert-academy/opencert-academy "$root/usr/bin/opencert-academy"
	desktop_entry >"$root/usr/share/applications/opencert-academy.desktop"
	cp "$ROOT/app/internal/web/static/icon.svg" "$root/usr/share/icons/hicolor/scalable/apps/opencert-academy.svg"
	cp "$ROOT/app/internal/web/static/icon-512.png" "$root/usr/share/icons/hicolor/512x512/apps/opencert-academy.png"
}

build_deb() {
	for pair in x64:amd64 arm64:arm64; do
		cpu=${pair%%:*} arch=${pair#*:}
		root="$WORK/deb-$arch"
		linux_root "$(tree "linux-$cpu")" "$root"
		mkdir -p "$root/DEBIAN"
		size=$(du -sk "$root/opt" | cut -f1)
		cat >"$root/DEBIAN/control" <<EOF
Package: opencert-academy
Version: $PKGVER
Architecture: $arch
Maintainer: $MAINTAINER
Installed-Size: $size
Section: education
Priority: optional
Homepage: $HOMEPAGE
Description: $SUMMARY
 OpenCert Academy teaches IT certifications from Microsoft, AWS, Google
 Cloud, Cisco, CompTIA, ISC2 and other vendors, with lessons, checkpoint
 quizzes and timed practice exams written from public vendor documentation.
 It runs on this computer only (127.0.0.1) and keeps progress in
 ~/.config/OpenCertAcademy. Start it from the application menu or run
 opencert-academy.
EOF
		find "$root" -type d -exec chmod 755 {} +
		dpkg-deb --root-owner-group -Zxz -z3 --build "$root" "$OUT/OpenCertAcademy-$VERSION-linux-$cpu.deb" >/dev/null
		echo "built OpenCertAcademy-$VERSION-linux-$cpu.deb"
	done
}

build_rpm() {
	for pair in x64:x86_64 arm64:aarch64; do
		cpu=${pair%%:*} arch=${pair#*:}
		top="$WORK/rpm-$arch"
		root="$top/root"
		linux_root "$(tree "linux-$cpu")" "$root"
		mkdir -p "$top/db" "$top/RPMS" "$top/BUILD"
		cat >"$top/opencert-academy.spec" <<EOF
Name: opencert-academy
Version: $PKGVER
Release: 1
Summary: $SUMMARY
License: AGPL-3.0-only AND CC-BY-SA-4.0
URL: $HOMEPAGE
Packager: $MAINTAINER
AutoReqProv: no
%global debug_package %{nil}
%global __strip /bin/true
%global __brp_strip /bin/true
%global __os_install_post %{nil}

%description
OpenCert Academy teaches IT certifications with lessons, checkpoint quizzes
and timed practice exams written from public vendor documentation. It runs on
this computer only (127.0.0.1) and keeps progress in ~/.config/OpenCertAcademy.

%install
cp -a "$root/." %{buildroot}/

%files
/opt/opencert-academy
/usr/bin/opencert-academy
/usr/share/applications/opencert-academy.desktop
/usr/share/icons/hicolor/scalable/apps/opencert-academy.svg
/usr/share/icons/hicolor/512x512/apps/opencert-academy.png
EOF
		rpmbuild -bb --quiet --target "$arch" --define "_topdir $top" --define "_rpmdir $top/RPMS" \
			--define "_binary_payload w8.zstdio" --define "_dbpath $top/db" \
			--define "_build_id_links none" "$top/opencert-academy.spec"
		mv "$top/RPMS/$arch/"*.rpm "$OUT/OpenCertAcademy-$VERSION-linux-$cpu.rpm"
		echo "built OpenCertAcademy-$VERSION-linux-$cpu.rpm"
	done
}

build_nsis() {
	# VIProductVersion needs four numbers.
	vi=$(echo "$PKGVER.0.0.0.0" | cut -d. -f1-4)
	pids=""
	for cpu in x64 arm64; do
		makensis -V2 -INPUTCHARSET UTF8 \
			-DVERSION="$VERSION" -DVIVERSION="$vi" -DCPU="$cpu" \
			-DSRC="$(tree "windows-$cpu")" -DICON="$DESK/opencert-academy.ico" \
			-DOUTFILE="$OUT/OpenCertAcademy-$VERSION-windows-$cpu-setup.exe" \
			"$DESK/installer.nsi" &
		pids="$pids $!"
	done
	failed=0
	for pid in $pids; do
		wait "$pid" || failed=1
	done
	[ "$failed" -eq 0 ] || return 1
	echo "built both Windows setup programs"
}

build_dmg() {
	app="$WORK/dmg/OpenCert Academy.app"
	res="$app/Contents/Resources"
	mkdir -p "$app/Contents/MacOS" "$res"
	# One universal program from the two macOS builds; content is the same.
	cp -R "$(tree macos-arm64)" "$res/OpenCertAcademy"
	lipo -create -output "$res/OpenCertAcademy/opencert-academy" \
		"$(tree macos-arm64)/opencert-academy" "$(tree macos-x64)/opencert-academy"
	rm -f "$res/OpenCertAcademy/Start OpenCert Academy.command"
	cp "$DESK/start.sh" "$res/OpenCertAcademy/start.command"
	chmod 755 "$res/OpenCertAcademy/opencert-academy" "$res/OpenCertAcademy/start.command"
	# The app opens a Terminal window that runs the program, like the
	# portable package: the window shows the address and closing it stops it.
	cat >"$app/Contents/MacOS/OpenCertAcademy" <<'EOF'
#!/bin/sh
here="$(cd "$(dirname "$0")/../Resources/OpenCertAcademy" && pwd)"
exec open -a Terminal "$here/start.command"
EOF
	chmod 755 "$app/Contents/MacOS/OpenCertAcademy"
	mkdir -p "$WORK/icon.iconset"
	for n in 16 32 128 256 512; do
		sips -z $n $n "$ROOT/app/internal/web/static/icon-512.png" --out "$WORK/icon.iconset/icon_${n}x${n}.png" >/dev/null
		d=$((n * 2))
		[ $d -le 512 ] && sips -z $d $d "$ROOT/app/internal/web/static/icon-512.png" --out "$WORK/icon.iconset/icon_${n}x${n}@2x.png" >/dev/null
	done
	iconutil -c icns "$WORK/icon.iconset" -o "$res/OpenCertAcademy.icns"
	cat >"$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>OpenCert Academy</string>
  <key>CFBundleDisplayName</key><string>OpenCert Academy</string>
  <key>CFBundleIdentifier</key><string>org.opencertacademy.desktop</string>
  <key>CFBundleVersion</key><string>$PKGVER</string>
  <key>CFBundleShortVersionString</key><string>$PKGVER</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleExecutable</key><string>OpenCertAcademy</string>
  <key>CFBundleIconFile</key><string>OpenCertAcademy</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSApplicationCategoryType</key><string>public.app-category.education</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
EOF
	# Ad-hoc signature: not a Developer ID, but Apple silicon needs one and
	# it keeps the bundle consistent after lipo.
	codesign --force --deep --sign - "$app"
	cp "$DESK/README.txt" "$WORK/dmg/README.txt"
	ln -s /Applications "$WORK/dmg/Applications"
	hdiutil create -volname "OpenCert Academy" -srcfolder "$WORK/dmg" -fs HFS+ -format UDZO -ov \
		"$OUT/OpenCertAcademy-$VERSION-macos-universal.dmg" >/dev/null
	echo "built OpenCertAcademy-$VERSION-macos-universal.dmg"
}

[ $# -gt 0 ] || set -- nsis deb rpm
for kind in "$@"; do
	case $kind in
	nsis) build_nsis ;;
	deb) build_deb ;;
	rpm) build_rpm ;;
	dmg) build_dmg ;;
	*) echo "unknown installer kind $kind (nsis, deb, rpm, dmg)" >&2; exit 1 ;;
	esac
done

cd "$OUT"
if command -v sha256sum >/dev/null; then
	sha256sum OpenCertAcademy-* >SHA256SUMS
else
	shasum -a 256 OpenCertAcademy-* >SHA256SUMS
fi
