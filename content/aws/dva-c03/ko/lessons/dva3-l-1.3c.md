---
id: dva3-l-1.3c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: ko
title: DynamoDB 용량, TTL, 스트림, 트랜잭션
summary: 프로비저닝 용량과 온디맨드 용량, 읽기 및 쓰기 용량 단위 계산, 스로틀링, 수명 시간(TTL), DynamoDB Streams, 트랜잭션을 다룹니다.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
  title: DynamoDB capacity modes
  checked: 2026-12-13
  expect:
  - on-demand
  - provisioned
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - strongly consistent read request of an item up to 4 kb
  - transactional
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
  title: Using time to live (TTL) in DynamoDB
  checked: 2026-12-13
  expect:
  - time to live
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html
  title: Change data capture with DynamoDB Streams
  checked: 2026-12-13
  expect:
  - stream
  - 24 hours
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html
  title: Working with transactions in DynamoDB
  checked: 2026-12-13
  expect:
  - transactwriteitems
---

:::brief 플래시 세일이 DynamoDB ProvisionedThroughputExceededException을 유발했습니다
재무 팀이 플래시 세일 사이트를 출시하려고 합니다. DynamoDB 테이블은 며칠 동안 거의 트래픽이 없다가, 10분 동안 초당 쓰기 20,000건이 몰릴 것입니다. 세션은 30분 뒤 자동으로 만료되어야 하고, 감사 서비스는 테이블의 모든 변경 사항을 거의 실시간으로 받아야 하며, 송금은 한 계좌에서 차감하고 다른 계좌에 입금하거나, 아무 일도 일어나지 않아야 합니다. 용량 모드를 고르고, TTL, 스트림, 트랜잭션을 올바르게 사용해야 합니다.
:::

## DynamoDB 용량 모드, TTL, 스트림, 트랜잭션 관리하기

### 용량 모드

| | 온디맨드 | 프로비저닝 |
|---|---|---|
| 지정하는 값 | 없음 | 초당 읽기 용량 단위(RCU)와 쓰기 용량 단위(WCU) |
| 확장 | 테이블 한도까지 트래픽을 즉시 수용합니다 | 수동 또는 Application Auto Scaling |
| 요금 | 요청마다(읽기 및 쓰기 요청 단위) | 설정한 용량에 대해 시간당 |
| 적합한 경우 | 예측할 수 없거나 급증하는 트래픽, 새 테이블 | 일정하고 예측 가능한 트래픽, 예약 용량으로 가장 낮은 비용 |

테이블의 모드는 바꿀 수 있습니다(바꾸는 빈도에는 제한이 있습니다). 테이블 기본 할당량은 테이블당 초당 읽기 40,000 단위, 쓰기 40,000 단위이며, 상향 요청할 수 있습니다.

### 용량 단위 계산(시험에서 중요합니다)

읽기와 쓰기 문서에 따르면 다음과 같습니다.

- **1 RCU** = 최대 **4KB**인 항목을 초당 한 번 강한 일관성으로 읽는 것. 또는 최대 4KB 항목을 초당 최종 일관성 읽기 두 번. 또는 트랜잭션 읽기의 **절반**(트랜잭션 읽기는 4KB당 2 RCU입니다).
- **1 WCU** = 최대 **1KB**인 항목을 초당 한 번 쓰는 것. 트랜잭션 쓰기는 1KB당 2 WCU입니다.
- 항목 크기는 **올림**합니다. 읽기는 다음 4KB 단위로, 쓰기는 다음 1KB 단위로 올림합니다.

계산 예시는 다음과 같습니다.

1. 6KB 항목을 초당 10개 읽되 **강한 일관성**으로 읽습니다. 각 읽기는 8KB로 올림되어 2 RCU입니다. 합계는 10 x 2 = **20 RCU**입니다.
2. 같은 읽기를 **최종 일관성**으로 하면 절반인 **10 RCU**입니다.
3. 2.5KB 항목을 초당 5개 씁니다. 3KB로 올림하면 항목당 3 WCU입니다. 합계는 5 x 3 = **15 WCU**입니다.
4. 같은 쓰기를 **트랜잭션**으로 하면 두 배인 **30 WCU**입니다.
5. 항목 10개를 반환하고 합계가 40.8KB인 `Query`는 작업 하나로 계산됩니다. 전체 크기를 44KB로 올림하므로, 강한 일관성이면 11 단위, 최종 일관성이면 5.5 단위입니다.

`UpdateItem`은 항목 하나의 속성만 바꾸더라도, 변경 전과 후 중 더 큰 항목 크기에 대해 용량을 소비합니다. 실패한 조건부 쓰기도 쓰기 용량을 소비합니다.

### 스로틀링과 핫 파티션

요청이 용량(프로비저닝 모드)이나 파티션의 초당 한도를 넘으면, DynamoDB는 `ProvisionedThroughputExceededException`(HTTP 400)을 반환합니다. 온디맨드 테이블에서는 테이블 한도를 넘으면 스로틀링 오류가 발생합니다. SDK는 지수 백오프로 자동 재시도합니다. 스로틀링이 계속되면 용량을 늘리거나, 자동 확장을 켜거나, 온디맨드로 바꾸거나, 핫 키를 고쳐야 합니다. 버스트 용량은 짧은 급증만 흡수합니다.

### 수명 시간(TTL)

**TTL**은 쓰기 용량을 소비하지 않고 항목을 자동으로 삭제합니다. 만료 시각을 담을 속성을 고르는데, 값은 **초 단위 Unix 에포크 타임스탬프**(숫자 타입)여야 합니다. 시각이 지나면 DynamoDB는 백그라운드에서 항목을 삭제합니다. 보통 만료 후 며칠 안에 삭제됩니다. 정확히 그 초에 삭제되지는 **않으므로**, 삭제되기 전까지 만료된 항목이 읽기 결과에 여전히 나타날 수 있습니다. 정확성이 중요하다면 쿼리에서 필터링하십시오(`expiresAt > :now`). TTL로 삭제된 항목은 DynamoDB Streams에 나타나며(서비스가 수행했다고 표시됩니다), 이를 이용해 보관할 수 있습니다.

### DynamoDB Streams

**스트림**은 항목 수준 변경(삽입, 수정, 삭제)의 순서 있는 로그이며, **24시간** 동안 보관됩니다. 각 레코드에 무엇을 담을지는 `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE`, `NEW_AND_OLD_IMAGES` 중에서 고릅니다. 레코드는 **항목별로** 순서가 정해집니다. 소비자로는 Lambda(이벤트 소스 매핑)와 Kinesis Client Library가 있습니다. 일반적인 용도는 감사 추적, 검색(OpenSearch)으로의 복제, 캐시 무효화, 삽입 시 환영 이메일 발송, 집계 카운터입니다. **글로벌 테이블**은 같은 원리로 리전 간에 복제합니다. 더 긴 보관 기간이나 더 많은 소비자가 필요하면, DynamoDB는 변경 사항을 Kinesis Data Streams로 보낼 수도 있습니다.

### 트랜잭션

`TransactWriteItems`는 같은 리전과 계정 안의 여러 항목과 테이블에 걸쳐 최대 **100**개의 작업(`Put`, `Update`, `Delete`, `ConditionCheck`)을 묶어, **전부 적용하거나 전혀 적용하지 않습니다**. `TransactGetItems`는 일관된 스냅샷을 읽습니다. DynamoDB가 준비 단계와 커밋 단계를 실행하므로 비용은 두 배입니다(단위당 읽기 또는 쓰기 단위 두 개). 조건이 실패하면 전체 트랜잭션이 `TransactionCanceledException`으로 취소되며, 이 예외는 작업마다 이유를 나열합니다. `ClientRequestToken`은 짧은 기간 동안 호출을 **멱등**하게 만들어, 네트워크 오류 후의 재시도가 두 번 적용되지 않게 합니다. 조건부 쓰기 하나로 충분한 곳에는 트랜잭션을 쓰지 마십시오.

**만료된 항목을 그대로 믿기.** 코드에서 만료 시각을 확인하십시오.

```oca-lab
{
  "id": "dva3-l-1-3c-dynamodb-throttle",
  "type": "branch",
  "title": "플래시 세일 중 DynamoDB 스로틀링 진단",
  "prompt": "전체 테이블 지표는 여유로운데 결제 쓰기에서 ProvisionedThroughputExceededException이 발생합니다. 올바른 경로를 선택하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "start": "check",
  "nodes": {
    "check": {
      "prompt": "모든 플래시 세일 쓰기가 단일 파티션 키(productId=PROMO)를 공유합니다. 원인은 무엇입니까?",
      "choices": [
        {
          "label": "핫 파티션 키가 단일 파티션 한도를 넘어 트래픽을 집중시키고 있음",
          "next": "fix",
          "verdict": "best",
          "outcome": "전체 용량과 무관하게 발생한 키 편중을 분리했습니다",
          "explain": "불균등한 키 분포는 총 용량이 커도 핫 파티션을 만듭니다."
        },
        {
          "label": "즉시 쓰기 용량을 확보하기 위해 TTL 비활성화",
          "verdict": "avoid",
          "outcome": "TTL 삭제는 백그라운드 작업이며 키 편중을 해결하지 못합니다",
          "explain": "TTL은 프로비저닝된 쓰기 용량을 소비하지 않습니다."
        }
      ]
    },
    "fix": {
      "prompt": "파티션 전반에 쓰기를 고르게 분산하는 방법은 무엇입니까?",
      "choices": [
        {
          "label": "높은 카디널리티 키나 쓰기 샤딩 접미사를 추가하고 샤드별로 쿼리",
          "verdict": "best",
          "outcome": "쓰기 부하가 분산되어 스로틀링이 줄어듭니다",
          "explain": "키를 분산하면 단일 파티션 병목이 해소됩니다."
        },
        {
          "label": "세일 중 Query를 병렬 Scan으로 교체",
          "verdict": "avoid",
          "outcome": "Scan이 훨씬 많은 읽기 용량을 소비하며 경합을 악화시킵니다",
          "explain": "Scan은 특정 항목 대신 전체 테이블을 읽습니다."
        }
      ]
    }
  }
}
```

## 핫 파티션, 버스트 소비, 원자적 업데이트 진단하기

플래시 세일 테이블은 **온디맨드**로 고르고, `expiresAt`에 TTL을 켭니다.

```bash
aws dynamodb create-table --table-name Sessions \
  --attribute-definitions AttributeName=sessionId,AttributeType=S \
  --key-schema AttributeName=sessionId,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES

aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification Enabled=true,AttributeName=expiresAt
```

30분 뒤 만료되는 세션을 씁니다.

```python
import time, boto3
t = boto3.resource("dynamodb").Table("Sessions")
t.put_item(Item={"sessionId": "s-81f2", "userId": "42",
                 "expiresAt": int(time.time()) + 30 * 60})
```

감사 서비스는 스트림에 Lambda 함수를 연결하고(Lambda 이벤트 소스 레슨 참고), 변경 사항마다 이전 이미지와 새 이미지를 함께 받습니다.

송금은 전부 적용되거나 전혀 적용되지 않습니다.

```python
import boto3
client = boto3.client("dynamodb")

client.transact_write_items(
    ClientRequestToken="transfer-7781",            # idempotency for retries
    TransactItems=[
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-1"}},
            "UpdateExpression": "SET balance = balance - :amt",
            "ConditionExpression": "balance >= :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-2"}},
            "UpdateExpression": "SET balance = balance + :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
    ],
)
```

계좌 A-1의 잔액이 250보다 적으면 조건이 실패하고, 두 계좌 어디에서도 아무것도 바뀌지 않으며, 호출은 `TransactionCanceledException`을 발생시킵니다.

대신 프로비저닝 테이블의 크기를 정하는 경우를 보겠습니다. 6KB 항목을 초당 400번 강한 일관성으로 읽으면 400 x 2 = 800 RCU가 필요합니다. 1.5KB 항목을 초당 100번 쓰면 100 x 2 = 200 WCU가 필요합니다. 용량이 부하를 따르도록 목표 사용률을 약 70%로 설정한 Application Auto Scaling을 추가하십시오.

:::predict 개별 PutItem 및 UpdateItem 호출 대신 DynamoDB Transactions를 선택해야 할 때는 언제입니까?
여러 항목이 ACID 보장을 받으며 원자적으로 함께 성공하거나 실패해야 할 때 사용합니다.
:::

:::warning 정확한 초 단위 삭제를 위해 TTL에 의존하지 않기
- **항목 크기를 올림하는 것을 잊기.** 1.1KB 쓰기는 2 WCU이고, 4.1KB 읽기는 2 RCU입니다.
- **TTL을 정확한 타이머로 쓰기.** 만료는 늦어질 수 있습니다. 정확성이 중요하면 타임스탬프로 필터링하십시오.
- **TTL 값을 밀리초로 쓰기.** 속성은 에포크 **초**여야 합니다. 그렇지 않으면 항목이 만료되지 않거나 잘못 만료됩니다.
- **스트림이 데이터를 영원히 보관한다고 가정하기.** 레코드는 24시간 동안만 읽을 수 있습니다. 그보다 오래 멈춘 소비자는 레코드를 잃습니다.
- **어디에서나 트랜잭션 쓰기.** 비용이 두 배이고 한도도 있습니다. 항목 하나의 원자성에는 조건부 쓰기를 사용하십시오.
- **급증하는 워크로드에 프로비저닝 용량 쓰기.** 급증 중에는 스로틀링이 발생하고, 이후에는 낭비가 생깁니다. 온디맨드나 예약된 확장을 쓰십시오.
:::

:::exam-lens 요구 사항에 따라 온디맨드, 프로비저닝, 트랜잭션, 스트림 선택하기
- 항목 크기, 일관성, 트랜잭션에 따라 RCU와 WCU를 계산할 수 있어야 합니다.
- 트래픽 패턴과 비용 목표에 따라 온디맨드 또는 프로비저닝을 고를 수 있어야 합니다.
- TTL을 올바르게 쓸 수 있어야 합니다(에포크 초, 즉시 삭제되지 않음). 변경 처리를 위해 DynamoDB Streams(24시간, 뷰 타입)를 쓸 수 있어야 합니다.
- 여러 항목에 걸쳐 전부 적용 또는 전혀 미적용이 필요하면 `TransactWriteItems`를, 멱등성이 필요하면 `ClientRequestToken`을 고를 수 있어야 합니다.
- `ProvisionedThroughputExceededException`을 진단하고, 백오프, 용량 조정, 키 재설계로 대응할 수 있어야 합니다.

핵심 요약:

- 1 RCU는 강한 일관성의 4KB 읽기를 초당 한 번, 1 WCU는 1KB 쓰기를 초당 한 번 하는 용량입니다. 최종 일관성 읽기는 절반, 트랜잭션은 두 배의 비용이 듭니다.
- 온디맨드는 예측할 수 없거나 급증하는 트래픽에, 프로비저닝은 일정한 부하와 자동 확장에 맞습니다.
- TTL은 만료된 항목을 무료로 삭제하지만, 즉시 삭제하지는 않습니다.
- 스트림은 항목 변경을 24시간 동안 기록하며, Lambda와 다른 소비자에게 전달합니다.
- 트랜잭션은 최대 100개 작업에 걸쳐 전부 적용하거나 전혀 적용하지 않습니다.
:::
