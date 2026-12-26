---
id: aip-l-1.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.1
lang: ko
title: AWS Well-Architected 렌즈를 활용한 개념 증명과 표준화된 검토
summary: Amazon Bedrock 플레이그라운드와 API 빠른 시작으로 생성형 AI의 실현 가능성을 검증하고, AWS Well-Architected Tool에서 아키텍처 검토를 표준화하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
  title: Generate responses in the console using playgrounds
  checked: 2026-12-06
  expect:
  - experiment with foundation models
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
  title: Get started with the API
  checked: 2026-12-06
  expect:
  - AmazonBedrockFullAccess
  - temporary credentials
- url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
  title: 'Generative AI Lens: AWS Well-Architected Framework'
  checked: 2026-12-06
  expect:
  - AWS Well-Architected Tool
  - continuous improvement
- url: https://docs.aws.amazon.com/wellarchitected/latest/userguide/lenses.html
  title: Using lenses in AWS WA Tool
  checked: 2026-12-06
  expect:
  - Lens Catalog
  - maximum of 20 lenses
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
한 소매업체의 엔지니어링 팀은 Amazon Bedrock 모델이 정확한 고객 서비스 답변 초안을 작성하고 반품을 분류할 수 있는지 시험하기 위해 2주짜리 개념 증명(PoC, Proof of Concept)이 필요합니다. 개발자들은 먼저 브라우저에서 빠르게 테스트하고, 그다음 로컬 워크스테이션과 Amazon SageMaker AI 노트북에서 Python 스크립트를 실행하기를 원합니다. 한편 클라우드 아키텍처 위원회는 어떤 PoC도 프로덕션으로 옮기기 전에 반복 가능한 검토 절차를 요구합니다. 그래야 팀마다 서로 다른 보안 또는 비용 체크리스트를 임의로 만들어 쓰지 않게 됩니다.
:::

## 알아야 할 핵심 내용

### 콘솔 플레이그라운드에서의 빠른 실험

Amazon Bedrock 콘솔에는 빌더가 코드를 작성하지 않고도 파운데이션 모델을 대화형으로 실험할 수 있는 플레이그라운드가 있습니다. 플레이그라운드에서는 프롬프트, 모델 구성, 추론 파라미터를 나란히 조정하여 대표적인 테스트 입력에 대해 서로 다른 모델이 어떻게 동작하는지 확인할 수 있습니다.

콘솔을 중심으로 PoC 계획을 세우기 전에 문서화된 제약 하나를 알아 두십시오. 파인 튜닝한 이미지 생성 모델 같은 사용자 지정 모델은 콘솔 플레이그라운드에서 지원되지 않습니다. PoC가 Provisioned Throughput을 적용한 사용자 지정 모델을 사용하게 되면, API를 통해 프로그래밍 방식으로 호출해야 합니다.

### PoC 검증을 위해 API로 이동하기

코드로 통합을 검증하려면 AWS는 AWS CLI, AWS SDK, Amazon SageMaker AI 노트북을 제공합니다. AWS SDK는 세 가지 무거운 작업을 자동으로 처리합니다. 서비스 요청에 암호화 서명하기, 실패한 요청 재시도하기, 오류 응답 처리하기입니다.

PoC의 인증 방식은 보안 수준에 따라 달라집니다.

- **30일 만료 Amazon Bedrock API 키.** 첫 호출을 빠르게 해 보기 위한 초기 API 테스트에 적합합니다.
- **IAM 역할과 IAM Identity Center.** 더 강력한 보안을 위해 권장합니다. IAM 역할과 AWS IAM Identity Center에서 관리하는 워크포스 ID는 모두 임시 자격 증명을 사용하여 AWS CLI, AWS SDK, AWS API에 대한 프로그래밍 방식 요청에 서명합니다.
- **IAM 사용자 액세스 키(최후의 수단).** PoC 환경에서 IAM 사용자 액세스 키가 꼭 필요하다면 장기 자격 증명으로 취급하고 위험을 제한하십시오. IAM은 액세스 키를 12시간으로 제한할 것을 권장하며, AWS는 `aws:CurrentTime`에 대한 `DateGreaterThan`을 사용하는 인라인 거부 정책을 연결하여 키가 자동으로 만료되도록 할 것을 권장합니다. 루트 자격 증명은 절대 사용하지 말고, 애플리케이션 파일 안에 키 값을 직접 저장하지 마십시오. 공유 AWS 자격 증명 파일은 키를 평문으로 저장한다는 점도 기억하십시오.

Amazon Bedrock API 호출을 위해 IAM 사용자나 역할을 승인하려면, 초기 실험 단계에서 AWS 관리형 정책인 `AmazonBedrockFullAccess`를 연결합니다. 해당 주체가 서드파티 모델을 구독해야 한다면 `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, `aws-marketplace:Unsubscribe` 권한을 부여하는 인라인 정책을 추가로 연결합니다. PoC가 끝나면 `AmazonBedrockFullAccess`를 최소 권한 정책으로 바꾸고 임시 IAM 사용자를 삭제하십시오.

### AWS WA Tool 렌즈로 검토 표준화하기

PoC로 기술적 실현 가능성이 증명되면, 프로덕션 배포 전에 팀은 일관된 거버넌스가 필요합니다. AWS Well-Architected Tool(AWS WA Tool)에서 렌즈를 사용하면 문서화된 모범 사례에 따라 아키텍처를 측정하고 개선 계획을 만들 수 있습니다. 정의된 모든 워크로드에는 AWS Well-Architected Framework 렌즈가 자동으로 적용됩니다.

AWS WA Tool은 두 가지 렌즈 범주를 지원합니다.

- **Lens Catalog 렌즈.** AWS가 만들고 유지 관리하는 공식 렌즈입니다. 설치 없이 즉시 사용할 수 있습니다.
- **사용자 지정 렌즈.** 사용자가 정의하는 렌즈로, 사용자 지정 원칙, 질문, 모범 사례, 개선 계획을 포함하며 여러 AWS 계정에서 공유할 수 있습니다.

워크로드 하나에는 한 번에 렌즈를 5개까지 추가할 수 있으며, 워크로드 하나에 적용할 수 있는 렌즈는 최대 20개입니다. 워크로드에서 렌즈를 제거하더라도 AWS WA Tool은 관련 데이터를 보관하며, 나중에 렌즈를 다시 추가하면 데이터를 복원합니다.

### 수명 주기 전반에 생성형 AI 렌즈 적용하기

생성형 AI 렌즈는 사용자 지정 렌즈로 제공되므로, 공개 AWS Well-Architected 사용자 지정 렌즈 GitHub 저장소에서 내려받아 AWS WA Tool로 가져와야 합니다. 가져온 후 아키텍트는 이 렌즈를 사용하여 여섯 가지 수명 주기 단계인 범위 설정, 모델 선택, 사용자 지정, 개발, 배포, 지속적 개선 전반에 걸쳐 워크로드를 검토합니다.

PoC 승인과 프로덕션 준비 검토 중에 이 렌즈는 문서화된 운영 및 성능 목표를 중심으로 반복 가능한 성공 기준을 세우는 데 도움을 줍니다. 목표에는 일관된 모델 출력 품질 달성, 허용 가능한 성능 수준 유지, 추론의 비용과 성능 균형 맞추기, 엔드포인트 보호, 책임 있는 AI 통제 검증이 포함됩니다. 팀은 또한 내부 컴플라이언스 표준에 맞춘 조직 전용 사용자 지정 렌즈를 만들고, 이를 여러 계정에서 공유하여 PoC에서 프로덕션으로 넘어가는 관문을 통일할 수 있습니다.

| 접근 방식 | 가장 적합한 단계 | 자격 증명 모델 | 주요 한계 또는 제약 |
|---|---|---|---|
| 콘솔 플레이그라운드 | 초기 프롬프트 및 모델 탐색 | 콘솔 세션 | 사용자 지정 모델 미지원 |
| API 키 빠른 시작 | 첫 번째 프로그래밍 방식 호출 | 30일 만료 API 키 | 빠른 시작용이며 엄격한 엔터프라이즈 거버넌스용이 아님 |
| IAM을 사용하는 AWS SDK 또는 CLI | 애플리케이션 PoC 및 자동화 | IAM 역할 또는 Identity Center 임시 자격 증명 | 평문 키나 만료되지 않는 사용자 키는 피함 |
| WA Tool 생성형 AI 렌즈 | 아키텍처 및 준비 상태 검토 | AWS WA Tool 워크로드 거버넌스 | GitHub에서 사용자 지정 렌즈로 가져와야 함 |

## 실무 작동 방식

소매업체 팀은 기반 모델을 사용하는 콘솔 플레이그라운드에서 시작하여 샘플 고객 이메일에 대한 프롬프트 품질을 확인합니다. 프롬프트가 안정되면 개발자는 IAM Identity Center의 임시 자격 증명과 `boto3`를 사용하여 SageMaker AI 노트북에서 자동 평가를 실행합니다.

격리된 테스트 파이프라인에 IAM 사용자 액세스 키가 일시적으로 필요해지면, 보안 엔지니어는 키를 2주 PoC 기간 이후에는 사용할 수 없도록 인라인 만료 정책을 연결합니다. 또한 `AmazonBedrockFullAccess`와 함께 모델 구독을 위한 인라인 정책도 연결합니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "TimeBoundAccess",
      "Effect": "Deny",
      "Action": "*",
      "Resource": "*",
      "Condition": {
        "DateGreaterThan": {
          "aws:CurrentTime": "2026-12-20T00:00:00Z"
        }
      }
    },
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

여기서 한 가지 중요한 IAM 세부 사항을 짚어 두겠습니다. 명시적 `Deny`와 `DateGreaterThan` 조합은 타임스탬프가 지나면 모든 작업을 차단하고, `AmazonBedrockFullAccess`와 `MarketplaceBedrock`은 테스트 기간 동안 Bedrock 사용과 모델 구독을 허용합니다. 프로덕션으로 승격하기 전에 아키텍트는 생성형 AI 렌즈를 AWS WA Tool로 가져와 워크로드에 추가합니다(20개 렌즈 한도 내에서). 그리고 보안, 안정성, 비용 최적화, 운영 우수성을 다루는 검토 결과와 개선 계획을 기록합니다.

:::predict playground 시험에서는 검토한 정책 질문 가운데 18개에 정확히 답했으며, 전체 20개를 검토했지만, 붙여 넣은 발췌문과 운영자 계정 하나를 사용했습니다. 이것만으로 운영 환경 승인을 내릴 수 있습니까?
아니요. 이 결과는 제한적인 품질 비교의 근거일 뿐 운영 환경 준비를 입증하지 않습니다. 관리되는 매뉴얼 소스를 대상으로 retrieval을 테스트하고, 승인 전에 애플리케이션 credential과 권한, 운영 동작, 나머지 실패 사례를 검토하십시오.
:::

유용한 proof of concept는 시험별 정확한 질문, 모델 식별자, 추론 설정, 입력 버전, 검토 결과를 기록합니다. 검토자가 확인할 수 있을 만큼 비교 집합을 작게 유지하되 일반 요청과 알려진 어려운 사례를 포함하십시오. playground 결과로 모델이 요청 형식을 따르는지 또는 필수 필드를 놓치는지 확인할 수 있습니다. 하지만 동시 부하에서의 운영 환경 동작, 서비스 level, 업무 시스템에 대한 안전한 접근을 입증하지는 못합니다. 다음 결정을 뒷받침하는 근거를 팀이 설명할 수 있게 된 뒤 콘솔 탐색에서 API quickstart로 넘어가십시오.

Well-Architected 검토에서는 각 finding에 담당자와 근거 소스를 지정하십시오. 응답 품질 finding에는 검토된 평가 집합을 연결할 수 있습니다. credential finding에는 애플리케이션이 사용하도록 설계된 접근 방식과 필요한 최소 권한을 제시하십시오. 용량 finding에는 예상 트래픽과 이를 뒷받침하는 측정값을 적으십시오. 이렇게 하면 모델, 프롬프트, 데이터 소스가 바뀌어도 검토를 반복할 수 있습니다. prototype 데이터가 해당 환경에 적절한지 확인하고 운영 환경 배포 전에 교체해야 할 항목을 문서화하십시오.

```oca-lab
{
  "id": "aip11b-branch-01",
  "type": "branch",
  "title": "운영 결정 검토",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "prototype이 붙여 넣은 매뉴얼 문구로 정책 질문에 답합니다. 운영 환경 준비를 판단하기 전에 어떤 근거를 수집해야 합니까?",
      "choices": [
        {
          "label": "관리되는 소스를 대상으로 검토된 질문을 테스트하고 접근 및 운영 요구 사항을 확인합니다.",
          "verdict": "best",
          "outcome": "검토에서 근거 연결과 운영 환경 책임을 확인합니다.",
          "explain": "playground에서 성공했다고 소스 최신성이나 배포 준비가 입증되지는 않습니다.",
          "next": "second"
        },
        {
          "label": "시연이 그럴듯했으므로 승인합니다.",
          "verdict": "avoid",
          "outcome": "중요한 운영 환경 근거를 아직 시험하지 않았습니다.",
          "explain": "짧은 시연만으로 전체 아키텍처를 검토할 수는 없습니다."
        }
      ]
    },
    "second": {
      "prompt": "평가는 허용 수준이지만 한 실패 사례에서 필수 응답 필드가 빠졌습니다. 다음 조치는 무엇입니까?",
      "choices": [
        {
          "label": "실패를 기록하고 후보를 수정하거나 거부한 다음 검토된 사례 집합을 다시 실행합니다.",
          "verdict": "best",
          "outcome": "결정이 구체적인 승인 조건에 연결됩니다.",
          "explain": "필수 필드는 응답 계약의 일부입니다."
        },
        {
          "label": "단일 사례는 무시하고 즉시 승인합니다.",
          "verdict": "avoid",
          "outcome": "알려진 계약 위반이 운영 환경에 도달합니다.",
          "explain": "평균 점수로 필수 조건을 없앨 수는 없습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **콘솔 플레이그라운드에서 사용자 지정 모델을 테스트하려고 하는 것.** 콘솔 플레이그라운드는 사용자 지정 모델을 지원하지 않습니다. 사용자 지정 모델은 Provisioned Throughput을 적용해 API로 호출하십시오.
- **PoC 저장소에 자격 증명을 커밋하는 것.** 프로젝트 디렉터리 안에 키 값이나 자격 증명 파일을 두지 마십시오. 개발에 루트 사용자 자격 증명을 쓰지 마십시오.
- **`AmazonBedrockFullAccess`와 장기 IAM 키를 그대로 두는 것.** `AmazonBedrockFullAccess`는 범위가 제한된 정책으로 바꾸고, 임시 IAM 사용자 키는 `aws:CurrentTime`으로 만료시키며, 작업이 끝나면 테스트용 IAM 사용자를 삭제하십시오.
- **서드파티 모델에 대한 모델 마켓플레이스 권한을 건너뛰는 것.** 제공업체 모델을 구독하는 주체에는 `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, `aws-marketplace:Unsubscribe`가 필요합니다.
- **WA Tool 검토를 일회성 행사로 취급하는 것.** 생성형 AI 렌즈에는 지속적 개선이 포함되어 있습니다. 모델, 프롬프트, 사용자 지정 요구가 바뀔 때마다 워크로드를 다시 평가하십시오.
:::

:::exam-lens 시험 핵심 포인트
- 콘솔 플레이그라운드에서는 프롬프트와 추론 파라미터를 대화형으로 테스트할 수 있지만, 사용자 지정 모델은 Provisioned Throughput을 사용한 프로그래밍 방식 API 호출이 필요하다는 것을 알아야 합니다.
- 장기 IAM 사용자 액세스 키보다 임시 자격 증명(IAM 역할 또는 IAM Identity Center)을 우선하고, 액세스 키가 필요하다면 `aws:CurrentTime`에 대한 `DateGreaterThan`으로 만료를 강제해야 합니다.
- AWS WA Tool 렌즈의 작동 방식을 알아야 합니다. Well-Architected Framework 렌즈는 자동으로 적용되고, Lens Catalog 렌즈는 AWS가 관리하며, 사용자 지정 렌즈는 사용자가 정의하여 계정 간에 공유할 수 있고, 워크로드 하나에 한 번에 5개씩 추가하여 최대 20개까지 적용할 수 있습니다.
- 생성형 AI 렌즈는 공개 AWS Well-Architected 사용자 지정 렌즈 GitHub 저장소에서 AWS WA Tool로 가져온다는 점을 기억해야 합니다.
:::

## 요약

- 빠른 프롬프트 및 파라미터 반복을 위해 Amazon Bedrock 콘솔 플레이그라운드에서 PoC 탐색을 시작하고, 자동화된 테스트와 사용자 지정 모델은 SDK나 노트북으로 전환하십시오.
- AWS SDK를 사용하면 요청 암호화 서명, 재시도, 오류 처리가 자동으로 이루어집니다.
- 프로그래밍 방식 PoC 액세스는 IAM 역할 또는 IAM Identity Center의 임시 자격 증명으로 보호하십시오. 단기 IAM 사용자 키가 불가피하다면 `aws:CurrentTime` 만료 정책을 적용하십시오.
- 생성형 AI 렌즈를 AWS Well-Architected Tool에 사용자 지정 렌즈로 가져와, 팀과 계정 전반에서 일관되고 반복 가능한 아키텍처 검토를 수행하십시오.
