---
id: ccna-l-5.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.1]
lang: en
title: "Agentic AI in network operations"
summary: "What AI agents do differently from chatbots, where they help network operations teams, how to evaluate an agent's recommendation, and the controls that keep agents safe in production networks."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/ai-agent-design-patterns
    title: "AI agent orchestration patterns (Microsoft Learn)"
    checked: 2026-11-25
    expect: ["agent"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-11-25
    expect: ["AI RMF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief NOC Triage Review: Evaluating an AI Agent's Proposal to Bounce a Live Branch WAN Link
At 09:40 a branch WAN packet-loss alert triggers a pilot AI operations agent. Within two minutes it polls router interface counters, checks the change calendar, queries the carrier portal, and posts a diagnosis: "Rising CRC errors on `Gi0/0/0` since 08:55; likely physical fault. Recommended action: `shutdown` / `no shutdown` the interface and open a carrier ticket." Before executing anything, the CCNA engineer on shift must audit both the agent's evidence and the operational risk of its proposed action.
:::

## Generative AI chatbot vs Agentic AI system

CCNA v2.0 tests the architectural shift from passive chat assistants to autonomous, tool-calling **agentic AI** workflows:

| Dimension | Generative AI Assistant (Chatbot) | Agentic AI System (Network Agent) |
|---|---|---|
| **Initiation** | Waits for a human prompt | Triggered by a **goal, alert, or webhook** |
| **Data reach** | Limited to text pasted into chat | Calls **external tools/APIs** (RESTCONF/NETCONF, monitoring, ticketing, CMDB, carrier portals) |
| **Execution loop** | Single-turn answer | Multi-step **plan -> call tool -> observe -> decide next step** loop (or multi-agent **orchestration**) |
| **Output** | Advisory prose | Correlated evidence, tickets, remediation drafts, or gated actions |

### High-value NOC tasks suited for AI agents

- **Alert triage & correlation**: pulls counters, syslog, recent config diffs, and change windows into a single shift brief within seconds.
- **Read-only multi-device diagnostics**: compares interface errors, OSPF neighbors, or BGP peers across dozens of routers against historical baselines.
- **Documentation & drift auditing**: flags switches drifting from golden VLAN, NTP, or AAA templates.
- **Change preparation**: drafts pre-checks, configuration diffs, post-checks, and rollback commands for human sign-off.

## Six-point rubric for evaluating any AI agent recommendation

Language models can **hallucinate** non-existent IOS XE syntax, reason cleanly over stale/incomplete telemetry, or pair a valid root cause with a destructive fix. Audit every recommendation against six checks before acting:

| Verification Check | Concrete Question to Ask |
|---|---|
| **1. Evidence** | Does raw device output (`show interfaces`, `show logging`) actually confirm every claim? |
| **2. Completeness** | Did the agent inspect **both ends** of the link (local router + far-end CPE/switch)? |
| **3. Blast-radius scope** | Is the fix localized to one interface, or does it issue a risky global/process reset? |
| **4. Risk & rollback** | Does the proposed step cause an immediate outage, and is a tested rollback ready inside a change window? |
| **5. Platform accuracy** | Is every suggested CLI command valid on this exact **IOS XE version and hardware model**? |
| **6. Change policy** | Does production policy require a human-approved CAB / change ticket? |

### Applying the rubric to the 09:40 WAN recommendation

| Agent Claim / Proposal | Engineer Verification | Verdict |
|---|---|---|
| `4,812 CRC` errors rising since 08:55 on `Gi0/0/0` | Verified live via `show interfaces Gi0/0/0` (`Full-duplex, 1000Mb/s, 4812 CRC`) | **Confirmed** |
| No scheduled changes; carrier status clean | Verified against change calendar & portal | **Confirmed** |
| Likely Layer 1 physical fault | Agent **did not check far-end CPE counters** | **Incomplete (verify far end)** |
| **Proposed: `shutdown` / `no shutdown` `Gi0/0/0`** | Drops 100% of live branch traffic immediately and **cannot clean a dirty fiber optic or fix a damaged cable** | **REJECTED** |
| Proposed: open carrier ticket | Low risk, proper next escalation step + schedule window to clean/reseat SFP & clear counters | **APPROVED** |

Because the agent omitted far-end counter inspection and proposed a traffic-dropping interface bounce on a dirty optical link, the engineer rejects the `shutdown` / `no shutdown` step while approving carrier ticket creation inside the monitoring workflow.

## Multi-agent orchestration, RBAC enforcement, and failure modes

Production NOC architectures often split work across specialized agents coordinated by an **orchestrator** (for example, a Triage Agent triggers a Telemetry Collector Agent over RESTCONF/read-only SSH, hands correlated data to a Root-Cause Diagnostics Agent, and routes a structured draft to a Change-Ticket Agent). Passing strict **JSON schemas** between agents prevents free-form prose errors from compounding downstream, while terminating the loop cleanly after a fixed retry budget avoids infinite tool-call loops against busy routers.

Bind every agent service account to a **read-only TACACS+ privilege profile** (`aaa authorization commands`) that explicitly permits `show` and `ping`/`traceroute` probes while denying `configure terminal`, `clear`, `debug`, and `reload`. Separating read credentials from write credentials ensures that even a prompt-injection payload hidden inside a BGP description or syslog message cannot trick the agent into altering live production state.

### Recognizing subtle agent failure modes before trusting output

- **Stale or cached telemetry**: an agent reading an NMS polling database updated every 5 minutes can mistake a recovered link for an active outage unless it checks live timestamps via `show interfaces` or `show clock`.
- **Single-sided fault attribution**: CRC and input errors on local `Gi0/0/0` frequently stem from a failing far-end SFP, duplex mismatch, or carrier fiber splice; bouncing the local port fixes neither.
- **Cross-OS command hallucination**: models trained on mixed documentation sometimes propose Cisco NX-OS or classic IOS 12 syntax (`show interface status` flags or non-existent pipe filters) on an IOS XE 17 router.
- **Asymmetric path blindness**: in dual-ISP or ECMP topologies, checking only one router's interface counters misses drops occurring on the return path.

### Exam-option differentiation: chatbot vs agentic AI vs safe autonomy

- **Question contrasts single-turn Q&A with a goal-driven loop calling RESTCONF, syslog, and ticketing APIs**: choose **Agentic AI** (plan -> tool call -> observe -> decide).
- **Pilot agent proposes a high-blast-radius command (`clear ip ospf process`, `reload`, or `shutdown` on a live WAN uplink)**: choose **human review, read-only verification on both link ends, and change-window approval** rather than automated execution.
- **Need to verify whether an agent output is trustworthy**: prioritize **live device CLI/API evidence, blast-radius check, platform syntax check, and rollback readiness** over fluent confidence in the agent's summary.

## Production guardrails and graduated autonomy levels

Following governance principles such as the **NIST AI Risk Management Framework (AI RMF)**, safe network teams enforce five technical controls:
1. **Least privilege (read-only default)**: bind agents to read-only RBAC/TACACS+ credentials; require **human-in-the-loop approval** for any write operation.
2. **Hard guardrails**: command allowlists, mandatory ticket IDs for production writes, rate limits, and hard blocks on core/routing-process resets.
3. **Immutable tool-call audit logging**: record every API/CLI call, prompt, input payload, and output for incident forensics.
4. **Data-classification boundaries**: never send secrets (enable secrets, TACACS+ keys, SNMP strings, private keys) to unapproved external AI endpoints.
5. **Graduated autonomy ladder**: start at Level 1 (*observe & summarize*) -> Level 2 (*recommend actions for humans*) -> Level 3 (*execute after explicit human approval*) -> Level 4 (*autonomous only for narrow, low-risk, reversible actions like opening tickets or collecting extra logs*).

An AI agent detects an OSPF neighbor flap on `CORE-R1` and recommends running `clear ip ospf process` immediately at 10:30 AM to "reset adjacency state cleanly."

:::predict Evaluate this agent action before approving:
**Reject immediately.** `clear ip ospf process` tears down **every OSPF neighbor across the entire router** (massive blast radius during business hours) without first checking single-interface root causes (`show ip ospf interface`, MTU mismatch, physical CRC errors, or timer mismatch).
:::

:::warning Common Agentic AI operational pitfalls on CCNA 200-301 v2.0
- **Treating fluent AI prose as verified truth**: always cross-check cited metrics directly on the router/switch CLI.
- **Granting write/config privileges to a brand-new pilot agent**: start strictly read-only with human-in-the-loop approval gates.
- **Overlooking incomplete tool visibility**: an agent that only queries one end of a link can miss a far-end duplex/optic fault.
- **Executing hallucinated IOS commands without platform validation**: verify exact syntax against platform docs or a lab before production cutover.
- **Sending unsanitized running-configs with secrets to external AI services**: violates confidentiality and data-classification policy.
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.1 Agentic AI checklist
- Contrast passive generative chatbots against tool-using, goal-driven **Agentic AI** systems and multi-agent orchestration.
- Identify high-value NOC agent use cases (alert triage, read-only baseline diagnostics, drift detection, change/rollback drafting).
- Evaluate agent recommendations systematically for evidence, completeness, blast radius, risk/rollback, platform accuracy, and change policy, and apply least-privilege, approval, logging, data-handling, and NIST AI RMF controls.
:::
