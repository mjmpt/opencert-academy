---
id: sap-l-2.3b
exam: sap-c03
lang: zh-hans
title: "治理运维：Config、Security Hub、Audit Manager 与委派管理"
summary: "['Config 记录状态历史，CloudTrail 记录 API 活动。', 'Security Hub 统一发现并按标准给账户评分。', '委派管理使日常治理脱离管理账户。', '证据须保留在工作负载管理员无法篡改处。', '发现归属和到期日把仪表板转为修复。']"
---

## 场景

一个安全团队从四个不同控制台接收发现，却仍答不了简单审计问题：哪些账户存持卡人数据、它们是否加密、上月谁改了网络规则。每工作负载账户各跑脚本。您需要带一条证据链、持续配置检查的中心治理运维，和无需管理账户即可日常工作的委派管理。

## 核心知识

### 作为配置记录的 AWS Config

AWS Config 记录受支持资源的配置变更，并按规则评估。规则可表达基线，例如加密卷、受限安全组、资源上标签存在。一致性包打包可跨账户和 Region 部署的规则和修复基线。配置历史回答改了什么、何时、由谁，在资源层，补足记录 API 活动的 CloudTrail。聚合器把 Config 数据收集到中心安全账户以便组织范围查询，审计问题便成为查询而非四十次账户访问。

Config 修复可用 SSM Automation 手册自动执行，由不合规评估触发，限于已证明的情形，例如启用加密标志或移除公开访问设置。自动化边界重要：附加宽泛权限的自动修复成为新风险。因此检测治理配对中心聚合、规则归属、最小权限修复手册，和不合规接受的例外跟踪。考试期待把 Config 描述为带历史的持续配置评估，而非日志服务，并与 CloudTrail API 审计区分。

归属含糊时，发现聚合会自带运维风险。若团队无修复证据便抑制或归档发现，Security Hub 分数可在表面改善而关键发现老化，这正是抑制规则需要理由、到期和负责人字段，把它们像例外一样评审的原因。经 StackSets 部署的 Config 一致性包，也可在中心团队更新包而工作负载团队固定旧版本时，在各账户意义漂移，因此包版本成为证据记录一部分。Inspector 覆盖也值得同样怀疑：扫描的实例和容器镜像是可验证清册，在 CMDB 式报告中发现的未扫描工作负载是治理缺口，而非任何人应庆祝的扫描功能。Audit Manager 从这些源构建的证据继承其质量，因此被自动检查标为满足的控制，需要抽查核实该检查仍在评估审计员将抽样的资源类别。专业运维模式因此把治理工具准确性当作维护系统，带覆盖报告和抽样再验证，连同管理层看到的头条分数。

### 作为发现源的 Security Hub、GuardDuty 与 Inspector

AWS Security Hub 把 GuardDuty、Inspector、Macie、AWS Config 安全检查和合作伙伴产品等服务的发现集中到统一模式，按 CIS AWS Foundations Benchmark 和 AWS Foundational Security Best Practices 等安全标准评分。GuardDuty 无代理地分析 CloudTrail、VPC 流和 DNS 日志中的恶意活动模式。Amazon Inspector 扫描 EC2 实例和容器镜像的软件漏洞和网络可达性暴露。Amazon Macie 发现 S3 中的敏感数据。Security Hub 标准按账户和标准产生合规分数，这是管理层实际读的仪表板。

发现流需要分诊设计。中心安全账户经委派管理接收发现，经 EventBridge 把高严重度条目路由到归属团队，在工单系统跟踪修复状态。自定义动作和自动化规则可凭有文档理由丰富或抑制已知误报。无归属分数衰变为噪声，因此每标准失败需要账户负责人和到期日。这一运维层把检测服务转为治理：证据中心，归属本地，进度以标准分数移动而非只发现数量衡量。

### 审计证据和委派管理

AWS Audit Manager 收集对其提供框架或您定义的自定义评估的审计证据。评估从 Config 规则、Security Hub 控制和人工证据上传拉证据，并按控制为审计员整理。委派管理把组织服务管理分配给成员账户，例如 Security Hub 和 GuardDuty 交安全账户、CloudTrail 组织跟踪交日志档案账户、共享 Route 53 解析器规则交网络账户。日常治理工作于是从成员账户以作用域角色运行，而不是管理账户根。

证据设计在审计前就开始。S3 中带 Object Lock 的 CloudTrail 日志保留期、Config 历史保留和发现历史保留，决定数月后能证明什么。跨账户证据需要日志档案账户接收不可变副本，工作负载管理员无法更改，这既是工具选择也是 SCP 和存储桶策略设计问题。场景中的审计问题由三源联合回答：资源状态历史看 Config，谁做过什么看 CloudTrail，控制状态看 Security Hub 标准。三者单靠任一都答不全。

## 实践运作方式

把 Config 聚合和 Security Hub 委派管理集中到安全账户，再衡量一项标准。命令块经列出审计账户规则的 CLI 形态创建组织 Config 规则评估视图。

```bash
aws configservice describe-rules --region us-east-1
aws securityhub get-findings --max-results 20 --region us-east-1
```

步骤 1：指定安全账户为 Security Hub、GuardDuty 和 Inspector 的委派管理员。启用所选标准，例如 AWS Foundational Security Best Practices 和 CIS AWS，并确认发现从工作负载账户聚合。

步骤 2：经 StackSets 从安全账户为加密、公开访问和标签基线部署 Config 一致性包。中心聚合结果，给每失败账户分配负责人和修复日期。

步骤 3：经 EventBridge 把高严重度发现路由到工单系统，带账户、资源和标准上下文。只为已证明安全的修复加自动化，每项在作用域 SSM Automation 角色下运行。

步骤 4：从 Config 和 Security Hub 控制为下一次评估在 Audit Manager 构建审计证据视图，日志档案跟踪保留覆盖审计窗口，证据存储桶应用 Object Lock。

### 对比

| 服务 | 回答哪个问题 | 中心负责人模式 |
| --- | --- | --- |
| AWS Config | 资源状态是什么、如何变更 | 聚合到安全账户 |
| CloudTrail | 谁何时调用了哪个 API | 组织跟踪到日志档案 S3 |
| Security Hub | 账户按标准评分如何 | 委派管理员安全账户 |
| GuardDuty 与 Inspector | 某物是否恶意或有漏洞 | 发现流入 Security Hub |
| Audit Manager | 能否向审计员证明控制 | 用自动证据构建的评估 |

该表是本课的决策捷径。请对照场景重读此表，并写出与工单中所述约束匹配的那一行，而不是最熟悉的那一行。

## 常见误区

- 手工访问四十个账户，只为回答一个关于加密和变更的审计问题。
- 收集发现却无负责人、到期日或工单路径，分数永不移动。
- 以宽泛权限自动修复，创建新的提权路径。
- 让工作负载管理员更改证明其合规的证据存储桶。
- 把 Config 当 API 日志，丢失 CloudTrail 提供的谁与何时细节。

## 考试重点

- 中心聚合 Config 历史，用一致性包评估基线。
- 在委派管理下在 Security Hub 中心化发现并按标准评分。
- 把发现路由到归属团队并跟踪修复。
- 用自动源构建带不可变保留的审计证据。
- 用委派管理员使治理无需管理账户运行。

## 总结

- Config 记录状态历史，CloudTrail 记录 API 活动。
- Security Hub 统一发现并按标准给账户评分。
- 委派管理使日常治理脱离管理账户。
- 证据须保留在工作负载管理员无法篡改处。
- 发现归属和到期日把仪表板转为修复。
