---
id: ghc-l-2.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.1
lang: ko
title: IDE 및 리포지토리 설정에서 콘텐츠 제외 구성
summary: fnmatch 패턴을 사용하여 리포지토리 및 조직 콘텐츠 제외를 구성하고, IDE 상태 표시기를 확인하며, 제외 경계를 이해합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/content-exclusion
  title: Content exclusion for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - inline suggestions will not be available
  - filesystem security boundary
  - third-party mcp servers
- url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
  title: Excluding content from GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - fnmatch
  - paths to exclude in this repository
  - repositories owned by an organization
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
한 금융 서비스 엔지니어링 팀은 조직 소유의 리포지토리 내부에 프로덕션 Terraform 상태 재정의 파일, 고객별 컴플라이언스 매핑 및 레거시 서명 구성을 저장하고 있습니다. 보안 팀은 GitHub Copilot이 인라인 완성, 채팅 답변 또는 Pull Request 코드 리뷰를 생성할 때 해당 파일을 절대 읽지 않도록 요구합니다. 한 개발자는 리포지토리에 `.copilotignore` 파일을 만드는 것으로 충분한지 묻고, 다른 개발자는 VS Code에서 제외된 파일로부터 파생된 타입 힌트가 Copilot에 여전히 표시된다고 보고합니다. 제외를 올바르게 구성하고 IDE에서의 작동 방식을 설명해야 합니다.
:::

## 알아야 할 핵심 내용

### 콘텐츠 제외 구성 위치 및 제어 주체

콘텐츠 제외(Content exclusion)는 **Copilot Business** 및 **Copilot Enterprise** 기능입니다(개인 Free, Pro, Pro+ 또는 Max 플랜에서는 사용할 수 없음). 제외는 임의의 리포지토리 dotfile이 아니라 GitHub.com에서 구성합니다.

- **리포지토리 수준 제외**: 리포지토리 관리자가 **Repository Settings > Copilot > Content exclusion** 아래에서 구성합니다. 리포지토리 제외는 Copilot이 활성화된 조직 소유의 리포지토리에만 적용되며 개인 리포지토리에는 적용되지 않고, 해당 리포지토리에서 작업하는 모든 Copilot 사용자에게 영향을 미칩니다.
- **조직 수준 제외**: 조직 소유자가 **Organization Settings > Copilot > Content exclusion** 아래에서 구성합니다. 조직 규칙은 해당 조직으로부터 Copilot 시트를 할당받은 모든 사용자가 작업하는 리포지토리 전반에 적용됩니다. 상속된 조직 또는 엔터프라이즈 제외는 리포지토리의 Content exclusion 페이지에 읽기 전용 회색 상자로 표시되며 리포지토리 관리자가 제거할 수 없습니다.

제외는 GitHub 설정에 저장된 `fnmatch` 스타일 경로 패턴(대소문자 구분 없음)을 사용하므로 팀은 개발자가 로컬 무시 파일을 유지하도록 의존하는 대신 감사 가시성을 갖추고 중앙에서 관리할 수 있습니다. 변경 사항이 활성 IDE 세션에 전파되는 데는 최대 약 30분이 걸릴 수 있습니다.

### IDE 내부에서 콘텐츠 제외가 작동하는 방식

지원되는 IDE(VS Code, Visual Studio, JetBrains IDE, Xcode, Eclipse 또는 Copilot CLI, Copilot 앱이나 클라우드용 Copilot 사용 시)에서 개발자가 콘텐츠 제외 규칙과 일치하는 파일을 열면 다음과 같이 동작합니다.

1. 제외된 파일을 편집하는 동안 **인라인 제안이 억제됩니다**.
2. *다른* 열린 파일에서의 인라인 제안을 위한 **컨텍스트에서 제외된 콘텐츠가 보류됩니다**(일반적으로 Copilot은 컨텍스트를 위해 인접한 열린 탭을 읽지만 제외된 탭은 건너뜀).
3. **Copilot Chat과 에이전트는 GitHub이 제어하는 Copilot 도구 내부의 답변 및 도구 기반 읽기에서 해당 파일을 제외합니다**.
4. **Copilot code review는 GitHub.com에서 Pull Request 리뷰 중 해당 파일을 건너뜁니다**.
5. **IDE의 시각적 표시기**: 활성 파일이 제외될 때마다 Copilot 상태 표시줄 아이콘에 대각선 사선(/)이 표시됩니다. 아이콘 위로 마우스를 가져가면 제외를 유발한 리포지토리 또는 조직 규칙을 설명하는 도구 설명이 표시됩니다.

Vim/Neovim 및 Azure Data Studio 같은 일부 레거시 또는 경량 편집기는 콘텐츠 제외 적용을 지원하지 않습니다.

### 중요한 경계 및 제한 사항

GH-300 시험에서는 콘텐츠 제외가 *보장할 수 없는* 항목을 구체적으로 테스트합니다.

- **파일시스템 보안 경계가 아님**: 콘텐츠 제외는 운영 체제 액세스 제어나 비밀 자격 증명 저장소가 아니라 GitHub이 제어하는 Copilot 클라이언트 내부의 애플리케이션 가드레일입니다. 파일을 읽지 않아야 하는 사용자는 리포지토리 권한이나 OS 권한을 통해 제한해야 합니다.
- **간접적인 IDE 의미 정보 유출**: IDE의 언어 서버(IntelliSense, Pylance, TypeScript 서버)는 제외된 파일에서 심볼 타입, docstring 또는 호버 시그니처를 추출할 수 있으며, 개발자가 제외되지 않은 파일에서 작업할 때 이를 메타데이터로 간접 노출할 수 있습니다.
- **서드파티 MCP 서버 및 도구**: 서드파티 Model Context Protocol 서버나 비GitHub 클라이언트는 GitHub Copilot 콘텐츠 제외를 준수한다고 보장할 수 없습니다.
- **에이전트의 간접 명령/스크립트 액세스**: IDE 에이전트, Copilot CLI 또는 Copilot 앱이 셸 명령을 실행할 때 Copilot은 직접적인 도구 읽기를 차단하고 실행 전에 명령 내 식별 가능한 파일 경로를 확인하지만, OS 샌드박싱이나 리포지토리 구조로 비밀을 분리하지 않으면 복잡한 스크립트나 파이프된 명령이 여전히 로컬 파일을 간접적으로 읽을 수 있습니다.

| 범위 / 측면 | 리포지토리 수준 제외 | 조직 수준 제외 |
| --- | --- | --- |
| 구성 주체 | 리포지토리 관리자 | 조직 소유자 |
| 적용 대상 | 조직 소유 리포지토리에서 작업하는 모든 Copilot 사용자 | 해당 조직에서 Copilot 시트를 보유한 모든 사용자 |
| 개인 리포지토리 포함 여부 | 아니요(사용자가 조직 할당 시트를 보유한 경우에도 불가) | 예(해당 조직에서 시트를 받은 사용자의 경우) |
| 리포지토리 관리자 재정의 가능 여부 | 예(리포지토리에서 정의한 규칙의 경우) | 아니요(상속된 조직 규칙은 리포지토리 설정에서 읽기 전용) |
| 플랜 요구 사항 | Copilot Business 또는 Copilot Enterprise | Copilot Business 또는 Copilot Enterprise |

## 실무 작동 방식

금융 팀의 민감한 경로를 보호하려면 지원되지 않는 로컬 무시 파일 대신 GitHub 설정에서 `fnmatch` 표기법을 사용하여 제외를 구성하십시오.

**Repository Settings > Copilot > Content exclusion**에서 **Paths to exclude in this repository** 아래에 한 줄에 하나의 따옴표로 묶인 패턴을 입력합니다(주석은 `#`으로 시작).

```yaml
# Exclude all Terraform state and override files anywhere in the repo
- "*.tfstate"
- "*.tfstate.*"
- "override.tf"

# Exclude everything under /infra/secrets/ and /compliance/mappings/
- "/infra/secrets/**"
- "/compliance/mappings/**"

# Exclude any file whose name starts with secret
- "secret*"
```

정책 동기화를 기다린 후(또는 IDE 창을 다시 로드하거나 Copilot 세션을 다시 시작하여) VS Code 또는 JetBrains에서 적용 여부를 확인합니다.

1. `/infra/secrets/prod.tfvars`를 엽니다.
2. 하단 상태 표시줄을 검사하여 Copilot 아이콘에 대각선 사선이 표시되는지 확인합니다.
3. 사선이 그어진 아이콘 위로 마우스를 가져가 도구 설명에 리포지토리 또는 조직 제외 정책 이름이 표시되는지 확인합니다.
4. 제외된 탭과 함께 `src/billing.ts` 같은 제외되지 않은 파일을 열고 `prod.tfvars` 내부 값에 대해 묻는 Chat 프롬프트를 테스트하여 Copilot이 해당 파일 내용에 액세스할 수 없는지 확인합니다.

민감한 자격 증명이 `.env` 파일이나 키 저장소에 있는 경우 콘텐츠 제외를 `.gitignore`, GitHub 푸시 보호 및 비밀 관리자와 결합하여 민감한 데이터가 버전 제어에 아예 들어가지 않도록 하십시오.

### 콘텐츠 제외를 액세스 제어로 취급하지 않고 검증하기

제외 규칙은 패턴이 의도한 저장소 경로와 일치하고 활성 Copilot 표면이 규칙을 준수할 때만 유용합니다. 먼저 규칙이 저장소 수준인지 조직에서 상속되었는지 확인하고, 이를 변경할 수 있는 관리자를 식별하세요. 그런 다음 파일의 실제 경로와 구성된 패턴을 비교하세요. 패턴이 너무 광범위하면 의도보다 많은 파일이 제외될 수 있고, 너무 좁으면 인접한 시크릿 파일이 범위에 남을 수 있습니다. 파일 이름만 보고 추측하지 말고 보안 담당자와 결과 목록을 검토하세요.

정책을 변경한 후에는 문서화된 전파 시간을 기다리고 필요한 경우 IDE 세션을 새로 고치세요. 제외된 파일을 열고 Copilot 상태 표시기와 설명 툴팁을 확인하세요. 그런 다음 제외된 콘텐츠가 있어야 답할 수 있는 무해한 질문을 제외되지 않은 파일에서 테스트하세요. 예상 동작은 Copilot이 제외된 파일을 컨텍스트로 사용하지 않는 것입니다. 실제 시크릿을 테스트 프롬프트에 넣지 마세요. 부정 테스트는 민감한 값을 다른 곳에 복사하지 않고 경계를 확인해야 합니다.

개발자에게 이 제한을 명확히 알리세요. 콘텐츠 제외는 권한이 있는 사용자나 프로세스가 파일 시스템을 통해 파일을 읽는 것을 막지 않습니다. 또한 타사 도구나 모든 IDE 의미 분석 기능이 간접 메타데이터를 제외한다고 보장할 수도 없습니다. 파일을 보면 안 되는 사람에게는 액세스를 거부하는 저장소 또는 운영 체제 권한이 필요합니다. 자격 증명은 승인된 시크릿 관리자에 보관하고 소스 제어에 커밋되었다면 제거해야 합니다.

에이전트와 스크립트가 보호된 파일을 읽으면 안 되는 경우 별도 샌드박스나 권한 경계를 사용하세요. 제외 규칙은 광범위한 셸, 경로, URL 권한을 부여할 안전한 이유가 아닙니다. 티켓을 닫기 전에 구성한 패턴, 담당 관리자, 테스트 파일 경로, IDE 표시 결과, 팀이 알려야 할 알려진 경계를 기록하세요. 이렇게 하면 보호된 파일 내용을 기록하지 않고도 통제를 검토할 수 있습니다.

:::predict 근거: 조직 정책은 `/infra/secrets/**`를 제외하지만 IDE는 `infra/secrets/prod.tfvars`에서 제외 표시기를 보여 주지 않습니다. 저장소 소유자는 로컬 제외 파일로 정책을 대체할 수 있는지 묻습니다. 무엇을 먼저 확인해야 하나요?
답변: GitHub 설정에서 경로 패턴과 상속된 조직 또는 저장소 설정을 확인하고, 정책 전파를 기다린 뒤 IDE를 새로 고친 다음 상태 표시기를 살펴보세요. 로컬 제외 파일은 구성된 통제가 아닙니다.
:::

:::warning 흔한 실수
- **GitHub 적용을 기대하며 `.copilotignore` 파일 만들기**: GitHub Copilot 콘텐츠 제외는 임의의 `.copilotignore` 파일이 아니라 GitHub 리포지토리, 조직 또는 엔터프라이즈 설정에서 구성됩니다.
- **개인 리포지토리에서 리포지토리 제외 구성 시도하기**: 리포지토리 수준 콘텐츠 제외는 Copilot이 활성화된 조직 소유의 리포지토리에서만 작동합니다.
- **제외된 파일이 서드파티 MCP 서버를 차단한다고 가정하기**: 서드파티 MCP 도구는 GitHub의 콘텐츠 제외 보장 외부에서 실행되므로 MCP 레지스트리와 서버를 별도로 제한하십시오.
- **광범위한 셸 액세스 권한으로 에이전트를 실행하면서 디스크의 제외 파일에 비밀 남겨 두기**: 에이전트가 실행하는 셸 명령은 샌드박스 처리되거나 작업 영역에서 분리되지 않으면 로컬 디렉터리를 간접적으로 검사할 수 있습니다.
- **IDE 언어 서버가 여전히 제외된 파일을 구문 분석한다는 점 잊기**: 제외되지 않은 파일에서 참조할 때 제외된 파일의 타입 정의와 호버 메타데이터가 간접적으로 유출될 수 있습니다.
:::

:::exam-lens 시험 핵심 포인트
- 콘텐츠 제외에는 Copilot Business 또는 Copilot Enterprise가 필요하며 대소문자를 구분하지 않는 `fnmatch` 패턴을 사용하여 GitHub 설정에서 구성된다는 점을 숙지합니다.
- 리포지토리 수준 제외(조직 소유 리포지토리, 해당 리포지토리의 모든 Copilot 사용자)와 조직 수준 제외(조직이 할당한 모든 Copilot 시트 보유자, 리포지토리 관리자가 재정의 불가)를 구분합니다.
- 제외의 네 가지 효과(파일 내 인라인 완성 없음, 다른 파일의 컨텍스트에서 제외, 채팅/에이전트 도구 읽기에서 제외, Copilot code review에서 건너뜀)와 IDE 상태 표시줄 사선 표시기를 식별합니다.
- 콘텐츠 제외가 OS/파일시스템 보안 경계가 아닌 이유(간접 IDE 타입/호버 정보, 서드파티 MCP 서버, Vim/Neovim 같은 미지원 편집기)를 설명합니다.
:::

## 요약

- 콘텐츠 제외는 인라인 제안, 교차 파일 컨텍스트, 채팅, 에이전트 및 Copilot code review에서 일치하는 파일을 무시하도록 GitHub Copilot에 지시합니다.
- 규칙은 Copilot Business 및 Enterprise 플랜의 리포지토리 또는 조직 설정에서 대소문자를 구분하지 않는 `fnmatch` 경로 패턴을 사용합니다.
- 지원되는 IDE는 Copilot 상태 아이콘 위에 대각선 사선을 표시하고 마우스를 가져가면 적용되는 정책을 보여 줍니다.
- 콘텐츠 제외는 보안 경계가 아니라 가드레일이므로 리포지토리 권한, 비밀 관리자 및 MCP 거버넌스와 함께 사용하십시오.
