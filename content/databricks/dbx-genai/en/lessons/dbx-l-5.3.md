---
id: dbx-l-5.3
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-5.3]
lang: en
title: "Using legal and licensing requirements for data sources to avoid legal risk"
summary: "['Licence rights are source admission filters before pipeline work.', 'Permitted uses distinguish internal indexing from customer visible display.', 'Provenance and approver records make rights auditable per source.', 'Display rules follow rights basis per source class.', 'Expiry and takedown withdrawal are rehearsed operational paths.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
    title: "What is Unity Catalog (Databricks docs)"
    checked: 2026-12-10
    expect: ["Unity Catalog"]
  - url: https://www.databricks.com/learn/certification/genai-engineer-associate
    title: "Databricks Certified Generative AI Engineer Associate (Databricks)"
    checked: 2026-12-10
    expect: ["Generative AI Engineer Associate", "Model Serving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A team proposes ingesting a partner knowledge base, scraped web pages, and licensed manuals into the RAG corpus. Counsel asks which sources may legally be copied, indexed, and shown to customers in answers. The engineer must apply licensing and legal requirements as source admission filters before any pipeline work begins.

## What you need to know

### Rights to copy and index are admission requirements

Building a RAG corpus copies documents into tables, indexes, and prompts, and displays passages in answers. Each step needs a rights basis under the source licence or ownership. Admission review therefore asks what uses the licence permits: internal indexing, customer visible quotation, redistribution inside answers, and derivative extraction. A source that permits reading by employees may not permit customer visible display. Treating licence scope as a pipeline detail discovers legal risk after the corpus is built. Exam stems plant licence clauses such as internal use only or no redistribution. Those clauses are source rejection facts, however technically convenient the ingestion path looks.

### Ownership provenance must be recorded per source

The source register from domain two gains a legal column: owner, licence or rights basis, permitted uses, expiry or renewal terms where relevant, and the approver who accepted the source. Provenance questions such as where did this text come from and who granted rights must be answerable per document set during audits. Scraped material with unknown provenance fails this column even when its content is excellent. Stems mentioning unknown origin, screenshots of documents, or vendor samples without terms are testing provenance discipline. Record the rights basis at admission, link it to the governed tables the pipeline writes, and retrieval inherits an auditable chain.

### Answer display is a distinct legal surface

Retrieval grounding improvements can collide with licence limits on quotation length, attribution, and customer visibility. A corpus licensed for internal staff answers may need different display rules when the same assistant faces customers. Designs should state, per source class, whether passages may be quoted, must be paraphrased, or must support answers without direct display. Citation requirements from licences can be handled as prompt and output contract elements. Exam options that maximise grounding by quoting everything, regardless of source terms, fail the legal surface test. Match display behaviour to each source rights basis instead of applying one global quotation policy.

### Expiry, withdrawal, and takedown are operational duties

Licences expire, partners withdraw permission, and rights holders issue takedowns. The pipeline needs a withdrawal path that removes affected chunks from tables and indexes and proves removal through sync and rebuild behaviour. Domain two key design makes this feasible per document. Legal review schedules belong beside refresh schedules in operations. Stems describing a source whose permission ended, with passages still retrieved, are testing withdrawal execution. The correct design names the register entry, the chunk keys, the index refresh, and the verification query proving the content is gone. Legal risk management is an operating loop, not a launch signature.

## How it works in practice

The example extends the source register with rights fields. Every admitted source carries permitted uses and an approver, so pipeline stages inherit legal constraints with the data.

```python
SOURCE_REGISTER = [
    {
        'source': 'partner knowledge base',
        'rights_basis': 'licence on file',
        'permitted': ['index internally', 'quote to staff'],
        'approver': 'counsel',
    },
    {
        'source': 'scraped web pages',
        'rights_basis': 'unknown',
        'permitted': [],
        'approver': 'none',
    },
]
```

The second entry fails admission before any chunking debate begins, because unknown rights cannot support copying into governed tables and customer visible answers. The first entry carries use specific permissions that later display rules must honour. Extend the register with expiry dates and withdrawal procedures and the legal loop from admission through takedown becomes operational. In the exam, licence clauses are never decorative. When a stem mentions internal only terms, unknown provenance, or expired permission, eliminate the options that ingest anyway and choose the design that filters by rights, records provenance, constrains display, and executes withdrawal through keys and sync. Logs are part of the control surface in generative AI systems. Prompts, retrieved passages, and tool arguments can all carry sensitive text into a table that many people can query. Decide what belongs in a log, who can read it, and how long it stays before you enable detailed inference logging. A masking step placed after logging has already failed, because the sensitive text was copied at the moment of the call. Ownership gaps deserve the same instrumentation as technical gaps. Track how long source approvals wait, how often guardrail exceptions are requested, and which teams repeatedly bypass review under deadline pressure. Those process metrics reveal whether a control is hated because it is wrong or because staffing is missing. A control that everybody routes around protects nothing, however sound its design looks. Publishing approval turnaround and exception counts in operations reviews lets leadership fund the bottleneck instead of blaming the gate. Exam scenarios encode ownership faults as nobody reviewed phrases. The fix always pairs a technical control with a named owner measured on its operation. Partner supplied sources need contract level clarity beyond a licence file name. Record whether the partner warrants rights to grant the uses being taken, how quickly withdrawal notices arrive, and whether derived embeddings and extracted fields count as permitted copies under the agreement. Those clauses decide whether index rebuilds and cached vectors must also be purged on withdrawal. Counsel owns the interpretation, engineers own executing it through keys and sync. Exam stems occasionally encode partner terms in one sentence about derivative works. Reading that sentence as an operations duty, with purge scope stated, is the assessed move. Rights paperwork becomes pipeline behaviour only when somebody translates clauses into deletion lists.

### Comparison

| Legal question | Register field | Pipeline consequence |
| --- | --- | --- |
| May we copy and index it | Rights basis and permitted uses | Admission or rejection before ingestion |
| May users see passages | Display rules per source class | Quotation limits in prompt and output design |
| Who approved this source | Named approver and date | Auditable provenance per document set |
| What if permission ends | Expiry and withdrawal procedure | Keyed deletion plus index verification |

Licence scope filters sources at admission, constrains display, and drives withdrawal operations.

## Common pitfalls

- Ingesting convenient sources first and asking counsel after the corpus exists.
- Treating permission to read as permission to copy, index, and display to customers.
- Keeping no per source rights register, so provenance cannot be audited.
- Quoting licensed passages to customers beyond the terms that permit display.
- Ignoring expiry and withdrawal until takedown requests find live passages.

## Exam focus

- Filter source admission by copy, index, and display rights in licence terms.
- Record rights basis, permitted uses, approver, and expiry per source.
- Constrain quotation and citation display per source rights class.
- Execute withdrawal through chunk keys, index sync, and verification queries.

## Summary

- Licence rights are source admission filters before pipeline work.
- Permitted uses distinguish internal indexing from customer visible display.
- Provenance and approver records make rights auditable per source.
- Display rules follow rights basis per source class.
- Expiry and takedown withdrawal are rehearsed operational paths.
