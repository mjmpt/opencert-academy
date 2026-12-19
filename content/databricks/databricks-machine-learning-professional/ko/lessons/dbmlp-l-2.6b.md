---
id: dbmlp-l-2.6b
exam: databricks-machine-learning-professional
lang: ko
title: "Feature 유형별 drift 통계 해석"
summary: "수치 및 범주 feature에 맞는 drift metric을 사용하고 기준 기간, 표본량, 실제 운영 영향을 검토합니다."
---
## 시나리오
Marketplace에서 새 warehouse를 연 뒤 수치형 shipping-distance feature가 바뀌었습니다. 상품팀이 새 delivery method를 출시한 뒤 범주형 feature도 달라졌습니다. Model owner는 서로 다른 drift 통계 결과를 보고 두 변화가 모두 재학습을 요구하는지 묻습니다. Analyst는 유형별 검정을 선택하고 비교 window를 해석해 통계 신호와 운영 영향을 구별해야 합니다.

## 알아야 할 내용
### 수치 및 범주 feature에 다른 통계량 사용
Distribution drift는 한 기간의 feature 값 분포와 기준 기간의 분포를 비교합니다. Data profiling은 여러 drift field를 출력합니다. 수치 열에는 Kolmogorov-Smirnov 검정(`ks_test`), 범주형 열에는 chi-squared 검정(`chi_squared_test`)을 계산합니다. 해당 metric table에는 이 검정들의 통계량과 p-value가 포함됩니다. Wasserstein distance 또는 population stability index 같은 다른 수치 metric은 서로 다른 특성으로 분포 차이를 나타냅니다.

범주형 열에 수치형 검정을 적용하거나 연속 측정값에 범주형 검정을 해석하지 않습니다. 열 유형에 적용할 수 없는 검정은 metric table에 null로 보일 수 있으며 정상적인 결과입니다. `data_type` field와 metric 정의를 확인한 뒤 행을 비교합니다. Null 검정 결과는 drift가 0이거나 validation에 성공했다는 뜻이 아닙니다.

범주형 열은 값 encoding과 미지 값도 확인합니다. 새 범주가 나타나거나 이전에 분리됐던 값이 하나의 label로 정규화될 수 있습니다. 관측된 범주 종류 집합이 그대로여도 범주별 비율은 달라질 수 있습니다. 수치형 열은 분포 모양, scale, outlier, null 비율을 살핍니다. 평균 변화는 대부분의 관측값이 비슷한 채 소수의 극단값만 달라져도 생길 수 있습니다.

### Reference window 이해
Drift metric은 현재 window를 baseline 또는 직전 window와 비교할 수 있습니다. Baseline은 보통 training 또는 validation 모집단이라는 고정 기준입니다. 연속 비교는 한 기간과 직전 시간 window를 비교합니다. Live data가 승인 reference와 여전히 비슷한지 알고 싶으면 고정 baseline을 사용합니다. 가장 최근에 달라진 동작을 찾으려면 연속 비교가 적합합니다.

Window 경계가 중요합니다. Monitoring granularity를 바꾸면 표본 크기나 계절성이 서로 다른 모집단을 비교할 수 있습니다. Weekly retail 패턴에서는 정상 동작이어도 연속된 두 날이 달라 보일 수 있습니다. 계절 사업은 유사 계절을 비교하거나 맥락을 담은 baseline이 필요할 수 있습니다. Profile이 사용하는 timestamp 의미, time zone, 집계 window, 데이터 지연을 기록합니다.

Baseline 선택은 모든 후속 alert에 영향을 줍니다. Feature migration 또는 data incident가 포함된 baseline을 쓰면 나중의 데이터가 이미 나쁜 기준에 비해 안정적으로 보입니다. Baseline이 너무 오래되면 예상된 제품 변화도 계속 alert를 일으킬 수 있습니다. Baseline 갱신에는 검토 절차를 두고 이전 reference와 변경 이유를 보존합니다.

### P-value를 과장하지 않고 해석
P-value는 검정 가정 아래 통계 차이가 감지되는지 평가하는 데 도움을 줍니다. 매우 큰 dataset에서는 작은 차이도 낮은 p-value를 만들 수 있습니다. 이것이 모델 품질 또는 운영에 중요하다는 자동 증명은 아닙니다. 작은 표본은 의미 있는 변화를 감지하기 어려울 수 있습니다. 검정 출력에 분포 변화 크기, 표본 수, feature 중요도, 모델 민감도, downstream 성능을 함께 고려합니다.

통계량과 p-value는 서로 다른 질문에 답합니다. P-value는 변화 크기가 아닙니다. Distance metric은 분포 간 거리를 나타낼 수 있지만 prediction이 나빠졌는지는 혼자 보여주지 않습니다. 원시 또는 요약 분포, missingness, 모델 출력에 대한 영향을 검토합니다. Inference table에서는 label이 도착한 뒤 성능 추세를 측정합니다.

하나의 threshold를 모든 상황에 적용하는 drift 정책으로 사용하지 않습니다. 모델 위험과 데이터 특성에 맞춰 alert 규칙을 정합니다. 중요도가 낮은 feature의 작은 변화는 조사만 필요할 수 있습니다. 큰 영향을 주는 feature, schema, 보호된 업무 과정의 변화는 즉시 검토해야 할 수 있습니다. 업무 수용 기준과 통계 검정은 구별합니다.

### 재학습 전에 원인 진단
Drift가 보이면 먼저 data pipeline이 올바른지 확인합니다. Schema 변경, parsing, null 비율, source freshness, 최근 제품 또는 정책 변화를 조사합니다. Unit 변환 또는 범주 mapping 결함은 drift처럼 보일 수 있습니다. 그런 잘못된 값을 정상으로 학습하지 말고 pipeline을 수정해 영향받은 dataset을 다시 만듭니다.

변화가 유효하다면 모델이 영향을 받는지 확인합니다. Feature slice 또는 model version별 prediction 및 성능을 비교합니다. Drift한 feature가 의사결정에 중요하지 않을 수도 있고, 핵심 feature의 작은 변화가 calibration을 악화시킬 수 있습니다. Label이 늦으면 우선 입력 drift와 prediction 분포를 모니터링하고 label이 성숙한 뒤 품질을 평가합니다.

대응은 data correction, feature update, threshold 조정, 재학습 실험일 수 있습니다. 재학습은 적합한 holdout에서 검증할 후보를 만들어야 합니다. 통계 검정이 threshold를 넘었다는 이유만으로 새 모델을 배포하지 않습니다. 공정한 비교를 위해 현재 모델 성능과 feature lineage를 보존합니다.

| Feature 유형 | 예시 drift 출력 | 함께 확인할 내용 |
|---|---|---|
| Numeric | KS test, Wasserstein distance, PSI | Quantile, 꼬리 분포, null, 단위, 표본 수 |
| Categorical | Chi-squared test, total variation distance | 새 범주, 빈도 변화, normalization, null 그룹 |
| 모든 유형 | Count 및 null 차이, 연속 window drift | Source freshness, schema 변경, window 데이터량 |

## 실제 적용
Analyst는 `shipping_distance_km`을 validation baseline과 수치 drift metric으로 비교합니다. `delivery_method`에는 범주형 검정과 범주별 건수를 조사합니다. 이번 주 변화는 통계적으로 감지됐지만 새 delivery option이 도입된 사실도 확인합니다. 재학습 전 feature pipeline이 범주를 등록했는지, 모델이 이를 표현할 수 있는지 검증합니다.

검토 기록에는 baseline 기간, 현재 window, 행 수, data type, 검정 통계량, distance metric을 포함합니다. Model owner는 prediction 비율을 비교하고 label 도착 뒤 delivery method별 품질도 평가합니다. 새 범주가 유효하지만 모델이 제대로 처리하지 못하면 후보를 학습하고 검증합니다. 잘못 mapping된 범주라면 feature engineering을 먼저 수정합니다.

## 흔한 실수
- **범주 열에 `ks_test`를 읽거나 수치 열에 chi-squared를 사용합니다.** Data type에 맞는 검정을 선택합니다.
- **P-value를 변화 크기로 해석합니다.** Effect size 및 분포도 함께 봅니다.
- **표본 수를 무시합니다.** 큰 표본은 작은 차이를 감지하고 작은 표본은 실제 변화를 놓칠 수 있습니다.
- **시간 의미가 다른 window를 비교합니다.** Time zone, granularity, 늦은 데이터 처리를 확인합니다.
- **손상된 입력으로 재학습합니다.** 모델을 적응시키기 전에 schema 및 pipeline 변경을 진단합니다.
- **통계 alert를 자동 승격 규칙으로 씁니다.** 후보 품질은 별도 검증합니다.

## 시험 초점
- Numeric 열에는 `ks_test`, categorical 열에는 `chi_squared_test`를 선택합니다.
- Baseline drift와 연속 window drift를 구별합니다.
- 검정 통계량과 p-value를 데이터량 및 변화 크기와 함께 해석합니다.
- 재학습 전에 데이터 품질과 feature 의미를 조사합니다.
- 모델 영향을 확인할 때 downstream prediction 및 label metric을 사용합니다.

## 요약
- 서로 다른 feature 유형에는 적합한 검정과 거리 metric을 사용합니다.
- Baseline과 시간 window가 비교 결과의 의미를 정합니다.
- P-value는 변화 크기나 업무 중요도와 같지 않습니다.
- 재학습 전에 source 정확성, 표본 수, feature 영향 및 label 기반 품질을 확인합니다.
