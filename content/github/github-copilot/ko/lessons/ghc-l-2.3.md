---
id: ghc-l-2.3
exam: github-copilot
lang: ko
title: "Agent 모드, Copilot Edits, MCP 및 서브에이전트 위임"
summary: "Copilot Edits와 Agent 모드를 비교하고, MCP를 통해 외부 도구를 통합하며, 에이전트 세션을 관리하고, 깨끗한 컨텍스트 창을 위해 서브에이전트에 하위 작업을 위임합니다."
---

## 시나리오

한 백엔드 엔지니어가 내부 결제 서비스를 레거시 콜백에서 async/await로 마이그레이션하고, 복사해서 붙여넣지 않고 Jira에서 직접 티켓 요구 사항을 가져오며, 모든 통합 테스트를 검증해야 합니다. 단일 채팅 세션에서 15개의 스키마와 로그 파일을 읽으면 컨텍스트 창이 넘치고 Copilot 속도가 느려집니다. Edit 모드, Agent 모드, Model Context Protocol(MCP) 통합, 에이전트 세션 및 서브에이전트(Sub-Agents) 사이에서 명확하게 선택해야 합니다.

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

## 흔한 실수

- **정책을 활성화하지 않고 Business/Enterprise 조직에서 MCP 사용 시도하기**: `MCP servers in Copilot` 정책은 Business 및 Enterprise 조직에서 기본적으로 비활성화되어 있으므로 관리자가 활성화할 때까지 로컬 `mcp.json` 항목이 실패합니다.
- **메인 에이전트 세션에 대용량 로그와 다중 파일 검색 채워 넣기**: 조사를 `#runSubagent`나 `/fleet`에 위임하지 않으면 메인 컨텍스트 창이 고갈되고 추론 정확도가 저하됩니다.
- **서브에이전트가 중첩된 서브에이전트를 생성하거나 대화형 질문을 할 것으로 기대하기**: 서브에이전트는 사용자 확인을 위해 일시 중지하지 않고 자율적으로 실행되며 하위 서브에이전트를 생성할 수 없습니다.
- **Edit 모드가 더 적합한 상황에서 Agent 모드 사용하기**: Agent 모드는 더 많은 AI 크레딧을 소모하며 두 개 파일로 된 작업 집합에 대한 제어된 편집만 원할 때도 추가 파일을 수정하거나 명령을 실행할 수 있습니다.
- **Visual Studio에서 Edit 모드가 작동한다고 가정하기**: GitHub Copilot 기능 매트릭스에 따라 Edit 모드는 VS Code와 JetBrains IDE에서 지원되며, Visual Studio에서는 사용자가 Agent 모드나 Chat을 사용합니다.

## 시험 핵심 포인트

- **Copilot Edits(Edit 모드)**(사용자 정의 작업 집합, 자율적 터미널 실행 없음)와 **Agent 모드**(자율적 파일 검색, 터미널 실행, 반복적 자가 수정)를 대조합니다.
- **MCP**의 역할, 엔터프라이즈/조직 **MCP servers in Copilot** 정책이 기본적으로 비활성화되어 있다는 점, 그리고 `mcp.json`이나 GitHub MCP Registry가 외부 도구를 통합하는 방법을 숙지합니다.
- **에이전트 세션**이 로컬 및 클라우드 작업 표면 전반에서 어떻게 유지되고, 일시 중지, 재개 또는 병렬 실행되는지 설명합니다.
- **서브에이전트**(`#runSubagent`, `/fleet`)가 메인 세션 컨텍스트를 최적화하기 위해 격리된 컨텍스트 창을 사용하고 최종 결과만 반환하는 이유를 이해합니다.

## 요약

- Edit 모드는 사용자가 선별한 작업 집합 전반에 제어된 diff를 적용하는 반면, Agent 모드는 자율적으로 계획하고 편집하며 명령을 실행하고 오류를 반복 수정합니다.
- Model Context Protocol(MCP)은 IDE, CLI, 데스크톱 앱 및 클라우드 샌드박스 전반에서 Copilot을 외부 도구 및 데이터 원본에 연결하며, 기본 꺼짐(default-off) 조직/엔터프라이즈 정책의 제어를 받습니다.
- 에이전트 세션은 방향을 조정하고 재개하거나 병렬화할 수 있는 영구적인 다단계 작업을 추적합니다.
- 서브에이전트는 무거운 조사나 병렬 하위 작업을 별도의 컨텍스트 창으로 격리하며 추가 서브에이전트를 생성할 수 없습니다.
