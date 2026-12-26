---
id: kcn-l-arch-2b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-arch-2
lang: en
title: Evaluating the cloud native ecosystem
summary: Use project roles, CNCF maturity signals, interfaces, governance, and operational
  evidence to assess cloud native components.
origin: ai-draft
sources:
- url: https://www.cncf.io/projects/
  title: Graduated and Incubating Projects | CNCF
  expect:
  - Graduated Projects considered stable, widely adopted, and production ready
  - Incubating Projects used successfully in production
  checked: '2026-12-12'
- url: https://www.cncf.io/all-cncf/
  title: CNCF Cloud Native Landscape
  expect:
  - The cloud native landscape organizes all cloud native open source projects
  - categories
  - overview of the ecosystem
  checked: '2026-12-12'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A public university runs Kubernetes for research services and plans to standardize its logging, networking, and deployment tools. A procurement proposal lists several CNCF projects and labels them “production ready” because they appear in the Cloud Native Landscape. The architecture group needs a selection method that distinguishes a directory entry, a project’s maturity status, and evidence that the project fits the university’s operating requirements.
:::

## What you need to know

### The ecosystem contains projects with different roles

The cloud native ecosystem is a collection of projects, products, communities, and services that address different parts of building and operating distributed systems. A container runtime runs containers. An orchestrator coordinates workloads. A service mesh can provide traffic management and identity features between services. A telemetry backend stores or analyzes measurements. These components solve different problems and may be combined through APIs and protocols.

A landscape is a map for discovery. The CNCF Cloud Native Landscape organizes projects and product offerings into categories so a reader can see the breadth of the ecosystem. Inclusion in a category is not a technical recommendation for a particular organization. It does not show whether a tool meets a local security policy, integrates with an existing identity system, or has enough support for the required operating hours. Treat a landscape as a starting index, then inspect project documentation, governance, releases, compatibility, security practices, and support arrangements.

### Understand CNCF project maturity signals

CNCF projects can have different stages, including Sandbox, Incubating, and Graduated. These stages communicate aspects of project development and community health under CNCF processes. They are useful signals, but they are not a guarantee of suitability, support, or compatibility. A graduated project can still be a poor fit if it does not meet a workload’s needs. A sandbox project may be technically useful for evaluation, but adopting it in a critical production path requires an explicit risk decision.

Maturity is not the same thing as a software version number. It also does not replace a product’s own support policy. A project may release new versions on its own schedule, while a downstream distribution may package a specific release and provide its own maintenance window. For a production decision, ask what component is delivered, who maintains the deployed build, how security fixes arrive, and how the team will upgrade or leave the product.

The CNCF project page describes the project stages and links to project details. A selection team should read the current entry instead of relying on an old slide or a third-party summary. The status can change over time, so record the date and source of a decision. If a team records a maturity label, it should record the project name and the observed status together.

### Look for interfaces and interoperability evidence

Interoperability depends on defined interfaces, compatible versions, and tested behavior. An open source license allows particular use and distribution subject to its terms, but it does not make two systems interoperable by itself. A project can publish an API while extensions, identity behavior, configuration, or data formats still vary. Read the interface contract and test the integration that matters to the workload.

Standards and common protocols can reduce coupling. They do not remove version and implementation differences. For example, two systems may expose a compatible protocol but differ in authentication setup, supported features, or operational defaults. Write a small acceptance test around the required path: send representative data, verify labels and identity, interrupt a dependency, and confirm the expected recovery behavior. Do this before the architecture depends on the integration.

Avoid choosing a project solely because it is associated with a familiar platform. Cloud native systems often combine independently maintained components. An upgrade in one component can change an API or an operational assumption. Maintain a compatibility matrix for important components and test upgrades in a representative environment. This record should capture versions, supported interfaces, owners, and rollback steps.

### Evaluate the project and its operating model

Technical capability is only one part of selection. The team must understand the project’s maintenance and operational costs. Review its release history, documented upgrade process, issue handling, security advisories, and dependency footprint. Confirm whether the team can operate it on call. A tool with a small resource footprint may still impose a large training or integration cost.

Check how the project fits failure handling and data management. Does it retain data the organization must protect? Does it need a privileged component on every node? Can its controller be upgraded without interrupting workloads? What happens when its control plane or external service is unavailable? These questions expose operational boundaries before a component becomes a dependency in the service path.

Governance and community activity provide additional context. A healthy project needs maintainers, a contribution process, transparent decision-making, and a way to report security issues. The number of stars or conference talks is not enough. Inspect whether releases receive timely fixes and whether critical dependencies are maintained. For a commercial product built around an open source project, evaluate the product’s support terms separately from the community project.

| Evidence | What it can tell you | What it cannot prove alone |
| --- | --- | --- |
| Landscape category | The general problem area and nearby tools | Fit, security, or production readiness for your workload |
| CNCF project stage | A project maturity signal under CNCF processes | A support contract or guaranteed compatibility |
| Release and security records | Maintenance patterns and known issue response | Future maintenance or local patch timelines |
| Interface documentation | Expected APIs, protocols, or extension points | Your complete integration will work without testing |
| Operator trial | Behavior under your configuration and failure tests | Long-term community sustainability by itself |

## How it works in practice

The university compares two candidate telemetry collectors. The architects first write the requirement: accept application telemetry from the existing runtime, authenticate to the central gateway, buffer briefly during a network interruption, and expose health information to the on-call team. They do not start with a brand name. They identify the required interfaces and operating constraints.

For each candidate, the team records the project home, current CNCF stage if applicable, supported releases, security reporting process, deployment privileges, and upgrade procedure. It checks which formats and protocols the current application libraries emit. It then deploys each candidate in a nonproduction namespace with representative data and a restricted service account. A test sends a known metric and trace, verifies that the backend receives them, interrupts connectivity, and checks how the collector reports or handles the interruption.

The team also tests operational cases. It upgrades the collector, observes resource use, and confirms that a failed configuration is visible. It reviews whether a node-level component needs broader permissions and whether those permissions can be reduced. If a candidate does not document a relevant behavior, the team records the gap instead of assuming that an advertised protocol covers it.

The architecture decision record contains the workload requirement, the evidence gathered, the selected option, known limitations, the review date, and an exit plan. If the project is in an early maturity stage, the record names an owner and review trigger, such as a required release capability or security process. If a project is graduated, the record still includes the local test results. The maturity label informs the decision but does not replace it.

:::warning Common pitfalls
- Treating appearance in the Cloud Native Landscape as endorsement. Use it for discovery, then evaluate the tool against local requirements.
- Equating CNCF project stage with a commercial support commitment. Check the actual distribution or vendor agreement separately.
- Assuming open source means interoperable. Validate the specific API, identity flow, data format, and version combination.
- Selecting by popularity alone. Review maintenance, security response, operational burden, and upgrade behavior.
- Recording a maturity status without a date. Project status and release information can change, so keep dated evidence.
- Skipping an exit plan. A component becomes a risk when the team cannot migrate data, replace its interface, or recover from abandoned maintenance.
:::

:::exam-lens Exam focus
- Distinguish ecosystem discovery tools from project recommendations.
- Recognize CNCF Sandbox, Incubating, and Graduated as maturity stages with limits.
- Explain why open source status does not by itself establish interoperability or support.
- Identify the evidence needed to evaluate a component for an operational requirement.
- Connect project governance, maintenance, security handling, and upgrade planning to architecture decisions.
:::

```oca-lab
{
  "id": "kcna-arch2b-project-fit",
  "title": "Assess a component for production fit",
  "type": "branch",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The team needs a metrics component for a supported cluster version. Its landscape listing is active, but the project page does not state compatibility for that version. What should procurement and platform engineering do next?",
      "choices": [
        {
          "label": "Review project release and maintenance evidence, ask through the documented channel if needed, and run a controlled compatibility evaluation.",
          "verdict": "best",
          "outcome": "The decision is based on project and environment evidence.",
          "explain": "A bounded evaluation tests the missing compatibility claim while release and maintenance records inform lifecycle risk.",
          "next": "decision"
        },
        {
          "label": "Approve it because landscape inclusion establishes production readiness for every listed environment.",
          "verdict": "avoid",
          "outcome": "The version-specific risk remains open.",
          "explain": "A landscape helps map an ecosystem; it does not certify local compatibility or satisfy the team’s support criteria."
        }
      ]
    },
    "decision": {
      "prompt": "The evaluation works on the current cluster, but the project has no documented escalation commitment and the service has a strict response requirement. What decision evidence belongs in the review?",
      "choices": [
        {
          "label": "Record the tested version, operational owner, support gap, upgrade plan, and an alternative or exit condition before approval.",
          "verdict": "best",
          "outcome": "The team can decide with the support limitation visible and managed.",
          "explain": "Local success is relevant but does not create a response guarantee; ownership and exit criteria make the residual risk actionable."
        },
        {
          "label": "Treat successful installation as proof that the project will provide incident response.",
          "verdict": "avoid",
          "outcome": "The support requirement is still unmet.",
          "explain": "Installation testing shows technical behavior in the test environment, not contractual response obligations."
        }
      ]
    }
  }
}
```

:::predict At change review, a proposed observability component is listed in the CNCF landscape and has many integrations, but its latest release notes show no supported compatibility statement for the cluster version in use; what evidence should decide whether it enters the production design?

Require project-specific compatibility and maintenance evidence, then test the component against the organization’s cluster and operational requirements. Landscape placement and integration count help discovery, but do not establish compatibility or support.
:::

## Summary

- Cloud native ecosystem projects serve distinct roles and are combined through interfaces.
- The CNCF Landscape organizes offerings for discovery; it does not decide local suitability.
- CNCF maturity stages are useful signals, not guarantees of support or compatibility.
- Open source licensing and published APIs do not replace integration testing.
- Evaluate maintenance, security, permissions, upgrades, and operating cost alongside features.
- Record evidence, known limitations, ownership, review dates, and an exit path.
