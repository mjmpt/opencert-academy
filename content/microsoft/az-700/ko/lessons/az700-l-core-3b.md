---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: ko
title: 지원되는 NVA와 동적으로 경로를 교환하고 선택한 서브넷에 관리형 아웃바운드 원본 주소 변환을 제공하기
summary: 지원되는 NVA와 동적으로 경로를 교환하고 선택한 서브넷에 관리형 아웃바운드 원본 주소 변환을 제공합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
한 미디어 회사는 Azure 워크로드와 경로를 교환하는 허브 네트워크 가상 어플라이언스 두 대를 운영합니다. 유지 관리 시간이 다가오자 네트워크 팀은 각 어플라이언스의 정적 경로 관리를 중단하려고 합니다. 별도의 애플리케이션 서브넷에는 공급업체 허용 목록에 등록할 예측 가능한 아웃바운드 원본 주소가 필요합니다. Azure Route Server가 어디에 적합한지, 두 번째 요구 사항을 NAT Gateway로 해결할 수 있는지 결정해야 합니다.
:::

## 알아야 할 내용

### Azure Route Server는 경로를 교환합니다

Azure Route Server는 가상 네트워크 어플라이언스와 Azure 가상 네트워크 간의 동적 라우팅을 지원하는 관리형 서비스입니다. 지원되는 네트워크 가상 어플라이언스와 경로를 교환하는 데 Border Gateway Protocol (BGP)을 사용합니다. 어플라이언스는 Route Server에 프리픽스를 광고하고, Route Server는 Azure 가상 네트워크 경로를 어플라이언스에 광고할 수 있습니다. 연결된 네트워크의 프리픽스가 바뀔 때 어플라이언스의 경로 목록을 수동으로 관리할 필요가 줄어듭니다.

Route Server는 제어 평면 경로 교환 서비스입니다. 패킷을 검사하거나 트래픽을 필터링하지 않으며, 인터넷 이그레스 변환을 제공하거나 방화벽을 대체하지도 않습니다. 트래픽 전달과 보안 정책은 계속 NVA가 담당합니다. BGP를 통해 학습한 경로는 경로 집합에 영향을 줄 수 있지만, 데이터 평면에서 트래픽을 전달하려면 유효한 다음 홉, 어플라이언스의 전달 기능, 호환되는 서브넷 경로 선택이 필요합니다.

일반적인 설계에서는 허브 VNet에 Route Server와 NVA를 배치합니다. 어플라이언스는 BGP를 사용해 Route Server와 피어링합니다. 설계 시 어플라이언스 공급업체가 지원하는 BGP 구성과 Azure Route Server의 배포 요구 사항을 고려해야 합니다. 배포에는 필요한 주소 크기와 서비스 제약 조건을 충족하는 AzureRouteServerSubnet이라는 전용 서브넷이 필요합니다. 해당 서브넷에 관련 없는 워크로드를 배치하지 마세요. 허브 주소 범위를 할당하기 전에 현재 배포 요구 사항을 확인하세요.

NVA가 Azure VNet 경로를 동적으로 학습해야 하거나 Azure가 NVA에서 광고하는 경로를 학습해야 할 때 Route Server가 유용합니다. 모든 허브 앤 스포크 설계에 자동으로 필요한 것은 아닙니다. 변경이 적고 토폴로지가 작다면 UDR을 사용하는 편이 더 단순할 수 있습니다. 프리픽스나 어플라이언스가 자주 바뀌는 동적 토폴로지는 NVA가 필요한 BGP 동작을 지원하는 경우 경로 교환의 이점을 얻을 수 있습니다.

### NAT Gateway는 아웃바운드 원본 주소 변환을 제공합니다

Azure NAT Gateway는 서브넷에 아웃바운드 연결을 제공하는 관리형 서비스입니다. 아웃바운드 흐름에 원본 네트워크 주소 변환을 적용하고, 연결된 공용 IP 주소 또는 공용 IP 프리픽스를 외부 원본 주소로 사용합니다. 외부 서비스가 허용 목록 등록을 위해 안정적인 원본 주소 집합을 요구할 때 유용합니다. 서브넷 연결에 따라 어떤 워크로드 트래픽이 NAT Gateway를 사용하는지 결정됩니다.

NAT Gateway는 요청하지 않은 인바운드 연결을 허용하지 않습니다. 부하 분산 장치나 인바운드 방화벽이 아니며, VPN Gateway를 대체하지도 않습니다. 임의의 경로를 통해 NVA로 트래픽을 보내지도 않습니다. 라우팅과 아웃바운드 변환은 서로 관련되어 있지만 별개의 결정입니다. 경로는 다음 홉을 결정하고, NAT Gateway는 연결된 서브넷에서 지원되는 트래픽에 아웃바운드 변환을 제공합니다.

NAT Gateway는 여러 공용 IP 주소나 프리픽스를 사용해 아웃바운드 SNAT 용량을 제공할 수 있습니다. 이 경우 외부에서 보이는 원본 주소 집합이 명확해지지만, 연결된 파트너는 할당된 모든 주소를 허용 목록에 등록해야 합니다. 주소 안정성이 중요하다면 나중에 팀이 연결을 해제할 수 있는 주소에 의존하지 마세요. 연결된 공용 IP 리소스를 변경하기 전에 소유권을 문서화하고 파트너의 허용 목록을 업데이트하세요.

서브넷에 여러 이그레스 방식이 있다면 어떤 방식이 해당 흐름을 제어하는지 확인하세요. Azure 문서에서는 NAT Gateway가 서브넷과 연결된 경우 이를 우선적인 아웃바운드 방식으로 설명합니다. 다이어그램만 보고 실제 경로를 추정하지 마세요. 경로 테이블, 서브넷 연결, 방화벽 요구 사항, 대상에서 관찰한 원본 주소를 확인하세요. 정책상 중앙 집중식 검사가 필요하다면 의도한 방화벽 아키텍처를 통해 트래픽을 보내고, NAT Gateway를 워크로드 서브넷이나 다른 이그레스 지점 중 어디에 둘지 확인하세요.

### 전달 문제에 따라 선택하기

Route Server는 Azure와 NVA 간의 동적 경로 교환을 처리합니다. NAT Gateway는 아웃바운드 원본 주소 변환과 확장 가능한 SNAT를 처리합니다. 방화벽은 정책 검사와 필터링을 담당합니다. VPN 또는 ExpressRoute Gateway는 외부 네트워크에 대한 사설 연결을 제공합니다. 이 서비스들은 함께 사용할 수 있지만, 요구 사항에 network라는 단어가 있다는 이유만으로 서비스를 선택해서는 안 됩니다.

| 요구 사항 | 적합한 서비스 또는 기능 | 제공하지 않는 기능 |
| --- | --- | --- |
| NVA와 동적으로 경로 교환 | BGP를 사용하는 Azure Route Server | 패킷을 검사하거나 원본 주소를 변환하지 않음 |
| 서브넷에 예측 가능한 아웃바운드 공용 원본 주소 제공 | 공용 IP 리소스를 사용하는 NAT Gateway | 새 인바운드 흐름을 허용하거나 애플리케이션 트래픽을 필터링하지 않음 |
| 트래픽을 검사하고 허용 또는 거부 | 방화벽 또는 구성된 NVA | 라우팅 구성 없이 모든 경로를 자동으로 광고하지 않음 |
| 사이트 네트워크에 사설로 연결 | VPN 또는 ExpressRoute Gateway | 인터넷 액세스를 위한 일반 아웃바운드 SNAT 풀을 제공하지 않음 |

## 실제 작동 방식

미디어 회사는 허브 및 워크로드 네트워크에 10.50.0.0/16을 사용합니다. NVA 공급업체는 BGP를 지원하며 지사 요약 경로를 광고합니다. 엔지니어는 허브의 전용 Route Server 서브넷에 Route Server를 배포하고, 어플라이언스의 BGP 피어를 구성한 다음, 예상한 Azure 및 지사 프리픽스가 양쪽에 표시되는지 확인합니다. 그런 다음 테스트 워크로드 NIC의 유효 경로를 확인해 지사 대상에 어떤 다음 홉이 선택되는지 검증합니다.

아웃바운드 애플리케이션에는 다른 요구 사항이 있습니다. 공급업체는 승인된 공용 원본 주소에서 오는 트래픽만 허용합니다. 팀은 Standard 공용 IP 또는 공용 IP 프리픽스를 만들고, NAT Gateway를 만든 뒤, 주소 리소스를 연결하고, NAT Gateway를 애플리케이션 서브넷에 연결합니다. 애플리케이션에서 수행한 제어된 테스트로 공급업체가 확인하는 공용 원본 주소를 검증합니다. 팀은 프로덕션 워크로드를 옮기기 전에 해당 값을 허용 목록 티켓에 기록합니다.

CLI 워크플로를 사용해 NAT Gateway 리소스를 만들 수 있습니다. 이름과 지역은 배포 계획과 일치해야 합니다.

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

엔지니어는 포털에서 리소스 연결을 검증하고 실제 아웃바운드 연결을 테스트합니다. NAT Gateway를 만들었다고 해서 올바른 서브넷이 이를 사용하거나, 방화벽 정책이 연결을 허용하거나, 서드파티 허용 목록이 업데이트된 것은 아닙니다. 이 항목들은 각각 별도의 승인 확인 사항입니다.

Route Server의 경우 NVA에서 BGP 피어링 상태와 광고된 경로를 확인합니다. 그런 다음 Azure에서 학습한 경로와 대상 서브넷에 있는 VM의 유효 경로를 확인합니다. 경로가 있지만 트래픽이 실패한다면 BGP를 반복해서 변경하지 말고 NVA의 트래픽 전달과 방화벽 정책을 확인하세요. 정적 UDR이 의도한 학습 경로를 덮어쓰는 경우 경로 설계를 신중하게 수정하고 반환 방향도 다시 테스트하세요.

변경 기록에서는 제어 평면 증거와 데이터 평면 증거를 구분해야 합니다. BGP 세션이 established 상태라는 것은 라우팅 인접성이 형성되었다는 뜻이지 애플리케이션에 도달할 수 있다는 뜻은 아닙니다. NAT Gateway 연결은 서브넷 구성을 입증하지만 애플리케이션 연결의 성공을 입증하지는 않습니다. 롤백 시 명확한 기준이 있도록 변경 시간 동안 경로 출력, 어플라이언스 로그, 관찰된 이그레스 주소를 수집하세요.

:::predict 두 허브 NVA가 Azure와 BGP 경로를 교환하고 워크로드 서브넷에는 공급자 허용 목록용으로 안정적인 송신 주소가 필요하다. 이러한 별도 요구 사항을 충족하는 서비스는 무엇인가?

Azure Route Server를 사용해 BGP를 지원하는 NVA와 경로를 동적으로 교환한 다음 학습 및 유효 경로를 검증한다. 워크로드 서브넷의 송신 원본 주소에는 승인된 공용 IP 리소스를 사용하는 NAT Gateway를 쓴다. Route Server는 패킷 전달 어플라이언스가 아니며 NAT Gateway는 인바운드 연결을 제공하거나 방화벽 정책을 대체하지 않는다.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "경로 교환과 송신 ID를 요구 사항에 맞춘다",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "허브 NVA가 BGP를 지원하고 팀은 각 어플라이언스의 정적 경로 관리를 중단하려 한다. 무엇을 평가해야 하는가?",
      "choices": [
        {
          "label": "전용 서브넷에 Azure Route Server를 배포하고 BGP 피어를 구성한 다음 광고 및 학습된 접두사를 확인한다.",
          "verdict": "best",
          "outcome": "어플라이언스와 Azure의 경로 증거를 함께 검토하여 경로 교환을 확인할 수 있다.",
          "explain": "Route Server는 경로를 교환하며 NVA는 계속 패킷을 전달하고 자체 정책을 적용한다.",
          "next": "egress"
        },
        {
          "label": "NAT Gateway를 사용해 NVA의 BGP 경로를 Azure 워크로드에 배포한다.",
          "verdict": "avoid",
          "outcome": "경로 교환 요구 사항은 여전히 해결되지 않는다.",
          "explain": "NAT Gateway는 아웃바운드 원본 주소 변환을 제공하며 BGP 경로 교환 서비스가 아니다."
        }
      ]
    },
    "egress": {
      "prompt": "별도 서브넷에는 공급자 허용 목록에 쓸 예측 가능한 공용 원본 주소가 필요하다. 소유자는 어떤 구성을 검증해야 하는가?",
      "choices": [
        {
          "label": "NAT Gateway와 승인된 Standard 공용 IP 또는 접두사를 애플리케이션 서브넷에 연결한 다음 실제 송신 주소를 확인한다.",
          "verdict": "best",
          "outcome": "공급자는 서브넷이 실제로 사용하는 원본 주소를 허용 목록에 추가할 수 있다.",
          "explain": "리소스 연결과 통제된 아웃바운드 검사를 통해 구성된 송신 ID를 검증한다."
        },
        {
          "label": "Route Server를 사용해 서브넷의 송신 원본 주소를 안정화한다.",
          "verdict": "avoid",
          "outcome": "경로 교환만으로는 송신 주소 요구 사항을 충족하지 못한다.",
          "explain": "Route Server는 경로를 교환하지만 NAT 원본 주소 변환을 제공하지 않는다."
        }
      ]
    }
  }
}
```

:::warning 일반적인 실수
- Route Server를 패킷 전달 어플라이언스로 취급하는 것. 트래픽 전달과 자체 정책 적용은 계속 NVA가 담당합니다.
- 전용 서브넷 요구 사항을 확인하지 않고 Route Server를 배포하는 것. 허브가 복잡해지기 전에 적절한 주소 공간을 확보하세요.
- UDR로 명확히 관리할 수 있는 작고 고정된 경로 집합에 Route Server를 선택하는 것. 경로 변경 빈도와 운영 책임에 맞춰 서비스를 선택하세요.
- NAT Gateway가 인바운드 연결을 제공할 것으로 기대하는 것. NAT Gateway는 아웃바운드 흐름과 원본 주소 변환에 사용됩니다.
- NAT Gateway가 방화벽을 대체하거나 트래픽을 강제로 검사 경로로 보낼 것으로 가정하는 것. 선택한 경로와 정책 경로를 각각 확인하세요.
- NAT Gateway가 여러 주소를 사용할 수 있는데 파트너 허용 목록에 주소 하나만 등록하는 것. 연결된 공용 주소를 모두 파트너와 조율하세요.
:::

:::exam-lens 시험 핵심
- NVA와 Azure 간의 BGP 경로 교환이 Route Server의 사용 사례임을 파악합니다.
- 동적 경로 교환과 패킷 검사 및 전달을 구분합니다.
- 서브넷에 관리형 아웃바운드 연결과 알려진 공용 원본 주소가 필요하면 NAT Gateway를 선택합니다.
- 요청하지 않은 인바운드 액세스나 방화벽 필터링에는 NAT Gateway를 선택하지 않습니다.
- 경로 학습, 유효 경로, 서브넷 연결, 반환 경로를 각각 별도로 확인합니다.
:::

## 요약

- Route Server는 BGP를 사용해 지원되는 NVA와 경로를 교환합니다.
- 패킷 전달과 자체 정책 적용은 계속 NVA가 담당합니다.
- NAT Gateway는 연결된 서브넷에 관리형 아웃바운드 원본 주소 변환을 제공합니다.
- NAT Gateway는 인바운드 액세스를 제공하거나 검사 제어를 대체하지 않습니다.
- 제어 평면 구성과 실제 트래픽 동작을 각각 검증합니다.
