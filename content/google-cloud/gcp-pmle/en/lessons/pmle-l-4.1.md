---
id: pmle-l-4.1
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-4.1]
lang: en
title: "Serving models on endpoints: deployment and online predictions"
summary: "Endpoints serve deployed model versions online. Deployment fixes version, shape and replicas. Traffic splits stage rollout risk. Golden requests prove the serving contract. Fallback policy belongs in the caller design."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/deploy-model-api
    title: "Deploy a model by using the gcloud CLI (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Deploy a model by using the gcloud CLI"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-online-predictions
    title: "Get online inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get online inferences from a custom trained model"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A trained fraud model sits in the registry while the payments service still calls a rule engine. The ML engineer must deploy a specific registry version to an endpoint, wire the payments service to request online predictions, and prove the response contains everything the decision logic needs. Product wants a staged rollout, so the deployment plan includes traffic control and a rollback version named before the first request shifts.
:::

## What you need to know

### Endpoints as the serving contract

An endpoint is the managed serving resource that receives prediction requests and routes them to deployed model versions. Deployment binds a model version, a machine shape and replica settings into a deployed model on that endpoint. Online predictions send one or a small batch of instances and expect an immediate response, which suits interactive decisions such as payment approval. The documentation for online inferences from a custom trained model covers the request path: authenticate, address the endpoint in its region, send instances in the format the model expects, and read predictions from the response.

Input format is a contract worth testing before launch. Tabular models expect named feature values, text models expect text fields, and custom containers expect the payload your serving code defines. Build a golden request from a real held out example and assert the response shape in a smoke test. Many serving incidents are format mismatches introduced by a feature rename, and a golden request turns that class of failure into a caught test instead of a production outage.

### Deploying a version with gcloud and the API

The deploy model documentation shows the gcloud pattern: name the endpoint, region, model, display name, machine type and replica counts, then set the traffic split for the deployed model. The REST and SDK paths express the same deployed model resource with dedicated resources, machine specification and traffic allocation. Whichever path the team standardises on, the deployment record should name the registry version, machine shape, replica floor and traffic percentage. Those four fields are the rollback and cost conversation in miniature.

Deployment takes time and can fail on quota, machine availability or container readiness. Plan the change window accordingly, with the previous version still serving throughout. Traffic split percentages let a new version take a slice of live requests while the incumbent keeps the rest, which is the safe rollout shape for quality sensitive models. Monitor the slice for errors and quality signals before increasing its share. Rolling deployment replaces a deployed model in place when a full slice strategy is unnecessary, following the documented rolling pattern for model replacement.

### Reading predictions and handling errors

Online prediction responses return predictions in the model format, often with scores that downstream logic thresholds. Keep thresholding in the calling application or service layer, versioned with the business rules, rather than assuming the deployed model label is the final decision. Log request identifiers, model version, latency evidence from the client side and response summaries under your data handling policy. Those logs support dispute handling and the serving quality reviews in the monitoring lessons.

Error handling belongs to the caller design. Timeouts need deadlines and a fallback decision. Validation errors mean the request shape broke its contract and should alert loudly. Capacity errors under load mean replica or autoscaling settings need review, covered in the scaling lessons. A payments service that treats every serving failure as approve or as deny by accident has made an unreviewed policy decision. State the fallback rule in the design and test it by pointing a staging caller at a deliberately unavailable endpoint.

## How it works in practice

The deployment uses the documented gcloud pattern with a named previous version kept at full traffic initially. The commands deploy the candidate beside the incumbent rather than replacing it blindly.

```bash
gcloud ai endpoints deploy-model ENDPOINT_ID \
  --region=us-central1 \
  --model=MODEL_ID \
  --display-name=fraud-model-v7 \
  --machine-type=n1-standard-4 \
  --min-replica-count=2 \
  --max-replica-count=6 \
  --traffic-split=0=100
```

The deployment names the model identifier from the registry, the region, the machine type and the replica bounds. Traffic split syntax allocates percentages per deployed model index, so the change ticket records the incumbent and candidate shares explicitly. After deployment completes, send the golden request to the endpoint and confirm the response shape and version behaviour before shifting traffic. Then move traffic in steps while watching error rates and decision quality signals. The rollback step is a traffic change back to the incumbent deployed model, rehearsed in the ticket before launch rather than invented during an incident.

Caller integration testing deserves a staged example because endpoint deployment success and application correctness are different claims. The payments team first calls the endpoint from a staging service with golden requests covering each feature format the model expects, including missing optional fields and boundary values. Response assertions check prediction shape, score ranges and version behaviour, then load probes confirm latency at representative concurrency. Only after the staging caller proves its contract does production traffic move through a slice. During the slice, caller logs carry request identifiers joining payment records to endpoint responses, so disputes can be reconstructed row by row. Timeout behaviour gets tested by pointing a staging caller at a stopped endpoint and verifying the fallback decision engages inside the payment deadline. Each test corresponds to a failure the design named in advance: format drift, capacity shortfall and silent caller exceptions. Teams that skip the staging caller rehearsal usually meet those failures with real transactions attached. The endpoint itself rarely cares which rehearsal was skipped. The payments business does, through declines, delays and unexplainable decisions that support teams cannot reconstruct without the joined logs.

### Comparison

| Serving element | What it fixes | Failure if vague |
| --- | --- | --- |
| Registry version | Exact artefact deployed | Wrong file reaches production |
| Machine shape | Latency and cost capacity | Slow or oversized endpoint |
| Replica bounds | Floor and autoscaling ceiling | Idle cost or overload errors |
| Traffic split | Rollout slice per version | Uncontrolled full cutover |
| Golden request | Response shape proof | Format drift found by customers |

A serving deployment is four explicit choices plus a proof request. Version, shape, replicas and traffic split recorded in the ticket make rollout, cost review and rollback mechanical. Vague deployments turn each of those moments into archaeology during an incident.

### Incident review: resolve the competing explanations

A customer support endpoint begins returning a higher share of empty predictions immediately after a deployment. The alert is real, but the cause is not yet established. One hypothesis is a model regression. Another is that the caller started omitting a required feature, or that a request schema changed. Compare the deployed model version, endpoint traffic allocation, request fields and response status for the affected time window. Send a small set of approved golden requests through the serving contract and compare response shape and expected ranges with the recorded baseline. Do not retry every failure blindly: a malformed request will fail repeatedly, while transient capacity errors may recover. Separate client errors, server errors and valid responses with poor quality. A traffic split can limit exposure, but only if both versions receive comparable request populations and the split is recorded. Keep the prior version available until the candidate passes the defined quality and latency checks. The caller should own a bounded fallback when product policy permits one; silently substituting a default prediction can hide a broken contract.

:::predict After a new endpoint version, empty responses rise. The request schema also changed that morning. What evidence should decide whether to roll back?
Compare version-labelled responses and request fields against golden requests, then assess quality and error rates by version. A model rollback is warranted if the candidate is implicated under equivalent valid inputs. If requests are malformed across versions, repair the caller contract instead.
:::

```oca-lab
{
  "id": "gcp-pmle-endpoint-contract",
  "type": "branch",
  "title": "Endpoint contract triage",
  "prompt": "Traffic to a newly deployed model version is producing empty responses.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Candidate golden requests fail while incumbent requests return the expected schema. What should the operator do?",
      "choices": [
        {
          "label": "Increase candidate traffic to gather examples faster.",
          "verdict": "avoid",
          "outcome": "Exposure grows before diagnosis",
          "explain": "More traffic increases impact and yields uncontrolled evidence. Preserve the incumbent path while validating candidate behaviour."
        },
        {
          "label": "Pause candidate exposure, compare candidate request and response fields with the serving contract, and retain version-labelled evidence.",
          "verdict": "best",
          "outcome": "Candidate exposure is contained",
          "explain": "The incumbent golden request passes and the symptom is candidate-specific. Contract comparison can identify a deployment mismatch.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "Both versions fail only when the caller omits a required field. What is the correct next action?",
      "choices": [
        {
          "label": "Fix the caller to send the required field, then replay approved golden requests against both versions.",
          "verdict": "best",
          "outcome": "The shared input defect is corrected",
          "explain": "Version-independent failure under malformed input identifies the caller contract as the cause."
        },
        {
          "label": "Roll back the candidate and make no caller change.",
          "verdict": "avoid",
          "outcome": "A shared request defect remains",
          "explain": "The same malformed input breaks both versions, so reverting only the candidate does not fix the contract violation."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- Deploying an unregistered file path instead of a registry version.
- Shifting all traffic at once with no incumbent slice to roll back to.
- Skipping the golden request test for input and output shapes.
- Leaving the fallback decision for timeouts implicit in caller code.
- No traffic record, so nobody can state which version served a disputed request.
:::

:::exam-lens Exam focus
- Bind registry version, shape and replicas in deployment.
- Send online requests for interactive decisions.
- Use traffic splits for staged rollout.
- Test response shape with a golden request.
- Define caller fallback for serving failures.
:::

## Summary

- Endpoints serve deployed model versions online.
- Deployment fixes version, shape and replicas.
- Traffic splits stage rollout risk.
- Golden requests prove the serving contract.
- Fallback policy belongs in the caller design.
