---
id: dbmlp-l-1.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.1
lang: ko
title: Spark ML pipeline 검증 및 비교
summary: 학습에 사용하지 않은 데이터로 후보를 평가하고 업무 오류 비용을 반영하는 지표와 선택 근거를 보존합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training/distributed-ml-for-spark-connect
  title: Train Spark ML models on Databricks Connect with pyspark.ml.connect
  checked: '2026-12-19'
  expect:
  - Evaluator
  - CrossValidator
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - held-out data
  - evaluation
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
지역 보험사에는 두 개의 청구 분류 후보가 있습니다. 첫 모델은 정확도가 높지만 비용이 큰 청구를 더 많이 놓칩니다. 두 번째는 청구를 더 많이 찾지만 수동 검토 건수가 지나치게 많습니다. 팀은 두 모델의 학습에 사용하지 않은 데이터로 비교하고 어느 후보를 staging에 보낼지 근거를 기록해야 합니다.
:::

## 알아야 할 내용
### 적합과 평가 분리
Estimator는 DataFrame으로 매개변수를 학습합니다. Evaluator는 예측과 label 또는 target 열을 비교해 결과를 측정합니다. 두 동작을 분리합니다. 최종 metric을 보고할 데이터로 preprocessing 또는 모델을 fit하면 해당 metric은 미관측 예제 성능을 측정하지 못해 미래 성능보다 좋아 보일 수 있습니다.

학습 부분에서만 학습하는 estimator를 pipeline에 둡니다. 적합 전에 데이터를 나눈 뒤 학습 portion으로 pipeline을 fit합니다. 적합된 `PipelineModel`로 보류 portion을 변환하고 그 예측을 평가합니다. 그러면 학습된 category mapping, imputation 값, model coefficient가 holdout에 의존하지 않습니다.

분할 방식은 실제 prediction 방식과 맞아야 합니다. 행이 서로 독립이고 같은 모집단에서 뽑혔다면 무작위 split이 적절할 수 있습니다. 같은 사람, 장치, 계정이 두 분할에 들어가면 정보가 누출될 수 있으므로 연관된 기록을 한쪽에 둡니다. 미래 결과를 예측한다면 이전 기간을 학습에, 이후 기간을 평가에 사용합니다. 평가 집합은 production 모집단과 결정 기간을 대표해야 합니다.

### 업무 결정에 맞는 metric 선택
Metric은 notebook의 장식이 아니라 업무 결정의 일부입니다. Accuracy는 정답 수를 세지만 양성 사례가 희귀하면 낮은 recall을 감출 수 있습니다. Precision은 양성으로 예측한 사례 중 실제 양성 비율이고 Recall은 실제 양성 중 찾아낸 비율입니다. 오경보보다 사건을 놓치는 비용이 훨씬 크다면 false negative rate 또는 비용 가중 metric이 유용할 수 있습니다.

Ranking metric은 여러 threshold에서 순서를 비교하지만 업무 운영 threshold를 정하지는 않습니다. Endpoint가 확률을 반환해도 후속 결정에는 오류 비용, 직원 처리량, 정책, 고객 영향에 맞춘 threshold가 필요합니다. 검토자가 결정을 재현할 수 있게 metric과 함께 threshold 및 validation 방법을 기록합니다.

Prediction 및 label 유형에 맞는 Spark ML evaluator를 선택합니다. Spark Connect ML module은 회귀, binary classification, multiclass classification evaluator를 제공합니다. 예제에 이미 있다는 이유로 evaluator를 고르지 않습니다. `labelCol`, `predictionCol`, ranking measure에 필요한 probability 또는 raw prediction 열을 확인합니다.

### 통제된 비교에 cross-validation 사용
Cross-validation은 여러 fold에서 parameter 설정을 평가합니다. `CrossValidator`는 각 parameter map과 fold에 대해 estimator pipeline을 fit하고 evaluator로 측정한 뒤 evaluator 기준으로 최적 모델을 고릅니다. 반복 적합 비용을 감당할 dataset에서 한 번의 split 결과가 불안정할 때 유용합니다.

Cross-validation은 data leakage를 해결하지 않습니다. 기록 간 의존성이 있으면 fold 분할에 group 또는 시간을 반영합니다. Preprocessing estimator를 pipeline 안에 두면 각 training fold가 자기 데이터만으로 변환을 학습합니다. 전체 데이터에서 category index나 scaling 값을 미리 계산하면 validation fold 정보가 학습 fold에 섞입니다.

분산 탐색은 많은 compute를 쓸 수 있습니다. 실제 모델링 질문에 맞는 작은 parameter grid로 시작합니다. Baseline을 두고 중요한 parameter 몇 개만 바꾸며 후보별 구성과 metric을 기록합니다. 넓은 Cartesian grid는 작업 수를 빠르게 늘립니다. 설명과 재현이 가능한 소수 후보가 이유가 불분명한 큰 탐색보다 검토하기 쉽습니다.

### 근거 보존 및 후보 선택
Training run은 MLflow에 parameter, metric, 관련 artifact를 기록해야 합니다. Split 또는 시간 범위, feature version, evaluator, threshold, model artifact를 남깁니다. 데이터 기간이나 설정이 없는 metric은 해석하기 어렵습니다. Chart, confusion matrix, validation report는 후속 검토용 artifact가 될 수 있습니다.

가능하면 새 후보와 현재 production model을 같은 holdout 행에서 비교합니다. 모집단, label, 평가 방법이 정렬되어 있어야 metric 차이가 의미 있습니다. 청구 유형, channel, 지역 같은 중요한 slice를 조사합니다. 높은 전체 점수가 중요한 집단의 실패를 숨길 수 있습니다. 후보 결과를 본 뒤 기준을 바꾸지 않도록 결과 확인 전에 최소 수용 조건을 설정합니다.

| 평가 방법 | 유용한 경우 | 주요 주의점 |
|---|---|---|
| 단일 holdout | 빠르고 대표성 있는 비교 | 한 번의 split 결과에 좌우될 수 있음 |
| 시간 기반 holdout | 미래 관측을 예측 | 올바른 cutoff와 미래 feature 제외 필요 |
| Group-aware split | 같은 entity 행이 서로 연관됨 | 각 entity를 분할 한쪽에 유지 |
| Cross-validation | 여러 fold로 비교 안정성 향상 | Fold 및 parameter 설정 수만큼 적합 비용 증가 |

## 실제 적용
청구팀은 최근 한 달을 시간 기반 holdout으로 예약하고 이전 청구에서 후보 pipeline을 학습합니다. 같은 holdout 행에 각 후보를 적용해 recall과 precision을 계산한 뒤 false positive 수가 검토팀의 주간 처리 용량을 넘는지 확인합니다. 예시는 fit, transform, evaluation을 분리하는 구조를 보여줍니다. 실제 label 및 prediction 열 이름은 pipeline에 따라 다릅니다.

```python
from pyspark.ml.evaluation import BinaryClassificationEvaluator
from pyspark.ml.tuning import CrossValidator, ParamGridBuilder

train = claims.where("claim_month < '2026-10'")
holdout = claims.where("claim_month >= '2026-10'")

pipeline = build_claim_pipeline()
fitted = pipeline.fit(train)
predictions = fitted.transform(holdout)

evaluator = BinaryClassificationEvaluator(
    labelCol="label",
    rawPredictionCol="rawPrediction",
    metricName="areaUnderPR",
)
score = evaluator.evaluate(predictions)
```

Parameter 비교에는 pipeline 및 evaluator를 `CrossValidator`에 전달할 수 있습니다. Fold가 시간 경계를 보존해야 합니다. 이후 청구로 과거를 예측하는 무작위 fold는 부적절합니다. Category mapping을 pipeline 밖에서 미리 학습하지 않아 validation 행의 정보가 섞이지 않게 합니다.

Evaluation 뒤 MLflow run에 model artifact, parameter, metric, cutoff 날짜, slice 결과를 저장합니다. Aggregate 점수가 높다는 이유만으로 승격하지 않습니다. Reviewer는 요구된 recall, false positive 수, 중요한 청구 slice를 확인합니다. 합의된 조건을 실패하면 다른 metric이 개선됐어도 후보를 staging에 보내지 않습니다.

:::predict 동일한 시간 기준 홀드아웃에서 후보 A는 정확도가 더 높지만 비용이 큰 청구 건을 더 많이 놓칩니다. 후보 B는 재현율이 더 높지만 수동 검토 처리 용량을 초과합니다. 스테이징할 후보를 결정할 근거는 무엇인가요?
같은 홀드아웃에서 중요 청구 구간을 포함해 합의된 재현율 요구사항과 오탐 상한을 비교합니다. 운영 제약을 충족하는 후보만 선택합니다. 정확도만으로는 미탐 비용이나 검토 처리 용량 문제를 해결할 수 없습니다. 임계값과 검증 기준을 기록합니다.
:::

```oca-lab
{
  "id": "dbmlp-1-1b-holdout-branch",
  "type": "branch",
  "title": "스테이징용 청구 모델 선택",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "동일한 시간 기준 홀드아웃에서 후보 A는 정확도가 더 높지만 비용이 큰 청구 건을 더 많이 놓칩니다. 후보 B는 더 많은 청구 건을 찾아내지만 수동 검토 건도 늘립니다. 검토자는 무엇을 비교해야 할까요?",
      "choices": [
        {
          "label": "공유 홀드아웃에서 합의된 제약과 대조해 재현율, 오탐 건수, 중요 청구 구간을 비교합니다.",
          "verdict": "best",
          "outcome": "실제 운영 의사결정을 기준으로 후보를 평가합니다",
          "explain": "두 후보는 동일한 시간 기준 관측치를 사용합니다. 보조 지표로 순위를 매기기 전에 합의된 재현율과 검토 처리 용량 한도로 적격 여부를 판단합니다.",
          "next": "threshold"
        },
        {
          "label": "정확도라는 종합 점수가 가장 높으므로 후보 A를 선택합니다.",
          "verdict": "avoid",
          "outcome": "비용이 큰 미탐과 운영상 검토 처리 용량을 무시한 결정입니다",
          "explain": "정확도는 드물지만 비용이 큰 청구 건에서 낮은 재현율을 감출 수 있습니다. 팀의 결정 기준에는 검토량도 포함되므로 종합 지표 하나만으로 스테이징 여부를 정할 수 없습니다."
        }
      ]
    },
    "threshold": {
      "prompt": "후보 B는 최소 재현율을 충족하지만 현재 컷오프에서 검토 한도를 약간 초과합니다. 근거를 갖춘 다음 단계는 무엇인가요?",
      "choices": [
        {
          "label": "재현율이 더 높으니 후보를 승격하고 추가 검토 업무는 운영팀이 처리하도록 합니다.",
          "verdict": "avoid",
          "outcome": "합의된 검토 처리 용량 조건을 우회합니다",
          "explain": "릴리스 규칙에는 검토 한도가 포함됩니다. 재현율이 더 높더라도 그 요구사항이 사라지거나 문서화되지 않은 운영 변경이 정당화되지는 않습니다."
        },
        {
          "label": "검증 데이터에서 운영 임계값이 검토 한도를 충족하는지 평가한 다음, 임계값과 근거를 후보 기록에 보존합니다.",
          "verdict": "best",
          "outcome": "스테이징 결정에 임계값과 제약 검토가 문서화됩니다",
          "explain": "순위 점수만으로 운영 컷오프를 정할 수는 없습니다. 선택 후 홀드아웃 근거를 변경하지 말고, 오류 비용과 검토 처리 용량을 기준으로 컷오프를 시험합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Split 전에 preprocessing을 fit합니다.** 학습 행에서만 학습 가능한 변환을 적합합니다.
- **희귀 사건에 accuracy만 사용합니다.** Precision, recall, 오류 비용을 비교합니다.
- **연관 또는 시간 순서 데이터를 무작위로 나눕니다.** 업무 질문에 맞는 group-aware 또는 시간 기반 validation을 선택합니다.
- **Ranking metric을 배포 threshold로 취급합니다.** 운영 threshold를 별도로 선택하고 기록합니다.
- **모집단이 다른 후보를 비교합니다.** 같은 holdout 행, label, evaluator를 적용합니다.
- **가설 없이 큰 parameter grid를 탐색합니다.** 후보 수를 제한하고 각 설정의 이유를 기록합니다.
:::

:::exam-lens 시험 초점
- Model fitting과 transform 및 evaluation을 분리합니다.
- Entity 관계와 production 시간 범위에 맞는 split을 선택합니다.
- Prediction task 및 output 열에 맞는 Spark evaluator를 선택합니다.
- Cross-validation의 비용 및 leakage 위험을 설명합니다.
- 정렬된 holdout 근거 및 관련 slice로 후보를 production model과 비교합니다.
:::

## 요약
- Training 자료로 estimator를 fit하고 결과 PipelineModel로 holdout을 변환합니다.
- False positive와 false negative의 업무 비용에 맞는 metric을 정합니다.
- 관련 행은 group-aware 또는 시간 기반 방식으로 분리합니다.
- Cross-validation은 fitting을 반복하므로 비용 및 fold 설계가 중요합니다.
- MLflow에 후보 비교를 설명하고 재현할 context를 기록합니다.
- 사전 정의된 품질 기준을 만족한 후보만 승격합니다.
