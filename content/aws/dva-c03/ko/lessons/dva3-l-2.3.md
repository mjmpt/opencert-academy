---
id: dva3-l-2.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.3
lang: ko
title: AWS AI 서비스를 사용하는 애플리케이션 흐름 보호
summary: 모델 접근, 입력과 출력, 에이전트 작업을 제한하고 모니터링 로그의 민감한 콘텐츠를 보호합니다.
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain2.html
  title: 'Content Domain 2: Security in the AWS DVA-C03 exam guide'
  checked: 2026-12-13
  expect:
  - Identify and mitigate security risks associated with using and integrating AI services into application development
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-prereq.html
  title: Prerequisites for running model inference (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - allow it to perform the model invocation API actions
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints with AWS PrivateLink (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - without the use of an internet gateway, NAT device, VPN connection, or Direct Connect connection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - block or mask PII data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-userconfirmation.html
  title: Get user confirmation before invoking action group functions (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - requesting confirmation from your application users before invoking the action group function
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3 (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - Model invocation logging is disabled by default
  - model input data, and model output data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention (Amazon Bedrock)
  checked: 2026-12-17
  expect:
  - retains your inputs and outputs within the AWS boundary for up to 30 days
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/resource-based-policies.html
  title: Resource-based policies for Amazon Bedrock AgentCore
  checked: 2026-12-13
  expect:
  - Runtime, Gateway and Memory
  - identity-based and resource-based policies
---

:::brief 생성형 AI 어시스턴트가 PII 유출 또는 미승인 도구 호출 위험에 노출되었습니다
지역 보험 청구팀이 문서를 요약하고 후속 티켓을 열 수 있는 비서를 추가합니다. 애플리케이션 역할은 모든 모델을 호출할 수 있고, 트래픽은 공개 경로를 이용하며, 디버그 로그에는 청구 내용이 기록됩니다. 악성 문서가 비서에게 승인되지 않은 티켓을 열도록 지시할 수도 있습니다. 검토에서는 ID, 네트워크, 데이터, 작업 및 관측성에 별도 제어를 적용해야 합니다.
:::

## AWS AI 서비스 통합 흐름의 보안 위험 식별하기

### AI 서비스 접근
애플리케이션은 실행 IAM 역할과 같은 워크로드 ID로 서비스를 호출합니다. 역할을 승인된 모델의 필요한 추론 작업과 리소스로 제한합니다. 선택된 모델 리소스에 대한 Converse API 호출에는 Bedrock의 `bedrock:InvokeModel` 권한이 필요합니다. 권한이나 guardrail을 구성하는 배포 역할과 분리합니다. 애플리케이션이 자체 권한을 넓히거나 계정 설정을 관리하지 못하게 합니다.

### 개인정보 보호와 데이터 경로
AWS PrivateLink를 사용하는 VPC 인터페이스 엔드포인트는 인터넷 게이트웨이나 NAT 없이 지원되는 Bedrock API로 비공개 연결을 제공합니다. 엔드포인트는 사용자를 인증하지 않고 IAM을 대체하지도 않습니다. 프롬프트를 만들기 전에 해당 청구 기록을 볼 사용자 권한을 확인하고 작업에 필요한 데이터만 보냅니다. 사용 중인 모델과 서비스의 데이터 정책을 각각 확인합니다. 한 모델의 조건을 모든 모델에 일반화하지 않습니다.

Amazon Bedrock에서는 데이터를 보내기 전에 현재 데이터 보존 모드와 선택한 모델의 요구 사항을 확인합니다. 보존은 리전의 계정 또는 프로젝트 범위에서 구성할 수 있습니다. 모델에 따라 보존 또는 AWS 검토를 허용하는 모드가 필요할 수 있습니다. AWS 문서에 따르면 Bedrock은 현재 모델 제공업체와 콘텐츠를 공유하지 않지만 처리와 보존은 선택한 모델과 구성된 모드에 따라 달라집니다. 입력과 출력이 학습에 사용되지 않거나 보존되지 않는다고 주장하기 전에 최신 약관과 설정을 확인합니다. 외부 AI 제공업체는 계약과 제어를 별도로 확인합니다.

Bedrock Guardrails는 민감 정보, 거부 주제, 원치 않는 지시에 대한 필터를 적용할 수 있습니다. 선택한 PII 패턴을 차단하거나 마스킹할 수 있지만 청구 기록 접근 권한을 부여하지 않으며 모든 값을 찾아낸다고 보장하지도 않습니다. 애플리케이션은 입력을 검증하고 검색 컨텍스트를 제한하며 출력을 표시하거나 작업에 사용하기 전에 확인합니다. 문서, 프롬프트 및 응답을 신뢰할 수 없는 데이터로 취급합니다.

### 도구와 에이전트 작업 제한

텍스트 응답만 생성하는 비서는 시스템 상태를 바꾸는 능력이 제한적입니다. 비즈니스 API에 연결된 에이전트는 티켓을 만들고 기록을 변경하거나 크레딧을 지급할 수 있습니다. 애플리케이션은 호출자를 인증하고 특정 기록과 작업에 대한 권한을 확인하며 모든 매개변수를 검증하고 API에서 제한을 적용해야 합니다. 이러한 확인을 모델에 맡기지 않습니다.

재무, 법률 또는 운영에 영향이 큰 작업에는 지원되는 경우 명시적 확인 단계를 사용합니다. Amazon Bedrock Agents는 선택된 작업 그룹 함수에 대한 확인 단계를 반환할 수 있습니다. 제안된 작업과 매개변수를 보여 주고 사용자가 확인한 뒤 계속합니다. 함수에서도 권한과 입력을 검증해야 합니다. 확인은 의도하지 않은 호출을 줄일 뿐 권한을 부여하지 않습니다.

각 세션 식별자를 인증된 사용자에게 연결하고 다른 사용자의 세션을 선택하지 못하게 합니다. 대화 상태는 민감한 데이터로 취급합니다. Amazon Bedrock AgentCore를 사용하는 설계에서는 리소스 기반 정책으로 Runtime 및 Gateway를 호출할 수 있는 주체를 제한할 수 있습니다. 도구 API도 데이터와 작업에 대한 사용자 권한을 확인해야 합니다.

### 기록할 내용 결정

Bedrock 모델 호출 로깅은 기본적으로 비활성화되어 있습니다. 활성화하면 요청, 응답 및 메타데이터를 CloudWatch Logs 또는 Amazon S3에 기록할 수 있습니다. 큰 페이로드는 S3 객체로 저장될 수 있습니다. 활성화 전에 데이터 유형, 대상 계정과 리전, 접근 역할, 암호화, 보존 기간 및 삭제 절차를 정합니다.

일반 애플리케이션 로그에는 요청 ID, 모델, 상태, 지연 시간 및 오류 범주를 사용합니다. 원시 프롬프트, 자격 증명, 개인 정보 또는 모델 출력을 기본적으로 기록하지 않습니다. 제한된 조사에 페이로드 캡처가 필요하면 활성화 전에 승인된 열람자와 보존 기간을 정의합니다. 입력과 출력이 학습에 사용되지 않거나 특정 기간 보존된다고 주장하기 전에 해당 서비스와 모델의 약관 및 설정을 확인합니다.

```oca-lab
{
  "id": "dva3-l-2-3-ai-bedrock-policy",
  "type": "policy",
  "title": "Amazon Bedrock 호출 AI 어시스턴트 최소 권한 정책",
  "prompt": "assistant_role에 승인된 모델의 InvokeModel만 허용하고 기밀 PII 버킷 읽기는 거부되도록 설정하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "rules": [
    {
      "id": "allow-bedrock-invoke",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "enabled": true
    },
    {
      "id": "allow-confidential-export-legacy",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": true
    },
    {
      "id": "deny-confidential-pii",
      "effect": "DENY",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "assistant_role이 승인된 Bedrock 모델 호출",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "expect": "ALLOW",
      "explain": "승인된 모델에 대한 InvokeModel만 허용합니다."
    },
    {
      "label": "assistant_role이 기밀 PII 버킷 읽기 시도",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "expect": "DENY",
      "explain": "deny-confidential-pii를 켜거나 기존 Allow 규칙을 끄십시오."
    },
    {
      "label": "assistant_role이 iam:AttachRolePolicy 시도",
      "subject": "assistant_role",
      "action": "iam:AttachRolePolicy",
      "resource": "*",
      "expect": "DENY",
      "explain": "IAM 권한 변경을 허용하는 규칙이 없습니다."
    }
  ]
}
```

## 최소 권한, 가드레일, 출력 검증 적용하기

변경 검토에서 팀은 역할을 승인된 모델과 작업으로 제한하고 지원 서비스에 대한 비공개 엔드포인트를 만듭니다. 프롬프트에 데이터를 넣기 전에 로그인한 사용자가 청구 기록을 볼 권한이 있는지 확인합니다. guardrail은 금지된 주제를 차단하고 선택한 식별자를 마스킹합니다.

비서는 티켓 초안을 만들 수 있지만 티켓 API가 사용자의 권한을 다시 확인하고 필드와 제한을 검증하며 영향이 큰 작업에는 확인을 요구합니다. 세션 ID는 애플리케이션이 생성해 인증된 사용자에게 연결합니다. 다른 사용자의 상태를 가져올 ID를 클라이언트가 선택하도록 허용하지 않습니다.

일반 진단 로그에는 요청 ID, 모델, 상태, 지연 시간 및 오류 범주를 기록합니다. 승인된 필요가 없다면 프롬프트와 응답을 담는 호출 로그는 비활성화합니다. 제한된 조사로 활성화할 경우 접근, 대상, 암호화, 보존 및 삭제를 기록합니다. 개인정보 설정은 모델과 서비스에 따라 다르므로 학습 이용 여부를 주장하기 전에 개별 조건을 확인합니다.


| 제어 | 적용하는 내용 | 대체하지 않는 내용 |
|---|---|---|
| IAM 역할 권한 | 워크로드가 호출할 수 있는 API 및 모델 리소스 제한 | 각 기록에 대한 사용자 권한 확인 |
| VPC 엔드포인트 | 지원 API에 대한 비공개 연결 | IAM, 프롬프트 필터링 또는 콘텐츠 안전성 |
| Guardrail | 선택한 패턴 및 주제 필터링 | 권한 확인, 완전한 검증 또는 완벽한 주입 방지 |
| 사용자 확인 | 승인 전까지 구성된 작업을 일시 중지 | 서버 측 권한 확인과 입력 검증 |
| 로그 제어 | 프롬프트와 응답을 저장할 위치 제한 | 애플리케이션 로그 최소화와 접근 관리 |

:::predict AI 어시스턴트가 와일드카드 IAM 역할로 데이터베이스에 직접 쓰기 작업을 해서는 안 되는 이유는 무엇입니까?
프롬프트 인젝션이 모델을 의도치 않은 작업으로 유도할 수 있으므로 최소 권한과 결정론적 검증으로 피해 범위를 제한해야 합니다.
:::

:::warning 검증되지 않은 LLM 출력을 특권 작업에 그대로 신뢰하지 않기
- 실행 역할에 모든 모델의 전체 접근 권한을 준다. 필요한 작업과 리소스만 허용합니다.
- 비공개 엔드포인트가 프롬프트를 필터링한다고 가정한다. 제어를 분리합니다.
- Guardrails를 권한 확인이나 완벽한 주입 탐지로 신뢰한다. 애플리케이션에서도 검증합니다.
- 사용자가 기록을 읽을 수 있는지 모델이 결정하게 한다. 데이터 검색 전에 권한을 확인합니다.
- API에서 검증하지 않고 모델이 만든 도구 매개변수를 수락한다.
- 접근, 보존 및 대상을 확인하지 않고 전체 콘텐츠 로그를 켠다.
:::

:::exam-lens 프롬프트 인젝션, 데이터 유출, 과도한 권한 완화하기
- 애플리케이션의 AI 서비스와 모델 접근을 제한합니다.
- IAM과 혼동하지 말고 개인정보 보호 제어와 비공개 경로를 선택합니다.
- PII, PHI, 거부 주제 및 조작 지시를 포함해 입력과 출력을 필터링합니다.
- 각 도구 작업을 권한 확인하고 세션을 격리하며 민감 작업에는 사람의 승인을 요구합니다.
- 모니터링 로그의 민감 콘텐츠를 보호하고 호출 로그 활성화의 영향을 파악합니다.

핵심 요약:

- 각 세션을 인증된 ID에 연결하고 상태를 민감한 데이터로 보호합니다.
- 데이터를 보내기 전에 보존 모드와 모델 약관을 확인합니다.
- 실행 역할에는 승인된 작업과 모델만 필요합니다.
- PrivateLink는 네트워크 경로를 제한하지만 IAM 및 애플리케이션 권한 확인도 필요합니다.
- 데이터를 최소화하고 필터를 적용하되 이에만 의존하지 않습니다.
- 도구에는 서버 측 권한 확인, 검증 및 필요할 때 확인 절차가 필요합니다.
- 호출 로그는 기밀 데이터의 추가 사본을 만들 수 있으므로 대상과 수명 주기를 관리합니다.
:::
