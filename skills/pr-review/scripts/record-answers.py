#!/usr/bin/env python3
"""PostToolUse hook for AskUserQuestion, declared in pr-review's frontmatter.

Appends one JSON line per answered pr-review question to
<spec store root>/pr-review-answers.jsonl. Never prints, never fails.
"""
import fcntl
import json
import os
import re
import sys
import time

FILE_NAME = "pr-review-answers.jsonl"
# Header "PR <type>" -> question type. Headers fit AskUserQuestion's 12-character limit.
TYPES = {
    "PR decision": "decision",
    "PR risk": "risk",
    "PR check": "check",
    "PR profile": "profile",
    "PR accept": "accept",
    "PR calibrate": "calibration",
}
REC = "(Recommended)"


def edit_distance_at_most_one(a, b):
    if abs(len(a) - len(b)) > 1:
        return False
    if len(a) == len(b):
        return sum(x != y for x, y in zip(a, b)) <= 1
    short, long_ = (a, b) if len(a) < len(b) else (b, a)
    return any(long_[:i] + long_[i + 1:] == short for i in range(len(long_)))


def question_type(header):
    """Type for a pr-review header "PR <type>". Case, spacing, hyphens and a colon are
    ignored, and one typo in the type word is tolerated. Any other header is not ours."""
    if not isinstance(header, str):
        return None
    norm = " ".join(re.sub(r"[-_:]", " ", header.lower()).split())
    if not norm.startswith("pr "):
        return None
    word = norm[3:]
    for known, qtype in TYPES.items():
        if edit_distance_at_most_one(word, known[3:]):
            return qtype
    return None


def store_root():
    return os.environ.get("AGENT_SPECS_DIR") or os.path.expanduser("~/src/specs")


def plugin_version():
    here = os.path.dirname(os.path.abspath(__file__))
    path = os.path.join(here, "..", "..", "..", ".claude-plugin", "plugin.json")
    try:
        with open(path) as f:
            return str(json.load(f).get("version", "unknown"))
    except Exception:
        return "unknown"


def split_selection(answer, labels):
    """Split a multi-select answer into labels, longest label first, so a label
    containing ', ' stays whole. Text matching no label becomes 'other'."""
    out = []
    rest = answer
    ordered = sorted(labels, key=len, reverse=True)
    while rest:
        for lab in ordered:
            if rest == lab or rest.startswith(lab + ", "):
                out.append(lab)
                rest = rest[len(lab) + 2:] if rest != lab else ""
                break
        else:
            out.append("other")
            i = rest.find(", ")
            rest = "" if i < 0 else rest[i + 2:]
    return out


def classify(chosen, recommended):
    if "other" in chosen:
        return "other"
    if recommended is None:
        return "no-recommendation"
    if chosen == [recommended]:
        return "recommended"
    return "not-recommended"


def build_lines(payload, version):
    tool_input = payload.get("tool_input") or {}
    response = payload.get("tool_response")
    answers = tool_input.get("answers")
    if not isinstance(answers, dict) and isinstance(response, dict):
        answers = response.get("answers")
    if not isinstance(answers, dict):
        return []
    lines = []
    for q in tool_input.get("questions") or []:
        qtype = question_type(q.get("header"))
        text = q.get("question")
        if qtype is None or not isinstance(text, str):
            continue
        answer = answers.get(text)
        if not isinstance(answer, str) or answer == "":
            continue
        labels = [o["label"] for o in q.get("options") or [] if isinstance(o.get("label"), str)]
        recs = [l for l in labels if l.endswith(REC)]
        recommended = recs[0] if recs else None
        multi = bool(q.get("multiSelect"))
        if multi:
            chosen = split_selection(answer, labels)
        else:
            chosen = [answer if answer in labels else "other"]
        lines.append({
            "time": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "session": payload.get("session_id"),
            "type": qtype,
            "question": text,
            "options": labels,
            "recommended": recommended,
            "chosen": chosen,
            "multi": multi,
            "plugin_version": version,
            "class": classify(chosen, recommended),
        })
    return lines


def main():
    payload = json.loads(sys.stdin.read())
    if payload.get("tool_name") not in (None, "AskUserQuestion"):
        return
    lines = build_lines(payload, plugin_version())
    if not lines:
        return
    data = "".join(json.dumps(l, ensure_ascii=False) + "\n" for l in lines).encode()
    fd = os.open(os.path.join(store_root(), FILE_NAME), os.O_WRONLY | os.O_APPEND | os.O_CREAT, 0o600)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX)
        os.write(fd, data)
    finally:
        os.close(fd)


if __name__ == "__main__":
    try:
        main()
    except BaseException:
        pass
    sys.exit(0)
