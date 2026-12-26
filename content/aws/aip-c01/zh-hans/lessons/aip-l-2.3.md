---
id: aip-l-2.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.3
lang: zh-hans
title: 借助 API Gateway、EventBridge 与 VPC 端点实现企业集成
summary: 使用 Amazon API Gateway、Amazon EventBridge 作业状态事件和 AWS PrivateLink 接口 VPC 端点，设计私有的、事件驱动的企业生成式 AI 架构。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
  title: What is Amazon API Gateway?
  checked: 2026-12-06
  expect:
  - stateless client-server communication
  - Amazon Cognito user pools
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - GetModelCustomizationJob
  - GetModelInvocationJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/usingVPC.html
  title: Protect your data using Amazon VPC and AWS PrivateLink
  checked: 2026-12-06
  expect:
  - VPC Flow Logs
  - default DNS settings
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints (AWS PrivateLink) to create a private connection between your VPC and Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Enable Private DNS Name
  - bedrock-agent-runtime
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
一个企业医疗集团正在将生成式 AI 功能集成到内部临床医生门户和夜间文档处理流水线中。安全架构师要求推理调用和知识库调用必须完全不经过公共互联网，Web 客户端通过现有的 Amazon Cognito 用户池进行身份验证，并经过 AWS WAF 检查；同时，后台批处理工作流在 Bedrock 作业完成时自动触发下游通知。您必须使用 Amazon API Gateway、Amazon EventBridge 和 AWS PrivateLink 接口 VPC 端点来设计集成层。
:::

## 核心知识

### 将 Amazon API Gateway 作为应用程序的统一入口

Amazon API Gateway 作为托管式入口，供访问运行在 AWS Lambda、Amazon EC2 或 Web 后端上的后端服务的应用程序使用。它可以在流量管理、授权、监控和版本控制方面处理数十万并发调用。与 AWS Lambda 代理集成一起，API Gateway 构成了 AWS 无服务器基础设施中面向应用的层。

根据客户端的交互模式选择 API 类型：

- **REST 和 HTTP API。** 基于 HTTP，用于**无状态的客户端-服务器通信**，使用标准 HTTP 方法（`GET`、`POST`、`PUT`、`PATCH`、`DELETE`）。
- **WebSocket API。** 实现有状态的全双工通信，根据消息内容路由传入的消息，适用于交互式流式传输或持久聊天连接。

为满足企业治理和安全要求，API Gateway 原生集成了 IAM 策略、Lambda 授权方函数、**Amazon Cognito 用户池**、**AWS WAF**（用于防范 Web 漏洞利用）、**AWS X-Ray**（用于延迟追踪）、**AWS CloudTrail**（用于 API 使用和变更审计）、**Amazon CloudWatch**（用于访问和执行日志记录及告警）、自定义域名、金丝雀发布部署，以及 AWS CloudFormation 模板。

### 借助 Amazon EventBridge 构建事件驱动的工作流

长时间运行的 Bedrock 操作不应依赖紧密的轮询循环。反复调用 `GetModelCustomizationJob` 或 `GetModelInvocationJob` 会浪费计算资源，并有触发 API 速率限制错误的风险。相反，Amazon Bedrock 会以尽力而为的方式，近乎实时地将作业状态变化事件发送到 **Amazon EventBridge**，而且在 EventBridge 中接收 AWS 服务事件不产生费用。

目前已记载的投递到 EventBridge 的 Bedrock 事件涵盖两类作业：

- **模型定制作业**（其状态可在控制台或 `GetModelCustomizationJob` 中查看）。
- **批量推理作业**（其状态可在控制台或 `GetModelInvocationJob` 中查看）。

通过定义与状态变化模式匹配的 EventBridge 规则，下游工作流无需轮询 API，即可发送完成通知、启动后处理 Lambda 函数，或路由故障通知。

### 借助 Amazon VPC 与 AWS PrivateLink 保护数据

将工作负载隔离在 Amazon VPC 内，可以防止数据通过公共互联网暴露，并让安全团队能够使用 **VPC 流日志** 审计进出作业容器的网络流量。Amazon Bedrock 支持为模型定制作业、批量推理作业和 Amazon Bedrock 知识库（通过接口端点连接到 Amazon OpenSearch Serverless）启用 VPC 保护。为 Bedrock 作业配置 VPC 时，请在端点路由表中保留**默认 DNS 设置**，以确保标准的 Amazon S3 URL 能够正确解析。

若要在不使用互联网网关、NAT 设备、VPN 或 AWS Direct Connect 的情况下，将托管在 VPC 中的应用程序（例如私有 Lambda 函数或没有公共 IP 地址的 EC2 服务）连接到 Bedrock，请创建由 **AWS PrivateLink** 提供支持的**接口 VPC 端点**。PrivateLink 会在您所选子网中的多个可用区中预置由请求方管理的端点网络接口。除了隔离之外，通过 VPC 接口端点将流量保留在 AWS 网络内，还可以避免 NAT 网关和互联网网关的数据出站费用。

### Bedrock 接口端点服务名称、DNS 与策略

Amazon Bedrock 为每个 API 层面提供独立的 PrivateLink 服务名称（可跨多个可用区使用），并在 `us-east-1`、`us-east-2`、`us-west-2`、`ca-central-1`、`us-gov-east-1` 和 `us-gov-west-1` 中提供 FIPS 变体：

- `com.amazonaws.{region}.bedrock`（控制平面）
- `com.amazonaws.{region}.bedrock-runtime`（运行时推理）
- `com.amazonaws.{region}.bedrock-mantle`（Mantle 端点 API）
- `com.amazonaws.{region}.bedrock-agent`（Agents 构建时 API）
- `com.amazonaws.{region}.bedrock-agent-runtime`（通过 **`bedrock-agent-runtime`** 提供的 Agents 与知识库运行时）
- `com.amazonaws.{region}.bedrock-fips` 和 `com.amazonaws.{region}.bedrock-runtime-fips`（FIPS 合规）

DNS 配置决定了现有应用程序代码是否需要更改：

- **已启用私有 DNS。** 在 VPC 端点上选择 **Enable Private DNS Name**，即可自动通过私有接口端点路由标准的区域 DNS 名称（例如 `bedrock-runtime.{region}.amazonaws.com` 和 `bedrock-mantle.{region}.api.aws`），无需修改任何代码。
- **已禁用私有 DNS。** 您的 CLI 或 SDK 调用必须使用 AWS CLI 中的 `--endpoint-url` 或 `boto3` 中的 `endpoint_url` 显式覆盖目标地址，指向 `https://{vpce-id}.bedrock-runtime.{region}.vpce.amazonaws.com`。

最后，附加自定义 **VPC 端点策略**（接口端点上基于资源的 IAM 策略），以替换默认的宽松策略。端点策略限制哪些主体（AWS 账户、IAM 用户和 IAM 角色）、哪些操作（例如 `bedrock:InvokeModel`、`bedrock:InvokeModelWithResponseStream` 或 `bedrock-mantle:CreateInference`）以及哪些资源可以通过该端点访问。

## 实践运作方式

为了在私有的 `bedrock-runtime` 接口端点上实施最小权限原则，请附加一个自定义 VPC 端点策略，仅允许推理操作，而不是默认的完全访问策略：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Principal": "*",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "*"
    }
  ]
}
```

当分段 VPC 中禁用了私有 DNS 时，位于私有子网中的 AWS Lambda 函数会使用 `endpoint_url` 显式指向接口端点：

```python
import boto3

MODEL_ID = "MODEL_ID"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize discharge instructions."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

在临床医生与批处理的架构中，各部分的连接方式如下：

1. **入口与身份验证：** 临床医生门户调用受 AWS WAF、Amazon Cognito 用户池、CloudWatch 日志记录和 X-Ray 追踪保护的 Amazon API Gateway REST 或 WebSocket API。
2. **私有计算到 Bedrock 的路径：** 位于私有 VPC 子网中的 Lambda 代理集成通过 AWS PrivateLink 接口端点调用 `bedrock-runtime` 和 `bedrock-agent-runtime`，避免流量经过公共互联网并产生 NAT 出站费用。
3. **异步作业编排：** 夜间批量推理和模型定制作业会将状态变化发送到 Amazon EventBridge，从而触发下游通知，无需轮询 `GetModelInvocationJob` 或 `GetModelCustomizationJob`。

### 企业集成组件对比

|| 组件 | 主要作用 | 安全与可观测性 | 运营收益 |
||---|---|---|---|
|| API Gateway（REST/HTTP） | 面向 Web 和 Lambda 代理的无状态统一入口 | Cognito、IAM、Lambda 授权方、WAF、CloudTrail、X-Ray | 流量管理、限流、金丝雀发布 |
|| API Gateway（WebSocket） | 有状态的全双工客户端消息传递 | IAM、Lambda 授权方、CloudWatch 执行日志 | 面向实时交互的基于内容的路由 |
|| Amazon EventBridge | 近乎实时的作业状态事件路由 | IAM 资源规则；AWS 事件零成本 | 消除轮询循环和速率限制峰值 |
|| PrivateLink VPC 端点 | VPC 到 Bedrock 的私有网络路径 | 端点 IAM 策略、VPC 流日志、可选的 FIPS | 无需互联网或 NAT 网关；降低数据出站成本 |

:::predict 服务团队需要为工单助手提供公共 HTTPS 入口，同时模型调用必须通过私有 AWS 连接。哪种组件应分别处理这两个边界？
在应用入口处部署 API Gateway，并使用带有 PrivateLink 的 Bedrock interface VPC 端点传输私有模型 API 流量。配置端点 DNS 和策略以符合预期访问方式；只有需要在请求路径之外继续处理的工作，才使用事件驱动工作流。这样可以清楚区分客户端入口和私有服务访问。
:::
```oca-lab
{
  "id": "aip23-private-integration-v1",
  "type": "branch",
  "title": "路由私有模型请求",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "基于浏览器的工单助手在请求到达后端服务前，需要一个 HTTPS 应用入口。哪个组件应负责这个入口？",
      "choices": [
        {
          "label": "将 API Gateway 放在应用入口处。",
          "verdict": "best",
          "outcome": "客户端请求有了托管 HTTPS 入口。",
          "explain": "API Gateway 负责面向应用的 API 边界。",
          "next": "second"
        },
        {
          "label": "将模型端点直接作为浏览器应用 API 暴露。",
          "verdict": "avoid",
          "outcome": "该设计跳过了预期的应用入口。",
          "explain": "本课程指定由 API Gateway 承担应用流量入口职责。"
        }
      ]
    },
    "second": {
      "prompt": "后端模型调用必须通过 VPC 内的私有连接。团队应配置哪种网络路径？",
      "choices": [
        {
          "label": "通过公共互联网发送后端调用，只依赖应用身份验证。",
          "verdict": "avoid",
          "outcome": "模型流量没有使用所需的私有路径。",
          "explain": "应用身份验证无法建立私有网络连接。"
        },
        {
          "label": "通过 AWS PrivateLink 使用 Bedrock interface VPC 端点，并配置其 DNS 和策略。",
          "verdict": "best",
          "outcome": "后端模型流量通过私有端点路径传输。",
          "explain": "interface 端点提供私有服务访问，其使用方式由 DNS 和端点策略控制。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **当工作负载还需要调用 Agents 或知识库时，只创建 `bedrock-runtime`。** Agents 和知识库的运行时调用需要 `com.amazonaws.{region}.bedrock-agent-runtime`（构建时调用需要 `bedrock-agent`），而 `bedrock-mantle` 则需要其自身的 `bedrock-mantle` 接口端点。
- **禁用私有 DNS 却不更新 `endpoint_url`。** 如果没有启用 **Enable Private DNS Name**，标准 SDK 调用仍会尝试解析公共区域端点，并在隔离子网中失败。
- **在 `bedrock-mantle` VPC 端点策略中使用错误的 IAM 操作。** Mantle 端点需要 `bedrock-mantle:CreateInference`，而不是 `bedrock:InvokeModel`。
- **覆盖 VPC 路由表的默认 DNS 设置。** 更改默认 DNS 设置会导致 Bedrock VPC 作业运行期间标准 Amazon S3 URL 无法解析。
- **在紧密循环中轮询 `GetModelInvocationJob` 或 `GetModelCustomizationJob`。** 当 EventBridge 会自动投递状态变化时，轮询既有触发限流的风险，又会浪费 Lambda 执行时长。
:::

:::exam-lens 考试重点
- 了解 API Gateway 统一入口的功能（REST/HTTP 无状态与 WebSocket 有状态的区别、Cognito/IAM/Lambda 授权方、WAF、X-Ray、CloudTrail、金丝雀部署、Lambda 代理集成）。
- 了解 EventBridge 会为 Bedrock 模型定制和批量推理作业近乎实时地接收尽力而为的状态变化，且 AWS 事件不产生费用。
- 了解五个 Bedrock PrivateLink 端点服务后缀（`bedrock`、`bedrock-runtime`、`bedrock-mantle`、`bedrock-agent`、`bedrock-agent-runtime`）、FIPS 变体、`Enable Private DNS Name` 与 `endpoint_url` 的区别、VPC 流日志以及自定义端点策略。
- 了解通过 PrivateLink 接口端点路由 Bedrock 流量，可以消除 NAT 网关和互联网网关的出站费用。
:::

## 总结

- Amazon API Gateway 为生成式 AI 应用提供可扩展的统一入口，具备 Cognito/IAM/Lambda 授权、WAF 防护、金丝雀部署和 X-Ray 追踪功能。
- Amazon EventBridge 通过在 Bedrock 作业状态近乎实时变化时触发工作流，消除了对 `GetModelCustomizationJob` 和 `GetModelInvocationJob` 的轮询。
- AWS PrivateLink 接口端点可跨多个可用区，使控制平面、运行时、Mantle 和 Agents 流量不经过公共互联网。
- 启用私有 DNS 可透明地路由标准的 Bedrock 主机名，而自定义 VPC 端点策略则用于限制哪些主体和操作可以通过私有端点访问。
