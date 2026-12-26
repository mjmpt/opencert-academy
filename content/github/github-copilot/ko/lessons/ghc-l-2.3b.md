---
id: ghc-l-2.3b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.3
lang: ko
title: 코드 리뷰, Spaces, Spark, 사용자 지정 지침 및 프롬프트 파일
summary: Copilot code review, Spaces, PR 요약, custom instructions, prompt files 및 채팅 슬래시 명령으로 저장소 품질을 표준화하고 Spark의 수명 주기를 이해합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-code-review
  title: Using GitHub Copilot code review (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot code review
  - fix with copilot
  - comment
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/spaces
  title: About GitHub Copilot Spaces (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot spaces
  - evergreen expert
  - copilot free
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/custom-instructions
  title: Custom instructions for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - personal instructions
  - repository custom instructions
  - organization custom instructions
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-files
  title: Prompt files for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - .prompt.md
  - .github/prompts/
  - standalone markdown templates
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
한 엔지니어링 팀은 일관된 pull request 리뷰, 레거시 마이크로서비스를 읽는 신입 직원을 위한 더 빠른 온보딩, VS Code와 GitHub.com 전반에서 표준화된 테스트 생성 프롬프트를 원합니다. 현재 개발자들은 매일 아침 Copilot Chat에 같은 스타일 규칙을 붙여 넣고, 모호한 PR 설명을 작성하며, Copilot Spaces가 일반 채팅과 어떻게 다른지 또는 GitHub Spark가 프로토타이핑에 어떻게 활용되는지 묻습니다. code review, Spaces, PR 요약, custom instructions, prompt files 및 Chat 명령을 사용해 팀의 Copilot 워크플로를 표준화해야 합니다.
:::

## 알아야 할 내용

### Copilot code review 및 Pull Request 요약

GitHub.com과 지원되는 IDE에서 **Copilot code review**는 평균 30초 이내에 pull request의 diff와 메타데이터를 분석하고, **High**, **Medium**, **Low** 심각도 레이블과 클릭 가능한 수정 제안을 포함한 인라인 댓글을 남깁니다. 시험에서 특히 눈여겨볼 두 가지 세부 사항은 다음과 같습니다.

- **리뷰 상태**: 기본적으로 Copilot은 `Approve` 또는 `Request changes`가 아니라 `Comment` 리뷰를 게시하므로, 별도로 설정하지 않으면 필수 사람 검토 승인을 충족하지 않습니다. 리뷰 댓글에서 **Fix with Copilot**을 클릭하면 Copilot cloud agent가 수정 작업을 수행하도록 위임하는 pull request 댓글 초안을 작성합니다. 단, 이 기능이 활성화되어 있어야 합니다.
- **사용자 지정 리뷰 기준**: 개인 설정에서 비활성화하지 않는 한 Copilot code review는 저장소의 custom instructions를 따릅니다. 따라서 팀은 접근성, 보안 또는 로깅 체크리스트를 모든 PR에서 자동으로 적용할 수 있습니다.

pull request 작성자는 **Copilot pull request summaries**를 사용해 PR 설명이나 댓글 안에서 Copilot 아이콘의 `Summary`를 통해 요약을 바로 생성할 수 있습니다. 요약 생성 시 설명 필드에 이미 입력된 텍스트는 Copilot이 무시하므로, 빈 설명 필드에서 시작하고 결과를 게시 전에 수정하세요.

### Copilot Spaces 및 GitHub Spark

- **Copilot Spaces**: Spaces는 Copilot Free를 포함한 모든 Copilot 라이선스에서 사용할 수 있는, 선별해 공유할 수 있는 지식 컨테이너입니다. Space에는 저장소, 코드 파일, pull request, 이슈, 자유 형식 메모나 대화 기록, 이미지, 업로드 파일을 넣어 Copilot Chat을 위한 근거 기반 컨텍스트를 구성할 수 있습니다. Space에 포함된 GitHub 기반 소스는 저장소 변경 사항에 따라 자동으로 동기화됩니다. 따라서 Space는 온보딩, 인시던트 런북, 여러 저장소에 걸친 아키텍처를 위한 지속적으로 업데이트되는 도메인 지식 도우미로 활용할 수 있습니다. 조직 소유 Space는 역할 기반 공유(`admin`, `editor`, `viewer` 또는 `no access`)를 지원합니다. 개인 Space는 비공개로 유지하거나, 지정된 사용자와 공유하거나, 공개하여 보기 전용으로 공유할 수 있습니다.
- **GitHub Spark**: GitHub Spark는 관리형 스토리지와 추론 기능을 갖춘 풀 스택 웹 프로토타입("sparks")을 자연어로 만들고 미리 보기 한 다음 GitHub 저장소로 내보내는 도구로 처음 소개되었습니다. 2026년 8월 기준, GitHub는 `github.com`의 독립형 Spark 환경을 종료한다고 발표했습니다. 2026년 8월 4일에는 새로운 Spark 생성을 비활성화하고, 2026년 8월 31일에는 대시보드 내보내기를 종료하며, 자연어 앱 프로토타이핑은 VS Code, Copilot CLI 및 GitHub Copilot 앱의 GitHub Copilot 워크플로로 전환됩니다. GH-300에서는 Spark의 개념인 저장소 내보내기를 지원하는 빠른 자연어 앱 프로토타이핑과 최신 Copilot agent 워크플로를 함께 이해해야 합니다.

### Custom instructions와 prompt files 비교

팀은 서로 보완하는 두 가지 Markdown 방식을 사용해 Copilot 동작을 사용자 지정합니다.

- **Custom instructions(항상 적용되는 컨텍스트)**: 적용 범위 내 Copilot 상호작용에 자동으로 주입됩니다. GitHub는 **Personal instructions**(GitHub.com 또는 로컬 CLI의 사용자 기본 설정), **Repository custom instructions**(저장소 전체에 적용되는 `.github/copilot-instructions.md`, 경로의 `applyTo` glob에 적용되는 `.github/instructions/*.instructions.md`, 에이전트용 `AGENTS.md`), **Organization custom instructions**(조직 전체의 보안 및 규정 준수 표준)을 지원합니다. 저장소 전체 지침과 경로별 지침이 모두 존재하면 두 지침이 모두 적용됩니다.
- **Prompt files(`.github/prompts/*.prompt.md`)**: 채팅에서 필요할 때 수동으로 호출하는 독립형 재사용 Markdown 템플릿입니다. VS Code, Visual Studio, JetBrains IDE 및 Xcode에서 지원됩니다. Prompt files에는 입력 변수를 지정하고, 허용되는 `tools`(예: `runSubagent`)를 선언하며, API 보안 리뷰나 React 폼 스캐폴딩과 같은 반복 가능한 워크플로를 표준화할 수 있습니다.

### Copilot Chat의 제한, 옵션, 피드백 및 명령

Copilot Chat은 코딩, 디버깅, 테스트, 저장소 워크플로를 위한 도구입니다. 일반적인 비코딩 주제용 도구는 아니며, 기본 지원 언어는 영어입니다. 사용자는 **`@` 멘션**(파일, 이슈, PR, 저장소, 확장)을 사용하거나 `#` 변수(`#file`, `#selection`)를 지정해 필요한 컨텍스트를 첨부할 수 있습니다. GitHub.com에서는 `/new`, `/clear`, `/delete`, `/rename`과 같은 **`/` 슬래시 명령**을 사용해 일반 작업을 빠르게 수행할 수 있습니다. 지원되는 IDE에서는 `/tests`, `/fix`, `/explain`, `/doc`과 같은 IDE 명령도 사용할 수 있습니다. 조직 정책에서 **Opt in to user feedback collection**을 활성화하면 사용자는 응답에 좋아요 또는 싫어요를 표시할 수 있습니다. 모델 선택 드롭다운과 사용량 한도는 요청별 크레딧 소비량을 관리합니다.

| 기능 | 실행 방식 / 위치 | 범위 / 지속성 | 가장 적합한 용도 |
| --- | --- | --- | --- |
| `.github/copilot-instructions.md` | 자동 | 저장소 전체 | 기술 스택, 빌드 및 테스트 명령, 코딩 규칙 |
| `.github/instructions/*.instructions.md` | 경로 glob에 따라 자동 적용 | 저장소 내 일치하는 파일 | 언어별 또는 디렉터리별 규칙 |
| `.github/prompts/*.prompt.md` | Chat에서 수동 선택 | 한 번 호출한 작업 | 반복 가능한 체크리스트, 테스트 생성, API 리뷰 |
| Copilot Spaces | GitHub / IDE에서 Space 열기 또는 질문하기 | 여러 저장소에 걸쳐 동기화되는 지식 컨테이너 | 온보딩, 아키텍처 Q&A, 공유 팀 런북 |
| Copilot code review | PR에서 `Copilot` 리뷰어 요청 | pull request diff 및 메타데이터 | 심각도 레이블이 포함된 자동 리뷰 댓글 및 수정 |

## 실제 적용 방법

저장소 지침, 경로별 리뷰 기준, 재사용 가능한 prompt file을 `.github/`에 구성해 표준화합니다.

먼저 항상 적용할 빌드 및 스타일 규칙을 담은 `.github/copilot-instructions.md`를 만듭니다.

```markdown
# Project Standards
- Language: TypeScript 5 with strict mode enabled.
- Build and verify changes with `npm run lint && npm test`.
- Never log raw authorization headers, JWTs, or user email addresses.
```

다음으로 `.github/instructions/sql-review.instructions.md`를 추가합니다. 그러면 SQL이나 저장소 레이어를 수정할 때 Copilot code review와 IDE Chat이 데이터베이스 규칙을 적용합니다.

```markdown
---
applyTo: "src/db/**/*.ts"
---
- Enforce parameterized queries on every database call.
- Require explicit query timeouts and transaction rollback handling on multi-step writes.
```

그다음 필요할 때 실행할 보안 검사를 위해 `.github/prompts/api-security-review.prompt.md`를 만듭니다.

```markdown
---
mode: ask
---
Review the selected endpoint or #file for:
1. Authentication and authorization enforcement before data access.
2. Input schema validation and safe error responses without stack traces.
3. Rate-limiting or pagination guards on list endpoints.
```

마지막으로 조직 소유 **Copilot Space**를 `Payments Architecture`라는 이름으로 만들고, 핵심 서비스 저장소와 인시던트 런북 Markdown 메모를 추가합니다. 엔지니어링 조직에 `viewer` 권한을 부여하면 신입 직원이 선임 엔지니어에게 질문해 업무를 중단시키지 않고, 실시간 동기화되는 파일을 바탕으로 답변을 얻을 수 있습니다.

### 각 협업 표면에 명확한 역할 부여하기

저장소 사용자 지정 지침은 지원 런타임, 빌드 명령, 로깅 제한, 종속성 추가 방법과 같이 반복 적용해야 하는 안정적인 규칙에 적합합니다. 경로별 지침 파일은 일부 파일에 규칙을 맞출 수 있습니다. 프롬프트 파일은 API 엔드포인트 검토나 테스트 계획 생성처럼 필요할 때 사용하는 체크리스트에 적합합니다. 작업 입력을 분명히 선언하고 민감한 예시를 포함하지 않아야 합니다. 어느 메커니즘도 강제 통제로 취급해서는 안 됩니다. 병합 가능 여부를 결정하는 통제는 브랜치 보호, CI, 권한, 사람 검토입니다.

Copilot Space는 선택한 저장소와 메모를 주제별 공유 컨텍스트로 모을 수 있습니다. 온보딩용 Space를 만들 때는 대상 사용자가 볼 권한이 있는 원본 저장소와 런북을 선택한 뒤 연결된 원본이 최신인지, 공유 범위가 의도한 열람자로 제한되는지 확인하세요. Space는 팀 자료를 바탕으로 반복 질문을 처리하는 데 도움이 되지만, 원본 파일에서 주장을 확인하거나 운영 변경을 승인하는 일을 대체하지 않습니다.

검토 댓글과 풀 리퀘스트 요약도 사람 워크플로의 입력입니다. 생성된 요약은 게시하기 전에 실제 diff와 대조해야 합니다. 검토 댓글이 정확하고 관련성이 있는지, 실제 결함을 지적하는지 아니면 스타일 선호를 반복하는지 평가해야 합니다. 작성자는 최종 설명을 정확하게 유지하고 검토자는 저장소에서 요구하는 승인 책임을 유지해야 합니다.

Spark는 이 레슨에서 제품 수명 주제에 관한 내용으로 언급됩니다. 수명 주기 상태를 가르칠 때는 역사적 상태를 확인 없이 현재 상태처럼 제시하지 말고 과정 자료에 이미 인용된 날짜와 공식 발표를 사용하세요. 일반적인 실습에서는 여기서 다루는 지속적인 차이에 집중하세요. Space는 선별된 컨텍스트를 제공하고, 지침은 반복 적용되는 가이드를 제공하며, 프롬프트 파일은 재사용 가능한 작업 템플릿을 제공하고, 코드 검토와 요약은 풀 리퀘스트 워크플로를 지원합니다. 편의 기능이 팀의 보안 경계가 되지 않도록 각 역할을 분리하세요.

:::predict 근거: 팀은 같은 SQL 규칙을 채팅에 반복해서 입력하고, 필요할 때 사용할 엔드포인트 체크리스트를 원하며, AI 풀 리퀘스트 요약이 필수 승인을 충족할 수 있는지 묻습니다. 각 요구에 맞는 도구는 무엇인가요?
답변: 반복 규칙은 저장소 또는 경로별 사용자 지정 지침에 넣고, 엔드포인트 체크리스트에는 프롬프트 파일을 사용하세요. 생성된 요약이나 검토 댓글은 사람 승인을 대체하지 않으므로 사람 승인을 유지하세요.
:::

:::warning 흔히 발생하는 문제
- **작업별 프롬프트를 `.github/copilot-instructions.md`에 넣기**: 일회성 템플릿을 항상 적용되는 지침에 모두 넣으면 매 채팅 프롬프트가 불필요하게 길어지고 핵심 지침의 비중이 줄어듭니다. 필요할 때 실행할 작업은 `.github/prompts/*.prompt.md`로 옮기세요.
- **Copilot Summary를 클릭하기 전에 PR 설명 일부를 입력하기**: 요약을 생성할 때 Copilot은 PR 설명 필드에 이미 입력된 텍스트를 무시합니다. 빈 필드에서 시작하거나 요약을 먼저 생성한 다음 메모를 추가하세요.
- **여러 조직의 비공개 저장소를 하나의 Space에 혼합하기**: 서로 다른 조직이나 비공개/조직 경계의 데이터를 Space에서 혼합하면 클라우드의 Copilot에서 채팅 호환성 문제가 발생할 수 있습니다.
- **Copilot code review가 기본적으로 병합을 차단한다고 가정하기**: Copilot은 기본적으로 `Comment` 리뷰를 게시하므로, 저장소의 branch protection에는 여전히 사람의 승인 규칙이 필요합니다.
- **Copilot Chat으로 코딩과 관련 없는 상식이나 검증되지 않은 사실을 묻기**: Chat은 코딩 작업에 초점을 맞추며, 비결정성과 모델 한계의 영향을 받습니다.
:::

:::exam-lens 시험 중점 사항
- **Custom instructions**(항상 자동 적용: 개인, 저장소 전체 `.github/copilot-instructions.md`, 경로별 `.github/instructions/*.instructions.md`, `AGENTS.md`, 조직)과 **prompt files**(`.github/prompts/*.prompt.md`, 수동 호출)의 차이를 구분합니다.
- **Copilot code review**의 작동 방식(심각도 레이블, 기본 `Comment` 리뷰 상태, `Fix with Copilot`, custom instructions 지원)과 **PR 요약**이 기존 설명 텍스트를 무시한다는 점을 알아둡니다.
- **Copilot Spaces**(Free를 포함한 모든 요금제에서 사용할 수 있는 다중 소스 동기화 컨텍스트 컨테이너, 조직 및 개인 공유 역할)와 **GitHub Spark**(자연어 앱 프로토타이핑 개념과 Copilot 워크플로로의 전환)를 이해합니다.
- Copilot Chat의 컨텍스트 메커니즘인 `@` 멘션, `/` 슬래시 명령, 모델 선택, 피드백 수집을 파악합니다.
:::

## 요약

- Copilot code review는 심각도 레이블이 지정된 피드백과 `Fix with Copilot` 제안을 제공하며 저장소의 custom instructions를 따릅니다.
- Copilot Spaces는 저장소, PR, 이슈, 문서, 메모를 자동 동기화되는 공유 팀 컨텍스트로 결합합니다.
- Custom instructions는 개인, 저장소, 경로, 조직 범위에서 자동 적용됩니다. 반면 `.prompt.md` 파일은 필요할 때 실행하는 재사용 가능한 프롬프트 템플릿을 제공합니다.
- Copilot Chat은 `@` 컨텍스트 멘션, `/` 슬래시 명령, 모델 선택, 선택적 피드백을 지원하며, 요금제 사용량 한도와 코딩 중심의 범위 안에서 작동합니다.
