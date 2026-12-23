---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ko
title: "서버리스 아키텍처: Lambda, Fargate, API Gateway 및 Step Functions"
summary: "요청 처리와 비동기 미디어 처리를 분리하고 Step Functions 워크플로에서 재시도 동작을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 업로드가 워커 처리 속도보다 빠르게 도착합니다
한 소규모 미디어 팀이 사진 업로드를 받습니다. 캠페인 이후 백엔드가 썸네일을 만들고 이미지를 스캔하는 동안 시간이 초과됩니다. 팀은 사용자가 대기 상태인 내구성 있는 업로드를 본 뒤 처리가 끝나면 결과를 보기를 원합니다. 웹 서버 플릿을 유지하지 않고도 중복을 처리하고 실패 작업을 점검해야 합니다.
:::

## 브라우저가 언제 떠나도 되는지 결정하십시오

사용자는 업로드 권한을 요청하고 반환된 사전 서명 URL로 S3에 객체를 전송한 다음 API에 처리 상태를 묻습니다. 안정적인 업로드 ID로 상태를 내구성 있게 저장하십시오. 서비스는 처리가 대기 중임을 표시하면서 저장 완료를 응답할 수 있습니다. 워커는 업로드 알림이나 대기열 작업을 소비하고 ID를 사용해 여러 공개 레코드 생성을 방지할 수 있습니다. 시간 초과 후 다른 작업을 시작하기 전에 어떤 단계가 이미 기록되었는지 검사할 수 있습니다.

JWT 권한 부여자와 Lambda 통합이 있는 간단한 상태 API에는 Amazon API Gateway HTTP API를 사용하십시오. API 키 기반 API Gateway 사용량 계획, 관리형 API 캐시 또는 REST API 전용 기능이 필요하다면 REST API를 선택하십시오. API 키는 사용량 계획에서 클라이언트를 식별하고 권한 부여자가 액세스를 제어합니다. 실시간 진행 상황 업데이트에 양방향 연결이 필요하면 WebSocket API를 사용하십시오. 지속 연결이 필요 없으면 상태 엔드포인트 폴링이 대안입니다.

클라이언트가 배압(backpressure)을 어디서 인지할지 계획하십시오. API Gateway는 수신 요청을 스로틀링할 수 있습니다. HTTP 429를 받은 호출자는 대기한 뒤 한도 내에서 재시도할 수 있습니다. 대기열은 워커가 준비될 때까지 수락된 작업을 보관하는 별도 공간을 제공합니다. 대기열 지연 시간과 실패 지표를 팀에 보이도록 유지하십시오. 업로드 API의 성공 응답이 대기열에 넣은 스캔이 진행되었음을 입증하지는 않습니다.

## 급증 및 장기 실행 작업의 경계를 설정하십시오

| 작업 | AWS 옵션 | 설계 경계 |
|---|---|---|
| 몇 초 만에 썸네일 크기 조정 | Lambda | 측정된 작업에 따라 메모리, 시간 초과 및 동시성 선택 |
| 100분이 걸릴 수 있는 배치 트랜스코딩 | ECS 기반 Fargate 작업 | CPU와 메모리를 산정하고 작업 완료 관찰 |
| 여러 단계 대기 및 실패 기록 | Step Functions | 워크플로 유형 선택 및 작업 재시도·포착 동작 정의 |
| 다운스트림 서비스 포화 시 작업 보관 | SQS | 백로그 추적 및 워커의 반복 안전성 확보 |

온디맨드 Lambda Event Function 호출은 최대 30분까지 실행할 수 있습니다. Lambda Managed Instances도 동기 호출에서 최대 30분, 적격 비동기 및 이벤트 소스 매핑 호출에서 최대 90분까지 지원합니다. Amazon MQ 및 Amazon DocumentDB 이벤트 소스 매핑은 90분 제한의 예외입니다. 온디맨드 함수에서는 구성한 메모리가 CPU 할당도 결정합니다. 학습 환경에서 더 큰 메모리 설정을 시험한 뒤 같은 입력 집합의 실행 시간과 컴퓨팅 비용을 비교해 선택하십시오. 임시 스토리지는 처리 중 중간 파일을 담을 수 있습니다. 실행 환경이 교체되어도 애플리케이션 상태를 잃지 않도록 최종 레코드와 파생 객체는 내구성 있게 기록하십시오.

예약된 동시성(reserved concurrency)은 계정 동시성 일부를 함수에 할당하는 동시에 해당 함수의 최대 동시 실행 수를 제한합니다. 적절한 동시성 수준을 측정한 뒤 데이터베이스나 다른 종속성을 보호하는 데 사용하십시오. 프로비저닝된 동시성(provisioned concurrency)은 예측 가능한 시작 요구 사항을 위해 환경을 미리 초기화하며 용량 비용이 발생합니다. API는 빠른 사진 상태 응답이 필요하지만 썸네일 작업은 급증한다면 서로 다른 동시성 설정을 가진 별도 함수로 나눌 수 있습니다. 예약을 구성하기 전에 계정 및 리전 할당량을 확인하십시오.

Fargate는 Amazon ECS 같은 서비스에서 컨테이너용 컴퓨팅을 제공합니다. 팀은 이미지와 CPU·메모리 같은 작업 요구 사항을 제공하고 AWS가 기반 컴퓨팅을 운영합니다. 중단 없이 100분간 이어지는 트랜스코딩 작업은 위에서 설명한 단일 Event Function 최장 호출 시간을 초과하므로 ECS 작업으로 실행할 수 있습니다. 애플리케이션 로그와 작업 상태는 컨테이너 외부에 두십시오. 호출자가 Fargate 작업 중단을 어떻게 알지, 중간 결과를 어떻게 기록할지, 어떤 실패 작업을 재시도할 수 있을지 정하십시오.

## 벤더의 제한된 재시도 예제를 조정하십시오

AWS Step Functions 가이드에는 [MaxDelaySeconds 포함 Retry 예제](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html)와 [최적화된 Lambda 호출 예제](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html)가 있습니다. 이 패턴들을 샘플 JSONPath 워크플로로 결합하십시오. 샘플 함수 이름과 업로드 워크플로는 예시입니다. 실제 워크플로에는 특정 Lambda 함수를 호출할 권한을 부여하고 배포 전에 함수 응답 계약을 검증하십시오.

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

Lambda가 매 시도마다 호출을 제한하면 재시도 전 대기 시간은 2초, 4초, 5초입니다. 재시도 예산은 최초 호출 후 추가 3회 시도입니다. 재시도를 모두 소진하면 Catch 블록이 객체 형태 입력의 `scanError`에 오류 출력을 저장하고 `ProcessingFailed`로 제어를 넘깁니다. 함수 응답이 성공하면 이 샘플은 종료됩니다. 전체 시스템에서는 성공 결과를 스캔 처리 방향 결정 및 상태 설정 단계에 연결하십시오. 항상 검증에 실패하는 손상된 이미지는 일시적 스로틀링과 다른 사례입니다. 영구 실패에 재시도를 추가하면 작업은 복구되지 않고 시간만 소비됩니다.

상태 머신을 만들지 않고 정의를 검사하려면 JSON을 `photo-scan.asl.json`으로 저장하고 [문서화된 검증 명령](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html)을 사용하십시오. 샌드박스에서 구성된 AWS CLI v2 자격 증명과 해당 리전을 사용하십시오.

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

결과와 진단 메시지를 점검하십시오. `OK` 결과에도 경고가 포함될 수 있습니다. 구문 검증 성공은 실행 역할, 실제 함수 또는 그 응답을 테스트하지 않습니다. 격리된 연습에서는 성공 결과와 제어된 일시 실패를 테스트하십시오. 하나의 업로드에 대한 중복 이벤트가 여러 레코드를 게시하지 않는지 확인하십시오. 재시도 시 완료된 작업을 식별할 수 있도록 각 단계에 동일한 업로드 ID를 전달하십시오.

알려진 학습 객체를 사용해 API가 업로드를 수락한 시각, 첫 번째 워크플로 작업이 시작된 시각 및 애플리케이션이 최종 상태를 표시한 시각을 기록하십시오. 실패 연습 중에는 입력 업로드 ID, 오류 이름 및 시도 타이밍을 유지하십시오. 이를 통해 운영자는 느린 백로그와 워크플로 시작 후 재시도 지연을 구분할 수 있습니다. 운영자가 작업을 다시 실행할 때는 ID를 재사용하고 완료된 썸네일이나 메타데이터 레코드를 인식할 수 있게 하십시오. 예를 들어 썸네일은 입력 객체 버전과 선택한 크기를 기반으로 키를 사용할 수 있습니다. 사용자가 교체 이미지를 업로드했을 때 재시도가 더 새로운 출력을 덮어쓰지 않는지 확인하십시오.

이 샘플은 작업 수준에서 처리할 수 있는 오류를 포착합니다. `States.ALL`을 일반 대체 수단으로 쓰기 전에 문서화된 오류 일치 규칙을 검토하십시오. 최종 애플리케이션 상태를 쓰지 않고 종료되는 실행에 경보를 설정하십시오.

## 비즈니스 프로세스에 맞춰 워크플로 유형을 선택하십시오

Step Functions Standard는 내구성 있는 실행 기록을 제공하고 최대 1년 워크플로를 지원하며 검토 같은 활동을 대기할 수 있습니다. Standard 워크플로 실행은 exactly-once 의미 체계를 갖지만 구성된 재시도는 의도적으로 작업을 다시 호출할 수 있습니다. 반복 작업을 인식할 수 있는 외부 작업을 설계하십시오. Express 워크플로는 최대 5분 실행됩니다. 비동기 Express는 at-least-once 실행을, 동기 Express는 at-most-once 실행을 제공합니다. 워크플로 유형을 전환하기 전에 재시도, 로깅 및 통합 요구 사항을 별도로 점검하십시오. 최대 지속 시간, 통합 패턴 및 반복의 비즈니스 영향에 따라 워크플로 유형을 선택하십시오.

:::exam-lens 처리, 오케스트레이션 및 수락을 별도 요구 사항에 연결하십시오
다운스트림 작업이 계속되는 동안 요청이 먼저 반환될 수 있습니다. Lambda 함수는 작업을 실행하고, Step Functions는 단계를 조율하며, 대기열은 작업을 완충합니다. Lambda 시간 제한을 맞출 수 없는 작업에는 해당 지속 시간을 지원하는 실행 환경이 필요합니다. 안정적인 재시도를 요구할 때는 반복이 이미 기록된 데이터에 어떤 영향을 주는지 확인하십시오.
:::
