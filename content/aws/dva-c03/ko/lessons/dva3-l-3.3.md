---
id: dva3-l-3.3
exam: dva-c03
lang: ko
title: "AWS CodePipeline, CodeBuild, CodeDeploy를 이용한 CI/CD"
summary: "승인된 릴리스 파이프라인을 사용합니다. CodePipeline 단계와 작업, 소스 트리거, 아티팩트 빌드와 테스트, 승인, CloudFormation 또는 CodeDeploy를 이용한 환경 간 배포를 확인합니다."
---

## 시나리오

변경 작업 시간이 시작될 때 개발자는 주문 서비스 릴리스 티켓을 받습니다. 조직은 CodePipeline에서 승인된 파이프라인을 이미 실행 중입니다. 개발자는 아티팩트가 테스트를 통과했는지 확인하고 기존 승인 작업을 따르며 승인된 버전을 배포하고 롤아웃을 검증해야 합니다. 다른 서비스는 이제 컨테이너로 실행되므로 같은 릴리스 검토에서 트래픽을 늘리기 전에 태스크 정의와 상태도 확인합니다.

## 알아야 할 핵심 내용

### CodePipeline 개념

AWS CodePipeline은 릴리스를 **파이프라인**으로 모델링합니다. 파이프라인은 **단계**(Source, Build, Test, Deploy-Dev, Approve, Deploy-Prod)로 이루어집니다. 각 단계에는 순차 또는 병렬로 실행되는 하나 이상의 **작업**이 있습니다. 작업 범주는 **source**, **build**, **test**, **deploy**, **approval**, **invoke**(예: Lambda 함수나 Step Functions 상태 머신)입니다. 작업들은 KMS 키로 암호화된 S3 아티팩트 버킷을 통해 **아티팩트**를 서로 전달합니다. **파이프라인 실행**은 한 번의 실행이며, 소스 변경, 일정, 수동 시작, EventBridge 규칙으로 시작됩니다. 단계는 한 번에 하나의 실행만 가질 수 있으므로, 실행 모드(대체, 대기열, 병렬)에 따라 새 변경은 기다리거나 이전 실행을 대체합니다.

### 소스 작업과 트리거

소스 공급자에는 **AWS CodeConnections**(이전 이름 AWS CodeStar Connections)를 통한 GitHub, GitLab, Bitbucket의 Git 리포지토리, Amazon S3 객체, Amazon ECR 이미지가 있습니다. 파이프라인 트리거는 브랜치, 태그, 파일 경로로 필터링할 수 있으므로 `docs/` 아래의 변경은 릴리스를 시작하지 않습니다.

### CodeBuild 프로젝트

CodeBuild 프로젝트는 빌드 환경(관리형 이미지 또는 ECR의 사용자 지정 이미지, 컴퓨팅 크기, 빌드가 비공개 리소스에 접근해야 할 때의 VPC 접근), 서비스 역할, 환경 변수, `buildspec.yml` 위치를 정의합니다. 빌드 요금은 분 단위로 청구됩니다. 의존성 다운로드를 빠르게 하려면 **로컬 캐싱**이나 S3 캐싱을 사용하십시오.

### 배포 작업

- **CloudFormation**: 스택을 만들거나 갱신하거나, **변경 세트**를 만든 뒤 나중 작업에서 실행합니다. 변경 세트는 변경이 일어나기 전에 무엇이 추가, 수정, 교체될지 보여 주므로, 검토를 거치는 운영 배포에 적합합니다. 템플릿 매개변수는 환경별 구성 파일에서 가져올 수 있습니다.
- **CodeDeploy**: 배포 구성(전체 한 번에, 카나리, 선형, 블루/그린)을 사용해 EC2 및 온프레미스 인스턴스, Lambda 별칭, ECS 서비스에 배포합니다.
- **ECS** 표준 배포 작업, **Elastic Beanstalk**, **S3**(정적 사이트) 등입니다.

서버리스 앱의 일반적인 패턴은 다음과 같습니다. CodeBuild가 `sam build`와 `sam package`를 실행하고, 그다음 CloudFormation 배포 작업이 변경 세트를 만들고 실행합니다. SAM의 `DeploymentPreference`는 CloudFormation이 Lambda 트래픽 전환을 CodeDeploy에 넘기도록 합니다.

### CodeDeploy 배포 유형

| 플랫폼 | 유형 | 참고 |
|---|---|---|
| EC2 / 온프레미스 | 제자리 또는 블루/그린 | 인스턴스의 CodeDeploy 에이전트, `BeforeInstall`, `AfterInstall`, `ApplicationStart`, `ValidateService` 같은 훅이 있는 `appspec.yml` |
| AWS Lambda | 별칭에서의 트래픽 전환: 카나리, 선형, 한 번에 전체 | 훅 `BeforeAllowTraffic`, `AfterAllowTraffic` |
| Amazon ECS | 로드 밸런서 뒤의 두 대상 그룹을 사용하는 블루/그린 | 선택적 테스트 리스너, `AfterAllowTestTraffic` 같은 훅 |

### 수동 승인

**승인 작업**은 권한이 있는 사람이 콘솔이나 CLI에서 승인하거나 거부할 때까지 파이프라인을 멈춥니다. 검토 URL(예: 변경 세트나 테스트 보고서)과 설명을 담은 SNS 알림을 보낼 수 있습니다. 누가 승인할 수 있는지는 IAM 권한 `codepipeline:PutApprovalResult`가 제어합니다. 아무도 조치하지 않으면 승인은 7일 후 시간 초과됩니다. 모든 승인이나 거부는 사용자와 설명과 함께 기록되므로, 감사 질문에 답할 수 있습니다.

### 교차 계정 및 다중 리전 파이프라인

많은 회사는 도구, 개발, 운영을 서로 다른 AWS 계정에 둡니다. 도구 계정의 파이프라인은 각 대상 계정의 **교차 계정 역할**을 맡아 그 계정에 배포합니다. 아티팩트 버킷의 KMS 키는 그 역할들이 복호화할 수 있도록 허용하는 키 정책을 가진 **고객 관리형 키**여야 합니다. AWS 관리형 S3 키는 계정 간에 공유할 수 없기 때문입니다. 작업은 다른 리전에서도 실행할 수 있으며, 리전마다 아티팩트 저장소를 둡니다.

### 컨테이너 배포와 AI 지원 릴리스 작업

컨테이너 워크로드에는 기존 애플리케이션에 맞는 배포 대상을 선택합니다. Amazon ECS 태스크 정의는 컨테이너 이미지, 런타임 설정, 태스크 리소스를 설명합니다. Amazon EKS는 Deployment와 Service 같은 Kubernetes 매니페스트를 사용합니다. AWS Fargate는 기반 서버를 관리하지 않고 지원되는 ECS 태스크나 EKS Pod를 실행하는 시작 유형을 제공합니다. 롤링 업데이트는 제어된 배치로 태스크나 Pod를 교체합니다. 트래픽을 늘리기 전에 상태 확인, 용량, 롤백 동작을 확인합니다. 이미지 태그와 다이제스트는 테스트에서 프로덕션으로 승격되는 정확한 아티팩트를 식별해야 합니다.

DVA-C03에는 CI/CD 작업을 지원하는 AWS AI 도구도 포함됩니다. 실패한 빌드를 설명하거나 검증 스크립트 초안 또는 배포 후 검사를 제안하는 데 활용할 수 있습니다. 제안은 기존의 승인된 파이프라인 안에서 사용합니다. 배포된 버전에 검사를 실행하고 결과를 릴리스 기록과 함께 저장합니다. 승격은 설정된 승인 작업과 서비스 역할로 통제합니다. 시험 가이드는 개발자가 CI/CD 서비스를 사용해 코드를 배포하도록 요구합니다. 파이프라인 자체를 설계하거나 만드는 일은 대상 역할에서 제외합니다.

AWS Quick 데스크톱 앱은 코딩 작업을 Kiro에 위임할 수 있습니다. 이 워크플로로 릴리스 검증 스크립트 초안을 만든 뒤 검토한 스크립트를 기존 파이프라인에서 실행할 수 있습니다.

## 실무 작동 방식

팀의 파이프라인은 다음과 같습니다.

```
Source (GitHub main via CodeConnections)
  -> Build (CodeBuild: unit tests, sam build, sam package)
  -> Deploy-Dev (CloudFormation: create + execute change set, stack orders-dev)
  -> Test (CodeBuild: integration tests against orders-dev)
  -> Approve (manual approval, SNS to product owner, link to the change set)
  -> Deploy-Prod (CloudFormation: create change set, execute; CodeDeploy shifts Lambda traffic)
```

아티팩트를 배포 작업에 넘기는 빌드 buildspec의 일부는 다음과 같습니다.

```yaml
version: 0.2
phases:
  build:
    commands:
      - sam build
      - sam package --s3-bucket "$ARTIFACT_BUCKET" --output-template-file packaged.yaml
artifacts:
  files:
    - packaged.yaml
    - config/dev.json
    - config/prod.json
```

`config/prod.json`은 CloudFormation 작업의 템플릿 구성 형식으로, 운영 스택 매개변수를 담습니다.

```json
{ "Parameters": { "Stage": "prod" }, "Tags": { "app": "orders" } }
```

운영 단계의 두 CloudFormation 작업은 `CHANGE_SET_REPLACE` 모드와 그다음 `CHANGE_SET_EXECUTE` 모드를 사용합니다. 두 작업 사이에 있는 승인 작업은 제품 책임자가 변경 세트를 읽을 수 있게 합니다. 실행되면 템플릿의 `DeploymentPreference`가 `live` 별칭에 대한 CodeDeploy 카나리를 시작합니다.

CLI에서 실행 상태를 확인하려면 다음을 사용합니다.

```bash
APPROVAL_TOKEN=$(aws codepipeline get-pipeline-state --name orders-pipeline \
  --query 'stageStates[?stageName==`Approve`].actionStates[?actionName==`ProductOwner`].latestExecution.token | [0][0]' \
  --output text)
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result 'status=Approved,summary=Release reviewed' \
  --token "$APPROVAL_TOKEN"
```

## 흔한 실수

- **단계마다 다시 빌드하는 경우.** 한 번 빌드하고 아티팩트를 넘기십시오. 운영의 재빌드는 테스트된 것과 다를 수 있습니다.
- **교차 계정 배포가 아티팩트 접근 거부로 실패하는 경우.** 아티팩트 키는 고객 관리형이어야 하며, 그 키 정책이 대상 계정의 역할을 허용해야 합니다. 버킷 정책도 마찬가지입니다.
- **승인 기록이 없는 경우.** 채팅 메시지 대신, 승인자를 제한한 수동 승인 작업을 사용하십시오.
- **변경 세트 없이 운영에서 CloudFormation을 직접 실행하는 경우.** 교체되는 리소스(예: 이름이 바뀐 DynamoDB 테이블)는 데이터를 삭제할 수 있습니다. 운영 배포에는 변경 세트를 검토하십시오.
- **CodeBuild가 비공개 데이터베이스에 접근하지 못하는 경우.** 서브넷과 보안 그룹을 지정해 프로젝트가 VPC 안에서 실행되도록 설정하십시오.
- **파이프라인에 수명이 긴 액세스 키를 쓰는 경우.** 서비스 역할과 연결을 사용하고, IAM 사용자 키를 빌드 변수에 넣지 마십시오.

## 시험 핵심 포인트

- 기존 파이프라인에서 CodePipeline, CodeBuild, CodeDeploy의 소스, 빌드, 테스트, 승인, 배포 작업을 확인하고 사용합니다.
- 검토를 거치는 운영 변경에는 CloudFormation 변경 세트를 고르십시오.
- 플랫폼별 CodeDeploy 배포 유형과 그 AppSpec 훅을 알아 두십시오.
- SNS 알림과 IAM 제어가 있는 수동 승인 작업을 사용하십시오.
- 교차 계정 배포에 필요한 것을 아십시오. 맡을 수 있는 역할과 아티팩트용 고객 관리형 KMS 키가 필요합니다.

## 요약

- CodePipeline은 단계와 작업을 조율하며, 암호화된 S3 버킷을 통해 아티팩트를 전달합니다.
- CodeBuild는 buildspec에서 빌드와 테스트를 실행하고, CodeDeploy는 EC2, Lambda, ECS에 배포합니다.
- CloudFormation 작업은 변경 세트를 만들고 실행하며, SAM은 Lambda 트래픽 전환을 CodeDeploy에 넘깁니다.
- 수동 승인은 기록되고 권한으로 제어되는 운영 게이트를 제공합니다.
- 교차 계정 파이프라인은 대상 계정의 역할을 맡고, 아티팩트에는 고객 관리형 키를 사용합니다.
