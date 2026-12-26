---
id: dbmlp-l-1.3c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.3
lang: ko
title: 분산 tuning trial을 신뢰할 수 있는 근거로 비교
summary: 비교 가능한 tuning run을 추적하고 실패를 구별하며 최고 score만이 아닌 validation 근거로 후보를 선택합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Distributed hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - MLflow
  - Optuna
- url: https://docs.databricks.com/aws/en/machine-learning/ray/ray-mlflow
  title: Ray and MLflow
  checked: '2026-12-19'
  expect:
  - Ray Tune
  - MLflow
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
미디어 회사는 ranking model을 위한 분산 hyperparameter 탐색을 수행합니다. 한 study에서 매우 높은 validation score가 나왔지만 해당 trial은 다른 data snapshot과 metric 정의를 사용했습니다. Worker 재시작 뒤 병렬 trial 일부가 실패했고 두 번째 engineer는 해당 trial이 재개됐는지 다시 시작했는지 알 수 없습니다. 팀은 탐색을 재현 가능하게 하고 유용한 trial 근거를 보존하며 같은 평가 기준을 사용한 후보끼리 비교해야 합니다.
:::

## 알아야 할 내용
### Trial의 맥락을 기록해야 결과를 쓸 수 있음
Hyperparameter tuning은 training 및 validation 절차 아래 여러 구성을 평가합니다. 맥락 없는 metric만으로 모델을 비교할 수 없습니다. Data version 또는 시간 범위, feature logic, split 정의, metric, code version, parameter, 관련 환경을 기록합니다. 이 중 하나라도 달라지면 score를 직접 비교하지 못할 수 있습니다.

MLflow tracking은 run의 parameter, metric, artifact를 저장합니다. Tuning integration에 따라 study 또는 parent run 아래 각 trial을 child run으로 표현할 수 있습니다. 이 구조는 탐색 설정을 검토하고 후보별 근거를 확인하게 합니다. Reviewer가 study, dataset snapshot, code revision으로 필터링할 수 있도록 이름과 tag를 일관되게 사용합니다.

Artifact에 secret이나 민감 원본 행을 기록하지 않습니다. Confusion matrix, feature importance 요약, 평가 report는 유용할 수 있지만 개인정보가 포함되는지 확인합니다. 크거나 제한된 데이터는 거버넌스 관리 storage에 두고 무제한 artifact 위치에 복사하는 대신 적절한 권한의 reference를 기록합니다.

### 병렬 탐색은 실행을 바꾸지만 평가 규칙은 바꾸지 않음
Optuna 및 Ray는 trial을 동시에 실행하는 분산 탐색 방식을 지원합니다. Compute가 충분하면 경과 시간을 줄일 수 있지만 더 좋은 탐색이나 최종 모델을 보장하지 않습니다. Search strategy, 자원 한도, trial 시간, 재현성을 고려합니다. 큰 study를 시작하기 전에 objective와 탐색 공간을 정의합니다.

병렬 trial은 실행마다 다른 순서로 완료될 수 있습니다. 이전 결과로 다음 후보를 정하는 optimization algorithm은 concurrency 때문에 탐색 순서가 달라질 수 있습니다. 고정 seed는 일부 동작을 재현하는 데 도움이 되지만 모든 환경에서 분산 실행을 완전히 deterministic하게 만들지는 않습니다. Study 구성을 기록하고 선택한 algorithm의 재현 보장을 이해합니다.

실패를 계획합니다. Trial은 유효하지 않은 hyperparameter, data quality, resource 부족, worker 손실, code 결함 때문에 실패할 수 있습니다. Study는 오류와 trial parameter를 보존해야 합니다. 사용 중인 integration이 명시적으로 그렇게 표현하지 않는 한 실패를 낮은 numeric metric으로 조용히 바꾸지 않습니다. 실패한 trial은 진단 근거이지 유효한 모델 결과가 아닙니다.

### 공정한 비교로 후보 선택
넓은 탐색에서 가장 높은 metric은 여러 설정을 비교할수록 validation set에 과적합할 수 있습니다. Tuning에 사용하지 않은 별도 test set을 최종 평가에 사용합니다. 합의된 주 metric으로 후보를 비교하고 latency, model size, 안정성, subgroup 동작 같은 추가 요구사항도 확인합니다. Production 제약을 어기면 단일 validation 점수가 가장 높더라도 그 모델이 최종 선택이 아닐 수 있습니다.

후보마다 같은 data split과 metric 구현을 사용했는지 확인합니다. 한 trial이 다른 fold 전략을 쓰거나 일부 행을 다르게 걸렀다면 직접 순위에서 제외하거나 공통 절차로 다시 실행합니다. 변동성이 중요하면 여러 fold 또는 seed를 사용하고 선언된 protocol로 최종 비교합니다.

Study에서 선택 모델 version까지 명확한 연결을 보존합니다. 선택 run을 기록된 model artifact, 평가 report, 등록 기록에 연결합니다. 최고 validation score가 아닌 후보를 선택했다면 latency 감소, 더 나은 calibration, 안정적인 subgroup 성능 등 근거로 결정을 설명합니다. 그러면 dashboard에서 점수만 눌러 고르는 대신 검토 가능한 선택 기록이 됩니다.

| Trial 결과 | 의미 | 적절한 대응 |
|---|---|---|
| 유효 metric으로 완료 | 후보 학습 및 평가 성공 | 공통 평가 protocol로 비교 |
| 유효하지 않은 parameter로 실패 | 탐색 공간에 사용할 수 없는 설정이 포함 | 제약을 확인하고 실패 기록 보존 |
| 인프라 문제로 실패 | Compute 또는 worker 문제로 실행 중단 | 안전하면 재시도하되 모델 score로 보지 않음 |
| 다른 data snapshot에서 완료 | 근거를 직접 비교할 수 없음 | 공통 데이터로 재실행하거나 별도 표시 |
| 최고 validation score | Tuning metric에서 좋은 결과 | Holdout 및 배포 제약으로 추가 평가 |

## 실제 적용
ML engineer는 이름이 있는 objective, parameter 탐색 공간, validation split, data snapshot ID를 포함한 study를 만듭니다. Trial마다 parameter, metric 값, 상태, 유용한 artifact를 기록합니다. Parent tracking record에는 study 이름, code revision, package 환경, 탐색 구성을 둡니다. Worker는 잘못된 parameter 조합과 인프라 중단을 구별할 수 있는 실패 정보를 남깁니다.

```python
with mlflow.start_run(run_name="ranking-optuna-study") as parent:
    mlflow.log_param("data_snapshot", snapshot_id)
    mlflow.log_param("metric", "ndcg_at_10")
    mlflow.log_param("validation_split", "time-based-v3")
    study.optimize(objective, n_trials=80, n_jobs=4)
    mlflow.log_metric("completed_trials", completed_count)
    mlflow.log_metric("failed_trials", failed_count)
```

예시는 study 수준 context를 보이며 완전한 분산 Optuna 설정은 아닙니다. 실제 Databricks integration은 현재 문서화된 Optuna 또는 Ray 방식과 지원 MLflow tracking integration을 사용해야 합니다. 팀은 각 trial이 parent run과 연결되는지, 동시 worker가 올바른 tracking store에 기록하는지 확인합니다.

Study 종료 뒤 owner는 실패했거나 비교할 수 없는 trial을 제외하고 metric 분포와 상위 후보를 검토합니다. 최종 후보는 tuning에 사용하지 않은 holdout test set에서 한 번 평가합니다. 운영 제약과 slice metric을 비교하고 선택 이유를 기록합니다. 최종 model을 등록하기 전에 정확한 run 및 artifact와 연결합니다.

Study가 중단되면 선택 integration의 문서화된 persistence 및 resume 동작을 확인합니다. 새 작업을 시작하기 전에 완료된 trial record를 살핍니다. Notebook을 다시 실행하면 자동으로 같은 study가 이어진다고 가정하지 않습니다. Study ID, tracking storage, worker 구성이 이전 근거의 유지 여부를 결정합니다.

:::predict 순위 검색에서 데이터 스냅샷과 지표 정의가 다른 실험 하나가 유난히 높은 점수를 냈습니다. 나머지 실험은 공통 기준을 사용했고 일부는 워커 재시작 후 실패했습니다. 어떤 기록을 비교할 수 있으며, 실패는 어떻게 처리해야 할까요?
비교 불가 실험은 제외하거나 별도로 표시하고, 동일한 스냅샷, 분할, 지표를 공유하는 후보를 비교합니다. 추가 작업을 수행하기 전에 저장된 실험 기록과 문서화된 재개 동작을 확인합니다. 일시적 인프라 실패만 재시도하고 최종 후보는 변경하지 않은 홀드아웃에서 평가합니다.
:::

:::warning 흔한 실수
- **서로 다른 data snapshot의 score를 순위화합니다.** 공통 split 및 snapshot으로 trial을 비교합니다.
- **Tuning에 최종 test set을 씁니다.** 최종 후보 평가를 위해 보류합니다.
- **실패 trial을 낮은 score로 취급합니다.** 상태를 보존해 실행 실패와 모델 품질을 구별합니다.
- **병렬 실행이 결정적이라고 가정합니다.** 구성 및 search 동작을 기록합니다.
- **최고 validation metric만으로 선택합니다.** 변동, 운영 제약, subgroup 동작을 확인합니다.
- **민감 데이터를 artifact에 기록합니다.** 관리 reference를 사용하고 제한 출력을 보호합니다.
:::

:::exam-lens 시험 초점
- 분산 trial을 공정하게 비교하기 위해 기록할 정보를 식별합니다.
- MLflow로 study 및 trial 근거를 구성하는 방법을 설명합니다.
- Trial 실패와 유효하지만 성능이 낮은 후보를 구별합니다.
- Concurrency가 재현성 및 탐색 순서에 미치는 영향을 말합니다.
- Holdout 평가와 production 제약에 따라 최종 모델을 선택합니다.
:::

## 요약
- Trial metric에는 data, code, split, metric 맥락이 필요합니다.
- 분산 실행은 탐색 시간을 줄일 수 있지만 더 나은 결과를 보장하지 않습니다.
- 실패 상태를 진단 근거로 보존하고 이유가 분명할 때만 재시도합니다.
- 최종 test set으로 tuning하지 말고 후보를 같은 기준으로 비교합니다.
- 선택 모델을 정확한 run 및 artifact에 연결하고 선택 이유를 기록합니다.
