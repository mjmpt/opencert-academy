---
id: dbmlp-l-1.6b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.6
lang: ko
title: Feature 계산과 training set 생성 자동화
summary: FeatureEngineeringClient 및 등록 Feature View로 특징 계산과 시점 기반 training set을 재사용하고 모델 lineage를 보존합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/train-with-declarative-features
  title: Train models with Feature Views
  checked: '2026-12-19'
  expect:
  - FeatureEngineeringClient
  - create_training_set
  - point-in-time
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-views-api-reference
  title: Feature Views API reference
  checked: '2026-12-19'
  expect:
  - FeatureEngineeringClient
  - FeatureView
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
디지털 marketplace는 training run마다 notebook에서 고객 활동 feature를 다시 계산합니다. Analyst마다 aggregation window가 조금씩 다르고 배포 모델의 feature lineage도 불완전합니다. Data scientist는 SQL을 매 experiment에 복사하지 않고 재사용 정의를 refresh해 training set을 만드는 방식을 원합니다.
:::

## 알아야 할 내용
### Feature 정의를 재사용 자산으로 관리
Unity Catalog의 Feature Engineering을 사용하면 팀이 governance metadata와 함께 feature를 정의하고 관리할 수 있습니다. Feature View는 table, stream, request input 같은 source로부터 feature를 계산하는 방법을 기술합니다. Training 및 serving workflow가 같은 정의를 재사용하면 notebook의 계산과 serving 경로가 달라지는 위험을 줄입니다.

Feature 정의에는 entity key, source data, 계산, 시간에 따라 변하는 feature의 time column이 포함됩니다. Entity key는 customer 또는 item처럼 어느 행이 같은 entity에 속하는지 정합니다. Time column은 source 관측값이 언제 유효한지 나타냅니다. 이는 단순한 저장 세부 정보가 아니라 모델 의미입니다. 잘못된 key는 한 고객의 feature를 다른 고객에게 연결하고 잘못된 timestamp는 training 행에 미래 정보를 누출할 수 있습니다.

필요 feature를 쓰는 모델을 logging하기 전에 derived feature와 upstream dependency를 Unity Catalog에 등록합니다. 현재 Feature Engineering API의 `FeatureEngineeringClient`는 feature metadata, training set, model logging, scoring 작업용 method를 제공합니다. Legacy Workspace Feature Store code를 그대로 복사하지 말고 현재 API generation 및 제품 문서를 확인합니다. Legacy client와 Unity Catalog feature API는 다릅니다.

### `create_training_set`으로 training set 구성
Labeled DataFrame에는 entity 열, label, time-series feature에 필요한 timestamp가 들어갑니다. `FeatureEngineeringClient.create_training_set`은 이 입력과 등록 feature 정의를 결합해 training-set object를 반환합니다. `load_df`를 호출하면 학습에 사용할 DataFrame을 얻습니다. Point-in-time logic은 각 label 행의 timestamp 전에 이용 가능했던 feature source 데이터만 사용합니다. 시간이 지남에 따라 값이 달라지는 feature에서 미래 정보 누출을 막습니다.

입력에는 Feature View가 참조하는 entity 열이 있어야 합니다. 시간 기준 Feature View는 해당 time column도 필요합니다. Request-source field는 호출 데이터에 포함되고 선언 schema와 맞아야 합니다. Training set을 만들기 전 열 이름 충돌과 type 불일치를 해결합니다. 명시적 schema 검사는 모델 적합 전에 계약 오류를 드러냅니다.

학습된 모델은 `TrainingSet`을 함께 사용해 Feature Engineering client로 logging합니다. Model metadata는 feature lineage를 담아 inference에서 automatic feature lookup을 지원할 수 있습니다. Model signature는 serving 시 여전히 caller가 제공해야 할 input과 맞아야 합니다. Request 값에서 derived한 feature라면 offline lookup으로 만들어질 거라 기대하지 말고 caller가 그 값을 전달하도록 합니다.

같은 lineage는 `score_batch`를 통한 batch scoring도 지원합니다. Client는 model에 저장된 feature metadata를 사용해 input entity 및 timestamp에 맞는 값을 조회할 수 있어 training과 batch inference의 정렬을 돕습니다. 그래도 접근 권한, feature freshness, source 가용성, 입력 schema 검사는 필요합니다.

### Upstream feature pipeline 자동화
Feature 계산을 더 큰 Lakeflow pipeline 또는 예약 job의 일부로 운영할 수 있습니다. Source pipeline은 raw record를 수집하고 정제하고 재사용 feature를 계산해 거버넌스 관리 table에 씁니다. Downstream training job은 training set을 만들고 후보를 적합하며 평가 후 model artifact를 기록합니다. Feature 갱신 완료 뒤 training이 시작되고 알려진 feature snapshot 또는 시간 구간을 사용하도록 dependency를 정의합니다.

Incremental pipeline에는 늦거나 정정된 source event 처리 정책이 필요합니다. Streaming source가 ingestion table에 쓰고 이를 feature 계산에 사용할 수 있습니다. Backfill은 과거 feature 값을 바꾸어 이후 생성될 training set을 변경할 수 있습니다. Run에 source version 또는 training 기간을 기록합니다. Online use에서는 event time과 시스템에서 데이터를 이용할 수 있게 된 시각이 같은지 확인합니다.

Feature pipeline에도 data-quality 검사가 필요합니다. 필수 entity, null 비율, timestamp 범위, 고유성, 현실적인 값 범위를 확인합니다. Pipeline 실행은 성공해도 input이 업무 가정을 위반하면 잘못된 feature table을 만들 수 있습니다. Feature가 빠졌을 때 training set이 입력을 거부할지, null을 유지할지, 문서화된 fallback을 적용할지 정합니다. 가능한 경우 inference에서도 같은 정책을 사용합니다.

### Permission과 생명주기 경계를 명확히
Feature 정의가 보호된 Unity Catalog table을 참조할 수 있습니다. Pipeline 실행 user 또는 service는 source와 destination에 적절한 권한을 가져야 합니다. Model training과 serving principal이 서로 다를 수 있습니다. Notebook owner는 job 또는 endpoint identity보다 넓은 권한을 가질 수 있으므로 release 전에 production identity로 시험합니다.

필요한 격리를 위해 development, staging, production feature 자산을 구분합니다. Staging pipeline은 staging catalog에 임시 model과 table을 등록하고 test한 뒤 제거할 수 있습니다. Production은 승인된 code 및 알려진 source 정의를 사용합니다. Catalog governance를 우회하려고 production 데이터를 개인 경로에 복사하지 않습니다.

| 단계 | Feature Engineering 책임 | 검증 근거 |
|---|---|---|
| Feature 정의 | Entity, source, 계산, 시간 의미 지정 | Schema와 key 검사 |
| Training set 생성 | Label을 등록 feature 정의와 결합 | Point-in-time 동작 및 행 수 |
| Model 학습 및 logging | Training set lineage를 model에 저장 | Run parameter, metric, artifact URI |
| Batch scoring | Lookup에 feature metadata 재사용 | Input key, timestamp, output 건수 |
| Source pipeline 갱신 | 현재 feature value 게시 | Freshness, null, 분포 검사 |

## 실제 적용
Marketplace의 labeled training DataFrame에는 `customer_id`, `label_time`, `churned`가 있습니다. Feature View는 customer key와 event timestamp를 사용해 30일 구매 수를 정의합니다. 팀은 training set을 만든 뒤 load하고 model을 적합한 다음 같은 training-set object로 model을 logging합니다.

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()
training_set = fe.create_training_set(
    df=labels,
    features=[purchase_count_30d],
    label="churned",
    exclude_columns=["customer_id", "label_time"],
)
training_df = training_set.load_df()
model = fit_classifier(training_df)

fe.log_model(
    model=model,
    artifact_path="churn_model",
    flavor=mlflow.sklearn,
    training_set=training_set,
    registered_model_name="ml.churn.customer_churn",
)
```

Full run 전에 label DataFrame의 entity 및 time field가 고유한지, feature 정의가 등록됐는지, serving identity가 필요한 online 값을 읽을 수 있는지 확인합니다. Join된 feature sample을 알려진 과거 snapshot과 비교합니다. 나중의 검토자가 모델이 어떤 feature 상태를 봤는지 설명할 수 있도록 MLflow에 data 기간 및 source pipeline version을 기록합니다.

:::predict 학습 세트는 재사용 가능한 특성 정의를 사용하지만 자동화 작업이 모델 조회에서 기대하는 것과 다른 키 스키마로 새 특성 테이블을 기록합니다. 재학습 전에 어떤 계약을 확인해야 할까요?
특성 정의의 엔터티 키, 출력 열, 자료형, 시간 의미를 학습 세트 및 조회 계약과 비교합니다. 관리되는 정의나 파이프라인에서 불일치를 해결하고 후보를 다시 만들기 전에 생성된 레코드를 검증합니다.
:::

### 사례 검토: 정의부터 사용까지 특성 추적하기

작업 수준에서는 특성 파이프라인이 정상이어도 모델 계약은 깨질 수 있습니다. 특성 정의, 상위 입력, 구체화된 출력, 학습 세트 조회를 하나의 계보로 추적합니다. 작업 상태가 성공이라는 것은 작업이 완료됐다는 뜻이지, 소비자가 기대하는 키와 스키마로 출력이 만들어졌다는 뜻은 아닙니다. 값비싼 학습을 시작하기 전에 출력 열과 자료형을 특성 정의와 비교하고 일부 엔터티 레코드를 확인합니다.

상위 정의가 바뀌면 어떤 하위 테이블과 모델이 이를 사용하는지 확인합니다. 의도한 계약이 맞다면 재사용 가능한 정의와 테스트를 같은 검토된 변경에서 업데이트합니다. 그런 다음 승인된 대상으로 특성 파이프라인을 실행하고 생성된 레코드를 살펴봅니다. 학습 세트 생성에는 지원되는 특성 클라이언트를 사용하고 계보에 필요한 특성 메타데이터를 보존합니다. 특성 자산을 읽거나 수정해야 하는 팀과 작업에만 권한을 부여합니다. 이전 모델이 기존 정의에 계속 의존한다면 수명 주기 담당자가 폐기를 승인할 때까지 호환 경로를 유지합니다. 릴리스 기록에는 정의, 파이프라인 실행, 생성된 테이블, 소비 모델 버전을 명시합니다. 이렇게 하면 노트북이나 성공 작업 표시만으로 전체 데이터 계약을 대표하지 않고 특성 변경을 추적할 수 있습니다.

```oca-lab
{
  "id": "dbmlp-16b-feature-contract",
  "type": "branch",
  "title": "재학습 전에 특성 계약 추적",
  "start": "contract",
  "nodes": {
    "contract": {
      "prompt": "학습 세트 정의는 `customer_id` 키를 사용하고 숫자형 `account_age_days`를 생성합니다. 자동화 테이블은 이제 `account_key`를 사용하고 문자열을 저장합니다. 소유자가 먼저 확인해야 할 것은 무엇인가요?",
      "choices": [
        {
          "label": "등록된 정의, 테이블 스키마, 엔터티 키, 모델 조회 계약을 비교하고 의도된 변환을 확인합니다.",
          "verdict": "best",
          "outcome": "새 학습 세트를 만들기 전에 호환되지 않는 필드를 분리할 수 있습니다.",
          "explain": "키 정체성과 자료형은 학습 및 추론에서 사용하는 특성 계약의 일부입니다.",
          "next": "lineage"
        },
        {
          "label": "모델이 새 스키마를 추론하도록 가장 최신 테이블을 대상으로 재학습합니다.",
          "verdict": "avoid",
          "outcome": "재학습해도 서빙에서 값을 어떻게 조회할지 해결되지 않은 채 불일치가 모델에 들어갈 수 있습니다.",
          "explain": "새 모델을 만든다고 서로 다른 키나 자료형이 같아지지는 않습니다."
        }
      ]
    },
    "lineage": {
      "prompt": "스키마는 수정했지만 하위 모델은 여전히 이전 특성 정의를 기록합니다. 새 모델을 게시하기 전에 가장 명확한 근거를 제공하는 검사는 무엇인가요?",
      "choices": [
        {
          "label": "새 테이블의 최근 수정 시간만 확인합니다.",
          "verdict": "avoid",
          "outcome": "최신 여부는 보이지만 계보와 실제 모델 의존성은 여전히 알 수 없습니다.",
          "explain": "최근 테이블이라도 잘못된 원본이나 계약을 사용했을 수 있습니다."
        },
        {
          "label": "학습 세트 생성과 모델 메타데이터를 통해 특성 정의를 추적한 다음 알려진 엔터티 키로 시험합니다.",
          "verdict": "best",
          "outcome": "수정된 계약에서 기록된 의존성과 조회 동작을 모두 검증할 수 있습니다.",
          "explain": "계보와 대표 키 조회를 함께 확인하면 관리되는 정의와 실제 사용을 연결할 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Notebook마다 같은 feature 계산을 복제합니다.** 거버넌스가 적용된 재사용 feature 정의를 사용합니다.
- **시간 변화 feature의 label timestamp를 빼버립니다.** Point-in-time join에 관측 시각이 필요합니다.
- **Training-set metadata 없이 model을 logging합니다.** 적합하면 Feature Engineering model logging 경로를 사용합니다.
- **필수 entity 또는 request source 열을 빠뜨립니다.** Training set 생성 전에 schema를 검증합니다.
- **개발자 권한을 production 접근의 증거로 사용합니다.** Pipeline과 serving identity를 별도로 시험합니다.
- **Backfill과 늦은 데이터를 무시합니다.** Source 기간 및 수정이 학습 행에 미치는 영향을 기록합니다.
:::

:::exam-lens 시험 초점
- Feature View가 재사용 feature와 dependency를 정의하는 방법을 설명합니다.
- Labeled data에 `FeatureEngineeringClient.create_training_set`을 적용합니다.
- Point-in-time join에 필요한 entity 및 time column을 식별합니다.
- Training set으로 model을 logging해 feature lineage를 보존합니다.
- 자동 feature refresh, training, validation, deployment를 통제된 workflow로 연결합니다.
:::

## 요약
- Feature View는 entity, source, 계산, time semantics를 재사용 정의로 제공합니다.
- Training set은 entity key와 label 시각에 맞춰 point-in-time feature를 결합합니다.
- Training metadata를 모델과 함께 기록해 batch scoring lineage를 지원합니다.
- Source freshness, late data, 권한, 데이터 품질을 자동 workflow에서 검증합니다.
