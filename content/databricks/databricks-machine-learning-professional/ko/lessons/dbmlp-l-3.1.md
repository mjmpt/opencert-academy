---
id: dbmlp-l-3.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.1
lang: ko
title: 통제된 traffic으로 model version rollout
summary: Blue-green과 canary를 비교하고 served entity를 이용해 Model Serving rollout의 위험을 줄입니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
  title: Serve multiple models to a model serving endpoint
  checked: '2026-12-19'
  expect:
  - gradually roll out a new model version
  - traffic split
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/glossary
  title: Model Serving overview
  checked: '2026-12-19'
  expect:
  - Served entity
  - percentage of traffic
- url: https://www.databricks.com/blog/2021/09/01/infrastructure-design-for-real-time-machine-learning-inference.html
  title: Infrastructure design for real-time machine learning inference
  checked: '2026-12-19'
  expect:
  - Blue-green architecture
  - switch the Lambda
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
결제 회사는 요청량이 많은 fraud endpoint를 운영합니다. 새 모델 학습이 끝났지만 결함이 있으면 전체 전환으로 정상 결제가 거절될 수 있습니다. Serving 팀은 기존 모델을 이용 가능한 상태로 두고 검사를 통과할 때만 candidate 노출을 늘리며 rollback을 통제된 구성 변경으로 수행해야 합니다.
:::

## 알아야 할 내용
### Blue-green은 전체 경로를 대체
Blue-green deployment는 production traffic을 처리할 수 있는 경로 두 개를 유지합니다. 현재 version이 live 요청을 처리하는 동안 별도 path를 준비하고 검증합니다. 새 path가 준비되면 routing layer가 traffic을 전환합니다. 새 경로를 승인할 때까지 이전 path를 rollback 대상으로 남겨 둡니다. ML system의 두 path는 model version뿐 아니라 호환되는 feature source와 preprocessing도 필요할 수 있습니다. Model만 바꾸고 feature 표현이 호환되지 않으면 잘못된 prediction이 나올 수 있습니다.

Traffic이 한 번에 한 path로 향하므로 cutover와 rollback이 단순할 수 있습니다. 대신 중복 serving capacity와 data 또는 feature store 동기화가 필요할 수 있습니다. 전환을 한 번에 하면 점진 노출이 거의 없습니다. Production 요청을 보내기 전에 새 환경을 시험하고 얼마나 빨리 원래 path로 돌아갈지 정합니다.

### Canary로 후보를 소량 노출
Canary rollout은 대부분 요청을 현재 version에 두고 작은 비율만 새 version으로 보냅니다. Candidate error, latency, model outcome을 관찰하고 근거가 계속 허용 범위에 있으면 단계별로 traffic을 늘립니다. 후보 동작이 나쁘면 현재 version으로 traffic을 되돌릴 수 있습니다.

Databricks Model Serving endpoint에는 served entity를 여러 개 두고 각 entity에 보낼 incoming traffic 비율을 지정할 수 있습니다. Served entity는 model 또는 version과 compute 구성을 식별합니다. Custom model에서 traffic split을 사용할 수 있습니다. 비율 합계는 모든 served entity를 포함해 유효한 routing 구성이 되어야 합니다. 새 model 비율을 늘리기 전에 endpoint 준비 상태를 확인합니다.

Canary는 실제 traffic에 점차 노출하면서 두 버전을 비교할 수 있습니다. 충분한 요청과 버전별 평가 방법이 필요합니다. Label이 몇 주 뒤 도착한다면 즉시 성능 비교는 불가능할 수 있습니다. 그동안 endpoint 상태와 prediction 동작을 감시하되 label 없는 traffic이 model 품질을 입증한다고 말하지 않습니다. 각 단계별 최소 표본 수를 정합니다.

### 위험과 시스템 구조에 맞는 전략 선택
두 번째 완전한 환경을 준비할 수 있고 통제된 전환이 실용적이라면 blue-green을 고려합니다. 알려진 구성으로 빠르게 복귀해야 하는 상황에도 유용하지만 중복 capacity와 data path를 유지해야 합니다. Traffic split이 가능하고 점진 노출의 근거를 원하면 canary가 적절할 수 있습니다. 이때 metric을 version별로 귀속하고 후보를 평가할 충분한 traffic이 필요합니다.

두 방법을 함께 사용할 수도 있습니다. Blue 환경을 준비하고 canary 비율로 검증한 다음 승인 후 전체 traffic을 옮길 수 있습니다. 두 방식은 rollout의 서로 다른 부분을 설명합니다. Blue-green은 병렬 환경과 cutover, canary는 candidate에 대한 단계적 노출입니다. Endpoint, data 계약, 업무 영향, rollback 시간에 맞춰 선택합니다.

Rollout 전에 model signature 및 input data 호환성, 올바른 feature lookup 구성, serving dependency, 접근 제어, 대표 요청을 확인합니다. Rollout 중 error rate, latency, request rate, 자원 사용, label을 쓸 수 있을 때 모델 품질을 감시합니다. Traffic을 늘리기 전에 stop condition을 정하고 누가 rollout을 멈추거나 되돌릴 수 있는지 release plan에 기록합니다.

| 전략 | Traffic 형태 | 주요 이점 | 주요 운영 비용 |
|---|---|---|---|
| Blue-green | 완전한 한 path에서 다른 path로 전환 | 빠른 cutover와 rollback 대상 | 중복 capacity 및 dependency 동기화 |
| Canary | Candidate 비율을 단계별로 증가 | 실제 근거를 얻으면서 노출 제한 | 충분한 traffic, version별 metric, 단계 결정 필요 |
| 즉시 교체 | 새 version으로 전체 traffic 이동 | 최종 구성이 단순 | 결함 때 노출이 가장 큼 |

### Endpoint 갱신 동작 이해
여러 entity가 있는 endpoint의 traffic 구성은 route를 served entity 이름과 비율에 연결합니다. CLI 또는 REST API로 비율을 바꿀 때 update에 필요한 전체 endpoint 구성을 포함합니다. Traffic route만 갱신하면 update가 실패하거나 유지해야 할 설정을 빠뜨릴 수 있습니다. 현재 구성을 먼저 읽고 유지할 served entity 및 설정을 보존한 뒤 route 비율을 수정합니다.

이전 entity가 rollback 대상인 동안 endpoint에 유지합니다. Rollout이 끝나고 더 이상 endpoint에서 구 version이 필요하지 않을 때 최종 구성에서 제거할 수 있습니다. Traffic이 0인 entity는 scale down 뒤 직접 호출할 때 시작 동작이 달라질 수 있습니다. 0%를 항상 즉시 쓸 수 있는 warm rollback 경로로 가정하지 말고 그 동작을 확인합니다.

## 실제 적용
결제팀은 version 18을 현재 entity, version 19를 candidate로 배포합니다. Version 18로 95%, version 19로 5%를 보냅니다. Inference 행에 served model version을 기록하고 candidate latency, error rate, prediction distribution, 성숙한 fraud outcome을 확인합니다. Candidate 요청이 최소 기준을 채우고 사전 정의한 서비스 및 품질 한계를 넘지 않을 때만 25%, 그다음 50%로 늘립니다.

```json
{
  "served_entities": [
    {
      "name": "fraud-v18",
      "entity_name": "main.payments.fraud_model",
      "entity_version": "18",
      "workload_size": "Small",
      "scale_to_zero_enabled": true
    },
    {
      "name": "fraud-v19",
      "entity_name": "main.payments.fraud_model",
      "entity_version": "19",
      "workload_size": "Small",
      "scale_to_zero_enabled": true
    }
  ],
  "traffic_config": {
    "routes": [
      { "served_entity_name": "fraud-v18", "traffic_percentage": 95 },
      { "served_entity_name": "fraud-v19", "traffic_percentage": 5 }
    ]
  }
}
```

이 구성은 형태의 예시이지 완전한 명령은 아닙니다. 팀은 update 전에 현재 endpoint 구성을 읽고 필요한 다른 설정을 유지합니다. Version 19가 중단 조건을 넘으면 version 18을 100%, candidate를 0%로 설정합니다. 근거가 rollout 완료를 뒷받침하면 전체 traffic을 version 19에 보내고 release 절차가 허용할 때 version 18을 나중에 endpoint에서 제거합니다.

Blue-green 방식이라면 별도 endpoint와 호환되는 feature path를 준비해 target 환경에서 검증합니다. 합의된 cutover 때 애플리케이션 또는 gateway route를 바꾸고 release window 동안 이전 endpoint를 rollback 용도로 둡니다. 추가 path와 routing 제어를 운영할 근거가 있는지에 따라 방식을 결정합니다.

:::predict 새 버전은 트래픽의 5%를 받습니다. 실패 12건이 요청 600건에서 기록됐습니다. 이전 버전에서는 실패 57건이 요청 11,400건에서 기록됐습니다. 어느 버전의 실패율이 더 높은가요?
새 버전은 요청의 2%에서 실패하고 이전 버전은 0.5%에서 실패합니다. 트래픽을 늘리기 전에 합의된 롤아웃 한도와 이 비율을 비교합니다. 원시 건수만 보면 노출 규모 차이가 감춰집니다.
:::

:::warning 흔한 실수
- **준비 전에 traffic을 늘립니다.** Model, dependency, endpoint 상태, 요청 계약을 확인합니다.
- **Version 귀속 없이 metric을 비교합니다.** Inference 기록과 dashboard에 served entity 또는 model version을 표시합니다.
- **평가하기에 요청이 부족한 비율을 사용합니다.** 최소 표본 수와 관찰 시간을 정의합니다.
- **Label 없는 prediction을 품질 증거로 사용합니다.** 분포 변화는 초기 신호이며 적절한 outcome을 기다립니다.
- **Route만 바꾸고 endpoint 설정을 빠뜨립니다.** Programmatic update에는 현재 전체 구성을 사용합니다.
- **Rollback이 필요 없어지기 전에 이전 version을 지웁니다.** 승인 기간 동안 fallback을 유지합니다.
:::

:::exam-lens 시험 초점
- Blue-green cutover와 점진적 canary rollout을 비교합니다.
- 여러 served entity와 traffic percentage로 통제된 Model Serving rollout을 설명합니다.
- Endpoint 준비, 품질, latency, error 신호에서 rollout 중단 조건을 찾습니다.
- Candidate 승인까지 현재 모델을 rollback 경로로 유지합니다.
- Inference 및 monitoring 결과를 올바른 served model version에 귀속합니다.
:::

## 요약
- Blue-green은 완전한 두 경로 간 routing을 전환하고 canary는 candidate 노출을 단계별로 늘립니다.
- Model Serving의 served entity별 traffic routing으로 custom model을 rollout할 수 있습니다.
- 안전한 rollout에는 준비 확인, version별 metric, 중단 조건, rollback 절차가 필요합니다.
- 이전 version은 승인 기간 동안 endpoint의 fallback으로 남깁니다.
- Label 기반 품질 근거는 endpoint 상태 신호보다 늦게 도착할 수 있습니다.
