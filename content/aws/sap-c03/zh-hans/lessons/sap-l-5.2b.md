---
id: sap-l-5.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.2
lang: zh-hans
title: DevSecOps 流水线：扫描、签名、政策门与机密处理
summary: 最早可行动阶段拥有每检查。 已提交机密需轮换，不能仅从最新提交删。 私有注册表和签名保护构建输入。 运行时护栏后援流水线门，而非替代它们。 例外需要负责人和到期日。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/welcome.html
  title: AWS CodeBuild (AWS)
  checked: 2026-12-10
  expect:
  - codebuild
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
  title: What is AWS CodePipeline (AWS)
  checked: 2026-12-10
  expect:
  - codepipeline
- url: https://docs.aws.amazon.com/codeartifact/latest/ug/welcome.html
  title: AWS CodeArtifact (AWS)
  checked: 2026-12-10
  expect:
  - codeartifact
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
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
一条流水线分钟级部署却不扫任何物。漏洞库到达生产，开发提交 API 密钥流水线忠实发出，基础设施模板开放存储到互联网，数周后 Config 规则才注意到。您需要流水线中置于停缺陷处的 DevSecOps 控制，运行时护栏作后援而非第一线。
:::

## 核心知识

### 构建时安全扫描

DevSecOps 把自动安全检查插入构建和部署阶段，使发现暴露前阻断晋级。软件成分分析找构建输出漏洞依赖，静态分析找源和模板代码缺陷，机密扫描在提交和工件中搜泄漏凭证，容器镜像扫描在部署前找镜像操作系统和库漏洞。Amazon Inspector 可扫 ECR 容器镜像，CodeArtifact 策略控制依赖来源，第三方扫描器集成作构建动作。发现按严重性可修复性分诊，阻断阈值平衡安全与流水线流动，接受风险例外流程带到期。

扫描放置跟缺陷起源。依赖漏洞属构建阶段对将交付工件检查。基础设施模板缺陷属 StackSets 或 CloudFormation 应用前流水线验证，运行时 SCP 和 Config 规则后援。Inspector、GuardDuty 和 Security Hub 运行时发现反馈为下一发布流水线质量信号。只在月报运行的扫描是检测考古，关晋级扫描才是控制。考试期待考生把每检查放能对其行动的最早阶段。

例外管理决定 DevSecOps 门是真控制还是团队绕行障碍。低于交付阈值严重性的每阻断晋级需要同样待遇：负责人、修复工单、到期日和已记录业务理由，每周评审使例外不化石化为永久风险接受。扫描器调优同等纪律，因为对接受模式恒响规则训练工程师整批豁免发现。针对现有环境的基线抑制经安全团队批准一次应用，让门聚焦经流水线到达的新增缺陷，预防价值在此集中。阻断晋级、例外老化和关键漏洞修复时间指标，向管理层显示流水线改善状态还是仅制造剧场。供应链控制也需演练，如撤销包版本、轮换已暴露凭证、从私有注册表重建工件的依赖被攻破演习。DevSecOps 成熟度因此以例外卫生和演练证据衡量，而非流水线图扫描器商标。

### 机密、签名和供应链完整性

流水线机密处理是频发失败点。部署凭证存作用域流水线角色后的 Secrets Manager 或 Parameter Store，运行时注入，永不进入源、构建日志或工件层。提交机密扫描在最早点捕场景中已提 API 密钥，轮换在机密泄漏时创建修复。阶段间工件签名验证证明部署比特即构建比特，CodeArtifact 仓库策略和镜像签名功能强化容器工作负载溯源。

供应链完整性延伸到依赖。私有注册表镜像批准上游包，构建不在部署时拉任意互联网工件，依赖锁定和锁定文件使构建可复现，溯源记录把部署版本连到提交和批准。流水线角色本身由 MFA 后备身份、作用域阶段权限和 CloudTrail 审计保护，因为流水线现在是通向生产最直接路径。外部构建系统 OIDC 联合的短期凭证把身份课应用到流水线本身。

### 政策即代码和运行时后援

政策即代码表达流水线应用变更前强制的基础设施和部署规则。模板扫描器在拉取请求中拒绝公开 S3 设置、未加密卷和过宽 IAM 策略。SCP 提供组织后援，任何账户主体不可逾越，Config 规则部署后检测漂移，Security Hub 评分结果。高风险变更如网络开放或生产数据迁移保留批准门，批准人看扫描结果和变更集预览而非光秃部署按钮。

与运维集成完成 DevSecOps。生产扫描发现为归属团队队列创建流水线待办，漏洞老化如缺陷老化衡量，一模板模块重复发现触发模块重设计而非重复例外。指标覆盖扫描覆盖、阻断晋级、例外数和关键漏洞平均修复时间。专业答案是分层控制系统：流水线门停已知缺陷，运行时护栏捕政策绕过，运维发现喂入下一构建，而非任一扫描器采购。

## 实践运作方式

构建阶段加扫描和机密检查，按严重性阈值把关晋级，SCP 保持运行时后援。命令块运行含测试和扫描命令的 CodeBuild 项目形态，规格在构建规格中。

```bash
aws codebuild start-build --project-name orders-build --region us-east-1
aws codeartifact list-packages --domain example-domain --repository orders-deps --region us-east-1
```

步骤 1：构建阶段加依赖、机密和镜像扫描动作，带阻断晋级严重性阈值。批准依赖配私有 CodeArtifact 仓库，锁定文件版本锁定。

步骤 2：流水线机密从源和环境文件移入阶段作用域角色后 Secrets Manager，轮换曾入版本控制每凭证，启用提交机密扫描。

步骤 3：拉取请求和流水线验证加模板政策检查，使公开存储和宽泛 IAM 模板部署前失败，Config 和 SCP 护栏保留作运行时后援。

步骤 4：Inspector 和 Security Hub 生产发现路由归属团队待办，带老化指标，每周评审例外数，使接受风险保持显式会到期。

### 对比

| 控制点 | 捕捉 | 后援 |
| --- | --- | --- |
| 提交机密扫描 | 源历史泄漏密钥 | 轮换手册和运行时凭证作用域 |
| 构建依赖和镜像扫描 | 交付工件漏洞库 | Inspector 运行时发现入待办 |
| 模板政策检查 | 模板中公开存储和宽泛 IAM | SCP 防逾越，Config 检漂移 |
| 工件签名和私有注册表 | 被篡改或未批准构建输入 | 部署角色作用域和 CloudTrail 审计 |
| 高风险变更批准门 | 未评审生产影响 | 变更集预览和部署告警 |

:::predict 扫描器在已提交的构建文件中发现云凭据，最新提交已移除该字符串。流水线负责人在认定问题已解决前必须做什么？
假设凭据可能已经泄露。在签发服务中撤销或轮换凭据，检查其使用证据，并将后续密钥获取转移到经批准的密钥存储，使用限定到阶段的角色。移除最新字符串并不能抹去先前提交，也不会使凭据失效。记录事件负责人以及任何例外的到期时间，并尽早添加密钥扫描门槛，防止其他凭据进入历史记录。继续在流水线中保留构件签名和注册表控制，以证明构建来源。
:::

:::warning 常见误区
- 部署后月扫并称报告为控制。
- 部署凭证存日志可见构建环境变量。
- 每低严重发现阻断至团队绕流水线交付。
- 公开模板扫描发现无到期接受为例外。
- 每阶段一宽泛管理员角色保护流水线。
:::

:::exam-lens 考试重点
- 构建时扫描代码、依赖、机密和镜像把关晋级。
- 流水线机密存阶段作用域角色下机密存储。
- 以签名和私有注册表验证工件溯源。
- 评审中强制政策即代码，SCP 和 Config后援。
- 运行时发现反馈流水线待办，带老化指标。
:::

## 总结

- 最早可行动阶段拥有每检查。
- 已提交机密需轮换，不能仅从最新提交删。
- 私有注册表和签名保护构建输入。
- 运行时护栏后援流水线门，而非替代它们。
- 例外需要负责人和到期日。
