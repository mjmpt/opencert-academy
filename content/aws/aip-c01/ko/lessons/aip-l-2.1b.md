---
id: aip-l-2.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.1
lang: ko
title: 도구 사용, 다중 에이전트 협업, Amazon Bedrock AgentCore
summary: Converse API 도구 호출, 감독자 및 협업자 에이전트, 세션 간 메모리, Amazon Bedrock AgentCore로 AWS에서 에이전트 워크플로를 설계하는 방법을 설명합니다.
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

:::brief 시나리오
한 플랫폼 팀이 IT 서비스 티켓을 조회하고, 인사 정책을 검색하고, 승인 워크플로를 실행하는 내부 어시스턴트를 만들고 있습니다. 첫 번째 프로토타입은 수십 개의 API 스키마를 하나의 시스템 프롬프트에 몰아넣었고, 사용자 자격 증명을 애플리케이션 코드에 직접 전달했습니다. 직원들은 어시스턴트가 어제 대화의 문맥을 잊어버리거나, 복잡한 목록에서 잘못된 도구를 고르거나, 순차적인 백엔드 호출을 기다리다 시간 초과되는 문제에 불만을 제기했습니다. 프로덕션에 배포하기 전에 수석 아키텍트는 다음을 결정해야 합니다. 언제 Converse API 도구 호출을 직접 구현할지, 언제 책임을 감독자 에이전트와 협업자 에이전트로 나누고 지속형 메모리를 붙일지, 그리고 언제 AgentCore Gateway를 통해 Model Context Protocol(MCP) 도구와 함께 Amazon Bedrock AgentCore를 도입할지입니다.
:::

## 알아야 할 핵심 내용

### 도구 사용 모드와 Converse API 루프

Amazon Bedrock에서 파운데이션 모델은 외부 시스템을 스스로 호출하지 않습니다. 사용자 메시지를 보낼 때 요청에 도움이 될 수 있는 도구의 정의를 함께 전달합니다. 모델은 도구가 필요한지 판단하고, 행동을 직접 실행하는 대신 구조화된 요청을 반환합니다. Amazon Bedrock은 API와 모델 계열에 따라 세 가지 도구 사용 모드를 지원합니다:

- **클라이언트 측 도구 사용.** Responses, Chat Completions, Converse, InvokeModel API에서 사용할 수 있습니다. 애플리케이션 코드가 도구를 로컬에서 실행하거나 외부 API, 데이터베이스, AWS Lambda 함수를 호출한 뒤, 그 결과를 모델에 돌려주어 최종 답변을 얻습니다.
- **서버 측 도구 사용.** 현재 Responses API에서 사용할 수 있으며, `bedrock-mantle` 엔드포인트에서 서버 측 및 사전 구성된 도구에 대해 문서화되어 있습니다. AWS Lambda 함수나 AgentCore Gateway를 등록하면, 애플리케이션의 사용자 지정 오케스트레이션 루프 없이 Amazon Bedrock이 모델을 대신하여 도구를 호출합니다.
- **Anthropic Claude 도구 사용.** Anthropic이 정의한 도구 유형(`computer_*`, `bash_*`, `text_editor_*`, `memory_*`)을 Anthropic Messages API 형식으로 `bedrock-runtime` 또는 `bedrock-mantle`에서 사용합니다. 컴퓨터 사용, 코드 실행, 파일 편집, 지속형 메모리, 세분화된 도구 스트리밍에 쓰입니다.

검증된 JSON 결과가 필요할 때는 구조화된 출력을 도구 사용과 결합할 수 있다는 점도 기억하세요.

`Converse` API에서는 `toolSpec` 정의 목록을 사용해 `toolConfig` 안에 도구 스키마를 전달합니다. 각 정의에는 `name`, `description`, `inputSchema`(`json` 스키마 객체 포함)가 들어갑니다. 선택 사항인 `toolChoice` 필드는 모델이 도구를 반드시 선택해야 하는지 제어합니다. `auto`(기본값, 도구를 지원하는 모든 모델이 지원), `any`(도구를 최소 한 번 호출하도록 강제), `tool`(지정한 특정 도구를 강제 호출) 중 하나입니다. 모든 모델이 `any`나 `tool`을 지원하지는 않으며, 지원되지 않는 `toolChoice` 설정을 보내면 `auto`로 대체되는 것이 아니라 `ValidationException`으로 실패합니다.

스트리밍 지원과 도구 사용 지원은 서로 독립적입니다. 도구를 지원하는 모델 대부분이 `ConverseStream`에서도 `toolConfig`를 받지만, 일부 모델은 도구를 비스트리밍 `Converse` 작업에서만 허용하고 `toolConfig`가 포함된 스트리밍 요청은 거부합니다. 문서에 나온 예로는 Llama 3.1(8B, 70B), Llama 3.3 70B, Llama 4 Scout 및 Maverick 17B Instruct, Mistral Large 1과 2, Pixtral Large, Writer Palmyra X4와 X5가 있습니다.

모델이 도구를 요청하면 `stopReason`이 `tool_use`가 되고, `output.message.content`에는 `name`, `toolUseId`, `input`을 가진 하나 이상의 `toolUse` 블록이 들어 있습니다. 애플리케이션은 도구를 실행한 뒤, 일치하는 `toolUseId`를 가진 `toolResult` 블록을 `user` 역할 메시지로 보냅니다. 이 블록에는 `json` 또는 `text` 형식의 `content`와, 실행이 실패했을 때 선택적으로 넣는 `"status": "error"` 필드가 포함됩니다. 규정 준수를 위해 `toolUseId`가 어떻게 생성되는지도 확인하세요. Amazon Bedrock은 `toolConfig` 도구에 대해 무작위로, 서버 측 및 MCP 도구에 대해서는 결정론적으로 `tooluse_`와 22자 문자열을 생성합니다. 반면 일부 모델 제공자는 자체 식별자를 `tooluse_` 접두사 없이 그대로 전달하며, 여기에는 도구 이름처럼 요청에서 파생된 텍스트가 들어갈 수 있습니다.

### Amazon Bedrock Agents의 다중 에이전트 협업

먼저 AWS 문서에서 밝힌 서비스 제공 현황을 확인하세요. Amazon Bedrock Agents(현재 이름은 Amazon Bedrock Agents Classic)는 신규 가입을 받지 않지만 기존 사용자는 계속 실행할 수 있습니다. Strands Agents SDK 같은 프레임워크로 코드 정의 에이전트를 새로 만든다면 AWS는 Amazon Bedrock AgentCore를 권장합니다.

Amazon Bedrock Agents 다중 에이전트 협업을 유지보수하거나 이를 바탕으로 설계할 때는 전문 에이전트를 **계층형 협업 모델**로 구성합니다. 한 에이전트를 **감독자 에이전트(supervisor agent)**로 지정하고, 하나 이상의 **협업자 에이전트(collaborator agent)**를 연결합니다. 다중 에이전트 협업을 활성화하고 협업자를 연결하기 전에 먼저 감독자 에이전트를 저장해야 합니다.

팀의 각 에이전트는 자체 도구, 액션 그룹, 지식 베이스, 가드레일을 포함한 Amazon Bedrock Agents의 모든 기능을 그대로 유지합니다(각 기능은 레슨 `aip-l-2.1`에서 개별적으로 다룹니다). 동기식으로 호출되면 감독자는 각 팀원의 역할을 설명하는 자연어 지침을 읽고, 팀 전체에 걸쳐 계획을 세우며, 적절한 경우 하위 작업을 협업자 에이전트에 병렬로 전달하고, 후속 요청을 알맞은 전문가에게 라우팅합니다. 감독자가 요청을 잘못된 협업자에게 보내지 않으려면 자연어 지침에 역할 경계를 명확하고 겹치지 않게 적는 것이 중요합니다.

### 세션 간 에이전트 메모리

기본적으로 Amazon Bedrock 에이전트는 대화 문맥을 하나의 `sessionId` 안에서만 유지합니다. 메모리를 활성화하면 에이전트는 여러 세션에 걸쳐 문맥을 유지하고, 과거의 작업과 행동을 1일에서 365일까지 설정 가능한 보존 기간 동안 기억할 수 있습니다.

다음 두 가지 이벤트 중 하나가 발생하면 세션은 **고유 메모리 식별자**(`memoryId`)에 연결됩니다. 활성 `sessionId`로 에이전트를 호출하면서 `endSession`을 `true`로 설정하거나, 구성된 `idleSessionTimeout`이 만료되는 경우입니다. 다중 사용자 애플리케이션에서는 사용자마다 일관된 `memoryId`를 전달해야 이후 상호작용에서 에이전트가 그 사용자의 과거 세션 요약을 저장하고 불러올 수 있습니다.

세션이 끝나면 **메모리 요약(memory summarization)**이 비동기로 실행되며, 파운데이션 모델이 지침에 따라 대화를 압축합니다. 기본 프롬프트 템플릿을 재정의하거나 사용자 지정 파서를 제공할 수 있고, 로그 전달을 활성화하면 사용자 지정 템플릿이나 파서 때문에 생긴 비동기 요약 실패를 점검할 수 있습니다. 저장된 세션 요약은 언제든 확인하거나, 메모리에서 모든 세션을 삭제할 수 있습니다.

### Amazon Bedrock AgentCore 런타임과 모듈형 서비스

**Amazon Bedrock AgentCore**는 완전 관리형 서버리스 에이전트 플랫폼이며, 사용량 기반 요금이 적용되고 선결제나 최소 요금이 없습니다. 하나의 오케스트레이션 패턴에 묶인 콘솔 관리형 에이전트와 달리, AgentCore는 어떤 오픈 소스 프레임워크(Strands Agents, LangGraph, CrewAI, LlamaIndex, Google ADK, OpenAI Agents SDK 포함)와도, Amazon Bedrock 안팎의 어떤 파운데이션 모델(Amazon Nova, Anthropic Claude, Meta Llama, Mistral, OpenAI, Google Gemini 포함)과도 함께 작동합니다.

AgentCore는 독립적으로 또는 함께 도입할 수 있는 모듈형 서비스를 제공합니다:

- **AgentCore Runtime.** 동적 에이전트와 도구를 위해 특별히 만들어진 서버리스 런타임입니다. 실시간 상호작용을 위한 빠른 콜드 스타트, 비동기 에이전트를 위한 확장 실행, 진정한 세션 격리, 내장 ID, MCP와 Agent-to-Agent(A2A) 프로토콜 지원을 제공합니다.
- **AgentCore Harness.** 인라인 모델, 시스템 프롬프트, 도구를 포함한 단일 API 호출로 실행되는 관리형 에이전트 루프입니다. 각 세션은 파일 시스템과 셸 접근이 가능한 **격리된 microVM**에서 실행되거나, 사용자 지정 컨테이너 이미지에서 실행됩니다.
- **AgentCore Memory.** 짧은 기간의 다중 턴 문맥과 장기적인 세션 간 메모리를 모두 지원합니다. 이 메모리는 LangGraph, LangChain, Strands, LlamaIndex 같은 프레임워크 및 에이전트 사이에서 공유할 수 있습니다.
- **AgentCore Identity.** 사용자 마이그레이션을 강요하지 않고 Amazon Cognito, Okta, Microsoft Azure Entra ID, Auth0 같은 기존 ID 공급자와 통합됩니다.
- **AgentCore Code Interpreter와 Browser.** 격리된 Python, JavaScript, TypeScript 실행 샌드박스와, Playwright 및 BrowserUse 같은 프레임워크를 위한 관리형 클라우드 브라우저를 제공합니다.
- **AgentCore Policy, Registry, Evaluations, Optimization, Observability.** Policy는 자연어 또는 Cedar 호환 Dogwood 언어를 사용하여 Gateway 도구 호출을 가로챕니다. Registry는 승인된 에이전트, 스킬, MCP 서버를 하이브리드 검색으로 카탈로그화합니다. Evaluations는 트레이스와 스팬을 평가합니다. Optimization은 프롬프트와 도구 설명의 개선안을 추천하고, Gateway A/B 트래픽 분할로 검증합니다. Observability는 OpenTelemetry 데이터를 CloudWatch로 내보냅니다(레슨 `aip-l-4.3b`에서 다룹니다).

### Amazon Bedrock AgentCore Gateway와 MCP 도구

**Amazon Bedrock AgentCore Gateway**는 에이전트 트래픽을 위한 단일 보안 AI 게이트웨이 역할을 합니다. 하나의 통합 엔드포인트 뒤에서 에이전트를 도구, 다른 에이전트(A2A HTTP 패스스루 대상 포함), 여러 LLM 제공자와 연결합니다. OpenAPI 명세, Smithy 모델, AWS Lambda 함수를 Model Context Protocol(MCP) 도구로 변환하고, 기존 MCP 서버에 연결하며, Salesforce, Slack, Jira, Asana, Zendesk 같은 도구를 원클릭으로 통합할 수 있게 해 줍니다.

대규모 기업 환경과 보안에 직접 영향을 주는 Gateway 기능은 두 가지입니다. 첫째, **Semantic Tool Selection**은 에이전트가 작업 문맥을 사용해 수천 개의 등록된 도구를 검색하고, 관련 있는 도구 정의만 프롬프트에 넣도록 하여 토큰 수와 지연 시간을 줄입니다. 둘째, **Security Guard**와 **Secure Credential Exchange**는 인바운드 OAuth 인가(에이전트나 호출자 검증)와 아웃바운드 인증(하위 서드파티 API를 위한 토큰 갱신과 자격 증명 주입)을 모두 처리하므로, 민감한 자격 증명이 모델 프롬프트 안에 들어가지 않습니다.

## 실무 작동 방식

Bedrock 모델을 애플리케이션에서 직접 제어하려면, 아래의 Python `boto3` 예시가 클라이언트 측 Converse API 도구 루프를 구현합니다. `toolConfig`에 도구를 정의하고, `stopReason == "tool_use"`를 처리하며, 일치하는 `toolUseId`를 가진 `toolResult` 블록에 구조화된 JSON 또는 오류 상태를 반환하고, 지원되지 않는 `toolChoice` 오류를 깔끔하게 처리합니다.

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

시나리오의 기업용 어시스턴트에 대해 팀은 각 요구 사항을 알맞은 계층에 매핑합니다:

1. **도구 인터페이스 표준화.** 원시 OpenAPI 문서를 모든 프롬프트에 넣는 대신, AgentCore Gateway를 통해 기존 REST API와 Lambda 함수를 MCP 도구로 노출하고, Semantic Tool Selection을 활성화하여 작업마다 관련 도구만 로드되도록 합니다.
2. **자격 증명 격리와 정책 적용.** 인바운드 인증에는 Cognito 또는 Okta와 함께 AgentCore Identity를 사용하고, 하위 ERP 토큰에는 Secure Credential Exchange를 사용하며, Gateway의 Dogwood 정책 규칙으로 실행 전에 무단 작업을 차단합니다.
3. **사용자 지정 에이전트 로직 호스팅.** 격리된 세션과 장시간 작업을 위해 오픈 소스 Strands Agents나 LangGraph 워크플로를 AgentCore Runtime에 배포하거나, 단일 호출로 격리된 microVM 루프가 가장 잘 맞는 경우 AgentCore Harness를 사용합니다.
4. **사용자 연속성 유지.** 세션 간 메모리를 `memoryId`로 연결하여, 돌아온 직원이 이전 선호 설정이나 문제 해결 이력을 다시 입력하지 않도록 합니다.

### 에이전트 및 도구 패턴 비교

| 접근 방식 | 도구를 실행하는 주체 | 가장 적합한 워크로드 | 주요 운영 상의 절충점 |
|---|---|---|---|
| Converse 클라이언트 측 도구 사용 | 애플리케이션 코드 | 로컬 제어가 완전히 필요한 단순한 앱 루프 | 실행과 재시도 루프를 직접 호스팅해야 함 |
| Responses API 서버 측 도구 사용 | Amazon Bedrock | 오케스트레이션 코드 없이 중앙에서 관리하는 Lambda 또는 Gateway 호출 | Responses API와 `bedrock-mantle`에서만 지원됨 |
| Agents Classic 다중 에이전트 | Bedrock 액션 그룹과 Lambda | 도메인 역할을 나누는 기존 Agents Classic 사용자 | 신규 가입 종료, 명확한 지침에 의존함 |
| AgentCore Runtime과 Gateway | 관리형 런타임과 MCP 대상 | 오픈 소스 프레임워크, 수천 개의 도구, 엔터프라이즈 인증 | 구성 요소가 더 많은 모듈형 플랫폼 |

:::predict 티켓 INC-2041은 정책 조회가 필요하고, 별도 요청은 승인이 필요한 서비스 변경을 요구합니다. 어시스턴트에는 광범위한 도구 목록 하나가 있고 memory는 세션 ID를 기준으로 공유됩니다. 두 문제를 해결하려면 설계를 어떻게 바꿔야 합니까?
정책 검토와 변경 검토를 맡는 역할을 분리하고 명확히 설명하며, memory를 안정적인 사용자별 memoryId에 연결합니다. supervisor는 각 요청을 적합한 전문가에게 전달할 수 있고, 안정적인 식별자를 사용하면 다시 방문한 직원이 세션을 넘어 자신의 요약을 가져올 수 있습니다. 실제 서비스 변경은 승인 워크플로 뒤에 두고, 도구 결과에는 해당 toolUseId를 반환합니다.
:::

:::warning 흔한 실수
- **`toolChoice`가 `auto`로 대체된다고 가정하는 것.** `any`나 `tool`을 거부하는 모델은 `auto`로 낮추지 않고 `ValidationException`을 발생시킵니다.
- **스트리밍 도구를 지원하지 않는 모델에 `toolConfig`와 함께 `ConverseStream`을 보내는 것.** 여러 모델은 도구를 `Converse`에서만 지원하며, `ConverseStream`에서는 지원되지 않는 스트리밍 오류로 실패합니다.
- **다중 에이전트 설정에서 협업자 설명이 겹치는 것.** 모호한 지침은 감독자 에이전트가 요청을 잘못 라우팅하거나 중복된 협업자 호출을 발생시키는 원인이 됩니다.
- **다중 사용자 에이전트에서 `memoryId`를 빠뜨리는 것.** 사용자마다 일관된 `memoryId`가 없으면 세션 간 메모리 문맥을 불러오지 못하거나, 한 사용자의 세션 요약이 다른 사용자의 문맥으로 새어 나갑니다.
- **`toolUseId`가 항상 Bedrock이 생성한 값이라고 가정하는 것.** 일부 모델 제공자는 `tooluse_` 접두사 없이 원시 ID를 그대로 전달하며, 여기에는 도구 이름이나 요청 텍스트가 들어갈 수 있어 가공되지 않은 상태로 두면 규정 준수 위험이 생깁니다.
- **서드파티 API 시크릿을 프롬프트나 에이전트 코드에 넣는 것.** 토큰을 모델 문맥으로 전달하는 대신 AgentCore Gateway의 Secure Credential Exchange와 AgentCore Identity를 사용하세요.
:::

:::exam-lens 시험 핵심 포인트
- 세 가지 도구 사용 모드(클라이언트 측, Responses API를 통한 서버 측, Anthropic Claude 도구)와 정확한 Converse `toolConfig`, `toolUse`, `toolResult`, `toolUseId` 흐름을 알아 두세요.
- 계층형 다중 에이전트 협업이 저장된 감독자 에이전트에서 전문 협업자 에이전트로 작업을 어떻게 라우팅하는지, 그리고 Amazon Bedrock Agents Classic이 신규 가입을 받지 않는다는 점을 알아 두세요.
- 에이전트 메모리의 트리거(`endSession`을 `true`로 설정하거나 `idleSessionTimeout`), 사용자별 `memoryId`, 1일에서 365일 보존 기간, 비동기 메모리 요약을 이해하세요.
- Amazon Bedrock AgentCore의 모듈형 서비스, 특히 Runtime(서버리스, 격리된 세션, MCP/A2A), Harness(격리된 microVM), Identity, Policy(Dogwood/Cedar), Gateway(OpenAPI, Smithy, Lambda를 Semantic Tool Selection과 Secure Credential Exchange를 갖춘 MCP 도구로 변환)를 알아 두세요.
:::

## 요약

- 모델은 도구를 직접 실행하지 않습니다. Bedrock은 도구 요청(`stopReason`이 `tool_use`)을 반환하고, 애플리케이션이나 서버 측 Responses 모드의 Bedrock이 이를 실행합니다.
- `Converse`에서는 모든 `toolResult`를 `toolUseId`와 맞추고, 지원되지 않는 `toolChoice` 값에 대한 `ValidationException`을 처리하며, 지원되지 않는 모델에서는 `toolConfig`와 함께 `ConverseStream`을 쓰지 마세요.
- 다중 에이전트 협업은 저장된 감독자 에이전트와 도메인별 협업자 에이전트를 짝지우며, 세션 간 메모리는 `memoryId`를 기준으로 최대 365일 동안 비동기 요약을 저장합니다.
- Amazon Bedrock AgentCore는 프레임워크에 중립적인 에이전트를 서버리스 격리 세션(`Runtime`과 `Harness`)에서 실행하고, OpenTelemetry 관측 기능과 Cedar 호환 `Policy`를 제공합니다.
- AgentCore Gateway는 Lambda 함수, OpenAPI/Smithy API, SaaS 통합을 Semantic Tool Selection과 인바운드/아웃바운드 OAuth 자격 증명 처리를 갖춘 MCP 도구로 노출합니다.
