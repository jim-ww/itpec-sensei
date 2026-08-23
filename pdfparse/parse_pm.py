#!/usr/bin/env python3
"""Experimental: parse an ITPEC Subject-B (old "PM") case-study question PDF
into JSON. Same `pdftotext -layout` single-pass approach as parse.py, but the
PM format is structurally different from the AM/Subject-A one:

  Q<n>.  <scenario intro, often 1-3 pages, case study text/diagrams/tables>
  Subquestion <n>            (or just "Subquestion" when there's only one)
    <text with blanks marked ___A___, ___B___, ...>
    Answer group [for <A[, B [and/through C]]>]
      a) ...   b) ...   c) ...
      [possibly another "Answer group for <...>" block for other blanks]

A genuine header line ("Subquestion", "Subquestion N", "Answer group[s] [for
...]") always starts at column 0 with no trailing punctuation. The intro
prose also *references* subquestions ("...answer Subquestions 1 and 2.") but
those are indented paragraph-continuation lines with a plural "Subquestions"
and/or trailing punctuation, so anchoring on column 0 + exact match tells
them apart without needing to special-case every phrasing.

This parser does not try to figure out which blank letter belongs to which
answer-group option (a/b/c/d letters are reused per answer group, unrelated
to the blank labels A/B/C in the stem) -- it just keeps each answer group's
raw text+options next to the subquestion's stem, which is enough for
downstream text search / duplicate detection across years.

Usage: parse_pm.py <questions.pdf> <examId>   Writes: out/<examId>.json
Needs: pdftotext (poppler).
"""

import json
import re
import subprocess
import sys
from pathlib import Path

Q_START = re.compile(r"^\s*Q(\d+)\.?\s+(?=[A-Z])(.*)$")
FOOTER = re.compile(r"^\s*[–-]\s*\d+\s*[–-]\s*$")
SUBQ_HEADER = re.compile(r"^Subquestion(?:\s+(\d+))?$")
ANSWER_GROUP_HEADER = re.compile(r"^\s*Answer [Gg]roups?\b(?:\s+for\s+(.+?))?\s*:?\s*$")
OPT_MARK = re.compile(r"(?<![A-Za-z0-9])([a-j])\)\s*")
BLANK_RE = re.compile(r"_{2,}\s*([A-Z])\s*_{2,}")
PREAMBLE_END = "Do not open the exam booklet"


def collapse(text: str) -> str:
    return re.sub(r"\s+", " ", text).strip()


def split_options(text: str) -> dict[str, str]:
    parts = OPT_MARK.split(text)
    opts: dict[str, str] = {}
    it = iter(parts[1:])
    for letter, val in zip(it, it):
        opts[letter] = collapse(val)
    return opts


def parse_subquestion(lines: list[str]) -> dict:
    """lines start right after the "Subquestion[ N]" header line."""
    # Find every Answer-group header within this subquestion.
    group_starts = [
        (i, m) for i, ln in enumerate(lines)
        if (m := ANSWER_GROUP_HEADER.match(ln))
    ]

    stem_end = group_starts[0][0] if group_starts else len(lines)
    stem = collapse("\n".join(lines[:stem_end]))
    blanks = sorted(set(BLANK_RE.findall(stem)))

    groups = []
    for idx, (start, m) in enumerate(group_starts):
        end = group_starts[idx + 1][0] if idx + 1 < len(group_starts) else len(lines)
        body = "\n".join(lines[start + 1:end])
        groups.append({
            "for": m.group(1) or "",
            "options": split_options(body),
        })

    return {"stem": stem, "blanks": blanks, "answerGroups": groups}


def parse(pdf: Path) -> list[dict]:
    raw = subprocess.run(["pdftotext", "-layout", str(pdf), "-"],
                         capture_output=True, text=True, check=True).stdout
    lines = raw.splitlines()
    for i, ln in enumerate(lines):
        if PREAMBLE_END in ln:
            lines = lines[i + 1:]
            break
    lines = [ln for ln in lines if not FOOTER.match(ln)]

    blocks: list[tuple[int, list[str]]] = []
    cur: int | None = None
    buf: list[str] = []
    for ln in lines:
        m = Q_START.match(ln)
        if m:
            if cur is not None:
                blocks.append((cur, buf))
            cur, buf = int(m.group(1)), [ln]
        elif cur is not None:
            buf.append(ln)
    if cur is not None:
        blocks.append((cur, buf))

    questions = []
    for num, blk in blocks:
        subq_starts = [
            (i, m) for i, ln in enumerate(blk)
            if (m := SUBQ_HEADER.match(ln))
        ]
        intro_end = subq_starts[0][0] if subq_starts else len(blk)
        intro = collapse(re.sub(r"^Q\d+\.?\s*", "", "\n".join(blk[:intro_end])))

        subquestions = []
        for idx, (start, m) in enumerate(subq_starts):
            end = subq_starts[idx + 1][0] if idx + 1 < len(subq_starts) else len(blk)
            sq_num = int(m.group(1)) if m.group(1) else idx + 1
            parsed = parse_subquestion(blk[start + 1:end])
            subquestions.append({"sq": sq_num, **parsed})

        questions.append({
            "number": num,
            "intro": intro,
            "subquestions": subquestions,
        })
    return questions


def main() -> None:
    if len(sys.argv) != 3:
        sys.exit(f"usage: {sys.argv[0]} <questions.pdf> <examId>")
    pdf, exam_id = Path(sys.argv[1]), sys.argv[2]

    questions = parse(pdf)
    for q in questions:
        q["globalId"] = f"{exam_id}#{q['number']}"
    questions = [
        {"globalId": q.pop("globalId"), **q} for q in questions
    ]

    result = {
        "examId": exam_id,
        "source": pdf.name,
        "questionCount": len(questions),
        "questions": questions,
    }
    out_dir = Path(__file__).parent / "out"
    out_dir.mkdir(exist_ok=True)
    out_path = out_dir / f"{exam_id}.json"
    out_path.write_text(json.dumps(result, indent=2, ensure_ascii=False))
    nsq = sum(len(q["subquestions"]) for q in questions)
    print(f"wrote {out_path} ({len(questions)} questions, {nsq} subquestions)")


if __name__ == "__main__":
    main()
