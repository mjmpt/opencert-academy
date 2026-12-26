---
id: aip-l-2.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.1
lang: zh-hans
title: 通过 Amazon Bedrock Agents、操作组与用户输入编排任务
summary: 理解 Amazon Bedrock Agents 的构建时架构、运行时预处理与编排循环、知识库集成、控制权返回以及用户输入收集。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
  title: Automate tasks in your application using AI agents
  checked: 2026-12-06
  expect:
  - Amazon Bedrock Agents Classic
  - At least one action group
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-how.html
  title: How Amazon Bedrock Agents works
  checked: 2026-12-06
  expect:
  - OpenAPI schema
  - returns control
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-action-create.html
  title: Use action groups to define actions for your agent to perform
  checked: 2026-12-06
  expect:
  - Define actions in the action group
  - Handle fulfillment of the action
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-user-input.html
  title: Configure agent to request information from user to increase accuracy of function prediction
  checked: 2026-12-06
  expect:
  - request more information
  - builtin ActionGroup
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
一家酒店集团维护着一个现有的 Amazon Bedrock Agents Classic 助手，允许客人创建、查询和取消酒店预订，并根据内部运营手册回答政策问题。在 QA 测试期间，工程师遇到了两个严重问题。第一，当客人要求订房却没有提供入住日期时，基础模型会自行编造一个默认日期，并仍然触发预订 API。第二，安全团队禁止授予代理的 Lambda 执行角色对受监管的支付微服务进行直接写入访问，这意味着调用方的 Web 后端必须在审核参数后自行执行最终的 API 调用。您需要解释代理的构建时与运行时架构如何运作，借助用户输入收集来阻止参数幻觉，并针对受限的支付操作使用控制权返回。
:::

## 核心知识

### Amazon Bedrock Agents Classic 的可用性与核心架构

首先注意文档中说明的当前服务可用性：您已无法注册使用 Amazon Bedrock Agents（现称为 **Amazon Bedrock Agents Classic**），但现有用户仍可继续使用。对于新的、以代码定义的代理，AWS 建议使用 Amazon Bedrock AgentCore 上的 Strands Agents SDK。了解 Agents Classic 的运作方式，对于维护现有部署以及理解 Bedrock 的托管式编排模型仍然至关重要。

Amazon Bedrock Agents 通过协调基础模型（FM）、知识库、企业 API 与用户对话，来自动化多步骤任务。它分为两组 API：用于定义并准备代理的**构建时 API 操作**，以及用于执行任务的运行时 API 操作（`InvokeAgent`）。

在构建时，代理会组合以下内容：

- **基础模型。** 用于解释用户输入、生成推理依据、选择操作并撰写回复。
- **指令。** 用纯文本编写的规则，定义代理应当做什么。
- **操作组或知识库（至少需要一个）。** 操作组定义可执行的任务；关联的知识库提供私有数据，用于检索增强式回复和编排上下文。
- **提示词模板。** 四个默认的基础提示词模板分别控制预处理、编排、知识库回复生成和后处理。您可以自定义这些高级提示词模板（甚至添加少样本示例或 Lambda 输出解析器），也可以在排查问题时禁用可选步骤。

完成配置后，您需要**准备**代理，将其指令、架构、知识库和安全设置打包，以便使用 `TSTALIASID` 测试别名进行测试。在生产环境中，您需要发布一个版本，并将**别名**指向该版本，使应用程序可以调用稳定的端点。

### 操作组：架构、Lambda 履行与控制权返回

**操作组**定义代理可以执行的操作，例如包含 `CreateBooking`、`GetBooking` 和 `CancelBooking` 的 `BookHotel` 组。构建操作组涉及两个决策：如何定义参数，以及如何处理履行。

要定义代理必须从用户处收集的参数，请为每个操作组在两种架构格式中选择一种：

- **OpenAPI 架构。** 定义代理可调用的 REST 风格 API 操作、路径和必填参数。
- **函数详细信息架构。** 直接定义函数名称和参数，无需完整的 OpenAPI 文档，适用于参数将用于进一步编排或自定义应用程序处理的场景。

在编排过程中，代理识别出操作及其参数后，要处理履行，可以在两种执行模式中选择：

| 履行选项 | 执行位置 | 适用场景 |
|---|---|---|
| AWS Lambda 执行器 | 托管的 Lambda 函数接收 API 操作和参数，并返回 API 或函数输出 | 自动化的后端集成，代理的服务角色可以直接调用 Lambda |
| 控制权返回 | 代理在 `InvokeAgent` 响应中返回已识别的操作和参数 | 受监管的调用、客户端状态更新，或必须由调用方应用程序授权或执行操作的工作流 |

控制权返回能够干净地解决酒店集团的支付限制：代理仍然通过编排提取并验证参数，然后将控制权交还给 Web 后端，而不是直接调用 Lambda 函数。

### 运行时编排循环与追踪

调用 **`InvokeAgent`** 会启动运行时流程，并自动在会话存储中跨轮次保留对话历史：

1. **预处理。** 使用预处理提示词模板对用户输入进行上下文化、分类，并可选地进行验证。
2. **编排循环。** 从提示词存储中获取增强后的提示词，从会话存储中获取对话历史，然后调用基础模型生成解释下一步操作的**推理依据**。基础模型会预测是否调用某个操作组中的操作、查询关联的知识库（知识库回复生成），或在缺少必填参数时重新向用户提问。调用操作或查询知识库会产生一个**观察结果**，它会增强下一轮基础模型迭代的基础提示词。该循环反复进行，直到代理给出最终答案或需要用户提供更多输入。
3. **后处理。** 格式化返回给用户的最终回复。该步骤默认关闭，当需要严格的最终格式时可以启用或自定义。

若要调试意外的操作选择，请在运行时启用**追踪**。追踪会展示代理逐步的推理依据、预测的操作、知识库查询、观察结果、发送给基础模型的完整提示词，以及原始的基础模型和 API 响应。

### 借助用户输入防止参数幻觉

默认情况下，当用户省略操作组或 API 架构中定义的参数时，代理可能会替换默认值，或允许基础模型对参数值进行幻觉式编造，以完成请求。这会导致不准确的函数预测和无效的 API 调用。

若要阻止模型猜测缺失的字段，请在控制台中、通过 API 或借助 AWS SDK 启用**用户输入**。用户输入以**内置 ActionGroup** 的形式实现，您可以将其添加到代理中。启用后，代理会在编排过程中检测缺失的必填参数，并在调用操作组 Lambda 或返回控制权之前要求用户提供这些参数。

## 实践运作方式

为了配置场景中提到的 `BookHotel` 操作组，团队定义了一个 OpenAPI 3.0 架构，用于描述 `CreateBooking`、`GetBooking` 和 `CancelBooking`，其中包含明确的参数说明以及 `required` 标志，使编排模型知道哪些字段必须在履行前（由 Lambda 执行或通过控制权返回）从客人处收集。

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "BookHotel API",
    "version": "1.0.0",
    "description": "Action group operations for hotel reservations."
  },
  "paths": {
    "/CreateBooking": {
      "post": {
        "summary": "CreateBooking",
        "description": "Helps users book a hotel room after collecting check-in date and guest name.",
        "operationId": "CreateBooking",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["guestName", "checkInDate", "nights"],
                "properties": {
                  "guestName": {
                    "type": "string",
                    "description": "Full name of the guest"
                  },
                  "checkInDate": {
                    "type": "string",
                    "description": "Check-in date in YYYY-MM-DD format"
                  },
                  "nights": {
                    "type": "integer",
                    "description": "Number of nights for the stay"
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Booking confirmation returned"
          }
        }
      }
    },
    "/GetBooking": {
      "get": {
        "summary": "GetBooking",
        "description": "Helps users get information about a hotel they booked.",
        "operationId": "GetBooking",
        "parameters": [
          {
            "name": "bookingId",
            "in": "query",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Booking details returned"
          }
        }
      }
    },
    "/CancelBooking": {
      "post": {
        "summary": "CancelBooking",
        "description": "Helps users cancel a booking.",
        "operationId": "CancelBooking",
        "parameters": [
          {
            "name": "bookingId",
            "in": "query",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Booking cancellation status"
          }
        }
      }
    }
  }
}
```

接下来，团队附加内置的用户输入 `ActionGroup`，使缺失的 `checkInDate` 或 `nights` 值会触发向用户提出的澄清问题，而不是由模型猜测；关联取消规则所在的政策知识库；准备代理；然后使用 `TSTALIASID` 并开启追踪来验证编排推理依据和观察结果，之后再发布生产版本和别名。

:::predict 酒店客人请求预订，但未提供入住日期；付款 API 必须在授权后由 Web 后端调用，而智能体跟踪记录显示日期是猜出来的。团队应做什么调整？
在操作架构中将入住日期标为必填，启用内置的 User input 操作组，并将付款操作配置为返回控制权。必填字段让编排流程有明确条件可检查。User input 会要求客人补充缺失日期，避免模型自行编造。返回控制权会将已识别的操作及其参数交给 Web 后端，由应用根据自身策略授权并执行付款调用。使用启用跟踪的 `TSTALIASID` 测试已准备好的智能体，确认缺失日期会触发提问，且后端审核前不会调用任何付款操作。然后发布获批版本，并将生产别名指向该版本。
:::

:::warning 常见误区
- **在具有必填参数的操作组上保持用户输入关闭。** 如果没有内置的用户输入操作组，基础模型可能会假定默认值，或对缺失的参数值进行幻觉式编造，以完成 API 调用。
- **修改架构或指令后忘记准备代理。** 构建时的更改在您准备代理以打包更新后的配置之前，不会在运行时测试中生效。
- **假定后处理会自动运行。** 后处理默认关闭；只有在需要额外的格式化步骤时，才启用或自定义其基础提示词模板。
- **排查问题时跳过运行时追踪。** 猜测代理为何选择了错误的操作会浪费时间；启用追踪可以在每一步展示确切的推理依据、完整的基础模型提示词、知识库查询和观察结果。
- **假定新的 AWS 账户可以接入 Agents Classic。** Amazon Bedrock Agents Classic 已停止注册；新的以代码定义的代理应使用 Amazon Bedrock AgentCore 上的 Strands Agents SDK。
:::

:::exam-lens 考试重点
- 了解由 `InvokeAgent` 触发的三个运行时阶段（预处理、产生推理依据和观察结果的迭代编排，以及默认关闭的可选后处理）。
- 区分两种操作组架构选择（OpenAPI 架构与函数详细信息架构），以及两种履行选择（Lambda 函数执行与 `InvokeAgent` 响应中的控制权返回）。
- 记住内置的用户输入 `ActionGroup` 如何通过在缺少必填字段时提示用户，来防止基础模型的参数幻觉。
- 了解构建时工作流程：配置基础模型、指令、至少一个操作组或知识库，可选地自定义四个基础提示词模板，准备代理，在 `TSTALIASID` 上带追踪进行测试，并通过版本和别名进行部署。
:::

## 总结

- Amazon Bedrock Agents Classic 在构建时配置和 `InvokeAgent` 运行时执行中，编排基础模型、操作组、知识库和对话历史。
- 操作组通过 OpenAPI 或函数详细信息架构定义所需的用户参数，并通过 Lambda 函数或控制权返回来履行操作。
- 在编排过程中，基础模型生成推理依据、调用操作或查询知识库，并将观察结果反馈到提示循环中，直至完成。
- 启用内置的用户输入 `ActionGroup` 可以通过向用户询问缺失的输入来防止参数幻觉。
- 运行时追踪会展示提示词、推理依据、API 响应和知识库结果，而 `TSTALIASID`、版本和别名则将测试流量与生产流量分开。
