---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: zh-hans
title: "传输中数据加密: TLS、ACM、密钥轮换与密钥管理"
summary: "使用 TLS 和 AWS Certificate Manager 保护传输中数据，强制执行 HTTPS，并管理证书续期和密钥轮换。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## 场景

一家 SaaS 厂商通过 Application Load Balancer 和 CloudFront 以 HTTPS 为客户提供服务。上个季度，由于开发人员手动上传的证书过期，登录页面中断了三个小时。此外，应用还通过未加密连接访问 RDS 数据库，且数据库密码自系统上线后从未更改。团队希望证书能够自动续期、每一跳都加密，并且密钥能够自动轮换。

## 核心知识

### 传输中数据加密

传输中数据会跨越用户与边缘之间、各层级之间以及本地站点与 AWS 之间的网络。TLS（Transport Layer Security）提供机密性、完整性和服务器身份验证。请在四条路径上规划加密：

1. **客户端到边缘**：在 CloudFront、ALB、NLB（TLS 监听器）或 API Gateway 上使用 HTTPS。
2. **边缘到源站**：CloudFront 到 ALB 或 S3 使用 HTTPS。将源站协议策略设为仅 HTTPS。
3. **层级之间**：应用到数据库使用 TLS，应用到 SQS 或 S3 通过 HTTPS 端点通信。
4. **混合链路**：Site-to-Site VPN（IPsec）会加密流量。Direct Connect 是私有的但默认不加密，因此请在其上叠加 VPN，或在受支持的专用连接上使用 MACsec。

### AWS Certificate Manager

ACM 为 AWS 服务置备、存储并续期 X.509 证书。证书选项包括以下几种。

| 类型 | 来源 | 续期方式 | 使用位置 |
|---|---|---|---|
| ACM 签发的公有证书 | Amazon 信任的 CA | 符合条件的 DNS 验证证书自动续期 | CloudFront、ALB、NLB、API Gateway、App Runner 及其他集成服务 |
| 导入的证书 | 自有 CA 或厂商 | 您自行续期并重新导入 | 相同服务，但需手动续期 |
| 私有证书（AWS Private CA） | 自有私有 CA 层级 | ACM 签发的私有证书支持托管续期 | 内部工作负载、设备、服务网格 |

ACM 公有证书对集成服务免费。若必须将证书安装在客户自管基础设施上，请在请求时选择付费的可导出公有证书选项。ACM 可续期符合条件的 DNS 验证可导出证书，但部署流水线仍需将续期后的证书安装到服务器上。导入的证书需要单独的续期与重新导入流程。推荐使用基于 Route 53 CNAME 记录的 **DNS 验证**，以便 ACM 无需人工介入即可自动续期。对于 CloudFront，必须在 US East (N. Virginia) 请求证书。对于区域 ALB，证书必须与负载均衡器位于同一区域。

### 强制执行加密

- **S3**：使用包含 `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` 与显式 Deny 的存储桶策略阻止明文 HTTP。
- **CloudFront**：查看器协议策略设为 "Redirect HTTP to HTTPS" 或 "HTTPS only"。
- **ALB**：在端口 80 上配置重定向到 443 的 HTTP 监听器，并使用禁用旧版 TLS 的安全策略。
- **RDS**：设置强制 SSL 参数（PostgreSQL 使用 `rds.force_ssl`，MySQL 使用 `require_secure_transport`），并下载区域 CA 证书包供客户端验证服务器。
- **API Gateway** 与 Lambda 函数 URL 仅接受 HTTPS。

### 密钥与证书轮换

对于 KMS 客户托管密钥，自动轮换会按计划创建新密钥材料（默认每年一次，可在 90 天到 2,560 天之间选择）。密钥 ID 与 ARN 保持不变，旧材料仍保留用于解密较早数据。自动轮换适用于使用 KMS 生成材料的对称密钥。非对称密钥需通过创建新密钥并更新调用方或别名来手动轮换。带有导入材料的符合条件的对称密钥在导入新材料后支持按需轮换。AWS 托管密钥每年自动轮换，AWS 拥有的密钥按 AWS 计划轮换。

### 机密信息：Secrets Manager 与 Parameter Store

密码和 API 密钥不应出现在代码、AMI 或环境文件中。**AWS Secrets Manager** 使用 KMS 加密存储机密，通过 IAM 和资源策略控制访问，支持跨区域复制，并可使用受支持的托管轮换或 Lambda 函数按计划轮换。它为 Amazon RDS、Aurora、Redshift 和 DocumentDB 提供了内置轮换模板。**Systems Manager Parameter Store** 将配置和机密保存为 String、StringList 或 SecureString（KMS），提供免费标准层，但不具备原生轮换功能。当轮换和跨区域复制重要时选择 Secrets Manager，低成本简单配置则选择 Parameter Store。

## 实践操作

面向该 SaaS 厂商的修复方案：

1. 使用 DNS 验证在 ACM 中为 `app.example.com` 请求公有证书。在 Route 53 中选择 "Create records in Route 53"，确保验证记录长期存在。
2. 将证书附加到 ALB HTTPS 监听器（并在 `us-east-1` 中为 CloudFront 附加第二个证书）。
3. 将 CloudFront 查看器策略设为重定向到 HTTPS，源站策略设为仅 HTTPS。
4. 在 RDS 参数组中启用 SSL 强制，并更新应用连接字符串以验证服务器证书。
5. 将数据库密码移至 Secrets Manager。使用 RDS 模板启用每 30 天轮换一次，并让应用在凭证变化时刷新机密。
6. 为导入证书添加基于 ACM `DaysToExpiry` 指标的 CloudWatch 告警。在关闭变更窗口前指派后续负责人。

以下示例改编自 AWS CLI `describe-certificate` 示例。请替换为您的培训账户中的证书 ARN，并使用对该 ARN 拥有 `acm:DescribeCertificate` 权限的只读角色。该查询仅返回证书元数据。

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

记录过期日期，并将该证书 ARN 与实际附加到 CloudFront 分配的 ARN 进行比对。请在源站监听器所在区域单独检查该监听器。来自其他签发者的公有证书在 ACM 中仍可能显示 `ISSUED`，但不具备 ACM 托管续期资格。证书清单与到期告警对这两种情况都很有用。

在培训演练中，公有查看器检查可能通过，但服务到数据库的探测报告无法验证服务器名称。请保留现有监听器，并使用正确的 RDS 端点和信任包调整数据库客户端。然后在对整个应用集群启用强制 TLS 之前，从应用子网重复探测。

## 常见误区

- **手动上传证书。** 它们会过期。请使用带 DNS 验证的 ACM 公有证书。
- **在错误区域请求 CloudFront 证书。** 必须位于 US East (N. Virginia)。
- **签发时忽略导出选项。** 对自管服务器应提前选择可导出证书，或使用 ACM 集成监听器。
- **认为 Direct Connect 默认加密。** 它是私有的，但不加密。
- **硬编码数据库密码。** 不重新部署就无法轮换。请使用 Secrets Manager。
- **忘记在轮换后更新客户端。** 应用必须重新获取机密，而不能永久缓存。

## 考试重点

- 选择 ACM 管理证书并掌握 CloudFront 的区域规则。
- 在边缘、S3 策略和数据库连接中强制执行 HTTPS。
- 为混合链路添加加密（Direct Connect 上叠加 VPN）。
- 自动轮换选 Secrets Manager，简单配置选 Parameter Store。
- 区分 KMS 的自动轮换与手动轮换。

## 总结

- 加密每一跳：客户端到边缘、边缘到源站、层级之间以及混合链路。
- ACM 为集成服务签发和续期证书，DNS 验证可保持自动续期。
- 通过监听器规则、查看器策略、`aws:SecureTransport` 和数据库参数强制执行 TLS。
- KMS 客户托管密钥可自动轮换。非对称密钥需要手动替换。符合条件的导入对称材料支持按需轮换。
- Secrets Manager 可轮换和复制机密，Parameter Store 更轻量但无原生轮换。
- 如需加密，Direct Connect 需要额外加密层。
