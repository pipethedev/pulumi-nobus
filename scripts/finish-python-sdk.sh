#!/usr/bin/env bash
# Add Nobus exports and distribution metadata after Pulumi generates the SDK.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
sdk="$root/sdk/python"
version="${1:?version required}"
pkg_dir="$sdk/brimble_nobus"

if [[ ! -d "$pkg_dir" ]]; then
  echo "expected package dir $pkg_dir" >&2
  exit 1
fi

cp "$root/scripts/sdk-constants.py" "$pkg_dir/constants.py"
cp "$root/README.md" "$sdk/README.md"
printf 'module fake_python_module // Exclude this directory from Go tools\n\ngo 1.17\n' > "$sdk/go.mod"

python3 - "$sdk" "$version" <<'PY'
import re
import sys
from pathlib import Path

sdk = Path(sys.argv[1])
version = sys.argv[2]

pyproject = sdk / "pyproject.toml"
if pyproject.exists():
    text = pyproject.read_text()
    # Users install brimble-nobus from PyPI but import brimble_nobus in Python.
    text = re.sub(r'(?m)^(\s*name\s*=\s*)".*"', r'\1"brimble-nobus"', text, count=1)
    text = re.sub(r'(?m)^(\s*version\s*=\s*)".*"', rf'\1"{version}"', text, count=1)
    pyproject.write_text(text)

setup = sdk / "setup.py"
if setup.exists():
    text = setup.read_text()
    text = re.sub(r'VERSION\s*=\s*"[^"]*"', f'VERSION = "{version}"', text, count=1)
    text = text.replace("setup(name='brimble_nobus'", "setup(name='brimble-nobus'")
    text = text.replace('setup(name="brimble_nobus"', 'setup(name="brimble-nobus"')
    setup.write_text(text)

init = sdk / "brimble_nobus" / "__init__.py"
body = init.read_text()
marker = "from .constants import *"
if marker not in body:
    needle = "from .volume_snapshot import *\n"
    if needle in body:
        body = body.replace(needle, needle + f"{marker}\n", 1)
    else:
        body = body.rstrip() + f"\n{marker}\n"
    init.write_text(body)
PY
