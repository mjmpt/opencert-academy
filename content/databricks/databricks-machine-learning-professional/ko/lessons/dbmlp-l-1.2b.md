---
id: dbmlp-l-1.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.2
lang: ko
title: 분산 Python 작업에 pandas Function API 선택
summary: Map 및 그룹 pandas 함수, Arrow 배치와 schema를 구별하고 Spark task의 로컬 작업량을 제한합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pandas/pandas-function-apis
  title: pandas function APIs
  checked: '2026-12-19'
  expect:
  - Grouped map
  - Map
  - Cogrouped map
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - feature engineering pipelines
  - integration tests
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
물류 회사에는 rolling demand feature를 만드는 custom Python 변환이 있습니다. 각 partition은 독립 처리할 수 있지만 현재 notebook은 source table 전체를 하나의 driver로 모아 pandas로 변환합니다. 새 지역을 추가하자 driver 메모리가 부족해집니다. ML engineer는 Python code를 유지하면서 Spark가 제한된 작업을 분산하도록 바꿔야 합니다.
:::

## 알아야 할 내용
### pandas Function API에서도 Spark가 데이터 계획 통제
Pandas Function API는 PySpark DataFrame에 Python 함수를 적용하며 함수는 pandas 객체를 입력으로 받고 반환합니다. Apache Arrow가 Spark와 Python 사이 데이터를 전달합니다. Spark는 입력 작업을 계획하고 분산하지만 pandas 함수는 task에 배정된 local batch 또는 group에서 실행됩니다. 전체 Spark DataFrame을 local pandas DataFrame으로 바꾸면 모든 입력이 한 process에 올라가므로 이 방식과 다릅니다.

계산 모양에 따라 API를 선택합니다. Map 함수는 key로 record를 묶지 않고 batch를 처리합니다. Grouped map은 `groupBy(...).applyInPandas()`를 사용해 한 그룹의 모든 행을 받습니다. Cogrouped map은 두 DataFrame에서 일치하는 그룹을 맞춰 처리합니다. 데이터 의존성이 다르므로 계산에 맞는 형태를 고릅니다. 각 행을 독립적으로 normalize하는 함수에 grouping을 붙이면 불필요한 shuffle이 생깁니다. Entity 전체 이력을 보고 local model 하나를 적합해야 할 때 grouped function이 맞을 수 있지만 각 그룹이 worker 메모리에 들어가야 합니다.

### 계산이 행, batch, group 중 무엇에 의존하는지 판단
Row-wise Python UDF는 행마다 scalar 결과 하나를 만드는 계산에 적합합니다. pandas UDF는 Arrow로 전달된 vector를 처리해 행마다 Python을 호출하는 오버헤드를 줄일 수 있습니다. Pandas Function API는 pandas DataFrame을 받고 반환하는 보다 넓은 함수 구조를 지원합니다. 기존 Python library나 algorithm을 Spark SQL 식 또는 기본 Spark estimator로 표현할 수 없을 때 사용합니다.

익숙하다는 이유만으로 Python 함수를 선택하지 않습니다. 내장 Spark SQL expression 및 Spark ML stage는 실행 엔진이 최적화할 수 있어 분산하기 더 단순한 경우가 많습니다. Python 경계는 serialization과 메모리 비용을 추가할 수 있습니다. UDF를 도입하기 전에 native transformation으로 표현할 수 있는지 확인합니다. Python이 필요하면 함수를 결정적으로 만들고 실제 읽는 열만 전달합니다.

API 선택은 함수가 한 번에 보는 행 수를 결정합니다. Map 함수는 batch를 받지만 grouped map은 그룹 전체를 받습니다. Arrow batch size 설정이 그룹을 안전한 크기로 나눈다고 가정하지 않습니다. Databricks 설명에 따르면 grouped function을 실행하기 전에 해당 그룹의 모든 행이 메모리에 올라갑니다. 평균 그룹이 작아도 그룹 편향으로 메모리가 부족해질 수 있습니다.

### Schema와 serialization 계약 명시
Grouped map은 출력 schema를 요구합니다. Pandas 결과는 선언된 field 이름과 type을 따라야 합니다. Field 이름을 선언했다면 반환 열 이름을 맞춥니다. 이름을 명시하지 않는 경우에도 순서와 type이 schema와 일치해야 합니다. 대부분 그룹에서는 정수인데 특정 그룹에서는 문자열을 반환하는 것은 무해한 차이가 아닙니다. Spark는 전체 task 결과를 하나의 DataFrame으로 합쳐야 합니다.

Executor로 보내는 closure에는 직렬화할 수 있는 객체만 넣습니다. 큰 local DataFrame, database connection, 열린 file handle, notebook 상태를 closure에 포획하지 않습니다. 필요한 작은 불변 설정은 load할 수 있지만 실제 data는 DataFrame column으로 전달합니다. Spark가 실패 task를 재시도하면 함수가 여러 번 실행될 수 있으므로 여러 task가 같은 경로에 file을 쓰거나 행마다 API를 호출하는 등 통제되지 않은 외부 side effect를 피합니다.

Input boundary에서 검증합니다. 필수 열이 있고 pandas 함수가 처리할 수 있는 type인지 확인합니다. Null, 빈 group, 예상 밖 category의 동작을 정의합니다. 입력이 없는 key는 `groupBy` 결과에 출력 행을 만들지 않습니다. Downstream이 모든 key 결과를 요구한다면 함수가 누락 그룹을 만들어낼 것이라 기대하지 말고 그 요구를 별도로 구현합니다.

### 분산 처리와 local memory 측정
각 batch가 task의 worker 메모리에 들어가면 map 함수는 partition 전반에 확장될 수 있습니다. Grouped function은 전체 그룹을 한 번에 materialize하므로 제한이 더 엄격합니다. Group별 model fit 전에 key별 행 수, 가장 큰 그룹, skew를 측정합니다. 같은 key로 repartition하면 그룹 위치는 바뀔 수 있지만 하나의 그룹을 독립 fit 여러 개로 나누지는 않습니다.

그룹이 너무 크면 문제를 의도적으로 바꿉니다. 의미 있는 시간 window로 나누거나 incremental update를 지원하는 model, distributed estimator, 공통 요소를 쓰는 hierarchical model을 고려할 수 있습니다. 일부 추정에는 sampling이 유효하지만 학습 데이터가 달라지므로 평가가 필요합니다. 작업을 맞추려고 record를 조용히 버리지 않습니다.

| API 형태 | Python에 전달되는 입력 | 적합한 계산 | 주요 자원 위험 |
|---|---|---|---|
| Scalar Python UDF | 개별 scalar 값 | 행별 출력값 하나 | Python 호출 오버헤드 |
| pandas UDF | Arrow 기반 pandas batch | Vectorized 열 계산 | Batch 메모리와 변환 비용 |
| Map pandas Function API | DataFrame batch | 독립 partition 변환 | Batch 메모리와 closure 크기 |
| Grouped `applyInPandas` | Key 그룹의 모든 행 | Entity별 fit 또는 그룹 변환 | 최대 그룹 전체가 메모리에 적재되어야 함 |
| Cogrouped map | 두 DataFrame의 대응 그룹 | 대응 그룹 쌍 계산 | Shuffle 및 양쪽 그룹 크기 |

## 실제 적용
물류팀은 demand feature가 입력 partition별로 독립 계산되므로 map function을 사용합니다. 실행 전 출력 schema를 정합니다. 예시는 pandas DataFrame batch를 받아 기존 열을 유지하며 제한된 계산 열을 추가합니다. 실제 feature에는 null 및 수요량 0 처리도 명시해야 합니다.

```python
from pyspark.sql.types import StructType, StructField, StringType, DoubleType

schema = StructType([
    StructField("region", StringType(), False),
    StructField("sku", StringType(), False),
    StructField("units", DoubleType(), True),
    StructField("units_centered", DoubleType(), True),
])

def center_batch(pdf):
    pdf = pdf.copy()
    mean_units = pdf["units"].mean()
    pdf["units_centered"] = pdf["units"] - mean_units
    return pdf[["region", "sku", "units", "units_centered"]]

features = demand.mapInPandas(center_batch, schema=schema)
```

팀은 null과 빈 입력을 포함한 작은 pandas DataFrame으로 함수를 검사한 뒤 대표 Spark 데이터에서 integration test를 합니다. 변환 전후의 row count와 schema를 비교합니다. 함수나 dependency를 바꾸면 staging ML pipeline에서도 검사를 반복합니다. Local unit test는 계산을 확인할 수 있지만 executor serialization 오류나 task 간 schema 불일치는 찾지 못합니다.

그룹별 model fitting에는 그룹이 제한된 경우에만 grouped map을 사용합니다. 실행 전 group size 분포를 조사하고 group key와 상태를 결과에 기록합니다. 큰 그룹 몇 개에서 실패하면 batch limit을 올리고 문제가 해결됐다고 가정하지 말고 data skew 원인을 조사합니다.

:::predict 롤링 특성 함수는 Spark 파티션마다 독립적으로 실행되지만, 노트북이 전체 수요 테이블을 드라이버로 수집해 드라이버 메모리가 부족합니다. 설명한 작업에는 어떤 API 경로가 적합할까요?
대표 Spark 데이터로 빈 입력, null 입력, 실행기 직렬화를 시험한 뒤 명시적 출력 스키마를 갖는 `mapInPandas` 같은 파티션 지향 pandas 함수를 사용합니다. 테이블 전체를 드라이버로 수집하지 않습니다. 그룹별 학습은 크기가 제한된 그룹에 적합하며, 이 파티션 단위 변환에는 맞지 않습니다.
:::

```oca-lab
{
  "id": "dbmlp-1-2b-pandas-api-branch",
  "type": "branch",
  "title": "롤링 특성 변환 분산 처리",
  "start": "partition",
  "nodes": {
    "partition": {
      "prompt": "롤링 특성 함수는 Spark 파티션별로 독립 실행되지만, 전체 테이블을 pandas로 수집하면 드라이버 메모리가 고갈됩니다. 어떤 구현을 시험해야 할까요?",
      "choices": [
        {
          "label": "명시적 출력 스키마를 지정한 `mapInPandas`를 사용하고 null, 빈 입력, 대표적인 실행기 배치를 시험합니다.",
          "verdict": "best",
          "outcome": "검증된 계약을 갖춘 분산 파티션 배치에서 Python 작업을 실행합니다",
          "explain": "변환은 파티션 단위이므로 분산 pandas 함수를 사용하면 전체 테이블을 드라이버에 모으지 않아도 됩니다. 스키마와 실행기 통합 검사로 로컬 산술 검사에서 드러나지 않는 문제를 찾습니다.",
          "next": "groups"
        },
        {
          "label": "함수가 전체 테이블을 하나의 DataFrame으로 처리하도록 먼저 `toPandas()`를 호출합니다.",
          "verdict": "avoid",
          "outcome": "기존 드라이버 메모리 한계가 그대로 남습니다",
          "explain": "전체 원본을 단일 프로세스로 모으면 원래의 실패 조건이 다시 생깁니다. 변환이 올바르더라도 테이블이 커지면 드라이버 메모리를 초과할 수 있습니다."
        }
      ]
    },
    "groups": {
      "prompt": "별도의 학습 단계에서 매장과 제품군별 모델 하나씩을 훈련합니다. 그룹 크기 차이가 크고 일부 그룹은 워커 메모리를 초과합니다. 이 단계가 실행되기 전에 무엇을 해야 할까요?",
      "choices": [
        {
          "label": "그룹 크기를 측정하고 승인된 한도 또는 분할 전략을 정한 다음, 학습, 건너뜀, 실패 그룹을 대조합니다.",
          "verdict": "best",
          "outcome": "그룹 단위 완료 여부를 명시적으로 확인합니다",
          "explain": "그룹별 학습은 각 워커에 전체 그룹을 전달합니다. 메모리 요구량과 결과 범위는 파티션 단위 특성 변환과 별도로 검증해야 합니다."
        },
        {
          "label": "배치 한도를 높이고 모든 그룹이 완료될 것이라고 가정합니다.",
          "verdict": "avoid",
          "outcome": "메모리 초과 그룹과 불완전한 모델 범위가 숨겨질 수 있습니다",
          "explain": "한도를 높여도 각 그룹이 메모리에 들어가는지, 예상한 모든 그룹에서 모델이 생성되는지 확인되지는 않습니다. 분포를 살피고 승인된 처리 규칙을 정합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Spark table 전체를 pandas로 collect합니다.** Spark 분산 처리를 유지하고 local 변환을 task batch로 제한합니다.
- **독립 행 작업에 grouped map을 씁니다.** 그룹 의존성이 없으면 shuffle과 전체 group 메모리 요구를 피합니다.
- **`maxRecordsPerBatch`가 그룹 크기를 제한한다고 믿습니다.** Grouped 데이터는 별도로 측정하고 관리합니다.
- **반환 열 이름 또는 type이 schema와 다릅니다.** 선언 schema와 결과를 검증합니다.
- **큰 객체를 함수 closure에 넣습니다.** Task 입력을 명시적이고 직렬화 가능하게 유지합니다.
- **재시도 작업에서 보호되지 않은 외부 side effect를 냅니다.** 멱등 write를 사용하고 행별 원격 호출을 피합니다.
:::

:::exam-lens 시험 초점
- 입력 관계에 맞는 map, grouped map, cogrouped map을 선택합니다.
- Spark native 함수, pandas UDF, pandas Function API를 비교합니다.
- Arrow 전송 효율이 local memory 한계를 없애지 않음을 설명합니다.
- Group skew와 출력 schema 선언 필요를 파악합니다.
- Custom function을 unit 및 pipeline integration 수준에서 검증합니다.
:::

## 요약
- Spark는 분산 계획을 관리하지만 각 Python 함수는 배정된 입력을 local에서 처리합니다.
- API는 행, batch, group 중 계산 단위에 맞게 고릅니다.
- Grouped function은 전체 그룹을 메모리에 올리므로 최대 크기와 skew를 측정합니다.
- 입력·출력 schema, null·빈 입력, 안정 key 및 재시도 동작을 검증합니다.
