---
id: sap-l-2.3
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.3]
lang: en
title: "Multi-account governance with AWS Organizations and Control Tower landing zones"
summary: "AWS Organizations groups accounts under OUs governed by SCPs. Control Tower automates landing zone guardrails and baselines. Preventive controls deny, detective controls report drift. Account vending must apply logging, identity and tags automatically. The management account is the most sensitive account in the organisation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
    title: "AWS Organizations (AWS)"
    checked: 2026-12-10
    expect: ["aws organizations"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/welcome.html
    title: "AWS Control Tower (AWS)"
    checked: 2026-12-10
    expect: ["control tower"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "Service control policies (AWS Organizations)"
    checked: 2026-12-10
    expect: ["service control polic"]
  - url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
    title: "AWS Resource Access Manager (AWS)"
    checked: 2026-12-10
    expect: ["resource access manager", "ram"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "Policy evaluation logic (AWS IAM)"
    checked: 2026-12-10
    expect: ["policy evaluation logic", "explicit deny"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A group expands from one account to 40 accounts created by different teams over two years. Nobody can say which accounts hold production data, logging differs per account, and three teams each invented their own tagging and naming rules. Leadership wants a landing zone with central guardrails, delegated administration, and a repeatable way to create accounts that arrive compliant. You need an organisation design built around organisational units and preventive controls.
:::

## What you need to know

### Organisation structure and organisational units

AWS Organizations groups multiple AWS accounts under a management account, with organisational units, or OUs, nested below the organisation root. Service control policies attach at root, OU or account level and affect every principal in scope. Shared resources are granted across accounts with AWS Resource Access Manager, such as transit gateways, Route 53 resolver rules and license configurations. Delegated administrators let a member account administer a specific service for the organisation, such as IAM Identity Center or CloudTrail organisation trails, without handing over the management account. The management account itself holds no workloads, because its root user bypasses most SCP restrictions and its compromise is organisation wide.

OUs should mirror governance intent rather than the org chart alone. A common shape separates security and log archive accounts, a network account, shared services, production workload OUs by business unit, and a sandbox OU with looser but still bounded controls. SCPs attach high in the tree for organisation wide denies and lower for environment constraints such as Region limits in sandbox. Account creation alone grants nothing useful until Identity Center permission sets, logging and guardrails land in it, which is why account vending must be an automated pipeline with baseline checks instead of a manual console exercise repeated by each team.

Organisation design also has failure modes that appear only at scale. An OU tree built around the current team chart becomes a policy straitjacket when teams reorganise, because SCPs attach to OUs and a reorganisation then requires moving accounts between OUs with careful sequencing to avoid a window with wrong controls. Designing OUs around governance classes such as production, non production, security tooling and sandbox survives team changes because the classes persist. Delegated administrator choices need similar care: delegating a service to a workload account that later gets decommissioned leaves administration stranded until delegation is moved, so security tooling belongs in durable member accounts with owners. Account closure and leaving constraints, tag policies and permission set lifecycle all benefit from being treated as versioned infrastructure in the landing zone codebase rather than console settings. Finally, the management account requires succession discipline, because its root user bypasses most guardrails and its credentials are the single point of catastrophic compromise for the organisation, which is why hardware MFA, vault storage and named custodians are landing zone requirements rather than good intentions.

### Control Tower landing zone guardrails

AWS Control Tower builds and governs a landing zone from an organisation design. It provisions the management and member accounts for log archive and audit, applies preventive guardrails as SCPs and detective guardrails as AWS Config rules, and creates a standard account baseline when accounts are enrolled. Guardrails are classified by behaviour, such as must and should do controls, and mandatory guardrails such as requiring CloudTrail, denying root usage and enforcing encryption travel with every enrolled account. Enrolling an existing account brings it under those controls and reports drift from the baseline.

Control Tower does not replace design judgement. Which OU structure, which Region restrictions, which detective rules beyond the defaults and which exception process remain architecture decisions. Customisations through Control Tower customisations and account factory patterns deliver organisation specific baselines such as approved AMIs, tagging policies and VPC baselines. The exam expects candidates to connect landing zone automation with SCP guardrails and Config detective controls, and to place central logging and security accounts outside workload OU SCP overrides. A landing zone drawn only as accounts with no guardrail categories is incomplete.

### Preventive and detective governance together

Preventive controls stop undesirable actions before they happen: SCPs deny unapproved Regions, root usage and logging tampering, and permission boundaries cap delegated admins. Detective controls find drift after the fact: AWS Config rules evaluate resource configuration, Security Hub aggregates findings, and conformance packs express a baseline as a set of Config rules deployable per account. Governance maturity means both layers exist, because preventive controls cannot cover every configuration mistake and detective controls alone arrive after the misconfiguration window.

Tagging and policy governance complete the picture. Tag policies in Organizations constrain allowed tag keys and values, service control policies can require tags through conditions on resource creation, and cost allocation depends on tag discipline. Account closure and leaving constraints, delegated administrator selection per service, and periodic access reviews through Identity Center keep the organisation operable as it grows. The professional answer names the account that owns each function, the OU that scopes each SCP, the detective baseline that proves compliance, and the automation that makes new accounts born compliant instead of remediated later.

## How it works in practice

Build the landing zone skeleton with security, network and workload OUs, then enroll accounts under Control Tower guardrails. The command block attaches an SCP style deny through the Organizations CLI shape used for a sandbox OU policy.

```bash
aws organizations describe-organization
aws organizations list-organizational-units --parent-id r-ab12
```

Step 1: protect the management account with MFA, no workloads and minimal principals. Create log archive and audit member accounts and delegate CloudTrail, Config and Security Hub administration to the security account.

Step 2: design OUs for security, network, shared services, production by business unit and sandbox. Attach organisation wide SCPs at the root for leaving prevention and logging protection, then scope Region and service restrictions downward.

Step 3: enable Control Tower or replicate its baseline, enroll existing accounts, and remediate mandatory guardrail drift such as missing MFA on root, disabled CloudTrail or unencrypted storage.

Step 4: implement account factory vending with Identity Center permission sets, baseline Config conformance packs and tag policies, so a new account arrives logged, scanned and cost tagged without manual steps.

### Comparison

| Governance element | Owns | Example control |
| --- | --- | --- |
| Management account | Organisation existence | No workloads, root MFA, minimal access |
| Security and log archive accounts | Central detective evidence | Organisation CloudTrail trail and Config aggregation |
| Organisational units | Scope for SCPs | Production, sandbox and shared services separation |
| Control Tower guardrails | Baseline preventive and detective controls | Must do controls on every enrolled account |
| Account factory | Repeatable compliant account creation | Permission sets, logging and tags applied at vending |

:::predict An application team reports intermittent timeouts after a release. CloudWatch shows a sharp rise in target response time, while CPU remains steady and target health checks pass. What should the incident lead inspect next?
Inspect request traces and dependency metrics for the affected time window, then compare load balancer target response time with application and downstream service latency. Healthy checks and steady CPU do not rule out a slow database call, connection pool exhaustion or a dependency queue. Use correlated logs and traces to locate the wait, and review the release change record before modifying capacity. If the evidence points to a downstream bottleneck, scale or repair that dependency and validate end to end latency. Keep the alarm, trace sample and recovery time in the incident record so the next capacity decision follows observed behaviour rather than a CPU-only assumption.
:::

:::warning Common pitfalls
- Running production workloads in the management account because its root bypasses most guardrails.
- Designing OUs to mirror team names while SCP needs follow risk and environment instead.
- Treating Control Tower enrolment as automatic compliance with no customisations or drift remediation.
- Creating accounts manually with different logging and tagging each time.
- Deploying detective Config rules without any preventive SCP guardrails.
:::

:::exam-lens Exam focus
- Structure accounts into OUs by governance scope and keep the management account empty.
- Delegate administration per service to member accounts such as the security account.
- Use Control Tower guardrails and account factory vending for born compliant accounts.
- Layer preventive SCPs with detective Config and Security Hub baselines.
- Share resources centrally with RAM instead of duplicating them per account.
:::

## Summary

- AWS Organizations groups accounts under OUs governed by SCPs.
- Control Tower automates landing zone guardrails and baselines.
- Preventive controls deny, detective controls report drift.
- Account vending must apply logging, identity and tags automatically.
- The management account is the most sensitive account in the organisation.
