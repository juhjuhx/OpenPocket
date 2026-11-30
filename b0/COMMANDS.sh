#!/bin/sh
# B0-P0-001 reproducible read-only verification commands.
# Do NOT pipe any remote script into a shell. Run from repo root.
set -eu
cd "$(dirname "$0")/.."

git rev-parse HEAD
git status --porcelain
git fsck --full --no-dangling

# Release metadata
curl -fsSL -H 'Accept: application/vnd.github+json' \
  https://api.github.com/repos/Spectra010s/opencode-termux/releases/tags/v2.4.2 \
  -o .toolchain/b0-release.json
python3 - <<'PY'
import json
d=json.load(open('.toolchain/b0-release.json'))
print(d['tag_name'], d['target_commitish'])
for a in d['assets']: print(a['name'], a['size'], a.get('digest'), a['browser_download_url'])
PY

# Download assets listed in the API response (curl only writes files; no execution)
mkdir -p .toolchain/b0
python3 - <<'PY'
import json, subprocess, os
d=json.load(open('.toolchain/b0-release.json'))
for a in d['assets']:
    p='.toolchain/b0/'+a['name']
    if not os.path.exists(p):
        subprocess.run(['curl','-fsSL','-o',p,a['browser_download_url']],check=True)
PY
(cd .toolchain/b0 && shasum -a 256 -c SHA256SUMS)

# Signature verification with a temporary GNUPGHOME
export GNUPGHOME="$PWD/.toolchain/b0/gnupg"; mkdir -p "$GNUPGHOME"; chmod 700 "$GNUPGHOME"
gpg --batch --import .toolchain/b0/opencode-termux.gpg
gpg --batch --verify .toolchain/b0/InRelease
gpg --batch --verify .toolchain/b0/Release.gpg .toolchain/b0/Release

# Static structure
tar tzf .toolchain/b0/opencode-2.4.2-android-aarch64-bundle.tar.gz | head -30
ar t .toolchain/b0/opencode_2.4.2-1_aarch64.deb
(cd .toolchain/b0 && rm -rf deb && mkdir -p deb/control && cd deb/control && ar p ../../opencode_2.4.2-1_aarch64.deb control.tar.xz | tar xJ && cat control)

# Install scripts: fetch and READ only
for f in install.sh setup-apt.sh; do
  curl -fsSL -o ".toolchain/b0/$f" \
    "https://raw.githubusercontent.com/Spectra010s/opencode-termux/native-android/$f"
  sed -n '1,200p' ".toolchain/b0/$f"
done

# Device inventory
$PWD/.toolchain/android-sdk/platform-tools/adb devices

# Repo regression (no architecture changes)
PATH="$PWD/.toolchain/go/bin:$PATH" go test -count=1 ./...
PATH="$PWD/.toolchain/go/bin:$PATH" go vet ./...
