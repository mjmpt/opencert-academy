---
id: ccna-l-5.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.2]
lang: en
title: "Writing prompts for network operations: persona, instructions, output format and data classification"
summary: "How to build a useful prompt for a generative AI system from persona, instructions, context, constraints and output format, how to classify and mask data before sending it, and how to pick the best of several candidate prompts."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-11-25
    expect: ["AI RMF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Troubleshooting Escalation: Fixing a Flapping OSPF Link Without Leaking Router Secrets
An engineer asks an approved enterprise AI assistant to help diagnose why an OSPF adjacency between `R1` and `R2` drops every few minutes. Attempt 1 (`"fix my OSPF"`) yields useless generic advice. Attempt 2 proposes pasting the entire raw `show running-config` (including `enable secret`, TACACS+ keys, and SNMP strings) into a free public chatbot, which the team lead halts immediately. Building an effective, policy-compliant operations prompt requires **five structured components** plus strict **data classification and sanitization**.
:::

## Five components of a high-precision network operations prompt

CCNA v2.0 specifically asks candidates to construct and select optimal operational prompts based on these core building blocks:

| Prompt Component | Purpose | Strong IOS XE Example |
|---|---|---|
| **1. Persona** | Establishes technical role, depth, and platform lens | *"You are a senior network engineer troubleshooting Cisco IOS XE 17 routers."* |
| **2. Instructions (Task)** | Defines the exact objective clearly | *"Diagnose why the OSPF adjacency between R1 and R2 on Gi0/0/1 flaps from FULL to DOWN, and rank likely causes."* |
| **3. Context & Sanitized Data** | Supplies focused, relevant command outputs only | Sanitized `show ip ospf neighbor`, `show ip ospf interface Gi0/0/1` (both peers), and `%OSPF-5-ADJCHG` syslog lines |
| **4. Constraints** | Prevents out-of-scope or wrong-platform guesses | *"Use only valid IOS XE 17 commands. Limit fixes to Gi0/0/1. State explicitly if provided data is insufficient."* |
| **5. Output Format** | Forces actionable, structured output | *"Return a 4-column table: Root Cause, Evidence From Output, Verification Command, Remediation."* |

Including a brief **few-shot example** of one table row further locks down consistent formatting when integrating AI responses into incident tickets.

## Data classification and sanitization before pasting anything

Before sending a single line to an AI assistant, classify every field and confirm the target AI service is contractually approved for that classification level:

| Network Artifact | Typical Data Class | Mandatory Pre-Prompt Handling |
|---|---|---|
| `enable secret`, user hashes, TACACS+/RADIUS keys, IPsec PSKs, private certs, SNMP community strings, API tokens | **Restricted** | **NEVER send**; strip completely before pasting |
| Real public IP blocks, internal hostnames, customer names, site addresses, topology diagrams | **Confidential / Internal** | **Mask with placeholders** (`PUBLIC_IP_1`, `SITE_A`, `R1`) unless using an approved private enterprise AI tenant |
| Targeted `show` outputs with sanitized identifiers | **Internal** | Permitted inside company-approved AI tools |
| Public RFC/protocol questions (`"How does OSPF DR election work?"`) | **Public** | Safe across standard tools |

**Golden exam rule**: a prompt that leaks credentials or unapproved confidential data is **always the wrong answer**, regardless of how detailed or well-formatted the rest of the prompt is.

## Comparing three candidate prompts (exam selection pattern)

```text
Candidate A (FAIL - underspecified):
  "Fix my OSPF."
  -> Zero persona, zero platform, zero device output, zero format.

Candidate B (FAIL - severe security violation):
  "You are a network expert. Here is the full running-config of R1 and R2
   (including enable secret, TACACS+ key, SNMP community). Why does OSPF drop?"
  -> Leaks RESTRICTED secrets and floods context with irrelevant config lines.

Candidate C (BEST CHOICE):
  Persona: Senior network engineer troubleshooting Cisco IOS XE 17.
  Task: Explain why OSPF between R1 and R2 on Gi0/0/1 flaps from FULL to DOWN; rank causes.
  Data (masked): show ip ospf neighbor, show ip ospf interface Gi0/0/1 (both sides),
                 and timestamped %OSPF-5-ADJCHG logs (all keys/secrets stripped).
  Constraints: IOS XE 17 commands only; scope limited to Gi0/0/1; state missing evidence.
  Output: Markdown table (Cause | Evidence | Verify Command | Fix).
```

### Collecting focused evidence and verifying AI hypotheses

Rather than dumping a 1,500-line running configuration, pull only scoped outputs (`show ip ospf neighbor`, `show ip ospf interface Gi0/0/1`, `show logging | include ADJCHG`), strip any authentication keys, mask real IPs, and then **treat every AI conclusion as a hypothesis**:
- If the assistant ranks **Hello/Dead timer mismatch** #1 (`R1 Hello 10` vs `R2 Hello 5`), verify directly against raw `show ip ospf interface` before scheduling the fix.
- If it ranks **MTU mismatch** #2, reject that hypothesis immediately if logs prove neighbors already reached `FULL` before dropping (MTU mismatches stall in `EXSTART`/`EXCHANGE`, not after `FULL`).

:::predict Choose the best prompt option before checking:
You must pick between (1) a 400-word prompt with persona, constraints, table format, and the complete unsanitized `running-config` pasted into a public chatbot, OR (2) a 90-word prompt in the approved enterprise AI tool containing persona, specific task, sanitized `show ip ospf interface` outputs, IOS XE constraints, and a requested table format.
**Option 2 wins.** Prompt quality is measured by **specificity, data safety, and structure**, never raw word count. Pasting unsanitized secrets into a public chatbot immediately disqualifies Option 1.
:::

:::warning Common AI prompting pitfalls in network operations
- **Writing vague one-liners (`"fix my VLAN"`)**: omits platform, topology, and `show` evidence, yielding generic guesses.
- **Pasting complete `show running-config` dumps**: leaks restricted keys/hashes and buries the actual fault in noise.
- **Omitting platform/version constraints**: causes models to output NX-OS, Junos, or deprecated IOS 12 syntax on an IOS XE 17 box.
- **Skipping the output format specification**: produces walls of prose instead of copy-ready verification tables or pre/post-check lists.
- **Blindly executing AI-generated commands**: always verify hypotheses against real device output and test in a lab before production change windows.
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.2 AI prompting checklist
- Construct and evaluate operational prompts across all five components: **Persona, Instructions/Task, Context/Data, Constraints, and Output Format**.
- Apply **data classification** (`Public`, `Internal`, `Confidential`, `Restricted`), stripping all secrets/keys and masking sensitive identifiers before submission to approved tools.
- Select the optimal candidate prompt among multiple options by balancing completeness, specificity, and data security, then validate AI output as a testable hypothesis.
:::
