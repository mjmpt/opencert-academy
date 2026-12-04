---
id: saa-l-1.3b
exam: saa-c03
lang: zh-hans
title: "传输中的数据加密：TLS、ACM、密钥轮换与密钥管理"
summary: "使用 TLS 和 AWS Certificate Manager 保护传输中的数据，强制执行 HTTPS，并管理证书续订和密钥轮换。"
---

## 场景

一家 SaaS 供应商通过 Application Load Balancer 和 CloudFront 向客户提供 HTTPS 服务。上个季度，由于开发人员手动上传的证书过期，导致登录页面中断了三个小时。此外，应用程序与 RDS 数据库之间通过未加密连接通信，且数据库密码自系统上线以来从未更换过。团队希望实现证书自动续订、每一跳全程加密以及密钥定期轮换。

## 核心知识

### 传输中加密

传输中的数据会跨越用户与边缘之间、各架构层级之间以及您的本地站点与 AWS 之间的网络。TLS（传输层安全性协议）提供机密性、完整性和服务器身份验证。应在四条路径上规划加密：

1. **客户端到边缘**：在 CloudFront、ALB、NLB（TLS 侦听器）或 API Gateway 上使用 HTTPS。
2. **边缘到源站**：CloudFront 到 ALB 或 S3 使用 HTTPS，并将源站协议策略设为仅限 HTTPS。
3. **层级之间**：应用程序到数据库使用 TLS，应用程序通过 HTTPS 终端节点访问 SQS 或 S3。
4. **混合链路**：Site-to-Site VPN（IPsec）可加密流量。Direct Connect 是私有链路但默认不加密，因此需要在其上叠加 VPN，或在受支持的专用连接上使用 MACsec。

### AWS Certificate Manager

ACM 为配合 AWS 服务使用的 X.509 证书提供预配、存储和续订服务。存在以下类型：

| 类型 | 来源 | 续订 | 可用位置 |
|---|---|---|---|
| 由 ACM 颁发的公有证书 | Amazon 信任的 CA | 自动续订，只要 DNS 或电子邮件验证持续有效 | CloudFront、ALB、NLB、API Gateway、App Runner 及其他集成服务 |
| 导入的证书 | 您自己的 CA 或供应商 | 需由您自行续订并重新导入 | 相同服务，但续订为手动操作 |
| 私有证书（AWS Private CA） | 您的私有 CA 层次结构 | ACM 颁发的私有证书支持托管续订 | 内部工作负载、设备、服务网格 |

用于集成服务的 ACM 公有证书是免费的。它们不能导出以安装在 EC2 实例上，这一限制在考试中非常重要：如果需要在实例内部的 Web 服务器上部署证书，请使用可导出的方案（在提供该选项的地区使用付费的可导出公有证书、私有证书或导入的证书），或者改为在负载均衡器上终止 TLS。推荐使用配合 Route 53 中 CNAME 记录的 **DNS 验证**，因为这使 ACM 无需人工干预即可自动续订。对于 CloudFront，必须在“美国东部（弗吉尼亚北部）”区域申请证书；对于区域级 ALB，证书必须与负载均衡器位于同一区域。

### 强制执行加密

- **S3**：在存储桶策略中设置 `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` 并配合显式 Deny，即可阻止纯 HTTP 请求。
- **CloudFront**：将查看器协议策略设为“Redirect HTTP to HTTPS”或“HTTPS only”。
- **ALB**：在 80 端口设置 HTTP 侦听器并重定向到 443 端口，同时配置安全策略以禁用旧版 TLS。
- **RDS**：设置要求 SSL 的参数（PostgreSQL 为 `rds.force_ssl`，MySQL 为 `require_secure_transport`），并下载对应区域的 CA 证书捆绑包，以便客户端验证服务器身份。
- **API Gateway** 和 Lambda 函数 URL 仅接受 HTTPS。

### 密钥与证书的轮换

对于 KMS 客户托管密钥，自动轮换会按计划生成新的密钥材料（默认每年一次，您也可以选择 90 天到 2,560 天的周期）。密钥 ID 和 ARN 保持不变，旧材料仍保留用于解密较早的数据。自动轮换适用于由 KMS 生成密钥材料的对称密钥。对于导入的密钥材料和非对称密钥，轮换必须手动进行：您创建一个新密钥并将别名指向它。AWS 托管密钥每年自动轮换一次，AWS 拥有的密钥则按 AWS 的计划轮换。

### 机密信息：Secrets Manager 与 Parameter Store

密码和 API 密钥不应出现在代码、AMI 或环境文件中。**AWS Secrets Manager** 使用 KMS 加密存储机密，通过 IAM 和资源策略控制访问权限，支持跨区域复制机密，并利用 Lambda 函数按计划自动轮换机密。它内置了针对 Amazon RDS、Aurora、Redshift 和 DocumentDB 的轮换模板。**Systems Manager Parameter Store** 将配置和机密存储为 String、StringList 或 SecureString（KMS），提供免费的标准层，但不具备原生轮换功能。当需要自动轮换和跨区域复制时选择 Secrets Manager；当只需以较低成本存储简单配置时选择 Parameter Store。

## 实践运作方式

针对该 SaaS 供应商的整改方案：

1. 在 ACM 中使用 DNS 验证为 `app.example.com` 申请公有证书。在 Route 53 中选择“在 Route 53 中创建记录”，使验证记录持久存在。
2. 将证书附加到 ALB HTTPS 侦听器（并在 `us-east-1` 中申请第二个证书附加到 CloudFront）。
3. 将 CloudFront 查看器策略设为重定向到 HTTPS，并将源站策略设为仅限 HTTPS。
4. 在 RDS 参数组中开启 SSL 强制要求，并更新应用程序的连接字符串以验证服务器证书。
5. 将数据库密码移入 Secrets Manager。使用 RDS 模板启用每 30 天轮换一次，并让应用程序在启动时获取机密。
6. 为导入的证书在 ACM `DaysToExpiry` 指标上配置 Amazon EventBridge 或 CloudWatch 告警。

```bash
aws acm request-certificate --domain-name app.example.com --validation-method DNS
aws secretsmanager rotate-secret --secret-id prod/app/db --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:SecretsManagerRDSRotation --rotation-rules AutomaticallyAfterDays=30
```

应用程序代码在运行时获取最新值，从而在每次轮换后继续正常工作：

```python
import boto3, json
secret = boto3.client("secretsmanager").get_secret_value(SecretId="prod/app/db")
creds = json.loads(secret["SecretString"])
```

## 常见误区

- **手动上传证书。** 手动证书会过期。请使用带 DNS 验证的 ACM 公有证书。
- **在错误的区域申请 CloudFront 证书。** 它必须位于美国东部（弗吉尼亚北部）。
- **试图导出 ACM 公有证书用于 EC2 服务器。** 请在负载均衡器上终止 TLS，或使用可安装的证书。
- **以为 Direct Connect 默认加密。** 它是私有的，但并未加密。
- **在代码中硬编码数据库密码。** 这样不重新部署就无法轮换。请使用 Secrets Manager。
- **轮换后忘记更新客户端。** 应用程序必须重新获取机密，而不能永久缓存。

## 考试重点

- 选择 ACM 管理证书，并掌握 CloudFront 的区域要求。
- 在边缘、S3 策略和数据库连接中强制执行 HTTPS。
- 为混合链路添加加密（在 Direct Connect 上叠加 VPN）。
- 需要自动轮换时选择 Secrets Manager，用于普通配置时选择 Parameter Store。
- 区分 KMS 的自动轮换与手动轮换。

## 总结

- 对每一跳进行加密：客户端到边缘、边缘到源站、层级之间以及混合链路。
- ACM 为集成服务颁发并续订证书，DNS 验证可确保自动续订。
- 通过侦听器规则、查看器策略、`aws:SecureTransport` 和数据库参数强制执行 TLS。
- KMS 客户托管密钥可自动轮换；导入密钥和非对称密钥需手动轮换。
- Secrets Manager 支持密钥轮换与跨区域复制；Parameter Store 更轻量，但没有原生轮换功能。
- 如果需要加密，Direct Connect 必须叠加额外加密层。
