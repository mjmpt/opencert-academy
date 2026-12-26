---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: ko
title: Front Door 원본을 Private Link로 보호하기
summary: 지원되는 원본에 Front Door Premium Private Link를 사용하고, 승인을 완료한 다음 TLS와 상태를 확인하여 원본에 직접 접근하는 우회를 차단합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
보안 팀은 웹 앱에 공개 인바운드 경로가 없는 경우에만 고객 포털에 Front Door를 승인합니다. 현재 App Service 호스트 이름은 직접 요청을 허용하므로 호출자가 Front Door 정책을 우회할 수 있습니다. 팀은 Front Door Premium을 선택했으며, Private Link를 사용해 원본을 연결한 다음 비공개 연결이 승인되었고 공개 호스트 이름으로 엣지를 우회할 수 없음을 입증해 달라고 요청합니다.
:::

## 알아야 할 내용

### 비공개 원본은 신뢰 경계를 바꿉니다

공개 Front Door 엔드포인트와 비공개 원본은 연결의 서로 다른 쪽을 담당합니다. 클라이언트는 계속 공개 엣지를 통해 Front Door에 연결합니다. Front Door Premium은 Azure Private Link를 통해 지원되는 원본에 비공개 연결을 설정합니다. Front Door 경로가 작동하도록 원본이 임의의 공개 애플리케이션 트래픽을 허용할 필요는 없습니다. 이렇게 하면 노출된 공격 표면을 줄이고 원본 트래픽을 Microsoft 백본 내에 유지할 수 있지만, 애플리케이션 인증이나 권한 부여를 대체하지는 않습니다.

원본 통합은 공급자와 소비자 간의 워크플로입니다. Front Door는 원본에 대한 Private Link 연결을 요청합니다. 대상 리소스에는 승인된 상태에 도달해야 하는 프라이빗 엔드포인트 연결 요청이 도착합니다. 승인과 프로비저닝이 완료되기 전에는 프로필과 경로 구성이 올바르게 보여도 경로에서 원본 오류가 보고될 수 있습니다. 승인은 명시적인 보안 결정입니다. 서비스 소유자는 예상치 못한 요청을 수락하기 전에 요청한 프로필과 리소스를 확인해야 합니다.

Private Link 지원 여부는 원본 유형과 지역 가용성에 따라 다릅니다. 원본 그룹 구성은 지원되는 통합에 필요한 Private Link 위치와 대상 리소스 세부 정보를 지정합니다. 관련 없는 리소스 유형의 구성을 복사하지 마세요. 정확한 App Service, Storage 또는 기타 지원 대상과 해당 지역 제약 사항은 최신 Front Door 문서를 확인하세요. 다른 컨텍스트의 서비스에 연결된 프라이빗 엔드포인트가 Front Door의 관리형 원본 연결과 자동으로 동일해지는 것은 아닙니다.

### 원본을 신중하게 구성합니다

Front Door 원본에는 백엔드 호스트 이름과 원본 호스트 헤더가 있습니다. 호스트 이름은 Front Door가 연결을 설정할 대상을 지정합니다. 호스트 헤더는 요청을 처리할 사이트 또는 테넌트를 애플리케이션에 알려 줍니다. TLS 주체 이름 검증은 원본 인증서가 예상 호스트와 일치하는지 확인합니다. 이 값들은 대개 같지만, 사용자 지정 애플리케이션 라우팅에는 다른 호스트 헤더가 필요할 수 있습니다. 변경 계획에 두 값을 모두 기록하고 애플리케이션 소유자와 함께 테스트하세요.

원본에 Private Link를 사용하도록 설정할 때 지원되는 대상과 지역을 선택하고 구성을 저장한 다음, 대상에서 해당 연결 요청을 기다립니다. 필요한 리소스 권한이 있는 관리자가 요청을 검토하고 승인합니다. 그러면 Front Door가 관리형 비공개 경로를 프로비저닝합니다. 이 순서는 비동기식으로 처리된다고 보아야 합니다. 원본 구성을 저장했다고 해서 연결이 승인된 것은 아니며, 연결이 승인되었다고 해서 애플리케이션이 올바르게 응답한다는 뜻도 아닙니다.

원본 상태 프로브는 구성된 원본 경로를 통해 백엔드에 도달해야 합니다. 앱이 거부하는 호스트 헤더나 경로를 사용하는 프로브는 원본을 비정상으로 표시할 수 있습니다. 반대로 기본 페이지의 일반 응답은 잘못된 정상 판정을 일으킬 수 있습니다. 인스턴스가 의도된 워크로드를 처리할 수 있을 때만 명시적인 성공 상태 코드를 반환하는 준비 상태 경로를 만드세요. 애플리케이션에 지역별 종속성이 있다면, 그 종속성의 단일 지역 장애가 모든 원본을 비정상으로 표시하게 하지 마세요. 단, 그것이 의도된 장애 조치 신호라면 예외입니다.

### 우회 방지

Private Link는 Front Door에서 원본으로 향하는 경로를 보호하지만, 원본의 공개 네트워크 액세스 설정도 설계의 일부입니다. App Service 원본의 경우 액세스 제한 또는 지원되는 네트워크 제어를 구성하여 호출자가 공개 앱 호스트 이름을 대체 경로로 사용하지 못하게 하세요. Front Door를 경유하지 않는 네트워크에서 요청을 보내 이를 검증합니다. 예상 결과는 정책에 부합해야 하며, 대개 직접 연결이 거부되어야 합니다. 설정 중에 Front Door의 관리형 연결이 승인되기 전에 모든 원본 액세스를 비활성화하여 테스트하지 마세요. 설정 과정에서 잘못된 서비스 중단이 발생할 수 있습니다.

DNS 역할을 명확히 유지하세요. 고객 호스트 이름의 공개 DNS는 Front Door를 가리킵니다. 애플리케이션 액세스가 제한되어 있어도 App Service 호스트 이름은 공개적으로 계속 확인될 수 있습니다. 이름 확인은 액세스 허용을 의미하지 않습니다. 보안 검증에서는 이름 확인과 연결 시도를 모두 테스트해야 합니다. 비공개 원본의 경우 고객 호스트 이름을 통해 Front Door 상태와 애플리케이션 동작을 확인한 다음, 외부 클라이언트에서 원본에 직접 접근해 보세요.

단계적으로 배포하세요. 비프로덕션 환경에 Front Door 프로필과 원본을 만들고, 연결을 시작하고 승인한 다음 원본 상태를 확인하고 공개 경로를 테스트합니다. 그 후 원본 제한을 적용하고 긍정 테스트와 부정 테스트를 모두 반복합니다. 프로덕션 전환 중에는 연결 승인, 상태, TLS 상태, 애플리케이션 로그를 살펴보세요. 원본을 무기한 광범위하게 공개하지 않으면서 이전 경로 또는 원본 정책을 복구할 수 있는 롤백 계획을 준비하세요.

### 원본 보호 방식 비교

| 요구 사항 | 선택 사항 | 설정되는 내용 |
| --- | --- | --- |
| 원본은 공개 상태로 유지할 수 있지만 Front Door 트래픽만 허용해야 함 | 지원되는 원본 제한 제어 | 문서화된 Front Door 방식으로 직접 요청을 필터링합니다 |
| 원본에 Front Door에서 연결되는 비공개 네트워크 연결이 필요함 | Premium Private Link 원본 | 지원되는 원본 유형에 승인된 비공개 연결을 사용합니다 |
| 백엔드 TLS에서 서비스 ID를 검증해야 함 | HTTPS 원본 프로토콜 및 인증서 검증 | 원본 구간을 보호하고 인증합니다 |
| 애플리케이션에 여러 지역이 있음 | 프로브와 우선순위 또는 가중치가 설정된 원본 그룹 | 상태에 따른 적격성과 분산 또는 장애 조치를 제어합니다 |
| 앱이 직접 요청을 거부해야 함 | 원본 네트워크 액세스 제어와 부정 테스트 | 공개 호스트 이름이 의도된 진입 경로를 우회하지 못하게 합니다 |

## 실제 작동 방식

변경 티켓은 서유럽의 `app-prod`를 대상으로 합니다. 앱은 Front Door를 통해 `portal.contoso.example`을 제공합니다. 보안 요구 사항에서 비공개 원본 액세스를 지정했기 때문에 Front Door 프로필은 Premium입니다. 엔지니어는 원본 그룹을 만들고 문서화된 Private Link 대상과 지원되는 Private Link 지역을 사용하여 App Service 원본을 구성합니다. 엔지니어는 백엔드에 HTTPS를 사용하도록 설정하고 앱에서 사용하는 원본 호스트 헤더를 기록합니다.

프로필 소유자가 원본을 저장합니다. App Service 소유자는 대상 리소스에서 대기 중인 프라이빗 엔드포인트 연결을 확인하고 요청이 승인된 Front Door 프로필 및 환경에 해당하는지 확인합니다. 소유자가 요청을 승인합니다. 네트워크 엔지니어는 연결과 원본 프로비저닝 상태가 안정될 때까지 기다린 다음 원본 그룹의 상태를 확인합니다. 상태 확인에 실패하면 엔지니어는 구성된 프로브 프로토콜, 경로, 호스트 헤더, 응답을 애플리케이션 준비 상태 직접 테스트 결과와 비교합니다. 첫 번째 문제 해결 단계로 액세스 제한을 느슨하게 하지 않습니다.

그다음 엔지니어는 고객 경로를 구성하고 검증된 사용자 지정 도메인을 연결합니다. 공개 DNS 레코드는 고객 트래픽을 Front Door로 보냅니다. 클라이언트에서 Front Door까지, 그리고 Front Door에서 원본까지 HTTPS를 요구합니다. 엔지니어는 정상 경로와 제어된 외부 네트워크에서 의도적으로 원본에 직접 접근하는 시도를 테스트합니다. 직접 요청은 거부되어야 하고, Front Door 요청은 예상 페이지를 반환하며 전달된 요청이 앱 로그에 기록되어야 합니다.

간단한 요청 매트릭스를 사용하면 모호한 승인 절차를 피할 수 있습니다.

```text
테스트 1: Front Door를 통한 https://portal.contoso.example/ -> 예상 결과 200
테스트 2: 외부 클라이언트에서 App Service 공용 호스트 이름 -> 예상 결과 거부
테스트 3: Front Door 원본 상태 프로브 -> 예상 결과 정상
테스트 4: 고객 호스트 이름으로 HTTP 요청 -> 예상 결과 HTTPS 리디렉션
```

테스트 보고서에는 타임스탬프, 출발지 네트워크, 호스트 이름, 상태 코드, Front Door 상태를 포함합니다. 브랜딩된 오류 페이지가 원본 오류를 감추는 경우에는 상태 코드만으로 충분하지 않습니다. 응답 헤더와 앱 로그를 비교하세요. 테스트 1이 실패하고 테스트 3의 상태가 비정상이면 원본 연결, 승인, 프로브 설정, TLS를 조사합니다. 테스트 3의 상태는 정상이지만 테스트 1에서 잘못된 사이트가 반환되면 호스트 헤더와 경로 도메인 연결을 조사합니다. 테스트 2가 예상치 않게 성공하면 기본 고객 경로가 작동하더라도 원본 제한이 불완전한 것입니다.

서비스 중단이 발생하면 리소스를 다시 만들기 전에 연결이 여전히 승인 및 프로비저닝된 상태인지 확인합니다. 원본을 다시 만들면 다른 대기 중인 연결이 생성되어 오래된 승인이 남을 수 있습니다. 승인된 원본 ID를 변경 기록에 보관하고 서비스의 연결 상태를 증거로 사용하세요. 대응 계획에서 요구하지 않는 한 장애 대응 중에 작동 중인 연결을 삭제하지 마세요.

:::predict Front Door Private Link 연결이 승인되고 원본 프로브도 정상이지만 외부에서 App Service 공용 호스트 이름에 요청하면 애플리케이션 페이지가 반환된다. 원본이 의도대로 보호되는가?
아니다. Front Door 경로가 정상이어도 원본에 직접 접근할 수 없다는 뜻은 아니다. App Service 액세스 제한 또는 지원되는 네트워크 제어를 검토하고 고객 호스트 이름을 통한 성공 요청과 외부 네트워크에서의 실패 요청을 다시 테스트한다. 출처, 시간, 호스트, 원본 상태와 함께 두 결과를 보존한다. 비공개 원본 경로는 사용자 권한 제어가 아니므로 애플리케이션 인증을 유지한다.
:::

:::warning 흔히 발생하는 문제
- 저장된 Front Door 원본 구성이 이미 연결된 상태라고 가정합니다. 대상 연결의 승인과 프로비저닝 상태를 기다리세요.
- Private Link를 애플리케이션 방화벽으로 취급합니다. 앱의 ID 및 권한 부여 제어를 유지하세요.
- 비공개 경로가 작동한 뒤에도 공개 원본 경로를 열어 둡니다. Front Door 경로 외부에서 직접 액세스를 테스트하세요.
- 원본 호스트 이름, 인증서 이름, HTTP 호스트 헤더를 혼동합니다. TLS와 앱 라우팅을 각각 검증하세요.
- 실제 호스트 헤더로 앱이 제공하지 않는 상태 경로를 선택합니다. 구성된 프로브 요청을 테스트하세요.
- 현재 지원 여부를 확인하지 않은 채 지역이나 원본 유형을 선택합니다. 변경 시간 전에 문서화된 통합을 확인하세요.
:::

:::exam-lens 시험 핵심 내용
- 지원되는 Private Link 원본 시나리오에 적합한 계층이 Front Door Premium임을 파악합니다.
- 비공개 원본의 비동기 요청, 승인, 프로비저닝 순서를 추적합니다.
- 원본 호스트 이름, 호스트 헤더, 프로브 동작, TLS 인증서 검증을 구분합니다.
- Front Door 경로를 유지하면서 원본에 직접 접근하는 우회를 방지합니다.
- 연결 승인, 상태 프로브, 경로 연결, 백엔드 TLS를 확인하여 비정상 원본을 진단합니다.
:::

## 요약

- Front Door Private Link는 엣지에서 지원되는 원본까지 비공개 경로를 제공합니다.
- 경로에서 연결을 사용하려면 대상 리소스가 연결을 먼저 승인해야 합니다.
- 비공개 연결은 애플리케이션 인증이나 원본 액세스 제한을 대체하지 않습니다.
- 원본 호스트 이름, 호스트 헤더, 프로브, TLS 설정을 각각 검증합니다.
- 예상된 Front Door 경로와 권한이 없는 원본 직접 요청을 테스트합니다.
