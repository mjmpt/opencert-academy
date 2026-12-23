---
id: dva3-l-1.1e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: zh-hans
title: 使用 Amazon API Gateway 构建 API
summary: REST API 与 HTTP API 对比、Lambda 代理集成、请求验证、映射与状态码覆盖、限流、使用计划以及 CORS。
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
  title: Choose between REST APIs and HTTP APIs (Amazon API Gateway)
  checked: 2026-12-13
  expect:
  - http api
  - rest api
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-proxy-integrations.html
  title: Lambda proxy integrations in API Gateway
  checked: 2026-12-13
  expect:
  - statuscode
  - body
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-method-request-validation.html
  title: Request validation for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - validat
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html
  title: Usage plans and API keys for REST APIs
  checked: 2026-12-13
  expect:
  - usage plan
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/how-to-cors.html
  title: CORS for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cors
---

:::brief 公网 REST API 需要限制滥用调用并验证令牌
一个移动应用团队需要一个用于商品和订单的公开 API。第一版直接返回后端返回的任何内容，结果第一周就暴露了三个问题：格式错误的 JSON 请求体导致 Lambda 函数崩溃；某个合作伙伴的请求淹没了 API 并拖慢了所有用户；Web 前端由于 CORS 错误无法从浏览器调用该 API。您负责 API 层，必须在不大改后端的情况下解决这三个问题。
:::

## 配置 API Gateway 集成、阶段、限流与认证

### API Gateway 的作用

Amazon API Gateway 是面向 API 的托管统一入口。它接收 HTTPS 请求，对其进行身份验证和限流、验证和转换，然后转发到后端：Lambda 函数、HTTP 终端节点、其他 AWS 服务，或通过私有集成转发到 VPC 资源。它会自动为您扩展，您无需管理服务器。

API Gateway 提供多种 API 类型：

| 类型 | 说明 |
|---|---|
| **REST API** | 功能最全面：请求验证、请求与响应映射模板、API 密钥与使用计划、资源策略、缓存、金丝雀发布、AWS WAF、私有 API |
| **HTTP API** | 更简单且更便宜，延迟更低，内置 JWT 授权方与 CORS，功能较少 |
| **WebSocket API** | 双向通信，适用于聊天室与实时仪表板 |

考试侧重于 REST API，因为其特性更丰富，但您也必须知道：当您只需要一个面向 Lambda 或 HTTP 的快速代理并支持 JWT 授权，且不需要使用计划、缓存或请求验证时，HTTP API 是正确的选择。

### 资源、方法与集成

REST API 是由**资源（Resources）**（`/orders`、`/orders/{id}`）及其下的**方法（Methods）**（`GET`、`POST`）组成的树形结构。每个方法都包含**方法请求**（客户端发送的内容）、**集成请求**（发送给后端的内容）、**集成响应**以及**方法响应**（客户端收到的内容）。

集成类型包括：

- **Lambda 代理（`AWS_PROXY`）**：将整个请求作为事件传递给函数（请求头、路径、查询字符串、请求体）。函数必须返回一个包含 `statusCode`、`headers` 和 `body`（字符串类型）的 JSON 对象。这是最简单且最常见的方式。由于函数自行构造完整响应，API Gateway 几乎不做转换。
- **Lambda 自定义（非代理）**：您可以定义映射模板，使用 Velocity 模板语言（VTL）调整请求和响应的格式。
- **HTTP 代理与 HTTP 自定义**：用于接入现有的 Web 后端。
- **AWS 服务集成**：直接调用 AWS API，例如在 DynamoDB 中写入项目或发送 SQS 消息，中间无需经过 Lambda 函数。
- **Mock**：由 API Gateway 直接作答，适用于早期前端联调和测试。

### 请求验证

REST API 可以在调用后端**之前**检查请求。您可以为请求体定义一个**模型（Model）**（JSON Schema），并标记必填的查询字符串或请求头。请求验证器会以 `400 Bad Request` 拒绝无效请求，您的 Lambda 根本不会被调用，从而节省成本并避免格式错误的输入。您可以在每个方法上启用“验证请求体”和“验证查询字符串参数和标头”。

### 转换与状态码

在非代理集成中，**映射模板（Mapping templates）**可以改变请求或响应的结构：重命名字段、从上下文添加值或扁平化 JSON。**网关响应（Gateway responses）**用于自定义 API Gateway 自身生成的错误响应（例如缺少密钥时返回 `403`，限流时返回 `429`，集成超时时返回 `504`）。在集成响应中，您可以将后端结果或错误映射到特定的 HTTP 状态码，这正是覆盖状态码的方法（例如将携带有错误信息的后端 `200` 响应转为 `404`）。而在 Lambda 代理集成中，函数直接在其返回对象中设置状态码。

### 限流、API 密钥与使用计划

API Gateway 在多个层级执行限流：按区域的账号级别（配额页面列出每秒 10,000 个请求加上基于令牌桶算法的突发容量）、按阶段或按方法设置，以及通过**使用计划（Usage plan）**按客户端限流。使用计划定义了限流（速率与突发量）和配额（每天、每周或每月的请求数），并将其绑定到 **API 密钥（API keys）**。API 密钥用于识别和计量客户端，它们**不是**用于身份验证的安全机制。身份验证请使用 IAM、Cognito 或 Lambda 授权方（参见安全相关课程）。超出限制的客户端会收到 `429 Too Many Requests`。

### CORS

除非 API 明确允许，否则浏览器会阻止网页调用不同源的 API。这就是 **CORS（跨源资源共享）**。对于包含自定义请求头或 JSON 内容类型的调用，浏览器会先发送一个 `OPTIONS` **预检（Preflight）**请求。API 必须返回 `Access-Control-Allow-Origin`、`Access-Control-Allow-Methods` 和 `Access-Control-Allow-Headers` 响应头。在 API Gateway 中，您在资源上启用 CORS 时，它会为 REST API 添加一个 `OPTIONS` 方法（Mock 集成）。而在使用 Lambda 代理集成时，**实际**响应（`GET`、`POST`）中也必须包含 `Access-Control-Allow-Origin` 响应头，因为代理集成不会自动添加它。HTTP API 则提供了专门的 CORS 配置项来统一处理。

**忘记重新部署。** 对 REST API 的更改只有在创建指向某个阶段的**部署（Deployment）**后才会生效。

```oca-walkthrough
{
  "id": "dva3-l-1-1e-apigw-lifecycle",
  "mode": "flow",
  "platform": "Amazon API Gateway",
  "title": "在 API Gateway REST API 中跟踪 POST /orders 请求",
  "caption": "此 REST API 使用 JWT 授权方、请求验证和 Lambda 集成。",
  "trademark": "基于 AWS 官方文档的示意图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "nodes": [
    {
      "id": "client",
      "label": "Client",
      "sub": "HTTPS 请求"
    },
    {
      "id": "auth",
      "label": "Authorizer",
      "sub": "JWT / orders.write"
    },
    {
      "id": "throttle",
      "label": "Stage & Throttle",
      "sub": "速率与突发上限"
    },
    {
      "id": "backend",
      "label": "Integration",
      "sub": "Lambda 或 HTTP"
    }
  ],
  "steps": [
    {
      "label": "1. 接收 HTTPS 请求",
      "note": "API Gateway 终止 TLS 并匹配配置的路由与方法。",
      "activeNodes": [
        "client"
      ]
    },
    {
      "label": "2. 评估授权",
      "note": "对于 POST /orders，JWT 授权方会校验令牌。过期令牌会收到 401，有效令牌如果缺少必需的 orders.write 作用域则会收到 403。",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "3. 执行限流与校验",
      "note": "启用请求校验后，无效的请求正文可能收到 400。超过限流目标的请求可能收到 429。这两类失败都发生在调用 Lambda 集成之前。",
      "activeNodes": [
        "throttle"
      ]
    },
    {
      "label": "4. 调用后端集成",
      "note": "获准请求调用目标 Lambda 或 HTTP 端点并返回映射响应。",
      "activeNodes": [
        "backend"
      ]
    }
  ]
}
```

## 规范映射后端错误、CORS 头与请求校验

一个返回正确状态码和 CORS 响应头的 Lambda 代理处理程序：

```python
import json

def handler(event, context):
    try:
        body = json.loads(event.get("body") or "{}")
        order_id = save_order(body)           # your business code
        status, payload = 201, {"orderId": order_id}
    except KeyError as e:
        status, payload = 400, {"error": f"missing field {e}"}
    return {
        "statusCode": status,
        "headers": {
            "Content-Type": "application/json",
            "Access-Control-Allow-Origin": "https://shop.example.com",
        },
        "body": json.dumps(payload),     # body must be a string
    }
```

如果返回对象中缺少 `statusCode`，或者 `body` 是字典而不是字符串，API Gateway 会返回 `502 Bad Gateway`（“malformed Lambda proxy response”）。这是考试中的经典故障现象。

定义请求体模型并启用验证（OpenAPI 扩展片段，SAM 和 CloudFormation 均支持）：

```yaml
x-amazon-apigateway-request-validators:
  all:
    validateRequestBody: true
    validateRequestParameters: true
x-amazon-apigateway-request-validator: all
components:
  schemas:
    NewOrder:
      type: object
      required: [sku, quantity]
      properties:
        sku:      {type: string}
        quantity: {type: integer, minimum: 1}
```

使用 AWS CLI v2 通过使用计划对刷流量的合作伙伴进行限流：

```bash
aws apigateway create-usage-plan --name partner-a \
  --throttle burstLimit=50,rateLimit=20 \
  --quota limit=100000,period=MONTH \
  --api-stages apiId=a1b2c3d4e5,stage=prod

aws apigateway create-api-key --name partner-a-key --enabled
aws apigateway create-usage-plan-key --usage-plan-id "$PLAN_ID" \
  --key-id "$KEY_ID" --key-type API_KEY
```

必须在方法上启用“API key required”，客户端则在 `x-api-key` 请求头中发送密钥。完成这些修改后：格式错误的请求体会在网关层被拦截并返回 `400`，合作伙伴超出计划配额时会收到 `429`，浏览器的预检请求也会顺利通过。

当后端只是写入一张表时，**AWS 服务集成**可以省去 Lambda 函数：集成请求将 JSON 请求体映射到 DynamoDB `PutItem` 调用，API Gateway 代入允许执行 `dynamodb:PutItem` 的角色。组件更少意味着更低的延迟与成本，代价是 VTL 模板测试起来相对困难。

:::predict 如果 API Gateway 在调用 Lambda 之前就返回 403 或 401，应先排查哪里？
在排查 Lambda 函数代码前，先检查 API Gateway 授权器、资源策略、使用计划密钥或 IAM 权限。
:::

:::warning 避免在缺乏显式鉴权的情况下暴露后端 Lambda
- **返回错误的代理响应格式。** 缺少 `statusCode` 或 `body` 不是字符串都会导致 `502`。务必返回 `json.dumps(payload)`。
- **只在 `OPTIONS` 上配置 CORS。** 如果您的函数不返回 `Access-Control-Allow-Origin`，浏览器仍会拦截真实请求的响应。
- **把 API 密钥当作身份验证。** 任何人都可以复制密钥。请结合 IAM、Cognito 或 Lambda 授权方使用。
- **只在 Lambda 内部做验证。** 您仍需为每次无效调用付费。请在网关层完成验证。
- **忽略网关超时时间。** 集成存在最大超时限制。耗时较长的任务应返回 `202 Accepted` 并转为异步处理（队列、Step Functions）。
- **当 HTTP API 已足够时却选了 REST API**，或者反过来选错：您无法向 HTTP API 添加使用计划或请求验证。
:::

:::exam-lens 区分 REST API 与 HTTP API 及授权器行为
- 根据所需特性在 REST、HTTP 或 WebSocket API 之间做出选择。
- 掌握 Lambda 代理响应格式，以及格式错误时返回 `502` 的症状。
- 使用带模型的请求验证在网关层拦截无效输入，并使用映射模板或集成响应转换数据及覆盖状态码。
- 使用使用计划、API 密钥和限流保护后端，并明确 API 密钥不用于身份验证。
- 通过在预检和实际响应上都返回正确的响应头来修复 CORS 错误。

核心要点：

- API Gateway 为后端提供统一的身份验证、限流、验证和转换入口。
- REST API 功能最丰富，HTTP API 更便宜且更简单。
- Lambda 代理集成传递原始请求，并要求返回 `statusCode`、`headers` 和字符串类型的 `body`。
- 模型和验证器可在后端运行前返回 `400`。
- 使用计划通过 API 密钥计量并限流客户端，但 API 密钥不承担身份验证作用。
- CORS 需要在预检响应和实际响应中都包含正确的响应头。
:::
