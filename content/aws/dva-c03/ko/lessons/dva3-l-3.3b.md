---
id: dva3-l-3.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: ko
title: '배포 전략: 카나리, 선형, 블루/그린, 롤링, 불변'
summary: Lambda, ECS, EC2, Elastic Beanstalk에 맞는 배포 전략을 선택하고 구성합니다. CodeDeploy 사전 정의 구성, SAM DeploymentPreference, Elastic Beanstalk 배포 정책, 롤백 동작을 다룹니다.
sources:
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: 2026-12-13
  expect:
  - canary
  - linear
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.rolling-version-deploy.html
  title: Deploying applications to Elastic Beanstalk environments
  checked: 2026-12-13
  expect:
  - rolling
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html
  title: Deploy an existing application version (Elastic Beanstalk)
  checked: 2026-12-13
  expect:
  - immutable
  - rolling
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
---

:::brief 결함 릴리스가 롤백 여유 없이 100% 사용자에게 노출되었습니다
세 팀이 하나의 릴리스 일정을 공유합니다. 서버리스 주문 팀은 새 Lambda 코드를 먼저 소수의 사용자에게 보내려고 합니다. 카탈로그 팀은 Application Load Balancer 뒤에서 컨테이너 서비스를 Amazon ECS로 실행하며, 릴리스가 실패하면 몇 초 안에 되돌릴 수 있어야 합니다. 레거시 리포팅 앱은 인스턴스 4개로 Elastic Beanstalk에서 실행되며, 지난번 한 번에 전체 교체 방식의 배포로 5분 동안 서비스가 중단되었습니다. 플랫폼 리더는 각 팀에 명확한 롤백 방법을 갖춘 배포 전략을 하나씩 고르라고 요청합니다. 이 레슨에서는 전략들을 비교하고, AWS에서 각 전략을 구성하는 방법을 살펴봅니다.
:::

## canary, linear, blue/green, rolling, immutable 배포 비교하기

### 전략을 쉽게 풀어 설명하면

- **한 번에 전체 교체(All at once)**: 한 단계에서 모든 것을 교체합니다. 가장 빠르지만 모든 사용자가 실패를 겪을 수 있고, 인스턴스 기반 플랫폼에서는 다운타임이 생깁니다.
- **롤링(Rolling)**: 인스턴스를 배치 단위로 교체합니다. 추가 인스턴스를 두지 않으면 배포 중에 용량이 줄어듭니다.
- **추가 배치를 사용한 롤링(Rolling with additional batch)**: 추가 배치를 먼저 시작하므로 전체 용량이 계속 유지됩니다.
- **불변(Immutable)**: 새 버전을 담은 전체 인스턴스 세트를 새로 시작하고, 상태를 확인한 뒤 새 세트로 교체하고 기존 인스턴스를 종료합니다. 느리지만 실패는 새 인스턴스에만 영향을 줍니다.
- **블루/그린(Blue/green)**: 새 버전(그린)을 기존 버전(블루) 옆에서 실행하고 트래픽을 전환합니다. 보통 로드 밸런서나 DNS 수준에서 전환합니다. 롤백은 다시 전환하는 것입니다.
- **카나리(Canary)**: 정해진 시간 동안 새 버전에 소량의 트래픽을 보낸 뒤 나머지를 보냅니다.
- **선형(Linear)**: 고정된 간격마다 같은 비율만큼 트래픽을 단계적으로 옮깁니다.

### AWS Lambda용 CodeDeploy

Lambda 배포는 별칭(alias) 뒤에서 두 버전 사이의 트래픽을 전환합니다. 사전 정의 구성은 다음과 같습니다.

- `CodeDeployDefault.LambdaCanary10Percent5Minutes`(10, 15, 30분 변형도 있음): 정해진 시간 동안 10퍼센트, 그다음 100퍼센트.
- `CodeDeployDefault.LambdaLinear10PercentEvery1Minute`(2, 3, 10분 간격 변형도 있음): 간격마다 10퍼센트씩 추가.
- `CodeDeployDefault.LambdaAllAtOnce`.

AWS SAM에서 `DeploymentPreference`는 `Canary10Percent5Minutes`, `Linear10PercentEvery1Minute`, `AllAtOnce` 같은 짧은 이름으로 유형을 지정하며, 여기에 `Alarms`와 `Hooks`를 함께 설정합니다. SAM이 CodeDeploy 애플리케이션, 배포 그룹, 역할을 대신 만듭니다. 경보가 울리거나 훅이 실패하면 CodeDeploy가 별칭을 이전 버전으로 되돌립니다.

### Amazon ECS용 CodeDeploy

ECS 블루/그린 배포는 **교체용 태스크 세트**를 만들고, 이를 로드 밸런서 뒤의 두 번째 대상 그룹에 등록합니다. 트래픽은 카나리, 선형, 한 번에 전체 교체 구성에 따라 원래 대상 그룹에서 교체 태스크 세트로 옮겨갑니다(예: `CodeDeployDefault.ECSCanary10Percent5Minutes`, `ECSLinear10PercentEvery1Minutes`, `ECSAllAtOnce`). 선택 사항인 **테스트 리스너**(예: 포트 8443)를 사용하면 운영 트래픽이 가기 전에 훅이 새 태스크를 테스트할 수 있습니다. 배포가 성공하면 설정한 대기 시간이 지난 뒤 원래 태스크 세트가 종료되며, 이 덕분에 빠르게 롤백할 수 있는 기간이 유지됩니다.

### EC2 및 온프레미스용 CodeDeploy

인플레이스 배포는 각 인스턴스에서 앱을 중지하고, 새 리비전을 설치한 뒤 다시 시작합니다. 최소 정상 호스트 규칙을 적용하며, 선택지는 `CodeDeployDefault.AllAtOnce`, `HalfAtATime`, `OneAtATime`입니다(선택하지 않으면 기본값). EC2에서 블루/그린 배포는 교체용 플릿을 만듭니다(예: Auto Scaling 그룹을 복사). 그다음 리비전을 설치하고 로드 밸런서의 경로를 바꿉니다.

### Elastic Beanstalk 배포 정책

| 정책 | 다운타임 | 배포 중 용량 | 롤백 | 비용 |
|---|---|---|---|---|
| 한 번에 전체 교체 | 있음 | 잠깐 동안 없음 | 이전 버전 재배포 | 추가 비용 없음 |
| 롤링 | 없음 | 배치 하나만큼 감소 | 이전 버전 재배포 | 추가 비용 없음 |
| 추가 배치를 사용한 롤링 | 없음 | 전체 | 이전 버전 재배포 | 추가 배치 1개 |
| 불변 | 없음 | 전체 용량에 새 세트 추가 | 새 인스턴스 종료 | 잠깐 동안 두 배 |
| 트래픽 분할 | 없음 | 전체 용량에 새 세트 추가 | 트래픽을 이전 버전으로 되돌림 | 잠깐 동안 두 배 |

Elastic Beanstalk에서 완전한 블루/그린을 하려면 두 번째 환경을 만든 뒤 **환경 URL을 교체**합니다(DNS CNAME 교체).

### 전략 선택

| 상황 | 적합한 선택 |
|---|---|
| 서버리스 함수, 실제 트래픽으로 조기 경고를 받고 싶음 | 경보가 있는 Lambda 카나리 |
| 로드 밸런서 뒤의 컨테이너, 즉시 롤백 필요 | ECS 블루/그린 |
| Elastic Beanstalk, 다운타임 없음, 용량 축소 불가 | 추가 배치를 사용한 롤링 또는 불변 |
| 릴리스가 기존 인스턴스를 건드리면 안 됨 | 불변 |
| 개발 환경, 속도가 중요함 | 한 번에 전체 교체 |

### 상태 신호와 롤백 가능 시간

배포 정책은 소프트웨어가 이동하는 방식을 제어합니다. 상태 신호는 계속 진행할지 결정합니다. 릴리스 전에 로드 밸런서 대상 그룹이 올바른 상태 확인 경로를 사용하고, 애플리케이션이 요청을 처리할 수 있을 때만 준비 완료를 보고하는지 확인하십시오. 시작은 했지만 데이터베이스에 연결할 수 없는 컨테이너에 프로덕션 트래픽을 보내면 안 됩니다. ECS 블루/그린 배포에서는 두 대상 그룹과 테스트 리스너를 확인합니다. Elastic Beanstalk에서는 각 배치 후 환경 상태를 확인합니다. 배포 상태가 성공이어도 고객이 트랜잭션을 완료할 수 있다는 뜻은 아닙니다.

대표 트래픽을 관찰할 만큼 충분한 대기 시간을 두되, 그동안 이전 버전을 계속 사용할 수 있게 하십시오. 알람은 프로세스 실행 여부만이 아니라 사용자가 겪는 오류와 지연 시간을 측정해야 합니다. 데이터베이스 호환성과 외부 부작용까지 포함하여 프로덕션이 아닌 환경에서 롤백을 시험하십시오. 롤백은 애플리케이션 코드나 트래픽 경로를 복원하지만 새 버전이 이미 기록한 데이터를 자동으로 되돌리지는 않습니다. 배포 식별자, 알람 상태, 대상 버전을 기록하면 트래픽을 전환하거나 되돌린 이유를 설명할 수 있습니다.

## 트래픽 전환을 CloudWatch 경보 롤백 트리거와 결합하기

**주문 팀(Lambda)**, SAM 템플릿에서:

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent10Minutes
      Alarms:
        - !Ref OrdersErrorsAlarm
        - !Ref OrdersLatencyAlarm
```

릴리스할 때마다 `live` 별칭 호출의 10퍼센트가 10분 동안 새 버전으로 갑니다. 경보가 없으면 그 뒤 나머지 트래픽도 전환됩니다. 별칭에서 가중치를 확인할 수 있습니다:

```bash
aws lambda get-alias --function-name orders --name live \
  --query "RoutingConfig.AdditionalVersionWeights"
# {"9": 0.1}
```

**카탈로그 팀(ECS)**, 블루/그린 배포용 AppSpec:

```yaml
version: 0.0
Resources:
  - TargetService:
      Type: AWS::ECS::Service
      Properties:
        TaskDefinition: "arn:aws:ecs:eu-west-1:111122223333:task-definition/catalog:42"
        LoadBalancerInfo:
          ContainerName: "catalog"
          ContainerPort: 8080
Hooks:
  - AfterAllowTestTraffic: "CatalogSmokeTest"
```

배포 그룹은 `CodeDeployDefault.ECSLinear10PercentEvery1Minutes`를 사용하며, 성공 후 원래 태스크 세트를 30분 동안 유지합니다. 그래서 롤백은 트래픽 전환으로 끝납니다.

**리포팅 팀(Elastic Beanstalk)**은 `.ebextensions` 또는 콘솔에서 정책을 설정합니다:

```yaml
option_settings:
  aws:elasticbeanstalk:command:
    DeploymentPolicy: RollingWithAdditionalBatch
    BatchSizeType: Fixed
    BatchSize: 1
```

인스턴스 4개가 계속 서비스됩니다. 추가 인스턴스 1개가 먼저 시작된 뒤, 한 번에 1개씩 교체됩니다.

:::predict 10%를 5분간 전환하는 canary 배포에서 연결된 CloudWatch 경보가 ALARM 상태가 되면 어떻게 됩니까?
CodeDeploy가 배포를 중단하고 트래픽을 이전 정상 버전으로 자동 복귀시킵니다.
:::

:::warning 영향도가 큰 고객 엔드포인트에 all-at-once 전환 피하기
- **경보 없는 카나리.** 대기 시간이 지나면 오류가 늘어도 트래픽이 전환됩니다. 항상 경보를 연결하십시오.
- **카나리와 선형 혼동.** 카나리는 두 단계(소량, 그다음 전체)이고, 선형은 같은 크기의 여러 단계입니다.
- **이미 용량이 꽉 찬 플릿의 롤링 배포.** 사용자가 느린 응답을 겪습니다. 추가 배치나 불변 배포를 사용하십시오.
- **블루 환경을 너무 일찍 종료.** 빠른 롤백이 불가능해집니다. 대기 기간 동안 유지하십시오.
- **새 버전만 이해하는 데이터베이스 변경.** 블루/그린과 카나리는 두 버전을 동시에 실행합니다. 먼저 스키마 변경을 하위 호환되도록 만드십시오.
- **운영과 비슷한 테스트를 위해 개발 환경에서 한 번에 전체 교체를 쓰면 위험이 없다고 가정.** 점진적 롤아웃이라면 드러났을 문제를 숨깁니다. 실제 전략을 스테이징 환경에서 테스트하십시오.
:::

:::exam-lens 위험, 속도, 비용 균형에 맞는 배포 전략 선택하기
- 요구사항(다운타임 없음, 빠른 롤백, 전체 용량, 최저 비용, 작은 영향 범위)을 전략과 연결할 수 있어야 합니다.
- Lambda, ECS, EC2의 CodeDeploy 사전 정의 구성과 EC2의 기본값 `OneAtATime`을 알아 두십시오.
- SAM `DeploymentPreference`에서 유형, 경보, 훅을 구성할 수 있어야 합니다.
- Elastic Beanstalk 정책을 비교하십시오. 불변, 트래픽 분할, 블루/그린을 위한 URL 교체도 포함합니다.
- 두 버전이 함께 실행될 때를 대비해 하위 호환 데이터 변경을 계획하십시오.

핵심 요약:

- 전략은 속도와 위험을 맞바꿉니다. 한 번에 전체 교체, 롤링, 추가 배치를 사용한 롤링, 불변, 블루/그린, 카나리, 선형이 있습니다.
- Lambda 트래픽 전환은 별칭에서 CodeDeploy 카나리, 선형, 한 번에 전체 교체 구성으로 실행됩니다.
- ECS 블루/그린은 대상 그룹 두 개, 선택 사항인 테스트 리스너, 이전 태스크를 종료하기 전 대기 시간을 사용합니다.
- Elastic Beanstalk는 배포 정책 다섯 가지를 제공하며, 블루/그린을 위해 환경 URL 교체를 지원합니다.
- 경보와 훅을 설정하면 어떤 점진적 전략이든 자동 롤백이 됩니다.
:::
