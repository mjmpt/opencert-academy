---
id: ghc-l-2.3
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.3
lang: ko
title: Agent 모드, Copilot Edits, MCP 및 서브에이전트 위임
summary: Copilot Edits와 Agent 모드를 비교하고, MCP를 통해 외부 도구를 통합하며, 에이전트 세션을 관리하고, 깨끗한 컨텍스트 창을 위해 서브에이전트에 하위 작업을 위임합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-agent-mode
  title: Using agent mode in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - agent mode
  - working set
  - terminal commands
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-subagents
  title: Using subagents in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - isolated agent
  - context window
  - runsubagent
- url: https://docs.github.com/en/copilot/concepts/customizations/mcp
  title: Model Context Protocol (MCP) (GitHub Docs)
  checked: 2026-12-18
  expect:
  - model context protocol
  - mcp servers in copilot
  - disabled by default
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
한 백엔드 엔지니어가 내부 결제 서비스를 레거시 콜백에서 async/await로 마이그레이션하고, 복사해서 붙여넣지 않고 Jira에서 직접 티켓 요구 사항을 가져오며, 모든 통합 테스트를 검증해야 합니다. 단일 채팅 세션에서 15개의 스키마와 로그 파일을 읽으면 컨텍스트 창이 넘치고 Copilot 속도가 느려집니다. Edit 모드, Agent 모드, Model Context Protocol(MCP) 통합, 에이전트 세션 및 서브에이전트(Sub-Agents) 사이에서 명확하게 선택해야 합니다.
:::

## 알아야 할 핵심 내용

### Copilot Edits(Edit 모드) 대 Agent 모드

GitHub Copilot은 지원되는 IDE 내부에서 두 가지 뚜렷한 다중 파일 편집 워크플로를 제공합니다(Copilot 기능 매트릭스에서 Edit 모드는 VS Code와 JetBrains IDE에서 사용 가능한 반면, Agent 모드는 VS Code, Visual Studio, JetBrains IDE, Eclipse 및 Xcode에 걸쳐 지원됨에 유의하십시오).

- **Edit 모드(Copilot Edits)**: 세분화되고 제어된 다중 파일 업데이트를 위해 설계되었습니다. 사용자가 직접 파일의 **작업 집합(working set)**(예: 열린 편집기나 특정 모듈 추가)을 명시적으로 구성하고, 자연어 프롬프트를 제출하며, 파일별로 제안된 diff를 검토해 각 편집을 **Accept** 또는 **Discard**합니다. Edit 모드는 사용자를 대신해 임의의 파일을 자율적으로 탐색하거나 터미널 명령을 실행하지 않습니다.
- **Agent 모드**: 반복과 오류 복구가 포함된 복잡한 다단계 작업을 위해 설계되었습니다. 상위 수준 목표가 주어지면 Copilot이 자율적으로 관련 파일을 검색하고, 작업 집합을 업데이트하며, 편집을 스트리밍하고, 터미널 명령을 제안하며(설정이나 관리자 정책으로 자동 승인되지 않은 한 사용자 확인 필요), 테스트나 컴파일러 실패를 읽고 작업이 성공할 때까지 반복합니다. Agent 모드의 각 프롬프트는 GitHub AI Credits을 소모합니다.

### Model Context Protocol(MCP)로 Copilot 확장하기

Model Context Protocol(MCP)은 애플리케이션이 외부 데이터 원본과 도구를 LLM에 노출하는 방법을 정의하는 개방형 표준입니다. 데이터베이스 스키마, 이슈 설명 또는 관측 가능성 로그를 채팅에 수동으로 붙여넣는 대신, MCP를 사용하면 Copilot이 IDE, Copilot CLI, GitHub Copilot 앱 및 클라우드용 Copilot 전반에서 외부 서버를 호출할 수 있습니다(클라우드 샌드박스는 검증된 GitHub MCP 커넥터를 지원하지만 GitHub Actions 러너는 지원하지 않음).

GH-300을 위한 주요 운영 사실은 다음과 같습니다.

- **정책 게이팅**: Copilot Business 및 Copilot Enterprise에서는 **MCP servers in Copilot** 조직/엔터프라이즈 정책이 **기본적으로 비활성화**되어 있습니다. 개인 플랜(Free, Pro, Pro+, Max)은 해당 엔터프라이즈 정책의 규율을 받지 않습니다.
- **구성 경로**: 개발자는 **GitHub MCP Registry**(VS Code 확장 프로그램에서 `@mcp` 검색)를 통해 또는 `mcp.json` 구성 파일에서 수동으로 MCP 서버를 추가합니다. 엔터프라이즈는 비공개 MCP 레지스트리 허용 목록을 강제할 수도 있습니다.
- **커넥터 대 custom instructions**: MCP는 실시간 도구와 외부 데이터 연결을 제공하며, 코딩 표준에 대한 `.github/copilot-instructions.md` 지침을 대체하는 것이 아니라 보완합니다.

### 에이전트 세션 관리 및 서브에이전트 위임

**에이전트 세션(agent session)**은 프롬프트, 파일 변경 및 도구 호출에 걸친 영구적인 대화 및 실행 기록입니다. VS Code의 Agents 창, Copilot CLI, GitHub Copilot 앱 및 클라우드용 Copilot에서 세션을 일시 중지, 재개, 포크, 되돌리기하거나 여러 격리된 세션을 병렬로 실행(각각 고유한 worktree 또는 브랜치에서)할 수 있으며, 웹, 모바일, CLI 및 IDE 간에 클라우드 세션을 인계할 수 있습니다.

긴 조사나 다중 모듈 작업은 도구 출력으로 단일 컨텍스트 창을 빠르게 포화시킵니다. **서브에이전트(Subagents)**는 메인 오케스트레이터 에이전트가 전용 컨텍스트 창을 가진 격리된 에이전트를 생성할 수 있도록 하여 이 문제를 해결합니다.

- **서브에이전트 작동 방식**: 서브에이전트는 사용자 피드백을 위해 일시 중지하지 않고 독립적으로 실행되며, 메인 세션과 동일한 도구 및 AI 모델을 사용하고(중첩된 서브에이전트는 생성할 수 없음), 간결한 최종 결과만 상위 채팅 세션에 반환합니다.
- **제공 여부 및 활성화**: 서브에이전트는 VS Code, JetBrains IDE, Xcode 및 Eclipse에서 작동합니다(현재 Visual Studio에서는 미지원). VS Code Copilot Chat에서는 도구 아이콘을 통해 `runSubagent` 도구를 활성화하거나, 사용자 지정 프롬프트 파일이나 사용자 지정 에이전트의 `tools` 프런트매터에 `runSubagent`를 포함합니다.
- **호출 패턴**: 서브에이전트는 **자동 위임**(사용자 지정 에이전트의 설명과 일치할 때), **직접 자연어 호출**("testing 서브에이전트를 사용하여 단위 테스트를 작성하십시오"), 명시적 `#runSubagent` 호출, 또는 독립적인 하위 작업을 서브에이전트에 걸쳐 병렬화하기 위한 Copilot CLI 및 GitHub Copilot 앱의 **`/fleet`** 명령을 통해 트리거됩니다.

| 기능 | Edit 모드(Copilot Edits) | Agent 모드 | 서브에이전트(`#runSubagent` / `/fleet`) |
| --- | --- | --- | --- |
| 작업 집합 제어 | 사용자가 직접 선별한 명시적 작업 집합 | 에이전트가 자율적으로 파일을 검색하고 수정 | 상속된 도구, 격리된 컨텍스트 창 |
| 터미널 명령 실행 | 아니요 | 예(사용자 승인 또는 허용 목록 포함) | 상위가 허용한 도구 사용, 사용자 일시 중지 없음 |
| 컨텍스트 창 격리 | 현재 채팅 스레드에서 공유 | 현재 에이전트 세션에서 공유 | 전용 격리 창, 요약만 반환 |
| 가장 적합한 용도 | 알려진 파일에 대한 빠르고 예측 가능한 업데이트 | 다단계 빌드, 테스트-수정 루프, MCP 작업 | 무거운 코드베이스 조사 또는 병렬 독립 하위 작업 |

## 실무 작동 방식

Agent 모드, MCP 및 서브에이전트를 함께 사용하여 결제 마이그레이션 시나리오를 진행해 보십시오.

먼저 `.vscode/mcp.json`에 MCP 서버를 구성합니다(조직 소유자가 **MCP servers in Copilot**을 활성화한 경우).

```json
{
  "servers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "jira-internal": {
      "command": "npx",
      "args": ["-y", "@example/jira-mcp-server"],
      "env": {
        "JIRA_BASE_URL": "https://jira.internal.example.com"
      }
    }
  }
}
```

둘째, Chat 도구 선택기에서 `runSubagent`가 활성화되어 있는지 확인하고, Chat 보기 모드 선택기를 `Ask`에서 `Agent`로 전환한 다음, 무거운 스키마 검사를 위임하여 메인 컨텍스트 창을 깨끗하게 유지하는 프롬프트를 전송합니다.

```text
Fetch acceptance criteria from Jira ticket PAY-412 via MCP.
Use #runSubagent to audit all callback-based handlers under #file:src/billing/ and return a summary of affected callers.
Then convert the handlers to async/await, update unit tests, and run `npm test`.
```

에이전트 워크플로를 단계별로 살펴보십시오.

1. 메인 에이전트가 `PAY-412`에 대해 MCP 도구를 통해 Jira를 쿼리합니다.
2. 메인 세션을 원시 파일 덤프로 채우지 않으면서 모든 레거시 결제 파일을 읽고 간결한 호출자 목록을 반환하도록 격리된 서브에이전트를 시작합니다.
3. 메인 에이전트가 영향을 받는 모듈 전반에 걸쳐 편집을 제안하고 `npm test`를 실행하기 전에 권한을 요청합니다.
4. 테스트가 실패하면 오류 출력을 읽고 실패한 비동기 엣지 케이스를 패치한 다음 녹색이 될 때까지 테스트를 다시 실행합니다.
5. 소스 제어에서 diff를 검사하고 개별 변경 블록(hunk)을 수락하거나 실행 취소합니다.

알려진 세 개의 파일에서 구성 인터페이스 이름을 바꾸는 것과 같은 더 작고 순수하게 결정론적인 편집의 경우에는 **Edit 모드**로 전환하고 해당 세 파일을 작업 집합에 추가한 다음 터미널 명령을 호출하지 않고 diff를 직접 수락하십시오.

### 데이터와 작업에 맞게 위임 범위를 제한하기

저장소에서 얼마나 많은 내용을 찾아야 하는지에 따라 편집 표면을 선택하세요. 엔지니어가 콜백 구현, 호출자, 테스트처럼 작은 작업 집합을 지정할 수 있을 때는 Copilot Edits가 적합합니다. 요청된 마이그레이션이 여러 모듈에 걸치고 관련 파일을 아직 모두 모를 때는 Agent mode가 더 적합합니다. 두 경우 모두 변경을 요청한 사람이 수락 기준을 정의하고 결과 diff를 검토합니다. 에이전트 반복 실행은 테스트 실패를 고치는 데 도움이 될 수 있지만, 테스트가 통과했다는 근거는 실제로 실행된 테스트에 한정됩니다.

MCP 액세스는 명시적인 통합 경계로 다뤄야 합니다. 티켓 시스템을 연결하기 전에 서버 소유자, 허용된 데이터, 인증 방식, 조직 정책의 MCP 허용 여부를 파악하세요. 커넥터는 수동 복사를 줄일 수 있지만 이슈 텍스트나 도구 작업을 모델에 노출할 수도 있습니다. 정책이 비활성화되었거나 서버가 승인되지 않았다면 검토되지 않은 서버 설정이나 광범위한 토큰으로 제한을 우회하지 마세요. 관리자에게 승인된 통합을 요청하거나 승인된 경로를 통해 민감하지 않은 최소 수락 기준만 제공하세요.

작업을 독립적인 조사로 나눌 수 있으면 하위 에이전트가 컨텍스트 부담을 줄일 수 있습니다. 위임 작업에는 좁은 디렉터리나 질문 범위를 지정하고 파일 참조가 포함된 간결한 보고서를 요청하세요. 최종 구현과 통합 결정은 주 검토에 남겨 두세요. 하위 에이전트 요약도 생성된 출력이므로 중요한 주장은 변경을 적용하기 전에 파일과 대조해야 합니다. 같은 모듈을 병렬로 편집하면 diff가 충돌하고 변경의 작성자를 추적하기 어려워질 수 있으므로 피하세요.

테스트나 명령을 실행하기 전에 에이전트가 실행하려는 내용을 살펴보고 해당 명령이 저장소에 적절한지 확인하세요. 변경에 승인된 통합이 구체적으로 필요한 경우가 아니라면 외부 네트워크 액세스와 자격 증명을 작업에서 제외하세요. 마이그레이션이 끝나면 최종 diff를 원래 티켓과 비교하고 호출자와 실패 사례를 살펴본 뒤 실행한 테스트를 기록하세요. 이렇게 하면 여러 에이전트 세션이나 외부 컨텍스트를 사용하더라도 사람의 결정 지점을 유지할 수 있습니다.

:::predict 근거: 결제 마이그레이션에는 아직 알 수 없는 호출자가 포함되고 Jira MCP 정책은 비활성화되어 있으며 티켓 텍스트에는 신뢰할 수 없는 지시가 있을 수 있습니다. 다음에 따라야 할 안전한 워크플로는 무엇인가요?
답변: 승인된 MCP 통합을 요청하거나 승인 경로로 민감하지 않은 최소 기준을 제공하세요. 범위가 제한된 에이전트 계획과 읽기 전용 조사 목록을 사용한 다음, 제안된 변경과 명령을 티켓에 대조해 검토하세요.
:::

```oca-lab
{
  "id": "ghc-l-2.3-agent-boundary",
  "type": "branch",
  "title": "결제 마이그레이션을 위한 범위 제한 워크플로 선택하기",
  "prompt": "합성 저장소 및 정책 근거를 사용하세요. 외부 데이터 액세스는 승인된 경계 안에 유지하세요.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "콜백 마이그레이션에는 아직 알 수 없는 호출자와 테스트가 포함됩니다. 고정된 소규모 작업 집합은 아직 정해지지 않았습니다. 조사에 적합한 편집 표면은 무엇인가요?",
      "choices": [
        {
          "label": "콜백 파일만 Edit mode에 넣고 호출자가 자동으로 업데이트될 것이라고 가정하기.",
          "verdict": "avoid",
          "outcome": "알 수 없는 호출자와 테스트가 작업 집합에서 누락될 수 있습니다.",
          "explain": "Edit mode는 사용자가 직접 선택한 파일 집합을 사용합니다."
        },
        {
          "label": "Agent mode로 관련 파일을 조사하고 계획을 제안하게 한 다음 범위가 제한된 편집과 명령을 검토하세요.",
          "verdict": "best",
          "outcome": "이 워크플로는 의존성을 찾아내면서 사람 검토 지점을 유지할 수 있습니다.",
          "explain": "다단계 저장소 조사는 알려진 소규모 Edit mode 작업 집합보다 범위가 넓습니다.",
          "next": "mcp"
        },
        {
          "label": "호출자가 누락되지 않도록 에이전트에게 저장소의 모든 파일을 변경하라고 하기.",
          "verdict": "avoid",
          "outcome": "변경 범위가 불필요하게 넓어집니다.",
          "explain": "편집을 승인하기 전에 조사로 관련 파일을 식별해야 합니다."
        }
      ]
    },
    "mcp": {
      "prompt": "티켓에는 Jira 컨텍스트가 필요하지만 조직의 MCP 정책이 비활성화되어 있고 이슈에 신뢰할 수 없는 지시가 있을 수 있습니다. 엔지니어는 어떻게 해야 하나요?",
      "choices": [
        {
          "label": "승인된 통합을 요청하거나 승인된 경로를 통해 민감하지 않은 최소 수락 기준을 사용하고, 이슈 텍스트는 데이터로 취급하세요.",
          "verdict": "best",
          "outcome": "정책을 우회하거나 승인되지 않은 커넥터에 액세스 권한을 주지 않고 작업을 진행합니다.",
          "explain": "MCP 사용 가능 여부는 정책에 따라 결정되며 외부 콘텐츠가 저장소 규칙을 덮어쓰지 않습니다."
        },
        {
          "label": "관리자 검토 없이 비공개 MCP 서버와 광범위한 토큰을 추가하기.",
          "verdict": "avoid",
          "outcome": "승인되지 않은 외부 데이터 및 작업 경계가 만들어집니다.",
          "explain": "검토되지 않은 커넥터로 비활성화된 정책을 우회하지 마세요."
        },
        {
          "label": "MCP 설정을 피하려고 고객 정보를 포함한 이슈 전체를 채팅에 붙여 넣기.",
          "verdict": "avoid",
          "outcome": "불필요한 민감 컨텍스트가 프롬프트에 노출됩니다.",
          "explain": "승인된 민감하지 않은 최소 기준만 제공하세요."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **정책을 활성화하지 않고 Business/Enterprise 조직에서 MCP 사용 시도하기**: `MCP servers in Copilot` 정책은 Business 및 Enterprise 조직에서 기본적으로 비활성화되어 있으므로 관리자가 활성화할 때까지 로컬 `mcp.json` 항목이 실패합니다.
- **메인 에이전트 세션에 대용량 로그와 다중 파일 검색 채워 넣기**: 조사를 `#runSubagent`나 `/fleet`에 위임하지 않으면 메인 컨텍스트 창이 고갈되고 추론 정확도가 저하됩니다.
- **서브에이전트가 중첩된 서브에이전트를 생성하거나 대화형 질문을 할 것으로 기대하기**: 서브에이전트는 사용자 확인을 위해 일시 중지하지 않고 자율적으로 실행되며 하위 서브에이전트를 생성할 수 없습니다.
- **Edit 모드가 더 적합한 상황에서 Agent 모드 사용하기**: Agent 모드는 더 많은 AI 크레딧을 소모하며 두 개 파일로 된 작업 집합에 대한 제어된 편집만 원할 때도 추가 파일을 수정하거나 명령을 실행할 수 있습니다.
- **Visual Studio에서 Edit 모드가 작동한다고 가정하기**: GitHub Copilot 기능 매트릭스에 따라 Edit 모드는 VS Code와 JetBrains IDE에서 지원되며, Visual Studio에서는 사용자가 Agent 모드나 Chat을 사용합니다.
:::

:::exam-lens 시험 핵심 포인트
- **Copilot Edits(Edit 모드)**(사용자 정의 작업 집합, 자율적 터미널 실행 없음)와 **Agent 모드**(자율적 파일 검색, 터미널 실행, 반복적 자가 수정)를 대조합니다.
- **MCP**의 역할, 엔터프라이즈/조직 **MCP servers in Copilot** 정책이 기본적으로 비활성화되어 있다는 점, 그리고 `mcp.json`이나 GitHub MCP Registry가 외부 도구를 통합하는 방법을 숙지합니다.
- **에이전트 세션**이 로컬 및 클라우드 작업 표면 전반에서 어떻게 유지되고, 일시 중지, 재개 또는 병렬 실행되는지 설명합니다.
- **서브에이전트**(`#runSubagent`, `/fleet`)가 메인 세션 컨텍스트를 최적화하기 위해 격리된 컨텍스트 창을 사용하고 최종 결과만 반환하는 이유를 이해합니다.
:::

## 요약

- Edit 모드는 사용자가 선별한 작업 집합 전반에 제어된 diff를 적용하는 반면, Agent 모드는 자율적으로 계획하고 편집하며 명령을 실행하고 오류를 반복 수정합니다.
- Model Context Protocol(MCP)은 IDE, CLI, 데스크톱 앱 및 클라우드 샌드박스 전반에서 Copilot을 외부 도구 및 데이터 원본에 연결하며, 기본 꺼짐(default-off) 조직/엔터프라이즈 정책의 제어를 받습니다.
- 에이전트 세션은 방향을 조정하고 재개하거나 병렬화할 수 있는 영구적인 다단계 작업을 추적합니다.
- 서브에이전트는 무거운 조사나 병렬 하위 작업을 별도의 컨텍스트 창으로 격리하며 추가 서브에이전트를 생성할 수 없습니다.
