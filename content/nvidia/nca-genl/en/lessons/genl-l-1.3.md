---
id: genl-l-1.3
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.3]
lang: en
title: "Building LLM use cases: RAG, chatbots, and summarizers"
summary: "RAG grounds answers in retrieved documents; chatbots sustain dialogue; summarizers compress long input to a defined output. RAG quality is set by corpus currency, chunking, metadata, and the embedding model before generation starts. Chatbot design centres on history management, system instructions, and tool boundaries. Summarizers need an output schema and tests that required elements survive compression. Real products combine shapes, and each stage needs its own evaluation."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/glossary/retrieval-augmented-generation/
    title: "Retrieval-Augmented Generation Glossary (NVIDIA)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation"]
  - url: https://docs.nvidia.com/nim/large-language-models/latest/
    title: "NVIDIA NIM for Large Language Models (NVIDIA)"
    checked: 2026-12-10
    expect: ["large language models", "inference microservice"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Three product teams request LLM features in the same quarter. Support wants answers grounded in current manuals. Sales wants a chat assistant that holds a conversation. Operations wants long meeting transcripts compressed into decisions and actions. The senior architect asks you to sketch which application shape fits each request, what each shape needs, and how each one fails.
:::

## What you need to know

### The three application shapes

A retrieval augmented generation (RAG) system answers from retrieved documents. The application embeds the user question, searches a vector database built from curated content, and passes the best chunks to the LLM as context. The model grounds its answer in that context instead of relying on memory alone. A chatbot holds a multi-turn conversation. It keeps dialogue history, follows system instructions, and often combines prompting with tools and retrieval. A summarizer compresses long input into a shorter output with a defined purpose: decisions, actions, risks, or a neutral abstract. The three shapes overlap in real products. A support chatbot may use RAG for manual questions and summarization for ticket closure notes. The exam expects you to name the dominant shape for a given requirement and to know what each shape needs to work.

### What RAG needs to work

RAG quality is decided before the LLM is called. Source documents must be current, licensed, and chunked so that each chunk carries one idea with enough context to stand alone. Metadata such as title, date, owner, and product version lets the retriever filter before it ranks. The embedding model must match the language and domain of the corpus, and the same model must embed documents and queries. Retrieval returns candidate chunks, and a reranker can reorder them by relevance before they enter the prompt. The prompt instructs the model to answer from the context and to say when the context does not contain the answer. Evaluation then tests retrieval and generation separately, because a perfect model fed the wrong chunks still produces a wrong answer with confidence.

### Chatbots and summarizers

A chatbot adds conversation state to a language model. History, user preferences, and tool results accumulate across turns, and each turn can change the meaning of the next. Design choices include how much history fits the context window, when old turns are summarised, and which tools the assistant may call. Guardrails matter because users will test boundaries: the system prompt defines role and refusal behaviour, and retrieval limits answers to approved content where required. A summarizer has a different contract. It must preserve decisions, numbers, owners, and deadlines while dropping filler. Map reduce summarization handles inputs longer than the context window: summarise chunks, then summarise the summaries. Evaluation checks faithfulness, coverage of required elements, and length discipline. A fluent summary that drops the deadline is a failure, however readable it sounds.

### Choosing between the shapes

Choose RAG when answers must reflect specific, changing documents and citations matter. Choose a chatbot pattern when the value is an ongoing dialogue with memory and tools. Choose summarization when the task is compression with a defined output structure. Many products combine all three: a chatbot front end, RAG for factual grounding, and summarization to maintain conversation history inside the context limit. Cost follows the shape. RAG pays for embedding and search on every question plus a longer prompt. Chatbots pay for growing history. Summarizers pay for long input tokens. Latency follows the same logic. Name the shape, name its input contract, and name its failure mode. That trio is what a senior architect expects from an associate level design sketch.

### Acceptance tests shaped to each application

Each application shape deserves an acceptance test written against its own contract before build work consumes the quarter. For retrieval augmented generation, freeze a question set whose answers exist in the corpus and score retrieval first, checking whether the needed chunk appears in the top results before generation quality is discussed. For a chatbot, script a ten turn conversation that must keep role, remember stated preferences, and stay inside approved topics, then score continuity and boundary keeping turn by turn. For a summarizer, fix a transcript set with known decisions, owners, numbers, and deadlines, and test that every required element survives compression. Record failure classes separately for retrieval, dialogue, and compression, because the repairs differ completely. Teams that write these tests at design time discover corpus and contract problems while they are still cheap to fix. Teams that test only for fluency discover them from users.

## How it works in practice

Apply the shapes to the three teams. Support gets RAG over current manuals: chunk the manuals with metadata, embed with a domain suitable model, retrieve the top chunks per question, and instruct the model to answer only from context with citations. Sales gets a chatbot: a system prompt fixes the role, history is summarised when it grows, and product facts come from retrieval rather than model memory. Operations gets a summarizer with a fixed output schema: decisions, actions with owners, deadlines, and open questions. For each shape, write one acceptance test before building: a question whose answer exists in the manuals, a conversation that must stay in character for ten turns, and a transcript with three decisions that must all survive compression. Test the shape against its contract, not against general fluency.

```python
# Minimal RAG prompt assembly (illustrative, no external calls)
chunks = ["Chunk A: refund window is 30 days from purchase.",
          "Chunk B: damaged items may be returned within 30 days."]

context = "\n".join(chunks)
prompt = (
    "Answer using only the context. If the context lacks the answer, say so.\n\n"
    f"Context:\n{context}\n\nQuestion: How long is the refund window?"
)
print(prompt)
```

### Comparison

| Shape | Core input | Main quality risk |
| --- | --- | --- |
| RAG | Retrieved chunks from curated documents | Right answer style, wrong or stale chunks |
| Chatbot | Conversation history plus instructions and tools | History overflow, inconsistent persona, unsafe tool use |
| Summarizer | Long document or transcript | Dropped decisions, numbers, or owners |
| Combined product | Chat plus retrieval plus compression | Compounded errors across stages |

```oca-lab
{
  "id": "genl-1-3-rag-shape-triage",
  "type": "branch",
  "title": "Triage the support assistant request",
  "prompt": "Use the request and pilot evidence to choose an application design and the next validation step.",
  "start": "shape",
  "nodes": {
    "shape": {
      "prompt": "Support needs answers grounded in current manuals. The pilot returned an expired policy for 7 of 20 questions, although the generated wording was fluent. What should the team prioritize?",
      "choices": [
        {
          "label": "Keep the RAG shape, repair corpus freshness and metadata, then measure retrieval on the same question set before judging generation.",
          "verdict": "best",
          "next": "acceptance",
          "outcome": "The failure is localized to evidence selection",
          "explain": "The answer followed the retrieved passage. Correcting source status and measuring retrieval isolates the known failure before prompt changes."
        },
        {
          "label": "Replace retrieval with a longer system prompt that tells the model to prefer current policies.",
          "verdict": "avoid",
          "outcome": "The system still lacks reliable current evidence",
          "explain": "A prompt cannot reliably identify which of two retrieved documents is current when the corpus has weak freshness signals. Fix source metadata and retrieval first."
        }
      ]
    },
    "acceptance": {
      "prompt": "The refreshed corpus now returns current passages for 19 of 20 questions. What acceptance check should follow before release?",
      "choices": [
        {
          "label": "Release because retrieval is above 90 percent and the pilot answers sound natural.",
          "verdict": "avoid",
          "outcome": "A known retrieval gap is left unexplained",
          "explain": "The remaining missed question may concern a high-impact policy. Natural phrasing does not prove factual grounding, so inspect it and test answer behavior before release."
        },
        {
          "label": "Review the remaining miss, test answer grounding and abstention on a fixed set, and record separate retrieval and answer results.",
          "verdict": "best",
          "outcome": "The release decision uses stage-specific evidence",
          "explain": "A single aggregate score can hide retrieval misses or unsupported wording. Separate checks show whether evidence selection and response behavior meet the support requirement."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Building RAG on stale documents: Retrieval can only ground answers in what the corpus contains. Expired manuals produce confident, well cited, wrong answers.
- Letting the model answer from memory: If the prompt does not restrict answers to retrieved context, the model fills gaps from training data and the grounding is fictional.
- Chatbot history without a budget: Unmanaged history eventually exceeds the context window and truncates instructions or recent turns. Summarise old turns on purpose.
- Summarizer with no schema: Free form summaries drop owners and deadlines unpredictably. Define required fields and test for their presence.
- Judging by fluency: Readable output hides missing facts. Evaluate retrieval accuracy, faithfulness, and required element coverage separately.
:::

:::exam-lens Exam focus
- Distinguish the three shapes by input contract: retrieved chunks for RAG, conversation history for chatbots, long input for summarizers.
- Recall RAG stages in order: chunk, embed, store, retrieve, rerank optionally, then generate from context.
- Explain why chatbot history needs summarization or truncation policy inside the context window.
- State summarizer evaluation criteria: faithfulness, coverage of decisions and numbers, and length discipline.
:::

:::predict A support RAG pilot returns an obsolete refund policy above the current policy for 7 of 20 test questions, while the generated answers accurately paraphrase whichever passage ranks first. Should the team tune the generation prompt first?

No. Retrieval is already selecting stale evidence, and generation is faithfully using the first-ranked passage. Correct corpus freshness and metadata, then retest retrieval recall and ranking on the same questions before evaluating answer generation.
:::

## Summary

- RAG grounds answers in retrieved documents; chatbots sustain dialogue; summarizers compress long input to a defined output.
- RAG quality is set by corpus currency, chunking, metadata, and the embedding model before generation starts.
- Chatbot design centres on history management, system instructions, and tool boundaries.
- Summarizers need an output schema and tests that required elements survive compression.
- Real products combine shapes, and each stage needs its own evaluation.
