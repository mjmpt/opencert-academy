---
id: cbr-l-4.10
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.10]
lang: en
title: "Basic regular expressions for analysts"
summary: "The building blocks of regular expressions (literals, character classes, anchors, quantifiers, groups and alternation), worked examples for IP addresses, user names and URLs in logs, and how to test patterns before using them in a SIEM search or detection rule."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/dotnet/standard/base-types/regular-expression-language-quick-reference
    title: "Regular Expression Language, Quick Reference (Microsoft Learn)"
    checked: 2026-11-25
    expect: ["regular expression"]
  - url: https://www.cisco.com/c/en/us/td/docs/ios/ios_xe/fundamentals/configuration/guide/2_xe/cf_xe_book/cf_cli-basics_xe.pdf
    title: "Using the Cisco IOS XE Command-Line Interface (Cisco)"
    checked: 2026-12-12
    expect: ["Understanding Regular Expressions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SOC at a university receives a report from the identity team: someone is trying passwords against the VPN portal, and the attempts come from many different IP addresses. The VPN appliance sends plain text logs to the SIEM, but the SIEM has no parser for this new appliance yet. The analyst must pull the user names and source IPs out of 600,000 raw log lines, count failures per user, and then write a detection rule that fires on future attacks. The only tool that works on the raw text is a regular expression.
:::

## What you need to know

### What a regular expression is

A regular expression (regex) is a pattern that describes a set of strings. Search tools, SIEM query languages, IDS signatures, grep and most programming languages accept regex. The syntax differs a little between engines, but the core is the same everywhere, and the CyberOps exam expects you to read and write simple patterns.

### Literals and special characters

Most characters match themselves: the pattern `failed` matches the text "failed". A few characters have special meaning and must be escaped with a backslash to match literally: `. ^ $ * + ? ( ) [ ] { } | \`. For example, `10\.0\.0\.1` matches the address, while `10.0.0.1` would also match "10a0b0c1" because the dot means any character.

### Character classes

- `.` matches any single character except a newline.
- `[abc]` matches one of a, b or c; `[a-z]` matches any lowercase letter; `[^0-9]` matches anything that is not a digit.
- `\d` matches a digit, `\w` a word character (letter, digit or underscore), `\s` a whitespace character. The capitals `\D`, `\W` and `\S` mean the opposite.

### Anchors

- `^` matches the start of a line and `$` the end.
- `\b` matches a word boundary, so `\badmin\b` matches "admin" but not "sysadmin".

### Quantifiers

- `*` means zero or more, `+` one or more, `?` zero or one.
- `{3}` means exactly three, `{1,3}` between one and three, `{2,}` two or more.
- Quantifiers are greedy by default: they match as much as possible. Adding `?` makes them lazy: `.*?` matches as little as possible. This matters when a line contains several quoted strings.

### Groups and alternation

- Parentheses group parts of a pattern and capture what they match, so a tool can extract it: `user=(\w+)` captures the user name.
- Named groups such as `(?<user>\w+)` make the extracted field easier to use in a SIEM.
- The pipe means "or": `(GET|POST)` matches either method.

### Common patterns for analysts

```text
IPv4 address (loose):   \b\d{1,3}(\.\d{1,3}){3}\b
Email address (loose):  [\w.+]+@[\w.]+\.[a-z]{2,}
MD5 hash:               \b[a-fA-F0-9]{32}\b
SHA-256 hash:           \b[a-fA-F0-9]{64}\b
Windows event ID 4625:  EventID[=:]\s*4625\b
URL with IP host:       https?://\d{1,3}(\.\d{1,3}){3}
```

The IPv4 pattern is "loose" because it also matches 999.1.1.1. For hunting this is usually fine; for validation, use a stricter pattern or a parser.

### Testing and performance

Always test a pattern on a sample of real lines, including lines that should not match. Online testers and the SIEM's own preview help. Badly written patterns, especially nested quantifiers such as `(a+)+`, can take a very long time on certain input (catastrophic backtracking), which slows searches or even stalls a log pipeline. Keep patterns specific, anchor them where possible and avoid leading `.*`.

### Reading a pattern step by step

When you meet an unfamiliar regex in a detection rule, read it left to right and say each part aloud. Take `^\S+\s+sshd\[\d+\]: Failed password for (invalid user )?(\w+) from (\S+)`:

- `^` start of the line.
- `\S+\s+` one or more non-space characters (the host name) followed by spaces.
- `sshd\[\d+\]:` the literal text "sshd", a bracket, digits for the process ID, a closing bracket and a colon.
- `Failed password for ` literal text.
- `(invalid user )?` an optional group, present when the user does not exist.
- `(\w+)` captures the user name.
- ` from (\S+)` captures the source address.

Read this way, the rule clearly extracts the user and source from failed SSH logins, including attempts on users that do not exist, which are a strong sign of guessing.

### Regex in IDS signatures

IDS engines such as Snort use regex through the `pcre` option to match payload content that a plain string match cannot describe. Because regex is expensive, rules normally use a fast literal `content` match first and apply the regex only to packets that already matched. Analysts reading such a rule should look at both parts: the content match says where the rule triggers, and the regex shows the exact pattern that makes it fire.

## How it works in practice

### Extracting the VPN fields

A sample raw line:

```text
Nov 25 14:02:11 vpn01 sslvpn[2231]: auth result=FAIL user=m.alvarez src=203.0.113.45 realm=staff
```

The analyst writes a pattern with named groups:

```text
auth result=(?<result>FAIL|OK) user=(?<user>[\w.]+) src=(?<src>\d{1,3}(\.\d{1,3}){3})
```

Run in the SIEM over 24 hours, it extracts three fields from every authentication line. A count of failures by user shows 412 user names with between 3 and 6 failures each, from 1,900 distinct source IPs. Few failures per user from many IPs is password spraying, designed to stay under lockout thresholds.

### Turning it into a detection

The analyst saves the pattern as a field extraction and builds a rule: more than 50 distinct user names with result FAIL from more than 20 distinct source IPs in 10 minutes. The rule is tested against the attack window (it fires) and against a normal week (it does not). The analyst also adds the extraction to the parser request for the SIEM team, since a proper parser will be faster than regex on every search.

### Keep a regression sample
Give the parser owner one matching line and two near misses. Include a line that says ERROR later in the message and another that starts with a timestamp in a different format. Agree on the expected classification before updating the reporting rule. Compare matched line numbers as well as counts. Two versions can return the same total while selecting different incidents.

:::predict The approved log pattern must match a date followed by a space and the literal text ERROR; the sample `2026-11-24 ERROR disk full` should match, while `2026-11-24 INFO disk full` should not. What pattern should the analyst choose?
Use an anchored pattern such as `^[0-9]{4}-[0-9]{2}-[0-9]{2} ERROR`; it matches the date and required level without matching the INFO line.
:::

:::warning Common pitfalls
- **Forgetting to escape dots.** `.` matches any character, not only a dot.
- **Greedy matches.** `".*"` can swallow everything between the first and last quote on a line.
- **No anchors.** Unanchored patterns match inside longer strings you did not intend.
- **Testing only on positives.** Check lines that should not match.
- **Slow patterns.** Nested quantifiers and leading `.*` hurt performance.
:::

:::exam-lens Exam focus
- Read and write patterns with character classes, anchors, quantifiers and groups.
- Know `\d`, `\w`, `\s`, `.`, `^`, `$`, `*`, `+`, `?`, `{n,m}` and `|`.
- Recognize patterns for IP addresses, hashes and email addresses.
- Explain why escaping and anchoring matter in log searches.
:::

## Summary

- Regex describes text patterns and works in most security tools.
- Classes, anchors and quantifiers are the core building blocks.
- Groups capture fields so you can count and correlate them.
- Test patterns on real samples, including lines that should not match.
- Turn tested extractions into parsers and detection rules.
