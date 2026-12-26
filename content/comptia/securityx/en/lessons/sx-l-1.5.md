---
id: sx-l-1.5
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-1.5]
lang: en
title: "Set security and privacy controls for AI adoption"
summary: "Govern approved AI use through data rules, access boundaries, supplier review, human oversight, and controls for outputs and connected services."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework"
    checked: 2026-12-19
    expect: ["AI Risk Management Framework"]
  - url: https://www.nist.gov/publications/artificial-intelligence-risk-management-framework-generative-artificial-intelligence
    title: "NIST Artificial Intelligence Risk Management Framework: Generative Artificial Intelligence Profile"
    checked: 2026-12-19
    expect: ["Generative Artificial Intelligence Profile"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional insurer wants staff to use a generative AI assistant to summarize claim notes and draft customer letters. Some teams already paste sensitive records into consumer services, and managers have not agreed how employees should verify generated text. The security architect needs an adoption plan that protects customer information, sets clear limits on what the assistant may do, and gives staff a safe path for approved use.
:::

## What you need to know

### Govern the use case before selecting a tool

AI governance starts with a business purpose and an accountable owner. Define which decisions the system may support, who may use it, what information it may process, and what outcome requires human judgment. A tool that drafts a letter is different from one that changes a claim status or sends a payment instruction. The possible impact rises as the system's authority and access increase.

Maintain an approved-use list. It can identify services that passed security, privacy, legal, procurement, and records review. Name permitted uses, data classes, user groups, connected services, retention, and prohibited actions. Provide an exception route for a business need that is not covered. A clear list is more useful than a general instruction to “use AI responsibly.”

Ownership should include the business process owner, system owner, data owner, privacy contact, security lead, and supplier manager where relevant. These roles decide whether benefits justify risks, who checks outputs, how errors are escalated, and when continued use will be reviewed. Record the model and service version when the provider exposes it, because behavior and features can change.

### Limit data exposure and preserve purpose

Classify information before sending it to an AI service. Customer records, employee data, legal material, credentials, and regulated information may have different handling rules. Collect and share only the fields required for the approved task. Remove identifiers or use approved synthetic data when the work does not require real records. Do not place secrets or restricted data in a service that has not been approved for that classification.

Understand how the supplier handles prompts, attachments, outputs, service logs, and support access. Review retention, deletion, training use, geographic processing, subprocessors, encryption responsibilities, and incident terms. A product description is not enough. The organization should review the applicable service commitments and technical documentation, record assumptions, and revisit them after a material change.

Data loss prevention controls can help enforce approved channels. They may warn or block when a user attempts to move restricted content to an unapproved service. Logging should support investigation without copying sensitive prompts into a second uncontrolled store. Define retention and access for AI activity records, and avoid collecting more content than the organization needs for oversight.

### Apply least privilege to assistants and integrations

Treat an AI assistant as a user-facing service with a defined identity and permissions. Grant access only to data and actions required for its purpose. If the assistant connects to email, document stores, claims systems, or ticketing tools, review each connection as a separate trust relationship. A broad service account can let a small prompt or configuration error affect more data than intended.

Prefer read-only access for summarization. Require explicit human approval before actions that change a record, send a message, disclose information externally, approve a transaction, or alter access. Separate the ability to prepare an action from the authority to commit it. Log the initiating user, the connected system, the action proposed, the approver, and the final result where appropriate.

Use access groups and configuration policy to limit who can use a feature. Revoke access when a person changes role or leaves. Review shared workspaces and retained conversation history. If the assistant supports plugins, agents, or external data sources, inventory them, assess their permissions and data handling, and disable integrations that have no approved business use.

### Check outputs and manage model limitations

Generated text can be incorrect, incomplete, outdated, or inconsistent with company policy. It may also reflect limitations in source data or produce different results for similar requests. Set a review level based on the impact of the task. A staff member can edit a routine draft, while a regulated decision or customer commitment may require a qualified reviewer and authoritative source check.

Define what the system is not allowed to decide. Human review is meaningful only if reviewers have time, authority, and source material to question the output. Avoid presenting a generated response as a verified fact when no validation occurred. Keep a correction path so staff can report errors and stop using a feature when a defect creates unacceptable risk.

Risk review should cover data disclosure, unfair or inconsistent outcomes, overreliance, service availability, intellectual property, and the effect of connected capabilities. Examine how users learn that AI contributed to a decision when that disclosure matters to customers or internal reviewers. Track incidents, near misses, user reports, supplier changes, and evaluation results. Use the results to adjust permissions, user guidance, review requirements, or the approved-use list.

### Secure deployment through lifecycle controls

AI adoption is not complete at procurement. Before use, assign owners, confirm the data classification, review service terms, configure access, validate integrations, test the workflow with approved data, and train affected staff. Keep a record of the configuration and the expected behavior. Use a staged rollout so that a small group can report operational problems before broader use.

During operation, monitor access, configuration changes, output quality signals, user complaints, and supplier notices. Avoid collecting raw data that is unnecessary for oversight. Reassess the use case when the model, connected tools, data source, workflow, or business decision changes. At end of use, revoke integrations, export records the organization must retain, delete remaining data according to policy, and remove unused identities.

## How it works in practice

The insurer plans a pilot for drafting claim letters. The security architect works with claims, privacy, legal, and IT operations to keep the pilot narrow.

1. Define the task: summarize an approved claim record and produce a draft for a claims representative. The assistant cannot set a claim outcome or send a letter.
2. Select an approved service. Confirm its data handling commitments, retention, support access, connected services, and incident process.
3. Limit the pilot to a small group. Provide access through the insurer's managed identity and approved work environment.
4. Use only claim fields needed to draft the letter. Exclude credentials, unrelated records, and unnecessary identifiers.
5. Require a claims representative to compare each draft with the authoritative record and approved customer communication rules.
6. Log the user, service, review status, and final action with retention and access limits. Do not store full prompts in a general log by default.
7. Review errors, user feedback, access, and supplier changes before expanding the pilot. Stop or narrow the use if controls are not working.

The approval record could be:

```text
Use case: Draft a claim letter from an approved claim record
Allowed data: Minimum claim fields required for the draft
Allowed users: Claims representatives in the pilot group
Connected systems: Approved claim record service, read-only
Human approval: Required before a letter is sent or a claim is changed
Evidence: Reviewer, authoritative record reference, final action
Review trigger: Supplier, model, data, or workflow change
```

This plan does not assume that a model can guarantee the accuracy of its output. It puts a qualified person between the generated draft and the customer action, and it limits the data and authority available to the assistant.

## Comparison table

| Control area | Lower-risk choice | Higher-risk choice | Administrative safeguard |
|---|---|---|---|
| Data input | Minimum approved fields | Full records copied into an unreviewed service | Classification, minimization, and approved channel |
| Permission | Read-only access to one service | Broad access across claims, email, and file stores | Separate identities, scoped grants, and periodic review |
| Output | Draft for a qualified reviewer | Automatic decision or external message | Human approval and source comparison |
| Integration | Inventoried connection with a named owner | Untracked plugin or agent with unclear data access | Approval, permission review, logging, and removal process |
| Monitoring | Limited records needed to audit use | Raw sensitive prompts retained indefinitely | Purpose-bound logs, access control, and retention schedule |

:::predict A risk register rates a supplier outage as low because the supplier passed its annual questionnaire, but the service map shows that the supplier is the only route for dispatch approvals. Which evidence should drive the next review?
Reassess the risk using the service dependency and business impact. The questionnaire is point-in-time evidence about the supplier and does not establish that the organization can operate without the service. Confirm outage tolerance, recovery options, contractual support, and accountable owners, then update the risk rationale and treatment decision.
:::

:::warning Common pitfalls
- Approving a tool before defining its purpose and authority. Write down permitted tasks and decisions first.
- Assuming public or consumer terms fit restricted business data. Review the specific enterprise service and its data commitments.
- Giving an assistant broad access for convenience. Limit identities, data sources, and actions to the approved task.
- Treating human review as a checkbox. Give the reviewer source records, time, authority, and a way to reject the output.
- Logging every prompt without a privacy purpose. Keep only the evidence needed for accountability and incident response.
- Expanding a pilot without checking changes. Reassess when the supplier, model, integration, or workflow changes.
:::

:::exam-lens Exam focus
- Set an approved purpose, owner, user group, data scope, and decision boundary for an AI capability.
- Reduce data disclosure through classification, minimization, retention, and approved service selection.
- Apply least privilege to assistants and connected services.
- Use human approval for consequential actions and verify outputs against authoritative sources.
- Monitor changes and errors, and revise or stop use when controls no longer fit the risk.
:::

## Summary

- AI adoption needs an owner, permitted purpose, and clear decision boundary.
- Data classification and minimization reduce unnecessary disclosure.
- Assistants and integrations should receive limited, reviewable permissions.
- People need authority and evidence to check outputs before consequential use.
- Ongoing monitoring, supplier review, and lifecycle planning keep the controls current.
