---
id: aif-l-2.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: ko
title: '에이전트형 AI 개념: 도구, MCP, 메모리, 멀티 에이전트 패턴과 오케스트레이션'
summary: 시스템을 에이전트형으로 만드는 요소, 에이전트가 도구와 Model Context Protocol을 사용하는 방식, 메모리의 작동 원리, AWS에서 쓰는 멀티 에이전트와 워크플로 패턴을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - model context protocol
  - multi-agent
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
  title: Add memory to your Amazon Bedrock AgentCore agent
  checked: 2026-11-24
  expect:
  - short-term memory
  - long-term memory
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: Amazon Bedrock AgentCore Gateway
  checked: 2026-11-24
  expect:
  - gateway
  - model context protocol
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
  title: Strands Agents (AWS Prescriptive Guidance)
  checked: 2026-11-24
  expect:
  - strands agents
  - model-driven
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Multi-agent collaboration (Amazon Bedrock Agents)
  checked: 2026-11-24
  expect:
  - supervisor agent
  - collaborator agent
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
여행사의 고객 서비스 챗봇은 질문에 잘 답하지만, 예약을 바꿀 때마다 상담원이 직접 처리해야 합니다. 제품 책임자는 하나의 대화 안에서 예약을 조회하고, 좌석 잔여를 확인하고, 항공편을 변경하고, 운임 차액을 적용하고, 새 일정을 이메일로 보내는 어시스턴트를 원합니다. 보안 책임자는 걱정합니다. "항공편을 바꿀 수 있다면, 잘못된 예약이나 모든 예약을 바꾸지 못하게 무엇이 막나요?" 아키텍처 팀은 구축을 시작하기 전에 에이전트형 AI가 어떻게 작동하는지, 어떤 요소가 필요한지, AWS 서비스가 어떻게 맞물리는지 설명하라는 요청을 받습니다.
:::

## 알아야 할 핵심 내용

### 시스템을 에이전트형으로 만드는 요소

챗봇은 답하고, **에이전트**는 행동합니다. 에이전트형 시스템은 파운데이션 모델을 추론 엔진으로 삼아 다음과 같은 루프로 작동합니다.

1. 목표와 현재 문맥을 읽습니다.
2. 다음 단계를 **계획**합니다.
3. **도구를 호출**합니다(API, 데이터베이스 쿼리, 코드 함수).
4. 결과를 **관찰**합니다.
5. 목표가 달성되었는지, 다음에 무엇을 할지 결정합니다.

어떤 도구를 어떤 매개변수로 호출할지는 모델이 고릅니다. 주변의 코드가 도구를 실행하고 결과를 모델에 다시 전달합니다. 이 루프를 에이전트 루프라고 부르기도 합니다. AWS가 공개한 오픈 소스 SDK인 Strands Agents는 자신의 접근 방식을 모델 주도형이라고 설명합니다. 추론은 모델이 하고, 루프는 프레임워크가 실행합니다.

### 도구 사용

**도구**는 에이전트가 호출할 수 있는 모든 함수이며, 이름, 설명, 입력 스키마로 정의됩니다. 여행 어시스턴트의 예로는 `get_booking(booking_id)`, `search_flights(origin, destination, date)`, `change_booking(booking_id, flight_id)`, `send_email(to, body)` 등이 있습니다. 도구 설명이 명확해야 합니다. 모델은 이 설명을 보고 어떤 도구를 쓸지 결정하기 때문입니다. 읽기 전용 도구는 위험이 낮습니다. 데이터를 바꾸거나 돈을 쓰는 도구에는 통제 장치가 필요합니다.

### Model Context Protocol(MCP)

**Model Context Protocol(MCP)**은 에이전트가 외부 도구와 데이터 소스에 연결되는 방식을 표준화하는 개방형 프로토콜입니다. **MCP 서버**는 도구와 리소스를 노출하고, 에이전트 애플리케이션 안의 **MCP 클라이언트**는 이를 찾아서 호출합니다. 표준이 없으면 에이전트 프레임워크마다 모든 시스템에 맞춘 연결 코드를 따로 만들어야 합니다. MCP가 있으면 한 번 작성한 도구를 MCP를 지원하는 모든 에이전트가 쓸 수 있습니다. **Amazon Bedrock AgentCore Gateway**는 기존 API와 AWS Lambda 함수를 MCP 호환 도구로 바꾸고, 기존 MCP 서버에도 연결할 수 있습니다.

### 메모리 관리

FM은 상태가 없습니다. 호출할 때마다 새로 시작합니다. 에이전트에는 메모리가 필요합니다.

| 메모리 유형 | 범위 | 예시 |
|---|---|---|
| 단기 메모리 | 하나의 세션 안에서 턴 단위로 유지 | 고객이 세 메시지 전에 "14:00 항공편"이라고 말했다 |
| 장기 메모리 | 세션을 넘어 유지 | 고객이 통로 쪽 좌석을 선호하고 자녀와 함께 여행한다 |

**AgentCore Memory**는 두 가지를 모두 제공합니다. 여러 턴에 걸친 대화를 위한 단기 메모리와, 세션을 넘어 핵심 사실과 선호도를 추출해 보관하는 장기 메모리입니다. 메모리는 조심해서 다뤄야 합니다. 개인 데이터를 담을 수 있으므로 접근 제어와 보존 규칙이 필요합니다.

### 멀티 에이전트 시스템

복잡한 작업은 도구를 수십 개 가진 에이전트 하나보다, 여러 전문 에이전트에 나누어 맡기는 경우가 많습니다.

| 패턴 | 작동 방식 | 적합한 경우 |
|---|---|---|
| 슈퍼바이저(계층형) | 슈퍼바이저 에이전트가 작업을 나누고 일부를 협업 에이전트에 보냅니다 | 예약, 결제, 적립처럼 하위 영역이 명확한 경우 |
| 순차 워크플로 / 그래프 | 에이전트가 정해진 순서나 그래프에 따라 실행되고, 각자의 출력을 다음 에이전트에 넘깁니다 | 단계가 정해져 있고 반복되는 프로세스 |
| 스웜 / 동등한 협업 | 에이전트들이 문맥을 공유하고 필요에 따라 서로에게 작업을 넘깁니다 | 서로 다른 전문성이 필요한 열린 문제 |

Amazon Bedrock Agents는 슈퍼바이저 에이전트와 협업 에이전트 모델을 문서화했습니다. Strands Agents는 스웜, 그래프, 워크플로 같은 기본 제공 멀티 에이전트 패턴을 나열합니다.

### 멀티 에이전트 간 통신

에이전트는 메시지를 주고받으며 소통합니다. 작업 설명, 중간 결과, 공유 상태가 여기에 포함됩니다. 슈퍼바이저 패턴에서는 모든 통신이 슈퍼바이저를 거칩니다. 스웜에서는 에이전트끼리 직접 넘길 수 있습니다. MCP(에이전트와 도구 사이)나 에이전트 간 프로토콜 같은 표준은 서로 다른 에이전트와 프레임워크가 함께 작동하도록 돕습니다. 홉이 하나 추가될 때마다 지연 시간과 토큰이 늘어나므로, 에이전트 팀은 작업에 필요한 만큼만 작게 유지하세요.

### 워크플로 오케스트레이션

**오케스트레이션**은 단계의 순서를 정하고, 오류와 재시도를 처리하며, 사람의 승인 같은 체크포인트를 강제합니다. 어떤 단계는 모델의 추론에 맡기는 것이 좋고, 어떤 단계는 코드에 고정해야 합니다. 예를 들어 결제 단계는 모델이 무엇을 계획하든 항상 확인 단계 뒤에 와야 합니다.

### AWS 서비스의 역할

- **Amazon Bedrock AgentCore**: 어떤 프레임워크와 모델로 만든 에이전트든 안전하게 대규모로 배포하고 운영하는 플랫폼입니다. 서비스로는 Runtime(세션 격리를 갖춘 서버리스 호스팅), Memory, Gateway(도구와 MCP), Identity, Policy, Observability, Evaluations가 있습니다.
- **Strands Agents**: 코드로 에이전트를 작성하는 오픈 소스 SDK이며, MCP 지원과 AWS 연동을 제공합니다.
- **Amazon Bedrock Agents**: 이전부터 있던 관리형 에이전트 기능으로, 현재는 Agents Classic이라고 부릅니다. AWS는 더 이상 새 가입을 받지 않으며, 새로 만드는 경우에는 AgentCore와 Strands Agents를 안내합니다. 기존 사용자는 계속 사용할 수 있습니다.

## 실무 작동 방식

아키텍처 팀은 재예약 어시스턴트의 설계를 스케치합니다.

```text
재예약 어시스턴트: 설계 스케치 (ARCH-907)

프레임워크    Strands Agents (Python), AgentCore Runtime에 배포
모델          Amazon Bedrock의 FM
에이전트      supervisor          -> 요청을 라우팅
              booking_agent       -> get_booking, search_flights, change_booking
              payment_agent       -> quote_fare_difference, charge_card
              comms_agent         -> send_email
도구          기존 예약 REST API + 결제 Lambda -> AgentCore Gateway를 통해 MCP 도구로 노출
메모리        단기: 현재 대화
              장기: 좌석 선호도, 자주 가는 노선 (옵트인, 12개월 보관)
통제          change_booking과 charge_card는 고객의 명시적 확인이 필요
              정책: 에이전트는 로그인한 고객이 소유한 예약만 변경할 수 있음
              대화당 재예약 최대 1회, 건당 금액 한도 적용
관측성        모든 도구 호출을 추적 (누가, 무엇을, 매개변수, 결과)
```

### 샘플 실행

```text
고객: 금요일 항공편을 토요일 오전으로 옮겨 주실 수 있나요?
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD 금 18:05
booking_agent: search_flights(LHR, MAD, Sat) -> 07:40, 10:15
에이전트: 토요일 07:40과 10:15 항공편을 찾았습니다. 10:15 항공편의 운임 차액은 35.00입니다. 변경할까요?
고객: 네, 10:15로 해 주세요.
supervisor -> payment_agent: quote_fare_difference -> 35.00, charge_card (확인됨) -> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(새 일정) -> OK
```

### 보안 책임자에게 답하기

에이전트는 자신에게 주어진 도구만 호출할 수 있습니다. 이 도구들은 로그인한 고객의 예약으로 범위가 제한되고, 변경에는 확인이 필요하며, 모델 바깥의 정책이 그 밖의 모든 동작을 막습니다. 모든 호출은 추적됩니다. 모델은 추론하지만, 무엇을 허용할지는 결정적인 통제 장치가 정합니다.

:::predict 재예약 도우미가 토요일 항공편 두 편과 운임 차액을 찾았지만, 고객은 항공편을 선택하거나 요금 결제를 승인하지 않았습니다. 에이전트는 다음에 무엇을 해야 합니까?
선택지와 금액을 제시한 뒤, 변경 또는 결제 도구를 호출하기 전에 명시적인 확인을 기다려야 합니다. 도구 접근은 로그인한 고객의 예약으로 제한하고, 정책 적용과 추적은 모델 외부에서 시행해야 합니다. 유창한 계획은 고객의 승인을 뜻하지 않습니다.
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "예약 변경 통제하기",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "고객이 금요일 항공편을 변경해 달라고 요청했습니다. 예약 조회 결과 토요일 좌석 두 개와 서로 다른 운임 금액이 나왔습니다. 예약을 변경하기 전에 도우미는 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "가장 이른 항공편을 선택하고 지금 예약 변경을 제출합니다.",
          "verdict": "avoid",
          "outcome": "도우미가 고객 승인 없이 예약을 변경합니다.",
          "explain": "모델은 일반적인 요청을 특정 항공편과 운임에 대한 승인으로 간주해서는 안 됩니다."
        },
        {
          "label": "이용 가능한 두 항공편과 운임 차액을 모두 보여 주고 고객에게 선택을 요청합니다.",
          "verdict": "best",
          "outcome": "고객은 충분한 정보를 바탕으로 선택하는 데 필요한 내용을 받습니다.",
          "explain": "읽기 전용 검색으로 예약을 변경하지 않고도 다음 단계를 판단할 정보를 얻을 수 있습니다.",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "고객이 10:15 항공편을 선택했지만 안내된 운임 차액은 승인하지 않았습니다. 결제 및 예약 도구를 실행하기 전에 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "항공편 선택을 운임 차액 청구 승인으로 간주합니다.",
          "verdict": "avoid",
          "outcome": "금액에 대한 명시적 승인 없이 요금이 청구될 수 있습니다.",
          "explain": "항공편 선택은 별도의 결제 절차에 대한 확인이 아닙니다."
        },
        {
          "label": "정확한 운임 차액을 알리고 변경이나 청구를 하기 전에 명시적인 확인을 기다립니다.",
          "verdict": "best",
          "outcome": "실행 전에 승인된 금액과 예약 변경 내용을 확인할 수 있습니다.",
          "explain": "확인 절차로 부작용을 일으키는 도구의 실행을 통제하는 동시에 정책에 따라 예약과 청구 범위를 제한합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **"혹시 몰라서" 광범위한 도구를 에이전트에 주기.** 도구마다 공격 표면이 생깁니다. 사용자 범위에 맞춰 최소한의 도구만 주세요.
- **안전을 프롬프트에만 의존하기.** 지시는 무시되거나 조작될 수 있습니다. 제한은 코드와 모델 바깥의 정책으로 강제하세요.
- **MCP를 모델로 여기기.** MCP는 에이전트를 도구와 데이터에 연결하는 프로토콜이며, AI 모델이 아닙니다.
- **모든 것을 장기 메모리에 저장하기.** 사용자에게 도움이 되는 정보만, 동의와 보존 기한이 있는 상태로 저장하세요.
- **단순한 작업에 큰 멀티 에이전트 팀 만들기.** 인수인계가 한 번 생길 때마다 토큰, 지연 시간, 실패 지점이 늘어납니다.
:::

:::exam-lens 시험 핵심 포인트
- 에이전트 루프를 설명할 수 있어야 합니다. 계획, 도구 호출, 관찰, 반복입니다.
- MCP가 무엇이며, 에이전트를 외부 시스템에 연결하는 데 어떤 역할을 하는지 설명할 수 있어야 합니다.
- 에이전트의 단기 메모리와 장기 메모리를 비교할 수 있어야 합니다.
- 멀티 에이전트 패턴(슈퍼바이저, 워크플로, 스웜)을 알아보고, 언제 써야 하는지 알아야 합니다.
- AgentCore, Strands Agents가 AWS에서 에이전트를 만드는 데 맡는 역할을 알아야 합니다.
:::

## 요약

- 에이전트는 FM으로 계획을 세우고, 도구를 루프 안에서 호출해 목표에 도달합니다.
- MCP는 에이전트가 도구와 데이터 소스를 찾고 호출하는 방식을 표준화합니다.
- 단기 메모리는 현재 세션을 담고, 장기 메모리는 세션을 넘어 사실을 보존합니다.
- 멀티 에이전트 시스템은 슈퍼바이저, 워크플로 또는 스웜 아래에서 전문 에이전트에게 작업을 나눕니다.
- Bedrock AgentCore는 메모리, 게이트웨이, 자격 증명, 정책, 관찰 기능으로 에이전트를 실행하며, Strands Agents는 오픈 소스 SDK입니다.
