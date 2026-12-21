---
id: dbx-l-4.4
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.4]
lang: en
title: "Choosing the basic elements needed to create a RAG application artefact"
summary: "Six elements complete a RAG artefact: flavour, embedding, retriever, dependencies, examples, signature. Flavour and signature form the serving contract clients rely on. Embedding model and retriever must stay bound to the same vector space. Dependencies and examples make the artefact reproducible elsewhere. A missing element maps directly to a serving failure class."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow/models/
    title: "Log, load, and register MLflow models (Databricks docs)"
    checked: 2026-12-10
    expect: ["Python MLflow models", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/custom-models
    title: "Deploy custom models with Model Serving (Databricks docs)"
    checked: 2026-12-19
    expect: ["custom Python code", "model signature", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
    title: "Package your model for Model Serving (Databricks docs)"
    checked: 2026-12-19
    expect: ["pyfunc", "predict", "input example"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A RAG chain must become a registered, servable artefact. The team lists what the model package needs so the serving environment can run it and clients can call it correctly. Missing pieces keep surfacing in review: no embedding configuration, no retriever binding, no dependency list, and a signature guessed from one notebook run. The engineer must enumerate the basic elements completely before logging anything.

## What you need to know

### Six elements make a RAG artefact complete

The exam names the basic elements directly: model flavour, embedding model, retriever, dependencies, input examples, and model signature. Flavour decides how the artefact is packaged and served, such as the pyfunc flavour for custom Python logic. The embedding model decides how queries and chunks become vectors. The retriever binds the chain to a specific index and query behaviour. Dependencies state the packages the code imports. Input examples show clients and tests valid call shapes. The signature declares input and output types the endpoint enforces. Review checklists fail when any element is implicit, because serving discovers the omission expensively. Learn the six as a set and recite them in order during design review.

### Flavour and signature describe the serving contract

Flavour is the packaging choice that tells the serving system how to load and invoke the artefact. A signature is the typed contract for inputs and outputs, inferred or declared, that clients target and tests validate against. Together they answer how do we run this and what may we send it. Getting them wrong produces endpoints that reject valid calls or accept calls the code cannot handle. The custom models guidance stresses signatures for Unity Catalog registration for this reason. Exam stems describing clients sending the wrong shape, or an endpoint failing to load notebook code, point at flavour and signature discipline rather than at model quality.

### Embedding model and retriever bind the artefact to its index

A RAG artefact is bound to vector space by its embedding model and to evidence by its retriever configuration, including index name, filter behaviour, and result depth. Changing either without changing the other silently breaks retrieval semantics, because query vectors from one model cannot search an index built with another. Record both elements with version discipline inside the artefact metadata and code configuration. The index endpoint and table names the retriever reads belong in the same binding list. Stems describing retrieval collapse after an embedding swap, with no other change, are testing whether you notice the binding mismatch. The fix is to rebuild or rebind deliberately, never to swap one side alone.

### Dependencies and examples make the artefact runnable elsewhere

Dependencies list every package the artefact imports at the versions tested, so the serving environment reconstructs the same code behaviour. Input examples, logged with the model, serve as documentation for callers and as smoke tests for deployment verification. A package that runs only in the author notebook, with undeclared imports and remembered input shapes, is not yet an artefact. Reviewers should be able to load the registered version in a clean environment using only the logged elements. That reproducibility test is the practical definition of completeness for this objective, and exam options describing it are the correct ones.

## How it works in practice

The example records the six elements as a checklist dictionary a logging script would attach to the artefact. Values are configuration placeholders a deployment replaces with its platform names.

```python
ARTEFACT = {
    'flavour': 'pyfunc',
    'embedding_model': 'platform embedding endpoint name',
    'retriever': 'manuals index with filters and depth',
    'dependencies': ['mlflow', 'databricks-sdk'],
    'input_examples': [{'question': 'how do returns work?'}],
    'signature': 'question string in, answer and citations out',
}
```

Walk the checklist against a serving failure. An endpoint that cannot load the code lacks flavour or dependencies. Clients failing shape validation lack a signature or examples. Retrieval returning nonsense after a change lacks embedding and retriever binding discipline. Each element maps to a failure class, and the checklist turns debugging into matching symptoms to missing elements. In the exam, options that polish the prompt while omitting elements from this list are incomplete by definition. Recite flavour, embedding model, retriever, dependencies, examples, and signature whenever a RAG packaging stem appears, then check the stem facts against the list for the missing element it is really about. Promotion between environments should move a registered artefact, not a rebuilt copy. Register once, evaluate the registered version, and promote that same version while keeping the prompt and index it was evaluated with. A rebuild during promotion can silently change a dependency and invalidate the evaluation that justified the release. If a stem offers a choice between rebuild and promote, promote is the disciplined answer in this domain. Deployment reviews should rehearse the boring operations before the exciting launch. Test rollback of the model version, the prompt alias, and the index binding separately, and then test rolling back the coherent set together. Confirm that logs from the previous version remain queryable after rollback, because incident analysis needs both sides of the boundary. Verify that permissions still deny restricted users on the rolled back path, since emergency access grants made during launch have a habit of becoming permanent. A team that has rehearsed these motions restores service in minutes. A team rehearsing them for the first time during an executive visible incident will learn them at full price. Completeness reviews for the six elements can be run as a failure matching exercise. For each element, name the serving symptom its absence would produce, using the table in this lesson, then check the artefact record for that symptom class during deployment testing. Teams that rehearse symptoms catch omissions during review, while teams that only recite element names discover them through client failures. The exercise takes minutes per element and converts a checklist into diagnostic knowledge. In the exam, stems present the symptom and ask which element is missing or mishandled. Practising the symptom mapping in advance turns those questions into direct recall of a rehearsed table.

### Comparison

| Element | Question it answers | Failure when absent |
| --- | --- | --- |
| Model flavour | How is the artefact packaged and loaded | Serving cannot invoke notebook logic directly |
| Embedding model | How queries and chunks become vectors | Index and query vector spaces diverge |
| Retriever | Where evidence comes from and how it is shaped | Chain reads the wrong index or depth |
| Dependencies | Which packages the code needs | Clean environment fails to reconstruct behaviour |
| Input examples and signature | What clients may send and receive | Callers guess shapes and validation fails |

The six elements are one completeness checklist. Any missing element is a serving failure waiting for traffic.

## Common pitfalls

- Logging a model with no declared flavour appropriate for custom serving code.
- Swapping the embedding model without rebinding the retriever and index.
- Omitting dependencies so the artefact runs only in the author notebook.
- Shipping without input examples or a signature for clients to target.
- Treating prompt quality work as a substitute for artefact element completeness.

## Exam focus

- Recite and check flavour, embedding model, retriever, dependencies, examples, and signature.
- Bind embedding model and retriever together as one vector space contract.
- State dependencies at tested versions for clean environment reconstruction.
- Log signature and input examples as the client facing contract and smoke test.

## Summary

- Six elements complete a RAG artefact: flavour, embedding, retriever, dependencies, examples, signature.
- Flavour and signature form the serving contract clients rely on.
- Embedding model and retriever must stay bound to the same vector space.
- Dependencies and examples make the artefact reproducible elsewhere.
- A missing element maps directly to a serving failure class.
