---
id: dbx-l-4.11
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.11]
lang: en
title: "Configuring a persistent store for intermediate memory and structured information"
summary: "Sessions hold one interactions working state across restarts. Durable memory persists knowledge across conversations under consent and retention rules. Structured stores, not prompt prose, are the system of record. Keys and idempotent writes make resume and retry safe. Deletion paths are part of state configuration, not later polish."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/custom-agents/stateful-agents
    title: "Agent memory and sessions (Databricks docs)"
    checked: 2026-12-10
    expect: ["Agent memory and sessions"]
  - url: https://docs.databricks.com/aws/en/delta/
    title: "What is Delta Lake in Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Delta Lake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A multi step assistant loses context between stages. Tool results, user preferences learned in one session, and intermediate reasoning state live only in prompt text, so a restart or a longer conversation corrupts the workflow. The engineer must configure a persistent datastore for intermediate memory and structured information, with sessions scoped to one interaction and durable memory governed separately.
:::

## What you need to know

### Sessions and memory are different scopes of state

Session state holds the working context of one interaction, such as messages, tool calls, and intermediate results that must survive restarts within that conversation. Durable memory holds knowledge that should persist across conversations, such as user preferences or learned facts, under governance the owner controls. Conflating the scopes either loses working state on restart or leaks one conversations content into every future conversation. Databricks agent guidance separates sessions and memory stores with managed backends, and the scoping distinction is the design core. Exam stems describing lost intermediate state point at session persistence, while stems describing unwanted carryover of preferences point at memory scope control.

### Structured state belongs in tables and stores, not prompt prose

Intermediate results that later stages consume should be stored as structured records with keys, fields, and retention, in governed tables or the managed session and memory stores the platform provides. Prompt text is a rendering of selected state for the model, never the system of record. Structured storage enables resume after failure, audit of tool results, and selective replay of the fields a stage needs. Stems describing important values surviving only inside a long prompt are describing fragile state design. The fix is a named store with a key design, written by stages and read by stages under explicit contracts.

### Retention and privacy follow the state classification

Session transcripts and durable memories can contain personal or sensitive information, so retention periods, reader permissions, and deletion paths must be stated when the store is configured. A store without a deletion path turns withdraw consent and correction requests into archaeology. Governance placement in Unity Catalog or the managed agent stores determines who can query the state and how long it lives. Exam scenarios mentioning indefinite intermediate logs or memories following users across contexts without consent are testing retention discipline. Name the owner, the retention rule, and the deletion path beside the store design, or the design is incomplete.

### State design connects stages by keys, not by memory of the reader

Each stage writes results under a session or conversation key, and later stages read by that key, so any worker can resume the workflow. Idempotency matters when a stage retries: writes should overwrite or upsert by key rather than append duplicates that the next stage reads twice. Schema discipline for structured information follows the chunk table pattern from domain two, with identifiers first and payload fields second. Exam options that rely on a single long lived process remembering everything fail the restart test. State the key, the writer stage, the reader stages, and the retry behaviour, and the datastore design is complete.

## How it works in practice

The example models session and memory records as keyed dictionaries. A production design binds those records to the managed stores and governed tables the workspace provides.

```python
session = {
    'session_id': 's-1042',
    'stage_results': {'warranty': {'in_warranty': True}},
}

memory = {
    'user_id': 'u-77',
    'preferences': {'region': 'eu', 'language': 'en'},
}

def resume_stage(session_record, stage_name):
    return session_record['stage_results'].get(stage_name)
```

The two records live at different scopes for a reason. The session record carries intermediate stage results under a session key, so a restarted worker can resume at the compatibility check instead of redoing the warranty lookup. The memory record carries durable preferences under a user key, governed by retention and consent rules, and never silently merged into unrelated sessions. Readers fetch by key rather than by rereading prompt history. Reviewers should ask for the key design, retry behaviour, retention rule, and deletion path for every store in the proposal. Missing any answer locates the state fault the exam stem planted, whether the symptom is lost context, duplicated retries, or privacy carryover.

Session store sizing and retention deserve operational attention alongside logical design. Long lived sessions accumulate tool results and transcripts, so the design states maximum session lifetime, archival behaviour for completed interactions, and capacity alerts for the store. Memory stores grow user by user, making per user deletion and export path testing a recurring duty rather than a launch task. These operational clauses rarely appear in demos, which is why exam scenarios encode state faults as unbounded growth or undeletable histories. Configure retention and deletion at creation, monitor store growth by scope, and rehearse a user deletion before regulators ask for proof.

### Comparison

| State scope | Key | Writes and reads |
| --- | --- | --- |
| Session state | Session or conversation identifier | Stages write results, later stages resume by key |
| Durable memory | User or agent identifier under consent rules | Preferences persist across conversations deliberately |
| Structured tables | Domain keys such as ticket or document ids | Governed intermediate records for audit and replay |
| Prompt rendering | Selected fields from stored state | Model sees a view, never the system of record |

Sessions scope one interaction. Memory persists deliberately under governance. Prompts render selected state only.

A customer opens a new support conversation after an earlier case has closed. The assistant still cites the previous delivery address. Inspect how the application selects the conversation key, when stored values expire and which fields should survive closure. Test two conversations for the same customer in parallel. Updating one delivery address should leave the other case unchanged. Confirm that expired data is no longer returned.

:::predict A worker restart loses tool results, retries append duplicates, and user preferences have no deletion path. What state design addresses all three?
Persist stage results by session key with idempotent overwrite or upsert behavior. Store durable preferences separately under a governed user key with access, retention, consent, and deletion rules. Render selected fields into prompts.
:::

```oca-lab
{
  "id": "dbx-genai-4-11-state-store",
  "type": "branch",
  "title": "Persist session state with a deliberate scope",
  "start": "session",
  "nodes": {
    "session": {
      "prompt": "A worker restart loses a warranty lookup result, and a retry appends the same stage result twice. What state-store pattern should the engineer use?",
      "choices": [
        {
          "label": "Write intermediate results under a session key with idempotent overwrite or upsert behavior, then let later stages read by that key.",
          "verdict": "best",
          "outcome": "A restarted stage can resume without duplicating state",
          "explain": "Named persistent state survives worker restarts. Keyed, repeatable writes prevent retries from creating duplicate results for downstream stages.",
          "next": "memory"
        },
        {
          "label": "Keep all prior tool results only in a long prompt and restart the full conversation after failure.",
          "verdict": "avoid",
          "outcome": "Recovery still depends on fragile in-memory prompt history",
          "explain": "Prompt text is not a durable system of record and may be truncated or lost across restarts."
        }
      ]
    },
    "memory": {
      "prompt": "The team also stores user language preferences across sessions. What additional rule must accompany that durable memory?",
      "choices": [
        {
          "label": "Store preferences indefinitely under the session key so any future conversation can reuse them.",
          "verdict": "avoid",
          "outcome": "Session state and durable memory are improperly combined",
          "explain": "Preferences that persist across sessions need a deliberate user scope and governance rules, not an indefinite session record."
        },
        {
          "label": "Define the user key, reader permissions, retention period, consent basis, and tested deletion path.",
          "verdict": "best",
          "outcome": "Cross-session state has an explicit governance lifecycle",
          "explain": "Durable memory can contain personal information. Scope and deletion must be designed with the store rather than added after a request arrives."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Keeping intermediate state only in prompt text that restarts and retries corrupt.
- Merging session working state with durable user memory into one undifferentiated store.
- Appending stage results under retry so later stages read duplicates.
- Configuring retention forever with no deletion path for personal state.
- Letting preferences leak across users or contexts through shared state keys.
:::

:::exam-lens Exam focus
- Separate session scoped working state from durable governed memory.
- Store intermediate results as keyed structured records, rendered into prompts selectively.
- State retention, permissions, and deletion paths for every state store.
- Design keys and retry behaviour so any worker can resume a stage.
:::

## Summary

- Sessions hold one interactions working state across restarts.
- Durable memory persists knowledge across conversations under consent and retention rules.
- Structured stores, not prompt prose, are the system of record.
- Keys and idempotent writes make resume and retry safe.
- Deletion paths are part of state configuration, not later polish.
