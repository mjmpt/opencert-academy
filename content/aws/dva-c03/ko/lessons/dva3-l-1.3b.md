---
id: dva3-l-1.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: ko
title: DynamoDB 인덱스, Query와 Scan의 차이, 읽기 일관성
summary: 글로벌 및 로컬 보조 인덱스, 프로젝션, Query와 Scan의 동작, 페이지네이션과 필터, 강한 일관성과 최종 일관성 읽기를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html
  title: Global secondary indexes
  checked: 2026-12-13
  expect:
  - global secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/LSI.html
  title: Local secondary indexes
  checked: 2026-12-13
  expect:
  - local secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.html
  title: Querying tables in DynamoDB
  checked: 2026-12-13
  expect:
  - query
  - key condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Scan.html
  title: Scanning tables in DynamoDB
  checked: 2026-12-13
  expect:
  - scan
  - filter
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.ReadConsistency.html
  title: DynamoDB read consistency
  checked: 2026-12-13
  expect:
  - strongly consistent
  - eventually consistent
---

:::brief 느린 관리자 조회가 비용이 큰 DynamoDB Scan에 의존합니다
지난 레슨의 주문 테이블은 `customerId`와 `orderKey`를 키로 씁니다. 이제 창고 팀은 "상태가 `OPEN`인 모든 주문을 가장 오래된 순서로"를 원하고, 고객 서비스 팀은 "이 고객의 주문을 금액순으로 정렬"해 달라고 합니다. 한 개발자는 필터를 건 야간 `Scan`을 제안합니다. 이 테이블에는 항목이 8천만 개 있으므로, 그 스캔은 모든 항목을 읽고, 비용이 엄청나며, 느립니다. 이 레슨에서는 보조 인덱스와 `Query`를 사용하고, 필터가 스캔을 저렴하게 만들지 않는 이유를 설명합니다. 또한 사용자가 주소를 바꾼 뒤 잠시 이전 주소가 보인다는 버그 보고도 해결합니다.
:::

## LSI, GSI, Query 대 Scan, 읽기 일관성 비교하기

### Query와 Scan

- **`Query`**는 **파티션 키 값**(등호 조건이 필요합니다)으로 항목을 찾고, 선택적으로 정렬 키 조건(`=`, `<`, `>`, `between`, `begins_with`)을 적용합니다. 해당 파티션의 일치하는 범위만 읽으므로, 비용은 반환되는 데이터량을 따릅니다. 결과는 정렬 키 순서로 나오며, 기본은 오름차순이고 `ScanIndexForward=false`로 내림차순을 받을 수 있습니다.
- **`Scan`**은 테이블이나 인덱스의 **모든 항목**을 읽은 뒤 선택적으로 필터링합니다. 읽는 방법 중 가장 비쌉니다. 작은 테이블, 일회성 작업, 내보내기에는 쓸 수 있습니다. **병렬 스캔**(`Segment`와 `TotalSegments`)은 작업을 여러 워커에 나눕니다.

**필터 식**(`Query`나 `Scan`에서)은 항목을 **읽은 뒤에** 적용됩니다. 읽은 모든 항목의 읽기 용량은 여전히 소비됩니다. 필터는 돌려보내는 양만 줄일 뿐입니다. 필터는 좋은 키를 대신할 수 없습니다.

두 작업 모두 한 번의 호출에서 최대 **1MB**의 데이터를 반환합니다. 한도에 도달하면 응답에 `LastEvaluatedKey`가 들어 있습니다. 다음 호출에서 이 값을 `ExclusiveStartKey`로 넘겨야 이어서 읽을 수 있습니다. 이 값을 무시하는 루프는 불완전한 데이터를 반환합니다. `Limit`은 전체가 아니라 페이지마다 평가하는 항목 수를 제한합니다. `ProjectionExpression`은 요청한 속성만 반환하므로 대역폭은 아끼지만, 읽기 용량은 아끼지 못합니다.

### 글로벌 보조 인덱스(GSI)

**GSI**는 기본 테이블과 **다른 파티션 키와 선택적인 정렬 키**를 가진 인덱스입니다. 다른 속성으로도 쿼리할 수 있게 해 줍니다. 기억해야 할 사실은 다음과 같습니다.

- GSI는 자체 키 스키마와 **자체 프로비저닝 처리량**(프로비저닝 모드에서)을 가지며, 언제든지 추가하거나 삭제할 수 있습니다.
- 테이블은 기본적으로 최대 **20**개의 GSI를 가질 수 있습니다.
- GSI 읽기는 **최종 일관성만** 제공합니다. GSI에서는 강한 일관성을 요청할 수 없습니다.
- 기본 테이블에 대한 쓰기는 비동기로 GSI에 복사됩니다. GSI가 따라가지 못하면(쓰기 용량이 부족하면) 기본 테이블의 쓰기를 **스로틀링**합니다. GSI의 쓰기 용량은 신중하게 정하십시오.
- GSI 키는 고유할 필요가 없습니다.
- **희소 인덱스**: 인덱스 키 속성을 가진 항목만 인덱스에 나타납니다. "열린" 주문에만 속성을 넣고 주문이 마감되면 속성을 제거하면, 열린 주문만 담긴 작은 인덱스가 만들어집니다. 이것이 창고 팀의 질문에 대한 답입니다.

### 로컬 보조 인덱스(LSI)

**LSI**는 테이블과 **같은 파티션 키**를 쓰지만 **다른 정렬 키**를 가집니다. 사실은 다음과 같습니다.

- **테이블을 만들 때** 함께 만들어야 합니다. 나중에 추가할 수 없습니다.
- 테이블은 최대 **5**개의 LSI를 가질 수 있습니다.
- 기본 테이블과 처리량을 공유합니다.
- **강한 일관성** 읽기를 지원합니다.
- 항목 컬렉션(파티션 키 값 하나를 가진 모든 항목)의 크기를 10GB로 제한합니다.

파티션 키 하나 안에서 다른 정렬 순서가 필요하고 강한 일관성도 필요하며, 이를 설계 시점에 알고 있었다면 LSI를 쓰십시오. 그렇지 않다면 GSI가 더 유연합니다.

### 프로젝션

각 인덱스마다 어떤 속성을 복사해 넣을지 정합니다.

| 프로젝션 | 복사하는 항목 | 트레이드오프 |
|---|---|---|
| `KEYS_ONLY` | 인덱스와 테이블의 키 | 가장 작고 저렴하지만, 다른 속성이 필요하면 `GetItem`을 한 번 더 호출해야 합니다 |
| `INCLUDE` | 키와 지정한 속성 | 중간 |
| `ALL` | 모든 속성 | 가장 크고, 읽기가 가장 빠르지만, 저장 공간과 쓰기 용량 비용이 더 듭니다 |

쿼리가 프로젝션되지 않은 속성을 요청하면, LSI는 테이블에서 해당 속성을 가져옵니다(추가 비용이 듭니다). 반면 GSI는 그렇게 할 수 없으므로 프로젝션된 속성만 반환합니다.

### 읽기 일관성

DynamoDB는 여러 가용 영역에 데이터를 저장합니다. 쓰기 직후의 읽기는 다음 중 하나가 될 수 있습니다.

- **최종 일관성**(기본값): 쓰기 직후에는 약간 오래된 데이터를 반환할 수 있습니다. 읽기 용량의 절반을 쓰며, 가용성이 가장 좋습니다.
- **강한 일관성**(`ConsistentRead=true`): 최신의 커밋된 쓰기를 반환합니다. 최종 일관성 읽기의 두 배 용량을 쓰며, 지연 시간이 더 길 수 있습니다. GSI나 리전 간 읽기를 하는 글로벌 테이블에서는 사용할 수 없습니다.
- **트랜잭션** 읽기는 `TransactGetItems`를 사용하며, 강한 일관성 읽기의 두 배 비용이 듭니다.

버그 보고의 경우를 보겠습니다. 사용자가 주소를 바꿨고, 그다음 읽기가 최종 일관성으로 실행되어 아직 따라잡지 못한 복제본에 닿았습니다. 그 한 번의 읽기를 강한 일관성으로 바꾸거나, 쓰기 응답(`ReturnValues`)에서 값을 읽으면 됩니다.

**요청 경로에서 `Scan` 사용하기.** 규모가 커지지 않습니다. 인덱스를 추가하십시오.

## 강력한 일관성 대 최종적 일관성 읽기 선택하기

희소 GSI를 열린 주문용으로 추가합니다. `openSince`는 열린 주문에만 들어 있습니다.

```bash
aws dynamodb update-table --table-name Orders \
  --attribute-definitions AttributeName=warehouseId,AttributeType=S \
                          AttributeName=openSince,AttributeType=S \
  --global-secondary-index-updates '[{
    "Create": {
      "IndexName": "open-by-warehouse",
      "KeySchema": [
        {"AttributeName":"warehouseId","KeyType":"HASH"},
        {"AttributeName":"openSince","KeyType":"RANGE"}],
      "Projection": {"ProjectionType":"INCLUDE","NonKeyAttributes":["total","customerId"]}
    }
  }]'
```

(프로비저닝 용량 모드의 테이블에서는 새 인덱스에 대한 `ProvisionedThroughput`도 함께 전달합니다.) 가장 오래된 주문부터 쿼리하되, 모든 결과를 페이지 단위로 읽습니다.

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")
items, start = [], None
while True:
    kwargs = dict(
        IndexName="open-by-warehouse",
        KeyConditionExpression=Key("warehouseId").eq("W7"),
        ScanIndexForward=True,                 # ascending by openSince
    )
    if start:
        kwargs["ExclusiveStartKey"] = start
    resp = t.query(**kwargs)
    items += resp["Items"]
    start = resp.get("LastEvaluatedKey")
    if not start:
        break
```

주문이 출고되면 `REMOVE openSince`로 항목에서 `openSince`를 제거합니다. 그러면 항목이 인덱스에서 사라집니다. 인덱스는 작게 유지되고, 쿼리는 저렴하며, 스캔은 필요하지 않습니다.

기본 테이블에서 항목 하나를 강한 일관성으로 읽는 예는 다음과 같습니다.

```python
t.get_item(Key={"customerId": "42", "orderKey": "2026-11-23#9017"}, ConsistentRead=True)
```

같은 호출에 `IndexName`을 지정하고 GSI에서 `ConsistentRead=True`를 주면 검증 오류로 실패합니다.

비용을 비교하려면 스캔 필터 예를 보십시오.

```python
t.scan(FilterExpression="#s = :o",
       ExpressionAttributeNames={"#s": "status"},
       ExpressionAttributeValues={":o": "OPEN"})
```

이 호출은 전체 테이블을 읽습니다(페이지당 최대 1MB, 여러 페이지). 열린 주문만 반환되더라도, 읽은 모든 항목에 대해 용량이 청구됩니다.

:::predict DynamoDB GSI(Global Secondary Index) 쿼리에서 강력한 일관성 읽기를 요청할 수 있습니까?
아니요. 기본 테이블에서 비동기로 복제되므로 GSI는 최종적 일관성 읽기만 지원합니다.
:::

:::warning 지연에 민감한 요청 경로에 Scan 넣지 않기
- **키로 해결하지 않고 필터로 해결하기.** 필터 식은 소비되는 용량을 줄이지 않습니다.
- **`LastEvaluatedKey`를 무시하기.** 첫 1MB만 받고 그것이 전부라고 생각하게 됩니다.
- **GSI에서 강한 일관성을 기대하기.** GSI에서는 사용할 수 없습니다. 기본 테이블을 읽거나, 오래된 데이터를 감수하십시오.
- **GSI 용량을 부족하게 설정하기.** GSI의 스로틀링은 기본 테이블 쓰기를 느리게 합니다. 온디맨드 모드를 쓰거나 적절히 프로비저닝하십시오.
- **나중에 LSI를 추가할 계획을 세우기.** LSI는 테이블 생성 시점에 있어야 합니다.
- **어디에서나 `ALL`로 프로젝션하기.** 저장 공간과 쓰기 비용이 몇 배로 늘어납니다. 쿼리에 필요한 속성만 프로젝션하십시오.
:::

:::exam-lens GSI가 최종적 일관성만 지원하는 이유 파악하기
- 요구 사항(새 파티션 키, 같은 파티션 키, 강한 일관성, 나중에 생성)에 따라 GSI 또는 LSI를 고를 수 있어야 합니다.
- `Query`와 `Scan`을 구분하고, 필터가 실제로 무엇을 절약하는지 설명하며, `LastEvaluatedKey`로 페이지를 넘길 수 있어야 합니다.
- 쿼리를 최소 비용으로 만족시키는 프로젝션 타입을 고를 수 있어야 합니다.
- 최종 일관성 또는 강한 일관성 읽기를 고르고, 그에 따른 용량 영향을 설명할 수 있어야 합니다.
- 희소 인덱스와 쓰기에 대한 GSI 역압(back-pressure)을 알아볼 수 있어야 합니다.

핵심 요약:

- `Query`는 파티션 키를 사용합니다. `Scan`은 모든 것을 읽습니다. 필터는 읽은 뒤에 적용됩니다.
- 호출 한 번에 페이지당 최대 1MB를 반환합니다. 이어 읽으려면 `LastEvaluatedKey`를 사용하십시오.
- GSI: 다른 키, 언제든 생성 가능, 최대 20개, 최종 일관성만 제공, 자체 용량을 가집니다.
- LSI: 같은 파티션 키, 다른 정렬 키, 테이블 생성 시에만 만들 수 있고, 최대 5개, 강한 읽기를 허용합니다.
- 최종 일관성 읽기의 비용은 강한 일관성 읽기의 절반입니다.
:::
