---
id: cisa-l-3A1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3A1]
title: "Audit governance and control of a technology project"
summary: "A credit union is replacing its account platform. The sponsor has approved a target date, but requirements are changing, vendor work is late, and the control team has not reviewed the project risks."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Project Governance and Management", "Apply project management methodologies to the audit process"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Services Acquisition", "security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A credit union is replacing its account platform. The sponsor has approved a target date, but requirements are changing, vendor work is late, and the control team has not reviewed the project risks.
:::


## Project governance sets authority and accountability

Technology projects change systems, processes, data, and responsibilities. Governance determines who authorizes the project, who owns its expected outcomes, who can approve material changes, and how risks reach decision makers. Project management coordinates execution. Good project governance ensures execution remains aligned with organizational goals and risk requirements.

The credit union's platform replacement has an approved date but changing requirements and late vendor work. The auditor should determine whether the project has a sponsor with authority, a defined business owner, a project manager, technical leads, risk and control roles, and a governance body that can make timely decisions. An organization can use different structures, but decision rights should be clear.

:::brief The steering group has not reviewed the risk log
The project team reports status as “on track” because the launch date has not changed. The vendor has missed two interface milestones, and control testing has not started. The project needs escalation criteria that consider dependencies and control readiness, not only the calendar date. The auditor should inspect what information reaches the steering group and how it responds.
:::

## Start with a clear authorization

Project authorization should connect the work to a business need, objectives, high-level scope, sponsor, roles, constraints, assumptions, and success criteria. The authorization gives the project manager a basis to plan and coordinate resources. It should not be treated as proof that the project remains viable after conditions change.

The business owner should remain accountable for the intended outcome. The technology team delivers systems and controls, but the business owner defines operational needs and accepts the resulting process. If the project automates account opening, clarify who owns identity verification, exception handling, customer communications, and ongoing monitoring after launch.

Check whether the project charter or equivalent has current approval. Compare its objectives with the business case and enterprise strategy. Identify whether the sponsor can approve the resources and decisions assigned to that role. A name on a document is not meaningful accountability if the person cannot resolve conflicts or obtain decisions.

## Establish stage controls and reporting

Projects benefit from decision points tied to evidence. At initiation, approve a justified need and accountable sponsor. During requirements and design, confirm scope, risks, control needs, and technical feasibility. Before build completion, review test readiness and unresolved defects. Before production, verify security, operational readiness, migration, support, and rollback criteria. After launch, check whether benefits and controls operate as expected.

Stage gates should not be ceremonial. A steering group needs information about cost, schedule, scope, risks, defects, dependencies, and decisions. Reports should show variance and forecasts, not just completed tasks. If a vendor interface is late, the report should explain the effect on integration testing and migration. A green status without assumptions can mislead leaders.

Set thresholds for escalation. A delay may be tolerable if a dependency can be resequenced. A missed security test or unresolved data conversion defect may require a launch decision. Identify who can accept risk and whether the decision is time-limited. If a gate is waived, document the authority, rationale, evidence, and compensating measures.

| Governance control | Question | Example evidence |
| --- | --- | --- |
| Authorization | Is the project tied to an approved need and owner? | Business case, charter, sponsorship record |
| Decision rights | Who approves scope, cost, risk, and release? | Governance terms, responsibility matrix, minutes |
| Change control | Are material changes assessed and approved? | Change requests, impact analysis, decisions |
| Risk oversight | Are dependencies and control risks visible? | Risk log, issue records, steering reports |
| Stage readiness | Does evidence support moving forward? | Test results, readiness criteria, gate approval |
| Benefits review | Did the project achieve intended outcomes? | Measures, post-launch review, corrective actions |

## Control scope, requirements, and change

Requirements should be traceable from business need to design, test, and acceptance. Identify functional requirements, security and privacy needs, data handling, availability, auditability, and operational support. Ambiguous requirements lead to different interpretations and weak acceptance testing.

Changes to requirements should be assessed for scope, cost, schedule, risk, interfaces, controls, and benefits. A sponsor may prioritize a customer feature, but the project should evaluate its effect on identity checks, logging, accessibility, and recovery. Informal changes can bypass testing and create conflicting versions of the intended system.

The auditor can select a requirement and trace it through design, code or configuration, test case, defect resolution, and acceptance. The auditor can also select a change and check whether impact analysis and approval occurred before implementation. This helps establish whether project governance is operating, not just documented.

## Manage project risk and dependencies

Project risks include unavailable skills, vendor delays, data quality, integration, scope growth, unresolved controls, and operational readiness. Risks should have owners, likelihood and impact rationale, responses, due dates, and escalation conditions. A risk list that nobody reviews does not help the project.

Dependencies should be mapped. The platform may rely on identity, payment, document storage, fraud screening, and reporting systems. A vendor milestone can block testing across several components. The project manager should identify sequencing and fallback plans. The steering group should understand concentration and critical path risk.

Assess whether the project has enough staff to perform independent review and control testing. If developers test their own critical changes, the project should define compensating review. If operations staff are assigned only at the end, support design may be incomplete. Resource decisions influence both schedule and control quality.

## Preserve independent challenge

Risk, compliance, security, and audit roles may contribute to project governance, but they have distinct responsibilities. Management owns the project and its risks. Security can advise on control design. Compliance can interpret requirements. Audit independently evaluates governance and evidence. If auditors make project decisions, later assurance may be impaired.

Independent challenge should occur early enough to matter. A security review after all architecture choices are fixed may identify risks that are expensive to address. Review checkpoints should align with design and release decisions. Record unresolved concerns, accountable owners, and acceptance authority.

## Work through the late interface

The auditor reviews the integration milestone, vendor contract, test plan, defect log, risk entries, and steering reports. The team finds that the report marked delivery green based on vendor progress but did not show that the credit union had received a testable build. The auditor traces the status definition and confirms whether the project manager used evidence from both parties.

Next, the auditor checks who can approve a revised launch date and whether the late interface affects data conversion or control testing. If the project has a contingency plan, inspect whether it was evaluated and approved. A manual workaround may introduce reconciliation and access risks. The auditor should describe the impact and evidence without deciding the business launch date.

## Evaluate whether governance works

Governance is effective when decisions are timely, informed, authorized, and tied to objectives. Review minutes and decision records, but corroborate them with project artifacts and actual actions. A committee can meet regularly while ignoring material risks. A small project can be well governed with a concise decision record and clear accountability.

Follow-up after release matters. Compare intended benefits with actual results and examine unresolved defects, control incidents, and support demand. A project can meet its launch date and still fail to achieve the business outcome. The organization should learn from variances and use the findings in future projects.

## What this objective tests

Look for authorization, accountable ownership, stage decisions, controlled changes, risk oversight, and evidence-based release readiness. The strongest response examines how governance handled a real project issue and whether decision makers had the information and authority to act.

:::exam-lens Follow a project issue to a decision
Choose the response that traces an issue through risk ownership, impact analysis, escalation, and an authorized decision. A project plan or steering committee alone does not establish effective governance.
:::
