---
id: saa-l-1.2b
exam: saa-c03
lang: zh-hans
title: "在边缘保护应用程序：WAF、Shield、CloudFront、Cognito 与 API 安全"
summary: "使用 AWS WAF、AWS Shield、CloudFront、Amazon Cognito 和 API Gateway 授权方保护公共应用程序免受 DDoS 和 Web 攻击并控制用户访问。"
---

## 场景

一家在线票务销售商开放了一场热门演唱会的售票通道。在上一次开售期间，机器人程序猛烈冲击登录页面，搜索接口遭到 SQL 注入尝试，同时一场大流量攻击短暂拖慢了网站响应。此外，移动应用程序还将用户密码存储在自己的数据库中，安全团队希望停止这种做法。您需要保护应用边缘，并将用户登录迁移到托管服务。

## 核心知识

### AWS 外部的威胁向量

考试指南列举了 DDoS 和 SQL 注入等威胁。它们对应 OSI 模型的不同层级，而 AWS 为每一层都提供了相应服务。

| 威胁 | 层级 | 常见防御方案 |
|---|---|---|
| SYN 洪水、UDP 反射、大流量 DDoS | 3 和 4 | AWS Shield、CloudFront、Route 53、Global Accelerator |
| HTTP 洪水、机器人流量 | 7 | AWS WAF 基于速率的规则、Bot Control、CloudFront |
| SQL 注入、跨站脚本（XSS） | 7 | AWS WAF 托管规则组 |
| 凭据填充、账户接管 | 7 | WAF 账户接管防护、Cognito、MFA |
| 源站暴露 | 网络层 | 将源站访问限制为仅来自 CloudFront、安全组、私有子网 |

### AWS Shield

**Shield Standard** 会自动为所有 AWS 客户启用且无需额外费用，可防御常见的网络层和传输层（第 3 层和第 4 层）攻击。**Shield Advanced** 是付费订阅服务，可为特定资源（CloudFront 分配、Route 53 托管区域、Global Accelerator 加速器、Elastic Load Balancer、弹性 IP 地址）增加防护，提供更大规模攻击的检测与缓解、Shield Response Team 专家支持、因攻击导致扩展产生费用的成本保护以及近实时攻击可见性。在考试中，提及“包含的基础防护”时默认选 Shield Standard；当题目提到响应团队、成本保护或高级攻击诊断时，应选 Shield Advanced。

### AWS WAF

AWS WAF 是一种用于检查 HTTP 和 HTTPS 请求的 Web 应用程序防火墙。您将 **Web ACL** 附加到受支持的资源：CloudFront 分配、Application Load Balancer、API Gateway REST API、AppSync API、Cognito 用户池或 App Runner 服务。Web ACL 包含规则和规则组，每条规则对应一种操作：Allow、Block、Count 或 CAPTCHA/Challenge。规则类型包括：

- **托管规则组**：由 AWS 提供（核心规则集、SQL 数据库、已知恶意输入、IP 信誉列表）或来自 Marketplace 卖家。这是快速防御 SQL 注入和跨站脚本的方法。
- **基于速率的规则**：统计时间窗口内来自同一 IP（或其他聚合键）的请求数，超过阈值即予以拦截。它们可以阻断简单的 HTTP 洪水和暴力破解。
- **自定义规则**：根据 IP 集、地理位置、标头、正文、查询字符串和正则表达式进行匹配。

WAF 用于 ALB、API Gateway 等服务时属于区域级资源，用于保护 CloudFront 时属于全局资源。新规则应先以 Count 模式运行，观察日志后再切换为 Block 模式。

### 将 CloudFront 用作安全层

通过 Amazon CloudFront 分发流量可以隐藏源站并在边缘吸收大流量攻击。在查看器与 CloudFront 之间以及 CloudFront 与源站之间均应使用 HTTPS。对于 S3 源站，请使用**源访问控制（OAC）**，使存储桶仅接受来自该分配的请求，从而保持存储桶本身私有。对于 ALB 等自定义源站，可添加供源站校验的秘密标头，或将 ALB 安全组限制为仅允许 CloudFront 托管前缀列表。签名 URL 和签名 Cookie 可限制对付费或私有内容的访问。地理限制可阻止或允许特定国家或地区。

### Amazon Cognito

Cognito 用于管理您应用程序客户的登录。它由两部分组成：

- **用户池（User pools）**是用户目录。它们处理注册、登录、密码策略、MFA、账户恢复、社交及 SAML 或 OIDC 联合身份认证，并颁发 JSON Web 令牌（ID 令牌、访问令牌和刷新令牌）。
- **身份池（Identity pools）**将来自用户池、社交提供商或其他身份提供商的令牌兑换为临时 AWS 凭证，使移动应用能够以受限权限直接调用 S3 或 DynamoDB。身份池还支持权限受限的未认证访客。

API Gateway REST API 可以使用 **Cognito 授权方**，无需编写代码即可验证用户池令牌。**Lambda 授权方**则针对来自其他系统的令牌运行自定义逻辑。IAM 授权（SigV4）适合服务间调用。API 密钥和使用计划用于计量和限流，并不是身份验证机制。

### 其他应用防护服务

使用 **AWS Firewall Manager** 在整个组织的所有账户中统一部署 WAF、Shield Advanced 和安全组策略。**AWS Network Firewall** 在 VPC 内部提供有状态检查和域名过滤。**ACM** 提供 TLS 证书。**Amazon Route 53** 具备抵御 DNS 层攻击的能力，并支持指向受保护端点的别名记录。

## 实践运作方式

加固该票务网站的步骤：

1. 在 ALB 前部署 CloudFront 分配，并将 DNS（别名记录）指向该分配。
2. 使 ALB 仅能通过 CloudFront 访问：在其安全组中仅允许 CloudFront 托管前缀列表，并添加自定义标头检查。
3. 创建附加到该分配的全局 Web ACL，并加入 AWS 托管核心规则集、SQL 数据库规则组和 IP 信誉列表。
4. 添加一条基于速率的规则，将每个 IP 在五分钟内对 `/login` 路径的请求限制为 500 次。先设为 Count 模式并审查采样请求。
5. 启用 WAF 日志记录，将日志发送到 Amazon Data Firehose 或 S3 并审查被拦截的请求。
6. 将登录迁移到启用了 MFA 的 Cognito 用户池，并在 API Gateway 路由上添加 Cognito 授权方。
7. 如果业务需要响应团队和成本保护，为关键资源订阅 Shield Advanced。

WAFv2 JSON 中基于速率的规则片段示例：

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## 常见误区

- **指望安全组阻止 SQL 注入。** 安全组工作在第 3 层和第 4 层。请使用 WAF 检查应用层负载。
- **让源站保持公开可访问。** 如果攻击者找到 ALB 或存储桶地址，就能绕过 CloudFront 和 WAF。务必锁定源站。
- **未经过测试就直接拦截。** 在 Block 模式下启用新规则可能会误伤合法用户。请先以 Count 模式运行。
- **混淆用户池与身份池。** 用户池负责身份验证，身份池负责授予临时 AWS 凭证。
- **把 API 密钥当作安全认证。** 它们仅用于识别客户端以便限流。访问控制请使用授权方。
- **忽略 Web ACL 的区域规则。** 用于 CloudFront 的 Web ACL 必须在全局范围创建，而用于 ALB 的 ACL 必须与 ALB 位于同一区域。

## 考试重点

- 将特定威胁（DDoS、注入攻击、机器人）与 Shield、WAF、CloudFront 或速率限制相匹配。
- 区分 Shield Standard 与 Shield Advanced。
- 选择 Cognito 用户池处理登录，选择身份池获取临时 AWS 凭证。
- 为用户、自定义令牌和服务间调用选择正确的 API 授权方式。
- 使用 OAC 或前缀列表保护源站，确保边缘防护无法被绕过。

## 总结

- Shield Standard 自动启用；Shield Advanced 增加响应团队、成本保护和更丰富的检测能力。
- WAF 通过 Web ACL 上的托管规则、基于速率的规则和自定义规则在第 7 层进行过滤。
- CloudFront 吸收流量并隐藏源站，OAC 使 S3 保持私有。
- Cognito 用户池处理客户登录，身份池提供临时 AWS 凭证。
- API Gateway 提供 Cognito、Lambda 和 IAM 授权方。
- Firewall Manager 可在整个组织范围内统一应用防护策略。
