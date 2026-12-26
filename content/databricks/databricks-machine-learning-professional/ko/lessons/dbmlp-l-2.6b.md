---
id: dbmlp-l-2.6b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.6
lang: ko
title: Feature 유형별 drift 통계 해석
summary: 수치 및 범주 feature에 맞는 drift metric을 사용하고 기준 기간, 표본량, 실제 운영 영향을 검토합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - chi_squared_test
  - ks_test
  - population_stability_index
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
  title: Data profiling
  checked: '2026-12-19'
  expect:
  - baseline table
  - successive time windows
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
Marketplace에서 새 warehouse를 연 뒤 수치형 shipping-distance feature가 바뀌었습니다. 상품팀이 새 delivery method를 출시한 뒤 범주형 feature도 달라졌습니다. Model owner는 서로 다른 drift 통계 결과를 보고 두 변화가 모두 재학습을 요구하는지 묻습니다. Analyst는 유형별 검정을 선택하고 비교 window를 해석해 통계 신호와 운영 영향을 구별해야 합니다.
:::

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

### 사례: 재학습 전에 드리프트 경보 진단

주간 프로필에서 `shipping_distance_km`의 통계적으로 감지 가능한 변화와 `delivery_method`의 범주 변화가 보고됩니다. 분석가는 현재 기간과 기준 기간이 동일한 이벤트 시각 의미, 시간대, 의도한 모집단을 사용하는지 먼저 확인합니다. 행 수, null 비율, 숫자 분위수, 범주 빈도, 보고된 검정 필드를 비교합니다. 새 배송 옵션은 유효한 제품 변경, 정규화 변경, 원본 인코딩 결함일 수 있습니다. 검정 출력만으로는 원인을 구분할 수 없습니다.

검토 결과 새 옵션은 정당했지만 특성 파이프라인이 이를 알 수 없는 범주 버킷에 매핑했습니다. 소유자는 대표 레코드로 매핑을 시험하고 배송 방식별 예측률을 확인합니다. 성숙한 레이블은 아직 없으므로 품질 저하를 단정하지 않고 입력 드리프트와 예측 분포를 기록합니다. 정상 검토 절차로 특성 엔지니어링을 수정하고 데이터 세트를 검증합니다. 이후 성능 근거가 뒷받침할 때만 적절한 홀드아웃에서 후보 모델을 비교합니다. 이전과 이후 근거를 해석할 수 있도록 기준선은 유지합니다.

사고 기록에는 기준 및 현재 구간, 표본 수, 특성 유형, `ks_test` 또는 `chi_squared_test` 출력, 거리 지표, 데이터 품질 조사 결과, 예측 비교, 레이블 상태를 명시합니다. p-value는 검정 가정 아래에서의 근거를 나타내며 운영상 중요도를 뜻하지 않습니다. 거리는 분포 차이를 측정할 뿐 예측 피해를 보여주지는 않습니다. 팀은 임계값 하나를 넘었는지가 아니라 데이터 유효성, 모델 민감도, 하위 성능을 고려해 경보를 종결하거나 에스컬레이션합니다.

:::predict 주간 드리프트 경보는 `delivery_method`의 낮은 `chi_squared_test` p-value를 보여줍니다. 새 범주는 모델 특성 매핑에 없고 레이블은 늦게 도착합니다. 재학습 전에 무엇을 확인해야 할까요?
구간과 기준선의 비교 가능성, 범주 수와 인코딩, 원본 유효성, 예측률, 레이블 이용 가능 여부를 확인합니다. 확인된 매핑 결함부터 수정하고 적절한 품질 근거를 기다립니다. 통계 결과 하나만으로 재학습이 올바른 대응임을 증명할 수 없습니다.
:::

```oca-lab
{
  "id": "dbmlp-2-6b-drift-review",
  "type": "branch",
  "title": "범주 드리프트 경보 조사",
  "start": "signal",
  "nodes": {
    "signal": {
      "prompt": "주간 `chi_squared_test`가 `delivery_method` 경보를 냈고 범주 수 표에는 새 옵션이 있으며 p-value는 낮습니다. 레이블은 늦게 도착합니다. 분석가가 먼저 확인할 것은 무엇인가요?",
      "choices": [
        {
          "label": "구간 비교 가능성, 범주 수, 원본 인코딩, 특성 매핑, 예측률을 확인하고 레이블이 대기 중임을 기록합니다",
          "verdict": "best",
          "outcome": "팀은 불확실성을 보존하면서 데이터 결함과 모집단 변화를 구분할 수 있습니다.",
          "explain": "관찰된 범주는 유효하거나 잘못 인코딩된 것일 수 있습니다. 입력과 예측 근거로 문제를 좁힐 수 있지만 지연 레이블은 품질 결론을 제한합니다.",
          "next": "response"
        },
        {
          "label": "p-value가 경보 임계값을 넘었으므로 즉시 재학습합니다",
          "verdict": "avoid",
          "outcome": "입력 데이터가 유효한지 또는 해로운지 확인하지 않고 모델을 변경하게 됩니다.",
          "explain": "p-value는 실제 영향이나 원인을 증명하지 않습니다. 대응을 선택하기 전에 새 범주, 구간, 건수, 매핑을 확인해야 합니다."
        }
      ]
    },
    "response": {
      "prompt": "새 옵션은 유효하지만 특성 파이프라인이 이를 알 수 없는 버킷에 매핑합니다. 레이블은 여전히 없습니다. 적절한 다음 조치는 무엇인가요?",
      "choices": [
        {
          "label": "검토된 특성 매핑을 수정하고 검증하며 기준선을 유지한 뒤 레이블이 성숙하면 품질을 평가합니다",
          "verdict": "best",
          "outcome": "확인된 데이터 문제를 수정하면서 근거 없는 모델 품질 주장을 하지 않습니다.",
          "explain": "확인된 매핑 결함에는 특성 수정이 필요합니다. 이후 품질 근거를 통해 후보 모델이 필요한지 판단할 수 있습니다."
        },
        {
          "label": "범주를 포함하도록 기준선을 새로 만들고 매핑 결함은 기록하지 않은 채 경보를 닫습니다",
          "verdict": "avoid",
          "outcome": "기준선이 결함을 흡수해 전후에 유용한 근거를 지웁니다.",
          "explain": "기준선을 바꿔도 특성 인코딩은 수정되지 않습니다. 이전 참조를 유지하고 수정 내용을 문서화해 이후 지표를 해석 가능하게 합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **범주 열에 `ks_test`를 읽거나 수치 열에 chi-squared를 사용합니다.** Data type에 맞는 검정을 선택합니다.
- **P-value를 변화 크기로 해석합니다.** Effect size 및 분포도 함께 봅니다.
- **표본 수를 무시합니다.** 큰 표본은 작은 차이를 감지하고 작은 표본은 실제 변화를 놓칠 수 있습니다.
- **시간 의미가 다른 window를 비교합니다.** Time zone, granularity, 늦은 데이터 처리를 확인합니다.
- **손상된 입력으로 재학습합니다.** 모델을 적응시키기 전에 schema 및 pipeline 변경을 진단합니다.
- **통계 alert를 자동 승격 규칙으로 씁니다.** 후보 품질은 별도 검증합니다.
:::

:::exam-lens 시험 초점
- Numeric 열에는 `ks_test`, categorical 열에는 `chi_squared_test`를 선택합니다.
- Baseline drift와 연속 window drift를 구별합니다.
- 검정 통계량과 p-value를 데이터량 및 변화 크기와 함께 해석합니다.
- 재학습 전에 데이터 품질과 feature 의미를 조사합니다.
- 모델 영향을 확인할 때 downstream prediction 및 label metric을 사용합니다.
:::

## 요약
- 서로 다른 feature 유형에는 적합한 검정과 거리 metric을 사용합니다.
- Baseline과 시간 window가 비교 결과의 의미를 정합니다.
- P-value는 변화 크기나 업무 중요도와 같지 않습니다.
- 재학습 전에 source 정확성, 표본 수, feature 영향 및 label 기반 품질을 확인합니다.
