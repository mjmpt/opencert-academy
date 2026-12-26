---
id: az700-l-delivery-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: ko
title: 트래픽 관리자와 게이트웨이 부하 분산 장치를 사용해 서로 다른 트래픽 전달 경로 구성
summary: 글로벌 애플리케이션에는 DNS 엔드포인트 선택을, 인라인 검사를 위한 투명한 어플라이언스 체인 연결에는 네트워크 경로 삽입을 선택한 뒤 상태 확인과 장애 조치 동작을 계획합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
  title: Traffic Manager routing methods (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Each Traffic Manager profile applies one routing method
  - determines which endpoint to return in the DNS response
  - Priority routing when you want to use
  - Weighted traffic-routing method allows you to distribute traffic evenly
- url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
  title: Gateway Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - designed for high performance and high availability scenarios
  - high availability scenarios with third-party Network Virtual Appliances
  - provides the bump-in-the-wire technology you need to
  - maintains flow stickiness to a specific instance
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
한 미디어 회사는 두 지역의 웹 플랫폼을 운영하며 데이터센터에서 Azure로 제어된 마이그레이션을 원합니다. 별도로 보안 팀은 애플리케이션 경로를 변경하지 않고 공급업체 방화벽 어플라이언스를 통해 공용 애플리케이션의 트래픽을 검사해야 합니다. 두 요청 모두 부하 분산처럼 들리지만, 실제로는 DNS 응답 선택과 투명한 네트워크 어플라이언스 체인 연결이라는 서로 다른 두 가지 메커니즘이 필요합니다.
:::

## 알아야 할 내용

### Traffic Manager는 DNS 응답을 반환합니다

Azure Traffic Manager는 DNS 기반 트래픽 분산 서비스입니다. 클라이언트가 프로필 이름을 확인하면 DNS 응답에 엔드포인트가 지정됩니다. Traffic Manager는 패킷 경로에 위치하지 않으며 이후 HTTP 또는 TCP 세션을 프록시하지도 않습니다. 클라이언트는 엔드포인트 주소를 받으면 해당 서비스에 직접 연결합니다. 이 차이는 프라이빗 엔드포인트, TLS, 캐싱, 장애 조치에 대한 기대치에 영향을 줍니다. DNS 결정은 새 연결에 영향을 줄 수 있지만 이미 설정된 TCP 세션을 다른 지역으로 옮길 수는 없습니다.

프로필은 한 번에 하나의 라우팅 방법을 사용합니다. 우선순위 방식은 상태가 정상인 엔드포인트 중 우선순위가 가장 높은 엔드포인트를 반환하므로 활성-대기 장애 조치에 적합합니다. 가중치 방식은 구성된 가중치에 따라 엔드포인트를 선택하며 점진적 배포나 트래픽 이동을 지원합니다. 성능 방식은 DNS 쿼리의 위치와 구성된 Azure 지역을 기준으로 엔드포인트를 선택합니다. 지리적 방식은 현지화 또는 데이터 상주 요구 사항을 위해 쿼리 위치를 엔드포인트에 매핑합니다. 다중값 방식은 상태가 정상인 여러 IP 엔드포인트를 반환하고, 서브넷 방식은 원본 IP 범위를 선택된 엔드포인트에 매핑합니다. 하나의 방법으로 충분하지 않은 경우 중첩 프로필을 조합해 사용할 수 있습니다.

DNS 캐싱은 관찰되는 분포에 영향을 줍니다. 재귀 확인자와 클라이언트 장치는 DNS TTL 동작에 따라 응답을 캐시합니다. 가중치 프로필이라고 해서 각 HTTP 요청을 독립적으로 표본 추출한다는 의미는 아닙니다. 따라서 하나의 재귀 확인자 뒤에 소수의 사용자가 있는 경우, 실제 분포가 구성된 가중치와 다를 수 있습니다. DNS 응답과 실제 클라이언트 동작을 기준으로 측정을 계획하고, 캐시와 장기 연결이 결과에 영향을 주는 상황에서 정확한 요청 비율을 보장하지 마세요.

엔드포인트 모니터링은 구성된 프로토콜과 포트, 그리고 HTTP 또는 HTTPS의 경우 경로를 확인합니다. 성능이 저하된 엔드포인트는 응답에서 제외되고, 프로필의 방법에 따라 사용 가능한 대체 엔드포인트가 반환됩니다. HTTPS 모니터링은 인증서가 있는지 확인하지만 신뢰 체인이나 호스트 이름은 검증하지 않습니다. 상태 확인 프로브가 성공해도 전체 사용자 워크플로가 성공한다는 뜻은 아닙니다. 서비스 준비 상태를 나타내는 가벼운 엔드포인트를 선택하고 방화벽 규칙에서 모니터링 원본을 허용해야 합니다.

### Gateway Load Balancer는 어플라이언스를 체인으로 연결합니다

Gateway Load Balancer는 지원되는 타사 네트워크 가상 어플라이언스(NVA)를 트래픽 경로에 통합합니다. 일반적인 역할로는 방화벽 검사, 침입 방지, 패킷 분석, 트래픽 미러링이 있습니다. 소비자 리소스는 Gateway Load Balancer 프런트 엔드를 참조합니다. 이 체인 연결을 통해 애플리케이션 팀이 Gateway Load Balancer 자체에 대한 사용자 정의 경로를 추가하지 않아도 어플라이언스 계층을 거쳐 트래픽을 전달할 수 있습니다.

이 서비스는 특정 어플라이언스 인스턴스에 흐름을 연결해 흐름 대칭성을 유지합니다. 상태 저장 방화벽은 대화의 양방향 트래픽이 동일한 인스턴스를 통과해야 하는 경우가 많으므로 중요합니다. Gateway Load Balancer는 서비스와 어플라이언스 풀 사이에서 VXLAN 캡슐화를 사용합니다. NVA는 터널 인터페이스와 지원되는 트래픽 동작에 맞게 설계해야 합니다. 체인 연결은 단순히 다른 프런트 엔드 부하 분산 규칙을 추가하는 것이 아니며, 자체적으로 애플리케이션 콘텐츠를 검사하지도 않습니다. 선택된 NVA가 검사 기능을 제공합니다.

Gateway Load Balancer는 지역 또는 지역 간 Load Balancer와 다릅니다. NVA를 서비스 경로에 삽입하는 것이 주된 역할입니다. 호스트 또는 경로별 라우팅이 가능한 HTTP 인식 리버스 프록시인 Application Gateway와도 다릅니다. Gateway Load Balancer를 사용해 웹 워크로드를 여러 지역에 분산하지 말고, Traffic Manager를 사용해 모든 패킷을 투명한 인라인 어플라이언스로 강제 전달하지 마세요.

### 서비스 비교

| 요구 사항 | 서비스 | 결정 지점 |
| --- | --- | --- |
| DNS 클라이언트에 지역 엔드포인트 선택 | Traffic Manager | 라우팅 방법 및 엔드포인트 상태 |
| 지역 백 엔드 간 TCP 또는 UDP 흐름 분산 | Load Balancer | 프런트 엔드, 규칙, 풀 및 프로브 |
| 지원되는 타사 NVA를 인라인으로 삽입 | Gateway Load Balancer | 소비자 체인 연결 및 어플라이언스 터널 지원 |
| 호스트 이름 또는 URL 경로 기준 HTTPS 라우팅 | Application Gateway | 수신기 및 요청 라우팅 규칙 |
| 지역 장애 중 새 사용자 이동 | Traffic Manager 또는 지역 간 LB | DNS 선택과 Layer 4 글로벌 프런트 엔드 중 선택 |

## 실제 작동 방식

회사에는 공용 웹 엔드포인트로 `east.contoso.example`과 `west.contoso.example`이 있습니다. 마이그레이션 중에는 DNS 응답의 10 percent가 사용자를 Azure 엔드포인트로 보내고 나머지는 기존 데이터센터로 보내기를 원합니다. 운영자는 두 엔드포인트를 모두 활성화하고 확인한 가중치 프로필을 만들고, 의도한 응답 선호도를 반영하는 가중치를 할당한 뒤, 안정적인 준비 상태 경로로 상태 확인을 설정합니다. 그런 다음 Azure 비중을 높이기 전에 여러 재귀 확인자에서 실제 DNS 응답을 비교합니다.

계획된 유지 관리에는 대신 우선순위 프로필을 사용할 수 있습니다. 프로덕션 엔드포인트에 가장 높은 우선순위를 할당하고 백업에는 그다음 우선순위를 할당합니다. 성능이 저하된 기본 엔드포인트가 새 DNS 쿼리에 반환되지 않도록 엔드포인트 모니터링을 활성화합니다. 변경 계획에는 캐시된 응답이 반영되어야 합니다. 확인자가 레코드를 새로 고칠 때까지 사용자가 이전에 반환된 엔드포인트에 계속 연결할 수 있습니다. TTL을 낮추면 이후 전환에 도움이 될 수 있지만, 기존 캐시 값이 만료될 시간을 확보하도록 미리 변경해야 합니다.

보안 플랫폼 팀은 NVA 스케일 세트와 Gateway Load Balancer를 배포합니다. 공용 애플리케이션 프런트 엔드는 Gateway Load Balancer 프런트 엔드에 체인 연결되도록 구성합니다. 어플라이언스 팀은 인스턴스가 필요한 캡슐화 트래픽을 처리하고, 예상된 원본 정보를 유지하며, 양방향 트래픽을 동일한 어플라이언스 인스턴스로 전달하는지 검증합니다. 통제된 테스트에서는 알려진 흐름을 전송하고 어플라이언스 원격 분석에서 검사가 확인되는지 확인한 뒤, 애플리케이션 응답이 대칭 경로를 통해 돌아오는지 검증합니다.

운영 인계에서는 각 상태 신호의 소유자를 명확히 합니다. 애플리케이션 소유자는 준비 상태 엔드포인트를 관리합니다. 네트워크 팀은 DNS 프로필 구성과 엔드포인트 모니터링을 관리합니다. 보안 팀은 공급업체 제품의 어플라이언스 용량, 시그니처 업데이트, 페일 오픈 또는 페일 클로즈 정책 결정을 관리합니다. 이러한 경계를 정하면 DNS 상태 확인이 인라인 방화벽의 상태를 입증하는 것으로 오인되는 일을 막을 수 있습니다.

:::predict 가중치가 설정된 Traffic Manager 프로필은 DNS 응답 중 일부만 새 Azure 엔드포인트로 보내도록 구성했지만 테스트 사무실은 계속 이전 데이터센터로 연결된다. 엔드포인트는 정상이다. 운영자는 가중치를 바꾸기 전에 무엇을 확인해야 하는가?
여러 재귀 DNS 리졸버를 통해 반환되는 DNS 응답과 사무실 클라이언트가 관찰하는 TTL 및 캐시 상태를 확인한다. Traffic Manager는 DNS에서 엔드포인트 정보를 반환하며 각 요청을 프록시하거나 기존 세션을 재분배하지 않는다. 다수 클라이언트에 응답하는 한 리졸버가 이전 응답을 보유할 수 있으므로 정상 엔드포인트와 구성된 가중치만으로 모든 요청이나 사무실이 즉시 예상 비율을 얻는다고 보장할 수 없다. 프로필 방식, 엔드포인트 상태 및 모니터링 구성이 올바른지 확인한 뒤 새 DNS 응답을 실제 클라이언트 연결과 비교한다. 지역 유지보수에서는 변경 시간대에 캐시된 응답과 기존 연결을 고려한다. 차이가 DNS 캐싱, 리졸버 위치 또는 엔드포인트 선택 중 무엇 때문인지 파악한 후에만 가중치를 변경한다.
:::
```oca-lab
{
  "id": "az700-delivery1b-dns-routing-v1",
  "type": "branch",
  "title": "DNS 트래픽 선택 확인",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "가중치가 설정된 Traffic Manager 프로필은 정상이지만 여러 사무실 클라이언트가 여전히 이전 엔드포인트에 연결된다. 운영자는 먼저 무엇을 비교해야 하는가?",
      "choices": [
        {
          "label": "사무실 리졸버별 DNS 응답과 TTL 동작을 비교한다.",
          "verdict": "best",
          "outcome": "팀은 캐시되었거나 고르지 않은 리졸버 응답을 식별할 수 있다.",
          "explain": "Traffic Manager는 DNS 응답을 반환하며 리졸버 캐시는 관찰되는 분포에 영향을 준다.",
          "next": "failover"
        },
        {
          "label": "각 요청을 Azure로 강제하기 위해 백엔드 Load Balancer 규칙을 변경한다.",
          "verdict": "avoid",
          "outcome": "DNS 선택 문제를 해결하지 않은 채 패킷 경로 설정을 변경한다.",
          "explain": "Traffic Manager는 후속 연결을 프록시하지 않는다."
        }
      ]
    },
    "failover": {
      "prompt": "주 엔드포인트가 이제 성능 저하 상태로 보고된다. 변경 담당자는 장애 조치 시점에 대해 사용자에게 무엇을 안내해야 하는가?",
      "choices": [
        {
          "label": "새 DNS 응답은 정상 대체 엔드포인트를 우선할 수 있지만 캐시된 응답과 기존 세션은 유지될 수 있다.",
          "verdict": "best",
          "outcome": "유지보수 계획은 리졸버 캐시와 활성 연결을 고려한다.",
          "explain": "DNS 선택은 이후의 이름 확인 및 연결에 영향을 주며 이미 설정된 세션에는 영향을 주지 않는다."
        },
        {
          "label": "모든 활성 TCP 세션이 즉시 백업으로 이동한다.",
          "verdict": "avoid",
          "outcome": "계획이 DNS에서 수행하지 않는 패킷 이동을 약속한다.",
          "explain": "Traffic Manager는 패킷 경로에 있지 않다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 실수
- Traffic Manager를 리버스 프록시로 취급합니다. Traffic Manager는 DNS 응답을 반환하고, 클라이언트는 엔드포인트에 직접 연결합니다.
- 가중치 라우팅이 모든 요청을 제어한다고 기대합니다. DNS 캐싱과 지속적인 세션이 관찰되는 비중에 영향을 줍니다.
- HTTPS 모니터링을 인증서 검증으로 간주합니다. Microsoft 문서에 따르면 프로브는 인증서의 유무를 확인하지만 유효성은 검사하지 않습니다.
- DNS 장애 조치가 활성 연결을 이동한다고 가정합니다. 장애 조치는 이후의 DNS 쿼리와 연결을 위한 엔드포인트 선택에 영향을 줍니다.
- 투명한 NVA 삽입 대신 일반적인 지역 분산에 Gateway Load Balancer를 선택합니다.
- 상태 저장 어플라이언스를 우회해 한 방향의 트래픽을 라우팅합니다. 프로덕션에 체인 연결하기 전에 대칭 흐름 처리와 어플라이언스 상태를 검증하세요.
:::

:::exam-lens 시험 중점 사항
- DNS 기반 엔드포인트 선택을 패킷 프록시 및 Layer 4 분산과 구분합니다.
- 우선순위, 가중치, 성능, 지리적, 다중값, 서브넷 라우팅을 요구 사항에 맞게 선택합니다.
- 장애 조치를 설명할 때 엔드포인트 모니터링과 DNS 캐싱을 고려합니다.
- Gateway Load Balancer가 타사 NVA를 투명하게 삽입하는 서비스임을 식별합니다.
- Gateway Load Balancer 설계에서 어플라이언스 대칭성과 VXLAN 터널 고려 사항을 인식합니다.
:::

## 요약

- Traffic Manager는 DNS 응답에 표시할 엔드포인트를 선택합니다.
- 프로필은 하나의 라우팅 방법을 사용하며, 여러 방법을 조합하려면 중첩 프로필을 사용할 수 있습니다.
- 상태 모니터링과 DNS 캐싱은 장애 조치 시점과 관찰되는 분포에 영향을 줍니다.
- Gateway Load Balancer는 지원되는 어플라이언스를 트래픽 경로에 체인으로 연결합니다.
- 상태 저장 검사를 위해서는 대칭 흐름과 어플라이언스에 맞는 터널 구성이 필요합니다.
- 결정이 이루어지는 지점에 따라 서비스를 선택합니다. DNS, Layer 4, HTTP 또는 인라인 어플라이언스 경로가 해당 지점입니다.
