---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: ko
title: "AWS networking: VPC, subnet, Security Group, NACL, Route 53"
summary: "VPC path, NACL과 Security Group, DNS와 network evidence를 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief VPC와 엣지 네트워크 장애 티켓
유료 콘텐츠 플랫폼은 public web tier를 AWS에 배치하고 private application/database subnet은 인터넷에서 직접 접근되지 않게 하려 합니다. 파트너 IP 하나가 비정상 요청을 보내고, 사용자는 느린 정적 콘텐츠를 신고합니다. 팀은 subnet, Security Group, Network ACL, NAT Gateway, CloudFront와 Global Accelerator의 역할을 구분하고 각 control의 scope를 기록해야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon VPC

**가상 사설 클라우드(VPC)**는 한 리전에 있는 논리적으로 분리된 가상 네트워크이며, `10.0.0.0/16`처럼 여러분이 고른 IP 주소 범위를 가집니다. 그 안에 **서브넷**을 만들며, 각 서브넷은 이 범위의 일부를 가집니다. **각 서브넷은 정확히 하나의 가용 영역에 속합니다**. 그래서 고가용성 설계에서는 최소 두 개의 AZ에 서브넷을 둡니다.

| 구성 요소 | 역할 |
|---|---|
| **서브넷** | 리소스를 배치하는 한 AZ 안의 IP 주소 범위 |
| **라우팅 테이블** | 서브넷에서 나가는 트래픽이 어디로 갈지 정하는 규칙 |
| **인터넷 게이트웨이** | VPC를 인터넷에 양방향으로 연결 |
| **NAT 게이트웨이** | 프라이빗 서브넷의 인스턴스가 인터넷으로 나가는 연결을 시작하게 하면서, 바깥에서 시작된 연결은 차단 |
| **VPC 엔드포인트** | 인터넷을 거치지 않고 VPC에서 S3 같은 AWS 서비스로 가는 사설 연결 |

### 퍼블릭 서브넷과 프라이빗 서브넷

- **퍼블릭 서브넷**에는 인터넷 게이트웨이로 가는 경로가 있습니다. 로드 밸런서와 배스천 호스트가 여기에 놓입니다.
- **프라이빗 서브넷**에는 인터넷 게이트웨이로 가는 경로가 없습니다. 애플리케이션 서버와 데이터베이스가 여기에 놓입니다. 패치를 내려받는 등 외부로 나가는 접근이 필요하면, 라우팅 테이블이 인터넷 트래픽을 퍼블릭 서브넷의 NAT 게이트웨이로 보냅니다.

### 보안 그룹과 네트워크 ACL

| 구분 | 보안 그룹 | 네트워크 ACL |
|---|---|---|
| 적용 대상 | 인스턴스 또는 네트워크 인터페이스 | 서브넷 |
| 상태 | **상태 저장**. 응답 트래픽이 자동으로 허용됩니다 | **상태 비저장**. 응답 트래픽에도 별도 규칙이 필요합니다 |
| 규칙 | 허용 규칙만 있습니다 | 허용 규칙과 거부 규칙이 있습니다 |
| 평가 | 모든 규칙을 함께 평가합니다 | 번호 순서대로 평가하며, 처음 일치한 규칙이 적용됩니다 |
| 기본값 | 새 그룹은 인바운드를 허용하지 않고, 아웃바운드는 모두 허용합니다 | 기본 ACL은 모든 인바운드와 아웃바운드 트래픽을 허용합니다 |
| 일반적인 용도 | "데이터베이스는 웹 보안 그룹에서 오는 5432만 허용" | "서브넷 전체에서 203.0.113.0/24 거부" |

보안 그룹이 주된 제어 수단입니다. 네트워크 ACL은 서브넷 전체에 한 겹을 더합니다. 예를 들어 주소 범위를 거부할 수 있습니다. 보안 그룹은 거부 규칙이 없으므로 이를 할 수 없습니다.

### 네트워크 연결

- **VPC 피어링**은 두 VPC를 사설로 연결합니다. 피어링은 전이되지 않습니다. A가 B와 피어링하고 B가 C와 피어링하더라도, A는 B를 거쳐 C에 도달할 수 없습니다.
- **AWS Transit Gateway**는 여러 VPC와 온프레미스 네트워크를 연결하는 허브 역할을 합니다.
- **AWS Site-to-Site VPN**과 **AWS Direct Connect**는 데이터센터나 사무실을 AWS에 연결합니다. 이는 배포 강의에서 다뤘습니다.
- **AWS PrivateLink**는 서비스를 다른 VPC에 사설로 노출합니다.

### DNS와 엣지 네트워킹

- **Amazon Route 53**은 고가용성 DNS 서비스입니다. 도메인 이름을 등록하고, DNS 질의에 응답하며, **상태 확인**을 실행합니다. 라우팅 정책에는 단순, 가중치, 지연 시간 기반, 장애 조치, 위치 기반이 있습니다.
- **Amazon CloudFront**는 엣지 로케이션에 콘텐츠를 캐시하는 콘텐츠 전송 네트워크입니다.
- **AWS Global Accelerator**는 애플리케이션에 **고정 IP 주소** 두 개를 제공하고, 사용자 트래픽을 AWS 글로벌 네트워크를 거쳐 가장 가까운 정상 엔드포인트로 보냅니다. HTTP가 아닌 애플리케이션과 고정 IP 주소가 필요한 사용자에게 도움이 됩니다.

| 서비스 | 동작 계층 | 적합한 용도 |
|---|---|---|
| Route 53 | DNS | 이름 관리, 상태 기반 장애 조치, 지연 시간 라우팅 |
| CloudFront | 엣지의 HTTP 캐싱 | 사용자 가까이에 있는 정적 및 동적 웹 콘텐츠 |
| Global Accelerator | 네트워크 계층, 고정 애니캐스트 IP | 리전 간 빠른 장애 조치, TCP 또는 UDP 애플리케이션 |

## VPC traffic path 추적하기

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Route 53, IGW, Network ACL, Security Group, NAT Gateway로 3계층 app 보호",
  "caption": "Route 53는 호스트 이름을 구성된 public ALB로 확인합니다. 공개 트래픽은 Internet Gateway를 거칩니다. Network ACL은 서브넷 경계에서 필터링하고 stateful Security Group은 ALB, 앱, DB 사이의 접근을 제어합니다. private 서버는 NAT Gateway를 통해 아웃바운드 연결을 시작할 수 있습니다.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "r53",
      "role": "Global DNS",
      "label": "Route 53 + IGW"
    },
    {
      "id": "pub",
      "role": "Public Subnet",
      "label": "NACL + ALB + NAT GW"
    },
    {
      "id": "app",
      "role": "Private Subnet",
      "label": "app 계층 (Security Group은 ALB 허용)"
    },
    {
      "id": "db",
      "role": "Isolated Subnet",
      "label": "DB 계층 (port 5432만 허용"
    }
  ],
  "edges": [
    {
      "from": "r53",
      "to": "pub",
      "label": "HTTPS 443"
    },
    {
      "from": "pub",
      "to": "app",
      "label": "SG-to-SG 8080"
    },
    {
      "from": "app",
      "to": "db",
      "label": "SG-to-SG 5432"
    }
  ],
  "steps": [
    {
      "label": "1. health check failover로 portal.example.com 해석 (Route 53 + IGW)",
      "note": "Route 53는 구성된 ALB의 DNS 응답을 반환합니다. 기본 대상이 구성된 상태 평가를 통과하지 못하면 failover 라우팅은 보조 레코드를 반환할 수 있습니다. 클라이언트는 Internet Gateway(IGW)를 통해 public ALB에 연결합니다.",
      "activeNodes": [
        "r53"
      ],
      "states": {
        "r53": "Health check = Healthy"
      },
      "badge": "public subnet route table에는 0.0.0.0/0 -> IGW 경로가 있습니다."
    },
    {
      "label": "2. subnet 경계에서 악성 CIDR 명시 거부 (Network ACL)",
      "note": "Security Group은 Allow rule만 지원합니다. ALB/NAT Gateway가 있는 public subnet의 stateless Network ACL에서 Rule 100(Allow all)보다 앞에 Rule 90(Deny 203.0.113.0/24)을 추가합니다.",
      "activeNodes": [
        "r53",
        "pub"
      ],
      "activeEdge": "r53->pub",
      "states": {
        "pub": "Rule 90 blocks attacker"
      },
      "badge": "NACL은 stateless subnet 수준 제어이며 번호 순서와 명시적 Deny를 지원합니다."
    },
    {
      "label": "3. stateful Security Group 연결과 NAT Gateway 경유 patch",
      "note": "private 앱 서브넷에는 IGW로 향하는 직접 경로가 없습니다. 0.0.0.0/0 경로는 NAT Gateway를 가리켜 운영 체제 패치 다운로드 같은 아웃바운드 연결을 시작할 수 있게 합니다. NAT Gateway는 트래픽 용도에 따라 필터링하지 않습니다. sg-web은 sg-alb에서 오는 인바운드 8080만 허용합니다.",
      "activeNodes": [
        "pub",
        "app"
      ],
      "activeEdge": "pub->app",
      "states": {
        "app": "Outbound-only via NAT GW"
      },
      "badge": "Security Group은 stateful이며 return traffic을 자동 허용합니다."
    },
    {
      "label": "4. database를 격리된 private subnet에 보호",
      "note": "DB subnet에는 internet 경로가 없습니다. sg-db는 sg-web에서 오는 port 5432만 허용합니다. internet을 통하지 않고 S3/DynamoDB에 접근할 때 VPC Endpoint를 사용합니다.",
      "activeNodes": [
        "app",
        "db"
      ],
      "activeEdge": "app->db",
      "states": {
        "db": "Zero internet route"
      },
      "badge": "다층 방어: private routing과 연결된 Security Group"
    }
  ]
}
```

## 좁은 범위의 VPC read evidence

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

`available` 상태는 VPC가 존재함을 보일 뿐 DB 접근성을 보장하지 않습니다. timeout이면 DNS, route table, NACL forward/return rule, security group source, listener를 순서대로 확인합니다. 한 번에 한 rule만 바꾸고 같은 client에서 재시험하며 진단을 위해 DB ingress를 `0.0.0.0/0`로 열지 않습니다.

## 실무 작동 방식

네트워크 엔지니어는 구성을 문서로 남깁니다.

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subnet            AZ          CIDR          Route 0.0.0.0/0 to   Holds
public-a          eu-west-1a  10.0.0.0/24   internet gateway     ALB, NAT gateway
public-b          eu-west-1b  10.0.1.0/24   internet gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT gateway          web servers
app-b             eu-west-1b  10.0.11.0/24  NAT gateway          web servers
db-a              eu-west-1a  10.0.20.0/24  none                 database primary
db-b              eu-west-1b  10.0.21.0/24  none                 database standby

Security groups
  sg-alb   inbound 443 from 0.0.0.0/0
  sg-web   inbound 8080 from sg-alb only
  sg-db    inbound 5432 from sg-web only
Network ACL on public subnets
  rule 90  deny all from 203.0.113.0/24
  rule 100 allow all (default behavior kept)
```

### 데이터베이스가 안전한 이유

데이터베이스 서브넷에는 인터넷으로 가는 경로가 없으므로, 인터넷의 누구도 이 서브넷에 닿을 수 없습니다. VPC 안에서도 데이터베이스 보안 그룹은 웹 보안 그룹의 인스턴스에서 오는 5432 포트만 허용합니다. 두 개의 독립된 계층이 데이터베이스를 보호합니다. 애플리케이션 서브넷의 웹 서버는 NAT 게이트웨이를 통해 패치를 내려받지만, 바깥의 누구도 웹 서버로 연결을 시작할 수는 없습니다.

### 악성 대역 차단하기

보안 그룹은 거부할 수 없으므로, 엔지니어는 퍼블릭 서브넷의 네트워크 ACL에 규칙 90을 추가합니다. ACL 규칙은 순서대로 평가되므로, 90번의 거부 규칙이 100번의 허용 규칙보다 먼저 적용됩니다.

### 장애 조치를 갖춘 DNS

엔지니어는 Route 53에서 `portal.example.com`에 대한 장애 조치 레코드를 만듭니다. 기본 레코드는 상태 확인이 있는 eu-west-1의 로드 밸런서를 가리킵니다. 보조 레코드는 다른 리전의 정적 점검 페이지를 가리킵니다. 상태 확인이 실패하면 Route 53은 보조 레코드로 응답합니다.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

엔지니어는 구축 후 이 명령을 실행하여, 인터넷 게이트웨이로 가는 경로가 퍼블릭 서브넷에만 있는지 확인합니다.

## 흔한 실수

- **"편의를 위해" 데이터베이스를 퍼블릭 서브넷에 두는 것.** 프라이빗 서브넷과 보안 그룹 참조를 사용하십시오.
- **보안 그룹이 IP 범위를 거부할 것이라고 기대하는 것.** 보안 그룹은 허용만 합니다. 거부하려면 네트워크 ACL을 사용하십시오.
- **네트워크 ACL에서 응답 트래픽을 빠뜨리는 것.** ACL은 상태 비저장입니다. 응답을 위해 임시 포트 범위를 허용하십시오.
- **NAT 게이트웨이가 인터넷에서 프라이빗 인스턴스로의 접근을 허용한다고 생각하는 것.** NAT 게이트웨이는 외부로 나가는 연결만 허용합니다.
- **VPC 피어링이 전이된다고 가정하는 것.** 여러 VPC를 허브 방식으로 연결하려면 Transit Gateway를 사용하십시오.

## 시험 핵심 포인트

- VPC, 서브넷, 라우팅 테이블, 인터넷 게이트웨이, NAT 게이트웨이를 설명합니다.
- 보안 그룹(상태 저장, 인스턴스 단위, 허용만)과 네트워크 ACL(상태 비저장, 서브넷 단위, 허용과 거부)을 구분합니다.
- 리소스를 퍼블릭 또는 프라이빗 서브넷에 올바르게 배치합니다.
- DNS, 도메인 등록, 상태 기반 라우팅을 담당하는 Route 53을 압니다.
- 엣지 전송과 빠른 글로벌 라우팅을 위해 CloudFront와 Global Accelerator 중에서 고릅니다.

## 요약

- VPC는 리전 안에 있는 여러분의 격리된 네트워크이며, 각 서브넷은 하나의 가용 영역에 속합니다.
- 퍼블릭 서브넷은 인터넷 게이트웨이로 라우팅하고, 프라이빗 서브넷은 외부로 나가는 접근만을 위해 NAT 게이트웨이를 사용합니다.
- 보안 그룹은 인스턴스에 적용되는 상태 저장 허용 방화벽이고, 네트워크 ACL은 서브넷에 적용되는 상태 비저장 규칙으로 거부도 할 수 있습니다.
- VPC 피어링은 두 VPC를 연결하고, Transit Gateway는 허브를 통해 여러 네트워크를 연결합니다.
- Route 53은 DNS와 장애 조치를 담당하고, CloudFront는 엣지에서 캐시하며, Global Accelerator는 AWS 네트워크를 통해 고정 IP를 제공합니다.

:::predict 확인 전 예측: 보안 담당자가 악성 CIDR `203.0.113.0/24`에서 들어오는 패킷을 public subnet 전체에서 명시적으로 차단하려 합니다. Security Group과 Network ACL 중 어디에 Deny rule을 추가해야 하나요?
Network ACL입니다. Security Group은 Allow rule만 지원하며 명시적 Deny를 만들 수 없습니다. Network ACL은 subnet 경계에서 번호 순서대로 Allow와 Deny를 평가합니다.
:::
:::warning VPC 및 엣지 네트워크 시험 함정
- NAT Gateway는 private instance가 시작한 outbound 연결을 허용합니다. 인터넷이 private instance로 시작하는 연결을 허용하지 않습니다.
- 사용자 정의 Network ACL은 stateless입니다. 양방향 return traffic rule도 맞춰야 합니다.
- CloudFront는 HTTP 콘텐츠를 edge에서 cache하고, Global Accelerator는 static IP 두 개를 제공해 TCP/UDP traffic을 AWS global network로 route합니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.5) 확인 항목
VPC는 한 Region, subnet은 한 AZ에 속합니다. Internet Gateway는 양방향 인터넷, NAT Gateway는 private subnet의 outbound 전용, VPC Endpoint는 AWS service로의 private access에 사용됩니다. Security Group은 instance-level/stateful/Allow-only, Network ACL은 subnet-level/stateless/Allow와 Deny입니다.
:::
