---
id: dbmlp-l-2.6
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.6
lang: ko
title: 통계적 방법으로 데이터 drift 평가
summary: Feature 유형에 맞는 검정을 선택하고 통계적 유의성, 변화 크기, 기준 기간을 함께 해석합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - ks_test
  - chi_squared_test
  - tv_distance
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - data drift
  - performance issues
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
지역 병원은 재입원 모델을 모니터링합니다. 새 진료소가 데이터를 보내기 시작한 뒤 환자 연령 분포가 조금 바뀌고, 범주형 보험 값 하나는 크게 늘었습니다. 통계 검정은 변화의 근거가 강하다고 보고하지만 전체 모델 품질 metric은 안정적입니다. ML 운영자는 각 feature에 맞는 검정을 고르고 그 차이가 조사나 모델 대응을 요구하는지 판단해야 합니다.
:::

## 알아야 할 내용
### Drift는 정의된 모집단을 비교
Data drift는 현재 모집단과 기준 모집단 사이의 데이터 분포 변화입니다. Monitor에는 기준 dataset 또는 직전 시간 창처럼 의미 있는 비교 대상이 필요합니다. 결론은 비교 기간, 표본 크기, feature 유형, 데이터 수집 방식에 따라 달라집니다. 연휴 기간과 평범한 달을 비교하면 실제 계절 변화를 찾을 수 있지만 이를 예기치 않은 결함으로 취급하면 안 될 수 있습니다.

Drift와 모델 성능 저하는 같은 개념이 아닙니다. 입력 분포가 바뀌어도 모델 품질은 허용 범위에 있을 수 있습니다. 반대로 입력 전체 분포가 안정적으로 보여도 feature와 결과의 관계가 바뀌어 성능이 나빠질 수 있습니다. 가능한 데이터에서는 입력 분포, 출력 분포, label, 업무 결과를 서로 다른 신호로 감시합니다.

### Feature 유형에 맞는 통계량 선택
Databricks profile metric에는 수치형 열을 위한 Kolmogorov-Smirnov 검정(`ks_test`)과 범주형 열을 위한 chi-squared 검정(`chi_squared_test`)이 있습니다. Drift 출력은 범주형 분포의 total variation distance(`tv_distance`)와 L-infinity distance도 제공합니다. 열 유형에 적용할 수 없는 metric은 문서화된 출력에서 null입니다.

KS 검정은 수치형 feature의 경험적 분포를 비교합니다. KS 통계량은 누적분포 간 최대 차이를 요약하고 p-value는 검정 조건에서 두 표본이 같은 분포라는 가정에 반하는 근거를 나타냅니다. Chi-squared 검정은 범주 빈도 패턴이 다른지 평가합니다. 해석은 범주별 수와 기대 빈도 가정이 충분한지에 달려 있습니다. 범주형 분포에서 total variation distance는 두 분포의 차이 크기를 나타내며 L-infinity distance는 범주별 최대 차이를 강조합니다.

편리한 값이 나온다는 이유로 검정을 바꾸지 않습니다. 범주형 검정을 쓰기 위해 수치값을 임의의 범주로 바꾸지 않습니다. 범주 label에는 평균이나 KS 검정에 쓸 수 있는 수치 순서가 없습니다. Source table과 metric 출력에서 실제 열 유형을 확인합니다.

### 유의성과 변화 크기를 함께 해석
작은 p-value는 분포가 다르다는 강한 근거가 될 수 있지만 차이가 얼마나 크거나 업무상 중요한지 알려주지 않습니다. 데이터가 아주 많으면 작은 변화도 통계적으로 감지됩니다. 관측이 적으면 운영상 중요한 변화도 검정 기준을 통과하지 못할 수 있습니다. 검정 통계량, 분포 차이 측정값, 데이터량, 업무 영향을 함께 확인합니다.

Metric 출력에는 건수, 평균, null 비율, zero 비율, 고유값 비율의 일반적인 요약 차이도 포함됩니다. 이 값들이 변한 원인을 설명하는 데 도움이 됩니다. 수치형 feature는 분포 모양이 비슷해도 평균 이동이 중요할 수 있습니다. 범주형 feature는 전체 행 수가 안정적이어도 드문 값 하나가 달라진 사실이 가려질 수 있습니다. Table 전체 집계만 보지 말고 중요 feature와 slice를 조사합니다.

여러 feature와 반복되는 시간 창을 검사하면 통계적으로 특이한 결과가 많이 나올 수 있습니다. 운영 영향과 반복 모니터링을 고려한 경보 규칙을 정합니다. 모든 metric 변동에 운영자를 호출하지 않습니다. 과거 동작과 업무 요구에서 threshold를 정한 뒤 데이터 품질 및 모델 품질 근거와 함께 신호를 검토합니다. 경보는 조사를 알리는 신호이지 원인을 증명하지 않습니다.

### 기준선과 시간 창을 신중히 선택
기준선은 고정 reference dataset 또는 이전 기간일 수 있습니다. 고정 기준선은 알려진 학습 또는 승인 모집단과 비교할 수 있습니다. 연속 시간 창 비교는 최근 변화를 찾지만 장기 변화에 점차 따라가 버릴 수 있습니다. Time-series profile은 설정된 시간 창으로 관측값을 나눕니다. 최신성, 충분한 표본 수, 예상 데이터 주기 간 균형을 맞춰 window 길이를 정합니다.

Drift 결과를 해석하기 전에 양쪽 window에 예상한 레코드가 들어 있는지, timestamp가 의도한 시간대와 event 의미를 사용하는지, 열 유형이 안정적인지, source partition이 누락되지 않았는지 봅니다. Null이 갑자기 늘면 모집단 변화가 아니라 data pipeline 장애 때문에 통계 차이가 생길 수 있습니다. 분포 검정과 함께 건수 및 null 비율을 항상 확인합니다.

| 데이터 유형 또는 질문 | 적합 지표 | 함께 확인할 항목 |
|---|---|---|
| 수치형 feature 분포 | KS 검정 | KS 통계량, p-value, 표본 수, 요약값 차이 |
| 범주형 feature 분포 | Chi-squared 검정 | 범주별 건수, 기대 빈도 적합성, 바뀐 범주 |
| 범주형 분포 차이 크기 | Total variation 또는 L-infinity distance | 변화에 가장 크게 기여한 값 |
| 결측 또는 데이터 범위 | Null 비율 및 건수 차이 | Source 완전성과 영향 시간 창 |
| 모델 효용 | Label 기반 inference 성능 metric | Label 지연, cohort slice, 운영 결정 threshold |

## 실제 적용
병원은 매일의 inference 데이터를 승인된 기준선과 비교합니다. 먼저 현재 및 비교 window에 해당 일자의 레코드가 빠짐없이 들어 있는지 확인합니다. 연령은 `ks_test`, 보험 범주는 `chi_squared_test`를 검토하고 보험 분포에는 범주형 거리 metric도 봅니다. Source feed 변화가 모집단 변화처럼 보일 수 있으므로 null 비율과 건수도 확인합니다.

연령 변화는 p-value가 낮지만 KS 통계량이 작고 결측률과 감시 cohort의 재입원 성능도 안정적입니다. 팀은 결과를 기록하고 자동 재학습을 시작하지 않은 채 다음 window를 관찰합니다. 보험 분포는 진료소 신규 환자에서 더 큰 거리를 보입니다. 팀은 진료소 mapping을 확인하고 운영 threshold나 학습 데이터를 변경할지 결정하기 전에 진료소별 모델을 평가합니다.

```sql
SELECT
  column_name,
  ks_test,
  chi_squared_test,
  tv_distance,
  percent_null_delta
FROM main.monitoring.readmission_drift_metrics
WHERE column_name IN ('age', 'insurance_type');
```

예시는 metric table schema를 확인한 후 운영자가 관련 열을 조사하는 query 형태입니다. 실제 테이블 이름은 monitor schema와 source table 설정에 따라 다릅니다. 각 경보의 runbook에는 현재 및 비교 window, 건수, 영향 feature, 통계량, 업무상 변화 크기, 관련 모델 품질 근거를 기록합니다.

새 범주값이 발견되면 새 보험 상품인지 source encoding 결함인지 조사합니다. 데이터 pipeline이 고령 환자 기록을 제외하기 시작해 연령 분포가 바뀌었다면 필요한 대응은 모델 재학습이 아니라 source 복구입니다. 유효한 학습 구간을 확인하고 성능 근거가 재학습을 뒷받침할 때에만 새 후보를 학습합니다.

### 사례: 감지된 변화와 원인 분리하기

일일 모니터에서 연령의 `ks_test` p-value가 낮게 나왔지만 KS 통계량은 작고 행 수는 안정적이며 모니터링 중인 재입원 지표는 변하지 않았습니다. 동시에 범주형 보험 특성의 `tv_distance`가 더 크게 나타났고 한 진료소에 집중됐습니다. 분석가는 p-value 하나만으로 신호를 순위화하지 않습니다. 양쪽 구간에 완전한 레코드가 있는지 확인하고 표본 수와 null 비율을 비교하며 범주별 빈도를 살핍니다. 대규모 표본에서는 연령 결과가 통계적으로 감지될 수 있지만, 진료소별 보험 변화는 더 큰 분포 변화이므로 원본과 모델을 검토해야 합니다.

팀은 진료소 매핑과 특성 파이프라인에서 새 값 또는 인코딩 변경이 있었는지 확인합니다. 동일한 기간과 모집단 정의를 사용해 진료소별 모델 예측과 레이블 기반 성능도 비교합니다. 진료소 피드가 정당하게 변경됐다면 새로운 모집단 변화일 수 있고, 매핑 결함으로 값이 생겼다면 데이터를 수정해야 합니다. 어느 경우도 통계량만으로 결론 낼 수 없습니다. 모니터링 기록에는 결과, 구간 날짜, 표본 크기, 특성 유형, 통계량, 거리, null 비율, 관련 성능 근거를 남깁니다.

재학습은 입력 데이터가 유효하고 품질 근거에서 모델 문제가 나타난 뒤에만 고려합니다. 낮은 p-value는 실제 영향의 크기를 말해주지 않고 큰 거리가 예측이 악화됐음을 보여주지도 않습니다. 소유자는 운영 위험을 기준으로 후속 확인 기간과 에스컬레이션 조건을 정합니다. 이렇게 해야 대응을 비례적으로 유지하고 경보가 자동 학습 트리거가 되는 것을 막을 수 있습니다.

:::predict 연령의 `ks_test` p-value는 낮지만 통계량은 작고 성능은 안정적입니다. 보험 특성 `tv_distance`는 더 크고 새 진료소에 집중됐습니다. 재학습 필요 여부를 결정하기 전에 분석가가 확인할 것은 무엇인가요?
기간 완전성, 건수, null 비율, 특성 유형, 범주 값, 진료소 매핑, 진료소별 모델 성능을 확인합니다. 통계량과 변화 크기를 별도로 기록한 다음 재학습을 제안하기 전에 유효한 모집단 변화, 데이터 결함, 품질 영향을 구분합니다.
:::

:::warning 흔한 실수
- **범주에 수치형 검정을 쓰거나 그 반대로 합니다.** Monitor 출력에서 해당 유형에 지원되는 검정을 선택합니다.
- **낮은 p-value가 업무 영향의 증명이라고 봅니다.** 통계량, 거리, 표본 크기, 업무 결과를 함께 검토합니다.
- **Drift 경보마다 모델 실패라고 결론냅니다.** 데이터 품질과 label 기반 성능을 따로 확인합니다.
- **계절 또는 불완전 기간을 동등하게 비교합니다.** 데이터 주기와 운영 맥락에 맞는 window를 고릅니다.
- **집계 metric 안의 범주와 중요 slice를 보지 않습니다.** 결정에 필요한 값과 cohort를 조사합니다.
- **검증되지 않은 source 변경으로 재학습합니다.** 후보를 만들기 전 데이터 window와 lineage를 확인합니다.
:::

:::exam-lens 시험 초점
- 수치형 drift에는 KS, 범주형 drift에는 chi-squared 검정을 연결합니다.
- Total variation 및 L-infinity distance가 범주 분포 측정값임을 식별합니다.
- p-value를 업무 영향 또는 인과 설명이 아닌 통계적 근거로 해석합니다.
- 질문에 맞는 baseline과 시간 창을 선택합니다.
- Drift 결과를 데이터 품질 및 모델 성능과 함께 보고 조치를 결정합니다.
:::

## 요약
- Drift는 정의된 현재 및 기준 모집단의 분포 비교입니다.
- Feature 유형에 맞는 검정과 분포 거리 metric을 선택합니다.
- 통계적 유의성만으로 변화 크기나 업무 영향을 결론내리지 않습니다.
- 표본 수, 누락값, 시간 창, 데이터 완전성을 함께 검토합니다.
- Drift 신호를 데이터 및 모델 품질 근거와 결합해 진단 후 조치합니다.
