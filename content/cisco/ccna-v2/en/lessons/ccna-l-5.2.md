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

## Scenario

An engineer wants help from the company's approved AI assistant to explain why two OSPF neighbors keep dropping every few minutes. The first attempt, "fix my OSPF", returns a page of generic advice that does not mention the devices at all. For the second attempt, a colleague suggests pasting the full running configuration of both routers into a free public chatbot, including enable secrets, the TACACS+ key and SNMP communities. The team lead stops that and asks the engineer to write a proper prompt, using only the data that policy allows, and to explain why it is better than both earlier attempts.

## What you need to know

### Why the prompt matters

A generative AI system answers from the instructions and data it receives. A vague prompt produces a vague answer. A prompt with the wrong data can leak secrets. The CCNA v2.0 objective asks you to select a prompt by looking at its components: data classification, output format, persona and instructions.

### Prompt components

| Component | What it does | Example for the OSPF case |
|---|---|---|
| **Persona** | Sets the role and level of expertise the answer should use | "You are a senior network engineer who troubleshoots Cisco IOS XE routers." |
| **Instructions (task)** | Says exactly what to do | "Identify why the OSPF adjacency between R1 and R2 flaps. Rank the likely causes." |
| **Context and data** | Gives the facts needed, and only those | `show ip ospf neighbor`, `show ip ospf interface Gi0/0/1` from both routers, and the matching log lines with timestamps |
| **Constraints** | Limits the answer | "Only use commands valid on IOS XE 17. Do not suggest changes outside interface Gi0/0/1. Say if the data is not enough." |
| **Output format** | Shapes the answer so it is usable | "Return a table with columns: cause, evidence from the output, verification command, fix." |

Some prompts also include an **example** of the expected answer format, which helps the model follow it.

### Data classification before you paste

Most companies classify data, for example public, internal, confidential and restricted. Before sending anything to an AI system, decide which class it belongs to and whether the tool is approved for it.

| Data | Typical class | What to do |
|---|---|---|
| Passwords, enable secrets, pre-shared keys, private keys, SNMP communities, API tokens | Restricted | Never include; remove the lines |
| Public IP addresses, internal hostnames, customer names, site names | Confidential or internal | Mask or replace unless the tool is approved for it |
| Generic command output with masked identifiers | Internal | Usually fine in an approved tool |
| Public documentation, protocol questions | Public | Fine |

Masking means replacing real values with placeholders, such as `PUBLIC_IP_1` for 203.0.113.5 or `SITE_A` for a branch name, and keeping a private note of the mapping. Approved enterprise AI tools often have contractual data protections that public chat tools do not, which is why policy names specific tools.

### Choosing the best prompt

On the exam and at work you may compare several prompts. The best one has:

1. A persona that fits the task.
2. A specific instruction, not "fix it".
3. Only the relevant data, already sanitized.
4. Constraints that match the platform and the change rules.
5. A clear output format.

A long prompt is not automatically better. A prompt that includes secrets is wrong however good the rest is.

### Verifying the answer

AI output can be fluent and wrong. Treat it as a hypothesis. Check commands against documentation or in a lab, and confirm each claimed cause with device output before changing anything in production.

## How it works in practice

### Three candidate prompts

```text
Prompt A
  fix my ospf

Prompt B
  You are a network expert. Here is the full running-config of R1 and R2
  (includes enable secret, tacacs key and snmp community). Why does OSPF drop?

Prompt C
  Persona: You are a senior network engineer troubleshooting Cisco IOS XE 17.
  Task: Explain why the OSPF adjacency between R1 and R2 on interface
        Gi0/0/1 goes from FULL to DOWN every few minutes. Rank likely causes.
  Data (sanitized, hostnames and IPs masked):
        <show ip ospf neighbor, both routers>
        <show ip ospf interface Gi0/0/1, both routers>
        <log lines with %OSPF-5-ADJCHG and timestamps>
  Constraints: Use only commands valid on IOS XE 17. Do not propose changes
        outside Gi0/0/1. State when the data is not enough.
  Output: A table with columns cause, evidence, verification command, fix.
```

Prompt A has no persona, no data, no constraints and no format. Prompt B has a persona and a task, but it sends restricted data to an unapproved tool and includes far more than needed. Prompt C is the best choice: every component is present and the data is classified and masked.

### Collecting focused data

Instead of the whole configuration, the engineer collects only what the question needs:

```text
show ip ospf neighbor
show ip ospf interface GigabitEthernet0/0/1
show running-config interface GigabitEthernet0/0/1
show logging | include ADJCHG
```

Before pasting, the engineer removes any `key`, `secret` or `password` lines from the interface output and replaces addresses with placeholders.

### Reading the answer

The assistant returns a table. Its top cause is mismatched hello and dead timers, with the evidence that R1 shows hello 10 and R2 shows hello 5 in the interface output. The engineer confirms this in the real output, finds a timer change made during last week's test, and schedules the fix. The second cause the assistant lists, an MTU mismatch, does not fit, because the neighbors reach Full before dropping, so the engineer discards it.

## Common pitfalls

- **Writing a one-line prompt with no data.** The answer can only be generic.
- **Pasting whole configurations with secrets**, or using an unapproved public tool for internal data.
- **Leaving out the output format.** You get prose that is hard to act on.
- **Forgetting platform constraints.** The model may suggest commands from another platform or release.
- **Applying the answer without verification.** Check every claim against device output.

## Exam focus

- Identify persona, instructions, context, constraints and output format in a prompt.
- Select the best prompt among several for a network operations task.
- Apply data classification: exclude secrets and mask sensitive identifiers.
- Explain why a defined output format makes answers usable.
- Recognize that AI output must be verified before use.

## Summary

- A good prompt combines persona, specific instructions, relevant data, constraints and an output format.
- Classify data before sending it; secrets never go into a prompt.
- Mask hostnames, addresses and customer names unless the tool is approved for them.
- Choose prompts by completeness and data safety, not by length.
- Treat AI answers as hypotheses and confirm them with device output.
