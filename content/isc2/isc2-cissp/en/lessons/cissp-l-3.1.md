---
id: cissp-l-3.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.1]
lang: en
title: "Secure design principles in engineering processes"
summary: "Threat modeling, least privilege, defense in depth, secure defaults, fail securely, separation of duties, simplicity, zero trust, privacy by design, trust but verify, shared responsibility."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/160/v1/r1/final
    title: "SP 800-160 Vol. 1 Rev. 1, Engineering Trustworthy Secure Systems (NIST)"
    checked: 2026-11-23
    expect: ["systems security engineering"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-23
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/fail_safe
    title: "Fail safe (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["fail"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics company is designing a new customer portal and a partner API. The first architecture sketch has a single flat network, a database that the web tier reaches with a shared administrator account, secrets stored in a configuration file, and a design note that says "we will add security before go-live". The security architect is brought in at the design review. Her task is not to bolt on products but to make the design itself resistant: fewer privileges, fewer exposed parts, more independent layers and safe behavior when something breaks. She needs principles that the whole team accepts and a repeatable way to check designs against them.

## What you need to know

### Security by design

Security engineering means building security into requirements, architecture, implementation and operation. NIST SP 800-160 describes systems security engineering as a discipline that spans the entire lifecycle and aligns with systems engineering. Design choices made early determine most of a system's security, and fixing a flaw later costs far more than avoiding it.

### Core secure design principles

| Principle | Meaning | Example |
|---|---|---|
| Least privilege | Give each user, process and service only the access needed for its task and no more | The web tier uses a database account that can run only the queries it needs |
| Defense in depth | Use several independent layers so one failure does not expose everything | Network filtering, authentication, application checks, encryption, monitoring |
| Separation of duties | Split critical tasks among different people or components | Developer cannot deploy to production alone |
| Secure defaults (secure by default) | The safest setting is the starting point | New accounts have no access until granted |
| Fail secure (fail closed) and fail safe | On failure, the system denies access or protects people | A door lock fails closed for data rooms and fail safe (open) for life safety exits |
| Economy of mechanism (keep it simple) | Simple designs have fewer flaws and are easier to verify | Use one proven authentication service rather than five custom ones |
| Complete mediation | Check authorization on every access, not only the first | Server revalidates permission on every API call |
| Open design | Security does not depend on secrecy of the design, only of keys | Public algorithms with secret keys |
| Least common mechanism | Limit shared resources among users to prevent leakage | Separate tenants in the data layer |
| Psychological acceptability | Controls that users find usable get used | Single sign-on with MFA rather than ten passwords |
| Zero trust | No implicit trust by network location. Verify explicitly, use least privilege, assume breach | Every request authenticated and authorized, microsegmentation |
| Privacy by design | Embed privacy protection into the system from the start | Collect minimal data, separate identifiers |
| Shared responsibility | Provider and customer divide duties in cloud services | Provider secures hardware, customer secures configuration and data |
| Trust but verify | Rely on partners yet check their work | Audit rights, logging of supplier actions |

Defense in depth works only when layers are independent. Two controls that fail for the same cause count as one.

### Zero trust architecture

Zero trust, described in NIST SP 800-207, removes the idea of a trusted internal network. Access decisions are made per request, based on identity, device health, context and policy, by a policy decision point and enforced by a policy enforcement point. Resources are protected individually, and sessions are continuously evaluated. This suits cloud, remote work and mobile use, where a perimeter no longer exists.

### Securing the whole lifecycle

Security requirements are written with functional ones, risks are analyzed, designs are reviewed, implementations are tested against requirements and operations keep the assurance alive. The same thinking applies to hardware, firmware, software, services and processes.

### Design reviews and threat modeling

A design review checks the architecture against principles and known weaknesses. Threat modeling, covered in the risk domain, supplies the list of threats to test the design against. Reviews happen at key milestones, and findings enter the project backlog with owners.

### Resilience and diversity

Systems should continue to work in degraded form. Redundancy, graceful degradation, rate limiting and circuit breakers keep a failure from spreading. Diversity (different vendors or technologies in redundant layers) lowers the chance of a common flaw defeating both.

### Securing third-party and open source components

Choose components with active maintenance and known provenance. Track them in a software bill of materials, assess their risk and plan updates. A design that depends on a single obscure library has a hidden supply chain risk.

### Embedded and operational technology

Where physical processes are controlled, safety and availability come first. Designs separate control networks from business networks, limit remote access and use safe failure modes. Updates are harder, so long-term support and compensating controls matter.

## How it works in practice

### Reviewing the portal design

Put the sketch against the principles and record findings.

| Observation | Principle broken | Change |
|---|---|---|
| Flat network, web tier next to database | Defense in depth | Place web, application and data tiers in separate segments with filtered paths |
| Shared admin database account | Least privilege | Separate service accounts per component, read-only where possible |
| Secrets in configuration file | Secure defaults, economy of mechanism | Secrets in a managed vault, injected at runtime, rotated |
| Admin interface open to internet | Least privilege, zero trust | Reachable only through a bastion with MFA and session recording |
| Partner API trusts partner network address | Zero trust, complete mediation | Mutual TLS and per-request token with scopes |
| No behavior defined on dependency failure | Fail secure | If the authorization service is unreachable, deny and alert |
| "Add security before go-live" | Security by design | Security requirements and tests in each sprint |

### Writing security requirements

```
SR-04  Every request to the partner API must carry a token issued by the
       identity service; scope must be checked server-side on each call.
SR-09  The web tier database account must have SELECT and INSERT on
       listed tables only; no schema or admin rights.
SR-12  If the identity service is unreachable the API must return an
       error and must not fall back to cached or default access.
SR-15  Secrets must not appear in source control, images or logs; secret
       scanning must block commits that contain them.
```

Each requirement is testable. The team adds tests and traces each to design elements.

### Checking independence of layers

If the web application firewall and the application both rely on the same input validation library, a flaw in the library defeats both. Add a layer that works on a different mechanism, such as a database account with limited rights, so a failure in validation still has contained impact.

### Choosing the failure mode

For the data center door lock, fail secure (stay locked) protects data but could trap people, so an emergency release is required by safety codes. Life safety wins. Document the decision, because the exam often asks which takes priority.

## Common pitfalls

- **Security as a late add-on.** Costs rise, and some flaws cannot be fixed without redesign.
- **Counting similar layers as depth.** Layers must fail independently.
- **Confusing fail safe and fail secure.** Fail safe protects people, fail secure protects assets. Safety of people comes first.
- **Relying on obscurity.** Hidden designs are not a control.
- **Over-trusting the internal network.** Insiders and compromised hosts exist inside the perimeter.
- **Ignoring usability.** Controls that block work get bypassed.

## Exam focus

- Apply the principles by name to a described design flaw and choose the fix.
- Distinguish fail secure from fail safe and know that human life safety takes priority.
- Describe zero trust in terms of explicit verification, least privilege and assume breach.
- Recognize shared responsibility in cloud and that you stay accountable for data.
- Choose designs that put security in requirements and early reviews.

## Summary

- Secure design principles guide architecture choices from the start.
- Least privilege, defense in depth, separation of duties and secure defaults are the foundations.
- Zero trust removes implicit trust based on network location.
- Fail secure protects assets, fail safe protects people, and safety wins.
- Use design reviews and threat models to test designs against the principles.
- Write testable security requirements and trace them through the lifecycle.
