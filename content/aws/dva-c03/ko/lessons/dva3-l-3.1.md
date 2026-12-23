---
id: dva3-l-3.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.1
- dva3-3.3
lang: ko
title: '배포 아티팩트 준비하기: 패키징, AWS SAM, CloudFormation 템플릿'
summary: Lambda zip 패키지와 컨테이너 이미지를 만들고, AWS SAM과 CloudFormation으로 인프라를 기술하며, parameters, outputs, 내장 함수를 사용하고, 환경별로 의존성과 설정을 관리하는 방법을 설명합니다.
sources:
- url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/describe-stacks.html
  title: "AWS CLI describe-stacks command reference"
  checked: 2026-12-23
  expect: ["describe-stacks", "OutputValue"]
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-zip.html
  title: Deploying Lambda functions as .zip file archives
  checked: 2026-12-13
  expect:
  - deployment package
  - zip
- url: https://docs.aws.amazon.com/lambda/latest/dg/images-create.html
  title: Create a Lambda function using a container image
  checked: 2026-12-13
  expect:
  - container image
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/what-is-sam.html
  title: What is the AWS Serverless Application Model (AWS SAM)?
  checked: 2026-12-13
  expect:
  - serverless application model
  - transform
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/sam-cli-command-reference-sam-build.html
  title: sam build
  checked: 2026-12-13
  expect:
  - sam build
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/template-anatomy.html
  title: CloudFormation template sections
  checked: 2026-12-13
  expect:
  - parameters
  - outputs
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference.html
  title: Intrinsic function reference (CloudFormation)
  checked: 2026-12-13
  expect:
  - fn::getatt
  - ref
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
  title: What is Amazon Elastic Container Registry?
  checked: 2026-12-13
  expect:
  - repository
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Build and manage container images for deployment
  - Use API Gateway features and resources
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-comparison.html
  title: Comparison of DVA-C02 and DVA-C03
  checked: 2026-12-13
  expect:
  - Amazon API Gateway stages and custom domains
  - Amazon API Gateway stages and custom domains
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
  title: Image tag mutability (Amazon ECR)
  checked: 2026-12-13
  expect:
  - tag mutability
  - Image tag mutability

---

:::brief 템플릿이 번들되지 않은 코드를 참조해 배포가 실패했습니다
한 팀이 주문 서비스를 Lambda 함수 세 개, API Gateway API 하나, DynamoDB 테이블 하나로 배포합니다. 지금은 개발자가 노트북에서 코드를 zip으로 묶은 뒤 콘솔에 직접 업로드합니다. 지난주에는 노트북에 테스트된 것보다 새로운 버전의 라이브러리가 있었기 때문에 운영 배포가 실패했고, 누구도 어떤 코드가 실행되고 있었는지 설명하지 못했습니다. 변경 티켓은 반복 가능한 아티팩트를 요구합니다. 같은 패키지를 한 번만 빌드해 버전과 함께 보관하고, 템플릿으로 dev, test, prod에 배포하되 바뀌는 것은 설정뿐이어야 합니다. 이 레슨에서는 그러한 아티팩트를 준비하는 방법과, 그것을 배포하는 템플릿을 다룹니다.
:::

## AWS SAM과 CloudFormation 템플릿으로 아티팩트 패키징하기

### 아티팩트란 무엇인가

**아티팩트**는 배포가 사용하는 빌드 결과물입니다. Lambda `.zip` 파일, Amazon ECR의 컨테이너 이미지, Elastic Beanstalk용 JAR, 정적 사이트 번들이 여기에 해당하며, 인프라를 기술하는 템플릿도 함께 포함됩니다. 좋은 아티팩트는 **불변**(다음 환경을 위해 다시 빌드하지 않음), **버전이 지정됨**(이름이나 태그에 커밋 해시나 빌드 번호가 있음), **자체 포함**(의존성이 포함되고 실행 시점에 내려받지 않음)입니다.

### Lambda 배포 패키지

Lambda는 두 가지 패키지 유형을 받습니다.

- **.zip 파일 아카이브**: 코드와 의존성을 담습니다. 직접 업로드하거나, 큰 패키지의 경우 Amazon S3를 거쳐 업로드할 수 있습니다. 공유 의존성은 **Lambda 레이어**에 넣을 수 있습니다. 레이어는 버전이 지정된 zip 아카이브이며, `/opt` 아래에 마운트되어 여러 함수에서 재사용됩니다. 의존성은 Lambda 런타임의 운영 체제와 아키텍처(`x86_64` 또는 `arm64`)에 맞게 빌드해야 합니다. Mac에서 컴파일한 네이티브 라이브러리는 Lambda에서 동작하지 않습니다.
- **컨테이너 이미지**: zip 패키지보다 훨씬 큰 크기까지 허용하며, Amazon ECR에 저장되고, AWS 기본 이미지나 Lambda Runtime API를 구현한 이미지로 빌드합니다. 이미 컨테이너를 빌드하고 있거나, 큰 의존성이 필요하거나, 회사의 나머지 부분과 같은 이미지 도구를 쓰고 싶을 때 사용합니다. 컨테이너 이미지 함수에는 레이어를 사용할 수 없습니다. 필요한 내용은 이미지에 넣으십시오.

### Amazon ECR

Amazon ECR은 관리형 컨테이너 레지스트리입니다. 리포지토리는 이미지를 태그와 다이제스트로 보관합니다. 유용한 설정은 다음과 같습니다. **태그 불변성**(`1.4.2` 같은 태그를 덮어쓸 수 없음), 알려진 취약점을 찾는 **이미지 스캐닝**, 오래된 태그 없는 이미지를 삭제하는 **수명 주기 정책**, 교차 계정 풀을 위한 리포지토리 정책입니다. 실행되는 것을 정확히 알 수 있도록, 다이제스트나 불변 태그로 배포하고 `latest`로는 배포하지 마십시오.

### AWS CloudFormation 기초

CloudFormation **템플릿**(JSON 또는 YAML)은 리소스를 선언하며, **스택**은 그 템플릿으로 배포된 하나의 인스턴스입니다. 개발자가 사용하는 템플릿 섹션은 다음과 같습니다.

- `Parameters`: `Stage`나 `MemorySize` 같은 입력값으로, 유형, 허용 값, 기본값을 지정합니다.
- `Mappings`: 룩업 테이블입니다. 예를 들어 리전별 AMI ID가 있습니다.
- `Conditions`: 예를 들어 prod에서만 리소스를 만듭니다.
- `Resources`: 유일하게 필수인 섹션입니다.
- `Outputs`: API URL처럼 보여 주거나 내보낼 값입니다. `Export`를 지정하면 다른 스택이 `Fn::ImportValue`로 그 출력을 가져올 수 있습니다.

**내장 함수**는 리소스를 연결합니다. `Ref`는 매개변수 값이나 리소스의 기본 식별자를 반환하고, `Fn::GetAtt`는 속성(예: 테이블의 스트림 ARN)을 반환하며, `Fn::Sub`는 변수로 문자열을 만들고, `Fn::Join`은 문자열을 잇고, `Fn::If`는 조건을, `Fn::FindInMap`은 매핑을 처리합니다.

### AWS SAM

**AWS Serverless Application Model**은 서버리스 앱을 위한 CloudFormation 확장입니다. `Transform: AWS::Serverless-2016-10-31`를 가진 템플릿은 `AWS::Serverless::Function`, `AWS::Serverless::Api`, `AWS::Serverless::SimpleTable` 같은 짧은 리소스 유형을 사용할 수 있습니다. SAM은 이것을 전체 CloudFormation 리소스(함수, 역할, 권한, 이벤트 소스 매핑)로 확장합니다. **SAM CLI**는 빌드하고, 로컬에서 테스트하고, 배포합니다.

- `sam build`는 각 함수의 의존성을 올바른 런타임에서 해결합니다(`requirements.txt`, `package.json` 등에서). 선택적으로 Lambda와 맞는 컨테이너 안에서 실행할 수 있습니다(`--use-container`).
- `sam package`(또는 자동으로 패키징하는 `sam deploy`)는 아티팩트를 S3나 ECR에 업로드하고, 템플릿이 그 위치를 가리키도록 다시 씁니다.
- `sam deploy`는 변경 세트를 만든 뒤 스택을 배포합니다. `samconfig.toml`은 환경별 설정을 저장합니다.

### 환경별 설정

같은 아티팩트가 여러 환경을 거치므로, 달라야 하는 모든 것은 패키지 바깥에서 와야 합니다. 템플릿 매개변수, 템플릿이 설정하는 환경 변수, Parameter Store나 AppConfig 값, Lambda 별칭(`dev`, `prod`), API Gateway 스테이지가 여기에 해당합니다. 코드에 `prod` URL을 넣어 굽는 빌드는 재사용할 수 없습니다.

### 패키징 옵션 비교

| 옵션 | 적합한 용도 | 주의할 점 |
|---|---|---|
| Lambda .zip | 대부분의 함수, 작은 패키지의 빠른 콜드 스타트 | 패키지 크기 제한, 올바른 아키텍처로 빌드 |
| Lambda 레이어 | 여러 함수가 공유하는 라이브러리 | 버전 고정, 컨테이너 이미지 함수에는 사용 불가 |
| ECR의 컨테이너 이미지 | 큰 의존성, 기존 Docker 도구 | 이미지 크기가 풀 속도에 영향, AWS 기본 이미지나 Runtime API 사용 |
| Elastic Beanstalk 소스 번들 | 관리형 EC2 플랫폼의 웹 앱 | 플랫폼 버전이 일치해야 함 |
| ECR 이미지를 쓰는 ECS 작업 | 장기 실행 컨테이너 | 릴리스마다 작업 정의 리비전 |

### 컨테이너 이미지, 구성 및 API 스테이지

DVA-C03에는 배포를 위한 컨테이너 이미지 관리가 명시적으로 포함됩니다. 검토된 Dockerfile에서 이미지를 빌드하고 런타임 종속성만 포함합니다. 다단계 빌드가 적절하면 빌드 도구를 최종 이미지에서 제외합니다. 이미지를 Amazon ECR 리포지토리에 푸시합니다. 빌드를 식별하는 릴리스 태그를 사용하고, 변경할 수 없는 참조로 이미지 다이제스트를 기록하며, 릴리스 절차에 맞게 태그 변경 가능성과 리포지토리 수명 주기 규칙을 설정합니다. `latest` 같은 변경 가능한 태그는 계속 갱신되는 개발 채널에 사용할 수 있습니다. 프로덕션 배포는 테스트를 통과한 정확한 이미지를 가리켜야 합니다.

환경별 값은 아티팩트 외부에서 관리합니다. AWS AppConfig는 애플리케이션 구성을 배포할 수 있습니다. Systems Manager Parameter Store 또는 Secrets Manager는 보호된 접근이 필요한 값을 저장할 수 있습니다. API Gateway 스테이지는 REST API에 스테이지별 호출 URL을 제공합니다. 스테이지 변수는 해당 Lambda 별칭이나 통합 설정을 선택할 수 있습니다. 사용자 지정 도메인은 공개 경로를 API 스테이지에 매핑할 수 있습니다. 이 설정을 사용하면 하나의 API 정의가 dev와 prod를 처리하면서 엔드포인트와 구성을 분리할 수 있습니다. 릴리스 전에 각 스테이지가 의도한 별칭, 도메인 매핑, 계정 리소스를 가리키는지 확인합니다.

```oca-lab
{
  "id": "dva3-l-3-1-cfn-output-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "artifact.yaml",
  "title": "CloudFormation 스택 출력에 버킷 이름 표시",
  "prompt": "ArtifactsBucket에 Type: AWS::S3::Bucket을 지정하고 Outputs.BucketName에 !Ref ArtifactsBucket을 설정하도록 artifact.yaml을 수정하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nDescription: Build artifact bucket\nResources:\n  ArtifactsBucket:\n    Type: TODO\nOutputs:\n  BucketName:\n    Value: TODO\n",
  "hint": "Type: AWS::S3::Bucket 및 Value: !Ref ArtifactsBucket을 설정하십시오.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "모든 TODO를 유효한 CloudFormation 리소스 유형이나 내장 참조로 교체하십시오."
    }
  ],
  "tests": [
    {
      "name": "AWS::S3::Bucket 리소스 선언",
      "mustMatch": "^ {4}Type: +(?:AWS::S3::Bucket|\"AWS::S3::Bucket\"|\\x27AWS::S3::Bucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "S3 버킷 리소스가 올바르게 선언되었습니다.",
      "failMsg": "ArtifactsBucket에 Type: AWS::S3::Bucket을 설정하십시오."
    },
    {
      "name": "!Ref ArtifactsBucket으로 BucketName 출력",
      "mustMatch": "^ {4}Value: +!Ref +(?:ArtifactsBucket|\"ArtifactsBucket\"|\\x27ArtifactsBucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "생성된 버킷 이름을 동적으로 참조합니다.",
      "failMsg": "Outputs.BucketName에 Value: !Ref ArtifactsBucket을 설정하십시오."
    }
  ]
}
```

스택 배포가 끝나면 CloudFormation 콘솔에서 **Outputs** 탭을 열거나 아래의 읽기 전용 AWS CLI 명령을 실행하십시오. `artifact-store-dev`와 리전을 해당 스택에 맞게 바꾸십시오.

```bash
aws cloudformation describe-stacks \
  --stack-name artifact-store-dev --region us-east-1 \
  --query 'Stacks[0].Outputs[?OutputKey==`BucketName`].OutputValue | [0]' \
  --output text
```

예시 결과는 `artifact-store-dev-artifactsbucket-ht4tvjc7w9`입니다. 기존 스택에서 버킷 이름이 나오지 않으면 전체 `Outputs` 목록을 확인하고 배포한 템플릿에 정확한 키 `BucketName`이 있는지 확인하십시오.

## 파라미터, 출력, 반복 가능한 아티팩트 경로 관리하기

팀은 SAM 템플릿을 리포지토리에 추가합니다.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Transform: AWS::Serverless-2016-10-31
Parameters:
  Stage:
    Type: String
    AllowedValues: [dev, test, prod]
Globals:
  Function:
    Runtime: python3.13
    Architectures: [arm64]
    Timeout: 10
    Environment:
      Variables:
        TABLE_NAME: !Ref OrdersTable
        STAGE: !Ref Stage
Resources:
  OrdersTable:
    Type: AWS::Serverless::SimpleTable
  CreateOrderFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: src/create_order/
      Handler: app.handler
      AutoPublishAlias: live
      Policies:
        - DynamoDBCrudPolicy:
            TableName: !Ref OrdersTable
      Events:
        Create:
          Type: Api
          Properties:
            Path: /orders
            Method: post
Outputs:
  ApiUrl:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/orders"
```

빌드와 배포 단계는 노트북이 아니라 파이프라인이 실행합니다.

```bash
sam build --use-container          # dependencies built in a Lambda-like container
sam deploy --stack-name orders-dev \
  --parameter-overrides Stage=dev \
  --resolve-s3 --capabilities CAPABILITY_IAM --no-confirm-changeset
```

`sam build`는 빌드된 함수를 `.aws-sam/build` 아래에 씁니다. `sam deploy`는 각 함수의 zip을 키에 콘텐츠 해시가 들어간 S3 버킷에 업로드하고, `CodeUri`를 그 S3 위치로 다시 쓴 뒤 스택을 배포합니다. 같은 빌드 결과물을 `Stage=test`와 `Stage=prod`로 배포하면 테스트와 운영에도 그대로 적용됩니다. `AutoPublishAlias: live`는 변경될 때마다 새 Lambda 버전을 게시하고 `live` 별칭이 그 버전을 가리키게 합니다. 이 별칭은 뒤의 레슨에서 트래픽 이동에 사용합니다.

큰 데이터 라이브러리가 필요한 리포트 함수에는 팀이 대신 컨테이너 이미지를 사용합니다.

```bash
aws ecr create-repository --repository-name orders-report \
  --image-tag-mutability IMMUTABLE --image-scanning-configuration scanOnPush=true
docker build -t orders-report:1.4.2 .
docker tag orders-report:1.4.2 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
```

SAM 템플릿에서 이 함수는 `PackageType: Image`와 불변 태그를 가리키는 `ImageUri`를 사용합니다.

:::predict CloudFormation 스택을 배포하기 전 `sam package`(S3 업로드)를 실행하는 목적은 무엇입니까?
로컬 코드를 S3에 업로드하고 반복 배포가 가능하도록 템플릿 참조를 S3 URI로 변환합니다.
:::

:::warning 템플릿 안에 계정 ID나 로컬 경로를 하드코딩하지 않기
- **환경마다 아티팩트를 다시 빌드하는 경우.** 하나의 빌드를 테스트하고 다른 빌드를 배포하게 됩니다. 한 번만 빌드하고, 같은 아티팩트를 승격하십시오.
- **잘못된 플랫폼에서 빌드한 네이티브 의존성.** `sam build --use-container`를 사용하거나, 함수와 같은 아키텍처(`arm64` 또는 `x86_64`)에서 빌드하십시오.
- **코드에 하드코딩된 환경 값.** 매개변수, 템플릿의 환경 변수, Parameter Store를 사용하십시오.
- **`latest` 이미지를 배포하는 경우.** 실행 중인 것을 추적할 수 없고 롤백이 추측이 됩니다. 불변 태그나 다이제스트를 사용하십시오.
- **`CAPABILITY_IAM` 또는 `CAPABILITY_NAMED_IAM`을 잊는 경우.** IAM 역할을 만드는 템플릿은 이 확인 없이는 배포에 실패합니다.
- **컨테이너 이미지 함수에 레이어를 쓰는 경우.** 지원되지 않습니다. 파일을 이미지에 넣으십시오.
:::

:::exam-lens sam build, package, deploy 순서를 정확히 구성하기
- Lambda 함수에 대해 zip 패키지, 레이어, 컨테이너 이미지 중에서 고르십시오.
- SAM과 CloudFormation 템플릿을 읽고 쓸 수 있어야 합니다. parameters, outputs, `Ref`, `Fn::GetAtt`, `Fn::Sub`, exports를 알아 두십시오.
- `sam build`, `sam package`, `sam deploy`가 각각 무엇을 하고 아티팩트가 어디에 저장되는지 알아 두십시오.
- 환경별 설정은 아티팩트 바깥에 두십시오.
- 컨테이너 아티팩트를 관리하려면 ECR 설정(불변 태그, 스캐닝, 수명 주기)을 사용하십시오.

핵심 요약:

- 아티팩트는 한 번 빌드하고, 버전을 붙이고, 불변으로 유지하며, 환경을 거쳐 승격합니다.
- Lambda는 zip 패키지(선택적으로 레이어 포함) 또는 ECR의 컨테이너 이미지를 받습니다.
- CloudFormation 템플릿은 리소스를 선언하며, 매개변수, 조건, 출력이 템플릿을 재사용 가능하게 만듭니다.
- SAM은 서버리스 템플릿을 짧게 쓸 수 있게 해 주며, SAM CLI는 이를 빌드하고 패키징하고 배포합니다.
- 환경 설정은 코드가 아니라 매개변수, 변수, Parameter Store, 별칭, 스테이지에서 옵니다.
- ECR의 불변 태그와 스캐닝은 컨테이너 아티팩트를 추적 가능하고 더 안전하게 만듭니다.
:::
