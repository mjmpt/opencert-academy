---
id: dbx-l-2.8
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.8]
lang: en
title: "The role of re-ranking in information retrieval"
summary: "['First stage retrieval optimises recall at corpus scale.', 'Re-ranking scores query and passage together to improve top positions.', 'Candidate depth caps what re-ranking can achieve.', 'Final depth controls prompt budget after re-ranking.', 'Re-ranking cannot invent evidence the first stage never returned.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
    title: "AI Search retrieval quality guide (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Search retrieval quality guide", "metadata filtering"]
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Retrieval recall measured on the labelled set is strong, so the covering passage is usually somewhere in the results. Yet answers still cite mediocre passages ranked above the covering one, because the first stage ranking favours chunks that share vocabulary with the question without actually answering it. The team adds a re-ranking stage and must explain what the second stage sees that the first stage cannot, and what it costs.

## What you need to know

### Retrieval finds candidates and re-ranking orders them

The first retrieval stage optimises for finding a candidate set cheaply at corpus scale. Vector similarity over chunk embeddings is fast and broad, which is why recall can be high while the top positions remain mediocre. Re-ranking takes a short candidate list from that first stage and orders it with a more expensive, more precise judgement per candidate. The division of labour is the point: breadth first, precision second. Exam stems signal this design when recall is already adequate and the complaint is about what sits at the top. The fix is a second stage over candidates, not a larger first stage over the whole corpus.

### Re-rankers judge query and passage together

An embedding comparison compresses query and chunk into separate vectors before any scoring happens, so fine grained relations between question terms and passage claims can be lost. A re-ranking model typically reads the query and one candidate passage together and scores their fit directly. That joint reading catches negation, entity matching, and answer bearing sentences that vector proximity blurs. The gain shows up as covering passages moving into the first positions that the prompt actually uses. The cost is per candidate computation, so candidate list length becomes a design knob balancing precision against latency and spend.

### Re-ranking cannot invent missing evidence

If the first stage never returns the covering passage, no reordering of the candidates will create it. Re-ranking repairs ordering faults inside a candidate set with adequate recall, and retrieval measurement from the previous lessons tells you whether that precondition holds. This boundary matters in diagnosis. A stem describing adequate recall with poor top positions invites re-ranking. A stem describing the covering chunk absent from results entirely invites chunking, source, or embedding work instead. Options that add a re-ranker to a recall failure are spending money on the wrong stage, and the exam plants that option regularly.

### Tune candidate depth and final depth separately

Two numbers govern the stage: how many candidates the first stage hands over, and how many re-ranked passages the prompt receives. Handing over too few candidates caps recall at the re-ranker input. Sending too many passages to the prompt wastes context and can dilute the answer. Both numbers are measured on the labelled set with latency and cost recorded beside quality. Re-ranking models vary in cost per candidate, so the design states the model choice, the candidate depth, and the final depth together. In review, present recall before re-ranking, precision at the top after re-ranking, and the added latency as one table.

## How it works in practice

The example shows the two stage shape with a placeholder scorer standing in for a re-ranking model. The placeholder returns the candidate order unchanged, marking exactly where a joint query passage scorer would sit.

```python
def rerank(question, candidates):
    # Each candidate is a dict with text and a first stage rank.
    # A production scorer reads question and text together per candidate.
    return sorted(candidates, key=lambda c: c['rank'])

def top_for_prompt(question, candidates, final_depth):
    return rerank(question, candidates)[:final_depth]
```

Do not let the placeholder fool you into thinking re-ranking is a sort call. The teaching point is the contract: candidates arrive with a cheap first stage rank, the re-ranker returns a new order based on joint reading, and the prompt receives only the final depth. Measure the labelled set three ways, before re-ranking, after re-ranking, and with latency attached to each. If recall into the candidate set is weak, fix stage one first. If recall is strong and the top positions improve after re-ranking, the second stage has earned its cost. That evidence pattern is what the objective tests. Measure retrieval before you tune generation. A small labelled set of questions with known source passages lets you tell whether a change helped finding or only changed the wording of a wrong answer. Fix the evaluation questions while you experiment, or every comparison becomes an argument about which test was harder. When a metric moves, check a few individual retrievals by eye, because aggregates can hide a systematic miss on one document type. A preparation pipeline deserves the same scepticism as production code. Run a deliberately broken input through it, such as a document with a missing heading, a duplicated page, or text in an unexpected encoding, and watch whether the failure is loud or silent. Silent degradation is the dangerous outcome, because retrieval quality erodes while dashboards stay green. Loud failures with document identifiers attached let operators quarantine one source instead of debugging the whole corpus. Build those probes into ingestion checks from the start, and log per document outcomes so corpus health can be trended by source, owner, and format over time rather than discovered through user complaints. Candidate depth deserves a sensitivity check after re-ranking is introduced. Measure recall into the candidate set at several depths on the labelled set, then measure top position quality after re-ranking for each depth. The useful depth is usually the smallest candidate set whose recall ceiling no longer binds the final quality, because every extra candidate costs scorer latency. Record the curve rather than a single chosen number, so a later corpus growth spurt can revisit depth with evidence instead of folklore. Exam stems sometimes present a re-ranker that cannot lift quality because only three candidates were handed over. The sensitivity curve would have exposed that ceiling before deployment.

### Comparison

| Stage | Input | Output | Optimises for |
| --- | --- | --- | --- |
| First stage retrieval | Question over the whole corpus | Candidate set with cheap ranks | Recall at scale |
| Re-ranking | Question plus each candidate passage | Precise order over candidates | Top position quality |
| Prompt assembly | Top final passages only | Evidence block for the model | Context budget discipline |

Re-ranking repairs ordering inside a recall adequate candidate set. It cannot recover evidence stage one never returned.

## Common pitfalls

- Adding a re-ranker when the covering passage is absent from results entirely.
- Handing the re-ranker too few candidates and capping its recall ceiling.
- Sending every re-ranked candidate into the prompt and overflowing the context budget.
- Comparing re-ranker quality without recording latency and cost per candidate.
- Treating first stage vector rank as a semantic judgement of answer fit.

## Exam focus

- Place re-ranking after a recall adequate first stage candidate set.
- Explain joint query passage scoring versus separate embedding comparison.
- Tune candidate depth and final prompt depth as separate measured numbers.
- Refuse re-ranking as a fix for missing evidence or source coverage faults.

## Summary

- First stage retrieval optimises recall at corpus scale.
- Re-ranking scores query and passage together to improve top positions.
- Candidate depth caps what re-ranking can achieve.
- Final depth controls prompt budget after re-ranking.
- Re-ranking cannot invent evidence the first stage never returned.
