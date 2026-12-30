---
id: mla2-l-2.2b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.2]
lang: en
title: "Customizing FMs with fine-tuning, continued pre-training, and model distillation"
summary: "Customize foundation models on Amazon Bedrock and SageMaker AI using LoRA/PEFT, supervised fine-tuning, continued pre-training, and teacher-student model distillation while avoiding catastrophic forgetting."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
    title: "Customize your model in Amazon Bedrock (AWS)"
    checked: 2026-12-30
    expect: ["Customize your model to improve its performance"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
    title: "Customize a model with distillation in Amazon Bedrock (AWS)"
    checked: 2026-12-30
    expect: ["Customize a model with distillation in Amazon Bedrock"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-customization-fine-tuning.html
    title: "Fine-tuning custom models in Amazon Bedrock (AWS)"
    checked: 2026-12-30
    expect: ["Amazon Bedrock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Teacher latency and customization overrun
A financial compliance team uses a flagship frontier foundation model on Amazon Bedrock to classify regulatory clauses into 42 internal control codes with JSON output. Accuracy meets the 96% target, yet per-request latency hits 2.8 seconds and monthly token costs keep rising. Meanwhile, testing a smaller off-the-shelf model drops classification accuracy to 74%. Using **Amazon Bedrock Model Distillation** and targeted fine-tuning transfers the teacher's domain accuracy into a fast student model at a fraction of the serving cost.
:::

## Comparing FM customization methods on AWS

Foundation models ship with broad general reasoning, yet enterprise workloads often need tighter format guarantees, specialized domain vocabulary, or smaller, lower-latency inference footprints. On MLA-C02, you compare four customization strategies across **Amazon Bedrock** and **Amazon SageMaker AI**:

1. **Task-specific prompt engineering and few-shot prompting**: First verify whether clear instructions, structured tool schemas, and 3 to 10 curated examples solve the gap before touching model weights.
2. **Supervised Fine-Tuning (SFT)**: Adapts a pre-trained FM using labeled prompt-response pairs in JSONL stored in S3. SFT teaches specific tone, structured schemas, routing logic, or classification boundaries. On SageMaker AI (or Bedrock managed customization), parameter-efficient fine-tuning (**PEFT** / **LoRA**, Low-Rank Adaptation, and **QLoRA**) freezes base model weights and trains tiny low-rank adapter matrices, cutting GPU memory by 60% to 80% and making adapter swaps lightweight.
3. **Continued Pre-Training (CPT)**: Continues next-token unsupervised training on massive corpora of raw domain text (proprietary engineering telemetry, legal archives, semiconductor specs) so the base model internalizes domain terminology before downstream SFT or RAG.
4. **Model Distillation**: Transfers knowledge from a large, high-accuracy **teacher** FM to a smaller, faster, cheaper **student** FM within the same model family on Amazon Bedrock. Bedrock synthesizes training responses from your domain prompts (or pairs your labeled prompt-response logs) using the teacher model and fine-tunes the student automatically.

| Customization method | Training data required | Compute and memory footprint | Best engineering use case | Hosting requirement in Bedrock |
|---|---|---|---|---|
| **Supervised Fine-Tuning (SFT)** | Hundreds to thousands of labeled prompt-response JSONL pairs | Moderate; low with LoRA/QLoRA | Output formatting, domain classification, style alignment | On-Demand (supported models) or Provisioned Throughput |
| **Continued Pre-Training (CPT)** | Millions+ tokens of unlabeled domain documents | High (multi-epoch token pass) | Proprietary domain jargon and internal abbreviations | Dedicated custom model hosting (Provisioned Throughput) |
| **Model Distillation** | Unlabeled representative prompts or historical prompt-response logs | Automated teacher generation + student SFT | Matching frontier accuracy at compact student latency and cost | Custom distilled model endpoint (Provisioned Throughput / supported tier) |

:::exam-lens Choosing between Fine-Tuning, Continued Pre-Training, and Distillation
Look for the bottleneck described in the stem:
- Need **lower latency and lower inference cost** while keeping the accuracy of a large frontier model? Choose **Model Distillation** (teacher to student).
- Have **millions of tokens of unlabeled proprietary manuals** with dense unfamiliar jargon? Choose **Continued Pre-Training**.
- Have **1,000 labeled prompt-completion examples** to enforce strict JSON classification or brand tone? Choose **Supervised Fine-Tuning** (or **LoRA** on SageMaker AI).
:::

## Tuning FM hyperparameters and preventing catastrophic forgetting

Even managed customization jobs on Amazon Bedrock and SageMaker JumpStart expose core training hyperparameters (`epochCount`, `batchSize`, `learningRate`, `learningRateWarmupSteps`). Setting them carelessly causes silent overfitting or **catastrophic forgetting** (where the customized model nails your narrow JSON schema but loses basic reasoning, instruction following, or safety alignment).

Follow these operational guardrails when tuning FMs:

- **Low learning rates with warmup**: Fine-tuning uses orders of magnitude smaller learning rates (`1e-5` to `2e-4` for LoRA, even lower for full-weight SFT) than pre-training from scratch, paired with linear warmup steps and cosine decay so early batches do not destabilize pre-trained attention weights.
- **Short epoch budgets (`1` to `5` epochs)**: Over-training small 500-example JSONL datasets for 20 epochs causes verbatim memorization and destroys generalization. Inspect validation loss after every epoch and stop before validation loss diverges upward.
- **Regularization and replay mixing**: In SageMaker/LoRA fine-tuning, apply LoRA dropout (`0.05` to `0.1`), weight decay, and **data replay** (mixing 10% to 20% general instruction examples alongside domain-specific pairs) to preserve general reasoning and prevent catastrophic forgetting.
- **Batch size and gradient accumulation**: On memory-limited SageMaker GPU nodes, keep per-GPU micro-batch size small (`1` to `4`) and use **gradient accumulation steps** to achieve an effective global batch size of 32 to 128 without OOM crashes.

:::warning Do not confuse retrieval quality with model weight limits
If an FM fails because it cannot cite your newest product SKU launched yesterday, fine-tuning or distilling the model will **not** fix freshness and can increase hallucination confidence. Keep factual retrieval inside **Amazon Bedrock Knowledge Bases** (and optimize your chunking, hybrid search, and embedding model) while using fine-tuning or distillation strictly for reasoning behavior, domain style, and output format.
:::

## Launching customization and distillation on Amazon Bedrock

Amazon Bedrock runs `create-model-customization-job` asynchronously against S3-staged JSONL training and validation datasets without managing EC2 GPU clusters. Ensure your IAM execution role grants `s3:GetObject` on input files and `s3:PutObject` on the output metrics prefix, and encrypt datasets with AWS KMS if required by compliance.

```bash
# Launch a supervised fine-tuning customization job on Amazon Bedrock
aws bedrock create-model-customization-job \
  --job-name compliance-classifier-sft-v1 \
  --custom-model-name compliance-nova-lite-v1 \
  --role-arn arn:aws:iam::111122223333:role/BedrockCustomizationRole \
  --base-model-identifier amazon.nova-lite-v1:0 \
  --customization-type FINE_TUNING \
  --training-data-config '{"s3Uri":"s3://compliance-ml-data/sft/train.jsonl"}' \
  --validation-data-config '{"validators":[{"s3Uri":"s3://compliance-ml-data/sft/val.jsonl"}]}' \
  --output-data-config '{"s3Uri":"s3://compliance-ml-data/sft/output/"}' \
  --hyper-parameters '{"epochCount":"3","batchSize":"8","learningRate":"0.00001"}'

# Poll customization job status and validation metrics location
aws bedrock get-model-customization-job \
  --job-identifier compliance-classifier-sft-v1 \
  --query '{Status:status,Output:outputDataConfig.s3Uri}'
```

For **Model Distillation**, pass `customizationType: "DISTILLATION"` along with `customizationConfig.distillationConfig` specifying the `teacherModelIdentifier` and the student `baseModelIdentifier` (plus your prompt dataset in S3). Bedrock automatically handles teacher inference generation, synthetic response quality checks, and student fine-tuning, writing training/validation loss curves to `outputDataConfig.s3Uri`.

Once customization finishes, review `training_metrics.csv` and `validation_metrics.csv` in S3 before provisioning throughput or evaluating with Bedrock Evaluations.

## Optimizing retrieval components alongside customization

When combining RAG with customized models, tuning the retrieval stack often yields larger accuracy gains at lower cost than heavy weight updates:

- **Fine-tune or swap embedding models**: Generic English embeddings miss proprietary abbreviations or code syntax. Switching to domain-appropriate embeddings (or fine-tuning an open-source sentence-transformer on SageMaker using positive/negative query-passage pairs) improves top-5 retrieval recall.
- **Tune chunk overlap and hybrid weights**: Adjust vector-to-BM25 balance and add a cross-encoder **reranker** so the customized student model receives concise, high-signal evidence instead of noisy filler chunks.

:::predict Predict before checking: your team fine-tunes a 7B model on 800 SQL-generation pairs for 15 epochs. Training loss drops to 0.02, validation loss climbs steadily after epoch 4, and the model now refuses basic general summarization tasks it handled cleanly before. What two failures occurred?
**Overfitting** (memorizing the 800 training pairs after epoch 4) and **catastrophic forgetting** (overwriting general instruction-following capability). Fix both by stopping at epoch 3 to 4 using early validation checkpoints, lowering the learning rate, using LoRA adapters, and mixing general instruction replay examples into the training corpus.
:::

## Resolving the compliance latency overrun

Using **Amazon Bedrock Model Distillation** solves the compliance bottleneck cleanly:

- **Teacher-student transfer**: Select the accurate flagship model as the **teacher** and a compact sibling model as the **student**, supplying 5,000 anonymized historical compliance prompts in S3.
- **Verification**: Validate the distilled student against a held-out 500-clause golden set (verifying JSON validity and control-code F1 >= 96%) before migrating production traffic off the slower teacher endpoint.
