---
id: dbmlp-l-2.7b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.7
lang: ko
title: 모니터링 결과를 조치 가능한 alert로 전환
summary: Data profiling metric의 threshold, owner, 대응 절차를 정해 alert가 noise 대신 조사로 이어지게 합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-alerts
  title: Data profiling alerts
  checked: '2026-12-19'
  expect:
  - alerts
  - SQL alert
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/operational-excellence/best-practices
  title: Operational excellence best practices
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
소매 예측팀은 profile의 모든 metric에 SQL alert를 만듭니다. Analyst는 건수가 적은 범주에서 작은 변화가 생길 때마다 알림을 받고, freshness metric 담당자는 없어 source feed 누락은 발견되지 않습니다. 팀은 운영상 중요한 신호를 소수로 정하고 threshold를 정의해 실제 조치할 수 있는 responder에게 전달해야 합니다.
:::

## 알아야 할 내용
### Alert는 의사결정을 나타내야 함
누군가 조사하거나 조치해야 하는 조건일 때 monitoring alert가 유용합니다. Threshold나 대응 owner가 없는 metric은 chart이지 운영 alert가 아닙니다. 중요 failure mode부터 정의합니다. 예를 들어 source table 갱신 중단, 핵심 feature의 null 증가, input schema 변경, latency의 service objective 초과, 업무 품질 저하가 있습니다.

Data profiling alert는 monitor metric 출력을 alert 조건의 입력으로 사용할 수 있습니다. 구체적인 metric table과 지원 alert 설정은 profile 유형과 제품 interface에 따라 달라집니다. 오래된 monitor 구현의 table 이름을 가정하지 말고 현재 metric과 alert 설정 문서를 확인합니다. 내장 alert 경로가 업무 조건을 표현하지 못하면 profile 출력을 조회하는 custom SQL alert를 사용할 수 있습니다.

각 조건은 측정값, 비교 기간, threshold, 조치를 명시합니다. 예를 들어 “핵심 feature의 null 비율이 완전한 두 window 동안 합의 상한을 초과하면 feature pipeline owner에게 알리고 자동 승격을 중지한다”처럼 정의합니다. “나쁜 데이터 alert”보다 행동이 분명합니다. Threshold는 편리한 둥근 숫자가 아니라 운영 허용도와 과거 동작에서 정합니다.

### Threshold에 noise 제어 추가
Monitoring window는 alert 속도와 잡음에 영향을 줍니다. 짧은 window는 빠르지만 데이터 행이 적고 자연 변동이 큽니다. 긴 window는 무작위 변화가 줄지만 급격한 사고 발견이 늦을 수 있습니다. Source 갱신 주기, event량, 대응 시간에 맞춰 간격을 정합니다. 늦게 도착한 데이터가 pipeline 실패로 오인되지 않게 합니다.

Rate 또는 통계 검정에는 최소 표본 수를 적용합니다. 네 행에서 null 비율이 높다는 근거와 수백만 행에서 같은 비율이 나온 상황은 대응이 같지 않을 수 있습니다. Percentage metric의 분모와 데이터 행이 하나도 없을 때의 동작을 정의합니다. Metric 누락을 조용히 0으로 처리하면 안 됩니다. Freshness가 서비스 기대사항이라면 데이터 누락을 별도 조건으로 다룹니다.

모든 feature와 slice마다 alert를 만들지 않습니다. 의사결정에 연결되는 적은 수의 지표를 고르고 후속 조사에는 diagnostic table을 사용합니다. 서로 연관된 metric을 많이 alert하면 하나의 pipeline 사고로 수십 개 알림이 생길 수 있습니다. 가능한 경우 소유 시스템별로 그룹화하거나 전달합니다. 사고 후 또는 workload에 큰 변화가 생긴 뒤 alert 이력을 검토하고 threshold를 조정합니다.

### Owner에게 맥락과 함께 전달
Alert에는 table 또는 endpoint, metric, 현재 값, threshold, 시간 범위, 조사 query 또는 dashboard 링크를 넣습니다. 대응 권한 및 접근 권한이 있는 팀에 보냅니다. Model owner는 품질 변화에, data platform owner는 freshness 또는 schema 오류에 대응할 수 있습니다. 분류 계획 없이 모든 alert를 중앙 mailbox 하나에 보내지 않습니다.

수신자가 취할 다음 조치도 정의합니다. Feature null이 급증하면 upstream job과 최근 schema 변경을 확인할 수 있습니다. 품질이 하락했다면 rollout 중단 전에 label이 충분히 성숙했는지 확인해야 할 수 있습니다. Drift alert에는 재학습보다 데이터 의미 검토가 먼저일 수 있습니다. 별도 workflow가 후보를 검증하고 명시된 승인 gate를 두지 않는 한 alert가 자동으로 재학습하거나 모델을 승격해서는 안 됩니다.

신뢰하기 전에 알려진 조건 또는 통제된 query로 alert를 시험합니다. 알림이 올바른 수신자에게 도달하고 충분한 맥락을 포함하며 민감한 payload를 노출하지 않는지 확인합니다. Service runbook에 담당과 escalation을 기록합니다. Source, product, model이 바뀐 뒤 metric이 여전히 의미 있는지도 검토합니다.

| Alert 설계 선택 | 절충 | 실용적인 통제 |
|---|---|---|
| 짧은 window | 빠른 탐지, 측정 noise 증가 | 충분한 표본 및 완료된 window 요구 |
| 긴 window | 부드러운 추세, 느린 대응 | Feed outage에는 별도 freshness 신호 추가 |
| Feature별 다수 alert | 세부 분석, 알림량 증가 | 핵심 feature 우선 및 진단 묶기 |
| 넓은 단일 alert | 낮은 noise, 약한 진단 | Metric 식별 및 조사 링크 포함 |
| 자동 조치 | 빠른 응답, 오류 확대 가능 | Validation 및 rollback 경로로 제한 |

## 실제 적용
Monitoring owner는 failure 조건과 responder를 정리합니다. 각 조건에 내장 metric 또는 custom metric을 고르고 시간 window와 service 기대에 맞는 threshold, 최소 표본량을 설정합니다. Profile 출력에 metric이 존재하는지, 단위와 null 동작이 예상한 것과 같은지 확인합니다.

```sql
SELECT
  window_start,
  table_name,
  column_name,
  null_rate,
  row_count
FROM data_profile_metrics
WHERE column_name = 'customer_id'
ORDER BY window_start DESC
LIMIT 20;
```

예시 query는 조사할 field를 보여주며 생성 table schema의 보편 이름을 정하는 것은 아닙니다. Owner는 설정된 workspace의 실제 profile 출력 table 및 column 이름을 사용합니다. Alert query는 완료된 window만 계산하고 행 수를 확인하며 출력 누락과 정상 측정값 0을 구별합니다. 알림을 읽기 쉽게 유지하려면 조치 가능한 조건별 한 행을 반환합니다.

팀은 일부러 조건을 만든 development profile로 alert를 시험합니다. SQL 결과, notification target, 대응 지침을 확인합니다. Production에서는 on-call engineer가 table, metric, threshold, 기간, runbook 링크를 받습니다. Incident 후 owner는 threshold가 유용했는지, 알맞은 담당자가 응답했는지, 개선할 점이 무엇인지 기록합니다.

Drift 조건의 runbook은 data type, source 변경, window 데이터량, baseline 적합성을 확인하게 합니다. 품질 조건에는 label 완전성과 version별 비교가 필요합니다. Feed freshness alert는 platform owner가 source job 상태와 ingestion 지연을 조사하도록 합니다. 이렇게 조건별 조사를 구체화하면 알림이 맥락 없이 해석되지 않습니다.

:::predict 주간 품질 경보가 매시간 서빙 팀에 호출을 보냅니다. 점수 계산에는 월요일에만 적재되는 레이블이 사용됩니다. 경보의 어떤 부분을 변경해야 할까요?
예상 레이블 전달 뒤에 품질을 평가하고 배치의 최신 여부를 확인합니다. 레이블 누락은 데이터 소유자에게 전달합니다. 서빙 운영자가 즉시 수정할 수 있는 실패에는 별도의 빠른 신호를 유지합니다.
:::

:::warning 흔한 실수
- **대응 owner 없이 alert를 보냅니다.** 조사 권한이 있는 팀에 전달합니다.
- **Metric 누락을 정상 0으로 취급합니다.** 출력 부재와 실제 측정 0을 구별합니다.
- **Volume을 고려하지 않고 threshold를 설정합니다.** Window 완전성과 표본 수를 포함합니다.
- **모든 열마다 alert를 만듭니다.** 결정에 필요한 조건만 alert하고 나머지는 진단용으로 둡니다.
- **Drift에서 재학습을 바로 trigger합니다.** 데이터와 후보 품질을 먼저 검증합니다.
- **Notification 전달을 시험하지 않습니다.** 신뢰하기 전에 전체 경로를 확인합니다.
:::

:::exam-lens 시험 초점
- Metric, threshold, window, 대응 action으로 alert를 구성합니다.
- Volume과 window 크기가 신뢰도에 미치는 영향을 설명합니다.
- 출력 누락과 측정값 저하를 구별합니다.
- 필요한 조사 맥락이 포함된 monitoring 조건을 owner에게 전달합니다.
- 자동 재학습과 승격을 별도 validation gate 뒤에 둡니다.
:::

## 요약
- Alert는 측정 조건을 분명한 결정과 대응자에 연결해야 합니다.
- Threshold는 volume, window, source 주기, 업무 허용도에 좌우됩니다.
- 누락값과 metric 행 누락은 명시적으로 처리합니다.
- 관리 가능한 alert 수가 소음을 줄이고 대응을 개선합니다.
- Notification을 시험하고 incident 후 alert 효용을 검토합니다.
