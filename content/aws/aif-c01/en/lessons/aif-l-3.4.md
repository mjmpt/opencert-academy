---
id: aif-l-3.4
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-3.4]
lang: en
title: "Evaluating foundation models: human review, benchmarks, Bedrock evaluations and metrics"
summary: "How to evaluate FM output with human-in-the-loop review, benchmark datasets and Amazon Bedrock evaluations, and what ROUGE, BLEU, BERTScore and LLM-as-a-judge measure."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
    title: "Evaluate the performance of Amazon Bedrock resources"
    checked: 2026-11-24
    expect: ["evaluation", "judge model", "human workers"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
    title: "AIF-C01 exam guide, Domain 3 (AWS)"
    checked: 2026-11-24
    expect: ["rouge", "bertscore", "llm-as-a-judge"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
    title: "Amazon Augmented AI for human review (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["human review"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A media company wants to use a foundation model to write the short summaries that appear under each news article and to translate them into German and French. The editor-in-chief will not approve anything without evidence: "Show me that the summaries are accurate and in our tone, and that the translations are good, before we publish one." The ML engineer has three candidate models and two weeks. She needs an evaluation plan that leadership can trust and that the team can rerun every time a model or prompt changes.
:::

## What you need to know

### Approaches to evaluation

| Approach | What it is | Strength | Weakness |
|---|---|---|---|
| Human-in-the-loop evaluation | People rate or compare outputs against criteria | Judges nuance, tone, factual accuracy | Slow, costly, can vary between raters |
| Benchmark datasets | Standard public datasets with known answers or reference outputs | Comparable across models, repeatable | May not match your domain; models may have seen them |
| Your own test dataset | Real prompts from your use case with reference answers | Most relevant | Takes effort to build and maintain |
| Automatic metrics | Algorithms score output against references | Fast, cheap, repeatable | Miss meaning and tone |
| LLM-as-a-judge | A second model scores outputs against criteria and explains the score | Scales like automation, closer to human judgment | Judge has its own biases; spot-check with humans |

Good plans combine them: automatic metrics and an LLM judge across hundreds of examples, plus human review of a sample.

### Amazon Bedrock evaluations

Amazon Bedrock evaluations can evaluate models and knowledge bases, including models and RAG sources outside Bedrock if you bring their responses:

- **Programmatic (automatic) model evaluation jobs** score a model on a task using built-in datasets or your own prompt dataset.
- **Human-based evaluation jobs** use a team of workers, your own employees or subject experts, to rate responses on metrics you define.
- **Judge-model evaluations** use a second LLM to score each response and give an explanation.
- **RAG evaluations** measure whether a knowledge base retrieves relevant information and whether generated answers are correct and useful.

Results come as a report with scores per metric, so you can compare models side by side. For human review of individual predictions in production, Amazon Augmented AI (Amazon A2I) provides human review workflows.

### Metrics for generated text

| Metric | Measures | Typical task |
|---|---|---|
| ROUGE (Recall-Oriented Understudy for Gisting Evaluation) | Overlap of words or word sequences between generated text and a reference, with a focus on recall | Summarization |
| BLEU (Bilingual Evaluation Understudy) | Overlap of word sequences with reference translations, with a focus on precision | Machine translation |
| BERTScore | Semantic similarity between generated and reference text using embeddings, so paraphrases still score well | Summaries, answers, translation |
| LLM-as-a-judge | A model rates criteria such as correctness, completeness, helpfulness, harmfulness | Open-ended answers, chat |

Other common measures include accuracy on classification or question-answer tasks, robustness (does output stay correct when the prompt changes slightly) and toxicity.

ROUGE and BLEU reward matching words. A summary that says the same thing with different words can score low. BERTScore and LLM judges handle meaning better, but they need checking against human judgment.

### Building a good test set

The quality of an evaluation depends on the test set more than on the metric. A useful test set is drawn from real requests, not invented ones, and covers the easy cases, the hard cases and the edge cases: very long articles, articles with many numbers, sensitive topics, and content in each target language. Each item needs a reference answer written or approved by an expert, so automatic metrics and judges have something to compare against. Keep the test set separate from any examples used in prompts or fine-tuning; otherwise the scores measure memory, not ability. Version the test set like code and add new items when production shows a failure the set did not cover.

### Designing human evaluation

Human ratings are only as consistent as the instructions. Give raters a short rubric with clear scales, for example "accuracy: 1 = contains a false statement, 5 = fully accurate", and a few rated examples. Use at least two raters per item on a sample, and check how often they agree. Hide which model produced which output, so raters are not influenced by expectations. Amazon Bedrock human evaluation jobs let you define the metrics and the rating method for your work team.

## How it works in practice

The ML engineer builds the evaluation plan.

```text
Article summary and translation evaluation (EVAL-31)

Test set     400 recent articles with editor-written summaries (reference)
             150 of those summaries with professional DE and FR translations
Candidates   Model A (large), Model B (medium), Model C (small)
Prompt       same template, temperature 0.2, max 60 words

Automatic    Bedrock programmatic evaluation job: summarization on the custom dataset
             ROUGE-L and BERTScore vs editor summaries
             BLEU for DE and FR vs professional translations
LLM judge    Bedrock judge-model job: correctness (no facts absent from article),
             completeness, house style; score 1 to 5 with explanation
Human        Bedrock human evaluation job: 3 editors rate 60 summaries per model
             (accuracy, tone, would publish yes/no)
Pass bar     zero factual errors in human sample; judge correctness >= 4.5;
             would-publish >= 90%
```

### Results

```text
Model  ROUGE-L  BERTScore  BLEU-DE  BLEU-FR  Judge correctness  Editors: publish
A      0.41     0.90       0.38     0.42     4.7                94%
B      0.39     0.89       0.36     0.41     4.6                92%
C      0.33     0.85       0.27     0.31     4.0                71%
```

Model C fails the bar. Models A and B are close on every measure, and B is cheaper and faster, so B goes forward. One editor note shows why humans matter: Model A once used a phrase the editors consider sensational. No automatic metric caught it.

### Rerunning the evaluation

The test set, prompt and job settings are saved. When the team changes the prompt or a new model version appears, they rerun the same jobs and compare against this baseline before switching.

:::predict Should the team choose Model A because it has the highest ROUGE-L score?
Evidence: A has a 0.41 ROUGE-L score, while B has 0.39; B has 0.89 BERTScore, 4.6 judge correctness and 92 percent editor approval, close to A's corresponding values of 0.90, 4.7 and 94 percent. First apply the stated pass bar, including zero factual errors in the human sample. If both A and B pass, the measured quality gap is small and B's lower cost and faster response time support the team's stated tradeoff. Verify that the human sample contains no factual failures before switching. ROUGE-L measures overlap with reference wording, so its lead alone does not establish accuracy, tone or publishability. Keep the same test set and rerun it after the model or prompt changes.
:::

```oca-lab
{
  "id": "aif34-branch-evaluation-choice",
  "type": "branch",
  "title": "Choose an evaluation decision",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "Model A leads ROUGE-L by 0.02, but both candidates are close on judge score and editor approval. What evidence should guide selection?",
      "choices": [
        {
          "label": "Select A solely because its ROUGE-L value is highest.",
          "verdict": "avoid",
          "outcome": "The choice ignores human review and other criteria.",
          "explain": "ROUGE-L measures word sequence overlap against references."
        },
        {
          "label": "Check the human factual-error bar and compare the full metric set before considering cost and speed.",
          "verdict": "best",
          "outcome": "The decision uses the team's quality gate and business tradeoffs.",
          "explain": "Overlap alone cannot establish factual accuracy or house style.",
          "next": "rerun"
        }
      ]
    },
    "rerun": {
      "prompt": "The prompt changes before launch. How should the team check for regression?",
      "choices": [
        {
          "label": "Create a fresh, easier sample and compare raw scores.",
          "verdict": "avoid",
          "outcome": "The comparison cannot isolate the prompt change.",
          "explain": "A different sample changes the basis of comparison."
        },
        {
          "label": "Rerun the saved test set with the same evaluation settings and compare to baseline.",
          "verdict": "best",
          "outcome": "The new prompt is compared on repeatable evidence.",
          "explain": "Keeping the dataset and settings stable makes the change interpretable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Relying only on public benchmarks.** They show general ability, not performance on your content and style.
- **Treating ROUGE or BLEU as truth.** They count overlapping words and miss correct paraphrases and factual errors.
- **Skipping human review.** Tone, sensitivity and subtle factual errors need people, at least on a sample.
- **Trusting an LLM judge blindly.** Check its scores against human ratings before relying on it.
- **Evaluating once.** Rerun evaluations whenever the model, prompt or data changes.
:::

:::exam-lens Exam focus
- Choose between human evaluation, benchmark datasets, automatic metrics and LLM-as-a-judge for a scenario.
- Describe what Amazon Bedrock evaluations offer: programmatic, human-based, judge-model and RAG evaluations.
- Match ROUGE to summarization, BLEU to translation, and BERTScore to semantic similarity.
- Explain the limits of overlap-based metrics.
:::

## Summary

- Combine automatic metrics, an LLM judge and human review for a trustworthy evaluation.
- Bedrock evaluations run programmatic, human, judge-model and RAG evaluation jobs and report scores.
- ROUGE measures overlap for summaries, BLEU for translations, BERTScore measures meaning.
- LLM-as-a-judge scales human-like grading but needs human spot checks.
- Keep the test set and rerun evaluations on every change.
