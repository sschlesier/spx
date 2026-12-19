#!/usr/bin/env python3
"""Summarize the pr-review answer file: per question type, the number of
answers and the share in each class.

Usage: summarize-answers.py [file ...]   (default: the file in the spec store root)
"""
import json
import os
import sys

FILE_NAME = "pr-review-answers.jsonl"
CLASSES = ["recommended", "not-recommended", "other", "no-recommendation"]


def main(argv):
    paths = argv or [os.path.join(os.environ.get("AGENT_SPECS_DIR") or os.path.expanduser("~/src/specs"), FILE_NAME)]
    counts = {}
    for p in paths:
        try:
            f = open(p)
        except OSError as e:
            print(f"cannot read {p}: {e.strerror}", file=sys.stderr)
            return 1
        with f:
            for raw in f:
                try:
                    row = json.loads(raw)
                    t, c = str(row["type"]), str(row["class"])
                except Exception:
                    continue
                counts.setdefault(t, {}).setdefault(c, 0)
                counts[t][c] += 1
    if not counts:
        print("no answers recorded")
        return 0
    print(f"{'type':<12} {'answers':>7}  " + "  ".join(f"{c:>17}" for c in CLASSES))
    for t in sorted(counts):
        total = sum(counts[t].values())
        cells = "  ".join(f"{counts[t].get(c, 0) / total:>16.0%} " for c in CLASSES)
        print(f"{t:<12} {total:>7}  {cells}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
