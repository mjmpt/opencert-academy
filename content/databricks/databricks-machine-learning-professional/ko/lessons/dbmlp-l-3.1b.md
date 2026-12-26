---
id: dbmlp-l-3.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.1
lang: ko
title: Serving endpoint Canary 노출과 롤백 계획
summary: 트래픽, 상태 근거, 검증된 롤백 경로에 맞춰 canary rollout을 설계합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
  title: Serve multiple models to a model serving endpoint
  checked: '2026-12-19'
  expect:
  - traffic split
  - served entity
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/metrics-export-serving-endpoint
  title: Export metrics from a serving endpoint
  checked: '2026-12-19'
  expect:
  - latency
  - request rate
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
대출 회사는 신청 위험을 분류하는 모델을 교체하려 합니다. Endpoint를 한 번에 전환하면 모든 요청이 영향을 받고 오프라인 검증으로는 모든 production 문제를 찾기 어렵습니다. 릴리스 담당자는 작은 canary를 제안했지만 측정 지표와 rollout 중단 권한자가 정해지지 않았습니다. 이 lesson은 제안을 단계별 릴리스와 명시적 rollback 결정으로 바꿉니다.
:::

## 알아야 할 내용
### Canary는 노출을 제한하며 실제 근거 수집
Canary는 기존 버전이 나머지를 처리하는 동안 live request의 통제된 일부를 candidate로 보냅니다. Databricks Model Serving endpoint의 추가 served entity로 후보를 구성하고 traffic split으로 각 entity에 보낼 비율을 지정할 수 있습니다. Split은 routing 설정이며 후보가 안전하다는 증거는 아닙니다.

관찰 시간 안에 의미 있는 요청 수를 얻을 만큼 작은 비율로 시작합니다. 너무 낮은 비율이면 몇 건의 특이 요청이 오류율에 큰 영향을 줄 수 있습니다. 너무 높은 비율이면 신호를 보기 전에 결함이 큰 피해를 낼 수 있습니다. 요청량에 후보 비율과 지속 시간을 곱해 예상 노출량을 계산하고 팀의 위험 허용도와 비교합니다.

가능하면 두 버전에 같은 endpoint contract를 적용합니다. 한 모델이 받는 요청을 다른 모델은 열이나 타입 차이로 거부한다면 품질 비교가 아니라 인터페이스 위험을 시험하게 됩니다. 인터페이스도 바뀐다면 canary 전에 client와 endpoint 통합을 검증합니다. 모델 품질 위험과 요청 호환성 위험을 한꺼번에 섞지 않아야 실패 원인을 찾기 쉽습니다.

### 트래픽 이동 전에 근거 정의
안전 지표와 모델 품질 지표를 모두 선택합니다. Endpoint latency, request rate, error는 serving 또는 인프라 회귀를 찾습니다. Fraud capture, approval rate, calibrated risk 같은 모델 지표는 적절한 label이나 신뢰할 수 있는 대리값이 필요합니다. Inference table은 요청과 응답 기록으로 나중 비교를 지원하지만 rollout 시점에는 label이 아직 도착하지 않을 수 있습니다.

현재 entity를 기준선으로 삼고 candidate와 비슷한 시간 창 및 traffic 조건에서 비교합니다. 전체 요청 수와 각 entity가 받은 수를 함께 기록합니다. 요청 10건 중 오류 2건인 후보와 백만 건 중 2건인 후보를 동일하게 판단하면 안 됩니다. 비율이 의사결정을 좌우한다면 평가 방식에 신뢰 구간이나 최소 표본 기준을 포함합니다.

각 지표에는 담당자와 조치가 있어야 합니다. Endpoint 오류 상승, latency 상한 초과, 예측 분포의 중대한 변화, 확인된 업무 metric 악화 중 어떤 조건이 rollout을 멈추는지 정합니다. 누가 traffic을 바꿀 수 있고 누구에게 알릴지 정합니다. 담당자와 대응 절차가 없는 dashboard는 release control이 아닙니다.

| 선택 | 트래픽 동작 | 적합 용도 | 주요 위험 |
|---|---|---|---|
| Canary | 후보 비율 점진 증가 | 넓은 노출 전 실제 동작 비교 | 표본이 작으면 드문 오류가 가려짐 |
| Blue-green | 기존 경로에서 새 경로로 전환 | 이전 경로 준비 시 빠른 전환 | 대부분 사용자가 즉시 새 모델을 받음 |
| Shadow evaluation | 응답 영향 없이 후보 평가 | 요청 호환 및 예측 동작 확인 | 사용자 지연 및 실제 품질은 증명하지 못함 |

### Rollback은 계획된 트래픽 변경
Serving endpoint의 split을 바꿔 알려진 정상 entity로 traffic을 돌리거나 후보를 활성 traffic에서 제거할 수 있습니다. 관찰 기간에 이전 모델과 구성을 유지합니다. 릴리스 당일 전에 rollback credential, endpoint permission, 배포 자동화가 실제 동작하는지 확인합니다. 사고 중 누군가가 권한 누락을 발견해야 하는 절차는 준비된 rollback이 아닙니다.

기준은 확인된 후보 결함과 일시 잡음을 구별해야 합니다. 심각한 안전 신호에는 즉시 중단합니다. 잡음이 큰 품질 지표라면 traffic 증가를 멈추고 조사합니다. 모델 버전, 구성, traffic 비율, 지표 시간창, 결정을 기록해 사후 검토를 가능하게 합니다.

## 실제 적용
변경 창 전에 담당자는 오프라인 평가, endpoint 호환성, 권한을 확인합니다. 현재 entity의 모델 버전과 기준 지표를 기록합니다. Candidate entity를 추가하고 작은 비율로 시작합니다. Runbook에는 dashboard, 최소 요청 수, 관찰 기간, stop condition, traffic 변경 권한자를 명시합니다.

```text
변경 기록
  엔드포인트: credit-risk-prod
  현재 엔터티: risk-model-v12
  후보 엔터티: risk-model-v13
  최초 후보 할당 비율: 5%
  할당 확대 전 최소 후보 요청 수: 1000
  중단 조건: 엔드포인트 오류가 지속적으로 증가하거나 정책 회귀가 확인될 때
  다음 단계: 후보와 현재 버전의 지표를 비교하고 승인 후에만 할당 확대
```

정확한 비율은 릴리스 판단이며 보편적인 Databricks 기본값이 아닙니다. Workspace 및 API 버전에서 지원되는 endpoint 설정을 사용하고 결과의 served entities와 split을 다시 확인합니다. 대표 요청으로 응답 schema를 시험하고 exported serving metrics에서 latency와 error를 확인합니다.

관찰 시간이 끝나면 양 entity 요청 수가 충분한지 봅니다. 표본이 작으면 성공으로 단정하지 않고 현재 비율을 유지합니다. 시스템 지표가 안정되고 품질 근거도 수용 가능하면 권한자가 후보 비율을 높입니다. 매 단계 뒤 새 관찰 시간을 두고 설정 변경 시각을 기록해 비교 조건을 보존합니다.

Candidate가 stop condition을 촉발하면 기존 entity로 traffic을 돌리고 시험 요청으로 route 변경을 확인합니다. 조사에 필요한 로그와 inference 기록을 보존합니다. 원인이 파악되고 릴리스 결정이 문서화되기 전 후보를 지우지 않습니다. serving 용량 문제가 원인이면 모델 품질 문제와 분리해 평가합니다.

:::predict 카나리 계획에는 각 클라이언트 유형에서 성공 요청 200건이 필요합니다. 한 시간 뒤 웹 성공은 900건이고 모바일 성공은 12건입니다. 운영자가 노출을 늘릴 수 있을까요?
승인된 시간 한도 안에서 현재 할당을 유지하거나 한도가 끝나면 문서화된 대체 절차를 따릅니다. 웹 트래픽은 모바일 근거 요건을 충족할 수 없습니다. 기간을 연장하기 전에 라우팅과 모바일 수요를 확인합니다.
:::

:::warning 흔한 실수
- 근거 검토 없이 일정에 따라 traffic을 올립니다. 각 단계에서 정한 신호를 확인합니다.
- 작은 표본을 동등 성능 증명으로 취급합니다. 최소량에 도달하거나 결과를 불확정으로 기록합니다.
- Endpoint 상태만 감시합니다. 정상 인프라가 나쁜 예측도 제공할 수 있습니다.
- 후보 평가 중 모델 인터페이스를 바꿉니다. 요청 계약 변경은 사전 시험합니다.
- 이전 entity를 바로 삭제합니다. 승인 기간이 끝날 때까지 known-good route를 보존합니다.
- 대응자 없는 alert를 둡니다. 노출 전에 운영자와 조치를 지정합니다.
:::

:::exam-lens 시험 초점
- Traffic split이 candidate entity에 점진 노출을 제공하는 이유를 설명합니다.
- Canary, blue-green, shadow 평가의 트래픽 동작 차이를 구분합니다.
- Serving health와 모델 품질 근거를 함께 평가합니다.
- 비율을 올리기 전 최소 증거 및 중단 기준을 정의합니다.
- Rollback을 사용 가능하고 시험된 routing action으로 유지합니다.
:::

## 요약
- Canary는 live traffic에서 근거를 모으면서 후보 노출을 제한합니다.
- Traffic allocation만으로 모델 품질을 입증할 수 없습니다.
- 충분한 요청과 관련 시간 창으로 두 entity를 비교합니다.
- Endpoint 지표와 실제 outcome 기반 모델 품질을 분리해 봅니다.
- 변경 창 전에 운영자, stop condition, rollback 경로를 정합니다.
