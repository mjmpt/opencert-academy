---
id: aip-l-3.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.3
lang: ko
title: '대규모 가드레일 정책 적용: 버전, IAM 조건, 조직 적용 및 SCP'
summary: 가드레일 버전, bedrock:GuardrailIdentifier IAM 조건, 계정 및 조직 가드레일 적용, 서비스 제어 정책을 사용하여 불변 Amazon Bedrock Guardrails를 애플리케이션, 계정, AWS Organizations
  전반에 적용하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-permissions-id.html
  title: Enforce the use of specific guardrails in model inference requests
  checked: 2026-12-06
  expect:
  - bedrock:GuardrailIdentifier condition key
  - guardrail input tags
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-enforcements.html
  title: Apply cross-account safeguards with Amazon Bedrock Guardrails enforcements
  checked: 2026-12-06
  expect:
  - PutEnforcedGuardrailConfiguration API
  - call DescribeEffectivePolicy
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-versions-create.html
  title: Create a version of a guardrail
  checked: 2026-12-06
  expect:
  - CreateGuardrailVersion request
  - Working draft
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs)
  checked: 2026-12-06
  expect:
  - permission guardrail
  - logical intersection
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
엔터프라이즈 플랫폼 그룹은 AWS Organizations 아래 별도의 AWS 멤버 계정에서 운영되는 18개 제품 팀을 관리합니다. 보안 리더십은 모든 멤버 계정의 모든 Amazon Bedrock 모델 호출에 기본 기업 가드레일(혐오 발언, 프롬프트 공격, PII 유출 차단)을 적용하도록 요구하면서도, 제품 팀이 더 엄격한 도메인별 가드레일을 추가로 연결할 수 있도록 허용하기를 원합니다. 이전 시도에서는 `bedrock:GuardrailIdentifier` 조건 키를 확인하는 IAM 자격 증명 기반 정책을 사용했는데, 이 방식은 `RetrieveAndGenerate`와 `InvokeAgent`를 호출하는 팀을 실패하게 만들었고, 호출자가 입력 태그를 사용해 프롬프트 검사를 건너뛸 수 있게 했습니다. 플랫폼 엔지니어링 팀에는 불변 가드레일 버전, 계정 수준 및 조직 수준의 가드레일 적용, 서비스 제어 정책(SCP)을 결합한 확장 가능한 적용 설계가 필요합니다.
:::

## 알아야 할 핵심 내용

### 불변 가드레일 버전과 작업 초안 비교

가드레일을 생성하면 Amazon Bedrock은 수정 가능한 **작업 초안**(`DRAFT`)을 제공하므로, 실시간 트래픽에 영향을 주지 않고 보호 장치를 반복 수정하고 테스트할 수 있습니다. 테스트가 끝나면 `CreateGuardrailVersion`을 호출하거나(콘솔에서 버전 생성 선택), 버전 `1`이나 `2` 같은 불변 숫자 스냅샷을 만듭니다. `DRAFT`에 대한 수정은 애플리케이션이 새 버전을 참조하기 전까지 배포된 애플리케이션을 바꾸지 않습니다.

중앙 집중식 적용 메커니즘이라면 언제나 `DRAFT`가 아니라 숫자 버전을 게시하고 참조하세요. 숫자 버전은 적용이 활성화된 뒤 멤버 계정이나 개발자가 가드레일 구성을 바꿀 수 없음을 보장합니다. 또한 `DeleteGuardrail`은 계정 수준 또는 조직 수준 적용 구성에서 현재 참조 중인 가드레일의 삭제를 차단합니다.

### bedrock:GuardrailIdentifier를 이용한 IAM 조건 적용

`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`을 직접 호출하는 단일 계정 워크로드에서는, IAM 정책이 `bedrock:GuardrailIdentifier` 조건 키를 사용해 특정 가드레일을 강제할 수 있습니다. `Allow` 문은 `StringEquals`로 특정 숫자 버전을 일치시키거나, 버전 접미사 없이 `DRAFT`를 사용하거나, `ArnLike`와 `...guardrail-id:*`로 임의의 숫자 버전을 허용하거나, `...guardrail-id*`로 `DRAFT`를 포함한 모든 버전을 허용할 수 있습니다. 이 허용 문에는 `StringNotEquals` 또는 `ArnNotLike`를 사용하는 명시적 `Deny` 문을 함께 두어 다른 IAM 정책이 우회하지 못하게 하고, 가드레일 ARN에 대한 `bedrock:ApplyGuardrail` 권한도 부여합니다.

그러나 `bedrock:GuardrailIdentifier`에는 복잡한 멀티 계정 플랫폼에서 이 방식이 무너지는 이유를 설명하는 세 가지 중요한 한계가 있습니다.

- **오케스트레이션 API와 호환되지 않음**: `bedrock:GuardrailIdentifier`로 적용된 역할은 `RetrieveAndGenerate`, `InvokeAgent`, `InvokeInlineAgent`를 호출하면 `AccessDenied`로 실패합니다. 이 API들은 가드레일을 붙이지 않은 채 사용자를 대신해 내부적으로 여러 `InvokeModel` 하위 호출을 수행하기 때문입니다.
- **가드레일 입력 태그를 통한 프롬프트 우회**: 호출자가 가드레일 입력 태그를 사용해 입력 측 프롬프트 평가를 건너뛸 수 있습니다. 다만 가드레일은 모델 응답에 대해서는 항상 실행됩니다.
- **조직 경계**: 계정 간 가드레일 공유는 같은 AWS Organization 안에서만 지원됩니다.

### 계정 수준 및 조직 수준 가드레일 적용

Amazon Bedrock **Guardrails 적용**은 호출자가 모든 API 호출에 가드레일 ID를 전달하지 않아도, Bedrock 서비스 계층에서 모든 모델 호출에 지정된 가드레일을 자동으로 적용하여 오케스트레이션 및 우회 공백 문제를 해결합니다.

- **계정 수준 적용**: 단일 계정에서 리전별로 `PutEnforcedGuardrailConfiguration`을 통해 구성합니다(`ListEnforcedGuardrailsConfiguration`으로 확인).
- **조직 수준 적용**: AWS Organizations 관리 계정에서 `BEDROCK_POLICY` 선언형 정책 유형(`EnablePolicyType`, `CreatePolicy`, `AttachPolicy`)을 사용하여 중앙에서 관리하며, 조직 루트, OU 또는 개별 계정에 연결합니다. 적용하려는 모든 리전에 가드레일과 숫자 버전을 만들어야 하고, 가드레일에 조직 또는 멤버 계정에 `bedrock:ApplyGuardrail`을 허용하는 리소스 기반 정책을 연결해야 하며, 멤버 계정의 IAM 역할에 관리 계정 가드레일에 대한 `bedrock:ApplyGuardrail` 권한을 부여해야 합니다.

정책이 양방향으로 어떻게 결합되는지 이해하세요.

- **계층별 보호(합집합)**: 하나의 요청에 조직 적용 가드레일, 계정 적용 가드레일, 애플리케이션이 제공한 가드레일이 모두 있으면, 세 가지가 모두 런타임에 실행됩니다. 결과적으로 이들은 **합집합**으로 작동하며, 겹치는 통제는 가장 제한적인 통제가 우선합니다. 할당량 사용량은 적용된 가드레일 ARN마다 계산됩니다(예를 들어 가드레일 3개가 1,000자를 평가하면, 보호 장치마다 가드레일당 3개의 텍스트 단위를 소비합니다).
- **Organizations에서 여러 `BEDROCK_POLICY` 연결(상속, 합집합 아님)**: `BEDROCK_POLICY`는 SCP가 아니라 선언형 정책 유형이므로, 루트와 OU에 각각 `BEDROCK_POLICY`를 연결하면 선언형 상속 연산자(예: `@@assign`)를 통해 계정마다 하나의 유효 정책으로 해석됩니다. 두 정책이 함께 적용된다고 가정하지 마세요. 특정 계정에서 우선 적용되는 가드레일은 `DescribeEffectivePolicy`를 호출하여 확인하세요.

적용 구성의 두 가지 설정은 운영상의 예기치 않은 문제를 방지합니다. 첫째, **선택적 콘텐츠 보호**는 `system`과 `messages`를 `comprehensive`(더 안전한 기본값: 호출자의 입력 태그와 관계없이 모든 내용을 평가) 또는 `selective`(호출자의 보호 콘텐츠 태그를 따름. 태그가 없으면 `system`은 평가를 건너뛰고 `messages`는 모든 내용을 평가) 중 하나로 설정합니다. 둘째, **모델 적용**은 `included_models`(특정 ID 또는 `ALL`)와 `excluded_models`를 사용하여 예외(임베딩 모델 등)를 설정합니다. 모델이 두 목록에 모두 있으면 제외가 우선합니다. 마지막으로, 적용된 가드레일에는 **Automated Reasoning 정책을 절대 포함하지 마세요**. 이는 가드레일 적용에서 지원되지 않으며 런타임 실패를 일으킵니다.

### 적용 메커니즘 비교

| 메커니즘 | 적용 범위 | `InvokeAgent` / `RetrieveAndGenerate`와 함께 작동 | 호출자의 입력 태그 우회 차단 | 여러 정책이 결합되는 방식 |
|---|---|---|---|---|
| IAM `bedrock:GuardrailIdentifier` | 단일 IAM 사용자 또는 역할 | 아니요(내부 `InvokeModel` 호출이 실패함) | 아니요(프롬프트 태그로 입력 검사를 건너뛸 수 있음. 출력은 항상 실행됨) | 표준 IAM Allow와 명시적 Deny |
| 계정 수준 적용 | 리전별 AWS 계정 하나 | 예(Bedrock이 자동으로 적용함) | `selective_content_guarding`이 `comprehensive`일 때 예 | 조직 및 요청 가드레일과 합집합 |
| 조직 `BEDROCK_POLICY` | Organizations의 루트, OU 또는 계정 | 예(`ApplyGuardrail` 리소스와 IAM 정책이 필요함) | `selective_content_guarding`이 `comprehensive`일 때 예 | 상속을 통해 조직 정책 하나로 해석됨. 계정 및 요청과는 합집합 |
| 서비스 제어 정책(SCP) | Organizations의 멤버 계정 | API 권한을 제어하며, 가드레일을 주입하지는 않음 | `DeleteGuardrail` 또는 승인되지 않은 API를 거부할 수 있음 | 루트에서 계정까지 내려오는 논리적 교집합 |

### AWS Organizations의 서비스 제어 정책(SCP)

**서비스 제어 정책(SCP)**은 모든 기능이 활성화된 조직(통합 결제만 사용하는 조직이 아님)의 멤버 계정 전반에서 **권한 가드레일**로 작동합니다. SCP는 **권한을 절대 부여하지 않습니다**. 대신 사용할 수 있는 최대 권한을 정의합니다. 멤버 계정의 IAM 주체가 가진 유효 권한은 SCP, 리소스 제어 정책(RCP), 권한 경계, 그리고 자격 증명 기반 또는 리소스 기반 정책의 **논리적 교집합**과 같습니다. 멤버 계정에 `AdministratorAccess`를 연결하더라도, 허용 SCP에 없거나 SCP가 명시적으로 거부한 작업은 멤버 계정의 루트 사용자를 포함해 차단됩니다.

시험을 위해 SCP의 네 가지 중요한 경계를 알아 두세요.

- **관리 계정 예외**: SCP는 관리 계정의 사용자나 역할을 제한하지 않습니다. 다만 위임된 관리자로 지정된 멤버 계정에는 적용됩니다.
- **서비스 연결 역할과 외부 주체**: SCP는 서비스 연결 역할을 제한할 수 없으며, 리소스 기반 정책을 통해 리소스에 접근하는 조직 외부 계정도 제한하지 않습니다.
- **테스트와 `FullAWSAccess`**: 스테이징 OU에서 테스트하기 전에는 새 SCP를 조직 루트에 직접 연결하지 마세요. 명시적 허용 목록으로 대체하지 않는 한 `FullAWSAccess`를 제거하지 마세요. 그렇지 않으면 모든 멤버 계정의 AWS 호출이 실패합니다. 최소 권한 SCP를 다듬으려면 IAM 서비스 마지막 액세스 데이터와 CloudTrail을 사용하세요.
- **`BEDROCK_POLICY` 보완**: SCP를 사용하여 멤버 계정이 `PutModelInvocationLoggingConfiguration`을 비활성화하거나, 계정 수준 적용을 제거하거나, 승인되지 않은 리전을 호출하거나, `bedrock:DataRetentionMode`를 변경하는 것을 막으세요.

## 실무 작동 방식

관리 계정에서 `BEDROCK_POLICY` 정책 유형을 활성화하고, 임베딩 모델을 제외하고 `us-east-1`의 모든 모델에 기업 가드레일 버전 `1`을 적용하는 조직 수준 가드레일 정책을 연결합니다. 또한 호출자가 입력 태그로 프롬프트 필터링을 우회하지 못하도록 `messages`에 `comprehensive` 보호를 적용합니다.

```json
{
  "bedrock": {
    "guardrail_inference": {
      "us-east-1": {
        "config_1": {
          "identifier": {
            "@@assign": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
          },
          "selective_content_guarding": {
            "system": {
              "@@assign": "selective"
            },
            "messages": {
              "@@assign": "comprehensive"
            }
          },
          "model_enforcement": {
            "included_models": {
              "@@assign": [
                "ALL"
              ]
            },
            "excluded_models": {
              "@@assign": [
                "amazon.titan-embed-text-v2:0",
                "cohere.embed-english-v3"
              ]
            }
          }
        }
      }
    }
  }
}
```

`InvokeModel`을 직접 호출하고 IAM 계층에서 단일 숫자 가드레일 버전에 고정되어야 하는 독립형 애플리케이션 역할에는, `bedrock:GuardrailIdentifier`에 대해 `StringEquals`와 `StringNotEquals`를 함께 사용합니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "InvokeFoundationModelStatement1",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "InvokeFoundationModelStatement2",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringNotEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "ApplyGuardrail",
      "Effect": "Allow",
      "Action": [
        "bedrock:ApplyGuardrail"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id"
      ]
    }
  ]
}
```

`BEDROCK_POLICY`를 연결한 뒤에는 멤버 계정에서 `DescribeEffectivePolicy`로 우선 적용되는 정책을 확인하고, 관리 계정 가드레일의 리소스 기반 정책과 멤버 계정 역할 모두에 `ApplyGuardrail` 권한이 있는지 확인하세요.

:::predict 증거: 멤버 계정이 조직의 Bedrock 정책을 상속하지만, 팀은 어떤 정책이 적용되는지 또는 애플리케이션이 가드레일을 호출할 수 있는지 알 수 없습니다. 관리자는 무엇을 확인해야 합니까?
멤버 계정에서 DescribeEffectivePolicy를 호출해 해석된 정책을 확인합니다. 멤버 역할에 필요한 ApplyGuardrail 권한이 있고 가드레일 리소스 정책이 멤버 계정을 허용하는지 확인합니다. 적용 여부에 의존하기 전에 권한이 부여된 비프로덕션 요청으로 검증합니다.
:::

```oca-lab
{
  "id": "policy-resolution",
  "type": "branch",
  "title": "상속된 정책 확인",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "멤버 계정이 Bedrock 정책을 상속하지만 애플리케이션에서 가드레일 호출이 거부되었다고 보고합니다. 관리자는 먼저 무엇을 검사해야 합니까?",
      "choices": [
        {
          "label": "DescribeEffectivePolicy를 확인하고 역할 및 가드레일 리소스 권한을 검증합니다.",
          "verdict": "best",
          "outcome": "팀은 정책 해석 문제와 권한 부여 실패를 구분할 수 있습니다.",
          "explain": "실제 적용 정책과 권한은 별도로 확인해야 합니다.",
          "next": "second"
        },
        {
          "label": "해석된 정책을 확인하지 않고 조직 정책을 추가로 연결합니다.",
          "verdict": "avoid",
          "outcome": "실제 적용 결과와 거부 원인을 여전히 알 수 없습니다.",
          "explain": "정책 연결을 변경하기 전에 상속된 결과를 확인합니다."
        }
      ]
    },
    "second": {
      "prompt": "실제 적용 정책은 올바르지만 역할에 ApplyGuardrail 권한이 없습니다. 다음 조치는 무엇입니까?",
      "choices": [
        {
          "label": "필요한 범위 제한 권한을 부여하고 권한이 있는 테스트 요청으로 검증합니다.",
          "verdict": "best",
          "outcome": "검증 후 애플리케이션에서 의도한 가드레일을 사용할 수 있습니다.",
          "explain": "역할에 권한이 필요하며 리소스 정책도 호출을 허용해야 합니다.",
          "next": ""
        },
        {
          "label": "애플리케이션 요청을 성공시키기 위해 가드레일을 비활성화합니다.",
          "verdict": "avoid",
          "outcome": "의도한 제어가 제거됩니다.",
          "explain": "승인된 가드레일은 유지하면서 권한 문제를 해결합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **적용된 가드레일에 Automated Reasoning 정책을 포함하는 것.** 적용된 가드레일은 Automated Reasoning 정책을 지원하지 않으며, 이 정책이 연결되어 있으면 런타임에 실패합니다.
- **에이전트 또는 지식 기반 역할에 `bedrock:GuardrailIdentifier` IAM 조건을 사용하는 것.** `RetrieveAndGenerate`, `InvokeAgent`, `InvokeInlineAgent`는 가드레일 없이 내부 `InvokeModel` 호출을 수행하므로 `AccessDenied` 오류가 발생합니다.
- **Organizations에서 `BEDROCK_POLICY` 연결 두 개가 모두 실행된다고 가정하는 것.** 조직, 계정, 요청 가드레일이 계층을 이루어 합집합을 형성하는 것과 달리, 부모와 자식의 `BEDROCK_POLICY` 문서는 상속을 통해 하나의 유효 정책으로 해석됩니다. `DescribeEffectivePolicy`로 확인하세요.
- **멤버 IAM 또는 리소스 기반 `bedrock:ApplyGuardrail` 권한을 잊는 것.** 관리 계정 가드레일이 계정 간 접근을 허용하고 멤버 역할이 `bedrock:ApplyGuardrail`을 허용하지 않으면, 조직 수준 적용은 런타임에 실패합니다.
- **SCP가 관리 계정이나 서비스 연결 역할을 제한할 것이라고 기대하는 것.** SCP는 멤버 계정(위임된 관리자 포함)만 제한하며, 관리 계정이나 서비스 연결 역할에는 절대 적용되지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- **`bedrock:GuardrailIdentifier`** IAM 조건의 정확한 제약을 알아야 합니다. `RetrieveAndGenerate`, `InvokeAgent`, `InvokeInlineAgent`를 차단하고, 입력 태그를 통한 프롬프트 우회를 허용하며(출력은 항상 실행됨), 같은 조직 내 공유가 필요합니다.
- **계층 간 합집합**(조직, 계정, 요청 가드레일이 모두 실행되며 가장 제한적인 것이 적용됨)과 **같은 조직 안의 `BEDROCK_POLICY` 상속**(`DescribeEffectivePolicy`로 확인되는 하나의 정책으로 해석됨)의 차이를 알아야 합니다.
- **`selective_content_guarding`**(기본값인 `comprehensive`는 호출자 입력 태그를 통한 우회를 막고, `selective`는 태그를 따름)과 **`model_enforcement`**(제외 모델이 포함 모델보다 우선함)를 알아야 합니다.
- **`CreateGuardrailVersion`**의 불변 숫자 버전과 수정 가능한 `DRAFT`의 차이, 그리고 적용된 가드레일에 대한 `DeleteGuardrail` 보호를 알아야 합니다.
- **SCP의 기본 원리**를 알아야 합니다. 권한 가드레일(권한을 절대 부여하지 않음), 논리적 교집합, 관리 계정과 서비스 연결 역할의 예외, 루트 연결 전 스테이징 OU에서의 테스트가 포함됩니다.
:::

## 요약

- `CreateGuardrailVersion`으로 만든 불변 숫자 가드레일 버전은 적용된 구성에서 운영 중 변경(drift)과 변조를 막습니다.
- `bedrock:GuardrailIdentifier` IAM 조건은 직접 `InvokeModel` 및 `Converse` 호출에서 가드레일 사용을 강제하지만, `RetrieveAndGenerate`와 `InvokeAgent`에서는 실패합니다.
- 계정 수준(`PutEnforcedGuardrailConfiguration`)과 조직 수준(`BEDROCK_POLICY`) 적용은 런타임에 가드레일을 자동으로 적용하며, Automated Reasoning 정책은 제외합니다.
- 조직, 계정, 요청의 계층형 가드레일은 합집합으로 결합되고, 여러 `BEDROCK_POLICY` 연결은 선언형 상속으로 해석됩니다.
- 서비스 제어 정책은 멤버 계정(관리 계정과 서비스 연결 역할 제외)의 최대 권한 경계를 강제하며, `BEDROCK_POLICY` 거버넌스를 보완합니다.
