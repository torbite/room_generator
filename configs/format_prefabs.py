#!/usr/bin/env python3
"""
Rewrite prefabs.json in a readable layout:
  - one JSON array per grid row (entire row on one line)
  - commas with spaces inside arrays (json.dumps default)
  - blank line between room entries

Usage:
  python3 format_prefabs.py
  python3 format_prefabs.py path/to/prefabs.json
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path


def format_prefabs(data: dict) -> str:
    lines: list[str] = []
    lines.append("{")
    lines.append('  "rooms": [')

    rooms = data["rooms"]
    for ri, room in enumerate(rooms):
        lines.append(("\n" if ri else "") + "    {")
        lines.append(f'      "name": {json.dumps(room["name"])},')
        lines.append(f'      "openings": {json.dumps(room["openings"])},')
        lines.append('      "body": [')
        for i, row in enumerate(room["body"]):
            comma = "," if i < len(room["body"]) - 1 else ""
            lines.append("        " + json.dumps(row) + comma)
        lines.append("      ]")
        lines.append("    }" + ("," if ri < len(rooms) - 1 else ""))

    lines.append("\n  ],")
    lines.append('  "creatures": [')

    creatures = data["creatures"]
    for ci, c in enumerate(creatures):
        lines.append(("\n    {" if ci == 0 else "    {"))
        lines.append(f'      "name": {json.dumps(c["name"])},')
        lines.append(f'      "maxLife": {c["maxLife"]},')
        lines.append('      "body": [')
        for i, row in enumerate(c["body"]):
            comma = "," if i < len(c["body"]) - 1 else ""
            lines.append("        " + json.dumps(row) + comma)
        lines.append("      ]")
        lines.append("    }" + ("," if ci < len(creatures) - 1 else ""))

    lines.append("\n  ]")
    lines.append("}")
    return "\n".join(lines) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument(
        "path",
        nargs="?",
        type=Path,
        help="prefabs.json file (default: prefabs.json next to this script)",
    )
    args = parser.parse_args()
    path = args.path or Path(__file__).resolve().parent / "prefabs.json"

    with path.open(encoding="utf-8") as f:
        data = json.load(f)

    text = format_prefabs(data)
    with path.open("w", encoding="utf-8") as f:
        f.write(text)

    print(f"Wrote {path}")


if __name__ == "__main__":
    main()
