---
id: encor-l-6.4b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.4]
lang: en
title: "SD-WAN Manager APIs compared with Catalyst Center APIs"
summary: "Catalyst Center manages campus estates and SD-WAN Manager manages WAN overlays. JSON similarity hides different identifier meanings across resource families. Campus writes alter device configuration while WAN writes alter path policy. Verification uses compliance and assurance signals or tunnel and OMP signals. Shared API hygiene patterns transfer even when resources do not."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8040.txt
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-12-10
    expect: ["RESTCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc4364.txt
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-12-10
    expect: ["BGP/MPLS IP Virtual Private Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A network automation group supports both campus switches through Catalyst Center and branch edges through Cisco Catalyst SD-WAN Manager, formerly vManage. A new hire assumes both platforms share one API catalog because both use HTTPS and JSON. The lead must contrast resource models, device identity concepts and write risk so integrations target the right controller with the right identifiers. The lesson keeps endpoint memorization light and emphasizes describe level differences the blueprint expects.
:::

## What you need to know

### Two controllers manage two different estates

Catalyst Center manages campus and branch network devices such as switches, wireless controllers and related infrastructure through inventory, templates and assurance resources. SD-WAN Manager manages the Catalyst SD-WAN overlay: edge devices, controllers, certificates, policies and tunnel state across transports. The managed object in one estate is a campus access switch with ports and wireless context. The managed object in the other estate is a WAN edge device with TLOCs, tunnels, segments and overlay routing state. That object difference drives API resource differences. A campus compliance report reads device configuration intent. A WAN operations report reads tunnel health, application aware routing decisions and edge reachability. Exam stems signal the estate through vocabulary: Catalyst Center appears with sites, floors, templates and client health; SD-WAN Manager appears with edges, TLOCs, OMP and policies across transports. Choosing the controller by estate vocabulary is the first correct step before any endpoint is considered

### Identifiers differ even when JSON looks similar

Both API families return JSON objects over HTTPS and both use token based session patterns in common deployments. Similarity ends at identifier meaning. Campus device records identify switches and controllers for provisioning workflows. SD-WAN records identify edge devices by system IP and site identity, tunnels by locator values and policies by centralized policy constructs. A script that copies a campus hostname identifier into a WAN tunnel query learns the identifier lesson painfully. Exam questions test identifier discipline by presenting similar JSON keys with different surrounding resource context. The correct reading habit names the controller, the resource collection and the identifier semantics together before using a value in the next request. Session handling also diverges in detail: token endpoints, session cookies and header names are platform documented behaviors that change across releases. Principle level answers therefore describe token authenticated HTTPS resource APIs for both platforms without asserting identical session mechanics. That restraint matches the blueprint verb describe

### Write operations carry estate specific blast radius

A Catalyst Center template deployment can alter configuration across many campus devices in one workflow. An SD-WAN Manager policy change can alter path preference for applications across many branch edges in one push. Both write families deserve staged rollout, pilot scopes and per device outcome reads. The difference lies in what breaks when scope is wrong. A campus template error breaks device configuration and possibly client admission. A WAN policy error misdirects application traffic across transports while tunnels may still report up, which makes measured path evidence essential after the change. Exam scenarios contrast a campus onboarding workflow with a WAN application aware routing change. Students should name the affected estate, the identifier family and the verification signal appropriate to each platform. Campus verification reads device compliance and client health. WAN verification reads tunnel state, OMP routes and application statistics. Carrying verification signals across platforms produces confident errors, so the estate vocabulary must stay attached to the check

### Shared integration patterns still transfer

Despite different resources, sound integration patterns transfer between controllers. Runtime token acquisition replaces hardcoded secrets. Least privilege accounts separate reporting from deployment. Pagination completes large collections. Query filters and timestamps record provenance. Error bodies are parsed rather than ignored. Those patterns come from the REST security and Catalyst Center API lessons and apply unchanged to SD-WAN Manager integrations. Exam options often mix one correct pattern with one wrong estate fact to test discrimination. The pattern sentence can be accepted while the resource sentence is rejected, and scoring favors students who separate the layers. A mature automation standard therefore has a shared controller integration chapter for transport, tokens, pagination and logging, plus estate chapters for campus resources and WAN overlay resources. That document structure mirrors the lesson structure and gives new hires a correct mental model: same API hygiene, different managed worlds. The hire in the scenario stops copying campus device identifiers into WAN queries after that model is presented

## How it works in practice

The two integrations run side by side with separate accounts: a campus inventory read and a WAN tunnel health read. The fragments below contrast resource paths and identifier meanings without exposing production values.

```text
GET /dna/intent/api/v1/network-device?limit=50 HTTP/1.1
Host: catalyst-center.example.net
X-Auth-Token: campus-token-example

GET /dataservice/device/tunnel/statistics HTTP/1.1
Host: sdwan-manager.example.net
Cookie: session-example

Campus record keys: id, hostname, role, managementIpAddress
WAN tunnel keys: system-ip, site-id, local-tloc, remote-tloc, state
```

The contrast in keys teaches the estate lesson faster than endpoint memorization. The campus record identifies a managed network device by controller inventory fields. The WAN tunnel statistics record identifies overlay state by system IP, site identity and tunnel locators. Both exchanges use authenticated HTTPS and JSON, yet no identifier from one response can be substituted into the other resource family with meaning. The integration code therefore keeps separate clients, separate token handling per platform documentation and separate parsers keyed to each resource schema.

The operating standard that follows has a shared chapter and two estate chapters. The shared chapter mandates runtime tokens, least privilege identities, pagination completion and error body logging. The campus chapter owns device, template and assurance resources with compliance and client health verification. The WAN chapter owns edge, tunnel and policy resources with OMP and application statistic verification. New integrations start by choosing the estate chapter, which prevents the original hire error from recurring in code review

### Comparison

| Dimension | Catalyst Center estate | SD-WAN Manager estate |
| --- | --- | --- |
| Managed objects | Campus switches, controllers and clients | WAN edges, tunnels, TLOCs and overlay policies |
| Identifier style | Controller device id, hostname and role | System IP, site id and tunnel locators |
| Typical write risk | Template pushes alter many device configurations | Policy pushes alter path preference for applications |
| Verification signal | Compliance state and client assurance health | Tunnel state, OMP routes and app statistics |

:::warning Common pitfalls
- Copying a campus device identifier into a WAN tunnel query because both responses use JSON.
- Assuming identical session mechanics across controllers because both use HTTPS tokens.
- Verifying a WAN policy push with campus compliance output that cannot see tunnels.
- Granting one shared powerful identity to reporting integrations on both platforms.
- Publishing endpoint memorization instead of estate, resource and identifier distinctions.
:::

:::exam-lens Exam focus
- Choose the controller by estate vocabulary: campus inventory versus WAN overlay state.
- Keep identifier semantics attached to their resource family in every request.
- State staged rollout and estate specific verification for write operations.
- Transfer token, pagination and logging hygiene patterns across both platforms.
:::

:::predict A campus template job targets switches by hostname and reports compliant configuration. A WAN query uses system IP and reports an edge tunnel down while application traffic is affected. Which controller context and follow-up evidence fit each finding?
Treat the switch template and compliance result as Catalyst Center campus context. Treat the edge, tunnel and application symptoms as SD-WAN Manager context, then inspect tunnel and route or application statistics before changing policy.
:::

```oca-lab
{
  "id": "encor-l-6.4b-branch",
  "type": "branch",
  "title": "Choose controller evidence by estate",
  "prompt": "Choose the response supported by the operational evidence, then reassess after the follow-up fact.",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "A campus switch template reports partial completion while an SD-WAN edge has a down tunnel and affected application traffic. What is the first review?",
      "choices": [
        {
          "label": "Use the campus compliance result as proof that the WAN tunnel policy is healthy.",
          "verdict": "avoid",
          "outcome": "Wrong estate evidence",
          "explain": "Campus configuration compliance does not establish SD-WAN tunnel or application health."
        },
        {
          "label": "Review Catalyst Center per-device deployment results and separately inspect SD-WAN Manager tunnel and application evidence.",
          "verdict": "best",
          "outcome": "Estate-specific review",
          "explain": "The symptoms belong to different managed estates and require their respective resource and state evidence.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The campus task shows one failed switch, while the WAN tunnel is now up but application performance remains poor. What follows?",
      "choices": [
        {
          "label": "Investigate the failed switch result and inspect WAN route or application statistics before any scoped change.",
          "verdict": "best",
          "outcome": "Targeted diagnosis",
          "explain": "Each follow-up uses evidence suited to the affected resource and avoids an unjustified broad deployment."
        },
        {
          "label": "Repeat both writes across the full estate to force consistent state.",
          "verdict": "avoid",
          "outcome": "Unscoped mutation",
          "explain": "The evidence points to separate conditions; broad writes could expand impact without diagnosis."
        }
      ]
    }
  }
}
```

## Summary

- Catalyst Center manages campus estates and SD-WAN Manager manages WAN overlays.
- JSON similarity hides different identifier meanings across resource families.
- Campus writes alter device configuration while WAN writes alter path policy.
- Verification uses compliance and assurance signals or tunnel and OMP signals.
- Shared API hygiene patterns transfer even when resources do not.
