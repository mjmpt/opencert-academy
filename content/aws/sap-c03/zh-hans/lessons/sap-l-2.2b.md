---
id: sap-l-2.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.2
lang: zh-hans
title: 证书、机密与传输中加密：ACM、Secrets Manager 与 TLS
summary: ACM 免除 AWS 资源上手工证书续期。 Secrets Manager 轮换凭证，应用运行时获取它们。 轮换只有客户端可靠刷新凭证时才有效。 传输中加密须覆盖内部段而非仅边缘。 Parameter Store 适合配置，Secrets Manager 适合轮换凭证。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager (AWS)
  checked: 2026-12-10
  expect:
  - certificate manager
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront (AWS)
  checked: 2026-12-10
  expect:
  - cloudfront
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
一个客户门户以复制到每台 Web 服务器的证书文件终止 TLS。上季度过期证书引发中断，数据库密码在部署包的属性文件中，内部 API 在服务间仍接受 HTTP 调用。您需要证书生命周期、机密轮换和传输加密设计，免除手工文件处理。
:::

## 核心知识

### 用 ACM 管理证书

AWS Certificate Manager 为负载均衡器和 CloudFront 分发等 AWS 资源配置、管理和续期公共 TLS 证书。域名验证证明域名控制，此后验证保持时 ACM 自动续期。内部 PKI 需求可用 ACM 私有证书颁发机构签发私有证书。ACM 无法满足的情形仍可导入证书。运营收益是免除逐服务器证书文件：一次把托管证书附加到负载均衡器监听器，续期无需重新部署机队。导入证书到期告警仍应纳入监控，覆盖任何导入或本地端点。

TLS 设计不止持有证书。监听器选择最低协议版本和密码策略，适时把 HTTP 重定向到 HTTPS，并按检查需求在负载均衡器终止或透传。WAF 和 CloudFront 集成假定 TLS 在托管边缘点终止，负载均衡器证书在同 Region，或 CloudFront 在 us-east-1。混合设计可能需要 ACM Private CA 向本地服务器签发，使内部名称也得到托管生命周期。考试答案把 ACM 托管续期与监听器安全策略配对，而非在实例上手工作证书。

证书和机密操作最易在其边缘失败而非核心服务。托管 ACM 证书只有域名验证保持满足时才自动续期，因此迁移期间移除验证记录的 DNS 变更，可能在数月后破坏续期却无即时告警，除非到期监控同时覆盖导入和托管证书。内部证书行为又不同，因为私有 CA 签发和在服务器安装仍是需负责人和清单的运维步骤。机密轮换边缘情形镜像此模式：更新数据库密码却无法更新报表工具等第二消费者的轮换 Lambda，会让该工具按计划身份验证失败，直到读轮换日志才看出像应用缺陷。两种模式都主张把生命周期自动化当作受监控生产系统，带续期临近、轮换失败和取回异常的仪表板，用生产所用的相同客户端在预发布测试。考试奖励写明自动化周边的监控和测试路径的答案，而不只是购买托管服务。

### 机密管理和轮换

Secrets Manager 把数据库密码、API 密钥和 OAuth 令牌等凭证作为 KMS 下加密机密对象存储，带轮换策略按计划更新机密，并可运行 Lambda 轮换函数变更底层凭证并测试新凭证。应用用作用域 IAM 角色在运行时取回机密，密码便离开部署包、容器镜像和 wiki。Systems Manager 的 Parameter Store 是同胞服务，存放配置值和安全字符串，适合不轮换凭证的设置。设计选择是凭证生命周期：带服务集成的轮换机密倾向 Secrets Manager，带层级和版本的普通配置可倾向 Parameter Store。

轮换设计必须包含客户端。轮换的数据库密码只有每消费者取回新值或轮换 Lambda 协调更新客户端时才有帮助。用旧密码池化的连接轮换后失败，除非应用按计划或在身份验证失败时刷新凭证。机密需要按应用角色的访问策略、CloudTrail 取回审计，轮换完成期间的版本预发布标签。把生产密码存在 CloudFormation 模板、容器环境文件或 Git 仓库，无论存储加密多强都使服务全然失效。

### 作为端到端属性的传输中加密

传输中加密保护端点间数据。带经校验证书的 TLS 覆盖客户端到负载均衡器和服务到服务 HTTPS。威胁模型包含 VPC 内网络观察时，层间内部调用应以经验证证书用 HTTPS，例如共享 VPC 和检查绕过关切。VPC 端点使 AWS 服务流量留在 AWS 网络，PrivateLink 增加端点策略控制。Direct Connect 和 VPN 路径分别以私有或 IPsec 保护混合链路。设计写明明文存在何处，哪怕短暂，例如负载均衡器 TLS 终止后到后端调用前，因为合规评审员正会这样问。

实用模式在 Application Load Balancer 终止 TLS，然后负载均衡器到目标用 HTTPS，证书为内部名称签发，或限制目标组使明文段在私有层安全周界内并有文档接受。数据搬运方面，DataSync 和 Storage Gateway 加密传输，S3 预签名 URL 保护对象访问，KMS 信封加密覆盖存储。监控关注导入证书到期、TLS 握手错误和机密取回异常。专业要点是分层：ACM 解除证书运维痛点，Secrets Manager 解除凭证文件，TLS 策略使传输加密可验证而非假定。

## 实践运作方式

把门户证书移到负载均衡器上的 ACM，把数据库密码移到带轮换的 Secrets Manager。命令块为财务数据库用户创建启用轮换的机密。

```bash
aws secretsmanager create-secret --name finance/prod/db --description "Finance production database credential" --generate-string IncludeSpace=false,SecretStringTemplate='{"username":"finance_app"}' --region us-east-1
```

步骤 1：在 ACM 为门户域名请求托管证书，经 DNS 完成域名验证，把证书附加到负载均衡器 HTTPS 监听器，配现代 TLS 策略和 HTTP 到 HTTPS 重定向。

步骤 2：把数据库密码移到财务 KMS 密钥下 Secrets Manager。只授予应用角色该机密上的 secretsmanager:GetSecretValue，从部署包移除属性文件密码，并轮换已暴露凭证。

步骤 3：配置带 RDS 集成 Lambda 函数的轮换，测试应用凭证刷新行为，对轮换失败和异常取回量告警。

步骤 4：关闭明文内部路径。内部服务调用改用经验证内部证书的 HTTPS，剩余终止段记录其网络控制，使传输加密故事完整。

### 对比

| 需求 | 托管模式 | 避免 |
| --- | --- | --- |
| 公共 TLS 证书生命周期 | 负载均衡器监听器上的 ACM 证书 | 逐服务器复制的证书文件 |
| 数据库凭证存储 | 带计划轮换的 Secrets Manager | 部署包或代码中的密码 |
| 配置值 | Systems Manager Parameter Store 安全字符串 | 机密复用作普通配置倾倒 |
| 内部服务加密 | 经校验证书和严格策略的 HTTPS | 假定 VPC 内明文安全 |
| 混合链路保护 | VPN IPsec 或私有 Direct Connect 路径 | 互联网明文路径上的敏感流量 |

:::predict 中央出站流量检查账户报告设备运行正常，但某工作负载子网的路由表将新流量直接发送到 NAT 网关。操作人员应从哪里着手？
从工作负载路由表入手，追踪发往目标地址的实际路径。设备运行正常并不能证明子网使用了检查路径。对照路由表、网关或传输连接，以及返回路由，再按获批的回退方案进行受控路由修正。确认返回流量路径对称，并在变更后检查流量记录。仅在有记录说明其用途时保留 NAT 网关，并确保它无法绕过预期的检查边界。证据应标明源子网、目标类别、下一跳和观测到的路径，以便团队证明架构落实了获批的出站流量设计。
:::

:::warning 常见误区
- 逐服务器手工续期证书，直到一次到期引发中断。
- 引入机密存储后仍在部署包保留数据库密码。
- 轮换机密却不设计池化客户端连接如何学习新值。
- 边缘终止 TLS 就称全路径加密，而内部调用仍是明文。
- 给每应用角色在全部机密授宽泛 secretsmanager:GetSecretValue。
:::

:::exam-lens 考试重点
- 在负载均衡器和分发上用 ACM 托管证书，配现代 TLS 策略。
- 在 Secrets Manager 存凭证，带 KMS 保护和经测试轮换。
- 按 IAM 角色作用域机密取回，每应用一个机密。
- 为每段设计传输中加密，包括内部调用。
- 监控导入证书到期和轮换失败。
:::

## 总结

- ACM 免除 AWS 资源上手工证书续期。
- Secrets Manager 轮换凭证，应用运行时获取它们。
- 轮换只有客户端可靠刷新凭证时才有效。
- 传输中加密须覆盖内部段而非仅边缘。
- Parameter Store 适合配置，Secrets Manager 适合轮换凭证。
