---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: ko
title: Azure Private Link service로 서비스 게시
summary: Standard Load Balancer 뒤에 공급자 측 Private Link service를 구축하고, 승인을 관리하며, 소비자 엔드포인트 연결을 계획합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
금융 플랫폼이 여러 Azure 구독의 애플리케이션에서 사용하는 보고 API를 제공합니다. 현재 서비스 팀은 공용 엔드포인트를 게시하고 각 소비자와 액세스 키를 공유합니다. 보안 팀은 각 소비자가 자체 가상 네트워크를 통해 연결하고, 공급자가 모든 연결을 승인하기를 원합니다. Azure Private Link service를 사용해 공급자 측을 설계하고 소비자의 private endpoint 워크플로를 설명하는 것이 여러분의 역할입니다.
:::

## 알아야 할 내용

### 소비자 및 공급자 역할

Azure Private Link는 소비자 가상 네트워크와 지원되는 서비스 간에 사설 연결을 제공합니다. private endpoint는 소비자 가상 네트워크에 생성되는 네트워크 인터페이스이며, 사설 IP 주소를 가집니다. 해당 네트워크의 클라이언트에 서비스를 나타냅니다. 연결은 소비자가 시작합니다. 공급자는 소비자 네트워크로 들어가는 일반 경로를 받지 않으며, 연결은 소비자에서 서비스 방향으로만 이루어집니다.

Azure 플랫폼 서비스의 경우 소비자는 엔드포인트를 만들 때 지원되는 리소스와 대상 하위 리소스를 선택합니다. 조직이나 파트너가 소유한 서비스의 경우 공급자는 Standard Load Balancer 뒤에 Private Link service를 게시할 수 있습니다. 소비자는 서비스 리소스 ID 또는 별칭을 사용해 private endpoint를 만듭니다. 이 모델을 사용하면 모든 소비자 VNet을 피어링하거나 애플리케이션을 공용 서비스로 노출하지 않고도 별도의 소비자 네트워크에서 공급자에 연결할 수 있습니다.

Private Link service는 private endpoint와 같은 리소스가 아닙니다. 공급자가 서비스를 만들고 연결 수락을 제어합니다. 소비자는 엔드포인트를 만들고 로컬 서브넷 배치와 DNS 통합을 제어합니다. 다이어그램과 런북에서 이러한 책임을 구분하세요. 공급자는 별칭 또는 리소스 URI를 별도 채널로 공유하고 요청을 승인할 담당자를 정해야 합니다. 소비자는 액세스를 요청하기 전에 대상이 진짜인지 확인해야 합니다.

### 공급자 서비스 구축

표준 공급자 아키텍처에서는 애플리케이션을 Azure Standard Load Balancer 뒤에 둡니다. Private Link service는 해당 부하 분산 장치의 프런트 엔드 IP 구성과 공급자 서브넷의 NAT IP 구성을 참조합니다. 소비자 트래픽은 NAT 주소 풀에서 온 것처럼 서비스에 표시됩니다. 따라서 애플리케이션은 해당 원본 주소를 Private Link service 경로의 주소로 처리해야 하며, 백엔드에서 원래 클라이언트 주소를 볼 수 있다고 가정해서는 안 됩니다.

서비스를 만들기 전에 NAT 서브넷 용량과 주소 소유권을 계획하세요. Microsoft는 표준 배포에서 서브넷에 NAT IP 주소를 최소 8개 확보할 것을 권장합니다. NAT 주소는 소비자 엔드포인트 주소가 아닙니다. 공급자 측에서 변환된 트래픽에 사용됩니다. 다른 설계에서 주소가 겹치거나 별다른 검토 없이 재사용되지 않도록 하세요. 서비스가 여러 프런트 엔드 구성에 걸쳐 배포되거나 연결량이 많다면 실제 토폴로지에 맞춰 문서화된 확장 및 서브넷 요구 사항을 검토하세요.

서비스를 만들면 Azure가 전역적으로 고유한 별칭을 생성합니다. 승인된 소비자와 해당 별칭 또는 리소스 URI를 공유하세요. 표시 권한과 자동 승인 권한을 신중하게 구성하세요. 서비스가 특정 구독에 서비스 표시 또는 요청을 허용할 수 있으며, 승인은 요청된 연결을 사용할 수 있는 상태로 전환할지 결정합니다. 각 테넌트를 검토해야 할 때는 수동 승인이 유용합니다. 신뢰할 수 있는 구독 집합에 자동 승인을 사용하면 운영 작업을 줄일 수 있지만, 대상 ID로 범위를 제한해야 합니다.

공급자는 들어오는 private endpoint 연결을 확인하고 승인하거나 거부할 수 있습니다. 대기 중이거나 거부된 상태의 엔드포인트는 애플리케이션 트래픽을 전달할 수 없습니다. 승인은 애플리케이션 권한 부여와 같은 의미가 아닙니다. 연결된 뒤에도 애플리케이션은 자체 ID 확인, 토큰, 인증서 또는 기타 제어를 적용해야 합니다. 사설 네트워크에 있다는 사실만으로 호출자가 금융 데이터에 액세스할 자격이 증명되지는 않습니다.

### 소비자 엔드포인트 계획

배포 전에 엔드포인트 네트워크 인터페이스가 위치할 VNet과 서브넷을 선택하세요. 엔드포인트는 해당 VNet과 같은 지역 및 구독에 있어야 합니다. 서브넷 정책과 주소 용량을 확인하세요. 각 엔드포인트는 수명 주기 동안 해당 서브넷의 사설 주소 하나를 사용합니다. 대상 서비스는 특정 스토리지 서비스 엔드포인트처럼 여러 하위 리소스를 노출할 수 있습니다. 잘못된 하위 리소스를 선택하면 유효한 네트워크 인터페이스가 생성되더라도 의도한 애플리케이션 구성 요소에 연결되지 않을 수 있습니다.

소비자는 리소스 ID 또는 별칭, 대상 하위 리소스, 연결 방법, 선택 사항인 요청 메시지를 제공합니다. 소비자에게 공급자 측 연결을 승인할 권한이 없다면 수동 승인 워크플로를 사용하고 메시지에 환경, 워크로드, 연락처 참조를 포함하세요. 생성된 연결 상태를 확인하세요. 승인된 연결만 트래픽을 전송할 수 있습니다.

private endpoint는 해당 VNet, 적절히 피어링된 VNet, VPN 또는 ExpressRoute로 연결된 온-프레미스 환경에서 접근할 수 있습니다. 네트워크 라우팅과 DNS가 모두 작동해야 합니다. 사설 주소가 있다고 해서 클라이언트가 서비스 호스트 이름을 해당 주소로 확인하는 것은 아닙니다. DNS 구성은 함께 제공되는 강의에서 다루지만, 처음부터 엔드포인트 설계에 포함해야 합니다.

### 서비스 엔드포인트와 Private Link service 패턴 비교

| 설계 | 공급자 설정 | 소비자 설정 | 네트워크 결과 |
| --- | --- | --- | --- |
| Azure PaaS 사설 액세스 | 지원되는 Azure 리소스 | 리소스와 하위 리소스를 대상으로 하는 private endpoint | 소비자 VNet의 사설 IP 인터페이스 |
| 조직의 공유 서비스 | Standard Load Balancer 및 Private Link service | 별칭 또는 리소스 ID를 사용하는 private endpoint | 공급자 서비스로 향하는 소비자 사설 경로 |
| 서비스 엔드포인트 | 서브넷에서 서비스 엔드포인트를 사용하도록 설정하고 서비스 방화벽을 업데이트 | 엔드포인트 NIC 또는 공급자 승인 없음 | VNet ID로 Azure 네트워크를 통해 서비스 공용 엔드포인트에 연결 |
| VNet 피어링 | VNet 주소 공간 및 피어링 정책 | 두 네트워크의 피어 관계 | 피어링된 VNet 간 네트워크 수준 연결 |

공급자가 독립된 연결을 통해 여러 소비자 VNet에 자체 서비스를 사설로 제공해야 한다면 Private Link service를 사용하세요. 요구 사항이 서브넷 ID로 제어되는 지원 Azure 서비스 액세스이고 사설 IP 엔드포인트가 필요하지 않다면 서비스 엔드포인트를 사용하세요. 광범위한 라우팅 액세스가 의도된 경우 네트워크 간 연결에는 피어링을 사용하세요. 이러한 패턴은 서로 다른 신뢰 및 라우팅 문제를 해결합니다.

## 실제 작동 방식

금융 서비스 공급자는 `vnet-provider`를 사용하고, 애플리케이션은 Standard Load Balancer `slb-reporting` 뒤에 있습니다. 애플리케이션은 부하 분산 장치 백엔드 포트에서 수신 대기합니다. 공급자는 사용할 부하 분산 장치 프런트 엔드와 전용 NAT 서브넷을 지정해 Private Link service를 만듭니다. 팀은 NAT 주소를 충분히 할당하고 공급자 경로와 겹치지 않는지 확인한 다음, 새 테넌트에 수동 승인이 필요하도록 서비스를 구성합니다.

서비스 소유자는 생성된 별칭을 복사해 소비자 온보딩 티켓에 넣습니다. 소비자 엔지니어는 공급자가 승인한 채널을 통해 별칭을 확인하고, `vnet-finance-app`에 private endpoint를 만들며, 문서화된 대상 하위 리소스를 선택하고 다음과 같은 요청 메시지를 제공합니다. `finance-prod reporting API change 1842`. 공급자는 승인하기 전에 구독, 요청자, 대상 환경을 확인합니다. 두 팀은 연결 상태가 승인됨으로 바뀌고 엔드포인트 프로비저닝이 완료될 때까지 기다립니다.

공급자는 백엔드 상태와 애플리케이션 권한 부여를 확인합니다. 소비자는 이름 확인을 검증하고 평소 사용하는 서비스 호스트 이름으로 API를 엽니다. DNS 기반 장애 조치와 인증서 이름 동작을 우회하게 되므로 호스트 이름을 하드 코딩한 IP로 바꾸지 않습니다. 소비자 테스트는 private endpoint로 라우팅할 수 있는 VNet 또는 연결된 네트워크에서 시작해야 합니다.

제대로 된 승인 기록에는 엔드포인트 리소스 ID, 대상 리소스, 하위 리소스, 사설 IP, DNS 결과, 승인 상태, 공급자 NAT 범위, 인증된 애플리케이션 요청 성공 여부가 포함됩니다. 또한 승인되지 않은 엔드포인트가 연결할 수 없음을 보여주는 부정 테스트도 포함됩니다. 공급자는 연결 요청을 모니터링하고 오래되었거나 알 수 없는 요청을 거부합니다. 소비자 환경을 폐기할 때는 두 팀이 엔드포인트 제거와 연결 정리를 조율합니다.

간단한 네트워크 개요는 다음과 같습니다.

```text
소비자 앱 -> 소비자 프라이빗 엔드포인트 IP -> Private Link 패브릭
             -> 공급자 NAT IP -> Standard Load Balancer -> 서비스 인스턴스
```

화살표는 연결 방향을 나타냅니다. 공급자가 소비자의 VNet으로 세션을 시작할 수 있다는 뜻은 아닙니다. 보안 검토자가 백엔드에서 원래 소비자 원본 주소를 요구하면 공급자 측 NAT 동작을 설명하고, 추적을 위해 애플리케이션 ID 또는 별도로 지원되는 클라이언트 ID 신호를 사용하세요.

:::predict 소비자 비공개 엔드포인트에 비공개 IP가 있고 클라이언트도 서비스 이름을 해당 주소로 확인하지만 공급자 연결 상태는 Pending이다. 애플리케이션 팀이 먼저 서비스 리스너를 조사해야 하는가?
먼저 양쪽 소유자와 공급자 측 승인 및 엔드포인트 프로비저닝을 확인한다. 소비자 측 네트워크 인터페이스와 DNS 응답이 있어도 Pending 승인은 연결을 사용할 수 없다는 뜻이다. 승인된 채널로 요청 리소스, 구독, 대상 환경을 확인한다. 승인 후 인증된 애플리케이션 요청을 테스트하고 연결 상태를 수락 증거로 보존한다.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "공급자 승인 및 소비자 권한 확인",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "소비자 엔드포인트에는 비공개 IP가 있고 DNS도 확인되지만 공급자 연결은 Pending이다. 온보딩 담당자는 먼저 무엇을 확인해야 하는가?",
      "choices": [
        {
          "label": "공급자와 대상 리소스 및 구독을 확인하고 승인받은 뒤 연결이 프로비저닝될 때까지 기다린다.",
          "verdict": "best",
          "outcome": "연결은 애플리케이션 테스트 전에 공급자가 정한 승인 경계를 거친다.",
          "explain": "서비스 게시 및 연결 수락은 공급자가 제어한다. 소비자 측 네트워크 인터페이스와 DNS 응답만으로 연결 사용 가능성이 입증되지는 않는다.",
          "next": "second"
        },
        {
          "label": "애플리케이션이 즉시 서비스에 닿도록 엔드포인트를 공용 경로로 바꾼다.",
          "verdict": "avoid",
          "outcome": "공급자 요청이 해결되지 않은 상태에서 소비자가 의도된 비공개 서비스 연결을 우회한다.",
          "explain": "Pending 요청은 승인된 연결이 아니다. 승인된 채널로 대상 리소스와 요청자를 확인하고 공급자 승인 및 프로비저닝을 기다린다."
        }
      ]
    },
    "second": {
      "prompt": "연결이 Approved이고 API 요청은 서비스에 도달하지만 권한 오류가 반환된다. 두 팀은 다음에 무엇을 확인해야 하는가?",
      "choices": [
        {
          "label": "비공개 IP 연결은 클라이언트가 신뢰된다는 뜻이므로 대기 중인 모든 소비자 요청을 승인한다.",
          "verdict": "avoid",
          "outcome": "확인되지 않은 소비자에게 경로가 열릴 수 있지만 애플리케이션 권한 오류는 해결되지 않는다.",
          "explain": "비공개 네트워크 위치가 호출자 신원이나 권한을 증명하지 않는다. 의도된 연결만 승인하고 애플리케이션 권한은 별도로 적용한다."
        },
        {
          "label": "요청에 대한 애플리케이션 ID 및 권한 결정을 검토하고 비공개 엔드포인트 경로는 그대로 유지한다.",
          "verdict": "best",
          "outcome": "팀은 네트워크 연결과 서비스의 애플리케이션 액세스 결정을 분리한다.",
          "explain": "Private Link는 비공개 연결을 제공하지만 애플리케이션 권한을 부여하지 않는다. 네트워크 액세스를 확대하지 말고 호출자 ID와 서비스 권한을 검증한다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- 공급자 리소스를 private endpoint라고 부르는 경우입니다. 공급자는 Private Link service를 게시하고, 소비자는 private endpoint를 만듭니다.
- 표준 Private Link service 아키텍처에서 Basic Load Balancer를 사용하는 경우입니다. 문서화된 서비스 경로에는 Standard Load Balancer가 필요합니다.
- NAT IP를 소비자 엔드포인트 주소로 취급하는 경우입니다. NAT IP는 공급자 측에서 변환된 원본 주소입니다.
- 대기 중인 승인이 트래픽을 차단한다는 점을 잊는 경우입니다. 양쪽에서 연결 상태를 확인하세요.
- 공급자가 소비자에게 연결을 시작할 수 있다고 가정하는 경우입니다. 단방향 연결은 소비자가 시작합니다.
- 사설 연결을 유일한 권한 부여 제어로 사용하는 경우입니다. 애플리케이션 ID와 최소 권한 원칙도 적용하세요.
:::

:::exam-lens 시험 중점
- 공급자 측 Private Link service와 소비자 측 private endpoint를 구분합니다.
- 표준 서비스 아키텍처에서 Standard Load Balancer와 공급자 NAT 서브넷을 식별합니다.
- 소비자 연결에 별칭 또는 리소스 ID와 올바른 대상 하위 리소스를 사용합니다.
- 대기 중, 승인됨, 거부됨, 연결 끊김 연결 상태를 해석합니다.
- 필요한 범위와 신뢰 경계에 따라 Private Link service, 서비스 엔드포인트, VNet 피어링을 선택합니다.
:::

## 요약

- Private Link service를 사용하면 공급자가 소비자 VNet에 자체 서비스를 사설로 제공할 수 있습니다.
- 표준 배포에서는 Standard Load Balancer와 공급자 측 NAT IP 구성을 사용합니다.
- 소비자는 리소스 ID 또는 별칭으로 연결을 시작하고 private endpoint를 만듭니다.
- 공급자는 요청 승인을 제어하며, 사용자 권한 부여는 애플리케이션이 계속 담당합니다.
- 프로덕션 배포 전에 주소 용량, 대상 하위 리소스, 라우팅, DNS를 계획합니다.
