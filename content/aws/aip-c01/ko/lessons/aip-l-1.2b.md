---
id: aip-l-1.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.2
lang: ko
title: 유연한 모델 전환, 교차 리전 추론 및 복원력 있는 워크플로
summary: AWS AppConfig와 추론 프로필로 모델 선택을 분리하고, 교차 리전 추론으로 여러 리전에 걸쳐 확장하며, AWS Step Functions에서 복원력 있는 오류 처리를 구축하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-06
  expect:
  - AI model invocation configurations
  - StartConfigurationSession
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Route model inference requests across AWS Regions with cross-Region inference
  checked: 2026-12-06
  expect:
  - Global cross-Region inference
  - additionalEventData.inferenceRegion
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/geographic-cross-region-inference.html
  title: Geographic cross-Region inference
  checked: 2026-12-06
  expect:
  - bedrock:InferenceProfileArn
  - CreateModelInvocationJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
  title: Set up a model invocation resource using inference profiles
  checked: 2026-12-06
  expect:
  - Application inference profiles
  - system-defined
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-06
  expect:
  - JitterStrategy
  - States.TaskFailed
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
한 글로벌 고객 지원 플랫폼에서 지난달 두 가지 장애가 발생했습니다. 첫째, 추론 트래픽이 급증하면서 `us-east-1`의 리전 용량 한도에 도달했고, 하드코딩된 모델 ID 때문에 전체 CI/CD 코드 배포 없이는 운영팀이 트래픽을 옮길 수 없었습니다. 둘째, 모델 엔드포인트가 시간 초과되자 오케스트레이션 워크플로가 지터를 두고 재시도하거나 더 가벼운 폴백 경로로 전환하는 대신 즉시 중단되었습니다. 이제 팀이 코드를 다시 배포하지 않고도 모델을 동적으로 전환하고, 규정 준수 규칙 안에서 여러 리전에 추론을 분산하며, AWS Step Functions에서 실패를 우아하게 처리할 수 있도록 모델 액세스를 재설계해야 합니다.
:::

## 알아야 할 핵심 내용

### AWS AppConfig로 모델 구성 분리하기

애플리케이션 코드 안에 모델 식별자와 추론 설정을 하드코딩하면 장애 대응이 느려집니다. AWS AppConfig를 사용하면 기능 플래그, 자유 형식 구성, AI 모델 호출 구성(모델 식별자, 추론 파라미터, 메시지, 사용자 지정 파라미터를 강하게 타입이 지정된 데이터로 저장), AI 프롬프트 구성(독립적이고 버전이 지정된 아티팩트로 관리)을 포함하여 코드를 다시 배포하지 않고 프로덕션에서 애플리케이션 동작을 업데이트할 수 있습니다.

AWS AppConfig는 유연성과 함께 내장된 안전 통제를 제공합니다.

- **검증기와 배포 전략.** 구문 및 의미 검증기가 롤아웃 전에 페이로드를 검사하고, 배포 전략은 변경 사항을 점진적으로 노출합니다.
- **자동 롤백.** AppConfig는 Amazon CloudWatch, Datadog, New Relic 및 기타 관측성 도구와 통합되어, 경보가 울리면 구성을 자동으로 롤백합니다.
- **빠른 검색.** EC2, Lambda, ECS 또는 EKS에서 실행되는 애플리케이션은 AWS AppConfig Agent가 노출하는 로컬 엔드포인트에서 캐시된 구성을 가져오거나, `StartConfigurationSession`과 `GetLatestConfiguration`을 통해 직접 가져옵니다.
- **실험.** 팀은 기능 플래그 처리를 사용하여 A/B 테스트와 점진적 롤아웃을 실행하고, 할당 데이터를 Amazon Redshift, Snowflake 또는 Databricks로 내보낼 수 있습니다.

### 라우팅과 비용 추적을 위한 추론 프로필

단일 리전 파운데이션 모델 ARN을 직접 호출하는 대신, AppConfig 구성은 Amazon Bedrock 추론 프로필을 참조할 수 있습니다. 추론 프로필은 모델과, 요청을 라우팅할 수 있는 하나 이상의 AWS 리전을 정의합니다. Amazon Bedrock은 두 가지 유형을 지원합니다.

- **교차 리전(시스템 정의) 추론 프로필.** AWS가 미리 정의하여, 모델에 대한 요청을 여러 리전에 분산합니다.
- **애플리케이션 추론 프로필.** 사용자가 만들며, CloudWatch에서 사용량 지표를 추적하고 태그를 통해 온디맨드 비용을 할당합니다. 애플리케이션 추론 프로필은 한 리전의 파운데이션 모델을 가리키거나, 여러 리전에 걸친 시스템 정의 교차 리전 추론 프로필을 가리킬 수 있습니다.

추론 프로필은 `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, 배치 작업(`CreateModelInvocationJob`), 에이전트(`CreateAgent`의 `foundationModel`), 지식 기반, 모델 평가, Prompt management, Bedrock Flows에 전달할 수 있습니다. 가격은 항상 API 호출이 이루어진 리전을 기준으로 계산되며, 추가 라우팅 요금은 없습니다. 추론 프로필은 현재 Provisioned Throughput을 지원하지 않는다는 점에 유의하십시오.

### 지리적 교차 리전 추론 vs 글로벌 교차 리전 추론

시스템 정의 교차 리전 추론 프로필을 선택할 때는 규정 준수와 비용 우선순위에 따라 지리적 라우팅과 글로벌 라우팅 중 하나를 결정합니다.

| 기능 | 지리적 교차 리전 추론 | 글로벌 교차 리전 추론 |
|---|---|---|
| 데이터 상주 | 지리적 경계 내(예: US, EU, APAC) | 전 세계 지원되는 AWS 상용 리전 어디든 |
| 라우팅 범위 | 지리적 프로필에 정의된 AWS 리전 | 지원되는 모든 AWS 상용 리전 |
| 비용 | 호출 리전의 표준 가격 | 약 10% 절감 |
| SCP 구성 | 모든 대상 리전을 허용하거나 `bedrock:InferenceProfileArn` 예외 추가 | `"aws:RequestedRegion": "unspecified"` 허용 |
| 가장 적합한 경우 | 데이터 상주 및 규정 준수 워크로드 | 지리적 제한 없이 비용 최적화 |

두 옵션 모두 트래픽은 AWS 네트워크에 머물고, 전송 중 암호화되며, 계정에서 대상 리전을 수동으로 활성화할 필요가 없습니다. CloudTrail은 원본 리전에서 모든 요청을 기록하며, 실제 추론이 실행된 위치는 `additionalEventData.inferenceRegion`에 표시됩니다. 남용 탐지 저장이 적용되는 모델의 경우, 프롬프트와 출력은 대상 리전에 저장됩니다.

지리적 교차 리전 추론에서는 IAM과 AWS Organizations 서비스 제어 정책(SCP)에 특히 주의하십시오. IAM 정책은 지리 접두사가 붙은 추론 프로필 ARN(예: `us.`)에 대해 `bedrock:InvokeModel`을 허용해야 하며, 원본 리전과 후보 대상 리전의 모든 파운데이션 모델 ARN에 대해서도 허용해야 합니다. 이때 `bedrock:InferenceProfileArn` 조건 키로 선택적으로 제한할 수 있습니다. `bedrock:InferenceProfileArn`은 파운데이션 모델 평가에는 채워지지만 추론 프로필 평가 자체에는 채워지지 않으므로, 리전 거부 SCP는 `bedrock:InferenceProfileArn`을 통해 교차 리전 라우팅을 예외 처리할 수 있으며, 다른 모든 AWS 서비스에 대해 대상 리전을 열어 둘 필요가 없습니다.

### Step Functions의 Retry 및 Catch로 복원력 있는 오케스트레이션 구현하기

교차 리전 추론을 사용하더라도 AWS는 가용성 목표를 달성하기 위해 애플리케이션에 제한된 재시도와 다중 리전 또는 다중 모델 폴백을 추가할 것을 권장합니다. AWS Step Functions에서 `Task`, `Parallel`, `Map` 상태는 복원력 있는 오류 처리와 워크플로 서킷 브레이커를 구현하기 위해 `Retry` 및 `Catch` 배열을 지원합니다.

- **지터를 포함한 제한된 재시도.** 각 재시도기는 `ErrorEquals`, `IntervalSeconds`, `MaxAttempts`, `BackoffRate`, 선택적 `MaxDelaySeconds`(지수 증가를 상한으로 제한), `JitterStrategy`(`FULL` 또는 `NONE`)를 지정합니다. `JitterStrategy`를 `FULL`로 설정하면 대기 시간이 0과 계산된 간격 사이에서 무작위로 정해져, 동기화된 재시도 폭주를 막습니다.
- **Catch를 통한 폴백.** 재시도가 모두 소진되거나 일치하는 재시도기가 없으면, Step Functions는 `Catch` 항목을 순서대로 검색하고 `Next`로 지정된 폴백 상태로 전환합니다(예: 백업 모델을 호출하거나 우아하게 캐시된 메시지를 반환). `ResultPath`를 사용하면 입력을 `$`로 덮어쓰는 대신 원래 상태 입력과 오류 `Cause` 객체를 함께 보존할 수 있습니다.
- **오류 일치 규칙.** `States.TaskFailed`(`States.Timeout`을 제외한 모든 작업 오류), `States.Timeout`, `Lambda.ServiceException`, `Lambda.SdkClientException`, `Lambda.TooManyRequestsException`, `Sandbox.Timedout`과 일치시킬 수 있습니다. `States.ALL`은 단독으로 마지막 항목에만 사용하십시오. 또한 `States.ALL`은 `States.Runtime`이나 `States.DataLimitExceeded`를 절대 잡지 않는다는 점을 기억하십시오(다만 `States.DataLimitExceeded`는 명시적으로 지정할 수 있습니다).

## 실무 작동 방식

지원 플랫폼은 활성 모델 식별자(예: 지리적 US 추론 프로필 ID)와 추론 파라미터를 AWS AppConfig AI 모델 호출 구성에 저장합니다. Lambda 워커는 로컬 AWS AppConfig Agent에서 구성을 읽고, Step Functions 상태 머신 안에서 Bedrock을 호출합니다.

스로틀링이나 시간 초과에 대비하여 Step Functions `Task` 상태는 전체 지터를 포함한 제한된 지수 백오프와, 보조 폴백 상태로 우아하게 저하되는 `Catch` 전환을 정의합니다.

```json
{
  "Comment": "Resilient model invocation with Retry and Catch fallback",
  "StartAt": "InvokePrimaryModel",
  "States": {
    "InvokePrimaryModel": {
      "Type": "Task",
      "Resource": "arn:aws:lambda:us-east-1:111122223333:function:InvokeBedrock",
      "TimeoutSeconds": 10,
      "Retry": [
        {
          "ErrorEquals": [
            "Lambda.TooManyRequestsException",
            "Lambda.ServiceException",
            "States.Timeout"
          ],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2.0,
          "MaxDelaySeconds": 8,
          "JitterStrategy": "FULL"
        }
      ],
      "Catch": [
        {
          "ErrorEquals": [
            "States.TaskFailed",
            "States.Timeout"
          ],
          "ResultPath": "$.errorInfo",
          "Next": "FallbackModelOrStaticReply"
        }
      ],
      "End": true
    },
    "FallbackModelOrStaticReply": {
      "Type": "Pass",
      "Result": "Our assistant is experiencing high demand. Please retry shortly.",
      "End": true
    }
  }
}
```

`InvokeBedrock`에서 일시적인 스로틀링이 발생하면, Step Functions는 최대 8초로 상한이 설정된 `FULL` 지터로 최대 세 번 재시도합니다. 실패가 계속되거나 10초의 `TimeoutSeconds` 한도가 지나면, `Catch` 블록은 입력을 `$.errorInfo` 아래에 보존하고 `FallbackModelOrStaticReply`로 깔끔하게 전환합니다. 한편 AppConfig 검증기와 CloudWatch 경보는 잘못된 배포로부터 모델 교체를 보호합니다.

:::predict 예약된 워크로드 중 설정 모델에 throttling이 발생했습니다. cross-Region profile을 사용할 수 있지만 요청에 규제 대상 고객 데이터가 있습니다. 워크플로에서 즉시 해당 profile로 재시도해야 합니까?
먼저 profile과 대상 Region이 이 데이터와 워크로드에 승인되었는지 확인하십시오. 승인된 경우 설계된 횟수 제한 재시도를 사용하고 추론 Region을 기록하십시오. 그렇지 않으면 조치 가능한 오류를 표시하고 중단한 뒤 서비스 담당자에게 전달하십시오.
:::

모델 전환은 계약이 정의된 구성 변경으로 다루십시오. 애플리케이션은 검증된 구성을 읽고 어떤 모델과 추론 profile이 요청을 처리했는지 기록하며, 이전의 정상 구성을 롤백용으로 유지해야 합니다. AWS AppConfig는 구성을 배포할 수 있지만 새 모델이 허용 가능한 답변을 내는지는 증명하지 않습니다. 설정을 바꾸기 전에 제안된 대상에 같은 검토 사례를 실행하십시오. 변경 기록에는 담당자, 검증 근거, 예상 영향, 롤백 조건을 적으십시오.

cross-Region 추론은 지원 Region으로 요청을 보낼 수 있지만, 설계 검토에서는 모델 profile, 데이터 처리 요구, 실제 사용된 Region을 고려해야 합니다. 시험 후 요청 메타데이터와 서비스 기록으로 routing 동작을 파악하십시오. Step Functions 워크플로에서는 재시도 전에 오류를 분류하십시오. 일시적 서비스 실패에는 backoff를 둔 횟수 제한 재시도가 적합할 수 있지만, 잘못된 입력이나 권한 실패에는 반복 호출이 아니라 수정이 필요합니다. 실패 단계가 기록되고 운영자가 조치할 수 있는 종료 경로를 워크플로에 두십시오. 그래야 복원력을 관찰할 수 있고 재시도가 잘못된 구성을 숨기지 않습니다.

```oca-lab
{
  "id": "aip12b-branch-01",
  "type": "branch",
  "title": "운영 결정 검토",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "AppConfig를 통해 모델 변경을 제안했습니다. 새 설정이 요청을 처리하기 전에 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "검토된 워크로드로 후보 모델을 검증하고 롤백을 정의합니다.",
          "verdict": "best",
          "outcome": "구성 변경에 근거와 복구 경로가 마련됩니다.",
          "explain": "배포 도구가 모델 동작을 검증해 주지는 않습니다.",
          "next": "second"
        },
        {
          "label": "모델 식별자를 바꾸고 첫 실시간 요청에 맡깁니다.",
          "verdict": "avoid",
          "outcome": "사용자가 첫 평가 집합이 됩니다.",
          "explain": "구성을 배포하기 전에 검증해야 합니다."
        }
      ]
    },
    "second": {
      "prompt": "승인된 cross-Region profile에서 일시적인 throttling 오류가 발생했습니다. 워크플로는 어떻게 해야 합니까?",
      "choices": [
        {
          "label": "시도를 기록하지 않고 무한히 재시도합니다.",
          "verdict": "avoid",
          "outcome": "워크플로가 실패를 키우고 routing을 감출 수 있습니다.",
          "explain": "재시도에는 횟수 제한과 운영 근거가 필요합니다."
        },
        {
          "label": "횟수가 제한된 재시도 정책을 적용하고 선택된 추론 Region을 기록합니다.",
          "verdict": "best",
          "outcome": "재시도가 통제되고 추적 가능합니다.",
          "explain": "대상 사용이 승인된 경우 일시적 오류에 설계된 재시도를 적용할 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **지리적 프로필에 대해 IAM이나 SCP에서 원본 리전만 허용하는 것.** IAM 정책과 SCP가 대상 리전을 허용하거나 `bedrock:InferenceProfileArn` 예외를 포함하지 않으면 교차 리전 추론은 실패합니다.
- **추론 프로필에 Provisioned Throughput을 연결하려고 하는 것.** 추론 프로필은 Provisioned Throughput을 지원하지 않습니다.
- **Step Functions 재시도에서 `JitterStrategy: "FULL"`을 생략하는 것.** 지터가 없는 지수 재시도는 동시 실행 전체에서 동기화되어 스로틀링을 더 악화시킵니다.
- **`States.ALL`이 모든 오류를 잡는다고 가정하는 것.** `States.ALL`은 `States.Runtime`이나 `States.DataLimitExceeded`를 잡을 수 없으며, `States.TaskFailed`는 `States.Timeout`을 제외합니다.
- **엄격한 데이터 상주 규칙 아래에서 글로벌 교차 리전 추론을 사용하는 것.** 글로벌 프로필은 전 세계 지원되는 상용 리전 어디로든 라우팅합니다. 처리가 US, EU, APAC 경계 안에 머물러야 한다면 지리적 프로필을 선택하십시오.
:::

:::exam-lens 시험 핵심 포인트
- AWS AppConfig의 AI 모델 호출 및 프롬프트 구성을 언제 사용해야 하는지 알아야 합니다. 코드 재배포 없이 모델과 프롬프트를 동적으로 업데이트하고, 검증기와 경보 기반 자동 롤백을 활용하며, 로컬 Agent와 `StartConfigurationSession` 및 `GetLatestConfiguration`의 차이를 이해해야 합니다.
- 지리적 교차 리전 추론(상주 경계, 표준 가격, 대상 리전 또는 `bedrock:InferenceProfileArn` SCP 규칙)과 글로벌 교차 리전 추론(전 세계 상용 리전, 약 10% 절감, `"aws:RequestedRegion": "unspecified"` SCP)을 대비하여 이해해야 합니다.
- CloudTrail은 원본 리전에서 교차 리전 요청을 기록하며, `additionalEventData.inferenceRegion`에 처리 위치가 표시된다는 것, 그리고 애플리케이션 추론 프로필은 태그 기반 비용 추적을 위해 단일 리전 또는 시스템 정의 교차 리전 프로필을 감싼다는 것을 알아야 합니다.
- Step Functions의 `Retry`(`BackoffRate`, `MaxDelaySeconds`, `JitterStrategy`)와 `Catch`(`ResultPath`, `States.TaskFailed`, `States.Timeout`)의 실행 순서를 이해해야 합니다. 재시도가 먼저 실행되고, 그다음 catch 처리기가 실행됩니다.
:::

## 요약

- AWS AppConfig로 검증기, 점진적 롤아웃, 경보로 트리거되는 롤백을 활용하여 모델 식별자, 추론 파라미터, 프롬프트를 애플리케이션 코드와 분리하십시오.
- 다중 리전 처리량과 복원력을 위해 시스템 정의 교차 리전 추론 프로필을 사용하고, 태그 기반 비용 할당이 필요하면 이를 애플리케이션 추론 프로필로 감싸십시오.
- 지역 규정 준수 경계가 있으면 지리적 교차 리전 추론을, 전 세계에서 약 10% 낮은 비용이 중요하면 글로벌 교차 리전 추론을 선택하고, IAM과 SCP 규칙이 이에 맞는지 확인하십시오.
- Step Functions에서 `FULL` 지터를 포함한 제한된 재시도와 `Catch` 폴백 상태를 구현하여, 타임아웃이나 하위 시스템 오류 중에도 우아하게 저하되도록 하십시오.
