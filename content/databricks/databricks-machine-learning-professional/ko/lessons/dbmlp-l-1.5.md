---
id: dbmlp-l-1.5
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.5
lang: ko
title: MLflow로 복잡한 ML 실험 구성
summary: 검색, 검증, 최종 학습 실행을 구성해 후보 비교와 선택 결과 재현성을 확보합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow/runs
  title: View training results with MLflow runs
  checked: '2026-12-19'
  expect:
  - MLflow runs
  - parameters and metrics
- url: https://docs.databricks.com/gcp/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - MlflowStorage
  - MlflowSparkStudy
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/train-models-with-feature-store
  title: Train models and perform batch inference with feature tables
  checked: '2026-12-19'
  expect:
  - FeatureEngineeringClient
  - Custom MLflow pyfunc models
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
지역 은행은 연체 모델을 매월 다시 학습합니다. 팀은 여러 특징 집합과 하이퍼파라미터를 평가한 뒤 선택 후보를 현재 모델과 비교합니다. 평평한 노트북 run 모음으로는 어떤 검증 결과가 어느 탐색에 속하는지 알기 어렵습니다. 탐색, trial, 최종 모델의 관계를 보존하는 실험 구조가 필요합니다.
:::

## 알아야 할 내용
### Run은 한 번의 실행 기록
MLflow run은 모델 코드가 특정하게 실행된 기록입니다. 매개변수, 지표, 태그, 아티팩트를 담을 수 있습니다. 매개변수는 학습률이나 특징 버전처럼 입력 구성을, 지표는 validation PR AUC처럼 측정 결과를 나타냅니다. 태그는 코드 커밋, 데이터 스냅샷, 업무 분류 같은 메타데이터이며 아티팩트는 그림이나 보고서, 모델 파일입니다. 서로 다른 질문에 답하므로 구분해 기록합니다.

Experiment는 관련 run을 묶습니다.

일시적 노트북 세션이 아니라 프로젝트나 모델 계열을 설명하는 안정된 이름을 사용합니다.

예약 작업이 개인 노트북 experiment에 조용히 기록되지 않도록 코드나 workspace에서 대상을 명시합니다.

Experiment는 추적 컨테이너이지 데이터 거버넌스 대체물이 아니므로 접근 제어와 보존 정책도 적용합니다.

### 검색에 상위 및 하위 run 사용
중첩 run은 부모와 자식 관계를 만듭니다. 부모는 탐색 또는 전체 학습 캠페인을 나타내고 자식은 trial, fold, 후보 구성을 나타낼 수 있습니다. 어떤 한 실행이 비교 단위인지 먼저 정합니다. 각 자식이 하이퍼파라미터 설정 하나라면 그 매개변수와 검증 지표를 같은 자식에 기록합니다. 자식이 fold라면 후보마다 같은 fold 규칙을 씁니다. 서로 다른 개념을 한 계층에 섞지 않습니다.

최고 trial 점수는 선택에 사용된 검증 점수이므로 편향 없는 최종 추정치가 아닐 수 있습니다.

여러 후보를 비교하면 검증 세트에 과적합할 수 있습니다.

별도 최종 평가 세트나 승인된 검증 설계를 유지합니다.

선택한 설정을 허용된 학습 데이터로 다시 학습하고 후보 선택에 쓰지 않은 데이터로 평가합니다.

평가 절차도 태그나 아티팩트에 기록합니다.

### 사용자 지표와 아티팩트 기록
지표에는 안정된 이름과 단위를 사용합니다. `validation_pr_auc`는 split과 측정값을 알려주지만 `score`만으로는 해석이 어렵습니다. 임계값, 평균 방식, 양성 클래스, 데이터 기간이 지표 해석에 영향을 주면 함께 기록합니다. 매개변수에는 추정기 종류, 정규화 강도, 특징 버전 같은 구성을 저장합니다. 민감하거나 값이 지나치게 다양한 메타데이터는 통제된 아티팩트나 태그를 검토합니다. 고객 식별자와 비밀정보를 남기지 않습니다.

평가 보고서, 혼동 행렬, 보정 도표, 특징 요약, 환경 목록은 아티팩트가 적절할 수 있습니다.

간결한 보고서에 평가 분할과 모델 버전을 표시합니다.

관리된 테이블 참조로 충분하다면 학습 데이터 전체를 아티팩트로 저장하지 않습니다.

### 튜닝과 추적 통합
분산 탐색은 후보 제안과 평가 컴퓨팅을 분리합니다. Databricks는 MLflow 저장소 및 Spark executor 병렬 trial을 위한 `MlflowSparkStudy`를 통한 Optuna 통합을 설명합니다. Ray Tune은 별도의 Ray 기반 병렬 탐색 방식입니다. 라이브러리를 설치했다고 trial이 자동 분산되는 것은 아닙니다. study 또는 스케줄러가 분산 백엔드를 사용해야 합니다.

목표 함수는 최적화할 값을 반환하고 검토에 필요한 추가 정보도 기록해야 합니다. loss는 보통 최소화하고 품질 지표는 최대화할 수 있습니다.

방향을 잘못 설정하거나 모든 trial에 테스트 세트를 쓰면 추적이 정확해도 잘못된 후보를 고를 수 있습니다.

### 실시간 특징 로직 일치
요청이 들어올 때만 알 수 있는 입력도 있습니다. 예를 들어 여행 모델은 현재 위치로 목적지까지 거리를 계산합니다. 이는 엔터티 키로 저장된 사전 계산 특징과 다릅니다. Feature Engineering client는 특징 lineage를 보존하고 해당 client로 모델을 기록할 때 일관된 조회를 지원할 수 있습니다. 사용자 정의 MLflow PyFunc 모델은 특수 동작을 위한 전처리 또는 후처리 코드를 포함할 수 있습니다.

지원되는 경우 한 번만 필요한 아티팩트 로딩은 모델 load hook에 둡니다.

요청별 계산은 예측 로직에 둡니다.

모델 계약에 호출자가 제공할 열, 조회 값, 계산 값, 출력 형식을 명시합니다.

| 추적 요소 | 용도 | 월간 재학습 예 |
|---|---|---|
| Experiment | 관련 모델 개발 묶기 | `credit-risk-monthly` |
| Parent run | 탐색 캠페인 식별 | `2026-12-search` |
| Child run | 후보 또는 fold 비교 | 매개변수와 검증 지표가 있는 `trial-017` |
| Parameter | 구성 입력 기록 | 정규화 값 또는 특징 세트 버전 |
| Metric | 측정 결과 비교 | validation PR AUC 또는 보정 오류 |
| Tag | run 검색·분류 | Git 커밋, 데이터 스냅샷, 평가 분할 |
| Artifact | 상세 출력 보존 | 보정 그림 또는 모델 카드 |

## 실제 적용
월간 학습에서 부모 run에 데이터 스냅샷, 코드 버전, 탐색 범위, 평가 절차를 기록합니다. 자식 run마다 하나의 후보 또는 fold를 나타내고 매개변수와 검증 지표를 함께 기록합니다. 선택 전 별도 평가 데이터에서 후보를 확인합니다.

```python
import mlflow
from mlflow.optuna.storage import MlflowStorage
from mlflow.pyspark.optuna.study import MlflowSparkStudy

mlflow.set_experiment("/Shared/credit-risk-monthly")

with mlflow.start_run(run_name="2026-12-search") as parent:
    mlflow.set_tag("data_snapshot", "claims_2026_11")
    storage = MlflowStorage(experiment_id=parent.info.experiment_id)
    study = MlflowSparkStudy(
        study_name="delinquency-search-2026-12",
        storage=storage,
    )
    study.optimize(objective, n_trials=40, n_jobs=4)
    mlflow.log_param("selection_metric", "validation_pr_auc")
```

노트북 셀에만 임계값을 남기지 않습니다.

모델 입력 계약, 특징 계산 및 출력도 검토 가능한 기록으로 남깁니다.

추적 데이터가 협업자에게 보일 수 있으므로 개인 정보나 자격 증명을 넣지 않습니다.

:::predict 월간 연체 검색에 중첩 실험이 많지만, 우승 점수는 후보 선택에 사용한 것과 같은 검증 분할에서 나왔습니다. 그 점수를 최종 점수로 보기 전에 검토자가 요청해야 할 근거는 무엇인가요?
기록된 분할과 선택 절차를 확인한 다음, 선택에 사용하지 않은 승인된 최종 평가 데이터에서 선택된 구성을 평가합니다. 최종 평가 실행은 검색 부모 실행과 자식 실험과 구분해 둡니다.
:::

### 사례 검토: 선택 근거와 최종 평가를 분리하기

은행의 부모 실행은 하나의 학습 캠페인과 데이터 스냅샷을 식별합니다. 각 자식 실행은 후보 구성을 나타내고 선택에 사용한 파라미터와 검증 지표를 기록합니다. 이 구조로 어떤 실험이 우승했는지는 알 수 있지만, 우승한 검증 점수가 편향 없는 추정치가 되는 것은 아닙니다. 후보들이 같은 분할 전략과 전처리를 사용했는지 확인합니다. 데이터 기간이나 양성 클래스 정의가 달라지면 같은 작업을 측정하지 않으면서 수치 비교가 더 좋아 보일 수 있습니다.

다음으로 최종 평가 아티팩트를 확인하고 데이터 기간, 지표 정의, 모델 버전을 명시했는지 확인합니다. 최종 재학습 실행은 선택된 구성과 추적 가능한 관계를 가져야 하지만 개별 검색 자식 실행과 혼동되어서는 안 됩니다. 아티팩트가 없거나 지표 이름이 `score`뿐이면 결과를 해석할 맥락이 부족합니다. 누락된 근거를 요청하고 필요하면 승인된 평가를 반복합니다. 예약된 최종 평가 데이터에서 새 후보를 선택하지 않습니다. 그렇게 하면 그 데이터도 다시 선택용 데이터가 됩니다. 캠페인, 실험, 선택 구성, 선택에 사용되지 않은 평가까지 검토 가능한 연결 고리를 만드는 것이 목표입니다.

:::warning 흔한 실수
- 하나의 모호한 run 계층에 후보, fold, 재학습을 섞습니다. 비교 단위를 분명히 합니다.
- 최고 trial 점수를 최종 일반화 성능으로 취급합니다. 별도 평가 절차를 사용합니다.
- `score`처럼 의미 없는 지표명을 씁니다. split과 측정 기준을 기록합니다.
- 민감 행이나 비밀을 아티팩트에 저장합니다. 관리된 데이터 참조를 기록합니다.
- 튜닝 라이브러리만 설치하고 분산 실행이라 생각합니다. 실제 백엔드를 구성합니다.
- 모델 적재 작업을 요청마다 반복합니다. 초기화와 요청별 계산을 구분합니다.
:::

:::exam-lens 시험 초점
- run의 매개변수, 지표, 태그, 아티팩트가 답하는 질문을 구별합니다.
- 검색 상위 run과 trial 하위 run을 구성합니다.
- 튜닝 검증과 최종 평가가 다른 이유를 설명합니다.
- Optuna와 Ray Tune 및 추적 통합의 역할을 구분합니다.
- 모델 추론 계약에서 조회 특징과 요청 계산 특징을 식별합니다.
:::

## 요약
- MLflow run은 한 번의 실행을 기록하고 experiment는 관련 run을 묶습니다.
- 부모·자식 구조는 검색 캠페인과 trial 비교를 드러냅니다.
- 튜닝 점수는 후보 선택에 사용되므로 별도 최종 평가가 필요합니다.
- 지표와 아티팩트는 이름과 맥락을 갖춰 기록합니다.
- 튜닝 실행은 실제 분산 백엔드를 사용하도록 구성해야 합니다.
