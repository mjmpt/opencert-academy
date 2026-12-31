---
id: cism-l-2.b2
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-2b2]
title: Keep risk ownership distinct from control operation
summary: "Assign named business accountability while separating risk decisions, control execution, and evidence review."
scenario: "A customer database control is shared by security engineering and the product team. When an exception is found, the ticket moves between groups because each believes the other owns the risk."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["risk and control ownership"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "Managing Information Security Risk"
    checked: 2026-12-31
    expect: ["Managing Information Security Risk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Name the decision owner

Risk ownership is accountability for decisions about exposure. Control ownership is responsibility for designing, operating, or maintaining a safeguard. Evidence ownership is responsibility for producing or retaining records that show how the safeguard works. These responsibilities are related but should not be collapsed into one vague assignment.

In the database case, security engineering may maintain access standards. The product team may operate the application and approve normal user roles. Database operations may manage technical permissions. A product executive may own the business consequences of exposure. An auditor or assessor may evaluate evidence. If the record says only “IT owns database security,” no one knows who accepts risk or who must repair an operational failure.

Assign one accountable risk owner for each defined risk or risk group. That role should understand the service, have authority to choose treatment within limits, and receive useful reporting. The owner does not have to perform every control. Operators need clear responsibilities and escalation paths. A risk owner without decision authority is a title, not a governance control.

## Separate the layers of ownership

A practical ownership model answers four questions. Who decides whether the business can accept the exposure? Who designs and maintains the control? Who performs the control day to day? Who verifies that the control and risk records are accurate? Some organizations combine roles due to size, but they should identify conflicts and add review where needed.

| Work | Example role | Accountability boundary |
| --- | --- | --- |
| Risk decision | Product executive | Accepts or directs treatment within delegated authority |
| Control design | Security architect | Recommends safeguard and documents design intent |
| Control operation | Database administrator | Applies permissions and records changes |
| Evidence validation | Control assessor or separate reviewer | Tests scope and operating evidence |
| Business process | Product owner | Confirms legitimate users and service impact |

A single person can sometimes own both the business process and risk decision. That does not automatically make the arrangement wrong. The organization should consider impact, independence needs, and how the decision is reviewed. For high-impact or sensitive actions, a second approval or independent check may be appropriate.

## Define ownership at the right level

Ownership should match the scope of the risk. A system owner may manage a particular database. A business owner may control the process using it. An executive may own an enterprise risk that crosses services. Avoid assigning a risk to a role that cannot influence its causes or consequences.

For shared controls, identify the control owner and each participating operator. A central identity service might provide authentication, while product teams define application roles and managers approve access. The control statement should clarify which part each owner operates. Otherwise, each team may assume another team is responsible for a failed joiner or leaver process.

Risk ownership should survive reorganizations. Tie records to roles and business functions, with a named current delegate where required. When an owner leaves, route the risk to an interim authority and update the register. A personal name without a role or succession path can become stale quickly.

## Handle exceptions and disagreements

An exception is a decision to operate outside an approved requirement under defined conditions. It needs a requestor, business rationale, affected system, control gap, safeguards, residual risk, approver, duration, and review trigger. The control operator can describe feasibility. The risk owner decides whether the exposure is acceptable within authority.

If the product team and security engineering disagree, first determine the facts. Is the control requirement unclear? Does the current design fail? Is the proposed exception necessary for a business process? Are alternatives available? The security manager can facilitate a structured comparison. The accountable owner makes the risk decision or escalates it.

Do not assign risk to a shared mailbox, vendor, or committee without a clear accountable role. A group can advise or approve collectively under formal governance. The records still need to show who convened the decision, what authority applied, and how follow-up actions are assigned. “The committee owns it” is insufficient if no one monitors the exposure between meetings.

## Build evidence into the ownership model

Owners need information to make decisions. Define which reports and evidence they receive, how often, and what conditions trigger immediate escalation. A risk owner should not learn about a failed control only at the annual review. A control owner needs enough authority and resources to correct gaps. An assessor needs access that is scoped and safe.

The database control record can identify expected access review evidence, change logs, exception approvals, test results, and remediation status. Each evidence source needs a custodian and retention approach. If evidence is unavailable, state that separately from a confirmed control failure. The owner can then decide whether to test again, strengthen collection, or treat the uncertainty itself as a concern.

Review accountability through samples. Select a high-risk exception and trace it from request to approval, implementation, monitoring, and closure. Check that the designated risk owner understood the residual exposure. Confirm that the operator completed the safeguard and that evidence was reviewed. A completed ticket alone does not demonstrate that risk ownership worked.

## Make ownership visible in daily work

Decision rights should appear in workflows, not only governance documents. Request forms can route exceptions by risk level. Change procedures can require the correct business approval. Dashboards can display accountable owners and overdue actions. Incident plans can identify who declares severity and who authorizes communication. The workflow should preserve the reason for the decision.

Test the model with realistic cases. What happens when the named owner is unavailable? What if the risk crosses two products? What if an external provider operates the control? What if a control fails outside business hours? The model should support timely action while preserving authority. Alternate delegates should have documented scope and duration.

Avoid using a RACI table as the only proof of functioning governance. The table can clarify roles, but teams must understand it and follow it. Interview owners, inspect records, observe handoffs, and test exceptions. If implementation differs from the map, determine whether the process is wrong, the map is stale, or behavior needs correction.

## Apply the exam lens

When a scenario confuses the person who operates a control with the person who accepts risk, separate those roles. Identify the business owner with authority, the control operator, and the evidence reviewer. A vendor may perform a service task, but the organization still needs an internal owner for its risk and obligations.

A strong answer names accountability, defines boundaries, and makes evidence available to the decision owner. If the issue exceeds authority or spans multiple business units, escalate through the established governance path. Do not solve an ownership gap by assigning every risk to security.

:::brief Exception record
The product executive is named as risk owner. Security engineering maintains the access standard, database operations records permission changes, and a separate reviewer samples exceptions. The workflow routes high-impact exceptions to the executive delegate and records review dates.
:::
