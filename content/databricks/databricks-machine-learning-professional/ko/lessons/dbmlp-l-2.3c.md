---
id: dbmlp-l-2.3c
exam: databricks-machine-learning-professional
lang: ko
title: "Bundle 구성과 환경 인증 정보 분리"
summary: "비밀을 commit하지 않고 bundle target과 변수로 일관된 ML resource를 환경별 배포합니다."
---
## 시나리오
Machine learning platform 팀은 같은 scoring workflow를 development, staging, production에 배포합니다. 개발자가 편의를 위해 production workspace URL과 endpoint 이름을 local 구성 파일에 복사한 뒤 실수로 commit했습니다. 팀은 중복 구성을 Declarative Automation Bundle target으로 바꾸고 승인된 credential 시스템에 secret을 보관하며 각 환경의 배포 계획을 검토 가능하게 만들어야 합니다.

## 알아야 할 내용
### Bundle은 resource를 code로 설명
Databricks Declarative Automation Bundles는 project source와 resource 정의를 묶어 validation, deployment, execution에 사용합니다. Bundle은 job, Model Serving endpoint, experiment, 기타 지원 resource를 정의할 수 있습니다. Source control에 구성을 두면 문서화되지 않은 console 편집 순서보다 의도한 배포를 검토하고 재현하기 쉽습니다.

Target을 사용하면 하나의 bundle로 여러 환경을 나타낼 수 있습니다. Development target은 개발자 workspace 경로와 development mode를 사용할 수 있습니다. Production target에는 운영 전용 resource 값과 배포 동작을 지정할 수 있습니다. 가능한 한 공통 resource 구조는 한 곳에서 공유하고 차이는 명시합니다. Workspace마다 bundle 디렉터리를 복제하면 정의가 시간이 지나며 서로 달라집니다.

Variable에는 catalog, schema, endpoint 이름, workspace 기준 경로처럼 target별로 다른 구성값을 둘 수 있습니다. Variable 이름은 의미를 분명하게 정하고 모든 target에 안전한 경우에만 기본값을 둡니다. Local 배포에서 production target을 선택하지 않았는데 production catalog가 기본값으로 사용되게 하지 않습니다. 적용 전에 실제 해석된 값을 검토합니다.

### Credential은 구성과 분리
Workspace host와 인증 정보는 일반 모델 parameter가 아닙니다. 개발에서는 구성된 developer profile, 자동화에서는 승인된 service identity처럼 배포 맥락에 맞는 지원 Databricks 인증 방식을 사용합니다. Token, client secret, private key, password를 bundle YAML, repository file, notebook, build log에 기록하지 않습니다. 민감한 이름의 variable이라고 해서 자동으로 secret이 되는 것은 아닙니다.

Resource를 배포하는 identity와 배포된 job을 실행하는 identity는 다를 수 있습니다. Deployer는 bundle resource를 생성 또는 수정할 권한이 필요합니다. Job 또는 serving identity는 runtime에 model artifact, feature table, 필요한 secret을 읽을 권한이 필요합니다. Deployer에 넓은 권한을 줘도 runtime 접근이 올바르게 되는 것은 아닙니다. 실제로 실행되는 단계마다 identity를 시험합니다.

비밀이 아닌 구성값은 명시하고, secret 참조는 승인된 secret mechanism으로 해석되게 합니다. Rendered configuration과 log에서 credential이 노출되지 않는지 확인합니다. Process listing이나 build log에 남을 수 있다면 command-line argument로 secret을 전달하지 않습니다. 실행 환경에서 지원하는 credential provider를 사용합니다.

### Deployment mode와 state를 신중히 관리
Development mode와 production mode는 서로 다른 workflow를 지원합니다. Development mode는 개발자의 배포를 격리하고 반복 수정을 도울 수 있습니다. Production mode는 통제되고 안정적인 resource를 위한 것입니다. Target의 mode는 resource 이름과 관리 방법을 바꾸므로 이미 운영 중인 workspace에 적용하기 전 동작을 확인합니다.

Bundle은 project가 관리하는 resource를 찾을 수 있도록 deployment state를 유지합니다. 구성에서 resource를 제거하면 생명주기에 영향을 줄 수 있습니다. 파괴적인 변경은 적용 전에 deployment plan과 state 변화를 검토합니다. Production 수정에는 code review와 release identity를 사용합니다. Validation 명령 성공은 resource가 이미 배포됐거나 deployment가 성공했다는 뜻이 아닙니다.

| 구성 항목 | Bundle target 또는 variable | Credential 시스템 |
|---|---|---|
| Catalog와 schema | 예, 환경별 값 | 아니요 |
| Endpoint 또는 job 이름 | 예, resource 정의 또는 variable | 아니요 |
| Workspace host | Target context 또는 지원 profile | 비밀 값 아님 |
| Access token | 평문 bundle 값으로 금지 | 승인된 identity provider 사용 |
| Runtime secret | 지원되는 secret scope 참조 | 통제된 secret store |

## 실제 적용
Project는 공통 model serving resource를 정의하고 staging 및 production target을 별도로 둡니다. Target별 variable은 해당 환경의 catalog, schema, endpoint 이름을 고릅니다. CI identity는 플랫폼이 지원하는 방식으로 인증합니다. Bundle을 validation한 뒤 deployment plan에서 예상치 못한 resource 교체나 삭제가 있는지 검토합니다. 승인된 release job만 production target을 적용합니다.

```yaml
bundle:
  name: churn-model-release

variables:
  catalog:
    description: Catalog used by the target environment
  endpoint_name:
    description: Serving endpoint for this target

targets:
  staging:
    mode: development
    default: true
    variables:
      catalog: ml_staging
      endpoint_name: churn-staging
  production:
    mode: production
    variables:
      catalog: ml_prod
      endpoint_name: churn-prod
```

예시는 target별 비밀이 아닌 설정값을 보여줍니다. 정확한 bundle resource 구문과 지원 field는 변경될 수 있으므로 현재 schema로 project를 validation합니다. 배포 identity는 이 file 밖에서 구성합니다. Runtime secret은 variable 값에 복사하지 않고 지원되는 secret mechanism의 참조로 사용합니다.

Production 배포 전에 reviewer는 target, 해석 resource 이름, workspace identity, 권한, 예정 변경을 확인합니다. Pipeline은 대화형 사용자가 아닌 release 전용 identity를 사용하며 credential 없이 deployment log를 보관합니다. 배포 후 확인에서 endpoint 또는 job이 존재하고 의도한 model version을 참조하는지 검사합니다. Runtime test에서는 별도 실행 identity가 필요한 data와 secret에 접근할 수 있는지 확인합니다.

배포가 실패하면 운영자는 재시도하기 전에 선택 target과 실패 단계를 기록합니다. Configuration validation 오류는 source를 수정하고 다시 review해야 합니다. Authentication 오류는 구성 identity와 workspace 접근을 확인해야 합니다. Runtime access 오류는 release identity 권한을 넓히는 대신 job identity의 grant를 조사합니다. 원인별로 실패한 단계에만 수정을 적용합니다. 환경별 비밀이 아닌 해석값도 release 기록에 남깁니다. 어느 catalog, schema, endpoint 이름에 모델이 배포되었는지 확인하고 해당 구성을 목표로 rollback하는 데 도움이 됩니다.

## 흔한 실수
- **Token을 bundle에 commit합니다.** Credential은 지원 identity 및 secret 시스템에 보관합니다.
- **Production 값을 기본값으로 둡니다.** Production target은 명시적으로 선택하게 합니다.
- **Workspace마다 bundle 전체를 복제합니다.** Resource 정의는 공유하고 필요한 차이만 분리합니다.
- **Deployer 권한과 runtime 권한을 혼동합니다.** 각 identity가 실제 사용하는 resource로 시험합니다.
- **Production plan에서 resource 변경을 보지 않습니다.** 적용 전 해석 plan을 검토합니다.
- **Validation을 배포로 취급합니다.** Validation은 구성을 확인하고 deployment는 workspace resource를 변경합니다.

## 시험 초점
- Bundle target과 variable이 환경별 배포를 지원하는 방식을 설명합니다.
- Resource 구성과 인증 credential을 분리합니다.
- Development 및 production mode의 배포 동작을 구별합니다.
- 배포 시점과 runtime의 권한 요구를 각각 식별합니다.
- Production 변경 전에 target 해석과 deployment plan을 검토합니다.

## 요약
- Bundle target은 같은 project resource를 환경별 구성으로 배포합니다.
- 비밀은 version-controlled 설정과 일반 variable 값에 저장하지 않습니다.
- Deployment identity와 runtime identity의 권한을 별도로 확인합니다.
- Mode, state, resource 변경의 결과를 production 적용 전에 검토합니다.
- Validation 성공과 실제 deployment 및 runtime 확인을 구별합니다.
