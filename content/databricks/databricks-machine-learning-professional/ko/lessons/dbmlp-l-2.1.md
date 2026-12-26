---
id: dbmlp-l-2.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.1
lang: ko
title: ML 모델 생명주기 환경과 승격 통제
summary: 개발, staging, production 환경을 구분하고 각 단계의 Databricks 기능, 승격 근거, 롤백 책임을 연결합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
  title: Machine learning lifecycle
  checked: '2026-12-19'
  expect:
  - development, staging, and production
  - Register, stage and test models
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - Deploy code, not models
  - development stage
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
은행의 fraud 모델은 notebook 평가를 통과했지만 release 팀은 어떤 코드, 데이터 snapshot, 모델 버전으로 후보를 만들었는지 확인할 수 없습니다. Production workspace에는 광범위한 권한을 가진 실험용 job도 있습니다. 팀은 각 단계의 승인 경계를 명확히 하고 개발부터 serving까지 감사 가능한 경로를 만들어야 합니다.
:::

## 알아야 할 내용
### 생명주기 단계는 서로 다른 운영 환경
Development는 엔지니어가 데이터를 탐색하고 feature를 만들고 후보를 학습하며 실험을 비교하는 환경입니다. 반복 작업을 허용하되 접근을 통제하고 코드를 버전 관리해야 합니다. Staging에서는 production과 비슷한 구성 및 제한되거나 대표성 있는 데이터를 사용해 후보를 시험합니다. Production은 실제 업무 traffic을 처리하므로 더 강한 접근 제어, 변경 검토, 모니터링, 복구 절차가 필요합니다.

Workspace를 분리하거나 비슷한 수준의 격리 환경을 두면 단계 간 실수로 변경하는 일을 줄이고 서로 다른 권한을 설정할 수 있습니다. 환경 분리만으로 안전한 생명주기가 보장되지는 않습니다. Code, configuration, secret, data reference, experiment, model version이 환경 사이를 어떻게 이동하는지 정합니다. 필요하면 service principal과 환경별 구성을 사용합니다. 개발자의 개인 notebook identity만 production workflow를 운영할 수 있는 설계를 피합니다.

### Databricks 기능을 생명주기 업무에 연결
Git folders와 Git provider는 프로젝트 code를 버전 관리하고 feature, training, scoring, monitoring, test 로직의 변경 이력 및 검토를 지원합니다. MLflow experiment는 후보 run의 parameter, metric, artifact를 기록합니다. Unity Catalog 모델은 관리되는 model version과 lineage를 제공합니다. Lakeflow Jobs 또는 지원되는 orchestration은 반복 가능한 workflow를 실행합니다. Declarative Automation Bundles는 배포할 프로젝트 resource를 code로 정의합니다. Unity Catalog는 table, feature, model, function 접근을 관리합니다.

어떤 구성 요소도 전체 생명주기를 대신하지 않습니다. MLflow는 실험 기록을 만들지만 그 자체로 production 배포를 승인하지 않습니다. 등록 모델은 관리되는 정체성과 버전을 제공하지만 별도의 테스트와 배포 통제가 필요합니다. Job은 작업을 예약해도 code가 안전함을 보장하지 않습니다. 각 도구를 정해진 통제, 담당자, 보존할 근거에 연결합니다.

| 생명주기 활동 | Databricks 기능 | 보존할 근거 |
|---|---|---|
| Code 개발 및 검토 | Git folders와 Git provider | 검토된 commit 및 test 결과 |
| 후보 학습 run 비교 | MLflow experiments | Data reference, parameter, metric, artifact |
| 모델 정체성과 버전 관리 | Unity Catalog의 모델 | 등록 버전과 학습 run lineage |
| 반복 학습과 검사 자동화 | Lakeflow Jobs 또는 CI/CD workflow | Run 결과, 입력, log |
| 환경별 resource 정의 | Declarative Automation Bundles | 버전 구성 및 배포 기록 |
| Production endpoint 운영 | Model Serving 및 workspace 통제 | 배포 모델 버전, 접근, 상태, rollback 기록 |

### Code와 학습 artifact 중 무엇을 승격할지 결정
Databricks는 대부분의 경우 deploy-code 방식을 권장합니다. 검토가 끝난 training code를 development, staging, production으로 옮겨 각 환경에서 실행합니다. 따라서 production 모델은 production에 허용된 데이터를 사용해 production용 code로 학습됩니다. 이 방법은 production artifact를 다른 환경으로 내보낼 필요가 없어 production data 접근 제한을 지원할 수 있습니다.

학습이 매우 비싸거나 승인 절차가 변경 불가능한 모델 artifact 자체를 검증하고 승격하도록 정해졌다면 학습된 artifact를 옮기는 방식이 적절할 수 있습니다. 이때도 lineage와 호환성을 보존해야 합니다. Artifact를 만든 데이터와 code를 확인하고, 대상 환경에서 적재되는지, 권한과 dependency가 어떻게 통제되는지 정합니다. 한 방식을 의도적으로 선택합니다. code 승격과 artifact 승격을 섞으면서 어느 결과가 기준인지 불분명하게 만들지 않습니다.

### 승격 게이트와 rollback 정의
승격 조건을 명시적으로 정합니다. Unit 및 integration test 통과, 합의한 validation threshold 충족, 데이터 및 privacy 검사 통과, 담당자 승인 등이 조건일 수 있습니다. 후보를 development에 등록하고 staging에서 시험한 뒤 현재 Databricks model management 방식에 맞는 관리 버전 또는 alias로 production에 제공할 수 있습니다. Lifecycle label과 registry 동작은 현재 interface에 따라 달라집니다. 폐기된 workspace registry stage에 의존하지 말고 현재 Unity Catalog model 기능을 사용합니다.

Rollback은 운영 절차로 구체화합니다. 마지막으로 정상 동작한 model version, serving endpoint를 그 버전으로 가리키는 구성, rollback을 일으킬 신호를 정합니다. 모델만 되돌려도 호환되는 feature 정의나 입력 schema까지 복구되지 않을 수 있습니다. 이 dependency도 버전 관리하고 사고 전에 복구를 시험합니다. Release 기록에는 변경 내용과 승인자를 남깁니다.

### 여러 팀의 소유권 구분
Data owner는 관리 대상 input 및 feature table 접근을 통제합니다. ML engineer는 model code, 평가, inference 계약을 맡습니다. Platform engineer는 workspace, compute policy, 배포 identity, 공통 자동화를 관리합니다. Business owner는 허용할 오류와 운영 threshold를 정하고 승인합니다. 작은 팀에서는 한 사람이 여러 역할을 맡을 수 있지만 각 결정의 책임자는 이름으로 정해야 합니다.

각 환경 경계에서 권한을 검토합니다. Development 권한이 production 쓰기 권한을 뜻하면 안 됩니다. CI identity에는 선언된 resource 배포에 필요한 최소 권한만 부여합니다. Secret scope와 workspace별 값을 프로젝트 파일에 commit하지 않습니다. 같은 검토 code가 환경별로 이식 가능하도록 하고, 배포 시 올바른 catalog, endpoint, compute target을 선택하는 환경 구성을 둡니다.

## 실제 적용
은행은 source code를 Git repository에 두고 bundle target을 별도의 development, staging, production workspace에 배포합니다. Development job은 feature를 계산하고 후보를 학습하고 MLflow run을 기록한 다음 선택된 모델을 development catalog에 등록합니다. Pull request에서 code와 configuration을 검토합니다. Merge 뒤 CI가 빠른 unit test를 실행하고 staging에 배포합니다. Staging job은 승인된 대표 데이터셋을 사용하며 model endpoint integration 검사를 실행합니다.

Production 승격 전 검토자는 후보의 MLflow run, model lineage, 평가 결과, test report를 조사합니다. 승인된 production workflow는 같은 검토 code를 production target에 배포합니다. 합의된 deploy-code 정책에 따라 모델을 학습하거나 가져와 production catalog에 등록하고 serving endpoint를 갱신합니다. Monitoring은 요청 상태와 모델 동작을 점검합니다. Release 기록에는 commit, model version, endpoint 구성, 승인자, rollback 대상을 저장합니다.

Endpoint가 형식이 잘못된 결과를 반환하면 운영팀은 먼저 배포된 model version과 endpoint 구성을 확인합니다. 요청 schema를 model signature와 비교하고 배포 기록을 살펴봅니다. Rollback이 필요하면 통제된 deployment workflow로 알려진 정상 버전으로 전환한 뒤 synthetic request와 실시간 상태 metric을 확인합니다. 실패 버전을 삭제하지 않고 분석을 위해 해당 log와 lineage를 보존합니다.

:::predict 스테이징 보고서에는 모델 버전 `17`이 적혀 있지만 프로덕션 배포 기록은 버전 없는 `latest` 별칭과 다른 커밋을 가리킵니다. 승인 전에 무엇을 확정해야 할까요?
정확한 후보 버전과 생성 실행, 코드 개정, 데이터 참조, 검증 보고서를 확인합니다. 해당 아티팩트를 배포할지 검토된 코드를 다시 학습할지 프로덕션 워크플로의 문서화된 정책을 확인한 다음 릴리스 기록에 호환되는 명시적 버전을 요구합니다.
:::

### 사례 검토: 릴리스 정체성을 명확히 하기

좋은 릴리스 검토는 무엇이 바뀌었는지, 누가 승인했는지, 어떤 아티팩트나 학습 과정이 프로덕션에 도달했는지 답할 수 있어야 합니다. 이 사례에서 버전 `17`의 스테이징 보고서만으로 버전 없는 프로덕션 별칭을 검증할 수는 없습니다. 배포 시 별칭이 가리킨 대상을 추적하고 모델 버전 계보를 살핀 뒤 커밋과 환경 설정을 비교합니다. 프로덕션에서 검토된 코드를 다시 학습하는 정책이라면 기록에 이를 명시하고 생성된 프로덕션 모델을 별도로 식별해야 합니다. 아티팩트를 승격하는 정책이라면 정확히 시험된 버전을 릴리스에 지정합니다.

모델의 특성 계약, 런타임 의존성, 엔드포인트 구성이 대상 환경에서 호환되는지도 검토합니다. 코드가 그대로여도 워크스페이스별 카탈로그나 엔드포인트 설정이 바뀌면 동작이 달라질 수 있습니다. 배포 정체성과 롤백 대상을 기록하고 롤백 대상도 호환되는 특성 및 구성을 사용하는지 확인합니다. 스테이징 근거는 실제 배포 대상에 연결될 때만 의사결정을 뒷받침합니다. 버전 레이블이나 파이프라인 성공 표시가 그 연결을 대신하지 않습니다. 검토된 변경, 테스트, 모델 등록, 엔드포인트 상태까지 추적 가능한 연결이 필요합니다.

:::warning 흔한 실수
- **공유 workspace에 환경 이름만 붙입니다.** 운영 위험에 맞는 접근 및 배포 경계를 세웁니다.
- **Lineage 없이 artifact를 승격합니다.** 후보에 training run, code revision, data reference, 환경을 연결합니다.
- **Model registry가 release를 승인한다고 가정합니다.** 평가, test, 담당자 승인 게이트를 추가합니다.
- **Notebook으로만 production을 변경합니다.** 검토되고 반복 가능한 자동화와 감사 가능한 identity를 사용합니다.
- **Model file만 rollback합니다.** 호환 feature, schema, dependency, endpoint 구성을 확인합니다.
- **공유 source에 환경별 값을 고정합니다.** Code를 이식 가능하게 유지하고 배포 때 환경 설정을 적용합니다.
:::

:::exam-lens 시험 초점
- Git, MLflow, Unity Catalog, Jobs, Bundles, Model Serving을 생명주기 업무에 연결합니다.
- Development, staging, production의 책임 및 통제를 구별합니다.
- Databricks가 환경 사이에서 code 승격을 일반적으로 권장하는 이유를 설명합니다.
- Production 배포 전에 필요한 lineage 및 승인 근거를 식별합니다.
- 호환되는 모델과 serving 계약을 복구하는 rollback 방법을 선택합니다.
:::

## 요약
- 각 환경은 데이터 접근, 권한, 검토, 운영 수준에 맞게 구분합니다.
- Git, MLflow, Unity Catalog, Jobs, Bundles는 서로 다른 생명주기 통제를 지원합니다.
- Code 승격과 학습 artifact 승격은 lineage와 운영 책임이 다릅니다.
- 등록, 검증, 승인, production 배포를 분리합니다.
- Rollback은 모델뿐 아니라 호환되는 입력과 endpoint 구성을 복구해야 합니다.
