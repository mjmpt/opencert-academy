---
id: cbr-l-4.2
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.2]
lang: en
title: "\"Impact or no impact: true and false positives and negatives, benign events\""
summary: "How to classify alerts as true positive, false positive, true negative or false negative, what a benign (true positive but harmless) event is, how to judge whether an attack had impact, and how these outcomes drive tuning."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/false_positive
    title: "False positive (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["false positive"]
  - url: https://csrc.nist.gov/glossary/term/false_negative
    title: "False negative (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["false negative"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A SOC's monthly review shows 18,000 IDS alerts, of which analysts closed 17,400 as "no action". The CISO reads this as "the IDS is 97% noise" and wants to cut the budget. The SOC manager disagrees: many of those alerts were real attacks that simply did not affect the company, some were authorized scans, and a few attacks never raised an alert at all. She asks a senior analyst to explain the classifications properly, using examples from the month, so the CISO can see what the numbers mean.

## What you need to know

### The four outcomes

Every detection decision compares what the tool said with what was really happening.

| | Real malicious activity | No malicious activity |
|---|---|---|
| Alert raised | **True positive (TP)** | **False positive (FP)** |
| No alert | **False negative (FN)** | **True negative (TN)** |

- **True positive**: the tool alerted, and the activity really was malicious. Example: an IDS alert for SQL injection on a request that really contained an injection payload.
- **False positive**: the tool alerted, but the activity was not malicious. Example: an IDS signature for "SQL injection" firing on a customer's search for "O'Brien OR Sons".
- **True negative**: no alert, and nothing malicious happened. Normal traffic correctly ignored.
- **False negative**: no alert, but malicious activity happened. The most dangerous outcome, because nobody knows. Example: a new exploit with no signature.

### Benign events

A **benign** event is one where the detection was technically correct (the pattern really occurred) but the activity is **not harmful or is authorized**. Examples:

- The vulnerability scanning team runs its weekly scan, and the IDS correctly alerts on scanning.
- A penetration tester runs an approved exploit.
- An administrator legitimately uses a remote administration tool that a rule flags.

Benign events are not false positives: the rule did its job. They need a different fix: documented exceptions, suppression for known scanners during their windows, or tagging.

### Impact versus no impact

Separately from whether an alert is true, an analyst decides whether the activity **had impact**:

- **Impact**: the attack succeeded or affected the system. Example: the SQL injection returned data; the exploit ran code; the malware executed.
- **No impact**: the attack was real but did not succeed or could not apply. Examples: an exploit for Apache sent to an IIS server; an attack blocked by an IPS; an exploit for a vulnerability already patched; a request that returned an error.

Many true positive alerts on internet-facing systems are attacks with no impact. That is not noise: it shows the attacks are happening and the defenses held. But they need little analyst time, which is why context (asset inventory, patch level, response codes) is used to auto-close them.

### How to judge impact

- Check the **response**: HTTP status and size, whether the server returned data.
- Check the **target**: is it vulnerable (software, version, patch level)?
- Check the **host**: did EDR see new processes, files or connections after the alert?
- Check **follow-on activity**: C2, lateral movement, unusual logons.

### Why the outcomes matter

- **False positives** waste analyst time and cause **alert fatigue**, which leads to real alerts being ignored. Fix by tuning rules.
- **False negatives** are missed attacks. Reduce them with layered detection, threat hunting and new rules.
- Tuning trades one against the other: making a rule stricter reduces false positives but can increase false negatives.

### Measuring detection quality

Teams track the share of false positives per rule over time. A rule whose alerts are almost all false positives is a candidate for rewriting or retirement; a rule that has never fired may be broken, or may target an attack that has never happened. Test rules with known-bad samples or attack simulations, so you know they still fire after changes.

## How it works in practice

The senior analyst samples the month's alerts.

```text
Monthly alert review (18,000 IDS alerts)

Sample classification (500 alerts reviewed in detail, extrapolated)
  True positive, no impact   61%  (internet scans and exploits against non-vulnerable or patched targets)
  True positive, impact       0.4% (2 confirmed incidents: webshell upload, credential stuffing success)
  Benign                     18%  (internal vulnerability scanner, approved pentest week)
  False positive             20%  (signature matching normal application traffic)
  Unknown / needs data        0.6%

Examples
  TP no impact : "Apache Struts RCE attempt" against 10.1.5.20 -> server runs IIS, HTTP 404 returned
  TP impact    : "Webshell upload" to /uploads/ -> HTTP 200, file later requested, EDR shows w3wp.exe -> cmd.exe
  Benign       : "Nmap SYN scan" from 10.9.0.15 (scanner) on Tuesday 02:00 to 04:00 window
  FP           : "SQL injection" on /search?q=O'Brien%20OR%20Sons -> normal customer search
  FN (found by hunt): credential stuffing on mobile API, no IDS rule for API logons
```

### What the review tells the CISO

The IDS is not 97% noise. About 61% of alerts were real attacks that had no impact, 18% were authorized activity, and 20% were genuine false positives worth tuning. Two alerts were real incidents with impact; without the IDS, both would have gone unseen. And one attack was missed entirely, which argues for more detection, not less.

### Tuning plan

```text
1. Suppress scanner IP 10.9.0.15 during its scheduled window (benign)
2. Auto-close exploit alerts where target software does not match (asset inventory) -> TP no impact
3. Rewrite SQLi rule for /search to require SQL keywords plus syntax, not quote + OR alone (FP)
4. New SIEM rule: many failed API logons then success from same source (covers the FN)
```

## Common pitfalls

- **Calling benign events false positives.** The detection was correct; handle them with exceptions.
- **Treating "no impact" as "false positive".** The attack was real; it just did not succeed.
- **Over-tuning.** Suppressing rules to cut noise can create false negatives.
- **Ignoring false negatives.** They are found only by hunting, reviews and incidents; look for them.
- **Judging impact from the alert alone.** Check response codes, host data and follow-on activity.

## Exam focus

- Classify alerts as true positive, false positive, true negative or false negative.
- Identify benign events and how they differ from false positives.
- Decide whether an event had impact, using target, response and host evidence.
- Explain the tuning trade-off between false positives and false negatives.

## Summary

- True positives and true negatives are correct; false positives and false negatives are errors.
- False negatives are the most dangerous because nobody sees them.
- Benign events are correct detections of authorized or harmless activity.
- Impact depends on whether the attack succeeded against a vulnerable target.
- Use classifications to tune rules and to find gaps in detection.
