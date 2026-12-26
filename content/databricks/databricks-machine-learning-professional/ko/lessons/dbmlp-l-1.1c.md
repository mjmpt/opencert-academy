---
id: dbmlp-l-1.1c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.1
lang: ko
title: Streaming 및 online 경로에서 Spark ML 모델 점수화
summary: Batch, streaming, request-response 추론을 구별하고 checkpoint, 멱등성, 모델 계약을 각 경로에 맞춥니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/structured-streaming/foreach
  title: Use foreachBatch to write to arbitrary data sinks
  checked: '2026-12-19'
  expect:
  - foreachBatch
  - micro-batch
  - at-least-once
- url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
  title: Machine learning lifecycle
  checked: '2026-12-19'
  expect:
  - Real-time serving
  - Batch inference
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
전력 회사는 스마트 meter 측정값이 도착하는 대로 점수화합니다. Analytics 팀에는 운영 dashboard용 연속 prediction이 필요하고 별도 고객 앱은 개별 요청에 즉시 응답해야 합니다. 두 경로가 같은 학습 모델을 사용하더라도 고객이 클릭할 때마다 Spark job을 실행하지 않아야 합니다.
:::

## 알아야 할 내용
### Streaming scoring도 Spark data pipeline
Streaming scoring은 계속 증가하는 입력을 micro-batch 또는 지원되는 실시간 실행으로 처리합니다. Notebook을 반복 실행하는 방식이 아닙니다. Job이 streaming DataFrame을 읽고 지원 변환을 적용한 뒤 prediction 행을 durable sink에 씁니다. Checkpoint는 복구 진행 상태를 저장합니다. Query trigger와 처리 semantics가 처리 시점을 정하며 model은 각 입력 행의 prediction을 제공합니다.

적합된 Spark `PipelineModel`은 학습된 stage를 이용해 데이터를 변환할 수 있지만 입력 schema는 모델 계약을 계속 따라야 합니다. Type이 바뀐 새 sensor field, 알 수 없는 범주, 필수 열 누락은 scoring을 중단시킬 수 있습니다. 모델을 적용하기 전에 입력 schema와 invalid 값 정책을 확인합니다. 빈 입력 간격, 늦거나 중복된 event도 스트림의 동작으로 감시하며 model accuracy 문제로 혼동하지 않습니다.

Streaming DataFrame에서 직접 지원되지 않는 작업은 `foreachBatch`를 사용할 수 있습니다. 각 micro-batch에 대해 batch DataFrame과 batch ID를 받아 batch API를 재사용합니다. 대신 retry 의무가 생깁니다. 실패 뒤 같은 batch가 다시 처리될 수 있으므로 output 작업은 멱등적이어야 하며 그렇지 않다면 안정된 batch ID로 중복을 제거합니다. 오류를 조심스럽게 처리합니다. 예외를 삼키면 query가 성공한 것처럼 보이면서 prediction을 누락하거나 중복할 수 있습니다.

### Batch prediction과 online prediction은 다른 interface
Batch inference는 제한된 행 집합에 점수를 매기고 후속 분석 또는 application을 위해 결과를 씁니다. 예약 forecast, backfill, 대량 scoring에 적합합니다. Streaming inference는 query를 계속 실행해 새 record를 처리하고 prediction을 table 또는 다른 sink에 기록합니다. 어느 방식도 application 요청에 대한 동기식 응답을 보장하지 않습니다.

Real-time serving은 request-response endpoint 뒤에 모델을 배포합니다. Caller가 payload 하나를 보내 prediction을 받습니다. 이 경로에는 request 검증, latency, 가용성, payload, 인증, traffic, model 환경 startup이라는 다른 운영 요구가 있습니다. Online call마다 Spark streaming query를 시작하고 끝내지 않습니다. Scheduling 및 compute overhead가 늘고 깔끔한 요청·응답 계약도 만들지 못합니다.

학습과 serving에서 등록된 같은 model artifact를 쓸 수 있어도 각기 다른 실행 경로입니다. Feature lookup, input signature 적용, 출력 위치, model version 갱신을 정합니다. Streaming job과 endpoint가 서로 다른 version을 사용한다면 그 사실을 기록하고 따로 감시합니다. Version 일관성은 자동으로 보장되는 결과가 아니라 명시적인 release 결정입니다.

### 안전하게 복구되는 stream 설계
Checkpoint 위치는 정상 restart 동안 안정적으로 유지해야 합니다. 삭제하거나 옮기면 query가 처리 완료로 판단하는 데이터가 달라질 수 있습니다. 새 checkpoint는 batch ID를 다시 시작할 수 있습니다. 해당 ID를 멱등 write에 쓰는 경우 새 query를 이미 commit된 batch로 오해하지 않도록 application identity도 관리합니다.

Micro-batch 함수의 메모리 요구를 제한합니다. 무한 DataFrame을 driver로 모으지 않습니다. Batch DataFrame에 모델 변환을 적용하고 분산 결과를 적절한 sink에 씁니다. `foreachBatch` callback은 빈 DataFrame을 받을 수 있으므로 실패 없이 처리합니다. Callback이 여러 destination에 순차로 쓰면 latency가 늘고 일부 쓰기만 성공해 sink 간 불일치가 남을 수 있습니다. 지원되는 sink 설계라면 별도 streaming writer를 고려합니다.

운영 monitoring에서 pipeline 상태와 model 품질을 구분합니다. Query progress 및 failure는 streaming job의 실행 상태를 나타냅니다. Prediction 분포, label, evaluation metric은 모델 동작을 보여줍니다. Endpoint latency 및 error는 online serving 상태입니다. 하나의 incident가 여러 계층과 관련될 수 있으므로 가능하면 source event, model version, prediction output, endpoint 또는 pipeline log를 연결합니다.

| 경로 | 입력 경계 | 출력 동작 | 적합한 사용 |
|---|---|---|---|
| Batch inference | 제한된 DataFrame | 완료된 scoring 결과 기록 | 주기적 scoring과 backfill |
| Structured Streaming | 계속 유입되는 stream을 batch 또는 지원 mode로 처리 | Prediction event 지속 기록 | Event 기반 scoring pipeline |
| Model Serving endpoint | 개별 request payload | Caller에게 prediction 반환 | 저지연 application 결정 |

## 실제 적용
전력 회사는 stream용 versioned model 하나를 불러옵니다. Sink 작업에 batch writer가 필요해 `foreachBatch`를 사용합니다. Callback은 micro-batch에 모델을 적용하고 batch ID를 이용해 destination write를 retry-safe하게 만듭니다. Output 위치와 checkpoint는 환경별 구성에서 설정합니다. 아래 code는 경계 구조를 설명하며 완전한 배포 구성은 아닙니다.

```python
model = mlflow.spark.load_model(model_uri)
stream = spark.readStream.table("ops.raw_meter_events")

def score_batch(batch_df, batch_id):
    if batch_df.isEmpty():
        return
    scored = model.transform(batch_df)
    (scored.write
        .format("delta")
        .mode("append")
        .option("txnAppId", "meter-score-v4")
        .option("txnVersion", batch_id)
        .saveAsTable("ops.meter_predictions"))

query = (stream.writeStream
    .foreachBatch(score_batch)
    .option("checkpointLocation", checkpoint_path)
    .start())
```

작업을 활성화하기 전에 output schema와 prediction 행 수, checkpoint 동작, 중복 처리를 검증합니다. 임의 예외를 잡고 batch를 완료 처리하지 않습니다. 오류가 생기면 orchestration layer가 같은 batch identity로 실패 작업을 재시도할 수 있어야 합니다. Checkpoint를 의도적으로 바꾸면 transaction application ID와 중복 제거 동작도 검토합니다.

고객 application은 대신 Model Serving endpoint를 호출합니다. Model input signature에 맞는 request payload를 보내고 streaming query의 다음 batch가 처리되기를 기다리지 않습니다. Online 경로는 별도 endpoint health monitoring과 release 검사를 갖습니다. Streaming job은 event prediction을 durable하게 기록하고 분석에 제공합니다.

:::predict 대시보드에는 미터링 이벤트가 계속 들어오지만, 고객 애플리케이션에는 개별 응답이 필요합니다. 스트리밍 작업은 체크포인트를 사용해 내구성 있는 Delta 예측을 기록하고, 앱은 새 마이크로배치가 실행될 때까지 기다릴 수 없습니다. 앱에는 어떤 경로로 응답해야 할까요?
요청과 응답 경로에는 Model Serving 엔드포인트를 사용하고, 이벤트 예측을 내구성 있게 기록하는 용도로는 스트리밍 쿼리를 유지합니다. 엔드포인트 페이로드 시그니처, 상태, 지연 시간을 각각 검증합니다. 고객 요청마다 Spark 작업을 시작하지 않습니다.
:::

:::warning 흔한 실수
- **각 online 요청에 Spark job을 시작합니다.** 동기 결정에는 request-response serving endpoint를 사용합니다.
- **`foreachBatch`가 기본적으로 exactly-once라고 생각합니다.** Application에서 sink 작업을 멱등적으로 만들어 at-least-once 처리를 고려합니다.
- **진행 상태를 고려하지 않고 checkpoint를 옮깁니다.** Restart 및 batch ID 동작을 확인합니다.
- **각 micro-batch를 driver로 수집합니다.** Scoring과 write를 분산 상태로 유지합니다.
- **Model이 늦은 event와 중복을 해결한다고 가정합니다.** Stream pipeline에서 해당 정책을 정의합니다.
- **Endpoint 오류를 model drift로 혼동합니다.** Serving 상태와 prediction 품질을 각 신호로 진단합니다.
:::

:::exam-lens 시험 초점
- Batch, streaming, real-time request-response scoring을 구별합니다.
- 적합된 model pipeline을 입력 계약에 맞춰 사용합니다.
- `foreachBatch`의 retry 및 멱등성 요구를 파악합니다.
- Checkpoint와 output 책임을 streaming pipeline에 둡니다.
- Model 품질을 query 및 endpoint 상태와 별도로 감시합니다.
:::

## 요약
- Batch는 한정 입력, streaming은 계속되는 event, serving은 동기 요청에 맞습니다.
- Streaming checkpoint와 sink retry 동작을 명시적으로 관리합니다.
- `foreachBatch`는 입력 메모리와 재시도 가능한 write를 고려해야 합니다.
- 같은 모델이라도 online 및 stream 경로의 version과 feature 계약을 기록합니다.
- Pipeline 상태, endpoint 상태, model 품질은 서로 다른 monitoring 신호입니다.
