#!/usr/bin/env python3
"""Sync a UI catalog with en.json.

Usage: python3 -I locsync.py <locales-dir> <lang> [additions.json]

Merges the additions (translated strings) into <lang>.json, drops keys that
en.json no longer has, writes the file in en.json key order (UTF-8, 2-space
indent, no BOM) and lists keys that are still missing.
"""
import json
import pathlib
import sys

loc = pathlib.Path(sys.argv[1])
lang = sys.argv[2]
en = json.loads((loc / "en.json").read_text(encoding="utf-8-sig"))
path = loc / f"{lang}.json"
cur = json.loads(path.read_text(encoding="utf-8-sig"))
if len(sys.argv) > 3:
    cur.update(json.loads(pathlib.Path(sys.argv[3]).read_text(encoding="utf-8-sig")))
out = {k: cur[k] for k in en if k in cur}
dropped = sorted(set(cur) - set(en))
missing = [k for k in en if k not in cur]
path.write_text(json.dumps(out, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
print(f"{lang}: {len(out)} keys, dropped {len(dropped)}, missing {len(missing)}")
for k in missing:
    print("  missing", k)
