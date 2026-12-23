---
id: cc-l-1.3
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.3]
lang: en
title: "Governance: policies, standards, procedures, guidelines, regulations and frameworks"
summary: "How governance documents fit together (policies, standards, procedures, guidelines), where laws, regulations and contracts come in, and how frameworks such as the NIST Cybersecurity Framework give a structure for the whole program."
origin: ai-draft
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-12-23
    expect: ["cybersecurity framework"]
  - url: https://csrc.nist.gov/glossary/term/security_control
    title: "Security control (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit highlights missing link between policy and daily steps
A logistics startup grows from 20 to 200 employees in a year. Security rules exist only in the CTO's head and in a few chat messages. One team uses 8-character passwords, another uses 16. A new customer, a large retailer, sends a security questionnaire asking for "your information security policy, password standard and incident response procedure". The CTO asks the new security analyst to set up proper governance documents, fast, without writing a 200-page binder nobody reads.
:::

## Separate policies, standards, procedures, guidelines, and regulations

### What governance means

**Governance** is how an organization directs and controls its activities: who decides, which rules apply and how leaders know the rules are followed. Security governance sets the direction for protecting information, assigns responsibility and checks results. It starts with leadership: without management support, security rules are suggestions.

### The document hierarchy

Governance documents form a hierarchy, from broad and stable to specific and changing.

- **Policies**: high-level statements of **intent and direction**, approved by senior management. They say **what** must be achieved and **why**, not how. Example: "All access to company systems must be authenticated and limited to business need." Policies are **mandatory** and change rarely.
- **Standards**: **mandatory** specific requirements that support a policy. They define measurable rules. Example: "Passwords must be at least 14 characters; MFA is required for all remote access." Standards can also mean adopting an external standard, such as an industry encryption standard.
- **Procedures**: **mandatory step-by-step instructions** for doing a task in line with policies and standards. Example: "How to onboard a new employee's account: step 1, receive HR ticket; step 2, create account in the directory, and assign baseline groups." Procedures change when tools change.
- **Guidelines**: **recommended**, **non-mandatory** advice that helps people apply policies when no strict rule fits. Example: "Tips for creating memorable passphrases."
- **Baselines** (often grouped with standards): a minimum configuration that systems must meet, such as a hardened server build.

A simple way to remember: policy says what and why, standard says what exactly, procedure says how, guideline says "consider this".

### Laws, regulations and contracts

Governance must also reflect external requirements:

- **Laws** passed by governments, such as data protection and breach notification laws.
- **Regulations** issued by government agencies to implement laws, often with fines for non-compliance. Examples include health data rules and financial sector rules.
- **Contracts and industry standards**, such as the payment card industry's data security standard, which merchants must follow by agreement with card brands.

Laws and regulations are mandatory. The organization's policies must be consistent with them.

### Frameworks

A **framework** provides a structured set of practices and outcomes for building a security program. Examples:

- The **NIST Cybersecurity Framework (CSF)** organizes cybersecurity outcomes into functions: **Govern, Identify, Protect, Detect, Respond and Recover**. Version 2.0 added Govern to stress leadership, policy and supply chain risk. It is voluntary and widely used.
- **ISO/IEC 27001** specifies requirements for an information security management system, and organizations can be certified against it.
- Catalogues of **security controls**, such as NIST SP 800-53, list specific safeguards to choose from.

Frameworks save work: instead of inventing a program, the organization maps itself against a known structure and finds gaps.

### Roles in governance

- **Board and senior management** approve policies, set risk appetite and are accountable.
- **Security leadership** (such as a CISO) writes and maintains the program.
- **Data and system owners** decide who gets access to their assets.
- **All staff** follow the policies, and acknowledge them, often yearly.

### AI governance

Many organizations now add an **acceptable use of AI** policy: which AI tools are approved, what data may not be entered into them, who reviews AI outputs used in decisions. It follows the same hierarchy, with a policy, standards for approved tools and procedures for requesting a new one.

### Due care and due diligence

Two terms often appear with governance. **Due diligence** is the work of understanding risks and obligations: researching, assessing and planning before acting, such as reviewing a supplier's security before signing. **Due care** is doing what a reasonable organization would do to protect its assets once it knows the risks: applying the controls, keeping them working and acting on findings. Courts and regulators look for both. An organization that wrote a good policy but never applied it showed diligence without care.

### Exceptions

Sometimes a team cannot meet a standard, for example an old machine that cannot support a new password rule. A formal **exception** process records the reason, the risk, any compensating control, the approver and an expiry date. Exceptions without an end date tend to become permanent gaps.

## Align internal governance documents to external frameworks

The analyst drafts a lean set of documents:

```text
Information Security Policy (4 pages, signed by CEO)
  - Purpose, scope, roles, risk approach, consequences of violations
Standards
  - Password and MFA standard: 14+ characters, MFA on all remote and admin access
  - Encryption standard: TLS 1.2+ in transit, full-disk encryption on laptops
  - Acceptable use of AI standard: approved tools list; no customer data in public tools
Procedures
  - Account onboarding and offboarding
  - Incident response procedure
  - Patch management procedure
Guidelines
  - Choosing a passphrase; spotting phishing
Framework mapping
  - NIST CSF 2.0 profile: current vs target for each function
```

### Answering the questionnaire

The retailer's questionnaire now gets real answers: the policy (approved by the CEO), the password standard (with measurable rules) and the incident procedure. The analyst also attaches the CSF profile, showing which areas are mature and which are being improved. The retailer accepts with two follow-up actions.

### Keeping it alive

Each document has an owner and a review date. Policies are reviewed yearly; procedures whenever tools change. New staff acknowledge the policy during onboarding, and the acknowledgment is recorded.

### Trace an external request to evidence

The questionnaire is a useful review test for the new hierarchy. For each request, the analyst should point to the approved policy that establishes the direction, the standard that gives a measurable requirement, and the procedure that tells staff how to follow it. The retailer asks for password and incident documents, so the analyst can identify the password standard and the incident response procedure without sending an unrelated collection of internal files. A short crosswalk can record the request, the matching document, its owner, approval date, review date, and any open exception.

A framework mapping is a separate aid. The CSF profile describes current and target outcomes so leaders can see gaps and prioritize work; it does not certify the startup or replace its internal rules. For example, the analyst can mark that the company has an approved access policy, then show evidence that onboarding follows it and that access reviews have an owner. If a procedure names a tool that has since been replaced, the document owner updates that procedure and its linked training. The policy may remain stable while the technical standard or operating steps change. This keeps the governance set short and makes each external claim traceable to something the company has actually approved and can demonstrate.

:::predict A document specifies that all production passwords must be at least 14 characters and rotates API keys every 90 days. Is that a policy, standard, or guideline?
That is a standard because it sets mandatory, measurable technical requirements that support a higher-level policy.
:::

:::warning Avoid writing tool-specific steps inside high-level policies
- **Putting step-by-step detail in a policy.** Policies should be short and stable.
- **Treating guidelines as mandatory**, or standards as optional.
- **Writing policies leadership has not approved.** They carry no authority.
- **Ignoring laws and contracts** when writing internal rules.
- **Thinking a framework is a law.** Most frameworks are voluntary unless required by regulation or contract.
:::

:::exam-lens Distinguish mandatory documents from advisory guidance
- Distinguish policies, standards, procedures and guidelines by purpose and whether they are mandatory.
- Recognize laws, regulations and contracts as external requirements.
- Describe the purpose of frameworks such as NIST CSF and ISO/IEC 27001.
- Identify who approves and who follows governance documents.

Key takeaways:

- Governance directs and controls security through leadership and documents.
- Policies state intent; standards set specific mandatory rules; procedures give steps; guidelines advise.
- Laws and regulations are mandatory external requirements.
- Frameworks such as NIST CSF give a structure: Govern, Identify, Protect, Detect, Respond, Recover.
- Documents need owners, approval and regular review.
:::
