---
id: dbx-l-2.4
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-2.4]
lang: en
title: "Writing chunked text into Delta Lake tables in Unity Catalog"
summary: "Chunk tables in Unity Catalog replace divergent notebook copies. Stable keys make document refresh and withdrawal safe operations. Validation belongs before the write, not after consumers complain. Write mode is a consequence of key design and job scope. Chunks inherit the sensitivity of their source documents."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/delta/
    title: "What is Delta Lake in Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Delta Lake"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
    title: "What is Unity Catalog (Databricks docs)"
    checked: 2026-12-10
    expect: ["Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Chunks now exist in notebook memory with text and metadata, but three teams need the same corpus for experiments, index builds, and evaluation. Copies in personal notebooks diverge within days. The engineer must define the operations and sequence that persist chunks as a governed Delta Lake table in Unity Catalog, with stable keys and a refresh path for changed documents.
:::

## What you need to know

### Persist chunks as a governed table, not notebook state

Unity Catalog governs tables with catalog, schema, and table names, plus privileges that decide who may read or write. Delta Lake provides the table format Databricks manages for these workloads. Writing chunks into such a table turns a notebook artefact into a shared, queryable, permissioned asset that index builds and evaluations can consume identically. The sequence matters: extract, filter, chunk, attach metadata, then write with a defined mode. Writing before metadata is attached, or overwriting without keys, creates a table that looks complete and behaves badly on refresh. Exam stems citing divergent notebook copies point directly at this persistence step.

### Design keys before choosing a write mode

A chunk table needs a stable identity per chunk, usually a document identifier plus a chunk sequence within that document. Stable keys make refreshes safe: a changed document can replace its chunks, a withdrawn document can delete its chunks, and unchanged documents stay untouched. Without keys, overwrite mode is the only option and every refresh rebuilds everything, while append mode duplicates content on every run. Decide the key design before the write call, because the write mode is a consequence of the key design. Stems that describe duplicated answers after re-ingestion are describing missing keys, however the pipeline was written.

### Write in one controlled sequence

A sound sequence extracts documents, filters extraneous content, chunks with metadata, validates the batch, and writes it to the target table. Validation checks include non empty text, present metadata fields, and expected document counts. The write itself can use overwrite for a full rebuild of a defined table or append for incremental batches under controlled job semantics, and the choice should be stated with its reason. In Spark code on Databricks, a DataFrame write with format delta and a table name is the direct expression of the final step. Exam options often scramble this order, such as indexing before persisting or writing before filtering, and the scramble is the error to spot.

### Governance follows the data into the table

Once chunks live in Unity Catalog, catalog and schema privileges govern who can read them, and those privileges should mirror who may see the source documents. A chunk derived from a restricted manual inherits the sensitivity of that manual. Lineage from source tables through the chunk table to an index built from it lets owners trace why a passage can be retrieved. Treat the chunk table as a published dataset with an owner, a refresh schedule, and a retention rule, not as temporary scratch output. Stems mentioning leakage through a shared notebook copy are contrasting ungoverned persistence with exactly this governed table.

## How it works in practice

The example writes a small DataFrame of chunks to a Unity Catalog table using the Delta format. Keys are built before the write, so a later refresh can target whole documents.

```python
rows = [
    ("manual-42", 0, "heading path text", "manual-42.md", 3),
    ("manual-42", 1, "procedure step text", "manual-42.md", 4),
]
columns = ["doc_id", "chunk_seq", "text", "source_path", "page"]
chunks = spark.createDataFrame(rows, columns)
chunks.write.format("delta").mode("overwrite").saveAsTable(
    "main.rag.manual_chunks"
)
```

Read the sequence rather than the API. Rows carry doc_id and chunk_seq before any write happens, which is what makes a document level refresh possible later. The table name uses the catalog dot schema dot table form that Unity Catalog expects. In a real pipeline the overwrite shown here would be scoped by the job design, replacing the intended partition or document set under a controlled schedule rather than clobbering unrelated data. When you explain this lesson in a review, emphasise keys first, validation second, write mode third. That order is the assessed sequence in this objective.

Refresh rehearsal belongs in the first production week for chunk tables. Take one source document, change a paragraph, run the refresh path, and verify through a query that retrieval now returns the new wording and not both versions side by side. Then withdraw a test document and confirm its chunks disappear from the table and from index results after sync. These two drills exercise keys, write scope, and deletion behaviour while the stakes are still synthetic. Teams that skip refresh rehearsal usually discover key design faults during a real correction, when both versions of a policy answer questions in parallel and nobody can say which copy the model saw last.

### Comparison

| Sequence step | Decision made there | Failure if skipped |
| --- | --- | --- |
| Extract and filter | Which documents and lines enter | Junk and stale text reach the table |
| Chunk with metadata | Boundaries plus doc keys and locations | Unkeyed chunks that cannot refresh safely |
| Validate the batch | Counts, fields, and empty text checks | Bad batches published to every consumer |
| Write to Unity Catalog | Mode chosen from key design | Divergent copies or duplicated chunks |

Write mode follows key design. Append without keys duplicates, and overwrite without scope destroys unrelated documents.

A second run writes another copy of every paragraph in a revised manual. Compare the source identifier, revision and chunk position in the two runs. Decide whether the table should retain history or expose only the current revision. Verify that repeating the same input produces the intended record count and preserves the source link.

:::predict Three teams need the same chunks for experiments, index builds, and evaluation. Personal notebook copies diverge, and a corrected source document must replace old chunks. What persistence contract is missing?
Write validated chunks to a governed Delta Lake table in Unity Catalog with stable document and chunk keys, source metadata, and a refresh path. Reconcile replacements and removals by key rather than appending another copy. This makes shared reads and corrections repeatable.
:::

```oca-lab
{
  "id": "dbx-genai-2-4-delta-refresh",
  "type": "branch",
  "title": "Persist and refresh shared chunks",
  "start": "write",
  "nodes": {
    "write": {
      "prompt": "Three teams need the same chunk corpus for experiments, index builds, and evaluation. Notebook copies diverge, and each chunk currently lacks a stable source key. What should the engineer do before sharing the corpus?",
      "choices": [
        {
          "label": "Keep each notebook copy and tell teams to compare them before index builds.",
          "verdict": "avoid",
          "outcome": "The corpus remains divergent and hard to refresh",
          "explain": "Manual comparison does not provide a shared source of truth or a reliable way to identify replaced chunks."
        },
        {
          "label": "Write validated chunks to a governed Delta table in Unity Catalog with stable document and chunk keys plus source metadata.",
          "verdict": "best",
          "outcome": "Teams can consume one governed, traceable corpus",
          "explain": "Stable keys and metadata support shared reads, evaluation, and later refresh. Validation before publication prevents a bad batch from reaching every consumer.",
          "next": "correction"
        }
      ]
    },
    "correction": {
      "prompt": "A source document is corrected and re-ingested. The new chunks are appended, leaving old chunks under the same document. What should the refresh path do?",
      "choices": [
        {
          "label": "Append every correction and rely on retrieval ranking to choose the newest wording.",
          "verdict": "avoid",
          "outcome": "Contradictory versions remain eligible for retrieval",
          "explain": "Ranking does not establish which version is authoritative. Superseded chunks should be removed or marked through the defined refresh path."
        },
        {
          "label": "Use the stable document and chunk keys to replace the affected version, and remove superseded chunks under the approved rule.",
          "verdict": "best",
          "outcome": "Consumers see the corrected version without stale duplicates",
          "explain": "The refresh design must handle both replacement and removal. Stable keys let the team reconcile the changed document instead of exposing old and new wording together."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Keeping chunks only in notebook memory while teams build divergent private copies.
- Appending reruns without stable document and chunk keys, duplicating evidence.
- Writing before filtering, chunking, metadata, and validation steps complete.
- Ignoring Unity Catalog privileges for chunks derived from restricted sources.
- Treating overwrite as a harmless default without scoping what it replaces.
:::

:::exam-lens Exam focus
- Persist chunks as a Delta Lake table governed in Unity Catalog.
- Design stable document and chunk keys before choosing a write mode.
- Order extraction, filtering, chunking, validation, and write correctly.
- Apply source sensitivity and lineage discipline to the chunk table.
:::

## Summary

- Chunk tables in Unity Catalog replace divergent notebook copies.
- Stable keys make document refresh and withdrawal safe operations.
- Validation belongs before the write, not after consumers complain.
- Write mode is a consequence of key design and job scope.
- Chunks inherit the sensitivity of their source documents.
