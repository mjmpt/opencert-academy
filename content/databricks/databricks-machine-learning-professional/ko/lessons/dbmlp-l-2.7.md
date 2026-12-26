---
id: dbmlp-l-2.7
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.7
lang: ko
title: 사용자 정의 지표와 특징 slice로 모니터링 확장
summary: 업무별 측정값과 유용한 slice를 모니터링 결과에 추가하고, 명확한 기준과 대응을 갖춘 경보를 담당자에게 전달합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/sap/en/create-lakehouse-monitor
  title: Create a monitor using the Databricks UI
  checked: '2026-12-19'
  expect:
  - Custom metrics
  - slicing expressions
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - metric tables
  - column_name
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/operational-excellence/best-practices
  title: Best practices for operational excellence
  checked: '2026-12-19'
  expect:
  - Databricks SQL alert
  - monitor metrics table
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
택배 회사는 배송 시간 예측 모델을 모니터링합니다. 기본 데이터 profile은 일반적인 열 통계를 보여주지만, 운영팀은 계약 시간보다 늦은 배송 비율을 알고 배송 지역 및 운송사 유형에 따른 성능도 비교하려 합니다. 팀은 많은 slice를 추가해 수백 개의 잡음 섞인 metric 행을 만들었지만 담당자는 명확하지 않습니다. 모니터링 담당자는 운영 질문에 답하는 지표와 관리 가능한 slice를 정하고, 정해진 대응을 일으키는 경보를 만들어야 합니다.
:::

## 알아야 할 내용
### 사용자 정의 metric은 업무 측정을 표현
기본 profile metric은 행 수, null 비율, 평균, 분포 변화 같은 일반 특성을 설명합니다. 사용자 정의 metric은 회사에서 쓰지만 기본 profile에는 없는 측정값을 표현합니다. 예를 들어 계약 배송 시간을 넘긴 패키지 비율이나 검토 threshold를 초과한 예측 비율을 계산할 수 있습니다. 수식은 모니터링 테이블의 열을 대상으로 정의하고 결과 형식을 분명히 합니다.

Lakehouse Monitoring은 aggregate, derived, drift 같은 사용자 정의 metric 유형을 지원합니다. Aggregate metric은 현재 데이터에서 값을 계산합니다. Derived metric은 metric 출력이나 변환을 결합할 수 있습니다. Drift metric은 설정된 비교 기준에 따라 사용자 정의 측정값의 변화를 계산합니다. Dashboard에서 어떻게 보일지에 맞추지 말고 계산 목적에 맞춰 유형을 선택합니다. 데이터가 비어 있을 때도 의미를 해석할 수 있도록 null과 분모 처리 방식을 식에 명시합니다.

정의가 안정적이고 책임자가 있어야 사용자 정의 metric을 신뢰할 수 있습니다. 분자, 분모, 시간 구간, label 제공 상태, 제외 조건을 문서화합니다. 지연 배송 비율이라면 취소된 배송을 포함하는지, 어떤 시각을 약속 배송 시각으로 보는지 정합니다. 수식이 바뀌면 모니터 구성 버전을 기록해 운영자가 실제 분포 변화와 metric 정의 변경을 구별하게 합니다.

### 의사결정에 맞춰 metric을 slice
Slice는 선택한 feature 또는 식에 따라 모니터 계산을 그룹화합니다. 전체 평균에 가려진 문제를 찾을 수 있습니다. 전체 네트워크의 평균은 안정적이어도 특정 지역 또는 운송사만 지연될 수 있습니다. 모델 모니터링에서는 조직의 거버넌스와 개인정보 규칙을 따르면서 cohort, 입력 범주, 운영 segment를 비교할 수 있습니다.

Slice를 추가할 때마다 결과 수가 늘고 작은 그룹에서는 metric이 불안정해질 수 있습니다. 사용 가능한 모든 열을 slice로 만들지 않습니다. 별도 담당자가 조치할 수 있는 운영 지역처럼 실제 대응으로 이어지는 축을 고릅니다. 변화 해석 전 그룹 크기를 확인합니다. 매우 작은 그룹은 비율이나 통계 검정 결과가 크게 흔들릴 수 있습니다. 정책이 허용하는 경우 유용한 최소 크기 미만의 그룹은 숨기거나 합치거나 별도 처리합니다.

일부 식은 각 고유 값의 그룹과 그 외 값의 보완 그룹을 생성합니다. 특정 feature 값의 동작 차이를 찾는 데 도움이 되지만 출력 테이블 행 수를 크게 만들 수도 있습니다. 출력 cardinality를 확인하고 조치에 필요한 열만 선택합니다. 민감한 slice는 정당한 검토 사유가 있는 역할에만 접근을 허용합니다.

### 지표를 운영 경보로 연결
모니터 metric table은 dashboard, 예약 query, SQL alert의 입력이 될 수 있습니다. 경보는 조치가 필요한 조건을 식별해야 합니다. 편리한 숫자를 택하는 대신 업무 요구사항이나 과거 범위에서 threshold를 정합니다. 알맞은 집계와 시간 구간을 사용합니다. 짧게 한 번 튄 값은 여러 구간 동안 계속 상승하는 현상보다 덜 중요할 수 있지만, 심각한 데이터 완전성 실패는 즉시 처리해야 할 수 있습니다.

경보 query에 보호 조건을 포함합니다. 가장 최근 monitor refresh가 최신인지, 시간 창에 충분한 행이 있는지, metric 값이 null이 아닌지 확인합니다. 그렇지 않으면 갱신 누락을 정상인 0으로 오해하거나 잘못된 경보가 반복될 수 있습니다. 경보는 담당자와 심각도별로 분류합니다. 모델 담당자는 품질 추세에 대응하고 data platform 담당자는 누락된 입력 열을 복구할 수 있습니다.

조사를 위해 경보에 모니터링 테이블, metric 이름, 시간 구간, slice 값, 관측값, threshold, dashboard 참조를 포함합니다. 최초 대응, escalation 경로, 재학습을 고려할 시점을 정의합니다. Drift 경보는 보통 production 변경을 직접 실행하기보다 원인 진단을 시작해야 합니다. 감사 및 추세 분석을 위해 관측 metric과 대응 기록을 보존합니다.

| 모니터링 선택 | 유용한 질문 | 필요한 통제 |
|---|---|---|
| Aggregate 사용자 정의 metric | 약속 시간을 놓친 패키지 비율은 얼마인가 | 제외, 분모, label 완전성을 정의 |
| Derived metric | 기준과 비교해 업무 측정이 바뀌었는가 | 수식과 비교 로직을 버전 관리 |
| 지역 slice | 한 운영 지역에 영향이 있는가 | 그룹 크기를 확인하고 지역 담당 지정 |
| 운송사 slice | 한 통합 경로의 지연이 높은가 | 범주 매핑을 검증하고 작은 그룹 억제 |
| SQL alert | 정의된 조건이 조치를 요구하는가 | 갱신 시각, null, threshold, 통지 경로 확인 |

### metric 계산을 관리 가능한 수준으로 유지
Metric 계산은 자원을 사용하고 사람이 해석해야 할 테이블을 만듭니다. 필요한 지표에 집중합니다. 전체 서비스 상태에는 aggregate를 사용하고, 중요한 원인 분석에는 slice를 쓰며, 더 깊은 조사는 별도 세부 query로 수행할 수 있습니다. 복잡한 사용자 정의 식은 production monitor에 연결하기 전에 결과를 아는 작은 데이터셋으로 시험합니다.

Label이 늦게 도착하면 정한 정책에 따라 label을 사용할 수 있는 행만 품질 metric에 넣습니다. Label 비율이 갑자기 줄면 실제 모집단 변화가 아니라 측정 집단 변화 때문에 모델 품질 값이 달라 보일 수 있습니다. Model metric과 함께 label 완전성을 추적하고 dashboard에 평가 기간을 표시합니다.

## 실제 적용
배송팀은 늦은 배송을 나타내는 사용자 정의 aggregate metric을 추가하고 소수의 지역 및 운송사 범주를 slice로 설정합니다. 알려진 지연 및 정시 사례와 배송 시각 누락 사례가 포함된 표본 테이블에서 식을 시험합니다. 결과 metric table의 출력 형식을 확인하고 직접 계산한 값과 대조합니다.

Alert query는 가장 최근 완료된 monitor window를 선택하고 행 수가 최소 표본 기준보다 큰지 확인한 뒤 비율을 승인된 서비스 threshold와 비교합니다. 운영상 필요한 몇 개의 slice로 그룹화하고 알림에 지역, 운송사, 기간을 포함합니다. 별도 data quality alert는 갱신 누락 또는 오래된 refresh를 감지합니다. 이 alert는 모델을 자동으로 재학습시키지 않습니다. 담당자는 먼저 upstream feed 상태와 label 기반 모델 품질을 조사합니다.

```sql
SELECT
  window.start AS window_start,
  region,
  late_delivery_rate,
  package_count
FROM main.monitoring.delivery_metrics
WHERE window.start >= current_timestamp() - INTERVAL 2 DAYS
  AND package_count >= 100
  AND late_delivery_rate > 0.08;
```

테이블 이름과 사용자 정의 metric 이름은 예시입니다. Alert query를 사용하기 전 생성된 schema와 업무 threshold를 확인합니다. 운송사에서 새 범주가 들어오면 기존 운송사와 비율을 비교하기 전에 새로운 정상 연동인지 매핑 결함인지 조사합니다.

각 alert 유형에 대해 runbook은 metric 담당자, 데이터 source 담당자, 대응 목표, 다음 진단 단계를 지정합니다. 정기 모니터링 검토에서 더 이상 조치로 이어지지 않는 slice를 제거합니다. 그러면 모델과 업무 과정이 바뀌어도 dashboard를 읽기 쉽고 경보 전달도 유용하게 유지할 수 있습니다.

:::predict 전체 오류율은 8%에서 7%로 낮아졌습니다. 야간 배송에서는 주문 점유율이 절반으로 줄었지만 오류율이 9%에서 16%로 올랐습니다. 운영 검토에 어떤 결과를 포함해야 할까요?
각 기간의 오류율과 주문 수를 모두 보고합니다. 어려운 주문의 비중이 작아지면 야간 서비스가 악화되어도 종합 결과는 좋아질 수 있습니다. 원인을 단정하기 전에 동일한 슬라이스를 기준선과 비교합니다.
:::

```oca-lab
{
  "id": "dbmlp-2.7-review",
  "type": "branch",
  "title": "야간 배송 예상치 조사",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "야간 주문 80건 중 최종 배송 시각이 있는 건은 20건뿐입니다. 분석가는 오류를 어떻게 보고해야 할까요?",
      "choices": [
        {
          "label": "대기 중인 주문 60건을 모두 정확한 것으로 계산합니다.",
          "verdict": "avoid",
          "outcome": "측정된 오류율이 희석됩니다.",
          "explain": "실제 배송 시각이 없으면 예상치를 평가할 수 없습니다."
        },
        {
          "label": "일치하는 주문 20건의 오류를 범위와 함께 보고합니다.",
          "verdict": "best",
          "outcome": "보고서에 범위가 25%라고 표시됩니다.",
          "explain": "나머지 60건의 결과는 알 수 없습니다. 독자는 슬라이스 중 얼마나 많은 데이터가 기여했는지 확인할 수 있습니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "일치한 주문은 모두 한 물류 거점에서 왔습니다. 분석가는 다음으로 무엇을 확인해야 할까요?",
      "choices": [
        {
          "label": "물류 거점별 레이블 도착 시점을 비교하고 레이블이 충분히 성숙한 기간으로 다시 분석합니다.",
          "verdict": "best",
          "outcome": "비교에 보고가 느린 물류 거점도 포함됩니다.",
          "explain": "더 일찍 보고하는 거점은 경로와 오류율도 다를 수 있습니다."
        },
        {
          "label": "측정된 비율을 즉시 모든 물류 거점에 적용합니다.",
          "verdict": "avoid",
          "outcome": "보고서가 한 거점을 전체 네트워크의 대표로 가정합니다.",
          "explain": "누락된 거점에서는 이 추정치의 오류에 기여할 기회가 없었습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **정의가 불명확한 metric을 만듭니다.** 수식, 분모, 기간, null 정책, 담당자를 문서화합니다.
- **모든 열을 slice로 만듭니다.** 업무 조치와 표본 기준이 명확한 소수의 segment만 사용합니다.
- **null 또는 오래된 metric을 정상값처럼 경보 처리합니다.** 갱신 상태, 데이터량, metric 유효성을 확인합니다.
- **근거 없이 threshold를 정합니다.** 서비스 요구나 문서화된 기준선에서 한도를 정합니다.
- **모든 지표 변화를 모든 사람에게 보냅니다.** 심각도와 실제 조치 역할에 맞게 전달합니다.
- **Drift 경보를 자동 재배포 지시로 취급합니다.** 원인과 모델 성능을 먼저 조사합니다.
:::

:::exam-lens 시험 초점
- 측정 방식에 따라 aggregate, derived, drift 사용자 정의 metric을 선택합니다.
- Feature slice가 진단에 주는 이점과 과도한 slice가 만드는 잡음을 설명합니다.
- Metric, threshold, 기간, 데이터 충분성, 담당자를 포함한 경보 조건을 설계합니다.
- 모니터링 출력을 dashboard와 SQL alert에 연결합니다.
- 입력 drift 조사와 재학습 또는 배포 결정을 구별합니다.
:::

## 요약
- 사용자 정의 metric은 기본 profile 통계에 없는 업무 측정값을 추가합니다.
- Slice는 국소 동작을 드러내지만 조치 가능성과 충분한 표본이 있어야 합니다.
- Metric 정의에는 명확한 수식과 버전 맥락이 필요합니다.
- 경보는 refresh 최신성, 데이터 충분성, null, 의미 있는 threshold를 확인해야 합니다.
- 알림에는 조사 맥락을 포함하고 대응 절차가 있는 담당자에게 전달합니다.
- 모니터링 신호는 진단과 통제된 모델 생명주기 결정을 지원합니다.
