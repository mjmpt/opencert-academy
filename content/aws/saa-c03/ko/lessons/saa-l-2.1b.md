---
id: saa-l-2.1b
exam: saa-c03
lang: ko
title: "서버리스 아키텍처: Lambda, Fargate, API Gateway 및 Step Functions"
summary: "서버리스 컴퓨팅을 언제 사용할지 결정하고 Lambda, API Gateway 및 Step Functions로 API와 워크플로를 설계합니다."
---

## 시나리오

한 스타트업이 사진 공유 백엔드를 구축합니다. 트래픽은 급격하게 변합니다. 밤에는 거의 없다가 마케팅 이메일 발송 후에는 대규모 급증이 발생합니다. 4명의 팀에는 운영 인력이 없습니다. 업로드된 사진은 크기를 조정하고, 스캔하고, 인덱싱해야 하며, 신규 사용자 가입 흐름에는 실패할 수 있어 재시도해야 하는 여러 단계가 포함됩니다. 팀은 패치할 서버가 없고, 사용량에 따라 비용이 발생하며, 용량 계획 없이 확장되는 설계를 원합니다.

## 알아야 할 핵심 내용

### 서버리스의 의미

서버리스 서비스는 프로비저닝하거나 패치해야 할 서버가 없고, 수요에 따라 자동으로 확장되며, 내장된 고가용성을 갖추고, 유휴 용량이 아닌 사용량에 대해 비용을 청구합니다. AWS의 주요 서버리스 구성 요소는 Lambda(컴퓨팅), Fargate(컨테이너), API Gateway(API), Step Functions(워크플로), DynamoDB, S3, SQS, SNS, EventBridge 및 Aurora Serverless입니다.

### AWS Lambda

Lambda는 이벤트에 응답하여 함수 형태로 코드를 실행합니다. 주요 속성은 다음과 같습니다.

- **트리거**: S3 이벤트, API Gateway, SQS, SNS, EventBridge, DynamoDB Streams, Kinesis 등입니다.
- **구성**: 메모리는 128MB에서 10,240MB까지입니다. CPU는 메모리에 비례하여 할당되므로 CPU 바운드 함수는 메모리를 높이면 더 빠르고 때로는 더 저렴해집니다. 온디맨드 Lambda Event Functions는 호출당 최대 30분 실행할 수 있습니다. Lambda Managed Instances의 적격 비동기 호출과 이벤트 소스 매핑 호출은 최대 90분 실행할 수 있습니다. `/tmp`의 임시 스토리지는 최대 10,240MB입니다.
- **동시성**: 각 동시 요청에는 하나의 실행 환경이 필요합니다. 계정에는 기본 리전별 동시성 할당량(리전당 1,000, 상향 요청 가능)이 있습니다. **예약된 동시성(Reserved concurrency)**은 함수의 몫을 보장하고 상한을 설정합니다. **프로비저닝된 동시성(Provisioned concurrency)**은 콜드 스타트 지연 시간을 없애기 위해 환경을 미리 초기화해 둡니다.
- **콜드 스타트**: 새 환경에서의 첫 번째 요청은 초기화 지연을 겪습니다. 더 작은 패키지, 더 가벼운 런타임, 프로비저닝된 동시성 또는 지원되는 런타임의 SnapStart로 이를 줄입니다.
- **호출 유형**: 동기식(API Gateway가 대기), 비동기식(S3 및 SNS, 재시도 및 DLQ 또는 실패 시 대상 포함), 이벤트 소스 매핑(Lambda가 SQS, Kinesis, DynamoDB Streams를 폴링)이 있습니다.
- **VPC 액세스**: 함수가 프라이빗 서브넷에 연결하여 RDS 데이터베이스에 도달할 수 있습니다. 데이터베이스 연결이 고갈되지 않도록 RDS Proxy를 사용합니다.
- **계층 및 컨테이너 이미지**는 종속성을 패키징합니다. Lambda 함수는 무상태이므로 상태는 DynamoDB, S3 또는 ElastiCache에 저장합니다.

Lambda는 짧고 이벤트 기반이며 트래픽 변동이 큰 작업에 적합합니다. 연속 실행 시간이 긴 작업은 호출 방식의 제한 시간과 Fargate 태스크에 필요한 실행 시간을 비교하십시오.

### AWS Fargate

Fargate는 ECS 및 EKS의 컨테이너를 위한 서버리스 컴퓨팅 엔진입니다. 태스크나 파드당 CPU와 메모리를 정의하면 AWS가 EC2 인스턴스를 관리하지 않고도 이를 실행합니다. 장기 실행 서비스, Lambda의 한도를 넘는 작업, 이미 컨테이너를 사용하는 팀에 적합합니다.

### Amazon API Gateway

API Gateway는 어떤 규모로든 API를 생성, 게시 및 보호합니다.

| 유형 | 용도 |
|---|---|
| REST API | 전체 기능 세트: API 키, 사용 계획, 요청 검증, 캐싱, WAF, 리소스 정책, 프라이빗 API |
| HTTP API | 더 낮은 비용과 지연 시간, JWT 권한 부여자, 더 단순한 기능 |
| WebSocket API | 양방향 통신, 채팅 및 실시간 대시보드 |

VPC 링크를 통해 Lambda, HTTP 백엔드, 기타 AWS 서비스 및 VPC 리소스와 통합됩니다. 알아두어야 할 기능으로는 제한(스테이지별 및 메서드별 재정의가 있는 기본 계정 수준 한도), REST API용 응답 **캐시**, 스테이지 및 카나리아 릴리스, 권한 부여자(IAM, Cognito, Lambda), 요청 및 응답 변환이 있습니다. API Gateway는 제한에 걸리면 HTTP 429를 반환합니다.

### AWS Step Functions

Step Functions는 Amazon States Language로 정의된 **상태 머신**으로 워크플로를 오케스트레이션합니다. 상태에는 Task, Choice, Parallel, Map, Wait, Pass, Succeed 및 Fail이 포함됩니다. 내장된 재시도 및 포착(catch), 오류 처리, 시각적 실행 기록 덕분에 사용자 지정 조정 코드가 필요하지 않습니다. 두 가지 워크플로 유형이 있습니다.

| 유형 | 기간 | 일반적인 용도 |
|---|---|---|
| Standard | 최대 1년, 정확히 한 번 워크플로 실행 | 장기 실행 비즈니스 프로세스, 사람 승인 |
| Express | 최대 5분, 최소 한 번, 매우 높은 비율 | 스트리밍 데이터 처리, IoT, 대용량 이벤트 처리 |

Step Functions는 200개 이상의 AWS 서비스와 직접 통합되므로 많은 단계에 Lambda 코드가 필요하지 않습니다. 결합을 유발하고 실패를 숨기는 Lambda 함수 간 직접 체이닝 대신 이를 사용합니다.

### 기타 관리형 구성 요소

AWS Transfer Family는 S3 또는 EFS가 지원하는 관리형 SFTP, FTPS 및 FTP 엔드포인트를 제공하므로 레거시 파트너 통합에 서버가 필요하지 않습니다. Amazon Cognito는 로그인을 처리합니다. AWS AppSync는 관리형 GraphQL을 제공합니다. **목적에 맞는 관리형 서비스**를 선택하면 운영 작업이 줄어듭니다. 자체 관리형 키-값 스토어 대신 DynamoDB를, 자체 실행 브로커 대신 SQS를 사용합니다.

## 실무 작동 방식

사진 파이프라인은 다음과 같습니다.

1. 모바일 앱이 미리 서명된 URL을 사용하여 S3에 사진을 업로드합니다.
2. S3 이벤트가 썸네일을 생성하는 Lambda 함수를 호출합니다(테스트 후 메모리를 1,024MB로 설정).
3. Step Functions Standard 워크플로가 실행됩니다. Amazon Rekognition으로 이미지를 스캔하고, Choice 상태로 결과에 따라 분기하며, DynamoDB에 메타데이터를 기록하고, SNS를 통해 사용자에게 알립니다. 각 태스크에는 지수 백오프를 적용한 재시도와 실패 핸들러로 라우팅하는 Catch가 있습니다.
4. API Gateway(Cognito의 JWT 권한 부여자가 있는 HTTP API)가 DynamoDB를 읽는 Lambda 함수로부터 사진 목록을 노출합니다.
5. 썸네일 함수의 예약된 동시성 200은 폭주로부터 데이터베이스와 다른 함수를 보호합니다.

재시도가 포함된 상태 머신의 일부는 다음과 같습니다.

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

CLI에서 메모리와 제한 시간을 설정합니다.

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## 흔한 실수

- **1시간 동안 실행되는 작업에 Lambda를 사용하는 실수.** 장시간 작업을 배정하기 전에 호출 방식의 제한 시간을 확인하십시오. 그 시간을 넘는 작업에는 Fargate나 Batch를 고려하십시오.
- **Lambda가 데이터베이스로 과도하게 확장되도록 방치하는 실수.** 수천 개의 동시 연결이 RDS를 압도할 수 있습니다. RDS Proxy 또는 예약된 동시성을 사용하십시오.
- **함수 내부에 상태를 저장하는 실수.** 환경은 임의로 재사용되거나 폐기됩니다. DynamoDB 또는 S3를 사용하십시오.
- **직접 호출로 함수를 체이닝하는 실수.** Step Functions 또는 큐를 사용하십시오.
- **API 키를 인증으로 취급하는 실수.** 권한 부여자를 사용하십시오.
- **지연 시간에 민감한 경로에서 콜드 스타트를 무시하는 실수.** 프로비저닝된 동시성이나 다른 컴퓨팅 모델을 사용하십시오.

## 시험 핵심 포인트

- 서버리스가 적합한 시점과 컨테이너 또는 인스턴스가 더 적합한 시점을 판단합니다.
- 메모리, 제한 시간 및 동시성으로 Lambda 크기를 산정하고 제한 사항을 파악합니다.
- API Gateway 유형과 권한 부여 방법을 선택합니다.
- Standard와 Express를 구분하여 오케스트레이션을 위한 Step Functions를 선택합니다.
- 자체 실행 서버 대신 Transfer Family 및 기타 관리형 서비스를 사용합니다.

## 요약

- 서버리스 서비스는 자동으로 확장되고, 패치가 필요 없으며, 사용량에 따라 비용을 청구합니다.
- Lambda는 짧은 이벤트 기반 코드를 실행합니다. 온디맨드 호출당 최대 30분, 최대 10,240MB, 동시성 제어를 지원합니다.
- Fargate는 서버 없이 컨테이너를 실행하며 짧은 시간 제한이 없습니다.
- API Gateway는 제한, 캐싱 및 권한 부여자와 함께 REST, HTTP 및 WebSocket API를 게시합니다.
- Step Functions는 재시도 및 오류 처리를 통해 단계를 조정합니다.
- 운영 부담을 줄이기 위해 목적에 맞는 관리형 서비스를 사용합니다.
