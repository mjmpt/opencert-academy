---
id: dbmlp-l-2.5b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.5
lang: ko
title: Profile, baseline, window, slice 선택
summary: 테이블 구조와 비교 질문에 따라 profile, 기준 집단, 시간 단위, slice를 정해 모니터링 결과를 해석합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
  title: Data profiling
  checked: '2026-12-19'
  expect:
  - baseline table
  - time windows
  - slices
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - profile metrics table
  - drift metrics table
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
지역 은행은 prediction, timestamp, account segment, 나중에 도착하는 label이 있는 inference table을 모니터링합니다. 전체 precision은 안정적이지만 risk 팀은 특정 channel의 변화를 의심합니다. 현재 입력이 승인된 validation 집단과 달라졌는지도 알아야 합니다. Data scientist는 각각의 질문에 맞는 profile 유형, baseline, 시간 창, slice를 선택해야 합니다.
:::

## 알아야 할 내용
### 테이블의 의미에 맞게 profile 선택
Data profiling은 table을 요약하거나, 시간에 따른 데이터를 추적하거나, inference record를 분석할 수 있습니다. Time-series 구조가 없는 table은 snapshot profile에 맞습니다. Refresh 때 table 데이터의 metric을 계산합니다. Time-series profile은 timestamp 열을 사용해 설정된 시간 창별 metric을 만듭니다. Inference profile은 timestamp, 입력 feature, prediction, 선택적 ground-truth label을 포함한 요청 행을 분석합니다. Prediction과 label 열을 제공하면 모델 품질을 계산할 수 있습니다.

Table 이름만 보고 profile을 선택하지 않습니다. 행의 단위와 실제 열을 조사합니다. `model_features`라는 이름이라도 정적 snapshot, time-series feature table, 요청 데이터일 수 있습니다. 한 행이 prediction이 포함된 endpoint 호출이라면 일반 snapshot보다 inference profile이 적절합니다. 일별 feature 집계만 있다면 time-series profile을 고려합니다.

용어는 변경되어 왔습니다. 현재 Databricks 문서는 기능을 Data profiling이라고 부르며 과거 Lakehouse Monitoring으로 알려졌다고 설명합니다. 시험 목표에는 이전 명칭이 남을 수 있습니다. 다른 제품 기능이라고 오해하지 말고 현재 profile 유형과 metric 출력을 시험 용어에 대응시킵니다.

### 비교 질문에 맞는 baseline 선택
Baseline table은 validation set 또는 신중하게 선택한 training 기간처럼 알려진 기준 모집단을 나타냅니다. Drift metric은 현재 데이터를 이 기준과 비교할 수 있습니다. Inference profile에서는 모니터링할 모델의 학습 또는 validation 데이터가 적합할 수 있지만, 목표 비교 모집단을 나타내고 열 구성이 호환되는지 확인해야 합니다.

Baseline은 “현재 데이터가 이 기준과 어떻게 다른가?”라는 질문에 답합니다. 연속 window 비교는 “현재 기간이 직전 기간에서 어떻게 바뀌었는가?”를 묻습니다. 두 비교는 목적이 다릅니다. 계절 workload는 지난주와 달라도 같은 계절의 baseline과는 비슷할 수 있습니다. 최근 feature migration의 영향이 궁금하면 매주 조금씩 변하는 비교보다 migration 전의 고정 reference가 필요할 수 있습니다.

Baseline을 신중하게 정합니다. 오염되었거나 대표성이 없는 baseline은 잘못된 동작을 정상으로 보이게 할 수 있습니다. Training baseline도 현재 운영을 더 이상 반영하지 않는 옛 기간을 포함할 수 있습니다. 생성 시점, 포함 데이터, 갱신 여부를 기록합니다. Baseline을 바꾸면 이후 drift metric의 의미가 달라지므로 monitoring 구성 변경으로 다룹니다.

### 시간 granularity 및 slice 선택
시간 granularity는 행을 window별로 나눕니다. 일별 window는 갑작스러운 문제를 빨리 찾지만 데이터량이 적으면 잡음이 큽니다. 월별 window는 안정적이지만 발견이 늦습니다. 모델 결정 빈도, label 지연, 예상 계절성, 대응 시간에 맞춰 간격을 정합니다. Inference profile은 관련 event 또는 요청 시각을 나타내는 timestamp를 사용하고 지연 label을 일관되게 처리해야 합니다.

Slice는 특정 channel 또는 지역 같은 하위 집단의 metric을 계산합니다. 실제 운영 질문과 연결된 slice를 선택합니다. 한 channel의 고객 유입 과정이 다르면 다른 traffic과 입력 분포 또는 모델 품질이 다를 수 있습니다. Cardinality가 높은 모든 열을 slice로 쓰면 metric 행이 너무 많아지고 dashboard 해석이 어려워집니다. 업무상 중요한 속성 몇 개부터 시작하고 표본이 충분한지 확인합니다.

Inference 분석에서 model ID가 있으면 버전을 비교할 수 있습니다. 적절한 열이 제공되면 해당 ID별로 metric이 계산됩니다. 하지만 각 버전이 비교 가능한 모집단을 받았는지는 별도로 확인해야 합니다. Traffic 배정이 달라졌다면 metric은 모델 품질 외에 고객 구성의 차이를 반영할 수 있습니다.

### Profile 출력 이해
Profile은 profile metrics table과 drift metrics table을 생성합니다. Profile metric에는 열, 시간 window, slice, grouping column 조합별 요약이 들어갑니다. Inference 분석은 label과 prediction 열이 있으면 accuracy 계열 metric을 더할 수 있습니다. Drift metric은 분포 변화 측정값으로 dashboard 시각화 또는 alert에 사용할 수 있습니다.

Metric table은 dashboard와 같은 것이 아닙니다. Table은 조회할 결과를 저장하고 dashboard는 표시 계층이며 별도 주기로 갱신될 수 있습니다. Dashboard가 오래되어 보이면 monitoring이 멈췄다고 결론내리기 전에 최근 profile 실행과 metric table 시각을 봅니다. Metric 행이 없으면 profile 유형, 선택 열, slice 표현식, 데이터 window를 확인합니다.

첫 profile 실행에는 제한된 과거 데이터만 backfill될 수 있습니다. 현재 생성 workflow의 lookback 및 profile 설정을 확인합니다. 장기 추세에 쓰기 전에 과거 데이터가 어느 정도 포함되는지 기대치를 정합니다. Monitor를 오늘 시작했다면 빈 chart가 지난 분기에 drift가 없었다는 뜻은 아닙니다. 당시 관측값이 profiling되지 않았을 수 있습니다.

| 질문 | 기준 또는 그룹 선택 | 해석 시 주의점 |
|---|---|---|
| 지금 table은 어떤 상태인가 | Snapshot profile | 전체 table 요약은 시간 변화를 보여주지 않음 |
| 입력이 시간에 따라 어떻게 바뀌는가 | Time-series profile 및 window | Window 크기는 신속성과 잡음의 절충 |
| 현재 데이터가 승인 reference와 다른가 | Baseline table | Baseline의 품질과 생성 시점이 비교를 정의 |
| Channel별 모델 품질이 다른가 | Label, prediction, channel slice를 포함한 inference profile | 표본량과 label 지연 확인 |

## 실제 적용
은행은 요청 table에 inference profile을 만듭니다. Request timestamp, prediction, 지연 label, model ID, channel slice를 선택합니다. Validation dataset을 baseline으로 등록합니다. 일별 window는 초기 문제를 찾고 월별 보기는 더 안정된 risk 검토를 지원합니다. 팀은 metric 옆에 행 수도 보여 작은 slice로 과도하게 확신하지 않도록 합니다.

Drift chart를 해석하기 전 profile 구성, baseline timestamp, 최근 완료된 run, 시간 window 범위를 확인합니다. Channel metric이 변하면 해당 그룹의 행 수와 label 완전성을 이전 기간과 비교합니다. Campaign 시작으로 모집단이 바뀌었다면 그 맥락을 검토 기록에 넣고 baseline을 몰래 바꾸지 않습니다.

### 사례: 채널 검토에 사용할 기준 선택

모델 소유자가 이번 주 추론 데이터를 직전 주와 비교해 한 유입 채널에서 큰 변화가 있음을 확인합니다. 이 변화는 신규 고객 구성을 바꾼 캠페인과 동시에 발생했습니다. 먼저 모니터가 단기 변화를 찾는지 승인된 기준과의 편차를 탐지하는지 확인해야 합니다. 연속 구간 드리프트는 첫 질문에, 고정된 검증 기준선은 두 번째 질문에 답합니다. 소유자는 둘 중 하나를 해석하기 전에 프로필의 테이블 행 단위, 타임스탬프 의미, 시간대, 구간 경계, 기준선 생성 기간, 슬라이스 표현식을 확인합니다.

채널 슬라이스에는 레이블이 있는 행이 84개뿐이고 전체 테이블은 수천 행입니다. 따라서 정확도 변화는 안정된 추정치처럼 제시하지 말고 행 수와 레이블 완전성을 함께 검토합니다. 팀은 현재 채널을 기준 모집단의 동일 채널과 비교하고 트래픽 배정이 달라졌는지 확인합니다. 기존 기준선을 유지하면서 캠페인 맥락을 문서화합니다. 기준선을 새로 만들면 이후 드리프트 결과의 의미가 달라지므로, 현재 경보를 없애는 용도로 사용하지 말고 검토된 사유와 이전 참조를 보존해야 합니다.

운영자는 지표 구간, 기준선 버전, 슬라이스, 표본 수, 지연 레이블을 기록합니다. 분포 변화가 실제이고 예상된 결과라면 팀은 그 맥락을 주석으로 남기면서 모델 품질 모니터링을 계속할 수 있습니다. 잘못된 슬라이스나 타임스탬프가 원인이라면 프로필 설정을 수정하고 영향을 받은 지표를 다시 생성합니다. 이 과정을 통해 선택한 프로필과 기준이 실제 모니터링 질문에 답하도록 합니다.

:::predict 이번 주 추론 프로필은 캠페인 뒤 큰 채널 변화를 보여주지만, 영향받은 슬라이스에는 레이블이 84개뿐이고 비교는 직전 주와 수행됐습니다. 기준선을 새로 만들기 전에 소유자가 확인할 것은 무엇인가요?
슬라이스 정의, 표본 및 레이블 수, 구간과 타임스탬프 의미, 캠페인 맥락을 확인하고 질문이 단기 변화인지 승인된 고정 기준 대비 편차인지 정합니다. 검토된 변경 사유가 생길 때까지 기존 기준선을 보존합니다. 작은 슬라이스와 캠페인에 따른 구성 변화만으로 모델 성능 저하가 입증되지는 않습니다.
:::

:::warning 흔한 실수
- **Table 이름으로 profile을 선택합니다.** 행의 의미와 실제 열을 확인합니다.
- **매주 이전 주와만 비교합니다.** 고정 reference가 필요한 결정에는 baseline을 씁니다.
- **오래되거나 대표성 없는 baseline을 사용합니다.** 기준 모집단을 문서화하고 검토합니다.
- **표본량에 비해 지나치게 짧은 시간 창을 고릅니다.** 행 수 및 metric 안정성을 봅니다.
- **고 cardinality slice를 너무 많이 만듭니다.** 업무 또는 risk 질문에 연결되는 그룹만 선택합니다.
- **Dashboard 공백을 데이터 부재로 단정합니다.** Profile 실행과 metric table을 직접 확인합니다.
:::

:::exam-lens 시험 초점
- Snapshot, time-series, inference profile을 table 구조에 맞춥니다.
- 질문에 따라 baseline과 연속 window 비교를 선택합니다.
- 데이터량 및 대응 요구에 맞춰 granularity와 slice를 설정합니다.
- 모델 품질 metric에 label 및 prediction이 필요한 경우를 식별합니다.
- Metric table과 dashboard를 구별하고 데이터 coverage를 확인합니다.
:::

## 요약
- Profile은 table 의미에 따라 정하고 이름에 의존하지 않습니다.
- Baseline 비교와 연속 window 비교는 서로 다른 질문에 답합니다.
- Window 크기와 slice는 표본량 및 실제 업무 판단에 맞춥니다.
- Metric table 갱신과 backfill 범위를 확인한 뒤 추세를 해석합니다.
- Model ID 및 label maturity로 버전별 품질 비교를 공정하게 합니다.
