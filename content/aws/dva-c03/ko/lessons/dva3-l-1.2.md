---
id: dva3-l-1.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: ko
title: AWS Lambda 함수 구성하기
summary: 핸들러, 런타임, 메모리, 시간 제한, 환경 변수, 레이어, 버전과 별칭, 확장, 실행 역할을 문서화된 한도와 함께 설명합니다.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-common.html
  title: Configuring Lambda function options
  checked: 2026-12-13
  expect:
  - memory
  - timeout
- url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
  title: Lambda quotas
  checked: 2026-12-27
  expect:
  - 10,240
  - environment variables
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-envvars.html
  title: Using Lambda environment variables
  checked: 2026-12-13
  expect:
  - environment variables
  - encryption
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-layers.html
  title: Managing Lambda dependencies with layers
  checked: 2026-12-13
  expect:
  - layers
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Lambda function aliases
  checked: 2026-12-13
  expect:
  - alias
  - weighted
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
  title: Defining Lambda function permissions with an execution role
  checked: 2026-12-13
  expect:
  - execution role
---

:::brief 핸들러 및 타임아웃 불일치로 Lambda 배포가 실패했습니다
개발자가 새 이미지 크기 조정 함수를 배포합니다. 3 MB 테스트 사진에서는 잘 동작하지만, 40 MB 사진에서는 시간 초과가 나고, 연결 문자열이 하드코딩되어 스테이징에서 잘못된 데이터베이스를 읽으며, 결과를 S3에 쓸 때는 "access denied"로 실패합니다. 코드 리뷰에서 Lambda 함수가 가진 설정을 하나씩 살펴보고, 각 증상을 어느 설정이 해결하는지 확인합니다.
:::

## 핸들러, 런타임, 메모리, 타임아웃, 환경 변수 구성하기

### 함수의 구성 요소

AWS Lambda 함수는 여러분의 코드와 그 구성으로 이루어집니다. 주요 설정은 다음과 같습니다.

- **런타임**: 언어 실행 환경입니다. 예를 들면 Python, Node.js, Java, .NET, Ruby 또는 사용자 지정 런타임이 있습니다. 지원되고 최신인 버전을 고르십시오.
- **핸들러**: Lambda가 호출하는 진입점입니다. 파일과 함수의 형태로 적으며, 예를 들어 `app.handler`는 `app.py` 파일의 `handler` 함수를 뜻합니다. 핸들러 문자열이 잘못되면 "unable to import module" 또는 "handler not found" 오류가 발생합니다.
- **아키텍처**: `x86_64` 또는 `arm64`입니다. 의존성이 지원한다면 Arm(Graviton)이 보통 작업 단위당 더 저렴합니다.
- **메모리**: 128 MB에서 10,240 MB까지 1 MB 단위로 설정합니다. Lambda는 메모리에 비례하여 CPU 성능을 제공하며, 1,769 MB인 함수는 vCPU 하나에 해당하는 성능을 가집니다. 메모리만 늘려도 네트워크 대역폭이 늘어나는 것은 아닙니다.
- **시간 제한**: 한 번의 호출이 실행될 수 있는 최대 시간입니다. 할당량 페이지에는 온디맨드 Lambda Event Function 호출당 최대 1,800초(30분)가 나와 있습니다. 새 함수의 기본값은 짧습니다(콘솔에서 3초). 그래서 긴 작업은 시간 제한을 올리기 전까지 실패합니다. 시간 제한은 필요한 만큼만 설정해야 합니다. 상한이 있으면 멈춘 호출에 대한 비용을 막을 수 있습니다.
- **임시 스토리지(`/tmp`)**: 기본 512 MB이며 최대 10,240 MB까지 설정할 수 있습니다. 하나의 실행 환경에만 존재하며, 공유되지도 영구적이지도 않습니다.
- **실행 역할**: 함수가 맡는 IAM 역할입니다. 함수가 AWS 서비스를 호출할 권한을 줍니다. 또한 CloudWatch Logs에 로그를 쓸 권한도 필요하며, 기본 실행 정책이 이를 제공합니다.
- **리소스 기반 정책**: **누가 함수를 호출할 수 있는지**를 제어합니다(예: S3 또는 API Gateway). **함수가 무엇을 할 수 있는지**를 제어하는 실행 역할과 혼동하면 안 됩니다.

### 환경 변수

환경 변수는 코드와 분리된 구성 값을 담습니다. 테이블 이름, 로그 수준, 스테이지 이름 같은 값이 여기에 들어갑니다. 환경 변수는 함수당 전부 합쳐서 4 KB로 제한됩니다. Lambda는 기본적으로 AWS 관리형 키로 저장 데이터를 암호화하며, 더 세밀한 통제가 필요하면 **고객 관리형 KMS 키**를 선택할 수 있습니다. 비밀번호 같은 비밀 값을 환경 변수에 두는 것은 최선이 아닙니다. 구성을 읽을 권한이 있는 누구나 그 값을 볼 수 있기 때문입니다. 비밀은 AWS Secrets Manager나 SSM Parameter Store에 저장하고, 시작할 때 가져오십시오(보안 강의를 참고하십시오). 환경에서 구성을 읽으면 같은 패키지를 개발, 테스트, 운영 환경에서 그대로 실행할 수 있습니다.

### 배포 패키지: ZIP 또는 컨테이너 이미지

코드는 **.zip 아카이브**(직접 업로드 시 압축 상태 50 MB, 레이어를 포함해 압축 해제 상태 250 MB)로 배포하거나, Amazon ECR의 **컨테이너 이미지**(최대 10 GB)로 배포합니다. 기계 학습 라이브러리처럼 큰 의존성이 있거나 팀이 이미 컨테이너로 빌드하고 있다면 이미지를 사용하십시오. 더 큰 zip 파일은 S3를 거칩니다.

### 레이어

**레이어**는 라이브러리, 사용자 지정 런타임, 또는 다른 파일을 담은 zip 아카이브이며, 함수에 연결합니다. `/opt`에 풀려서 배치됩니다. 함수는 레이어를 최대 5개까지 사용할 수 있습니다. 레이어를 쓰면 함수 패키지를 작게 유지할 수 있고, 여러 함수가 하나의 의존성을 공유할 수 있으며, 라이브러리를 한 곳에서 업데이트할 수 있습니다. 각 함수 버전은 특정 레이어 **버전**을 가리키므로, 새 레이어 버전을 연결하려면 새 함수 구성이 필요합니다.

### 버전과 별칭

모든 함수에는 편집할 수 있는 `$LATEST`가 있습니다. **버전 게시**는 코드와 구성의 변경 불가능한 스냅샷을 번호(1, 2, 3)와 함께 만듭니다. **별칭**은 버전을 가리키는 이름 있는 포인터이며, 예를 들어 `prod`나 `staging`이 있습니다. 이벤트 소스와 호출자는 별칭 ARN을 사용하므로, 별칭만 옮기면 어떤 호출자도 바꾸지 않고 릴리스를 승격할 수 있습니다. 별칭은 **가중치**로 두 버전 사이에 트래픽을 나눌 수 있습니다. 예를 들어 버전 5에 90%, 버전 6에 10%를 보내면 카나리 배포가 됩니다.

### 확장

**Lambda 확장**은 같은 환경에서 함수와 함께 실행되며, 모니터링, 보안 또는 구성 도구와 통합합니다. 예를 들어 원격 측정 데이터를 보내거나 비밀을 캐시하는 레이어가 있습니다. 확장은 초기화 단계에서 시작하며, 호출 중에도 실행되고 호출 후에도 실행될 수 있습니다.

### 트리거와 대상

**트리거**는 함수를 호출하는 주체입니다. API Gateway, S3, SQS, EventBridge, 스트림 등 많은 서비스가 될 수 있습니다. **대상**은 비동기 호출의 결과(성공이든 실패든)를 다른 서비스로 보냅니다(오류 처리 강의에서 다룹니다).

**잘못된 런타임이나 아키텍처용으로 만든 레이어.** x86_64용으로 컴파일된 네이티브 라이브러리는 arm64에서 실패합니다.

```oca-lab
{
  "id": "dva3-l-1-2-lambda-sam-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "template.yaml",
  "title": "AWS SAM에서 AWS Lambda 함수 구성",
  "prompt": "OrderFunction에 Handler: app.lambda_handler, MemorySize: 512, Timeout: 30을 설정하도록 template.yaml을 수정하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nTransform: AWS::Serverless-2016-10-31\nResources:\n  OrderFunction:\n    Type: AWS::Serverless::Function\n    Properties:\n      CodeUri: src/\n      Runtime: python3.12\n      Handler: TODO\n      MemorySize: TODO\n      Timeout: TODO\n",
  "hint": "세 TODO를 Handler: app.lambda_handler, MemorySize: 512, Timeout: 30으로 교체하십시오.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "모든 TODO 자리 표시자를 필요한 SAM 속성 값으로 교체하십시오."
    }
  ],
  "tests": [
    {
      "name": "Handler를 app.lambda_handler로 설정",
      "mustMatch": "^ {6}Handler: +(?:app\\.lambda_handler|\"app\\.lambda_handler\"|\\x27app\\.lambda_handler\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "핸들러가 Python 모듈 및 진입 함수와 일치합니다.",
      "failMsg": "Handler: app.lambda_handler를 설정하십시오."
    },
    {
      "name": "메모리 512 MB 할당",
      "mustMatch": "^ {6}MemorySize: +512(?: +#.*)? *\\r?$",
      "okMsg": "CPU와 비용 균형을 맞춘 512 MB로 설정되었습니다.",
      "failMsg": "MemorySize: 512를 설정하십시오."
    },
    {
      "name": "Timeout을 30초로 설정",
      "mustMatch": "^ {6}Timeout: +30(?: +#.*)? *\\r?$",
      "okMsg": "Timeout이 30초로 구성되었습니다.",
      "failMsg": "Timeout: 30을 설정하십시오."
    }
  ]
}
```

## 재사용 가능한 SDK 클라이언트를 핸들러 외부에서 초기화하기

시나리오의 세 가지 증상을 고칩니다.

1. **시간 제한과 메모리.** 큰 사진에는 CPU와 시간이 필요합니다. 메모리를 올리고(CPU도 함께 올라갑니다), 시간 제한을 올린 뒤 측정하십시오. 2,048 MB와 60초 시간 제한이 보통 첫 시도로 쓰는 값입니다.
2. **환경별 구성.** 하드코딩된 데이터베이스 이름을 환경 변수로 바꿉니다.
3. **권한.** **실행 역할**에 출력 버킷 접두사에 대한 `s3:PutObject`를 허용하는 문을 추가합니다.

AWS CLI v2로는 다음과 같이 합니다.

```bash
aws lambda update-function-configuration \
  --function-name image-resize \
  --memory-size 2048 --timeout 60 \
  --environment 'Variables={TABLE_NAME=thumbs-staging,LOG_LEVEL=INFO}'

aws lambda publish-version --function-name image-resize --description "resize v6"

aws lambda create-alias --function-name image-resize \
  --name prod --function-version 5

# send 10 percent of prod traffic to version 6
aws lambda update-alias --function-name image-resize --name prod \
  --function-version 5 \
  --routing-config 'AdditionalVersionWeights={"6"=0.1}'
```

역할에 추가하는 정책은 다음과 같습니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::photo-uploads/*"
  },{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": "arn:aws:s3:::photo-thumbs/*"
  }]
}
```

코드에서는 환경 변수를 핸들러 바깥에서 한 번 읽어, 웜 환경이 이를 재사용하도록 합니다.

```python
import os, boto3

TABLE = os.environ["TABLE_NAME"]           # read once per environment
dynamodb = boto3.resource("dynamodb")      # clients created outside the handler
table = dynamodb.Table(TABLE)

def handler(event, context):
    # per-invocation work only
    return {"remaining_ms": context.get_remaining_time_in_millis()}
```

`context` 객체는 함수 이름, 버전, 요청 ID, 그리고 `get_remaining_time_in_millis()`를 제공합니다. 이 메서드는 시간 제한에 닿기 전에 긴 반복문을 멈추는 데 유용합니다. 별칭에서 버전 6을 100%로 승격한 뒤 되돌리려면 별칭 업데이트 한 줄이면 되며, 호출자는 전혀 바뀌지 않습니다.

### 설정 요약

| 설정 | 기억해야 할 한도 또는 기본값 | 효과 |
|---|---|---|
| 메모리 | 128에서 10,240 MB | 메모리에 비례해 CPU 증가 |
| 시간 제한 | 최대 1,800초 | 온디맨드 호출 |
| 환경 변수 | 전체 합계 4 KB | 구성용이며, 비밀 저장소가 아님 |
| 레이어 | 함수당 최대 5개 | `/opt`에 있는 공유 의존성 |
| `/tmp` | 512에서 10,240 MB | 영구적이지 않고, 공유되지 않음 |
| zip 패키지 | 압축 50 MB, 압축 해제 250 MB | 더 큰 ZIP 파일은 S3로 업로드합니다. 압축 해제 후 한도는 동일합니다. |
| 컨테이너 이미지 | 최대 10 GB | ECR에 푸시됨 |

:::predict AWS Lambda에서 메모리를 늘릴 때 비례하여 함께 확장되는 리소스는 무엇입니까?
할당되는 CPU 성능이 메모리에 비례해 증가하며, 연산 집약적 함수의 실행 시간을 단축할 수 있습니다.
:::

:::warning 임시 /tmp 파일 시스템에 영구 상태 저장하지 않기
- **실행 역할과 리소스 정책을 혼동하는 것.** 함수가 S3를 호출할 때 "Access denied"가 나면 실행 역할 문제입니다. S3나 API Gateway가 함수를 호출할 때 "Access denied"가 나면 리소스 정책 문제입니다.
- **비밀을 평문 환경 변수에 넣는 것.** 구성에 접근할 수 있는 누구나 읽을 수 있습니다. 비밀 저장소를 사용해야 합니다.
- **시간 제한만 설정하는 것.** CPU에 묶인 함수는 메모리가 낮으면 계속 느립니다. 메모리를 올리면 속도가 빨라지고, 더 짧게 실행되므로 비용이 줄어들 수도 있습니다.
- **트리거를 `$LATEST`에 연결하는 것.** 그 값은 여러분 모르게 바뀝니다. 게시된 버전이나 별칭을 사용해야 합니다.
- **핸들러 안에서 SDK 클라이언트를 만드는 것.** 호출할 때마다 설정 비용을 지불하게 됩니다. 전역 범위에서 만들어야 합니다.
- **`/tmp`를 저장소로 취급하는 것.** 실행 환경과 함께 사라집니다. 영구 데이터에는 S3, EFS 또는 DynamoDB를 사용해야 합니다.
:::

:::exam-lens 메모리 크기 조정과 CPU 할당 및 한계 연결하기
- 증상에 맞는 설정을 고릅니다. CPU에 묶인 느림에는 메모리, 긴 작업에는 시간 제한, 가져오기 오류에는 핸들러, 외부 호출 권한에는 실행 역할입니다.
- 구성에는 환경 변수를 쓰고, 크기 한도와 KMS 옵션을 알아 두며, 자격 증명에는 비밀 저장소를 사용합니다.
- 릴리스와 롤백에는 가중치 라우팅이 있는 버전과 별칭을 사용합니다.
- 패키지 선택지인 zip, 레이어, 컨테이너 이미지와 그 사이를 가르는 한도를 알고 있어야 합니다.
- 각 Lambda 설정의 한도는 할당량 페이지에서 온다는 점과, CPU는 메모리에 비례해 확장된다는 점을 이해해야 합니다.

핵심 요약:

- 함수는 코드에 런타임, 핸들러, 아키텍처, 메모리, 시간 제한, 역할, 스토리지, 환경 변수를 더한 것입니다.
- 메모리가 CPU를 결정합니다. 시간 제한에는 상한이 있습니다. 환경 변수는 합계 4 KB이며, 고객 관리형 KMS 키를 쓸 수 있습니다.
- 레이어는 의존성을 공유하며, 함수당 최대 5개까지 `/opt`에 마운트됩니다.
- 버전은 변경할 수 없습니다. 별칭은 버전을 가리키며, 가중치로 트래픽을 나눌 수 있습니다.
- 실행 역할은 함수가 할 수 있는 일을 정의하고, 리소스 기반 정책은 누가 함수를 호출할 수 있는지를 정의합니다.
:::
