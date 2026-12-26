---
id: dbmlp-l-2.5
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.5
lang: ko
title: 데이터 및 모델 모니터링에 적합한 profile 선택
summary: 테이블의 시간 및 예측 정보에 맞는 profile을 고르고 모델 품질 모니터링과 endpoint 상태 관리를 구분합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/sap/en/create-lakehouse-monitor
  title: Create a monitor using the Databricks UI
  checked: '2026-12-19'
  expect:
  - Time series profile
  - Inference profile
  - Snapshot profile
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - profile metrics table
  - drift metrics table
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/deployment-guide/observability
  title: Design observability strategy
  checked: '2026-12-19'
  expect:
  - Inference tables
  - Endpoint health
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
전력 회사는 수요 예측 모델과 실시간 정전 분류기를 운영합니다. 분석팀은 데이터 품질을 감시하고, 일별 고객 수요를 비교하며, 결과 label이 도착한 뒤 분류 동작을 측정하고, serving 요청이 느려지는지도 확인하려 합니다. 처음에는 일반 테이블 하나에 monitor를 만들려 하지만 모든 분석에 필요한 timestamp, prediction, model 식별자를 그 테이블에서 찾을 수 없습니다. ML 운영자는 테이블별 profile을 선택하고 endpoint 상태와 통계적 모델 모니터링을 분리해야 합니다.
:::

## 알아야 할 내용
### Snapshot profile은 특정 시점의 테이블을 설명
Snapshot profile은 테이블 전체 특성을 묻는 Delta table 또는 view에 적합합니다. 현재 snapshot과 비교 기준 사이의 행 수, null 비율, 숫자 요약, 범주 분포가 달라졌는지 찾을 수 있습니다. 질문에 맞춰 레코드를 연속된 시간 창으로 나눌 필요가 없는 특정 시점의 테이블에 사용합니다.

Snapshot monitoring은 현재 테이블의 데이터 품질과 분포를 점검하는 데 유용합니다. metric이 매일 어떻게 바뀌는지 또는 특정 모델 버전의 prediction이 시간에 따라 저하되는지 자체적으로 답하지는 않습니다. 그런 질문에는 시간 및 모델 맥락을 유지하는 열과 profile이 필요합니다.

### Time-series profile에는 사용할 수 있는 timestamp가 필요
Time-series profile은 시간에 따른 값을 모니터링합니다. 테이블에는 timestamp 열이 있어야 하며 monitor는 시간 granularity에 맞춰 데이터를 window로 나눕니다. Timestamp는 분석하려는 관측 시각을 나타내야 합니다. Batch가 늦게 도착한다면 모니터링 window를 event time, processing time 또는 다른 문서화된 정의 중 어느 기준으로 만들지 정합니다.

시간 창을 사용하면 최근 기간을 기준 기간 또는 연속 기간과 비교할 수 있습니다. Window 크기는 데이터 주기에 맞춥니다. 하루에 행 하나가 있는 수요 테이블은 일별 또는 주별 분석을 지원할 수 있습니다. Timestamp가 없거나 형식이 잘못되면 유용한 시간 추세를 만들 수 없습니다. Monitor 생성 전에 timestamp 형식과 값의 범위를 확인합니다.

### Inference profile은 예측을 label과 연결
Inference profile은 분류 또는 회귀 모델이 만든 prediction이 들어 있는 테이블을 대상으로 합니다. 테이블에는 timestamp, model ID, 모델 입력 또는 feature, prediction 열이 있어야 합니다. 정답 label이 나중에 도착하면 해당 열을 포함할 수 있습니다. Model ID가 있어야 서로 다른 모델 버전의 prediction을 구별할 수 있습니다.

결과가 나중에 들어오는 상황에서는 우선 inference table로 prediction 및 feature 분포를 감시할 수 있습니다. Label을 조인하거나 기록한 뒤 시간에 따른 모델 성능을 평가할 수 있습니다. 예측값을 실제 label인 것처럼 취급하지 않습니다. 늦게 들어온 label을 원래 prediction에 연결하는 방법과 최초 평가 뒤 관측값이 수정될 수 있는지도 정의합니다.

Profile 유형에 따라 필요한 구성이 다릅니다. Time-series에는 timestamp와 granularity를 지정합니다. Inference에는 여기에 문제 유형, prediction 열, model ID, 선택적 label 열이 더 필요합니다. Monitor 대상 테이블에 실제 존재하는 열을 선택합니다. 설정이 틀리면 monitor job은 성공해도 결과가 비어 있거나 의미가 잘못될 수 있습니다.

### Monitor 출력과 담당자를 이해
Lakehouse Monitoring은 Databricks SQL 또는 notebook에서 조회할 수 있는 metric table을 만듭니다. Profile metric은 모니터링 대상 데이터를 설명합니다. Drift metric은 monitor 구성에 따라 현재 window를 비교 window 또는 기준선과 대조합니다. 사용자 정의 metric으로 업무별 측정값을 추가할 수 있습니다. Slice 표현식은 선택한 feature 값이나 segment별 분석을 허용하지만 slice를 늘릴수록 결과 행이 많아집니다.

출력 테이블은 Unity Catalog schema에 생성되고 소유자가 있습니다. Data scientist와 이해관계자가 읽을 권한을 명시적으로 부여합니다. Dashboard나 alert가 이 테이블을 사용할 수 있지만 monitor와는 별도 객체입니다. Monitor 갱신, dashboard 해석, alert 대응, metric table 접근 권한의 담당자를 각각 정합니다.

갱신 주기는 모니터링 질문에 맞춥니다. 매일 실행되는 batch 모델은 입력 데이터가 들어온 뒤 매일 갱신해야 할 수 있습니다. 실시간 모델은 inference 데이터를 계속 쓸 수 있지만 monitoring metric은 여전히 batch로 계산할 수 있습니다. 나중에 갱신되는 테이블 profile로 endpoint의 실시간 latency나 error를 추정하지 말고 serving observability로 감시합니다.

| Profile | 적합한 테이블 | 주요 구성 | 일반적인 질문 |
|---|---|---|---|
| Snapshot | 현재 Delta table 또는 view | 기준선 또는 비교 구성 | 현재 테이블 분포나 완전성이 달라졌는가 |
| Time series | Timestamp가 있는 관측값 | Timestamp 열과 시간 granularity | 시간 창별 metric이 어떻게 다른가 |
| Inference | 모델 scoring에서 나온 prediction 기록 | Timestamp, model ID, prediction, 문제 유형, 선택적 label | 배포 모델의 입력과 품질이 어떻게 바뀌는가 |
| Endpoint health monitoring | Serving endpoint telemetry | Endpoint 및 인프라 metric | 요청이 느리거나 실패하거나 비정상적으로 늘었는가 |

## 실제 적용
수요 예측 테이블에는 `forecast_date`와 실제 수요가 있습니다. 팀은 Time-series profile을 만들고 `forecast_date`를 timestamp로 선택한 뒤 모델 일별 출력과 보고 주기에 맞는 granularity를 지정합니다. 정전 분류기는 요청 시각, model ID, feature, 예측 확률을 기록한 inference table을 쓰고 운영팀이 나중에 incident label을 조인합니다. 해당 테이블에는 올바른 prediction 및 label 열을 설정한 Inference profile을 적용합니다.

첫 refresh 뒤 팀은 profile 및 drift metric table을 살펴봅니다. 행 수, 시간 범위, model ID, 예상 과거 기간의 label 열이 채워졌는지 확인합니다. 업무상 중요한 service region의 slice는 값이 완전하고 거버넌스가 적용되는지 확인한 후 추가합니다. 이해관계자는 dashboard에서 metric table을 조회하고, endpoint 상태는 별도의 serving metric view에서 봅니다.

```sql
SELECT
  window.start AS window_start,
  column_name,
  avg,
  percent_null
FROM main.monitoring.outage_profile_metrics
WHERE column_name IN ('predicted_probability', 'temperature')
ORDER BY window_start DESC;
```

예시는 monitor를 처음 refresh한 뒤 실행할 수 있는 query 형태를 보여줍니다. 실제 테이블과 열 이름은 monitor 구성과 profile에 따라 달라집니다. 운영자는 production dashboard를 만들기 전에 monitor 출력에서 실제 schema를 확인합니다. Dashboard query는 누락 또는 지연된 window를 명시적으로 처리해 오래된 값을 최신값처럼 보여주지 않도록 합니다.

배포 상태에 대해서는 운영팀이 endpoint 가용성, 요청량, latency, error rate를 따로 감시합니다. 데이터 분포가 안정적이어도 느린 endpoint는 서비스 문제를 일으킬 수 있습니다. Endpoint는 정상이어도 drift 경보가 모델 문제를 나타낼 수 있습니다. Incident 절차는 각 alert를 해당 유형을 진단할 담당자에게 전달합니다.

### 사례: 차트를 해석하기 전에 프로필 검증

위험 팀은 추론 테이블의 품질 차트가 비어 있어 모니터링이 중단됐다고 생각합니다. 최신 프로필 실행은 성공했지만 선택한 타임스탬프 열은 요청 이벤트 시각이 아니라 수집 시각이고 최신 기간의 레이블도 불완전합니다. 분석가는 프로필 유형, 원본 테이블의 행 단위, 선택된 타임스탬프, 예측 및 레이블 열, 가장 최근 완료 실행, 지표 테이블 타임스탬프를 확인합니다. 이로써 표시 지연, 프로필 설정 문제, 적격 레이블의 실제 부재를 구분합니다.

각 행이 모델 요청 하나를 나타내고 테이블에 예측 및 지연 결과 필드가 있으므로 팀은 추론 프로필을 유지합니다. 검토된 설정에서 타임스탬프 선택을 수정하고 예상 레이블 지연을 기록하며 문서화된 조회 기간에 원하는 이력이 들어가는지 확인합니다. 그런 다음 정확도를 해석하기 전에 채널별 행 수와 레이블 완전성을 비교합니다. 성숙한 레이블이 적은 작은 채널 구간은 갑작스러운 모델 실패 근거가 아니라 불확실한 결과로 보고합니다. 대시보드는 결과 지표에서 갱신하지만 지표 테이블은 계속 조회 가능한 근거로 유지합니다.

검토 기록에는 프로필 유형, 원본 행 단위, 기준 참조, 시간 구간, 구간 정의, 마지막 성공 실행, 건수, 레이블 이용 가능 여부를 포함합니다. 성공 실행 뒤에도 차트가 비어 있으면 모델을 바꾸기 전에 소유자가 생성된 프로필 및 드리프트 지표 행과 선택 열을 확인합니다. 지표가 표시되지 않는 것은 드리프트 없음 또는 오류 없음과 같지 않습니다. 모니터링 설정과 비즈니스 성능은 따로 평가해야 합니다.

:::predict 추론 프로필 실행은 성공했지만 품질 차트는 비어 있습니다. 선택한 타임스탬프는 수집 시각이고 이번 주 레이블 중 성숙한 것은 31%뿐입니다. 모니터링이 멈췄다고 결론 내리기 전에 분석가가 확인해야 할 것은 무엇인가요?
프로필 유형과 원본 행 단위, 이벤트 시각 열, 예측 및 레이블 선택, 최신 지표 테이블 시각, 조회 기간, 레이블 범위를 확인합니다. 레이블 지연이나 잘못된 타임스탬프를 사용하는 성공 실행은 모니터링 중단을 증명하지 않은 채 품질 보기를 불완전하게 만들 수 있습니다.
:::

:::warning 흔한 실수
- **시간 창 질문에 Snapshot profile을 사용합니다.** 관측 의미에 맞는 timestamp로 Time-series profile을 선택합니다.
- **Model identity 없이 Inference profile을 만듭니다.** 배포 버전별 metric 귀속을 위해 model ID를 보존합니다.
- **Label 누락을 모델 오류로 간주합니다.** Label 지연과 아직 관측되지 않은 결과를 구별합니다.
- **Endpoint 상태를 모델 품질의 대리값으로 사용합니다.** 인프라와 예측 품질을 별도 신호로 감시합니다.
- **가능한 모든 slice를 추가합니다.** 운영 또는 공정성 질문에 필요한 slice부터 시작합니다.
- **출력 schema를 확인하지 않고 가정합니다.** Alert와 dashboard 생성 전에 metric table을 조사합니다.
:::

:::exam-lens 시험 초점
- Snapshot, Time-series, Inference profile을 소스 테이블과 분석 질문에 맞춥니다.
- Inference profile에서 필요한 timestamp, model ID, prediction, label 열을 식별합니다.
- Profile 및 drift metric table이 dashboard와 alert를 지원하는 방식을 설명합니다.
- 모델 동작 metric과 endpoint 인프라 metric을 구별합니다.
- 데이터 주기 및 사용 사례에 맞는 시간 granularity, 갱신 주기, feature slice를 선택합니다.
:::

## 요약
- Snapshot은 한 시점의 테이블 특성, Time-series는 시간별 변화, Inference는 prediction과 결과를 분석합니다.
- Timestamp와 model 식별자를 포함해 테이블 및 profile을 올바르게 구성합니다.
- Label이 늦게 들어오면 prediction과 실제 결과를 분리해 해석합니다.
- Monitor metric table의 schema와 refresh 상태를 확인한 후 dashboard를 만듭니다.
- Endpoint 상태와 모델 품질은 서로 다른 신호와 담당자로 관리합니다.
