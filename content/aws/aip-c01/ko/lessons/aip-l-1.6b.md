---
id: aip-l-1.6b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: ko
title: 프롬프트 관리, 버전 관리, 가드레일 및 CloudTrail 감사
summary: 변형이 있는 매개변수화된 프롬프트를 만들고, Converse와 Flows로 테스트하며, 버전으로 변경 불가능한 스냅샷을 배포하고, CloudTrail에서 사용량과 가드레일을 감사하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management.html
  title: Construct and store reusable prompts with Prompt management in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Prompt variant
  - Prompt builder
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
  title: Test a prompt using Prompt management
  checked: 2026-12-06
  expect:
  - promptVariables field
  - guardrailConfig field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
  title: Deploy a prompt to your application using versions in Prompt management
  checked: 2026-12-06
  expect:
  - draft version
  - snapshot of your prompt
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
  title: Monitor Amazon Bedrock API calls using CloudTrail
  checked: 2026-12-06
  expect:
  - advanced event selectors
  - stream-completion event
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
한 소프트웨어 플랫폼 팀은 현재 여섯 개의 마이크로서비스 저장소 안에 시스템 지시와 모델 설정을 하드코딩해 두고 있습니다. 제품 관리자가 어조를 조정하거나, 더 최신 모델로 바꾸거나, 안전 필터를 강화해 달라고 요청할 때마다 엔지니어는 코드를 수정하고, 컨테이너를 다시 빌드하고, 여섯 개 서비스를 모두 다시 배포해야 합니다. 한편 보안 감사자들은 프로덕션에서 어떤 프롬프트 버전이 실행되었는지, 어떤 IAM 주체가 호출했는지, 스트리밍 호출 중에 Amazon Bedrock Guardrails가 개입했는지를 증명해 달라고 요청했습니다. Amazon Bedrock Prompt management를 사용하여 프롬프트를 중앙화하고, 초안 테스트를 버전이 지정된 프로덕션 릴리스와 분리하며, 가드레일을 일관되게 연결하고, 감사자가 정확한 호출 및 가드레일 기록을 얻을 수 있도록 AWS CloudTrail 로깅을 구성해야 합니다.
:::

## 알아야 할 핵심 내용

### 프롬프트, 변수, 변형의 중앙화

Amazon Bedrock **Prompt management**를 사용하면 애플리케이션 코드에 프롬프트 텍스트를 넣지 않고도 워크플로 전반에서 프롬프트를 만들고, 편집하고, 저장하고, 재사용할 수 있습니다. **Prompt builder** 시각적 인터페이스(또는 API)로 프롬프트를 작성할 때는 모델, 추론 프로필, 또는 에이전트를 선택하고, 추론 파라미터를 구성하며, 실행 시점 자리 표시자로 **변수**를 삽입합니다.

Prompt management의 핵심 구성 요소는 다음과 같습니다.

- **변수.** 프롬프트 템플릿에 삽입된 자리 표시자입니다. 호출하는 쪽이 템플릿을 복제하지 않고도 사용 사례마다 서로 다른 실행 시점 값을 제공할 수 있습니다.
- **프롬프트 변형.** 같은 프롬프트의 대안 구성으로, 메시지 텍스트, 대상 모델, 또는 추론 구성이 다릅니다. 테스트 중에 변형을 나란히 실행하고, 가장 성능이 좋은 변형을 저장할 수 있습니다.
- **통합 경로.** 저장한 뒤에는 `modelId`에 ARN을 전달하여 모델 추론(`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`) 중에 관리형 프롬프트를 직접 호출하거나, `PromptNode`를 사용하여 Amazon Bedrock Flow 안에 연결할 수 있습니다.

### 프롬프트 테스트와 가드레일 연결

개발 중에는 구성 창에서 모델을 선택하고, 테스트 변수 창에 임시 값을 입력한 뒤 Run을 클릭하여 Prompt builder에서 프롬프트를 반복적으로 다듬습니다. 콘솔에 입력한 테스트 변수 값은 임시이며, 프롬프트를 저장할 때 함께 저장되지 않는다는 점에 유의하십시오.

Amazon Bedrock 런타임 API(`Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`)를 통해 관리형 프롬프트를 테스트하거나 호출할 때는, `modelId` 파라미터에 프롬프트 ARN(버전 포함)을 전달하고 `promptVariables`에 변수 값을 제공합니다. 템플릿이 이미 시스템 지시와 기본 메시지를 정의하고 있으므로, 관리형 프롬프트와 함께 `Converse` 또는 `ConverseStream`을 호출할 때는 특정 제한이 적용됩니다.

- 실행 시점 호출에서 `additionalModelRequestFields`, `inferenceConfig`, `system`, `toolConfig`를 전달할 수 없습니다. 이들은 관리형 프롬프트 구성에 속하기 때문입니다.
- 요청에 `messages` 필드를 포함하면, 그 메시지는 관리형 프롬프트에 저장된 메시지 뒤에 덧붙습니다.
- `guardrailConfig` 필드를 포함하면, 가드레일은 전체 프롬프트를 평가합니다. 반면 `ContentBlock` 안에 `guardContent` 블록을 포함하면, 가드레일은 표시된 블록만 평가합니다.

또한 Flow 안에서(`promptArn`을 지정한 `PromptNode`를 포함하는 `CreateFlow` 또는 `UpdateFlow`, 그다음 `InvokeFlow`) 프롬프트를 테스트하거나, 에이전트를 테스트할 때(`inputText`와 함께 `InvokeAgent`) 프롬프트를 가져올 수도 있습니다.

### 버전 관리와 배포 수명 주기

프롬프트를 저장하면 **초안 버전**(작업 초안)이 만들어지거나 업데이트되며, 작성자는 프롬프트 메시지, 변형, 추론 설정을 자유롭게 수정할 수 있습니다. 구성이 품질 기준을 충족하면 **버전**을 만듭니다. 버전은 그 시점의 프롬프트를 변경 불가능한 스냅샷으로 기록합니다.

| 아티팩트 | 변경 가능성 | 일반적인 용도 | 운영상의 이점 |
|---|---|---|---|
| 초안 버전 | 변경 가능한 작업 사본 | 프롬프트 작성, 변형 비교, 임시 변수 테스트 | 실행 중인 애플리케이션에 영향을 주지 않고 안전하게 반복 작업 |
| 프롬프트 버전 | 변경 불가능한 스냅샷 | 버전이 지정된 ARN을 통한 프로덕션 `Converse` 또는 `InvokeModel` 호출 | 재현 가능한 동작과 스냅샷 사이의 빠른 전환 |
| 프롬프트 변형 | 프롬프트 내부의 대안 구성 | 텍스트, 모델, 파라미터의 나란한 비교 | 버전을 게시하기 전에 데이터 기반 선택 |

번호가 매겨진 버전을 만들면 버전끼리 나란히 비교하고, 서로 다른 애플리케이션 환경이 특정 버전 ARN을 가리키게 하고, 검증된 구성 사이를 빠르게 전환하며, 활성 초안을 건드리지 않고 더 이상 쓰지 않는 버전을 삭제할 수 있습니다.

### CloudTrail로 사용량과 가드레일 감사하기

AWS CloudTrail은 콘솔과 SDK에서 발생한 Amazon Bedrock API 활동을 기록하여, 각 호출을 누가 했는지(`userIdentity`, 루트, IAM 사용자, 임시 역할 자격 증명, AWS 서비스 포함), 소스 IP, 타임스탬프, 요청 파라미터, 리전을 보여 줍니다. 기본적으로 CloudTrail은 **관리 이벤트**(제어 평면 작업과 `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, `ListAsyncInvokes`)를 기록하며 최근 활동을 이벤트 기록에 보관합니다. 트레일을 만들면 리전 전반에 걸쳐 지속적인 로그를 Amazon S3로 전달합니다.

**데이터 이벤트**는 대량의 데이터 평면 호출이므로, CloudTrail은 기본적으로 이를 기록하지 않습니다. 특정 `resources.type` 값에 대해 **고급 이벤트 선택기**(`eventCategory` = `Data`)를 활성화해야 합니다(추가 요금 발생).

- **`AWS::Bedrock::Prompt`**는 `RenderPrompt`를 기록합니다. 이는 `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`을 위해 관리형 프롬프트가 렌더링될 때 발생하는 권한 전용 작업입니다.
- **`AWS::Bedrock::FlowAlias`**는 Flow 안에 배포된 프롬프트에 대한 `InvokeFlow` 호출을 기록합니다.
- **`AWS::Bedrock::Guardrail`**은 모델 호출 중에 수행된 가드레일 평가를 포함하여 `ApplyGuardrail` 이벤트를 기록합니다. 조직이 가드레일을 강제하고 호출자가 가드레일을 제공하지 않았다면, `guardrailIdentifier`와 `guardrailVersion`에 `ENFORCED` 표시가 나타납니다.
- **`AWS::Bedrock::AgentAlias`**와 **`AWS::Bedrock::KnowledgeBase`**는 에이전트와 검색 데이터 이벤트를 기록합니다.

감사와 대시보드에 중요한 CloudTrail의 미묘한 점이 두 가지 있습니다.

1. **다중 가드레일 귀속.** 하나의 호출을 여러 가드레일이 평가하면, `assessments`에는 가드레일마다 항목 하나가 들어가지만 순서는 보장되지 않으며 평가별 식별자도 없습니다. `action`은 결합된 결과를 보고하고, `resources`는 범위에 포함된 모든 가드레일을 나열합니다. 가드레일별 평가 귀속이 필요하면 가드레일 추적 출력을 사용하십시오.
2. **스트리밍 완료 이벤트.** `ConverseStream` 또는 `InvokeModelWithResponseStream`을 호출하면 `AwsApiCall` 이벤트가 생성되고, 스트림이 끝나면 두 번째 **`AwsServiceEvent`** 스트림 완료 이벤트가 추가로 생성됩니다(`serviceEventDetails.parentRequestId`로 연결). 이 이벤트는 `serviceEventDetails.AdditionalEventData.additionalEntries` 안에 `inputTokens`, `outputTokens`, `inferenceRegion`을 담습니다. 호출 횟수를 세거나 IAM/SCP 적용을 확인할 때는 항상 `eventType = "AwsApiCall"`로 필터링하십시오. `AwsServiceEvent`는 승인된 API 호출이 아니므로, 스트리밍 트래픽을 이중으로 집계하게 됩니다.

Amazon GuardDuty도 활성화되어 있으면 CloudTrail 로그를 자동으로 모니터링하며, 낯선 위치에서 가드레일을 비활성화하는 것 같은 의심스러운 Bedrock 작업에 대해 경보를 보냅니다.

## 실무 작동 방식

Prompt management에서 분류 프롬프트의 버전 `1`을 게시한 뒤, 마이크로서비스는 `converse`를 사용하여 `bedrock-runtime`을 통해 프롬프트를 호출합니다. 이때 `modelId`에 버전이 지정된 프롬프트 ARN을, `promptVariables`에 실행 시점 입력을, `guardrailConfig`에 안전 가드레일을 전달합니다.

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

response = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:1",
    promptVariables={
        "ticket_text": {"text": "Customer requests refund for duplicate invoice 9041."}
    },
    guardrailConfig={
        "guardrailIdentifier": "abcd1234efgh",
        "guardrailVersion": "1"
    }
)

print(response)
```

모든 관리형 프롬프트 렌더링, Flow 실행, 가드레일 평가를 CloudTrail에서 감사하기 위해, 보안 팀은 AWS CLI(`aws cloudtrail put-event-selectors`)를 사용하여 고급 데이터 이벤트 선택기를 구성합니다. `eventCategory`를 `Data`로 설정하고, `AWS::Bedrock::Prompt`, `AWS::Bedrock::FlowAlias`, `AWS::Bedrock::Guardrail` 리소스 타입을 선택합니다. CloudTrail 쿼리에서는 정확한 호출 횟수를 위해 `eventType = "AwsApiCall"`로 필터링하고, `AwsServiceEvent` 레코드를 `serviceEventDetails.parentRequestId`로 조인하여 스트리밍 `inputTokens`와 `outputTokens`를 대조합니다.

:::predict 사고 대응팀이 builder에서 관리형 triage 프롬프트를 수정했지만 운영 환경은 계속 이전 문구를 반환합니다. CloudTrail에는 stream 완료 기록이 별도 호출로 집계된 흔적도 있습니다. 담당자는 무엇을 확인해야 합니까?
운영 환경이 새로 게시된 변경 불가 프롬프트 버전을 참조하는지 확인하고, 변경이 승인되면 운영 환경 설정을 해당 버전 ARN으로 갱신합니다. 변경 가능한 초안은 서비스가 이미 사용하는 버전을 바꾸지 않습니다. 호출 총량을 계산할 때는 `AwsApiCall` 기록을 집계하고, 관련 `AwsServiceEvent`를 `serviceEventDetails.parentRequestId`로 연결해 token 사용량을 조정합니다. 완료 기록은 감사 근거로 유용하지만 승인된 API 호출이 하나 더 발생했다는 뜻은 아닙니다. 프롬프트 렌더링 및 가드레일 감사 세부 정보도 필요하다면 관련 고급 데이터 event selector가 활성화되어 있는지 확인합니다. 이 확인으로 프롬프트 내용을 무작정 바꾸지 않고 배포 선택과 감사 query 로직을 구분할 수 있습니다.
:::

:::warning 흔한 실수
- **`Converse`에서 관리형 프롬프트 ARN과 함께 `system`이나 `inferenceConfig`를 전달하는 것.** `modelId`가 관리형 프롬프트를 참조하면, 이 설정들은 프롬프트 버전 자체가 관리하므로 Amazon Bedrock이 `additionalModelRequestFields`, `inferenceConfig`, `system`, `toolConfig`를 거부합니다.
- **프로덕션 워크로드를 초안 버전으로 가리키는 것.** 누군가 Prompt builder에서 편집할 때마다 초안이 바뀝니다. 항상 변경 불가능한 버전 스냅샷을 게시하고, 프로덕션에서는 버전이 지정된 ARN을 참조하십시오.
- **콘솔의 테스트 변수가 유지되리라 기대하는 것.** Prompt builder의 테스트 변수 창에 입력한 값은 임시이며 프롬프트와 함께 저장되지 않습니다.
- **CloudTrail에서 스트리밍 호출을 이중으로 세는 것.** `ConverseStream`과 `InvokeModelWithResponseStream`은 `AwsApiCall`과 `AwsServiceEvent`를 모두 생성합니다. 둘 다 세면 호출량이 과대 집계되고 정책 적용을 잘못 해석하게 됩니다.
- **CloudTrail의 `assessments` 순서가 `resources` 순서와 일치한다고 가정하는 것.** 여러 가드레일이 한 호출을 평가하면, CloudTrail은 `assessments`의 어떤 항목이 어떤 가드레일에서 나왔는지 식별하지 않습니다. 대신 가드레일 추적 세부 정보를 확인하십시오.
:::

:::exam-lens 시험 핵심 포인트
- Prompt management가 프롬프트 템플릿, `promptVariables`, 프롬프트 변형(여러 모델과 파라미터 테스트), 변경 가능한 초안, 변경 불가능한 스냅샷(버전)을 어떻게 구분하는지 알아야 합니다.
- 관리형 프롬프트와 함께 쓰는 `Converse` / `ConverseStream`의 제한 사항을 기억해야 합니다. `system`, `inferenceConfig`, `toolConfig`, `additionalModelRequestFields`는 허용되지 않고, `messages`는 프롬프트 메시지 뒤에 덧붙으며, `guardrailConfig`는 `guardContent` 블록이 범위를 좁히지 않는 한 전체 프롬프트에 적용됩니다.
- 기본적으로 관리 이벤트(`InvokeModel`, `Converse`, 제어 평면 API)인 CloudTrail 이벤트와, 고급 이벤트 선택기가 필요한 데이터 이벤트(`AWS::Bedrock::Prompt`의 `RenderPrompt`, `AWS::Bedrock::FlowAlias`의 `InvokeFlow`, `AWS::Bedrock::Guardrail`의 `ApplyGuardrail`)를 구별해야 합니다.
- `AwsServiceEvent` 스트림 완료 이벤트의 작동 방식(`serviceEventDetails.parentRequestId`, `AdditionalEventData` 대문자 표기, `inputTokens`, `outputTokens`, `inferenceRegion`)을 기억하고, 호출 횟수와 IAM/SCP 확인을 위해 쿼리에서 `eventType = "AwsApiCall"`로 필터링해야 하는 이유를 알아야 합니다.
:::

## 요약

- Prompt management는 템플릿, 모델 선택, 추론 설정, 변수를 애플리케이션 코드 밖으로 중앙화합니다.
- 프롬프트 변형을 사용하면 버전 스냅샷으로 확정하기 전에 대안 메시지, 모델, 파라미터를 테스트하고 비교할 수 있습니다.
- `Converse`나 `InvokeModel`로 관리형 프롬프트를 호출할 때는 `modelId`에 프롬프트 ARN을, `promptVariables`에 실행 시점 입력을 전달하며, 선택적으로 `guardrailConfig` 보호를 붙입니다.
- 변경 불가능한 프롬프트 버전은 안전한 프로덕션 배포, 나란한 비교, 구성 사이의 깔끔한 전환을 가능하게 합니다.
- CloudTrail은 기본적으로 관리 이벤트를 기록하며, 데이터 이벤트 선택기를 활성화하면 `RenderPrompt`, `InvokeFlow`, `ApplyGuardrail`을 캡처합니다. `AwsServiceEvent` 레코드는 스트림이 끝난 뒤의 토큰 사용량을 전달합니다.
