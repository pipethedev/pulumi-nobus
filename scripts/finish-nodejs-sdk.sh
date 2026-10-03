#!/usr/bin/env bash
# Add Nobus exports and package metadata after Pulumi generates the SDK.
# The published package root is bin/, so entry points must resolve from there.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
sdk="$root/sdk/nodejs"
version="${1:?version required}"

cp "$root/scripts/sdk-constants.ts" "$sdk/constants.ts"
printf 'module fake_nodejs_module // Exclude this directory from Go tools\n\ngo 1.17\n' > "$sdk/go.mod"

python3 - "$sdk" "$version" <<'PY'
import json
import sys
from pathlib import Path

sdk = Path(sys.argv[1])
version = sys.argv[2]

pkg_path = sdk / "package.json"
pkg = json.loads(pkg_path.read_text())
pkg["name"] = "@brimble/nobus"
pkg["version"] = version
pkg.pop("main", None)
pkg.pop("types", None)
pulumi = pkg.setdefault("pulumi", {})
pulumi["resource"] = True
pulumi["name"] = "nobus"
pulumi["version"] = version
if "server" not in pulumi:
    pulumi["server"] = "github://api.github.com/brimble/pulumi-nobus"
pkg_path.write_text(json.dumps(pkg, indent=4) + "\n")

tsconfig_path = sdk / "tsconfig.json"
tsconfig = json.loads(tsconfig_path.read_text())
files = tsconfig.setdefault("files", [])
if "constants.ts" not in files:
    files.append("constants.ts")
    files.sort()
tsconfig_path.write_text(json.dumps(tsconfig, indent=4) + "\n")

index = sdk / "index.ts"
text = index.read_text()
marker = 'export * from "./constants";'
if marker not in text:
    index.write_text(text.rstrip() + "\n\n" + marker + "\n")
PY
