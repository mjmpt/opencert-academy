---
id: sap-l-1.4c
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: ko
title: '확장 연결성: Transit Gateway, PrivateLink 및 허브 앤 스포크 설계'
summary: Transit Gateway는 분할 라우팅 테이블을 갖춘 허브 라우터입니다. 피어링은 쌍만 연결하고 전이적으로 라우팅하지 않습니다. PrivateLink는 엔드포인트를 통해 프라이빗 제공자 소비자 액세스를 제공합니다. 게이트웨이 엔드포인트는
  라우팅 테이블을 통해 S3와 DynamoDB를 서비스합니다. 라우팅 테이블 설계가 허브 네트워크에서 누가 누구에게 도달할 수 있는지를 결정합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
  title: AWS PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - privatelink
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
  title: What is Direct Connect (AWS)
  checked: 2026-12-10
  expect:
  - direct connect
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
한 그룹이 계정 세 개 전반 40개 VPC로 성장합니다. 엔지니어는 VPC 피어링 연결을 손으로 더하며 아무도 네트워크를 그릴 수 없게 되고, 어떤 VPC 쌍은 피어링이 전이적이지 않아 대화할 수 없으며, 공유 보고 데이터베이스는 퍼블릭에 노출하지 않고 모든 VPC에서 도달 가능해야 합니다. 확장하고, 계정을 분할하며, 많은 네트워크에서 프라이빗 서비스 액세스를 제공하는 허브 설계가 필요합니다.
:::

## 알아야 할 핵심 내용

### 리전 허브 라우터로서 Transit Gateway

AWS Transit Gateway는 VPC, VPN 연결, Direct Connect 게이트웨이 및 Connect 연결을 연결하고 Transit Gateway 라우팅 테이블을 이용해 그 사이를 라우팅하는 리전 가상 라우터입니다. 각 연결은 라우팅 테이블 하나와 연결되고, 경로는 VPC 라우팅 테이블에서 전파하거나 정적으로 더할 수 있습니다. 여러 라우팅 테이블은 가상 라우팅 테이블과 비슷한 분할을 만들어 같은 허브에서 프로덕션 연결을 개발 연결과 격리할 수 있습니다. 허브 하나가 피어링 연결 메시를 대체하고, 스포크마다 연결 하나가 필요하며, 라우팅 변경은 한 곳에서 일어납니다. 게이트웨이를 AWS Resource Access Manager로 공유하면 연결이 계정 전반에 동작하며, 중앙 네트워크 계정이 워크로드 계정을 서비스하는 방식입니다.

Transit Gateway에도 설계 작업이 필요합니다. ECMP와 MTU 동작, 상태 저장 어플라이언스를 통한 대칭 검사용 어플라이언스 모드, 라우팅 전파 범위는 기본값을 받아들이지 말고 설계해야 합니다. 경로는 의도한 곳에서만 전파하고, 모든 것을 모든 것과 연결하는 기본 라우팅 테이블은 허브 레이블을 붙인 평탄 네트워킹을 재현합니다. 리전 간 피어링은 AWS 백본을 통해 다른 리전의 Transit Gateway를 연결합니다. 시험은 피어링과 이 허브 모델을 대조합니다. 피어링은 전이 라우팅 없는 직접 쌍 링크이고, Transit Gateway는 중앙 라우팅 거버넌스를 갖춘 전이 허브 라우팅을 제공합니다.

### VPC 피어링 제한과 피어링이 여전히 맞는 경우

VPC 피어링 연결은 두 VPC를 연결하여 그 인스턴스가 하나의 네트워크에 있는 것처럼 프라이빗 주소로 통신하게 합니다. 각 쪽이 자기 경로를 관리하고, 쌍마다 피어링 연결은 하나이며, 전이성은 없습니다. 허브 VPC와 피어링한 VPC A는 세 번째 VPC가 별도로 피어링되어 있지 않으면 그 허브를 통해 세 번째 VPC에 도달할 수 없습니다. 인터넷 게이트웨이와 NAT 같은 엣지 라우팅 경로는 피어링 링크를 통해 지원하지 않습니다. 피어링은 직접 트래픽 요구가 있고 허브 거버넌스 요구가 없는, 한 팀이 소유한 VPC 두 개 같은 소수의 안정적인 쌍에 여전히 맞습니다.

시나리오의 장애 양상은 규모에서의 거버넌스입니다. VPC 40개는 수백 개의 가능한 쌍을 뜻하고, 모든 VPC 라우팅 테이블을 손으로 유지해야 하며, 비전이 놀람이 사고 중에 나타납니다. 이 지점에서 Transit Gateway가 비용과 라우팅 테이블 복잡성을 정당화합니다. 올바른 시험 답은 결정 요인을 명시합니다. VPC 수, 전이 라우팅 필요, 분할 요구, 누가 라우팅 변경을 소유하는지입니다. 링크당 더 단순하다는 이유로 큰 환경에 피어링을 선택하면 링크와 경로 편집의 이차 성장을 무시합니다.

### 많은 네트워크에서 프라이빗 서비스 액세스를 위한 PrivateLink

PrivateLink는 제공자 서브넷의 탄성 네트워크 인터페이스가 뒷받침하는 VPC 엔드포인트 서비스 뒤에 서비스를 노출하고, 소비자는 자기 VPC에 그 서비스를 대상으로 하는 인터페이스 VPC 엔드포인트를 만듭니다. 트래픽은 인터넷 통과, 퍼블릭 IP 또는 NAT 경로 없이 소비자에서 제공자까지 AWS 백본에 머뭅니다. 같은 메커니즘이 AWS 서비스와 서드파티 서비스를 서비스합니다. SaaS 제공업체가 PrivateLink로 앞세운 공유 회계 서비스나 로드 밸런서 기반 내부 애플리케이션도 포함합니다. 엔드포인트 정책과 엔드포인트 인터페이스의 보안 그룹이 어떤 보안 주체와 포트가 연결할 수 있는지를 제어합니다.

PrivateLink는 허브 라우팅과 다른 모양인 제공자 소비자 액세스를 해결합니다. PrivateLink에서는 모든 소비자 VPC가 자기 엔드포인트를 만들고, 제공자는 소비자 네트워크를 라우팅하지 않으며, DNS 이름은 소비자 VPC 엔드포인트 주소로 해석합니다. 이는 SaaS 액세스, 많은 VPC에 제공하는 공유 내부 서비스, 그리고 트래픽이 인터넷을 절대 통과하면 안 되는 규제 액세스에 맞습니다. Amazon S3와 DynamoDB용 게이트웨이 엔드포인트는 더 단순한 형제 메커니즘입니다. 라우팅 테이블 항목이 서비스 트래픽을 AWS 네트워크 내 게이트웨이 엔드포인트로 보내며 엔드포인트 네트워크 인터페이스나 인터페이스 엔드포인트의 시간당 엔드포인트 비용 패턴이 없습니다. 게이트웨이 엔드포인트를 인터페이스 엔드포인트와, 또는 둘 중 하나를 Transit 라우팅과 혼동하는 것은 표준 시험 함정입니다.

## 실무 작동 방식

분할 라우팅 테이블과 함께 스포크 VPC를 네트워크 계정 Transit Gateway에 연결하고 허브로 라우팅하면 안 되는 소비자 VPC용으로 공유 데이터베이스 서비스를 PrivateLink를 통해 게시합니다. 명령 블록은 Transit Gateway VPC 연결을 만듭니다.

```bash
aws ec2 create-transit-gateway-vpc-attachment \
  --transit-gateway-id tgw-0123456789abcdef0 \
  --vpc-id vpc-0123456789abcdef0 \
  --subnet-ids subnet-111aaa,subnet-222bbb \
  --options ApplianceModeSupport=disable
```

1단계: 네트워크 계정에 Transit Gateway를 만들고 Resource Access Manager를 통해 워크로드 계정에 공유합니다. 먼저 라우팅 테이블 분할을 결정합니다. 프로덕션, 비프로덕션 및 공유 서비스 테이블이며 연결별 연결과 설계가 의도한 도달 가능 곳에서만 전파합니다.

2단계: 각 스포크 VPC를 서비스하는 존마다 최소 서브넷 하나에 연결하고, 검사가 대칭 라우팅을 요구하는 곳에 어플라이언스 모드를 의도적으로 설정하며, 각 VPC 라우팅 테이블에 가장 구체적인 접두사를 먼저하여 Transit Gateway 스포크 경로를 더합니다.

3단계: 수동 피어링 메시를 대체합니다. 문서화한 직접 쌍 요구에만 피어링 연결을 유지하고 오래된 피어링 경로를 제거하여 이전 경로가 허브 분할을 우회하지 못하게 합니다.

4단계: 공유 데이터베이스 서비스를 엔드포인트 서비스로 게시합니다. 소비자 계정으로 제한한 엔드포인트 정책을 갖춘 인터페이스 엔드포인트를 소비자 VPC에 만들고 소비자 인스턴스에서 인터넷 경로 없이 서비스가 프라이빗하게 해석되는지 검증합니다.

### 비교

| 메커니즘 | 토폴로지 | 선택하는 경우 |
| --- | --- | --- |
| VPC 피어링 | 직접 쌍, 전이성 없음 | 직접 요구 하나를 갖춘 소수 안정 VPC 쌍 |
| Transit Gateway | 라우팅 테이블을 갖춘 허브 앤 스포크 | 많은 VPC가 전이 분할 라우팅이 필요함 |
| PrivateLink 인터페이스 엔드포인트 | 많은 소비자 VPC에 제공자 서비스 | 라우팅 없는 프라이빗 SaaS 또는 공유 서비스 액세스 |
| S3 및 DynamoDB용 게이트웨이 엔드포인트 | 두 AWS 서비스로 가는 라우팅 테이블 항목 | S3 또는 DynamoDB 트래픽이 인터넷 경로에서 벗어나야 함 |
| Direct Connect 또는 VPN 연결 | 온프레미스 네트워크가 허브에 합류 | 하이브리드 사이트가 VPC처럼 허브 라우팅이 필요함 |

### 검토 예제: 허브 라우팅과 서비스 노출을 의도적으로 선택한다

VPC가 40개인 환경에서 수작업 전체 메시는 새 쌍이 추가될 때마다 운영 부담이 커지고 피어링은 전이적으로 전달되지 않는다. Transit Gateway는 연결과 라우팅 테이블 분할을 중앙화할 수 있지만 테이블이 의도한 경계를 표현해야만 허브가 유용하다. 운영, 비운영, 공유 서비스 라우팅 도메인을 나누고 어떤 연결이 어느 테이블을 사용하는지, 어떤 경로를 전파하거나 명시적으로 추가할지 문서화한다. 대체 경로가 시험되기 전에 오래된 피어링 경로를 제거하면 장애가 날 수 있다. 보고 데이터베이스의 요구는 다르다. 소비자는 공급자 VPC 전체의 IP 연결이 아니라 한 공급자 서비스에 프라이빗 연결이 필요하다. 엔드포인트 서비스를 게시하고 의도된 소비자 계정의 인터페이스 엔드포인트를 승인하며 해당 계정으로 엔드포인트 정책을 제한한다. 대표 소비자 VPC에서 시험하고 승인되지 않은 계정이 연결할 수 없는지 확인한다. 흐름 로그와 연결 라우팅 테이블에서 의도하지 않은 경로를 검토한다. 허브의 전이 역할과 PrivateLink의 서비스별 접근을 별도 제어로 유지하고 수작업 피어링 대신 반복 가능한 온보딩 점검표를 제공한다.

:::predict 분할된 연결이 필요한 마흔 개의 VPC가 있고 모든 계정은 공급자 VPC 전체에 접근하지 않고 보고 데이터베이스 하나에 프라이빗하게 접근해야 한다. 어떤 설계를 검토해야 하는가?
Transit Gateway 라우팅 테이블로 전이적 VPC 연결을 분할하고 승인된 인터페이스 엔드포인트 및 범위가 제한된 엔드포인트 정책을 통해 보고 서비스를 노출한다. 대표 경로와 소비자 접근을 검증하고 대체 연결 검사가 통과한 뒤 기존 피어링 경로를 제거한다.
:::

```oca-lab
{
  "id": "sap-c03-transit-private-service-review",
  "type": "branch",
  "title": "VPC 네트워크 확장과 프라이빗 보고 접근",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "마흔 개의 VPC에 문서화되지 않은 피어링 메시가 있고 새 계정에는 분할된 연결이 필요하다. 먼저 어떤 설계 단계를 진행해야 하는가?",
      "choices": [
        {
          "label": "누락된 모든 VPC 피어링 쌍을 추가하고 메시가 다른 VPC로 트래픽을 전달한다고 가정한다.",
          "verdict": "avoid",
          "outcome": "메시는 운영하기 더 어려워지며 여전히 피어를 통한 전이 라우팅을 제공할 수 없다.",
          "explain": "VPC 피어링은 전이가 없는 직접 쌍 연결이다. 피어를 늘려도 확장 가능한 라우팅 허브나 명확한 보안 도메인은 생기지 않는다."
        },
        {
          "label": "스포크를 연결하기 전에 운영, 비운영, 공유 서비스용 Transit Gateway 라우팅 테이블 도메인을 정의한다.",
          "verdict": "best",
          "outcome": "허브는 각 계정이 참여할 때 검토할 수 있는 명시적 라우팅 경계부터 시작한다.",
          "explain": "Transit Gateway는 허브 앤 스포크 라우팅을 지원하지만 연결과 전파 설정이 분할을 결정한다. 기존 경로를 옮기기 전에 규칙을 정한다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "공유 보고 데이터베이스는 공급자 네트워크를 넓게 노출하지 않고 승인된 소비자 VPC에 서비스를 제공해야 한다. 서비스를 어떻게 제공해야 하는가?",
      "choices": [
        {
          "label": "모든 소비자에서 공급자 VPC로 경로를 전파하고 공급자 서브넷의 모든 목적지를 허용한다.",
          "verdict": "avoid",
          "outcome": "이 경로는 단일 보고 서비스에 필요한 범위보다 넓은 네트워크 접근성을 허용한다.",
          "explain": "요구 사항은 일반 네트워크 접근이 아니라 서비스 접근이다. 엔드포인트 서비스를 사용하고 승인된 소비자 엔드포인트만 접근 가능한지 검증한다."
        },
        {
          "label": "엔드포인트 서비스를 게시하고 의도한 계정의 인터페이스 엔드포인트를 승인하며 정책 범위를 제한한다.",
          "verdict": "best",
          "outcome": "소비자는 프라이빗한 서비스별 접근을 얻고 공급자 VPC는 일반 라우팅 네트워크로 노출되지 않는다.",
          "explain": "PrivateLink는 공급자 VPC에 넓은 라우팅을 요구하지 않고 소비자에게 프라이빗 서비스 접근을 제공한다. 승인과 정책 범위로 사용자를 제한한다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- 피어링이 전이적이라고 가정하고 피어링한 허브 VPC를 통해 스포크 간 트래픽을 라우팅합니다.
- 모든 연결을 Transit Gateway 기본 라우팅 테이블 하나에 두어 모든 것을 모든 것과 연결합니다.
- 요구를 채울 라우팅 항목 게이트웨이 엔드포인트 대신 S3용 인터페이스 엔드포인트를 구축합니다.
- 프로덕션과 비프로덕션 계정 사이의 라우팅 분할 없이 Transit Gateway를 공유합니다.
- Transit Gateway 연결에서 존마다 서브넷 하나를 잊어 존 로컬 도달 가능성을 깹니다.
:::

:::exam-lens 시험 핵심 포인트
- 중앙 분할과 함께 많은 VPC가 전이 라우팅이 필요한 곳에 Transit Gateway를 사용합니다.
- 피어링은 소수 직접 쌍에 예약하고 비전이 제한을 명시합니다.
- 허브 라우팅 없이 많은 소비자 VPC에 서비스를 프라이빗하게 제공하는 데 PrivateLink를 사용합니다.
- VPC 라우팅 테이블 안 S3와 DynamoDB 서비스 트래픽에 게이트웨이 엔드포인트를 사용합니다.
- Transit Gateway 라우팅 테이블을 사후 생각이 아닌 네트워크 정책으로 설계합니다.
:::

## 요약

- Transit Gateway는 분할 라우팅 테이블을 갖춘 허브 라우터입니다.
- 피어링은 쌍만 연결하고 전이적으로 라우팅하지 않습니다.
- PrivateLink는 엔드포인트를 통해 프라이빗 제공자 소비자 액세스를 제공합니다.
- 게이트웨이 엔드포인트는 라우팅 테이블을 통해 S3와 DynamoDB를 서비스합니다.
- 라우팅 테이블 설계가 허브 네트워크에서 누가 누구에게 도달할 수 있는지를 결정합니다.
