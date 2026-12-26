---
id: cissp-l-3.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.2]
lang: en
title: "Security models: Bell-LaPadula, Biba, Clark-Wilson, Brewer-Nash and more"
summary: "The formal models behind confidentiality and integrity rules, explained in plain words."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/reference_monitor
    title: "Reference monitor (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["reference monitor"]
  - url: https://csrc.nist.gov/glossary/term/trusted_computing_base
    title: "Trusted computing base (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["trusted computing base"]
  - url: https://csrc.nist.gov/glossary/term/security_label
    title: "Security label (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["label"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A defense contractor builds a document management system for a program with several classification levels, and a bank builds a trading platform where advisers must not see conflicting clients. In each project, someone asks for a formal reason why the access rules are correct, not just a list of permissions. A junior engineer proposes "let senior staff read everything and write anywhere". The architect explains that formal security models exist to describe, in precise rules, which flows of information are allowed, and that each one protects a different property. The task is to pick the model that matches the requirement, and to know which rule would stop the proposal.
:::

## What you need to know

### Why models

A security model is an abstract description of rules that, when enforced, give a stated security property. Models let designers reason about a system without examining every line of code, and they support evaluation and certification. They are not products. They guide design of access control and information flow.

### Foundational components

- **Subject**: an active entity such as a user or process. **Object**: a passive resource such as a file.
- **Reference monitor**: a concept that mediates every access of subjects to objects. It must be tamper-proof, always invoked and small enough to verify.
- **Security kernel**: the hardware, firmware and software that implement the reference monitor.
- **Trusted computing base (TCB)**: all the components responsible for enforcing security policy. A smaller TCB is easier to assure.
- **Security perimeter**: the boundary between the TCB and the rest.
- **State machine model**: the system is always in a secure state, and every transition keeps it secure. Many models build on this.
- **Lattice model**: security levels form a partial order, and information flows only upward, as in classification labels combined with compartments.

### Confidentiality models

**Bell-LaPadula (BLP)** protects confidentiality in a mandatory access control (MAC) setting.

| Rule | Meaning | Memory aid |
|---|---|---|
| Simple security property | A subject may not read an object at a higher level | No read up |
| Star (*) security property | A subject may not write to a lower level | No write down |
| Strong star property | A subject may read and write only at its own level | Same level for both |
| Discretionary security property | Access also respects an access matrix | Need to know |

BLP prevents a user with secret clearance from copying secret content into a lower-level file. It says nothing about integrity.

### Integrity models

**Biba** reverses the direction to protect integrity.

| Rule | Meaning |
|---|---|
| Simple integrity axiom | No read down: do not read less trustworthy data |
| Star integrity axiom | No write up: do not contaminate more trusted data |
| Invocation property | A subject may not invoke subjects of higher integrity |

**Clark-Wilson** targets commercial integrity. It uses:

- **Constrained data items (CDIs)**: data under integrity control.
- **Unconstrained data items (UDIs)**: input not yet validated.
- **Transformation procedures (TPs)**: the only programs allowed to change CDIs.
- **Integrity verification procedures (IVPs)**: check CDI consistency.
- **Access triples**: user, TP and CDI, so that users reach data only through approved programs.

It enforces well-formed transactions and separation of duties. In plain words: nobody edits the books directly, they use approved procedures, and different people perform parts of a process.

### Conflict of interest and other models

| Model | Purpose | Idea |
|---|---|---|
| Brewer-Nash (Chinese Wall) | Prevent conflicts of interest | Access depends on what the subject already accessed, so touching one client's data blocks access to a competitor's |
| Graham-Denning | Secure creation and deletion of subjects and objects | Eight primitive rights for managing them |
| Harrison-Ruzzo-Ullman (HRU) | Study how rights change | Shows that deciding safety is hard in general |
| Take-Grant | Rights transfer via a graph | Models take and grant of rights between nodes |
| Non-interference | High-level actions must not affect what low-level users see | Prevents covert channels in principle |
| Information flow model | Controls flows by label | Basis of BLP and Biba |
| Access matrix | Rows subjects, columns objects, cells rights | Implemented as ACLs (columns) or capability lists (rows) |
| Lipner | Combines BLP and Biba for commercial needs | Integrity and confidentiality levels together |

### Access control models in practice

| Model | Who decides | Used in |
|---|---|---|
| Discretionary (DAC) | Owner of the object | Common operating systems and file shares |
| Mandatory (MAC) | System policy with labels | Government and high assurance systems |
| Role-based (RBAC) | Roles tied to job functions | Enterprise applications |
| Attribute-based (ABAC) | Policy over user, resource and environment attributes | Cloud, fine-grained access |
| Rule-based | Fixed rules, for example firewall rules | Network devices |

### Evaluation concepts

Systems that claim to enforce a model can be evaluated. Assurance levels describe how much confidence you have that the model is correctly implemented. Covered in the next lesson.

### Covert channels

A covert channel moves information in a way not intended by the designer. Storage channels use shared resources such as file attributes. Timing channels use measurable timing differences. Models with non-interference aim to reduce them.

## How it works in practice

### Matching model to need

| Requirement | Model | Reason |
|---|---|---|
| Keep secret plans from reaching lower clearance users | Bell-LaPadula | Prevents read up and write down |
| Make sure low-trust data does not corrupt a critical control system | Biba | Prevents write up and read down |
| Bank staff can change ledgers only through approved transactions with dual roles | Clark-Wilson | Well-formed transactions and separation of duties |
| Consultants must not advise two competing clients | Brewer-Nash | Dynamic conflict of interest rules |
| Prove that a high security process cannot leak to a low one | Non-interference | Information flow isolation |

### Testing the junior engineer's proposal

"Senior staff read everything and write anywhere" breaks BLP twice. A secret-cleared user reading top-secret is a read-up violation if the person lacks clearance for it. A user who can write anywhere can copy secret data into a public folder, a write-down violation. In Biba terms, wide write rights can destroy trusted data. The fix is to define labels and enforce rules by system policy, not trust.

### A small BLP example

```
Subjects:   Alice (Secret), Bob (Confidential)
Objects:    plan.doc (Secret), memo.txt (Confidential), notice.txt (Public)

Alice reads plan.doc       allowed (same level)
Alice reads memo.txt       allowed (read down)
Alice writes notice.txt    denied  (write down, star property)
Bob reads plan.doc         denied  (read up, simple security)
Bob writes plan.doc        allowed in basic BLP (write up) but may be
                           restricted by integrity needs
```

The last line shows why confidentiality models alone are not enough for integrity and why designs mix models.

### Brewer-Nash walk-through

An adviser first opens Client A (a bank). The system records that she touched bank A. A later request for Client B, a direct competitor, is refused because it would create a conflict. A request for an unrelated retailer is allowed.

:::predict Evidence: A records clerk can view confidential files outside her assigned unit, while a supervisor needs temporary access to one case. Which policy and enforcement checks should be reviewed?
Remove the clerk’s access beyond her assigned unit and scope the supervisor’s temporary grant to the named case, purpose, and time window. Verify both allowed and denied requests, confirm expiry or revocation, and inspect the effective permissions after the change. A ticket alone does not prove that the authorization boundary is enforced.
:::

### Worked example: Applying the decision

Start with the organization’s access policy and the relevant model, then inspect the actual authorization decision. The clerk’s broad access suggests that permissions may not reflect job need. The supervisor’s temporary request needs a case, purpose, duration, and accountable approval. Under role based access control, the assigned role should grant only routine duties. An attribute or relationship check can further restrict a record to the supervisor’s unit or named case. A reference monitor should mediate each request, use current identity and resource attributes, and create an audit event. The test should cover both allowed and denied cases: the supervisor can open the approved case during the window, cannot open unrelated cases, and loses the temporary grant at expiry. A security administrator should verify the effective permission after the change rather than relying only on a ticket saying it was completed. If the application caches authorization data, test how quickly revocation takes effect. Record the request, approver, scope, start and end time, and review outcome. This connects policy, implementation, and evidence without granting a standing exception.



:::warning Common pitfalls
- **Mixing up BLP and Biba directions.** BLP protects secrecy (no read up, no write down). Biba protects integrity (no read down, no write up).
- **Thinking models are products.** They are rule sets to guide design and evaluation.
- **Using DAC where mandatory rules are required.** Owners can share and leak data.
- **Forgetting covert channels.** Formal models do not remove all of them.
- **Assuming one model covers everything.** Real systems combine several.
- **Confusing the reference monitor concept with the security kernel.** The kernel implements the monitor.
:::

:::exam-lens Exam focus
- State the rules of Bell-LaPadula, Biba and Clark-Wilson and match each to its property.
- Recognize Brewer-Nash for conflict of interest and Graham-Denning or Take-Grant for rights management.
- Describe the reference monitor, security kernel and TCB.
- Distinguish DAC, MAC, RBAC and ABAC.
- Identify violations of a model in a short scenario.
:::

## Summary

- Security models express rules that enforce confidentiality, integrity or conflict control.
- BLP: no read up, no write down. Biba: no read down, no write up.
- Clark-Wilson enforces well-formed transactions and separation of duties through CDIs, TPs and IVPs.
- Brewer-Nash handles conflicts of interest dynamically.
- The reference monitor mediates every access and the TCB enforces policy.
- Real systems combine models and still have to deal with covert channels.
