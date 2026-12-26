---
id: awsscs-l-029
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: zh-hans
title: 在公共服务边界强制执行 TLS
summary: 在 Amazon S3 和 Application Load Balancer 边界选择并验证 TLS 控制措施。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
  title: Security policies for your Application Load Balancer
  checked: '2026-12-13'
  expect:
  - An HTTPS listener requires a security policy
  - An HTTPS listener requires a security policy.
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
某医疗保健分析团队将合作伙伴上传的文件接收到 Amazon S3，并通过 Application Load Balancer (ALB) 提供管理门户服务。审计发现，一项集成仍在发送 HTTP 请求，而且不同环境中的 ALB TLS 策略不一致。团队必须拒绝未加密的 S3 请求，并使用经过审慎选择的监听器策略，同时为旧版客户端保留一条经过评估的兼容路径。
:::

## 你需要了解的内容

### TLS 保护连接，不会自动保护所有路由

传输层安全性 (TLS) 会加密两个端点之间的流量，并帮助防止流量在传输过程中被窃听或篡改。Amazon S3 接受 HTTP 和 HTTPS。HTTP 使用明文，因此通过 HTTP 发送敏感对象会使其内容暴露给网络观察者。HTTPS 使用 TLS。AWS 文档说明，S3 API 端点支持 TLS 1.2 和 TLS 1.3，但有一项例外：多区域接入点不支持 TLS 1.3。客户端和端点会协商双方都支持的协议和密码套件。安全端点不会强制每个客户端都使用它：除非资源策略阻止该请求，否则应用程序仍可能选择 HTTP URL。

一个实用的控制模型包含三项检查。第一，选择支持 TLS 的端点。第二，要求符合组织策略的传输属性。第三，观察实际连接并修复不兼容的客户端。在源代码中使用安全 URL 有帮助，但不能证明每个调用方都在使用它。即使客户端配置错误，策略强制执行也能保护资源。

### 存储桶策略条件

S3 支持全局条件键 `aws:SecureTransport`，用于判断请求是否使用了 HTTPS。存储桶策略可以显式拒绝该值为 false 的请求。此项检查可验证传输安全性，而不会限制具体的 TLS 版本。如果策略要求最低协议版本，S3 条件键 `s3:TlsVersion` 可进行数值比较。这些控制回答不同的问题：SecureTransport 用于判断是否使用 TLS；TlsVersion 用于判断协商使用了哪个版本。

显式拒绝在运维中很有用，因为它优先于其他匹配的允许规则。将该语句应用于存储桶 ARN 和对象 ARN 模式，以按预期涵盖存储桶级和对象级操作。在非生产存储桶中验证策略范围并测试预期客户端。错误地拒绝所有请求的策略可能会中断数据接收和检索，因此要通过授权管理保留恢复途径。

### 监听器策略和客户端兼容性

ALB HTTPS 监听器需要安全策略。策略定义客户端与负载均衡器之间进行 TLS 协商时支持的协议和密码套件。客户端和监听器会从各自支持的集合中协商。如果省略策略，控制台和基础设施部署方法可能会选择不同的默认值，因此应在配置中明确审查策略，而不要假设每个环境都使用了相同的默认值。AWS 不支持为 Application Load Balancer 自定义安全策略；请选择受支持的托管策略。

限制较严格的策略可能满足合规要求，但也可能拒绝旧版客户端。使用 ALB 连接日志或访问日志识别已协商的协议详情，然后在收紧策略之前盘点客户端。决策应考虑所需的最低协议版本、客户端兼容性和组织标准。在设计中区分前端和后端链路。选择监听器策略会控制前端协商；后端连接遵循 AWS 文档中基于所选监听器策略的行为，无法以相同方式独立选择。

| 控制措施 | 检查内容 | 运维用途 |
|---|---|---|
| `aws:SecureTransport` | HTTPS 与非 HTTPS 请求 | 拒绝 S3 明文请求 |
| `s3:TlsVersion` | 已协商的 TLS 版本 | 强制执行最低协议版本 |
| ALB 安全策略 | 监听器协商使用的协议和密码套件 | 统一入站 HTTPS 兼容性 |
| 连接日志或访问日志 | 实际协商的协议 | 在更改策略前查找客户端 |

## 实际工作方式

对于上传存储桶，在存储桶策略中添加显式拒绝。保留现有的最低权限允许规则，并将拒绝规则作为单独语句添加。例如，策略逻辑如下：

```json
{
  "Effect": "Deny",
  "Principal": "*",
  "Action": "s3:*",
  "Resource": ["arn:aws:s3:::partner-ingest", "arn:aws:s3:::partner-ingest/*"],
  "Condition": {"Bool": {"aws:SecureTransport": "false"}}
}
```

无论是否存在范围更广的允许规则，此语句都会阻止 HTTP。在受控测试中，使用应用程序的常规角色发送 HTTPS 请求，并确认请求成功。然后使用相同身份测试 HTTP 请求，并确认请求被拒绝。避免将真实凭证放入命令历史记录或工单输出中。如果需要最低版本，请使用文档中说明的 `s3:TlsVersion` 条件键，并在生产部署前针对所有受支持的客户端验证所选阈值。

对于门户，在部署模板中定义 ALB HTTPS 监听器，并明确设置已批准的安全策略。评估候选策略时，使用 ELB API 检查支持的策略协议：

```sh
aws elbv2 describe-ssl-policies \
  --names ELBSecurityPolicy-TLS13-1-2-Res-2021-06
```

该命令会返回策略的协议和密码套件信息。将这些信息与合规基线和应用程序客户端清单进行比较。在分阶段更改前启用适当的日志记录。从测试监听器或低风险环境开始，验证受支持客户端能否成功连接，并检查握手失败报告。失败可能源于客户端的协议支持、信任配置或网络路径，因此应结合时间和来源进行关联分析，再判断是否由策略导致。

在变更窗口期间，将策略一致地部署到每个环境，部署后验证监听器配置，并使用已批准的客户端发起真实 TLS 请求。确认凭证主机名和信任链也通过验证；如果没有正确验证身份，TLS 加密并不能证明客户端连接到了预期服务。监控应用程序错误和握手结果。保留先前的配置以供回滚，但须遵守安全审批要求。

:::predict 证据核查：S3 策略拒绝 HTTP 请求，而 ALB 日志显示两个环境中的客户端协商出了不同协议。团队在统一监听器配置前应核实什么？
保留 S3 对 HTTPS 的要求，并使用可用的连接证据分别盘点 ALB 客户端协商出的协议。选择满足最低要求且经过批准的受管监听器安全策略，分阶段测试受支持的客户端，并在每个环境中核实实际配置的策略以及成功的 TLS 身份验证。
:::

```oca-lab
{
  "id": "awsscs-029-tls-rollout",
  "type": "branch",
  "title": "审查 TLS 策略的推出",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "S3 拒绝明文请求，但不同环境中的 ALB 客户端协商出的协议不同。团队在推出变更前应怎么做？",
      "choices": [
        {
          "label": "依据连接证据盘点客户端，然后选择一项经过批准的监听器策略并分阶段推出。",
          "verdict": "best",
          "outcome": "团队可以根据证据检查兼容性，并采用一致的策略。",
          "explain": "分阶段变更可以找出在所选协议策略下可能无法工作的客户端。",
          "next": "second"
        },
        {
          "label": "根据一个环境中的成功协商结果批准所有客户端。",
          "verdict": "avoid",
          "outcome": "其他经过批准的客户端可能会在推出变更后无法工作。",
          "explain": "两个环境中的客户端协商出的协议不同。应根据拟采用的监听器策略验证每个必需客户端。"
        }
      ]
    },
    "second": {
      "prompt": "监听器变更后，一个经过批准的客户端无法连接。操作人员应先核实什么？",
      "choices": [
        {
          "label": "在检查失败连接前，永久回退所有监听器。",
          "verdict": "avoid",
          "outcome": "兼容性问题仍未查明。",
          "explain": "紧急回退可能恢复服务，但要做出永久性决定，必须掌握故障客户端和策略的相关证据。"
        },
        {
          "label": "检查该客户端支持的协商协议、证书验证情况，以及实际部署的监听器策略。",
          "verdict": "best",
          "outcome": "操作人员可以先找出兼容性或配置方面的证据，再决定如何修复。",
          "explain": "握手失败可能有多种原因，因此应核实客户端和已部署的监听器设置。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **因为端点支持 HTTPS 就假设已强制使用 HTTPS。** 添加策略以拒绝明文请求。
- **混淆传输强制执行和协议最低版本要求。** 使用 `aws:SecureTransport` 限制为仅 HTTPS，使用 `s3:TlsVersion` 设置版本阈值。
- **依赖 ALB 的隐式默认值。** 在不同部署方法中明确设置并审查监听器策略。
- **在识别客户端之前更改策略。** 使用连接证据并分阶段推出变更，以发现兼容性缺口。
- **将前端和后端视为一次 TLS 协商。** 分别审查每条链路以及 ALB 后端行为的相关文档。
:::

:::exam-lens 考试重点
- 选择仅允许 HTTPS 的强制措施，或最低 TLS 版本条件。
- 识别 ALB 安全策略在协议和密码套件协商中的作用。
- 在收紧策略之前使用连接证据管理兼容性。
- 区分客户端到负载均衡器的保护与服务到服务的控制措施。
:::

## 总结

- S3 支持 HTTP 和 HTTPS，因此可通过资源策略强制执行传输加密。
- `aws:SecureTransport` 检查是否使用 HTTPS；`s3:TlsVersion` 检查已协商的版本。
- ALB HTTPS 监听器需要安全策略，该策略决定支持的协议和密码套件。
- 日志可揭示客户端行为，并支持分阶段迁移策略。
- 生产变更前验证身份、范围、兼容性和回滚方案。

实用的审查记录应包含所选策略名称、该策略符合基线的原因、测试过的客户端组，以及部署后审查的证据。对于例外情况，应记录负责人以及到期或重新评估日期。这样可以避免临时兼容性许可变成未记录的永久性降级。如果客户端无法支持所需策略，应隔离该例外并制定修复计划，而不是降低所有监听器的安全级别。应用程序或合作伙伴集成发生变化时，应重新审查客户端清单。
