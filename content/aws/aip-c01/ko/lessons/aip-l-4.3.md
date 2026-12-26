---
id: aip-l-4.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.3
lang: ko
title: 'GenAI 애플리케이션 모니터링: CloudWatch 지표, 호출 로그, 이상 탐지'
summary: CloudWatch 지표, 호출 로그, 이상 탐지 경보를 사용하여 Amazon Bedrock 런타임 추론, Knowledge Bases 수집, Guardrails에 대한 풀스택 관찰 가능성을 구축하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-runtime-metrics.html
  title: Monitor bedrock-runtime inference using CloudWatch metrics
  checked: 2026-12-06
  expect:
  - upfront reservation of input tokens
  - Estimated Tokens Per Minute
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - invocation logging is disabled
  - Log entry format
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-bases-logging.html
  title: Monitor knowledge bases using CloudWatch Logs
  checked: 2026-12-06
  expect:
  - PutDeliverySource API
  - bedrock:AllowVendedLogDeliveryForResource permission
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-guardrails-cw-metrics.html
  title: Monitor Amazon Bedrock Guardrails using CloudWatch metrics
  checked: 2026-12-06
  expect:
  - guardrails intervened
  - ApplyGuardrail API
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Anomaly_Detection.html
  title: Using CloudWatch anomaly detection
  checked: 2026-12-06
  expect:
  - ANOMALY_DETECTION_BAND metric
  - two weeks of metric data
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
한 기업 지원 애플리케이션이 Knowledge Base 및 Guardrails와 함께 `bedrock-runtime`에서 운영 중입니다. 지난 일주일 동안 사용자들은 오전 피크 시간대에 간헐적인 실패를 보고했고, 재무팀은 토큰 소비가 예상치 못하게 급증했다고 지적했으며, 새로 추가된 여러 컴플라이언스 PDF가 검색 답변에 나타나지 않았습니다. 운영 대시보드는 `ModelId`로 필터링한 `Invocations`만 고정 임계값 경보와 함께 그래프로 보여 주고 있어, 사전 검증 오류를 놓쳤고, 토큰 급증을 일으킨 IAM 호출자를 식별할 수 없었으며, 수집 실패는 전혀 볼 수 없었습니다. 런타임 지표, 모델 호출 로그, 지식 기반 제공 로그, 가드레일 지표, 이상 탐지를 포괄하는 모니터링 아키텍처를 설계해야 합니다.
:::

## 알아야 할 핵심 내용

### Bedrock 런타임 지표와 차원의 세부 사항

`bedrock-runtime.<region>.amazonaws.com` 엔드포인트는 추론 지표를 `AWS/Bedrock` 네임스페이스 아래 Amazon CloudWatch에 게시합니다. 핵심 운영 지표에는 `Invocations`, `InvocationLatency`, `TimeToFirstToken`(`ConverseStream`과 `InvokeModelWithResponseStream`용), `InvocationClientErrors`, `InvocationServerErrors`, `InvocationThrottles`, `InputTokenCount`, `OutputTokenCount`, `OutputImageCount`, `LegacyModelInvocations`, `EstimatedTPMQuotaUsage`, `CacheReadInputTokenCount`, `CacheWriteInputTokenCount`가 포함됩니다.

장애 분류와 시험 시나리오에 직접 영향을 주는 계산 규칙이 몇 가지 있습니다.

- **`Invocations`가 세는 대상.** `Invocations`에는 `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`과 `bedrock-runtime`의 OpenAI 호환 Responses 및 Chat Completions API 중 Bedrock이 처리하기 위해 수락한 요청이 포함됩니다. 이후 클라이언트 또는 서버 오류로 실패한 요청도 포함됩니다. 스로틀된 요청과, 처리가 시작되기 전 입력 검증에서 거부된 요청은 제외됩니다.
- **오류와 스로틀의 차이.** `InvocationClientErrors`는 서비스 할당량 초과로 거부된 요청을 포함해 클라이언트 측 실패를 셉니다. 이런 할당량 거부는 스로틀로 세지 않습니다. `InvocationThrottles`는 시스템이 스로틀한 요청을 따로 추적하며(`Invocations`, `InvocationClientErrors`, `InvocationServerErrors`에는 절대 포함되지 않음), 그 개수는 SDK 재시도 동작에 따라 달라집니다.
- **할당량 추정과 실제 스로틀링.** `EstimatedTPMQuotaUsage`는 근사치입니다. 스로틀링 결정은 입력 토큰과 `max_tokens`를 먼저 예약하는 방식에 의존하므로, 할당량 용량 계획의 유일한 신호로 `EstimatedTPMQuotaUsage`를 쓰지 마세요. 또한 `CacheReadInputTokenCount` 토큰은 할인된 요율로 청구되며 TPM 할당량에 포함되지 않지만, `CacheWriteInputTokenCount` 토큰은 TPM 할당량에 포함된다는 점도 주의하세요.
- **차원 함정.** Bedrock은 지표를 `ModelId`를 포함한 형태와 포함하지 않은 형태로 모두 게시합니다. Bedrock이 대상 모델을 결정하기 전에 실패한 요청은 `ModelId` 없이 지표를 내보내므로, `ModelId`로 필터링하면 오류가 과소 집계됩니다. 마찬가지로, 장문 컨텍스트 요율로 청구된 요청은 `ModelId`의 부분 집합으로 `ModelId + ContextWindow`(차원 값 `1M`) 아래 게시되며, 이는 덧셈 가능한 별도 시리즈가 아닙니다. 표준 컨텍스트 사용량만 분리하려면 `ModelId`에서 `ModelId + ContextWindow`를 빼세요.

모델 호출 로깅이 활성화되면, Bedrock은 `AWS/Bedrock`(`Across all model IDs`) 아래 전달 상태 지표도 내보냅니다. `ModelInvocationLogsCloudWatchDeliverySuccess`, `ModelInvocationLogsCloudWatchDeliveryFailure`, `ModelInvocationLogsS3DeliverySuccess`, `ModelInvocationLogsS3DeliveryFailure`, `ModelInvocationLargeDataS3DeliverySuccess`, `ModelInvocationLargeDataS3DeliveryFailure`가 있습니다.

### CloudWatch Logs와 Amazon S3로의 모델 호출 로깅

모델 호출 로깅은 `bedrock-runtime`에서 `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream` 호출에 대한 전체 요청 본문, 응답 본문, 메타데이터를 캡처합니다(`bedrock-mantle` 같은 다른 엔드포인트 호출은 캡처되지 않습니다). 로깅은 기본적으로 비활성화되어 있습니다. 콘솔이나 `PutModelInvocationLoggingConfiguration`으로 활성화하면, 구성이 삭제될 때까지 로그가 계속 기록됩니다. 조회와 삭제에는 `GetModelInvocationLoggingConfiguration`과 `DeleteModelInvocationLoggingConfiguration`을 사용합니다.

로그는 Amazon S3에만, CloudWatch Logs에만, 또는 둘 다에 전달할 수 있으며, 대상이 같은 AWS 계정과 리전에 있어야 합니다. 모달리티(`Text`, `Image`, `Embedding`, `Video`)로 필터링할 수 있는데, 한 모달리티를 선택하면 그 모달리티를 입력, 출력, 또는 둘 다로 지원하는 모든 모델이 기록된다는 점에 유의하세요. 페이로드 크기 제한에 주의하세요. CloudWatch Logs 이벤트와 S3 gzip 압축 JSON 배치는 최대 100 KB의 JSON 요청 및 응답 본문을 인라인으로 담습니다. 100 KB를 넘는 JSON 본문이나 이미지 같은 바이너리 데이터는 S3 데이터 접두사 아래 별도 객체로 업로드되므로, 큰 페이로드와 바이너리 출력에는 S3 대상이 필요합니다.

모든 로그 레코드는 일관된 `ModelInvocationLog` JSON 스키마(`schemaVersion`, `timestamp`, `accountId`, `region`, `requestId`, `operation`, `modelId`, `identity.arn`, 선택적 `requestMetadata`, `input.inputBodyJson`, `input.inputTokenCount`, `output.outputBodyJson`, `output.outputTokenCount`)를 공유합니다. `requestMetadata`를 제외한 모든 필드는 자동으로 채워지며, 이 필드는 호출자가 제공할 때만 나타납니다. 사용자 지정 태그가 없더라도 CloudWatch Logs Insights에서 `identity.arn`으로 그룹화하여 `input.inputTokenCount`와 `output.outputTokenCount`를 특정 IAM 역할이나 세션에 귀속시킬 수 있습니다.

### 지식 기반 수집 로그와 가드레일 지표

특정 문서의 인덱싱이 실패한 이유를 디버그하려면, Amazon Bedrock Knowledge Bases의 제공 로깅(`APPLICATION_LOGS`)을 활성화하세요. 모델 호출 로깅과 달리, Knowledge Base 로깅은 CloudWatch 제공 로그 API(`PutDeliverySource`, `PutDeliveryDestination`, `CreateDelivery`, 또는 CloudFormation `DeliverySource`, `DeliveryDestination`, `Delivery`)를 사용하며 `bedrock:AllowVendedLogDeliveryForResource` 권한이 필요합니다. 지원되는 대상은 CloudWatch Logs, Amazon S3, Amazon Data Firehose이며, 출력 형식은 `json`, `plain`, `w3c`, `raw`, `parquet` 중 하나입니다. 구조화된 데이터 저장소나 Kendra GenAI Index를 기반으로 하는 지식 기반에는 로그 전달이 지원되지 않습니다.

Knowledge Base 로그는 두 가지 이벤트 유형을 내보냅니다. 작업 수준의 `StartIngestionJob.StatusChanged`(`ingestion_job_status`와 `resource_statistics` 보고)와 문서 수준의 `StartIngestionJob.ResourceStatusChanged`(`document_location`, `status`, `status_reasons`, `chunk_statistics` 보고)입니다. `RESOURCE_IGNORED`, `EMBEDDING_FAILED`, `INDEXING_FAILED`, `PARTIALLY_INDEXED` 같은 리소스 상태 덕분에 CloudWatch Logs Insights 쿼리로 실패한 S3 URI를 즉시 찾아낼 수 있습니다.

Amazon Bedrock Guardrails는 `AWS/Bedrock/Guardrails` 네임스페이스 아래 별도의 런타임 지표를 게시합니다. 여기에는 `Invocations`(`ApplyGuardrail`용), `InvocationLatency`, `InvocationClientErrors`, `InvocationServerErrors`, `InvocationThrottles`, `TextUnitCount`, `InvocationsIntervened`가 포함되며, Automated Reasoning 지표(`FindingCounts`, `TotalFindings`, `Invocations`, `InvokeAutomatedReasoningCheck`의 `Latency`)도 함께 제공됩니다. 차원을 사용하면 `Operation`, `GuardrailContentSource`(`Input` 또는 `Output`), `GuardrailPolicyType`(`ContentPolicy`, `TopicPolicy`, `WordPolicy`, `SensitiveInformationPolicy`, `ContextualGroundingPolicy`), `GuardrailArn`과 `GuardrailVersion`에 따라 개입을 나눠 볼 수 있습니다.

### CloudWatch 이상 탐지를 이용한 사전 경보

정적 임계값은 업무 시간에 올라가고 밤에 떨어지는 GenAI 트래픽에 잘 맞지 않습니다. CloudWatch 이상 탐지는 과거 지표 데이터에 통계 및 머신러닝 알고리즘을 적용하여, 추세와 시간별, 일별, 주별 계절성을 반영한 기대값 모델을 만듭니다. 알고리즘은 최대 2주의 데이터로 학습하며(더 적은 데이터로도 활성화할 수 있음), 모델을 특정 지표와 통계(예: `AVG`)에 묶고, 트래픽이 변함에 따라 계속 재학습합니다. 주요 배포처럼 비정상적인 구간을 학습에서 제외하여 기준선이 왜곡되지 않게 할 수도 있습니다.

이상 탐지 임계값을 설정하여 예상 회색 밴드를 넓히거나 좁힐 수 있으며, 원시 지표나 지표 수학 식(`PutAnomalyDetector`) 어디에서든 밴드 위, 아래, 또는 밖에서 트리거되는 경보를 만들 수 있습니다. 또한 `ANOMALY_DETECTION_BAND`와 함께 `GetMetricData`를 사용하면 밴드 경계를 프로그래밍 방식으로 조회할 수 있습니다.

| 텔레메트리 소스 | CloudWatch 네임스페이스 또는 대상 | 캡처되는 주요 신호 | 주된 진단 용도 |
|---|---|---|---|
| Bedrock 런타임 지표 | `AWS/Bedrock` | `Invocations`, `InvocationLatency`, `TimeToFirstToken`, `InvocationThrottles`, 토큰 수 | 실시간 상태, 지연 시간, 할당량 압박 |
| 모델 호출 로그 | CloudWatch Logs 및/또는 Amazon S3 | 전체 프롬프트/응답 JSON(인라인 100 KB 이하), `identity.arn`, `requestMetadata` | 호출자별 토큰 귀속과 프롬프트 검사 |
| Knowledge Base 로그 | CloudWatch Logs, S3 또는 Firehose(`APPLICATION_LOGS`) | `StartIngestionJob.StatusChanged`와 `ResourceStatusChanged`(`status_reasons`) | 무시되었거나 실패한 수집 파일 찾아내기 |
| Guardrails 지표 | `AWS/Bedrock/Guardrails` | `InvocationsIntervened`, `TextUnitCount`, `FindingCounts`, `GuardrailPolicyType` | 정책 차단과 안전 단위 양 추적 |

## 실무 작동 방식

실패하는 컴플라이언스 PDF에 대한 가시성을 되찾기 위해, 운영 엔지니어는 정확한 CloudWatch Logs 전달 API(`PutDeliverySource`, `PutDeliveryDestination`, `CreateDelivery`)를 사용하여 Knowledge Base 제공 로그 전달을 CloudWatch Logs로 구성합니다. 엔지니어는 먼저 자신의 IAM 주체에 `bedrock:AllowVendedLogDeliveryForResource`와 `logs:CreateDelivery`가 있는지 확인합니다.

```python
import boto3

logs = boto3.client("logs", region_name="us-east-1")
kb_arn = "arn:aws:bedrock:us-east-1:111122223333:knowledge-base/my-kb-id"
log_group_arn = "arn:aws:logs:us-east-1:111122223333:log-group:/aws/bedrock/kb-ingestion"

source_resp = logs.put_delivery_source(
    name="my-knowledge-base-delivery-source",
    resourceArn=kb_arn,
    logType="APPLICATION_LOGS",
)

dest_resp = logs.put_delivery_destination(
    name="my-knowledge-base-delivery-dest",
    outputFormat="json",
    deliveryDestinationConfiguration={
        "destinationResourceArn": log_group_arn
    },
)

delivery_resp = logs.create_delivery(
    deliverySourceName=source_resp["deliverySource"]["name"],
    deliveryDestinationArn=dest_resp["deliveryDestination"]["arn"],
)
print(delivery_resp["delivery"]["id"])
```

`APPLICATION_LOGS`가 CloudWatch Logs로 들어오면, 엔지니어는 `level = "ERROR" or level = "WARN"`과 `event.status = "RESOURCE_IGNORED"`로 필터링한 Logs Insights 쿼리를 실행해 건너뛴 PDF의 `status_reasons`를 읽습니다. 동시에 모델 호출 로깅을 CloudWatch Logs와 암호화된 S3 버킷 둘 다에 활성화하여(100 KB를 넘는 페이로드도 성공하도록), `input.inputTokenCount`를 `identity.arn`별로 그룹화하는 Logs Insights 쿼리를 실행해 토큰 급증의 원인 역할을 찾고, 오류 경보에서 `ModelId` 필터를 제거하여 라우팅 전 실패도 포착하며, `InputTokenCount`에 이상 탐지 경보를 붙여 앞으로의 버스트를 동적으로 잡아냅니다.

:::predict `ModelId`로 필터링된 CloudWatch 오류 alarm은 계속 조용하지만 호출자는 validation 실패를 보고하며, metric에는 `ModelId` 차원이 없습니다. 운영자는 무엇을 먼저 확인해야 합니까?
오류 alarm에서 `ModelId` 필터를 제거하고 필터링하지 않은 오류 시계열을 확인하십시오. Bedrock이 대상 모델을 확인하기 전에 거부된 요청에는 해당 차원이 없을 수 있습니다. 따라서 애플리케이션에서 오류가 발생해도 필터링된 alarm이 이를 놓칠 수 있습니다.
:::

:::warning 흔한 실수
- **오류 경보를 `ModelId`로만 필터링하는 것.** Bedrock이 대상 모델을 해석하기 전에 실패한 요청은 `ModelId` 없이 지표를 내보내므로, 대시보드가 클라이언트 오류와 검증 오류를 과소 집계하게 됩니다.
- **`EstimatedTPMQuotaUsage`를 정확한 할당량 용량으로 취급하는 것.** 스로틀링은 입력 토큰과 `max_tokens`의 선예약으로 결정되므로, 추정 사용량 지표에만 의존하면 예상치 못한 `InvocationThrottles`가 생길 수 있습니다.
- **S3 없이 큰 페이로드나 이미지를 CloudWatch Logs로 보내는 것.** CloudWatch Logs는 최대 100 KB의 JSON 본문만 인라인으로 저장합니다. 더 큰 본문과 바이너리 이미지는 데이터 접두사 아래 S3 대상이 필요합니다.
- **`ModelId` 합계에 `ModelId + ContextWindow`를 더하는 것.** `ContextWindow`(`1M`) 시리즈는 추가 개수가 아니라 `ModelId`의 부분 집합입니다. 둘을 더하면 장문 컨텍스트 사용량이 두 번 집계됩니다.
- **지원되지 않는 저장소 유형에서 Knowledge Base 로그 전달을 시도하는 것.** 구조화된 데이터 저장소나 Kendra GenAI Index로 구성된 지식 기반에는 제공 `APPLICATION_LOGS` 전달이 지원되지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- `Invocations`, `InvocationClientErrors`, `InvocationThrottles`에 어떤 요청이 집계되는지, 그리고 `ModelId` 필터링이 초기 실패를 왜 가릴 수 있는지 알아야 합니다.
- 모델 호출 로깅의 인라인 JSON 100 KB 경계, 더 큰 페이로드와 이미지에 S3가 필수인 이유, `requestMetadata`가 없어도 `identity.arn`으로 호출자 귀속이 가능한 방식을 기억하세요.
- Knowledge Base 제공 로깅(`PutDeliverySource`, `PutDeliveryDestination`, `CreateDelivery`를 통한 `APPLICATION_LOGS`)과 모델 호출 로깅(`PutModelInvocationLoggingConfiguration`)을 구별하세요.
- `AWS/Bedrock/Guardrails` 차원(`GuardrailContentSource`, `GuardrailPolicyType`)과, CloudWatch 이상 탐지가 계절성이 있는 GenAI 트래픽 패턴에 어떻게 적응하는지 알아야 합니다.
:::

## 요약

- `bedrock-runtime`은 `AWS/Bedrock`에 운영 지표를 게시하며, `Invocations`, 할당량 오류, `InvocationThrottles`, 프롬프트 캐시 읽기/쓰기, `ContextWindow` 부분 집합에 대해 서로 다른 계산 의미를 가집니다.
- 모델 호출 로깅은 전체 프롬프트, 응답, 토큰 수, `identity.arn`, 선택적 `requestMetadata`를 CloudWatch Logs 및/또는 Amazon S3에 기록합니다.
- Knowledge Base 제공 로깅(`APPLICATION_LOGS`)은 `RESOURCE_IGNORED`, `EMBEDDING_FAILED`, `INDEXING_FAILED` 같은 작업 수준과 문서 수준의 수집 상태를 드러냅니다.
- Guardrails는 `AWS/Bedrock/Guardrails` 아래 개입, 텍스트 단위, 지연 시간, Automated Reasoning 발견 지표를 내보냅니다.
- CloudWatch 이상 탐지는 최대 2주의 데이터에서 시간별, 일별, 주별 추세를 학습하여, 취약한 정적 임계값 없이 예상치 못한 토큰 또는 지연 시간 변화에 경보를 보냅니다.
