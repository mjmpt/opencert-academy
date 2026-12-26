---
id: cysa-l-1.3b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.3]
lang: en
title: "Analysis techniques: queries, regular expressions, scripting and file analysis"
summary: "Practical command-line and SIEM skills for sorting logs, extracting indicators, decoding data and checking files."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
    title: "SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)"
    checked: 2026-11-23
    expect: ["log management"]
  - url: https://csrc.nist.gov/glossary/term/security_orchestration_automation_and_response
    title: "Security orchestration, automation and response (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["orchestration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A web server's access log is 3 GB. Someone says the server was probed from a single address for two days, and wants the list of every URL that returned a 200 to that address, sorted by size, in the next hour. The SIEM only retains seven days and the export is flat text. You can open the file in an editor and scroll, or you can spend five minutes with `grep`, `awk`, `sort` and a regular expression. Analysts who can write small queries and scripts turn hours into minutes and can repeat the work on the next incident.
:::

## What you need to know

### Searching and filtering text

The basic Linux toolbox is worth knowing because it works on any exported log:

- `grep` filters lines by pattern. Useful flags: `-i` ignore case, `-v` invert, `-E` extended regular expressions, `-c` count, `-o` print only the match.
- `awk` splits lines into fields. `awk '{print $1}'` prints the first field.
- `sort | uniq -c | sort -nr` counts and ranks values: the standard "top talkers" pattern.
- `cut`, `sed`, `tr`, `head`, `tail` and `wc -l` fill in the gaps.
- `jq` parses JSON, now the format of most cloud and EDR logs.

On Windows, PowerShell gives the same power with objects: `Select-String`, `Where-Object`, `Group-Object`, `ConvertFrom-Json`, `Get-WinEvent`.

### Regular expressions

A regular expression (regex) describes a text pattern. A few elements cover most analyst work:

| Pattern | Meaning |
| --- | --- |
| `.` | Any one character |
| `\d` | A digit |
| `+` | One or more of the previous |
| `*` | Zero or more |
| `{n,m}` | Between n and m repeats |
| `[a-z0-9]` | One character from the set |
| `^` and `$` | Start and end of line |
| `\|` | Alternation |
| `( )` | Grouping and capture |

An IPv4-looking pattern: `\b(?:\d{1,3}\.){3}\d{1,3}\b`. It matches 999.999.999.999 too, so it finds candidates, not valid addresses. Remember that regex dialects differ slightly between `grep -E`, `grep -P`, PCRE in a SIEM and .NET in PowerShell.

### SIEM query languages

Each platform has its own: Splunk SPL, Microsoft KQL, Elastic KQL and EQL, Sigma as a vendor-neutral rule format. The ideas repeat: filter by time and source, extract fields, aggregate (`stats`, `summarize`, `count by`), sort and threshold. Learn the shape once, then translate.

### Decoding and file analysis

- **Hashes.** `sha256sum file` identifies a file regardless of its name. Use hashes to search the fleet and to check threat intelligence.
- **Encodings.** Base64, hex, URL encoding and XOR are common obfuscation layers. `base64 -d`, `xxd -r` and online decoders reverse them. Remember that PowerShell encoded commands are UTF-16LE Base64.
- **File type checks.** `file` reports the real type regardless of extension. A `.pdf` that `file` calls an executable is a red flag.
- **Strings.** `strings -n 8 sample.bin` prints readable text such as URLs, commands and registry paths.
- **Metadata.** `exiftool` reads author, creation time and software for documents and images.

### Scripting for repeatability

Wrap the steps you do often into a script (Python, PowerShell, Bash) and keep it in version control. A small enrichment script that takes a list of IPs and returns reverse DNS, ASN and a reputation flag saves you from copying values into web pages. Scripts also document your method, which matters when someone asks how you reached a result. Handle secrets properly: API keys belong in a vault or environment variable, not in the script.

## How it works in practice

**Task:** from `access.log` list the URLs requested by 198.51.100.9 that returned 200, largest first. The Apache combined format has the client IP in field 1, the status in field 9 and the bytes in field 10.

```text
$ grep '^198.51.100.9 ' access.log | awk '$9 == 200 {print $10, $7}' | sort -nr | head -5
8423917 /search?q=widgets'%20OR%201=1--
912004 /export?format=csv&id=44
73122 /admin/login.php
41200 /static/app.js
2210 /robots.txt
```

The largest response is the injection URL. The export endpoint is second. The task took one line.

**Rank source addresses by failed logons** from a Linux auth log:

```text
$ grep 'Failed password' /var/log/auth.log | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' | sort | uniq -c | sort -nr | head
   1842 203.0.113.19
     57 198.51.100.200
      4 192.0.2.8
```

One source dominates, a brute-force attempt. Then check whether it later succeeded:

```text
$ grep 'Accepted' /var/log/auth.log | grep 203.0.113.19
```

An empty result is good news. A line there changes the incident severity.

**Parse JSON cloud logs.** CloudTrail-style events with `jq`:

```text
$ jq -r '.Records[] | select(.eventName=="CreateAccessKey") | [.eventTime,.userIdentity.arn,.sourceIPAddress] | @tsv' trail.json
2026-11-23T03:12:09Z  arn:aws:iam::123456789012:user/backup-svc  203.0.113.88
```

An access key created for a service account from an unfamiliar IP at 03:12 is worth escalating.

**A SIEM query** that measures encoded PowerShell use per host (KQL-style):

```text
DeviceProcessEvents
| where FileName =~ "powershell.exe" and ProcessCommandLine has_any ("-enc", "-EncodedCommand")
| summarize runs=count(), first=min(Timestamp), last=max(Timestamp) by DeviceName, InitiatingProcessFileName
| order by runs desc
```

**A small Python helper** that extracts and defangs indicators from a text report:

```text
import re, sys
text = sys.stdin.read()
ips = sorted(set(re.findall(r'\b(?:\d{1,3}\.){3}\d{1,3}\b', text)))
for ip in ips:
    print(ip.replace('.', '[.]'))
```

Defanging (`203[.]0[.]113[.]50`, `hxxp://`) prevents accidental clicks when you paste indicators into tickets.

## Choosing a technique

| Need | Technique | Watch out for |
| --- | --- | --- |
| Quick look at an exported file | grep, awk, sort | Quoting, locale, field positions differ by log format |
| Repeated hunt in the SIEM | Saved query or detection rule | Performance on wide time ranges |
| Pull fields from JSON | jq or ConvertFrom-Json | Nested arrays |
| Identify a file | hash, `file`, strings | Packed or encrypted samples |
| Decode obfuscation | base64, hex, regex | Multiple layers, wrong character set |
| Repeat over many items | Script | Secrets, rate limits, error handling |

:::predict Evidence: a Linux auth log contains 1,842 failed password records for one source, but a separate search finds no accepted login from that source. What can the analyst conclude and what is the next check?
The records support a concentrated failed-login pattern, not a successful compromise. Confirm the time range and log coverage, then check other authentication sources and related accounts for a success or follow-on activity. Preserve the query and its scope so another analyst can reproduce the result.
:::
```oca-lab
{
  "id": "cysa-13b-auth-log-review",
  "type": "branch",
  "title": "Review a failed login pattern",
  "start": "failures",
  "nodes": {
    "failures": {
      "prompt": "A log query finds many failed password records from one source. What should the analyst do before describing the event?",
      "choices": [
        {
          "label": "Confirm the log format, time range, and collection coverage, then preserve the query and counts.",
          "verdict": "best",
          "outcome": "The failure pattern is documented with its evidence scope.",
          "explain": "Field assumptions and missing intervals can change what a count means.",
          "next": "success"
        },
        {
          "label": "Call it a confirmed account compromise based only on the failed records.",
          "verdict": "avoid",
          "outcome": "The report overstates what the evidence establishes.",
          "explain": "Failed authentication does not demonstrate a successful login."
        }
      ]
    },
    "success": {
      "prompt": "The failure query is validated and no accepted login appears in that file. What is the best next check?",
      "choices": [
        {
          "label": "Check other authentication sources and related account activity for the same period.",
          "verdict": "best",
          "outcome": "The analyst can report whether additional evidence supports access and identify source gaps.",
          "explain": "One file may not contain every authentication path or follow-on event."
        },
        {
          "label": "Treat the empty result as proof that no login succeeded anywhere.",
          "verdict": "avoid",
          "outcome": "The conclusion exceeds the search coverage.",
          "explain": "An empty result applies only to the searched source and time range."
        }
      ]
    }
  }
}
```

### Worked example: making a log query reviewable

An incident lead asks whether a burst of failed logons came before an account's successful access. Before filtering, copy the original log to the approved analysis location and record its hash. Confirm the source's timestamp format, time zone, and fields by inspecting representative lines. Run a narrow query for the account and incident window, then save the command and output. Search for both failure and success events, because counting failures alone cannot answer whether access followed. If the source rotates during the window, locate the adjacent files and check collection status. Compare the source address with other accounts only when that comparison is within the approved investigation scope. A large count from one address may reflect an automated service or a user error, so include nearby successful events and account context. Report the exact source, dates, query criteria, and whether relevant logs were unavailable. This lets a second analyst reproduce the result and prevents an empty search from being presented as proof that access did not happen.

:::warning Common pitfalls
- **Assuming field positions.** Confirm the log format before using `$9` or `$10`. Custom log formats shift fields.
- **Over-greedy regular expressions.** A pattern that matches too much floods you with false matches. Test on a small sample and anchor where possible.
- **Running samples to see what happens.** Use `strings`, `file` and a sandbox, never a double click on a workstation.
- **Pasting live indicators.** Defang URLs and IPs in tickets and chats.
- **Editing the only copy of evidence.** Work on a copy and record the hash of the original.
- **Leaving credentials in scripts.** Rotate any key that ever touched a shared repository.
:::

:::exam-lens Exam focus
- Read a short command or query and say what it returns.
- Pick the right technique to extract, count, decode or identify something from log data.
- Explain why hashes, `file` checks and strings analysis are safe first steps for unknown files.
- Recognize regex fragments for IP addresses, domains and hashes.
- Describe the value of scripting and version-controlled queries for consistent, repeatable analysis.
:::

## Summary

- A handful of text tools answer most log questions fast.
- Regex finds patterns; test it, anchor it and expect false matches.
- SIEM languages differ, but filter, extract, aggregate and sort is the shared shape.
- Hash, identify and inspect files before any execution.
- Script repeated work, keep the scripts under version control and protect any secrets in them.
