---
id: dbmlp-l-2.4b
exam: databricks-machine-learning-professional
lang: ko
title: "검증 근거에 기반한 후보 모델 승격 게이트"
summary: "Drift 신호와 후보 선택을 분리하고 사전 기준으로 평가한 뒤 안전하게 production 버전을 교체합니다."
---
## 시나리오
소매 수요 모델은 공급업체가 상품 catalog를 바꾼 뒤 오차가 늘었습니다. Monitor alert가 재학습을 시작해 후보 네 개를 만들었습니다. Training 점수가 가장 높은 후보는 최근 validation 기간에서 성능이 낮았습니다. ML 책임자는 workflow가 후보를 어떻게 선택할지, 현재 production 버전을 언제 안전하게 바꿀지 정해야 합니다.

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

## 흔한 실수
- **Training 점수가 가장 높은 후보를 승격합니다.** Holdout 근거와 업무 threshold로 선택합니다.
- **Drift를 모델 실패의 증거로 봅니다.** 재학습 전에 데이터 품질 및 유효성을 확인합니다.
- **서로 다른 기간의 후보를 비교합니다.** 입력, label, metric 정의를 정렬합니다.
- **Mutable alias만 배포 입력으로 사용합니다.** Validation부터 deployment까지 정확한 후보 version을 전달합니다.
- **Validation이 끝나기 전에 배포합니다.** 명시적 통과 상태에 승격을 종속시킵니다.
- **이전 모델을 즉시 제거합니다.** 새 version이 안정될 때까지 시험된 rollback 경로를 보존합니다.

## 시험 초점
- Monitoring trigger, 재학습, validation, deployment 결정을 분리합니다.
- 사전 정의 metric과 slice 조건으로 후보를 선택합니다.
- Training score만으로 승격을 정당화할 수 없는 이유를 설명합니다.
- Workflow task 사이에 정확한 model version을 전달합니다.
- 측정 가능한 threshold와 보존된 version으로 canary 또는 rollback을 계획합니다.

## 요약
- Alert는 조사를 시작할 수 있지만 후보 승격을 결정하지 않습니다.
- 후보 평가 전 수용 기준과 비교 기간을 정합니다.
- 정확한 version의 후보를 validation한 다음 별도 승격 단계로 넘깁니다.
- 실패한 후보는 기존 production version을 대체하지 않습니다.
- Rollback을 위해 이전 model, feature 정의, endpoint 구성을 함께 보존합니다.
