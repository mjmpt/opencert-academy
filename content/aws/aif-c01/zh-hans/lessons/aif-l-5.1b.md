---
id: aif-l-5.1b
exam: aif-c01
lang: zh-hans
title: "安全数据工程、数据血缘与事实锚定：溯源、隐私与幻觉控制"
summary: "了解如何记录 AI 数据来源（数据血缘、数据编目、来源引用、模型卡）、安全数据工程最佳实践（数据质量、隐私增强技术、访问控制、完整性），以及如何通过 RAG、输出验证和置信度评分检测幻觉并锚定输出。"
---

## 场景

一家制药公司的内部研究助手根据研究报告和已发表论文回答科学家的问题。一位筹备监管检查的审计员提出了三个团队无法回答的问题：“该模型的知识库是基于哪些文档构建的，由谁审批？如何证明研究报告在获批后未被篡改？当助手给出剂量数值时，如何确认它不是凭空编造的？”数据平台负责人有一个月时间来落实溯源、数据保护和事实锚定控制措施。

## 核心知识

### 来源引用与数据起源记录

- **数据血缘 (Data lineage)** 记录数据的来源、经历的每一次转换以及最终去向：原始研究报告 -> 解析后的文本 -> 分块 -> 嵌入向量 -> 知识库。血缘关系让您能将答案追溯至源头，并在某个数据源出错时查明所有受影响的环节。
- **数据编目 (Data cataloging)** 维护数据集清单，记录其模式、负责人、分类级别和存储位置。**AWS Glue Data Catalog** 存储 Amazon S3 及其他存储中的数据元数据；**AWS Lake Formation** 在此基础上提供集中的细粒度权限管控。
- **来源引用 (Source citation)** 在 RAG 答案中标明支持每项论断的文档和段落，方便用户核查。Amazon Bedrock Knowledge Bases 会在生成响应时附带引用。
- **Amazon SageMaker Model Cards** 记录模型的训练数据来源、预期用途和评估结果，从而将模型与其数据血缘关联起来。

### 安全数据工程最佳实践

- **评估数据质量**：在数据用于训练或检索前，检查其完整性、准确性、重复项和时效性。劣质数据会产生劣质甚至有害的输出。
- **隐私增强技术 (Privacy-enhancing technologies)**：在保持数据可用性的同时降低个人数据暴露风险。示例包括对 PII 进行脱敏或遮蔽（Amazon Comprehend 可检测 PII 实体；Amazon Macie 可发现 S3 中的敏感数据）、令牌化或假名化、聚合以及差分隐私。
- **数据访问控制**：对存储桶、数据目录和向量存储实施最小权限原则；为摄取、训练和查询分配独立角色；借助 Lake Formation 实施细粒度权限控制。
- **数据完整性**：确保数据不会被悄无声息地篡改。采用版本控制、在审批时记录校验和或哈希值、按需启用一次写入存储（例如 S3 Object Lock）以及保留变更审计日志。

### 幻觉检测与事实锚定

**幻觉 (hallucination)** 是指看似流畅但缺乏事实或来源支撑的输出。减少和检测幻觉的常用技术包括：

| 技术 | 运作方式 |
|---|---|
| RAG 锚定 (RAG grounding) | 检索可信段落，指示模型仅依据这些段落作答并附带引用 |
| 上下文锚定检查 (Bedrock Guardrails) | 对每条响应的锚定度（是否有来源支撑）和相关性（是否回答了查询）打分；低于阈值的响应将被拦截或标记 |
| Automated Reasoning checks (Bedrock Guardrails) | 对照一组逻辑规则验证响应，并标出缺乏依据的论断 |
| 输出验证 (Output validation) | 通过代码核验答案：数值是否与来源一致、必填字段是否存在、格式是否有效 |
| 置信度评分 (Confidence scoring) | 依据分数（锚定分数、检索相似度分数）决定直接作答、添加警告还是转交人工 |
| 人工审核 (Human review) | 由专家在使用前核查高风险答案 |

上下文锚定阈值的取值范围为 0 至 0.99。更高的阈值能拦截更多无依据内容，但也可能误拦部分可接受的回答，因此需要结合真实案例进行调优。

### 明确各项控制的负责人

如果缺乏明确负责人，溯源和锚定控制就会流于形式。请为每项控制指定负责人：QA 团队负责文档审批及审批记录；数据平台团队负责数据目录、Object Lock 配置和哈希校验；安全团队负责 Macie 扫描发现和访问审查；应用团队负责护栏阈值和输出验证器。各位负责人按固定周期汇报异常情况，例如每周汇总隔离文件、哈希不匹配项和被拦截的回答。被拦截的回答尤其值得关注：数量激增可能意味着缺少文档、分块设置不当，或出现了语料库尚未覆盖的新类型问题。

## 实践运作方式

数据平台负责人落地了以下控制措施。

```text
Research assistant: provenance and grounding controls (AUD-512)

Lineage and catalog
  s3://rd-approved-docs/ : only documents with QA approval
  Each document: metadata file (doc_id, study_id, version, approver, approved_date, sha256)
  Glue Data Catalog table "approved_docs" lists all files with owner and classification
  Lake Formation: scientists read catalog; only QA role can write to the approved prefix
  Model card for the assistant lists the knowledge base, data sources and sync schedule

Integrity
  S3 Versioning + Object Lock (compliance mode) on the approved prefix
  Nightly job recomputes sha256 and compares with the approval record -> alert on mismatch

Privacy
  Patient-level data excluded from the corpus; Macie scan on each new upload
  Comprehend PII detection on parsed text; any hit -> quarantine for review

Grounding
  Bedrock Knowledge Base with citations (doc_id, version, page)
  Guardrail contextual grounding: grounding threshold 0.85, relevance 0.7
  Output validator: every number in the answer must appear in a cited chunk
  If grounding fails or no source found -> "No approved source answers this question."
```

### 审计员看到的单条回答证据

```text
Question: maximum daily dose tested in study RX-221 phase II?
Answer:   The highest daily dose tested was the value in table 4 of the RX-221
          phase II report (version 3), page 37. [doc RX221-P2-CSR v3, p.37]
Grounding score 0.94, relevance 0.91 -> passed
Validator: number found in cited chunk -> passed
Lineage: RX221-P2-CSR v3, approved by QA on 2026-05-02, sha256 matches approval record
```

审计员的三个问题现在都有据可查：数据目录和模型卡证明了使用了哪些文档以及由谁审批；Object Lock 和哈希校验确认文档未被篡改；引用、锚定分数和验证器证明该数值确系出自获批文档。

## 常见误区

- **缺少从答案回溯至来源的数据血缘。** 没有血缘关系，就无法证明事实出处，也难以排查所有受影响的输出。
- **以为 RAG 可以彻底消除幻觉。** 它只能减少幻觉，仍需配合锚定检查与输出验证。
- **未经测试便设定锚定阈值。** 阈值过低会放过错误内容，过高则会误拦优质回答。
- **将敏感数据“临时”复制到训练集中。** 数据在离开受控存储前就必须完成脱敏与访问控制。
- **源文档可被随意修改。** 如果获批文档能被悄无声息地改动，所有基于它们生成的答案都会失去可信度。

## 考试重点

- 描述用于记录数据起源的数据血缘、数据编目、来源引用和模型卡。
- 应用安全数据工程实践：质量检查、隐私增强技术、访问控制和完整性保护。
- 解释幻觉检测与锚定机制：RAG 锚定、上下文锚定检查、输出验证和置信度评分。

## 总结

- 数据血缘与数据目录展示 AI 数据的来源及转换过程。
- 来源引用与模型卡帮助用户和审计员将答案与模型追溯至源头。
- 安全数据工程涵盖数据质量、隐私增强技术、最小权限访问控制和数据完整性。
- RAG 锚定、锚定分数、输出验证和人工审核共同降低并捕获幻觉。
- 应结合真实样本调优锚定阈值，并将低置信度回答转交人工处理。
