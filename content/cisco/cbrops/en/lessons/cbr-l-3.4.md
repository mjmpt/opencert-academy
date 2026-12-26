---
id: cbr-l-3.4
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-3.4]
lang: en
title: "Evidence types: best, corroborative and indirect evidence, and disk images"
summary: "How to classify evidence from logs and artifacts as best evidence, corroborative evidence or indirect (circumstantial) evidence, how altered and original disk images relate to best evidence, and how hashing proves an image is unchanged."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response"
    checked: 2026-11-25
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/hash_function
    title: "Hash function (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["hash"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail company suspects that a store manager deleted sales records to hide cash theft. HR wants to dismiss him and the legal team wants to know whether the evidence would support a police report. The SOC has collected a forensic image of the store's point-of-sale back-office PC, database audit logs, badge access logs for the back office, and a camera timestamp from the night in question. The legal counsel asks the analyst to label each item: which is best evidence, which corroborates it, and which is only indirect.
:::

## What you need to know

### Why evidence types matter

Investigations often end in decisions with consequences: dismissal, legal action, regulatory reports, insurance claims. The weight of a conclusion depends on the quality of its evidence. Analysts should know how each piece would be viewed by a lawyer or a court, even if most SOC cases never reach one. NIST SP 800-86 describes integrating forensic techniques into incident response so that data is collected and handled in a way that preserves its value.

### Best evidence

**Best evidence** is the most reliable, original form of evidence: the original document, the original device, or an exact, verified copy of it. In digital forensics, the original drive is the best evidence, and a forensic **bit-for-bit image** whose hash matches the original is accepted as a true copy. Best evidence proves a fact directly, without needing assumptions.

Example: the database audit log, preserved in its original form and verified with a hash, showing the manager's account running `DELETE FROM sales WHERE store_id=118 AND date='2026-11-02'` at 23:41.

### Corroborative evidence

**Corroborative evidence** supports or confirms other evidence. It does not prove the fact alone but strengthens the conclusion by agreeing with the best evidence from an independent source.

Example: badge logs showing the manager's badge entered the back office at 23:35 and left at 23:52, and a camera recording showing someone at the back-office PC at 23:40. They corroborate that the person was there when the deletion happened.

### Indirect (circumstantial) evidence

**Indirect evidence**, also called circumstantial evidence, does not prove a fact directly but allows a conclusion to be inferred. It relies on reasoning and is weaker alone.

Example: the manager recently had financial problems, or his account had searched the help system for "how to delete transactions" the week before. These suggest motive or intent but do not prove he deleted the records.

### Altered and original disk images

- An **original disk image** is a bit-for-bit copy of a drive made with a write blocker, with hashes calculated at acquisition. If the hash of the image matches the hash of the original drive, the image is accepted as equivalent to best evidence.
- An **altered disk image** is any image that has been changed after acquisition (for example, by mounting it read-write, or by an analysis tool writing to it). Its hash no longer matches, so it cannot be presented as a true copy. Analysts work on **working copies** and keep the verified original image untouched.

### Hashing for integrity

A **hash function** maps data of any size to a fixed-size value; any change to the data changes the hash. Investigators record the SHA-256 (often also MD5 or SHA-1 for compatibility) of the original drive and the image at acquisition, and verify again before analysis and before presenting evidence. Matching hashes show the evidence has not changed.

### Classifying evidence from logs

| Evidence | Type | Reason |
|---|---|---|
| Original database audit log entry, hash verified | Best | Direct, original record of the deletion |
| Verified forensic image of the PC showing the same session | Best (true copy) | Hash matches original drive |
| Badge access log | Corroborative | Independent source placing the person at the scene |
| Camera timestamp | Corroborative | Independent confirmation of presence |
| Search history for "delete transactions" | Indirect | Suggests intent, does not prove the act |
| Financial difficulties | Indirect | Motive only |
| Screenshot of the audit log emailed by a colleague | Weaker copy | Not the original; could be altered; needs the original |

## How it works in practice

The analyst prepares the evidence summary for legal counsel.

```text
Evidence register: case HR-SEC-2026-114

E-01  Database audit log export (original server log file)
      SHA-256 at collection: 4d2a...91fe   verified 2026-11-24: match
      Content: 2026-11-02 23:41:07 user=mgr118 DELETE FROM sales WHERE store_id=118 ... rows=37
      Type: BEST EVIDENCE

E-02  Forensic image of BO-PC-118 (write blocker, dd format)
      Source drive SHA-256: a71c...0b3d   Image SHA-256: a71c...0b3d   -> match
      Content: Windows logon by mgr118 at 23:37; SQL client history shows the DELETE
      Type: BEST EVIDENCE (verified true copy)

E-03  Badge system log
      2026-11-02 23:35:12 badge 40118 (mgr118) GRANTED back office
      2026-11-02 23:52:40 badge 40118 EXIT
      Type: CORROBORATIVE

E-04  Camera timestamp (back office, still frame 23:40)
      Type: CORROBORATIVE (identity of person not clear from image)

E-05  Browser history on BO-PC-118: search "how to delete transactions" 2026-10-27
      Type: INDIRECT

Working copy: E-02-WC1 (analysis performed here; original image sealed)
```

### Testing the story

Legal counsel asks: "Could someone else have used the manager's account?" The analyst checks: the account logged on at the console, the badge shows his card at the door, and no other badge entered. That corroboration makes shared credentials less likely, though not impossible. The analyst states the conclusion with that caveat.

### What would weaken the case

If the analyst had opened the original image in a tool that wrote to it, its hash would no longer match. It would become an altered image and lose its status as a true copy. That is why the register shows analysis on a working copy.

### Reconcile two evidence transfers
An examiner receives a sealed drive at 14:10. The case record lists the drive serial number, the acquisition time and a digest for the image. A second entry lists a working copy under a different filename. Its digest matches, but the transfer form omits the receiving analyst.

Treat the content check and the custody gap separately. The matching values support using the copy as a representation of the recorded bytes. They do not identify the person who received it. Preserve both entries and ask the evidence custodian to reconcile the missing receipt against the access register. Record any correction with its author, time and basis. If the recipient cannot be established, leave the limitation visible to the case reviewer. Renaming the copy to match the image would do nothing to resolve the missing transfer.

:::predict The database audit log is an original export with a recorded hash, the forensic image hash matches its source drive, and the badge record places the manager onsite. How should these items be classified?
The audit log and verified image are best evidence, while the badge record is corroborative evidence that supports the timeline without proving who used the account.
:::

```oca-lab
{
  "id": "cbrops-l-3.4-case-branch",
  "type": "branch",
  "title": "Preserve and classify case evidence",
  "prompt": "Use the case evidence at each step. Choose the supported defensive administration action.",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "An evidence drive has a verified forensic image. A badge log places the account owner in the building. How should the analyst proceed?",
      "choices": [
        {
          "label": "Preserve the original hashed image and analyze a working copy; document the badge record as corroboration, not proof of account use.",
          "next": "confirm",
          "verdict": "best",
          "outcome": "The source remains available for independent review.",
          "explain": "A working copy protects the original. A badge event establishes physical presence at a reader, not who submitted a database command."
        },
        {
          "label": "Analyze the original image directly and treat the badge swipe as conclusive identity evidence.",
          "verdict": "avoid",
          "outcome": "The original image and the attribution claim are both at risk.",
          "explain": "Direct analysis can alter the evidence. A person inside the building might never have used the account."
        }
      ]
    },
    "confirm": {
      "prompt": "The database audit names an account. What should the report say about the individual?",
      "choices": [
        {
          "label": "Record the account and event time, link the audit record and keep personal attribution open.",
          "verdict": "best",
          "outcome": "The report distinguishes account use from identity.",
          "explain": "A reviewer can trace the action without assuming the person who used the badge controlled the session."
        },
        {
          "label": "Identify the badge holder as the operator without additional session evidence.",
          "verdict": "avoid",
          "outcome": "The finding overstates the badge log.",
          "explain": "The badge reader has no evidence about the keyboard or session."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Working on the original image.** Always analyze a working copy; keep the verified original sealed.
- **Not recording hashes at collection.** Without them you cannot prove the evidence is unchanged.
- **Relying on indirect evidence alone.** Motive and search history do not prove the act.
- **Using screenshots instead of originals.** Copies without integrity proof carry less weight.
- **Overstating conclusions.** Say what the evidence shows and where it has gaps.
:::

:::exam-lens Exam focus
- Classify evidence as best, corroborative or indirect from a description or log.
- Distinguish an original (verified) disk image from an altered image.
- Explain how hashing preserves and proves evidence integrity.
:::

## Summary

- Best evidence is the original, or a verified exact copy, and proves a fact directly.
- Corroborative evidence independently supports other evidence.
- Indirect evidence supports an inference but does not prove the fact.
- A hash-verified original image is a true copy; an altered image is not.
- Analyze working copies and record hashes at every step.
