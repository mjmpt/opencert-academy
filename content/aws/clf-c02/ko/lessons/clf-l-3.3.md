---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: ko
title: "AWS compute: EC2, container, Lambda, Auto Scaling"
summary: "compute 선택, target health, timeout과 workload fit을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 미디어 플랫폼의 컴퓨팅 환경을 개편하다
점심에 traffic이 급증하는 web tier, 2시간 영상 transcode, 하루 수백 회 이미지 resize를 적절한 EC2/Auto Scaling/Lambda/Batch workload로 분리합니다.
:::

한 미디어 회사는 오래된 서버에서 세 가지 워크로드를 운영합니다. 웹 프런트엔드는 점심시간마다 트래픽이 세 배로 늘고, 밤에는 거의 없어집니다. 야간 동영상 트랜스코딩 작업은 약 두 시간 동안 강력한 CPU가 필요합니다. 편집자가 업로드하는 이미지마다 크기를 조정하는 작은 코드는 하루에 수백 번 실행됩니다. 서버를 교체할 때가 되었고, 아키텍트에게는 이런 티켓이 있습니다. "각 워크로드에 맞는 AWS 컴퓨팅 옵션을 고르고, 웹 프런트엔드는 서버 하나가 고장 나도 누군가 호출받지 않고 계속 동작하게 하십시오."

## Elastic Load Balancing, EC2 Auto Scaling, Lambda 연결

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Application Load Balancer, EC2 Auto Scaling, event-driven Lambda 조합",
  "caption": "구성 예시입니다. ALB가 web target을 확인하고 Auto Scaling group이 capacity를 유지하며 S3 upload가 Lambda Event Function을 호출합니다.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "alb",
      "role": "Layer 7 HTTP/HTTPS",
      "label": "Application Load Balancer"
    },
    {
      "id": "asg",
      "role": "최소 2 / 최대 10",
      "label": "EC2 Auto Scaling (Multi-AZ)"
    },
    {
      "id": "s3",
      "role": "Event Trigger",
      "label": "S3 Upload Bucket"
    },
    {
      "id": "lam",
      "role": "On-demand Event Function",
      "label": "AWS Lambda Resize"
    }
  ],
  "edges": [
    {
      "from": "alb",
      "to": "asg",
      "label": "registered targets"
    },
    {
      "from": "asg",
      "to": "s3",
      "label": "editor uploads image"
    },
    {
      "from": "s3",
      "to": "lam",
      "label": "event invocation"
    }
  ],
  "steps": [
    {
      "label": "1. 정상 target에 HTTP traffic 분산 (Elastic Load Balancing)",
      "note": "Application Load Balancer는 host 또는 path 기준으로 HTTP request를 route하며 보통 정상 target으로 전달합니다. 활성화된 모든 zone에서 target group의 모든 target이 health check에 실패하면 load balancer가 fail-open 상태로 해당 target에 전달할 수 있습니다.",
      "activeNodes": [
        "alb"
      ],
      "states": {
        "alb": "health check 수행 중"
      },
      "badge": "ELB는 traffic을 분산하고 Auto Scaling은 instance 수를 조정"
    },
    {
      "label": "2. 점심 peak에 scale out하고 장애 instance 교체 (EC2 Auto Scaling)",
      "note": "group은 template을 이용해 두 Availability Zone에 instance를 시작합니다. 이 예에서는 최소 2대, 최대 10대이며 CPU target 50%는 별도로 구성됩니다. group health check가 비정상 instance 교체를 시작할 수 있습니다.",
      "activeNodes": [
        "alb",
        "asg"
      ],
      "activeEdge": "alb->asg",
      "states": {
        "asg": "instance 2 -> 8 -> 2"
      },
      "badge": "교체된 instance가 정상 상태가 되는지 확인"
    },
    {
      "label": "3. S3 upload 뒤 이미지 크기 조정 (AWS Lambda)",
      "note": "upload 알림이 설정된 on-demand Lambda Event Function을 호출합니다. 최대 timeout은 30분입니다. 이 구성은 요청 및 compute 사용량에 따라 과금되며 이미지 작업은 최대 시간보다 훨씬 짧습니다.",
      "activeNodes": [
        "s3",
        "lam"
      ],
      "activeEdge": "s3->lam",
      "states": {
        "lam": "request 수와 실행 시간에 따라 과금"
      },
      "badge": "2시간 transcode는 별도 batch job으로 실행"
    }
  ]
}
```

## 알아야 할 핵심 내용

### Amazon EC2

**Amazon Elastic Compute Cloud(Amazon EC2)**는 **인스턴스**라고 부르는 가상 서버를 제공합니다. 운영 체제가 담긴 **Amazon Machine Image(AMI)**, CPU와 메모리를 정하는 **인스턴스 유형**, 스토리지, 네트워크, 보안 그룹을 선택합니다. 운영 체제와 그 위의 모든 것은 직접 관리합니다. EC2는 완전한 제어가 필요하거나, 특정 OS가 필요하거나, 서버를 전제로 한 소프트웨어를 실행해야 하는 워크로드에 적합합니다.

### 인스턴스 패밀리

인스턴스 유형은 잘하는 분야에 따라 패밀리로 묶입니다.

| 패밀리 | 강점 | 일반적인 워크로드 |
|---|---|---|
| **범용** | CPU, 메모리, 네트워크의 균형 | 웹 서버, 소규모 데이터베이스, 개발 환경 |
| **컴퓨팅 최적화** | 높은 CPU 성능 | 배치 처리, 동영상 인코딩, 게임 서버, 과학 모델링 |
| **메모리 최적화** | 메모리에 올려 두는 대용량 데이터 세트 | 인메모리 데이터베이스, 실시간 빅데이터 분석 |
| **스토리지 최적화** | 높고 빠른 로컬 디스크 I/O | 데이터 웨어하우스, 로그 처리, 대규모 트랜잭션 데이터베이스 |
| **가속 컴퓨팅** | GPU 또는 기타 하드웨어 가속기 | 머신 러닝, 그래픽 렌더링, 동영상 처리 |

트랜스코딩 작업에는 컴퓨팅 최적화 인스턴스가 맞습니다. 웹 프런트엔드에는 범용 인스턴스가 맞습니다.

### 컨테이너

컨테이너는 애플리케이션을 라이브러리와 함께 묶어서 어디에서나 같은 방식으로 실행되게 합니다. AWS가 제공하는 옵션은 다음과 같습니다.

- **Amazon Elastic Container Service(Amazon ECS)**: AWS가 직접 제공하는 컨테이너 오케스트레이션 서비스입니다.
- **Amazon Elastic Kubernetes Service(Amazon EKS)**: 관리형 Kubernetes입니다. 이미 Kubernetes를 쓰고 있거나 그 생태계를 원하는 팀에 적합합니다.
- **AWS Fargate**: ECS와 EKS에서 컨테이너를 위한 서버리스 컴퓨팅 엔진입니다. 작업마다 CPU와 메모리를 정의하고, 그 아래의 EC2 인스턴스는 관리하지 않습니다.
- **Amazon Elastic Container Registry(Amazon ECR)**: 컨테이너 이미지를 저장합니다.

ECS나 EKS에서는 직접 관리하는 EC2 인스턴스에서 컨테이너를 실행하거나, AWS가 서버를 관리하는 Fargate에서 실행할 수 있습니다.

### 서버리스 컴퓨팅: AWS Lambda

**AWS Lambda**는 서버를 프로비저닝하거나 관리하지 않고 코드를 실행합니다. 함수는 S3에 파일이 업로드되거나, API가 호출되거나, 일정이 도래하는 것 같은 이벤트가 발생할 때 시작됩니다. Lambda는 복사본을 병렬로 더 많이 실행하여 확장하며, 요청 수와 사용한 컴퓨팅 시간에 따라 비용을 냅니다. 온디맨드 Lambda Event Functions는 호출당 최대 30분 동안 실행할 수 있습니다. Lambda Managed Instances의 비동기 호출과 지원되는 event source mapping은 최대 90분입니다. Amazon MQ 및 Amazon DocumentDB 매핑은 이 연장 범위에서 제외되며 동기 호출 한도는 30분입니다. 이미지 크기 조정 코드는 전형적인 Lambda 사례입니다. 하루에 수백 번 실행되며, 이 온디맨드 구성에서는 요청 수와 함수 실행 시간에 따라 요금이 부과됩니다.

### 컴퓨팅 옵션 비교

| 옵션 | 관리하는 대상 | 확장 방식 | 적합한 용도 |
|---|---|---|---|
| **EC2** | OS, 패치, 런타임, 애플리케이션 | Auto Scaling 그룹 | 완전한 제어, 오래 실행되는 서버 |
| **EC2에서의 ECS 또는 EKS** | 인스턴스와 컨테이너 | 클러스터와 서비스 확장 | 호스트를 제어하면서 쓰는 컨테이너 |
| **Fargate** | 컨테이너만 | 작업 단위 | 관리할 서버 없이 쓰는 컨테이너 |
| **Lambda** | 코드만 | 자동, 요청 단위 | 짧고 이벤트 중심인 작업 |

### Amazon EC2 Auto Scaling

**Auto Scaling 그룹**은 정해진 수의 정상 인스턴스를 계속 실행합니다. 최소, 최대, 원하는 용량을 설정합니다. 인스턴스가 상태 확인에 실패하면 그룹이 이를 교체합니다. **조정 정책**은 인스턴스를 추가하거나 제거합니다. 예를 들어 평균 CPU를 50퍼센트 근처로 유지할 수 있습니다. **시작 템플릿**은 그룹이 어떤 AMI, 인스턴스 유형, 보안 그룹을 쓸지 알려 줍니다.

### Elastic Load Balancing

**Elastic Load Balancing(ELB)**은 들어오는 트래픽을 여러 가용 영역에 있는 정상 대상에 분산합니다.

| 로드 밸런서 | 계층 | 용도 |
|---|---|---|
| **Application Load Balancer** | HTTP와 HTTPS(7계층) | 웹 앱, 경로나 호스트 이름 기반 라우팅 |
| **Network Load Balancer** | TCP와 UDP(4계층) | 매우 높은 성능, 고정 IP, HTTP가 아닌 프로토콜 |
| **Gateway Load Balancer** | 어플라이언스로 가는 네트워크 트래픽 | 서드파티 방화벽과 검사 도구 |

Auto Scaling과 ELB는 짝을 이루어 동작합니다. 그룹은 인스턴스를 추가하고 교체하며, 로드 밸런서는 정상인 인스턴스에만 트래픽을 보냅니다.

### 더 단순한 플랫폼 옵션

- **AWS Elastic Beanstalk**: 애플리케이션 코드를 업로드하면 인스턴스, 로드 밸런서, Auto Scaling을 대신 프로비저닝하고 관리합니다. 기반 리소스를 여전히 보고 변경할 수 있습니다.
- **Amazon Lightsail**: 월 고정 요금 묶음으로 제공되는 간단한 가상 서버입니다. 소규모 웹사이트와 단순한 앱에 적합합니다.
- **AWS Batch**: 어떤 규모에서든 배치 컴퓨팅 작업을 실행하고, 그 컴퓨팅을 대신 관리합니다.

## Capacity와 target health를 별도로 확인

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

read-only 조회에서 desired/min/max와 target reason을 구분합니다. `Target.ResponseCodeMismatch`이면 release 전에 health check path와 application response를 확인합니다. 600초 grace period는 이 예의 값이지 일반 권장값이 아닙니다. CPU target policy는 별도 구성입니다.

## 실무 작동 방식

아키텍트는 컴퓨팅 계획을 작성합니다.

```text
워크로드            선택                                  이유
웹 프런트엔드      Auto Scaling 그룹의 EC2 범용 인스턴스,  점심시간 피크, 인스턴스나
                    최소 2, 최대 10, Application Load      AZ 장애에도 버텨야 함
                    Balancer 뒤에 배치
동영상 트랜스코딩  EC2 컴퓨팅 최적화 인스턴스,            매일 밤 두 시간 동안
                    일정에 따라 시작, 작업 후 종료          고성능 CPU 필요
이미지 크기 조정    S3 업로드로 트리거되는 AWS Lambda     짧고 이벤트 중심, 하루 대부분 유휴 상태
```

### 웹 계층 구성하기

1. 웹 AMI, 범용 인스턴스 유형, 웹 보안 그룹으로 시작 템플릿을 만듭니다.
2. 두 개의 가용 영역에 걸쳐 Auto Scaling 그룹을 만들고, 최소 2, 원하는 수 2, 최대 10으로 설정합니다.
3. 대상 추적 정책을 추가하여 평균 CPU를 50퍼센트로 유지합니다.
4. 퍼블릭 서브넷에 Application Load Balancer를 만들고, 그룹의 대상 그룹을 연결합니다.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

점심시간에는 CPU가 올라가고, 정책이 인스턴스를 추가합니다. 새 인스턴스가 상태 확인을 통과하면 로드 밸런서가 그 인스턴스로 트래픽을 보내기 시작합니다. 밤에는 그룹이 다시 두 대로 줄어듭니다. 인스턴스가 고장 나면 그룹이 이를 교체하며, 아무도 호출받지 않습니다.

### 이미지 함수

Lambda 함수는 S3 이벤트 알림으로 업로드 버킷과 연결됩니다. 업로드 한 건마다 함수가 한 번 실행됩니다. 패치할 서버가 없고, 월 비용은 짧은 호출 수백 건 정도입니다.

## 흔한 실수

- **짧고 이벤트 중심인 코드를 항상 켜져 있는 EC2 인스턴스에서 실행하는 것.** AWS가 Lambda 서버를 관리합니다. Provisioned Concurrency를 활성화하면 별도 요금이 발생합니다.
- **두 시간짜리 비디오 트랜스코딩을 한 번의 호출로 처리하는 것.** EC2, Fargate, AWS Batch를 사용하거나 작업을 나누십시오.
- **Auto Scaling과 로드 밸런싱을 혼동하는 것.** Auto Scaling은 인스턴스 수를 바꾸고, ELB는 그 인스턴스들에 트래픽을 나눕니다.
- **Fargate를 별도의 컨테이너 오케스트레이터로 생각하는 것.** Fargate는 ECS와 EKS를 위한 서버리스 컴퓨팅 엔진입니다.
- **모든 인스턴스를 하나의 가용 영역에 두는 것.** 고가용성을 위해 Auto Scaling 그룹은 최소 두 개의 AZ에 걸쳐 배치하십시오.

## 시험 핵심 포인트

- 워크로드를 EC2 인스턴스 패밀리와 맞춥니다.
- 설명된 요구 사항에 따라 EC2, ECS나 EKS의 컨테이너, Fargate, Lambda 중에서 고릅니다.
- Auto Scaling 그룹이 탄력성을 제공하고 실패한 인스턴스를 교체하는 방식을 설명합니다.
- Elastic Load Balancing이 하는 일을 설명하고, Application Load Balancer와 Network Load Balancer를 언제 쓰는지 설명합니다.
- Elastic Beanstalk과 Lightsail이 애플리케이션을 더 단순하게 실행하는 방법이라는 점을 알아봅니다.

## 요약

- EC2는 범용, 컴퓨팅, 메모리, 스토리지, 가속 패밀리로 묶인 가상 서버를 제공합니다.
- ECS와 EKS는 컨테이너를 실행하고, Fargate는 관리할 서버 없이 컨테이너를 실행합니다.
- Lambda는 이벤트 기반 코드를 실행합니다. 사용하는 호출 유형의 최대 실행 시간을 확인하십시오.
- Auto Scaling은 인스턴스 수를 조정하고 복구하며, ELB는 정상 대상에 트래픽을 분산합니다.
- Elastic Beanstalk과 Lightsail은 전체 제어가 필요 없을 때 앱 실행을 단순하게 해 줍니다.

:::predict 확인 전 예측: EC2 host를 provision/patch/right-size하지 않고 Amazon ECS microservice를 실행하려면 어떤 compute engine을 선택하나요?
**AWS Fargate**입니다. ECS/EKS가 orchestration을 하고 Fargate가 serverless container compute를 제공합니다.
:::
:::warning compute 선택 함정
- 2시간 transcode는 일반 Lambda 최대 30분을 초과합니다. Managed Instances 비동기 예외도 최대 90분이며 모든 mapping에 적용되지는 않습니다.
- Auto Scaling은 instance count를 바꾸고 ELB는 traffic을 분산합니다.
- Fargate는 orchestrator가 아닙니다.
:::
:::exam-lens CLF-C02 objective clf-3.3
EC2 family, ECS/EKS/Fargate/ECR/Lambda, load balancer 및 AWS Batch 역할을 구분합니다.
:::
