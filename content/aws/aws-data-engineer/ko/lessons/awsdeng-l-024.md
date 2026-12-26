---
id: awsdeng-l-024
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-1
lang: ko
title: IAM 자격 증명 액세스와 Lake Formation 데이터 권한 분리
summary: 분석가의 요청이 IAM, Lake Formation, Data Catalog, 등록된 S3 위치를 거치는 과정을 추적합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/permissions-reference.html
  title: Lake Formation personas and IAM permissions reference
  checked: '2026-12-13'
  expect:
  - Data analyst
  - Has only enough permissions to run queries
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/access-control-underlying-data.html
  title: Underlying data access control
  checked: '2026-12-13'
  expect:
  - permissions always work in combination with AWS Identity and Access Management (IAM) permissions
  - lakeformation:GetDataAccess
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain4.html
  title: 'Content Domain 4: Data Security and Governance'
  checked: '2026-12-13'
  expect:
  - 'Task 4.1: Apply authentication mechanisms'
  - 'Task 4.2: Apply authorization mechanisms'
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
한 지역 소매업체는 Athena를 통해 공유 판매 데이터 레이크에 재무 분석가의 액세스를 제공합니다. 한 분석가는 쿼리 편집기를 열 수 있지만 Data Catalog 테이블을 선택하면 액세스 거부 오류가 발생합니다. 플랫폼 팀은 누락된 권한이 IAM, Lake Formation 또는 등록된 S3 위치를 읽는 역할 중 어디에 해당하는지 확인해야 합니다.
:::

## 알아야 할 내용

### 인증은 보안 주체를 식별합니다

인증은 요청을 보낸 보안 주체가 누구인지 확인합니다. AWS에서 워크로드는 일반적으로 IAM 역할 세션을 사용하고, 사용자는 페더레이션 역할 세션이나 지원되는 다른 자격 증명을 사용할 수 있습니다. 그 결과로 생성된 보안 주체는 요청한 서비스 작업에 대한 권한을 기준으로 평가됩니다. 로그인이나 역할 수임에 성공했다고 해서 모든 데이터 세트를 읽을 권한이 부여되는 것은 아닙니다.

데이터 레이크에서는 자격 증명 경로를 명확히 파악해야 합니다. 분석가는 자격 증명 공급자를 통해 인증하고 역할 세션을 받을 수 있습니다. Athena는 해당 보안 주체가 필요한 Athena 작업을 호출할 수 있는지 평가합니다. Glue Data Catalog 호출과 Lake Formation 권한 부여도 추가로 확인됩니다. 콘솔 페이지를 열 수 있다는 사실만으로 쿼리가 테이블 데이터를 읽을 수 있다고 판단하지 마세요.

### 권한 부여에는 여러 계층이 있습니다

IAM 정책은 AWS API 작업과 리소스에 대한 권한을 부여합니다. Lake Formation 권한은 Data Catalog 데이터베이스와 테이블에 대한 액세스를 허용하며, 통합 서비스에서 기본 데이터에 대한 액세스를 제어할 수도 있습니다. 따라서 요청이 한 계층을 통과한 뒤 다른 계층에서 거부될 수 있습니다. 최종 결과는 명시적 거부와 리소스 정책을 포함해 적용되는 모든 정책과 권한에 의해 제한됩니다.

Lake Formation에서 관리하는 S3 데이터에 통합 서비스를 통해 액세스하려면, 보안 주체에 일반적으로 테이블에 대한 `SELECT`와 같은 적절한 카탈로그 권한과 IAM 권한 `lakeformation:GetDataAccess`이 필요합니다. S3 위치는 Lake Formation에 등록되어 있어야 합니다. 등록에 사용된 역할 자체에도 해당 위치에 필요한 S3 액세스 권한이 있어야 합니다. 그러면 Lake Formation은 통합 서비스에 범위가 제한된 자격 증명을 제공할 수 있습니다. 그렇다고 모든 분석가에게 S3 객체 권한을 직접 부여해야 한다는 뜻은 아닙니다.

이에 따라 중요한 진단 구분이 생깁니다. `athena:StartQueryExecution` 권한이 없으면 쿼리를 제출할 수 없습니다. `glue:GetTable` 또는 관련 카탈로그 액세스 권한이 없으면 메타데이터 조회가 차단될 수 있습니다. Lake Formation `SELECT`가 없으면 쿼리 엔진을 사용할 수 있어도 테이블 액세스가 차단될 수 있습니다. `lakeformation:GetDataAccess`가 없거나, 등록된 위치의 역할이 잘못 구성되었거나, KMS 권한 부여 문제가 있으면 통합 서비스가 파일을 읽지 못할 수 있습니다. 정책을 변경하기 전에 실패한 호출과 보안 주체를 확인하세요.

### 범위가 좁은 역할과 권한을 선택합니다

책임에 따라 역할을 분리하세요. 데이터 분석가에게는 쿼리 작업과 할당된 테이블에 대한 데이터 권한이 필요합니다. 데이터 엔지니어에게는 카탈로그 메타데이터를 생성하거나 크롤러를 실행할 권한이 필요할 수 있습니다. 데이터 레이크 관리자는 Lake Formation 설정과 권한을 관리할 수 있습니다. IAM 관리자는 자격 증명과 IAM 정책을 관리합니다. 이 역할들은 서로 대체할 수 없습니다. IAM 관리자가 자동으로 Lake Formation 관리자 역할을 맡는 것은 아니며, 나중에 추가된 Lake Formation 관리자에게 모든 기존 테이블의 `SELECT`가 자동으로 부여되는 것도 아닙니다.

장기 자격 증명보다 워크로드 역할과 페더레이션 액세스를 우선하세요. 작업에 필요한 작업, 리소스, 데이터베이스, 테이블, 위치에만 권한을 부여하세요. 쿼리 하나의 거부 문제를 해결하려고 광범위한 관리자 정책을 연결하지 마세요. 광범위한 액세스는 누락된 계층을 가리고 이후 검토를 어렵게 만듭니다. 계정 간 설계에서는 로컬 권한 부여만으로 충분하다고 가정하지 말고 공유 구성과 수신자 권한도 확인하세요.

### 직접 S3 경로는 별도의 액세스 경로입니다

Lake Formation은 지원되는 통합 서비스를 통한 액세스를 제어합니다. 권한 모델은 S3 API나 콘솔을 통해 S3 객체에 별도로 IAM 또는 버킷 정책 액세스 권한을 가진 보안 주체를 차단하지 않습니다. 분석가가 Athena를 통해서만 쿼리하도록 설계하려면 직접 S3 권한도 함께 검토하세요. 불필요한 직접 액세스를 제거하거나 적절한 버킷 정책을 적용하세요. 그렇지 않으면 테이블 필터나 Lake Formation 테이블 권한이 있어도 객체를 직접 가져올 수 있는 사용자의 액세스를 제한하지 못할 수 있습니다.

이 경계는 설계와 사고 대응 모두에서 유용합니다. 먼저 사용자가 어떤 서비스 경로를 이용했는지 확인하세요. 그런 다음 해당 경로의 자격 증명과 권한을 점검하세요. Lake Formation 권한이 모든 S3 요청에서 객체를 보호한다고 추론하지 마세요.

## 실제 작동 방식

플랫폼 팀이 역할 `FinanceAnalyst`에 관한 티켓을 받았습니다. 이 역할은 Athena 쿼리를 시작할 수 있지만 `curated.monthly_sales`에 대한 쿼리는 실패합니다. 관리자 액세스 권한을 부여하는 대신 단계적으로 조사하세요.

1. 쿼리에서 사용한 역할 세션 자격 증명을 확인합니다. 요청이나 CloudTrail 이벤트에서 호출자와 계정을 확인합니다. 분석가가 의도한 역할을 수임했는지, 쿼리가 예상한 리전에서 실행되는지 확인합니다.
2. IAM이 Athena 쿼리 워크플로와 필요한 카탈로그 읽기를 허용하는지 확인합니다. `s3:GetObject`를 자동으로 추가하지 마세요. 의도한 Lake Formation 경로는 등록된 위치 역할을 통해 데이터 액세스를 제공할 수 있습니다.
3. Lake Formation에서 데이터베이스 `curated`와 테이블 `monthly_sales`에 대한 보안 주체의 권한 부여를 확인합니다. 필요한 `SELECT` 권한과 재무 분석에 필요한 데이터 필터가 있는지 확인합니다.
4. 등록된 S3 위치가 테이블의 실제 접두사를 포함하는지 확인합니다. 등록 역할의 신뢰 관계와 S3 권한을 검사합니다. 객체가 SSE-KMS를 사용하는 경우 역할에 필요한 키 사용 권한이 있는지 확인합니다.
5. 통합 쿼리 경로에서 필요한 경우 쿼리 보안 주체에 `lakeformation:GetDataAccess`이 있는지 확인합니다. 통제된 쿼리로 다시 시도하고 결과와 감사 이벤트를 보관합니다.

대상 권한은 개념적으로 다음과 같이 분리됩니다. 이 정책은 예시일 뿐이며, 리소스 범위는 해당 계정의 정확한 리소스로 바꾸고 서비스 워크플로에 맞는지 검증해야 합니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["athena:StartQueryExecution", "athena:GetQueryExecution"],
      "Resource": "*"
    },
    {
      "Effect": "Allow",
      "Action": ["lakeformation:GetDataAccess"],
      "Resource": "*"
    }
  ]
}
```

IAM 권한만으로는 테이블 권한이 부여되지 않습니다. Lake Formation에서 승인된 테이블에만 `SELECT`를 부여하거나, 분석가의 조회 범위를 더 좁혀야 하는 경우 데이터 필터를 연결하세요. 등록된 위치 역할은 기본 스토리지에 대한 서비스 액세스를 제공합니다. 검토 시 각 경계의 담당 팀을 확인할 수 있도록 이 세 가지 책임을 구분하세요.

콘솔에서 선택한 보안 주체와 리소스에 대해 **Lake Formation, 데이터 권한**을 확인하세요. 그런 다음 **데이터 레이크 위치**에서 S3 경로와 역할을 확인합니다. IAM에서는 수임된 역할에 연결된 정책과 인라인 정책, 권한 경계, 세션 정책, 관련 명시적 거부를 검사합니다. CloudTrail 이벤트를 사용해 거부된 API 작업과 보안 주체를 확인하세요. 실패한 확인 항목을 파악하기 전에는 프로덕션 권한을 수정하지 마세요.

| 제어 계층 | 권한 부여 대상 | 일반적인 검토 질문 |
| --- | --- | --- |
| 자격 증명 공급자 또는 역할 수임 | 세션을 받는 보안 주체 | 분석가가 올바른 계정에서 예상한 역할을 수임했나요? |
| IAM | AWS API 작업 및 리소스 액세스 | 보안 주체가 쿼리 및 카탈로그 API를 호출할 수 있나요? |
| Lake Formation | 카탈로그 데이터 권한 및 필터 | 보안 주체에 이 테이블의 `SELECT`가 있나요? |
| 등록된 위치 역할 | 기본 S3 위치에 대한 서비스 액세스 | 역할이 올바른 접두사와 암호화 키를 포함하나요? |
| S3 정책 및 IAM S3 액세스 | 객체 API 직접 액세스 | 사용자가 의도한 분석 경로를 우회할 수 있나요? |

:::predict 분석가가 카탈로그에서 테이블을 볼 수 있지만 Athena를 통해 승인된 행을 읽지 못한다. 추가 권한을 부여하기 전에 관리자가 무엇을 비교해야 하는가?
활성 주체, 실패한 작업 및 리소스를 확인한다. IAM 권한, Lake Formation 권한 부여와 쿼리 결과 위치를 정상적으로 승인된 경로와 비교한다. 메타데이터가 보인다고 데이터 접근이 입증되는 것은 아니다.
:::

```oca-lab
{
  "id": "awsdeng-024-review",
  "type": "branch",
  "title": "분석가의 액세스 거부 추적",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "쿼리가 소스를 읽었지만 결과를 쓰는 동안 실패한다. 담당자는 어디를 확인해야 하는가?",
      "choices": [
        {
          "label": "소스 열에 대한 액세스 권한을 더 부여한다.",
          "verdict": "avoid",
          "outcome": "결과 쓰기는 여전히 실패한다.",
          "explain": "열을 더 허용해도 대상 위치의 액세스는 바뀌지 않는다."
        },
        {
          "label": "구성된 결과 위치와 해당 위치의 쓰기 권한을 확인한다.",
          "verdict": "best",
          "outcome": "검토가 실패한 작업을 대상으로 한다.",
          "explain": "소스 읽기는 이미 성공했다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "범위를 제한한 수정으로 승인된 보고서를 실행할 수 있게 되었다. 검토를 마치는 검증은 무엇인가?",
      "choices": [
        {
          "label": "관리자 계정으로 다시 테스트한다.",
          "verdict": "avoid",
          "outcome": "분석가의 제한은 테스트되지 않은 상태로 남는다.",
          "explain": "다른 ID는 권한이 다르다."
        },
        {
          "label": "같은 주체로 제외된 데이터에 계속 접근할 수 없는지 확인한다.",
          "verdict": "best",
          "outcome": "테스트가 의도한 경계를 검증한다.",
          "explain": "보고서가 성공했다는 사실은 허용된 작업만 입증한다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- 첫 번째 해결책으로 분석가 역할에 `s3:GetObject`를 추가합니다. 그러면 Lake Formation 제어를 우회하는 직접 경로가 생길 수 있습니다. 먼저 통합 서비스 경로를 진단하세요.
- 콘솔 로그인에 성공하면 데이터 액세스 권한도 있다고 가정합니다. 인증은 자격 증명을 확인하며, IAM과 Lake Formation은 여전히 작업 권한을 평가합니다.
- 쿼리 실패를 이유로 사용자에게 `AdministratorAccess`를 부여합니다. 이는 누락된 권한을 알아보기 어렵게 만들고 불필요한 액세스를 생성합니다.
- 데이터베이스 액세스 권한만 부여하고 테이블 권한이나 데이터 필터를 놓칩니다. 정확한 카탈로그 리소스와 권한 유형을 검토하세요.
- 등록 역할과 분석가 역할을 같은 자격 증명으로 취급합니다. 두 역할은 서로 다른 작업을 수행하므로 별도로 검토해야 합니다.
- 모든 분석가가 Lake Formation을 사용한다고 가정합니다. S3 버킷 정책과 직접 IAM 권한을 확인하세요. 이들이 또 다른 액세스 경로를 만들 수 있습니다.
:::

:::exam-lens 시험 핵심
- 인증과 권한 부여를 구분합니다. 보안 주체가 올바르게 인증되었어도 데이터 작업은 거부될 수 있습니다.
- IAM API 권한과 Lake Formation 데이터 권한을 구분합니다.
- 카탈로그, Lake Formation, 등록된 S3 위치 역할을 거치는 통합 액세스 경로를 추적합니다.
- 분석가, 엔지니어, 관리자 책임에 최소 권한 원칙을 적용합니다.
- 직접 S3 액세스는 별도의 경로이며 Lake Formation 테이블 권한이 이를 자동으로 제거하지 않는다는 점을 파악합니다.
:::

## 요약

- 인증은 호출자를 식별하고, 권한 부여는 해당 보안 주체가 수행할 수 있는 작업을 결정합니다.
- Lake Formation 권한은 서비스 API 호출에 필요한 IAM 권한을 대체하지 않습니다.
- 통합 데이터 액세스에는 `lakeformation:GetDataAccess`와 올바르게 구성된 등록 위치 역할이 필요할 수 있습니다.
- 분석가, 데이터 엔지니어, Lake Formation 관리자, IAM 관리자의 업무는 서로 다릅니다.
- 직접 S3 권한은 Lake Formation 테이블 권한과 별도로 검토해야 합니다.
- 액세스 정책을 변경하기 전에 거부된 작업과 보안 주체를 진단합니다.
