---
id: dva3-l-1.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-1.1
lang: ko
title: 'Amazon DynamoDB 데이터 모델링: 키, 파티션, 항목 작업'
summary: 테이블, 항목과 속성, 파티션 키와 정렬 키, 카디널리티가 높은 키 설계, 핵심 항목 작업, 조건부 쓰기, 배치 한도를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html
  title: DynamoDB core components
  checked: 2026-12-13
  expect:
  - partition key
  - sort key
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html
  title: Best practices for designing and using partition keys effectively
  checked: 2026-12-13
  expect:
  - partition key
  - uniform
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
  title: Working with items and attributes
  checked: 2026-12-13
  expect:
  - getitem
  - putitem
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
  title: Condition expressions
  checked: 2026-12-13
  expect:
  - condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - batchgetitem
  - batchwriteitem
---

:::brief 잘못된 파티션 키 설계가 단일 항목 그룹에 읽기를 집중시켰습니다
한 이커머스 팀이 주문 데이터를 관계형 데이터베이스에서 Amazon DynamoDB로 옮기고 있습니다. 첫 설계에서는 "열린 주문을 항상 조회한다"는 이유로 `status`를 파티션 키로 썼습니다. 부하 테스트 결과, 테이블 용량은 충분한데도 예상 트래픽의 일부만 들어와도 스로틀링이 발생했습니다. 원인은 용량이 아니라 설계입니다. 열린 주문이 모두 같은 키 값 아래에 몰려 있었던 것입니다. 이 레슨에서는 DynamoDB가 데이터를 저장하는 방식과, 트래픽이 고르게 분산되도록 키를 고르는 방법을 배웁니다.
:::

## DynamoDB 파티션 키, 정렬 키, 항목 작업 모델링하기

### 테이블, 항목, 속성

DynamoDB는 완전 관리형 NoSQL 키-값 및 문서 데이터베이스입니다. **테이블**에는 **항목**(행)이 들어 있고, 항목은 **속성**(필드)의 집합입니다. 키를 제외하면 스키마는 유연합니다. 항목마다 서로 다른 속성을 가질 수 있습니다. 속성 값은 스칼라(문자열, 숫자, 바이너리, 불리언, null), 문서(맵, 리스트), 또는 집합입니다. 속성 이름과 값을 포함한 항목 하나의 최대 크기는 400KB입니다.

### 기본 키

모든 테이블에는 각 항목을 고유하게 식별하는 **기본 키**가 필요합니다. 기본 키에는 두 종류가 있습니다.

- **단순 기본 키**: **파티션 키**만 있습니다. DynamoDB는 이 값을 해시하여 항목이 저장될 물리적 파티션을 고릅니다.
- **복합 기본 키**: **파티션 키와 정렬 키**를 함께 씁니다. 같은 파티션 키를 가진 항목은 함께 저장되며, 정렬 키 순서로 정렬됩니다. 두 값의 조합은 고유해야 합니다.

키 속성은 문자열, 숫자, 바이너리 타입의 스칼라여야 합니다.

### 파티션 키 설계가 중요한 이유

DynamoDB는 파티션 키의 해시값으로 데이터와 트래픽을 여러 파티션에 나눕니다. 처리량은 저절로 고르게 나뉘지 않습니다. 요청이 서로 다른 많은 파티션 키 값에 분산되어야만 균형이 맞습니다. **카디널리티가 높은** 파티션 키(서로 다른 값이 많고, 거의 같은 빈도로 사용되는 키)는 접근을 고르게 만듭니다. **카디널리티가 낮은** 키나 소수의 "핫" 값은 읽기와 쓰기를 한 파티션에 몰아넣습니다. 그 파티션은 스로틀링되는 반면 나머지 파티션은 놀게 됩니다. 문서에서는 고유 값이 많은 파티션 키를 고르고, 키를 균일하게 요청하라고 권장합니다.

좋은 파티션 키의 예는 `customerId`, `orderId`, `deviceId`, `userId`입니다. 나쁜 예는 `status`, 모두가 오늘 날짜에 쓰는 `date`, 한 나라가 대부분을 차지하는 경우의 `country`, 그리고 상수 값입니다.

핫한 값으로 키를 만들어야 한다면(예: 오늘 날짜), **쓰기 샤딩**을 사용하십시오. 무작위 또는 계산된 접미사(`2026-11-23#7`)를 붙여 쓰기를 N개의 논리 키에 나누고, 읽을 때는 N개 키를 모두 읽어 병합합니다.

### 접근 패턴을 기준으로 설계하기

관계형 데이터베이스와 달리, 테이블은 **앞으로 던질 질문을 기준으로** 설계합니다. 먼저 접근 패턴을 나열하고("ID로 주문 가져오기", "고객의 주문을 최신순으로 나열하기", "주문의 항목 가져오기"), 각 패턴을 스캔 없이 `GetItem`이나 `Query`로 답할 수 있도록 키와 인덱스를 고릅니다. 일반적인 방법은 범용 `PK`와 `SK`를 쓰는 복합 키입니다.

| PK | SK | 속성 |
|---|---|---|
| `CUSTOMER#42` | `PROFILE` | 이름, 이메일 |
| `CUSTOMER#42` | `ORDER#2026-11-20#9001` | 합계, 상태 |
| `CUSTOMER#42` | `ORDER#2026-11-23#9017` | 합계, 상태 |
| `ORDER#9017` | `ITEM#1` | sku, 수량 |

`PK = CUSTOMER#42`와 `begins_with(SK, "ORDER#")` 조건으로 한 번 `Query`하면 이 고객의 주문이 날짜순으로 정렬되어 나옵니다. 여러 엔터티 타입을 한 테이블에 둘 수도 있고(단일 테이블 방식), 접근 패턴이 단순하면 엔터티마다 테이블을 따로 둘 수도 있습니다. 시험은 특정 스타일을 외우는 것이 아니라, 접근 패턴에서 키를 도출하는 추론 능력을 묻습니다.

### 핵심 항목 작업

| 작업 | 기능 | 용량 참고 |
|---|---|---|
| `PutItem` | 항목을 만들거나 통째로 교체합니다 | 쓰기는 1KB 단위로 올림 계산됩니다 |
| `GetItem` | 전체 기본 키로 항목 하나를 읽습니다 | 읽기는 4KB 단위로 올림 계산됩니다 |
| `UpdateItem` | 일부 속성을 바꾸거나, 항목이 없으면 만듭니다 | 변경 전과 후 중 더 큰 크기를 사용합니다 |
| `DeleteItem` | 항목을 삭제합니다 | 삭제된 항목의 크기를 기준으로 합니다 |
| `BatchGetItem` | 한 개 이상의 테이블에서 최대 100개 항목을 읽습니다 | 항목마다 따로 계산됩니다 |
| `BatchWriteItem` | 최대 25개의 `PutRequest` 또는 `DeleteRequest` 항목을 씁니다(업데이트는 불가) | 원자적이지 않으며, `UnprocessedItems`를 반환할 수 있습니다 |
| `Query` | 하나의 파티션 키와 선택적인 정렬 키 조건에 맞는 항목을 읽습니다 | 일치하는 파티션만 읽습니다 |
| `Scan` | 테이블 전체를 읽습니다 | 비용이 많이 들므로 큰 테이블에서는 피하십시오 |

`UpdateItem`은 **업데이트 식**을 지원합니다. 원자적 카운터(`SET views = views + :one`)와 리스트 추가도 가능하므로, 값을 먼저 읽지 않고도 바꿀 수 있습니다.

### 조건부 쓰기와 낙관적 잠금

**조건 식**은 조건이 참일 때만 쓰기가 성공하도록 합니다. 조건이 실패하면 DynamoDB는 `ConditionalCheckFailedException`을 반환하며, 그래도 쓰기 용량은 소비됩니다. 일반적인 용도는 다음과 같습니다. `attribute_not_exists(PK)`는 항목이 새 것일 때만 삽입하며, 멱등성도 제공합니다. **버전 속성**은 **낙관적 잠금**에 씁니다. `ConditionExpression: version = :expected`와 함께 `SET version = :new`를 실행합니다. 다른 쓰기자가 먼저 바꿨다면 조건이 실패하므로, 다시 읽고 재시도합니다. 같은 레코드를 두 사람이 편집할 때 말없이 서로를 덮어쓰는 일이 없어집니다.

### 직렬화

저수준 API에서 값에는 타입 기술자가 붙습니다(`{"N": "5"}`, `{"S": "abc"}`). SDK의 문서 인터페이스와 리소스 인터페이스(boto3 `resource`, JavaScript `DynamoDBDocumentClient`, Java 향상 클라이언트)는 네이티브 타입을 대신 변환해 줍니다. 숫자는 정밀도를 유지하려고 문자열로 전송되며, Python의 boto3는 `Decimal`을 반환합니다. 그래서 변환하기 전에는 결과에 `json.dumps`를 호출하면 실패합니다. 객체를 저장하려면 맵으로 직렬화하거나, 안에서 조회할 일이 없다면 JSON 문자열이나 압축된 바이너리 덩어리로 속성 하나에 담습니다.

**항목 크기 무시하기.** 400KB를 넘는 항목은 거부됩니다. 큰 데이터는 S3에 저장하고, DynamoDB에는 포인터만 두십시오.

## 액세스 패턴 기반 키로 균등 분산 설계하기

주문 테이블을 고쳐 보겠습니다. 접근 패턴은 "주문 하나 가져오기", "고객의 주문을 최신순으로 나열하기", "창고의 열린 주문 나열하기"입니다.

```bash
aws dynamodb create-table \
  --table-name Orders \
  --attribute-definitions AttributeName=customerId,AttributeType=S \
                          AttributeName=orderKey,AttributeType=S \
  --key-schema AttributeName=customerId,KeyType=HASH \
               AttributeName=orderKey,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
```

SDK로 쓰고 읽는 예는 다음과 같습니다.

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")

# insert only if it does not exist yet (idempotent create)
t.put_item(
    Item={"customerId": "42", "orderKey": "2026-11-23#9017",
          "total": 1999, "status": "OPEN", "version": 1},
    ConditionExpression="attribute_not_exists(customerId)",
)

# newest orders first for one customer
resp = t.query(
    KeyConditionExpression=Key("customerId").eq("42") & Key("orderKey").begins_with("2026-"),
    ScanIndexForward=False,
    Limit=20,
)

# optimistic locking: change status only if the version is still 1
t.update_item(
    Key={"customerId": "42", "orderKey": "2026-11-23#9017"},
    UpdateExpression="SET #s = :s, version = version + :one",
    ConditionExpression="version = :v",
    ExpressionAttributeNames={"#s": "status"},      # status is a reserved word
    ExpressionAttributeValues={":s": "SHIPPED", ":v": 1, ":one": 1},
)
```

`ExpressionAttributeNames`에 주목하십시오. DynamoDB에는 예약어(`status`, `name`, `size` 등 훨씬 많습니다)가 있으며, 이 단어들은 `#`으로 시작하는 자리표시자로 바꿔야 합니다. 그렇지 않으면 호출이 검증 오류로 실패합니다.

이제 `customerId`가 파티션 키입니다. 모든 고객의 주문이 여러 파티션에 흩어집니다. "창고의 열린 주문 나열하기"에는 다른 키가 필요합니다. 다음 레슨에서는 `status`를 기본 테이블의 파티션 키에 넣는 대신 **글로벌 보조 인덱스**로 이 문제를 해결합니다.

:::predict 테이블을 만들기 전에 실제 쿼리 패턴에서 DynamoDB 키를 도출해야 하는 이유는 무엇입니까?
DynamoDB는 기본 키와 보조 인덱스만 인덱싱하므로 액세스 패턴에 맞추면 비용이 큰 전체 테이블 Scan을 피할 수 있습니다.
:::

:::warning status 같은 낮은 카디널리티 값을 파티션 키로 선택하지 않기
- **카디널리티가 낮은 파티션 키**(`status`, `type`, 날짜). 핫 파티션이 생기고, 전체 부하가 낮은데도 스로틀링이 발생합니다.
- **SQL처럼 설계하고 스캔하기.** 접근 패턴에 `Scan`이 필요하다면 키를 바꾸거나 인덱스를 추가하십시오.
- **식에서 예약어 쓰기.** `ExpressionAttributeNames`를 사용하십시오.
- **`BatchWriteItem`이 원자적이지 않다는 사실을 잊기.** `UnprocessedItems`는 백오프를 두고 재시도하십시오.
- **업데이트하려고 `PutItem`을 쓰기.** 항목 전체를 교체하므로 다른 속성이 모두 지워집니다.
- **부동 소수점과 `Decimal`.** DynamoDB의 숫자는 십진수입니다. JSON으로 내보낼 때는 변환하고, 돈에는 이진 부동 소수점을 쓰지 마십시오(센트 단위 정수로 저장합니다).
:::

:::exam-lens GetItem, PutItem, UpdateItem, ConditionExpression 구분하기
- 접근 패턴 목록에서 파티션 키와 정렬 키를 고르고, 핫 키 설계를 알아볼 수 있어야 합니다.
- 기본 키의 종류와 항목 크기 한도를 알고 있어야 합니다.
- 멱등성과 낙관적 잠금을 위해 조건부 쓰기를 쓰고, `ConditionalCheckFailedException`을 알아볼 수 있어야 합니다.
- 올바른 작업을 고를 수 있어야 합니다. 전체 키에는 `GetItem`, 파티션 하나에는 `Query`, 배치에는 `BatchGetItem`과 `BatchWriteItem`을 씁니다.
- SDK 문서 인터페이스의 직렬화와 예약어를 이해하고 있어야 합니다.

핵심 요약:

- DynamoDB 테이블에는 기본 키가 필요합니다. 파티션 키만 쓰거나, 파티션 키와 정렬 키를 함께 씁니다.
- 처리량은 요청이 많은 파티션 키 값에 분산될 때만 균형을 이룹니다. 카디널리티가 높은 키를 고르십시오.
- 접근 패턴을 기준으로 설계하십시오. 파티션에는 `Scan`이 아니라 `Query`를 사용합니다.
- 조건 식은 멱등적인 삽입과 낙관적 잠금을 가능하게 합니다.
- 배치 호출은 원자적이지 않으며, 처리되지 않은 항목을 반환할 수 있습니다.
:::
