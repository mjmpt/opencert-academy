---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: ko
title: Azure 사이트 간 VPN 게이트웨이 설계
summary: 사이트 간 VPN 모델, 게이트웨이 구성 및 가용성 설계를 선택한 다음 경로와 터널 경로를 문제 해결합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
지역 부품 유통업체가 재고 및 배송 시스템을 Azure로 이전하고 있습니다. 데이터센터에는 두 개의 인터넷 회선과 한 쌍의 엣지 방화벽이 있으며, Azure 애플리케이션은 두 엣지 장치 중 하나를 계획된 유지 관리하는 동안에도 연결 가능해야 합니다. 설계 검토 결과, 제안된 단일 VPN 게이트웨이 연결에는 드러나지 않은 단일 장애 지점이 있는 것으로 확인됩니다. 완전한 애플리케이션 가용성과 게이트웨이 중복성을 혼동하지 않으면서 게이트웨이 구성을 선택하고, 적절한 SKU를 고르고, Azure 쪽 사이트 간(S2S) 연결을 만들어야 합니다.
:::

## 알아야 할 내용

### 리소스를 선택하기 전에 연결 경로 추적하기

S2S VPN은 Azure 가상 네트워크 게이트웨이와 고객 엣지 VPN 장치 사이에서 공용 인터넷을 통해 IPsec 터널을 사용합니다. Azure 게이트웨이는 전용 `GatewaySubnet`에 배포됩니다. 고객 장치는 Azure에서 로컬 네트워크 게이트웨이로 표시됩니다. 로컬 네트워크 게이트웨이는 구성 개체입니다. 원격 VPN 장치의 공용 IP 주소와 해당 장치 뒤에서 연결 가능한 사설 주소 접두사를 기록합니다. 가상 어플라이언스가 아니며 그 자체로 터널을 만들지는 않습니다.

Azure 가상 네트워크 게이트웨이는 관리형 VPN 엔드포인트입니다. 하나의 가상 네트워크에 속하고 해당 네트워크의 게이트웨이 서브넷과 연결됩니다. VPN 장치에는 Azure에서 연결 가능한 공용 엔드포인트와 호환되는 IPsec/IKE 구성이 필요합니다. 양쪽은 일치하는 제안, 공유 키 또는 구성된 다른 인증 자료, 그리고 일관된 트래픽 선택기 또는 경로 교환 동작을 사용해야 합니다. 터널이 연결된 것으로 표시되더라도 공지된 접두사, 유효 경로, 보안 규칙 또는 호스트 방화벽이 잘못되면 애플리케이션 트래픽이 실패할 수 있습니다.

경로를 다음 순서로 살펴보세요. 애플리케이션 서브넷, 유효 경로, Azure VPN 게이트웨이, 암호화된 인터넷 경로, 고객 게이트웨이, 원격 경로, 대상입니다. 각 경계를 테스트하세요. 이렇게 하면 실제 원인이 접두사 중복 또는 반환 경로 누락인데도 암호화 설정을 반복해서 변경하는 일반적인 지원 실수를 방지할 수 있습니다.

### 게이트웨이 인스턴스 복원력과 사이트 복원력 구분하기

VPN 게이트웨이 SKU는 기능과 확장 특성을 결정합니다. 현재 Azure 설명서에 명시된 필수 처리량, 터널 수, 기능 지원 및 가용성 설계를 기준으로 SKU를 선택하세요. 이름만 보고 선택하지 마세요. SKU 제품군과 기능은 변경되며, 일부 게이트웨이 기능에는 특정 세대 또는 배포 모델이 필요합니다. 프로덕션에 배포하기 전에 현재 기능 표를 확인하고, 사용하려는 SKU가 필요한 VPN 유형과 중복성 모드를 모두 지원하는지 검증하세요.

가용성을 고려할 때는 활성-대기와 활성-활성을 구분하세요. 활성-대기에서는 Azure가 기본 인스턴스와 대기 인스턴스를 운영합니다. 계획되었거나 계획되지 않은 장애 조치가 발생하면 트래픽을 처리하는 인스턴스가 바뀝니다. 활성-활성에서는 두 게이트웨이 인스턴스가 모두 터널을 설정할 수 있으며, 고객 장치는 각 Azure 인스턴스에 터널을 하나씩 설정해야 합니다. 설계에서 종단 간 가용성을 주장한다면 고객 엣지에도 중복 장치 또는 인터페이스가 있어야 합니다. 전원이 꺼진 고객 방화벽 하나에 연결된 Azure 인스턴스 두 개로는 원격 측을 보호할 수 없습니다.

지원되는 경우 영역 중복 게이트웨이 배포는 가용성 영역 장애에 대응합니다. 이는 고객 엣지 장치 두 대를 갖추는 것과는 별개의 설계 요소입니다. 복원력 있는 설계에는 허용할 장애 유형을 기록합니다. 인스턴스 유지 관리, Azure 영역 중단, 고객 장치 장애 또는 인터넷 회선 손실이 이에 해당합니다. 그런 다음 각 장애 유형에 테스트된 대체 경로를 대응시킵니다. 경로 수렴과 애플리케이션 자체 재시도 동작을 확인하지 않고 중단 없는 장애 조치를 약속하지 마세요.

### 정책 기반과 경로 기반을 의도적으로 선택하기

경로 기반 VPN은 IP 전달과 경로를 사용하여 터널에 진입하는 트래픽을 결정합니다. 이는 일반적인 Azure VPN 게이트웨이 모델이며, 선택한 구성이 허용하는 경우 동적 라우팅과 여러 연결을 포함한 폭넓은 토폴로지와 기능을 지원합니다. 정책 기반 VPN은 트래픽 선택기라고도 하는 암호화 도메인을 사용하여 터널이 보호하는 로컬 및 원격 주소 범위를 지정합니다. 일부 구형 장치와 제한적인 상호 운용성 사례에 적합하지만 지원 기능은 더 제한적입니다.

파트너 방화벽이 경로 기반 VPN을 지원한다면 문서화된 요구 사항이 없는 한 경로 기반을 사용하세요. 파트너가 정책 기반 선택기를 요구한다면 결정하기 전에 Azure에서 지원하는 정책 기반 구성을 확인하고 제한 사항을 검토하세요. “정책”이라는 단어가 Azure Firewall 정책을 가리킨다고 추측하지 마세요. 둘은 관련 없는 개념입니다. 하나는 IPsec 트래픽 선택을 설명하고, 다른 하나는 방화벽 규칙을 관리합니다.

### 주소 지정 및 라우팅 사전 요구 사항

일반 라우팅을 위해 Azure VNet, 원격 사이트 및 모든 전송 네트워크는 서로 겹치지 않는 주소 공간을 사용해야 합니다. 로컬 네트워크 게이트웨이의 주소 접두사는 터널 반대편에 있는 네트워크를 설명합니다. 접두사가 잘못되면 Azure는 트래픽을 터널로 보내는 반면 원격 장치는 응답을 다른 곳으로 보낼 수 있습니다. 원격 접두사와 공용 엔드포인트를 검토된 단일 정보 출처에서 관리하고, 사이트 네트워크 변경 시 변경 관리 절차에 따라 업데이트하세요.

양쪽 Azure 게이트웨이 구성과 고객 장치가 지원한다면 경로 기반 연결에서 Border Gateway Protocol (BGP)을 사용할 수 있습니다. BGP는 경로를 교환하여 수동 접두사 관리를 줄일 수 있지만, 잘못된 주소 계획을 바로잡지는 않으며 공지, 피어 상태 및 경로 선택을 확인할 필요도 없애지 않습니다. BGP를 사용하지 않는다면 로컬 네트워크 게이트웨이 접두사를 정확하게 구성하고 원격 네트워크가 변경될 때마다 유지 관리하세요.

## 실제 작동 방식

유통업체는 주소 범위 `10.80.0.0/16`을 사용하는 Azure VNet `vnet-hub`를 보유하고 있습니다. 데이터센터는 `10.20.0.0/16`을 사용하며 엣지 방화벽의 공용 주소는 `198.51.100.24`입니다. IPAM을 통해 다른 연결 네트워크와 겹치지 않는 것을 확인했습니다. 네트워크 팀은 경로 기반 설계를 선택했으며, 현재 기능 표에서 처리량 및 활성-활성 요구 사항을 충족하는 게이트웨이 SKU를 골랐습니다. 다음 Azure CLI 예제는 Azure 쪽 리소스를 만드는 순서를 보여 줍니다. 예시 값을 승인된 배포 매개 변수로 바꾸고 변경 작업 시간에 사용하기 전에 현재 CLI 참조를 확인하세요.

먼저 전용 게이트웨이 서브넷을 만듭니다. 게이트웨이 리소스에는 예약된 이름의 서브넷이 필요합니다.

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

공용 IP 리소스와 가상 네트워크 게이트웨이를 만듭니다. 이 예제는 Microsoft의 현재 경로 기반 게이트웨이 CLI 안내에 설명된 VpnGw2AZ를 사용합니다. 배포 전에 현재 SKU 표를 기준으로 지역 가용성과 용량을 확인하세요.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

원격 공용 엔드포인트와 그 뒤의 접두사를 사용하여 로컬 네트워크 게이트웨이를 만듭니다. 여기의 주소 접두사는 방화벽의 공용 주소가 아니라 원격 데이터센터 네트워크입니다.

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

그런 다음 연결을 만들고 승인된 비밀 관리 방법으로 보호된 공유 키를 제공합니다. 프로덕션 키를 셸 기록이나 체크인된 파일에 넣지 마세요. 안전한 운영 배포에서는 조직의 비밀 저장소 또는 보안이 적용된 대화형 워크플로를 사용해야 합니다. 아래 명령 형식은 예시 비밀을 직접 삽입하지 않고 프롬프트 시점에 입력하는 변수로 둡니다.

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

활성-활성을 구성하려면 두 Azure 공용 엔드포인트를 계획하고, 장치 공급업체의 Azure 구성 안내에 따라 각 엔드포인트에서 고객 장치로 터널을 설정합니다. 양쪽에 일치하는 IPsec/IKE 매개 변수를 구성합니다. 양방향 터널 상태와 트래픽을 검증합니다. Azure VM에서 데이터센터 대상의 유효 경로를 확인한 다음 애플리케이션 포트를 테스트합니다. 고객 장치에서는 해당 경로, 보안 정책 카운터 및 반환 경로를 확인합니다. 각 테스트에 사용된 터널을 기록하세요.

### 배포 선택지 비교

| 선택지 | 적합한 경우 | 운영 확인 사항 |
| --- | --- | --- |
| 경로 기반 VPN | 장치가 최신 경로 기반 IPsec 설계를 지원하거나 동적 라우팅이 필요한 경우 | SKU, BGP 지원 및 경로 공지를 확인합니다 |
| 정책 기반 VPN | 상호 운용성 요구 사항에 특정 트래픽 선택기가 필요한 경우 | Azure 제한 사항과 선택기의 정확한 대칭성을 확인합니다 |
| 활성-대기 | 고객 구성을 단순하게 유지할 수 있고 장애 조치 테스트를 수행한 경우 | 대기 동작과 애플리케이션 재시도 허용 범위를 확인합니다 |
| 활성-활성 | 두 Azure 인스턴스에서 동시에 터널을 처리해야 하는 경우 | 두 Azure 엔드포인트와 중복 고객 경로를 구성합니다 |
| 정적 접두사 | 원격 범위가 드물게 바뀌고 변경 관리로 관리되는 경우 | 승인된 변경이 있을 때마다 로컬 네트워크 게이트웨이 접두사를 업데이트합니다 |
| BGP | 경로 교환을 지원하며 수동 경로 관리를 줄이는 경우 | 피어 상태, 공지된 경로 및 선택된 경로를 확인합니다 |

:::predict 배포업체가 제안한 S2S 설계에는 VPN 게이트웨이 연결 하나만 있으며 양쪽 에지 방화벽을 유지보수할 수 있다. 어떤 게이트웨이 및 연결 설계를 검증해야 하는가?
영역 중복 active-active VPN 게이트웨이를 사용하고 지원되는 연결로 두 온프레미스 에지를 모두 나타낸 다음 각 경로의 라우트와 장애 조치를 검증한다. 게이트웨이 인스턴스 복원력만으로 애플리케이션 가용성이 입증되지는 않으므로 통제된 에지 유지보수 기간에 전체 서비스를 테스트한다.
:::

:::warning 일반적인 문제점
- **로컬 네트워크 게이트웨이를 원격 장치로 취급.** 이는 원격 엔드포인트와 접두사에 관한 Azure 메타데이터입니다. 물리 또는 가상 VPN 장치에는 자체 구성이 필요합니다.
- **오래된 다이어그램을 기준으로 게이트웨이 SKU 선택.** 현재 지역 및 기능 매트릭스를 다시 확인하세요. 처리량, 터널 수, BGP 및 중복성 요구 사항을 함께 검증합니다.
- **단일 터널을 고가용성으로 간주.** Azure 측과 고객 측의 장애 영역을 모두 식별합니다. 통제된 작업 시간에 대체 경로를 테스트하세요.
- **경로 기반 기능이 필요한데 정책 선택기 사용.** 모드를 선택하기 전에 파트너의 요구 사항과 Azure 제한 사항을 확인하세요.
- **로컬 네트워크 게이트웨이에 오래된 원격 접두사를 남겨 둠.** 터널이 설정되었다고 올바른 라우팅이 보장되는 것은 아닙니다. 네트워크가 변경될 때마다 Azure 및 원격 경로 테이블을 비교하세요.
- **연결 가능성을 확인하기 전에 IKE 설정 변경.** 제안을 조정하기 전에 공용 엔드포인트 연결 가능성, UDP/IPsec 처리, 주소 중복 및 경로를 확인하세요.
:::

:::exam-lens 시험 중점
- 가상 네트워크 게이트웨이를 Azure 측에, 로컬 네트워크 게이트웨이를 원격 엔드포인트 설명에 대응시킵니다.
- 정책 기반 선택기와 경로 기반 전달을 비교하고 기능상의 장단점을 파악합니다.
- 필요한 기능과 규모를 확인한 뒤 현재 지원되는 VPN 게이트웨이 SKU를 선택합니다.
- 활성-활성, 활성-대기 및 영역 복원력을 구분하고 고객 엣지 요구 사항도 파악합니다.
- 터널, 경로 교환, 유효 경로, 보안 정책 및 반환 경로를 각각 따로 점검하여 문제를 해결합니다.
- S2S 목표 범위에 Azure Extended Network를 포함하고 문서화된 확장 시나리오가 적용되는 경우를 알아둡니다.
:::

## 요약

- Azure S2S VPN은 관리형 가상 네트워크 게이트웨이와 고객 VPN 장치를 IPsec으로 연결합니다.
- 로컬 네트워크 게이트웨이는 원격 공용 주소와 연결 가능한 사설 접두사를 기록합니다.
- 게이트웨이 SKU, 터널 모드, 라우팅 방식 및 가용성 설계를 함께 선택해야 합니다.
- 경로 기반 VPN은 일반적인 모델이며, 정책 기반 VPN은 더 제한적인 상호 운용성 요구 사항을 충족합니다.
- 활성-활성에는 두 Azure 인스턴스에 대응하는 터널과 이를 지원하는 고객 엣지가 필요합니다.
- 경로, 접두사 또는 반환 경로가 잘못되면 터널이 연결되어 있어도 애플리케이션 트래픽이 전달되지 않을 수 있습니다.
