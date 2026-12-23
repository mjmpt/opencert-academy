---
id: dva3-l-3.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.1
- dva3-3.3
lang: zh-hans
title: 准备部署构件：打包、AWS SAM 与 CloudFormation 模板
summary: 构建 Lambda zip 与容器镜像包、使用 AWS SAM 和 CloudFormation 描述基础设施、使用参数、输出和内部函数，以及按环境管理依赖项与配置。
sources:
- url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/describe-stacks.html
  title: "AWS CLI describe-stacks command reference"
  checked: 2026-12-23
  expect: ["describe-stacks", "OutputValue"]
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-zip.html
  title: Deploying Lambda functions as .zip file archives
  checked: 2026-12-13
  expect:
  - deployment package
  - zip
- url: https://docs.aws.amazon.com/lambda/latest/dg/images-create.html
  title: Create a Lambda function using a container image
  checked: 2026-12-13
  expect:
  - container image
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/what-is-sam.html
  title: What is the AWS Serverless Application Model (AWS SAM)?
  checked: 2026-12-13
  expect:
  - serverless application model
  - transform
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/sam-cli-command-reference-sam-build.html
  title: sam build
  checked: 2026-12-13
  expect:
  - sam build
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/template-anatomy.html
  title: CloudFormation template sections
  checked: 2026-12-13
  expect:
  - parameters
  - outputs
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference.html
  title: Intrinsic function reference (CloudFormation)
  checked: 2026-12-13
  expect:
  - fn::getatt
  - ref
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
  title: What is Amazon Elastic Container Registry?
  checked: 2026-12-13
  expect:
  - repository
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Build and manage container images for deployment
  - Use API Gateway features and resources
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-comparison.html
  title: Comparison of DVA-C02 and DVA-C03
  checked: 2026-12-13
  expect:
  - Amazon API Gateway stages and custom domains
  - Amazon API Gateway stages and custom domains
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
  title: Image tag mutability (Amazon ECR)
  checked: 2026-12-13
  expect:
  - tag mutability
  - Image tag mutability

---

:::brief 模板引用了未打包代码导致部署失败
一个团队以三个 Lambda 函数、一个 API Gateway API 和一张 DynamoDB 表的形式发布订单服务。目前开发人员在笔记本电脑上打包代码并在控制台中上传。上周一次生产环境部署失败，原因是笔记本电脑上的某个库版本比测试版本更新，而且没人能说清正在运行的是哪份代码。变更工单要求提供可重复的构件：构建一次相同的包，附带版本进行存储，并通过模板部署到 dev、test 和 prod，仅变更其中的设置。本课介绍如何准备该构件以及部署它的模板。
:::

## 使用 AWS SAM 与 CloudFormation 模板打包工件

### 什么是构件

**构件**是供部署使用的构建输出：Lambda `.zip` 文件、Amazon ECR 中的容器镜像、用于 Elastic Beanstalk 的 JAR、静态网站包，以及描述基础设施的模板。优质的构件应当是**不可变的**（绝不为下一个环境重新构建）、**有版本的**（在其名称或标签中包含提交哈希或构建号）以及**自包含的**（包含依赖项，不在运行时下载）。

### Lambda 部署包

Lambda 接受两种包类型：

- **.zip 文件存档**：您的代码加上依赖项。您可以直接上传，或对于较大的包通过 Amazon S3 上传。共享依赖项可以放入 **Lambda 层**（layers），它们是挂载在 `/opt` 下并在多个函数间复用的带版本 zip 存档。请针对 Lambda 运行时的操作系统和架构（`x86_64` 或 `arm64`）构建依赖项：在 Mac 上编译的原生库无法在 Lambda 中运行。
- **容器镜像**：大小上限远大于 zip 包，存储在 Amazon ECR 中，基于 AWS 基础镜像或任何实现了 Lambda Runtime API 的镜像构建。当您已经在构建容器、需要大型依赖项或希望使用与公司其余部分相同的镜像工具时，请使用此方式。容器镜像函数不能使用层：请改为将内容直接添加到镜像中。

### Amazon ECR

Amazon ECR 是一种托管容器注册表。存储库按标签和摘要保存镜像。实用设置包括：**标签不可变性**（例如 `1.4.2` 这样的标签不能被覆盖）、针对已知漏洞的**镜像扫描**、用于删除旧的未标记镜像的**生命周期策略**，以及用于跨账户拉取的存储库策略。请按摘要或不可变标签进行部署，绝不要按 `latest` 部署，这样您才能确切知道运行的是什么。

### AWS CloudFormation 基础

CloudFormation **模板**（JSON 或 YAML）声明资源，而**堆栈**是该模板的一个已部署实例。作为开发人员，您会用到的模板部分包括：

- `Parameters`：例如 `Stage` 或 `MemorySize` 等输入，带有类型、允许值和默认值。
- `Mappings`：查找表，例如按区域划分的 AMI ID。
- `Conditions`：例如仅在 prod 中创建某个资源。
- `Resources`：唯一必需的部分。
- `Outputs`：要显示或导出的值，例如 API URL。`Export` 使输出可以通过 `Fn::ImportValue` 被其他堆栈导入。

**内部函数**用于连接资源：`Ref` 返回参数值或资源的主标识符，`Fn::GetAtt` 返回属性（例如表的流 ARN），`Fn::Sub` 使用变量构建字符串，还有 `Fn::Join`、用于条件的 `Fn::If` 以及用于映射的 `Fn::FindInMap`。

### AWS SAM

**AWS Serverless Application Model** 是 CloudFormation 针对无服务器应用的扩展。带有 `Transform: AWS::Serverless-2016-10-31` 的模板可以使用简短的资源类型，例如 `AWS::Serverless::Function`、`AWS::Serverless::Api` 和 `AWS::Serverless::SimpleTable`，SAM 会将其展开为完整的 CloudFormation 资源（函数、角色、权限、事件源映射）。**SAM CLI** 用于构建、本地测试和部署：

- `sam build` 在正确的运行时中为每个函数解析依赖项（来自 `requirements.txt`、`package.json` 等），并可选择在与 Lambda 匹配的容器内执行（`--use-container`）。
- `sam package`（或会自动打包的 `sam deploy`）将构件上传到 S3 或 ECR，并重写模板以指向它们。
- `sam deploy` 创建变更集并部署堆栈。`samconfig.toml` 存储按环境划分的设置。

### 按环境配置

同一个构件会在各环境间流转，因此任何因环境而异的内容都必须来自包外部：模板参数、模板设置的环境变量、Parameter Store 或 AppConfig 值、Lambda 别名（`dev`、`prod`）以及 API Gateway 阶段。将 `prod` URL 硬编码到代码中的构建是无法复用的。

### 打包选项对比

| 选项 | 最适合 | 注意事项 |
|---|---|---|
| Lambda .zip | 大多数函数，小型包冷启动快 | 包大小限制，针对正确的架构构建 |
| Lambda 层 | 跨函数共享库 | 版本固定，不适用于容器镜像函数 |
| ECR 中的容器镜像 | 大型依赖项、现有的 Docker 工具链 | 镜像大小影响拉取，使用 AWS 基础镜像或 Runtime API |
| Elastic Beanstalk 源包 | 托管 EC2 平台上的 Web 应用 | 平台版本必须匹配 |
| 使用 ECR 镜像的 ECS 任务 | 长期运行的容器 | 每次发布对应一个任务定义修订版本 |

### 容器映像、配置和 API 阶段

DVA-C03 明确纳入了部署用容器映像的管理。根据经过审核的 Dockerfile 构建映像，只包含运行时依赖项。适合使用多阶段构建时，将构建工具排除在最终映像之外。将映像推送到 Amazon ECR 存储库。使用可识别构建的发布标签，记录映像摘要作为不可变引用，并根据发布流程配置存储库的标签可变性和生命周期规则。`latest` 之类的可变标签适合持续更新的开发渠道。生产部署应指向通过测试的确切映像。

将环境值保存在构件之外。AWS AppConfig 可以分发应用程序配置。Systems Manager Parameter Store 或 Secrets Manager 可以保存需要受保护访问的值。API Gateway 阶段为 REST API 提供按阶段区分的调用 URL。阶段变量可以选择相应的 Lambda 别名或集成设置。自定义域可以将公共路径映射到 API 阶段。这些设置允许一个 API 定义服务于 dev 和 prod，同时保持端点和配置分离。发布前，请确认每个阶段都指向预期的别名、域映射和账户资源。

```oca-lab
{
  "id": "dva3-l-3-1-cfn-output-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "artifact.yaml",
  "title": "在 CloudFormation 堆栈输出中显示存储桶名称",
  "prompt": "更新 artifact.yaml，使 ArtifactsBucket 使用 Type: AWS::S3::Bucket 且 Outputs.BucketName 使用 !Ref ArtifactsBucket。",
  "trademark": "基于 AWS 官方文档的浏览器模拟。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nDescription: Build artifact bucket\nResources:\n  ArtifactsBucket:\n    Type: TODO\nOutputs:\n  BucketName:\n    Value: TODO\n",
  "hint": "请设置 Type: AWS::S3::Bucket 和 Value: !Ref ArtifactsBucket",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "请将每个 TODO 替换为有效的 CloudFormation 资源类型或内置引用。"
    }
  ],
  "tests": [
    {
      "name": "声明 AWS::S3::Bucket 资源",
      "mustMatch": "^ {4}Type: +(?:AWS::S3::Bucket|\"AWS::S3::Bucket\"|\\x27AWS::S3::Bucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "S3 存储桶资源已正确声明。",
      "failMsg": "请在 ArtifactsBucket 下设置 Type: AWS::S3::Bucket。"
    },
    {
      "name": "使用 !Ref ArtifactsBucket 返回 BucketName",
      "mustMatch": "^ {4}Value: +!Ref +(?:ArtifactsBucket|\"ArtifactsBucket\"|\\x27ArtifactsBucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "输出会动态解析创建的存储桶名称。",
      "failMsg": "请在 Outputs.BucketName 下设置 Value: !Ref ArtifactsBucket。"
    }
  ]
}
```

堆栈部署完成后，在 CloudFormation 控制台中打开 **Outputs** 选项卡，或运行下方只读 AWS CLI 命令。将 `artifact-store-dev` 和区域替换为实际堆栈的名称及区域。

```bash
aws cloudformation describe-stacks \
  --stack-name artifact-store-dev --region us-east-1 \
  --query 'Stacks[0].Outputs[?OutputKey==`BucketName`].OutputValue | [0]' \
  --output text
```

示例结果为 `artifact-store-dev-artifactsbucket-ht4tvjc7w9`。如果查询现有堆栈却没有返回存储桶名称，请查看完整的 `Outputs` 列表，确认已部署模板使用准确的键 `BucketName`。

## 管理参数、输出与可复现的工件路径

团队向代码库中添加了一个 SAM 模板：

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Transform: AWS::Serverless-2016-10-31
Parameters:
  Stage:
    Type: String
    AllowedValues: [dev, test, prod]
Globals:
  Function:
    Runtime: python3.13
    Architectures: [arm64]
    Timeout: 10
    Environment:
      Variables:
        TABLE_NAME: !Ref OrdersTable
        STAGE: !Ref Stage
Resources:
  OrdersTable:
    Type: AWS::Serverless::SimpleTable
  CreateOrderFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: src/create_order/
      Handler: app.handler
      AutoPublishAlias: live
      Policies:
        - DynamoDBCrudPolicy:
            TableName: !Ref OrdersTable
      Events:
        Create:
          Type: Api
          Properties:
            Path: /orders
            Method: post
Outputs:
  ApiUrl:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/orders"
```

构建与部署步骤由流水线而非笔记本电脑运行：

```bash
sam build --use-container          # dependencies built in a Lambda-like container
sam deploy --stack-name orders-dev \
  --parameter-overrides Stage=dev \
  --resolve-s3 --capabilities CAPABILITY_IAM --no-confirm-changeset
```

`sam build` 将构建好的函数写入 `.aws-sam/build` 下。`sam deploy` 将每个函数的 zip 上传到键中带有内容哈希的 S3 存储桶，将 `CodeUri` 重写为该 S3 位置，然后部署堆栈。使用 `Stage=test` 和 `Stage=prod` 将相同的构建输出部署到 test 和 prod。`AutoPublishAlias: live` 在每次变更时发布一个新的 Lambda 版本并将 `live` 别名指向它，后续课程将使用它来进行流量转移。

对于需要大型数据库的报告函数，团队改用容器镜像：

```bash
aws ecr create-repository --repository-name orders-report \
  --image-tag-mutability IMMUTABLE --image-scanning-configuration scanOnPush=true
docker build -t orders-report:1.4.2 .
docker tag orders-report:1.4.2 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
```

在 SAM 模板中，该函数使用 `PackageType: Image`，并将 `ImageUri` 指向该不可变标签。

:::predict 在部署 CloudFormation 堆栈之前执行 `sam package`（上传到 S3）的目的是什么？
将本地代码上传至 S3 并把模板引用改写为 S3 URI，使 CloudFormation 能够可复现地部署。
:::

:::warning 避免在模板中硬编码账号 ID 或本地路径
- **为每个环境重新构建构件。** 您测试的是一个构建，发布的却是另一个。请构建一次，提升同一个构件。
- **原生依赖项构建在错误的平台上。** 请使用 `sam build --use-container` 或在与函数相同的架构（`arm64` 或 `x86_64`）上构建。
- **在代码中硬编码环境值。** 请使用参数、来自模板的环境变量或 Parameter Store。
- **部署 `latest` 镜像。** 您会失去对运行内容的追踪，回滚也会变成猜测。请使用不可变标签或摘要。
- **忘记 `CAPABILITY_IAM` 或 `CAPABILITY_NAMED_IAM`。** 未确认该能力时，创建 IAM 角色的模板将部署失败。
- **在容器镜像函数上使用层。** 不受支持。请将文件放入镜像中。
:::

:::exam-lens 理清 sam build、package 与 deploy 顺序
- 为 Lambda 函数在 zip 包、层和容器镜像之间做出选择。
- 阅读和编写 SAM 与 CloudFormation 模板：参数、输出、`Ref`、`Fn::GetAtt`、`Fn::Sub`、导出。
- 了解 `sam build`、`sam package` 和 `sam deploy` 的作用以及构件存储的位置。
- 将特定于环境的配置保留在构件之外。
- 使用 ECR 设置（不可变标签、扫描、生命周期）管理容器构件。

核心要点：

- 构件只需构建一次，应具有版本且不可变，并在各环境间提升。
- Lambda 接受 zip 包（可选配层）或来自 ECR 的容器镜像。
- CloudFormation 模板声明资源；参数、条件和输出使其可复用。
- SAM 简化了无服务器模板，SAM CLI 负责构建、打包和部署。
- 环境设置来自参数、变量、Parameter Store、别名和阶段，而不是代码本身。
- ECR 不可变标签和扫描使容器构件可追溯且更安全。
:::
