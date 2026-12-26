---
id: ghc-l-6.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: ko
title: 문제 해결 제안, 예상치 못한 콘텐츠 제외, 네트워크 문제
summary: GitHub Copilot 제안 누락, 예상치 못한 콘텐츠 제외, 오래된 클라이언트, TLS 프록시 오류, 방화벽 차단을 진단하고 해결합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-common-issues
  title: Troubleshooting common issues with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - diagonal line through it
  - older clients cannot communicate
  - status page
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-network-errors
  title: Troubleshooting network errors for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot-proxy.githubusercontent.com/_ping
  - api.githubcopilot.com/_ping
  - --verbose
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-firewall-settings
  title: Troubleshooting firewall settings for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - firewall
  - allowlist
  - urls, ports, and protocols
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
월요일 아침, 플랫폼 헬프데스크에 긴급 지원 티켓 세 건이 접수됩니다. Developer A는 다른 저장소의 Python 파일에서는 잘 작동하지만 `config/billing.ts`에서는 인라인 완성이 표시되지 않습니다. Developer B는 회사 VPN 뒤에서 Copilot Chat이나 완성 기능에 전혀 연결할 수 없습니다. Developer C는 저장소 콘텐츠 제외 설정을 20분 전에 업데이트했지만, 팀원이 제외된 파일에서 여전히 완성 기능을 받고 있습니다. 제안 기능, 콘텐츠 제외, 기업 네트워크 연결 문제를 체계적으로 해결할 수 있는 플레이북이 필요합니다.
:::

## 알아야 할 내용

### 제안 누락 및 클라이언트 문제 진단

인라인 제안이나 Copilot Chat이 표시되지 않으면 로컬 클라이언트 상태부터 서비스 가용성까지 다음 순서로 확인합니다.

1. **GitHub Status 페이지**: 로컬 설정을 변경하기 전에 GitHub Status 페이지에서 GitHub Copilot 또는 특정 AI 모델에 영향을 주는 장애가 있는지 확인합니다.
2. **Extension 및 IDE 버전**: GitHub는 Copilot extensions를 자주 업데이트합니다. **오래된 클라이언트는 GitHub Copilot 서버와 통신할 수 없으므로** 모든 워크스테이션에서 extension이 최신 안정 버전인지 확인합니다.
3. **언어별 또는 전체 비활성화**: 하단 상태 표시줄 아이콘을 확인합니다. 완성 기능이 전체적으로 또는 현재 언어(예: Markdown 또는 YAML)에서 비활성화된 경우 상태 아이콘 메뉴에서 다시 활성화합니다.
4. **계정 / GHE.com 로그인**: 사용자가 Copilot seat을 보유한 계정으로 로그인했는지 확인합니다. `*.ghe.com`의 Enterprise Managed Users인 경우 로그인하기 전에 enterprise endpoint 설정이 업데이트되었는지도 확인합니다.
5. **조직 정책 제한**: 인라인 완성은 작동하지만 Chat 또는 Agent mode가 보이지 않는 경우, 조직 또는 enterprise 정책에서 해당 기능이나 IDE 표면을 비활성화했는지 확인합니다.

### 콘텐츠 제외 문제 해결

예상과 다른 제외 동작은 서로 반대되는 두 가지 경우로 나뉩니다.

- **특정 파일에서 제안이 중단됨(예상치 못한 차단)**: IDE에서 Copilot 상태 아이콘을 확인합니다. 아이콘에 **대각선이 표시되어 있으면** 현재 파일과 일치하는 콘텐츠 제외 규칙이 있거나 열린 컨텍스트에 적용되는 규칙이 있는 것입니다. 아이콘 위에 마우스를 올려 툴팁을 확인하면 제외를 유발한 규칙이 **저장소** 규칙인지 **조직** 규칙인지 알 수 있습니다. 제외된 파일은 다른 파일의 제안에도 참고 자료로 사용할 수 없습니다.
- **콘텐츠 제외가 적용되지 않음(파일에서 계속 제안이 표시됨)**:
  1. **범위**를 확인합니다. 저장소 수준 제외는 Copilot이 활성화된 조직 소유 저장소에만 적용되며 개인 저장소에는 적용되지 않습니다. 조직 수준 제외는 해당 조직에서 seat을 받은 사용자에게만 적용됩니다.
  2. **클라이언트 지원 여부**를 확인합니다. Vim/Neovim 및 Azure Data Studio와 같은 편집기는 콘텐츠 제외를 적용하지 않으며, 오래된 extension 버전은 새 제외 규칙을 무시할 수 있습니다.
  3. **패턴 구문 및 전파**를 확인합니다. 대소문자를 구분하지 않는 `fnmatch` 경로 구문을 확인합니다. 예를 들어 의도치 않은 상대 경로 패턴 대신 `"/dir/**"`를 사용하고, 설정 전파에 시간이 걸릴 수 있으므로 기다리거나 IDE 세션을 다시 시작합니다.

### 프록시, 방화벽, TLS 인증서 오류 해결

기업 VPN, HTTP 프록시, TLS 검사 방화벽, DNS 필터는 Copilot 트래픽을 자주 차단합니다. GitHub는 완성 기능과 Chat/agent 연결을 구분해 확인할 수 있는 정확한 진단 endpoint를 안내합니다.

- **인라인 완성 endpoint 테스트**: `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` (HTTP `200` 응답 예상)
- **Copilot Chat endpoint 테스트**: `curl --verbose https://api.githubcopilot.com/_ping` (HTTP `200` 응답 예상)
- **HTTP 프록시를 통한 테스트**: `curl --verbose`에 `-x http://YOUR-PROXY-URL:PORT -i -L`을 추가해 프록시 라우팅과 인증을 확인합니다.
- **인증서 폐기 또는 기업 CA 문제 진단**: `curl`에서 인증서 또는 폐기 오류가 발생하고 `--insecure`로 테스트할 때만 성공한다면, 워크스테이션 또는 IDE의 신뢰 저장소에 기업 프록시의 root/intermediate CA 인증서가 없습니다. **운영 환경에서 `--insecure`를 사용하거나 SSL 검사를 비활성화한 상태로 두지 마세요**. 대신 조직 CA 인증서를 OS/Node/IDE 신뢰 저장소에 설치하고, 기업 방화벽 허용 목록에서 필요한 GitHub Copilot URL, 포트(HTTPS `443`), 프로토콜을 허용하는지 확인합니다.

| 증상 | 가능성이 가장 높은 원인 | 진단 명령 또는 UI 확인 | 해결 방법 |
| --- | --- | --- | --- |
| 상태 아이콘에 대각선이 표시됨 | 파일이 저장소 또는 조직 콘텐츠 제외 규칙과 일치함 | 상태 아이콘 위에 마우스를 올려 툴팁 확인 | 민감한 파일이면 예상된 동작입니다. 그렇지 않으면 GitHub 설정에서 `fnmatch` 패턴을 조정합니다 |
| 저장소에서 제외 규칙이 무시됨 | 개인 저장소, 지원되지 않는 IDE(Neovim) 또는 잘못된 glob | 저장소 소유자, IDE 지원 목록, `fnmatch` 패턴 확인 | 저장소를 조직으로 옮기고, 지원되는 IDE를 사용하며, 경로 구문을 수정합니다 |
| 오래된 IDE에서 extension 연결 실패 | 더 이상 지원되지 않는 Copilot extension 버전 | IDE Extensions / Plugins 버전 확인 | IDE와 GitHub Copilot extension/plugin을 업데이트합니다 |
| VPN / 프록시에서 완성 기능 실패 | `copilot-proxy.githubusercontent.com` 차단 또는 프록시 인증 문제 | `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` | URL/포트를 허용 목록에 추가하거나 IDE에서 `-x` HTTP 프록시를 설정합니다 |
| 완성 기능은 작동하지만 Chat 실패(또는 TLS 오류) | `api.githubcopilot.com` 차단 또는 신뢰할 수 없는 프록시 CA | `curl --verbose https://api.githubcopilot.com/_ping` | Chat endpoint를 허용 목록에 추가하고 기업 root CA 인증서를 설치합니다 |

## 실제 적용 방법

반복 가능한 진단 절차에 따라 헬프데스크 티켓 세 건을 처리합니다.

**Developer A**의 경우(`config/billing.ts`에서 완성 기능이 표시되지 않음):

1. Developer A에게 VS Code 또는 JetBrains 하단의 상태 표시줄 아이콘을 확인해 달라고 요청합니다.
2. Copilot 아이콘에 **대각선**이 표시된다고 합니다. 아이콘 위에 마우스를 올리면 `Excluded by organization policy: *.ts` 또는 `*/config/**`가 표시됩니다.
3. 조직 소유자에게 `config/billing.ts`가 제외 목록에 포함되어야 하는지 확인합니다. `config/billing.ts`가 민감하지 않은 애플리케이션 라우팅 파일이고 `config/billing-keys.json`에 비밀 정보가 있다면 조직/저장소 `fnmatch` 규칙을 `"/config/**"`에서 `"/config/*-keys*"`로 좁힙니다.

**Developer B**의 경우(회사 VPN 뒤에서 연결되지 않음):

```sh
# 1. 완성 기능 및 Chat ping endpoint에 직접 연결할 수 있는지 테스트
curl --verbose https://copilot-proxy.githubusercontent.com/_ping
curl --verbose https://api.githubcopilot.com/_ping

# 2. 회사 HTTP 프록시를 통해 테스트
curl --verbose -x http://proxy.corp.example.com:8080 -i -L https://copilot-proxy.githubusercontent.com/_ping
```

`curl`에서 `unable to get local issuer certificate` 또는 인증서 폐기 오류가 표시되면 다음을 수행합니다.

1. TLS 검사 문제인지 방화벽 차단인지 확인하기 위해서만 `--insecure`를 임시로 한 번 사용해 테스트합니다.
2. 기업 프록시 root CA `.pem` 파일을 내보내 개발자 OS 신뢰 저장소에 등록합니다. Node 기반 extension 또는 Copilot CLI에서 필요한 경우 `NODE_EXTRA_CA_CERTS`에도 등록한 다음, `HTTP/2 200`이 반환될 때까지 `--insecure` 없이 `curl --verbose`를 다시 실행합니다.
3. 기업 네트워킹 팀이나 GitHub Support에 문의해야 한다면 IDE 진단 로그를 수집합니다(VS Code의 **Output > GitHub Copilot**, JetBrains의 **Help > Show Log**).

**Developer C**의 경우(제외 규칙이 적용되지 않음): 저장소가 Copilot이 활성화된 조직 소유인지(개인 fork가 아닌지) 확인하고, 개발자가 지원되는 IDE를 사용 중인지(Neovim이 아닌지) 확인합니다. `fnmatch` 규칙 구문을 살펴본 다음 IDE 창을 다시 불러옵니다.

### 진단 예시: 실패하는 엔드포인트 분리하기

문서에 나온 두 ping 엔드포인트를 서로 다른 테스트로 취급한다. 지원 시나리오에서는 인라인 완성이 동작하지만 Chat은 동작하지 않는다. copilot-proxy.githubusercontent.com/_ping에서 성공한 응답은 해당 테스트 엔드포인트에 접근할 수 있음을 보여 줄 뿐이다. api.githubcopilot.com/_ping도 동일한 프록시, 허용 목록, TLS 경로를 통해 연결된다는 뜻은 아니다. 네트워크 담당자에게 규칙 변경을 요청하기 전에 각 명령의 상태와 인증서 오류를 네트워크 상황 및 시간과 함께 따로 기록한다.

Developer A의 경우 대각선 표시와 도구 설명은 단순히 제안이 없다는 사실보다 제외 규칙의 더 강한 근거다. 표시된 규칙이 해당 경로에 적용되어야 하는지, 파일이 범위에 포함되는지 확인한다. Developer C의 경우 전파 또는 클라이언트 지원 문제와 패턴 불일치를 구분한다. 리포지토리 소유권, 지원되는 편집기인지 여부, 경로 패턴, 확장 버전을 확인하고 제외 규칙을 수정하기 전에 다시 로드한다. 이런 확인은 한 사람에게 완성이 다시 보이도록 제어를 제거하는 일을 막는다.

자세한 요청이 인증서 검증에 실패하고 검증을 끄는 경우에만 성공한다면 신뢰 체인 문제의 근거로 삼아 담당자에게 전달한다. insecure 모드나 strict-SSL 비활성화를 해결책으로 남겨 두지 않는다. 네트워크 관리자에게 승인된 기업 CA를 요청하고 관련 OS, IDE, Node 기반 구성 요소가 이를 신뢰하는지 확인한 다음 정상적인 인증서 검증 상태에서 엔드포인트 테스트를 반복한다. 티켓에 로그를 공유할 때 자격 증명과 토큰은 제거한다.

:::predict 근거: Developer B는 copilot-proxy.githubusercontent.com/_ping에서 HTTP 200을 받지만 api.githubcopilot.com/_ping은 신뢰할 수 없는 발급자를 보고하며 인증서 검사를 insecure 방식으로 할 때만 성공한다. 무엇을 확인할 수 있으며 다음 안전한 단계는 무엇인가?
테스트한 완성 엔드포인트에는 연결할 수 있지만 이 경로에서 Chat 인증서 신뢰 문제가 있음을 확인할 수 있다. 검증을 비활성화해도 안전하다는 뜻은 아니다. 네트워크 담당자에게 승인된 CA 신뢰 구성을 수정하도록 요청한 뒤 인증서 검증을 활성화한 상태로 Chat 엔드포인트를 다시 테스트한다.
:::

:::warning 자주 발생하는 문제
- **SSL 검증을 영구적으로 비활성화함(`--insecure` 또는 `http.proxyStrictSSL: false`)**: TLS 검증을 끄면 OAuth token과 독점 소스 코드가 가로채기에 노출됩니다. 적절한 CA 인증서를 설치해야 합니다.
- **Copilot 문제를 해결하면서 `github.com` 연결만 테스트함**: Copilot은 전용 endpoint(`copilot-proxy.githubusercontent.com` 및 `api.githubcopilot.com`)를 사용합니다. `github.com`에 연결된다고 해서 방화벽 허용 목록에 Copilot이 포함된 것은 아닙니다.
- **조직 저장소의 개인 fork에서도 콘텐츠 제외가 적용될 것으로 예상함**: 조직 저장소를 개인 namespace로 fork하면 저장소 수준 콘텐츠 제외가 사라집니다.
- **문제를 진단하기 전에 오래된 IDE extension 업데이트를 잊음**: 오래된 extension 빌드는 서버 프로토콜 호환성을 잃어 오해를 부르는 연결 오류를 일으킵니다.
- **언어별 완성 기능 비활성화와 콘텐츠 제외를 혼동함**: 언어별 비활성화는 콘텐츠 제외 대각선 표시 툴팁 없이 해당 언어의 완성 기능을 모두 끕니다(예: 모든 `.md` 파일).
:::

:::exam-lens 시험 대비 핵심 내용
- IDE Copilot 상태 아이콘의 **대각선**과 툴팁이 활성 **콘텐츠 제외**를 나타내는 표시임을 알아둡니다.
- **콘텐츠 제외**가 적용되지 않는 이유(조직 소유가 아닌 개인 저장소, Vim/Neovim과 같은 미지원 클라이언트, 잘못된 `fnmatch` 패턴, 오래된 extension)를 알아둡니다.
- 진단 endpoint **`https://copilot-proxy.githubusercontent.com/_ping`**(완성 기능)과 **`https://api.githubcopilot.com/_ping`**(Chat), 그리고 방화벽, 프록시, TLS 인증서 문제를 구분하는 `curl --verbose` 및 `-x` 프록시 옵션의 사용법을 기억합니다.
- 제안 기능이 누락되었을 때의 초기 분류 절차인 GitHub Status 페이지 확인, 오래된 extension 업데이트, 언어별 토글 확인, 조직 정책 확인을 알아둡니다.
:::

## 요약

- Copilot 제안 누락은 대개 GitHub 서비스 장애, 오래된 IDE extension, 언어별 토글 또는 조직 정책과 관련이 있습니다.
- 콘텐츠 제외가 활성화되면 IDE 상태 아이콘에 대각선이 표시되고 툴팁에 해당 규칙이 나타납니다.
- 콘텐츠 제외는 개인 저장소나 Vim/Neovim과 같은 미지원 편집기에는 적용되지 않으며, 대소문자를 구분하지 않는 올바른 `fnmatch` 패턴이 필요합니다.
- `copilot-proxy.githubusercontent.com/_ping` 및 `api.githubcopilot.com/_ping`에 `curl --verbose`를 사용하고 IDE 진단 로그를 확인해 기업 프록시, 방화벽, TLS 검사 문제를 해결합니다.
