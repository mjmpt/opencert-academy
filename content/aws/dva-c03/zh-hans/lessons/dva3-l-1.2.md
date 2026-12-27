---
id: dva3-l-1.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: zh-hans
title: 配置 AWS Lambda 函数
summary: 处理程序、运行时、内存、超时、环境变量、层、版本和别名、扩展和执行角色，以及文档中记录的限制。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-common.html
  title: Configuring Lambda function options
  checked: 2026-12-13
  expect:
  - memory
  - timeout
- url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
  title: Lambda quotas
  checked: 2026-12-27
  expect:
  - 10,240
  - environment variables
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-envvars.html
  title: Using Lambda environment variables
  checked: 2026-12-13
  expect:
  - environment variables
  - encryption
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-layers.html
  title: Managing Lambda dependencies with layers
  checked: 2026-12-13
  expect:
  - layers
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Lambda function aliases
  checked: 2026-12-13
  expect:
  - alias
  - weighted
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
  title: Defining Lambda function permissions with an execution role
  checked: 2026-12-13
  expect:
  - execution role
---

:::brief 处理程序与超时配置不匹配导致 Lambda 部署失败
某开发人员部署了一个新的图像调整大小函数。它在使用 3 MB 的测试图片时运行正常，但在处理 40 MB 的照片时超时，由于连接字符串被硬编码而读取了 staging 环境中的错误数据库，并且在将结果写入 S3 时因“访问被拒绝”而失败。在代码评审中，您将逐一检查 Lambda 函数具有的各项设置，以及哪项设置可以解决对应的症状。
:::

## 配置处理程序、运行时、内存、超时与环境变量

### 函数的组成部分

一个 AWS Lambda 函数由您的代码及其配置组成。主要设置包括：

- **运行时 (Runtime)**：语言环境，例如 Python、Node.js、Java、.NET、Ruby 或自定义运行时。请选择受支持的当前版本。
- **处理程序 (Handler)**：Lambda 调用的入口点，写作文件和函数的组合，例如 `app.handler`（文件 `app.py`，函数 `handler`）。处理程序字符串错误会导致“无法导入模块”或“找不到处理程序”的错误。
- **架构 (Architecture)**：`x86_64` 或 `arm64`。如果依赖项支持，Arm (Graviton) 通常在单位工作负载上更便宜。
- **内存 (Memory)**：128 MB 到 10,240 MB，以 1 MB 为步长。Lambda 按内存比例分配 CPU 功率，拥有 1,769 MB 内存的函数相当于拥有一个 vCPU。仅增加内存并不保证网络带宽也会增加。
- **超时 (Timeout)**：单次调用可以运行多长时间。配额页面列出按需 Lambda Event Function 单次调用的上限为 1,800 秒（30 分钟）。新函数的默认值很短（控制台为 3 秒），这就是为什么长任务在您提高它之前会失败。只需将其设置为所需的时长。限制可以保护您免于为卡住的调用付费。
- **临时存储 (`/tmp`)**：默认 512 MB，可配置最高 10,240 MB。它属于单个执行环境本地所有，不共享且不具持久性。
- **执行角色 (Execution role)**：函数承担的 IAM 角色。它赋予函数调用 AWS 服务的权限。它还需要将日志写入 CloudWatch Logs 的权限，基本执行策略已提供此权限。
- **基于资源的策略 (Resource-based policy)**：控制**谁可以调用**该函数（例如 S3 或 API Gateway）。切勿将其与控制**函数可以做什么**的执行角色相混淆。

### 环境变量

环境变量将配置与代码隔离保存：表名、日志级别、阶段名称。它们在每个函数上总共限制为 4 KB。默认情况下，Lambda 会使用 AWS 托管密钥在静止状态下对它们进行加密，您也可以选择**客户管理的 KMS 密钥**以获得更多控制。对于密码等机密，环境变量并不是最佳选择，因为任何具有配置读取权限的人都可以看到它。应将机密存储在 AWS Secrets Manager 或 SSM Parameter Store 中并在启动时获取（参见安全课程）。从环境中读取配置可以让同一个包在 dev、test 和 prod 中运行。

### 部署包：ZIP 或容器镜像

您可以将代码部署为 **.zip 归档文件**（直接上传时压缩后 50 MB，解压后包含层在内 250 MB）或来自 Amazon ECR 的**容器镜像**（最大 10 GB）。对于机器学习库等大型依赖项，或者当您的团队已经构建了容器时，请使用镜像。更大的 zip 文件通过 S3 传输。

### 层 (Layers)

**层**是一个 zip 归档文件，包含您附加到函数的库、自定义运行时或其他文件。它会被提取到 `/opt`。一个函数最多可以使用五个层。层可以保持函数包较小，让许多函数共享一个依赖项，并让您在一处更新库。每个函数版本指向特定的层**版本**，因此附加新的层版本需要进行新的函数配置。

### 版本和别名

每个函数都有 `$LATEST`，您可以对其进行编辑。**发布版本**会获取代码和配置的不可变快照，并带有一个数字（1, 2, 3）。**别名 (Alias)** 是指向某个版本的命名指针，例如 `prod` 或 `staging`。事件源和调用者使用别名 ARN，因此您通过移动别名来提升发布版本，而无需更改任何调用者。别名可以通过**权重**在两个版本之间拆分流量，例如 90% 到版本 5、10% 到版本 6，这为您提供金丝雀发布。

### 扩展 (Extensions)

**Lambda 扩展**与您的函数在同一环境中并行运行，以集成监控、安全或配置工具，例如传送遥测数据或缓存机密的层。它们在初始化阶段启动，并且可以在调用期间和之后运行。

### 触发器和目标

**触发器 (Trigger)** 是调用函数的内容：API Gateway、S3、SQS、EventBridge、流等。**目标 (Destinations)** 将异步调用的结果（成功或失败）发送到另一个服务（错误处理课程中涵盖）。

**构建了适用于错误运行时或架构的层。** 为 x86_64 编译的原生库在 arm64 上会失败。

```oca-lab
{
  "id": "dva3-l-1-2-lambda-sam-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "template.yaml",
  "title": "在 AWS SAM 中配置 AWS Lambda 函数",
  "prompt": "更新 template.yaml，使 OrderFunction 设置 Handler: app.lambda_handler、MemorySize: 512 和 Timeout: 30。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nTransform: AWS::Serverless-2016-10-31\nResources:\n  OrderFunction:\n    Type: AWS::Serverless::Function\n    Properties:\n      CodeUri: src/\n      Runtime: python3.12\n      Handler: TODO\n      MemorySize: TODO\n      Timeout: TODO\n",
  "hint": "将三个 TODO 替换为：Handler: app.lambda_handler, MemorySize: 512, Timeout: 30",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "请将每个 TODO 占位符替换为所需的 SAM 属性值。"
    }
  ],
  "tests": [
    {
      "name": "将 Handler 设为 app.lambda_handler",
      "mustMatch": "^ {6}Handler: +(?:app\\.lambda_handler|\"app\\.lambda_handler\"|\\x27app\\.lambda_handler\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "Handler 与 Python 模块及入口函数匹配。",
      "failMsg": "请设置 Handler: app.lambda_handler。"
    },
    {
      "name": "分配 512 MB 内存",
      "mustMatch": "^ {6}MemorySize: +512(?: +#.*)? *\\r?$",
      "okMsg": "MemorySize 已设为 512 MB，兼顾 CPU 与成本。",
      "failMsg": "请设置 MemorySize: 512。"
    },
    {
      "name": "将 Timeout 设为 30 秒",
      "mustMatch": "^ {6}Timeout: +30(?: +#.*)? *\\r?$",
      "okMsg": "Timeout 已配置为 30 秒。",
      "failMsg": "请设置 Timeout: 30。"
    }
  ]
}
```

## 在 handler 函数之外初始化可复用 SDK 客户端

修复场景中的三个症状。

1. **超时和内存。** 大照片需要 CPU 和时间。提高内存（这也会提高 CPU）和超时，然后进行测量。设置 2,048 MB 和 60 秒的超时是一个典型的首次尝试。
2. **每个环境的配置。** 将硬编码的数据库名称替换为环境变量。
3. **权限。** 在**执行角色**中添加一条语句，允许对输出存储桶前缀执行 `s3:PutObject`。

使用 AWS CLI v2：

```bash
aws lambda update-function-configuration \
  --function-name image-resize \
  --memory-size 2048 --timeout 60 \
  --environment 'Variables={TABLE_NAME=thumbs-staging,LOG_LEVEL=INFO}'

aws lambda publish-version --function-name image-resize --description "resize v6"

aws lambda create-alias --function-name image-resize \
  --name prod --function-version 5

# send 10 percent of prod traffic to version 6
aws lambda update-alias --function-name image-resize --name prod \
  --function-version 5 \
  --routing-config 'AdditionalVersionWeights={"6"=0.1}'
```

添加到角色的策略：

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::photo-uploads/*"
  },{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": "arn:aws:s3:::photo-thumbs/*"
  }]
}
```

在代码中，在处理程序外部读取一次环境变量，以便暖环境可以重用它：

```python
import os, boto3

TABLE = os.environ["TABLE_NAME"]           # read once per environment
dynamodb = boto3.resource("dynamodb")      # clients created outside the handler
table = dynamodb.Table(TABLE)

def handler(event, context):
    # per-invocation work only
    return {"remaining_ms": context.get_remaining_time_in_millis()}
```

`context` 对象公开了函数名、版本、请求 ID 和 `get_remaining_time_in_millis()`，这对于在超时到来之前停止长循环非常有用。将版本 6 提升到别名的 100% 后，回滚只需一行别名更新命令，且调用者无需更改。

### 设置一览表

| 设置 | 需要记住的限制或默认值 | 影响 |
|---|---|---|
| 内存 (Memory) | 128 到 10,240 MB | CPU 随内存成比例增加 |
| 超时 (Timeout) | 最长 1,800 秒 | 按需调用 |
| 环境变量 (Environment variables) | 总共 4 KB | 配置，而非机密存储 |
| 层 (Layers) | 每个函数最多 5 个 | `/opt` 中的共享依赖项 |
| `/tmp` | 512 到 10,240 MB | 不具持久性，不共享 |
| Zip 包 | 压缩后 50 MB，解压后 250 MB | 较大的 ZIP 文件可通过 S3 上传。解压后的大小限制不变。 |
| 容器镜像 | 最大 10 GB | 推送到 ECR |

:::predict 在 AWS Lambda 中，调高内存配置时还有哪项资源会按比例提升？
分配的 CPU 性能会随内存按比例增加，从而缩短计算密集型函数的执行时间。
:::

:::warning 避免将持久化状态写入临时 /tmp 文件系统
- **混淆执行角色和资源策略。** 从函数调用 S3 时出现“访问被拒绝”是执行角色问题。当 S3 或 API Gateway 调用函数时出现“访问被拒绝”是资源策略问题。
- **将机密放在纯环境变量中。** 任何具有配置访问权限的人都可以读取它们。应使用机密存储。
- **仅设置超时。** CPU 密集型函数在低内存下仍然很慢。提高内存以加快其运行速度，由于运行时间缩短，成本甚至可能会下降。
- **将触发器指向 `$LATEST`。** 它会在您不知情时改变。请使用已发布的版本或别名。
- **在处理程序内部创建 SDK 客户端。** 您每次调用都要支付设置开销。应在全局作用域中创建它们。
- **将 `/tmp` 视为持久存储。** 它会随着环境的消失而消失。对于持久数据，请使用 S3、EFS 或 DynamoDB。
:::

:::exam-lens 理解内存大小与 CPU 分配及运行限制的关系
- 选择哪项设置可以修复症状：内存用于 CPU 密集型的变慢，超时用于长时间任务，处理程序用于导入错误，执行角色用于出站权限。
- 使用环境变量进行配置，了解其大小限制和 KMS 选项，并使用机密存储保存凭据。
- 使用版本和别名（带加权路由）进行发布和回滚。
- 包的选择：zip、层、容器镜像，以及决定它们取舍的限制。
- 理解每个 Lambda 设置的限制来自配额页面，并且 CPU 随内存线性扩展。

核心要点：

- 函数由代码加上运行时、处理程序、架构、内存、超时、角色、存储和环境变量组成。
- 内存驱动 CPU。超时是有界的。环境变量总计 4 KB，并可使用客户管理的 KMS 密钥。
- 层共享依赖项，每个函数最多五个，挂载在 `/opt`。
- 版本是不可变的。别名指向版本并可按权重拆分流量。
- 执行角色定义函数可以做什么，基于资源的策略定义谁可以调用它。
:::
