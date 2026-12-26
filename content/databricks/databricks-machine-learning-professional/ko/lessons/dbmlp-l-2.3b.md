---
id: dbmlp-l-2.3b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.3
lang: ko
title: Bundle target 및 릴리스 변수 구성
summary: Bundle target과 변수로 격리된 ML workspace 간 작업, 실험, 모델, endpoint를 일관되게 배포합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles
  title: What are Declarative Automation Bundles?
  checked: '2026-12-19'
  expect:
  - Databricks resources
  - jobs and pipelines as source files
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-bundles
  title: Deploy a serving endpoint with Declarative Automation Bundles
  checked: '2026-12-19'
  expect:
  - bundle deploy
  - --target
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
데이터 과학팀은 개발 workspace에 학습 job, MLflow experiment, 등록 모델, serving endpoint를 갖고 있습니다. 운영자는 스테이징과 프로덕션에서 각 리소스를 수동으로 다시 만듭니다. 구성은 서로 달라졌고, 모델 갱신이 한 환경의 endpoint에만 반영됐습니다. 플랫폼 엔지니어는 프로젝트를 한 번 정의하고 배포 시 환경별 값을 통제해야 합니다.
:::

## 알아야 할 내용
### 프로젝트를 bundle로 기술
Declarative Automation Bundles는 프로젝트 소스 파일, 설정, Databricks 리소스를 버전 관리 구조에 함께 둡니다. Bundle에는 notebook이나 Python 소스, job 정의, pipeline, experiment, 등록 모델, Model Serving endpoint가 포함될 수 있습니다. 구성을 코드와 함께 리뷰하고 하나의 target 환경에 배포합니다.

이 방식은 리소스 관리 방법을 바꿉니다. 운영자는 여전히 UI에서 endpoint를 볼 수 있지만, bundle 밖에서 바꾼 설정은 다음 배포 때 덮어써질 수 있습니다. 이 동작은 해당 리소스를 bundle로 관리하기로 팀이 합의했을 때 단일 기준을 보장합니다. 긴급 변경이 필요했다면 이후 source 정의에도 반영해 프로젝트 drift를 막습니다.

Bundle 구성은 공통 프로젝트 구조와 target별 설정을 분리합니다. 공통 정의에는 job task, endpoint 리소스, experiment, 모델 참조가 들어갑니다. Target은 workspace host, catalog, schema, run-as identity, deployment mode 등 환경별 값을 정합니다. 변수는 배포 시 모델 버전 같은 값을 전달합니다. 검토가 필요한 본질적인 동작 차이를 단순 변수로 감추지 않습니다.

### Target으로 환경 격리
개발, staging, production target은 의도한 workspace와 data 자산을 가리켜야 합니다. 개발 배포가 production catalog에 쓰지 못하게 합니다. 리소스 이름과 권한으로 환경이 드러나게 합니다. Staging은 integration test용 임시 catalog와 compute를 쓸 수 있습니다. Production은 운영 workload용으로 승인된 identity와 리소스 구성을 사용합니다.

Target 선택은 deploy 명령의 일부입니다. 같은 source file이어도 `dev`와 `prod` 배포는 서로 다른 작업입니다. 배포 전에 선택 target으로 해석된 구성을 검토합니다. Validation은 리소스를 바꾸기 전에 누락 설정이나 잘못된 참조를 찾습니다. YAML 구문 분석에 성공했다고 target workspace 권한이나 참조 모델 존재까지 보장되지는 않습니다.

Databricks CLI로 bundle을 배포, 검증하고 상태를 조사할 수 있습니다. 릴리스 workflow에서 CLI 버전과 인증 방법을 고정하거나 기록합니다. 인증은 개발자 개인 token이 아니라 target에 맞는 identity로 합니다. 그 identity는 필요한 workspace 리소스에만 권한을 가집니다.

| Bundle 고려사항 | 공유 구성 | Target별 값 |
|---|---|---|
| Workspace | 리소스 구조 | workspace host, 배포 mode |
| Data | 테이블 및 특징 참조 | 환경별 catalog와 schema |
| Model | endpoint 리소스 정의 | 등록 모델 버전 |
| Identity | run-as 필드 형태 | 환경별 service principal |
| Compute | job 또는 endpoint 리소스 종류 | workspace에서 허용된 크기와 정책 |

### 모델 버전 중복 없이 관리
Endpoint 리소스는 등록 모델과 버전을 참조할 수 있습니다. Staging과 production에서 다른 버전을 쓴다면 target별 변수나 승인된 release parameter로 버전을 전달합니다. Endpoint 정의를 재사용하되 배포한 artifact 버전은 각 target별로 명시하고 기록합니다.

릴리스 과정에 정확한 artifact가 필요하다면 production을 가변 alias에 조용히 연결하지 않습니다. Alias가 승인 후 이동하면 다음 배포에서 다른 artifact가 해석될 수 있습니다. 재현성이 중요할 때 명시적 모델 버전을 배포하거나 실제 해석된 모델 identity를 기록합니다. Mutable alias는 생명주기 상태에 유용하지만 bundle과 운영자가 일관된 의미로 사용해야 합니다.

Catalog와 schema에도 같은 원칙을 적용합니다. 환경별 이름을 다르게 해도 리소스 구조는 유지할 수 있습니다. 설계상 공유가 필요한 경우가 아니면 staging과 production이 같은 출력 테이블을 쓰지 않게 합니다. 임시 테스트 데이터는 분리하고 staging 배포가 production endpoint를 같은 이름과 workspace로 덮어쓰지 않는지 확인합니다.

### 완전한 프로젝트 단위 릴리스 검증
배포 전 bundle을 검증하고 target을 리뷰합니다. 그 후 data, model, experiment, endpoint 접근을 확인합니다. 리소스 생성은 성공해도 모델 package dependency나 Unity Catalog grants가 없어 endpoint가 모델을 읽지 못할 수 있습니다. Integration 검사는 정의만이 아니라 staging의 실제 workload를 시험해야 합니다.

배포 후 endpoint 상태, 모델 버전, job 실행, 출력 경로를 확인하고 source revision 및 target을 기록합니다. UI에서 endpoint를 변경했다면 다음 bundle 배포가 source-defined 설정을 복원할 수 있습니다. 변경을 bundle에 넣고 재배포해 검토 상태와 실행 중인 리소스가 일치하게 합니다.

## 실제 적용
팀은 단일 serving endpoint 리소스를 정의하고 각 target에 workspace, catalog, schema, 승인 모델 버전을 지정합니다. 개발은 반복 시험용 소형 모델 버전을 사용하고 production은 승인된 release version을 명시적으로 받습니다. source 변경은 target을 갱신하기 전에 검토합니다.

```bash
databricks bundle validate --target dev
databricks bundle deploy --target dev --var model_version=12

# After staging validation and release approval:
databricks bundle validate --target prod
databricks bundle deploy --target prod --var model_version=12
```

릴리스 로그에는 commit, target, 해석 모델 버전, endpoint 상태를 기록합니다. Staging 배포 후 합성 요청으로 endpoint를 질의합니다. Production 배포 전 target이 production catalog로 해석되는지, deployment identity가 모델과 특징 테이블을 읽을 수 있는지 확인합니다.

### 사례: 시험한 모델 버전을 릴리스에 연결하기

스테이징 엔드포인트는 모델 버전 12로 정상 동작하고 릴리스 티켓은 버전 12의 프로덕션 사용을 승인합니다. 승격 전에 노트북 실행이 버전 13을 등록하고 변경 가능한 별칭을 새 버전으로 옮깁니다. bundle 대상은 여전히 변경 불가능한 버전이 아니라 별칭을 해석합니다. 따라서 검증 성공만으로 프로덕션에서 어떤 아티팩트를 로드할지 알 수 없습니다. 운영자는 대상 설정의 해석된 모델 정체성, 등록 모델 이력, 승인 기록, 엔드포인트 리소스를 확인합니다. 릴리스에서 버전 12가 필요하다면 bundle 또는 승인된 릴리스 파라미터가 명시적으로 버전 12를 해석해야 하며, 프로덕션 대상을 다시 검증해야 합니다.

팀은 스테이징 승인을 통과한 검토된 소스 개정과 모델 버전을 그대로 승격합니다. 변경 적용 전에 프로덕션 워크스페이스, 카탈로그와 스키마, 배포 정체성, 엔드포인트 이름, 해석된 서빙 모델을 확인합니다. 배포 후 엔드포인트 상태와 서빙 버전을 확인한 다음 합성 요청을 보내 응답 형태를 검증합니다. 기록에는 커밋, 대상, 해석된 버전, 검증 결과, 배포 결과, 테스트 요청 결과를 포함합니다. 긴급 UI 수정으로 엔드포인트가 변경되면 이를 기록하고 다음 릴리스 전에 bundle 정의를 업데이트해 원본과 런타임이 서로 다른 기준 상태가 되지 않게 합니다.

이 근거는 리소스 설정과 아티팩트 승인을 분리합니다. 엔드포인트는 정상이어도 승인되지 않은 버전을 제공할 수 있고, 등록된 버전도 관련 승인 검사를 통과하지 않았을 수 있습니다. 대상 이름이나 별칭만으로 아티팩트 정체성을 확정할 수 없습니다. 정확한 소스 개정과 해석된 모델 버전이 검토된 릴리스 근거와 일치할 때만 배포 결정을 정당화할 수 있습니다.

:::predict 모델 버전 12로 스테이징 승인을 통과했지만 프로덕션 전에 변경 가능한 별칭이 버전 13을 가리키게 되었고 bundle은 여전히 그 별칭을 참조합니다. 승격 전에 무엇을 확인해야 할까요?
프로덕션 대상에서 정확한 모델 정체성을 해석해 기록하고 승인된 버전 12 및 스테이징 시험 bundle 개정과 일치하는지 확인한 다음, 대상을 검증하고 배포 후 서빙 버전을 확인합니다. 별칭 이름만으로 로드될 아티팩트를 증명할 수 없습니다.
:::

```oca-lab
{
  "id": "dbmlp-2-3b-version-promotion",
  "type": "branch",
  "title": "검토된 bundle 버전 승격",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "스테이징은 모델 버전 12로 승인됐지만 프로덕션 bundle이 이제 버전 13을 가리키는 변경 가능한 별칭을 사용합니다. 릴리스 관리자가 먼저 해야 할 일은 무엇인가요?",
      "choices": [
        {
          "label": "엔드포인트가 이미 검증을 통과했으므로 별칭을 배포합니다",
          "verdict": "avoid",
          "outcome": "승인 또는 시험하지 않은 아티팩트가 프로덕션에 도달할 수 있습니다.",
          "explain": "대상 검증으로 변경 가능한 별칭이 고정되지는 않습니다. 배포 전에 해석된 아티팩트가 릴리스 티켓과 일치해야 합니다."
        },
        {
          "label": "승격을 멈추고 프로덕션 대상을 승인된 모델 버전과 검토된 소스 개정으로 해석합니다",
          "verdict": "best",
          "outcome": "릴리스 후보가 명시적이고 검토 가능한 아티팩트 근거에 연결됩니다.",
          "explain": "승인은 버전 12와 스테이징 시험 개정을 대상으로 합니다. 둘 다 확인해야 별칭 변경이 후보를 조용히 바꾸지 않습니다.",
          "next": "verify"
        }
      ]
    },
    "verify": {
      "prompt": "대상이 이제 버전 12와 승인된 커밋을 명시적으로 해석합니다. 승격 검사를 마치려면 어떤 근거가 더 필요한가요?",
      "choices": [
        {
          "label": "명시적 대상을 배포한 뒤 워크스페이스, 엔드포인트 상태, 서빙 버전, 합성 응답을 확인합니다",
          "verdict": "best",
          "outcome": "배포된 리소스와 아티팩트를 승인된 릴리스와 대조합니다.",
          "explain": "배포 후 근거로 엔드포인트가 실제 제공하는 모델과 요청 경로의 예상 동작 여부를 확인합니다."
        },
        {
          "label": "CLI 명령이 성공 종료됐다고만 기록합니다",
          "verdict": "avoid",
          "outcome": "이 기록에는 실제 대상이나 서빙 아티팩트가 표시되지 않습니다.",
          "explain": "명령 상태만으로 워크스페이스, 엔드포인트 상태, 모델 버전, 요청 동작을 확인할 수 없습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- Bundle 관리 endpoint만 UI에서 수정합니다. 다음 배포가 source 설정으로 되돌릴 수 있습니다.
- Target을 검토하지 않고 배포합니다. 잘못된 target은 production을 바꿀 수 있습니다.
- 모든 환경이 하나의 catalog를 공유합니다. Staging 테스트가 production 데이터나 모델을 오염시킬 수 있습니다.
- 해석 버전을 기록하지 않고 mutable alias를 씁니다. 이후 배포가 다른 artifact를 사용할 수 있습니다.
- Validation을 접근 시험으로 간주합니다. 각 workspace에서 실제 model 및 feature 권한을 검사합니다.
- 개발자 identity를 production 자동화에 사용합니다. 권한을 제한한 service identity를 씁니다.
:::

:::exam-lens 시험 초점
- Bundle에 포함할 Databricks 리소스를 식별합니다.
- 공통 프로젝트 정의와 target별 값을 분리합니다.
- Target 및 variable로 환경과 모델 버전을 통제합니다.
- Bundle 밖의 변경이 source와 drift하는 이유를 설명합니다.
- 릴리스 validation에 staging 통합 및 production identity 시험을 포함합니다.
:::

## 요약
- Bundle은 ML 코드와 리소스를 source-controlled 프로젝트로 정의합니다.
- Target은 workspace와 환경별 구성을 선택합니다.
- 변수는 endpoint 정의 복제 없이 모델 버전을 고를 수 있습니다.
- Bundle 관리 리소스는 source에서 바꾸고 다시 배포합니다.
- 구성 검증과 target workspace의 runtime 접근을 모두 확인합니다.
- Source revision, target, 해석 모델 버전, 배포 결과를 기록합니다.
