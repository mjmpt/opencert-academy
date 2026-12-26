---
id: dbmlp-l-1.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.1
lang: ko
title: 점수 산출 경로에 맞는 Spark ML 파이프라인 선택과 구성
summary: 분산 데이터 처리에 적합한 워크로드를 식별하고 Spark ML의 학습, 변환, 평가, 점수 산출 단계를 연결합니다.
origin: ai-draft
sources:
- url: https://www.databricks.com/learn/certification/machine-learning-professional
  title: Databricks Certified Machine Learning Professional
  checked: '2026-12-19'
  expect:
  - Databricks Certified Machine Learning Professional
- url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training/distributed-ml-for-spark-connect
  title: Train Spark ML models on Databricks Connect with pyspark.ml.connect
  checked: '2026-12-19'
  expect:
  - pyspark.ml.connect
  - Pipeline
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
지역 보험사는 매일 밤 청구를 점수화하고 업무 시간에는 일부 청구를 신속히 판정합니다. 학습 데이터가 한 워커에서 처리하기 어려워졌고, 학습과 점수 산출 노트북이 전처리를 중복 구현합니다. 엔지니어는 Spark ML을 선택할지 판단하고 두 경로의 변환을 일치시켜야 합니다.
:::

## 알아야 할 내용
### 워크로드로 실행 모델 선택
데이터와 특징 준비가 분산 DataFrame 처리의 이점을 얻거나 알고리즘이 Spark용이면 Spark ML이 적합할 수 있습니다. 데이터가 크다는 이유만으로 Spark를 선택하지 않습니다. 작은 데이터, 특수 추정기, 지연 시간에 민감한 서비스는 단일 노드 라이브러리가 더 적합할 수 있습니다. 분산 실행은 스케줄링, 직렬화, 클러스터 조정 비용을 추가합니다. 작은 작업에서는 이 비용이 계산보다 클 수 있습니다.

학습만 보지 말고 데이터 유입부터 추론까지 확인합니다. 전처리와 추정기의 호환성, 모델 실행 위치, 배치·스트리밍·개별 요청 중 필요한 점수 산출 방식을 파악합니다.

Spark에서 학습하고 단일 노드에서 서빙할 수 있지만 특징 로직, 종속성, 타입, 모델 직렬화가 호환되어야 합니다.

### Estimator와 Transformer
Spark ML `Transformer`는 DataFrame을 받아 변환된 DataFrame을 반환합니다. 적합된 모델도 학습한 매개변수를 새 행에 적용하는 Transformer입니다. `Estimator`는 `fit`으로 DataFrame에서 학습하고 보통 모델을 반환합니다. `Pipeline`은 단계를 순서대로 구성합니다. 적합 결과인 `PipelineModel`은 이후 데이터에도 같은 변환과 모델을 적용합니다.

예를 들어 범주 인덱서는 학습 전 Estimator이며 적합된 인덱서 모델은 기존 매핑을 재사용하는 Transformer입니다.

추론 시 전처리를 따로 다시 학습하면 범주 번호가 바뀌거나 새 값을 처리하지 못할 수 있습니다.

적합된 파이프라인을 저장하고 불러와 학습과 추론의 변환을 일치시킵니다.

단계마다 입력과 출력 열 이름을 명확히 정하고, 임시 열을 제거하기 전에 이후 단계가 참조하는지 확인합니다.

### 데이터 계약과 범주 처리
학습 및 추론 DataFrame에는 명시적인 스키마가 필요합니다. 특징 이름과 타입은 안정적이어야 합니다. null과 범주값 처리는 파이프라인 또는 검증된 데이터 계약에서 정합니다. 입력의 decimal 열이 문자열로 변하면 변환 오류나 잘못된 결과가 날 수 있으므로 수집 시 스키마를 확인합니다.

범주 인덱스는 숫자지만 순위를 뜻하지 않습니다.

모델이 범주 코드를 순위로 해석하면 안 될 때 one-hot 인코딩을 적용합니다. `handleInvalid` 정책은 예상 밖의 값을 거부할지 별도 버킷에 담을지 결정합니다.

전자는 품질 문제를 드러내고 후자는 처리를 이어가지만 감시가 필요합니다. `VectorAssembler` 입력 열의 순서와 타입도 모델 계약입니다.

고정된 열 목록을 검토하고, 결과 발생 후에만 알 수 있는 필드는 데이터 누출을 막기 위해 제외합니다.

### 평가와 점수 산출
평가기(evaluator)는 레이블과 예측으로 지표를 계산합니다. 분류에서 양성 사례가 드물면 정확도만으로 성능 저하를 숨길 수 있습니다. Precision과 Recall은 오류 간 절충을 보여줍니다. 지표와 판정 임계값을 모델 비교 전에 정합니다. 평가 데이터는 운영 점수화 대상을 대표해야 합니다. 시간 의존 예측은 시간 순으로 분할하고, 한 사람의 기록이 여러 분할로 새지 않도록 그룹을 고려합니다. 전처리 Estimator는 검증 자료가 아닌 학습 부분으로 적합합니다.

| 작업 유형 | 입력 | 주요 고려 사항 | 검증 예 |
|---|---|---|---|
| 배치 | 제한된 테이블 또는 파일 | 재실행과 출력 품질 | 행 수, null, 예측 분포 확인 |
| 스트리밍 | 계속 유입되는 행 | 스키마 변경, 체크포인트, 지연 이벤트 | 재시작, 지연, 잘못된 행 감시 |
| 실시간 | 개별 요청 | 지연, 가용성, 특징 일치 | 엔드포인트 계약과 대표 요청 시험 |

배치는 나중에 소비할 결과를 기록하며 재시도와 감사가 쉽습니다.

스트리밍은 쿼리 제약과 체크포인트, 지연 데이터 처리를 고려합니다.

실시간 요청마다 Spark 작업을 시작하지 않습니다.

호환 모델을 서빙 런타임에 적재하고 요청 시 특징의 가용성과 학습 경로의 일치를 검증합니다.

세 경로는 모델 계약을 공유하지만 운영 런타임은 다를 수 있습니다.

## 실제 적용
보험사가 수동 검토 여부를 예측한다고 가정합니다. `claim_amount`, 범주형 `region`, `review_required` 레이블을 사용합니다. 검토 결과 이후에만 알 수 있는 열을 제거한 뒤 파이프라인을 구성합니다.

```python
from pyspark.ml import Pipeline
from pyspark.ml.feature import StringIndexer, OneHotEncoder, VectorAssembler
from pyspark.ml.classification import LogisticRegression

region_indexer = StringIndexer(
    inputCol="region", outputCol="region_index", handleInvalid="keep"
)
encoder = OneHotEncoder(
    inputCols=["region_index"], outputCols=["region_vector"]
)
assembler = VectorAssembler(
    inputCols=["claim_amount", "region_vector"], outputCol="features"
)
classifier = LogisticRegression(
    featuresCol="features", labelCol="review_required", probabilityCol="probability"
)
pipeline = Pipeline(stages=[region_indexer, encoder, assembler, classifier])
```

적합 전에 레이블 데이터를 나눕니다.

학습 부분으로 파이프라인을 적합하고 검증 부분에서 지표와 false positive, false negative를 확인합니다.

승인된 데이터로 최종 모델을 다시 적합하고 모델 버전, 매개변수, 지표 정의, 데이터 참조값, 코드 버전을 기록합니다.

야간 배치에서는 검증된 DataFrame을 적합 모델로 변환해 실행 ID와 모델 버전이 있는 거버넌스 관리 테이블에 기록합니다.

스트리밍은 실제 체크포인트와 싱크로 시험합니다.

온라인 경로는 페이로드 스키마, 특징 소스, 대표 요청량의 지연 시간을 따로 시험합니다.

새 범주가 나타나면 인덱서 정책이 의도대로 처리하는지 확인합니다. 누락 특징은 승인된 대체 규칙이 없는 한 계약 오류로 처리합니다. 예측과 변환 버전을 함께 기록하면 어떤 전처리와 모델이 사용되었는지 조사할 수 있습니다.

:::predict 보험사의 학습 행은 워커 하나의 처리량을 넘지만, 일부 영업시간 청구 건에는 즉시 응답해야 합니다. 야간 배치에서는 학습된 `PipelineModel`을 로드할 수 있지만, 온라인 요청은 Spark 작업이 끝날 때까지 기다릴 수 없습니다. 두 경로 모두 Spark 실행을 사용해야 할까요?
추정기와 데이터 계약이 적합하다면 분산 학습과 야간 배치 경로에 Spark ML을 사용합니다. 개별 요청에 맞는 서빙 런타임에서 온라인 점수를 계산하고, 기능 값의 일치 여부, 모델 형식, 스키마, 지연 시간을 각각 검증합니다.
:::

:::warning 흔한 실수
- 데이터가 크다는 이유만으로 Spark를 택합니다. 데이터 이동과 클러스터 시작을 포함해 측정합니다.
- 숫자 범주 인덱스를 순위로 해석합니다. 의미에 맞는 인코딩을 선택합니다.
- 검증 전에 모든 행으로 전처리를 적합합니다. 학습 부분에만 적합합니다.
- 시간 의존 데이터를 무작위 분할합니다. 미래 예측 방식에 맞춰 분할합니다.
- 학습 파이프라인을 온라인 서빙 구조로 간주합니다. 특징 가용성과 지연을 따로 검증합니다.
- 새 범주와 스키마 변화를 무시합니다. 정책을 명시하고 잘못된 값을 감시합니다.
:::

:::exam-lens 시험 초점
- 데이터, 알고리즘, 추론 요구사항에 따라 Spark ML 적합성을 판단합니다.
- Estimator와 Transformer 및 Pipeline 적합 결과를 구별합니다.
- 안정적인 특징 벡터를 만드는 전처리 순서를 정합니다.
- 배치, 스트리밍, 실시간 점수 산출의 실행 조건을 비교합니다.
- 실제 결정과 오류 비용에 맞는 평가 데이터와 지표를 선택합니다.
:::

## 요약
- Spark ML은 분산 DataFrame 처리와 알고리즘이 전체 작업에 맞을 때 유용합니다.
- Estimator는 학습하고 Transformer는 학습된 동작을 적용합니다.
- `PipelineModel`은 전처리와 모델을 함께 보존합니다.
- 스키마, 범주 정책, 열 순서는 운영 계약입니다.
- 평가는 대표 분할과 업무 결정에 연결된 지표를 사용합니다.
- 배치, 스트리밍, 실시간 경로는 각각 검증해야 합니다.
