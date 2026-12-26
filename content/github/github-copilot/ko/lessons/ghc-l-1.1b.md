---
id: ghc-l-1.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.1
lang: ko
title: 윤리적 AI 사용, 잠재적 피해 및 완화 전략
summary: GitHub Copilot 배포 시 보조 및 에이전트 워크플로 전반의 윤리적 위험, 잠재적 피해 및 계층화된 완화 조치를 식별합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/risks-and-mitigations
  title: Risks and mitigations for GitHub Copilot cloud agent (GitHub Docs)
  checked: 2026-12-18
  expect:
  - unvalidated code can introduce vulnerabilities
  - codeql
  - secret scanning
- url: https://docs.github.com/en/copilot/responsible-use/agents
  title: 'Application card: GitHub Copilot Agents (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - copilot cloud agent
  - ephemeral
  - fairness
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
한 핀테크 플랫폼 팀이 내부 결제 리포지토리에서 GitHub Copilot Chat과 Copilot cloud agent를 활성화합니다. 보안 검토 중에 컴플라이언스 담당자가 세 가지 까다로운 질문을 던집니다. Copilot이 공개 리포지토리의 GPL 라이선스 코드를 독점 서비스에 그대로 출력하는 것을 어떻게 막는지, 자율 에이전트가 망가진 코드를 `main`에 바로 푸시하지 못하도록 무엇이 방지하는지, 그리고 주니어 개발자가 이해하지 못한 채 AI 출력을 무조건 승인하는 상황을 팀이 어떻게 피하는지 묻습니다. 각 잠재적 피해를 구체적인 기술적 및 프로세스 완화 조치에 매핑해야 합니다.
:::

## 알아야 할 핵심 내용

### 작업 표면별 윤리적이고 책임감 있는 AI 사용

책임 있는 사용은 AI 작업 표면에 얼마나 많은 자율성을 부여하는지에 달려 있습니다. GitHub은 **보조 기능(assistive features)**(개발자가 모든 스니펫을 직접 검사하고 적용하는 인라인 완성 및 채팅)과 **에이전트 기능(agentic features)**(Copilot이 다단계 편집을 계획하고, 도구를 호출하며, 브랜치나 Pull Request를 생성하는 IDE 에이전트 모드, Copilot CLI 및 Copilot cloud agent)을 구분합니다. 윤리적 사용은 작업 표면의 영향 반경(blast radius)에 맞춰 감독 수준을 조정하는 것을 의미합니다.

- **인간의 의도와 역량 보존**: Copilot은 상용구 코드, 테스트 스캐폴딩 및 코드베이스 탐색을 가속화하고, 엔지니어는 아키텍처 판단과 도메인 책임성을 유지합니다.
- **라이선스 및 개인정보 보호 경계 준수**: 팀은 기밀 자격 증명이 프롬프트에 들어가지 않도록 차단하고, 라이선스가 호환되지 않는 공개 코드를 의도치 않게 상용 리포지토리에 복사하지 않아야 합니다.
- **에이전트 권한 제한**: 자율 도구는 최소 권한 원칙에 따라 격리된 환경 내부와 브랜치 보호 및 승인 게이트 뒤에서 작동해야 합니다.

### 소프트웨어 제공 과정에서 생성형 AI의 잠재적 피해

팀이 가드레일 없이 AI 코딩 어시스턴트를 도입하면 보안, 법률 준수, 운영 안정성 및 엔지니어링 문화 전반에서 피해가 발생합니다.

- **보안 취약점 및 비밀 노출**: 공개 코드로 학습된 모델은 SQL 삽입, 사이트 간 스크립팅(XSS), 취약한 해싱 또는 안전하지 않은 역직렬화를 제안할 수 있습니다. 반대로 개발자가 프로덕션 자격 증명이나 고객 레코드를 채팅 프롬프트에 붙여넣으면 데이터 유출 위험이 발생합니다.
- **지식재산권 및 라이선스 중복**: 기반 모델이 공개 리포지토리의 일반적인 패턴을 기억하기 때문에, 긴 완성 코드가 카피레프트 또는 제한적 라이선스가 적용된 오픈소스 코드와 유사할 수 있습니다.
- **과도한 의존 및 자동화 편향(automation bias)**: AI 도구가 잘 서식화된 코드를 빠르게 생성하면 개발자가 잘못된 안도감을 느껴 피상적인 리뷰를 수행하고 장애 발생 시 디버깅 능력이 저하될 수 있습니다.
- **의도치 않은 리포지토리 또는 시스템 변경**: 셸 명령을 실행하고, 여러 파일을 편집하며, 커밋을 푸시하는 에이전트 도구는 제약이 없으면 민감한 구성 파일을 수정하거나 파괴적인 명령을 실행하거나 취약한 종속성을 도입할 수 있습니다.
- **신뢰할 수 없는 콘텐츠를 통한 프롬프트 삽입(prompt injection)**: 에이전트가 외부 이슈, 웹 페이지 또는 신뢰할 수 없는 리포지토리 파일을 읽을 때 해당 데이터에 숨겨진 지침이 에이전트의 동작을 다른 방향으로 유도하려 할 수 있습니다.

### 계층화된 완화 전략

GitHub은 플랫폼 수준 안전장치와 고객이 구성 가능한 제어를 결합합니다. 어느 계층이 어떤 피해를 해결하는지 이해하는 것은 GH-300 시험의 핵심입니다.

- **공개 코드 일치 필터(Public code matching filter)**: 차단 정책을 활성화하면 코드 제안과 주변 약 150자를 공개 GitHub 리포지토리와 비교하여 일치하거나 거의 일치하는 항목을 억제합니다.
- **콘텐츠 제외(Content exclusions)**: 조직 소유자와 리포지토리 관리자는 민감한 파일(예: 환경 구성, 키 자료 경로 또는 규제 대상 모듈)을 제외하여 Copilot이 인라인 완성, 채팅 컨텍스트 및 코드 리뷰에서 해당 파일을 무시하도록 합니다.
- **내장 에이전트 보안 검증**: 기본적으로 Copilot cloud agent는 Pull Request를 완료하기 전에 CodeQL을 실행해 보안 문제를 검사하고, 새로 추가된 종속성을 GitHub Advisory Database와 대조해 멀웨어 및 High 또는 Critical CVSS 취약점을 확인하며, 노출된 토큰이나 키를 찾기 위해 secret scanning을 실행하고, Copilot code review로부터 2차 검토를 받습니다.
- **클라우드 에이전트의 액세스 및 브랜치 제한**: 리포지토리 쓰기 권한이 있는 사용자만 Copilot cloud agent를 트리거할 수 있으며, 쓰기 권한이 없는 사용자의 댓글은 에이전트에게 전혀 표시되지 않습니다. 에이전트는 단일 `copilot/` 브랜치(또는 기존 Pull Request에서 멘션된 경우 해당 PR 브랜치)에만 푸시할 수 있으며, 브랜치 보호와 필수 상태 검사의 적용을 계속 받습니다.
- **샌드박스 실행 및 자격 증명 제한**: 클라우드 에이전트는 제한된 토큰 권한을 가진 일시적(ephemeral) 방화벽 격리 환경에서 실행됩니다. Copilot CLI 같은 로컬 작업 표면은 범위가 지정된 규칙으로 특정 명령을 허용하지 않는 한 명시적인 디렉터리 신뢰와 도구 실행 승인을 요구합니다.

| 잠재적 피해 | 실패 사례 예시 | GitHub 내장 완화 조치 | 고객 구성 / 팀 완화 조치 |
| --- | --- | --- | --- |
| 안전하지 않은 생성 코드 | 제안 코드가 SQL에서 문자열 연결을 사용함 | 유해성 및 품질 필터, 클라우드 에이전트 CodeQL 및 secret scanning | 필수 CI CodeQL, 단위 테스트 및 인간 PR 리뷰 |
| 라이선스 / IP 중복 | 긴 완성 코드가 공개 카피레프트 리포지토리와 일치함 | 공개 코드 일치 감지기(약 150자) | `Suggestions matching public code`를 `Block`으로 설정 |
| 무단 리포지토리 푸시 | 외부 기여자가 이슈 댓글을 통해 에이전트를 트리거함 | 쓰기 권한 확인, 단일 `copilot/` 브랜치 제한, 브랜치 보호 | 병합 전 인간 승인을 요구하는 규칙 집합 적용 |
| 민감한 데이터 노출 | 개발자가 Copilot을 사용하는 동안 비밀 파일을 염 | Business/Enterprise IDE 완성에 대한 무보존(zero retention), CLI 신뢰 프롬프트 | 콘텐츠 제외 및 OS 파일 권한 구성 |
| 파괴적인 로컬 명령 | 에이전트가 터미널에서 의도치 않은 셸 명령을 실행함 | 대화형 도구 승인 프롬프트 및 로컬 샌드박싱 | 수동 승인 유지, 샌드박스 외부에서 `--allow-all` 사용 회피 |

## 실무 작동 방식

핀테크 시나리오와 같은 팀 배포를 강화하려면 조직 정책 제어, 리포지토리 규칙 집합 및 로컬 CLI 가드레일을 결합하십시오.

먼저 GitHub.com의 **Organization Settings > Copilot > Policies**에서 조직 정책 태세를 확인합니다.

1. 공개 리포지토리와 일치하는 완성을 억제하려면 **Suggestions matching public code**를 **Blocked**로 설정합니다.
2. `config/secrets/**`, `*.pem`, `compliance/**`와 같은 민감한 경로에 대해 조직 또는 리포지토리 수준에서 **Content exclusion** 규칙을 구성합니다.
3. 엔지니어에게 Pull Request를 넘기기 전에 CodeQL, 종속성 권고 검사 및 secret scanning이 실행되도록 **Copilot cloud agent** 보안 검증을 활성화 상태로 유지합니다.

둘째, 에이전트나 개발자가 인간 리뷰를 우회할 수 없도록 리포지토리 브랜치 규칙 집합을 적용합니다.

```yaml
# Conceptual branch ruleset checklist for main
require_pull_request_before_merging: true
required_approving_review_count: 2
dismiss_stale_pull_request_approvals_on_push: true
require_code_owner_reviews: true
require_status_checks_to_pass:
  - build-and-unit-tests
  - codeql-analysis
  - dependency-review
```

셋째, 개발자가 로컬에서 GitHub Copilot CLI를 실행할 때는 광범위한 자동 승인 플래그를 피하고 허용된 도구를 읽기 전용 명령이나 테스트 명령으로 제한합니다.

```sh
# Allow only read-only git inspection and pytest without blanket shell access
copilot -p "Summarize recent auth changes and run the unit tests" \
  --allow-tool='shell(git log)' \
  --allow-tool='shell(pytest)'
```

이렇게 하면 파괴적인 셸 명령이나 네트워크 호출은 여전히 명시적 승인을 요구하거나 차단된 상태로 유지되면서도 에이전트가 생산적으로 작업할 수 있습니다.

### 각 위험을 통제 및 담당자와 연결하기

유용한 완화 계획은 통제와 이를 확인하는 사람을 모두 지정합니다. 콘텐츠 제외는 선택한 저장소 경로가 GitHub에서 제어하는 Copilot 컨텍스트에 포함될 가능성을 낮출 수 있지만, 저장소 권한, 운영 체제 액세스 제어, 시크릿 관리자 역할을 대신하지는 않습니다. 저장소 소유자는 규칙을 관리하고, 보안 담당자는 민감한 경로를 결정하며, 개발자는 제외된 파일에서 작업할 때 상태 표시기를 확인합니다. 커밋되면 안 되는 시크릿에는 Copilot 외부의 예방 및 대응 통제도 필요합니다.

공개 자료와 유사한 코드에 대해서는 공개 코드 일치 설정과 법률 검토를 구분하세요. 조직에서 차단을 선택하면 필터가 일치하거나 유사하게 일치하는 제안을 억제할 수 있지만, 풀 리퀘스트의 모든 행에 대해 라이선스 분석을 수행하는 것은 아닙니다. 작성자는 익숙하지 않은 긴 자동 완성을 살펴보고 종속성의 출처와 라이선스를 확인하며, 유사성이나 출처에 관한 우려가 남으면 조직 절차를 따라야 합니다. 필터를 통과했다는 이유만으로 스니펫이 안전하다고 추론해서는 안 됩니다.

에이전트 권한에는 에이전트에게 주의하라고 요청하는 프롬프트 이상의 통제가 필요합니다. Copilot cloud agent가 만든 풀 리퀘스트도 브랜치 규칙과 필수 사람 검토의 적용을 받습니다. 로컬 에이전트에는 필요한 디렉터리와 도구만 액세스하도록 하고, 파일을 변경하거나 외부 시스템에 접속할 수 있는 명령은 승인을 받아야 합니다. 활성화된 경우 CodeQL, 종속성 검사, 시크릿 스캔이 추가 신호를 제공하지만 비즈니스 로직이 티켓을 충족한다는 것을 입증하지는 않습니다. 사람 검토는 여전히 의도, 데이터 처리, 운영 영향을 다룹니다.

마지막으로 자동화 편향을 워크플로 문제로 다루세요. 생성된 요약에 의존하지 않고 변경 사항을 설명하도록 작성자에게 요청하고, 큰 변경을 검토 가능한 단위로 나누며, 성공 경로뿐 아니라 실패 경로도 실행하는 테스트를 요구하세요. 에이전트가 이슈나 신뢰할 수 없는 텍스트를 읽으면 저장소 정책을 덮어쓸 권한이 아니라 입력 데이터로 취급하세요. 팀은 제안된 각 작업을 승인하기 전에 이슈와 권한 경계에 비추어 확인해야 합니다.

:::predict 근거: 핀테크 에이전트가 공개 자료와 유사한 긴 코드 자동 완성을 제안하며 `main`에 직접 푸시하려고 합니다. 저장소는 사람 검토를 요구합니다. 출처와 변경 권한을 다루는 통제는 무엇인가요?
답변: 승인된 공개 코드 일치 차단 정책을 활성화하고, 익숙하지 않은 코드와 종속성을 살펴보며, 병합 전에 사람 승인을 받는 보호된 풀 리퀘스트 경로에서 에이전트를 사용하세요.
:::

```oca-lab
{
  "id": "ghc-l-1.1b-mitigation-review",
  "type": "branch",
  "title": "에이전트 풀 리퀘스트의 통제 검토하기",
  "prompt": "합성된 핀테크 검토 근거를 사용하세요. 출처 확인과 저장소 권한을 별도로 다루세요.",
  "start": "provenance",
  "nodes": {
    "provenance": {
      "prompt": "제안된 자동 완성은 유난히 길고 공개 코드와 비슷합니다. 팀에는 공개 코드 일치 정책과 종속성 검토 단계가 있습니다. 수락하기 전에 무엇을 해야 하나요?",
      "choices": [
        {
          "label": "승인된 차단 정책을 사용하고, 익숙하지 않은 자동 완성과 종속성 출처를 살펴본 뒤, 남은 라이선스 우려는 팀 절차에 따라 전달하세요.",
          "verdict": "best",
          "outcome": "제안은 팀에서 사용할 수 있는 통제로 검토됩니다.",
          "explain": "일치 필터는 안전장치이지 완전한 라이선스 분석은 아닙니다.",
          "next": "merge"
        },
        {
          "label": "필터가 완전한 라이선스 검토를 수행했다고 가정하고 diff를 확인하지 않은 채 병합하기.",
          "verdict": "avoid",
          "outcome": "관련될 수 있는 출처 우려가 확인되지 않은 채 남습니다.",
          "explain": "필터는 길거나 익숙하지 않은 코드에 대한 검토를 대신하지 않습니다."
        },
        {
          "label": "에이전트가 자신 있게 이름을 제시했다는 이유로 제안된 종속성을 즉시 추가하기.",
          "verdict": "avoid",
          "outcome": "패키지의 출처와 필요성이 아직 확인되지 않았습니다.",
          "explain": "패키지와 종속성 변경을 추가하기 전에 확인하세요."
        }
      ]
    },
    "merge": {
      "prompt": "이제 에이전트가 `main`에 직접 푸시하려고 하지만 저장소는 풀 리퀘스트와 사람 승인을 요구합니다. 올바른 경계는 무엇인가요?",
      "choices": [
        {
          "label": "자동 스캔을 통과했다는 이유로 브랜치 규칙을 일시적으로 우회하기.",
          "verdict": "avoid",
          "outcome": "변경에서 필수 사람 검토가 제거됩니다.",
          "explain": "자동 검사를 통과해도 사람 승인 규칙은 충족되지 않습니다."
        },
        {
          "label": "허용된 풀 리퀘스트 경로에서 작업하고 병합 전에 일반적인 사람 검토와 상태 검사를 요구하세요.",
          "verdict": "best",
          "outcome": "에이전트의 기여도 저장소 거버넌스의 적용을 받습니다.",
          "explain": "에이전트 출력이 메인테이너의 승인 책임을 대신하지 않습니다."
        },
        {
          "label": "에이전트에게 코드가 법적 및 운영상 안전하다고 인증하도록 요청하기.",
          "verdict": "avoid",
          "outcome": "작성자와 검토자의 책임이 여전히 배정되지 않았습니다.",
          "explain": "어시스턴트는 조직의 책임성을 맡을 수 없습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **콘텐츠 제외가 OS 권한을 대체한다고 가정하기**: 콘텐츠 제외는 파일시스템 보안 경계가 아니라 Copilot 가드레일이며, 서드파티 MCP 서버나 간접적인 IDE 심볼 호버 정보는 여전히 컨텍스트를 노출할 수 있습니다.
- **시간을 절약하기 위해 클라우드 에이전트 검증 검사 끄기**: 클라우드 에이전트 Pull Request에서 CodeQL이나 secret scanning을 끄면 하드코딩된 키와 취약한 종속성을 포착하는 자동화된 안전망이 사라집니다.
- **개발자 워크스테이션에서 `--allow-all`(`--yolo`) 사용하기**: 격리된 샌드박스 외부에서 도구, 경로 및 URL에 대한 무제한 액세스를 허용하면 오해된 프롬프트나 프롬프트 삽입이 파일을 수정하거나 검증되지 않은 외부 엔드포인트에 접근할 수 있습니다.
- **Copilot code review를 인간 승인의 대체재로 취급하기**: 기본적으로 Copilot은 `Approve`가 아니라 `Comment` 리뷰를 남기며, 인간 유지관리자는 여전히 비즈니스 로직과 규정 적합성을 검증해야 합니다.
- **코드 리뷰에서 자동화 편향 무시하기**: 테스트가 통과했다는 이유만으로 엣지 케이스 로직이나 보안 가정을 읽지 않고 대규모 AI 생성 Pull Request를 빠르게 승인하는 경향입니다.
:::

:::exam-lens 시험 핵심 포인트
- 윤리적 AI 위험(보안 취약점, 라이선스 중복, 자동화 편향, 프롬프트 삽입, 무단 커밋)을 해당 완화 조치에 매핑합니다.
- Copilot cloud agent의 구체적인 내장 보호 기능인 쓰기 권한 트리거 강제, 단일 `copilot/` 브랜치 푸시 제한, 일시적 방화벽 실행, CodeQL, GitHub Advisory Database 검사 및 secret scanning을 숙지합니다.
- Copilot cloud agent의 보안 검증이 별도의 GitHub Advanced Security 또는 GitHub Secret Protection 라이선스 없이도 실행된다는 점을 이해합니다.
- 보조(assistive) 방식의 인간 참여(human-in-the-loop) 리뷰와 에이전트(agentic) 자율성 경계 간의 차이를 파악합니다.
:::

## 요약

- 윤리적인 Copilot 도입은 인간의 책임성과 보조 대 에이전트 작업 표면에 맞춰 조정된 최소 권한 제어를 결합합니다.
- 주요 AI 피해에는 안전하지 않은 코드, 라이선스 중복, 비밀 유출, 자동화 편향 및 의도치 않은 에이전트 변경이 포함됩니다.
- GitHub은 쓰기 권한 게이팅, 단일 브랜치 푸시 제한, 일시적 방화벽 환경, CodeQL, 종속성 검사 및 secret scanning을 통해 클라우드 에이전트 위험을 완화합니다.
- 조직은 공개 코드 차단, 콘텐츠 제외, 범위가 지정된 CLI 도구 권한 및 필수 인간 PR 승인으로 내장 안전장치를 보강합니다.
