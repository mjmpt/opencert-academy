---
id: ghc-l-2.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.1
lang: ko
title: IDE에서 GitHub Copilot 활성화 및 제안 트리거
summary: 지원되는 IDE 전반에 GitHub Copilot을 설치 및 활성화하고 인라인 완성, Next Edit Suggestions, 채팅 모드, 통합 CLI 및 에이전트 모드를 트리거합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-in-ides
  title: GitHub Copilot in IDEs (GitHub Docs)
  checked: 2026-12-18
  expect:
  - code suggestions
  - agent mode
  - jetbrains
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/chat-in-ide
  title: Asking GitHub Copilot questions in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - ask mode
  - agent mode
  - plan mode
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - enable or disable github copilot
  - status icon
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
한 엔터프라이즈 플랫폼 팀은 Visual Studio Code, IntelliJ IDEA, Visual Studio 및 Xcode로 나뉘어 작업하는 개발자들을 지원합니다. Copilot Business 시트를 할당한 후 헬프데스크 티켓이 접수됩니다. 한 개발자는 Markdown 파일에 대해서만 완성을 끄고 싶어 하고, 다른 개발자는 채팅 모드 선택기에서 `Agent` 옵션이 보이지 않으며, 세 번째 개발자는 인라인 고스트 텍스트(ghost text), 채팅 및 통합 CLI를 각각 언제 사용해야 하는지 알고 싶어 합니다. IDE 활성화, 설정 및 모든 트리거 작업 표면을 다루는 명확한 온보딩 가이드가 필요합니다.
:::

## 알아야 할 핵심 내용

### 지원되는 IDE 및 GitHub Copilot 활성화

GitHub Copilot은 Visual Studio Code, Visual Studio, JetBrains IDE(예: IntelliJ IDEA, PyCharm, WebStorm, GoLand, Rider 및 Android Studio), Eclipse, Xcode 및 Neovim을 포함한 주요 데스크톱 편집기에 공식 확장 프로그램 또는 플러그인을 통해 통합됩니다. GitHub Copilot 기능 매트릭스에 문서화된 것처럼 편집기마다 기능 깊이가 다릅니다. VS Code와 Visual Studio는 가장 광범위한 기능을 지원하는 반면, Neovim은 코드 완성에 중점을 둡니다.

IDE에서 Copilot을 활성화하려면 네 가지 사전 요구 사항이 필요합니다.

1. 활성 Copilot 자격: Copilot Free(월간 완성 및 크레딧 제한 적용), Copilot Student, 개인 유료 플랜(Pro, Pro+, Max) 또는 Copilot Business나 Copilot Enterprise 조직에서 할당한 시트 중 하나가 필요합니다.
2. 지원되는 최신 IDE 버전: 구버전 IDE 확장 프로그램은 Copilot 백엔드 엔드포인트와 통신하지 못할 수 있습니다.
3. IDE 마켓플레이스에서 설치한 공식 GitHub Copilot 확장 프로그램 또는 플러그인.
4. 편집기 내부에서 GitHub.com(또는 Enterprise Managed Users의 경우 엔터프라이즈 GHE.com 하위 도메인)에 대한 OAuth 인증. 단, 조직 정책이 해당 IDE를 허용해야 합니다.

로그인하면 편집기 하단 상태 표시줄의 Copilot 상태 아이콘이 실시간 상태를 보여 줍니다. 상태 아이콘을 클릭하면 완성을 전역적으로 전환하거나 현재 파일의 언어에 대해서만 완성을 비활성화할 수 있습니다(예: Python 및 TypeScript는 활성화한 상태로 두고 `markdown` 또는 `plaintext`에서는 자동 완성을 끔). JetBrains IDE에서는 고급 기본 설정이 **Settings > Tools > GitHub Copilot** 아래에 있으며, VS Code에서는 `github.copilot.*` 및 `chat.*` 네임스페이스 아래에 있습니다.

### IDE 작업 표면 전반에서 Copilot 트리거하기

개발자는 IDE에서 다섯 가지 뚜렷한 트리거 메커니즘을 통해 Copilot과 상호 작용하며, 각각 다른 작업 범위에 적합합니다.

- **인라인 코드 제안(Inline code suggestions, ghost text)**: 코드나 자연어 주석(`// find all images without alternate text`)을 입력하면 Copilot이 커서 위치에 회색으로 표시된 완성을 보여 줍니다. `Tab`을 눌러 전체 제안을 수락하거나, 편집기 단축키를 통해 단어별 또는 줄별로 수락하거나, `Esc`로 닫거나, 가능한 경우 대안을 순환할 수 있습니다.
- **Next Edit Suggestions(NES)**: 커서 위치의 텍스트만 예측하는 대신 Copilot은 파일 내에서 다음 편집이 속할 *위치*와 해당 편집의 *내용*(삽입, 수정 또는 삭제)을 모두 예측합니다. 이를 통해 함수 시그니처를 변경한 후 호출자를 업데이트하는 것과 같은 후속 편집을 건너뛰며 이어서 수행할 수 있습니다.
- **Copilot Chat(Ask 모드 및 인라인 채팅)**: 전용 Chat 패널을 열어 열린 파일과 작업 영역 아키텍처에 대해 질문하거나, 선택한 블록에서 바로 인라인 채팅을 열어 그 자리에서 코드를 리팩터링하거나 설명할 수 있습니다. 채팅 모드 선택기에서 **Ask 모드**는 파일을 자동으로 수정하지 않고 질문에 답하고 코드를 제안합니다.
- **Plan 모드 및 Agent 모드**: 모드 선택기를 **Plan 모드**로 전환하면 Copilot이 읽기 전용 도구로 코드베이스를 검사하고 파일을 건드리기 전에 구조화된 구현 계획을 초안으로 작성합니다. **Agent 모드**로 전환하면 Copilot이 어떤 파일을 읽고 편집할지 자율적으로 결정하고, 다중 파일 변경 사항을 스트리밍하며, 터미널 명령을 실행하고(달리 구성되지 않은 한 사용자 승인 대기), 테스트가 통과할 때까지 반복합니다. 드롭다운에 **Agent**가 없으면 조직 또는 엔터프라이즈 관리자가 해당 정책을 비활성화했거나 IDE 버전을 업데이트해야 합니다.
- **통합 터미널 및 Copilot CLI**: IDE의 통합 터미널 내에서 개발자는 편집기, 테스트 및 디버거와 함께 터미널 네이티브 에이전트 워크플로를 위해 `copilot`을 직접 실행할 수 있습니다.

| IDE 트리거 작업 표면 | 트리거 방법 | 가장 적합한 용도 | 변경 사항 적용 주체 |
| --- | --- | --- | --- |
| 인라인 제안(Inline suggestions) | 코드 또는 자연어 주석 입력 후 `Tab` 누르기 | 한 줄, 상용구, 반복 패턴, 빠른 TDD | 개발자가 즉시 수락 또는 무시 |
| Next Edit Suggestions | 예측된 편집 위치 및 diff 수락 | 파일 전반에 시그니처 또는 타입 편집 전파 | 개발자가 단계별로 이동하며 편집 수락 |
| 인라인 채팅(Inline Chat) | 코드를 선택하고 인라인 채팅 단축키 호출 | 한 블록에 대한 특정 리팩터링, docstring 또는 수정 | 개발자가 인라인 diff 검토 |
| Chat 보기(Ask / Plan) | Chat 사이드바를 열고 `Ask` 또는 `Plan` 선택 | 코드베이스 Q&A, 아키텍처 트레이드오프, 편집 전 계획 | 개발자가 스니펫 복사 또는 계획 승인 |
| Agent 모드 | 채팅 드롭다운에서 `Agent` 선택 | 편집 및 터미널 실행이 필요한 다단계 작업 | Copilot이 편집, 개발자가 명령 검토 및 승인 |
| 통합 Copilot CLI | IDE 터미널에서 `copilot` 실행 | 스크립트 생성, 셸 문제 해결, Git/PR 작업 | Copilot CLI가 디렉터리 및 도구 신뢰 프롬프트 표시 |

## 실무 작동 방식

Visual Studio Code 또는 JetBrains IDE에서 개발자를 온보딩할 때 다음 단계별 설정 및 트리거 확인 흐름을 따르십시오.

먼저 확장 프로그램을 설치하고 로그인합니다.

```sh
# Install the GitHub Copilot Chat extension in VS Code from the command line
code --install-extension GitHub.copilot-chat
```

JetBrains IDE에서는 **Settings > Plugins**를 열고 **GitHub Copilot**을 검색하여 플러그인을 설치한 다음 IDE를 다시 시작하고 오른쪽 하단의 Copilot 상태 아이콘에서 브라우저 OAuth 흐름을 완료합니다.

둘째, 코드 파일에서는 인라인 제안을 활성 상태로 유지하면서 산문 파일에서는 방해를 받지 않도록 VS Code `settings.json`에서 언어별 활성화를 사용자 지정합니다.

```json
{
  "github.copilot.enable": {
    "*": true,
    "markdown": false,
    "plaintext": false,
    "yaml": true
  },
  "github.copilot.nextEditSuggestions.enabled": true
}
```

셋째, 작은 모듈에서 모든 트리거 경로를 확인합니다.

1. **인라인 완성**: 소스 파일을 열고 빈 함수 위에 설명 주석(`// Parse ISO-8601 timestamps and return UTC epoch seconds`)을 입력한 다음 잠시 멈추고 고스트 텍스트가 나타나면 `Tab`을 누릅니다.
2. **인라인 채팅 및 Ask 모드**: 함수를 강조 표시하고 인라인 채팅을 열어 명시적인 오류 처리를 요청하거나, **Ask** 모드에서 Chat 보기를 열고 `#file`을 참조하여 호출자가 해당 함수를 어떻게 호출하는지 질문합니다.
3. **Agent 모드**: 채팅 모드 드롭다운을 **Agent**로 전환하고 Copilot에게 입력 유효성 검사를 추가하고 프로젝트 테스트 스위트를 실행해 달라고 요청한 다음, 제안된 각 터미널 명령이 실행되기 전에 확인하고 스트리밍된 파일 diff를 유지하기 전에 검사합니다.
4. **통합 터미널 CLI**: IDE 터미널을 열고 `copilot`을 실행하여 동일한 구독으로 터미널 액세스가 작동하는지 확인합니다.

모드 드롭다운에 `Agent`가 나타나지 않으면 로컬 설정을 문제 해결하기 전에 IDE 확장 프로그램 버전과 GitHub.com의 조직 **Copilot Policies** 페이지를 모두 확인하십시오.

:::predict 근거: 한 개발자는 Markdown에서만 제안을 끄고 싶어 하고, 다른 개발자는 로그인 후에도 Agent 모드를 볼 수 없습니다. 두 문제를 구분하려면 무엇을 확인해야 하나요?
답변: 전체를 끄지 말고 Markdown 언어의 완성을 비활성화하세요. Agent 모드는 IDE와 확장 프로그램 버전을 확인하고 관리자에게 조직 정책을 확인해 달라고 요청하세요.
:::

```oca-lab
{
  "id": "ghc-l-2.1-ide-onboarding",
  "type": "branch",
  "title": "두 가지 IDE 온보딩 보고 해결하기",
  "prompt": "합성 개발자 보고를 사용해 구체적인 설정과 올바른 에스컬레이션을 선택하세요.",
  "start": "language",
  "nodes": {
    "language": {
      "prompt": "개발자는 TypeScript에서는 인라인 제안을 원하지만 Markdown에서는 원하지 않습니다. 어떤 설정 범위가 요청에 맞나요?",
      "choices": [
        {
          "label": "상태 아이콘에서 Copilot을 전체적으로 끄기.",
          "verdict": "avoid",
          "outcome": "TypeScript에서도 제안이 중지됩니다.",
          "explain": "전체 비활성화는 사용자가 요청한 것보다 범위가 넓습니다."
        },
        {
          "label": "다른 언어의 설정은 활성화한 채 Markdown 언어에 대한 Copilot 완성을 비활성화합니다.",
          "verdict": "best",
          "outcome": "Markdown에서는 제안이 나오지 않고 TypeScript 제안은 계속 사용할 수 있습니다.",
          "explain": "언어별 제어가 요청 범위와 일치합니다.",
          "next": "agent"
        },
        {
          "label": "확장 프로그램을 제거하고 모든 언어에 다시 설치하기.",
          "verdict": "avoid",
          "outcome": "요청한 개별 설정은 구성되지 않습니다.",
          "explain": "언어별 활성화 제어를 사용하세요."
        }
      ]
    },
    "agent": {
      "prompt": "두 번째 개발자는 로그인했지만 채팅 모드 선택기에 Agent가 없습니다. 헬프데스크는 관련 없는 설정을 바꾸기 전에 무엇을 확인해야 하나요?",
      "choices": [
        {
          "label": "인증에 실패했다고 가정하고 개발자의 액세스 토큰을 요청하기.",
          "verdict": "avoid",
          "outcome": "근거 없이 민감한 자격 증명을 요청합니다.",
          "explain": "개발자는 이미 로그인했으므로 클라이언트 지원 여부와 정책을 확인하세요."
        },
        {
          "label": "IDE와 Copilot 확장 프로그램이 최신인지 확인한 뒤 관리자에게 조직 정책을 확인해 달라고 요청하세요.",
          "verdict": "best",
          "outcome": "클라이언트와 정책 원인을 직접 확인합니다.",
          "explain": "모드가 숨겨져 있다면 클라이언트 버전 또는 관리자 정책 때문일 수 있습니다."
        },
        {
          "label": "Agent 옵션을 표시하기 위해 모든 터미널 도구를 활성화하기.",
          "verdict": "avoid",
          "outcome": "광범위한 권한 변경으로는 모드가 보이지 않는 이유를 확인할 수 없습니다.",
          "explain": "도구 권한과 모드 사용 가능 여부는 서로 다른 통제입니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **구버전 IDE 또는 Copilot 확장 프로그램 실행하기**: 오래된 확장 프로그램 릴리스는 Copilot 엔드포인트와의 호환성을 잃고 Agent 모드나 Next Edit Suggestions 같은 최신 작업 표면이 없습니다.
- **언어별이 아닌 전역으로 Copilot 비활성화하기**: Markdown이나 일반 텍스트 메모만 끄려다가 전역적으로 **Disable Completions**를 클릭하면 모든 곳에서 제안이 꺼집니다.
- **사소한 한 줄 편집에 Agent 모드 사용하기**: Agent 모드는 다단계 도구 호출을 오케스트레이션하고 인라인 완성보다 AI 크레딧을 빠르게 소모하므로 작고 국소적인 편집에는 인라인 고스트 텍스트나 Ask 모드를 사용하십시오.
- **누락된 Agent 모드를 로컬 버그로 착각하기**: 확장 프로그램이 설치되고 로그인되어 있더라도 조직 및 엔터프라이즈 정책에 의해 Agent 모드나 MCP 도구가 숨겨질 수 있습니다.
- **엔터프라이즈 GHE.com 인증 차이 무시하기**: `*.ghe.com`에서 Enterprise Managed Users를 사용하는 개발자는 개인 `github.com`으로 인증하지 않고 로그인하기 전에 엔터프라이즈 호스트 엔드포인트를 구성해야 합니다.
:::

:::exam-lens 시험 핵심 포인트
- 지원되는 IDE(VS Code, Visual Studio, JetBrains IDE, Eclipse, Xcode, Neovim)를 파악하고 편집기마다 기능 제공 여부가 다름을 인식합니다.
- 상태 아이콘이나 IDE 설정을 사용하여 Copilot을 전역적으로 전환하는 방법과 특정 언어에 대해 전환하는 방법을 구분합니다.
- 각 IDE 트리거 작업 표면(인라인 제안, Next Edit Suggestions, Ask 모드, Plan 모드, Agent 모드, 통합 CLI)을 적절한 작업 범위와 연결합니다.
- IDE 채팅 드롭다운에 `Agent` 모드가 없을 수 있는 이유(관리자 정책 제한 또는 구버전 클라이언트)를 식별합니다.
:::

## 요약

- GitHub Copilot은 개인 또는 엔터프라이즈 계정으로 인증되어 VS Code, Visual Studio, JetBrains IDE, Eclipse, Xcode 및 Neovim에서 실행됩니다.
- 상태 표시줄 제어와 편집기 구성을 통해 완성을 전역적으로 또는 언어별로 전환할 수 있습니다.
- 개발자는 작업 복잡도에 따라 인라인 제안, Next Edit Suggestions, Ask 모드, Plan 모드, Agent 모드 및 통합 터미널 CLI 중에서 선택합니다.
- 기능 제공 여부는 IDE 매트릭스와 조직 또는 엔터프라이즈 정책 모두에 따라 달라집니다.
