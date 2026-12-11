---
id: dbx-l-2.3
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.3]
lang: en
title: "Choosing Python packages to extract document content by source format"
summary: "['Format decides the extractor because formats store content differently.', 'Extraction must preserve structure and metadata, not only characters.', 'Scanned pages need explicit detection and recognition handling.', 'Normalise at the edge so downstream stages stay format agnostic.', 'Per document extraction metadata turns silent failures into visible data.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
    title: "Build an unstructured data pipeline for RAG (Databricks docs)"
    checked: 2026-12-10
    expect: ["unstructured data pipeline for RAG"]
  - url: https://docs.databricks.com/aws/en/delta/
    title: "What is Delta Lake in Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Delta Lake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Ingestion receives PDFs from engineering, HTML exports from the help centre, and word processor documents from policy owners. A single plain text reader mangles tables in the PDFs and loses heading structure in the HTML, so chunks arrive without the structure later stages need. The engineer must choose extraction approaches per source format and preserve headings, lists, and table text in a form the chunker can respect.

## What you need to know

### Match the extractor to the source format

Each format stores content differently, so each needs an extractor that understands its conventions. A PDF extractor must recover reading order, pages, and table text from a layout oriented format. An HTML parser must honour heading tags, lists, and links. A word processor reader must preserve styles that mark headings and paragraphs. Using one generic text dump for all three throws away exactly the structure the chunking stage depends on. Exam stems give you the format mix deliberately. When a stem lists several formats and one broken extraction behaviour, the correct choice maps a suitable Python package or parser to each format instead of standardising on the weakest common denominator.

### Preserve structure, not only characters

Extraction success is not measured by character count. A PDF that yields every character but scrambles a table across pages has failed the pipeline, because the chunker will embed numbers without their column meanings. Heading styles converted to markdown style markers or retained as metadata let structural chunking work later. List structure matters for procedures, where step order is knowledge. Decide at extraction time which structural signals to keep, such as heading levels, page numbers, and table boundaries, and represent them in the output text or in metadata fields. Stems describing lost headings or broken tables point at this preservation requirement.

### Handle scanned and image based pages explicitly

Some PDFs contain scanned pages with no embedded text layer. A text extractor returns nothing for those pages, which looks like an empty document rather than an extraction failure unless page counts are checked. Optical character recognition is the additional step for image based pages, with its own error profile that later review must consider. The design habit is to record per document page counts and extracted character counts, so silent empties become visible operations data. An exam option that applies a plain text extractor to scanned pages and expects success is testing whether you notice the missing text layer.

### Normalise outputs into one chunker friendly form

Different extractors can feed one pipeline if their outputs converge on a common representation. A practical convergence is text with heading markers plus metadata per document, such as source path, format, page count, and extraction warnings. Normalisation belongs between extraction and chunking, so downstream stages never need to know which format a chunk came from. It also creates one place to measure extraction quality, such as empty documents, missing pages, and heading loss rates per format. When a stem asks where format specific logic should live, the answer is at the edges, in extraction and normalisation, not spread through retrieval code.

## How it works in practice

The example routes each format to a fitting parser and records extraction metadata for every document. Package names shown are the well known choices a Databricks notebook can install for these formats.

```python
def extract(path):
    if path.endswith('.pdf'):
        from pypdf import PdfReader
        reader = PdfReader(path)
        pages = [(page.extract_text() or '') for page in reader.pages]
        return {'text': '\n'.join(pages), 'pages': len(pages)}
    if path.endswith('.html'):
        from bs4 import BeautifulSoup
        soup = BeautifulSoup(open(path, encoding='utf-8'), 'html.parser')
        return {'text': soup.get_text('\n'), 'pages': 0}
    if path.endswith('.docx'):
        import docx
        document = docx.Document(path)
        return {'text': '\n'.join(p.text for p in document.paragraphs), 'pages': 0}
    raise ValueError(f'unsupported format: {path}')
```

The routing structure is the lesson. Format specific code sits at the edge, each branch returns the same dictionary shape, and metadata such as page count travels with the text. A PDF branch that returns empty strings for scanned pages produces a visible page count with no characters, which an operations check can flag for recognition handling. The HTML branch in this simplified example flattens heading tags, so a production version would preserve heading markers for the structural chunker from the earlier lesson. Present the routing table in a design review and the format question settles quickly. A retrieval fault found late in this stage is rarely a model fault. Inspect the chunk that reached the prompt, its source document, and the metadata attached to it before changing any model setting. That order matters because a perfect model cannot recover evidence that was never retrieved, and a larger context window only hides a broken parser for a while. Write the failing query, the expected chunk, and the chunk actually returned into the ticket, and the next experiment designs itself. Freshness discipline deserves a calendar as well as a pipeline. Sources change on different rhythms, and a corpus refreshed as one lump teaches operators to ignore staleness until users notice. Stagger checks by source volatility, record last verified dates in the source register, and alert when a volatile source passes its expected refresh window. Deletion and correction flows need the same rehearsal as ingestion flows, because removing evidence safely is harder than adding it. A team that drills document withdrawal quarterly will execute a takedown calmly. A team that has never tried it will improvise during the incident that matters most. Extraction quality checks should include a structural spot check, not only character counts. Sample one document per format and verify that headings survive as headings, lists keep their order, and tables keep rows under their headers in the normalised output. Those three properties are what the chunker consumes, so their loss predicts retrieval damage before any labelled query is run. Record the spot check result per format in the ingestion log, because a format specific regression after a library upgrade otherwise presents as a mysterious retrieval quality drop weeks later. Format routing tables and structural samples together make extraction a testable stage with its own failure signals.

### Comparison

| Source format | Extraction concern | Output to preserve |
| --- | --- | --- |
| PDF with text layer | Reading order and tables | Page text plus page count |
| Scanned PDF pages | No embedded text to extract | Page count with empty text flagged for recognition |
| HTML exports | Heading and list tags | Structured text with heading markers |
| Word processor files | Style based headings | Paragraph text with style levels retained |

One generic reader for every format loses the structure that chunking and retrieval depend on.

## Common pitfalls

- Using a plain text dump for PDFs and losing reading order and table structure.
- Ignoring scanned pages because the extractor returned no error, only empty text.
- Flattening HTML headings away and then blaming the chunker for unstructured chunks.
- Spreading format specific logic through downstream stages instead of at the edge.
- Skipping per document extraction metadata that would expose silent failures.

## Exam focus

- Map each source format to a fitting Python extractor or parser.
- Preserve headings, lists, tables, and page information through extraction.
- Detect scanned pages with no text layer and route them appropriately.
- Normalise extractor outputs into one form for the chunking stage.

## Summary

- Format decides the extractor because formats store content differently.
- Extraction must preserve structure and metadata, not only characters.
- Scanned pages need explicit detection and recognition handling.
- Normalise at the edge so downstream stages stay format agnostic.
- Per document extraction metadata turns silent failures into visible data.
