---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ko
title: "AWS 컨테이너: ECS, EKS, Fargate, ECR 및 컨테이너로 애플리케이션 전환"
summary: "AWS 컨테이너 플랫폼을 선택하고 릴리스가 새 서비스 작업을 배치, 시작 및 검증하는 방식을 진단합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 결제 릴리스에서 노드를 안전하게 교체해야 합니다
한 은행이 두 대의 EC2 인스턴스에서 Java 결제 서비스를 운영합니다. 수동 패치 이후 테스트와 운영 환경이 서로 다른 라이브러리 버전을 사용합니다. 다음 릴리스는 종속성을 컨테이너 이미지로 패키징합니다. 운영자는 Amazon ECR에 새 이미지가 있는데도 이전 버전이 여전히 트래픽을 받는 이유를 설명해야 합니다.
:::

## 스케줄링과 컴퓨팅 소유자를 선택하십시오

컨테이너 이미지는 애플리케이션과 런타임 종속성을 패키징합니다. 컨테이너는 호환되는 커널과 CPU 아키텍처에서 실행됩니다. 반복 가능한 빌드로 새 이미지를 게시하십시오. 롤아웃과 롤백이 식별 가능한 아티팩트를 참조하도록 digest 또는 변경 불가능한 릴리스 태그를 사용하십시오. 작업은 여전히 외부 구성, 액세스 권한 및 도달 가능한 데이터 서비스에 의존할 수 있습니다. 같은 이미지를 실행하는 두 작업도 입력이 다르면 다르게 동작할 수 있으므로 릴리스 기록에 이러한 종속성을 포함하십시오.

Amazon ECS는 작업 정의로 컨테이너, 리소스, 네트워크, 권한 및 로깅을 설명합니다. 작업은 정의에서 생성되는 실행 단위입니다. ECS 서비스는 원하는 작업 수와 교체를 관리합니다. ECS 서비스는 로드 밸런서 대상 그룹에 작업을 등록해 교체 중에도 애플리케이션 도달 가능성을 유지할 수 있습니다. ECS 클러스터는 작업과 서비스를 컴퓨팅 구성과 함께 묶습니다.

Amazon EKS는 관리형 Kubernetes 제어 플레인을 제공합니다. 기존 워크로드가 Kubernetes API, 매니페스트 및 도구에 의존하거나 팀이 이미 Kubernetes를 운영할 때 선택하십시오. 컴퓨팅에는 EKS 관리형 노드 그룹, EKS Auto Mode 또는 Fargate 적격 워크로드가 포함될 수 있습니다. EKS Fargate의 파드는 Fargate 프로필과 일치해야 합니다. 애플리케이션이 DaemonSets, 권한 있는 컨테이너 또는 EBS 지원 파드를 요구한다면 EKS Fargate 외의 지원 컴퓨팅 옵션을 선택하십시오.

| 워크숍 요구 사항 | 선택 | 팀이 계속 소유하는 부분 |
|---|---|---|
| 호스트 관리 없이 AWS 통합 서비스 실행 | Fargate 기반 ECS | 작업 정의, 리소스, 네트워크 경로 및 서비스 동작 |
| 노드 수준 워크로드에 기존 Kubernetes 매니페스트 사용 | 호환 노드 컴퓨팅 기반 EKS | Kubernetes 워크로드 매니페스트 및 서비스 구성 |
| ECS 플릿에서 EC2 인스턴스 선택 제어 | EC2 용량 기반 ECS | 작업 정의 외에 EC2 용량과 수명 주기 |
| 버전이 지정된 컨테이너 이미지 저장 및 배포 | Amazon ECR | 이미지 빌드, 리포지토리 동작 및 릴리스 참조 |

## 풀(pull)과 애플리케이션용 액세스를 계획하십시오

Amazon ECR은 이미지를 저장합니다. ECS 작업 실행 역할은 에이전트가 프라이빗 ECR 리포지토리에서 이미지를 가져오거나 컨테이너 로그를 기록하는 작업을 수행할 수 있게 합니다. 작업 역할은 컨테이너 내부에서 실행되는 애플리케이션에 권한을 부여합니다. 예를 들어 결제 작업은 릴리스 이미지를 가져올 실행 역할과 애플리케이션 구성을 읽을 별도 작업 역할을 가질 수 있습니다. 정책을 수정하기 전에 실패한 작업을 어떤 자격 증명이 수행하는지 확인하십시오.

Fargate 작업은 탄력적 네트워크 인터페이스를 사용하는 작업 수준 네트워킹을 씁니다. 프라이빗 서브넷의 작업에는 호출하는 서비스로 가는 경로가 필요합니다. 적절한 VPC 엔드포인트나 NAT 이그레스 조합이 이미지 풀, 로그 및 기타 종속성을 지원할 수 있습니다. 이미지 풀에 실패하면 작업이 레지스트리와 필요한 레이어 스토리지 엔드포인트를 확인 및 도달할 수 있는지 점검한 뒤 실행 역할의 풀 권한을 확인하십시오. 작업은 시작하지만 DynamoDB 항목을 읽지 못한다면 실행 중인 애플리케이션이 쓰는 작업 역할과 네트워크 경로를 조사하십시오.

첫 운영 작업을 교체하기 전에 상태를 외부화하십시오. 은행 사례에서 한 작업이 결제를 시작하고 다른 작업이 다음 HTTP 요청을 처리할 수 있습니다. 트랜잭션 ID와 현재 상태는 내구성 있는 서비스에 두어야 합니다. 연속성이 필요하면 사용자 세션을 중앙에 저장하고 업로드 파일은 공유 스토리지 서비스에 두십시오. 컨테이너 전환 초기에는 Java 애플리케이션을 단일 서비스로 둘 수 있습니다. 릴리스 소유권, 확장 및 데이터 경계가 타당해질 때 분리하십시오.

## 교체하기 전에 ECS 서비스를 점검하십시오

[AWS CLI ECS 가이드](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html)는 단일 서비스에 대한 `describe-services`를 보여 줍니다. 이 읽기 전용 조정 예제는 지정된 학습 클러스터와 결제 서비스를 선택합니다. 실제 샌드박스 이름으로 교체하십시오. 쿼리는 활성 작업 정의, 배포 및 최신 서비스 이벤트를 출력합니다.

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

이 시뮬레이션에서 이전 리비전은 여전히 두 작업을 실행합니다. 새 기본 배포는 아직 대상 작업을 시작하지 못했습니다. 응답에 새 리비전이 보인다는 것은 ECS가 업데이트를 수락했다는 뜻이지, 새 컨테이너가 결제를 처리할 수 있다는 뜻은 아닙니다.

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

이 예제는 투영된 상태 자체만으로는 원인을 알 수 없음을 강조하기 위해 이벤트를 생략했습니다. 서비스 이벤트, 중지된 작업 사유 및 애플리케이션 로그를 순서대로 확인하십시오. 이미지를 가져올 수 없는 경우와 컨테이너가 시작된 뒤 대상 그룹 상태 검사에 실패하는 경우는 다른 수정이 필요합니다. 추가 작업을 배치하지 못하는 경우 사용 가능한 주소나 컴퓨팅 용량 부족을 뜻할 수 있습니다. 같은 시간대의 새 작업 대상 그룹 결과와 컨테이너 로그를 비교하고 리비전 및 작업 ID를 인시던트 기록에 남기십시오.

임시 작업 정의 두 개로 연습을 확장해 보십시오. 하나는 학습 리포지토리에서 의도적으로 제외한 릴리스 태그를 이미지 참조로 지정합니다. 다른 하나는 올바르게 게시됐지만 구성된 상태 검사와 다른 포트에서 수신 대기하는 이미지를 사용합니다. 관찰된 실패 단계를 비교하십시오. 첫 번째는 예상 앱 컨테이너를 시작하지 못합니다. 두 번째는 컨테이너는 시작되지만 대상이 정상 상태가 되지 않습니다. 정상 작업 정의로 되돌리고 의도한 정상 작업 수에 도달하는지 확인하십시오. 이 리허설은 다음 실패가 이미지 전달 경로인지 요청 경로인지 구분하는 데 도움이 됩니다.

## 결제 클라이언트에서 롤아웃을 검증하십시오

ECS 롤링 업데이트에서 배포 회로 차단기(deployment circuit breaker)는 안정화되지 못하는 배포를 감지할 수 있습니다. 자동 롤백이 활성화되어 있고 이전에 완료된 배포가 있으면 ECS가 이를 복원할 수 있습니다. 팀은 여전히 클라이언트 측 결과를 확인해야 합니다. 새 작업이 가벼운 상태 검사는 통과해도 호환되지 않는 데이터베이스 스키마를 쓸 수 있습니다. 변경을 진행하기 전에 학습 환경에서 합성 결제를 실행하십시오. 트랜잭션 ID를 보존하고 요청이 새 리비전으로 전환된 뒤 저장된 트랜잭션을 읽을 수 있는지 확인하십시오. 롤백 버전에서도 반복하십시오.

이전 이미지를 실행하는 작업이 두 개이고 업데이트 중 작업 하나를 더 수용할 수 있다고 가정하십시오. 세 번째 작업은 관련 검사를 통과하면 요청을 받을 수 있습니다. 그러면 서비스가 계획 용량을 유지하면서 이전 작업 하나를 제거할 수 있습니다. 새 리비전이 상태 검사에 실패하면 정상인 이전 대상이 계속 가용한지 확인하고 서비스 이벤트로 실패 단계를 식별하십시오. 크기 조정 정책이 의미 있는 요청 지표로 수요를 측정하고 롤아웃과 롤백 모두에 충분한 용량을 남기도록 하십시오.

이미지 digest와 작업 정의 리비전을 함께 기록하고, 롤백 후 등록된 대상 버전을 확인해 클라이언트가 실제로 도달한 아티팩트를 검증하십시오.

:::exam-lens 레지스트리, 오케스트레이터 및 용량을 구분하십시오
ECR은 이미지를 보관하고, ECS 또는 EKS는 워크로드를 스케줄링하며, Fargate 또는 노드 용량이 실행합니다. 애플리케이션 인터페이스와 운영 요구를 지원하는 조합을 선택하십시오. 풀, 배치, 컨테이너 시작, 로드 밸런서 상태 또는 실패한 비즈니스 요청이라는 관찰 경계로 릴리스를 진단하십시오.
:::
