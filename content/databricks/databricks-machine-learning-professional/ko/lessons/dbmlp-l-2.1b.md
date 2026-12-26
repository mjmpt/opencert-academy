---
id: dbmlp-l-2.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.1
lang: ko
title: ML 모델 승격 흐름과 검증 게이트 설계
summary: 코드와 모델 아티팩트의 승격 책임을 구분하고 명시된 모델 버전 및 검증 근거를 각 생명주기 단계에 전달합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - development
  - staging
  - production
- url: https://docs.databricks.com/aws/en/machine-learning/manage-model-lifecycle/
  title: Manage model lifecycle in Unity Catalog
  checked: '2026-12-19'
  expect:
  - model version
  - Unity Catalog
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
결제 회사의 새 fraud 모델이 오프라인 평가를 통과했습니다. 엔지니어는 승인된 code, feature, model version을 식별할 수 있도록 production에 옮기려 합니다. 현재는 notebook을 복사하고 production endpoint를 수동 편집합니다. ML 책임자는 감사 및 반복 실행이 가능한 생명주기와 승격 흐름을 정의해야 합니다.
:::

## 알아야 할 내용
### Development, staging, production 구분
Development에서는 data scientist가 feature를 탐색하고 후보 모델을 학습합니다. 이 환경의 접근은 반드시 통제되어 있지는 않으며 권한에 따라 개발 데이터 또는 승인된 production 데이터를 사용할 수 있습니다. 결과물은 검토 가능한 code와 후보 근거여야 합니다. 나중에 notebook을 다시 실행하겠다는 비공식 약속만으로는 충분하지 않습니다.

Staging에서는 production과 비슷한 환경에서 project code 및 구성요소 사이의 상호작용을 시험합니다. 임시 모델과 테이블은 staging 전용 Unity Catalog 자산으로 둡니다. Unit test는 작은 함수 동작을 검사하고 integration test는 feature, training, inference, monitoring, serving이 연결되는 동작을 확인합니다. Test 자산은 이후 제거할 수 있지만 test 결과와 release 근거는 보존합니다.

Production에는 더 엄격한 접근 및 변경 통제가 필요합니다. Production job은 승인된 code, 알려진 dependency, 거버넌스가 적용된 데이터를 사용해야 합니다. 배포 기록에는 source version, target workspace, 관련 resource 구성이 분명해야 합니다. 정상 release 경로 밖에서 수동 수정하면 실제 환경이 source 정의와 달라질 수 있습니다. 그러면 이후 배포가 그 수정을 덮어쓰거나 같은 상태를 다시 만들지 못합니다.

### Pipeline이 code와 model artifact 중 무엇을 승격하는지 결정
MLOps workflow에서는 code가 환경 사이에서 승격되고 모델은 대상 환경의 production 데이터와 구성으로 학습될 수 있습니다. 그러면 production 모델은 검토된 code로 생성되며 데이터 접근을 단순화할 수 있습니다. 다른 방법은 검증된 model artifact를 환경 간 승격하는 것입니다. 학습 비용이 높거나 정확히 시험된 artifact를 유지해야 할 때 적절할 수 있습니다.

두 방법은 서로 다른 운영 요구에 답합니다. Code를 승격하면 최종 production 학습 run은 staging 모델과 데이터 및 시점이 다를 수 있습니다. Artifact를 승격하면 시험한 모델 바이트를 보존하지만 production dependency, permission, 데이터와 호환되어야 합니다. 팀은 동일 artifact 유지, production 데이터로 재학습, 또는 관리된 절충 중 무엇을 보장할지 정합니다. 실제 배포 모델이 무엇인지 기록하지 않고 두 패턴을 혼합하지 않습니다.

Unity Catalog model registry는 관리되는 model version과 생명주기 metadata를 제공합니다. 등록된 버전은 구체적인 artifact와 관련 정보를 식별합니다. `Champion`, `Challenger` 같은 alias는 팀의 선택 상태를 나타낼 수 있지만 그 자체가 품질 평가를 뜻하지는 않습니다. 검증 pipeline은 필수 조건을 통과한 뒤에만 alias를 부여하거나 이동해야 합니다.

### 명시적인 validation 및 deployment gate 구성
Model validation은 필수 metadata, signature, 입력 형식, permission, 평가 metric, 선택된 slice를 검사할 수 있습니다. 정확한 검사는 사용 위험에 따라 정합니다. 규제된 의사결정이라면 compliance와 인구 또는 상품별 성능을 확인할 수 있습니다. 소비자 추천 모델은 품질 및 endpoint 비용에 중점을 둘 수 있습니다. 후보를 실행하기 전에 기준을 정해 결과가 나온 뒤 승인 규칙을 바꿔 낮은 품질을 합리화하지 못하게 합니다.

Deployment 단계는 검증된 후보를 승격하거나 현재 모델과 비교하거나 serving 인프라를 만들 수 있습니다. Pipeline은 training 단계에서 분명한 model URI 또는 version을 받아야 합니다. 변할 수 있는 notebook 상태나 암묵적인 `latest` 이름에 의존하지 않습니다. Registration API가 version을 반환하면 validation과 deployment에 그 version을 전달해 모든 단계가 동일한 후보를 처리하도록 합니다.

Deployment와 inference는 서로 다른 생명주기 책임입니다. Deployment pipeline은 endpoint와 traffic을 구성합니다. Inference pipeline은 입력을 보내고 prediction을 기록합니다. 새 모델 version이 endpoint에 배포되어도 batch job은 이전 모델을 계속 사용할 수 있습니다. 각 경로의 버전을 기록하고 release를 동기화할 방법을 계획합니다. Rollback에 대비해 함께 복구해야 하는 이전 버전, traffic 구성, feature 정의를 확인합니다.

### 각 전환의 근거 보존
Source commit, 학습 데이터 기간, feature 정의, metric, validation 상태를 model version 또는 생성 run에 연결합니다. 누가 언제 release를 승인했는지 감사 기록으로 남깁니다. CI/CD pipeline은 validation이 실패하거나 수동 승인이 필요할 때 검토자에게 알릴 수 있습니다. Gate가 실패하면 승격을 멈추고 조치 가능한 근거를 남겨야 합니다. 다음 후보를 알리지 않고 고르는 방식은 피합니다.

조직 정책에 따라 development, staging, production의 catalog 또는 schema를 분리합니다. Resource 이름과 접근 통제도 환경 경계를 드러내야 합니다. Production workflow의 service principal은 feature 읽기, model 등록 또는 load, endpoint 업데이트에 필요한 권한만 받아야 합니다. 더 넓은 권한을 가진 사용자 계정으로 test하면 실제 production 권한 누락을 발견하지 못할 수 있습니다.

| 생명주기 단계 | 주요 책임 | 일반적인 근거 |
|---|---|---|
| Development | 실험 및 pipeline code 작성 | MLflow run, source commit, 후보 metric |
| Staging | production과 유사한 환경에서 통합 release 시험 | Unit 및 integration test 결과, 임시 자산 |
| Validation | 특정 후보의 진행 가능 여부 결정 | Version URI, schema 검사, metric, slice 결과 |
| Production deployment | Job, endpoint, 승인 version 구성 | 배포 기록, model version, traffic 설정 |
| Monitoring | 품질, drift, 서비스 문제 감지 | Inference table, monitor metric, alert |

## 실제 적용
Fraud 팀은 development catalog에서 후보를 만들고 version URI를 기록합니다. Staging pipeline은 바로 그 URI를 load하고 입력 signature를 확인하고 대표 holdout에서 점수를 계산하며 serving identity가 feature dependency를 읽을 수 있는지 검사합니다. Release 단계는 모든 검사를 통과한 뒤에만 후보를 승격합니다. Production 배포 기록에는 선택된 version과 endpoint 구성을 남깁니다.

```text
개발 환경에서 학습
  -> 후보 모델 URI 기록
  -> 스테이징 환경에서 해당 URI 검증
  -> 승인 후 프로덕션 환경에 등록 또는 승격
  -> 기록한 모델 버전 배포
  -> 추론 및 엔드포인트 동작 모니터링
```

Code 승격을 선택하더라도 비교 및 validation을 위해 staging 후보를 기록합니다. 그런 다음 승인된 production 입력을 사용해 production training code를 실행하고 새 production artifact version을 따로 기록합니다. Release 기록에는 production에서 모델을 다시 학습했음을 명시해 배포된 바이트가 staging artifact와 동일하다고 감사자가 가정하지 않게 합니다.

:::predict 개발과 스테이징은 모두 통과했지만 스테이징 작업은 모델 URI `models:/risk/42`를 검증했습니다. 다른 실행이 별칭을 변경한 뒤 프로덕션 작업은 `Champion` 별칭을 해석합니다. 우발적인 대체를 막아야 할 제어는 무엇인가요?
시험된 모델 URI 또는 명시적 버전을 릴리스 워크플로에 전달하고 프로덕션 작업이 동일한 승인 후보를 해석하는지 확인합니다. 의도적으로 재학습한다면 자체 계보와 검증 근거가 있는 별도의 프로덕션 아티팩트로 기록합니다.
:::

### 사례 검토: 단계 간 후보 정체성 유지하기

릴리스 기록은 검토된 코드와 그 코드가 만든 모델 아티팩트를 구분해야 합니다. 별칭만 전달하는 파이프라인은 스테이징과 프로덕션 사이에서 다른 버전을 조용히 바꿔 끼울 수 있습니다. 정확한 URI, 카탈로그와 모델 이름, 버전, 생성 실행, 커밋을 승격 결정의 입력으로 기록합니다. 각 단계에서 해석된 정체성을 보고해 검토자가 검증을 통과한 후보와 등록 또는 배포되는 후보를 비교할 수 있게 합니다.

아티팩트를 승격하기로 했다면 스테이징 검증은 나중에 배포할 바로 그 아티팩트에 적용되어야 합니다. 코드를 승격하는 전략이라면 프로덕션에서 새 아티팩트를 학습할 수 있지만 새 버전으로 표시하고 서빙 전에 프로덕션 정책에 따라 평가해야 합니다. 어느 방식이든 환경 설정과 권한을 명시합니다. 스테이징은 광범위한 프로덕션 쓰기 권한 없이 관련 통합 동작을 시험해야 합니다. 스테이징 엔드포인트 성공이 임의의 프로덕션 버전을 승인하는 것은 아닙니다. 이는 기록된 후보와 계약에 대한 근거입니다. 근거가 맞지 않으면 편리한 별칭을 동등성의 증거로 해석하지 말고 전환을 멈춘 뒤 정체성 불일치를 해결하고 게이트를 다시 실행합니다.

```oca-lab
{
  "id": "dbmlp-21b-promotion-identity",
  "type": "branch",
  "title": "승격 과정에서 승인된 모델 정체성 유지",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "스테이징에서 `models:/risk/42`를 검증했지만 프로덕션 작업은 `Champion` 별칭만 받습니다. 배포 전에 릴리스 소유자가 해야 할 일은 무엇인가요?",
      "choices": [
        {
          "label": "검증된 URI 또는 명시적 버전을 워크플로에 전달하고 프로덕션에서 해석된 후보를 확인합니다.",
          "verdict": "best",
          "outcome": "릴리스 게이트에서 배포 후보와 스테이징을 통과한 후보를 비교할 수 있습니다.",
          "explain": "명시적 정체성이 검증 근거를 배포 대상에 적용할 수 있게 합니다.",
          "next": "gate"
        },
        {
          "label": "스테이징 중 별칭을 한 번 해석하고 프로덕션 전까지 바뀌지 않는다고 가정합니다.",
          "verdict": "avoid",
          "outcome": "이후 별칭이 바뀌면 프로덕션에서 시험하지 않은 모델을 가리킬 수 있습니다.",
          "explain": "별칭은 변경 가능한 참조이므로 그 자체로 후보 정체성을 보존하지 않습니다."
        }
      ]
    },
    "gate": {
      "prompt": "정확한 버전은 일치하지만 스테이징 보고서에는 특성 스키마 검증이 없습니다. 변경 사항은 특성 열의 자료형을 수정했습니다. 다음 단계로 적절한 것은 무엇인가요?",
      "choices": [
        {
          "label": "승격을 멈추고 변경된 특성에 대한 계약 검사를 추가한 다음 관련 스테이징 게이트를 다시 실행합니다.",
          "verdict": "best",
          "outcome": "프로덕션 변경 전에 누락된 위험 근거를 시험합니다.",
          "explain": "열 자료형 변경은 조회와 모델 시그니처 호환성에 모두 영향을 줄 수 있습니다."
        },
        {
          "label": "후보 버전은 변경 불가능하므로 진행합니다.",
          "verdict": "avoid",
          "outcome": "정체성은 확인했지만 변경된 계약은 시험하지 않았습니다.",
          "explain": "정확한 아티팩트 참조가 변경된 동작에 대한 게이트를 대신하지 않습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Production을 test catalog로 씁니다.** 임시 staging 자산을 격리하고 production write를 제한합니다.
- **버전 없이 `latest`를 승격합니다.** Candidate URI 또는 version을 task 사이에 명시적으로 전달합니다.
- **Model alias를 validation으로 취급합니다.** Metric, 형식, 정책 검사를 통과한 뒤 alias를 변경합니다.
- **Code 승격과 artifact 승격을 혼동합니다.** Production이 재학습하는지 시험된 artifact를 배포하는지 기록합니다.
- **개발자 workspace에서만 시험합니다.** Staging 및 production identity로 권한과 동작을 검증합니다.
- **Batch와 endpoint version이 다를 수 있음을 잊습니다.** Inference 경로별 version을 기록하고 감시합니다.
:::

:::exam-lens 시험 초점
- Development, staging, validation, deployment, monitoring의 책임을 연결합니다.
- Code 승격과 model artifact 승격의 차이를 비교합니다.
- Unity Catalog model version과 alias가 나타내는 정보를 설명합니다.
- 부적격 후보를 멈추는 validation gate를 설계합니다.
- Pipeline 단계 사이에 명시적인 model version을 전달하고 production 동작을 기록합니다.
:::

## 요약
- Model 생명주기는 개발, 통합 시험, 후보 검증, production 배포, 모니터링을 분리합니다.
- Code 또는 artifact 중 무엇을 승격하는지 팀이 정하고 release 기록에 남깁니다.
- 등록 model version 및 alias는 자체적으로 후보 품질을 승인하지 않습니다.
- Pipeline은 `latest` 대신 정확한 model URI 또는 version을 단계 사이에 전달합니다.
- Batch와 endpoint 버전을 각각 기록하고 permission 및 rollback을 확인합니다.
