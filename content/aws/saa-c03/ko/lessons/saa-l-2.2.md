---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ko
title: "고가용성 기초: 리전, 가용 영역, Route 53 및 단일 장애점 제거"
summary: "다중 AZ, 로드 밸런싱, 상태 검사 및 Route 53 라우팅으로 구성 요소와 가용 영역 장애를 견디는 아키텍처를 설계합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 청구 포털이 유일한 가용 영역을 잃었습니다
한 보험사가 단일 EC2 인스턴스에서 포털과 MySQL 데이터베이스를 실행합니다. 전원 사고로 포털이 5시간 동안 중단되었습니다. 변경 티켓은 단일 가용 영역에 장애가 나도 고객이 계속 청구를 제출하도록 요구합니다. 비즈니스 목표는 연간 가용성 99.95%입니다. 손해사정사도 장애 전후에 제출된 청구가 기록되었는지 명확히 알 수 있어야 합니다.
:::

## 브라우저에서 내구성 스토리지까지 청구를 추적하십시오

리전에는 여러 가용 영역(AZ)이 있습니다. EC2 인스턴스와 단일 AZ EBS 볼륨은 각각 하나의 AZ에 있습니다. 서브넷은 하나의 AZ에 속하므로 같은 AZ의 두 서브넷을 고르면 동일 장애 경계 안의 두 네트워크 대역일 뿐입니다. Application Load Balancer(ALB)와 EC2 Auto Scaling 그룹은 서로 다른 AZ의 서브넷을 포함할 수 있습니다. 데이터 경로에서는 RDS Multi-AZ DB 인스턴스 배포가 다른 AZ에 대기 인스턴스를 제공합니다. 현재 인스턴스 주소를 저장하지 말고 데이터베이스 엔드포인트를 사용하십시오. 업로드는 AZ 전반에 중복 저장하는 적절한 S3 스토리지 클래스에 보관하십시오. 블록 스토리지에 의존하는 자체 관리 서비스는 지원 구성에서 EBS Multi-AZ 볼륨도 활용할 수 있습니다. 컴퓨팅 및 앱 복구는 볼륨 장애 조치와 별도로 계획하십시오.

포털은 문서 업로드와 해당 데이터베이스 레코드를 포함해 청구 단위로 살아남아야 합니다. 데이터베이스 커밋 후 HTTP 응답을 잃은 고객은 다시 시도할 수 있습니다. 클라이언트 생성 제출 ID를 사용하면 중복 청구를 열지 않고 첫 시도를 조회할 수 있습니다. 세션 상태도 대상 변경을 견뎌야 합니다. 브라우저가 어떤 인스턴스에든 재연결할 수 있도록 공유 스토어에서 기존 세션을 찾거나 클라이언트 요청으로 검증하십시오.

명확한 브라우저-데이터베이스 경로 밖의 종속성을 찾으십시오. 예를 들어 외부 주소 확인 서비스 호출입니다. 영역별 퍼블릭 NAT gateway를 쓴다면 각 AZ에 자체 게이트웨이와 로컬 라우팅을 두십시오. 대신 Regional NAT gateway가 맞다면 단일 리전 게이트웨이 ID로 AZ 간 이그레스를 제공할 수 있습니다. 자동 모드에서는 워크로드가 있는 AZ로 확장됩니다. [VPC 사용자 가이드](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html)가 두 모드와 라우팅 구조를 설명합니다. 생존 서브넷의 아웃바운드 호출을 테스트하고 다운스트림 원본 주소 허용 목록도 고려하십시오.

## 장애 전에 용량을 예약하십시오

부하 테스트에서 청구 제출 피크가 초당 180요청이고 3개 AZ의 각 대상이 안전하게 처리할 수 있는 수준이 초당 90요청이라고 가정하십시오. 평상시에는 AZ당 초당 60요청을 처리합니다. 한 AZ가 중단되면 정상 2개 AZ가 각 90씩 감당해 가정하에서 피크를 정확히 충족합니다. 불균등 트래픽, 동시 배포 및 DB 연결 경합을 대비한 여유를 추가하십시오. 손상된 AZ가 빠지는 동안 기존 정상 용량으로 계속 서비스하는 것이 목표입니다. 새 인스턴스 시작은 애플리케이션 허용 시간보다 오래 걸릴 수 있습니다.

연간 가용성 99.95%의 예시 예산은 365일 기준 약 4시간 23분입니다. 5시간 사고는 이미 이를 초과합니다. 웹 계층 99.99%와 DB 계층 99.95%의 독립 직렬 종속을 대략 계산하면 전체는 약 99.94%입니다. 복구가 가장 느린 곳이 데이터베이스라면 거의 실패하지 않는 계층을 개선해도 효과가 작다는 점을 보여 줍니다. 제품 SLA는 자체 조건에 따라 측정됩니다. 포털 목표 추적에는 외부 프로브와 운영 원격 분석의 성공 청구 트랜잭션을 집계하십시오.

:::predict 3개 AZ 플릿이 피크 시 초당 180요청이 필요하고 각 AZ가 75요청을 감당할 수 있다면 피크 시 한 AZ를 잃을 수 있습니까?
생존한 2개 AZ는 합쳐서 초당 150요청만 처리할 수 있습니다. AZ당 사전 프로비저닝 용량을 늘리거나 피크 부하를 줄이거나 수요를 용량 안으로 낮추는 정의된 저하 모드를 허용하십시오.
:::

## 변경 중 대상 그룹을 점검하십시오

샌드박스 청구 리스너에 맞춰 첫 번째 [AWS CLI target-health 예제](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples)를 조정하십시오. 읽기 전용 명령입니다. 샌드박스의 대상 그룹 ARN과 리전으로 교체하십시오. 계정 번호와 리소스 식별자는 예시입니다.

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

아래 시뮬레이션 출력은 응답 스키마에서 대상 ID, 상태 및 사유를 투영합니다. 정상 대상에는 사유 코드가 없습니다. 두 번째 대상은 구성된 성공 매처 밖의 응답 코드를 반환했습니다.

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

새로 배포된 대상이 모두 상태 경로에서 리디렉션을 반환하면 의도한 포트·경로를 프로브하는지와 매처가 허용하는 상태 코드를 확인하십시오. 그 경로가 요청 처리 준비 상태를 검사하는지도 확인하십시오. DB 장애가 운영자에게 보이도록 전체 청구 트랜잭션도 별도로 프로브하십시오. 활성화된 모든 AZ에서 대상 그룹의 모든 대상이 비정상이 되면 ALB는 fail open으로 동작해 해당 대상으로 라우팅할 수 있습니다. 대시보드에 녹색을 띄우려고 매처를 넓히지 말고 응답 코드를 진단하십시오.

## 각 엔드포인트의 DNS 결정을 선택하십시오

대상 검사는 ALB가 특정 백엔드에 요청을 보낼지 답합니다. Route 53은 DNS 응답을 선택합니다. Route 53 별칭이 ALB를 가리키고 `EvaluateTargetHealth`를 활성화하면, 등록된 대상이 있는 각 연결 대상 그룹에 정상 대상이 있어야 하며 등록된 대상이 없는 연결 대상 그룹은 비정상으로 간주됩니다. 롤아웃 중 대상 그룹을 연결하기 전에 빈 그룹의 별칭 영향을 검토하십시오. 장애 조치 쌍에서는 정상 보조 대상을 유지하고 ALB 개별 대상과 별도로 상태 구성을 테스트하십시오.

재귀 확인자는 Route 53이 선택을 바꾼 뒤에도 이전에 캐싱한 응답을 계속 반환할 수 있습니다. 애플리케이션도 재시도와 기존 연결을 처리해야 합니다. 연습 중 일반 확인자를 쓰는 클라이언트와 새 DNS 조회를 모두 측정하십시오. 유지보수 엔드포인트는 청구를 받을 수 있는지 고객에게 알려야 합니다. 정상 안내 페이지는 리전 장애 중 혼란을 줄이지만 청구 제출 목표를 충족하려면 동작하는 복구 스택이 필요합니다.

| DNS 요구 사항 | Route 53 정책 | 운영 결정 |
|---|---|---|
| 기본이 비정상이면 백업 엔드포인트 사용 | Failover | 보조도 실패할 때를 포함해 기본 장애 동작 검증 |
| 변경 중 DNS 응답 일부를 이동 | Weighted | DNS 캐시가 가중치와 요청량을 분리하므로 실제 요청률 확인 |
| 사용자 위치에서 지연 시간이 낮은 리전 선호 | Latency | 후보 리전에 준비된 앱 스택 배포 |
| 지리적 위치에 따라 엔드포인트 매핑 | Geolocation | 더 구체적인 일치가 없는 위치용 기본 레코드 제공 |

## 단일 AZ 수락 테스트를 실행하십시오

승인된 연습으로 격리 환경에서 한 AZ의 앱 대상을 서비스에서 제외하십시오. AZ별 정상 대상 수, 청구 성공률, 복구 시간 및 테스트 청구 ID를 기록하십시오. 수락된 각 청구마다 업로드와 DB 결과를 비교하십시오. 검토에서 놓친 경로 종속성을 찾도록 아웃바운드 확인 호출도 포함하십시오. 이후 AZ를 복원하고 다음 장애 테스트 전에 정상 용량 복귀를 확인하십시오. 리전 재해 복구는 자체 수락 기준이 있는 별도 연습이 필요합니다.

:::exam-lens 배포 경계를 장애에 맞추십시오
한 AZ 안의 여러 인스턴스는 인스턴스 이중화를 높입니다. AZ 손실을 견디려면 다른 AZ에 준비된 용량과 생존 데이터 경로가 필요합니다. ALB 상태는 대상 선택을 제어하고 Route 53 상태는 DNS 선택을 제어합니다. 질문에 설명된 장애에 맞는 라우팅 정책과 복구 메커니즘을 선택하십시오.
:::
