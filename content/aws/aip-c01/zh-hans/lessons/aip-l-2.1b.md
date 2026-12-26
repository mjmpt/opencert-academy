---
id: aip-l-2.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.1
lang: zh-hans
title: 工具使用、多代理协作与 Amazon Bedrock AgentCore
summary: 借助 Converse API 工具调用、监督者与协作者代理、跨会话记忆以及 Amazon Bedrock AgentCore，在 AWS 上设计代理式工作流。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
  title: Use a tool to complete an Amazon Bedrock model response
  checked: 2026-12-06
  expect:
  - Client-side tool use
  - Server-side tool use
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use-client-side.html
  title: Client-side tool use
  checked: 2026-12-06
  expect:
  - accept a toolConfig field
  - corresponding toolResult block
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Use multi-agent collaboration with Amazon Bedrock Agents
  checked: 2026-12-06
  expect:
  - hierarchical collaboration model
  - collaborator agent
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-memory.html
  title: Retain conversational context across multiple sessions using memory
  checked: 2026-12-06
  expect:
  - unique memory identifier
  - Memory summarization
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-12-06
  expect:
  - AgentCore Runtime
  - isolated microVM
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: 'Amazon Bedrock AgentCore Gateway: A secure AI gateway for agents, tools, and models'
  checked: 2026-12-06
  expect:
  - Semantic Tool Selection
  - Secure Credential Exchange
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
一个平台团队正在构建一个内部助手，用于查询 IT 服务工单、查阅人力资源政策，并触发审批流程。他们的第一版原型把几十个 API 架构塞进了同一个系统提示词，并把用户凭据直接传入应用代码。员工抱怨该助手会忘记昨天对话的上下文，在众多工具中选错工具，或者在等待按顺序执行的后端调用时超时。在投入生产之前，首席架构师必须决定：何时直接实现 Converse API 工具调用；何时将职责拆分给具有持久记忆的监督者与协作者代理；以及何时采用 Amazon Bedrock AgentCore，并通过 AgentCore Gateway 使用 Model Context Protocol（MCP）工具。
:::

## 核心知识

### 工具使用模式与 Converse API 循环

在 Amazon Bedrock 中，基础模型从不会自行调用外部系统。当您发送用户消息时，需要同时提供可能有助于回答该请求的工具定义。模型会判断是否需要某个工具，并返回一个结构化请求，而不是自行执行该操作。根据 API 和模型系列的不同，Amazon Bedrock 支持三种工具使用模式：

- **客户端工具使用。** 可用于 Responses、Chat Completions、Converse 和 InvokeModel API。您的应用程序代码在本地执行工具，或调用外部 API、数据库或 AWS Lambda 函数，然后将结果返回给模型以生成最终答案。
- **服务端工具使用。** 目前可用于 Responses API（并在 `bedrock-mantle` 端点上记载，用于服务端和预配置工具）。您需要注册一个 AWS Lambda 函数或 AgentCore Gateway，Amazon Bedrock 会代表模型调用该工具，无需在应用程序中编写自定义编排循环。
- **Anthropic Claude 工具使用。** 使用 Anthropic 定义的工具类型（`computer_*`、`bash_*`、`text_editor_*` 和 `memory_*`），采用 `bedrock-runtime` 或 `bedrock-mantle` 上的 Anthropic Messages API 格式，用于计算机使用、代码执行、文件编辑、持久记忆或细粒度工具流式传输。

请注意，当您需要经过验证的 JSON 结果时，结构化输出可以与工具使用结合使用。

使用 `Converse` API 时，您通过 `toolConfig` 传入工具架构，其中包含一个 `toolSpec` 定义列表，每个定义都包含 `name`、`description` 和 `inputSchema`（其中包含一个 `json` 架构对象）。可选的 `toolChoice` 字段用于控制模型是否必须选择某个工具：`auto`（默认值，所有支持工具的模型都支持）、`any`（强制至少调用一个工具）或 `tool`（强制调用指定的命名工具）。并非所有模型都支持 `any` 或 `tool`，发送不受支持的 `toolChoice` 设置会失败并返回 `ValidationException`，而不会退回到 `auto`。

流式支持与工具使用支持也是相互独立的。虽然大多数支持工具的模型都接受 `ConverseStream` 上的 `toolConfig`，但有几个模型只接受非流式的 `Converse` 操作上的工具，并会拒绝包含 `toolConfig` 的流式请求。已记载的示例包括 Llama 3.1（8B、70B）、Llama 3.3 70B、Llama 4 Scout 和 Maverick 17B Instruct、Mistral Large 1 和 2、Pixtral Large，以及 Writer Palmyra X4 和 X5。

当模型请求调用工具时，`stopReason` 等于 `tool_use`，且 `output.message.content` 包含一个或多个 `toolUse` 块，其中带有 `name`、`toolUseId` 和 `input`。您的应用程序运行该工具，并发送一条 `user` 角色消息，其中包含一个 `toolResult` 块，该块带有匹配的 `toolUseId`、`content`（格式为 `json` 或 `text`），以及在执行失败时可选的 `"status": "error"` 字段。为满足合规要求，请检查 `toolUseId` 的生成方式：Amazon Bedrock 生成以 `tooluse_` 开头、后跟 22 个字符的标识符（对于 `toolConfig` 工具是随机生成的，对于服务端和 MCP 工具则是确定性生成的），而某些模型提供商会直接传递其自身的标识符，该标识符不带 `tooluse_` 前缀，并且可能包含源自您请求的文本，例如工具名称。

### Amazon Bedrock Agents 中的多代理协作

首先注意 AWS 文档中说明的服务可用性：Amazon Bedrock Agents（现称 Amazon Bedrock Agents Classic）已停止接受新注册，但现有用户仍可继续运行。对于使用 Strands Agents SDK 等框架构建的新的以代码定义的代理，AWS 建议使用 Amazon Bedrock AgentCore。

在维护或设计 Amazon Bedrock Agents 多代理协作时，您需要将专业代理组织成一个**分层协作模型**。您需要指定一个代理作为**监督者代理**，并将一个或多个**协作者代理**与其关联。在启用多代理协作并附加协作者之前，您必须先保存监督者代理。

团队中的每个代理都保留 Amazon Bedrock Agents 的全部功能，包括其自身的工具、操作组、知识库和护栏（在课程 `aip-l-2.1` 中单独介绍）。同步调用时，监督者会读取描述每位成员角色的自然语言指令，在团队范围内进行规划，在合适的情况下并行地将子任务分派给协作者代理，并将后续请求路由给正确的专业代理。自然语言指令中清晰且互不重叠的职责边界至关重要，可以避免监督者将请求发送给错误的协作者。

### 跨会话代理记忆

默认情况下，Amazon Bedrock 代理仅在单个 `sessionId` 内保留对话上下文。启用记忆后，代理可以跨多个会话保留上下文，并在 1 至 365 天的可配置保留期内回忆过去的操作和行为。

当以下两种情况之一发生时，会话会绑定到一个**唯一记忆标识符**（`memoryId`）：您使用活动的 `sessionId` 调用代理，并将 `endSession` 设置为 `true`；或者配置的 `idleSessionTimeout` 到期。在多用户应用程序中，请为每个用户传递一致的 `memoryId`，以便代理在后续交互中存储并加载该用户之前的会话摘要。

会话关闭后，**记忆摘要**会异步运行，它通过调用基础模型并附带精简对话的指导原则来完成。您可以覆盖默认提示词模板或提供自定义解析器，并启用日志投递，以检查由自定义模板或解析器导致的异步摘要失败。您可以随时查看已存储的会话摘要，或清除记忆中的所有会话。

### Amazon Bedrock AgentCore 运行时与模块化服务

**Amazon Bedrock AgentCore** 是一个完全托管、无服务器的代理平台，按消耗量计费，没有预付费用或最低费用。与绑定于单一编排模式的托管控制台代理不同，AgentCore 可与任何开源框架（包括 Strands Agents、LangGraph、CrewAI、LlamaIndex、Google ADK 和 OpenAI Agents SDK）配合使用，也可与 Amazon Bedrock 内外的任何基础模型配合使用（包括 Amazon Nova、Anthropic Claude、Meta Llama、Mistral、OpenAI 和 Google Gemini）。

AgentCore 提供了可以单独或组合采用的模块化服务：

- **AgentCore Runtime。** 专为动态代理和工具构建的无服务器运行时，为实时交互提供快速冷启动，为异步代理提供延长的执行时间，提供真正的会话隔离，内置身份管理，并支持 MCP 和代理到代理（A2A）协议。
- **AgentCore Harness。** 一个托管的代理循环，通过一次 API 调用即可启动，并内联指定模型、系统提示词和工具。每个会话都运行在一个**隔离的 microVM** 中，具备文件系统和 Shell 访问权限，或运行在自定义容器镜像中。
- **AgentCore Memory。** 同时支持短期多轮上下文和长期跨会话记忆，该记忆可在 LangGraph、LangChain、Strands 和 LlamaIndex 等框架的代理之间共享。
- **AgentCore Identity。** 与现有身份提供商（如 Amazon Cognito、Okta、Microsoft Azure Entra ID 和 Auth0）集成，无需强制迁移用户。
- **AgentCore Code Interpreter 与 Browser。** 提供隔离的 Python、JavaScript 或 TypeScript 执行沙箱，以及面向 Playwright 和 BrowserUse 等框架的托管云浏览器。
- **AgentCore Policy、Registry、Evaluations、Optimization 与 Observability。** Policy 使用自然语言或兼容 Cedar 的 Dogwood 语言拦截 Gateway 工具调用；Registry 通过混合搜索对已批准的代理、技能和 MCP 服务器进行编目；Evaluations 为追踪和跨度打分；Optimization 推荐提示词和工具描述的改进，并通过 Gateway 的 A/B 流量拆分进行验证；Observability 将 OpenTelemetry 数据发送到 CloudWatch（在课程 `aip-l-4.3b` 中介绍）。

### Amazon Bedrock AgentCore Gateway 与 MCP 工具

**Amazon Bedrock AgentCore Gateway** 作为代理流量的单一安全 AI 网关，通过一个统一端点将代理与工具、其他代理（包括 A2A HTTP 直通目标）以及多个 LLM 提供商连接起来。它可以将 OpenAPI 规范、Smithy 模型和 AWS Lambda 函数转换为 Model Context Protocol（MCP）工具，连接现有的 MCP 服务器，并为 Salesforce、Slack、Jira、Asana 和 Zendesk 等工具提供一键集成。

有两项 Gateway 功能直接关系到企业规模和安全性。第一，**语义工具选择**允许代理利用任务上下文，在数千个已注册工具中进行搜索，仅将相关工具定义注入提示词，从而降低令牌数量和延迟。第二，**Security Guard** 和**安全凭据交换**同时处理入站 OAuth 授权（验证代理或调用方身份）和出站身份验证（为下游第三方 API 刷新令牌并注入凭据），使敏感凭据永远不会出现在模型提示词中。

## 实践运作方式

对于直接控制 Bedrock 模型应用程序的场景，以下 Python `boto3` 示例实现了客户端 Converse API 工具循环。它在 `toolConfig` 中定义了一个工具，处理 `stopReason == "tool_use"`，在 `toolResult` 块中返回结构化 JSON 或带有匹配 `toolUseId` 的错误状态，并能妥善处理不受支持的 `toolChoice` 错误。

```python
import json
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"


def lookup_ticket(ticket_id: str) -> dict:
    tickets = {
        "INC-1042": {"status": "Open", "owner": "NetworkOps"},
        "INC-1088": {"status": "Resolved", "owner": "IAMTeam"},
    }
    if ticket_id not in tickets:
        raise KeyError(f"Ticket {ticket_id} not found")
    return tickets[ticket_id]


def run_tool_conversation(user_prompt: str) -> str:
    client = boto3.client("bedrock-runtime", region_name="us-east-1")
    tool_config = {
        "tools": [
            {
                "toolSpec": {
                    "name": "lookup_ticket",
                    "description": "Look up IT incident status by ticket ID.",
                    "inputSchema": {
                        "json": {
                            "type": "object",
                            "properties": {
                                "ticket_id": {
                                    "type": "string",
                                    "description": "Ticket identifier such as INC-1042",
                                }
                            },
                            "required": ["ticket_id"],
                        }
                    },
                }
            }
        ],
        "toolChoice": {"auto": {}},
    }

    messages = [{"role": "user", "content": [{"text": user_prompt}]}]
    response = client.converse(
        modelId=MODEL_ID,
        messages=messages,
        toolConfig=tool_config,
    )
    output_message = response["output"]["message"]
    messages.append(output_message)

    if response["stopReason"] == "tool_use":
        tool_results = []
        for block in output_message["content"]:
            if "toolUse" in block:
                tool = block["toolUse"]
                try:
                    data = lookup_ticket(tool["input"]["ticket_id"])
                    result_payload = {
                        "toolUseId": tool["toolUseId"],
                        "content": [{"json": data}],
                    }
                except KeyError as err:
                    result_payload = {
                        "toolUseId": tool["toolUseId"],
                        "content": [{"text": str(err)}],
                        "status": "error",
                    }
                tool_results.append({"toolResult": result_payload})

        messages.append({"role": "user", "content": tool_results})
        final_response = client.converse(
            modelId=MODEL_ID,
            messages=messages,
            toolConfig=tool_config,
        )
        return json.dumps(final_response["output"]["message"]["content"])

    return json.dumps(output_message["content"])


if __name__ == "__main__":
    try:
        print(run_tool_conversation("What is the status of ticket INC-1042?"))
    except ClientError as exc:
        print(f"Bedrock API error: {exc.response['Error']['Message']}")
```

针对场景中的企业助手，团队将每项需求映射到正确的层级：

1. **标准化工具接口。** 通过 AgentCore Gateway 将传统 REST API 和 Lambda 函数暴露为 MCP 工具，而不是把原始 OpenAPI 文档塞进每个提示词；并启用语义工具选择，使每项任务只加载相关工具。
2. **隔离凭据并执行策略。** 使用 AgentCore Identity 配合 Cognito 或 Okta 进行入站身份验证，使用安全凭据交换获取下游 ERP 令牌，并在 Gateway 上配置 Dogwood 策略规则，以在执行前阻止未授权操作。
3. **托管自定义代理逻辑。** 在 AgentCore Runtime 上部署开源 Strands Agents 或 LangGraph 工作流，以获得隔离会话和长时间运行任务的支持；当单次调用、隔离 microVM 的循环最合适时，则使用 AgentCore Harness。
4. **保持用户连续性。** 通过 `memoryId` 绑定跨会话记忆，使返回的员工无需重复之前的偏好设置或故障排查历史。

### 代理与工具模式对比

| 方法 | 由谁运行工具 | 最适合的工作负载 | 关键的运营取舍 |
|---|---|---|---|
| Converse 客户端工具使用 | 您的应用程序代码 | 具有完全本地控制的简单应用循环 | 需要您自行承载执行与重试循环 |
| Responses API 服务端工具使用 | Amazon Bedrock | 无需编排代码的集中式 Lambda 或 Gateway 调用 | 在 Responses API 和 `bedrock-mantle` 上受支持 |
| Agents Classic 多代理 | Bedrock 操作组与 Lambda | 拆分领域职责的现有 Agents Classic 用户 | 已停止接受新注册；依赖清晰的指令 |
| AgentCore Runtime 与 Gateway | 托管运行时与 MCP 目标 | 开源框架、数千个工具、企业级身份验证 | 模块化平台，架构组件较多 |

:::predict 工单 INC-2041 需要查询策略，而另一个请求要求进行必须审批的服务变更。助手只有一个宽泛的工具列表，并按会话 ID 共享记忆。哪项设计调整能解决这两个问题？
为策略查询和变更审核设置职责清晰且相互独立的协作者角色，并将记忆绑定到稳定的每用户 memoryId。主管可以把每项请求路由给相关专家，而稳定标识符让回访员工能够检索自己跨会话的摘要。实际服务变更应留在审批工作流中，并使用匹配的 toolUseId 返回工具结果。
:::

:::warning 常见误区
- **假定 `toolChoice` 会退回到 `auto`。** 拒绝 `any` 或 `tool` 的模型会抛出 `ValidationException`，而不会降级为 `auto`。
- **在不支持流式工具的模型上将 `toolConfig` 发送给 `ConverseStream`。** 多个模型仅在 `Converse` 上支持工具，在 `ConverseStream` 上会因不支持流式传输的错误而失败。
- **多代理设置中协作者描述相互重叠。** 含糊的指令会导致监督者代理错误路由请求，或触发多余的协作者调用。
- **在多用户代理中忘记 `memoryId`。** 如果没有一致的每用户 `memoryId`，记忆上下文将无法跨会话加载，或某个用户的会话摘要会串入另一用户的上下文。
- **假定 `toolUseId` 始终由 Bedrock 生成。** 某些模型提供商会直接传递不带 `tooluse_` 前缀的原始 ID，这些 ID 可能包含工具名称或请求文本，若未经脱敏将带来合规风险。
- **将第三方 API 密钥放入提示词或代理代码中。** 请改用 AgentCore Gateway 的安全凭据交换和 AgentCore Identity，而不是通过模型上下文传递令牌。
:::

:::exam-lens 考试重点
- 了解三种工具使用模式（客户端、通过 Responses API 的服务端，以及 Anthropic Claude 工具），以及 Converse 的 `toolConfig`、`toolUse`、`toolResult` 和 `toolUseId` 流程。
- 了解分层多代理协作如何将任务从已保存的监督者代理路由到专业协作者代理，并了解 Amazon Bedrock Agents Classic 已停止接受新注册。
- 理解代理记忆的触发条件（`endSession` 设置为 `true` 或 `idleSessionTimeout`）、每用户的 `memoryId`、1 至 365 天的保留期，以及异步记忆摘要。
- 了解 Amazon Bedrock AgentCore 的模块化服务，尤其是 Runtime（无服务器、隔离会话、MCP/A2A）、Harness（隔离 microVM）、Identity、Policy（Dogwood/Cedar）以及 Gateway（借助语义工具选择和安全凭据交换，将 OpenAPI、Smithy 和 Lambda 转换为 MCP 工具）。
:::

## 总结

- 模型从不直接执行工具；Bedrock 会返回一个工具请求（`stopReason` 为 `tool_use`），然后由您的应用程序或 Bedrock（在服务端 Responses 模式下）执行该工具。
- 在 `Converse` 中，需要将每个 `toolResult` 与其 `toolUseId` 对应，妥善处理因不受支持的 `toolChoice` 值而产生的 `ValidationException`，并避免在不支持的模型上对包含 `toolConfig` 的请求使用 `ConverseStream`。
- 多代理协作将已保存的监督者代理与特定领域的协作者代理配对，而跨会话记忆则通过 `memoryId` 存储最长 365 天的异步摘要。
- Amazon Bedrock AgentCore 在无服务器的隔离会话（`Runtime` 和 `Harness`）中运行与框架无关的代理，并提供 OpenTelemetry 可观测性和兼容 Cedar 的 `Policy`。
- AgentCore Gateway 将 Lambda 函数、OpenAPI/Smithy API 和 SaaS 集成作为 MCP 工具公开，并支持语义工具选择以及入站/出站 OAuth 凭据处理。
