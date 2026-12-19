---
id: dbmlp-l-1.7b
exam: databricks-machine-learning-professional
lang: ko
title: "Serving용 online feature 게시 및 refresh"
summary: "Online feature 경로를 선택하고 trigger, freshness, key, 누락값 동작을 운영 계약으로 관리합니다."
---
## 시나리오
소매 개인화 모델은 각 page request 때 고객의 최근 활동을 필요로 합니다. Source table은 하루 동안 여러 번 갱신되고 application은 낮은 latency를 요구합니다. 현재 endpoint는 매 요청마다 큰 historical table을 조회합니다. 팀은 online feature를 게시하는 방법과 “충분히 최신”을 판단하는 기준을 정해야 합니다.

## 알아야 할 내용
### Model Serving과 Feature Serving 구별
Online feature store는 최신 feature 값을 낮은 latency로 조회하도록 제공합니다. 외부 application 또는 rule engine이 feature만 필요하고 Databricks model endpoint를 호출하지 않는다면 Feature Serving endpoint가 적절할 수 있습니다. MLflow Feature Engineering client로 logging한 모델에는 Model Serving endpoint가 automatic feature lookup을 포함할 수 있습니다. 소비자가 model prediction을 원하는지 다른 의사결정 시스템에 넣을 feature 값을 원하는지에 따라 interface를 선택합니다.

Online Feature Store에는 online feature view 또는 feature table을 동기화할 수 있습니다. Materialized representation은 request 시점 조회를 위해 설계됩니다. Feature Engineering client로 모델을 logging할 때 feature lineage를 기록하면 serving에서 선언된 feature를 자동 lookup할 수 있습니다. Metadata가 포함되지 않았다면 caller 또는 application이 필요한 값을 명시적으로 전달해야 할 수 있습니다.

Lookup 경로가 offline 및 online source의 시점을 같게 만들지는 않습니다. Batch training set은 historical source의 point-in-time 값으로 만들 수 있지만 online materialization은 설정된 trigger가 실행될 때만 갱신될 수 있습니다. Application은 사용하는 source, 마지막 갱신 시각, feature 누락 또는 오래된 값이 있을 때의 동작을 알아야 합니다.

### Freshness를 운영 계약으로 정의
Freshness는 application 결정 시각을 기준으로 feature 값이 얼마나 오래됐는지 나타냅니다. Fraud 모델은 몇 초 내 갱신이 필요할 수 있고 email recommendation은 하루 주기를 허용할 수 있습니다. 사용 사례와 latency 예산에서 허용할 최대 나이를 정하고 그 조건에 맞는 materialization 및 refresh trigger를 선택합니다. Request 자체가 실시간이라고 해서 데이터도 real-time이라고 약속하지 않습니다.

Materialized feature의 갱신은 trigger에 달려 있습니다. Source table commit이 materialization refresh를 trigger하면 online 값 및 expiry가 갱신됩니다. 시간만 흐른다고 새로 고쳐지지는 않습니다. Source가 publish를 멈추면 다음 commit 전까지 오래된 값이 online에 남을 수 있습니다. Freshness monitor는 endpoint request량만 보지 말고 source 도착 시각과 materialization 상태를 함께 확인합니다.

Feature가 serving에 이용 가능해진 시각을 나타내는 timestamp를 사용합니다. Source의 event timestamp가 publish 시각보다 오래됐을 수 있으며 이 경우 offline 및 online join이 달라집니다. 모델은 학습에서 본 상태와 다른 상태로 serving할 수 있습니다. Data 계약에서 event time, ingestion time, feature availability time을 구분합니다. 각 경로가 historical 값을 어떻게 복원하는지 point-in-time 평가로 확인합니다.

### Key, payload, missing value 계획
Feature lookup에는 `customer_id` 같은 entity 행을 식별하는 key가 필요합니다. Training과 serving에서 key의 type 및 normalization이 같아야 합니다. Historical training은 integer ID를 쓰는데 application이 공백이 있는 string을 보내면 사람에게는 같아 보여도 lookup이 실패할 수 있습니다.

일부 online feature는 request에서 받은 값으로 계산됩니다. 예를 들어 application이 현재 cart total 또는 destination을 보낼 수 있습니다. 이런 request-time 값은 feature table에 저장되지 않습니다. Model signature에는 필요한 입력으로 표현하고 caller가 전달해야 합니다. Request input과 lookup feature를 구분하면 누락이 caller 때문인지 feature store 때문인지 알아낼 수 있습니다.

Missing 또는 stale value가 있을 때 endpoint 동작을 정합니다. Request를 거부하거나 문서화된 default를 쓰거나 fallback model을 적용할 수 있습니다. 선택은 업무 위험을 반영해야 합니다. 기본값은 사용량을 계측하지 않으면 synchronization 실패를 숨길 수 있습니다. Fail-closed 정책은 규제된 결정에 안전할 수 있지만 가용성을 낮출 수 있습니다. Missing key 및 online record가 없는 entity로 동작을 시험합니다.

### Production 경로와 접근 문제 방어
Endpoint 또는 application에는 online feature source를 읽을 권한이 필요합니다. Notebook author 권한으로 serving identity 접근을 증명할 수 없습니다. Production에서 실행될 identity로 시험합니다. Feature table owner, online store 구성, endpoint permission, source credential을 deployment workflow에서 확인할 수 있게 합니다.

Lookup latency, feature age, missing-key rate, source refresh 완료, prediction error를 측정합니다. 각 metric은 다른 질문에 답합니다. Endpoint latency가 낮아도 데이터는 오래됐을 수 있습니다. Feature refresh가 성공해도 모델 serving에는 별도 문제가 있을 수 있습니다. 승인된 retention 규칙에서 조사에 필요한 request metadata와 model version을 기록하되 민감 value를 불필요하게 노출하지 않습니다.

| 소비자 요구 | 적합 경로 | 주요 운영 확인 |
|---|---|---|
| Application이 prediction 필요 | Metadata가 있으면 automatic feature lookup을 포함한 Model Serving | Model signature, lookup 성공, endpoint 상태 |
| 외부 rule engine이 feature 값 필요 | Feature Serving endpoint | Key schema, online freshness, 권한 |
| Offline training 또는 batch scoring | Historical source 데이터와 Feature Engineering client | Point-in-time 일관성 및 source version |
| Request에 순간적인 값 필요 | Model signature의 request feature | Caller payload 및 누락 field 동작 |

## 실제 적용
소매팀은 일별 구매 total을 Feature View에서 계산하고 source table update가 commit될 때 online store에 materialize합니다. Model은 feature metadata와 함께 logging됩니다. Request는 customer key와 즉시 계산할 cart 값을 보냅니다. Serving 경로는 저장된 구매 total을 lookup하고 caller가 전달한 cart 값을 함께 씁니다.

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()

# The model is logged with registered features and its training set.
fe.log_model(
    model=model,
    artifact_path="personalization_model",
    flavor=mlflow.sklearn,
    training_set=training_set,
    registered_model_name="prod.retail.personalization",
)

# At inference, callers provide the entity key and request-only values.
request = {
    "customer_id": "C-1042",
    "cart_total": 78.50,
}
```

Launch 전 Feature View가 등록됐는지, source update 뒤 materialization이 성공하는지, online endpoint가 기존 customer key를 찾는지 확인합니다. Feature 행이 없는 신규 customer로 fallback을 시험합니다. Source commit이 멈췄을 때 feature age도 확인합니다. Prediction 응답이 왔다는 사실만으로 충분하지 않습니다. Feature 값이 오래됐을 수 있습니다.

## 흔한 실수
- **Feature만 필요한 consumer에 model endpoint를 사용합니다.** 필요한 경우 online Feature Serving을 선택합니다.
- **경과 시간만으로 materialized feature가 갱신된다고 가정합니다.** 설정 trigger와 source commit을 확인합니다.
- **Event time과 feature 이용 시각을 혼동합니다.** Training 및 online freshness 의미를 정렬합니다.
- **Entity key normalization을 암묵적으로 둡니다.** Request boundary에서 이름, type, 형식을 검증합니다.
- **Missing value를 조용히 기본값으로 바꿉니다.** Fallback 사용량을 계측하고 거부 조건도 정의합니다.
- **Endpoint latency만 확인합니다.** Feature age, lookup miss, source refresh도 감시합니다.

## 시험 초점
- Consumer가 원하는 기능에 따라 Feature Serving 또는 Model Serving을 선택합니다.
- Feature Engineering metadata와 automatic lookup의 관계를 설명합니다.
- Materialization trigger, stale value, expiry를 이해합니다.
- Endpoint에 필요한 entity key와 request-source 값을 식별합니다.
- Data freshness를 endpoint health 및 model quality와 따로 감시합니다.

## 요약
- Model Serving은 prediction, Feature Serving은 다른 system에 feature 값을 제공할 수 있습니다.
- Online materialization은 source 갱신 trigger에 따라 바뀌며 시간만으로 refresh되지 않습니다.
- Event, ingestion, feature availability timestamp를 구분합니다.
- Key, request field, missing 및 stale value 동작을 계약으로 정합니다.
- Source freshness, feature lookup, endpoint 상태 및 model 품질을 각 metric으로 관찰합니다.
