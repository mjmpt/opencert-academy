---
id: sp8-l-2.4
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.4]
lang: en
title: "\"Vulnerability types and attack surfaces: from unpatched systems to shadow IT and LLMs\""
summary: "The weaknesses attackers look for in systems, code, credentials, devices, cloud storage and new AI services."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top Ten"
    checked: 2026-11-24
    expect: ["Top 10"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-24
    expect: ["patch"]
  - url: https://genai.owasp.org/llm-top-10/
    title: "OWASP Top 10 for LLM Applications"
    checked: 2026-11-24
    expect: ["Prompt Injection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A university IT department runs its first full attack surface review after a phishing incident. The findings pile up quickly. The student portal has a search box that returns database errors when you type a single quote. Two lab servers run hypervisor versions with a published escape flaw. A storage bucket with research data is readable by anyone with the link. Several professors use an AI chatbot service the university never approved, and paste student records into it. A batch of building controllers is past end of life. The IT director asks the security team to sort the list by type, so each group knows which problems are theirs and how to fix them.

## What you need to know

### Why types matter

Grouping vulnerabilities by type helps you assign owners and pick fixes. Developers fix code flaws. System administrators patch operating systems. Cloud teams fix permissions. Procurement replaces end-of-life hardware. A single list sorted only by score hides these patterns.

### Application vulnerabilities

- **Memory injection**: an attacker places code into the memory of a running process and makes it execute.
- **Buffer overflow**: a program writes more data into a buffer than it holds, overwriting nearby memory. It can crash the program or let an attacker run code.
- **Race condition**: the result depends on timing. A **time-of-check to time-of-use (TOCTOU)** flaw checks a condition, such as a file permission, and then uses the resource a moment later, after an attacker has changed it.
- **Malicious update**: an update channel is abused to ship malware, often through a compromised vendor.

### Web-based vulnerabilities

The OWASP Top Ten lists the most critical web application security risks and is a common starting point for developers.

- **SQL injection (SQLi)**: user input becomes part of a database query. A single quote that causes a database error, as on the student portal, is a classic sign. Fix with parameterized queries.
- **Cross-site scripting (XSS)**: user input is sent back to other users' browsers as script. Fix with output encoding and a content security policy.

### Operating system and hardware

- **OS vulnerabilities**: missing patches, weak default settings and unneeded services. NIST SP 800-40 treats patching as routine preventive maintenance that needs a planned, repeatable process.
- **Firmware**: code inside devices such as BIOS, network cards and controllers. It is often forgotten in patch cycles.
- **End-of-life and legacy hardware**: no more vendor fixes. Replace, isolate or add compensating controls.

### Virtualization and cloud

- **VM escape**: code inside a virtual machine breaks out to the hypervisor and can reach other VMs on the same host.
- **Resource reuse**: memory or storage given to a new tenant still holds data from the last one.
- **Cloud-specific**: misconfigured storage, overly broad identity permissions, exposed management keys and public snapshots. Most cloud breaches come from configuration, not from flaws in the provider's platform.

### Supply chain, crypto and misconfiguration

- **Supply chain**: weaknesses in a service provider, hardware provider or software provider, including vulnerable open source libraries in your code.
- **Cryptographic**: weak algorithms, short keys, expired certificates or poor key storage.
- **Misconfiguration**: default settings left in place, open admin consoles, permissive firewall rules. Often the cheapest to fix and the most common.

### Mobile devices

- **Side loading**: installing apps from outside the official store, which skips the store's review.
- **Jailbreaking or rooting**: removing the operating system's protections, which breaks the security model and often blocks updates.

### Zero-day

A flaw exploited before a fix exists. Detection and compensating controls are the only immediate defense.

### Shadow IT and AI services

Unapproved services expand the attack surface without anyone measuring it. Large language model (LLM) services add their own risks. The OWASP Top 10 for LLM Applications lists prompt injection first, along with sensitive information disclosure and excessive agency. Staff pasting student records into an unapproved chatbot is a data disclosure risk, whatever the tool's own security.

### Types compared

| Type | Example | Owner | Typical fix |
|---|---|---|---|
| Web application | SQL injection in search box | Developers | Parameterized queries, WAF meanwhile |
| Virtualization | Hypervisor escape flaw | Server team | Patch host, limit who can create VMs |
| Cloud | Public storage bucket | Cloud team | Block public access, review policies |
| Hardware | End-of-life controllers | Facilities, procurement | Replace, isolate on own segment |
| Shadow IT / AI | Unapproved chatbot with student data | Governance, IT | Approved tool, policy, DLP |
| Mobile | Rooted phones on campus Wi-Fi | Endpoint team | MDM compliance checks |

## How it works in practice

The security team turns the findings into tickets per owner.

```text
Ticket   Type            Finding                            Action                    Due
-------  --------------  ---------------------------------  ------------------------  ------
SEC-301  Web (SQLi)      ' in portal search -> DB error     Parameterized query fix;  7 days
                                                            WAF rule now
SEC-302  Virtualization  Lab hypervisors, escape advisory   Patch in Thursday window  3 days
SEC-303  Cloud           research-data bucket public link   Remove public access now  today
SEC-304  Hardware        14 building controllers EOL        Isolate VLAN; budget      90 days
                                                            replacement
SEC-305  Shadow IT / AI  Records pasted into chatbot        Block upload of records;  30 days
                                                            offer approved tool
```

### Confirming the SQL injection safely

A developer reproduces the error in the test copy of the portal, not in production. The code builds the query by joining strings:

```text
query = "SELECT * FROM courses WHERE name LIKE '%" + term + "%'"
```

The fix uses a parameter, so the input is always treated as data:

```text
query = "SELECT * FROM courses WHERE name LIKE ?"
params = ["%" + term + "%"]
```

### Fixing the bucket first

The public bucket goes first, even though it has no CVE. It is a direct exposure of data, it is easy to fix, and anyone with the link can read it today.

## Common pitfalls

- **Counting only CVEs.** Misconfigurations and shadow IT have no CVE but cause many breaches.
- **Patching the OS and forgetting firmware.** Controllers, BIOS and network cards need updates too.
- **Escaping input instead of using parameters.** Parameterized queries are the reliable fix for SQL injection.
- **Leaving end-of-life systems on the main network.** If you cannot replace them yet, isolate them.
- **Banning AI tools without offering an approved option.** Staff keep using the unapproved one. Give a safe alternative and a clear policy.

## Exam focus

- Identify a vulnerability type from symptoms: buffer overflow, race condition, SQLi, XSS, VM escape, side loading.
- Explain why misconfiguration and cloud permissions are common causes of breaches.
- Recognize supply chain and end-of-life risks and the compensating controls for them.
- Describe how shadow IT and LLM services grow the attack surface.

## Summary

- Vulnerabilities fall into types: application, web, OS, hardware, virtualization, cloud, supply chain, crypto, misconfiguration and mobile.
- Each type has a natural owner and a typical fix.
- SQL injection is fixed with parameterized queries. XSS with output encoding.
- VM escape and resource reuse are virtualization risks.
- End-of-life systems need replacement or isolation.
- Shadow IT and AI services add attack surface that security must see and govern.
