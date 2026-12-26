---
id: dbde-l-010
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-1
lang: ko
title: Bronze 레코드를 표준화된 Silver DataFrame으로 정리
summary: 명시적 타입, 필터 및 측정 가능한 예외 처리 경로를 사용하여 Bronze 레코드를 정규화하고 검증합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/basics
  title: PySpark basics
  checked: '2026-12-13'
  expect:
  - perform basic transformations including row and column operations
- url: https://docs.databricks.com/aws/en/data-engineering/batch-vs-streaming
  title: Batch vs. streaming data processing in Databricks
  checked: '2026-12-13'
  expect:
  - Batch and streaming are two data processing semantics
  - typically involves both stateless processing
  - Materialized view flow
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
지역 식품 유통업체가 매장에서 야간 주문 내보내기 파일을 받습니다. Bronze 레코드에는 공백이 덧붙은 식별자, 일관되지 않은 타임스탬프 문자열, 유효하지 않은 수량, 그리고 몇 건의 테스트 트랜잭션이 포함되어 있습니다. 운영팀은 분석가가 신뢰할 수 있도록 타입이 지정되고 검증된 행이 담긴 Silver 테이블을 필요로 합니다. 온콜 엔지니어는 거부된 데이터를 숨기거나 정상 주문의 의미를 바꾸지 않으면서 원본을 정리해야 합니다.
:::

## 알아야 할 내용
### Bronze와 Silver의 역할
Bronze는 보존되는 랜딩 계층입니다. 원본 세부 정보를 보존하며 재처리나 조사에 활용됩니다. Silver는 조인과 다운스트림 비즈니스 규칙에 적합하도록 데이터를 일관되게 만드는 행 및 열 변환을 적용합니다. 깔끔한 Silver 테이블은 이름만 보기 좋게 바꾼 복사본이 아닙니다. 스키마, null 정책, 필터링 규칙 및 허용 값이 명시되어야 합니다. 계보 추적과 문제 해결에 도움이 되는 경우 원본 식별자와 수집 메타데이터를 보존합니다.

Databricks DataFrame은 분산형 테이블 데이터를 나타냅니다. `select`, `withColumn`, `filter` 및 `drop` 같은 변환은 새로운 결과를 정의합니다. 원본 DataFrame을 변경하지 않습니다. Spark는 실행 전에 변환 체인을 최적화할 수 있으며, 결과 쓰기 같은 액션이 작업을 시작합니다. 이 차이를 이해하면 표시 또는 쓰기가 실행될 때까지 빠르게 실행되는 것처럼 보이는 노트북을 진단하는 데 도움이 됩니다.

### 타입과 null 정책을 명확히 정하기
스키마 추론은 탐색에 편리하지만, 프로덕션 변환은 우연히 얻은 샘플에 의존해서는 안 됩니다. `"12"` 같은 문자열 수량은 정수로 캐스팅할 수 있지만, `"twelve"` 같은 값은 정수로 해석할 수 없습니다. 적용되는 동작에 따라 유효하지 않은 입력을 캐스팅하면 null이 생성될 수 있습니다. 유효하지 않은 값을 측정한 다음 거부, 격리 또는 수정 여부를 결정합니다. 모든 null을 조용히 0으로 채우지 마세요. 0은 비즈니스 값인 반면 null은 알 수 없거나 값이 없음을 의미할 수 있습니다.

필터 조건은 개수가 그럴듯해 보이게 하는 것이 아니라 비즈니스 규칙을 표현해야 합니다. 예를 들어 수량이 0보다 큰 주문은 유효할 수 있지만, 다른 원본에서는 음수 수량이 반품을 나타낼 수 있습니다. 데이터 소유자에게 의미를 확인하세요. 여러 불리언 조건에는 괄호를 사용하고 Spark 열 표현식을 사용합니다. Python의 `and`는 Spark 열 조건을 의도대로 결합하지 않습니다. 괄호와 함께 `&` 및 `|`을 사용하세요.

### 변환을 감사 가능하게 유지하기
필요한 열을 명시적으로 선택합니다. 이렇게 하면 개인 정보나 운영 관련 필드가 실수로 전달되는 일을 제한하고 스키마 변경 사항을 검토 과정에서 확인할 수 있습니다. 원본별 이름을 대상 규칙에 맞는 이름으로 바꿉니다. 의미가 문서화된 경우에만 파생 열을 추가합니다. 조사나 수정이 필요한 경우 거부된 레코드를 통제된 격리 경로에 보존합니다. 정책상 유효하지 않은 행을 삭제해도 된다면 개수와 임계값을 공개하여 원본 데이터 품질 저하를 확인할 수 있게 합니다.

Silver 쓰기는 선택한 처리 모델에 따라 반복 실행이 가능해야 합니다. 파이프라인이 대상 테이블을 소유하고 작업이 의도된 경우, 배치 재구성으로 정의된 대상을 교체할 수 있습니다. 증분 처리를 위해서는 신규 레코드와 수정된 레코드를 처리할 명시적 전략이 필요합니다. 이 강의는 정리 변환에 중점을 두며 모든 쓰기를 append로 취급하지 않습니다. 실행 전에 대상 테이블, 카탈로그, 스키마 및 쓰기 모드를 확인하세요.

### 의사 결정 표
| 필요 사항 | 변환 선택 | 검토 질문 |
|---|---|---|
| 원본 필드 이름 정규화 | `withColumnRenamed` 또는 명시적 `select` 별칭 | 다운스트림 소비자가 대상 이름을 사용하나요? |
| 값을 안정적인 타입으로 변환 | `cast` 및 유효하지 않은 값 검사 | 변환에 실패하면 어떻게 처리하나요? |
| 규칙에 따라 레코드 제외 | `filter` 또는 `where` | 조건이 승인되었고 측정 가능한가요? |
| 민감하거나 사용하지 않는 필드 제거 | 명시적 `select` 또는 `drop` | 출력 스키마가 필요한 최소 필드로 구성되었나요? |
| 형식이 잘못된 원본 행 보존 | 별도의 격리 DataFrame | 운영자가 거부된 행을 추적할 수 있나요? |

## 실제 적용 방식
엔지니어는 먼저 관리되는 Bronze 테이블을 읽고 스키마와 샘플 값을 살펴봅니다. 아래 코드는 후보 DataFrame을 생성합니다. trim 및 cast 표현식을 사용한 다음 유효한 행과 검토가 필요한 행을 분리합니다. 이 예에서는 원본 수량이 문자열이며, 이 특정 주문 피드에서는 0 또는 음수 수량이 유효하지 않다고 가정합니다. 이는 문서화된 원본 규칙이며 모든 판매 데이터에 적용되는 보편적 규칙은 아닙니다.

```python
from pyspark.sql import functions as F

bronze = spark.table("ops.bronze.store_orders")
normalized = (bronze
    .select(
        F.trim("store_code").alias("store_id"),
        F.trim("order_id").alias("order_id"),
        F.to_timestamp("ordered_at").alias("ordered_at"),
        F.col("quantity").cast("int").alias("quantity"),
        F.col("unit_price").cast("decimal(12,2)").alias("unit_price"),
        "_rescued_data", "_ingested_at"))
valid = normalized.filter(
    F.col("store_id").isNotNull() &
    (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() &
    F.col("ordered_at").isNotNull() &
    (F.col("quantity") > 0) &
    (F.col("unit_price") >= 0))
rejected = normalized.filter(~(
    F.col("store_id").isNotNull() &
    (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() &
    F.col("ordered_at").isNotNull() &
    (F.col("quantity") > 0) &
    (F.col("unit_price") >= 0)))
```

프로덕션에서는 긴 조건이 불일치하게 바뀔 수 있다면 중복해서 작성하지 마세요. 한 가지 방법은 이름이 지정된 검증 플래그를 한 번 계산한 다음, 그 값을 기준으로 분리하는 것입니다. 조건에서 null이 어떻게 처리되는지 확인하세요. SQL에서 null과 비교한 결과는 true가 아니라 알 수 없음입니다. 따라서 허용 조건에는 필수 필드에 대한 명시적 non-null 검사가 필요합니다. 원본 개수와 유효 및 거부 개수를 비교하고, 쓰기 전에 예상치 못한 변화를 조사합니다.

```python
checked = normalized.withColumn(
    "is_valid",
    F.col("store_id").isNotNull() & (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() & F.col("ordered_at").isNotNull() &
    F.col("quantity").isNotNull() & (F.col("quantity") > 0) &
    F.col("unit_price").isNotNull() & (F.col("unit_price") >= 0))
valid = checked.filter("is_valid").drop("is_valid")
rejected = checked.filter("NOT is_valid").drop("is_valid")
```

팀은 각 실행에 대해 원본, 유효 및 거부 행의 개수를 기록합니다. 노트북 출력에 민감한 정보를 노출하지 않으면서 거부된 레코드를 샘플링합니다. 캐스팅 실패가 갑자기 늘어나면 잘못된 비즈니스 활동이 아니라 업스트림 형식 변경을 나타낼 수 있습니다. 운영자는 게시 단계를 일시 중지하고 원본 소유자에게 연락합니다. 스키마와 예외 정책을 파악한 후에만 작업에서 Silver 출력을 씁니다.

의도적인 전체 새로 고침의 경우 파이프라인 소유자는 대상 테이블과 런타임에 적합한 통제된 덮어쓰기 전략을 사용할 수 있습니다. 지속적인 업데이트에는 원본 변경 의미에 따라 merge 또는 append 패턴을 선택합니다. 테이블 소유권과 다운스트림의 기대를 이해하지 않은 채 실패한 작업을 통과시키려고 쓰기 모드를 바꾸지 마세요. 변환 노트북은 테이블 계약, 품질 지표 및 작업 구성을 함께 검토해야 합니다.

:::predict Silver 변환에서 잘못된 금액을 null로 바꿉니다. 최종 일일 합계는 여전히 그럴듯해 보입니다. 변환 때문에 보고서 금액이 빠졌는지 보여 줄 증거는 무엇입니까?
소스 행 식별자와 원시 금액을 파싱 결과와 함께 보존합니다. 모든 입력 행을 승인 및 거부된 행과 조정한 다음 유효한 부분집합의 금액을 비교합니다. null 값은 쿼리 실패 없이 합계에서 빠질 수 있습니다. 예를 들어 예상치 못한 통화 구분 기호가 한 공급업체 전체에 영향을 주어도 다른 공급업체 데이터에는 문제가 없을 수 있습니다. 소스와 형식별로 실패를 묶습니다. 수정 적용 전에 담당자에게 의도한 소수점 표기 규칙을 확인합니다. 영향을 받은 키를 재처리하고 승인 데이터에 각 키가 한 번씩만 나타나는지 검증합니다.
:::

```oca-lab
{
  "id": "dbde-010-review",
  "type": "branch",
  "title": "금액 변환 해결",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "한 공급업체가 파서가 소수점으로 예상하는 위치에 쉼표를 보냅니다. 엔지니어는 무엇을 보존해야 합니까?",
      "choices": [
        {
          "label": "거부 집합에 원래 값과 공급업체 키를 보존한다.",
          "verdict": "best",
          "outcome": "수정 사항을 소스까지 추적할 수 있습니다.",
          "explain": "구분 기호의 의미는 형식에 따라 다를 수 있습니다.",
          "next": "second"
        },
        {
          "label": "변환 실패를 모두 영으로 바꾼다.",
          "verdict": "avoid",
          "outcome": "보고서에 만들어 낸 금액이 기록됩니다.",
          "explain": "파싱 실패가 잔액이 영임을 뜻하지는 않습니다."
        }
      ]
    },
    "second": {
      "prompt": "공급업체가 형식을 확인했습니다. 수정은 어떻게 검증해야 합니까?",
      "choices": [
        {
          "label": "범위를 제한해 재처리한 뒤 알려진 금액과 행 ID를 조정한다.",
          "verdict": "best",
          "outcome": "금액의 정확성과 중복 쓰기 여부를 함께 확인합니다.",
          "explain": "재시도는 값을 수정하면서 행을 중복할 수도 있습니다."
        },
        {
          "label": "필드에 null이 없는지만 확인한다.",
          "verdict": "avoid",
          "outcome": "금액이 틀려도 통과할 수 있습니다.",
          "explain": "완전성만으로 숫자의 정확성이 입증되지는 않습니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **실패를 측정하지 않고 캐스팅하기.** 변환 후 null 결과 개수를 세고 검토를 위해 거부된 원본 데이터를 보존합니다.
- **편리한 상수로 null 채우기.** 비즈니스 의미가 뒷받침되는 경우에만 기본값을 사용합니다.
- **가정에 따라 레코드 필터링하기.** 반품, 취소 및 수정의 의미를 데이터 소유자에게 확인합니다.
- **Spark 열 사이에 `and` 사용하기.** 괄호로 묶은 열 표현식을 `&` 또는 `|`로 결합합니다.
- **모든 원본 열 선택하기.** Silver 계약을 정의하고 소비자에게 필요한 필드만 유지합니다.
- **개수를 확인하기 전에 쓰기.** 게시 전에 입력, 허용 및 거부 개수를 비교합니다.
:::

:::exam-lens 시험 핵심 내용
- 필터, 열 표현식, 캐스팅 및 프로젝션을 통해 표준화된 DataFrame을 만드는 방법을 설명합니다.
- 결과가 필요한 액션이 실행될 때 변환이 평가된다는 점을 파악합니다.
- 형식이 잘못된 값과 null에 대한 명시적 처리 방식을 선택합니다.
- 원본 보존과 선별된 Silver 출력의 차이를 유지합니다.
:::

## 요약
- Bronze를 추적 가능한 원본으로 사용하고 Silver 계약을 명시적으로 정의합니다.
- 알려진 유효하지 않은 값 처리 정책에 따라 필드를 캐스팅하고 정규화합니다.
- 허용된 행과 거부된 행을 확인할 수 있게 유지합니다.
- DataFrame 변환을 사용하여 레코드를 선택, 파생 및 필터링합니다.
- 선별된 데이터를 쓰기 전에 개수와 대상의 의미를 확인합니다.
