---
id: dbmlp-l-2.1b
exam: databricks-machine-learning-professional
lang: ko
title: "ML 모델 승격 흐름과 검증 게이트 설계"
summary: "코드와 모델 아티팩트의 승격 책임을 구분하고 명시된 모델 버전 및 검증 근거를 각 생명주기 단계에 전달합니다."
---
## 시나리오
결제 회사의 새 fraud 모델이 오프라인 평가를 통과했습니다. 엔지니어는 승인된 code, feature, model version을 식별할 수 있도록 production에 옮기려 합니다. 현재는 notebook을 복사하고 production endpoint를 수동 편집합니다. ML 책임자는 감사 및 반복 실행이 가능한 생명주기와 승격 흐름을 정의해야 합니다.

## 알아야 할 내용
### Development, staging, production 구분
Development에서는 data scientist가 feature를 탐색하고 후보 모델을 학습합니다. 이 환경의 접근은 반드시 통제되어 있지는 않으며 권한에 따라 개발 데이터 또는 승인된 production 데이터를 사용할 수 있습니다. 결과물은 검토 가능한 code와 후보 근거여야 합니다. 나중에 notebook을 다시 실행하겠다는 비공식 약속만으로는 충분하지 않습니다.

Staging에서는 production과 비슷한 환경에서 project code 및 구성요소 사이의 상호작용을 시험합니다. 임시 모델과 테이블은 staging 전용 Unity Catalog 자산으로 둡니다. Unit test는 작은 함수 동작을 검사하고 integration test는 feature, training, inference, monitoring, serving이 연결되는 동작을 확인합니다. Test 자산은 이후 제거할 수 있지만 test 결과와 release 근거는 보존합니다.

Production에는 더 엄격한 접근 및 변경 통제가 필요합니다. Production job은 승인된 code, 알려진 dependency, 거버넌스가 적용된 데이터를 사용해야 합니다. 배포 기록에는 source version, target workspace, 관련 resource 구성이 분명해야 합니다. 정상 release 경로 밖에서 수동 수정하면 실제 환경이 source 정의와 달라질 수 있습니다. 그러면 이후 배포가 그 수정을 덮어쓰거나 같은 상태를 다시 만들지 못합니다.

### Pipeline이 code와 model artifact 중 무엇을 승격하는지 결정
MLOps workflow에서는 code가 환경 사이에서 승격되고 모델은 대상 환경의 production 데이터와 구성으로 학습될 수 있습니다. 그러면 production 모델은 검토된 code로 생성되며 데이터 접근을 단순화할 수 있습니다. 다른 방법은 검증된 model artifact를 환경 간 승격하는 것입니다. 학습 비용이 높거나 정확히 시험된 artifact를 유지해야 할 때 적절할 수 있습니다.

두 방법은 서로 다른 운영 요구에 답합니다. Code를 승격하면 최종 production 학습 run은 staging 모델과 데이터 및 시점이 다를 수 있습니다. Artifact를 승격하면 시험한 모델 바이트를 보존하지만 production dependency, permission, 데이터와 호환되어야 합니다. 팀은 동일 artifact 유지, production 데이터로 재학습, 또는 관리된 절충 중 무엇을 보장할지 정합니다. 실제 배포 모델이 무엇인지 기록하지 않고 두 패턴을 혼합하지 않습니다.

Unity Catalog model registry는 관리되는 model version과 생명주기 metadata를 제공합니다. 등록된 버전은 구체적인 artifact와 관련 정보를 식별합니다. `Champion`, `Challenger` 같은 alias는 팀의 선택 상태를 나타낼 수 있지만 그 자체가 품질 평가를 뜻하지는 않습니다. 검증 pipeline은 필수 조건을 통과한 뒤에만 alias를 부여하거나 이동해야 합니다.

### 명시적인 validation 및 deployment gate 구성
Model validation은 필수 metadata, signature, 입력 형식, permission, 평가 metric, 선택된 slice를 검사할 수 있습니다. 정확한 검사는 사용 위험에 따라 정합니다. 규제된 의사결정이라면 compliance와 인구 또는 상품별 성능을 확인할 수 있습니다. 소비자 추천 모델은 품질 및 endpoint 비용에 중점을 둘 수 있습니다. 후보를 실행하기 전에 기준을 정해 결과가 나온 뒤 승인 규칙을 바꿔 낮은 품질을 합리화하지 못하게 합니다.

Deployment 단계는 검증된 후보를 승격하거나 현재 모델과 비교하거나 serving 인프라를 만들 수 있습니다. Pipeline은 training 단계에서 분명한 model URI 또는 version을 받아야 합니다. 변할 수 있는 notebook 상태나 암묵적인 `latest` 이름에 의존하지 않습니다. Registration API가 version을 반환하면 validation과 deployment에 그 version을 전달해 모든 단계가 동일한 후보를 처리하도록 합니다.

Deployment와 inference는 서로 다른 생명주기 책임입니다. Deployment pipeline은 endpoint와 traffic을 구성합니다. Inference pipeline은 입력을 보내고 prediction을 기록합니다. 새 모델 version이 endpoint에 배포되어도 batch job은 이전 모델을 계속 사용할 수 있습니다. 각 경로의 버전을 기록하고 release를 동기화할 방법을 계획합니다. Rollback에 대비해 함께 복구해야 하는 이전 버전, traffic 구성, feature 정의를 확인합니다.

### 각 전환의 근거 보존
Source commit, 학습 데이터 기간, feature 정의, metric, validation 상태를 model version 또는 생성 run에 연결합니다. 누가 언제 release를 승인했는지 감사 기록으로 남깁니다. CI/CD pipeline은 validation이 실패하거나 수동 승인이 필요할 때 검토자에게 알릴 수 있습니다. Gate가 실패하면 승격을 멈추고 조치 가능한 근거를 남겨야 합니다. 다음 후보를 알리지 않고 고르는 방식은 피합니다.

조직 정책에 따라 development, staging, production의 catalog 또는 schema를 분리합니다. Resource 이름과 접근 통제도 환경 경계를 드러내야 합니다. Production workflow의 service principal은 feature 읽기, model 등록 또는 load, endpoint 업데이트에 필요한 권한만 받아야 합니다. 더 넓은 권한을 가진 사용자 계정으로 test하면 실제 production 권한 누락을 발견하지 못할 수 있습니다.

| 생명주기 단계 | 주요 책임 | 일반적인 근거 |
|---|---|---|
| Development | 실험 및 pipeline code 작성 | MLflow run, source commit, 후보 metric |
| Staging | production과 유사한 환경에서 통합 release 시험 | Unit 및 integration test 결과, 임시 자산 |
| Validation | 특정 후보의 진행 가능 여부 결정 | Version URI, schema 검사, metric, slice 결과 |
| Production deployment | Job, endpoint, 승인 version 구성 | 배포 기록, model version, traffic 설정 |
| Monitoring | 품질, drift, 서비스 문제 감지 | Inference table, monitor metric, alert |

## 실제 적용
Fraud 팀은 development catalog에서 후보를 만들고 version URI를 기록합니다. Staging pipeline은 바로 그 URI를 load하고 입력 signature를 확인하고 대표 holdout에서 점수를 계산하며 serving identity가 feature dependency를 읽을 수 있는지 검사합니다. Release 단계는 모든 검사를 통과한 뒤에만 후보를 승격합니다. Production 배포 기록에는 선택된 version과 endpoint 구성을 남깁니다.

```text
development training
  -> candidate model URI
  -> staging validation of that URI
  -> approval and production registration or promotion
  -> deployment of the recorded model version
  -> monitoring of inference and endpoint behavior
```

Code 승격을 선택하더라도 비교 및 validation을 위해 staging 후보를 기록합니다. 그런 다음 승인된 production 입력을 사용해 production training code를 실행하고 새 production artifact version을 따로 기록합니다. Release 기록에는 production에서 모델을 다시 학습했음을 명시해 배포된 바이트가 staging artifact와 동일하다고 감사자가 가정하지 않게 합니다.

## 흔한 실수
- **Production을 test catalog로 씁니다.** 임시 staging 자산을 격리하고 production write를 제한합니다.
- **버전 없이 `latest`를 승격합니다.** Candidate URI 또는 version을 task 사이에 명시적으로 전달합니다.
- **Model alias를 validation으로 취급합니다.** Metric, 형식, 정책 검사를 통과한 뒤 alias를 변경합니다.
- **Code 승격과 artifact 승격을 혼동합니다.** Production이 재학습하는지 시험된 artifact를 배포하는지 기록합니다.
- **개발자 workspace에서만 시험합니다.** Staging 및 production identity로 권한과 동작을 검증합니다.
- **Batch와 endpoint version이 다를 수 있음을 잊습니다.** Inference 경로별 version을 기록하고 감시합니다.

## 시험 초점
- Development, staging, validation, deployment, monitoring의 책임을 연결합니다.
- Code 승격과 model artifact 승격의 차이를 비교합니다.
- Unity Catalog model version과 alias가 나타내는 정보를 설명합니다.
- 부적격 후보를 멈추는 validation gate를 설계합니다.
- Pipeline 단계 사이에 명시적인 model version을 전달하고 production 동작을 기록합니다.

## 요약
- Model 생명주기는 개발, 통합 시험, 후보 검증, production 배포, 모니터링을 분리합니다.
- Code 또는 artifact 중 무엇을 승격하는지 팀이 정하고 release 기록에 남깁니다.
- 등록 model version 및 alias는 자체적으로 후보 품질을 승인하지 않습니다.
- Pipeline은 `latest` 대신 정확한 model URI 또는 version을 단계 사이에 전달합니다.
- Batch와 endpoint 버전을 각각 기록하고 permission 및 rollback을 확인합니다.
