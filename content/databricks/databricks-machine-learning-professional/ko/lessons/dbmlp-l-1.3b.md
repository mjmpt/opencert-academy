---
id: dbmlp-l-1.3b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.3
lang: ko
title: 분산 Optuna 및 Ray 탐색 실행과 추적
summary: Optuna 또는 Ray Tune 실행 방식을 고르고 공유 탐색 상태를 제공하며 trial 측정치를 비교 가능한 형태로 기록합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - MlflowStorage
  - MlflowSparkStudy
  - parallel Optuna studies
- url: https://docs.databricks.com/aws/en/machine-learning/ray/ray-mlflow
  title: Integrate MLflow and Ray
  checked: '2026-12-19'
  expect:
  - parent run
  - child runs
  - Ray Tune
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
구독 회사는 계절 캠페인 전에 churn 모델을 조정해야 합니다. 각 trial은 단일 노드 scikit-learn estimator를 학습하지만 탐색 공간이 넓어 순차 실행으로는 release 기한을 맞추기 어렵습니다. Platform engineer는 지원되는 병렬 탐색 방식을 고르고 worker별 결과를 비교 가능하게 유지해야 합니다.
:::

## 알아야 할 내용
### 최적화 문제와 실행 엔진 분리
Hyperparameter tuning은 여러 parameter 설정으로 모델을 반복 평가합니다. Objective function은 trial을 받아 탐색 공간에서 값을 제안하고 모델을 fit한 뒤 평가 점수를 반환합니다. Search algorithm은 다음 parameter를 고르고 execution engine은 trial을 순차 또는 동시 실행할지와 어디서 실행할지 정합니다.

도구를 선택할 때 이 차이가 중요합니다. Databricks는 compute 자원 간 수평 확장에 Optuna를 사용할 수 있다고 문서화합니다. MLflow 통합은 storage backend인 `MlflowStorage`와 Spark executor에서 병렬 Optuna study를 수행하는 `MlflowSparkStudy`를 제공합니다. Ray Tune은 분산 compute backend로 Ray를 사용하므로 전체 tuning workload가 Ray task, Ray Train 또는 다른 Ray 구성요소 중심일 때 유용합니다.

Framework가 적합하지 않은 estimator의 내부 fit을 자동으로 분산하지는 않습니다. Trial에서 단일 노드 scikit-learn model을 fit한다면 parallel tuning은 각자 모델을 학습하는 trial 여러 개를 동시에 실행할 수 있습니다. Estimator 자체도 분산된다면 동시에 많은 model fit을 실행해 cluster를 과도하게 사용하는 일이 없도록 설계합니다. Trial 병렬성과 모델 학습 병렬성은 별도 자원 결정입니다.

### 탐색 공간과 objective를 신중히 정의
탐색 공간은 목표를 개선할 수 있는 parameter를 표현해야 합니다. 유효한 type, range, category 선택을 지정합니다. Regularization 강도처럼 여러 자릿수 범위에 걸친 parameter는 logarithmic range가 적합할 수 있습니다. 유한한 model family 또는 solver 중 고르는 값은 categorical 선택을 사용합니다. 선택된 모델에서 유효하지 않은 조합을 피합니다. 앞서 고른 모델에 따라 다음 parameter가 달라지는 dynamic search space도 가능합니다.

Objective는 후보를 일관되게 평가해야 합니다. 같은 train 및 validation 절차, metric, feature set, preprocessing을 사용합니다. 업무에서 metric 비교 뒤 threshold를 결정하면 그 threshold도 기록합니다. 반환값 방향은 study가 기대하는 것과 맞춥니다. Loss는 보통 최소화하지만 quality score는 최대화할 수 있습니다. 방향을 반대로 주면 실행은 정상이어도 가장 나쁜 후보가 선택될 수 있습니다.

Parallel search는 실행 시간, compute 비용, 탐색 적응성 간 절충입니다. 일부 sampler는 이전 trial 결과를 사용해 이후 값을 정합니다. Trial을 많이 동시에 시작하면 각 결정에 사용할 완료된 피드백이 줄 수 있습니다. Release 기한 때문에 병렬성을 높이더라도 worker 사용률, data input 비용, storage write를 관찰합니다. 최대 동시 실행이 항상 최선의 모델을 주지는 않습니다.

### Trial 상태와 experiment 기록을 내구성 있게 유지
분산 worker가 공유 study 상태에 접근해야 합니다. `MlflowStorage`는 MLflow Tracking Server를 Optuna storage backend로 사용합니다. `MlflowSparkStudy`는 PySpark executor에서 병렬 study를 시작합니다. Worker마다 local database를 두는 대신 하나의 service가 study 기록을 조정합니다. 의도한 run에서 experiment 및 study 이름을 안정적으로 유지하고 재시도나 새 탐색은 따로 표시합니다.

Ray와 MLflow는 별도 parent-child run 패턴을 사용합니다. Driver에서 parent MLflow run을 시작하고 각 Ray task 또는 Tune trial이 그 아래 nested child run을 만들어 자신의 parameter와 metric을 기록합니다. Task에는 parent run ID와 tracking server 접근 credential이 전달되어야 합니다. 이 handoff가 없으면 worker 인증이 실패하거나 다른 experiment에 run을 기록할 수 있습니다.

결과 재현을 위해 trial parameter, metric, model family, feature version, code revision, 관련 데이터 기간을 기록합니다. 유용한 chart 또는 report는 artifact로 저장할 수 있습니다. 비밀이나 큰 raw dataset을 run에 기록하지 않습니다. Experiment는 검색 가능한 실행 기록이지 원본 데이터 접근 제어를 대체하지 않습니다.

### 현재 Databricks 지침에 맞춰 탐색
Databricks는 현재 분산 hyperparameter tuning 선택으로 Optuna 및 Ray Tune을 제시합니다. Hyperopt는 upstream에서 더 이상 유지 관리되지 않으며 16.4 LTS ML 이후 Databricks Runtime ML에 포함되지 않습니다. 이전 예시는 trial 탐색 개념을 이해하는 데 쓸 수 있지만 현재 플랫폼 권장안이라고 복사하지 말고 runtime 및 library 지원을 확인합니다. MLlib 자동 MLflow tracking도 deprecated 되었고 새 runtime에서는 기본 비활성화되어 있습니다. 사용 중인 library 및 runtime의 현행 autologging 안내 또는 명시적 MLflow tracking을 선택합니다.

| 탐색 구성 | Trial 실행 | 상태 및 tracking | 주요 고려사항 |
|---|---|---|---|
| 순차 Optuna study | 한 번에 objective 하나 | Optuna storage, 선택적 MLflow | 단순하지만 넓은 탐색에는 느림 |
| `MlflowSparkStudy` Optuna | Spark executor 병렬 study | `MlflowStorage` 및 MLflow experiment | 동시성과 compute 및 feedback 균형 |
| Ray Tune | Ray task 및 trial | Parent MLflow run 아래 nested child run | Task에 credential과 run context 전달 |
| Legacy Hyperopt | Runtime에 따라 다름 | 과거 통합이 남아 있을 수 있음 | 현재 lifecycle 및 runtime 지원 확인 |

## 실제 적용
Databricks에서 scikit-learn 후보를 조정할 때 engineer는 trial objective를 만들고 MLflow 기반 Optuna storage를 사용합니다. 병렬 study가 여러 trial을 Spark executor에서 실행합니다. 예시는 study와 MLflow 연결 구조를 보여주도록 간략화했습니다. Training 및 validation 데이터 준비는 모델과 사용 사례에 맞아야 합니다.

```python
import mlflow
import optuna
from mlflow.optuna.storage import MlflowStorage
from mlflow.pyspark.optuna.study import MlflowSparkStudy

experiment_id = mlflow.get_experiment_by_name("/Shared/churn-tuning").experiment_id
storage = MlflowStorage(experiment_id=experiment_id)

def objective(trial):
    depth = trial.suggest_int("max_depth", 3, 12)
    leaf = trial.suggest_int("min_samples_leaf", 2, 20)
    model = make_model(max_depth=depth, min_samples_leaf=leaf)
    model.fit(train_x, train_y)
    return score_validation(model, validation_x, validation_y)

study = MlflowSparkStudy(study_name="campaign-churn-v2", storage=storage)
study.optimize(objective, n_trials=40, n_jobs=4)
```

팀은 parameter와 metric이 의도한 MLflow experiment에 나타나는지 확인하고 실패 trial 및 자원 사용을 조사합니다. Ray Tune을 쓰면 driver가 parent run을 시작하고 ID를 각 task에 전달합니다. Task는 child run에 결과를 남겨 reviewer가 한 탐색 아래에서 trial을 비교하게 합니다. 큰 탐색 전에 worker 인증과 tracking 접근을 확인합니다.

Study가 끝나도 최상위 trial을 자동 배포하지 않습니다. 선택 후보를 production training 경로에서 다시 학습하거나 package하고 예약한 holdout으로 평가한 뒤 model version을 기록합니다. Search ranking은 추가 validation 후보를 고르는 단계이지 release 검증을 대체하지 않습니다.

:::predict 계절 릴리스 전에 단일 노드 scikit-learn 실험 마흔 개를 끝내야 합니다. 선택한 Optuna 통합은 MLflow에 기록하지만 워커 인증과 자식 실행 추적은 시험하지 않았습니다. 안전한 다음 단계는 무엇인가요?
먼저 작은 병렬 배치를 실행해 워커 인증과 각 실험의 파라미터, 지표, 상태가 의도한 MLflow 실험에 기록되는지 확인합니다. 추적과 리소스 동작이 올바른 경우에만 동시성을 점차 높입니다. 검증되지 않은 설정으로 전체 검색을 시작하지 않습니다.
:::

```oca-lab
{
  "id": "dbmlp-1-3b-distributed-search-branch",
  "type": "branch",
  "title": "병렬 실험 검색 검증",
  "start": "trial",
  "nodes": {
    "trial": {
      "prompt": "캠페인 검색은 단일 노드 scikit-learn 실험을 사용합니다. Optuna는 실험 네 개를 병렬로 실행할 수 있지만 워커 인증과 MLflow 추적을 확인하지 않았습니다. 엔지니어는 먼저 무엇을 해야 할까요?",
      "choices": [
        {
          "label": "실제 부하에서 추적 문제를 드러내도록 실험 마흔 개를 모두 시작합니다.",
          "verdict": "avoid",
          "outcome": "인증 또는 추적 실패로 전체 검색 예산을 낭비할 수 있습니다",
          "explain": "워커 설정이 검증되지 않았습니다. 작은 병렬 배치로 통합과 리소스 동작을 확인한 후 시간에 민감한 대규모 검색을 시작할 수 있습니다."
        },
        {
          "label": "작은 병렬 배치를 실행하고 워커 접근과 실험의 파라미터, 지표, 상태가 의도한 실험에 기록되는지 검증합니다.",
          "verdict": "best",
          "outcome": "동시성을 늘리기 전에 검색 경계를 시험합니다",
          "explain": "선택한 통합에서 워커가 인증하고 비교 가능한 실험 근거를 MLflow에 기록할 수 있어야 합니다. 실험 수를 늘리기 전에 해당 근거를 확인합니다.",
          "next": "failure"
        }
      ]
    },
    "failure": {
      "prompt": "시험 배치에서 실험 하나는 워커 재시작으로 실패했고, 다른 하나는 재시도해도 같은 잘못된 파라미터 조합으로 실패했습니다. 어느 실패를 재시도해야 할까요?",
      "choices": [
        {
          "label": "통합에서 안전한 재시도 동작을 문서화했다면 워커 중단을 재시도하고, 결정론적인 파라미터 오류는 실패 근거로 보존합니다.",
          "verdict": "best",
          "outcome": "일시적인 인프라 실패와 잘못된 설정을 구분합니다",
          "explain": "워커 중단은 일시적일 수 있습니다. 결정론적인 잘못된 설정을 반복해도 원인은 바뀌지 않으며 리소스만 낭비합니다."
        },
        {
          "label": "모든 실험에서 점수가 나올 때까지 두 실험을 계속 재시도합니다.",
          "verdict": "avoid",
          "outcome": "잘못된 실험은 예산을 소모하고 검색 기록을 흐립니다",
          "explain": "파라미터 조합이 잘못되었다면 점수를 얻는 것이 적절한 목표가 아닙니다. 실패 실험은 따로 추적하고 일시적 원인이 확인된 경우에만 재시도합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Trial 병렬 실행을 모델 fit 자체의 분산으로 혼동합니다.** Spark 또는 Ray가 trial, model fit 중 무엇을 나누는지 구별합니다.
- **동시 trial을 지나치게 많이 실행합니다.** Data preparation 용량을 남기고 cluster 사용을 제한합니다.
- **Trial마다 다른 data split을 씁니다.** Metric 비교가 잡음이 많고 해석하기 어려워집니다.
- **공유 study storage 또는 worker credential을 잊습니다.** Worker coordination이나 결과 기록이 실패합니다.
- **Objective 방향을 반대로 설정합니다.** Loss 최소화와 score 최대화를 확인합니다.
- **상위 trial을 최종 validation 없이 승격합니다.** Production validation pipeline으로 후보를 평가합니다.
:::

:::exam-lens 시험 초점
- Workload와 실행 모델에 따라 Optuna 또는 Ray Tune을 고릅니다.
- MLflow storage 및 Spark executor를 사용하는 공유 Optuna 상태를 설명합니다.
- Ray 결과를 parent 아래 nested MLflow child run으로 구성합니다.
- Trial 병렬성과 모델 내부 병렬 학습을 구별합니다.
- 동시성, metric 방향, 최종 validation이 후보 품질에 미치는 이유를 설명합니다.
:::

## 요약
- Tuning study는 parameter를 탐색하고 실행 backend는 trial을 배치합니다.
- Optuna는 수평 확장, MLflow storage, Spark study 실행을 지원합니다.
- Ray Tune은 driver parent run 아래 trial별 child run을 기록할 수 있습니다.
- 동시 실행은 시간, cluster 비용, 이전 feedback이 탐색에 반영되는 양을 바꿉니다.
- Trial 설정 및 metric을 비교 가능하게 기록하고 후보를 별도로 검증합니다.
- Hyperopt 및 자동 tracking 예시는 현재 runtime 지침을 확인합니다.
