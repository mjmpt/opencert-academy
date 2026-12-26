---
id: aip-l-2.5
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.5
lang: ko
title: '애플리케이션 통합 패턴: Step Functions, Bedrock Flows, 세션'
summary: Bedrock을 Step Functions 최적화 API와 통합하고, 버전과 별칭으로 Bedrock Flows를 만들고 배포하며, 세션으로 다단계 상태를 영속화하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
  title: Invoke and customize Amazon Bedrock models with Step Functions
  checked: 2026-12-06
  expect:
  - optimized integration
  - CreateModelCustomizationJob for Request Response
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
  title: Build an end-to-end generative AI workflow with Amazon Bedrock Flows
  checked: 2026-12-06
  expect:
  - immutable workflows
  - working draft of the flow
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
  title: Store and retrieve conversation history and context with session management APIs
  checked: 2026-12-06
  expect:
  - session management APIs
  - BedrockSessionSaver class
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
  title: Deploy a prompt to your application using versions in Prompt management
  checked: 2026-12-06
  expect:
  - draft version
  - snapshot of your prompt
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
한 금융 운영 팀에는 서로 다른 두 가지 생성형 AI 워크플로가 필요합니다. 첫 번째는 새로운 레이블된 공시 자료가 도착하면 사용자 지정 모델을 미세 조정한 뒤, 입력과 출력이 256 KiB를 넘는 수 메가바이트 규모의 컴플라이언스 PDF를 요약하는 야간 배치 파이프라인입니다. 두 번째는 LangGraph로 만든 대화형 고객 온보딩 어시스턴트입니다. 이 어시스턴트는 프롬프트 템플릿, 지식 베이스 조회, 캘린더 초대장을 이메일로 보내는 Lambda 함수를 연결하고, 자문가가 몇 시간 뒤에도 중단된 세션을 이어갈 수 있도록 대화 체크포인트를 저장합니다. 여러분은 AWS Step Functions 최적화 통합이 어디에 맞는지 정하고, Bedrock Flows와 Prompt management 버전을 안전하게 배포하고 롤백하는 방법을 정하고, Amazon Bedrock 세션 관리 API가 커스텀 데이터베이스 인프라 없이 내구성 있는 워크플로 상태를 저장하는 방식을 결정해야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon Bedrock과 AWS Step Functions 최적화 통합

AWS Step Functions는 Amazon Bedrock의 두 가지 작업, 즉 `InvokeModel`과 `CreateModelCustomizationJob`에 대한 최적화된 서비스 통합을 제공합니다. 이 최적화된 Task 상태 덕분에 상태 머신은 기본 호출을 위해 래퍼 Lambda 함수를 작성하지 않고도 모델 호출과 미세 조정 작업을 직접 오케스트레이션할 수 있습니다.

- **`InvokeModel`(`arn:aws:states:::bedrock:invokeModel`).** 텍스트, 이미지, 임베딩 모델의 추론을 실행합니다. `ModelId`와 `Body`(최대 `256 KiB`) 또는 `Input`(`{"S3Uri": "..."}`) 중 하나를 제공해야 하며, 둘 다 제공할 수는 없습니다. 페이로드가 256 KiB를 넘으면 `Input.S3Uri`로 프롬프트를 전달하세요. `Input`을 쓸 때 `ContentType`을 생략하면 Step Functions는 S3 객체의 콘텐츠 유형을 따릅니다. 마찬가지로 `Output.S3Uri`를 지정하면 모델 응답을 Amazon S3에 쓰고, 인라인 상태 출력을 그 S3 위치에 대한 참조로 바꿔서 상태 기록이 Step Functions 페이로드 한도 안에 머무르게 합니다. Step Functions는 `Body`의 모델별 내용을 검증하지 않는다는 점에 유의하세요.
- **`CreateModelCustomizationJob`과 `CreateModelCustomizationJob.sync`.** 기반 모델을 사용자 지정하는 미세 조정 작업을 만듭니다. 요청-응답 패턴에는 `CreateModelCustomizationJob`을, 작업 실행(`.sync`) 패턴에는 `CreateModelCustomizationJob.sync`를 사용하세요. 이렇게 하면 훈련이 끝날 때까지 Step Functions가 자동으로 기다립니다.

보안을 위해, 설계 시점에 모델 ID를 알고 있다면 상태 머신의 IAM 실행 역할을 와일드카드 대신 특정 모델 ARN으로 제한하세요. `InvokeModel` 상태에는 대상 `foundation-model` 또는 `provisioned-model` ARN에 대한 `bedrock:InvokeModel`이 필요합니다. 반면 `CreateModelCustomizationJob.sync`는 `bedrock:GetModelCustomizationJob`, `bedrock:StopModelCustomizationJob`, 그리고 사용자 지정 서비스 역할에 대한 `iam:PassRole`도 필요합니다.

### Amazon Bedrock Flows와 불변 배포

Amazon Bedrock Flows를 사용하면 개발자가 시각적으로 또는 프로그래밍 방식으로 프롬프트, 파운데이션 모델, 지식 베이스, AWS Lambda 함수를 연결하여 엔드투엔드 생성형 AI 워크플로를 만들고, 노드 사이에서 데이터를 전달할 수 있습니다. AWS 가이드에 문서화된 예로는 팀 주소를 지식 베이스에서 조회하고 Lambda 노드로 초대장을 보내는 작업, 문서와 로그의 오류를 진단하는 작업, 판매 지표를 보고서로 집계하는 작업, 데이터 세트 수집 실패를 요약하는 작업이 있습니다. Flows는 비동기 실행(`flow executions`), 가드레일, 대화형 상호작용, 교차 계정 Lambda 호출을 지원합니다.

Flows는 안전한 롤아웃과 롤백을 위해 엄격한 세 단계 배포 수명 주기를 따릅니다:

1. **생성 및 준비.** 플로 이름, 설명, IAM 권한, 기반 노드 리소스(예: Lambda 함수)를 정의하고, 노드 출력을 하위 입력에 연결한 뒤, 작업 초안을 준비하여 반복 테스트에서 변경 사항이 반영되도록 합니다.
2. **불변 버전 게시.** 테스트가 끝나면 버전을 게시합니다. 버전은 생성 시점의 플로 정의에 대한 불변 스냅샷을 담습니다.
3. **별칭을 통한 배포.** 테스트된 버전을 가리키는 별칭을 만들고, 애플리케이션이 그 별칭에 대해 `InvokeFlow`를 호출하도록 구성합니다. 더 새로운 버전으로 올리거나 이전 버전으로 되돌리려면 애플리케이션 코드를 다시 배포하지 않고 별칭의 라우팅 구성만 업데이트하면 됩니다.

Prompt management는 이와 보완적인 버전 모델을 씁니다. 편집을 저장하면 가변 초안 버전이 업데이트되고, 게시하면 불변 버전 스냅샷이 만들어져서, 애플리케이션이 구성을 비교하고 프롬프트 버전 사이를 안전하게 전환할 수 있습니다.

### Amazon Bedrock 세션 관리 API로 상태 영속화하기

Bedrock Agents는 `InvokeAgent`의 에이전트 전용 `sessionId`를 통해 대화 문맥을 자동으로 추적하지만, LangGraph나 LlamaIndex 같은 오픈 소스 프레임워크로 만든 애플리케이션에는 사람이 개입하는 일시 정지, 다단계 워크플로, 장애 사이에 내구성 있는 체크포인트가 자주 필요합니다. Amazon Bedrock 세션 관리 API(미리 보기)는 직접 데이터베이스 계층을 만들거나 확장하지 않고도 관리형 상태와 문맥 영속성을 제공합니다. 세션은 AWS Management Console이 아니라 Bedrock API와 AWS SDK로만 관리된다는 점에 유의하세요.

세션 수명 주기는 네 가지 작업으로 이루어집니다:

1. 대화가 시작되면 **세션을 생성**합니다(`CreateSession`). 세션 ID를 받거나 지정합니다.
2. `CreateInvocation`으로 관련된 턴을 묶고, `PutInvocationStep`으로 세분화된 상태 스냅샷(텍스트와 이미지 모두 지원)을 **상호작용과 체크포인트로 저장**합니다.
3. `GetSession`, `ListInvocations`, `GetInvocationStep`으로 **문맥을 가져오고 실패를 점검**합니다.
4. `EndSession`(쓰기를 동결하되 내용은 읽을 수 있게 유지)이나 `DeleteSession`(세션과 저장된 모든 데이터를 제거)으로 **세션을 종료하거나 삭제**합니다.

LangGraph 애플리케이션의 경우 `langchain-aws`의 `langgraph_checkpoint_aws.saver`에 있는 `BedrockSessionSaver` 클래스가 이 API 위에서 LangGraph의 `CheckpointSaver`를 직접 구현합니다. 접근은 IAM으로 제어되며, 데이터와 메타데이터는 기본적으로 AWS 관리형 키로 암호화됩니다. 또는 고객 관리형 AWS KMS 키(호출자의 KMS 권한이 필요함)로 암호화할 수도 있습니다. 네 가지 서비스 할당량을 염두에 두세요. 세션 내 모든 호출을 합쳐 최대 1,000개의 호출 단계, 호출 단계당 최대 50MB, 1시간의 유휴 세션 시간 초과(`IdleSession Timeout`), 30일 보존 기간 뒤 자동 삭제입니다.

### Flows, Step Functions, Lambda 노드 조합하기

Step Functions와 Bedrock Flows 중에서 고르는 기준은 통합 범위입니다. 생성형 AI 단계가 더 큰 AWS 인프라 파이프라인 안에 있을 때는 Step Functions가 강점을 보입니다. 예를 들어 학습 후 검증 전에 `CreateModelCustomizationJob.sync`를 실행하거나, 256 KiB를 넘는 S3 페이로드를 `InvokeModel`에 전달하는 경우입니다. 프롬프트, 지식 베이스, 가드레일, 가벼운 Lambda 연결 노드(예: CRM 레코드 가져오기, 초대장 보내기, 리소스 업데이트)를 체이닝하면서 버전이 관리되고 별칭으로 라우팅되는 `InvokeFlow` 엔드포인트 뒤에 두고 싶을 때는 Bedrock Flows가 강점을 보입니다.

## 실무 작동 방식

야간 배치 컴플라이언스 파이프라인에서는 Step Functions `Task` 상태를 사용하고, Bedrock 최적화 `invokeModel` 통합을 쓰며, `Input`과 `Output`을 모두 Amazon S3 URI로 지정하여 256 KiB를 넘는 페이로드가 상태 기록을 거치지 않게 합니다:

```json
{
  "Comment": "Batch compliance summarization via Bedrock S3 integration",
  "StartAt": "SummarizeFiling",
  "States": {
    "SummarizeFiling": {
      "Type": "Task",
      "Resource": "arn:aws:states:::bedrock:invokeModel",
      "Arguments": {
        "ModelId": "amazon.titan-text-express-v1",
        "ContentType": "application/json",
        "Accept": "application/json",
        "Input": {
          "S3Uri": "{% 's3://compliance-inputs-111122223333/' & $states.input.fileKey %}"
        },
        "Output": {
          "S3Uri": "{% 's3://compliance-outputs-111122223333/' & $states.input.outputKey %}"
        }
      },
      "End": true
    }
  }
}
```

이 상태 머신에는 범위가 정해진 IAM 정책을 연결하세요. `arn:aws:bedrock:us-east-1::foundation-model/amazon.titan-text-express-v1`에 대한 `bedrock:InvokeModel`(와일드카드 회피)과, 두 버킷에 대한 S3 읽기 및 쓰기 권한을 부여합니다. LangGraph 온보딩 어시스턴트의 경우 `BedrockSessionSaver`를 인스턴스화하여 각 단계마다 체크포인트를 저장하고, 지식 베이스와 Lambda로 이메일 초대장을 보내는 단계는 Bedrock Flow 별칭을 호출합니다. 그러면 프롬프트나 플로 업데이트를 코드 배포가 아니라 별칭 라우팅 변경으로 반영할 수 있습니다.

### 통합 및 상태 옵션 비교

| 메커니즘 | 주요 용도 | 상태 또는 페이로드 처리 | 배포 및 수명 주기 |
|---|---|---|---|
| Step Functions `bedrock:invokeModel` | 인프라 워크플로와 대용량 배치 페이로드 | `Body`는 최대 256 KiB, 또는 `Input`/`Output`의 `S3Uri`로 S3 사용 | 상태 머신 버전과 IAM 실행 역할 |
| Step Functions `CreateModelCustomizationJob.sync` | 자동화된 모델 미세 조정 파이프라인 | 다음 상태로 넘어가기 전에 작업 완료를 기다림 | `GetModelCustomizationJob`, `StopModelCustomizationJob`, `iam:PassRole` 필요 |
| Amazon Bedrock Flows | 프롬프트, KB, FM, Lambda 노드 체이닝 | 연결된 그래프 노드 사이로 데이터 전달 | 작업 초안 -> 불변 버전 -> 별칭 라우팅(`InvokeFlow`) |
| Prompt management 버전 | 프롬프트 템플릿 재사용과 관리 | 가변 초안 대 불변 버전 스냅샷 | 앱이나 Flows에서 프롬프트 ARN과 버전을 참조 |
| Bedrock 세션 관리 API | LangGraph 또는 LlamaIndex의 영속 상태 | 최대 1,000 단계(각 50MB), 1시간 유휴, 30일 보존 | API와 SDK 전용(콘솔 없음); `EndSession`은 쓰기를 동결 |

:::predict 증거: 팀은 반복 가능한 프롬프트 작업 흐름이 필요하지만 현재 프롬프트를 콘솔에서 직접 수정하며 애플리케이션을 릴리스하지 않았는데도 프로덕션 동작이 바뀌었습니다. 팀은 무엇을 변경해야 합니까?
프롬프트를 버전 관리에 넣고 애플리케이션이 승인된 프롬프트 버전을 참조하게 합니다. 변경된 버전을 대표 입력으로 테스트한 뒤 배포하고, 롤백을 위해 이전 버전을 계속 사용할 수 있게 둡니다. 이렇게 하면 검토자가 변경 범위를 명확히 파악하고, 추적되지 않는 콘솔 수정과 프롬프트 반복 작업을 분리할 수 있습니다.
:::

```oca-lab
{
  "id": "prompt-release",
  "type": "branch",
  "title": "프롬프트 변경 검토",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "지원 팀이 콘솔에서 Bedrock 프롬프트를 변경했습니다. 프로덕션에서 사용하기 전에 어떤 릴리스 단계를 거쳐야 합니까?",
      "choices": [
        {
          "label": "버전이 지정된 후보를 대표적인 지원 요청으로 비교한 다음 승인된 버전을 배포합니다.",
          "verdict": "best",
          "outcome": "검토자는 배포 전에 변경 사항과 결과를 확인할 수 있습니다.",
          "explain": "버전이 지정된 후보는 검토와 롤백의 기준점을 명확히 합니다.",
          "next": "second"
        },
        {
          "label": "초안을 즉시 프로덕션에 적용한 뒤 고객 반응을 살핍니다.",
          "verdict": "avoid",
          "outcome": "검토되지 않은 동작이 먼저 고객에게 노출됩니다.",
          "explain": "통제된 릴리스 결정 없이 초안이 변경될 수 있습니다."
        }
      ]
    },
    "second": {
      "prompt": "프롬프트 후보가 초기 검토를 통과했습니다. 릴리스 담당자는 다음에 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "검토된 버전을 배포하고 롤백을 위해 이전 버전을 보존합니다.",
          "verdict": "best",
          "outcome": "릴리스에는 승인된 대상과 복구 경로가 있습니다.",
          "explain": "검토 후 배포하며 이전 버전으로 복구할 수 있습니다.",
          "next": ""
        },
        {
          "label": "배포 전에 이전 버전을 삭제합니다.",
          "verdict": "avoid",
          "outcome": "롤백 대상 버전을 더는 사용할 수 없습니다.",
          "explain": "기존 버전을 보존하면 프로덕션 회귀 문제에서 복구하는 데 도움이 됩니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Step Functions `InvokeModel`에 `Body`와 `Input`을 함께 넘기는 것.** 최적화 통합은 둘 중 하나만 허용하며 둘 다 허용하지 않습니다. 페이로드가 256 KiB를 넘으면 항상 `Input.S3Uri`를 쓰세요.
- **Step Functions가 `Body` 내용을 검증해 줄 것이라고 기대하는 것.** Step Functions는 모델별 매개변수를 검증하지 않고 `Body`를 Bedrock에 그대로 전달하므로, 형식이 잘못된 페이로드는 호출 시점에 실패합니다.
- **프로덕션에서 Bedrock Flow의 작업 초안을 호출하는 것.** 항상 불변 버전을 게시하고 별칭이 그 버전을 가리키게 해야, 별칭 라우팅 구성을 바꿔서 업그레이드하거나 롤백할 수 있습니다.
- **Bedrock 세션을 AWS Management Console에서 찾는 것.** 세션 관리 API는 Bedrock API와 AWS SDK(또는 `BedrockSessionSaver`)로만 사용할 수 있으며, 콘솔에서는 쓸 수 없습니다.
- **`EndSession`과 `DeleteSession`을 혼동하는 것.** `EndSession`은 감사나 디버깅을 위해 기록을 읽을 수 있게 둔 채 새 쓰기를 막는 반면, `DeleteSession`은 세션과 그 모든 데이터를 제거합니다.
- **Step Functions 와일드카드 정책에서 `bedrock-runtime`을 간과하는 것.** 콘솔이 자동 생성하는 정책은 편리하지만, 운영 상태 머신은 `bedrock:InvokeModel`을 명시적인 모델 ARN으로 범위 제한해야 합니다.
:::

:::exam-lens 시험 핵심 포인트
- Step Functions 최적화 Bedrock 통합 두 가지(256 KiB `Body`를 쓰는 `InvokeModel`과 `Input`/`Output`의 `S3Uri`, 그리고 `CreateModelCustomizationJob` / `.sync`)와 각각 필요한 IAM 작업을 알아 두세요.
- Bedrock Flows와 Prompt management 수명 주기를 알아 두세요. 가변 작업 초안, 불변 게시 버전 스냅샷, `InvokeFlow` 업그레이드와 롤백을 위한 별칭 라우팅입니다.
- 세션 관리 API 워크플로(`CreateSession`, `CreateInvocation`, `PutInvocationStep`, `GetSession`, `ListInvocations`, `GetInvocationStep`, `EndSession`, `DeleteSession`)와 그 할당량(1,000 단계, 단계당 50MB, 1시간 유휴 시간 초과, 30일 보존)을 알아 두세요.
- LangGraph용 `BedrockSessionSaver`와, Bedrock Agents(`InvokeAgent`) 내부의 자동 `sessionId` 관리를 구분하세요.
:::

## 요약

- Step Functions 최적화 Bedrock 통합을 사용해 더 큰 AWS 파이프라인 안에서 `InvokeModel`(256 KiB를 넘으면 S3로 분리)과 `.sync` 미세 조정 작업을 오케스트레이션하세요.
- Bedrock Flows로 프롬프트, FM, 지식 베이스, Lambda 노드를 연결하고, 별칭 뒤에 불변 버전을 배포하여 코드 변경 없이 롤백하세요.
- 반복 작업에는 Prompt management 초안을, 프로덕션 안정성에는 불변 버전 스냅샷을 쓰세요.
- IAM 접근 제어와 KMS 암호화를 갖춘 다단계 텍스트 및 이미지 체크포인트를 영속화하려면 Bedrock 세션 관리 API(또는 LangGraph의 `BedrockSessionSaver`)를 쓰세요.
- 세션 한도인 1,000 단계, 단계당 50MB, 1시간 유휴 시간 초과, 30일 자동 삭제를 지키세요.
