---
id: sap-l-4.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.1
lang: zh-hans
title: 用 AWS 框架设计迁移策略：MAP、7 Rs 和就绪评估
summary: MAP 以资金门关分评估、动员和迁移阶段。 模式从退役与搬迁到重构，逐应用而异。 依赖映射决定波次顺序。 试点波次在大规模前证明机制。 退役应用是最便宜迁移。
origin: ai-draft
sources:
- url: https://aws.amazon.com/migration-acceleration-program/
  title: AWS Migration Acceleration Program (AWS)
  checked: 2026-12-10
  expect:
  - migration acceleration program
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
- url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
  title: What is AWS Database Migration Service (AWS)
  checked: 2026-12-10
  expect:
  - database migration service
- url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
  title: AWS Transform MGN getting started (AWS)
  checked: 2026-12-10
  expect:
  - migration
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家有 80 应用的零售商计划十八个月内退出数据中心。计划团队有服务器电子表格，无商定迁移模式，热情于一次性重写一切。财务要以里程碑挂钩资金的分阶段计划。您需要一种基于评估、逐应用模式选择和先证明波次再承诺全域的资助动员的迁移策略。
:::

## 核心知识

### 移动前评估和商业案例

AWS Migration Acceleration Program，即 MAP，经评估、动员和迁移阶段结构化大型迁移，资金和合作伙伴支持与进度挂钩。评估发现环境：应用、依赖、数据量、许可约束、网络带宽和运维就绪度。应用发现数据喂入依赖映射，使波次规划尊重集成现实而非服务器清单。商业案例量化总成本、避去数据中心成本、风险降低和延迟成本，设定迁移资金包络。技能、落地基线成熟度和运维工具就绪缺口早期评分，因为落地未就绪落地基线的迁移波次会在云中造新遗留。

评估输出是组合视图，每应用有负责人、关键性、依赖清单、数据引力、合规范围和候选迁移模式。按依赖和业务就绪排序的应用形成功可执行的波次。认证、监控和备份等共享基础设施必须先落地，因为工作负载波次依赖它们。考试期待把 MAP 描述为带评估证据和资金门的分阶段计划，而非工具采购。发现和落地就绪前就开始服务器复制的计划，跳过防波次失败的阶段。

MAP 式资金周边的计划治理值得注意，因为迁移资金塑造行为。按评估完整性和试点波次证据释放的资金，奖励发现严谨，而按已移服务器数释放资金，奖励最容易服务器的快速搬迁并将困难应用留给截止日。因此波次指标报告负责人接受的业务系统、已验数据和已测回滚，而非已启实例。技能就绪与资金门并立，因为只有一名工程师理解的工厂模式，在生产规模成为关键人依赖。加速计划下合作伙伴和厂商贡献有助于工具和评估，但波次接受的问责仍在必须验证目标功能的应用负责人。依赖发现质量在长计划中随源环境变更衰减，因此每波次前刷新发现，而非把初始评估当永久真相。迁移考试场景模式中心于这些计划机制，胜答在截止日和资金约束下排序评估、模式选择、动员证明和受门波次，纯工具的答案则忽略。

### 迁移模式，即 7 Rs

搬迁并运行（rehost）以最小变更提升并转移工作负载，适合紧急退出和价值在业务服务而非平台的工作负载。重新置平台（replatform）做针对性云优化，如把自管理数据库移到 RDS 而保留应用架构。重新采购（repurchase）迁 SaaS 产品，结束当前系统运行。重构或重新架构（refactor）按云原生模式重设计应用，成本最高、潜在价值最高。退役在评估中发现冗余系统时关停。保留因延迟或法规等明确原因把工作负载留本地，带再评审日期。重新定位在 AWS VMware 支持适用处搬动 hypervisor 级基础设施而不改客户机，有时在旧枚举中计入 rehost 变体。

模式选择逐应用、基于证据。无差异的商品内部工具是重新采购或退役候选。数据中心退出截止日下稳定营收系统是 rehost 候选，优化延期。许可痛点数据库繁重系统是重新置平台候选。扩缩失败的差异化产品是可回收投资的 refactor 候选。处处应用 refactor 最大计划风险和延迟，处处 rehost 则搁置优化价值。专业组合有意混合模式，rehost 买时间处明确延期优化。

### 动员和波次执行就绪

动员构建每波次使用的机制：落地基线账户和护栏、网络连接、身份联合、迁移工具、波次手册和受训团队。小试点波次端到端证明机制，包括回滚、可观测和成本报告，然后生产波次才扩。迁移工厂为可重复模式形成，许多相似应用经标准化流水线移动，逐应用变体以配置而非定制项目处理。治理跟踪波次就绪门：依赖清理、数据迁移演练、切换窗口、回滚触发和迁移后优化待办。

与 MAP 式里程碑挂钩的资金，随波次证明释放投资，保护计划免于大爆炸承诺。运维就绪并行运行：云模式手册、值班、备份和监控在试点波次演练，使生产波次继承可用运维。考试期待考生排序就绪、试点、工厂和波次，并以与截止日、差异、许可和依赖证据挂钩的理由，从 7 Rs 给每应用点名模式。

## 实践运作方式

给组合评分、逐应用指派模式、首波次前建落地基线。命令块列出试点波次用来验证复制健康的迁移工具任务。

```bash
aws datasync list-tasks --region us-east-1
aws dms describe-replication-tasks --region us-east-1
```

步骤 1：发现应用、依赖、数据量和许可，记录关键性、合规范围和负责人。早期识别退役和重新采购候选，因为它们缩小每后续波次。

步骤 2：从 7 Rs 逐应用指派模式，一段理由引用截止日压力、差异、许可成本和依赖约束。按依赖顺序排序波次，共享服务在先。

步骤 3：动员落地基线、连接、身份、备份、监控和迁移工厂工具。运行含每主要模式一代表应用的试点波次并演练回滚。

步骤 4：经工厂执行生产波次，每波次按演练结果设门，按波次里程碑资助计划，并记录 rehost 应用优化待办而非丢失。

### 对比

| 模式 | 选择时机 | 计划说明 |
| --- | --- | --- |
| Rehost | 数据中心退出截止主导 | 优化待办记录待后 |
| Replatform | 针对性托管服务收益明确 | 数据库移到 RDS 或 Aurora 级服务 |
| Repurchase | 商品需要且 SaaS 产品可行 | 结束当前系统运行 |
| Refactor | 差异化产品在云模式失败 | 最高投资，按价值片分阶段 |
| Retire 或 retain | 冗余或法规约束 | Retain 带再评审日，retire 立即缩范围 |

:::predict 投资组合探索发现某应用程序有数据中心退出期限、尚未厘清的上游依赖关系，而且着陆区试点尚未测试回滚。它应进入下一波生产迁移吗？
现在先不要将它放入生产迁移批次。更新依赖关系证据，在具代表性的试点环境完成着陆区与回滚验证，再选定并说明该应用程序的迁移模式，并以负责人验收作为波次批准条件。
:::

```oca-lab
{
  "id": "sap-l-4.1-branch",
  "type": "branch",
  "title": "设定迁移批次的关卡",
  "prompt": "阅读各决策点的证据，选择符合证据的行动。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "探索清单列出一个依赖关系尚未厘清的应用程序，其着陆区试点也未测试回滚。是否应进行正式迁移？",
      "choices": [
        {
          "label": "数据中心退出期限比迁移批次的准备证据重要，因此立即开始复制。",
          "verdict": "avoid",
          "outcome": "在依赖关系和回滚准备都尚未解决时就开始复制。",
          "explain": "期限不能取代依赖关系探索或具代表性的回滚测试；在波次关卡达成前先暂停该工作负载。"
        },
        {
          "label": "先暂停纳入生产迁移批次，更新依赖关系，并先完成具代表性的试点与回滚证据。",
          "verdict": "best",
          "outcome": "在了解依赖关系和回滚路径之前，该应用程序不会进入生产迁移。",
          "explain": "批准生产迁移批次前，更新依赖关系图并收集试点与回滚结果。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "试点已证明着陆区可用，负责人确认应用程序稳定且没有重新设计以创造差异化的理由，但退出期限接近。哪项迁移提案最合适？",
      "choices": [
        {
          "label": "采用重新托管，并记录迁移后的优化待办清单及负责人验收关卡。",
          "verdict": "best",
          "outcome": "重新托管适合稳定、目前没有重新设计理由且退出期限接近的应用程序，同时保留优化作为有追踪的后续工作。",
          "explain": "记录优化待办清单与负责人关卡，避免迁移速度让后续改善工作消失。"
        },
        {
          "label": "没有差异化需求且期限接近，仍在迁移前重构应用程序。",
          "verdict": "avoid",
          "outcome": "没有证据显示不必要的重新设计能支持迫近的退出期限，只会增加范围和时间。",
          "explain": "只有在业务或技术上的差异化理由支持时才选择重构；目前证据支持范围受限的重新托管提案。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 发现、落地基线和波次依赖规划存在前就开始服务器复制。
- 因云原生听着现代就给每应用指派 refactor。
- 忽视退役候选，它们免费缩小波次和资金需求。
- 跳过试点波次，把未证明工厂扩到生产应用。
- 按服务器清单顺序排波次，无依赖映射。
:::

:::exam-lens 考试重点
- 移动开始前评估环境并构建商业案例。
- 以证据从 7 Rs 逐应用选迁移模式。
- 动员落地基线、技能和工具，再以试点波次证明。
- 经带就绪门的迁移工厂运行可重复波次。
- 对 rehost 工作负载明确延期优化，而不是丢失。
:::

## 总结

- MAP 以资金门关分评估、动员和迁移阶段。
- 模式从退役与搬迁到重构，逐应用而异。
- 依赖映射决定波次顺序。
- 试点波次在大规模前证明机制。
- 退役应用是最便宜迁移。
