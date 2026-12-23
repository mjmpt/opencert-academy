---
id: dva3-l-4.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
- dva3-1.2
lang: zh-hans
title: Lambda 性能：冷启动、并发与 VPC 访问
summary: 执行环境生命周期、冷启动及其优化方法、预留并发与预置并发、内存调优，以及访问私有 VPC 资源。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
  title: Understanding the Lambda execution environment lifecycle
  checked: 2026-12-13
  expect:
  - init
  - cold start
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
  title: Understanding Lambda function scaling
  checked: 2026-12-13
  expect:
  - reserved concurrency
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency and provisioned concurrency
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html
  title: Giving Lambda functions access to resources in an Amazon VPC
  checked: 2026-12-13
  expect:
  - subnets
  - security groups
- url: https://docs.aws.amazon.com/lambda/latest/dg/best-practices.html
  title: Best practices for working with Lambda functions
  checked: 2026-12-13
  expect:
  - handler
---

:::brief VPC 中的 Lambda 遭遇冷启动与下游连接耗尽
一个结账 API 运行在 Lambda 上。早上 09:00 第一批客户遇到长达 4 秒的响应，随后一切恢复流畅。在限时抢购期间，该函数触及了并发上限，导致账号中的其他函数也开始被限流；而另一个读取私有 RDS 数据库的函数在被接入 VPC 后，突然无法再访问外部的公共支付 API。这对应了三种不同的 Lambda 行为机制，每一种都有对应的配置参数可以调节。
:::

## 应对冷启动、预置并发与 VPC 网络访问

### 执行环境生命周期

Lambda 在**执行环境（Execution environment）**中运行您的代码，这是一个包含您的运行时、代码和层的隔离沙箱。它的生命周期包含三个阶段：

1. **Init（初始化）**：Lambda 启动环境、加载扩展和运行时，并执行您位于**处理程序之外**的代码（导入模块、创建客户端、初始化全局变量）。
2. **Invoke（调用）**：针对某个事件运行处理程序（Handler）。
3. **Shutdown（关闭）**：在空闲一段时间后，Lambda 终止该环境。

**冷启动（Cold start）**是指必须先运行 Init 阶段的调用。**热调用（Warm invocation）**则会复用现有环境并跳过 Init。环境复用并非绝对保证，因此您绝不能依赖它来保证业务正确性，但应当利用它提升速度：在**处理程序之外**创建 SDK 客户端、数据库连接并加载配置，使其在每个环境中只构建一次。

会延长冷启动的因素包括：较大的部署包或镜像、繁重的模块导入、较慢的运行时启动（除非经过调优，否则 Java 和 .NET 的启动速度慢于 Python 或 Node.js）、网络初始化，以及在 Init 阶段执行获取密钥等耗时操作。优化方法包括精简依赖项、延迟导入、选择更轻量的运行时、分配更多内存（更多 CPU 会加速 Init），以及使用预热特性（如预置并发，或针对受支持运行时的 SnapStart）。

### 并发

**并发（Concurrency）**是指同时处理请求的执行环境数量。一个执行环境一次只能处理一个请求。如果所有现有环境都在忙碌时又有新请求到达，Lambda 会创建更多环境，直到达到以下限制：

- 按区域的**账号并发配额**（配额页面列出默认值为 1,000，可申请提高）。所有函数共享此配额池。
- 按函数的**扩展速率**（每个函数每 10 秒增加 1,000 个执行环境）。

当需求超出限制时，Lambda 会执行**限流（Throttle）**：同步调用方收到 `429`（`TooManyRequestsException`），异步事件会排队并重试，基于轮询的事件源则会降低拉取速度。

有两个设置控制单个函数的并发份额：

| 设置 | 作用 | 成本 | 适用场景 |
|---|---|---|---|
| **预留并发（Reserved concurrency）** | 为函数保证账号配额池中的专属份额，**同时**将其并发上限锁定在该数值。设为 0 会停止该函数。 | 免费 | 保护关键函数不被其他函数挤占配额，或防止下游数据库承受过多连接 |
| **预置并发（Provisioned concurrency）** | 保持一定数量的环境处于已初始化的就绪状态，使这些调用没有冷启动 | 按预置数量付费 | 对延迟敏感且峰值可预测的流量 |

预置并发只能应用在**版本或别名**上，不能直接用于 `$LATEST`。它可以通过 Application Auto Scaling 按计划调整（例如 09:00 前扩容，夜间缩容）。超出预置数量的请求会使用正常的按需环境。

### 内存调优

内存大小决定了 CPU 配额。分配更多内存后，函数可能**运行更快，而总费用持平甚至更低**，因为计费公式是内存乘以持续时间。找到最佳配置的方法是在多个内存规格下运行函数并对比耗时与费用。开源工具 AWS Lambda Power Tuning 利用 Step Functions 自动化这一测试过程。CloudWatch 在 REPORT 日志行中会显示 `Max Memory Used`，帮助您判断是否存在过度配置。

### 访问私有资源：VPC 中的 Lambda

默认情况下，Lambda 函数运行在 AWS 托管网络中，具备出站互联网访问能力，但无法访问您 VPC 内的私有子网。若要访问 RDS 实例、ElastiCache 集群或内部服务，您必须通过指定**子网**和**安全组**将函数接入您的 VPC。Lambda 会通过 Hyperplane 在这些子网中创建弹性网络接口，并在多个执行环境间共享。

接入 VPC 后，函数将失去默认的互联网访问能力，转而使用**您自己子网**的路由表。若需发出互联网出站请求，请将函数放在**私有子网**中，并配置指向公有子网内 **NAT 网关**的路由。对于 AWS 服务，您可以通过创建 **VPC 终端节点（VPC endpoints）**来绕过 NAT：S3 和 DynamoDB 使用网关终端节点，大多数其他服务（Secrets Manager、SQS 等）使用接口终端节点。此外，还需检查安全组是否允许出站流量，以及目标资源的安全组是否允许来自该函数安全组的入站流量。

除非函数确实需要访问私有资源，否则不要将其接入 VPC。这会增加配置复杂度，而且 NAT 网关会产生按小时和按 GB 计费的成本。

### 数据库连接

每个执行环境都会持有自己的数据库连接。当出现数百个并发环境时，关系型数据库可能会耗尽连接数。**Amazon RDS Proxy** 可以池化并共享连接，使函数不会打满数据库。在函数上配置预留并发也可以限制最大并行连接数。

**假定热环境必定复用。** 可以利用缓存提升速度，但绝不能用它来保证正确性。

```oca-lab
{
  "id": "dva3-l-4-3b-lambda-perf-triage",
  "type": "branch",
  "title": "诊断 Lambda 冷启动与 VPC 超时",
  "prompt": "位于 VPC 内的 Lambda 调用 Secrets Manager 超时，并在早高峰出现 Init Duration 飙升。请选择修复措施。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "start": "vpc",
  "nodes": {
    "vpc": {
      "prompt": "该函数处于无 NAT 网关也无 VPC 端点的私有子网。超时原因是什么？",
      "choices": [
        {
          "label": "缺少通往 Secrets Manager 的网络路由，应添加接口 VPC 端点或 NAT",
          "next": "cold",
          "verdict": "best",
          "outcome": "VPC 内到 Secrets Manager 的连通性得以恢复",
          "explain": "私有子网没有 NAT 或 VPC 端点就无法访问公网 AWS 端点。"
        },
        {
          "label": "将 Lambda 预留并发提高到 500",
          "verdict": "avoid",
          "outcome": "全部 500 个并发调用依然因无路由而超时",
          "explain": "并发上限无法修复缺失的 VPC 路由。"
        }
      ]
    },
    "cold": {
      "prompt": "连通性已恢复，但早高峰仍有数秒 Init Duration。什么措施直接解决冷启动？",
      "choices": [
        {
          "label": "在高峰窗口启用预置并发，并将 SDK 初始化移出 handler",
          "verdict": "best",
          "outcome": "预热环境直接承接突发流量，消除冷启动尖峰",
          "explain": "预置并发预先初始化执行环境以跳过冷启动。"
        },
        {
          "label": "将 Lambda 内存降至 128 MB 以节省启动成本",
          "verdict": "avoid",
          "outcome": "CPU 变少使初始化更慢",
          "explain": "降低内存会同时削减初始化阶段的 CPU。"
        }
      ]
    }
  }
}
```

## 复用连接并核查 NAT 或 VPC 端点可达性

诊断 09:00 的响应缓慢问题。在 CloudWatch Logs 中，冷启动会在 REPORT 行显示 `Init Duration`：

```
REPORT RequestId: 7a1f... Duration: 112.40 ms Billed Duration: 113 ms
Memory Size: 512 MB Max Memory Used: 98 MB Init Duration: 3412.55 ms
```

大约 3.4 秒的初始化时间表明存在繁重的模块导入或过大的部署包。请将客户端创建移出处理程序，并对极少使用的库实施延迟加载：

```python
import os, json
import boto3                               # runs once per environment

ssm = boto3.client("ssm")
_config = None                             # cached after the first call

def get_config():
    global _config
    if _config is None:                    # lazy, once per environment
        _config = json.loads(ssm.get_parameter(Name=os.environ["CFG"])["Parameter"]["Value"])
    return _config

def handler(event, context):
    cfg = get_config()
    import pandas as pd                    # only on the code path that needs it
    ...
```

针对可预测的早间流量，为别名添加预置并发，并限制嘈杂函数的并发上限：

```bash
aws lambda put-provisioned-concurrency-config \
  --function-name checkout --qualifier prod \
  --provisioned-concurrent-executions 20

aws lambda put-function-concurrency \
  --function-name report-export --reserved-concurrent-executions 50
```

针对 VPC 访问问题，函数需要一条从私有子网指向 NAT 网关的路由（或针对所调用 AWS 服务的接口 VPC 终端节点）。将函数接入 VPC：

```bash
aws lambda update-function-configuration --function-name orders-db \
  --vpc-config SubnetIds=subnet-0a1,subnet-0b2,SecurityGroupIds=sg-0f3
```

随后确认这些子网的路由表将 `0.0.0.0/0` 指向了 NAT 网关。执行角色还需要托管策略 `AWSLambdaVPCAccessExecutionRole` 的权限（用于创建和删除网络接口）。

应对限时抢购：通过 Service Quotas 请求提高账号并发配额，为结账别名配置预置并发，并为批处理函数设置预留并发，防止它们挤占结账流程的配额。

:::predict 预留并发（reserved concurrency）能否消除 AWS Lambda 冷启动？
不能。预留并发仅限制并保障最大并发数；预置并发（provisioned concurrency）才会预先初始化执行环境。
:::

:::warning 避免在不需要访问私有资源时将 Lambda 接入 VPC
- **在处理程序内部创建客户端。** 每次调用都要重复付出建立连接与初始化的开销，且可能耗尽连接。
- **在 `$LATEST` 上配置预置并发。** 该操作不受支持。请使用具体版本或别名。
- **以为预留并发只是保底机制。** 它同时也是硬性上限。设置过低会导致您自己的函数被限流。
- **将函数接入 VPC 后失去互联网访问能力。** 请添加 NAT 网关或 VPC 终端节点。放进公有子网没有用，因为函数的网络接口不会分配公有 IP。
- **只调整超时时间。** 内存决定 CPU 性能。请在多个内存规格下进行实测。
- **未使用代理而在每次调用中新建数据库连接。** 高并发会成倍放大连接数。请使用 RDS Proxy。
:::

:::exam-lens 区分预留并发与预置并发
- 解释 Init、Invoke 与冷启动过程，并判断初始化代码应当放在何处。
- 根据症状在预留并发与预置并发之间做出选择：防止配额被挤占或保护下游，还是消除冷启动延迟。
- 通过提高配额、设置预留并发或在前端放置队列来解决限流（`429`）问题。
- 为 Lambda 函数配置私有网络访问，并使用 NAT 或 VPC 终端节点恢复出站访问。
- 通过实测调优内存，并使用 RDS Proxy 缓解数据库连接压力。

核心要点：

- Init 代码在每个执行环境中只运行一次。请在处理程序外部创建客户端并加载配置。
- 并发是指同时运行的执行环境数量。账号配额池由所有函数共享，默认配额为 1,000。
- 预留并发兼具配额保证与上限限制；预置并发可消除冷启动但需要付费。
- 仅在需要访问私有资源时才接入 VPC，并为出站调用规划 NAT 网关或 VPC 终端节点。
- 更多内存意味着更多 CPU 资源，应通过实测来调优。
:::
