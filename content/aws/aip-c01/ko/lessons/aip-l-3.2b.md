---
id: aip-l-3.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.2
lang: ko
title: '개인정보 보호 통제: Bedrock PII 필터, Amazon Comprehend, Amazon Macie, 데이터 보존'
summary: Bedrock 민감 정보 필터, Comprehend PII 탐지, Amazon Macie, Bedrock 데이터 보존 모드를 사용해 프롬프트, 응답, S3 저장소 전반의 민감 데이터를 보호하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters
  checked: 2026-12-06
  expect:
  - sensitive information filters
  - Amazon CloudWatch log data protection
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
  title: Detecting PII entities
  checked: 2026-12-06
  expect:
  - English or Spanish text documents
  - asynchronous batch job
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie?
  checked: 2026-12-06
  expect:
  - Automated sensitive data discovery
  - custom data identifiers
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention
  checked: 2026-12-17
  expect:
  - zero data retention
  - set your data retention mode to none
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
한 건강보험 회사는 Amazon S3 문서 저장소를 기반으로 하는 청구 어시스턴트를 Amazon Bedrock에서 운영하고 있습니다. 개인정보 준수 감사 후 엔지니어링 팀은 네 가지 긴급 조치 항목을 받았습니다. 첫째, Bedrock 가드레일이 PII를 마스킹하도록 구성되어 있었는데도, 감사자들은 CloudWatch 모델 호출 로그와 도구 호출 인수 안에서 원시 이메일 주소와 사회보장번호를 발견했습니다. 둘째, S3에 저장된 과거 청구 기록 5만 건은 지식 베이스 수집 전에 PII를 제거해야 합니다. 셋째, 보안 팀은 새로 업로드된 암호화되지 않은 PII나 실수로 공개된 버킷을 잡아내기 위해 모든 S3 버킷을 지속적으로 모니터링하기를 원합니다. 넷째, 법무 팀은 AWS 계정 전체에 걸쳐 데이터 보존 제로를 적용하고 Organization 정책으로 강제하기를 요구하며, 인간 검토가 필요한 최신 모델이 어떻게 동작하는지도 명확히 하라고 요청합니다.
:::

## 알아야 할 핵심 내용

### Bedrock Guardrails 민감 정보 필터

Amazon Bedrock Guardrails는 **민감 정보 필터**를 사용해 입력 프롬프트와 모델 응답의 PII를 탐지하고 처리합니다. 두 가지 탐지 엔진을 결합합니다. 하나는 내장 범주를 다루는 확률적이고 문맥에 의존하는 머신러닝 모델입니다. 범주에는 일반(`NAME`, `EMAIL`, `PHONE`, `ADDRESS`), 금융(`CREDIT_DEBIT_CARD_NUMBER`, `PIN`, `SWIFT_CODE`), IT(`IP_ADDRESS`, `AWS_ACCESS_KEY`, `AWS_SECRET_KEY`), 그리고 미국, 캐나다, 영국 정부 식별자가 포함됩니다. 다른 하나는 예약 번호나 청구 번호 같은 조직 고유 형식을 위한 사용자 지정 정규 표현식(`regexesConfig`)입니다. 탐지는 자연어와 코드 영역 모두에서 작동하며, 변수 이름, 주석, 문자열 리터럴 안의 PII도 잡아냅니다.

각 PII 엔터티나 정규식 패턴에 대해, `BLOCK`(프롬프트나 응답 전체를 차단 메시지로 바꿈), `ANONYMIZE`(탐지된 구간을 `{NAME}`이나 `{EMAIL}`처럼 엔터티 유형으로 마스킹), `NONE`(탐지만 함) 중 하나의 동작을 구성하며, `inputAction`/`inputEnabled`와 `outputAction`/`outputEnabled`로 입력과 출력에 대해 따로 동작을 설정할 수 있습니다. ML PII 탐지는 주변 문맥에 의존하므로, 짧고 고립된 단어나 숫자 문자열은 놓치거나 잘못 분류할 수 있습니다. 완전한 문장을 제공하면 정확도가 올라갑니다. 사용자 지정 정규식 필터는 정규식 lookaround 매칭을 지원하지 않습니다.

민감 정보 필터가 **다루지 않는** 것을 이해하면 감사 결과를 설명할 수 있습니다:

- **도구 사용 필드**: 함수 호출 워크로드에서 필터는 텍스트 콘텐츠만 평가하며, `toolUse.input`(또는 `tool_use` 매개변수), 모델에 반환된 `toolResult`, `toolSpec` 도구 정의는 평가하지 않습니다. 도구 호출 인수에 생성된 PII는 차단되지도, 마스킹되지도 않습니다.
- **모델 호출 로그**: 호출 로깅이 활성화되어 있으면, CloudWatch Logs나 S3에 기록되는 `input` 필드는 가드레일의 마스킹과 상관없이 항상 원래의 수정되지 않은 요청을 기록합니다. 로그 안의 민감 데이터를 마스킹하거나 보호하려면 **Amazon CloudWatch 로그 데이터 보호**를 켜세요.
- **가드레일 트레이스 출력**: API 트레이스에서 반환되는 `GuardrailPiiEntityFilter` 안의 `match` 필드에는 원래의 마스킹되지 않은 PII 값이 들어 있어, 애플리케이션 로직이 무엇과 매칭되었는지 검사할 수 있습니다.

### Amazon Comprehend PII 탐지와 수정

프롬프트나 지식 베이스에 들어가기 전에 저장된 문서를 검사하거나 정리해야 할 때, **Amazon Comprehend**는 두 가지 모드로 영어 또는 스페인어 텍스트 문서에서 PII 엔터티를 탐지합니다:

- **실시간 분석(`Locate` PII 엔터티)**: 콘솔이나 API를 통해 최대 100KB의 단일 UTF-8 문서를 동기식으로 처리하고, `Type`, `Score`(신뢰도), `BeginOffset`, `EndOffset` 문자 위치를 담은 `Entities` 목록을 반환합니다. 애플리케이션은 그 오프셋으로 사용자 지정 마스킹, 토큰화, 거부 규칙을 적용할 수 있습니다.
- **비동기 배치 작업(`Redact` PII 엔터티)**: S3의 문서 모음을 비동기로 처리하고, 탐지된 PII 문자를 별표(`*`)로 바꾼 수정본을 출력합니다.

Amazon Comprehend는 범용 엔터티 유형(`NAME`, `ADDRESS`, `CREDIT_DEBIT_NUMBER`, `DATE_TIME`, `AWS_ACCESS_KEY`, `PASSWORD`)과 국가별 식별자(`SSN`, `BANK_ACCOUNT_NUMBER`, `BANK_ROUTING`, `CA_SOCIAL_INSURANCE_NUMBER`, `IN_AADHAAR`, `UK_NATIONAL_INSURANCE_NUMBER`)를 다룹니다.

### S3 민감 데이터 탐지를 위한 Amazon Macie

Comprehend가 수집 파이프라인에서 개별 문서를 변환한다면, **Amazon Macie**는 Amazon S3 일반 용도 버킷 전체에 걸쳐 지속적인 보안 상태와 민감 데이터 탐지를 제공합니다. 활성화하면 Macie는 버킷 목록을 만들고 접근 제어와 암호화 설정을 모니터링하며, 버킷이 공개 접근 가능하거나 암호화되지 않으면 **정책 조사 결과**를 생성합니다.

Macie는 두 가지 보완적인 옵션으로 민감한 객체를 발견합니다:

- **자동 민감 데이터 탐지**: S3 목록을 지속적으로 평가하고, 샘플링 기법을 써서 버킷 전반의 대표 객체를 검사하여 넓고 지속적인 가시성을 제공합니다.
- **민감 데이터 탐지 작업**: 목표 범위, 샘플링 깊이, 객체 속성 필터를 가진 온디맨드 또는 반복 작업으로, 심층 준수 스캔에 쓰입니다.

Macie는 내장 **관리형 데이터 식별자**(PII, 금융 데이터, 자격 증명을 위한 머신러닝과 패턴 매칭)를 **사용자 지정 데이터 식별자**(독점 ID를 위한 자체 정규식과 선택적 문자 시퀀스 및 근접 규칙)와 **허용 목록**(테스트 데이터 세트나 공개 회사 전화번호 같은 예외)과 함께 사용합니다. 조사 결과에는 심각도 등급이 포함되며, **Amazon EventBridge**(Lambda 복구 또는 SNS 알림 트리거)와 **AWS Security Hub CSPM**에 게시됩니다. 여러 계정은 **AWS Organizations**를 통해 중앙에서 관리할 수 있습니다.

### AWS 개인정보 및 데이터 탐지 통제 비교

| 통제 | 작동 위치 | 수행하는 동작 | 핵심 한계 또는 맹점 |
|---|---|---|---|
| Bedrock 민감 정보 필터 | 실시간 FM 프롬프트와 응답 | `BLOCK`, `ANONYMIZE`(`{TYPE}`), 또는 `NONE` | `toolUse.input`/`toolResult`/`toolSpec`, 호출 로그, 트레이스 `match`는 건너뜀 |
| Amazon Comprehend PII | 영어와 스페인어 문서(동기 최대 100KB, S3는 배치) | 문자 오프셋 반환(동기) 또는 `*`로 수정된 텍스트 반환(배치) | 문서와 텍스트 분석 서비스이며, S3 버킷 상태는 모니터링하지 않음 |
| Amazon Macie | Amazon S3 일반 용도 버킷 | EventBridge/Security Hub로 정책과 민감 데이터 조사 결과 생성 | S3 객체를 발견하고 경고하며, FM 프롬프트를 인라인으로 수정하지는 않음 |
| Bedrock 데이터 보존 모드 | 리전 계정 또는 프로젝트 추론 정책 | AWS가 입력과 출력을 보존할지 제어(`none`, `default`, `aws_review`) | `none`으로 설정하면 보존이 필요한 모델을 사용할 수 없음(`ValidationException`) |

### Bedrock 데이터 보존 모드와 거버넌스

Amazon Bedrock은 `InvokeModel`, `Converse`, Messages, Chat Completions, Responses API 전반에서 추론 프롬프트와 출력을 보존할지 여부를 리전 단위로 명시적으로 제어할 수 있게 합니다. Amazon Bedrock은 현재 어떤 모드에서도 고객 콘텐츠를 모델 제공자와 공유하지 않습니다. 보존은 가장 제한적인 것부터 가장 허용적인 것까지 순서가 있는 척도로 관리됩니다.

`none < default < aws_review < provider_data_share`(할당되지 않은 기본값으로 `inherit`도 있습니다).

- **`none`**: 데이터 보존 제로(ZDR)입니다. AWS는 요청이나 응답 데이터를 영구 저장소에 쓰지 않습니다. Responses API에서 `store`는 기본값이 `false`이며, `store=true`는 거부됩니다.
- **`default`**: 각 모델의 표준 보존 동작을 적용합니다(AWS는 안전과 남용 방지를 위해 데이터를 보존할 수 있으며, 제공자와는 공유하지 않습니다). Responses API에서 `store=false`를 전달하는 것만으로는 데이터 보존 제로가 **보장되지 않으며**, 보존 모드를 `none`으로 설정해야 한다는 점에 유의하세요.
- **`aws_review`**: 접근 조건으로 인간 검토를 요구하는 제공자의 모델에 대해 AWS가 자동 또는 인간 검토를 수행할 수 있도록, 입력과 출력을 AWS 경계 안에서 최대 30일까지 보존합니다(Anthropic EFS/EDC나 OpenAI PSP 같은 신뢰된 접근 프로그램이 저장이나 검토자를 바꾸는 경우는 예외입니다). 콘텐츠는 제공자에게 전달되지 않고 AWS 안에 머뭅니다.
- **`provider_data_share`(레거시)**: 하위 호환을 위해 유지되며, 제공자 공유가 오늘날 지원되지 않으므로 `aws_review`와 똑같이 동작합니다.

유효 모드는 요청마다 `(project -> account -> model default)` 순서(프로젝트, 계정, 모델 기본값)에서 `inherit`가 아닌 첫 번째 값으로 결정됩니다. 각 모델은 `allowed_modes`를 선언합니다. 유효 모드가 모델이 요구하는 수준보다 낮으면, 그 모델은 `bedrock-mantle`에서 `unavailable`로 나타나고 `bedrock-runtime`에서는 `ValidationException`을 반환합니다. 프로젝트 수준에서 `aws_review`를 설정해도 `none`을 허용하는 모델이 데이터를 보존하게 되지는 않습니다. 출시 시점에는 데이터 보존을 위한 콘솔 UI가 없으므로, API, CLI(`aws bedrock update-project`), 또는 SDK로 구성한다는 점에 유의하세요. 조직은 IAM이나 SCP로 `bedrock:DataRetentionMode`와 `bedrock-mantle:DataRetentionMode` 조건 키를 써서 보존을 중앙에서 강제할 수 있습니다. 프로젝트 설정이 계정 설정을 재정의하므로, `PutAccountDataRetention`, `CreateProject`, `UpdateProject`를 모두 포함하도록 하세요.

## 실무 작동 방식

프롬프트와 응답에서 PII를 제거하면서 사용자 지정 청구 번호를 잡아내려면, `sensitiveInformationPolicyConfig`를 포함한 `CreateGuardrail` 페이로드를 구성하세요:

```json
{
  "name": "claims-pii-guardrail",
  "description": "Masks standard PII and internal claim identifiers",
  "blockedInputMessaging": "Your input contains restricted personal information.",
  "blockedOutputsMessaging": "The response was blocked due to sensitive information policy.",
  "sensitiveInformationPolicyConfig": {
    "piiEntitiesConfig": [
      {
        "type": "EMAIL",
        "action": "ANONYMIZE",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      },
      {
        "type": "US_SOCIAL_SECURITY_NUMBER",
        "action": "BLOCK",
        "inputAction": "BLOCK",
        "inputEnabled": true,
        "outputAction": "BLOCK",
        "outputEnabled": true
      }
    ],
    "regexesConfig": [
      {
        "name": "ClaimNumber",
        "pattern": "CLM-[0-9]{8}",
        "action": "ANONYMIZE",
        "description": "Eight digit internal claim identifier",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      }
    ]
  }
}
```

다음으로, AWS CLI를 사용해 전용 Bedrock 프로젝트(`proj_abcdefghijklmnopqrst`)에 데이터 보존 제로를 강제하고, 프로젝트 구성을 확인하세요:

```bash
aws bedrock update-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --data-retention mode=none \
  --region us-east-1

aws bedrock get-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --region us-east-1
```

이 프로젝트 수준 `none` 보존 설정을 `none` 이외의 `bedrock:DataRetentionMode` 값을 거부하는 SCP와 결합하고, 호출 로그 그룹에는 CloudWatch 로그 데이터 보호를 적용하고, S3 지식 베이스 수집 전에는 Comprehend 배치 수정을 쓰고, S3 버킷에는 Macie 자동 탐지를 적용하면, 감사에서 제기된 모든 개인정보 공백을 막을 수 있습니다.

:::predict 증거: 감사에서 S3 지식 기반에 복사된 원본 문서에 민감한 필드가 있고, 조직은 보존된 Bedrock 데이터에 none 설정을 요구합니다. 무엇을 바로잡아야 합니까?
조직의 보존 제한을 적용하고 관련 각 Region에서 실제 설정을 확인합니다. 문서가 S3 지식 기반에 들어가기 전에 민감한 필드를 가리고, 결과 원본 데이터와 invocation logging 구성을 검토합니다. 보존 제어로는 수집 원본에 이미 있는 민감한 값이 제거되지 않습니다.
:::

```oca-lab
{
  "id": "privacy-ingestion",
  "type": "branch",
  "title": "지식 기반 입력 보호",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "팀이 S3 지식 기반에 수집하기 전에 문서에서 고객 계정 번호를 발견했습니다. 다음으로 해야 할 일은 무엇입니까?",
      "choices": [
        {
          "label": "문서를 수정 없이 수집하고 Bedrock 보존 설정에 의존합니다.",
          "verdict": "avoid",
          "outcome": "민감한 값이 지식 기반 원본에 그대로 남습니다.",
          "explain": "보존 설정은 보존되는 추론 데이터를 관리하며 기존 원본 문서는 관리하지 않습니다."
        },
        {
          "label": "수집 전에 민감한 필드를 가리고 결과 원본 문서를 검사합니다.",
          "verdict": "best",
          "outcome": "검토된 콘텐츠가 지식 기반에 전달됩니다.",
          "explain": "보존 설정으로 원본 말뭉치의 민감한 값이 제거되지는 않습니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "말뭉치에서 민감한 정보를 가렸습니다. 애플리케이션을 활성화하기 전에 팀은 무엇을 확인해야 합니까?",
      "choices": [
        {
          "label": "관련 각 Region에서 조직의 보존 제한이 적용되는지 확인하고 logging 접근 권한을 검토합니다.",
          "verdict": "best",
          "outcome": "배포가 데이터 처리 요구사항을 충족합니다.",
          "explain": "실제 구성과 log 접근 권한을 모두 감사해야 합니다.",
          "next": ""
        },
        {
          "label": "한 Region에서 설정하면 전역에 제한이 적용된다고 가정합니다.",
          "verdict": "avoid",
          "outcome": "Region마다 보존 구성이 다를 수 있습니다.",
          "explain": "이 과정의 제어를 충족하려면 해당 Region을 확인해야 합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Bedrock PII 마스킹이 CloudWatch 호출 로그나 도구 호출을 보호한다고 가정하는 것**: 호출 로그는 수정되지 않은 입력을 기록하고, 트레이스 `match` 필드에는 원래 PII가 들어 있으며, 도구 필드(`toolUse.input`, `toolResult`, `toolSpec`)는 민감 정보 필터가 평가하지 않습니다.
- **데이터 보존 제로를 위해 Responses API의 `store=false`에 의존하는 것**: 보존 모드를 명시적으로 `none`으로 설정하지 않으면, 일부 모델은 안전 검토를 위해 여전히 데이터를 보존합니다.
- **데이터 보존 SCP에서 `CreateProject`와 `UpdateProject`를 빼먹는 것**: 프로젝트 모드가 계정 모드를 재정의하므로, `PutAccountDataRetention`만 제한하면 프로젝트를 통한 우회로가 남습니다.
- **`regexesConfig`에 정규식 lookaround 문법을 쓰는 것**: 가드레일 사용자 지정 정규식 필터는 lookaround 매칭을 지원하지 않으며, 검증에 실패합니다.
- **단일 단어 입력으로 Bedrock PII 탐지를 테스트하는 것**: ML 탐지기는 문맥에 의존합니다. 주변 문장 없이 단일 단어나 숫자만 있으면 탐지 정확도가 떨어집니다.
:::

:::exam-lens 시험 핵심 포인트
- **Bedrock 민감 정보 필터**의 정확한 맹점을 알아 두세요. `toolUse.input`/`toolResult`/`toolSpec`, CloudWatch 모델 호출 로그(CloudWatch 로그 데이터 보호로 해결), 트레이스 `match` 필드입니다.
- **Amazon Comprehend PII**를 언제 쓰는지 알아 두세요(오프셋과 함께 최대 100KB를 동기 탐지하는 영어/스페인어 문서, 또는 `*`로 S3 배치 수정). 그리고 **Amazon Macie**를 언제 쓰는지도 알아 두세요(S3 버킷 보안 상태, 자동 샘플링 탐지 대 목표 작업, 근접 규칙을 가진 사용자 지정 데이터 식별자, EventBridge/Security Hub 조사 결과).
- **Bedrock 데이터 보존 우선순위**(`project -> account -> model default`에서 첫 번째 `inherit`가 아닌 값)와 모드 순서(`none < default < aws_review < provider_data_share`)를 외워 두세요.
- **`aws_review`**는 모델이 요구할 때만 AWS 검토용으로 데이터를 AWS 안에서 최대 30일 보존하며, 콘텐츠를 모델 제공자와 절대 공유하지 않고, `none`으로 설정하면 보존이 필요한 모델이 `ValidationException`으로 막힌다는 점을 알아 두세요.
:::

## 요약

- Bedrock 민감 정보 필터는 자연어와 코드 전반에서 내장 PII 엔터티와 사용자 지정 정규식 패턴을 차단하거나 마스킹(`{TYPE}`)하지만, 도구 페이로드와 호출 로그는 건너뜁니다.
- Amazon Comprehend는 실시간으로(최대 100KB) PII 오프셋을 찾고, 영어나 스페인어 문서 모음을 배치 작업으로 비동기 수정합니다.
- Amazon Macie는 S3 버킷의 접근과 암호화 위험을 목록화하고, 민감 객체를 지속적으로 또는 예약된 탐지 작업으로 찾아내며, 조사 결과를 EventBridge와 Security Hub CSPM으로 보냅니다.
- Bedrock 데이터 보존은 리전별로 API, CLI, SDK를 통해 계정 또는 프로젝트 수준에서 구성되며(`none`, `default`, `aws_review`, `inherit`), IAM이나 SCP의 `bedrock:DataRetentionMode` 조건으로 Organizations 전반에 강제됩니다.
