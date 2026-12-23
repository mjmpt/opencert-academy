---
id: dva3-l-1.1f
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ko
title: Amazon Kinesis Data Streams로 스트리밍 데이터 처리하기
summary: 샤드, 파티션 키, 생산자와 소비자, 스로틀링과 핫 샤드, 그리고 스트림이 큐와 다른 점을 설명합니다.
sources:
- url: https://docs.aws.amazon.com/streams/latest/dev/key-concepts.html
  title: Amazon Kinesis Data Streams terminology and concepts
  checked: 2026-12-13
  expect:
  - shard
  - partition key
  - sequence number
- url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
  title: Quotas and limits (Amazon Kinesis Data Streams)
  checked: 2026-12-13
  expect:
  - 1 mb
  - 2 mb
  - 1,000 records
- url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
  title: What is Amazon Kinesis Data Streams?
  checked: 2026-12-13
  expect:
  - kinesis data streams
---

:::brief 클릭스트림 급증이 단일 Kinesis 샤드를 포화시켰습니다
차량 추적 회사는 트럭 20,000대에서 몇 초마다 GPS 위치를 받습니다. 대시보드는 몇 초의 지연을 두고 위치를 보여 줘야 하고, 요금 청구 작업은 한 시간 뒤에 같은 데이터가 필요하며, 이상 징후 탐지기는 버그를 고친 뒤 어제 데이터를 다시 재생하고 싶어 합니다. 큐를 쓰면 각 메시지가 소비자 한 명에게 전달되고 바로 삭제됩니다. 팀에 필요한 것은 스트림입니다. 여러 소비자가 독립적으로 읽고 다시 재생할 수 있는, 순서가 있는 레코드의 흐름입니다. 여기서는 Amazon Kinesis Data Streams를 사용합니다.
:::

## Kinesis 샤드, 파티션 키, 보존 기간, 순서 모델링하기

### 스트림, 샤드, 레코드

Amazon Kinesis Data Streams는 실시간 데이터 레코드를 순서대로 수집하고 처리하는 관리형 서비스입니다. 기본 용어는 다음과 같습니다.

- **데이터 레코드**: 데이터의 단위입니다. **파티션 키**, **시퀀스 번호**, 데이터 블롭으로 구성됩니다.
- **스트림**: 샤드의 집합입니다.
- **샤드**: 고유하게 식별되는 레코드의 순서열이며 용량의 단위입니다. 스트림의 속도는 그 스트림이 가진 샤드에 따라 결정됩니다.
- **파티션 키**: 쓸 때 직접 고르는 문자열입니다. Kinesis는 이 키를 해시하여 레코드를 받을 샤드를 정합니다. 같은 키를 가진 레코드는 같은 샤드로 가므로 순서가 보존됩니다.
- **시퀀스 번호**: Kinesis가 샤드 안의 각 레코드에 부여하는 번호이며, 시간이 지나면서 증가합니다.

순서 보장은 샤드 단위, 즉 파티션 키 단위로 이루어집니다. 샤드를 가로지르는 전역 순서는 없습니다.

### 용량과 할당량

프로비저닝 모드에서 샤드 하나는 초당 최대 1 MB 쓰기와 초당 최대 1,000개 레코드를 지원하며, 그 처리량을 공유하는 소비자들이 함께 읽을 때 초당 최대 2 MB를 지원합니다. 레코드 하나의 데이터 크기에도 제한이 있습니다(현재 값은 할당량 페이지를 참고하십시오). 보관 기간은 기본 24시간이며 최대 365일까지 늘릴 수 있습니다. 뒤처진 소비자도 보관 기간 안에서 따라잡는다면 계속 읽을 수 있습니다.

**용량 모드**는 두 가지입니다.

| 모드 | 확장 방식 | 사용할 때 |
|---|---|---|
| **프로비저닝** | 샤드 수를 직접 정하고, 리샤딩으로 변경함 | 예측 가능한 트래픽, 비용 관리 |
| **온디맨드** | Kinesis가 용량을 자동으로 확장함 | 예측하기 어렵거나 급증하는 트래픽, 용량 계획이 필요 없음 |

### 생산자

생산자는 `PutRecord`(한 건) 또는 `PutRecords`(호출당 최대 500건)로 레코드를 씁니다. **Kinesis Producer Library(KPL)**는 높은 처리량을 위해 배치 처리와 재시도를 수행하고, **Kinesis Agent**는 로그 파일을 전송하며, AWS 서비스도 스트림에 쓸 수 있습니다. `PutRecords`는 **일부만 실패할 수** 있습니다. 응답에는 `FailedRecordCount`와 레코드별 오류가 담기며, 실패한 레코드는 재시도해야 합니다.

생산자가 샤드의 한도를 넘으면 `ProvisionedThroughputExceededException`을 받습니다. 원인은 샤드가 너무 적은 경우이거나, 더 흔하게는 **핫 샤드**입니다. 많은 레코드가 같은 파티션 키(또는 몇 개의 키)를 공유하여, 한 샤드가 거의 모든 트래픽을 받고 다른 샤드는 놀고 있는 상태입니다. 해결책은 **카디널리티가 높은 파티션 키**를 고르는 것입니다(예: 차량 그룹 ID 대신 트럭 ID). 그러면 레코드가 고르게 분산됩니다. 그리고 백오프와 함께 재시도합니다.

### 소비자

데이터를 읽는 방법은 다음과 같습니다.

- **Lambda 이벤트 소스 매핑**: 가장 간단한 방법입니다. Lambda가 각 샤드를 폴링하고, 레코드 배치와 함께 함수를 호출합니다(Lambda 스트림 강의를 참고하십시오).
- **Kinesis Client Library(KCL)**: 사용자 지정 애플리케이션을 위한 라이브러리입니다. 샤드를 워커들에게 나누어 주고, DynamoDB 테이블의 **체크포인트**로 진행 상황을 추적하며, 리샤딩을 처리합니다.
- **직접 API**: `GetRecords`와 **샤드 이터레이터**를 사용합니다. 샤드 이터레이터는 어디서부터 읽을지를 정합니다. `TRIM_HORIZON`(가장 오래된 레코드), `LATEST`, `AT_TIMESTAMP`, `AT_SEQUENCE_NUMBER` 중 하나를 씁니다.
- **향상된 팬아웃**: 등록된 소비자마다 푸시 방식으로 샤드당 2 MB/초의 전용 처리량을 받습니다. 그래서 여러 소비자가 공유 읽기 처리량을 두고 경쟁하지 않습니다.

읽는다고 아무것도 삭제되지 않습니다. 각 소비자는 자기 위치(체크포인트)를 따로 기억합니다. 이것이 큐와의 핵심 차이입니다.

### Kinesis Data Streams와 SQS 비교

| | Kinesis Data Streams | SQS |
|---|---|---|
| 모델 | 소비자가 읽는 순서 있는 로그 | 소비자가 삭제하는 메시지 큐 |
| 소비자 | 많은 독립 소비자가 같은 데이터를 읽음 | 메시지마다 소비자 한 명이 처리함 |
| 재생 | 가능, 보관 기간 안에서 | 불가능, 처리되면 삭제됨 |
| 순서 | 샤드(파티션 키) 단위 | 메시지 그룹 단위로 FIFO 큐 |
| 확장 단위 | 샤드(또는 온디맨드) | 자동 |

관련 서비스도 있습니다. **Amazon Data Firehose**는 적은 코드로 스트리밍 데이터를 S3, Redshift, OpenSearch 등에 전달하고, **Amazon Managed Service for Apache Flink**는 스트림에서 분석을 실행합니다.

**정확히 한 번 처리를 가정하는 것.** 생산자 재시도로 중복 쓰기가 생길 수 있고, 소비자는 실패 후 다시 읽을 수 있습니다. 처리를 멱등성 있게 만들어야 합니다.

## 샤드 처리량 확장 및 핫 파티션 키 방지하기

샤드 두 개로 스트림을 만들고, AWS CLI v2로 레코드 하나를 씁니다.

```bash
aws kinesis create-stream --stream-name truck-gps --shard-count 2

aws kinesis put-record --stream-name truck-gps \
  --partition-key truck-0417 \
  --data "$(echo '{"lat":59.33,"lon":18.06}' | base64)"
```

또는 온디맨드 모드를 사용합니다.

```bash
aws kinesis create-stream --stream-name truck-gps \
  --stream-mode-details StreamMode=ON_DEMAND
```

배치 처리와 부분 실패를 처리하는 Python 생산자는 다음과 같습니다.

```python
import json, time, boto3

kinesis = boto3.client("kinesis")

def send(positions):
    records = [{"Data": json.dumps(p).encode(), "PartitionKey": p["truckId"]}
               for p in positions]
    delay = 0.1
    while records:
        resp = kinesis.put_records(StreamName="truck-gps", Records=records)
        if resp["FailedRecordCount"] == 0:
            return
        # keep only the failed records, in the same order
        records = [r for r, res in zip(records, resp["Records"]) if "ErrorCode" in res]
        time.sleep(delay)
        delay = min(delay * 2, 3)
```

파티션 키는 `truckId`입니다. 서로 다른 키 20,000개가 모든 샤드에 분산되고, 각 트럭의 좌표는 순서를 유지합니다. 팀이 키로 `"fleet-1"`을 썼다면, 한 샤드가 모든 트래픽을 떠안고 스로틀링이 걸렸을 것입니다.

대시보드 소비자는 이벤트 소스 매핑이 설정된 Lambda 함수입니다. 요금 청구 작업은 두 번째 소비자를 사용합니다. 이상 징후 탐지기는 `TRIM_HORIZON`이나 `AT_TIMESTAMP`에서 읽어 어제 데이터를 재생합니다. 이들 중 누구도 다른 소비자에게 영향을 주지 않습니다. 대시보드 소비자가 느려지더라도, 향상된 팬아웃이 전용 읽기 처리량을 주므로 다른 소비자를 늦추지 않습니다.

배치 안에 소비자를 실패하게 만드는 독이 되는 레코드가 있으면, 스트림 소비자는 그 샤드에서 **막힐 수** 있습니다. 같은 배치를 순서대로 계속 재시도하기 때문입니다. 성공하거나 레코드가 만료될 때까지 그렇습니다. Lambda에서는 최대 레코드 수명, 재시도 횟수, 오류 시 배치 절반 나누기, 실패 시 대상(Lambda 강의에서 다룸)으로 이를 제한할 수 있습니다.

:::predict 여러 분석 앱이 지난 24시간의 정렬된 이벤트를 다시 재생해야 합니다. SQS와 Kinesis 중 어느 것이 적합합니까?
파티션 키별 순서를 유지하고 여러 소비자의 재재생을 지원하는 Amazon Kinesis Data Streams가 적합합니다.
:::

:::warning 단일 샤드에 쓰기를 집중시키는 정적 파티션 키 피하기
- **카디널리티가 낮은 파티션 키.** 핫 샤드 하나에 스로틀링이 걸리고, 다른 곳의 용량은 놀게 됩니다. 값이 많고 고르게 쓰이는 키를 고르십시오.
- **전역 순서를 기대하는 것.** 순서는 샤드 단위에서만 보장됩니다. 여러 엔터티에 걸쳐 순서가 중요하다면, 순서 단위마다 하나의 키를 쓰십시오.
- **`FailedRecordCount`를 무시하는 것.** `PutRecords`는 일부 레코드가 실패해도 호출 자체는 성공으로 반환합니다. 실패한 레코드만 재시도해야 합니다.
- **SQS로 충분한 곳에 Kinesis를 쓰는 것.** 메시지를 작업자 한 명에게 전달하고 삭제하기만 하면 된다면, 큐가 더 단순하고 저렴합니다.
- **소비자가 보관 기간을 넘어 뒤처지게 두는 것.** 기본적으로 레코드는 24시간 뒤에 만료됩니다. 보관 기간을 늘리거나 소비자를 고쳐야 합니다.
- **공유 처리량에 여러 소비자를 두는 것.** 샤드당 2 MB/초를 나누어 쓰게 됩니다. 소비자가 두 명을 넘으면 향상된 팬아웃을 사용하십시오.
:::

:::exam-lens 재생 가능한 스트림에서 Kinesis Data Streams와 SQS 비교하기
- 순서가 있는 레코드, 여러 독립 소비자, 재생이 필요하면 큐보다 스트림을 고릅니다.
- `ProvisionedThroughputExceededException`을 핫 샤드나 샤드 부족으로 진단하고, 더 나은 파티션 키, 샤드 증설, 온디맨드 모드로 해결합니다.
- 올바른 위치에서 시작하도록 샤드 이터레이터 유형을 사용하고, 전용 처리량을 위해 향상된 팬아웃을 사용합니다.
- `PutRecords`의 부분 실패를 처리합니다.
- 서비스를 용도에 맞게 짝지을 수 있어야 합니다. 저장소로 전달에는 Firehose, 스트림 분석에는 Flink, 단순 처리에는 Lambda입니다.

핵심 요약:

- 스트림은 샤드의 집합입니다. 같은 파티션 키를 가진 레코드는 같은 샤드로 가며 순서대로 쌓입니다.
- 프로비저닝 모드에서 샤드 하나는 초당 1 MB와 1,000개 레코드를 입력으로 받고, 초당 2 MB를 출력합니다. 보관 기간은 기본 24시간이며 최대 365일입니다.
- 프로비저닝 모드에는 샤드 계획이 필요하고, 온디맨드 모드는 자동으로 확장합니다.
- 소비자는 각자 위치를 기억하고 재생할 수 있습니다. 향상된 팬아웃은 소비자마다 전용 처리량을 줍니다.
- 카디널리티가 높은 파티션 키를 쓰고, `PutRecords`에서는 실패한 레코드만 재시도합니다.
:::
