---
id: aip-l-3.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.3
lang: ko
title: '거버넌스와 감사: 모델 호출 로깅, CloudTrail, 규정 준수, 태깅 및 모델 카드'
summary: Amazon Bedrock 모델 호출 로깅, CloudTrail 관리 및 데이터 이벤트, AWS Artifact 규정 준수 보고서, 리소스 태깅, SageMaker Model Cards를 사용하여 AWS에서 생성형 AI를 위한 감사 가능한
  거버넌스 계층을 구축하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - model invocation logging
  - CloudWatch Logs destinations
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
  title: Monitor Amazon Bedrock API calls using CloudTrail
  checked: 2026-12-06
  expect:
  - management events
  - stream-completion event
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/compliance-validation.html
  title: Compliance validation for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - AWS Artifact
  - regulated workloads
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tagging.html
  title: Tagging Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - cost allocation tags
  - TagResource request
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-12-06
  expect:
  - Model Registry
  - risk rating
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
기업 헬스케어 분석 부서가 AWS에서 생성형 AI 포털을 출시하기 전에, 내부 감사팀과 FinOps 팀이 네 가지 거버넌스 요구 사항을 제시합니다. 첫째, 컴플라이언스 팀은 감사와 Athena 쿼리에 사용할 수 있도록 `bedrock-runtime`에서 발생하는 모든 프롬프트, 모델 출력, 호출자 신원, 토큰 수의 완전한 기록을 보관해야 합니다. 둘째, 보안 운영팀은 컨트롤 플레인 변경, 지식 기반 및 가드레일 데이터 플레인 호출을 추적하는 API 수준의 감사 추적과, 토큰 계산 이벤트를 이중으로 세지 않는 정확한 스트리밍 호출 수를 원합니다. 셋째, 외부 감사인은 Amazon Bedrock에 대한 제3자 SOC 및 ISO 규정 준수 보고서를 요청합니다. 넷째, FinOps는 에이전트와 프로젝트 전반에 걸친 비용 할당 태그를 요구하며, 모델 위험 관리 팀은 사용자 지정 모델에 대해 의도된 용도, 위험 등급, 평가 결과를 표준화된 문서로 남기도록 요구합니다.
:::

## 알아야 할 핵심 내용

### 모델 호출 로깅 (CloudWatch Logs 및 Amazon S3)

**모델 호출 로깅**은 기본적으로 비활성화되어 있습니다. `PutModelInvocationLoggingConfiguration`으로 활성화하면(`GetModelInvocationLoggingConfiguration`으로 조회하고 `DeleteModelInvocationLoggingConfiguration`으로 삭제합니다) `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`에 대해 전체 요청 본문, 응답 본문, 토큰 수, 메타데이터를 기록합니다. `bedrock-runtime` 엔드포인트 호출만 로깅되며(`bedrock-runtime`에서 호출하는 OpenAI 호환 Responses 및 Chat Completions API 포함), `bedrock-mantle` 호출은 호출 로깅으로 기록되지 않습니다.

로깅 대상에는 핵심 아키텍처 제약이 적용됩니다.

- **동일한 계정과 리전**: CloudWatch Logs 로그 그룹 또는 Amazon S3 버킷은 로깅 구성과 같은 AWS 계정, 같은 AWS 리전에 있어야 합니다.
- **권한과 암호화**: S3 버킷은 버킷 ACL을 비활성화해야 하며, `aws:SourceAccount` 및 `aws:SourceArn` 조건으로 범위를 지정하여 `bedrock.amazonaws.com`에 `s3:PutObject`를 부여해야 합니다(SSE-KMS를 사용하는 경우 KMS 키에 대한 `kms:GenerateDataKey`도 필요합니다). CloudWatch Logs에는 `bedrock.amazonaws.com`이 신뢰하고 `logs:CreateLogStream` 및 `logs:PutLogEvents` 권한을 가진 IAM 역할이 필요합니다.
- **모달리티 선택과 100 KB 페이로드 분할**: 기록할 모달리티(`Text`, `Image`, `Embedding`, `Video`)를 선택합니다. CloudWatch Logs와 S3는 각 `ModelInvocationLog` 항목 안에 최대 100 KB의 JSON 본문을 인라인으로 기록합니다. 이미지와 같은 바이너리 페이로드와 100 KB를 넘는 JSON 본문은 S3 `data` 접두사 아래 별도 객체로 업로드됩니다(따라서 큰 데이터나 바이너리 이미지 출력에는 S3 대상이 필요합니다).

모든 로그 항목은 `ModelInvocationLog` JSON 스키마를 따르며, `timestamp`, `accountId`, `region`, `requestId`, `operation`, `modelId`, `identity.arn`(IAM 또는 STS 호출자 ARN이 자동으로 채워짐), `input.inputBodyJson`, `input.inputTokenCount`, `output.outputBodyJson`, `output.outputTokenCount`, 그리고 호출자가 제공하는 선택적 `requestMetadata` 키-값 쌍을 기록합니다. CloudWatch Logs Insights에서 `identity.arn`으로 그룹화하여 로그를 직접 조회하거나, Amazon Athena 또는 AWS Glue ETL을 사용하여 gzip 압축된 S3 JSON 배치를 쿼리할 수 있습니다.

### CloudTrail 관리 이벤트, 데이터 이벤트 및 스트림 완료 이벤트

모델 호출 로깅이 프롬프트와 완성 페이로드를 기록하는 반면, **AWS CloudTrail**은 누가 어떤 Bedrock API를 언제, 어떤 IP 주소에서 호출했는지 기록합니다(`userIdentity`, `sourceIPAddress`, `tlsDetails`). CloudTrail은 최근 이벤트 기록에 대해 기본적으로 활성화되어 있습니다. 다중 리전 트레일을 생성하면 지속적인 로그가 Amazon S3로 전달되며, 여기서 **Amazon GuardDuty**가 가드레일 제거나 학습 데이터 버킷 변경과 같은 의심스러운 활동을 자동으로 분석합니다.

시험에서는 **관리 이벤트**와 **데이터 이벤트**를 신중하게 구분해야 합니다.

- **관리 이벤트(기본적으로 로깅됨)**: 컨트롤 플레인 작업(`CreateAgent`, `StopModelCustomizationJob`)과 핵심 추론 API(`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`, `ListAsyncInvokes`).
- **데이터 이벤트(기본적으로 로깅되지 않으며 추가 비용이 발생함)**: 대량의 데이터 플레인 호출에는 특정 `resources.type` 값을 대상으로 하는 **고급 이벤트 선택기**(`eventCategory`가 `Data`와 같음)가 필요합니다: `AWS::Bedrock::AgentAlias`(`InvokeAgent`), `AWS::Bedrock::InlineAgent`(`InvokeInlineAgent`), `AWS::Bedrock::KnowledgeBase`(`Retrieve`, `RetrieveAndGenerate`), `AWS::Bedrock::FlowAlias`(`InvokeFlow`), `AWS::Bedrock::Prompt`(`RenderPrompt`), `AWS::Bedrock::Guardrail`(`ApplyGuardrail`, 모델 호출 중 평가 포함), 그리고 `AWS::Bedrock::Model` / `AWS:Bedrock::AsyncInvoke`(`InvokeModelWithBidirectionalStream`, `GetAsyncInvoke`, `StartAsyncInvoke`).

감사 오류를 막는 CloudTrail의 두 가지 세부 사항이 있습니다. 첫째, 하나의 호출을 여러 가드레일이 평가하는 경우 `ApplyGuardrail` 데이터 이벤트의 `assessments` 배열에는 평가별 식별자가 없고 순서도 예측할 수 없으므로, 배열 인덱스를 `resources` 목록에 대응시키면 안 됩니다. 요청 가드레일 없이 강제 적용 가드레일만 적용되는 경우에는 `guardrailIdentifier`와 `guardrailVersion`에 `ENFORCED`라는 표지가 기록됩니다. 대신 가드레일 트레이스를 사용하여 출처를 파악하세요. 둘째, 모든 스트리밍 호출(`InvokeModelWithResponseStream` 또는 `ConverseStream`)은 `eventType`이 `AwsServiceEvent`인 두 번째 **스트림 완료 이벤트**를 생성하며, 이 이벤트는 `serviceEventDetails.AdditionalEventData` 아래에 `inputTokens`, `outputTokens`, `inferenceRegion`을 담고 있습니다(`serviceEventDetails.parentRequestId`를 통해 API 호출과 연결됨). `AwsServiceEvent`는 승인된 API 호출이 아니므로, 호출 수를 세거나 IAM/SCP가 요청을 차단했는지 확인할 때는 항상 `eventType = "AwsApiCall"`로 CloudTrail 쿼리를 필터링하세요.

### 규정 준수 검증과 AWS Artifact

규제 대상 워크로드에는 공식적인 제3자 감사 문서가 필요합니다. AWS의 새 가입 절차는 규제 대상 워크로드를 위해 설계되지 않았다는 점에 유의하세요. 규제 대상 워크로드를 운영하는 조직은 AWS 가입(고급)을 하거나 고급 기능을 활성화해야 합니다. Amazon Bedrock이 SOC, ISO, HIPAA 같은 특정 표준을 충족하는지 확인하려면 **AWS Services in Scope by Compliance Program**을 참조하고, **AWS Artifact**에서 제3자 감사 보고서를 직접 다운로드하세요. 전체 규정 준수 상태는 여전히 데이터 민감도, 회사 목표, 적용 법률에 따라 관리됩니다.

### 비용 및 액세스 거버넌스를 위한 리소스 태깅

태깅은 리소스 구성, AWS Billing and Cost Management의 **비용 할당 태그**, 태그 기반 IAM 액세스 제어를 위해 Bedrock 리소스에 키-값 메타데이터를 할당합니다. 태깅 방식은 엔드포인트마다 다릅니다.

- **`bedrock-runtime`, `bedrock-agent`, Bedrock Data Automation 컨트롤 플레인**: 생성 시점에 `tags`를 제공하거나, 해당 서비스 클라이언트(`bedrock`, `bedrock-agent`, 또는 Data Automation)를 사용하여 리소스 ARN에 대해 `TagResource`, `UntagResource`, `ListTagsForResource`를 호출합니다.
- **`bedrock-mantle` 엔드포인트**: 별도의 `TagResource` 엔드포인트를 제공하지 않습니다. 대신 프로젝트, 사용자 지정 모델 또는 예약을 생성할 때 `tags`를 전달하고, `add_tags`와 `remove_tag_keys`를 사용하여 인라인으로 업데이트합니다. IAM은 여전히 `aws:RequestTag`, `aws:TagKeys`, `aws:ResourceTag` 조건과 함께 `bedrock-mantle:TagResource`, `bedrock-mantle:UntagResource`, `bedrock-mantle:ListTagsForResource`를 평가합니다.

### 모델 문서화를 위한 SageMaker Model Cards

사용자 지정 또는 미세 조정된 모델의 경우, **Amazon SageMaker Model Cards**(**SageMaker Model Registry**와 통합됨)가 모델 수명 주기 전반에 걸쳐 구조화된 거버넌스 기록을 제공합니다. 모델 카드는 검증된 JSON 스키마를 사용하며, 다음 항목을 다룹니다: `model_overview`, `intended_uses`(목적, 의도된 시나리오와 의도되지 않은 시나리오, `factors_affecting_model_efficiency`, 그리고 `Unknown`, `Low`, `Medium`, `High` 중 하나인 `risk_rating`), `business_details`, `training_details`, `evaluation_details`(SageMaker Clarify 또는 SageMaker AI Model Monitor의 S3 JSON 보고서를 파싱할 수 있음), `additional_information`(윤리적 고려 사항 및 주의 사항). 승인 상태 변경 이외의 모든 편집은 새로운 불변 모델 카드 버전을 생성하며, 카드는 감사인을 위해 PDF로 내보낼 수 있습니다.

### 거버넌스 및 감사 통제 비교

| 거버넌스 도구 | 캡처하는 내용 | 기본 활성화 여부 | 주요 대상 및 용도 |
|---|---|---|---|
| 모델 호출 로깅 | 전체 프롬프트, 응답, 토큰, `identity.arn`, `requestMetadata` | 아니요(리전별 명시적 구성 필요) | 규정 준수 아카이브, 프롬프트 디버깅, 토큰 기반 비용 청구 |
| CloudTrail 관리 이벤트 | 컨트롤 플레인 API와 `InvokeModel`, `Converse` 호출 | 예(90일 이벤트 기록, S3용 트레일은 별도) | 보안 포렌식, GuardDuty 위협 탐지 |
| CloudTrail 데이터 이벤트 | `InvokeAgent`, `Retrieve`, `InvokeFlow`, `ApplyGuardrail`, 비동기 상태 | 아니요(고급 이벤트 선택기 필요) | 세분화된 RAG, 에이전트 및 가드레일 감사 추적 |
| 리소스 태깅 | 리소스 및 `bedrock-mantle` 프로젝트의 키-값 메타데이터 | 선택 사항 | 비용 할당 보고서 및 ABAC IAM 정책 |
| SageMaker Model Cards | 의도된 용도, 의도되지 않은 용도, `risk_rating`, 학습 및 Clarify 지표 | 선택 사항(Model Registry와 통합) | 모델 위험 위원회, 외부 감사용 PDF 내보내기 |

## 실무 작동 방식

먼저 AWS CLI에서 고급 이벤트 선택기가 있는 CloudTrail 트레일을 구성하여 지식 기반(`Retrieve`, `RetrieveAndGenerate`)과 가드레일(`ApplyGuardrail`)에 대한 데이터 이벤트를 기록합니다.

```bash
aws cloudtrail put-event-selectors \
  --trail-name bedrock-governance-trail \
  --advanced-event-selectors '[
    {
      "Name": "Log all data events on a knowledge base in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::KnowledgeBase"] }
      ]
    },
    {
      "Name": "Log all data events on a guardrail in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::Guardrail"] }
      ]
    }
  ]'
```

둘째, Python `boto3`를 사용하여 기존 Amazon Bedrock 에이전트에 FinOps 비용 할당 태그를 적용합니다.

```python
import boto3

bedrock_agent = boto3.client("bedrock-agent", region_name="us-east-1")
agent_arn = "arn:aws:bedrock:us-east-1:111122223333:agent/AGENT12345"

bedrock_agent.tag_resource(
    resourceArn=agent_arn,
    tags={
        "department": "clinical-analytics",
        "environment": "production",
    },
)

current_tags = bedrock_agent.list_tags_for_resource(resourceArn=agent_arn)
print(current_tags["tags"])
```

`PutModelInvocationLoggingConfiguration`이 암호화된 S3 버킷에 gzip 로그를 전달하도록 설정하면, 감사인은 종단 간 가시성을 확보합니다. CloudTrail은 누가 `RetrieveAndGenerate`와 `ApplyGuardrail`을 호출했는지 증명하고, 호출 로그는 `identity.arn`별 정확한 텍스트와 토큰 수를 보존하며, 태그는 부서별로 지출을 귀속시키고, Model Cards는 승인된 위험 등급을 문서화합니다.

:::predict 증거: 재무팀은 Bedrock 비용을 부서별로 분류할 수 없고, 감사자는 retrieval 응답을 호출자와 연결할 수 없습니다. 팀은 어떤 기록을 마련해야 합니까?
부서별 비용 할당 태그를 지정하고 결제 보고서에서 활성화합니다. 또한 관련 retrieval 및 가드레일 API 호출에 대한 CloudTrail 기록을 보존하고 감사 용도로 접근을 통제합니다. 태그는 비용을 분류하고 CloudTrail은 호출자와 작업에 대한 증거를 제공합니다.
:::

:::warning 흔한 실수
- **스트리밍 호출을 CloudTrail에서 이중으로 세는 것.** `AwsApiCall`과 `AwsServiceEvent` 스트림 완료 이벤트를 모두 세면 보고된 호출량이 두 배가 됩니다. 호출 수와 권한 검사에는 항상 `eventType = "AwsApiCall"`로 필터링하세요.
- **호출 로깅이 `bedrock-mantle`이나 리전 간 버킷을 캡처할 것이라고 기대하는 것.** 모델 호출 로깅은 `bedrock-runtime` 호출만 기록하며, CloudWatch 로그 그룹이나 S3 버킷이 정확히 같은 계정과 리전에 있어야 합니다.
- **호출 로깅 버킷에 S3 ACL을 활성화된 상태로 두는 것.** `bedrock.amazonaws.com`에 `s3:PutObject`를 허용하는 버킷 정책은 버킷 ACL이 비활성화되지 않으면 적용되지 않습니다.
- **`InvokeAgent`나 `Retrieve`가 기본적으로 CloudTrail에 나타난다고 가정하는 것.** `InvokeModel`과 `Converse`와 달리, 에이전트, 플로우, 프롬프트, 가드레일 및 지식 기반 런타임 작업은 명시적인 고급 이벤트 선택기가 필요한 데이터 이벤트입니다.
- **CloudTrail의 `assessments` 배열 위치를 특정 가드레일에 매핑하는 것.** 여러 가드레일이 적용되면 CloudTrail은 평가 순서를 보장하지 않으며 평가별 가드레일 ID도 포함하지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- **모델 호출 로깅**이 기록하는 대상(`bedrock-runtime`의 `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`), 100 KB 인라인 JSON 임계값(더 큰 JSON이나 바이너리는 S3로 이동), 자동 생성되는 `identity.arn`과 호출자가 제공하는 `requestMetadata`의 차이를 알아야 합니다.
- **CloudTrail** 이벤트 분류를 알아야 합니다. `InvokeModel`과 `Converse`는 관리 이벤트(기본적으로 로깅됨)이며, `InvokeAgent`, `Retrieve`, `RetrieveAndGenerate`, `InvokeFlow`, `RenderPrompt`, `ApplyGuardrail`은 명시적인 고급 이벤트 선택기가 필요한 데이터 이벤트입니다.
- **스트림 완료 `AwsServiceEvent`** 패턴(`serviceEventDetails.parentRequestId`, `AdditionalEventData`의 토큰 수, `AwsApiCall`로 필터링)을 알아야 합니다.
- 제3자 감사 보고서를 위한 **AWS Artifact**와 **AWS Services in Scope by Compliance Program**을 알아야 합니다.
- **SageMaker Model Cards** 스키마 섹션, `risk_rating` 값(`Unknown`, `Low`, `Medium`, `High`), 콘텐츠 편집 시 불변 버전 관리, Model Registry 통합을 알아야 합니다.
:::

## 요약

- 모델 호출 로깅은 전체 프롬프트, 응답, 토큰 수, `identity.arn`을 같은 계정, 같은 리전의 S3 또는 CloudWatch Logs에 캡처합니다(100 KB를 넘는 페이로드나 바이너리 이미지는 S3로 분리됩니다).
- CloudTrail은 기본적으로 `InvokeModel`과 `Converse`를 관리 이벤트로 기록하며, 에이전트, 지식 기반, 플로우, 프롬프트, 가드레일의 런타임 호출에는 데이터 이벤트 선택기가 필요합니다.
- 스트리밍 호출은 토큰 수를 담은 후속 `AwsServiceEvent`를 생성하므로, 호출 수와 권한 감사는 `AwsApiCall`로 제한하세요.
- AWS Artifact는 제3자 규정 준수 감사 보고서를 제공하고, 리소스 태깅(`TagResource` 또는 인라인 `bedrock-mantle` 태그)은 비용 할당과 태그 기반 IAM 정책을 가능하게 합니다.
- SageMaker Model Cards는 Model Registry와 통합되어, 의도된 용도, 위험 등급, 학습 및 평가 지표에 대한 버전 관리되고 PDF로 내보낼 수 있는 문서를 유지합니다.
