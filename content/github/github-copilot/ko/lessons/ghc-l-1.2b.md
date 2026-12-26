---
id: ghc-l-1.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.2
lang: ko
title: 팀 워크플로에서 GitHub Copilot을 책임감 있게 운영하기
summary: Copilot 운영을 위한 팀 거버넌스, 인간 참여(human-in-the-loop) 리뷰 책임성, 에이전트 승인 경계 및 투명성 실무를 수립합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/review-ai-generated-code
  title: Review AI-generated code (GitHub Docs)
  checked: 2026-12-18
  expect:
  - human expertise
  - pull requests
  - best practices
- url: https://docs.github.com/en/copilot/get-started/enterprise-ai-governance
  title: Adopting GitHub Copilot in your enterprise (GitHub Docs)
  checked: 2026-12-26
  expect:
  - governance controls
  - audit logs
  - getting approval of GitHub Copilot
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
GitHub Copilot Business를 배포한 지 6개월 후, 한 SaaS 기업은 Pull Request 양이 두 배로 늘어났지만 코드 리뷰어들은 하나의 커밋에 리팩터링, 새 기능 및 생성된 테스트가 뒤섞인 1,500줄짜리 AI 지원 Pull Request에 대해 불만을 토로합니다. 또한 한 엔지니어는 일상적인 변경 사항을 인간 리뷰어가 보지 않아도 되도록 Copilot code review가 리포지토리의 2인 리뷰어 컴플라이언스 규칙을 충족할 수 있는지 묻습니다. 엔지니어링 조직을 위한 책임 있는 운영 실무를 정의해야 합니다.
:::

## 알아야 할 핵심 내용

### 인간의 책임성과 리뷰 소유권

GitHub Copilot을 책임감 있게 운영한다는 것은 모든 의사 결정 지점에서 인간 엔지니어가 책임을 지도록 유지하는 것을 의미합니다. Copilot 인라인 제안이나 Copilot cloud agent 모두 병합된 코드에 대한 법적, 보안적 또는 운영적 소유권을 맡지 않습니다. 팀에서는 Pull Request 작성자가 자신이 제출한 모든 줄을 이해하고, 설계가 시스템에 왜 적합한지 설명하며, 자동화된 검사가 실제 요구 사항을 반영하는지 확인할 책임을 계속 집니다.

- **Copilot code review 기본값**: 기본적으로 Copilot code review는 `Approve`나 `Request changes` 대신 `Comment` 리뷰를 게시하므로 브랜치 보호의 필수 인간 승인 횟수에 포함되지 않습니다. 승인이 가능하도록 구성된 경우에도 규제를 받는 팀은 프로덕션 브랜치에 인간 코드 소유자 승인을 필수로 유지합니다.
- **작고 리뷰 가능한 Pull Request**: 처리량이 높은 AI 코딩은 거대한 diff를 만들기 쉽습니다. 책임 있는 팀은 인간 리뷰어가 수천 줄을 대충 훑어보는 대신 로직, 오류 처리 및 보안 경계를 실제로 검사할 수 있도록 작고 범위가 지정된 Pull Request를 강제합니다.
- **워크플로의 투명성**: 팀은 AI 지원이 승인된 영역을 문서화하고, 버전 제어(`.github/copilot-instructions.md`)에서 custom instructions를 공유하며, 에이전트 작업에 대한 감사 가시성을 보존합니다.

### 에이전트 작업 및 권한 제어

팀이 인라인 완성에서 에이전트 모드, Copilot CLI 및 Copilot cloud agent로 이동할수록 책임 있는 운영을 위해서는 명시적인 운영 가드레일이 필요합니다.

- **인간 참여(Human-in-the-loop) 체크포인트**: IDE 에이전트 모드와 Copilot CLI에서 개발자는 좁은 허용 목록이 명시적으로 승인되지 않은 한 실행 전에 제안된 계획을 검토하고(Plan 모드 또는 `/plan` 사용), 스트리밍되는 파일 diff를 검사하며, 실행 전 터미널 명령을 확인합니다.
- **범위가 지정된 클라우드 에이전트 환경**: Copilot cloud agent의 경우 리포지토리 규칙 집합이 보호된 브랜치를 규율하며, 관리자는 에이전트가 토큰을 유출하거나 승인되지 않은 외부 API를 호출하지 못하도록 사용자 지정 환경 설정, 방화벽 규칙 및 MCP 서버 허용 목록을 제어합니다.
- **감사 가능성 및 정책 거버넌스**: 엔터프라이즈 및 조직 관리자는 감사 로그(180일 동안 보관되며 SIEM으로 스트리밍 가능)를 통해 정책 변경, 시트 할당 및 GitHub.com 에이전트 활동을 모니터링하며, 로컬 IDE 프롬프트는 엔터프라이즈 감사 로그에 기록되지 않는다는 점을 유념합니다.

### 팀 규범, custom instructions 및 피드백 정렬

표준이 암묵지가 아니라 리포지토리에 존재할 때 책임 있는 운영이 가장 잘 작동합니다. 팀은 아키텍처 규칙, 금지된 API, 테스트 기대치 및 리뷰 체크리스트를 `.github/copilot-instructions.md`와 `.github/instructions/*.instructions.md`에 코드화합니다. 조직 정책이 피드백 수집을 허용할 때 GitHub.com이나 지원되는 IDE에서 Copilot이 유용하거나 유용하지 않은 제안을 하면, 엔지니어는 기밀 데이터를 붙여넣지 않고 좋아요/싫어요 피드백을 제출하며, 리드는 생성된 단순 코드 줄 수를 측정하는 대신 결함률 및 PR 주기 시간과 함께 Copilot 사용 메트릭을 검토합니다.

| 운영 영역 | 통제되지 않은 AI 실무 | 책임 있는 Copilot 팀 실무 | 거버넌스 메커니즘 |
| --- | --- | --- | --- |
| Pull Request 크기 | 관련 없는 편집이 섞인 1,500줄 AI 덤프 | 인간 요약 리뷰를 거치는 작고 단일 목적인 PR | PR 템플릿 및 팀 리뷰 규범 |
| 승인 권한 | `main` 병합을 AI 리뷰에 의존 | CI 검사와 함께 인간 코드 소유자 승인 필수 | 리포지토리 브랜치 규칙 집합 |
| 에이전트 실행 | 로컬 터미널에서 무차별 `--allow-all` 사용 | 먼저 계획 수립, 수동 또는 좁은 범위의 `--allow-tool` 승인 | CLI 권한 모드 및 엔터프라이즈 관리 설정 |
| 팀 코딩 표준 | 각 개발자가 임의로 프롬프트 작성 | 버전 관리되는 공유 지침 및 프롬프트 파일 | `.github/copilot-instructions.md` 및 `.github/prompts/` |
| 컴플라이언스 모니터링 | 수락률이나 생성된 줄 수만 추적 | 감사 로그, SIEM 경고 및 결함/보안 메트릭 검토 | 엔터프라이즈 감사 로그(`180`일) 및 SIEM 스트리밍 |

## 실무 작동 방식

리포지토리 표준, PR 템플릿 및 관리자 거버넌스 검사 전반에 걸쳐 책임 있는 운영을 실행에 옮기십시오.

첫째, 작성자가 리뷰를 요청하기 전에 AI 지원 코드의 검증을 확인하도록 `.github/pull_request_template.md`에 간결한 섹션을 추가합니다.

```markdown
## Validation Checklist
- [ ] I reviewed all lines in this diff, including any AI-generated or agent-edited code.
- [ ] Unit and integration tests cover edge cases and failure paths, not just happy paths.
- [ ] No secrets, tokens, or new unvetted dependencies were introduced.
- [ ] Local build, linter, and security checks passed.
```

둘째, Copilot이 VS Code, JetBrains, CLI 및 Copilot code review 전반에서 운영 가드레일을 자동으로 준수하도록 `.github/copilot-instructions.md`에 팀 기대치를 표준화합니다.

```markdown
# Team Engineering Standards
- Keep changes tightly scoped to the requested issue; avoid unrelated refactoring in the same diff.
- Require explicit error handling and structured logging without sensitive user fields.
- Flag any new external package or network call for security review before use.
```

셋째, GitHub.com(`Enterprise Settings > Audit log` 또는 `Organization Settings > Audit log`)에서 GitHub 감사 로그 검색 구문을 사용하여 조직 및 감사 준비 상태를 확인합니다.

```text
action:copilot
actor:Copilot
```

`action:copilot`으로 필터링하면 정책이나 시트 변경(예: `copilot.cfb_seat_assignment_created`)이 표시되고, `actor:Copilot`은 GitHub.com에서의 에이전트 작업을 추적합니다. 해당 이벤트를 SIEM으로 스트리밍하면 180일의 GitHub 감사 로그 보존 기간을 넘어 기록을 보관할 수 있습니다.

### 인계 단계마다 거버넌스를 명확하게 하기

작성자, 검토자, 저장소 소유자, 조직 관리자는 서로 다른 책임을 집니다. 작성자는 제출하는 모든 행을 이해하고 설명합니다. 검토자는 설계와 테스트를 평가합니다. 저장소 소유자는 브랜치 보호를 구성하고 저장소 지침을 관리합니다. 조직 관리자는 사용할 수 있는 Copilot 기능과 피드백 설정을 결정합니다. 명확한 워크플로는 AI 검토나 성공 상태가 책임을 인수했다고 가정하지 않고 각 검사를 이러한 역할 중 하나에 할당합니다.

리팩터링, 기능, 생성된 테스트가 섞인 1,500행 변경은 실용적인 경우 독립적으로 검토할 수 있는 풀 리퀘스트로 나누어야 합니다. 이렇게 나누면 검토자가 각 변경을 하나의 요구 사항과 연결하고 회귀 위치를 찾기 쉬워집니다. 안전하게 분리할 수 없다면 작성자가 관련 커밋을 묶고 정확한 요약을 제공하며 위험도가 높은 파일과 테스트를 표시할 수 있습니다. 생성된 테스트는 코드의 현재 출력만 반복하는 것이 아니라 중요한 결과를 어설션하는지 검토해야 합니다.

지원되는 런타임 버전, 승인된 라이브러리, 빌드 명령, 금지된 로깅 방식과 같은 안정적인 기대 사항을 저장소 지침에 기록하세요. 디렉터리마다 다른 규칙이 필요하면 경로별 지침 파일을 사용하세요. 이러한 파일은 Copilot에 컨텍스트를 제공하지만 컴파일러 검사, 브랜치 규칙, 액세스 제어를 대체하지 않습니다. 풀 리퀘스트 템플릿은 작성자에게 diff를 읽었는지, 관련 검사를 실행했는지, 새 종속성을 공개했는지 확인하도록 요청할 수 있습니다. 기계적으로 복사하지 않고 실제로 작성할 수 있도록 체크리스트를 짧게 유지하세요.

감사 기록은 관리자가 정책 변경, 시트 할당 이벤트, GitHub.com 에이전트 활동을 검토하는 데 도움이 됩니다. 모든 로컬 IDE 프롬프트의 대화 기록을 제공하지는 않습니다. 해당 프롬프트가 모두 캡처된다고 가정하는 모니터링 목표를 설정하지 마세요. 사용 가능한 감사 이벤트를 풀 리퀘스트 검토 기록, CI 결과, 결함 보고서, 보안 결과와 함께 확인하세요. 지표는 팀이 약한 통제를 찾도록 도와야 하며, 신중한 검토를 희생하면서 더 많은 생성 코드나 더 빠른 병합을 보상해서는 안 됩니다.

:::predict 근거: 1,500행 풀 리퀘스트에 리팩터링과 기능이 섞여 있고 저장소는 사람 승인 두 건을 요구합니다. Copilot 검토는 기본적으로 `Comment` 검토를 게시합니다. 팀은 어떻게 해야 하나요?
답변: 실용적인 경우 작업을 범위가 제한된 변경으로 나누고, 필수 사람 승인을 유지하며, 작성자와 검토자가 diff 및 관련 테스트 근거를 살펴보도록 하세요.
:::

```oca-lab
{
  "id": "ghc-l-1.2b-review-governance",
  "type": "branch",
  "title": "AI 지원 변경을 검토 가능한 상태로 유지하기",
  "prompt": "합성 풀 리퀘스트와 저장소 승인 근거를 사용해 검토 가능한 경로를 선택하세요.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "1,500행 풀 리퀘스트에 리팩터링, 새 기능, 생성된 테스트가 섞여 있습니다. 검토자는 동작 변경을 빠르게 파악할 수 없습니다. 작성자는 무엇을 해야 하나요?",
      "choices": [
        {
          "label": "전체 diff를 유지하고 Copilot 요약만 검토 자료로 요청하기.",
          "verdict": "avoid",
          "outcome": "기반 로직과 테스트 어설션은 확인되지 않은 채 남습니다.",
          "explain": "요약은 탐색을 돕지만 diff 읽기를 대신하지 않습니다."
        },
        {
          "label": "안전한 경우 범위가 제한된 풀 리퀘스트로 나누고, 분리할 수 없는 파일과 테스트는 설명에 기록하세요.",
          "verdict": "best",
          "outcome": "검토자는 각 변경을 요구 사항과 근거에 연결할 수 있습니다.",
          "explain": "범위가 작으면 관련 없는 diff를 훑는 대신 동작을 살펴보기 쉽습니다.",
          "next": "approval"
        },
        {
          "label": "목적을 확인하지 않고 diff를 짧게 만들기 위해 생성된 테스트를 제거하기.",
          "verdict": "avoid",
          "outcome": "유용한 커버리지를 잃을 수 있고 코드는 검증되지 않은 채 남습니다.",
          "explain": "어설션을 살펴보고 중요한 요구 사항을 검증하는 테스트를 유지하세요."
        }
      ]
    },
    "approval": {
      "prompt": "Copilot 검토가 `Comment` 검토를 게시했지만 브랜치 규칙은 사람 승인 두 건을 요구합니다. 이 검토만으로 풀 리퀘스트를 병합할 수 있나요?",
      "choices": [
        {
          "label": "예. 자동화된 검토 댓글을 필수 사람 승인 중 하나로 취급하세요.",
          "verdict": "avoid",
          "outcome": "구성된 승인 요구 사항이 충족되지 않습니다.",
          "explain": "브랜치 규칙에서는 검토 상태와 검토자 신원이 중요합니다."
        },
        {
          "label": "예. CI가 통과했으므로 자동 검사가 검토를 대신합니다.",
          "verdict": "avoid",
          "outcome": "두 번째 사람 검토가 여전히 필요합니다.",
          "explain": "CI 근거와 사람 승인은 서로 다른 역할을 합니다."
        },
        {
          "label": "아니요. 사람 승인 두 건을 유지하고 병합 전에 검사 결과와 작성자 설명을 확인하세요.",
          "verdict": "best",
          "outcome": "저장소에 명시된 승인 경계를 유지합니다.",
          "explain": "기본 Comment 검토는 사람 승인 요구 사항을 충족하지 않습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **수락된 코드 줄 수만으로 Copilot 성공 여부 측정하기**: 유출된 버그, 보안 발견 사항 또는 리뷰 지연 시간을 추적하지 않고 높은 수락량만 강조하면 비대하고 리뷰되지 않은 diff를 장려하게 됩니다.
- **Copilot code review가 인간 동료 리뷰를 대체하도록 두기**: 자동화된 AI 리뷰는 많은 버그를 빠르게 포착하지만 조직의 위험 감수 수준이나 비즈니스 트레이드오프를 이해하지 못합니다.
- **에이전트가 관련 없는 파일 전반에서 통제 없이 실행되도록 두기**: `/plan`을 건너뛰거나 작업 집합(working set) 범위를 지정하지 않으면 리뷰어의 집중력을 고갈시키는 광범위한 diff가 생성됩니다.
- **엔터프라이즈 감사 로그가 로컬 IDE 프롬프트를 캡처한다고 가정하기**: 감사 로그는 정책 변경, 시트 이벤트 및 GitHub.com 에이전트 작업을 추적하며, 개발자의 로컬 편집기에 입력된 개별 프롬프트는 기록하지 않습니다.
- **평가 없이 규제 대상 리포지토리에서 프리뷰 기능 활성화하기**: 프리뷰 기능은 동작이 변경되거나 완전한 정책 적용이 부족할 수 있으므로 비프로덕션 리포지토리에서 먼저 파일럿을 진행하십시오.
:::

:::exam-lens 시험 핵심 포인트
- AI 지원 코드에 대한 책임은 인간 개발자에게 있으며, Copilot code review는 기본적으로 필수 인간 승인을 우회하지 않는 `Comment` 리뷰를 게시한다는 점을 숙지합니다.
- 팀이 Copilot을 안전하게 운영하는 방법인 작고 범위가 지정된 PR, 공유 custom instructions, 브랜치 규칙 집합, 인간 참여 에이전트 승인 및 SIEM 지원 감사 로그를 식별합니다.
- GitHub 감사 로그가 기록하는 항목(180일 동안 정책 변경, 시트 할당, GitHub.com 에이전트 활동)과 제외하는 항목(로컬 IDE 프롬프트 텍스트)을 구분합니다.
- 에이전트 실행 전에 계획을 세우고 리포지토리 가드레일을 버전 제어에 유지하는 것이 팀 전반의 일탈을 방지하는 이유를 이해합니다.
:::

## 요약

- 책임 있는 Copilot 운영에는 인간의 책임성, 작고 리뷰 가능한 PR 및 보호된 브랜치에 대한 필수 인간 승인이 필요합니다.
- 팀은 아키텍처, 보안 및 테스트 규범을 공유 리포지토리 custom instructions와 PR 체크리스트에 코드화합니다.
- 에이전트 워크플로는 `/plan` 미리보기, 범위가 지정된 도구 권한, 브랜치 규칙 집합 및 통제된 클라우드 환경을 통해 안전하게 유지됩니다.
- 관리자는 단순 코드 양이 아니라 감사 로그(`action:copilot`, `actor:Copilot`), SIEM 스트리밍 및 품질 메트릭으로 거버넌스 태세를 모니터링합니다.
