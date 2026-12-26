---
id: cissp-l-8.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-8.1]
lang: en
title: "Integrate security in the software development life cycle"
summary: "Building security into every SDLC phase and methodology (waterfall, spiral, agile, DevOps and DevSecOps), using maturity models such as CMMI and OWASP SAMM, the NIST SSDF, and secure operations, change management and integrated product teams."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "SP 800-218, Secure Software Development Framework (SSDF) (NIST)"
    checked: 2026-11-25
    expect: ["secure software development framework"]
  - url: https://owasp.org/www-project-samm/
    title: "Software Assurance Maturity Model (OWASP SAMM)"
    checked: 2026-11-25
    expect: ["samm"]
  - url: https://csrc.nist.gov/glossary/term/devsecops
    title: "DevSecOps (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["devsecops"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fintech company ships features every week through an automated pipeline. Security is a separate team that runs a penetration test twice a year. The last test found an authorization flaw that let any logged-in customer view other customers' statements. It had been in production for five months, introduced in a sprint where the team rushed a redesign. The CTO and CISO agree that twice-yearly testing cannot keep up with weekly releases. They decide to build security into the development life cycle itself, measure their maturity, and give each product team the skills and tools to catch problems before release.
:::

## What you need to know

### Why integrate security into the SDLC

Defects cost far less to fix in requirements and design than in production. Security added at the end becomes a gate that slows releases and finds problems too late. Integration means every phase has security activities, owned by the people doing the work, with security specialists as coaches and reviewers.

### Security activities by phase

| Phase | Security activities |
|---|---|
| Requirements | Security and privacy requirements, abuse cases, compliance needs, data classification |
| Design | Threat modeling, secure design principles, security architecture review |
| Implementation | Secure coding standards, peer review, static analysis, dependency checks, secrets management |
| Testing | Security test cases, dynamic testing, fuzzing, penetration testing for high-risk changes |
| Deployment | Hardened configuration, signed artifacts, secure release process |
| Operations and maintenance | Monitoring, vulnerability response, patching of components, incident handling |
| Disposal | Data retention and deletion, decommissioning of services and keys |

### Development methodologies

- **Waterfall**: sequential phases, each completed before the next. Security fits naturally at phase gates, but late discovery of flaws is costly.
- **Spiral**: iterative cycles with explicit **risk analysis** in each loop. Security risk can be reviewed every iteration.
- **Agile** (for example Scrum): short iterations and continuous feedback. Security works through security stories, acceptance criteria, a security-aware definition of done and security champions in each team.
- **DevOps**: development and operations work together with automation and continuous delivery.
- **DevSecOps**: DevOps with security integrated and automated throughout the pipeline: automated tests, policy checks and fast feedback to developers.

Prototyping and rapid application development also exist; the principle is the same: the faster the cycle, the more security must be automated and built into the team's routine.

### Maturity models

Maturity models help an organization assess where it is and plan improvement.

- **CMMI (Capability Maturity Model Integration)** describes five levels: Initial (ad hoc), Managed, Defined, Quantitatively Managed and Optimizing.
- **OWASP SAMM (Software Assurance Maturity Model)** is an open model for software security. It organizes practices into business functions such as governance, design, implementation, verification and operations, each with maturity levels, so teams can measure and improve step by step.
- **BSIMM** describes observed practices in many organizations and is used for comparison.

### The NIST Secure Software Development Framework

NIST SP 800-218, the **SSDF**, groups secure development practices into four areas: prepare the organization, protect the software, produce well-secured software, and respond to vulnerabilities. It is outcome-based, so it can be applied to any methodology, and it is often used to describe expectations for software suppliers.

### Operations, maintenance and change management

Software security continues after release. Changes to production code go through **change management**: reviewed, tested and approved, with the ability to roll back. Vulnerabilities reported after release, from testing, customers or researchers, are triaged and fixed through a defined vulnerability response process. Maintenance includes updating third-party components, which may need changes even when the application code does not.

### Integrated product teams

An **integrated product team (IPT)** brings together the disciplines needed for a product, such as developers, testers, operations, security, product owners and sometimes legal, in one team with shared goals. Security as a team member, not an outside gate, catches issues earlier and spreads knowledge. Many organizations use **security champions**: developers with extra security training who act as the first point of contact in their team.

### Security requirements and acceptance criteria

Security work is easiest to manage when it is written down in the same place as the rest of the work. A user story for a password reset feature can carry acceptance criteria such as "the reset link expires after 30 minutes", "the link works once" and "the response does not reveal whether the email exists". Testers can check each criterion, and the product owner cannot mark the story done while one fails. Abuse cases, written from the attacker's side ("as an attacker, I request resets for many accounts to find valid emails"), help teams think of the controls before the code exists. Requirements traced to tests also give auditors a clean trail from risk to control to evidence.

## How it works in practice

### The fintech's integration plan

```text
Requirements: every user story touching customer data has authorization acceptance
              criteria ("user can only see own statements")
Design:       threat model for each new feature that changes data flows; 30-minute
              session with the security champion
Code:         secure coding standard; peer review required; SAST and dependency
              scanning on every pull request; secrets scanning blocks commits with keys
Test:         automated authorization tests (user A cannot read user B's data);
              DAST on staging nightly
Release:      signed build artifacts; pipeline blocks critical findings without approval
Operate:      runtime monitoring; vulnerability response SLA; bug bounty program
Measure:      SAMM self-assessment yearly; target one level up in verification
```

### Where the original flaw would have been caught

The authorization flaw would fail the authorization acceptance criteria, the automated cross-user tests and, likely, the threat model for the redesign. Three independent checks, all before release.

:::predict The fintech release meets its schedule, but a required account-authorization test has no recorded result. Should the release be accepted?
No. The team should hold the security acceptance decision, run the defined test against the release candidate, and record the result. If the test fails, fix and retest. If it cannot be completed, the accountable risk owner must evaluate the gap and document an authorized decision before release.
:::
```oca-lab
{
  "id": "cissp-8-1-sdlc-gate",
  "type": "branch",
  "title": "Resolve an SDLC release gap",
  "start": "requirement",
  "nodes": {
    "requirement": {
      "prompt": "A fintech team is implementing customer account access. The requirement says users may see only their own accounts. What should the design review require?",
      "choices": [
        {
          "label": "Specify server-side authorization and a cross-account acceptance test",
          "verdict": "best",
          "outcome": "The design has a testable control tied to the stated requirement.",
          "explain": "A UI restriction alone cannot establish that the service enforces access decisions.",
          "next": "release"
        },
        {
          "label": "Rely on hiding other account links in the interface",
          "verdict": "avoid",
          "outcome": "The security requirement has no verified server-side enforcement.",
          "explain": "The server must authorize each account request."
        }
      ]
    },
    "release": {
      "prompt": "The release candidate is ready, but the cross-account test result is missing from the evidence. What should the release owner do?",
      "choices": [
        {
          "label": "Run the test and record the result before making the security acceptance decision",
          "verdict": "best",
          "outcome": "The release decision is based on evidence for the actual candidate.",
          "explain": "Acceptance criteria need recorded results linked to the release version."
        },
        {
          "label": "Treat the missing result as a pass because the code review was clean",
          "verdict": "avoid",
          "outcome": "A required acceptance condition remains unverified.",
          "explain": "Code review does not replace the specified test evidence."
        }
      ]
    }
  }
}
```

Security work in the SDLC is most effective when the output of one phase becomes an input to the next. A requirement such as restricting a customer to their own records should lead to a design decision, a server-side authorization control and a test case. The team should name the owner for each security requirement and define evidence for acceptance before implementation begins. During design review, the team can examine trust boundaries, data flows and failure behavior while changes are still inexpensive. During development, code review and automated checks identify deviations from the agreed design. Before release, the product owner reviews unresolved findings and confirms that any residual risk has the correct approval. After deployment, monitoring and incident reports can reveal assumptions that need revision. A maturity model can help a program find process gaps, but a maturity score does not prove that a particular release is secure. Release evidence must remain tied to the actual product, version and operating conditions.

:::warning Common pitfalls
- **Testing security only at the end.** Late findings are expensive and delay releases.
- **Adopting agile without adapting security.** Security must fit sprints through stories, criteria and automation.
- **Treating DevSecOps as a tool purchase.** It is a way of working, supported by tools.
- **Measuring maturity once and filing the result.** Use models to plan and track improvement.
- **Forgetting post-release work.** Vulnerability response and component updates are part of the SDLC.
- **Security as an external gate only.** Integrated teams and champions catch issues earlier.
:::

:::exam-lens Exam focus
- Place security activities in each SDLC phase.
- Compare waterfall, spiral, agile, DevOps and DevSecOps from a security view.
- Describe CMMI levels, OWASP SAMM and the purpose of maturity models.
- Describe the NIST SSDF practice areas.
- Explain the role of change management and integrated product teams in secure development.
:::

## Summary

- Security is cheapest and most effective when built into every SDLC phase.
- Waterfall uses phase gates; spiral analyzes risk each loop; agile and DevSecOps automate and integrate.
- CMMI, SAMM and BSIMM help measure and improve maturity.
- The NIST SSDF groups practices into prepare, protect, produce and respond.
- Change management and vulnerability response continue security after release.
- Integrated product teams and security champions make security part of daily work.
