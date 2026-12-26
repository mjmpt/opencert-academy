---
id: ghc-l-2.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.2
lang: ko
title: GitHub Copilot CLI 설정, 기능 및 명령
summary: 핵심 하위 명령과 사용자 지정 워크플로를 사용하여 Linux, macOS 및 Windows 전반에서 GitHub Copilot CLI를 설치, 인증 및 운영합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli
  title: GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - interactive interface
  - programmatic interface
  - shift + tab
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli
  title: Installing GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - '@github/copilot'
  - winget install github.copilot
  - brew install --cask copilot-cli
- url: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
  title: GitHub Copilot CLI command reference (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot init
  - copilot mcp
  - copilot config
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
한 DevOps 팀은 그래픽 IDE 내부보다는 주로 SSH와 터미널 멀티플렉서를 통해 Kubernetes 매니페스트, CI 파이프라인 및 bash 배포 스크립트를 관리합니다. 이 팀은 개발자 노트북(macOS, Windows PowerShell 및 Ubuntu Linux) 전반에 GitHub Copilot CLI를 배포하고, 깔끔하게 인증하며, custom instructions 및 MCP 서버를 연결하고, 수동 터미널 조회를 대체하는 CLI 하위 명령이 무엇인지 파악할 수 있는 표준화된 설정 가이드를 요청합니다.
:::

## 알아야 할 핵심 내용

### GitHub Copilot CLI 개요 및 개발자 이점

GitHub Copilot CLI는 모든 GitHub Copilot 플랜(조직/엔터프라이즈 정책에 따라 Copilot Free, Student, Pro, Pro+, Max, Business 및 Enterprise 포함)에 포함된 독립형 터미널 네이티브 AI 코딩 에이전트(`copilot`)입니다. 터미널 중심 엔지니어가 브라우저나 IDE로 전환하도록 강요하는 대신, Copilot CLI는 셸에서 직접 실행되어 코드베이스 질문에 답하고, 구현을 계획하며, 파일을 편집하고, 빌드 및 테스트 명령을 실행하며, GitHub 이슈 및 Pull Request와 상호 작용합니다.

주요 이점은 다음과 같습니다.

- **편집기 전환 불필요**: Linux 셸, macOS Terminal, Windows PowerShell, WSL 및 SSH나 IDE 통합 터미널을 통해 작동합니다.
- **두 가지 실행 모델**: 대화형 **대화형 세션(interactive sessions)**(`copilot`)과 스크립트 및 CI 파이프라인용 단발성 **프로그래밍 방식 자동화(programmatic automation)**(`copilot -p "..."`)를 모두 지원합니다.
- **내장 GitHub 통합 및 확장성**: custom instructions(`copilot init`), MCP 서버(`copilot mcp`), 플러그인(`copilot plugin`), 에이전트 스킬(`copilot skill`) 및 동적 워크플로(`copilot workflow run`)와 연결됩니다.

### 플랫폼 사전 요구 사항 및 설치 단계

Copilot CLI는 Linux, macOS(macOS 14 이상, Ventura 13.5 이상은 최선 지원) 및 Windows(PowerShell 5.1 이상 또는 최신 PowerShell 및 WSL)를 지원합니다. Linux에서는 OpenSSL 런타임 라이브러리(OpenSSL 3용 `libssl` 및 `libcrypto` 또는 일치하는 OpenSSL 1.1.1)가 필요합니다. 조직이나 엔터프라이즈를 통해 Copilot을 제공받는 경우 관리자가 **Copilot CLI** 정책을 활성화 상태로 유지해야 합니다(이는 GitHub Copilot 앱 정책과 별개임에 유의하십시오).

GitHub은 네 가지 공식 설치 방법을 제공합니다.

1. **npm(모든 플랫폼, Node.js 22 이상 필요)**: `npm install -g @github/copilot` (`~/.npmrc`에 `ignore-scripts=true`가 설정된 경우 `npm_config_ignore_scripts=false npm install -g @github/copilot`으로 재정의).
2. **WinGet(Windows)**: `winget install GitHub.Copilot`.
3. **Homebrew(macOS 및 Linux)**: `brew install --cask copilot-cli`.
4. **설치 스크립트(macOS 및 Linux)**: `curl -fsSL https://gh.io/copilot-install | bash` (또는 `wget -qO- https://gh.io/copilot-install | bash`), 선택 사항으로 `PREFIX` 또는 `VERSION` 환경 변수 지원.

인증하려면 셸에서 `copilot login`(GHE.com 환경의 경우 선택적으로 `--host HOST` 포함)을 실행하거나 대화형 세션 내부에서 `/login`을 입력하여 OAuth를 완료합니다. Windows와 macOS에서는 적격한 Microsoft Entra 로그인이나 사용자 지정 모델 공급자(BYOK)도 지원됩니다.

### 주요 CLI 하위 명령 및 대화형 기능

대화형 세션 외부에서 `copilot` 바이너리는 구성, 사용자 지정 및 업데이트를 위한 전용 하위 명령을 제공합니다.

- `copilot`: 대화형 터미널 UI를 시작하며, `Shift + Tab`을 통해 기본 **ask/execute 모드**, **plan 모드**(편집 전 요구 사항을 분석하고 계획 수립) 및 **Autopilot 모드**(다단계 작업을 자율적으로 실행) 세 가지 모드 사이를 순환합니다.
- `copilot config [KEY] [VALUE]`: 비대화형으로 CLI 설정을 읽거나 업데이트합니다.
- `copilot init`: 현재 리포지토리에 맞춘 Copilot custom instructions를 생성합니다.
- `copilot mcp`: 명령줄에서 Model Context Protocol 서버 구성을 관리합니다.
- `copilot plugin` 및 `copilot skill`: 플러그인과 에이전트 스킬을 나열, 설치, 활성화, 비활성화 또는 제거합니다.
- `copilot completion SHELL`: `bash`, `zsh` 또는 `fish`용 탭 완성 스크립트를 출력합니다.
- `copilot update` / `copilot version`: 바이너리를 업데이트하거나 버전 상태를 확인합니다.
- `copilot app`: 현재 디렉터리를 GitHub Copilot 데스크톱 앱의 새 세션으로 딥 링크합니다.
- `copilot help [TOPIC]`: `billing`, `config`, `commands`, `environment`, `logging`, `monitoring`, `permissions`, `providers` 및 `sandbox`에 대한 집중 도움말을 표시합니다.

| 설치 / 명령 | 대상 플랫폼 또는 범위 | 주요 목적 |
| --- | --- | --- |
| `npm install -g @github/copilot` | Linux, macOS, Windows(Node.js 22+) | 크로스 플랫폼 npm 설치 |
| `winget install GitHub.Copilot` | Windows | 기본 Windows 패키지 설치 |
| `brew install --cask copilot-cli` | macOS 및 Linux | Homebrew cask 설치 |
| `curl -fsSL https://gh.io/copilot-install \| bash` | macOS 및 Linux | 공식 셸 설치 프로그램(`PREFIX` 및 `VERSION` 지원) |
| `copilot login` / `/login` | 모든 플랫폼 | OAuth 인증(GHE.com용 `--host`) |
| `copilot init` | 리포지토리 루트 | 리포지토리 custom instructions 스캐폴딩 |
| `copilot mcp` | CLI 환경 | 외부 MCP 도구 및 데이터 원본 구성 |

## 실무 작동 방식

터미널에서 전체 Linux/macOS 개발자 설정 및 초기 리포지토리 온보딩을 진행해 보십시오.

```sh
# 1. Install GitHub Copilot CLI via the official script or npm
curl -fsSL https://gh.io/copilot-install | bash

# 2. Verify installation and enable bash tab completion
copilot version
copilot completion bash >> ~/.bashrc

# 3. Authenticate with GitHub via OAuth
copilot login

# 4. Initialize repository custom instructions and inspect CLI settings
cd ~/repos/platform-infra
copilot init
copilot config
```

인증이 완료되면 팀 자동화를 시작하기 전에 도움말 주제를 검사합니다.

```sh
# Review permission rules and sandbox controls
copilot help permissions
copilot help sandbox

# Check configured custom instructions and MCP servers in the repo
copilot instruction
copilot mcp
```

`copilot instruction`을 실행하면 현재 작업 디렉터리에 대해 검색된 모든 custom instructions 원본(사용자 수준, `.github/copilot-instructions.md` 및 경로별 규칙)이 나열되므로 터미널 세션이 IDE와 정확히 동일한 표준을 따르는지 확인할 수 있습니다.

### 설치, 인증, 권한 확인을 분리하기

설치가 작동하는 것은 첫 번째 확인 지점일 뿐입니다. 운영 체제에 승인된 방법으로 설치한 후 실행 파일이 예상 명령 경로에 있는지 확인하고 `copilot version`으로 설치 버전을 기록하세요. 명령이 시작되지 않으면 해당 플랫폼에 문서화된 전제 조건을 확인하세요. 예를 들어 npm에는 Node.js 요구 사항이 있고 Linux에는 OpenSSL 런타임 종속성이 있습니다. 첫 시도가 막힌 전제 조건이나 정책을 확인하기 전에 서로 다른 설치 프로그램을 반복 실행하지 마세요.

인증은 설치와 별도의 단계입니다. 개발자 계정을 관리하는 GitHub 호스트에 지원되는 로그인 흐름을 사용하세요. 조직 관리 환경에서는 관련 Copilot CLI 정책이 활성화되었는지 확인하세요. 별도의 Copilot 앱 정책이 CLI도 활성화한다고 가정해서는 안 됩니다. OAuth 토큰을 문제 해결 티켓이나 셸 기록에 붙여 넣지 마세요. 인증이 실패하면 호스트, 클라이언트 버전, 민감하지 않은 오류 텍스트를 기록한 다음 관리자에게 권한과 정책을 확인해 달라고 요청하세요.

팀 저장소에서 CLI를 사용하기 전에 디렉터리 신뢰 프롬프트를 살펴보고 해당 디렉터리의 파일과 명령이 운영자의 권한 범위에 있는지 판단하세요. 질문과 사람 검토가 유용한 작업에는 대화형 인터페이스를 사용하세요. 파이프라인이 필요한 모든 컨텍스트를 제공하고 제한된 결과를 기록할 수 있을 때만 프로그래밍 방식의 프롬프트를 사용하세요. 두 방식 모두 잘못된 출력을 만들 수 있습니다. 자동화한다고 자연어 요청이 결정론적 빌드 단계가 되는 것은 아닙니다.

익숙하지 않은 하위 명령을 추측하기보다 도움말 항목과 명령 참조를 확인하는 편이 안전합니다. `copilot help`는 권한, 구성, 샌드박스 문서로 안내할 수 있습니다. 팀이 관련 소스와 통합을 승인한 뒤에만 사용자 지정 지침과 MCP 구성을 확인하세요. 구성된 서버는 추가 데이터나 작업을 노출할 수 있으므로 소유자는 서버가 무엇에 액세스하는지 이해해야 합니다. 온보딩을 마칠 때 설치 버전, 인증 호스트, 정책 상태, 저장소 지침 출처, 테스트에 사용한 최소 권한 모드를 기록하세요.

:::predict 근거: Ubuntu 노트북에 CLI 실행 파일은 설치되어 있지만 `copilot login`이 실패합니다. 팀에는 조직 관리 시트와 관리자가 제어하는 Copilot CLI 정책이 있습니다. 운영자는 다음으로 무엇을 확인해야 하나요?
답변: 민감하지 않은 클라이언트 버전과 오류를 기록하고 플랫폼 전제 조건 및 올바른 GitHub 호스트를 확인한 다음, 재설치 전에 관리자에게 권한과 별도의 CLI 정책을 확인해 달라고 요청하세요.
:::

:::warning 흔한 실수
- **22 미만의 Node.js 또는 차단된 npm 스크립트로 설치하기**: 구버전 Node 런타임이나 `~/.npmrc`에 `ignore-scripts=true`가 설정된 상태에서 `npm install -g @github/copilot`을 사용하면 수정하지 않는 한 설치가 실패합니다.
- **Copilot CLI 정책과 GitHub Copilot 앱 정책 혼동하기**: 조직은 `Copilot CLI`와 `The GitHub Copilot app`을 별도 정책으로 제어하므로 하나를 활성화해도 다른 하나가 자동으로 활성화되지 않습니다.
- **Linux OpenSSL 런타임 종속성 건너뛰기**: 최소 Linux 컨테이너에 `libssl`/`libcrypto` 패키지가 없으면 CLI 바이너리가 시작되지 않습니다.
- **Linux에서 Microsoft Entra 로그인 사용하기**: Copilot CLI용 Microsoft Entra 인증은 Windows 및 macOS에서만 지원되며, Linux 환경에서는 GitHub OAuth 또는 지원되는 토큰/공급자 경로를 사용합니다.
- **스크립트 실행 전 `copilot help permissions` 무시하기**: 도구 승인 규칙을 구성하거나 이해하지 못하면 스크립트에서 예상치 못한 대화형 프롬프트가 뜨거나 자동화가 차단될 수 있습니다.
:::

:::exam-lens 시험 핵심 포인트
- GitHub Copilot CLI를 정의하고 대화형 모드(ask/execute, plan 및 Autopilot 모드가 있는 `copilot`)와 프로그래밍 방식 모드(`copilot -p`)를 구분합니다.
- 공식 설치 경로(Node.js 22+가 필요한 `npm install -g @github/copilot`, `winget install GitHub.Copilot`, `brew install --cask copilot-cli` 및 `gh.io/copilot-install` 스크립트)와 Linux OpenSSL 사전 요구 사항을 숙지합니다.
- CLI 하위 명령(`copilot login`, `copilot init`, `copilot config`, `copilot mcp`, `copilot plugin`, `copilot skill`, `copilot update`)을 해당 작업과 연결합니다.
- 조직/엔터프라이즈 관리자가 정책을 통해 Copilot CLI를 독립적으로 비활성화할 수 있음을 인식합니다.
:::

## 요약

- GitHub Copilot CLI는 에이전트 코딩, 코드베이스 탐색 및 GitHub 작업 실행을 Linux, macOS 및 Windows 터미널로 직접 가져옵니다.
- 설치는 npm(Node.js 22+), WinGet, Homebrew 또는 공식 설치 스크립트를 통해 수행한 다음 `copilot login`을 실행합니다.
- 주요 하위 명령은 구성(`config`), custom instructions(`init`, `instruction`), MCP 서버(`mcp`), 플러그인(`plugin`), 스킬(`skill`) 및 업데이트(`update`)를 관리합니다.
- 대화형 모드는 `Shift + Tab`으로 전환하는 ask/execute, plan 및 Autopilot 모드를 지원하며, 프로그래밍 방식 모드는 비대화형 스크립트를 지원합니다.
