---
id: dva-l-3.4
exam: dva-c02
lang: ko
title: "AWS CodePipeline, CodeBuild, CodeDeploy를 이용한 CI/CD"
summary: "릴리스 파이프라인을 만듭니다. CodePipeline 단계와 작업, 소스 트리거, CodeBuild 프로젝트, 수동 승인, CloudFormation과 CodeDeploy 배포 작업, 아티팩트, 교차 계정 배포를 다룹니다."
---

## 시나리오

여섯 명으로 이루어진 팀이 주문 서비스 리포지토리에 하루 약 열 건의 풀 리퀘스트를 병합합니다. 릴리스는 매주 목요일 저녁에 이루어지는데, 한 사람이 노트북에서 스크립트를 실행하고 다른 누구도 그 절차를 모르기 때문입니다. CTO는 `main`에 병합될 때마다 테스트 환경으로 자동 배포되기를 원하고, 운영 릴리스는 제품 책임자가 버튼 한 번으로 승인하며 누가 무엇을 승인했는지 기록되기를 원합니다. 이 레슨에서는 AWS CodePipeline, CodeBuild, CodeDeploy가 함께 이 작업을 수행하는 방법을 다룹니다.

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

## 실무 작동 방식

팀의 파이프라인은 다음과 같습니다.

```
Source (CodeConnections를 통한 GitHub main)
  -> Build (CodeBuild: 단위 테스트, sam build, sam package)
  -> Deploy-Dev (CloudFormation: 변경 세트 생성 + 실행, 스택 orders-dev)
  -> Test (CodeBuild: orders-dev 대상 통합 테스트)
  -> Approve (수동 승인, 제품 책임자에게 SNS 알림, 변경 세트 링크)
  -> Deploy-Prod (CloudFormation: 변경 세트 생성, 실행; CodeDeploy가 Lambda 트래픽 전환)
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
aws codepipeline get-pipeline-state --name orders-pipeline \
  --query "stageStates[].{stage:stageName,status:latestExecution.status}"
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result summary="Release 2026-11-24 approved",status=Approved \
  --token <token-from-get-pipeline-state>
```

## 흔한 실수

- **단계마다 다시 빌드하는 경우.** 한 번 빌드하고 아티팩트를 넘기십시오. 운영의 재빌드는 테스트된 것과 다를 수 있습니다.
- **교차 계정 배포가 아티팩트 접근 거부로 실패하는 경우.** 아티팩트 키는 고객 관리형이어야 하며, 그 키 정책이 대상 계정의 역할을 허용해야 합니다. 버킷 정책도 마찬가지입니다.
- **승인 기록이 없는 경우.** 채팅 메시지 대신, 승인자를 제한한 수동 승인 작업을 사용하십시오.
- **변경 세트 없이 운영에서 CloudFormation을 직접 실행하는 경우.** 교체되는 리소스(예: 이름이 바뀐 DynamoDB 테이블)는 데이터를 삭제할 수 있습니다. 운영 배포에는 변경 세트를 검토하십시오.
- **CodeBuild가 비공개 데이터베이스에 접근하지 못하는 경우.** 서브넷과 보안 그룹을 지정해 프로젝트가 VPC 안에서 실행되도록 설정하십시오.
- **파이프라인에 수명이 긴 액세스 키를 쓰는 경우.** 서비스 역할과 연결을 사용하고, IAM 사용자 키를 빌드 변수에 넣지 마십시오.

## 시험 핵심 포인트

- CodePipeline, CodeBuild, CodeDeploy를 사용해 소스, 빌드, 테스트, 승인, 배포 단계를 가진 파이프라인을 설계하십시오.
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
