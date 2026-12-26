---
id: sscp-l-2.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-2.2]
lang: en
title: "Internetwork trust architectures and federation"
summary: "Trust architectures decide which external identities a system will accept and under what conditions. Single sign on concentrates convenience and risk in one authenticated session. Federation lets a partner assert identity while the relying service enforces its own authorisation. Trust must be scoped, time limited and revocable, with agreed signals for incidents. Directory synchronisation and guest access need lifecycle control like any other identity path."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/b/final
    title: "NIST SP 800-63B, Digital Identity Guidelines (NIST)"
    checked: 2026-12-10
    expect: ["Digital Identity Guidelines"]
  - url: https://www.rfc-editor.org/rfc/rfc6749.txt
    title: "RFC 6749, OAuth 2.0 Authorization Framework (IETF)"
    checked: 2026-12-10
    expect: ["The OAuth 2.0 Authorization Framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturer lets a maintenance contractor sign in to a plant portal using the contractor company accounts, so plant engineers stop issuing shared passwords. Six months later the portal administrator asks what happens when a contractor employee is fired by the contractor, who revokes portal access, and whether a contractor user could reach the finance system through the same trust. This lesson explains trust architectures that answer those questions before trust is granted: federation, single sign on, scoped trust and revocation duties.
:::

## What you need to know

### Trust models between organisations

A trust architecture defines whose identity assertions a system accepts, for which services, and under what conditions. The simplest model is local accounts, where each system owns its passwords and the user list grows with every partner. Single sign on keeps local ownership but centralises sign in through one identity provider inside the organisation, so staff authenticate once and roam internal services. Federation extends that idea across organisational boundaries: the partner identity provider authenticates its own users and asserts signed claims to the relying service, which still decides what each asserted user may do. Repeat patterns include business to business portals, shared research services and government sign in schemes. Each model trades administration, risk and user friction differently. Local accounts multiply passwords and stale users. Federation avoids password sharing and centralises leaver handling at the home provider, but it makes the relying service depend on the partner authentication quality. Exam stems signal the model with clues about whose password is typed, who asserts identity, and who grants application rights. Name those roles before judging the design.

### Federation mechanics without magic

In a typical federation exchange the user visits the relying service, is redirected to the home identity provider, authenticates there, and returns with a signed assertion or token stating identity, authentication time and group claims. Protocols carrying this pattern include SAML for browser based enterprise federation and OpenID Connect built on OAuth 2.0 token flows. The relying service verifies the signature against trusted metadata, checks expiry and audience, maps claims to local roles, and applies its own authorisation rules. Trust anchors and metadata publishing decide which provider signatures are accepted, so metadata must come through protected channels and rotate on schedule. Clock skew, stale metadata and over broad claim mapping cause practical failures such as valid users rejected after a key change. Assertion lifetime should be short, with sign in freshness required for sensitive steps. Exam options often confuse authentication with authorisation. The home provider proves who signed in. The relying service alone decides what that person may touch, and both halves must be correct for access to be safe.

### Scoping, revocation and incident signals

Trust must be scoped to named services and roles, time limited, and revocable without rebuilding the relationship. A maintenance portal trust should admit contractor technicians to plant systems they service, never to finance, and claims mapping should grant the least privilege role by default. Revocation runs on two clocks: the home provider disables the contractor account when employment ends, and the relying service expires sessions and cached assertions quickly enough that stale rights die within an agreed window. Incident signals complete the design: the relying service must be able to notify the provider about suspected compromise, and the provider must be able to push or publish account disablement promptly. Contract terms should state authentication minimums, notification times and audit rights, because technical trust without obligations is hope. Guest and directory synchronisation paths deserve the same discipline, since synchronised stale accounts quietly revive trust that administrators thought they had removed. Exam answers that scope trust, bound session life and rehearse revocation beat answers that celebrate federation as automatically safe.

### Single sign on risks and controls

Single sign on improves security when it replaces password reuse with one strong authentication, and it concentrates risk in the identity provider acknowledgement. Compromise of the central account or session can reach every connected service, credential theft scales, and provider outage blocks the estate. Controls therefore harden the centre: phishing resistant MFA for administrators and sensitive actions, strict session policies, conditional access by device and location risk, and monitoring of token issuance anomalies. Break glass accounts exist for provider failure, isolated from normal joiner processes and alarmed on any use. Relying services should still enforce least privilege per application, so a valid single sign on session does not mean universal rights. Exam stems with one sign in opening many doors test whether you see both sides. Praise the removal of shared and reused passwords, then demand scoping, monitoring, revocation speed and a tested fallback. Federation across companies inherits the same logic with contracts added: trust the assertion only as far as scoping, lifetime and duties allow.

## How it works in practice

The manufacturer documents the contractor trust before extending it. The extract below shows scoped claims mapping and the revocation test used at contract review.

```text
Federation trust record, plant portal
Home provider: contractor identity provider, signed assertions via federation metadata
Accepted claims: user id, employer group contractor_tech, authentication time
Local mapping:
  contractor_tech -> portal role maintenance_view_and_ticket only
  Any other group -> no portal role, access denied and logged
  Finance systems are not federated to this provider
Session rules:
  Assertion accepted for 8 hours maximum, recent sign in required for exports
  Provider must disable leavers within 4 working hours of leaving
Revocation test result:
  Test contractor account disabled at provider, portal access failed within 1 hour
  Existing portal session ended at next token check, event logged
```

The record answers the administrator three questions directly. Contractor staff authenticate at home, the portal alone grants rights, and revocation was tested rather than assumed. Scoping shows the second defence: even a genuine contractor assertion reaches only the maintenance role, and finance was never connected to this trust. Session limits put a bound on stale rights between provider disablement and portal checks. For the exam, split every federation stem into three roles: home provider authenticates, relying service authorises, and metadata trust anchors decide which assertions count. Answers that merge those roles, grant broad rights by assertion alone, or assume revocation is instant should lose.

### Comparison

| Model | Who authenticates the user | Who grants application rights |
| --- | --- | --- |
| Local accounts | Each service separately | Each service through its own user list |
| Single sign on | Central internal identity provider | Each connected service still maps roles |
| Federation | Partner home identity provider | Relying service maps claims to local roles |
| Guest access | Invitation provider or local guest account | Host service with expiry and sponsor owner |
| Synchronised directory | Home directory rules follow accounts | Receiving side must still scope and review |

Authentication and authorisation stay separate in every sound model. The home side proves identity and the relying side decides rights within scoped, revocable trust.

:::predict The identity provider logs a successful sign-in, but the service provider rejects the assertion because it names the staging audience. Which team should review the next record?
Ask the federation owners to compare the intended production audience with the assertion and service configuration. The user already authenticated. Resetting the password would leave the audience mismatch unchanged.
:::

:::warning Common pitfalls
- Confusing a valid federated sign in with automatic rights inside the relying service.
- Granting broad roles from group claims without least privilege mapping per service.
- Assuming partner leaver disablement revokes portal sessions instantly.
- Trusting unsigned or stale metadata when provider keys rotate.
- Federating finance or admin systems to a partner trust built for narrow maintenance access.
:::

:::exam-lens Exam focus
- Identify local, single sign on and federated models from who authenticates whom.
- Separate home provider authentication from relying service authorisation.
- Scope assertions by service, claim, audience, lifetime and sensitive step freshness.
- Test revocation speed for provider disablement and existing sessions.
- Harden the central provider with monitoring, break glass control and fallback design.
:::

## Summary

- Trust architectures decide which external identities a system will accept and under what conditions.
- Single sign on concentrates convenience and risk in one authenticated session.
- Federation lets a partner assert identity while the relying service enforces its own authorisation.
- Trust must be scoped, time limited and revocable, with agreed signals for incidents.
- Directory synchronisation and guest access need lifecycle control like any other identity path.
