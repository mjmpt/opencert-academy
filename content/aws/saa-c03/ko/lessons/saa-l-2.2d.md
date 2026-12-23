---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ko
title: "안정성을 위한 불변 인프라, 자동화, 할당량 및 모니터링"
summary: "재현 가능한 플릿을 릴리스하고 교체, 대기 리전 용량 및 애플리케이션 상태를 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 아무도 운영 결제 플릿을 재현할 수 없습니다
엔지니어들이 결제 서버 세 대를 따로 패치해 라이브러리 버전이 달라졌습니다. 이전 패키지 버전을 재구성해야 해서 롤백에만 2시간이 걸립니다. 별도 연습에서는 대기 리전에서 계획된 교체 플릿을 시작하지 못했습니다. 다음 변경은 반복 가능한 배포, 달성 가능한 대기 용량 및 고객 영향을 감지하는 결제 경보를 입증해야 합니다.
:::

## 인스턴스를 교체 가능하게 만들고 변경을 기록하십시오

버전이 관리되는 레시피로 Amazon Machine Image(AMI)를 빌드 및 테스트하고 이미지 ID와 빌드 매니페스트를 기록하십시오. EC2 Image Builder로 이미지 빌드를 관리할 수 있습니다. Auto Scaling 그룹에서는 번호가 매겨진 시작 템플릿 버전을 해당 AMI에 연결하십시오. 앱 구성과 내구성 데이터는 인스턴스 이미지와 분리하십시오. 교체 인스턴스는 잊혀진 로컬 편집을 물려받지 않고 올바른 환경 설정을 찾아야 합니다. 이전 정상 시작 템플릿과 AMI가 있으면 해당 릴리스를 재구성할 수 있습니다. DB 스키마 변경은 앱 인스턴스 교체로 되돌아가지 않으므로 별도의 롤백 계획이 필요합니다.

네트워크, 로드 밸런서, 그룹 및 경보를 CloudFormation에 넣어 선언 스택과 변경 요청을 비교하십시오. 업데이트 실행 전 change set으로 추가, 수정, 삭제 또는 교체가 필요한 리소스를 확인하십시오. DB나 네트워크 구성 요소 교체는 다운타임과 데이터 처리 점검이 따로 필요합니다. change set은 변경을 미리 볼 뿐이므로 실행 중 스택 이벤트와 앱 상태를 확인하십시오.

드리프트 감지(drift detection)로 예상 값과 다른 지원 리소스 속성을 식별하십시오. 중요한 속성을 명시적으로 설정하고 리소스 범위를 확인하십시오. `NOT_CHECKED` 상태는 해당 리소스의 현재 구성을 확인하지 못했다는 뜻입니다. OS 패키지는 별도 계층이므로 실제 버전이나 매니페스트를 승인 이미지와 비교하십시오. 긴급 수동 수정 후에는 원본 정의를 업데이트해 교체 이미지를 빌드하십시오.

## 교체의 중지 조건을 설정하십시오

EC2 Auto Scaling instance refresh는 인스턴스를 순차적으로 교체합니다. 원하는 구성으로 새 시작 템플릿 버전을 지정할 수 있습니다. 최소 및 최대 정상 비율이 교체 중 유지하거나 추가하는 용량을 결정합니다. 인스턴스 웜업은 계속 진행하기 전에 새 대상이 안정화될 시간을 줍니다. 등록, 시작 및 캐시 로딩 시간 관측치로 설정하십시오. 의미 있는 CloudWatch 경보를 연결하고 최신 데이터가 들어오는지 확인하십시오. 자동 롤백에는 호환 가능한 원하는 구성과 지원 시작 템플릿 버전이 필요합니다. [instance refresh 절차](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html)에서 설정과 전제 조건을 확인하십시오.

예를 들어 대상이 10개이고 웜 상태 9개로 피크를 감당할 수 있다면 최소 정상 비율 90은 10개 중 9개를 뜻합니다. 변경 중 별도 인스턴스가 실패하면 피크 여유 용량이 없습니다. 저위험 창을 계획하거나 여유 용량을 먼저 확보하십시오. 최대 정상 비율에 따른 추가 실행과 서브넷 여유 IP도 확인하고 소수 인스턴스에서 대표 결제 요청을 비교한 뒤 진행하십시오.

ALB 대상 상태와 비즈니스 경보를 분리하십시오. 대상 상태는 특정 대상이 새 요청을 받을지 결정합니다. 결제 카나리아는 외부 클라이언트가 로그인, 학습 항목 추가 및 주문 기록을 완료할 수 있는지 결정합니다. 상태 경로는 성공인데 결제가 실패한다면 스모크 테스트가 다루지 않는 종속성 문제입니다. 전용 테스트 자격 증명과 샌드박스 데이터를 사용하십시오.

## 대기 리전의 적용된 할당량을 읽으십시오

[AWS CLI Service Quotas 예제](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html)는 EC2 Standard On-Demand 할당량 코드에 `get-service-quota`를 사용합니다. 복구 계정과 복구 리전(학습은 아일랜드)에서 이 읽기 전용 버전을 실행하십시오. 다른 인스턴스 범주나 구매 옵션이면 먼저 해당 할당량 코드를 찾으십시오.

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

아래 예시는 샌드박스 투영 결과입니다. 할당량은 vCPU 단위이며 `Value`는 적용된 할당량, 현재 사용량은 별도 측정값입니다.

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

기존 인스턴스가 40 vCPU를 사용하고 이 범주에서 4 vCPU 인스턴스 8대(32 vCPU)가 더 필요하다고 가정하십시오. 남은 할당량은 24이므로 8 vCPU가 부족합니다. 새로 고침 급증이나 두 번째 워크로드 여유를 포함해 기록하십시오. 승인된 할당량 상향이 허용 사용량을 늘립니다. 특정 AZ의 보장 EC2 용량이 필요하면 용량 예약을 평가하고 서브넷 여유 IP, 로드 밸런서 할당량 및 종속성 용량도 확인하십시오.

연습 직전에 같은 계정과 리전에서 할당량 확인을 반복하십시오. 기본 환경에는 새 복구 환경에 없는 과거 상향 이력이 쌓여 있을 수 있습니다. 릴리스 중 구·신 대상이 함께 실행되면 둘 다 피크 계산에 포함하십시오. 계획된 할당량 변경 요청 ID는 적용 값을 확인할 때까지 열어 두십시오.

## 경보에서 종속성까지 추적하십시오

* Amazon CloudWatch 지표와 경보로 결제 오류 증가, 지연 시간 상승 또는 성공 트랜잭션 누락을 감지하십시오. 운영 서비스와 리전을 구분하는 차원을 포함하십시오.
* CloudWatch Logs Insights와 분산 추적으로 지연 작업을 찾으십시오. 새 계측은 OpenTelemetry로 AWS X-Ray에 추적을 보낼 수 있습니다. X-Ray SDK와 데몬은 2026년 2월 유지보수 모드에 진입했으므로 새 계측에는 AWS가 안내하는 마이그레이션 경로를 사용하십시오.
* AWS CloudTrail API 활동과 CloudFormation 스택 이벤트로 경보 시점 근처 변경을 식별하고 AWS Health 이벤트로 서비스 이벤트나 예정된 변경을 확인하십시오.
* 정상 트래픽 중 할당량 스로틀링에는 지터 포함 백오프를 적용하고 재시도 시간을 비즈니스 기한 내로 제한하십시오. 비동기 처리가 가능하면 큐를 통해 독립 워커 요청을 분산하십시오.

단일 활성 서버만 허용하는 레거시 앱도 크기 1 Auto Scaling 그룹으로 알려진 이미지에서 교체 시작할 수 있습니다. 지원되는 EC2 인스턴스는 기반 하드웨어 장애용 자동 복구도 사용할 수 있습니다. AWS는 간소화된 자동 복구와 CloudWatch 작업 복구를 구분합니다. 둘 다 인스턴스 수준 장애용이므로 AZ 손실 시에는 다른 곳의 용량과 데이터가 필요합니다. 훈련 중 경보 시간, 교체 시간 및 첫 성공 결제를 따로 측정하십시오.

릴리스 기록에 이미지 ID, 시작 템플릿 버전, 타임스탬프 및 합성 주문 ID를 보관하고 그 기록으로 롤백을 테스트하십시오.

:::exam-lens 각 도구를 생성하는 증적에 연결하십시오
계획된 CloudFormation 변경 검사에는 change set, 지원 배포 속성 비교에는 drift detection, 앱 노드 교체에는 재현 가능 이미지를 사용하십시오. 복구 연습 전에 대상 리전의 적용 할당량과 실제 사용량을 확인하십시오. 복구 입증에는 고객 워크플로 지표를, 타이밍 설명에는 추적이나 이벤트 증적을 사용하십시오.
:::
