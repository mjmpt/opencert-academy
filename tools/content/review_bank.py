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
    shortest = []
    for q in singles:
        key = q["a"][0]
        options = dict(q["opts"])
        key_length = len(options[key])
        other_lengths = [len(v) for k, v in options.items() if k != key]
        if key_length > max(other_lengths):
            longest.append(q["id"])
        if key_length < min(other_lengths):
            shortest.append(q["id"])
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
        "unique_shortest_key": shortest,
        "project_decisions": [len(p["rows"]) for p in projects],
        "unique_longest_project_key": cues,
        "reused_project_answers": reused,
        "missing_project_refs": sorted({row[0] for row in rows} - ids),
    }


def check_parity(english, japanese):
    """Check export structure and keyed metadata across Cloud+ locales."""
    failures = []
    en_by_id = {q["id"]: q for q in english["questions"]}
    ja_by_id = {q["id"]: q for q in japanese["questions"]}
    if set(en_by_id) != set(ja_by_id):
        failures.append("question ID parity differs between en and ja")
    for qid in sorted(set(en_by_id) & set(ja_by_id)):
        en, ja = en_by_id[qid], ja_by_id[qid]
        fields = ("d", "o", "oids", "a")
        en_option_ids = [option[0] for option in en["opts"]]
        ja_option_ids = [option[0] for option in ja["opts"]]
        if any(en.get(field) != ja.get(field) for field in fields) or en_option_ids != ja_option_ids:
            failures.append(f"keyed metadata parity differs for {qid}")
    en_saved = [q["id"] for q in english.get("saved", [])]
    ja_saved = [q["id"] for q in japanese.get("saved", [])]
    if en_saved != ja_saved:
        failures.append("saved-attempt ID parity differs between en and ja")
    en_domains = [(d["id"], d.get("w")) for d in english["exam"]["domains"]]
    ja_domains = [(d["id"], d.get("w")) for d in japanese["exam"]["domains"]]
    if en_domains != ja_domains:
        failures.append("domain ID or weight parity differs between en and ja")
    en_projects = english.get("projects") or []
    ja_projects = japanese.get("projects") or []
    if len(en_projects) != len(ja_projects):
        failures.append("project count parity differs between en and ja")
    else:
        for index, (en_project, ja_project) in enumerate(zip(en_projects, ja_projects), 1):
            en_ids = [row[0] for row in en_project["rows"]]
            ja_ids = [row[0] for row in ja_project["rows"]]
            if en_ids != ja_ids:
                failures.append(f"project question ID parity differs in project {index}")
    return failures


def release_qa(reports):
    """Apply the opt-in Cloud+ release thresholds to en and ja exports."""
    failures = []
    if set(reports) != {"en", "ja"}:
        return ["Cloud+ release QA requires exactly en and ja"]
    expected_objectives = [f"cplus-{domain}.{number}"
                           for domain, count in enumerate((11, 5, 4, 6, 4, 3), 1)
                           for number in range(1, count + 1)]
    for lang, report in reports.items():
        if report["questions"] < 180:
            failures.append(f"{lang}: active questions {report['questions']}, expected at least 180")
        double_targets = {domain: target * 2 for domain, target in report["weighted_targets"].items()}
        shortages = {domain: target - report["domain_counts"][domain]
                     for domain, target in double_targets.items()
                     if report["domain_counts"][domain] < target}
        if shortages:
            failures.append(f"{lang}: weighted domain shortages for twice-target coverage: {shortages}")
        undercovered = {objective: report["objective_counts"].get(objective, 0)
                        for objective in expected_objectives
                        if report["objective_counts"].get(objective, 0) < 3}
        if undercovered:
            failures.append(f"{lang}: objective coverage below 3: {undercovered}")
        if report["single_key_items"]:
            longest = len(report["unique_longest_key"]) / report["single_key_items"]
            shortest = len(report["unique_shortest_key"]) / report["single_key_items"]
            if longest > 0.33:
                failures.append(f"{lang}: longest-key share {longest:.1%} exceeds 33%")
            if shortest > 0.42:
                failures.append(f"{lang}: unique shortest-key share {shortest:.1%} exceeds 42%")
        project_count = sum(report["project_decisions"])
        if len(report["project_decisions"]) != 6 or min(report["project_decisions"]) < 2:
            failures.append(f"{lang}: project coverage requires six projects with at least two decisions each")
        if project_count:
            project_longest = len(report["unique_longest_project_key"]) / project_count
            if project_longest > 0.43:
                failures.append(f"{lang}: project longest-key share {project_longest:.1%} exceeds 43%")
        if report["reused_project_answers"]:
            failures.append(f"{lang}: project answer reuse: {report['reused_project_answers']}")
        if report["missing_project_refs"]:
            failures.append(f"{lang}: missing project refs: {report['missing_project_refs']}")
    return failures


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("export", type=Path)
    parser.add_argument("exam")
    parser.add_argument("languages", nargs="+")
    parser.add_argument("--release-qa", action="store_true",
                        help="enforce Cloud+ EN and JA release regression thresholds")
    args = parser.parse_args()
    reports = {}
    banks = {}
    for lang in args.languages:
        path = args.export / "data" / "q" / lang / (args.exam + ".json")
        try:
            banks[lang] = json.loads(path.read_text(encoding="utf-8"))
            bank = banks[lang]
            if bank["exam"]["id"] != args.exam or any(q["lang"] != lang for q in bank["questions"]):
                raise ValueError("Unexpected exam or question language")
            reports[lang] = summarize(bank)
        except (OSError, ValueError, KeyError, TypeError, IndexError) as error:
            parser.error(f"{path}: {error}")
    if args.release_qa:
        if args.exam != "cloudplus" or set(banks) != {"en", "ja"}:
            parser.error("--release-qa is only for cloudplus with en and ja")
        failures = check_parity(banks["en"], banks["ja"]) + release_qa(reports)
        if failures:
            parser.error("Cloud+ release QA failed:\n- " + "\n- ".join(failures))
        print("Cloud+ release QA passed for en and ja")
        print(json.dumps(reports, indent=2, ensure_ascii=False))
        return
    print(json.dumps(reports, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
