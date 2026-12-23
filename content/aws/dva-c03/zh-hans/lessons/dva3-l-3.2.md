---
id: dva3-l-3.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
- dva3-3.1
lang: zh-hans
title: 在开发环境中测试：SAM local、Lambda 版本和别名、API Gateway 阶段
summary: 在上线前测试代码：使用 SAM CLI 在本地运行 Lambda 函数和 API，使用测试事件和模拟（mock），以及通过 Lambda 版本、别名和 API Gateway 阶段及阶段变量隔离环境。
sources:
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-using-invoke.html
  title: Introduction to testing with sam local invoke
  checked: 2026-12-13
  expect:
  - sam local invoke
  - event
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/using-sam-cli-local-start-api.html
  title: Introduction to testing with sam local start-api
  checked: 2026-12-13
  expect:
  - sam local start-api
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-versions.html
  title: Manage Lambda function versions
  checked: 2026-12-13
  expect:
  - $latest
  - version
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Create an alias for a Lambda function
  checked: 2026-12-13
  expect:
  - alias
  - weight
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/stage-variables.html
  title: Use stage variables for a REST API in API Gateway
  checked: 2026-12-13
  expect:
  - stage variable
---

:::brief 本地测试绕过别名路由导致缺陷进入预发环境
一位开发人员修改了订单函数中的折扣逻辑。目前唯一的测试方式是部署到共享的 dev 账户并在应用中手动点击测试，每次尝试需要十分钟；而且这个月已有两次未经测试的更改直接影响了处理生产流量的函数，因为所有人都直接部署到 `$LATEST`。团队负责人提交了一个工单：开发人员必须使用真实事件在本地测试，每个环境必须调用各自版本的代码，且 API 必须在不拆分代码的前提下将 dev、test 和 prod 流量路由到对应的函数。本课将介绍实现这一目标的工具。
:::

## 使用 SAM CLI、Lambda 版本/别名与 API 阶段测试

### 无服务器代码的测试层级

- **单元测试**使用模拟（mock）的 AWS 调用运行处理程序逻辑（例如 Python 中的 `botocore.stub.Stubber` 或 `moto`，JavaScript 中的 `aws-sdk-client-mock`）。单元测试速度很快，并在每次提交时运行。
- **本地集成测试**使用 SAM CLI 在类似 Lambda 的容器中运行函数，输入示例事件，也可以选择连接真实的开发资源。
- **云端集成测试**调用部署在 dev 或 test 阶段的 API 或函数，因为某些行为（IAM 权限、事件源映射、VPC 访问、服务配额）只会在 AWS 环境中体现出来。

考试要求您了解哪种工具适用于哪个层级，并且明白本地仿真无法测试 IAM 策略。

### 使用 SAM CLI 在本地测试

- `sam local invoke` 在模拟 Lambda 运行时的 Docker 容器中单次运行一个函数，可指定事件文件（`-e event.json`）和环境变量覆盖（`--env-vars env.json`）。
- `sam local generate-event` 为多种事件源创建示例事件，例如 `sam local generate-event s3 put` 或 `sam local generate-event apigateway aws-proxy`，您可以随后对其进行编辑。
- `sam local start-api` 运行一个本地 HTTP 服务器，像 API Gateway 一样将请求路由到您的函数，以便您使用 `curl` 或浏览器进行测试。对于解释型运行时，修改代码后无需重启服务器即可生效。
- `sam local start-lambda` 公开一个本地端点，SDK 或 AWS CLI 可以像调用 Lambda 服务一样调用它，非常适合自动化测试。
- `sam sync --watch` 在几秒内将代码更改推送到云端开发堆栈，是针对真实资源进行测试的快捷方式（仅限开发堆栈，切勿用于生产环境）。

当代码调用 AWS 时，本地运行会使用您配置文件中的凭证，因此函数可能会操作真实资源。请将本地测试指向开发资源。

### Lambda 版本

当您**发布版本**时，Lambda 会拍摄函数代码和配置的快照，并为其分配一个编号（1、2、3 等）。已发布的版本是不可变的。`$LATEST` 是可编辑、未发布的副本。版本拥有自己的 ARN（`arn:aws:lambda:region:account:function:orders:7`），因此调用版本 7 的客户端始终获得相同的代码。

### Lambda 别名

**别名**是指向某个版本的命名指针，例如 `dev`、`test` 和 `prod`，并拥有自己的 ARN（`arn:aws:lambda:region:account:function:orders:prod`）。事件源、API Gateway 集成和其他服务应调用别名，而不要调用 `$LATEST`。发布新版本意味着将别名更新到新版本；回滚意味着将别名指回旧版本。别名还可以配置**加权路由**：例如，将 90% 的调用发送到版本 7，将 10% 发送到版本 8。这是金丝雀部署的基础（将在 CI/CD 课程中介绍）。每个别名的权限是独立的：允许 API Gateway 调用 `orders:prod` 的资源策略并不允许它调用 `orders:dev`。

### API Gateway 阶段和阶段变量

REST API 的**部署**是 API 配置的快照，而**阶段**（`dev`、`test`、`prod`）是指向部署的命名引用，拥有自己的 URL、设置、日志记录、节流和缓存。**阶段变量**是附加到阶段的键值对，类似于 API 的环境变量。Lambda 集成可以在函数 ARN 中使用阶段变量，例如 `arn:aws:lambda:eu-west-1:111122223333:function:orders:${stageVariables.lambdaAlias}`，这样通过同一套 API 定义即可让 `dev` 阶段调用 `dev` 别名、`prod` 阶段调用 `prod` 别名。API Gateway 需要拥有调用每个对应别名的权限。

### 概念映射关系

| 环境关注点 | Lambda | API Gateway |
|---|---|---|
| 不可变快照 | 已发布版本 | 部署 |
| 按环境命名的指针 | 别名（`dev`、`prod`） | 阶段（`dev`、`prod`） |
| 按环境区分的设置 | 每个版本的环境变量 | 阶段变量、阶段设置 |
| 渐进式流量切换 | 加权别名 | 阶段上的金丝雀发布 |
| 回滚 | 将别名指回上一个版本 | 将阶段指回上一个部署 |

### 测试数据与模拟

API Gateway 可以返回**模拟集成（mock integration）**（无需任何后端即可返回响应），这在后端尚未就绪时对前端团队非常有用。对于数据，请为每个环境使用独立的表或存储桶（通过模板的 `Stage` 参数命名），并填充合成记录，切勿复制生产环境中的个人数据。

## 提升不可变版本而非让别名指向 $LATEST

开发人员在本地测试折扣更改：

```bash
sam build
sam local generate-event apigateway aws-proxy --method POST --path /orders \
  --body '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}' > events/create.json
sam local invoke CreateOrderFunction -e events/create.json --env-vars env.dev.json
```

`env.dev.json` 将函数指向开发表：

```json
{ "CreateOrderFunction": { "TABLE_NAME": "orders-dev", "STAGE": "dev" } }
```

然后在本地运行整个 API 进行快速手动测试：

```bash
sam local start-api --env-vars env.dev.json
curl -X POST http://127.0.0.1:3000/orders -d '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}'
```

单元测试会模拟 DynamoDB，因此可以在流水线中以毫秒级速度运行。代码合并后，流水线会部署并发布一个版本，然后移动别名：

```bash
aws lambda publish-version --function-name orders --description "discount fix"
# returns "Version": "8"
aws lambda update-alias --function-name orders --name dev --function-version 8
# after tests pass in dev and test:
aws lambda update-alias --function-name orders --name prod --function-version 8
```

在 API 端，`dev` 阶段配置了阶段变量 `lambdaAlias=dev`，`prod` 阶段配置了 `lambdaAlias=prod`。集成 URI 使用 `${stageVariables.lambdaAlias}`，团队为 API Gateway 授予调用每个别名的权限：

```bash
aws lambda add-permission --function-name "orders:prod" \
  --statement-id apigw-prod --action lambda:InvokeFunction \
  --principal apigateway.amazonaws.com \
  --source-arn "arn:aws:execute-api:eu-west-1:111122223333:a1b2c3d4e5/prod/POST/orders"
```

如果版本 8 在 prod 出现异常，执行 `update-alias --function-version 7` 即可在数秒内完成回滚，无需重新构建。

:::predict 为何生产 API Gateway 阶段应指向关联已发布版本的别名而不是 `$LATEST`？
已发布版本不可变，别名提供可预测路由和即时回滚，避免意外改动 `$LATEST`。
:::

:::warning 避免在发布验证期间直接编辑 $LATEST
- **将集成指向 `$LATEST`。** 任何部署都会直接改变生产行为。请使用别名。
- **指望本地测试发现 IAM 问题。** 本地运行使用的是您自己的凭证。请在已部署的 dev 阶段测试权限。
- **忘记为每个别名配置权限。** 当阶段变量指向一个无权调用的别名时，API Gateway 会返回 500 错误（“invalid permissions”）。
- **尝试编辑已发布版本。** 版本是不可变的。请修改 `$LATEST` 并发布新版本。
- **在 dev 中使用生产数据。** 请使用合成数据，并为每个阶段隔离资源。
- **重新部署了 API 却未更新阶段。** REST API 的更改只有在为阶段创建新部署后才会生效。
:::

:::exam-lens 区分不可变 Lambda 版本与可变别名
- 为本地测试函数（`sam local invoke`）或 API（`sam local start-api`）选择正确的 SAM CLI 命令，并了解如何生成事件。
- 解释 Lambda 版本与别名的区别，并利用别名进行环境隔离和回滚。
- 使用 API Gateway 阶段和阶段变量将每个阶段路由到对应的 Lambda 别名。
- 了解何时使用模拟（单元测试、API 模拟集成），以及何时需要已部署的测试环境。
- 识别加权别名作为用部分流量测试新版本的方法。

核心要点：

- 分层测试：先用模拟做单元测试，再用 SAM CLI 本地运行，最后在已部署的 dev 和 test 阶段测试。
- `sam local invoke`、`generate-event`、`start-api` 和 `start-lambda` 覆盖本地测试场景。
- Lambda 版本是不可变的快照；别名是指向一个或两个版本的可移动指针，并具有独立的权限范围。
- API Gateway 阶段指向部署，阶段变量使同一套 API 能够按阶段调用不同的别名。
- 升级发布和回滚只需更新别名和阶段，无需重新构建。
:::
