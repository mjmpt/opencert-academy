---
id: mist-l-5.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-5.1]
lang: en
title: "HPE Marvis Actions, conversational troubleshooting, and Minis"
summary: "Read Marvis Action states correctly, use the guided Marvis query workflow, and assess Marvis Minis evidence before closing a network issue."
origin: ai-draft
sources:
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-aiops/topics/concept/marvis-actions-overview.html
    title: "Marvis Actions overview"
    checked: 2026-12-23
    expect: ["AI Validated", "Resolved by User", "Latest Updates"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-aiops/topics/concept/marvis-query-language-overview.html
    title: "Marvis Query Language overview"
    checked: 2026-12-23
    expect: ["LIST", "COUNT", "RANK"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-aiops/topics/concept/marvis-conversational-assistant.html
    title: "Marvis Conversational Assistant"
    checked: 2026-12-23
    expect: ["Troubleshoot", "Marvis"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-aiops/topics/topic-map/marvis-minis-overview.html
    title: "Marvis Minis overview"
    checked: 2026-12-23
    expect: ["Test Now", "HPE Marvis minis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 08:10, a clinic reports that several clients cannot reach an internal application. The support team sees a Marvis Action for one site and a failed synthetic test from earlier in the morning. Your change policy requires evidence before a network edit and independent confirmation afterward. You need to distinguish an operator's resolution note from Marvis's validation, use the guided query interface without inventing MQL fields, and use Minis as a diagnostic signal rather than proof that every client path is healthy.

## What you need to know

### Marvis Actions are evidence, not change approval

HPE Marvis Actions summarizes issues inferred from Mist telemetry and groups them by scope and category. Use the site and affected device or client context to establish whether the action matches the ticket. An organization view helps identify repeated or broad issues. A site view narrows the investigation. Neither view authorizes a configuration change by itself. Check the time range, affected objects, and related client or device evidence before choosing a remediation.

The current status labels matter. **Resolved by User** records that an administrator says the issue was addressed. It is an input to the workflow, not proof that the fault disappeared. After that status is set, HPE Marvis can independently verify the condition and classify the item as **AI Validated**. Marvis can also detect a recovery and mark an issue AI Validated without an administrator first setting Resolved by User. These are different meanings: one is an operator report; the other is an independent telemetry-based validation.

Do not teach a generic **Resolved** label as the successful outcome. Do not equate opening an action, asking the conversational assistant, or receiving a suggested cause with a verified fix. Use the current status displayed in the portal and follow the current Actions workflow. An item that remains visible or returns needs investigation, even if a ticket comment says the change was made.

### Conversational assistant and MQL

The Marvis Conversational Assistant accepts natural-language questions about sites, devices, clients, applications, troubleshooting, and documentation. Identify the correct organization and site first, then use a client identifier or device name when the question concerns one endpoint. A broad question can be useful for orientation, but it can mix unrelated events and sites. Treat its response as a lead to inspect, not as a substitute for checking the underlying telemetry.

Mist Query Language (MQL) is a structured way to query supported objects and fields. Its documented query types include **LIST**, **COUNT**, **RANK**, **LOCATE**, and **TROUBLESHOOT**. Do not copy a plausible-looking query from a chat or old lesson and assume that every field or event spelling is accepted. Open the Marvis Actions query flow, choose **Ask a Question**, and use the guided choices for query type, object, and available filters. If the interface does not offer a field, stop and check the current MQL reference instead of guessing. Save the exact query and scope with the ticket if reproducibility matters.

### Marvis Minis are synthetic checks

Marvis Minis performs synthetic connectivity checks using supported Mist APs. It can provide useful evidence when few or no people are connected, and a site can run a test on demand from **HPE Marvis > HPE Marvis minis** by selecting a site and **Test Now**. The access point page also exposes a Minis validation action. Eligibility depends on supported AP firmware and site conditions, so verify current requirements in the portal and documentation instead of relying on a version copied from an old note.

A successful synthetic result is evidence for the tested path and time. It does not prove that all clients, credentials, applications, or VLAN paths are healthy. A failed result helps narrow the issue but does not, alone, identify the faulty component. Compare it with the affected user's experience, client events, SLE context, and site configuration. Keep test time, selected site, and relevant AP with the ticket.

## How it works in practice

A help desk ticket names one clinic site, an affected client, and a report that an application stopped loading. The dashboard also shows an Action. Follow a sequence that preserves evidence:

1. Confirm the organization, site, client identity, and incident time. In Marvis Actions, inspect the affected Action and its scope. Record the status as it currently appears. Do not treat an operator note as independent confirmation.
2. Ask a focused question in the Marvis Conversational Assistant using the known site and client. Use the response to find relevant evidence. If a structured query is needed, open **Marvis > Marvis Actions > Ask a Question** and select a supported query type and object from the guided controls. Do not invent a filter name.
3. If a synthetic check is relevant, open **HPE Marvis > HPE Marvis minis**, select the site, and choose **Test Now**. Note the run result and time. Compare it with client experience and the Action evidence.
4. After the approved repair, set **Resolved by User** when the current Action workflow calls for it. Keep the ticket open until subsequent telemetry shows whether Marvis marks the issue **AI Validated**. If it does not, re-open the diagnosis instead of treating the status note as closure.

```oca-lab
{
  "id": "mist-l-5-1-action-status",
  "type": "branch",
  "title": "Close the clinic connectivity ticket",
  "prompt": "Choose the next evidence-based action for an Action that still has recent client failures.",
  "trademark": "HPE and Juniper are trademarks of Hewlett Packard Enterprise and Juniper Networks. OpenCert Academy is independent and is not affiliated with or endorsed by HPE or Juniper Networks.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "The technician says a switch change was made. The Action is not yet AI Validated. What should the ticket owner record?",
      "choices": [
        {"label": "Mark Resolved by User after confirming the approved repair, then wait for independent telemetry validation", "next": "d2", "verdict": "best", "outcome": "Separate operator report from validation", "explain": "Resolved by User records the administrator's claim. AI Validated means HPE Marvis independently confirmed the condition cleared."},
        {"label": "Close the case because any resolved label proves Marvis verified recovery", "verdict": "avoid", "outcome": "Status meanings conflated", "explain": "Resolved by User and AI Validated are distinct. A note or manual status does not establish that the telemetry condition cleared."},
        {"label": "Run an unrelated organization-wide question and treat a natural-language answer as the validation", "verdict": "avoid", "outcome": "Scope and evidence lost", "explain": "A conversational answer can guide investigation. It does not replace the Action's independent validation status."}
      ]
    },
    "d2": {
      "prompt": "The record is updated, but the client still reports failures. What evidence should you compare next?",
      "choices": [
        {"label": "Check the focused client and site telemetry, then run a site Minis Test Now if it tests the affected path", "verdict": "best", "outcome": "Evidence remains scoped", "explain": "Use the site, client, time, Action, and relevant synthetic run together. A Minis result is one signal, not universal proof."},
        {"label": "Assume the synthetic test covers every client and close the ticket", "verdict": "avoid", "outcome": "Synthetic scope overstated", "explain": "Minis tests a defined synthetic path and time. It does not prove every client, identity, application, or VLAN is healthy."}
      ]
    }
  }
}
```

## Decision table

| Evidence | What it supports | What it does not establish |
|---|---|---|
| Resolved by User | An administrator reports a repair | Independent recovery validation |
| AI Validated | Marvis independently detects that the issue is resolved | That every unrelated client or service is healthy |
| Conversational response | A focused lead or explanation | A completed change or independent validation |
| Minis run | Result for the synthetic test at its recorded scope and time | All real client paths and credentials |

## Common pitfalls

- **Treating Resolved by User as AI Validated.** Preserve both status meanings in the ticket and wait for independent evidence.
- **Assuming the action itself authorizes a change.** Follow the site's change process and verify the actual device or client scope.
- **Using an invented MQL field or event spelling.** Build a query with the guided options and current MQL reference.
- **Treating a successful Minis run as proof of all-user recovery.** Compare synthetic and real client evidence.
- **Closing on a conversational answer alone.** Confirm the underlying telemetry and the current Action status.

## Exam focus

Recognize the difference between **Resolved by User** and **AI Validated**, and explain what each says about evidence. Distinguish conversational troubleshooting from structured MQL and use guided supported query choices. Explain why Marvis Minis can reveal connectivity trouble without an active user while still representing only the tested scope. Link each conclusion to the site, client, timestamp, and observed result.

## Summary

Marvis Actions prioritize telemetry-derived issues. Resolved by User is an administrator report; AI Validated is independent HPE Marvis confirmation. Conversational answers and MQL queries guide investigation, but exact query types, objects, and filters must come from the current documented interface. Minis provides a useful synthetic test for a site and time, not blanket proof of every user path. Keep the incident open until the evidence matches the claim.
