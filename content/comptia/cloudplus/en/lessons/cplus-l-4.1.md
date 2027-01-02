---
id: cplus-l-4.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.1]
lang: en
title: "From scan scope to remediation: running vulnerability management"
summary: "Separates the steps of vulnerability management, shows why a CVE identifier is not a severity score, and turns a noisy scan export into ordered work with named owners and a verification step."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "Guide for Enterprise Patch Management Planning (NIST SP 800-40 Rev. 4)"
    checked: 2027-01-02
    expect:
      - "enterprise patch management helps prevent compromises"
      - "identifying, prioritizing, acquiring, installing"
      - "preventive maintenance for technology"
  - url: https://www.cisecurity.org/controls/cis-controls-list
    title: "CIS Critical Security Controls (CIS)"
    checked: 2027-01-02
    expect:
      - "continuously assess and track vulnerabilities"
      - "develop processes and technical controls"
      - "the 18 cis critical security controls"
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems (NIST SP 800-53 Rev. 5)"
    checked: 2027-01-02
    expect:
      - "a catalog of security and privacy controls"
      - "the controls are flexible and customizable"
  - url: https://docs.aws.amazon.com/inspector/latest/user/findings-types.html
    title: "Amazon Inspector finding types (AWS)"
    checked: 2027-01-02
    expect: ["the cve system is a reference method"]
  - url: https://www.first.org/cvss/
    title: "Common Vulnerability Scoring System (FIRST)"
    checked: 2027-01-02
    expect: ["produce a numerical score reflecting its severity"]
  - url: https://access.redhat.com/security/updates/backporting
    title: "Security Backporting (Red Hat)"
    checked: 2027-01-02
    expect:
      - "backporting is common among vendors like red hat"
      - "apply the fixes to our previously released versions"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Pemberton Grain Cooperative scan backlog

Pemberton Grain Cooperative runs grain intake, weighbridge and invoicing systems on 320 cloud hosts across four accounts. A managed scanning service sends a 1,450 row export on the first Monday of each month. The operations manager forwards it to the infrastructure team with the subject "please patch" and no owner. An auditor later asks why a library flaw first reported in October is still present on 41 hosts. Patches have been installed every month. What the cooperative cannot produce is a record of which hosts were in scope, how findings were ordered, or who checked that an install worked.

:::

## Scope is a written decision, not a scanner default

Every scan answers a question somebody wrote down, whether or not it was written down. Scope names the accounts, subscriptions, networks, tags and host types a scan covers, the credential it uses, the exclusions it honors and how often it runs. The CIS Controls place continuous vulnerability management in control 7: a plan to keep assessing and tracking weaknesses across every enterprise asset, so that the time an attacker has to use one is short. Control 1 defines the estate that plan has to reach. Its list covers servers, network devices, endpoints and devices inside cloud environments, and it also asks the organization to find assets nobody manages.

That last duty is the one most programs skip. A cooperative with four accounts and a tag standard applied in two of them is scanning roughly half of what it owns. A development account opened for a proof of concept, a vendor sandbox on a shared billing code, and a container registry nobody pruned all belong to the estate. If the inventory is wrong, every later step inherits the gap, and the report still looks complete because a scanner only reports what it reached.

Three decisions turn scope into something an auditor can read:

- Which sources feed the target list: a cloud inventory export, a configuration management database, a tag query, or all three.
- Which credential each scan uses. A scan with a login reads installed package versions. A scan without one guesses from banners and open ports.
- What is excluded, why, and who accepted the exclusion. Industrial controllers, lab instruments and appliances the vendor will not patch need a named compensating control, not a silent skip.

| Scan mode | What it reads | What it catches | What it misses |
|---|---|---|---|
| Authenticated host scan | Package database and installed versions | Missing patches and vulnerable package versions | Code compiled into a custom build, logic flaws |
| Agent on the host | Continuous package and process inventory | Drift between monthly windows | Hosts where the agent stopped reporting |
| Network scan without a login | Open ports and service banners | Exposed services and old protocol versions | Almost every library flaw inside a host that looks patched |
| Image scan in a registry | Layers of a container image | Base image and dependency flaws before release | Flaws added at runtime, secrets in configuration |
| Benchmark scan | Settings against a hardening baseline | Weak configuration rather than a missing patch | Vulnerable code that has a correct configuration |

Pemberton's export came from agents on 288 of the 320 hosts. The other 32 were powered off during the window or built from an image without the agent, and neither group appeared in the report.

## A finding is an asset and a CVE, not a score

Identification turns scan output into findings a person can act on. A finding names a pair: this asset, this weakness. A CVE ID is a standardized identifier for a publicly disclosed vulnerability, and its record describes the issue and references. A record can include affected or fixed product versions. The identifier itself is not a severity score, and a CVSS base score describes severity, not the risk to this particular host.

Two consequences follow. One CVE can appear on many hosts, so a long export collapses into far fewer decisions. Red Hat documents that vendors backport security fixes to previously released package versions. Check the vendor advisory and package build rather than relying on an upstream version string alone.

```json
{
  "finding_id": "VULN-2027-0142",
  "asset": "grain-intake-07",
  "account": "prod-eu",
  "cve": "CVE-YYYY-NNNN (illustrative placeholder)",
  "package": "libtiff 4.4.0-1ubuntu3",
  "fixed_in": "4.4.0-1ubuntu4",
  "base_score": 8.8,
  "reachable_from_internet": false,
  "first_seen": "2026-10-07",
  "owner": "operations-platform"
}
```

The shape is what matters: an asset, a package, a fixed version, a score, an exposure answer, a first-seen date and an owner. Pemberton's monthly export held 1,450 rows, which came down to 610 asset and CVE pairs and 74 distinct CVE identifiers once repeat reports were merged.

## Assessment orders the work by exposure

A base score describes a flaw in isolation, under assumptions that may not match the host. The questions that set order are local: is the vulnerable code reachable, does reaching it need a login, is there a filter in front of it, what data does the host hold, is the host inside a regulated scope.

NIST SP 800-53 revision 5 is a catalog of security and privacy controls organized into families, including risk assessment, configuration management and system and information integrity. The publication describes its controls as flexible and customizable, selected through an organization-wide risk process and derived from mission needs, laws and regulations. That is the shape assessment should take: a documented decision with the reasoning attached, not a score copied into a spreadsheet.

```text
critical pairs = 12
critical pairs on hosts reachable from the internet = 5
critical pairs open longer than one monthly window = 8
of those eight, pairs on internet-reachable hosts = 5
share past one cycle = 8 / 12 = 67 percent
```

Eight of the twelve critical pairs had waited more than a full cycle, and five of those sat on hosts reachable from the internet. Exposure moved those five to the front of the queue, ahead of pairs with higher scores.

## Patch, mitigate, remove or accept with an expiry

NIST SP 800-40 revision 4 treats enterprise patch management as five activities: identify, prioritize, acquire, install and verify, applied to patches, updates and upgrades across the organization. It frames the work as preventive maintenance and a cost of doing business, and it names the argument that recurs between mission owners and security teams about whether a patch window is worth the disruption. Its recommendation is an enterprise strategy that simplifies and operationalizes the work, instead of a series of local choices.

Not every finding ends in an install. The table lists the treatments available and what each one requires before it can be called done.

| Treatment | What it changes | Evidence it needs | When it is the wrong answer |
|---|---|---|---|
| Install the fixed version | The vulnerable package | Version before and after, service restart, clean rescan | When the vendor ships no fix for that release |
| Apply a compensating control | Exposure, not the code | The rule or route that blocks the path, plus a test | When the path is inside the host, not at the edge |
| Remove the component | Presence of the vulnerable code | A build or manifest without it, and an owner's sign-off | When an application depends on the feature |
| Isolate the host | Reachability | Segment and firewall rule, with a named exception | When the host still needs the path to do its job |
| Accept and track | Nothing; records a decision | Risk owner, reason and expiry date | When the flaw is unassessed or the owner is unnamed |

Two rows leave the vulnerable code in place, which can be the right call when the path is closed and the decision has an owner and an end date. It becomes a finding that never closes when nobody tests the compensating control and the expiry date passes unnoticed, so put the expiry in the system that holds the ticket.

Remediation also needs a target. NIST does not set one for you. Pemberton's policy sets 14 days for critical, 30 for high and 90 for medium, and the monthly report measures open pairs against those bands.

## Verification is the step that fails quietly

Verification is the last activity in the patch process and the one that goes wrong without a sound. A package can install and wait for a reboot. A rebuilt image can still carry the old base layer. A fix can land on 52 of 60 hosts because 8 were powered off during the window. Pemberton's ticket closed a finding that the next scan reported again, and nobody reopened it because the ticket was already green.

Verification needs three pieces of evidence: the installed version read after the change, a rescan that no longer reports the pair, and confirmation from the owner that the service restarted with the new code. If the rescan still reports it, the finding stays open with a note explaining why.

:::exam-lens Separating the steps

Objective 4.1 asks you to place an activity in the right step. Scope comes first and decides what can be found at all. Identification produces findings: an asset and a CVE. Assessment sets order and treatment using exposure, reachability and data sensitivity. Remediation changes something, and verification proves the change. The objective names four steps; NIST SP 800-40 adds verification as the last patch activity, so verification closes remediation. The common wrong turn is reading a scan report as an assessment, or ranking by base score alone. A second is closing a finding because a patch was installed, without checking the installed version. A compensating control is remediation, not verification, and needs an expiry date.

:::

:::warning The account nobody scanned

A proof-of-concept account opened with a personal card is invisible to a scanner whose scope is a tag query, and it is usually where the oldest packages are. Add an inventory job that enumerates every account on a schedule, compare it against the scan target list, and treat a missing account as a finding of its own. Scope drift is quiet: nothing fails, nothing alerts, and the report looks better because the hardest hosts left the sample.

:::

## Closing the cycle at Pemberton

The repair fits on one page. Scope becomes a tag query over all four accounts plus a weekly inventory diff. The export is deduplicated by asset and CVE before anyone reads it, and the owner field is filled from the same tags. Assessment records exposure beside the score, so the five exposed critical pairs lead the list. Each pair gets a treatment, a named owner and a date. Verification requires a rescan before the ticket closes, and the 32 hosts without an agent become their own ticket.

Prioritization changes the order, not the count. The queue still contains 610 asset and vulnerability pairs across 74 CVE identifiers. Close a finding only after verifying the fix or documenting another approved disposition. When the auditor returns, the cooperative can show the scope statement, the exposure reasoning, the evidence for each install and the reason for each accepted risk. That is the difference between a scanner that produces rows and a program that reduces risk.
