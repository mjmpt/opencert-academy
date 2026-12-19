---
id: dbmlp-l-2.3
exam: databricks-machine-learning-professional
lang: ko
title: "Declarative Automation Bundles로 ML 환경 재현"
summary: "ML 작업, 실험, 등록 모델, 서빙 endpoint를 환경 간 버전 관리 리소스로 구성합니다."
---
## 시나리오
의료 분석팀은 개발, 테스트, production workspace를 따로 운영합니다. 엔지니어는 각 workspace에서 training job, MLflow experiment, 등록 모델, serving endpoint를 수동으로 만듭니다. Endpoint 설정이 서로 달라지고 승격 대상 catalog를 잘못 고르는 일이 있습니다. 플랫폼 책임자는 코드 검토에서 확인할 수 있고 각 환경에 반복 적용할 프로젝트 정의를 원합니다.

## 알아야 할 내용
### 환경도 프로젝트의 일부
ML 프로젝트에는 Python training code 외에도 feature 계산 job, 모델 평가 task, MLflow experiment, 등록 모델, serving endpoint, 권한, 환경별 설정이 포함될 수 있습니다. 이 자산이 수동으로 만든 workspace 객체로만 있으면 source repository가 실제 배포 상태를 온전히 설명하지 못합니다. 나중에 workspace를 다시 만들 때 무엇을 배포했는지 추측하게 됩니다.

Declarative Automation Bundles(이전 명칭 Databricks Asset Bundles)는 프로젝트 source와 Databricks resource를 하나의 버전 관리 디렉터리에 기술합니다. `databricks.yml` 파일은 bundle과 target을 설명합니다. Resource 정의에는 job, pipeline, Model Serving endpoint, MLflow experiment, 등록 모델이 들어갈 수 있습니다. Bundle은 배포 절차가 일관된 입력을 사용하게 하고 project resource 변경을 code 변경과 함께 검토하게 합니다.

Bundle은 보안 검토를 대신하거나 설정이 올바르다고 보장하지 않습니다. 접근 권한, compute 선택, data 위치, service identity, production 통제를 계속 점검해야 합니다. Bundle은 이런 선택을 보이고 반복 가능하게 합니다. CI가 선언된 구성을 검증 및 배포하고, reviewer는 production workspace에 도달하기 전 변경 내용을 볼 수 있습니다.

### Target으로 환경 표현
Target은 bundle을 development, staging, production 같은 환경에 연결합니다. Workspace host를 고르고 환경별 값을 지정할 수 있습니다. 예를 들어 개발은 development catalog를, 운영은 production catalog를 사용합니다. 같은 검토된 resource 구조를 사용하고 배포 시 올바른 target 값을 적용합니다.

환경 차이를 명시합니다. Target은 workspace 경로, catalog 이름, endpoint model version 등 지원 속성의 variable 또는 override를 지정할 수 있습니다. Bundle 전체를 환경마다 복제하지 않습니다. 복제하면 구성이 서로 달라집니다. 반대로 workspace 경계가 다르다고 모든 환경에 같은 값을 강제하지도 않습니다. 명시된 target이 있는 단일 codebase가 비교와 운영을 쉽게 합니다.

Production 배포는 필요한 권한만 가진 자동화 identity로 수행합니다. 개발자의 대화형 identity는 개발에는 유용하지만 production을 갱신하는 유일한 방식이어서는 안 됩니다. 환경 인증은 지원되는 인증 방식과 보호된 CI 설정에 두고 source file에 비밀을 넣지 않습니다. Version control에 있는 bundle은 값의 참조만 두고 secret을 포함하지 않습니다.

### ML 자산과 resource 종속성 정의
Experiment resource는 tracking run이 저장될 안정된 위치를 project 배포에 포함합니다. 등록 모델 resource는 적절한 catalog와 schema의 관리 모델 정체성을 선언합니다. Serving endpoint resource는 inference interface와 제공할 모델 구성을 설명합니다. Job은 모델 학습 또는 검증을 수행해 후속 task에 결과를 전달할 수 있습니다. Resource 참조와 dependency가 의도한 실행 순서를 나타내야 합니다.

Endpoint resource에는 제공할 entity와 traffic 구성을 선언할 수 있습니다. 모델 이름과 버전이 endpoint에서 사용되기 전에 존재해야 합니다. 별도 training job이 새 버전을 만들 수 있으며 release 절차가 해당 버전을 어떻게 선택할지 결정해야 합니다. 선언형 endpoint file은 원하는 상태를 표현합니다. Bundle 배포는 file의 구성을 적용하고 bundle 밖에서 수동으로 바뀐 값을 되돌릴 수 있습니다.

Bundle이 endpoint 구성을 관리하기 시작하면 ad hoc UI 변경을 이어가지 않습니다. 수동 변경은 기준 상태를 두 개 만들 수 있습니다. 긴급 수정이 필요하면 기록하고 다음 배포 전에 version-controlled file에 반영합니다. 배포가 선언된 resource 구성 전체를 대체할 수 있으므로 변경 diff를 면밀히 검토합니다.

### CLI로 검증하고 배포
Databricks CLI의 bundle 명령으로 target에 대한 project 구성을 검증하고 배포합니다. Validation은 deployment 전에 구성 문제를 찾습니다. Deployment는 선택 target의 resource를 업로드하고 적용합니다. Target 선택은 중요하므로 CI에서 환경을 명시합니다. 특히 production과 development가 서로 다른 workspace profile을 사용한다면 target을 생략하지 않습니다.

Validation은 모델의 통계 품질을 시험하거나 serving 요청이 성공한다고 증명하지 않습니다. CLI와 workspace 맥락에 맞는 bundle 구성을 확인합니다. 이후 feature 접근, 모델 적재, 요청 schema, endpoint 준비 상태, monitoring을 test합니다. Bundle revision, target, model version, test 결과를 연결하는 배포 기록을 남깁니다.

| Resource | Bundle에서의 역할 | 환경별 결정 |
|---|---|---|
| MLflow experiment | 안정된 tracking 위치 | Project 경로 또는 workspace 범위 experiment 이름 |
| 등록 모델 | 관리되는 모델 정체성 | 각 환경의 catalog와 schema |
| Training job | 반복 가능한 feature, 학습, 검증 작업 | Compute, data, 실행 identity |
| Serving endpoint | Inference 구성 | Workspace, model version, workload, traffic 경로 |
| Bundle target | 배포 환경 선택 | Workspace host와 승인된 variable override |

## 실제 적용
팀은 project를 Git에 보관합니다. Bundle에는 training job, MLflow experiment, 관리 catalog 아래 등록 모델, serving endpoint를 정의합니다. Development와 production target은 서로 다른 workspace host 및 model catalog를 가리킵니다. Endpoint template은 선택한 model version을 받는 variable을 사용합니다. 기본값은 development에 적합하고 production 값은 검토 후 override합니다.

```yaml
bundle:
  name: claims-model

targets:
  dev:
    default: true
    mode: development
    workspace:
      host: https://dev-workspace.example
  prod:
    mode: production
    workspace:
      host: https://prod-workspace.example

resources:
  model_serving_endpoints:
    claims_endpoint:
      name: claims-risk
      config:
        served_entities:
          - name: claims-risk-v1
            entity_name: main.ml.claims_risk
            entity_version: '1'
            workload_size: Small
            scale_to_zero_enabled: true
        traffic_config:
          routes:
            - served_entity_name: claims-risk-v1
              traffic_percentage: 100
```

위 값은 구조를 보여주는 예시입니다. 실제 project에서는 환경에 맞는 workspace, catalog, model version, workload 크기, identity를 정합니다. CI의 pull request는 먼저 unit test와 bundle validation을 실행합니다. 승인된 merge는 staging에 배포되고 integration test가 job 및 endpoint를 확인합니다. Release 승인을 받으면 production target으로 검토된 구성을 배포합니다.

```sh
databricks bundle validate -t dev
databricks bundle deploy -t dev
```

배포 후 endpoint의 served model version을 확인하고 test request를 보낸 뒤 반환 prediction의 schema를 검사합니다. Deployment 결과와 현재 bundle revision을 저장합니다. Rollback은 마지막으로 정상 동작한 bundle 구성 또는 model version을 검토해 다시 배포하는 절차입니다. Endpoint를 되돌려 보이게 하려고 등록 model version을 삭제하지 않습니다. Model lineage를 유지하면 incident를 조사할 수 있습니다.

Reviewer가 등록 모델 위치를 바꾸거나 새 버전으로 endpoint traffic을 늘리는 diff를 보면 변경 내용을 source control에서 확인할 수 있습니다. Platform identity가 배포를 수행합니다. 분석가는 일반 production write 권한 없이 모델 결과와 endpoint 상태를 읽을 수 있습니다. 이 구조는 resource 생성을 반복 가능하게 하고 사람의 release 결정을 감사할 수 있게 합니다.

## 흔한 실수
- **Bundle을 job file 하나로 취급합니다.** Project와 함께 배포해야 하는 지원 ML resource를 포함합니다.
- **환경마다 독립 복사본을 관리합니다.** 명시적 target과 제한된 override로 구성 drift를 줄입니다.
- **Bundle YAML에 credential을 넣습니다.** Secret은 보호된 인증 및 환경 설정을 사용합니다.
- **배포 후 endpoint를 수동 편집합니다.** 긴급 변경도 다음 배포 전에 source에 반영합니다.
- **Validation 성공이 모델 품질을 증명한다고 생각합니다.** Model check와 integration test를 이어서 실행합니다.
- **Target을 명시하지 않고 배포합니다.** 의도한 workspace를 선택하고 release log에서 확인합니다.

## 시험 초점
- Bundle이 code와 resource 정의를 반복 배포하도록 묶는 방식을 설명합니다.
- Experiment, 등록 모델, serving endpoint가 배포 resource임을 인식합니다.
- Target을 이용해 동일 project를 서로 다른 workspace 환경에 구성합니다.
- Bundle 배포가 선언 구성을 적용해 수동 변경을 덮어쓸 수 있음을 이해합니다.
- Bundle validation과 model evaluation 및 serving integration test를 구별합니다.

## 요약
- Declarative Automation Bundles는 code와 Databricks resource를 함께 버전 관리합니다.
- Target은 workspace별 배포 값을 선택합니다.
- CI에서는 올바른 target과 권한을 가진 자동화 identity를 사용합니다.
- Bundle validation 뒤 모델, 데이터 접근, endpoint 동작을 따로 확인합니다.
- Rollback은 등록 버전 및 lineage를 보존하면서 이전 정상 구성을 다시 배포합니다.
