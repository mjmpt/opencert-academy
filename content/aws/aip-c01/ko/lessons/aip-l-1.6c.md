---
id: aip-l-1.6c
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: ko
title: 프롬프트 체인, Amazon Bedrock Flows, 세션 및 Step Functions
summary: Amazon Bedrock Flows와 AWS Step Functions로 다단계 생성형 AI 워크플로를 오케스트레이션하고, Bedrock 세션 관리 API로 대화 체크포인트를 저장하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
  title: Build an end-to-end generative AI workflow with Amazon Bedrock Flows
  checked: 2026-12-06
  expect:
  - working draft of the flow
  - routing configuration of the alias
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows-how-it-works.html
  title: How Amazon Bedrock Flows works
  checked: 2026-12-06
  expect:
  - connecting nodes
  - Node types for your flow
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
  title: Store and retrieve conversation history and context with session management APIs
  checked: 2026-12-06
  expect:
  - PutInvocationStep API operations
  - BedrockSessionSaver class
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
  title: Invoke and customize Amazon Bedrock models with Step Functions
  checked: 2026-12-06
  expect:
  - Amazon Bedrock optimized integration
  - Task state definition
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
한 여행 기술 회사는 단일 턴 프롬프트를 넘어 두 가지 복잡한 워크플로로 나아가고 있습니다. 첫 번째 워크플로는 프롬프트 생성, 승인된 여행 일정에 대한 Knowledge Base 조회, 확인 이메일을 보내는 AWS Lambda 함수를 연결하며, 클라이언트 코드를 변경하지 않고도 안전한 버전 롤아웃과 롤백이 필요합니다. 두 번째 워크플로는 LangGraph로 만든 다중 턴 여행 일정 빌더를 구동합니다. 이 빌더는 대화 중간에 일시 중지하고, 연결이 끊겨도 살아남으며, 모든 단계에서 텍스트와 이미지 입력을 체크포인트로 저장하고, 여행자에게 선호 사항을 다시 묻지 않고도 재개할 수 있어야 합니다. 동시에, 이미 AWS Step Functions로 구축된 운영 배치 파이프라인은 256KiB를 넘는 대용량 JSON 페이로드로 Amazon Bedrock을 호출해야 합니다. 아키텍처의 각 부분에 대해 Amazon Bedrock Flows, AWS Step Functions, Amazon Bedrock 세션 관리 API 중에서 선택해야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon Bedrock Flows로 프롬프트 체인 오케스트레이션하기

**Amazon Bedrock Flows**를 사용하면 파운데이션 모델, 프롬프트, Knowledge Base, AWS Lambda 같은 AWS 서비스를 연결하여 엔드투엔드 생성형 AI 워크플로를 만들 수 있습니다. 콘솔의 시각적 빌더나 API(`CreateFlow`, `UpdateFlow`, `InvokeFlow`)를 사용합니다. Flow의 각 단계는 **노드**이며, 한 노드의 출력을 다음 노드의 입력으로 라우팅하여 노드를 연결합니다. 이때 **표현식**을 사용하여 전체 입력에서 관련 부분을 추출합니다.

표준 Flow 수명 주기는 세 단계를 따릅니다.

1. **생성 및 연결.** IAM 권한을 정의하고, Lambda 함수, Knowledge Base, 프롬프트 같은 지원 리소스를 준비하고, 노드(프롬프트 노드, Knowledge Base 노드, Lambda 함수 노드 등)를 추가하고, 노드의 출력을 입력에 연결합니다.
2. **작업 초안 테스트.** 최근 편집이 Flow의 **작업 초안**에 적용되도록 Flow를 준비한 뒤, 샘플 입력으로 호출하여 출력을 검증합니다.
3. **변경 불가능한 버전 게시와 별칭 배포.** **버전**을 게시하여 Flow 정의의 변경 불가능한 스냅샷을 고정한 뒤, 그 버전을 가리키는 **별칭**을 만듭니다. 애플리케이션은 별칭에 대해 `InvokeFlow`를 호출합니다. 업그레이드나 롤백을 하려면 애플리케이션 코드를 다시 배포하지 않고 **별칭의 라우팅 구성**을 업데이트합니다.

Flow는 동기 호출과 비동기 Flow 실행, 교차 계정 Lambda 호출, 가드레일, 대화형 Flow를 모두 지원합니다. 요금은 각 노드가 호출하는 기반 리소스에 따라 달라집니다(예: 프롬프트 노드의 파운데이션 모델 사용량).

### AWS Step Functions 최적화 통합으로 오케스트레이션하기

워크플로가 이미 **AWS Step Functions** 상태 머신에 의존하고 있거나, 추론과 함께 세밀한 오케스트레이션이 필요하다면, Step Functions는 두 가지 API에 대해 **Amazon Bedrock 최적화 통합**을 제공합니다.

- **`InvokeModel`(`arn:aws:states:::bedrock:invokeModel`).** 텍스트, 이미지, 임베딩 모델에 대한 추론을 실행합니다. `ModelId`와 함께 `Body`(최대 256KiB이며 Step Functions 검증 없이 직접 전달) 또는 `Input`(`S3Uri`)을 전달해야 합니다. `Input`과 `Output`(`S3Uri`)은 네이티브 Bedrock API에는 없는 Step Functions 통합 필드입니다. 페이로드가 256KiB를 넘으면 `S3Uri`가 있는 `Input`을 사용하십시오(`ContentType`을 생략하면 Step Functions가 S3 입력으로부터 추론합니다). 큰 모델 응답을 S3에 쓰고 상태 출력 본문을 S3 참조로 대체하려면 `S3Uri`가 있는 `Output`을 지정하십시오.
- **`CreateModelCustomizationJob`과 `CreateModelCustomizationJob.sync`.** 동일한 API 필드를 사용하여, 요청-응답 또는 작업 실행(`.sync`) 통합 패턴 중 하나로 미세 조정 작업을 시작합니다.

보안을 위해 Step Functions는 콘솔에서 최소 권한 IAM 실행 역할을 생성하며, IAM 정책은 와일드카드를 쓰지 않고 특정 파운데이션 모델, 사용자 지정 모델, 또는 Provisioned 모델 ARN으로 범위를 제한할 것을 권장합니다. 사용자 지정 작업을 시작할 때는 `iam:PassRole`도 함께 권장합니다.

| 기능 | Amazon Bedrock Flows | AWS Step Functions + Bedrock | Bedrock 세션 관리 API |
|---|---|---|---|
| 주된 목적 | 프롬프트, KB, FM, Lambda를 시각적이고 API 기반으로 연결 | `InvokeModel` 또는 사용자 지정 작업을 호출하는 일반 AWS 워크플로 오케스트레이션 | 오픈 소스 프레임워크를 위한 영구 상태와 대화 체크포인트 |
| 핵심 추상화 | 노드, 표현식, 작업 초안, 변경 불가능한 버전, 별칭 | 상태 머신 `Task` 상태, `Body` 또는 `S3Uri` `Input`/`Output`, `.sync` 작업 | `CreateSession`, `CreateInvocation`, `PutInvocationStep`, `BedrockSessionSaver` |
| 페이로드 및 규모 한도 | 연결된 노드 서비스와 Flow 할당량에 따라 다름 | `Body` 최대 256KiB. 더 큰 페이로드는 `S3Uri` `Input`과 `Output` 사용 | 세션당 1,000개의 호출 단계, 단계당 50MB, 1시간 유휴 시간 제한, 30일 보관 |
| 내장 버전 관리 | 변경 불가능한 버전과 `InvokeFlow` 별칭 라우팅 | 상태 머신 버전과 별칭 | 관리형 세션 수명 주기(`EndSession`, `DeleteSession`) |

### 세션 관리 API로 대화 상태 관리하기

**LangGraph**나 **LlamaIndex** 같은 오픈 소스 프레임워크로 만든 생성형 AI 애플리케이션은, 다단계 대화를 위한 사용자 지정 데이터베이스 영속성 구축에 자주 어려움을 겪습니다. Amazon Bedrock **세션 관리 API**(미리 보기)는 체크포인트를 Bedrock에 직접 저장하여, 사용자 지정 상태 백엔드를 구축하거나 확장할 필요를 없앱니다.

세션 관리 API를 사용하면 애플리케이션은 다음을 할 수 있습니다.

- 반복 테스트와 사람이 개입하는 워크플로를 위해 워크플로 단계를 체크포인트로 저장합니다.
- 사용자가 문맥을 다시 입력하지 않아도, 중단되었거나 실패한 다단계 대화(텍스트와 이미지를 모두 포함)를 재개합니다.
- 워크플로 실패를 디버깅하기 위해 세션 로그를 확인합니다.

API 수명 주기는 여섯 가지 핵심 작업을 사용합니다(API/SDK 전용이며 AWS Management Console에서는 관리하지 않습니다).

1. **`CreateSession`**은 대화가 시작될 때 세션 ID를 초기화합니다.
2. **`CreateInvocation`**은 세션 안에서 관련 상호작용을 묶고, **`PutInvocationStep`**은 단계별로 세밀한 체크포인트(텍스트와 이미지)를 저장합니다.
3. **`GetSession`**, **`ListInvocations`**, **`GetInvocationStep`**은 재개하거나 디버깅하기 위해 메타데이터와 체크포인트 세부 정보를 가져옵니다.
4. **`EndSession`**은 대화를 완료로 표시하여 데이터는 계속 읽을 수 있지만 새 단계는 추가할 수 없게 하며, **`DeleteSession`**은 세션과 모든 데이터를 삭제합니다.

LangGraph 애플리케이션에서는 `langgraph_checkpoint_aws.saver`의 **`BedrockSessionSaver`** 클래스(LangGraph `CheckpointSaver`의 사용자 지정 구현)를 사용하십시오. **Amazon Bedrock Agents**와의 아키텍처 차이를 기억하십시오. Bedrock Agents를 사용하면 서비스가 `InvokeAgent`의 `sessionId` 파라미터를 사용하여 대화 기록을 자동으로 관리하므로, 독립형 세션 관리 API를 호출할 필요가 없습니다.

### 세션의 보안, 암호화, 할당량

세션은 Amazon Bedrock 리소스이므로 접근은 IAM 정책으로 제어합니다. 기본적으로 Amazon Bedrock은 AWS 관리형 키를 사용하여 세션 데이터와 메타데이터를 암호화합니다. 또는 세션을 만들 때 **고객 관리형 AWS KMS 키**를 지정할 수 있습니다(세션을 만드는 IAM 사용자나 역할에 해당 KMS 키를 사용할 권한이 있어야 합니다). 장기 실행 워크플로를 설계할 때는 문서화된 할당량을 염두에 두십시오.

- **세션당 모든 호출에 걸친 최대 호출 단계 수:** 1,000단계
- **호출 단계당 최대 크기:** 50MB
- **IdleSession 시간 제한:** 1시간
- **보관 기간:** 세션 데이터는 30일 후 자동으로 삭제됩니다.

## 실무 작동 방식

256KiB를 넘는 페이로드로 AWS Step Functions에서 Amazon Bedrock을 호출하는 운영 배치 파이프라인의 경우, 상태 머신은 인라인 `Body` 대신 `Input`과 `Output`의 `S3Uri` 필드를 가진 Amazon Bedrock 최적화 통합 `Task` 상태를 사용합니다. 더 작은 인라인 프롬프트의 경우에는 `Task` 상태가 `Body`를 직접 전달합니다. 아래는 최적화 통합에 문서화된 `Input`과 `Output` S3 확장을 사용하는 유효한 Step Functions `Task` 상태 정의입니다.

```json
{
  "Type": "Task",
  "Resource": "arn:aws:states:::bedrock:invokeModel",
  "Arguments": {
    "ModelId": "cohere.command-text-v14",
    "Input": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/requests/large-prompt.json"
    },
    "Output": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/responses/large-output.json"
    },
    "Accept": "application/json"
  },
  "End": true
}
```

한편 LangGraph로 만든 대화형 일정 워크플로는 `BedrockSessionSaver`(`CreateSession`, `CreateInvocation`, `PutInvocationStep`으로 뒷받침됨)를 사용하여 목적지를 업데이트할 때마다 텍스트와 이미지 체크포인트를 저장합니다. 이메일 확인 파이프라인은 별칭 뒤에서 프롬프트 노드, Knowledge Base 노드, Lambda 함수 노드를 연결하는 Amazon Bedrock Flow로 실행되므로, 버전을 업그레이드할 때는 별칭의 라우팅 구성만 조정하면 됩니다.

:::predict Step Functions 요청 본문이 256 KiB보다 크고, LangGraph 대화는 중단된 이미지 체크포인트 이후 재개되어야 합니다. 어떤 저장 및 오케스트레이션 방식을 선택해야 합니까?
크기가 큰 모델 요청과 응답에는 최적화된 Bedrock 통합의 `Input` 및 `Output` `S3Uri` 필드를 사용합니다. LangGraph 체크포인트에는 프레임워크의 `BedrockSessionSaver`와 Bedrock Session Management API를 사용합니다. 첫 요구사항은 Step Functions 작업을 통한 페이로드 전송에 관한 것으로, 인라인 `Body` 제한은 256 KiB입니다. 둘째 요구사항은 단일 추론 페이로드가 아니라 이미지 체크포인트를 포함한 영구 대화 상태에 관한 것입니다. 두 책임을 구분합니다. 세션을 영구 기록으로 간주하기 전에 보존 기간과 quota를 확인하고, customer managed encryption을 설정한 경우 생성 역할에 선택한 KMS key 권한을 부여합니다. Flow alias로 워크플로 버전을 관리할 수 있지만 세션 체크포인트 저장을 대신하지는 않습니다.
:::

```oca-lab
{
  "id": "aip16c-branch-01",
  "type": "branch",
  "title": "대용량 워크플로 요청 전달",
  "start": "payload",
  "nodes": {
    "payload": {
      "prompt": "Step Functions Bedrock 작업이 300 KiB 프롬프트를 받고 큰 응답도 기록해야 합니다. 작업은 데이터를 어떻게 전달해야 합니까?",
      "choices": [
        {
          "label": "요청과 응답을 S3에 저장하고 Input 및 Output S3Uri 필드를 사용합니다.",
          "verdict": "best",
          "outcome": "작업이 문서화된 대용량 페이로드 경로를 사용합니다.",
          "explain": "인라인 Body 제한은 256 KiB입니다.",
          "next": "state"
        },
        {
          "label": "전체 요청을 인라인 Body 필드에 유지합니다.",
          "verdict": "avoid",
          "outcome": "작업이 인라인 페이로드 제한을 초과합니다.",
          "explain": "요청 크기가 256 KiB보다 큽니다."
        }
      ]
    },
    "state": {
      "prompt": "이후 LangGraph 대화가 이미지 검토 중 중단되어 나중에 재개해야 합니다. 애플리케이션은 대화 체크포인트에 무엇을 사용해야 합니까?",
      "choices": [
        {
          "label": "Flow 버전을 하나 더 게시하고 대화 상태가 보존되기를 기대합니다.",
          "verdict": "avoid",
          "outcome": "워크플로 버전은 필요한 체크포인트를 제공하지 않습니다.",
          "explain": "Flow 버전 관리와 세션 보존은 서로 다른 역할을 합니다."
        },
        {
          "label": "Session Management API와 함께 BedrockSessionSaver를 사용합니다.",
          "verdict": "best",
          "outcome": "프레임워크가 체크포인트 상태를 저장하고 재개할 수 있습니다.",
          "explain": "세션 단계에는 텍스트와 이미지가 포함될 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Step Functions `Body`에 256KiB를 넘는 페이로드를 전달하는 것.** 최적화된 `InvokeModel`의 `Body` 파라미터는 페이로드를 256KiB로 제한합니다. 더 큰 입력에는 `Input`의 `S3Uri` 필드를, 응답을 S3로 넘기려면 `Output`의 `S3Uri` 필드를 사용하십시오.
- **AWS Management Console에서 Bedrock 세션을 관리하려고 하는 것.** 세션 관리 API는 Amazon Bedrock API와 AWS SDK를 통해서만 접근할 수 있으며, 콘솔에서는 접근할 수 없습니다.
- **`EndSession` 이후에 `PutInvocationStep`을 호출하는 것.** 세션을 종료하면 읽기 전용 검사와 디버깅을 위해 고정됩니다. 종료된 뒤에는 호출이나 단계를 더 추가할 수 없습니다.
- **Amazon Bedrock Agents에 사용자 지정 세션 관리 호출을 만드는 것.** Bedrock Agents는 `InvokeAgent`의 `sessionId`를 통해 대화 문맥을 자동으로 저장합니다. 독립형 세션 관리 API는 LangGraph나 LlamaIndex 같은 오픈 소스 프레임워크를 위한 것입니다.
- **암호화된 세션에 대한 KMS 권한을 간과하는 것.** 호출자의 IAM 자격 증명이 해당 키를 사용할 권한이 없으면, `CreateSession` 동안 고객 관리형 AWS KMS 키를 지정하는 작업은 실패합니다.
:::

:::exam-lens 시험 핵심 포인트
- **Amazon Bedrock Flows**(프롬프트, Knowledge Base, FM, Lambda를 표현식으로 연결하고, 작업 초안, 변경 불가능한 버전, `InvokeFlow` 별칭 라우팅을 사용하는 경우)와 **AWS Step Functions** 최적화 통합(`Body`가 256KiB 이하인 `InvokeModel` 또는 `S3Uri` `Input`/`Output`, 그리고 `CreateModelCustomizationJob.sync`를 사용하는 경우)을 언제 써야 하는지 구별해야 합니다.
- 세션 관리 API 워크플로(`CreateSession`, `CreateInvocation`, `PutInvocationStep`, `GetSession`/`ListInvocations`/`GetInvocationStep`, `EndSession`, `DeleteSession`)와 LangGraph용 `BedrockSessionSaver`를 알아야 합니다.
- 세션 할당량과 동작을 외워야 합니다. 세션당 1,000단계, 최대 단계 크기 50MB, 1시간 유휴 시간 제한, 30일 자동 보관, AWS 관리형 또는 고객 관리형 KMS 암호화가 여기에 해당합니다.
- Step Functions는 `Body` 안의 모델별 페이로드를 검증하지 않으며, 최소 권한 IAM 정책은 와일드카드가 아니라 정확한 파운데이션 또는 Provisioned 모델 ARN을 지정해야 한다는 것을 기억해야 합니다.
:::

## 요약

- Amazon Bedrock Flows는 표현식을 사용하여 프롬프트, Knowledge Base, Lambda 노드를 연결하며, `InvokeFlow`를 통한 안전한 롤아웃을 위해 변경 불가능한 버전과 별칭을 제공합니다.
- Step Functions는 `InvokeModel`(인라인 `Body` 최대 256KiB 또는 S3 `Input`/`Output`)과 `CreateModelCustomizationJob`(`.sync` 지원)을 통해 Bedrock과 통합됩니다.
- 세션 관리 API는 LangGraph(`BedrockSessionSaver`)나 LlamaIndex 같은 오픈 소스 에이전트 프레임워크를 위해 다단계 텍스트와 이미지 체크포인트를 영구 저장합니다.
- 세션은 IAM 접근 제어, 선택적 고객 관리형 KMS 암호화, 세션당 1,000단계와 50MB 한도, 1시간 유휴 시간 제한, 30일 보관 기간을 적용합니다.
- Amazon Bedrock Agents는 `InvokeAgent`의 `sessionId`를 통해 대화 상태를 자동으로 처리하며, 이는 독립형 세션 관리 API와는 별개입니다.
