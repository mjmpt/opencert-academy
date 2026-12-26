---
id: dbmlp-l-1.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.2
lang: ko
title: 행과 그룹에 걸친 학습 확장
summary: 분산 학습에 Spark ML 또는 pandas Function API를 선택하고, 그룹별 모델에서 메모리와 데이터 편향을 관리합니다.
origin: ai-draft
sources:
- url: https://www.databricks.com/learn/certification/machine-learning-professional
  title: Databricks Certified Machine Learning Professional
  checked: '2026-12-19'
  expect:
  - Databricks Certified Machine Learning Professional
- url: https://docs.databricks.com/aws/en/pandas/pandas-function-apis
  title: pandas function APIs
  checked: '2026-12-19'
  expect:
  - pandas function APIs
  - Grouped map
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
소매업체는 매장과 상품군별 수요 모델을 학습합니다. 하나의 pandas 프로세스는 메모리가 부족하고, 하나의 전역 모델은 지역별 패턴을 놓칩니다. 데이터팀은 큰 그룹을 감당할 수 없는 워커에 보내지 않으면서 그룹 학습을 병렬화해야 합니다.
:::

## 알아야 할 내용
### 작업 형태에 맞는 API 선택
Spark ML은 Spark DataFrame에서 동작하는 변환 및 추정기를 위한 API입니다. 클러스터에서 큰 데이터를 처리하며 전체 데이터를 하나의 Python 프로세스로 모을 필요가 없습니다. 알고리즘과 특징 계약이 맞으면 Spark ML 추정기를 사용합니다. 분산 알고리즘도 드라이버 작업, 셔플, 모델별 제한이 있으므로 모든 단계가 선형 확장된다고 가정하지 말고 전체 작업을 측정합니다.

Pandas Function API는 Python 함수가 pandas 객체를 읽고 반환하게 하며, Spark가 주변 작업을 분산합니다.

모델링 라이브러리가 pandas 또는 NumPy를 요구하거나 엔터티마다 독립 추정기가 필요할 때 유용합니다.

Spark 실행 계획이 행을 파티셔닝하고 라우팅하며 Arrow가 JVM과 Python 사이에서 배치를 전달합니다.

함수는 각 작업을 로컬에서 계산합니다.

이 방식은 많은 로컬 적합을 분산할 뿐, pandas 적합 하나를 분산 알고리즘으로 바꾸지는 않습니다.

그룹마다 독립 학습할 때 `groupBy(...).applyInPandas(...)`를 고려합니다.

함수는 그룹 하나에 해당하는 pandas DataFrame을 받고 선언된 Spark 스키마에 맞는 pandas DataFrame을 반환합니다.

매장별 예측, 고객별 보정, 지역별 이상 임계값에 쓸 수 있습니다.

모든 행으로 전역 모델 하나를 학습하려는 작업에는 맞지 않습니다.

그룹화하면 통계 문제 자체가 달라집니다.

### 그룹 키는 모델 경계
그룹 키는 어떤 관측치가 매개변수를 공유할지 결정합니다. 매장별 모델은 지역 패턴을 반영하지만 이력이 적은 매장에서는 불안정할 수 있습니다. 상품군별 모델은 표본을 늘리지만 매장 차이를 흐릴 수 있습니다. 키별 표본 수 분포를 조사하고 최소 표본 기준, 공유 대체 모델, 또는 근거가 있을 때만 지역 모델을 쓰는 계층적 구성을 고려합니다.

후속 작업이 예측과 엔터티를 연결해야 한다면 반환 행에 키를 포함합니다. 선언된 출력 스키마는 함수 계약입니다. pandas가 반환한 이름과 타입은 스키마와 맞아야 합니다. 식별자 타입을 보존하고 코드 분기마다 숫자를 문자열로 바꾸지 않습니다.

### 셔플 및 메모리 비용
그룹 맵 실행은 그룹 전체를 함께 처리하도록 행을 셔플합니다. 네트워크와 디스크 I/O가 발생합니다. 더 중요한 점은 함수가 실행될 때 그룹의 모든 행이 메모리에 들어가야 한다는 것입니다. 일반 Arrow 배치 제한이 `applyInPandas`의 그룹을 안전한 독립 청크로 나누지는 않습니다. 평균 그룹이 작아도 일부 큰 그룹이 실행기 메모리 오류를 낼 수 있습니다.

학습 전에 그룹 크기와 편향을 확인합니다. 한 엔터티에 수백만 행이 있다면 같은 키로 재파티셔닝해도 해당 그룹은 작아지지 않습니다. 모델을 변경하거나 의미 있는 하위 그룹으로 나누거나, 명시적 근거를 가진 표본 추출·윈도잉을 하거나, 점진 또는 그룹 내 분산 학습 알고리즘을 검토합니다. 큰 그룹을 조용히 잘라내지 않습니다.

| 접근법 | Spark 분산 범위 | 함수 로컬 메모리 | 적합한 경우 |
|---|---|---|---|
| Spark ML 추정기 | 지원하는 행 및 알고리즘 단계 | 알고리즘과 파티션 작업에 따라 다름 | 큰 DataFrame에 모델 하나 |
| `applyInPandas` 그룹 맵 | 셔플 뒤 작업에 할당되는 그룹 | 현재 그룹 전체가 들어가야 함 | 독립 그룹 모델 여러 개 |
| 단일 노드 pandas | 호출 측 병렬화가 없으면 없음 | 일반적으로 입력 전체 | 작은 데이터나 로컬 시제품 |

## 실제 적용
소매업체 데이터에는 `store_id`, `family`, `week`, `units`가 있습니다. 팀은 먼저 그룹 크기를 측정한 뒤 충분한 표본이 있는 매장·상품군마다 scikit-learn 추정기를 적합합니다. 예제는 결정적인 로컬 함수와 명시적 출력 스키마를 사용합니다.

```python
from pyspark.sql.types import StructType, StructField, StringType, DoubleType, LongType

output_schema = StructType([
    StructField("store_id", StringType(), False),
    StructField("family", StringType(), False),
    StructField("rows_used", LongType(), False),
    StructField("mean_units", DoubleType(), False),
])

def fit_group(pdf):
    # pandas receives one complete store and family group.
    if len(pdf) < 20:
        return pdf.iloc[0:0][["store_id", "family"]].assign(
            rows_used=[], mean_units=[]
        )
    return pdf.iloc[0:1][["store_id", "family"]].assign(
        rows_used=[len(pdf)], mean_units=[float(pdf["units"].mean())]
    )

group_results = weekly.groupBy("store_id", "family").applyInPandas(
    fit_group, schema=output_schema
)
```

예제는 입력·출력 계약을 보여주기 위해 단순 통계를 반환합니다. 실제 예측 함수는 추정기, 미래 주 예측법, 안정된 결과 스키마를 정의해야 합니다.

실행 전 그룹 수 분포와 이상치를 확인하고 실행 후 적합, 건너뜀, 실패한 그룹 수를 대조합니다. Spark 작업이 끝났다는 사실만으로 모든 그룹이 모델을 생성했다고 판단하지 않습니다.

전역 모델 하나가 목적이면 분산 특징 DataFrame을 만들고 지원되는 Spark ML 추정기를 적합합니다.

대표 데이터에서 학습 시간, 지표, 점수 산출 제약을 비교합니다.

Python 전용 알고리즘이 필요하면 분산 실행을 지원하는지 또는 학습 데이터가 각 워커에 안전하게 들어가는지 확인합니다.

노트북 언어가 아니라 알고리즘의 실행 모델에 따라 API를 선택합니다.

:::predict 대부분의 매장·제품군 그룹은 행이 20개 미만이지만, 한 그룹은 나머지보다 훨씬 크고 pandas 프로세스 하나가 메모리 부족으로 종료됩니다. 그룹별 Python 학습을 사용하기 전에 무엇을 확인해야 할까요?
그룹 크기 분포를 측정하고 워커 메모리 한도를 정합니다. 승인된 데이터 규칙에 따라 초과 그룹을 처리, 분할 또는 제외한 뒤 학습, 건너뜀, 실패 그룹 수를 대조합니다. Spark 동작이 완료되었다고 해서 모든 그룹에서 모델이 생성된 것은 아닙니다.
:::

:::warning 흔한 실수
- 전역 모델에 그룹 맵을 사용합니다. 그룹마다 로컬 입력이 생기므로 전역 목적에는 전체 데이터셋을 유지합니다.
- Arrow 배치 설정이 그룹 메모리를 제한한다고 가정합니다. 최대 그룹 크기를 측정합니다.
- 그룹 평균 행 수만 확인합니다. 상위 백분위와 가장 큰 키를 점검합니다.
- 작은 그룹의 위험을 무시합니다. 최소 표본과 대체 또는 예외 정책을 정합니다.
- 재시도 가능한 작업 코드에서 외부 부작용을 만듭니다. 결과를 반환하고 통제된 출력 단계에서 저장합니다.
- 반환 열이 스키마와 맞지 않습니다. 이름, 순서, null 허용, 타입을 검증합니다.
:::

:::exam-lens 시험 초점
- 분산 추정기와 DataFrame 파이프라인에는 Spark ML을 선택합니다.
- 제한된 파티션이나 독립 그룹에서 실행 가능한 Python 함수에는 Pandas Function API를 선택합니다.
- 그룹별 적합에서 셔플과 그룹 전체 메모리가 필요한 이유를 설명합니다.
- 그룹별 학습의 편향과 표본 부족 위험을 식별합니다.
- 실행 시간뿐 아니라 통계적 목적에 따라 전역 모델과 로컬 모델을 비교합니다.
:::

## 요약
- Spark ML은 지원되는 변환과 알고리즘을 DataFrame 전반에 분산합니다.
- Pandas Function API는 분산 Spark 실행 계획 안에서 pandas 함수를 실행합니다.
- 그룹 `applyInPandas`는 독립 모델에 유용하지만 각 그룹 전체가 워커 메모리에 들어가야 합니다.
- 그룹 키는 모델 경계를 결정하므로 업무와 통계 근거가 있어야 합니다.
- 편향을 측정하고 소규모 그룹 처리를 정하며 결과 수를 대조합니다.
- 함수는 재현 가능하게 유지하고 통제되지 않은 외부 부작용을 피합니다.
