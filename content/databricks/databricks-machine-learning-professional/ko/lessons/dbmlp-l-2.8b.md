---
id: dbmlp-l-2.8b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.8
lang: ko
title: Inference 기록을 성숙한 결과 label과 연결
summary: Inference record를 실제 결과에 연결하고 label maturity를 고려해 불완전한 cohort를 모델 실패로 해석하지 않습니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-requests-responses
  title: Inference tables for model serving
  checked: '2026-12-19'
  expect:
  - request and response
  - inference tables
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
  title: Data profiling
  checked: '2026-12-19'
  expect:
  - inference tables
  - model quality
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
구독 회사는 유지 할인 제공에 churn 모델을 사용합니다. 모델 점수는 즉시 나오지만 고객 결과는 몇 주 뒤에야 알 수 있습니다. 운영 dashboard에는 최근 prediction이 기록되는데 품질 chart는 비어 있습니다. ML 책임자는 inference 기록을 성숙한 outcome과 연결하고 불완전한 label을 모델 실패로 오해하지 않아야 합니다.
:::

## 알아야 할 내용
### Inference table은 요청 및 응답 근거 보존
Model Serving inference table은 지원되는 endpoint의 요청 및 응답 데이터를 저장할 수 있습니다. 팀은 모델에 무엇을 보내고 어떤 결과를 받았는지 조사할 수 있습니다. 이 기록은 debugging, 사용 분석, 후속 품질 monitoring을 지원하지만 업무상 올바른 label을 자동으로 제공하거나 모든 요청에 label이 생긴다고 보장하지 않습니다.

요청을 outcome과 join할 수 있도록 기록을 설계합니다. 안정적인 application ID 또는 event key가 필요할 수 있습니다. 고유 key가 있는데 근사 timestamp만으로 join하지 않습니다. 식별자에 개인 또는 민감정보가 포함되면 조직이 승인한 접근 제어, 보존 기간, 데이터 최소화 정책을 적용합니다. Request payload에 민감 field가 있을 수 있으므로 monitoring 데이터에도 거버넌스가 필요합니다.

무엇이 기록되고 table이 어디에 저장되며 누가 조회할 수 있고 어떻게 관리되는지 확인합니다. Endpoint inference logging의 지원 동작과 permission은 구성 문제입니다. 관리자 query는 성공해도 monitoring job identity가 table 또는 label source에 접근할 grant가 없으면 실패할 수 있습니다. Pipeline에 필요한 최소 권한만 부여합니다.

### Label에는 성숙 기간이 있음
많은 outcome은 prediction보다 나중에 도착합니다. Default, fraud 결과, churn, 배송 완료는 확정까지 며칠 또는 몇 주가 걸릴 수 있습니다. Label이 성숙하기 전에 최신 prediction을 평가하면 누락 outcome을 잘못 계산하거나 오해를 일으키는 품질 추세를 만들 수 있습니다. 업무 절차와 source system의 확정 동작에서 관측 지연을 정합니다.

Prediction timestamp와 label event timestamp를 구별합니다. Prediction 시각은 모델이 판단한 시점이고 label timestamp는 outcome을 이용할 수 있게 된 시각 또는 확정 시각입니다. 나중에 채워진 label은 이전 cohort의 기록을 갱신할 수 있습니다. 분석을 scoring 시각과 label 시각 중 어느 기준으로 그룹화할지 문서화합니다. Serving 날짜별 모델 품질을 알고 싶으면 mature label을 원래 prediction cohort에 다시 연결합니다.

재현할 수 있는 label 정의를 사용합니다. 예를 들어 계정 폐쇄가 정해진 기간 내 발생하면 churn으로 볼 수 있지만 재활성화, 불완전 기록, 아직 기간이 끝나지 않은 계정을 어떻게 처리할지 정의해야 합니다. 아직 성숙하지 않은 관측값은 quality 분모에서 제외하고 음성 결과로 세지 않습니다. Source system에서 제공하면 `pending`, `finalized`, `excluded` 같은 label 상태를 명시적으로 보존합니다.

### 품질 추세에는 맥락과 slice가 필요
Aggregate metric은 특정 segment의 회귀를 숨길 수 있습니다. 모집단별 관측 수가 충분하면 model version, 의미 있는 feature slice, 지역, 상품, channel별 품질을 비교합니다. 무작위 변동이 실제 alert처럼 보일 만큼 slice를 많이 만들지 않습니다. Cohort 최소 크기와 업무상 segment 의미를 명시합니다.

Data profiling은 시간 창에 따른 metric을 계산하고 분포 또는 outcome을 비교할 수 있습니다. 적합한 timestamp와 label 열로 profile을 구성합니다. Inference data가 metric 정의에 필요한 열을 갖는지 확인합니다. Custom quality measure가 필요하다면 계산식과 null 처리를 문서화합니다. 같은 입력 snapshot에서 반복 가능한 monitoring query를 사용합니다.

Input drift를 측정된 모델 품질로 간주하지 않습니다. Drift는 label보다 일찍 감지될 수 있지만 prediction이 맞는지 알려주지 않습니다. 반대로 label 생성 절차나 의사결정 정책이 바뀌면 입력 분포가 안정되어도 품질 metric이 바뀔 수 있습니다. 두 신호를 모두 감시하고 각각 무엇을 측정하는지 밝힙니다.

| 데이터 field 또는 metric | 의미 | 운영상 질문 |
|---|---|---|
| Request timestamp | 모델이 입력을 받은 시각 | 어느 serving cohort에서 prediction이 생겼는가 |
| Model version | 응답을 만든 모델 | 릴리스가 품질 또는 latency를 바꾸었는가 |
| Prediction | 실제 outcome을 알기 전 모델 출력 | 당시 시스템은 무엇을 결정했는가 |
| Label 및 label timestamp | 관측 outcome과 이용 가능 시각 | 평가할 만큼 cohort가 성숙했는가 |
| Feature slice | 기록 그룹에 쓸 segment | 특정 모집단이 영향을 받는가 |

## 실제 적용
Data owner는 각 serving 요청을 안정된 case ID에 연결하고 inference table의 접근 및 보존 정책을 문서화합니다. 예약 pipeline은 정해진 기간의 inference record를 읽고 확정 outcome과 join합니다. Outcome horizon에 도달하지 않은 record는 제외합니다. 감사가 가능하도록 scoring 날짜와 label 확정 날짜를 모두 기록합니다.

```sql
SELECT
  i.model_version,
  DATE(i.request_time) AS scoring_day,
  i.region,
  COUNT(*) AS mature_cases,
  AVG(CASE WHEN i.prediction = o.actual_outcome THEN 1.0 ELSE 0.0 END) AS accuracy
FROM inference_records AS i
JOIN finalized_outcomes AS o
  ON i.case_id = o.case_id
WHERE o.finalized_at <= current_timestamp()
  AND i.request_time < current_timestamp() - INTERVAL 30 DAYS
GROUP BY i.model_version, DATE(i.request_time), i.region;
```

이 query는 예시입니다. Label horizon, join key, metric, timestamp 의미, interval은 업무 정의에 맞춰야 합니다. 불균형 task에는 binary accuracy가 적절하지 않을 수 있습니다. Model owner는 review 처리량에서의 recall, calibration 또는 비용 가중 metric을 선택할 수 있습니다. Metric 정의와 threshold는 business owner가 승인해야 합니다.

Monitoring job은 성숙 cohort를 version 및 segment별로 비교합니다. 표본 크기를 볼 수 있도록 metric과 함께 count를 포함합니다. 중복 case ID, 누락 label, 예상하지 못한 version 값도 확인합니다. Outcome source의 status code가 바뀌면 새 값을 조용히 음성 outcome으로 취급하지 않고 data-quality 검사에서 pipeline을 실패시킵니다.

품질 저하 alert는 영향 cohort, model version, 행 수, label maturity, owner 참조를 제공합니다. 첫 대응자는 label feed 지연, segment 표본 수, 배포 또는 정책 변경을 조사합니다. 빈 chart만으로 재학습을 trigger하지 말고 원인 진단 후 결정합니다.

:::predict 배송 전에 소포 하나에 대해 예측 두 건이 생성됐습니다. 소포 ID로 조인하면 최종 배송 이벤트가 두 번 반환됩니다. 한 행을 삭제해도 괜찮을까요?
먼저 평가 단위를 정의합니다. 예측 건별 점수라면 두 행 모두 유효할 수 있습니다. 출고 시 제시한 예상치를 평가한다면 해당 시점에 실제로 표시된 예측을 선택하고 버전과 타임스탬프를 보존합니다.
:::

```oca-lab
{
  "id": "dbmlp-2.8b-review",
  "type": "branch",
  "title": "지연된 결과 추적",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "출고 화면에는 첫 번째 예측이 표시됐고 한 시간 뒤 수정된 예측이 도착했습니다. 출고 시점의 약속을 평가하려면 어떤 예상치를 사용해야 할까요?",
      "choices": [
        {
          "label": "배송에 더 가까운 예측을 선택합니다.",
          "verdict": "avoid",
          "outcome": "점수 계산에 사후 정보가 반영됩니다.",
          "explain": "관측된 오류를 기준으로 선택하면 결과를 사용해 어떤 예측을 평가할지 정하게 됩니다."
        },
        {
          "label": "기록된 화면 이벤트를 사용해 첫 번째 예측을 선택합니다.",
          "verdict": "best",
          "outcome": "점수가 원래 약속을 평가합니다.",
          "explain": "나중 예측에는 고객이 예상치를 봤을 때 알 수 없던 정보가 들어갔습니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "배송된 소포 중 일부는 재시도 뒤 최종 이벤트가 똑같이 두 번 기록됐습니다. 점수를 계산하기 전에 무엇을 해야 할까요?",
      "choices": [
        {
          "label": "이벤트 ID를 확인하고 중복이 확실한 이벤트는 하나만 남깁니다.",
          "verdict": "best",
          "outcome": "출고 건마다 한 번씩 반영됩니다.",
          "explain": "중복 결과 행을 그대로 두면 재시도된 배송의 가중치가 커집니다."
        },
        {
          "label": "이벤트가 두 번 도착했으므로 두 복사본을 모두 유지합니다.",
          "verdict": "avoid",
          "outcome": "재시도된 소포가 두 번 계산됩니다.",
          "explain": "재시도 기록은 배송 한 건을 두 번째로 전송한 사실을 나타냅니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **최근 누락 label을 나쁜 prediction으로 셉니다.** 미성숙 outcome을 제외하거나 상태로 표시합니다.
- **느슨한 timestamp로 join합니다.** 안정된 key를 쓰고 중복을 검사합니다.
- **현재 model version만 기준으로 품질을 그룹화합니다.** 각 prediction을 만든 version을 보존합니다.
- **Input drift를 outcome 품질 대신 사용합니다.** 두 신호가 답하는 질문은 다릅니다.
- **민감한 request 데이터를 무시합니다.** Inference table에 접근, 보존, 최소화 통제를 둡니다.
- **Cohort count 없이 metric을 보고합니다.** 분모 및 label maturity 근거를 함께 둡니다.
:::

:::exam-lens 시험 초점
- Inference table이 요청 및 응답 분석을 지원하는 방식을 설명합니다.
- Scoring 시각과 label 이용 가능 시각을 구별합니다.
- 품질 계산에서 미성숙 label을 제외합니다.
- 충분한 표본으로 model version 및 의미 있는 slice별 품질을 분석합니다.
- Feature drift와 측정된 prediction 품질을 분리합니다.
:::

## 요약
- Inference record는 요청을 실제 outcome과 연결할 식별자 및 시각을 보존해야 합니다.
- Label의 성숙 기간과 정의를 적용하고 미성숙 cohort를 분모에서 제외합니다.
- Prediction 분포와 실제 결과 기반 품질은 서로 다른 신호입니다.
- Version 및 slice별로 count와 label coverage를 함께 보고합니다.
- 민감한 inference 데이터의 접근과 보존을 관리합니다.
