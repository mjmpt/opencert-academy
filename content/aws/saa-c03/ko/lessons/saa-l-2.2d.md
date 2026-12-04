---
id: saa-l-2.2d
exam: saa-c03
lang: ko
title: "불변 인프라, 자동화, 할당량 및 안정성을 위한 모니터링"
summary: "코드와 자동화로 인프라 일관성을 유지하고, 서비스 할당량을 관리하며, 레거시 애플리케이션을 포함해 장애를 조기에 감지할 수 있도록 모니터링 및 추적을 활용합니다."
---

## 시나리오

한 소프트웨어 회사의 프로덕션 플릿에서 구성 드리프트(configuration drift)가 발생했습니다. 엔지니어들이 수동으로 패치를 적용하면서 세 대의 서버가 서로 조금씩 다른 라이브러리 버전을 실행하게 되었습니다. 지난주 배포 실패로 애플리케이션이 중단되었고 롤백에는 2시간이 걸렸으며, 모니터링 경보는 고객이 전화를 건 뒤에야 울렸습니다. 모의 훈련에서는 대기 리전의 해당 인스턴스 패밀리 계정 할당량이 5개뿐이어서 인스턴스를 시작할 수 없었습니다. 여러분은 플랫폼을 반복 가능하고 관찰 가능하며 비상시 확장 가능한 상태로 만들어야 합니다.

## 알아야 할 핵심 내용

### 불변 인프라

**가변(mutable)** 인프라에서는 패치, 편집, 재시작 등 실행 중인 서버를 제자리에서 변경합니다. 시간이 지나면 구성이 달라져 고유한 "스노우플레이크(snowflake)" 서버가 됩니다. **불변(immutable)** 인프라에서는 실행 중인 서버를 절대 수정하지 않습니다. 대신 새 이미지를 빌드하고, 그 이미지로 새 인스턴스를 시작한 뒤, 이전 인스턴스를 삭제합니다. 장점은 동일한 환경 보장, 손쉬운 롤백(이전 이미지 유지), 구성 드리프트 방지, 검증된 아티팩트 사용입니다. AWS에서는 EC2 Image Builder로 빌드한 골든 AMI, ECR의 컨테이너 이미지, 그리고 Auto Scaling 그룹이 참조하는 시작 템플릿을 의미합니다. 새 버전은 ASG **인스턴스 새로 고침(instance refresh)**, 블루/그린 배포(CodeDeploy, Elastic Beanstalk, ECS), 또는 가중치 기반 DNS 및 카나리아 릴리스로 배포합니다. 롤백은 이전 이미지로 되돌리는 것을 의미합니다.

### 코드형 인프라와 자동화

**AWS CloudFormation**은 JSON 또는 YAML 템플릿을 사용해 **스택(stack)**을 생성, 업데이트 및 삭제합니다. 종속성을 처리하고, 변경 세트(change sets)로 업데이트를 미리 볼 수 있으며, 실패 시 롤백과 수동 변경을 찾는 **드리프트 감지(drift detection)**를 지원합니다. **StackSets**는 여러 계정과 리전에 걸쳐 스택을 배포합니다. AWS CDK는 프로그래밍 언어로부터 템플릿을 생성합니다. 기타 자동화 도구로는 AWS Systems Manager(Automation 런북, Patch Manager, State Manager, Session Manager), AWS Config 자동 교정, Auto Scaling 자가 치유가 있습니다. 인프라 구축과 복구를 자동화하면 무결성이 보장됩니다. 기본 리전과 재해 복구 리전의 환경이 동일한 템플릿에서 생성되므로 서로 일치합니다.

### 서비스 할당량과 스로틀링

모든 AWS 서비스에는 계정 및 리전별 **할당량(quotas, 이전의 limits)**이 있으며, 일부는 조정 가능하고 일부는 고정되어 있습니다. 예로는 인스턴스 패밀리 그룹별 EC2 vCPU 할당량, 리전당 VPC 수, 탄력적 IP, Lambda 동시성 등이 있습니다. **Service Quotas**에서 할당량을 확인하고 증가를 요청하며 사용량에 대한 CloudWatch 경보를 설정할 수 있습니다. 서비스는 또한 API 호출과 요청을 **스로틀링(throttle)**하여 HTTP 429 또는 `ThrottlingException`과 같은 오류를 반환합니다. 안정적인 설계에서는 특히 재해 시에만 확장할 것으로 예상되는 대기 리전의 할당량을 미리 요청하고, 지수 백오프(exponential backoff)와 지터(jitter)를 적용한 재시도를 사용하며, 버스트를 완화하기 위해 큐나 캐싱을 활용합니다. AWS SDK는 백오프를 적용해 자동으로 재시도합니다.

### 모니터링과 워크로드 가시성

안정성을 확보하려면 측정과 경보가 필요합니다.

- **Amazon CloudWatch**: 지표, 로그, 이벤트를 수집하고 **경보(alarms)**를 발생시킵니다. 복합 경보(composite alarms)로 노이즈를 줄이고, 운영 보기를 위한 대시보드, 쿼리를 위한 Logs Insights, 로그 패턴을 지표로 변환하는 지표 필터를 사용하십시오. Synthetics **카나리아(canaries)**는 엔드포인트에 대해 스크립트화된 검사를 실행하며, RUM과 Application Signals는 실제 사용자 및 서비스 수준 보기를 추가합니다.
- **AWS X-Ray**: 여러 서비스에 걸친 요청을 추적하여 서비스 맵, 세그먼트별 지연 시간 및 오류를 보여줍니다. 어떤 하위 호출이 느린지 찾아냅니다. OpenTelemetry 기반 추적도 지원됩니다.
- **AWS CloudTrail**: API 활동을 기록합니다. **AWS Config**: 구성을 추적합니다.
- **AWS Health** 및 Health Dashboard: 예약된 유지 관리 등 리소스에 영향을 미치는 이벤트를 표시합니다. Trusted Advisor는 서비스 할당량 및 내결함성 권장 사항을 포함한 검사를 제공합니다.
- **비즈니스 목표 기반 지표**: CPU뿐만 아니라 주문 성공률, p99 지연 시간, 큐 대기 시간 또는 오류 예산 소진율(error budget burn) 등 비즈니스가 중요하게 여기는 지표를 선택하십시오.

### 레거시 애플리케이션의 안정성 향상

애플리케이션 코드를 수정할 수 없을 때는 AWS 서비스로 감싸서 보완합니다.

| 문제 | 옵션 |
|---|---|
| 단일 서버 확장이 불가능함 | 크기 1의 Auto Scaling 그룹과 시작 템플릿으로 자가 치유 구성 및 EBS 스냅샷 활용 |
| 고정 IP가 필요함 | 탄력적 IP가 있는 Network Load Balancer 또는 페일오버 시 탄력적 IP 재연결 |
| 공유 파일이 필요함 | EFS 또는 FSx |
| 페일오버 시 데이터베이스 연결 실패 | RDS Proxy |
| 내장된 고가용성이 없음 | Elastic Disaster Recovery, EC2 자동 복구, 또는 여러 AZ에 걸친 FSx/EC2 기반 Windows Server Failover Clustering |
| 하드코딩된 온프레미스 종속성 | VPN 또는 Direct Connect, Storage Gateway, Route 53 Resolver |

EC2 **자동 복구(auto recovery)**는 장애가 발생한 인스턴스를 동일한 인스턴스 ID, IP 주소 및 연결된 EBS 볼륨을 유지한 채 다른 하드웨어에서 재시작합니다. 이는 시스템 상태 검사에 대한 CloudWatch 경보 작업으로 구성합니다.

## 실무 작동 방식

플랫폼을 반복 가능하고 관찰 가능하게 만드는 절차는 다음과 같습니다.

1. Git에 저장된 CloudFormation 템플릿에 VPC, ASG, ALB 및 경보를 정의합니다. 파이프라인에서 변경 세트를 통해 변경 사항을 검토합니다.
2. EC2 Image Builder로 매주 골든 AMI를 빌드합니다. 시작 템플릿 버전을 업데이트한 다음 최소 정상 비율 90%로 ASG 인스턴스 새로 고침을 시작합니다.
3. 애플리케이션에 CodeDeploy 블루/그린 배포를 사용합니다. 새 환경이 상태 검사에 실패하면 트래픽이 전환되지 않습니다.
4. 드리프트 감지와 ASG 외부에서 시작된 인스턴스를 표시하는 Config 규칙을 켭니다.
5. 대기 리전에서 필요한 vCPU 패밀리의 할당량 증가를 요청하고, 사용률 80%에 도달하면 울리는 Service Quotas 경보를 추가합니다.
6. 비즈니스 지표(결제 성공률)와 ALB 5xx에 대한 CloudWatch 경보, 그리고 API 계층에 X-Ray 추적을 추가합니다.

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

마지막 명령은 Running On-Demand Standard 인스턴스 할당량을 높입니다(콘솔이나 `list-service-quotas`로 코드를 확인하십시오).

## 흔한 실수

- **서버를 수동으로 패치하는 것.** 구성 드리프트가 발생합니다. 이미지를 구워 서버를 교체하십시오.
- **재해 복구 리전의 할당량을 잊는 것.** 인스턴스를 시작할 수 없는 복구는 복구가 아닙니다.
- **인프라 지표에만 경보를 설정하는 것.** 고객은 오류와 지연 시간을 체감합니다. 이에 대해서도 경보를 설정하십시오.
- **백오프 없는 재시도.** 장애를 증폭시킵니다. 지수 백오프와 지터를 사용하십시오.
- **변경 세트 없이 템플릿을 배포하는 것.** 업데이트로 인해 데이터베이스가 교체될 수 있습니다. 변경 사항을 미리 확인하십시오.
- **마이크로서비스에 추적 기능이 없는 것.** 추적이 없으면 느린 종속성을 찾는 데 몇 시간이 걸립니다.

## 시험 핵심 포인트

- 제자리 변경 대신 불변 배포(새 AMI 또는 이미지, 블루/그린)를 선택하십시오.
- 인프라 일관성을 유지하기 위해 CloudFormation, Systems Manager 및 Config를 사용하십시오.
- 대기 환경을 위한 할당량과 스로틀링 처리를 미리 계획하십시오.
- 가시성을 확보하기 위해 CloudWatch, X-Ray, CloudTrail 및 Health를 선택하고, 비즈니스 요구 사항을 바탕으로 지표를 정의하십시오.
- 크기 1의 Auto Scaling, 자동 복구, EFS, NLB 및 RDS Proxy로 레거시 애플리케이션을 개선하십시오.

## 요약

- 불변 인프라는 서버를 변경하는 대신 교체하여 반복 가능성과 빠른 롤백을 제공합니다.
- CloudFormation과 Systems Manager는 생성, 패치 적용 및 드리프트 감지를 자동화합니다.
- 할당량과 스로틀링은 특히 복구 리전을 위해 사전에 계획해야 합니다.
- CloudWatch 경보, X-Ray 추적 및 AWS Health는 조기 경고를 제공합니다.
- 비즈니스 목표를 기준으로 안정성 지표를 정의하십시오.
- 레거시 애플리케이션은 코드 변경 없이 감싸는 서비스들을 통해 안정성을 얻을 수 있습니다.
