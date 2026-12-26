---
id: dbmlp-l-1.3
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.3
lang: ko
title: 하이퍼파라미터 탐색 분산과 trial 추적
summary: Optuna 또는 Ray Tune을 선택하고 trial 작업과 실험 추적을 분리해 각 실행을 비교 가능한 상태로 기록합니다.
origin: ai-draft
sources:
- url: https://www.databricks.com/learn/certification/machine-learning-professional
  title: Databricks Certified Machine Learning Professional
  checked: '2026-12-19'
  expect:
  - Databricks Certified Machine Learning Professional
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - Hyperparameter tuning with Optuna
  - Optuna
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning
  title: Hyperparameter tuning
  checked: '2026-12-19'
  expect:
  - Hyperparameter tuning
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
대출 팀은 안정된 학습 데이터가 있지만 매개변수 조합을 하나씩 시도하느라 며칠을 소비합니다. 고정된 평가 절차로 모델을 비교하고 클러스터를 활용하며 선택한 후보의 매개변수와 지표를 추적해야 합니다.
:::

## 알아야 할 내용
### 워커 확장 전에 탐색을 정의
하이퍼파라미터 튜닝은 모델 계수로 직접 학습되지 않지만 결과에 영향을 주는 구성값을 탐색합니다. 트리 깊이, 정규화 강도, 학습률이 예입니다. 탐색 목표 함수는 후보를 학습하고 정의된 검증 점수를 반환합니다. 분산 튜너는 여러 후보를 동시에 평가할 수 있지만 잘못된 데이터 분할, 누출 특징, 부적절한 지표를 고쳐주지는 않습니다.

탐색 전에 평가 방법을 고정합니다.

후보마다 동일한 데이터 분할, 전처리, 지표 정의, 자원 제한을 적용합니다.

시간 의존 데이터는 시간 순서를 보존합니다.

목적에 맞다면 그룹 관측치가 분할을 넘어 섞이지 않게 합니다.

데이터나 검증 규칙이 다르면 점수를 공정하게 비교할 수 없습니다.

탐색 공간에는 유효한 설정만 포함합니다. 경계는 도메인 지식과 추정기가 허용하는 값의 형식에 맞춥니다. trial 예산 대부분을 잘못된 조합에 쓰지 않도록 범위를 검토합니다. 매개변수 선택에 따라 다른 매개변수가 유효해지는 조건부 탐색이라면 그 의존성을 표현할 수 있는 라이브러리를 사용합니다. 탐색 공간과 데이터 버전을 기록하면 선택 과정을 재현할 수 있습니다.

### 실행 프레임워크 선택
Databricks 문서는 Optuna와 Ray Tune을 하이퍼파라미터 튜닝 방식으로 다룹니다. Optuna는 study와 trial 모델을 제공하고, MLflow 추적 및 Spark executor 병렬 trial 통합을 사용할 수 있습니다. Databricks MLflow 통합의 `MlflowStorage`는 MLflow Tracking Server를 Optuna 저장소로 사용하며 `MlflowSparkStudy`는 Spark executor에서 병렬 study를 수행합니다. 통합은 버전이 있으므로 대상 런타임의 MLflow와 Optuna 버전을 확인합니다.

Ray Tune은 학습 함수가 Ray task로 실행되고 Ray의 분산 스케줄링이 유용할 때 적합합니다. Ray 클러스터와 워커 환경의 라이브러리, 데이터 접근, 자원 선언이 호환되어야 합니다. Spark DataFrame이 자동으로 모든 Ray 워커에 제공되지는 않습니다. 데이터를 복사하거나 참조할 방법과 trial 결과 보고 방식을 설계합니다.

| 결정 | Spark 기반 Optuna | Ray Tune |
|---|---|---|
| Trial 조정 | Optuna study 및 trial 객체 | Ray Tune 검색과 trial 조정 |
| 분산 실행 | MLflow Spark study 통합의 Spark executor | 구성된 Ray 클러스터의 Ray worker |
| 적합한 작업 | Optuna 방식 Python 목표와 Spark trial | Ray task 또는 Ray 스케줄링이 필요한 작업 |
| 운영 확인 | 런타임 호환성과 추적 구성 | 워커 자원, 패키지, 데이터 접근 |

### 비교 가능한 MLflow 실행
MLflow experiment는 여러 run을 묶습니다. run에는 매개변수, 지표, 태그, 아티팩트를 기록할 수 있습니다. 상위 run에는 데이터셋, 코드 버전, 탐색 범위, 평가 절차를 기록하고 각 trial에는 자체 매개변수, 검증 지표, 상태, 유용한 아티팩트를 저장합니다. 그래야 노트북 출력에 의존하지 않고 후보를 정렬할 수 있습니다.

최고 점수 하나만으로 충분하다고 보지 않습니다.

인접 설정과 반복 또는 교차 검증 결과를 비교합니다.

여러 fold를 사용하면 평균뿐 아니라 편차도 확인합니다.

작은 개선이 훨씬 큰 모델이나 운영 비용이 높은 특징을 정당화하지 못할 수 있습니다.

자격 증명, 민감한 원시 행, 중복 대형 데이터는 아티팩트로 기록하지 않습니다.

관리된 입력은 참조와 버전으로 남깁니다.

지표 방향을 명시하고 입력 계약과 평가가 완료된 경우에만 후보 모델을 기록합니다.

### 병렬성은 비용과 탐색 동작을 바꿈
trial을 더 병렬 실행하면 완료 시간이 줄 수 있지만 자원 요구량과 경합도 늘어납니다. 메모리나 가속기를 두고 경쟁하면 느려지거나 실패할 수 있습니다. 탐색 알고리즘이 다음 trial을 제안하기 전에 이전 결과를 모두 본다는 보장도 없습니다. 병렬 실행 시 sampler의 동작이 기대한 최적화 전략과 맞는지 고려합니다. trial 수 또는 시간 예산 등 중단 조건을 정하고 실패 trial과 점수가 낮은 정상 완료를 구별합니다. 일시적 인프라 실패만 재시도합니다. 동일한 잘못된 구성에서 반복되는 결정적 실패는 재시도해도 해결되지 않으며 컴퓨팅만 낭비합니다. 동시성을 높이기 전에 클러스터 사용률과 trial별 실행 시간을 확인합니다.

## 실제 적용
대출 팀은 합의한 검토량 한도를 넘지 않으면서 이진 분류기의 Recall 목표를 최적화합니다. 상위 experiment에 데이터 스냅샷 ID와 시간 기반 분할을 기록합니다. 모든 trial은 같은 학습 및 검증 행을 받고 같은 지표를 반환합니다.

```python
import mlflow

mlflow.set_experiment("/Shared/lending-model-search")

with mlflow.start_run(run_name="search-2026-12-19"):
    mlflow.log_param("data_snapshot", "claims-2026-12-18")
    mlflow.log_param("split", "time-based holdout")
    mlflow.log_param("objective", "maximize validation recall")
    # Run the configured Optuna study or Ray Tune job here.
    # Log each candidate's parameters and metrics to its own trial record.
```

확장 전에는 소수의 로컬 trial로 매개변수 타입, 목표 동작, 지표 방향을 검사합니다. 작은 병렬 묶음을 실행해 각 trial의 매개변수가 experiment에 기록되는지 확인하고 실패 시 driver와 worker 로그를 비교합니다.

안정화 후 동시성을 점진적으로 높이며 사용률과 비용을 봅니다.

별도 선택 단계에서 최소 Recall, false positive 상한 등 기준을 적용한 뒤 보조 지표로 후보 순위를 정합니다.

최종 후보는 승인 절차로 재학습하고 튜닝에 쓰지 않은 데이터로 평가한 후 릴리스 정책을 만족할 때만 승격합니다.

:::predict 대출 검색의 대부분 실험은 같은 시간 기준 분할과 데이터 스냅샷을 사용했지만, 점수가 가장 높은 실험 하나는 더 늦은 스냅샷을 사용했습니다. 릴리스 목표는 최소 재현율과 오탐 상한입니다. 이 실험을 순위 선두에 둘 수 있을까요?
아니요. 공통 스냅샷과 분할로 다시 실행하기 전에는 비교 불가로 표시하거나 별도로 분류합니다. 합의된 재현율과 오탐 제약을 적용한 뒤 적격 후보 사이에서 보조 지표를 사용합니다. 선택한 모델은 파라미터 조정에 사용하지 않은 데이터로 검증합니다.
:::

:::warning 흔한 실수
- 검증 절차를 정하기 전에 탐색합니다. 분할과 지표를 먼저 고정합니다.
- 지표 방향을 반대로 최적화합니다. 최소화 또는 최대화 여부를 알려진 값으로 시험합니다.
- 병렬성이 많으면 항상 빨라진다고 가정합니다. 자원 경합과 조정 오버헤드를 확인합니다.
- 모든 trial 값을 구분 없이 한 run에 섞습니다. 후보별 기록을 유지합니다.
- 런타임 호환성을 무시합니다. Databricks Runtime과 라이브러리 버전을 확인합니다.
- 최고 튜닝 점수를 자동 배포합니다. 자격 기준과 최종 평가를 별도로 적용합니다.
:::

:::exam-lens 시험 초점
- Spark 기반 Optuna study와 Ray worker 기반 Ray Tune 실행을 구분합니다.
- Databricks Optuna 통합에서 `MlflowStorage`, `MlflowSparkStudy`의 역할을 설명합니다.
- 목표 함수, 분할, 지표를 trial 간 고정해야 하는 이유를 설명합니다.
- 탐색 기록과 개별 trial에 남길 정보를 구별합니다.
- 탐색 확장 시 자원 경합, 실패, 재현성을 고려합니다.
:::

## 요약
- 분산 튜닝은 후보를 병렬 평가하지만 올바른 실험 설계가 전제입니다.
- Optuna와 Ray Tune은 조정과 실행 모델이 다릅니다.
- MLflow는 매개변수, 지표, 아티팩트, 데이터 참조를 기록할 때 탐색을 검토할 수 있게 합니다.
- 병렬 trial은 자원을 더 사용하고 탐색 속도와 제안 방식에 영향을 줍니다.
- 후보 선택은 명시적 제약과 최종 평가를 적용해야 합니다.
