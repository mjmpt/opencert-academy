---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: zh-hans
title: "安全服务：Shield、WAF、GuardDuty、Inspector、Security Hub 与获取帮助的渠道"
summary: "哪些 AWS 服务阻断攻击、检测威胁、发现漏洞或敏感数据，网络控制如何配合，以及从何处获取安全建议与产品。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 糟糕一周的事件响应计划
一家在线票务网站连续三天遭遇打击：周二演唱会开售期间遭受大流量 DDoS 洪水攻击，周三日志显示泄露凭据被恶意 IP 调用，周四两台 EC2 Web 服务器暴露了未修补的软件库 CVE。将每种威胁精确映射到对应的 **AWS 防护、检测、扫描与聚合服务**，即可为运维团队构建统一防线。
:::

## AWS 安全服务如何从边缘防护分层到集中可见性

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "将 DDoS、Web 攻击、活跃威胁与 CVE 映射到合适的 AWS 安全服务",
  "caption": "Shield 吸收 DDoS 洪水流量，WAF 过滤恶意 HTTP 请求，GuardDuty 基于日志检测活跃威胁，Inspector 扫描软件漏洞，Security Hub 聚合全部发现。",
  "trademark": "OpenCert Academy 基于 AWS 文档绘制的原创架构图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "nodes": [
    { "id": "sh", "role": "DDoS 防御", "label": "AWS Shield" },
    { "id": "waf", "role": "L7 HTTP 过滤", "label": "AWS WAF" },
    { "id": "gd", "role": "威胁检测", "label": "Amazon GuardDuty" },
    { "id": "insp", "role": "CVE 扫描", "label": "Amazon Inspector" },
    { "id": "hub", "role": "统一视图", "label": "AWS Security Hub" }
  ],
  "edges": [
    { "from": "sh", "to": "waf", "label": "净化后的 L3/L4 流量" },
    { "from": "waf", "to": "gd", "label": "运行日志" },
    { "from": "gd", "to": "hub", "label": "威胁发现" },
    { "from": "insp", "to": "hub", "label": "CVE 发现" }
  ],
  "steps": [
    {
      "label": "1. 在边缘吸收大流量 DDoS 攻击（AWS Shield）",
      "note": "Shield Standard 对所有 AWS 账号自动且免费启用（提供 CloudFront 与 Route 53 的 L3/L4 防护）。付费版 Shield Advanced 增加增强缓解、Shield Response Team (SRT) 支持以及 DDoS 扩容成本保护。",
      "activeNodes": ["sh"],
      "states": { "sh": "DDoS 已缓解" },
      "badge": "Shield 挡住流量洪水；WAF 检查 HTTP 载荷"
    },
    {
      "label": "2. 过滤恶意 HTTP 请求与爬虫（AWS WAF）",
      "note": "关联到 CloudFront、Application Load Balancers 或 API Gateway 后，AWS WAF 可阻断 SQL 注入、XSS、恶意机器人、地域封禁流量和高频抓取 IP。",
      "activeNodes": ["sh", "waf"],
      "activeEdge": "sh->waf",
      "states": { "waf": "SQLi / 速率规则" },
      "badge": "使用 AWS Firewall Manager 在 Organizations 内统一强制执行 WAF/Shield 规则"
    },
    {
      "label": "3. 从日志中检测活跃入侵（Amazon GuardDuty）",
      "note": "GuardDuty 无需安装代理，借助威胁情报和 ML 分析 CloudTrail、VPC Flow Logs 和 DNS 日志，标记被盗密钥、挖矿或恶意 IP。",
      "activeNodes": ["gd"],
      "states": { "gd": "已标记被盗密钥" },
      "badge": "区域级服务：请在每个活跃 Region 启用 GuardDuty"
    },
    {
      "label": "4. 扫描 EC2、ECR 镜像和 Lambda 中的 CVE（Amazon Inspector）",
      "note": "Inspector 持续扫描 EC2 实例、ECR 容器镜像和 Lambda 函数中的已知软件漏洞及意外网络暴露，并在新 CVE 发布时自动重新扫描。",
      "activeNodes": ["insp"],
      "states": { "insp": "过时库存在 CVE" },
      "badge": "需要发现 S3 中的敏感个人信息？请搭配 Amazon Macie"
    },
    {
      "label": "5. 聚合所有发现与安全态势评分（AWS Security Hub）",
      "note": "Security Hub 将 GuardDuty、Inspector、Macie 与合作工具的发现汇总到跨账号仪表板，并对照安全标准核查（Amazon Detective 用于根因调查）。",
      "activeNodes": ["gd", "insp", "hub"],
      "activeEdge": "insp->hub",
      "states": { "hub": "统一态势视图" },
      "badge": "将分散告警转化为单一优先级处理队列"
    }
  ]
}
```

## AWS 安全与指导服务速查矩阵

| 安全需求 | 准确 AWS 服务 | 区分性考试关键词 |
|---|---|---|
| **DDoS 防护** | **AWS Shield**（**Standard** = 免费自动；**Advanced** = 付费 + SRT + 成本保护） | DDoS 洪水、L3/L4、Shield Response Team |
| **Web 请求过滤** | **AWS WAF**（部署于 CloudFront、ALB、API Gateway） | SQL 注入、XSS、按速率封禁 IP、机器人控制 |
| **多账号防火墙规则** | **AWS Firewall Manager** | 在 AWS Organizations 内集中管理 WAF、Shield Advanced 与 Security Groups |
| **活跃威胁检测** | **Amazon GuardDuty** | 借助 ML 和威胁情报分析 CloudTrail、VPC Flow Logs 与 DNS 日志 |
| **软件漏洞扫描** | **Amazon Inspector** | 对 **EC2、ECR、Lambda** 执行自动 CVE 与网络暴露扫描 |
| **S3 敏感数据发现** | **Amazon Macie** | 在 **Amazon S3** 中发现 PII/银行卡号及暴露存储桶 |
| **根因调查** | **Amazon Detective** | 可视化活动图谱，分析安全发现产生的*原因* |
| **集中发现与安全态势** | **AWS Security Hub** | 聚合 GuardDuty/Inspector/Macie 发现并核查安全标准 |
| **实例与子网防火墙** | **Security Groups**（有状态、仅 Allow）与 **Network ACLs**（无状态、Allow + Deny） | VPC 网络控制 |
| **配置建议与第三方工具** | **AWS Trusted Advisor**（安全检查）、**AWS Marketplace**（第三方防火墙）、**AWS Knowledge Center / Security Center / Docs** | 关闭开放端口/根账号缺失 MFA；购买伙伴安全设备 |

在活跃 Region 中快速启用 GuardDuty：

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict 先预测再查看：工程师需要（1）自动找出 EC2 和 ECR 容器镜像中含已知 CVE 的过时软件库，以及（2）自动检测 Amazon S3 中包含暴露客户身份证号的存储桶。哪两项不同的 AWS 服务能分别解决这两个任务？
**1. Amazon Inspector** 扫描 EC2、ECR 和 Lambda 的软件漏洞（CVE）与意外网络暴露。**2. Amazon Macie** 发现 **Amazon S3** 中的敏感数据（PII）以及公开或未加密的误配置存储桶。
:::

:::warning AWS 安全服务常见混淆
- **用 WAF 替代 Shield 应对大流量 DDoS**：**Shield** 缓解 DDoS 洪水；**WAF** 过滤 HTTP/HTTPS 请求内容（SQLi、XSS、速率限制）。
- **混淆 GuardDuty 与 Inspector**：**GuardDuty** 从日志检测*活跃威胁*（恶意 IP、被盗密钥）；**Inspector** 扫描*软件漏洞（CVE）*。
- **以为 Shield Standard 需要付费**：Shield Standard 对每个 AWS 账号**免费且自动启用**；**Shield Advanced** 才是付费版本。
:::

:::exam-lens CLF-C02 第 2 域（clf-2.4）检查点
- 快速匹配威胁：DDoS -> **Shield**（Standard 免费 vs Advanced 付费/SRT）；SQLi/XSS/速率限制 -> **WAF**；日志活跃威胁检测 -> **GuardDuty**；EC2/ECR/Lambda CVE -> **Inspector**；S3 敏感数据 -> **Macie**；根因图谱 -> **Detective**；中心仪表板 -> **Security Hub**。
- 牢记 **Trusted Advisor** 建议修复安全缺口（开放端口、根用户缺少 MFA），而 **AWS Marketplace** 提供第三方安全产品。
:::


## 按证据需要回答的问题对事件分级

面对周二的异常高流量，先区分可用性防护与 Web 请求规则：AWS Shield Standard 提供自动 DDoS 防护，AWS WAF 通过可配置 Web ACL 对 HTTP/HTTPS 请求执行允许、阻断、计数或限速规则。面对周三的泄露凭据告警，GuardDuty 会生成可疑活动发现，但不会自动修补应用或指出哪个员工拥有密钥；请保存发现 ID、账号、Region、受影响主体或资源以及时间并按应急流程遏制。面对周四的过时库漏洞与 S3 隐私疑问，则分别归属 Inspector 与 Macie。

在当前 AWS 文档中，**AWS Security Hub** 与 **AWS Security Hub CSPM** 角色相关但有区别：Security Hub 为团队提供统一优先排序与响应发现的体验，而 Security Hub CSPM 对照安全标准与最佳实践评估安全态势。切勿将集中视图与最初执行检测或扫描的服务混淆。整个课堂示例保持防御导向，仅留存授权证据并交由服务负责人审批遏制措施。
