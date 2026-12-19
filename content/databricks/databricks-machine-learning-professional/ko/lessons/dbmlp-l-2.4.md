---
id: dbmlp-l-2.4
exam: databricks-machine-learning-professional
lang: ko
title: "자동화된 모델 재학습 트리거와 거버넌스"
summary: "모니터링 신호를 재학습과 연결하고 각 후보를 안정된 프로덕션 모델 및 릴리스 기준과 비교합니다."
---
## 시나리오
대출팀은 누락된 income feature가 늘고 대출 승인 모델의 precision이 낮아진 것을 발견했습니다. 데이터 품질 monitor와 inference dashboard에 경보가 표시되지만, 현재는 담당자가 notebook을 열고 수동으로 재학습합니다. 팀 리더는 경보가 통제된 학습 workflow를 시작하되, 성능이 부족한 후보가 자동으로 production 모델을 대체하지 않도록 하려 합니다.

## 알아야 할 내용
### 트리거는 워크플로 시작이지 자동 승격이 아님
정기적으로 학습 데이터가 들어오면 일정에 따라 재학습할 수 있습니다. 입력 분포나 모델 성능의 변화에 반응하는 trigger를 사용할 수도 있습니다. Databricks는 먼저 주기적 재학습으로 시작하고 사용 사례가 요구할 때 trigger 기반 방식으로 옮기도록 권장합니다. 모니터링 query 또는 alert를 지원되는 notification이나 webhook으로 workflow에 연결할 수 있습니다.

경보는 조건이 충족됐다는 근거이지, 재학습이 올바른 대응이라는 증명은 아닙니다. Drift 경보는 실제 모집단 변화, source schema 결함, 누락 partition, 측정 오류 중 하나를 반영할 수 있습니다. Label을 기다려야 하는 성능 경보는 늦게 도착할 수 있습니다. 학습을 시작하기 전에 monitor metric이 최신인지, 데이터 구간이 완전한지, 같은 미해결 문제로 trigger가 반복해서 발생하는지 확인합니다.

Workflow를 trigger, 데이터 검증, 학습, 평가, 등록, 배포 결정 단계로 나눕니다. 재학습은 후보 모델을 만들 수 있지만 production traffic에 노출할 필요는 없습니다. 단계를 분리하면 잡음이 큰 신호의 영향을 줄이고 처리 과정을 검토 가능한 기록으로 남길 수 있습니다. 입력 구간이 유효하지 않으면 모델을 후보로 등록하기 전에 중단시켜 실패를 드러냅니다.

### 안정된 기준 모델과 후보 비교
자동 재학습은 해당 업무에 맞는 metric으로 후보를 선택해야 합니다. Workflow를 실행하기 전에 비교 지표를 고릅니다. 불균형 분류에서 accuracy만 보면 소수 클래스의 성능 저하를 놓칠 수 있습니다. 확률 보정값에 따라 업무 조치가 결정된다면 hard-label 지표보다 확률 민감 지표가 더 중요할 수 있습니다. 회귀에서는 오차 지표와 관련 slice를 평가합니다. 후보는 선택한 순위 지표가 높을 뿐 아니라 최소 품질 조건도 만족해야 합니다.

공정한 결정을 위해 비교 데이터도 적절해야 합니다. 후보와 현재 모델에 같은 holdout 데이터를 쓰거나, 문서화된 시간 순서 평가 방식을 적용합니다. 미래 사건을 예측한다면 무작위 split은 시간에 따른 data leakage를 만들 수 있습니다. 한 데이터셋으로 후보를 골랐다면 필요한 경우 별도의 최종 평가 데이터도 유지합니다. 비교를 다시 만들 수 있도록 데이터 기간, metric 정의, 후보 run을 기록합니다.

평가 시점에 production을 나타내는 모델을 기준으로 고정합니다. Unity Catalog 모델 alias는 `Champion`처럼 현재 배포 역할을, `Challenger`처럼 검증할 후보 역할을 가리킬 수 있습니다. 변경 가능한 alias를 사용하면 코드에 버전 번호를 넣지 않고도 현재 지정된 버전을 평가나 inference workflow가 참조할 수 있습니다. 긴 개발 기간 동안 시작 시점의 production 버전과 비교해야 한다면 해당 버전을 명시적으로 기록하고 고정합니다. `latest` 조회는 작업 도중 다른 버전을 가리킬 수 있습니다.

### 배포 전 검증 게이트
Training task는 등록 모델 버전이나 URI를 생성합니다. 별도의 validation task가 해당 후보를 불러와 필요한 metadata, 모델 형식, 성능, 선택된 data slice를 확인합니다. 모델과 관련된 조직 요구사항도 검사할 수 있습니다. 정의한 검사를 통과한 후보에만 배포 workflow가 요구하는 상태나 alias를 부여합니다.

모델 등록만으로 버전이 운영에 올라가지는 않습니다. 등록 모델은 정체성, 버전 이력, lineage, 거버넌스를 제공합니다. 어떤 버전에 traffic을 보낼지는 배포 workflow가 결정합니다. 새 버전이 registry에 있다는 이유만으로 production에 배포됐다고 보는 운영 실수를 방지해야 합니다.

배포 단계에서는 holdout 데이터로 challenger와 현재 champion을 오프라인 비교하거나 통제된 온라인 비교를 수행할 수 있습니다. 실시간 endpoint라면 점진적 rollout 또는 A/B testing으로 production traffic 근거를 모을 수 있습니다. 방식은 위험, 요청 규모, 신뢰할 label이 도착하는 속도에 따라 선택합니다. 후보 성능이 기준에 못 미칠 때 실행할 조치와 rollback 대상을 준비합니다.

| 신호 또는 workflow 단계 | 목적 | 다음 단계 전 확인 |
|---|---|---|
| Drift 또는 품질 경보 | 조사나 재학습이 필요한 조건 식별 | metric 최신성, source 상태, 데이터 기간 확인 |
| Training job | 승인된 데이터와 코드로 후보 생성 | 데이터 완전성 확인 및 lineage 기록 |
| 후보 평가 | 모델 품질과 선택 slice 비교 | 안정된 baseline을 기준으로 사전 임계값 적용 |
| 모델 등록 | 후보 버전과 출처 기록 | metadata와 관리되는 모델 위치 확인 |
| 배포 비교 | 오프라인 또는 온라인 환경에서 평가 | 승격에 필요한 승인 또는 정책 조건 적용 |
| Alias 또는 traffic 변경 | workload가 버전을 사용하게 함 | rollback 경로 유지 및 endpoint 동작 확인 |

### 트리거 workflow를 안전하게 운영
Retry는 안전하게 설계합니다. 일부 artifact를 쓴 다음 학습 job이 실패할 수도 있습니다. 각 run에 식별자를 부여하고 데이터 기간과 코드 revision을 기록하며, 부분 산출물을 검증된 후보로 취급하지 않습니다. 하나의 alert가 반복적으로 trigger될 수 있다면 중복 제거 또는 incident 상태를 사용해 여러 재학습 실행이 서로 다른 버전을 동시에 승격하려고 경쟁하지 않도록 합니다.

Workload에 맞춰 compute, retry, 동시 실행 수의 한도를 둡니다. 검증 실패와 재학습 실패를 통지합니다. 원인 분석을 위해 실패 run의 근거를 보존합니다. 모델 품질, endpoint 상태, 데이터 품질은 서로 다른 문제입니다. Endpoint가 정상이어도 예측의 유용성은 떨어질 수 있습니다. 반대로 모델 통계는 양호해도 endpoint latency 또는 error rate가 서비스 요구사항을 위반할 수 있습니다.

## 실제 적용
대출팀의 monitor는 매일 데이터 품질과 모델 metric을 기록합니다. Scheduled SQL alert는 합의한 누락 feature 비율이나 품질 metric이 임계값을 넘었는지 확인하고 notification을 통해 통제된 workflow trigger를 호출합니다. 학습 전에 workflow는 대상 source partition이 완성됐고 monitor 결과가 현재 data window를 가리키는지 검증합니다.

Training job은 승인된 학습 기간을 읽고 MLflow run을 기록한 다음 Unity Catalog에 후보 모델 버전을 등록합니다. Validation job은 기록된 URI로 정확한 후보를 불러와 현재 production alias가 가리키는 버전과 비교합니다. 고정된 test window, 전체 성능, 선택한 고객 segment를 평가합니다. 검사를 통과하면 challenger alias를 부여합니다. 실패하면 production traffic은 그대로 두고 실패 상태를 기록해 모델 담당자에게 알립니다.

```text
Monitor metric -> threshold alert -> workflow trigger
     -> validate source window -> train candidate -> register version
     -> compare candidate with production reference
     -> pass: controlled rollout | fail: notify and retain current version
```

오프라인 검사를 통과한 후보에 대해서는 배포 workflow가 작은 traffic 비율로 시작하거나 승인된 다른 비교를 수행합니다. Endpoint error, latency, label이 도착한 뒤 확인할 모델 품질 근거를 관찰합니다. 릴리스 정책에 따라 traffic을 늘리거나 이전 버전으로 되돌립니다. Alias 또는 endpoint 구성은 배포 workflow만 갱신하며, 변경한 버전과 승인, 이유를 기록합니다.

경보가 고장 난 upstream source에서 비롯되면 source validation 단계가 재학습을 중단하고 운영 incident를 엽니다. 불완전한 데이터로 학습해 새로운 후보를 만든 뒤 모델 문제로 오해하는 일을 막습니다. Source를 복구한 다음 완전한 구간으로 workflow를 다시 실행하고 두 run 기록을 모두 보존합니다.

## 흔한 실수
- **재학습된 모든 모델을 즉시 승격합니다.** 후보 생성, 검증, 비교, 배포를 분리합니다.
- **오래됐거나 불완전한 monitor 결과에 반응합니다.** 학습 전에 metric 시각과 source 완전성을 확인합니다.
- **불균형 문제에서 accuracy만으로 선택합니다.** 업무 손실과 확률 사용에 맞는 지표를 선택합니다.
- **변하는 최신 버전과 비교합니다.** 의도한 production alias를 기록하거나 기준 버전을 고정합니다.
- **중복 alert가 동시에 승격을 시도합니다.** run 식별자를 사용하고 trigger와 동시 실행을 제어합니다.
- **Registry 등록을 live 배포와 혼동합니다.** 승격 뒤 alias, endpoint 구성, traffic, 실제 요청을 확인합니다.

## 시험 초점
- 일정 기반 재학습과 alert 기반 재학습의 차이를 설명합니다.
- 배포 전에 데이터와 후보를 검증하는 workflow 단계를 설계합니다.
- 적절한 metric 및 비교 가능한 평가 데이터로 후보를 선택합니다.
- 시간에 걸쳐 후보를 평가할 때 안정된 production 기준을 사용합니다.
- 모델 등록과 배포가 생명주기의 서로 다른 단계인 이유를 설명합니다.

## 요약
- Monitor 신호는 재학습 workflow를 시작할 수 있지만 그 자체로 승격을 정당화하지는 않습니다.
- 학습 전에 source 완전성과 경보의 최신성을 확인합니다.
- 적합한 metric, 필요한 slice, 안정된 기준 모델로 후보를 비교합니다.
- 모델 버전 등록과 실제 배포는 서로 다른 workflow 단계입니다.
- 자동 재학습에는 실행 제어, 실패 통지, rollback 동작이 필요합니다.
- 배포 후 모델 품질과 endpoint 상태를 각각 확인합니다.
