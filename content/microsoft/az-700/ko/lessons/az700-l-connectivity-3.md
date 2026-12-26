---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: ko
title: ExpressRoute 회로 모델, 용량 산정 및 복원력
summary: 전용 연결 요구 사항에 맞는 ExpressRoute 모델, 회로 계층 및 복원력 설계를 선택합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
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
한 지역 병원이 환자 예약 시스템을 Azure로 이전하고 있습니다. 네트워크 팀은 두 데이터 센터에서 예측 가능한 전용 연결을 제공하고, 재해 복구를 위해 다른 지정학적 지역의 Azure에 액세스하며, 공급자 또는 피어링 위치 장애에도 견딜 수 있는 설계를 필요로 합니다. 조달 팀은 ExpressRoute Local, Standard, Premium 및 ExpressRoute Direct에 대한 견적을 받았습니다. 하지만 이 이름들은 서로 다른 선택 항목을 나타냅니다.
:::

## 알아야 할 내용

### 연결 모델은 공급자와의 인계 방식을 설명합니다

ExpressRoute 회로는 연결 공급자 또는 지원되는 직접 연결 모델을 통해 고객 네트워크와 Microsoft를 연결하는 논리적 계층 3 연결입니다. 회로는 Azure가 데이터 센터에 설치하는 물리적 케이블이 아닙니다. 고객 경계가 Microsoft 네트워크와 만나는 위치와 교차 연결을 어느 쪽이 제공하는지에 따라 연결 모델을 선택합니다.

일반적인 공급자 구성에는 애니투애니 IP VPN, 지점 간 이더넷, 코로케이션 시설의 교환 지점을 통한 가상 교차 연결이 있습니다. 각 경우에 공급자는 요청한 ExpressRoute 위치와 회로 대역폭을 지원해야 합니다. 공급자는 자체 측 구성을 프로비저닝하고, Azure는 회로 리소스와 서비스 키를 제공합니다. 서비스 키는 프로비저닝을 위해 회로를 식별합니다. 비밀번호가 아니므로 보안 자격 증명처럼 취급해서는 안 됩니다.

ExpressRoute Direct는 다른 인계 모델입니다. 고객은 지원되는 피어링 위치에서 전용 포트를 사용해 Microsoft에 연결합니다. Direct는 더 큰 집계 용량을 지원할 수 있으며, 포트에서 회로를 생성하는 데 더 많은 제어권을 고객에게 제공합니다. 또한 물리적 연결, 포트 사용률, 중복성 계획을 포함해 고객의 운영 책임이 늘어납니다. Direct 포트를 사용하더라도 현재 문서에서 지역 가용성과 정확한 대역폭 옵션을 확인해야 합니다.

### 회로 계층과 회로 대역폭은 별도로 판단합니다

회로 대역폭은 해당 회로에서 사용하도록 설정된 피어링이 공유하는 구성 용량입니다. 각 피어링이 각각 전체 용량을 받는다는 뜻은 아닙니다. 프로토콜 오버헤드, 게이트웨이 용량, 온-프레미스 한도, 공급자 트래픽 제한 또는 공유 회로의 혼잡으로 인해 애플리케이션 처리량은 더 낮을 수 있습니다.

SKU 계층은 지리적 연결 범위와 관련 기능을 제어합니다. Local은 인근 ExpressRoute 위치와 연결된 Azure 지역에 연결하기 위한 계층입니다. Standard는 피어링 위치와 연결된 지정학적 지역 내에서 연결을 제공합니다. Premium은 지정학적 경계를 넘어 연결 범위를 확장하고 더 큰 경로 한도를 지원합니다. 이러한 선택으로 물리적 회로가 추가되지는 않습니다. 설계에 지역 간 연결이 필요하면 적합한 계층을 선택하고 구현 전에 대상 지역과 서비스 지원을 확인합니다.

ExpressRoute Direct는 단순히 더 높은 계층을 뜻하지 않습니다. Direct는 물리적 연결 모델을 설명합니다. Local, Standard, Premium은 회로의 연결 범위를 설명합니다. 워크로드에 지리적 영역 간 연결이 필요하다는 이유만으로 Direct를 선택하지 말고, Premium이 물리적 경로 다양성을 제공한다고 가정하지도 마세요.

### 기본 제공 중복성과 사이트 복원력을 구분합니다

ExpressRoute 회로는 피어링 위치의 Microsoft 에지 라우터에 중복 연결됩니다. 이는 단일 Microsoft 에지 장치의 장애를 보호합니다. 공급자 장애, 고객 라우터 손실, 건물 문제 또는 피어링 위치 손실은 보호하지 않습니다. 따라서 단일 회로만으로 종단 간 재해 복구 설계를 갖췄다고 볼 수 없습니다.

고가용성이 필요한 워크로드의 경우 다른 ExpressRoute 위치에 두 번째 회로를 두고, 다른 공급자 경로, 다양한 고객 에지 장비, 독립적인 전원 또는 건물 경로를 평가합니다. Microsoft는 최대 복원력을 위해 서로 다른 피어링 위치에 두 개의 회로를 둘 것을 권장합니다. 별도의 VPN 경로도 백업 경로로 사용할 수 있지만, 용량과 라우팅 동작을 복구 계획에 포함해야 합니다. 같은 전선관이나 공급자 집계 지점을 공유하는 중복 회로는 의도한 물리적 독립성을 제공하지 못할 수 있습니다.

### Global Reach, FastPath, Direct는 서로 다른 문제를 해결합니다

Global Reach는 ExpressRoute 회로를 통해 고객 구내를 연결하여 온-프레미스 사이트 간 트래픽이 Microsoft 네트워크를 통과하도록 합니다. 그렇다고 모든 Azure 가상 네트워크가 자동으로 연결되는 것은 아니며, 자체적으로 회로 대역폭을 늘리지도 않습니다.

FastPath는 특정 ExpressRoute 게이트웨이 연결을 위한 옵션입니다. 적격 트래픽이 가상 네트워크 게이트웨이 데이터 경로를 통과하지 않고 가상 네트워크 리소스에 도달하도록 합니다. 이를 활용하기 전에 지원되는 게이트웨이 SKU, 회로 구성, 기능 한도를 확인합니다. FastPath를 사용해도 게이트웨이 연결은 필요하며 모든 경로가 대상이 되는 것은 아닙니다.

ExpressRoute Direct는 고객에게 Microsoft로 연결되는 전용 포트를 제공합니다. 두 온-프레미스 네트워크를 연결하는 기능은 아닙니다. 이 사용 사례에는 Global Reach가 해당합니다. 지리적 영역 간 연결 범위에는 Premium 계층을 검토하고, 위치 복원력에는 서로 다른 위치의 중복 회로를 검토합니다.

| 요구 사항 | 평가할 설계 선택 | 보장하지 않는 사항 |
| --- | --- | --- |
| 인근 Azure 지역 및 로컬 데이터 전송 모델 | 지원되는 위치의 Local 회로 계층 | 위치 장애에 대한 복원력 |
| 동일한 지정학적 지역 내 지역 간 연결 | Standard 계층 | 지정학적 경계를 넘는 연결 |
| 지정학적 경계를 넘는 연결 | Premium 계층 및 경로 한도 요구 사항 | 추가 물리 경로 다양성 |
| Microsoft를 통해 두 고객 사이트 연결 | 적격 회로의 Global Reach | Azure VNet 연결 자체 |
| 적격 게이트웨이 데이터 경로 우회 | FastPath 지원 및 사전 요구 사항 | 모든 경우에 게이트웨이 없이 연결 가능 |
| 전용 고용량 포트 인계 | ExpressRoute Direct | 자동 재해 복구 |
| 피어링 위치 손실에도 연결 유지 | 서로 다른 위치의 독립 회로 | 공급자 경로가 합류할 경우 독립성 |

### 라우팅과 서비스 연결 범위를 계획합니다

ExpressRoute는 Border Gateway Protocol을 사용해 경로를 동적으로 교환합니다. 프라이빗 피어링 경로는 Azure 가상 네트워크 주소 공간에 사용됩니다. Microsoft 피어링은 지원되는 Microsoft 공용 서비스용이며, 별도의 라우팅 및 주소 계획이 필요합니다. 요구 사항에 맞는 피어링만 선택합니다. Microsoft 피어링을 사용하도록 설정해도 해당 피어링을 통해 프라이빗 VNet 경로를 사용할 수 있게 되지는 않습니다.

공급자, 회로 계층, 피어링 위치에 따라 트래픽이 이동할 수 있는 범위가 정해집니다. 아키텍처에는 소스 접두사, 대상 접두사, 경로 광고, 예상 장애 조치 경로를 명시해야 합니다. 연결된 네트워크 간에 주소 공간이 겹치지 않는지 확인합니다. BGP로 겹치는 접두사에서 발생하는 모호성을 안전하게 해소할 수는 없습니다. 복구 설계에서는 회로 장애 시 어떤 경로를 철회하고 어떤 대체 경로가 이어받을지 문서화합니다.

## 실제 작동 방식

병원은 지원되는 ExpressRoute 위치 근처에 기본 데이터 센터를 두고 있으며, 다른 대도시 지역에 복구 데이터 센터를 두고 있습니다. Azure 워크로드는 두 지역에서 실행됩니다. 검토는 SKU를 추측하는 대신 요구 사항부터 시작합니다.

1. 각 사이트에서 연결해야 하는 Azure 지역과 Microsoft 서비스를 나열합니다. 트래픽이 지정학적 경계를 넘어야 하는지도 표시합니다.
2. 공급자에게 각 사이트에서 제공할 수 있는 피어링 위치와 물리적 경로를 문의합니다. BGP 세션이 두 개라는 사실만이 아니라 경로 다양성에 관한 근거를 요청합니다.
3. 양방향 최대 트래픽을 추정합니다. 복제 급증, 백업, 장애 조치 부하, 성장분을 포함합니다. 이 추정치를 회로 용량 및 게이트웨이 처리량과 비교합니다.
4. 지리적 연결 범위 요구 사항에 따라 Local, Standard, Premium을 선택합니다. 인계 방식과 운영 모델에 전용 포트가 필요한 경우에만 Direct를 평가합니다.
5. 중요도가 높은 경로를 위해 서로 다른 피어링 위치에 두 개의 회로를 배치합니다. 가능한 경우 공급자 경로와 고객 에지 경로를 분리합니다.
6. 두 네트워크 팀과 함께 프라이빗 피어링, BGP 광고, 인증, 경로 필터를 정의합니다. 각 측에서 의도한 접두사만 광고하는지 확인합니다.
7. 계획된 변경 시간대에 회로 경로 철회를 테스트합니다. 수렴 시간, 애플리케이션 영향, 장애 조치 후 트래픽을 전달하는 경로를 기록합니다.

간략한 설계 기록은 다음과 같습니다.

```text
주 회선: 위치 A의 ER 회로, Premium, 프라이빗 피어링
복구 회선: 위치 B의 ER 회로, Premium, 프라이빗 피어링
공급자 경로: 물리적으로 분리됨, 공급자가 확인
Azure 지역: West Europe 및 East US
온프레미스 프리픽스: 10.40.0.0/16, 10.52.0.0/16
장애 조치 테스트: 주 고객 BGP 세션을 철회하고 복구 경로를 관찰
```

접두사 목록은 예시일 뿐입니다. 기업 IP 계획에서 승인한, 서로 겹치지 않는 접두사로 바꾸세요. 담당자가 경로 광고, 회로 용량, 게이트웨이 선택, 공급자 책임, 장애 조치 승인 기준에 동의하기 전까지는 설계가 완성되지 않습니다.

### Azure CLI로 회로 인벤토리 확인

읽기 전용 CLI 목록 작업으로 계획한 회로와 구독 인벤토리를 비교합니다. 이 명령은 리소스를 만들거나 변경하지 않습니다.

```bash
az network express-route list --resource-group rg-network --output table
```

리소스 그룹을 승인된 환경에 맞는 값으로 바꾸세요. 회로 이름, 위치, 계층, 공급자 상태를 설계 기록과 비교합니다. 이 확인은 검토에 필요한 입력 중 하나이며, 공급자 경로가 물리적으로 다양하다는 증거는 아닙니다.

:::predict 병원은 두 데이터 센터의 비공개 연결, 다른 지정학적 지역의 Azure 액세스, 공급자 또는 피어링 위치 장애에 대한 복원력이 필요하다. 어떤 ExpressRoute 결정을 분리해야 하는가?
도달 범위와 용량에 맞춰 회로 계층과 대역폭을 선택하고 전용 포트 모델이 적합할 때만 ExpressRoute Direct를 평가한다. 명시된 장애에 대비해 별도 회로 및 사이트 복원력을 설계하고 지역 간 도달성과 라우팅을 테스트한다. 한 회로의 중복성이 모든 공급자 사이트 장애를 보호하지는 않는다.
:::

:::warning 일반적인 함정
- 한 회로 내 두 Microsoft 에지 연결이 공급자 또는 사이트 장애를 보호한다고 여기는 것. 요구 사항에 이러한 장애가 포함되면 서로 다른 위치와 다양한 경로를 사용합니다.
- Premium과 ExpressRoute Direct를 혼동하는 것. Premium은 연결 범위 계층이고 Direct는 물리적 연결 모델입니다.
- 회로 대역폭을 각 피어링에서 독립적으로 사용할 수 있다고 가정하는 것. 대역폭은 공유되며 종단 간 처리량은 다른 제약도 받습니다.
- 지역 이름만으로 계층을 선택하는 것. 현재 문서에서 피어링 위치, 연결된 Azure 지역, 지리적 경계를 확인합니다.
- 실제 요구 사항이 VNet 액세스인데 Global Reach를 사용하도록 설정하는 것. Global Reach는 고객 사이트를 연결하고, VNet 액세스에는 회로 피어링과 게이트웨이 연결이 사용됩니다.
- 중복 BGP 세션이 있으므로 회로에 복원력이 있다고 판단하는 것. 공급자, 고객 에지, 사이트 경로가 독립적인지 검증합니다.
:::

:::exam-lens 시험 중점
- 인계 요구 사항에 따라 공급자 연결 모델과 ExpressRoute Direct를 선택합니다.
- Local, Standard, Premium의 연결 범위를 구분합니다.
- Global Reach와 FastPath를 각각의 용도에 맞게 연결합니다.
- 별도의 회로와 피어링 위치를 통해 복원력을 설계합니다.
- 공유 회로 대역폭, BGP 라우팅, 접두사 계획을 고려합니다.
:::

## 요약

- ExpressRoute는 공급자 또는 Direct 인계를 통해 제공되는 전용 계층 3 연결입니다.
- 회로 계층은 연결 범위를 정의하고, 회로 대역폭은 공유 용량을 정의합니다.
- 기본 제공 에지 중복성은 모든 장애 영역을 보호하지 않습니다.
- 별도의 위치와 독립 경로는 최대 복원력의 핵심입니다.
- Global Reach, FastPath, Direct는 서로 다른 아키텍처 요구 사항을 해결합니다.
- 광고된 접두사를 문서화하고 통제된 조건에서 장애 조치를 테스트합니다.
