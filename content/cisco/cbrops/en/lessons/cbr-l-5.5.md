---
id: cbr-l-5.5
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.5]
lang: en
title: "Stakeholders in incident response, including CMMC context"
summary: "Who takes part in or must be informed during incident response, inside and outside the organization (management, legal, HR, communications, IT, business owners, law enforcement, regulators, customers, suppliers, insurers), and how the CMMC program shapes reporting duties for US defense contractors."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-25
    expect: ["incident response"]
  - url: https://www.first.org/standards/frameworks/csirts/csirt_services_framework_v2.1
    title: "CSIRT Services Framework v2.1 (FIRST)"
    checked: 2026-11-25
    expect: ["csirt"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An engineering firm that designs parts for a defense contractor finds that an attacker has accessed a project share holding technical drawings. Within an hour, five different people ask the SOC manager for updates: the CEO, the general counsel, the head of HR (because a staff account was used), the communications director and the customer's security contact. The SOC manager also has to decide whether the FBI, the Department of Defense or the cyber insurer must be told, and how quickly. The incident response plan has a stakeholder section, and this incident tests it.

## What you need to know

### Why stakeholders matter

Technical work alone does not resolve an incident. Decisions about shutting down systems, paying for outside help, telling customers and dealing with staff all require people outside the SOC. NIST SP 800-61 Rev. 3 stresses that incident response involves many roles across the organization, from leadership to legal and communications, and that these roles should be defined before an incident.

### Internal stakeholders

- **Senior management and the board.** Approve major decisions such as taking a service offline, engaging outside firms, and public statements. Receive regular, concise updates.
- **The CISO and the incident response team.** Lead and coordinate the technical response.
- **IT operations and system owners.** Implement containment and recovery on the systems they run.
- **Legal counsel.** Advises on notification duties, contracts, evidence handling and privilege. Often directs the investigation when litigation is possible.
- **Human resources.** Involved when an employee is a suspect, a victim, or when staff data is affected.
- **Public relations and communications.** Prepare internal and external messages and handle media.
- **Business unit leaders.** Explain business impact and accept downtime procedures.
- **Physical security and facilities.** Support when physical access or devices are involved.
- **Privacy or data protection officer.** Assesses personal data impact and regulatory notices.

### External stakeholders

- **Law enforcement.** For crimes such as extortion or theft. Contact is usually made by legal or management, following the plan.
- **Regulators and government agencies.** Many sectors have mandatory reporting with deadlines.
- **Customers and partners.** May have contractual rights to be told, especially when their data is involved.
- **Suppliers and service providers.** The cloud provider, ISP or software vendor may need to help or may be the source.
- **Cyber insurers.** Policies often require prompt notice and use of approved response firms.
- **Coordination centers and peers.** National CSIRTs, sector ISACs and FIRST members share information and help.
- **Media.** Only through communications staff.

The FIRST CSIRT Services Framework describes the services a CSIRT can offer, including incident coordination with these parties, and helps organizations define what their team does and with whom.

### CMMC and defense contractors

The Cybersecurity Maturity Model Certification (CMMC) program of the US Department of Defense requires contractors that handle Federal Contract Information or Controlled Unclassified Information (CUI) to meet set security requirements, largely drawn from NIST SP 800-171, and to be assessed. Defense contractors also have a contractual duty under DFARS clause 252.204-7012 to report cyber incidents affecting covered defense information to the Department of Defense within 72 hours of discovery, to preserve images of affected systems for 90 days, and to provide malware samples when found. For the SOC this means the plan must name who reports to the DoD, how, and how evidence is preserved. CMMC assessments check that incident response capability exists, is tested and covers reporting.

### Communication rules

The plan should say who speaks to whom. Typical rules: technical details go to the IR team and IT; business impact and options go to management; external statements go only through communications and legal. All contact with external parties is logged in the incident record. Information is shared on a need-to-know basis, because leaks can tip off an attacker or create legal risk.

### Information sharing groups

Many sectors run information sharing and analysis centers (ISACs), such as those for finance, health and energy. Members share indicators, attack reports and advice, often under the Traffic Light Protocol, whose labels (TLP:RED, TLP:AMBER, TLP:GREEN, TLP:CLEAR) say how widely a piece of information may be passed on. An incident response plan should say which groups the organization belongs to, who may share with them, and how shared information is approved, so that useful indicators reach peers quickly without exposing confidential details or legal positions.

### Stakeholders change during the incident

The stakeholder list is not fixed. A phishing case may start with only the SOC and IT, then grow to include HR when an employee is involved, legal when personal data is found, and the regulator when the notification threshold is met. The IR lead reviews the list at each update and records why each new party was brought in.

## How it works in practice

### The firm's stakeholder matrix

```text
Stakeholder           Role in this incident                        Owner of contact
CEO / board           approve outside DFIR firm, customer notice     CISO
General counsel       privilege, DFARS reporting, insurer notice     CISO
HR                    staff account used; interview with legal       IR lead
Communications        holding statement, staff message               General counsel
IT operations         isolate share, reset accounts                  IR lead
Customer (prime)      contractual notice, coordinate DoD report      General counsel
DoD (DIBNet portal)   DFARS 7012 report within 72 h                  General counsel + CISO
Cyber insurer         notice, approved DFIR firm                      General counsel
FBI                   extortion note found? not yet; decision noted   General counsel
```

### Keeping updates under control

The SOC manager sets a rhythm: a 15-minute call for leadership at 09:00 and 16:00, a written update in the incident channel every two hours, and direct calls only for decisions. The five people who asked for updates are told when and where they will get them. That frees the technical team to work. Legal starts the DFARS report within the first day, and the IR team preserves images of the affected server for at least 90 days, as the clause requires.

## Common pitfalls

- **Telling everyone everything.** Share by need-to-know; route external contact through legal and communications.
- **Forgetting the insurer.** Late notice can void coverage.
- **Missing contractual deadlines.** DFARS 7012 sets 72 hours for defense contractors.
- **No contact list.** Build and test it before the incident.
- **Ad hoc updates.** A fixed update rhythm reduces interruptions.

## Exam focus

- List internal stakeholders: management, legal, HR, communications, IT, business owners, physical security.
- List external stakeholders: law enforcement, regulators, customers, suppliers, insurers, CSIRTs and ISACs, media.
- Know that CMMC applies to US defense contractors handling FCI and CUI and builds on SP 800-171.
- Recognize that external communication goes through designated people.

## Summary

- Incident response needs many roles beyond the SOC.
- Define stakeholders, owners of contact and update rhythm in the plan.
- Legal and communications control external messages.
- Defense contractors face CMMC requirements and 72-hour DFARS reporting.
- Log every external contact in the incident record.
