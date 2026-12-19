---
id: dbmlp-l-3.1c
exam: databricks-machine-learning-professional
lang: ko
title: "Blue-green 및 canary 릴리스 방식 비교"
summary: "운영 제약에 맞는 rollout 전략을 고르고 각 방식이 드러내는 근거와 안전한 전환을 준비합니다."
---
## 시나리오
여행 회사는 예약 추천에 계절 수요 모델을 사용합니다. Candidate가 오프라인 평가를 통과했지만 다음 deployment는 큰 명절 traffic peak와 겹칩니다. 팀은 traffic 전체를 한 번에 전환할지 측정한 일부만 점차 옮길지 골라야 합니다. Release 전에 할 수 있는 검사와 실제 부하에서만 드러나는 위험도 구분해야 합니다.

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
Release gates
1. Saved model loads in a clean environment.
2. Unit and integration checks pass for preprocessing and request schema.
3. Offline evaluation meets the agreed business threshold.
4. Endpoint validation and permission checks pass.
5. Canary or cutover begins with an owner, dashboard, and rollback action.
6. Final release decision records the metrics and model version.
```

Release owner는 전략이 incident 위험과 운영 capacity에 맞는 이유를 기록합니다. 위험이 낮은 내부 추천 시스템은 빠른 전환을 감당할 수 있습니다. 영향이 큰 의사결정 모델은 더 긴 canary, 지연 label 분석, model risk owner 승인이 필요할 수 있습니다. 전략은 노출을 통제하는 방법이며 업무 거버넌스를 대체하지 않습니다.

## 흔한 실수
- **두 version을 배포하면 모두 canary라고 부릅니다.** Canary에는 live traffic의 통제된 후보 노출이 필요합니다.
- **Blue-green이 노출을 제한한다고 가정합니다.** 전체 cutover는 모든 요청을 한 번에 노출할 수 있습니다.
- **Validation 성공을 모델 품질 증거로 취급합니다.** 업무 성능은 별도로 확인해야 합니다.
- **다른 기간을 그대로 비교합니다.** Traffic량, 계절성, 요청 구성을 고려합니다.
- **Rollback 시험 전에 이전 path를 제거합니다.** Release 위험이 수용될 때까지 유지합니다.
- **표본이 불충분한데 traffic을 확대합니다.** 합의 기준을 기다리거나 불확실성을 기록합니다.

## 시험 초점
- Routing 동작과 노출 방식으로 blue-green 및 canary를 비교합니다.
- 위험, traffic, 운영 역량을 기준으로 rollout을 선택합니다.
- Pre-deployment validation이 확인하는 것과 확인하지 않는 것을 설명합니다.
- Offline 평가, interface test, endpoint 검사, live 근거를 결합합니다.
- 문서화된 rollback과 이전 model path를 유지합니다.

## 요약
- Blue-green은 대체 path를 준비해 cutover에서 traffic을 전환합니다.
- Canary는 양 entity를 비교하면서 후보 노출을 점차 높입니다.
- Pre-deployment 검사는 평가를 보완하지만 대체하지 않습니다.
- 유용한 rollout에는 신호, 최소 표본, owner, rollback 단계가 필요합니다.
- Release 승인 전까지 이전 serving path를 유지합니다.
