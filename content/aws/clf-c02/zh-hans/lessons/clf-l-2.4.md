---
id: clf-l-2.4
exam: clf-c02
lang: zh-hans
title: "安全服务：Shield、WAF、GuardDuty、Inspector、Security Hub 与获取帮助的渠道"
summary: "哪项 AWS 服务用于拦截攻击、哪项用于检测威胁、哪项用于发现漏洞或敏感数据、网络控制如何配合，以及从何处获取安全建议与产品。"
---

## 场景

一家在线票务销售商度过了糟糕的一周。周二，一场大型演唱会开票期间网站遭遇流量洪水攻击。周三，日志显示有人使用本应仅限办公室使用的访问密钥，从已知攻击 IP 段发起了 API 调用。周四，扫描报告指出两台 EC2 实例上存在含有已知漏洞的过时软件库。周五，CISO 要求运维负责人制定方案：每类问题分别由哪项 AWS 服务处理、团队如何在同一界面查看所有安全发现，以及下次遇到问题时从哪里获得帮助。

## 核心知识

### 防护、检测、发现与响应

AWS 安全服务可分为几大类别。先记住类别，答题时就更容易定位正确答案。

| 类别 | 回答的问题 | 服务 |
|---|---|---|
| **防护** | 如何在攻击到达应用之前将其拦截？ | AWS Shield、AWS WAF、AWS Firewall Manager、安全组、网络 ACL |
| **检测** | 当前是否正在发生可疑活动？ | Amazon GuardDuty |
| **发现弱点** | 环境中哪些部分存在漏洞或风险暴露？ | Amazon Inspector、Amazon Macie、AWS Trusted Advisor |
| **汇总** | 在哪里统一查看所有发现？ | AWS Security Hub |
| **调查** | 这条安全发现的根本原因是什么？ | Amazon Detective |

### AWS Shield

**AWS Shield** 用于防御分布式拒绝服务（DDoS）攻击。**Shield Standard** 对所有 AWS 客户自动启用且无额外费用，可防御针对 Amazon CloudFront 和 Amazon Route 53 等服务的常见网络层和传输层攻击。**Shield Advanced** 是付费服务，增加了更强的检测与缓解能力、攻击可见性、AWS Shield Response Team 支持，以及针对攻击引发的扩容费用的成本保护。

### AWS WAF

**AWS WAF** 是 Web 应用防火墙。您可以编写规则或使用托管规则组来检查 HTTP 和 HTTPS 请求，并执行允许、拦截或计数操作。规则能够阻止 SQL 注入和跨站脚本等常见攻击、限制请求速率、拦截恶意机器人或按国家/地区过滤。WAF 可挂载在 Amazon CloudFront 分发、Application Load Balancers 和 Amazon API Gateway API 等资源上。Shield 阻挡流量洪水；WAF 按内容过滤请求。

### Amazon GuardDuty

**Amazon GuardDuty** 是威胁检测服务。它分析 AWS CloudTrail 事件、VPC Flow Logs 和 DNS 日志等数据源，并利用威胁情报和机器学习生成安全发现，例如来自已知恶意 IP 的 API 调用、实例与加密货币矿池通信，或凭据在异常地点被使用。您只需按 Region 开启即可，核心数据源无需安装代理。

### Amazon Inspector

**Amazon Inspector** 是自动化漏洞管理服务。它持续扫描 Amazon EC2 实例、Amazon ECR 中的容器镜像以及 AWS Lambda 函数，查找已知软件漏洞和意外的网络暴露，并为每条发现评分。当新漏洞发布时，它会自动重新扫描。

### Amazon Macie 与 Amazon Detective

- **Amazon Macie** 用于发现 Amazon S3 中的敏感数据（如个人身份信息），并报告公开或未加密的存储桶。
- **Amazon Detective** 通过构建相关活动关系图，帮助调查安全发现的根本原因。

### AWS Security Hub

**AWS Security Hub** 提供跨账户的安全态势视图。它将来自 GuardDuty、Inspector、Macie 以及合作伙伴工具的安全发现集中到一处，并对照安全标准和最佳实践运行自动化检查。运维负责人正是在这里统一查看这糟糕一周内四天的全部问题。

### 网络层控制

- **安全组（Security groups）** 是实例和网络接口上的有状态防火墙，仅支持允许规则。
- **网络 ACL（Network ACLs）** 是子网上的无状态规则，同时支持允许和拒绝规则。
- **AWS Firewall Manager** 可在组织内的多个账户中统一应用 WAF 规则、Shield Advanced 防护和安全组策略。

### 获取安全帮助的渠道

- **AWS Trusted Advisor** 检查您的环境并提出建议，以节省成本、提高可用性与性能，或帮助修补安全缺口（如开放端口或未启用 MFA 的根用户）。完整检查项需要 Business Support+ 或更高级别计划；Basic 计划提供核心检查集。
- **AWS Marketplace** 汇集了可在 AWS 上购买并部署的第三方安全产品，如防火墙和终端防护软件。
- **AWS 文档**、**AWS Knowledge Center**、**AWS Security Center** 和 **AWS Security Blog** 提供官方指导与示例。

## 实践运作方式

运维负责人将方案整理为一张问题与控制对照表，并列出实施步骤。

```text
Problem                        Service             Action
Tuesday: traffic flood          Shield Standard     already on, automatic
                                Shield Advanced     evaluate for sale days
                                AWS WAF             rate-based rule on CloudFront
Wednesday: calls from bad IPs   GuardDuty           enable in all Regions in use
                                IAM                 rotate the key, move to a role
Thursday: vulnerable library    Inspector           enable EC2 and ECR scanning
                                Systems Manager     patch in next change window
Friday: one view                Security Hub        enable, add GuardDuty and Inspector
```

### 开启威胁检测

团队通过 CLI 在主 Region 开启 GuardDuty：

```text
aws guardduty create-detector --enable --region eu-west-1
```

安全发现会出现在 GuardDuty 控制台中，包含严重程度、受影响资源和建议操作。随后 Security Hub 会将其与 Inspector 的发现一并展示。

### 在 AWS WAF 中配置限速规则

团队在 CloudFront 分发的 Web ACL 中添加基于速率的规则：拦截任何在五分钟窗口内请求次数超过阈值的单个 IP 地址。正常购票粉丝分布在大量不同地址上，因此可以顺利通过，而单个高频异常来源则会被拦截。

### 响应 GuardDuty 安全发现

团队立即停用安全发现中涉及的访问密钥，并在 CloudTrail 中核查该密钥发起的每一次调用。使用该密钥的脚本随后改为采用 IAM 角色，不再留下可供窃取的长期密钥。

## 常见误区

- **用 WAF 应对大流量 DDoS 攻击。** Shield 负责防御 DDoS；WAF 负责按内容和速率过滤请求。两者配合使用。
- **混淆 GuardDuty 与 Inspector。** GuardDuty 从日志中检测活跃威胁。Inspector 查找软件漏洞和网络暴露。
- **以为 Shield Standard 需要额外付费。** 它对所有客户免费且自动开启。Shield Advanced 才是付费版本。
- **用 Macie 扫描漏洞。** Macie 用于发现 S3 中的敏感数据；Inspector 才用于发现漏洞。
- **只在单个 Region 开启服务。** GuardDuty 和 Security Hub 均为区域级服务，应在所有运行工作负载的 Region 中启用。

## 考试重点

- 将威胁匹配到正确的服务：DDoS 对应 Shield，请求过滤对应 WAF，威胁检测对应 GuardDuty，漏洞扫描对应 Inspector。
- 掌握 Shield Standard 与 Shield Advanced 的区别。
- 识别 Security Hub 作为安全发现与态势检查的集中视图。
- 明确获取安全信息的渠道：Trusted Advisor、Knowledge Center、Security Center、AWS 文档、Marketplace。
- 了解安全组与网络 ACL 属于网络层控制。

## 总结

- Shield 防御 DDoS；Standard 免费且自动开启，Advanced 增加响应团队支持与成本保护。
- WAF 通过规则在 CloudFront、负载均衡器和 API Gateway 上过滤 Web 请求。
- GuardDuty 通过日志检测威胁；Inspector 查找漏洞；Macie 发现敏感数据。
- Security Hub 汇总安全发现并对照标准检查安全态势。
- Trusted Advisor、AWS 文档和 Marketplace 是获取安全指导与产品的主要渠道。
