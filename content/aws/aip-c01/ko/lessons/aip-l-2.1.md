---
id: aip-l-2.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.1
lang: ko
title: Amazon Bedrock Agents, 액션 그룹, 사용자 입력을 활용한 작업 오케스트레이션
summary: Amazon Bedrock Agents의 빌드 타임 스키마, 런타임 전처리와 오케스트레이션 루프, 지식 베이스 통합, 제어 반환(return of control)과 사용자 입력 요청을 설명합니다.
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

:::brief 시나리오
한 호스피탈리티 기업은 기존 Amazon Bedrock Agents Classic 기반 어시스턴트를 운영하고 있습니다. 이 어시스턴트는 투숙객이 호텔 예약을 생성, 조회, 취소할 수 있게 하며, 내부 운영 매뉴얼을 바탕으로 정책 질문에 답합니다. QA 테스트 중 엔지니어들은 두 가지 심각한 문제를 발견했습니다. 첫째, 투숙객이 체크인 날짜를 주지 않고 객실 예약을 요청하면 파운데이션 모델이 기본 날짜를 임의로 만들어 예약 API를 그대로 호출합니다. 둘째, 보안 팀은 에이전트의 Lambda 실행 역할에 규제 대상 결제 마이크로서비스에 대한 직접 쓰기 권한을 부여하는 것을 금지합니다. 따라서 호출하는 웹 백엔드가 매개변수를 검토한 뒤 마지막 API 호출을 직접 실행해야 합니다. 여러분은 에이전트의 빌드 타임 및 런타임 구조를 설명하고, 사용자 입력 요청으로 매개변수 환각을 막고, 제한된 결제 작업에 제어 반환을 사용하는 방법을 설명해야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon Bedrock Agents Classic 제공 현황과 핵심 아키텍처

먼저 문서에서 밝힌 현재 서비스 제공 현황을 확인하세요. Amazon Bedrock Agents(현재 **Amazon Bedrock Agents Classic**)는 신규 가입을 받지 않지만 기존 사용자는 계속 사용할 수 있습니다. 코드로 정의하는 새 에이전트에는 AWS가 Amazon Bedrock AgentCore의 Strands Agents SDK를 권장합니다. 기존 배포를 유지하고 Bedrock의 관리형 오케스트레이션 모델을 이해하려면 Agents Classic의 작동 방식을 아는 것이 여전히 필수입니다.

Amazon Bedrock Agents는 파운데이션 모델(FM), 지식 베이스, 회사 API, 사용자 대화 사이의 상호작용을 조율하여 여러 단계로 이루어진 작업을 자동화합니다. 두 가지 API 그룹으로 나뉩니다. 에이전트를 정의하고 준비하는 **빌드 타임 API 작업**과 작업을 실행하는 **런타임 API 작업**(`InvokeAgent`)입니다.

빌드 타임에 에이전트는 다음 요소를 결합합니다:

- **파운데이션 모델.** 사용자 입력을 해석하고, 근거를 생성하고, 행동을 선택하고, 응답을 작성하기 위해 호출됩니다.
- **지침(Instructions).** 에이전트가 무엇을 해야 하는지 정의하는 평이한 언어의 규칙입니다.
- **액션 그룹 또는 지식 베이스(최소 하나 필요).** 액션 그룹은 실행 가능한 작업을 정의합니다. 연결된 지식 베이스는 검색 증강 응답과 오케스트레이션 문맥을 위한 비공개 데이터를 제공합니다.
- **프롬프트 템플릿.** 전처리, 오케스트레이션, 지식 베이스 응답 생성, 후처리를 관리하는 네 가지 기본 베이스 프롬프트 템플릿이 있습니다. 이 고급 프롬프트 템플릿은 커스터마이즈할 수 있으며(퓨샷 예시나 Lambda 출력 파서를 추가하는 것도 포함), 문제를 해결할 때는 선택적 단계를 비활성화할 수도 있습니다.

구성이 끝나면 에이전트를 **준비(prepare)**하여 지침, 스키마, 지식 베이스, 보안 설정을 패키징하고 `TSTALIASID` 테스트 별칭에서 테스트합니다. 운영 환경에서는 버전을 게시하고 **별칭(alias)**을 그 버전에 연결하여 애플리케이션이 안정적인 엔드포인트를 호출하도록 합니다.

### 액션 그룹: 스키마, Lambda 실행, 제어 반환

**액션 그룹**은 에이전트가 수행할 수 있는 작업을 정의합니다. 예를 들어 `CreateBooking`, `GetBooking`, `CancelBooking`을 포함하는 `BookHotel` 그룹이 있습니다. 액션 그룹을 만들 때는 매개변수를 정의하는 방법과 실행(fulfillment)을 처리하는 방법이라는 두 가지를 결정해야 합니다.

에이전트가 사용자에게서 받아야 하는 매개변수를 정의하려면 액션 그룹마다 두 가지 스키마 형식 중 하나를 선택합니다:

- **OpenAPI 스키마.** 에이전트가 호출할 REST 방식 API 작업, 경로, 필수 매개변수를 정의합니다.
- **함수 세부 정보 스키마(Function detail schema).** 전체 OpenAPI 문서 없이 함수 이름과 매개변수를 직접 정의합니다. 매개변수가 추가 오케스트레이션이나 사용자 지정 애플리케이션 처리에 쓰일 때 적합합니다.

에이전트가 오케스트레이션 중 작업과 매개변수를 식별한 뒤 실행을 처리하려면 두 가지 실행 패턴 중 하나를 선택합니다:

| 실행 옵션 | 실행 위치 | 사용 시점 |
|---|---|---|
| AWS Lambda 실행기 | 관리형 Lambda 함수가 API 작업과 매개변수를 받고 API/함수 출력을 반환합니다 | 에이전트의 서비스 역할이 Lambda를 직접 호출할 수 있는 자동화된 백엔드 통합 |
| 제어 반환 | 에이전트가 식별한 작업과 매개변수를 `InvokeAgent` 응답으로 반환합니다 | 규제 대상 호출, 클라이언트 측 상태 업데이트, 또는 호출하는 애플리케이션이 작업을 승인하거나 직접 실행해야 하는 워크플로 |

제어 반환은 호텔 회사의 결제 제한을 깔끔하게 해결합니다. 에이전트는 여전히 오케스트레이션을 통해 매개변수를 추출하고 검증하지만, Lambda 함수를 직접 호출하는 대신 제어를 웹 백엔드에 넘깁니다.

### 런타임 오케스트레이션 루프와 트레이스

**`InvokeAgent`**를 호출하면 런타임 순서가 시작되며, 세션 저장소에 대화 기록이 턴마다 자동으로 보존됩니다:

1. **전처리.** 전처리 프롬프트 템플릿을 사용하여 사용자 입력의 문맥을 파악하고, 분류하고, 선택적으로 검증합니다.
2. **오케스트레이션 루프.** 프롬프트 저장소에서 보강된 프롬프트를, 세션 저장소에서 대화 기록을 가져온 뒤 FM을 호출하여 다음 단계를 설명하는 **근거(rationale)**를 생성합니다. FM은 액션 그룹의 작업을 호출할지, 연결된 지식 베이스를 조회할지(지식 베이스 응답 생성), 필수 매개변수가 빠졌을 때 사용자에게 다시 물을지를 예측합니다. 작업을 호출하거나 지식 베이스를 조회하면 **관찰(observation)**이 생성되고, 이것이 다음 FM 반복을 위한 기본 프롬프트를 보강합니다. 이 루프는 에이전트가 최종 답변을 만들거나 사용자 입력이 더 필요할 때까지 반복됩니다.
3. **후처리.** 사용자에게 반환되는 최종 응답을 포맷합니다. 이 단계는 기본적으로 꺼져 있으며, 엄격한 최종 포맷이 필요할 때 켜거나 커스터마이즈할 수 있습니다.

예상과 다른 작업 선택을 디버깅하려면 런타임에 **트레이스(trace)**를 켜세요. 트레이스는 단계별 에이전트 근거, 예측된 작업, 지식 베이스 쿼리, 관찰, FM에 전송된 전체 프롬프트, 원시 FM/API 응답을 보여 줍니다.

### 사용자 입력으로 매개변수 환각 방지

기본적으로 사용자가 액션 그룹이나 API 스키마에 정의된 매개변수를 생략하면, 에이전트는 기본값을 대입하거나 파운데이션 모델이 요청을 완료하기 위해 매개변수 값을 환각으로 만들도록 허용할 수 있습니다. 그러면 함수 예측이 부정확해지고 잘못된 API 호출이 발생합니다.

모델이 누락된 필드를 추측하지 못하게 하려면 콘솔, API 또는 AWS SDK에서 **User input**을 활성화하세요. User input은 에이전트에 추가하는 **내장 ActionGroup(builtin ActionGroup)**으로 구현됩니다. 활성화하면 에이전트는 오케스트레이션 중 누락된 필수 매개변수를 감지하고, 액션 그룹 Lambda를 호출하거나 제어를 반환하기 전에 사용자에게 값을 입력하도록 요청합니다.

## 실무 작동 방식

호텔 시나리오의 `BookHotel` 액션 그룹을 구성하기 위해 팀은 `CreateBooking`, `GetBooking`, `CancelBooking`을 설명하는 OpenAPI 3.0 스키마를 정의합니다. 명확한 매개변수 설명과 `required` 플래그를 넣어, 오케스트레이션 모델이 실행(Lambda 또는 제어 반환) 전에 투숙객에게서 어떤 필드를 수집해야 하는지 알 수 있도록 합니다.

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

다음으로 팀은 내장 User input `ActionGroup`을 연결하여 `checkInDate` 또는 `nights` 값이 빠졌을 때 모델이 추측하지 않고 사용자에게 확인 질문을 하도록 합니다. 취소 규칙을 위해 정책 지식 베이스를 연결하고, 에이전트를 준비한 뒤, 트레이스를 켠 상태에서 `TSTALIASID`로 오케스트레이션 근거와 관찰을 검증한 다음, 운영 버전과 별칭을 게시합니다.

:::predict 호텔 투숙객이 예약을 요청했지만 check-in 날짜를 입력하지 않았습니다. 결제 API는 승인 후 웹 백엔드가 호출해야 하는데 에이전트 추적 기록에는 날짜를 추측한 흔적이 있습니다. 팀은 무엇을 변경해야 합니까?
작업 스키마에서 check-in 날짜를 필수로 지정하고, 기본 제공 User input 작업 그룹을 활성화하며, 결제 작업이 제어권을 반환하도록 설정합니다. 필수 필드는 오케스트레이션이 확인해야 할 조건을 명확히 합니다. User input은 모델이 날짜를 지어내는 대신 투숙객에게 누락된 날짜를 묻게 합니다. 제어권 반환은 확인된 작업과 매개변수를 웹 백엔드에 전달합니다. 그러면 애플리케이션이 자체 정책에 따라 결제 호출을 승인하고 실행할 수 있습니다. 추적 기록을 활성화하고 `TSTALIASID`에서 준비된 에이전트를 테스트하여, 날짜가 빠지면 질문을 하고 백엔드 검토 전에 결제 작업을 호출하지 않는지 확인합니다. 그런 다음 승인된 버전을 게시하고 운영 환경 alias가 이를 가리키도록 합니다.
:::

:::warning 흔한 실수
- **필수 매개변수가 있는 액션 그룹에서 User input을 꺼 두는 것.** 내장 User input 액션 그룹이 없으면 FM은 기본값을 가정하거나 누락된 매개변수 값을 환각으로 만들어 API 호출을 완료할 수 있습니다.
- **스키마나 지침을 수정한 뒤 에이전트를 준비하지 않는 것.** 빌드 타임 변경은 업데이트된 구성을 패키징하도록 에이전트를 준비하기 전까지 런타임 테스트에 반영되지 않습니다.
- **후처리가 자동으로 실행된다고 가정하는 것.** 후처리는 기본적으로 꺼져 있으므로, 추가 포맷 단계가 필요할 때만 켜거나 기본 프롬프트 템플릿을 커스터마이즈하세요.
- **문제 해결 중 런타임 트레이스를 건너뛰는 것.** 에이전트가 잘못된 작업을 고른 이유를 추측하면 시간이 낭비됩니다. 트레이스를 켜면 각 단계의 정확한 근거, 전체 FM 프롬프트, 지식 베이스 쿼리, 관찰이 드러납니다.
- **새 AWS 계정이 Agents Classic에 가입할 수 있다고 가정하는 것.** Amazon Bedrock Agents Classic의 신규 가입은 닫혀 있으며, 새로운 코드 정의 에이전트는 Amazon Bedrock AgentCore의 Strands Agents SDK를 사용합니다.
:::

:::exam-lens 시험 핵심 포인트
- `InvokeAgent`가 시작하는 세 가지 런타임 단계(전처리, 근거와 관찰을 생성하는 반복적 오케스트레이션, 기본적으로 꺼져 있는 선택적 후처리)를 알아 두세요.
- 두 가지 액션 그룹 스키마 선택지(OpenAPI 스키마와 함수 세부 정보 스키마)와 두 가지 실행 선택지(Lambda 함수 실행과 `InvokeAgent` 응답의 제어 반환)를 구분하세요.
- 내장 User input `ActionGroup`이 필수 필드가 빠졌을 때 사용자에게 물어서 FM의 매개변수 환각을 어떻게 막는지 기억하세요.
- 빌드 타임 워크플로를 알아 두세요. FM, 지침, 최소 하나의 액션 그룹 또는 지식 베이스를 구성하고, 필요하면 네 가지 기본 프롬프트 템플릿을 커스터마이즈하고, 에이전트를 준비하고, 트레이스와 함께 `TSTALIASID`에서 테스트한 뒤, 버전과 별칭으로 배포합니다.
:::

## 요약

- Amazon Bedrock Agents Classic은 빌드 타임 구성과 `InvokeAgent` 런타임 실행에 걸쳐 파운데이션 모델, 액션 그룹, 지식 베이스, 대화 기록을 오케스트레이션합니다.
- 액션 그룹은 OpenAPI 또는 함수 세부 정보 스키마로 필수 사용자 매개변수를 정의하고, Lambda 함수 또는 제어 반환으로 작업을 실행합니다.
- 오케스트레이션 중 FM은 근거를 생성하고, 작업을 호출하거나 지식 베이스를 조회하며, 관찰을 프롬프트 루프에 되돌려 완료될 때까지 반복합니다.
- 내장 User input `ActionGroup`을 활성화하면 누락된 입력을 사용자에게 요청하여 매개변수 환각을 막습니다.
- 런타임 트레이스는 프롬프트, 근거, API 응답, 지식 베이스 결과를 보여 주며, `TSTALIASID`, 버전, 별칭은 테스트 트래픽과 운영 트래픽을 분리합니다.
