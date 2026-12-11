---
id: dbx-l-2.2
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.2]
lang: en
title: "Filtering extraneous content that degrades RAG quality"
summary: "['Boilerplate pollutes embeddings, rankings, prompts, and citations.', 'Corpus wide repetition identifies most removable lines safely.', 'Admission rules and within document filters are different layers.', 'Log removed patterns and review them before trusting the filter.', 'Prompt wording cannot undo preparation that admitted junk.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
    title: "Build an unstructured data pipeline for RAG (Databricks docs)"
    checked: 2026-12-10
    expect: ["unstructured data pipeline for RAG"]
  - url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
    title: "AI Search retrieval quality guide (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Search retrieval quality guide", "metadata filtering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

The same manuals corpus now retrieves correctly in structure, yet answers cite navigation menus, cookie notices, repeated headers, and an outdated footer that contradicts the current policy text. Users complain that answers mention options the product no longer offers. The engineer must find where extraneous content enters the chunks and remove it during preparation instead of asking the model to ignore it at answer time.

## What you need to know

### Extraneous content pollutes embeddings and prompts

Boilerplate text is not harmless filler. Repeated navigation terms shift chunk embeddings toward generic vocabulary, so a question about a policy clause can rank a menu chunk highly. Boilerplate also consumes prompt space that real evidence needs and can introduce contradictions, such as an old footer describing a retired option next to current text. Filtering during preparation protects both retrieval ranking and generation grounding. Filtering at prompt time, by telling the model to ignore junk, fails because the junk already influenced which chunks were retrieved and may still be quoted. The exam stem clue is extraneous matter appearing in citations or answers, which points at preparation, not at prompt wording.

### Identify junk by repetition and by role

Content that repeats identically across many documents, such as menus, footers, and legal banners, is a strong candidate for removal because it discriminates nothing about the document it sits in. Content whose role is navigational rather than substantive, such as table of contents fragments and next page links, is another candidate. The test is simple: if deleting the text from every chunk would remove no answerable knowledge, delete it during preparation. Keep the decision reversible by logging what was removed per document, so a mistaken filter can be audited. Repetition across the corpus is measurable, which makes this step evidence based rather than a matter of taste.

### Filter source types that should never be knowledge

Some sources should be excluded before chunking, not trimmed after. Draft documents, superseded versions, personal notes, and pages written for a different audience can all degrade a corpus that claims to answer from current manuals. Source selection and content filtering work together here: admission rules decide which documents enter, and within document filtering removes boilerplate from admitted documents. A stem mentioning an outdated footer points at within document filtering, while a stem mentioning drafts and retired versions points at source admission. Naming the correct layer matters, because fixing admission when the fault is boilerplate leaves the footer in place.

### Verify filters by inspecting what changed

After filtering, compare a sample of documents before and after, and rerun the labelled questions that previously cited junk. Confirm that knowledge bearing text survived, especially short but critical lines such as exceptions and definitions that a repetition filter might mistake for boilerplate. Filters tuned only for repetition can delete a repeated warning that appears in every procedure because it matters in every procedure. Human inspection of removed text, grouped by pattern, prevents that class of loss. The reporting habit is to show removed patterns and their counts, so reviewers can judge the filter rather than trusting a silent pipeline stage.

## How it works in practice

The example removes lines that repeat across the corpus and lines that are clearly navigational, while keeping a log of what was dropped for audit.

```python
def keep_line(line, repeated_lines, total_docs):
    stripped = line.strip()
    if not stripped:
        return False
    if repeated_lines.get(stripped, 0) >= total_docs * 0.9:
        return False
    lowered = stripped.lower()
    if lowered.startswith(('cookie', 'next page', 'table of contents')):
        return False
    return True
```

The repetition test uses corpus wide counts, not a hunch about one document. A line present in almost every document carries no discriminating knowledge, while a warning repeated because each procedure needs it will still be caught by the same test and must be protected by review. That tension is intentional in the example: automate the obvious junk, then inspect grouped removals before trusting the filter. When a stem describes answers citing menus or retired footers, this preparation stage is the place to intervene. Prompt instructions to ignore irrelevant text cannot unpollute an embedding that was computed over boilerplate. Measure retrieval before you tune generation. A small labelled set of questions with known source passages lets you tell whether a change helped finding or only changed the wording of a wrong answer. Fix the evaluation questions while you experiment, or every comparison becomes an argument about which test was harder. When a metric moves, check a few individual retrievals by eye, because aggregates can hide a systematic miss on one document type. A preparation pipeline deserves the same scepticism as production code. Run a deliberately broken input through it, such as a document with a missing heading, a duplicated page, or text in an unexpected encoding, and watch whether the failure is loud or silent. Silent degradation is the dangerous outcome, because retrieval quality erodes while dashboards stay green. Loud failures with document identifiers attached let operators quarantine one source instead of debugging the whole corpus. Build those probes into ingestion checks from the start, and log per document outcomes so corpus health can be trended by source, owner, and format over time rather than discovered through user complaints. One protective rule keeps aggressive filtering honest. Maintain a small allow list of knowledge bearing phrases that repeat legitimately, such as safety warnings that belong in every procedure, and review that list whenever a new document type joins the corpus. Repetition statistics alone cannot distinguish a repeated warning from a repeated footer, since both appear everywhere by design. The allow list records the human judgement that a repeated line carries knowledge, with an owner who can defend the exception during audit. Filters plus allow lists plus removal logs give reviewers three artefacts to check, which is far stronger evidence than a single claim that junk was removed during preparation.

### Comparison

| Extraneous pattern | Where it harms | Preparation fix |
| --- | --- | --- |
| Navigation menus and link lists | Ranking shifts toward generic vocabulary | Remove navigational lines during preparation |
| Repeated headers and footers | Contradictions and wasted prompt space | Drop corpus wide repeated lines with an audit log |
| Outdated banners and footers | Current answers gain retired options | Filter stale boilerplate and refresh source admission |
| Draft or superseded documents | Wrong version evidence retrieved | Exclude at source admission before chunking |

A prompt instruction to ignore junk cannot repair rankings or embeddings that the junk already distorted.

## Common pitfalls

- Telling the model to ignore boilerplate instead of removing it before embedding.
- Deleting repeated text blindly, including warnings repeated because every procedure needs them.
- Fixing source admission when the fault is boilerplate inside admitted documents.
- Filtering silently with no log of removed patterns for audit.
- Blaming the generation model for answers that cite menus and footers.

## Exam focus

- Remove repetition based boilerplate before embedding and chunking.
- Separate source admission decisions from within document filtering decisions.
- Inspect grouped removals to protect knowledge bearing repeated lines.
- Verify the filter by rerunning questions that previously cited junk.

## Summary

- Boilerplate pollutes embeddings, rankings, prompts, and citations.
- Corpus wide repetition identifies most removable lines safely.
- Admission rules and within document filters are different layers.
- Log removed patterns and review them before trusting the filter.
- Prompt wording cannot undo preparation that admitted junk.
