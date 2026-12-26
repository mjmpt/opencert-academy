---
id: dbde-l-011
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-2
lang: ko
title: 데이터프레임의 의도한 세부 수준을 변경하지 않고 결합하기
summary: 피드 스키마를 정렬하고, 조인 의미를 선택하며, 결합된 데이터셋을 게시하기 전에 키 카디널리티를 검증합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/basics
  title: PySpark basics
  checked: '2026-12-13'
  expect:
  - perform basic transformations including row and column operations
- url: https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-syntax-qry-select-join
  title: JOIN
  checked: '2026-12-13'
  expect:
  - Returns the rows that have matching values
  - Returns all values from the left table reference
  - If you omit the join_criteria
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
의료 청구 그룹이 인수한 두 클리닉의 청구 항목을 결합합니다. 피드의 개념은 일치하지만 열 순서는 다르며, 제공자 차원에는 제공자별로 여러 과거 행이 포함되어 있습니다. 첫 번째 결합 결과에서 일부 청구 금액이 예상과 달리 두 배가 됩니다. 데이터 엔지니어는 의도한 세부 수준을 보존하고 일치하지 않는 레코드를 드러내는 유니온 전략과 조인 조건을 선택해야 합니다.
:::

## 알아야 할 내용
### 유니온은 행을 추가하며 레코드를 일치시키지 않습니다
유니온은 호환되는 데이터프레임의 행을 결합합니다. 관계형 조인이 아니며 레코드를 중복 제거하지도 않습니다. PySpark에서 `union`는 열을 위치로 확인하므로, 순서가 다른 동일한 스키마에서는 값이 잘못된 이름 아래에 배치될 수 있습니다. 입력 레이아웃이 달라도 열 이름과 유형을 확인했다면 `unionByName`가 더 안전합니다. 소스를 결합하기 전에 유형을 정렬하고 표준 프로젝션을 정의하세요. 누락된 열을 null로 추가하는 것은 의도적인 스키마 결정이지, 피드 검증을 대신하지 않습니다.

유니온은 중복 행도 보존합니다. 동일한 청구가 두 클리닉 피드 모두에 들어오면 결과에 두 사본이 포함될 수 있습니다. 중복 제거에는 비즈니스 키와 기준 레코드를 선택하는 규칙이 필요합니다. 무조건적인 `distinct`는 선택한 모든 열의 값이 동일한 행만 제거합니다. 중복 청구 ID의 타임스탬프나 상태가 다르면 `distinct`는 둘 다 유지합니다. 먼저 클리닉 및 청구 항목별 한 행처럼 대상 세부 수준을 정한 다음, 결정론적 충돌 처리를 적용하세요.

### 조인은 키와 카디널리티에 따라 달라집니다
조인은 조건을 만족하는 행의 열을 결합합니다. 내부 조인은 일치하는 쌍을 유지합니다. 왼쪽 조인은 모든 왼쪽 행을 유지하고, 오른쪽 값이 없으면 null을 제공합니다. 오른쪽에 키와 일치하는 항목이 여러 개 있으면 왼쪽 행이 여러 번 나타납니다. 이것이 합계가 부풀려지는 흔한 원인입니다. 조인하기 전에 양쪽의 키별 행 수를 세고 오른쪽을 키당 한 행으로 축소해야 하는지 결정하세요.

명시적인 조인 조건을 사용하세요. 기준이 없는 조인은 교차 조인처럼 작동해 가능한 모든 쌍을 생성할 수 있습니다. 자연 조인은 이름이 같은 모든 열에서 조건을 추론하므로 스키마에 필드가 추가되면 달라질 수 있습니다. 프로덕션 모델링에서는 명시적인 키를 사용하면 의도한 관계를 검토할 수 있습니다. 양쪽 입력에 `status`라는 열이 있다면 별칭으로 열을 한정하거나 결과를 선택하기 전에 원하는 값을 프로젝션하세요.

세미 조인은 일치 항목이 있는 왼쪽 행을 반환하며 오른쪽 열은 추가하지 않습니다. 안티 조인은 일치 항목이 없는 왼쪽 행을 반환합니다. 존재 여부 확인과 예외 보고서에 유용합니다. 오른쪽 테이블이 멤버십 검사에만 쓰일 때 중복 출력 열 생성을 피할 수 있습니다. 출력에 오른쪽 속성이 필요한지, 일치 여부만 필요한지에 따라 선택하세요.

### 집계 전에 세부 수준을 검증합니다
각 작업 전후에 한 행이 무엇을 나타내는지 기록하세요. 청구 항목의 세부 수준은 클리닉, 청구 ID, 항목 번호일 수 있습니다. 제공자 차원과의 조인에는 현재 레코드 필터나 유효 날짜 조건이 필요할 수 있습니다. 제공자 ID만으로 조인하면 현재 값뿐 아니라 과거 버전도 일치할 수 있습니다. 구문상 유효한 조인도 의미상 잘못될 수 있습니다.

소스 행, 유니온 행, 일치 행, 불일치 행, 출력 행처럼 유용한 경계에서 개수를 확인하세요. 해당 측정값을 보존해야 하는 작업 전후의 안정적인 측정값 합계를 비교하세요. 일대일 행 보강을 위한 조인이라면 출력 행 수가 늘어나면 안 됩니다. 늘어난다면 중복 키와 정확한 조건을 살펴보세요. 이는 데이터 품질 검증이며 Spark가 보장하는 사항은 아닙니다.

### 비교 표
| 작업 | 행 동작 | 사용 시점 |
|---|---|---|
| `unionByName` | 이름이 같은 열을 맞춰 행을 추가함 | 계약이 정렬된 동등한 피드를 결합할 때 |
| 내부 조인 | 일치하는 쌍을 유지함 | 일치하는 엔터티만 출력에 포함될 때 |
| 왼쪽 조인 | 모든 왼쪽 행을 유지하고 일치하는 오른쪽 값을 추가함 | 왼쪽이 출력 대상을 정의할 때 |
| 세미 조인 | 일치하는 왼쪽 행만 유지함 | 오른쪽이 존재 여부 필터일 때 |
| 안티 조인 | 일치 항목이 없는 왼쪽 행을 유지함 | 누락된 차원 또는 참조 레코드를 찾을 때 |

## 실제 작동 방식
클리닉은 열 순서가 다른 청구 항목을 전달합니다. 각 피드를 같은 이름의 열과 호환되는 유형으로 정규화한 다음 추가합니다. 보강 전에 차원은 승인된 현재 제공자 행 하나만 남도록 필터링합니다. 여기서는 `effective_to`가 null인 것이 현재 행의 합의된 표현입니다. 이 가정을 소스 계약과 대조해 검증하세요.

```python
from pyspark.sql import functions as F

north = (spark.table("billing.bronze.north_claims")
    .select(
        F.col("claim_id").cast("string").alias("claim_id"),
        F.col("line_no").cast("int").alias("line_no"),
        F.col("provider_id").cast("string").alias("provider_id"),
        F.col("amount").cast("decimal(12,2)").alias("amount"),
        F.lit("north").alias("clinic")))
south = (spark.table("billing.bronze.south_claims")
    .select(
        F.col("provider").cast("string").alias("provider_id"),
        F.col("amount_paid").cast("decimal(12,2)").alias("amount"),
        F.col("claim").cast("string").alias("claim_id"),
        F.col("line").cast("int").alias("line_no"),
        F.lit("south").alias("clinic")))
claims = north.unionByName(south)
current_provider = (spark.table("billing.silver.providers")
    .filter(F.col("effective_to").isNull())
    .select("provider_id", "display_name", "network"))
result = (claims.alias("c")
    .join(current_provider.alias("p"), on="provider_id", how="left")
    .select("clinic", "claim_id", "line_no", "provider_id",
            "display_name", "network", "amount"))
```

게시 전에 현재 제공자 ID가 고유한지 확인하세요. `provider_id`로 그룹화한 개수에서 행이 둘 이상인 키가 없어야 합니다. 그런 키가 있으면 중단하고 차원 규칙을 해결하세요. 결정론적 정렬을 지정하지 않으면 Spark가 임의의 행을 유지할 수 있으므로 빠른 해결책으로 `dropDuplicates`를 추가하지 마세요. 소스에 유효 날짜가 있다면 청구 날짜에 맞는 레코드를 선택하거나 합의된 모델에 따라 관리되는 현재 차원을 사용하세요.

엔지니어는 청구를 유효한 제공자와 안티 조인해 일치하지 않는 보고서도 만듭니다. 이 보고서는 해결을 위해 청구 필드를 보존하며, 만들어낸 제공자 이름을 할당하지 않습니다. 별도의 일치 개수와 출력 개수로 왼쪽 조인이 청구 세부 수준을 바꾸었는지 확인합니다. 이러한 검사는 대표 데이터에서 실행하고 프로덕션 작업에서 모니터링해야 합니다.

```python
unmatched = claims.join(current_provider, on="provider_id", how="left_anti")
key_check = (current_provider.groupBy("provider_id")
    .count().filter(F.col("count") > 1))
print("claims", claims.count())
print("enriched", result.count())
print("unmatched", unmatched.count())
print("duplicate dimension keys", key_check.count())
```

코드는 명확성을 위해 `count()`를 사용하지만, 작업을 반복하면 스캔도 반복해서 실행될 수 있습니다. 프로덕션 파이프라인에서는 규모와 비용에 따라 메트릭을 설계하거나 중간 결과를 저장하세요. 캐시, 체크포인트 또는 구체화 여부는 조인의 정확성과는 별개입니다. 검토자가 어떤 데이터를 평가했는지 확인할 수 있도록 검증 로직을 작업 실행에 연결하세요.

선택 사항인 새 속성이 있는 두 번째 피드의 경우 대상 스키마를 의도적으로 정렬하세요. `unionByName`와 누락 열 사용을 활성화하면 누락된 필드가 null로 채워질 수 있지만 출력 계약에서 그 동작을 정의해야 합니다. 새 열이 예상되지 않았다면 모델을 조용히 확장하기보다 피드를 거부하거나 격리하는 편이 안전할 수 있습니다. 스키마 진화는 테이블의 거버넌스 및 소비자 변경 절차를 따라야 합니다.

:::predict 클레임 하나에 세 개의 항목과 두 개의 상태 이벤트가 있습니다. 두 집합을 클레임 식별자로 조인하면 행이 여섯 개가 됩니다. 이 행들을 클레임 항목으로 합산해도 됩니까?
이제 각 항목이 상태 이벤트마다 한 번씩 나타납니다. 적용할 상태를 선택하거나 이벤트를 클레임별 한 행으로 집계한 후 조인합니다. 항목 키와 합계를 원래 세 항목과 비교합니다.
:::

:::warning 일반적인 실수
- **열 순서가 다른 데이터에 위치 기반 유니온 사용.** 두 소스를 프로젝션하고 이름 기준 정렬에 `unionByName`를 사용하세요.
- **유니온이 중복을 제거한다고 기대.** 비즈니스 키와 결정론적 충돌 규칙을 정의하세요.
- **고유하지 않은 차원과 조인.** 보강 전에 오른쪽 키의 카디널리티를 확인하세요.
- **조인 조건을 암묵적으로 둠.** 의도한 키를 명시하고 겹치는 이름을 한정하세요.
- **세부 수준을 확인하기 전에 집계.** 조인 전후에 행 수와 안정적인 합계를 측정하세요.
- **검토 없이 일치하지 않는 행 삭제.** 왼쪽 모집단이 중요하다면 예외 처리 경로에서 보존하세요.
:::

:::exam-lens 시험 핵심
- 유니온을 통한 행 추가와 조인을 통한 행 일치를 구분합니다.
- 원하는 출력 대상에 따라 내부, 왼쪽, 세미 또는 안티 동작을 선택합니다.
- 중복 키와 조인 카디널리티를 조사해 행 증가 원인을 진단합니다.
- 예측 가능한 결과를 위해 스키마를 정렬하고 명시적 조건을 사용합니다.
:::

## 요약
- 관련 피드를 유니온하기 전에 열 이름과 유형을 정규화합니다.
- 유니온은 행을 추가하며 중복 제거를 하지 않습니다.
- 조인 출력 카디널리티는 키의 고유성과 조인 유형에 따라 달라집니다.
- 존재 여부 확인과 불일치 레코드에는 세미 조인과 안티 조인을 사용합니다.
- 게시 전에 세부 수준, 개수, 측정값을 검증합니다.
