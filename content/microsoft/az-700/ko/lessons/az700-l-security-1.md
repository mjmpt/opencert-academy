---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: ko
title: Azure 네트워크 보안 제어 적용 및 문제 해결
summary: NSG와 ASG를 사용해 워크로드 트래픽을 필터링하고, IP 흐름 확인으로 결정 원인을 진단하며, Bastion과 VNet Manager의 보안 기능을 적절히 선택합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
소프트웨어 회사에서 여러 Azure 가상 네트워크에 걸쳐 세 개의 애플리케이션 계층을 운영합니다. 새 배포에서 웹 및 API 가상 머신을 서로 다른 서브넷에 배치한 뒤 네트워크 보안 그룹을 변경하자 API 상태 확인에 실패합니다. 보안팀은 관리자들이 공용 관리 포트를 열지 않고 Linux 및 Windows 머신에 연결할 수 있기를 원합니다. 차단 규칙을 찾아 트래픽 정책을 수정하고, 로컬 및 중앙에서 어떤 제어가 적용되는지 설명해야 합니다.
:::

## 알아야 할 내용

### 네트워크 보안 그룹은 흐름을 필터링합니다

네트워크 보안 그룹(NSG)에는 인바운드 및 아웃바운드 보안 규칙이 있습니다. 규칙은 원본, 대상, 프로토콜, 포트 범위, 방향, 액세스 동작 같은 트래픽 속성과 일치합니다. 우선순위에 따라 평가 순서가 결정됩니다. 숫자가 낮은 우선순위가 숫자가 높은 우선순위보다 먼저 평가됩니다. 일치하는 규칙이 동작을 결정하면 이후 규칙은 이를 덮어쓰지 않습니다. 따라서 더 넓은 범위의 거부 규칙 뒤에 배치된 제한적인 허용 규칙은 평가 대상이 되지 않을 수 있습니다.

Azure는 NSG에 기본 규칙을 제공합니다. 우선순위가 더 높아 먼저 평가되는 사용자 지정 규칙은 기본 규칙보다 우선할 수 있습니다. 리소스의 사용자 지정 항목만 확인하지 말고 적용되는 전체 규칙 집합을 검토하세요. NSG는 서브넷과 네트워크 인터페이스에 연결할 수 있습니다. 두 수준이 모두 적용되면 트래픽은 두 지점에서 각각 관련 제어를 통과해야 합니다. 한 수준에서의 허용은 다른 수준의 거부를 취소하지 않습니다.

흐름을 확인할 때는 상태 저장 동작이 중요합니다. 인바운드 연결이 허용되면 그 연결의 응답 트래픽은 설정된 흐름의 일부로 처리됩니다. 역방향 트래픽마다 광범위한 인바운드 규칙이 필요하다고 추론하지 마세요. 역방향으로 시작되는 새 연결은 해당 방향의 규칙을 별도로 평가하세요.

### 애플리케이션 보안 그룹은 규칙이 역할을 따르게 합니다

애플리케이션 보안 그룹(ASG)을 사용하면 NSG 규칙에서 애플리케이션 역할별로 가상 머신 네트워크 인터페이스를 지정할 수 있습니다. 여러 규칙에 변경되는 사설 IP 주소를 반복해서 입력하는 대신 인터페이스를 `asg-web` 및 `asg-api` 같은 그룹에 넣고, 지원되는 규칙에서 해당 그룹을 원본 또는 대상으로 사용합니다. 규칙으로 웹 워크로드가 애플리케이션 포트를 통해 API 워크로드에 연결하도록 허용하면서 다른 인바운드 트래픽은 거부할 수 있습니다.

ASG 자체는 방화벽이 아닙니다. NSG 규칙에서 사용하는 그룹 참조입니다. 변경되거나 확장되는 워크로드의 정책을 간소화하지만 네트워크 인터페이스와 규칙은 여전히 올바르게 구성해야 합니다. 인터페이스가 의도한 ASG에 연결되어 있고 규칙에서 올바른 방향과 대상 포트를 사용하는지 확인하세요.

배포할 때는 NSG를 만들고 승인된 인바운드 또는 아웃바운드 규칙을 추가한 다음, NSG를 의도한 서브넷이나 네트워크 인터페이스에 연결합니다. 네트워크 인터페이스는 그룹의 기존 인터페이스와 같은 가상 네트워크에 속할 때만 ASG에 추가하세요. 그런 다음 NSG 규칙에서 해당 그룹을 참조합니다. 규칙 연결과 인터페이스 멤버십을 모두 확인하세요. 올바르게 작성된 규칙도 범위 밖에 있거나 참조된 ASG에 속하지 않은 VM에는 영향을 주지 않습니다.

### 규칙을 변경하기 전에 진단하세요

Network Watcher의 IP 흐름 확인은 특정 5튜플 형식의 흐름을 가상 머신에 적용되는 유효 네트워크 보안 구성과 비교해 평가합니다. 방향, 프로토콜, 로컬 및 원격 주소, 포트를 입력하면 테스트한 트래픽이 허용 또는 거부되는지와 해당 결정을 내린 규칙이 표시됩니다. 입력한 VM과 흐름을 특정 시점에 진단하는 기능입니다. 애플리케이션 상태, 이름 확인 성공 여부 또는 수신 프로세스의 존재를 증명하지는 않습니다.

유효 보안 규칙에는 Azure가 관련 NSG 연결 및 기본 규칙을 결합한 뒤 네트워크 인터페이스에 적용하는 규칙이 표시됩니다. 전체 규칙 집합을 검사해야 할 때 사용하세요. Network Watcher의 연결 문제 해결은 더 폭넓은 연결 가능성 진단에 도움이 됩니다. 지속적인 트래픽 기록에는 Virtual Network 흐름 로그를 사용하세요. 가상 네트워크, 서브넷 또는 네트워크 인터페이스를 대상으로 지정하고 기록을 저장할 Storage 계정을 선택할 수 있습니다. 로깅을 사용하려면 Microsoft.Insights 리소스 공급자를 등록해야 합니다. 흐름 기록은 예상치 못한 흐름이나 거부된 흐름을 찾는 데 도움이 되는 네트워크 트래픽 정보와 평가 정보를 제공합니다. 시간, 원본 및 대상 주소, 포트, 프로토콜, 방향, 결정 맥락을 함께 해석하세요. 기록은 추세를 조사하거나 관찰된 트래픽을 확인하는 데 사용하고, 현재 NSG 결정은 IP 흐름 확인으로 테스트하세요.

포털에서 Network Watcher, Logs, Flow logs, Create 순서로 이동합니다. 로그 유형으로 Virtual network를 선택하고, 대상을 지정하고, Storage 계정을 선택한 뒤, 사용 가능한 경우 보존 기간을 구성하고, 검토 후 만듭니다. NSG 흐름 로그는 2027년 9월 30일에 사용 종료될 예정입니다. Microsoft는 Virtual Network 흐름 로그로의 마이그레이션을 문서화하고 있으므로, 새 설계에서는 모니터링 요구 사항을 충족할 경우 현재 VNet 흐름 로깅 기능을 사용하세요.

### Bastion은 관리자 액세스 경로를 변경합니다

Azure Bastion은 사설 IP 주소를 통해 가상 머신에 브라우저 또는 네이티브 클라이언트로 액세스할 수 있게 합니다. 관리자는 Bastion 서비스에 연결하고, Bastion 서비스가 가상 네트워크 안에서 대상 VM에 연결합니다. 따라서 각 VM에 공용 IP를 할당하거나 SSH 또는 RDP를 인터넷에 직접 노출할 필요가 없습니다. VM의 NSG와 라우팅은 의도한 Bastion에서 VM으로의 관리 흐름을 허용하도록 구성해야 합니다. Bastion을 사용해도 최소 권한 원칙에 따른 ID 관리, 적절한 권한 부여, 안전한 워크로드 구성은 필요합니다.

역할을 명확히 구분하세요. Bastion은 관리자 연결 서비스이며, 범용 애플리케이션 부하 분산 장치도 NSG 대체 수단도 아닙니다. 관리자를 위한 제어된 액세스 경로를 제공합니다. NSG로 네트워크 흐름을 제어하고 ID 제어로 누가 Bastion 세션을 시작할 수 있는지 결정하세요.

### VNet Manager 보안 관리자 규칙은 중앙 정책을 제공합니다

Azure Virtual Network Manager는 선택한 네트워크 그룹 전체에 보안 관리자 규칙을 적용할 수 있습니다. 이 규칙은 NSG 규칙보다 먼저 평가되며 Allow, Always Allow, Deny 동작을 지원합니다. Deny는 NSG 평가 전에 흐름을 중단합니다. Always Allow는 흐름을 허용하고 이후 NSG 평가를 중단합니다. Allow는 트래픽을 NSG 평가 단계로 전달하며, NSG에서 여전히 거부할 수 있습니다. 이 규칙의 역할은 관리되는 네트워크 범위에 중앙 정책을 적용하는 것입니다. NSG는 워크로드별 필터링에 계속 유용합니다. 중앙 규칙이 흐름을 거부하면 로컬 NSG의 허용 규칙으로 해당 흐름을 성공시킬 수 없습니다.

| 필요 사항 | 주요 제어 | 평가하거나 제공하는 항목 | 진단 단서 |
| --- | --- | --- | --- |
| 워크로드 계층 간 포트 허용 | NSG, 필요에 따라 ASG 사용 | 흐름 속성과 애플리케이션 역할 그룹 | IP 흐름 확인에서 일치한 규칙 식별 |
| 계층 규칙에서 VM IP 목록을 관리하지 않기 | NSG 규칙에서 참조하는 ASG | 애플리케이션 그룹에 속한 네트워크 인터페이스 | ASG 멤버십과 유효 규칙 검사 |
| 관리되는 가상 네트워크 전체에 중앙 거부 적용 | VNet Manager 보안 관리자 규칙 | NSG 평가 전 중앙 정책 | 관리자 규칙의 범위와 동작 검토 |
| VM에 대한 관리자 액세스 보호 | Azure Bastion 및 VM 네트워크 제어 | VM 사설 주소로의 세션 경로 | Bastion 구성과 VM 측 규칙 확인 |
| VM 인터페이스에 적용된 규칙 검사 | 유효 보안 규칙 | 해당 NSG의 결합된 규칙 | 유효 규칙 목록과 예상 연결 비교 |

## 실제 작동 방식

`vm-web-01`(`10.20.1.4`)이 TCP 8443을 통해 `vm-api-01`(`10.20.2.5`)을 호출해야 한다고 가정해 보겠습니다. NSG 정책은 이 특정 흐름을 허용하고 관련 없는 인바운드 트래픽은 거부해야 합니다. 편집하기 전에 NSG가 API 서브넷, API NIC 또는 둘 다에 연결되어 있는지 확인하세요. API NIC의 유효 규칙을 검사하고 해당 네트워크 그룹에 적용되는 VNet Manager 보안 관리자 규칙이 있으면 기록하세요.

포털에서 Network Watcher를 열고 IP flow verify를 선택합니다. API 가상 머신과 해당 네트워크 인터페이스를 선택한 다음 인바운드 방향, TCP, 로컬 IP `10.20.2.5`, 로컬 포트 `8443`, 원격 IP `10.20.1.4`, 테스트에 사용되는 클라이언트 원본 포트를 입력합니다. 결과에는 흐름을 허용하거나 거부한 규칙이 표시됩니다. 거부 규칙이 표시되면 해당 규칙의 우선순위와 범위를 승인된 웹에서 API로의 통신 요구 사항과 비교하세요. 프로브 결과를 성공으로 만들기 위해 `VirtualNetwork` 또는 `Internet`에서 들어오는 광범위한 허용 규칙을 추가하지 마세요.

NSG 규칙은 ASG를 사용해 계층 간 관계를 나타낼 수 있습니다. 예를 들어 API 쪽의 인바운드 규칙에서 원본을 `asg-web`, 대상을 `asg-api`로 지정하고 TCP와 대상 포트 8443을 설정할 수 있습니다. 인터페이스는 해당 그룹의 멤버여야 합니다. 규칙에서 명시적 주소를 사용한다면 주소가 변경될 때 어떻게 관리할지 문서화하세요. 조직 정책에 따라 다른 모든 원본에는 별도의 거부 정책을 유지하세요.

승인된 규칙을 변경한 후 동일한 튜플에 대해 IP 흐름 확인을 다시 실행하세요. 그런 다음 실제 애플리케이션 경로를 테스트합니다. DNS가 API 이름을 의도한 주소로 확인하는지, API 프로세스가 8443에서 수신 대기하는지, 호스트 방화벽과 애플리케이션 권한 부여가 요청을 허용하는지 확인하세요. IP 흐름 확인은 입력한 값에 대한 Azure 네트워크 보안 평가만 알려줍니다. 서비스가 정상 상태임을 확인해 주지는 않습니다.

관리 세션에는 대상 가상 네트워크 설계에서 Azure Bastion을 배포하거나 사용하세요. 사용자는 VM을 선택하고 VM의 사설 주소를 사용해 Bastion을 통해 연결합니다. Bastion 경로와 운영상 액세스 요구 사항을 확인한 뒤 불필요한 공용 IP와 인터넷에서 직접 관리하는 규칙을 제거하세요. VNet Manager가 관리 흐름에 항상 거부 규칙을 적용한다면 VM의 NSG를 조정하기 전에 중앙 정책을 검사하세요. 먼저 평가되는 중앙 거부를 로컬 NSG 변경으로 덮어쓸 수 없습니다.

### 체계적인 문제 해결 순서

1. 실패한 애플리케이션 흐름에서 원본 및 대상 주소, 프로토콜, 포트, 방향을 확인합니다.
2. 대상 VM에 대해 IP 흐름 확인을 실행하고 표시된 규칙 이름과 동작을 기록합니다.
3. 유효 보안 규칙과 서브넷 및 NIC의 NSG 연결을 검사합니다.
4. VNet Manager 보안 관리자 규칙이 NSG 규칙보다 먼저 적용되는지 확인합니다.
5. 승인된 통신 요구 사항과 충돌하는 규칙만 변경합니다.
6. 정확한 흐름을 다시 테스트한 다음 DNS, 라우팅, 호스트 방화벽, 수신 프로세스, 애플리케이션 권한 부여를 확인합니다.

이 순서를 따르면 진단을 실제 연결에 맞출 수 있습니다. 또한 관련 없는 트래픽에 대한 규칙을 추가하거나 네트워크 허용 결정을 애플리케이션 정상 상태와 혼동하지 않게 됩니다.

:::predict IP flow verify에서는 API 흐름이 NSG에 의해 허용되지만 패킷은 서비스에 도달하지 않는다. VNet은 중앙 관리 보안 규칙이 있는 네트워크 그룹에 속한다. NSG를 편집하기 전에 엔지니어는 무엇을 확인해야 하는가?
적용되는 VNet Manager 보안 관리자 규칙의 범위와 동작을 검토한 뒤 API 인터페이스의 유효 보안 규칙을 의도된 흐름과 비교한다. 중앙 거부 규칙은 NSG보다 먼저 평가되므로 로컬 허용으로 이를 무시할 수 없다. 보안 평가가 흐름을 허용한다면 경로, 호스트 방화벽, 리스너, 애플리케이션을 계속 확인한다. 광범위한 NSG 규칙을 추가하지 말고 정확한 튜플과 결과를 보존한다.
:::

:::warning 흔히 발생하는 문제
- **우선순위를 반대로 해석하기.** 숫자가 낮은 NSG 우선순위가 먼저 평가됩니다. 새 규칙을 추가하기 전에 유효 규칙 순서를 확인하세요.
- **NSG 하나만 확인하기.** 서브넷과 NIC 연결이 모두 흐름에 영향을 줄 수 있습니다. 대상 인터페이스의 유효 규칙을 검토하세요.
- **ASG를 독립형 방화벽처럼 사용하기.** ASG는 규칙에서 사용할 애플리케이션 그룹 참조만 제공합니다. 이를 사용하는 NSG 규칙을 만들거나 업데이트하세요.
- **IP 흐름 확인이 애플리케이션을 테스트한다고 가정하기.** 입력한 흐름에 대한 Azure 보안 결정을 확인합니다. DNS, 라우팅, 호스트 방화벽, 서비스 상태는 별도로 검증하세요.
- **편의를 위해 SSH 또는 RDP를 인터넷에 개방하기.** Bastion 또는 승인된 사설 관리 경로를 우선 사용하고 필요한 흐름만 유지하세요.
- **NSG 허용으로 중앙 정책을 덮어쓰려고 하기.** VNet Manager 보안 관리자 규칙은 NSG보다 먼저 평가됩니다. 범위와 동작을 검토하세요.
- **사용 종료 예정인 NSG 흐름 로그를 바탕으로 새 원격 분석을 설계하기.** 2027년 9월 30일 사용 종료 예정일을 확인하고 새 설계에 VNet 흐름 로그를 고려하세요.
:::

:::exam-lens 시험 핵심 내용
- 방향, 주소, 프로토콜, 포트, 우선순위에 따라 흐름과 일치하는 NSG 규칙을 판단합니다.
- 모든 VM 주소를 하드코딩하지 않고 ASG로 워크로드 간 관계를 표현합니다.
- IP 흐름 확인과 유효 보안 규칙을 해석하되 이를 애플리케이션 상태 검사로 간주하지 않습니다.
- VM을 공용에 직접 노출하지 않고 관리자 액세스를 제공할 때 Bastion을 선택합니다.
- VNet Manager 보안 관리자 규칙이 NSG 규칙보다 먼저 평가된다는 점을 이해합니다.
- 모니터링 기능을 선택할 때 NSG 흐름 로그의 사용 종료를 고려합니다.
:::

## 요약

- NSG는 우선순위가 적용되는 규칙으로 인바운드 및 아웃바운드 네트워크 흐름을 필터링합니다.
- ASG를 사용하면 NSG 규칙에서 네트워크 인터페이스를 애플리케이션 역할별로 참조할 수 있습니다.
- IP 흐름 확인은 테스트한 흐름과 일치하는 허용 또는 거부 규칙을 식별합니다.
- 유효 규칙에는 네트워크 인터페이스에 적용된 NSG 정책이 표시됩니다.
- Bastion은 VM 사설 주소에 대한 관리자 연결을 제공합니다.
- VNet Manager 보안 관리자 규칙은 NSG보다 먼저 중앙에서 적용됩니다.
- NSG 흐름 로그의 사용 종료일은 2027년 9월 30일로 문서화되어 있습니다.
