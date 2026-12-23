---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: ko
title: "네트워크 아키텍처 설계: VPC 레이아웃, IP 주소 지정, 라우팅, 피어링 및 Transit Gateway"
summary: "주소 공간을 계획하고 VPC 피어링 또는 Transit Gateway 연결을 통해 양방향 트래픽 경로를 추적합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 한 VPC에서는 공유 서비스가 작동하지만 다른 VPC에서는 실패합니다
소매업체가 새 애플리케이션과 테스트 환경을 위해 VPC를 추가합니다. 두 환경 모두 기존 내부 결제 서비스에 접근해야 하지만 서로 격리되어 있어야 합니다. 테스트 앱을 새 서브넷으로 옮긴 뒤에도 DNS는 결제 엔드포인트를 확인하지만 클라이언트 요청은 완료되지 않습니다. 변경 티켓은 확장 가능한 연결 설계와 반환 트래픽이 애플리케이션에 도달한다는 증거를 요구합니다.
:::

## 연결을 만들기 전에 주소 공간을 예약합니다

연결할 VPC와 라우팅 대상 온프레미스 네트워크 전체에서 겹치지 않는 CIDR 블록을 선택합니다. Amazon VPC IP Address Manager 또는 중앙 관리형 계획을 사용해 할당과 증가분을 추적합니다. 서브넷은 하나의 AZ에 속합니다. AZ 장애에도 견뎌야 하는 계층은 서로 다른 AZ에 나눠 배치하고, 확장, 로드 밸런서 인터페이스, VPC 엔드포인트, 두 버전을 임시로 동시에 실행하는 배포에 필요한 주소 공간을 확보합니다. 각 계층에 필요한 프라이빗 서브넷을 기록하고 예상 라우트 테이블을 명확히 정합니다.

퍼블릭 서브넷에는 인터넷 트래픽을 위한 인터넷 게이트웨이 경로가 있습니다. 인스턴스가 외부 피어와 통신하려면 적절한 주소와 네트워크 제어도 필요합니다. 프라이빗 서브넷은 라우팅 및 아웃바운드 설계에 따라 허용된 외부 IPv4 대상에 NAT 게이트웨이를 통해 접근할 수 있습니다. 데이터베이스 서브넷에는 필요한 네트워크만 허용하는 별도 라우트 테이블을 사용할 수 있습니다. 표준 AWS IPv4 서브넷 할당에서 AWS는 각 서브넷의 처음 네 개 주소와 마지막 주소를 예약합니다. IPv4 /26 서브넷에는 64개 주소가 있으며, 이 중 59개를 할당할 수 있습니다. 인스턴스 할당량이 충분해도 인터페이스에 사용할 주소 수가 배포를 제한할 수 있습니다.

소매업체의 애플리케이션 VPC에는 `10.40.0.0/16`, 결제 VPC에는 `10.60.0.0/16`을 선택합니다. 테스트 환경에는 별도 블록을 예약합니다. 미래 계층을 수용하도록 애플리케이션 서브넷을 나눕니다. 각 주소 범위의 소유자와 공유 라우팅 허브에 포함할 수 있는 범위를 문서화합니다. 두 VPC가 격리되어 있을 때는 주소가 겹쳐도 문제가 없었을 수 있습니다. 하지만 연결 후에는 라우트가 대상 범위를 어느 VPC가 소유하는지 안정적으로 판별할 수 없습니다. 허브 연결에서 겹치는 CIDR에 의존하기 전에 주소 재할당 또는 서비스 수준 접근을 계획합니다.

이 연습은 [AWS 서브넷 크기 가이드](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html)의 주소 예약 규칙을 적용한 것입니다. 프라이빗 서브넷과 릴리스 계획은 설명용 예시이며 AWS 리소스를 프로비저닝하지 않습니다.

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "AWS 서브넷의 주소 용량 확인",
  "prompt": "릴리스에서 표준 AWS IPv4 서브넷으로 10.40.10.0/26을 사용합니다. 할당 가능한 주소 수와 사용 가능한 범위를 계산하세요.",
  "trademark": "Amazon VPC와 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴하지 않습니다.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"할당 가능한 IPv4 주소","answer":"59","explain":"/26에는 64개 주소가 있습니다. AWS가 처음 네 개와 마지막 주소를 예약하므로 59개를 할당할 수 있습니다."},
    {"field":"first","label":"첫 번째 할당 가능 IPv4 주소","answer":"10.40.10.4","explain":"이 서브넷에서는 .0, .1, .2, .3으로 끝나는 주소를 예약합니다."},
    {"field":"last","label":"마지막 할당 가능 IPv4 주소","answer":"10.40.10.62","explain":"서브넷은 10.40.10.63에서 끝납니다. AWS가 마지막 주소를 예약하므로 .62가 마지막 할당 가능 주소입니다."}
  ]
}
```

AZ의 서브넷에서 이미 44개 인터페이스가 주소를 사용한다면 남은 15개 주소로 새 플릿과 동시에 생성되는 인터페이스를 모두 수용해야 합니다. 기존 인터페이스를 삭제하기 전에 18개를 추가하는 변경은 서브넷이 제공할 수 있는 것보다 주소가 세 개 더 필요합니다. 변경 창 전에 배치를 조정하거나 단계적으로 릴리스합니다. 검증 보고서에는 실제 서브넷 가용량과 배포 순서를 사용합니다.

## 토폴로지에 맞는 연결 모델을 선택합니다

| 요구 사항 | 설계 | 확인할 내용 |
|---|---|---|
| 두 VPC 간 직접 프라이빗 트래픽 | VPC 피어링 | 피어링 승인 및 양쪽 라우트 테이블의 상호 경로 |
| 여러 VPC에 리전 라우팅 허브 필요 | AWS Transit Gateway | 허브로 향하는 서브넷 경로와 허브의 올바른 라우트 테이블 및 연결 |
| 애플리케이션 팀은 전체 네트워크를 공유하지 않고 하나의 서비스를 사용 | AWS PrivateLink 고려 | 애플리케이션 VPC의 전체 CIDR을 라우팅하지 않고 엔드포인트 및 서비스 구성 |
| 한 VPC가 두 피어에 접근 | 별도의 피어링 두 개 또는 전이를 지원하는 라우팅 설계 | 실제 존재하는 경로, 특히 피어를 중간 경로로 삼는 경우 |

VPC 피어링은 일대일 연결입니다. 애플리케이션 VPC가 결제 VPC와 피어링되고 결제 VPC가 테스트 VPC와 피어링되어도 결제 VPC를 통해 애플리케이션 VPC에서 테스트 VPC로 가는 라우트가 생기지는 않습니다. 허브에서는 연결(attachment)이 Transit Gateway 라우트 테이블에 연결됩니다. 연결된 테이블은 해당 attachment에서 들어오는 트래픽의 전달을 결정합니다. 전파(propagation)는 attachment의 라우트를 어느 Transit Gateway 라우트 테이블에 알릴지 제어합니다. 두 제어는 서로 다를 수 있습니다. 프로덕션과 테스트가 일부 서비스를 공유하지만 서로에 대한 일반 경로가 없어야 한다면 테이블을 분리합니다.

VPC attachment의 경우 Transit Gateway 연결이 필요한 AZ에서 attachment 서브넷을 선택합니다. 원본 VPC 서브넷 경로, 원본 attachment에 연결된 Transit Gateway 라우트 테이블, 반환 트래픽에 필요한 대상 VPC 서브넷 경로를 확인합니다. 원본 서브넷의 대상 경로 일치만으로는 충분하지 않습니다. 반환 트래픽이 다른 Transit Gateway 라우트 테이블을 사용한다면 그 테이블에 역방향 대상 경로가 있어야 합니다. VPC 메인 라우트 테이블의 경로가 특정 서브넷에 연결된 테이블에는 적용되지 않을 수 있으므로 예상하는 각 서브넷에서 테스트합니다.

## 서브넷 경로를 수정하지 않고 확인합니다

[AWS CLI 라우트 테이블 예제](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples)는 `describe-route-tables`로 라우트 메타데이터를 조회합니다. 이 읽기 전용 예제는 기존 샌드박스 라우트 테이블을 선택하고 경로와 서브넷 연결을 표시합니다. 예시 라우트 테이블 ID와 리전을 교체합니다.

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

시뮬레이션에서 애플리케이션 서브넷의 테이블에는 Transit Gateway를 통한 `10.60.0.0/16` 경로와 일반 아웃바운드용 `0.0.0.0/0` 경로가 있다고 가정합니다. `10.60.20.15`로 가는 패킷은 더 구체적인 /16과 일치합니다. AWS는 일반적으로 가장 긴 prefix와 일치하는 경로를 선택합니다. `10.60.20.0/24`에 대한 더 구체적인 경로가 있으면 그 경로가 우선되어 서비스 트래픽을 다른 곳으로 보낼 수 있습니다. 경로 항목의 상태와 대상을 검토합니다. 서브넷에 명시적 연결이 없다면 VPC 메인 라우트 테이블도 확인합니다. 다른 서브넷에 연결된 테이블이 올바르게 보여도 테스트 엔드포인트는 다른 테이블을 사용할 수 있습니다.

원본 서브넷에서 결제로 라우팅할 수 있지만 결제 서브넷에 `10.40.0.0/16` 반환 경로가 없다면 한 방향의 라우트 목록은 정상처럼 보여도 연결은 타임아웃될 수 있습니다. 결제 VPC의 라우트 테이블과 해당 attachment에 연결된 Transit Gateway 테이블을 확인합니다. 양방향 경로를 그리고 허브 진입 시 사용되는 연결을 식별합니다. 실제 클라이언트 경로를 확인한 뒤 보안 규칙을 검증합니다. 이름이 여러 주소로 해석될 수 있다면 서비스 연결성 확인을 별도 체크리스트로 유지합니다.

예정된 각 애플리케이션 서브넷의 클라이언트에서 승인 테스트를 시작합니다. 서비스 이름을 확인하고 대상 주소를 경로와 비교한 다음 예상 결제 요청이 성공하는지 확인합니다. 테스트 서브넷만 실패한다면 실제 경로 연결과 반환 경로를 정상 작동하는 애플리케이션 서브넷과 비교합니다. 그 다음 애플리케이션 트래픽에 필요한 security group 규칙과 서브넷 network ACL을 확인합니다. 원본 서브넷, 대상 주소, 인터페이스 또는 attachment, 성공한 애플리케이션 응답을 기록합니다. 변경을 닫기 전에 승인된 통신 경로만 사용할 수 있는지 확인합니다.

:::exam-lens 양방향으로 라우트가 선택되는 과정을 추적합니다
주소 계획은 연결 가능한 네트워크를 결정합니다. 피어링은 두 VPC를 연결하고 Transit Gateway는 분할 기능을 갖춘 라우팅 허브를 제공할 수 있습니다. 원본 서브넷의 구체적인 연결을 따라 각 대상 조회를 확인한 뒤 클라이언트까지 반환 경로를 추적합니다. 서브넷 용량과 네트워크 경로의 도달 가능성을 따로 확인합니다.
:::
