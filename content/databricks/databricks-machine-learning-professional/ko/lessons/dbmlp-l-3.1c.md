---
id: dbmlp-l-3.1c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.1
lang: ko
title: Blue-green 및 canary 릴리스 방식 비교
summary: 운영 제약에 맞는 rollout 전략을 고르고 각 방식이 드러내는 근거와 안전한 전환을 준비합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
  title: Serve multiple models to a model serving endpoint
  checked: '2026-12-19'
  expect:
  - traffic split
  - endpoint
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
  title: Model Serving pre-deployment validation
  checked: '2026-12-19'
  expect:
  - validate a model before deploying
  - supported JSON format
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
여행 회사는 예약 추천에 계절 수요 모델을 사용합니다. Candidate가 오프라인 평가를 통과했지만 다음 deployment는 큰 명절 traffic peak와 겹칩니다. 팀은 traffic 전체를 한 번에 전환할지 측정한 일부만 점차 옮길지 골라야 합니다. Release 전에 할 수 있는 검사와 실제 부하에서만 드러나는 위험도 구분해야 합니다.
:::

## 알아야 할 내용
### Blue-green은 준비된 대체 경로 제공
Blue-green에서는 현재 serving path를 유지하면서 별도 candidate path를 준비합니다. Candidate가 검사를 통과하면 traffic을 새 경로로 바꿉니다. 심각한 문제가 발생하면 이전 path로 돌아갈 수 있습니다. 두 경로를 유지할 자원이 있고 명확한 cutover 결정을 원할 때 적합합니다.

Blue-green이라고 두 version에 live traffic을 점진적으로 나눠 보내는 것은 아닙니다. 구현에 따라 production 요청 전체가 한 번에 한 path로 향할 수 있습니다. 이전 version을 빠르게 복구하는 데 도움이 되지만 완전 전환이면 초기에 모든 요청을 새 경로로 노출합니다. 이전 path가 여전히 운영 가능하고 전환 방식이 믿을 수 있는지 확인해야 합니다.

Serving endpoint 구성에는 여러 served entity와 traffic routing control이 들어갈 수 있습니다. 세부 방식은 endpoint가 지원하는 구성에 따릅니다. 여러 model version을 한 endpoint에서 서비스한다면 양 entity가 정상인지와 배정 비율 합이 의도에 맞는지 확인합니다. Deployment automation bundle 또는 API에 원하는 상태를 기록해 수동 수정이 문서화되지 않은 production 구성이 되지 않게 합니다.

### Canary는 측정한 일부 traffic만 후보에 노출
Canary는 현재 version이 나머지를 처리하는 동안 요청 중 일부만 candidate에 보냅니다. Release owner는 같은 기간 동안 두 version을 관찰합니다. 두 entity가 동시대의 traffic을 받으므로 비교가 더 의미 있고 candidate의 초기 노출도 제한됩니다. 근거가 release 기준을 통과하면 비율을 늘릴 수 있습니다.

Candidate 요청이 지나치게 적거나 label이 늦게 오거나 routing별 요청 구성이 다르면 평가가 어렵습니다. 의도적인 target routing이 아니라면 특정 지역 또는 고객 tier만 candidate로 보내지 않습니다. Traffic 배정이 무작위 또는 대표성 있는 방식이라면 그 동작을 문서화합니다. 일치하는 시간 구간의 metric을 비교하고 각 entity가 받은 모집단도 고려합니다.

### Pre-deployment validation은 다른 문제를 찾음
Pre-deployment validation은 endpoint 및 model 구성을 전체 serving에 사용하기 전에 검사합니다. Production traffic에 내기 전 구성, dependency, 모델 적재 문제를 찾을 수 있지만 대표 데이터 평가나 live rollout 관찰을 대신하지는 않습니다. Candidate가 적재에는 성공하고 예측은 나쁠 수도 있습니다.

계층화된 release 절차를 사용합니다. 먼저 preprocessing 및 prediction 함수의 unit test를 실행합니다. 다음으로 저장 artifact, feature input, 요청 interface의 integration test를 합니다. Serving 구성과 권한을 검증하고 holdout dataset에서 모델을 평가합니다. 마지막으로 위험, capacity, 사용 가능한 시간에 맞춰 blue-green 또는 canary를 선택합니다. 각 단계는 서로 다른 질문에 답합니다.

| 결정 요소 | Blue-green | Canary |
|---|---|---|
| Candidate 노출 | 대개 cutover에서 전체 전환 | 제한된 traffic 비율로 시작 |
| 비교 방식 | 두 경로를 동시에 측정하지 않으면 전후 비교 | 같은 기간에 두 version 비교 가능 |
| Rollback | 유지한 이전 path로 되돌림 | Candidate 비율을 낮추거나 전체를 기존에 라우팅 |
| 자원 요구 | 준비된 두 번째 path가 필요할 수 있음 | 두 entity가 동시에 serving해야 함 |
| 주요 근거 공백 | 사용자 영향이 분명해지기 전에 전체 노출 가능 | Candidate 표본이 작으면 결론 불확실 |

## 실제 적용
Release review에서 model card 또는 change record에 후보 version, 학습 데이터 범위, 평가 metric, 알려진 제한, endpoint contract를 적습니다. Holdout에서 candidate와 현재 version을 비교하고 test endpoint에 대표 요청을 보냅니다. Permission을 검증하고 endpoint의 pre-deployment validation 결과를 확인합니다.

Blue-green을 선택하면 대체 path를 준비하고 상태를 검증하며 이전 version을 다시 선택할 수 있는지 확인합니다. 담당자가 있는 변경 시간에 routing을 바꿉니다. 전환 뒤 운영자는 요청을 시험하고 serving metric을 감시합니다. 관찰 기간이 끝날 때까지 이전 path를 유지합니다.

Canary를 선택하면 두 entity를 모두 활성 상태로 두고 보수적인 비율로 시작합니다. Entity별 요청 수, latency, 실패, prediction 분포, label이 성숙하는 뒤 업무 품질을 관찰합니다. 노출을 늘릴 요청 수와 시간을 미리 정합니다. 긴급한 안전 조건이 생기면 전체 품질 분석이 끝날 때까지 기다리지 않고 운영자가 traffic을 되돌립니다.

```text
릴리스 승인 조건
1. 저장한 모델을 깨끗한 환경에서 불러올 수 있다.
2. 전처리와 요청 스키마의 단위 및 통합 테스트를 통과한다.
3. 오프라인 평가 결과가 합의한 비즈니스 기준을 충족한다.
4. 엔드포인트 검증과 권한 확인을 통과한다.
5. 담당자, 대시보드, 롤백 절차를 준비하고 카나리 배포 또는 전환을 시작한다.
6. 최종 릴리스 결정에 지표와 모델 버전을 기록한다.
```

Release owner는 전략이 incident 위험과 운영 capacity에 맞는 이유를 기록합니다. 위험이 낮은 내부 추천 시스템은 빠른 전환을 감당할 수 있습니다. 영향이 큰 의사결정 모델은 더 긴 canary, 지연 label 분석, model risk owner 승인이 필요할 수 있습니다. 전략은 노출을 통제하는 방법이며 업무 거버넌스를 대체하지 않습니다.

:::predict 팀에는 완전한 환경 두 개가 있어 한 번의 작업으로 프로덕션 경로를 바꿀 수 있습니다. 스모크 테스트 뒤 새 환경으로 모든 요청을 보내려 합니다. 단계적 카나리로 줄일 수 있는 위험은 무엇인가요?
단계적 카나리는 운영자가 대응하기 전에 결함을 접하는 실시간 요청 수를 제한합니다. 제안된 블루-그린 전환은 되돌릴 이전 환경을 유지하지만 트래픽이 돌아갈 때까지 전환 뒤의 모든 요청이 결함을 만날 수 있습니다. 예를 들어 분당 요청 1,000건에서 전체 전환 후 탐지까지 약 두 분이 걸리면 약 2,000건이 노출됩니다. 5% 할당을 유지하면 그 시간 동안 후보에 도달하는 요청은 약 100건입니다. 표본이 작으면 드문 문제를 찾는 데 시간이 더 걸릴 수 있으므로 트래픽 비율뿐 아니라 관찰 규칙도 정합니다.
:::

```oca-lab
{
  "id": "dbmlp-3.1c-review",
  "type": "branch",
  "title": "트래픽 되돌리기 연습",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "두 환경 모두 상태 검사를 통과했습니다. 경로를 바꾸기 전에 운영자가 확인할 것은 무엇인가요?",
      "choices": [
        {
          "label": "대표 요청을 각 환경에 보내고 각 요청을 처리하는 버전을 확인합니다.",
          "verdict": "best",
          "outcome": "어느 방향으로든 시험한 목적지가 준비되어 있습니다.",
          "explain": "상태 응답만으로 어느 모델이든 클라이언트 페이로드를 받는다는 것을 보일 수 없습니다.",
          "next": "second"
        },
        {
          "label": "전환 전에 용량 절약을 위해 이전 환경을 폐기합니다.",
          "verdict": "avoid",
          "outcome": "즉시 돌아갈 경로가 사라집니다.",
          "explain": "이전 환경을 다시 구축하면 전환 실패 중 복구 시간이 늘어납니다."
        }
      ]
    },
    "second": {
      "prompt": "전환 후 합의된 오류 한도를 초과했습니다. 실행 절차는 되돌리기를 요구합니다. 운영자는 복구를 어떻게 확인해야 할까요?",
      "choices": [
        {
          "label": "이전 라우팅 설정을 저장만 하고 적용하지 않습니다.",
          "verdict": "avoid",
          "outcome": "트래픽이 계속 실패 버전으로 전달됩니다.",
          "explain": "저장된 설정은 적용하고 검증해야 복구 근거가 됩니다."
        },
        {
          "label": "이전 경로를 복원하고 응답 버전과 클라이언트 오류율을 확인합니다.",
          "verdict": "best",
          "outcome": "복구 기록에 클라이언트 결과가 포함됩니다.",
          "explain": "라우팅 설정과 실제 응답을 함께 확인하면 되돌린 뒤 어떤 버전이 요청을 처리했는지 알 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **두 version을 배포하면 모두 canary라고 부릅니다.** Canary에는 live traffic의 통제된 후보 노출이 필요합니다.
- **Blue-green이 노출을 제한한다고 가정합니다.** 전체 cutover는 모든 요청을 한 번에 노출할 수 있습니다.
- **Validation 성공을 모델 품질 증거로 취급합니다.** 업무 성능은 별도로 확인해야 합니다.
- **다른 기간을 그대로 비교합니다.** Traffic량, 계절성, 요청 구성을 고려합니다.
- **Rollback 시험 전에 이전 path를 제거합니다.** Release 위험이 수용될 때까지 유지합니다.
- **표본이 불충분한데 traffic을 확대합니다.** 합의 기준을 기다리거나 불확실성을 기록합니다.
:::

:::exam-lens 시험 초점
- Routing 동작과 노출 방식으로 blue-green 및 canary를 비교합니다.
- 위험, traffic, 운영 역량을 기준으로 rollout을 선택합니다.
- Pre-deployment validation이 확인하는 것과 확인하지 않는 것을 설명합니다.
- Offline 평가, interface test, endpoint 검사, live 근거를 결합합니다.
- 문서화된 rollback과 이전 model path를 유지합니다.
:::

## 요약
- Blue-green은 대체 path를 준비해 cutover에서 traffic을 전환합니다.
- Canary는 양 entity를 비교하면서 후보 노출을 점차 높입니다.
- Pre-deployment 검사는 평가를 보완하지만 대체하지 않습니다.
- 유용한 rollout에는 신호, 최소 표본, owner, rollback 단계가 필요합니다.
- Release 승인 전까지 이전 serving path를 유지합니다.
