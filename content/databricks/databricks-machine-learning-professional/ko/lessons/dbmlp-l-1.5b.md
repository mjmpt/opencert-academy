---
id: dbmlp-l-1.5b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.5
lang: ko
title: 모델 검토에 적합한 실험 기록 구성
summary: 중첩 run, 사용자 정의 지표, 매개변수, 아티팩트, 모델 lineage를 구성해 후보 비교와 재현성을 확보합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow/runs
  title: View training results with MLflow runs
  checked: '2026-12-19'
  expect:
  - MLflow run
  - parameters and metrics
- url: https://docs.databricks.com/aws/en/mlflow/tracking
  title: MLflow tracking
  checked: '2026-12-19'
  expect:
  - parameters, metrics, tags, and artifacts
  - tracking server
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
소비자 대출팀은 후보 모델의 검증 점수가 현재 모델보다 높다고 보고했지만, 어떤 특징 snapshot, threshold, library 설정이 그 점수를 만들었는지 확인할 수 없습니다. 모델 파일은 workspace 폴더에 있지만 학습 데이터나 코드와 연결되지 않습니다. ML engineer는 독립 검토자가 결과를 확인하고 실험을 재현할 수 있도록 기록을 구성해야 합니다.
:::

## 알아야 할 내용
### Experiment를 연관된 run 집합으로 구성
MLflow experiment는 프로젝트나 조사에 속한 run을 묶습니다. 하나의 run은 모델 코드가 한 번 실행된 기록이며, 매개변수, metric, tag, artifact, 모델 정보를 보유할 수 있습니다. Experiment 이름에는 프로젝트나 업무 문제를 드러내고, run 이름에는 특징 제거 실험, hyperparameter 탐색, 최종 후보 등 개별 실행의 목적을 구분해 적습니다.

실험에 자연스러운 상하 관계가 있으면 parent run과 nested child run을 사용합니다. 예를 들어 parent run은 한 모델 계열의 탐색을 나타내고, child run은 특징 시간 창이나 후보 설정별 실행을 나타냅니다. 이렇게 하면 전체 탐색 맥락과 각각의 시도를 함께 검토할 수 있습니다. 단지 같은 notebook을 사용한다는 이유로 서로 무관한 프로젝트를 하나의 experiment에 넣지 않습니다.

Parameter는 정규화 강도, 최대 깊이, feature set 버전처럼 실행 입력을 나타냅니다. Metric은 validation recall, average precision, 명확히 정의된 평가에서 측정한 latency처럼 실행 결과를 나타냅니다. 후보 run끼리 비교할 수 있도록 metric 이름과 단위를 일관되게 사용합니다. 값이 percentage point, 달러, millisecond 또는 단위 없는 점수 중 무엇인지 검토자가 해석할 수 있어야 합니다.

Tag에는 코드 commit, 데이터 기간, 평가 split, 담당 그룹, release candidate 상태처럼 검색에 유용하지만 모델 입력이나 측정 결과 자체는 아닌 맥락을 저장합니다. 숫자를 비교해야 한다면 tag만 사용하지 않습니다. 그래프 표시와 검색이 필요한 수치는 metric으로 기록합니다.

### 검토 질문에 답하는 사용자 정의 metric 기록
기본 autologging은 흔히 쓰는 metric과 parameter를 기록할 수 있지만, 배포 결정을 좌우하는 업무 지표까지 항상 수집하지는 않습니다. 사용자 정의 metric으로 false negative 비용, 정책별 recall, 운영 제약을 수치화할 수 있습니다. 모든 후보에서 같은 방식으로 계산하고 기록합니다. 이름만으로 의미가 불분명하다면 검토자가 대상 column, 모집단, threshold, 값이 좋아지는 방향을 알 수 있도록 정의를 함께 둡니다.

후보끼리 비교할 때는 평가 데이터와 계산 방법을 고정합니다. 특정 slice에서 계산한 metric이라면 어떤 slice인지 문서화하고 표본 수를 기록합니다. 몇 건 안 되는 사례로 계산한 값은 한 행의 변화에도 크게 달라질 수 있습니다. 표본 수를 남기고, 의사결정에 도움이 된다면 신뢰도나 불확실성 지표도 함께 기록합니다. Training metric과 validation metric을 같은 이름으로 섞지 않습니다.

반복 학습에서는 metric의 이력도 중요할 수 있습니다. 최종 값은 run이 끝난 결과를 말하지만, 단계별 값의 연속은 발산이나 과적합을 드러낼 수 있습니다. Epoch 또는 iteration 수를 나타내는 metric step을 일관되게 사용합니다. 학습 단계 수가 다른 run을 비교할 때 마지막 step이 같은 양의 학습을 의미한다고 가정하지 않습니다.

### 검토 아티팩트 저장 및 lineage 보존
Artifact는 confusion matrix, feature report, 평가 그래프, 구성 문서처럼 run에 연결된 파일입니다. 숫자 metric을 보완하지만 대체하지는 않습니다. 자동 검토가 결과를 찾을 수 있도록 안정적인 경로와 파일 이름을 사용합니다. 비밀, 개인 데이터, 전체 production dataset은 artifact로 기록하지 않습니다. 데이터 접근 제어를 따르고 검토에 필요한 자료만 보관합니다.

모델 artifact는 표준 MLflow 형식으로 기록하고 생성한 experiment run에 연결합니다. 그러면 모델을 parameter, metric, 코드와 추적할 수 있습니다. 모델이 feature metadata에 의존한다면 Feature Engineering의 관련 모델 logging 경로를 사용해 feature lineage와 lookup 동작을 포함합니다. Unity Catalog에 모델을 등록하면 거버넌스가 적용된 버전 관리와 배포 상태를 얻지만, experiment 기록을 대신하지는 않습니다.

Run 구조는 조사하려는 질문과 맞아야 합니다. 여러 특징 시간 창을 한 run에서 비교하려면 각 결과를 분명하게 구별할 수 있어야 합니다. 보통은 후보 설정마다 별도 run을 만들어 parameter와 metric을 해당 실행에 붙입니다. Metric을 덮어쓰거나 무관한 실행에 기존 run ID를 재사용하지 않습니다. 재현 가능한 기록은 현재 notebook 상태가 아니라 해당 실행에서 변하지 않는 사실에 기반합니다.

| 기록 유형 | 예 | 검토에 주는 도움 |
|---|---|---|
| Parameter | `max_depth=8` | 모델 설정 재현 |
| Metric | `validation_recall=0.84` | 측정 결과 비교 |
| Tag | `git_commit=...` | 코드 및 운영 맥락 검색 |
| Artifact | `confusion_matrix.png` | 오류 유형을 검토 |
| Model | MLflow model artifact URI | 후보와 생성 run 연결 |

## 실제 적용
대출팀은 모델 계열별 parent run을 하나 만들고 특징 시간 창을 바꾼 각 실험을 child run으로 기록합니다. 각 run에는 parameter, validation metric, 표본 수, artifact를 저장합니다. 최종 후보는 signature와 입력 예시를 포함해 logging한 다음 합의된 검사를 통과한 뒤에만 등록합니다. 아래 예시는 하나의 run에 metric과 보고서를 기록합니다.

```python
import mlflow

with mlflow.start_run(run_name="rolling-window-90d"):
    mlflow.log_params({
        "feature_window_days": 90,
        "threshold": 0.42,
        "model_family": "gradient_boosted_tree",
    })
    mlflow.log_metrics({
        "validation_recall": 0.84,
        "validation_false_positive_rate": 0.07,
        "validation_rows": 25000,
    })
    mlflow.log_artifact("reports/error_by_channel.png")
```

여러 실험을 수행하면 parent 또는 orchestration 코드가 후보별 nested run을 만들고 안정적인 run 이름을 붙입니다. 검토자는 feature window로 필터링하고 recall과 false positive rate를 비교하며 그래프를 살펴본 뒤 모델 artifact를 열 수 있습니다. Notebook이 바뀐 뒤에도 결과를 해석할 수 있도록 코드 revision과 평가 기간을 기록합니다.

:::predict 특성 기간 후보 두 개가 모두 `validation_recall=0.84`를 보고했지만, 한 실행은 다른 모집단을 평가했고 표본 수를 남기지 않았습니다. 공정한 비교에 부족한 후보 근거는 무엇인가요?
평가 모집단과 표본 수가 일치하지 않는 실행은 비교할 수 없습니다. 후보 순위를 정하기 전에 지표 정의, 구간, 표본 수, 임계값, 데이터 기간을 확인합니다. 후보마다 별도 실행에 기록하고, 지표 설명에 도움이 되는 보고서는 아티팩트로 보존합니다.
:::

### 사례 검토: 사용자 지정 지표를 검토 가능하게 만들기

대출 팀은 검토자가 전체 재현율뿐 아니라 미탐도 이해할 수 있도록 특성 기간을 비교합니다. 후보 하나는 `validation_recall`, `validation_false_positive_rate`, `validation_rows`를 기록하지만 다른 후보는 `score`라는 사용자 지정 값만 기록합니다. 두 번째 숫자의 공식, 모집단, 임계값, 단위, 개선 방향을 문서화하기 전에는 검토 질문에 답할 수 없습니다. 두 후보가 같은 검증 데이터를 사용했고 양성 클래스와 임계값도 같은지 확인합니다.

특정 하위 구간에서 계산한 지표라면 구간 정의와 표본 수를 실행 기록에 보존합니다. 모집단이 작으면 레코드 몇 개만 바뀌어도 측정값이 크게 움직일 수 있으므로 표본 수는 결과의 근거 규모를 보여줍니다. 학습 단계별 동작이 의사결정에 중요하면 지표 이력을 유지하고 단계의 의미를 일관되게 사용합니다. 혼동 행렬이나 간결한 보고서는 유일한 수치 기록이 아니라 실행 아티팩트로 저장합니다. 노트북이 바뀐 뒤에도 검토자가 지표를 후보, 입력 설정, 코드 개정, 평가 맥락과 연결할 수 있어야 합니다. 명확한 실행 기록은 결정을 뒷받침하지만 선택한 지표가 올바른 비즈니스 목표인 것까지 증명하지는 않습니다.

```oca-lab
{
  "id": "dbmlp-15b-metric-review",
  "type": "branch",
  "title": "지표 근거로 후보 비교",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "두 후보 실행 모두 `validation_recall=0.84`를 보고합니다. 실행 A는 `validation_false_positive_rate=0.07`과 `validation_rows=25000`도 기록했지만, 실행 B는 다른 모집단을 사용했고 표본 수가 없습니다. 검토자는 먼저 무엇을 해야 할까요?",
      "choices": [
        {
          "label": "지표 이름이 같으므로 두 재현율 값을 비교합니다.",
          "verdict": "avoid",
          "outcome": "평가 모집단이 다른데도 순위가 같은 조건인 것처럼 처리합니다.",
          "explain": "레이블이 같다는 사실만으로 구간, 임계값, 표본 기준도 같다고 할 수 없습니다."
        },
        {
          "label": "순위를 정하기 전에 실행 B의 지표 정의, 모집단, 임계값, 행 수를 요청합니다.",
          "verdict": "best",
          "outcome": "검토자가 후보 측정값을 비교할 수 있는지 판단할 수 있습니다.",
          "explain": "지표 맥락과 표본의 뒷받침은 선택적 장식이 아니라 근거의 일부입니다.",
          "next": "select"
        }
      ]
    },
    "select": {
      "prompt": "이제 두 후보가 같은 검증 기간과 임계값을 사용합니다. 실행 A는 재현율이 높고 실행 B는 오탐률이 낮습니다. 릴리스 요구사항은 재현율을 우선하지만 오탐률을 0.08 이하로 제한합니다. 다음 검토 단계는 무엇인가요?",
      "choices": [
        {
          "label": "각 후보가 재현율 목표와 오탐 상한을 모두 충족하는지 확인한 다음, 선택 후보의 지표 보고서를 보존합니다.",
          "verdict": "best",
          "outcome": "명시된 절충 기준에 따라 선택하고 검토 근거를 후보에 연결해 둡니다.",
          "explain": "점수 하나만 보면 제약 위반을 숨길 수 있습니다. 기록된 측정값은 두 조건을 모두 드러냅니다."
        },
        {
          "label": "재현율만 보고 실행 A를 선택하고 릴리스 기록에는 오탐 결과를 쓰지 않습니다.",
          "verdict": "avoid",
          "outcome": "명시된 상한을 위반하는 후보가 통과할 수 있습니다.",
          "explain": "릴리스 요구사항에 두 번째 지표도 포함되므로 확인하고 보고해야 합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **무관한 후보 여러 개를 한 run에 기록합니다.** 후보별 run을 만들어 parameter와 metric의 연결을 유지합니다.
- **사용자 정의 metric을 모호하게 기록합니다.** 계산식, 모집단, threshold, 단위, 개선 방향을 정의합니다.
- **숫자 결과를 tag나 텍스트로만 저장합니다.** 비교할 수치는 metric으로 기록합니다.
- **그래프를 임시 driver 경로에만 저장합니다.** 검토 파일을 run artifact로 기록합니다.
- **등록 모델이 전체 실험 기록이라고 생각합니다.** 생성 run과 평가 근거를 계속 보존합니다.
- **민감한 데이터를 artifact에 기록합니다.** 승인된 검토 자료만 저장하고 데이터 통제를 따릅니다.
:::

:::exam-lens 시험 초점
- 조사 목적에 맞게 experiment, parent run, child run 계층을 구성합니다.
- Parameter, metric, tag, artifact, model artifact의 차이를 설명합니다.
- 후보 비교에 안정된 정의의 사용자 정의 metric을 추가합니다.
- 실행과 모델, 코드, 평가 사이의 연결을 보존합니다.
- Notebook 출력만 보지 않고 검토 근거에 따라 후보를 선택합니다.
:::

## 요약
- MLflow run은 구성, 결과, artifact를 포함하는 실행 기록입니다.
- 각 후보를 별도로 기록해 parameter와 측정값의 귀속을 분명히 합니다.
- 업무 결정을 지원하는 사용자 정의 metric을 일관된 정의로 기록합니다.
- 그래프와 보고서는 artifact로 저장하고 숫자는 조회 가능한 metric으로 남깁니다.
- 등록과 배포 과정에서도 모델 lineage와 검토 근거를 보존합니다.
