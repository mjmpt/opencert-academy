---
id: dbmlp-l-2.4b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.4
lang: ko
title: 검증 근거에 기반한 후보 모델 승격 게이트
summary: Drift 신호와 후보 선택을 분리하고 사전 기준으로 평가한 뒤 안전하게 production 버전을 교체합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - Challenger
  - validation checks
  - SQL alerts
- url: https://docs.databricks.com/gcp/en/lakehouse-architecture/deployment-guide/observability
  title: 'Phase 9: Design observability strategy'
  checked: '2026-12-19'
  expect:
  - rollback procedures
  - performance thresholds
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
소매 수요 모델은 공급업체가 상품 catalog를 바꾼 뒤 오차가 늘었습니다. Monitor alert가 재학습을 시작해 후보 네 개를 만들었습니다. Training 점수가 가장 높은 후보는 최근 validation 기간에서 성능이 낮았습니다. ML 책임자는 workflow가 후보를 어떻게 선택할지, 현재 production 버전을 언제 안전하게 바꿀지 정해야 합니다.
:::

## 알아야 할 내용
### Alert는 trigger이지 승격 판단이 아님
Drift 또는 성능 alert는 조사할 조건이 생겼다는 뜻입니다. 팀에 알리거나 재학습 workflow를 시작할 수 있지만 새 모델이 더 낫다는 증명은 아닙니다. Drift는 data pipeline 변경, 계절성, upstream schema 문제, target 관계의 실제 변화에서 생길 수 있습니다. 원인을 이해하기 전에 재학습하면 같은 문제를 학습하거나 손상된 데이터에 모델을 맞출 수 있습니다.

재학습 workflow는 시작 이유, source data window, feature version, code revision을 기록합니다. 성능 alert가 trigger라면 label이 완전하고 prediction에 올바르게 연결되었는지 확인합니다. Label이 늦게 도착하면 최신 metric을 신뢰하기 어려울 수 있습니다. Feature drift가 trigger라면 바뀐 값이 유효하고 향후 scoring에서도 사용 가능한지 검증합니다.

입력 문제를 이해한 뒤 통제된 training pipeline으로 후보를 학습합니다. 후보는 holdout 또는 시간 순서를 고려한 데이터에서 평가해야 합니다. 현재 production 모델과 정렬된 데이터 및 같은 metric 정의로 비교합니다. Alert와 재학습 단계는 후보 평가 및 승격 단계와 분리합니다.

### 후보 평가 전 수용 기준 정의
Model owner는 후보 탐색 전에 최소 metric threshold를 정의합니다. 전체 성능, 특정 threshold에서의 측정값, slice 성능, latency, 업무 비용을 포함할 수 있습니다. 평균 accuracy가 개선되어도 필수 recall 하한을 어기면 후보를 거부합니다. Validation 점수가 높아도 false positive rate가 크게 올라 운영 처리 능력을 넘으면 후보는 적합하지 않습니다.

현재 및 후보 모델에 같은 evaluation split과 metric 정의를 적용합니다. Production 성능은 한 기간, 후보는 다른 기간에서 재면 차이가 품질이 아니라 모집단 구성 때문일 수 있습니다. Prediction 뒤 label이 도착한다면 올바른 prediction timestamp와 entity key를 사용해 inference record에 연결합니다.

집단별 동작이 중요한 경우 slice도 비교합니다. 전체 집계는 지역, 상품 유형, 고객 channel의 성능 저하를 숨길 수 있습니다. Slice와 최소 표본 수를 정해 작은 그룹을 과잉 해석하지 않도록 합니다. 사용자 정의 metric은 재현 가능해야 하며 계산 버전을 기록합니다.

### Validation과 deployment를 별도 단계로 유지
Validation pipeline은 구체적인 model URI 또는 등록 version을 받습니다. Metadata, signature, artifact 형식, dependency, permission, metric, compliance 요구사항을 검사합니다. 통과하면 Unity Catalog의 `Challenger` alias를 부여하거나 비교 가능한 후보 상태로 표시할 수 있습니다. 실패하면 workflow를 중단하고 이유를 보고합니다.

Deployment 단계에서 후보를 승격할지, 현재 `Champion`과 비교할지, 점진 rollout을 구성할지 정합니다. Canary에 쓸 후보라도 live 근거가 rollout 기준을 충족하기 전까지 전체 production 모델로 확정할 필요는 없습니다. 승격 결정에는 model version, 평가 데이터 기간, metric, 승인자, 배포 target을 기록합니다.

새 버전이 안정될 때까지 이전 production version을 rollback 대상으로 유지합니다. Rollback trigger는 배포 성공 여부만이 아니라 관측한 성능 또는 endpoint 상태 threshold를 기준으로 정합니다. 누가 alert를 받고 이전 version을 복구할지 명시합니다. 이전 모델은 자체 feature 정의 및 serving 구성과 호환되어야 할 수 있으므로 model, feature, endpoint 관계도 보존합니다.

### 자동화를 제한하고 감사 가능하게 구성
Alert 기반 재학습은 작은 metric 변화마다 전체 학습 run을 만들면 잡음이 커질 수 있습니다. Threshold, 최소 관측량, cooldown, 중복 제거 동작을 설정합니다. 자동 근거만으로 충분하지 않은 고위험 모델은 수동 승인 단계를 둡니다. 실패한 training 및 validation 시도를 조용히 무한 재시도하지 말고 기록합니다.

Deployment workflow에는 validation된 model version만 전달합니다. 여러 단계에서 해석 결과를 저장하지 않은 mutable alias에 의존하지 않습니다. 정확한 version을 다음 단계에 넘깁니다. 평가 중 다른 run이 새 version을 만들더라도 배포 대상이 바뀌면 안 됩니다. 구체적인 후보 URI를 전달하면 workflow를 결정적으로 실행할 수 있습니다.

| 단계 | 입력 | 결정 |
|---|---|---|
| Alert | Drift 또는 성능 metric | 조사 또는 재학습 여부 |
| Training | 검증된 데이터와 code 기간 | 후보 artifact 및 run 기록 |
| Validation | 정확한 후보 version | 사전 검사 통과 또는 실패 |
| Promotion | 검증 후보와 현재 champion | 승격, canary, 비교, 거부 |
| Monitoring | Production prediction, label, endpoint metric | 계속 serving, 경보, rollback |

## 실제 적용
소매 workflow는 충분한 데이터량에서 drift metric이 합의 threshold를 넘으면 시작합니다. Source freshness를 확인하고 재학습한 다음 후보를 각각 staging catalog에 등록합니다. Validation task는 각 정확한 model version을 같은 최신 holdout 및 주요 상품 slice에서 평가합니다. 모든 수용 기준을 통과한 가장 적합한 후보만 challenger가 됩니다. 아무 후보도 통과하지 못하면 현재 production version을 유지하고 owner에게 알립니다.

Deployment task는 일반 모델 이름이 아니라 challenger version URI를 받습니다. Staging에 배포해 endpoint smoke test를 하고 통제된 production rollout을 수행합니다. Monitoring job은 실제 outcome과 endpoint 상태를 정의된 rollback threshold와 비교합니다. Run 기록은 trigger 이유, 후보 metric, 결정, 배포 version을 남깁니다.

### 사례: 이벤트 기반 평가 워크플로 범위 정하기

새 등록 모델 버전에서 이벤트가 발생해 평가 워크플로가 시작됩니다. 후보가 아직 릴리스된 것은 아닙니다. 워크플로는 고정 기준 데이터 세트를 로드해 스키마와 레이블 범위를 검증하고 모델 버전을 기록한 뒤 합의된 승인 지표를 계산합니다. 기준 데이터 사용 불가, 입력 스키마 변경, 후보 임계값 미달 등으로 실행이 실패할 수 있습니다. 인프라 오류 재시도가 품질 실패를 통과로 바꾸지 않도록 각 결과를 별도로 기록합니다.

후보가 통과하면 소스 개정, 모델 버전, 데이터 세트 참조, 지표 값, 임계값 설정, 실행 시각을 포함한 검토 근거를 만듭니다. 릴리스 단계에는 권한 있는 승인이 필요하며 대상 워크스페이스와 배포 정체성을 독립적으로 확인합니다. 이벤트나 평가 태스크 성공만으로 승인을 추론하지 않습니다. 배포 후에는 제한된 스모크 검사로 엔드포인트 준비 상태와 합성 요청을 검증합니다. 검사에 실패하면 워크플로는 멈추고 소유자에게 알립니다. 배포와 롤백을 무제한 반복하지 않습니다. 트리거를 활성화하기 전에 롤백 정책과 임계값을 문서화합니다.

경보 경로에는 운영자가 민감한 요청 데이터를 노출하지 않고 결정을 재현할 만큼의 맥락을 포함합니다. 실행 ID, 후보 버전, 실패 단계, 관련 지표 요약을 기록합니다. 중복 이벤트가 도착하면 멱등성 제어로 반복 상태 변경을 막습니다. 늦은 레이블은 이후 품질 평가를 갱신할 수 있지만 누락된 근거를 소급해 승인으로 바꾸지는 않습니다. 트리거, 검증, 승인, 배포, 배포 후 검사를 분리하면 자동화를 감사할 수 있고 권한 범위도 제한됩니다.

:::predict 버전 생성 이벤트로 워크플로가 시작됐지만 현재 기간의 레이블 행이 없고 릴리스 단계는 자동 실행되도록 설정돼 있습니다. 승격을 허용하기 전에 소유자가 확인해야 할 것은 무엇인가요?
정의된 레이블 범위 요구사항, 후보와 기준 버전, 평가 근거, 승인 경계를 확인합니다. 레이블이 없으면 품질을 검증할 수 없습니다. 이벤트와 워크플로 시작 성공은 배포를 승인하지 않습니다.
:::

```oca-lab
{
  "id": "dbmlp-2-4b-event-gate",
  "type": "branch",
  "title": "이벤트 트리거 모델 릴리스 검토",
  "start": "event",
  "nodes": {
    "event": {
      "prompt": "모델 버전 이벤트로 평가가 시작됐지만 실행에 현재 기간 레이블은 없습니다. 릴리스 단계는 자동입니다. 소유자가 먼저 해야 할 일은 무엇인가요?",
      "choices": [
        {
          "label": "워크플로가 성공적으로 시작됐으므로 이벤트로 후보를 승격합니다",
          "verdict": "avoid",
          "outcome": "검증하지 않은 후보가 프로덕션에 도달할 수 있습니다.",
          "explain": "워크플로 시작 상태는 품질 결과나 릴리스 승인이 아닙니다. 레이블이 없으면 관련 평가가 완료되지 않은 상태입니다."
        },
        {
          "label": "승격 단계를 멈추고 레이블 범위, 필수 게이트, 후보 정체성을 확인합니다",
          "verdict": "best",
          "outcome": "누락된 품질 근거를 해결할 때까지 후보는 승격되지 않습니다.",
          "explain": "트리거는 버전 생성 사실을 기록할 뿐 모델 품질을 증명하지 않습니다. 자동 단계도 정의된 승인 근거를 따라야 합니다.",
          "next": "stage"
        }
      ]
    },
    "stage": {
      "prompt": "나중에 승인된 레이블 범위를 사용할 수 있게 되었고 후보는 정의된 지표 게이트를 통과했습니다. 배포 전에 어떤 추가 검사가 필요할까요?",
      "choices": [
        {
          "label": "엔드포인트가 준비될 때까지 승격 루프를 반복 재시도합니다",
          "verdict": "avoid",
          "outcome": "판단 기록 없이 반복 상태 변경이 일어날 수 있습니다.",
          "explain": "재시도는 제한되어야 하고 알려진 실패 유형에 연결되어야 합니다. 준비 상태가 대상과 정체성 검증을 대신하지는 않습니다."
        },
        {
          "label": "근거와 승인을 기록하고 대상 및 배포 정체성을 확인한 뒤 제한된 배포 후 검사를 실행합니다",
          "verdict": "best",
          "outcome": "승격을 감사할 수 있고 배포 권한은 통제된 상태로 유지됩니다.",
          "explain": "게이트 통과는 검토를 뒷받침합니다. 명시적 대상, 정체성, 승인, 스모크 근거로 릴리스 경로를 완성합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Training 점수가 가장 높은 후보를 승격합니다.** Holdout 근거와 업무 threshold로 선택합니다.
- **Drift를 모델 실패의 증거로 봅니다.** 재학습 전에 데이터 품질 및 유효성을 확인합니다.
- **서로 다른 기간의 후보를 비교합니다.** 입력, label, metric 정의를 정렬합니다.
- **Mutable alias만 배포 입력으로 사용합니다.** Validation부터 deployment까지 정확한 후보 version을 전달합니다.
- **Validation이 끝나기 전에 배포합니다.** 명시적 통과 상태에 승격을 종속시킵니다.
- **이전 모델을 즉시 제거합니다.** 새 version이 안정될 때까지 시험된 rollback 경로를 보존합니다.
:::

:::exam-lens 시험 초점
- Monitoring trigger, 재학습, validation, deployment 결정을 분리합니다.
- 사전 정의 metric과 slice 조건으로 후보를 선택합니다.
- Training score만으로 승격을 정당화할 수 없는 이유를 설명합니다.
- Workflow task 사이에 정확한 model version을 전달합니다.
- 측정 가능한 threshold와 보존된 version으로 canary 또는 rollback을 계획합니다.
:::

## 요약
- Alert는 조사를 시작할 수 있지만 후보 승격을 결정하지 않습니다.
- 후보 평가 전 수용 기준과 비교 기간을 정합니다.
- 정확한 version의 후보를 validation한 다음 별도 승격 단계로 넘깁니다.
- 실패한 후보는 기존 production version을 대체하지 않습니다.
- Rollback을 위해 이전 model, feature 정의, endpoint 구성을 함께 보존합니다.
