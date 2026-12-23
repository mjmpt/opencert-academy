---
id: dva3-l-3.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
lang: ko
title: '배포 테스트 자동화: 테스트 스테이지, CodeBuild 보고서, 트래픽 전 검사'
summary: 전달 파이프라인 안에서 자동 테스트를 실행합니다. CodeBuild 테스트 보고서, 배포된 스테이지에 대한 통합 테스트, 트래픽을 받기 전에 새 Lambda 버전을 검증하는 CodeDeploy 수명 주기 훅, API Gateway 카나리 검사를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: 2026-12-13
  expect:
  - test report
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/reference-appspec-file-structure-hooks.html
  title: AppSpec hooks section (CodeDeploy)
  checked: 2026-12-13
  expect:
  - beforeallowtraffic
  - afterallowtraffic
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/canary-release.html
  title: Set up an API Gateway canary release deployment
  checked: 2026-12-13
  expect:
  - canary
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to generate tests and automate repetitive testing workflows
  - Create application test events
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief 테스트 게이트가 없어 깨진 빌드가 배포 단계를 통과했습니다
주문 서비스에는 이제 파이프라인이 있지만, 유일한 테스트는 "빌드가 컴파일되었다"는 것뿐입니다. 지난 금요일 릴리스는 파이프라인을 통과했지만, 새 필드 이름이 DynamoDB 테이블 속성과 맞지 않아 결제가 깨졌습니다. 이 버그는 배포된 API를 한 번 호출하는 것만으로도 잡을 수 있었습니다. 사고 후 검토는 세 가지를 요구합니다. 파이프라인에서 보이는 단위 테스트 결과, 승격 전에 배포된 개발 스테이지를 호출하는 통합 테스트, 고객 트래픽이 도달하기 전에 운영의 새 Lambda 버전에 대해 실행되는 검사입니다. 이 레슨은 AWS 서비스로 이런 검사를 자동화하는 방법을 다룹니다.
:::

## 테스트 스테이지, CodeBuild 리포트, 트래픽 전 후크 자동화하기

### 파이프라인에서 테스트가 실행되는 위치

| 단계 | 실행 내용 | AWS 도구 | 릴리스를 실패시키는 경우 |
|---|---|---|---|
| 빌드 | 단위 테스트, 린팅, 정적 분석 | CodeBuild `build` 단계 | 테스트가 하나라도 실패 |
| 개발 또는 테스트 배포 | 실제 리소스에 대한 통합 테스트와 계약 테스트 | 배포 작업 뒤의 CodeBuild 테스트 작업 | API가 잘못된 데이터나 상태를 반환 |
| 운영 트래픽 전 | 새 버전이 트래픽을 받기 전의 스모크 테스트 | CodeDeploy `BeforeAllowTraffic` 훅 | 훅이 `Failed`를 보고 |
| 운영 전환 중 | 트래픽이 이동하는 동안 경보 감시 | CloudWatch 경보가 있는 CodeDeploy | 경보가 `ALARM` 상태로 전환 |
| 운영 트래픽 후 | 전환 후 최종 검사 | CodeDeploy `AfterAllowTraffic` 훅 | 훅이 `Failed`를 보고 |

파이프라인 앞부분의 테스트는 비용이 낮고 빠릅니다. 뒷부분의 테스트는 느리지만, 실제 리소스에서만 드러나는 문제를 잡습니다. IAM 권한, 테이블 속성 이름, 서비스 할당량, 네트워크 접근이 그렇습니다.

### CodeBuild와 buildspec

AWS CodeBuild는 관리형 컨테이너에서 빌드와 테스트 명령을 실행합니다. `buildspec.yml` 파일은 **단계**(`install`, `pre_build`, `build`, `post_build`), 환경 변수(Parameter Store와 Secrets Manager의 값을 포함), 다음 단계로 넘길 **아티팩트**, **보고서**를 정의합니다. 0이 아닌 상태로 종료하는 명령은 해당 단계를 실패시키며, 실패한 빌드는 파이프라인 작업을 실패시킵니다.

### CodeBuild 테스트 보고서

buildspec의 `reports` 섹션은 JUnit XML, Cucumber JSON, TestNG XML, NUnit 같은 형식의 테스트 결과 파일과, 코드 커버리지 보고서(예: JaCoCo, Cobertura, Clover, SimpleCov)를 수집합니다. CodeBuild는 콘솔에서 보고서 그룹마다 통과와 실패 개수 및 추세를 보여 줍니다. 그래서 검토자는 원시 로그를 읽지 않고도 어떤 테스트가 실패했는지 볼 수 있습니다.

### 배포 후 통합 테스트

파이프라인의 개발 또는 테스트 스테이지에 있는 별도의 CodeBuild 작업은 배포된 엔드포인트를 대상으로 통합 테스트를 실행합니다. 배포 작업은 API URL을 내보냅니다(예: CloudFormation 출력을 출력 변수로 넘기거나 `aws cloudformation describe-stacks`로 읽음). 테스트는 테스트 데이터를 만들고, API를 호출하고, 응답을 확인하고, 정리합니다. 테스트 환경에만 접근할 수 있는 전용 테스트 역할을 사용합니다.

### Lambda를 위한 CodeDeploy 수명 주기 훅

CodeDeploy가 (직접 또는 SAM `DeploymentPreference`를 통해) Lambda 별칭의 트래픽을 옮길 때, AppSpec 파일은 두 개의 훅 함수를 지정할 수 있습니다.

- **`BeforeAllowTraffic`**: 새 버전이 게시된 뒤, 트래픽이 그 버전으로 이동하기 전에 실행됩니다. 테스트 함수가 테스트 이벤트로 새 버전을 직접 호출하고 결과를 확인합니다.
- **`AfterAllowTraffic`**: 모든 트래픽이 이동한 뒤 실행되며, 최종 검증에 사용합니다.

각 훅 함수는 CodeDeploy API `PutLifecycleEventHookExecutionStatus`를 호출해 `Succeeded` 또는 `Failed`로 결과를 보고해야 합니다. `Failed`를 받거나 제한 시간 안에 응답이 없으면 배포가 중단되고 별칭이 롤백됩니다. ECS 블루/그린 배포에는 더 많은 훅이 있습니다. 그중 `AfterAllowTestTraffic`은 **테스트 리스너**가 새 태스크 세트로 테스트 트래픽을 보낸 뒤 실행됩니다.

### 자동화된 테스트로서의 경보

배포는 CloudWatch 경보(오류율, 지연 시간, 실패한 결제 같은 비즈니스 지표)를 나열할 수 있습니다. 카나리나 선형 전환 중 어떤 경보라도 `ALARM` 상태가 되면 CodeDeploy는 멈추고 롤백합니다. 이렇게 하면 운영 모니터링이 릴리스 게이트가 됩니다.

### API Gateway 카나리 릴리스

REST API 스테이지는 **카나리**를 가질 수 있습니다. 스테이지 트래픽의 일정 비율이 새 배포로 가고, 나머지는 현재 배포에 남습니다. 카나리는 자체 로그와 지표를 가지며, 스테이지 변수를 재정의할 수 있으므로 다른 Lambda 별칭을 호출할 수도 있습니다. 카나리의 지표를 확인한 뒤에는 **승격**(스테이지의 배포가 됨)하거나 삭제합니다.

### AI 지원 테스트 생성

DVA-C03 테스트 작업에는 테스트 생성과 반복 테스트 작업 자동화를 위한 AWS AI 도구가 추가되었습니다. 개발자는 승인된 코딩 도우미에 핸들러, 승인 기준 또는 결함 보고서를 바탕으로 단위 테스트 초안을 작성하도록 요청할 수 있습니다. 제안된 사례를 실제 계약과 대조해 검토합니다. 정상 동작과 오류 동작을 모두 확인하며 잘못된 입력, 재시도, 중복 이벤트, 경계값을 포함합니다. 아티팩트를 만드는 동일한 빌드에서 테스트를 실행하고 결과를 게시하며 의도한 분기에 대한 커버리지를 확인합니다. 생성된 테스트는 구현의 가정을 되풀이할 수 있으므로 테스트가 통과했다는 사실만으로 검증이 유용하다고 볼 수 없습니다.

자동화를 사용해 반복적인 수작업을 줄입니다. 코드 변경마다 단위 테스트와 회귀 테스트를 실행하고 테스트 환경에 배포한 뒤 대표 이벤트로 통합 검사를 수행합니다. 빌드 식별자와 함께 보고서를 보관합니다. 테스트 범위와 릴리스 결정은 담당자가 승인해야 합니다. 도우미가 생성한 코드나 승인 문구가 기존 파이프라인의 권한과 검토 통제를 우회하지 않도록 합니다.

Kiro는 프롬프트나 검토된 사양을 코드와 테스트로 만들 수 있습니다. 개발자는 핸들러나 승인 기준을 바탕으로 단위 테스트 초안을 작성하게 한 뒤 테스트를 검토하고 실행할 수 있습니다.

## 단위, 통합, 스모크 검사 실패 시 파이프라인을 조기에 중단하기

**보고서가 있는 단위 테스트**를 빌드 단계에서 실행합니다.

```yaml
version: 0.2
phases:
  install:
    runtime-versions:
      python: 3.13
    commands:
      - pip install -r requirements-dev.txt
  build:
    commands:
      - pytest tests/unit --junitxml=reports/unit.xml --cov=src --cov-report=xml:reports/coverage.xml
      - sam build
reports:
  unit-tests:
    files: [unit.xml]
    base-directory: reports
    file-format: JUNITXML
  coverage:
    files: [coverage.xml]
    base-directory: reports
    file-format: COBERTURAXML
artifacts:
  files: ['**/*']
  base-directory: .aws-sam/build
```

**통합 테스트**는 개발 배포 뒤의 두 번째 CodeBuild 프로젝트에서 실행합니다.

```yaml
version: 0.2
phases:
  build:
    commands:
      - export API_URL=$(aws cloudformation describe-stacks --stack-name orders-dev --query "Stacks[0].Outputs[?OutputKey=='ApiUrl'].OutputValue" --output text)
      - pytest tests/integration --junitxml=reports/integration.xml
reports:
  integration-tests:
    files: [integration.xml]
    base-directory: reports
```

테스트는 새 필드를 가진 주문을 보내고, 다시 읽은 뒤, 저장된 속성 이름을 확인합니다. 지난 금요일의 버그는 바로 여기, 개발 환경에서 실패합니다.

**운영의 트래픽 전 훅**은 SAM 템플릿에 선언합니다.

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent5Minutes
      Alarms:
        - !Ref CheckoutErrorsAlarm
      Hooks:
        PreTraffic: !Ref PreTrafficCheckFunction
```

훅 함수는 새 버전을 호출하고 결과를 보고합니다.

```python
import boto3, json, os
cd = boto3.client("codedeploy")
lam = boto3.client("lambda")

def handler(event, context):
    status = "Succeeded"
    try:
        r = lam.invoke(FunctionName=os.environ["NEW_VERSION_ARN"],
                       Payload=json.dumps({"body": json.dumps({"items": [{"sku": "TEST", "qty": 1}], "dryRun": True})}))
        body = json.loads(r["Payload"].read())
        if r.get("FunctionError") or body.get("statusCode") != 200:
            status = "Failed"
    except Exception:
        status = "Failed"
    cd.put_lifecycle_event_hook_execution_status(
        deploymentId=event["DeploymentId"],
        lifecycleEventHookExecutionId=event["LifecycleEventHookExecutionId"],
        status=status)
```

SAM은 템플릿을 통해 훅에 새 버전 ARN을 설정합니다. 흔한 방법은 `CreateOrderFunction.Version`을 참조하는 환경 변수입니다. 훅 역할에는 함수에 대한 `lambda:InvokeFunction`과 `codedeploy:PutLifecycleEventHookExecutionStatus`가 필요합니다.

:::predict 실제 트래픽을 전환하기 전에 새 Lambda 버전을 검증하는 CodeDeploy 후크는 무엇입니까?
BeforeAllowTraffic 후크가 사전 트래픽 검사를 실행하고 실패 시 배포를 중단합니다.
:::

:::warning buildspec 테스트 명령의 비정상 종료 코드 무시하지 않기
- **상태를 절대 보고하지 않는 훅 함수.** 배포는 훅이 제한 시간을 넘길 때까지 기다렸다가 실패합니다. 오류 경로에서도 항상 `PutLifecycleEventHookExecutionStatus`를 호출하십시오.
- **운영 데이터를 대상으로 하는 통합 테스트.** 자체 리소스를 가진 테스트 스테이지를 쓰거나, 테스트 표시가 있는 드라이런 요청을 사용하십시오.
- **테스트 보고서는 설정했지만 파일이 잘못된 폴더에 있는 경우.** `base-directory`와 `files` 패턴은 테스트 러너가 쓰는 경로와 일치해야 합니다.
- **배포에 경보가 없는 경우.** 경보가 없는 카나리는 나쁜 릴리스를 늦출 뿐입니다. 오류와 지연 시간 경보를 연결하십시오.
- **서로의 데이터에 의존하는 테스트.** 병렬 실행이 무작위로 실패합니다. 테스트마다 자기 레코드를 만들고 지우십시오.
- **시간을 아끼려고 테스트를 건너뛰는 경우.** 대신 CodeBuild의 병렬 배치로 속도를 높이십시오.
:::

:::exam-lens CodeBuild 리포트와 CodeDeploy 수명 주기 후크 연결하기
- 단위, 통합, 스모크 테스트를 파이프라인의 알맞은 단계에 배치하십시오.
- CodeBuild buildspec의 단계와 테스트 결과 및 커버리지용 `reports` 섹션을 설정하십시오.
- Lambda에 대해 CodeDeploy `BeforeAllowTraffic`과 `AfterAllowTraffic` 훅을 사용하고, 훅이 상태를 보고해야 한다는 것을 아십시오.
- 배포가 자동으로 롤백되도록 CloudWatch 경보를 연결하십시오.
- API Gateway 카나리 릴리스로 스테이지 트래픽의 일부를 써서 새 배포를 테스트하십시오.

핵심 요약:

- 각 단계에서 테스트를 자동화하십시오. 빌드에서 단위 테스트, 배포 후 통합 테스트, 운영 트래픽 전 스모크 테스트를 실행합니다.
- CodeBuild는 buildspec에서 테스트를 실행하고 JUnit 및 커버리지 보고서를 게시합니다.
- CodeDeploy Lambda 훅은 트래픽 전후에 새 버전을 검증하고, `Succeeded` 또는 `Failed`를 보고합니다.
- 트래픽 전환 중의 경보는 롤백이 포함된 자동화된 운영 테스트입니다.
- API Gateway 카나리는 승격 전에 스테이지 트래픽의 일부를 새 배포로 보냅니다.
:::
