---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ko
title: "크기 조정 및 로드 밸런싱: Auto Scaling, ELB 유형 및 크기 조정 전략"
summary: "크기 조정 신호와 로드 밸런서를 선택하고 티켓 판매가 필요하기 전에 새 용량이 도착하는지 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 새 서버가 준비되기 전에 티켓 수요가 몰립니다
한 콘서트 티켓 사이트가 판매 시작과 동시에 응답을 멈췄습니다. 단일 EC2 인스턴스가 포화 상태입니다. 릴리스 티켓은 고객이 도착하기 전에 여러 인스턴스와 충분한 용량을 요구합니다. 같은 회사는 파트너에게 고정 주소가 필요한 TCP 게임 서비스도 운영합니다. 팀은 각 워크로드에 맞는 로드 밸런서를 선택하고 도착 시간에 맞춰 크기 조정 동작을 테스트해야 합니다.
:::

## 새 복제본이 작업을 받을 수 있는 곳을 확장하십시오

인스턴스 크기를 키우면 한 서버에 더 많은 CPU나 메모리를 제공합니다. 단일 프로세스나 더 큰 메모리 공간이 필요한 워크로드에는 도움이 될 수 있지만 단일 장애 경계는 그대로 남습니다. 상태 비저장 웹 계층은 서로 다른 AZ에 대상을 추가해 수평 확장할 수 있습니다. 사용자가 대상 간에 이동해야 한다면 세션이나 기타 상태를 공유 서비스에 두십시오. 최대 플릿 크기를 늘리기 전에 다운스트림 시스템을 확인하십시오. 웹 인스턴스가 늘어나면 동시 데이터베이스 연결과 티켓 재고 서비스 호출도 증가합니다.

EC2 Auto Scaling 그룹은 최소 용량과 최대 용량 사이에서 인스턴스 수를 관리합니다. 선택한 서브넷과 시작 구성을 사용해 원하는 용량에 도달하려 시도합니다. 시작 템플릿(launch template)으로 AMI, 인스턴스 유형 및 구성을 정의하십시오. 대상 그룹을 연결해 로드 밸런서에 인스턴스를 등록하고, 그룹이 ELB 상태 검사 실패 인스턴스를 교체해야 한다면 적절한 추가 상태 검사를 활성화하십시오. 원하는 용량을 12로 설정하는 것은 플릿을 그 수로 맞추라는 요청입니다. 인스턴스 시작과 준비에는 시간이 걸리며 용량, 할당량 및 사용 가능한 서브넷 주소 부족 같은 제약이 발생할 수 있습니다.

| 요구 사항 | 정책 또는 작업 | 측정 대상 |
|---|---|---|
| 대상당 트래픽을 테스트된 수준 근처로 유지 | Target tracking | 대상이 추가될 때 대상당 요청 수 및 요청 성공률 |
| 더 큰 경보 위반 시 추가 용량 확보 | Step scaling | 경보 임계값, 조정 크기 및 복구 시간 |
| 알려진 시간에 판매 준비 시작 | Scheduled scaling | 고객 도착 전 준비된 대상 수 |
| 이력 기반의 반복 부하 패턴 대비 | Predictive scaling | 예측 품질 및 예상치 못한 수요용 동적 제어 |

## 트래픽에 맞는 로드 밸런서를 선택하십시오

호스트 이름이나 경로로 HTTP 요청을 라우팅하는 결제에는 Application Load Balancer를 사용하십시오. 결제 요청과 재고 요청을 서로 다른 대상 그룹으로 전달할 수 있습니다. 안정적인 주소가 필요한 TCP 게임 트래픽에는 Network Load Balancer를 사용하십시오. 인터넷 연결 NLB는 활성화된 각 AZ에 Elastic IP 주소를 사용할 수 있습니다. Gateway Load Balancer 통합이 필요한 가상 네트워크 어플라이언스는 앱 및 TCP 서비스와 별도로 GWLB를 평가하십시오. Classic Load Balancer는 기존 배포용 레거시 옵션입니다.

교차 영역 로드 밸런싱(cross-zone load balancing)은 개별 로드 밸런서 노드가 어떤 대상을 선택할 수 있는지 바꿉니다. 비활성화되면 해당 노드는 자신의 AZ에 등록된 대상만 선택합니다. ALB는 로드 밸런서 수준에서 교차 영역 로드 밸런싱을 활성화하며 적용 가능한 그룹에서는 대상 그룹 설정으로 재정의할 수 있습니다. NLB에서는 설정을 점검하고 활성화된 각 AZ의 가용성과 용량을 확보하십시오. 두 설계 모두 남은 대상이 감당해야 할 트래픽 수준에서 한 AZ 장애를 테스트하십시오. DNS와 캐싱 동작을 포함하도록 일반 서비스 DNS 이름으로 테스트하십시오.

## 학습 그룹에 요청 수 정책을 적용하십시오

[AWS CLI 크기 조정 정책 가이드](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html)의 예제 3은 `ALBRequestCountPerTarget`을 사용하고 해당 정책에서 스케일 인을 비활성화합니다. 이 조정 예제는 대상당 분당 500요청을 학습 목표로 사용합니다. 실제 애플리케이션에 적합한 값은 부하 테스트로 정하십시오. JSON을 `ticket-target-tracking.json`으로 저장하고 `ResourceLabel`의 샘플 부분을 동일한 기존 ALB 연결의 ARN 접미사로 교체하십시오.

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

다음 명령은 샌드박스에서 정책을 생성하거나 업데이트합니다. 대상 그룹이 이미 연결된 그룹을 사용하십시오. 다른 연습과 그룹을 공유하는 경우 정리 또는 롤백 기록을 유지하십시오.

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel`은 로드 밸런서와 그 대상 그룹을 식별합니다. 총 요청 수는 그룹 크기가 두 배가 된다고 단순히 줄어들지 않습니다. 대상당 요청 수는 총 수요가 같을 때 대상을 추가하면 줄어들기 때문에 요청당 작업량이 대체로 균일할 때 target tracking에 적합합니다. 일부 요청은 저렴하고 소수는 비용이 큰 좌석 검색을 수행한다면 지표와 지연 시간의 상관관계를 비교해 선택하십시오. 대기열 워커에서는 가장 오래된 작업의 경과 시간이 사용자 대기 시간을 측정하며 실행 중인 워커당 백로그 같은 지표가 확장 압력을 반영합니다.

목표 값을 용량 추정치와 비교하십시오. 일정하게 분당 6,000요청이 들어오고 부하가 균등한 정상 대상이 12개라면 평균은 대상당 분당 500요청입니다. 같은 단순화 가정에서 3개가 사용 불가해지면 남은 9개는 각각 분당 약 667요청을 받습니다. 따라서 12개는 정상 평균을 충족하는 값입니다. 3개가 동시에 실패하더라도 생존 대상을 500 근처로 유지해야 한다면 장애 전에 최소 15개를 프로비저닝하십시오. AZ 간 분포와 가장 바쁜 엔드포인트의 지연 시간으로 추정치를 검증하십시오.

## 피크 전후의 준비 상태를 측정하십시오

이 워크스루는 EC2 Auto Scaling의 target tracking과 scheduled scaling을 기반으로 한 판매 리허설 예시입니다. 판매 전 용량 변경 후 실제 수요에 대응하는 흐름을 보여 줍니다.

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "준비된 대상으로 판매 시작 시각을 맞이하십시오",
  "caption": "AWS Auto Scaling의 scheduled scaling 및 target tracking 가이드를 사용한 시뮬레이션 타임라인.",
  "trademark": "Amazon EC2 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 아닙니다.",
  "nodes": [
    {"id": "schedule", "label": "일정 설정", "sub": "08:30 UTC"},
    {"id": "ready", "label": "정상 대상 확인", "sub": "08:37 UTC"},
    {"id": "sale", "label": "티켓 판매 시작", "sub": "09:00 UTC"},
    {"id": "drain", "label": "판매 후 드레인", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "계획 용량 상향", "note": "예약된 작업이 알려진 급증 전에 최소 용량과 원하는 용량을 높입니다.", "activeNodes": ["schedule"]},
    {"label": "트래픽 준비 확인", "note": "팀이 준비된 대상에서 합성 결제를 확인한 뒤 AZ별 용량을 점검합니다.", "activeNodes": ["ready"]},
    {"label": "실제 수요 추적", "note": "요청 지표가 구성된 그룹 한도까지 추가 스케일 아웃을 트리거할 수 있습니다.", "activeNodes": ["sale"]},
    {"label": "신중하게 기준선 복원", "note": "예제 정책은 스케일 아웃만 수행합니다. 수요가 줄어든 뒤 예약 하한을 낮추고 계획된 축소를 적용합니다.", "activeNodes": ["drain"]}
  ]
}
```

대상은 모든 시작 작업을 끝내기 전에 상태 검사를 통과할 수 있습니다. 시작부터 안정 성능까지의 시간을 측정하고 그에 맞춰 default instance warmup을 설정하십시오. 유예 기간과 웜업은 서로 다른 역할입니다. 상태 검사 유예 기간은 서비스 투입 후 새 인스턴스가 조기에 교체되지 않도록 보호합니다. 웜업은 동적 크기 조정이 새 인스턴스를 반영하는 방식에 영향을 주며 조기 스케일 인을 방지할 수 있습니다. 전환 동안 대상이 정상 상태가 되고 결제가 지연 시간 예산 안에 유지되는지 확인하십시오.

급증이 끝나면 스케일 인 계획이 활성 작업을 보호하는지 확인하십시오. 대상 그룹 등록 취소 지연은 진행 중인 트래픽이 끝날 시간을 줍니다. 긴 연결과 서버가 맡은 백그라운드 작업도 점검하십시오. 예제 정책은 스케일 인을 비활성화하므로 이벤트 후 별도의 용량 축소 계획이 필요합니다. 나중에 최소값을 낮추는 것은 축소를 허용할 뿐 현재 플릿을 강제로 그 최소값으로 되돌리지는 않습니다. 누가 또는 무엇이 새 원하는 용량을 설정할지 기록하고 판매 후 점검에 참여하십시오.

리허설 기록에는 요청된 원하는 용량, 등록된 정상 대상 수 및 완료된 티켓 트랜잭션 결과를 포함하십시오. 이러한 관찰값은 인스턴스 시작 지연, 비정상 앱 대상 및 포화된 다운스트림 재고 서비스를 구분해 줍니다. 스케일 아웃 중과 계획 축소 후 같은 타임스탬프로 수집하고, 한 번에 한 가지 설정만 바꿔 다음 실행에서 준비 간격이나 고객 응답이 개선되었는지 확인하십시오.

:::exam-lens 크기 조정 신호, 타이밍 모델 및 프로토콜을 선택하십시오
일정은 알려진 이벤트에 대비하고 target tracking은 용량 단위당 관찰 수요에 맞춰 조정합니다. HTTP 라우팅에는 ALB를, 고정 주소 TCP 요구 사항에는 NLB를 선택하십시오. 설계가 인시던트를 해결했다고 결론 내리기 전에 사용 가능한 대상, 생존 AZ 용량 및 완료된 고객 요청을 확인하십시오.
:::
