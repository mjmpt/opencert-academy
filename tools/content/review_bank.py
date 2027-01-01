"""Read-only diagnostics for exported Academy banks. No network or dependencies."""

import argparse
from collections import Counter
import json
from pathlib import Path


def allocation(exam):
    """Match the browser's largest remainder quotas before supply caps."""
    weights = {d["id"]: d.get("w") or 0 for d in exam["domains"]}
    if not sum(weights.values()):
        weights = dict.fromkeys(weights, 1)
    if not weights:
        return {}
    total = sum(weights.values())
    shares = {k: exam["size"] * w / total for k, w in weights.items()}
    result = {k: int(v) for k, v in shares.items()}
    order = sorted(shares, key=lambda k: shares[k] - result[k], reverse=True)
    for k in order[:exam["size"] - sum(result.values())]:
        result[k] += 1
    return result


def summarize(bank):
    exam = bank["exam"]
    questions = bank["questions"]
    by_id = {q["id"]: q for q in questions}
    ids = set(by_id)
    if not ids or len(ids) != len(questions):
        raise ValueError("Empty bank or duplicate question IDs")
    size = exam["size"]
    domains = Counter(q["d"] for q in questions)
    saved = [q["id"] for q in bank.get("saved", [])]
    if ids.intersection(saved) or len(saved) != len(set(saved)):
        raise ValueError("Duplicate replay ID or replay item in active bank")
    quotas = allocation(exam)
    shortages = {d: n - domains[d] for d, n in quotas.items() if n > domains[d]}
    objectives = Counter(o for q in questions for o in q["oids"])
    singles = [q for q in questions if len(q["a"]) == 1 and len(q["opts"]) > 1]
    longest = []
    for q in singles:
        key = q["a"][0]
        options = dict(q["opts"])
        if len(options[key]) > max(len(v) for k, v in options.items() if k != key):
            longest.append(q["id"])
    projects = bank.get("projects") or []
    rows = [row for project in projects for row in project["rows"]]
    # static.js shuffles slots 2 through 4 at display time. Slot 3 is the key.
    cues = [row[0] for row in rows if len(row[3]) > max(len(row[2]), len(row[4]))]
    reused = []
    for row in rows:
        q = by_id.get(row[0])
        if q and len(q["a"]) == 1:
            keyed_text = dict(q["opts"])[q["a"][0]]
            if keyed_text.rstrip(".。") == row[3].rstrip(".。"):
                reused.append(row[0])
    return {
        "exam": exam["id"],
        "questions": len(ids),
        "attempt_size": size,
        "attempt_shortfall": max(0, size - len(ids)),
        "minimum_shared_ids": max(0, 2 * size - len(ids)) if 0 < size <= len(ids) else None,
        "saved_attempts_only": len(saved),
        "domain_counts": domains,
        "weighted_targets": quotas,
        "weighted_shortages": shortages,
        "minimum_shared_at_target_weights": (
            sum(max(0, 2 * n - domains[d]) for d, n in quotas.items())
            if quotas and not shortages and size > 0 else None
        ),
        "single_key_distribution": Counter(q["a"][0] for q in singles),
        "domain_weights": {d["id"]: d.get("w") for d in exam["domains"]},
        "objective_counts": objectives,
        "single_key_items": len(singles),
        "unique_longest_key": longest,
        "project_decisions": [len(p["rows"]) for p in projects],
        "unique_longest_project_key": cues,
        "reused_project_answers": reused,
        "missing_project_refs": sorted({row[0] for row in rows} - ids),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("export", type=Path)
    parser.add_argument("exam")
    parser.add_argument("languages", nargs="+")
    args = parser.parse_args()
    reports = {}
    for lang in args.languages:
        path = args.export / "data" / "q" / lang / (args.exam + ".json")
        try:
            bank = json.loads(path.read_text(encoding="utf-8"))
            if bank["exam"]["id"] != args.exam or any(q["lang"] != lang for q in bank["questions"]):
                raise ValueError("Unexpected exam or question language")
            reports[lang] = summarize(bank)
        except (OSError, ValueError, KeyError, TypeError, IndexError) as error:
            parser.error(f"{path}: {error}")
    print(json.dumps(reports, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
