---
id: ghf-l-008
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.1
lang: ko
title: 저장소 파일에 서로 구분되는 운영상 역할 부여
summary: README, LICENSE, CONTRIBUTING, CODEOWNERS 및 SECURITY 파일을 사용해 프로젝트를 설명하고, 기대 사항을 설정하고, 검토를 담당자에게 전달하고, 취약점을 신고하세요.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes
  title: About files and directories in a repository
  checked: '2026-12-13'
  expect:
  - A README is often the first item a visitor will see when visiting your repository
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners
  title: About code owners
  checked: '2026-12-13'
  expect:
  - Code owners are automatically requested for review when someone opens a pull request
- url: https://docs.github.com/en/code-security/getting-started/adding-a-security-policy-to-your-repository
  title: Adding a security policy to your repository
  checked: '2026-12-13'
  expect:
  - You can give instructions for how to report a security vulnerability in your project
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
한 소프트웨어 협동조합이 나중에 외부 기여를 받을 수도 있는 내부 도구를 위한 공개 저장소를 준비하고 있습니다. 새 사용자는 소스 코드를 찾을 수 있지만, 설치 방법, 라이선스가 부여하는 권한, 취약점 신고 위치, 변경 사항을 검토하는 팀을 알지 못합니다. 관리자는 기여자가 이미 확인하는 위치에서 이러한 질문에 답할 소수의 저장소 파일이 필요합니다.
:::

## 알아야 할 내용

### 저장소는 코드 폴더 이상의 공간입니다

GitHub 저장소에는 파일과 파일의 수정 이력이 들어 있습니다. 이슈와 풀 리퀘스트를 비롯한 협업 맥락도 담을 수 있습니다. 저장소 파일은 프로젝트와 함께 버전 관리되므로, 기여자 안내를 변경하면 코드 변경처럼 검토하고 추적할 수 있습니다. 일반적인 메타데이터 파일은 각각 서로 다른 문제를 해결합니다. 함께 사용하면 유용하지만, 어느 하나가 다른 파일을 대체하지는 않습니다.

README는 프로젝트를 소개하고 독자가 시작하는 데 필요한 실질적인 단계를 안내합니다. 목적, 사전 요구 사항, 설치, 기본 사용법, 지원 경로, 더 자세한 문서 링크를 설명할 수 있습니다. README는 프로젝트가 자신에게 적합한지, 어떻게 시작할 수 있는지 빠르게 답해야 합니다. 구속력 있는 라이선스 부여, 완전한 보안 사고 처리 절차, 포괄적인 기여 정책을 대신하지는 않습니다.

LICENSE 파일은 다른 사람이 프로젝트를 사용, 수정, 배포할 수 있는 조건을 알립니다. 명확하게 선택된 라이선스가 없다면 방문자는 저장소가 공개되어 있다는 이유만으로 저작권이 있는 자료를 재사용할 수 있다고 추정해서는 안 됩니다. 관리자는 프로젝트와 조직에 적합한 라이선스를 선택하고, 해당 라이선스가 요구하는 대로 라이선스 전문을 포함해야 합니다. “자유롭게 사용하세요” 같은 README 문장은 실제 이용 약관을 선택하고 게시하는 일을 대신하지 않습니다.

CONTRIBUTING 안내는 변경 사항을 제안하는 방법을 설명합니다. 이슈 보고, 브랜치와 풀 리퀘스트 관련 기대 사항, 테스트, 코딩 규칙, 문서화, 검토 절차를 다룰 수 있습니다. 기여자가 작업물을 제출하기 전에 예상 절차를 쉽게 찾을 수 있게 해 진입 장벽을 낮춥니다. 안내는 프로젝트의 실제 작업 흐름을 반영해야 합니다. 존재하지 않는 테스트 명령을 실행하라는 오래된 지침은 기여를 어렵게 하고 신뢰를 떨어뜨립니다.

### 소유권과 보안은 목적이 다릅니다

CODEOWNERS 파일은 코드 경로를 담당하는 사람이나 팀을 지정합니다. 저장소 설정과 브랜치 보호 구성에 따라 GitHub는 풀 리퀘스트가 지정된 파일을 변경할 때 코드 소유자에게 검토를 요청할 수 있습니다. 이는 검토 담당자를 전달하는 수단입니다. 그 자체로 쓰기 권한을 부여하거나 변경을 승인하거나 검토자가 반드시 대응할 수 있게 보장하지는 않습니다. 패턴과 팀 이름을 실제 소유권에 맞추고, 운영상의 이유 없이 업무가 과중한 한 팀에 모든 경로의 책임을 맡기지 마세요.

보통 SECURITY.md라는 이름을 사용하는 SECURITY 파일은 취약점 신고 방법을 안내합니다. 신고자를 비공개 신고 채널로 안내하고 책임 있는 공개 절차에 대한 기대 사항을 설정할 수 있습니다. 패치되지 않은 취약점의 세부 정보가 수정 준비 전에 사용자를 위험에 빠뜨릴 수 있으므로 공개 이슈는 신고 장소로 적합하지 않은 경우가 많습니다. 보안 정책은 실제로 작동하는 경로를 제공하고 대응 팀이나 절차가 바뀔 때 유지 관리해야 합니다. 이 파일만으로 프로젝트의 보안이 입증되거나, 안전한 개발이나 사고 대응 역량이 대체되거나, 유지 관리자가 지킬 수 없는 응답 시간이 약속되는 것은 아닙니다.

| 파일 | 주 독자가 궁금해하는 내용 | 대신할 수 없는 것 |
|---|---|---|
| README | 이 프로젝트는 무엇이고 어떻게 시작하나요? | 라이선스 조건 또는 상세한 보안 신고 정책 |
| LICENSE | 어떤 재사용 권한과 조건이 적용되나요? | 설치 안내 또는 기여 작업 흐름 |
| CONTRIBUTING | 변경 사항을 어떻게 제안하고 검증해야 하나요? | 액세스 제어 또는 자동 승인 |
| CODEOWNERS | 이 경로의 변경 사항을 누가 검토해야 하나요? | 저장소 역할 또는 브랜치 보호 |
| SECURITY | 취약점을 어떻게 책임 있게 신고할 수 있나요? | 보안 테스트 또는 사고 대응 역량 |

이 파일들은 서로 연결할 수 있습니다. README는 라이선스, 기여 안내, 보안 정책에 연결할 수 있습니다. 기여 안내는 CODEOWNERS가 자동으로 검토 요청을 받는다고 설명하면서, 필수 승인은 별도로 설정된다는 점을 덧붙일 수 있습니다. 링크는 저장소 루트 기준으로 작동하는 경로를 사용하고 파일을 옮길 때 확인해야 합니다.

## 실제 작동 방식

협동조합은 저장소의 첫 릴리스를 위한 검토 체크리스트를 만듭니다. README는 이 도구가 서비스 상태 검사를 수집한다고 밝히고, 지원 플랫폼을 명시하며, 안전한 로컬 설정 경로를 안내합니다. 운영 세부 정보를 모두 중복해서 적는 대신 배포 안내서에 연결합니다. 조직이 해당 라이선스를 게시할 권한을 확인한 후 LICENSE 파일에 선택한 라이선스 전문을 넣습니다. CONTRIBUTING은 이슈를 열고, 브랜치를 만들고, 서식 검사와 테스트를 실행하고, 풀 리퀘스트를 제출하는 방법을 설명합니다.

팀은 `src/api/`을 담당하고, 플랫폼 팀은 `deploy/`을 담당합니다. 예를 들어 CODEOWNERS 파일에 해당 경로와 팀을 다음과 같이 지정할 수 있습니다.

```text
/src/api/       @cooperative/api-maintainers
/deploy/        @cooperative/platform
```

팀 슬러그가 실제로 존재하며 저장소에서 확인 가능해야 합니다. 관리자는 이것이 정책 목표라면 저장소의 검토 설정이 의도한 승인을 요구하는지 확인합니다. CODEOWNERS를 추가하는 것만으로 요청된 모든 검토가 필수 승인으로 바뀌지는 않습니다. 그런 다음 팀은 모니터링하는 비공개 신고 경로를 담은 SECURITY.md를 추가합니다. 게시 전에 관리자는 모든 링크를 테스트하고 보안 연락처가 개인 주소나 더 이상 관리되지 않는 메일함을 노출하지 않는지 확인합니다.

이 설정은 독자별로 유용한 첫 행동을 제공합니다. 사용자는 README를 읽습니다. 재사용을 원하는 개발자는 LICENSE를 읽습니다. 기여자는 CONTRIBUTING을 따릅니다. 검토자는 CODEOWNERS를 통해 소유권을 파악합니다. 보안 연구자는 SECURITY를 이용합니다. 또한 감사 추적도 제공합니다. 이러한 파일의 변경 사항은 일반 커밋에 나타나며 풀 리퀘스트 중에 검토할 수 있습니다.

### 안내 내용의 정확성을 유지하세요

소유권, 주요 릴리스, 절차가 바뀔 때 파일을 검토하세요. 예를 들어 저장소가 모노레포로 옮겨가면 기존 CODEOWNERS 패턴이 의도한 경로와 일치하지 않게 되어도 알아채지 못할 수 있습니다. 프로젝트가 테스트 도구를 바꾸면 기여 명령을 업데이트하세요. 대응 채널이 바뀌면 기존 경로를 없애기 전에 SECURITY.md를 업데이트하세요. 각 파일에는 오늘 실제로 따를 수 있는 절차가 설명되어야 합니다.

:::predict 기여자는 build 지침, 프로젝트 검토 절차, 취약점 의심 사례를 위한 비공개 신고 경로가 필요합니다. 각 항목을 어디서 먼저 찾아야 합니까?
설정은 README, 기여 절차는 CONTRIBUTING, 신고 경로는 SECURITY에서 시작합니다. 민감한 세부 내용을 공유하기 전에 프로젝트가 명시한 공개 절차를 따릅니다.
:::

```oca-lab
{
  "id": "ghf-008-review",
  "type": "branch",
  "title": "문서 변경 경로 안내하기",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "설정 안내서는 작동하지만 새 기여자는 변경 제안 방법을 찾지 못합니다. 팀은 절차를 어디에 두어야 합니까?",
      "choices": [
        {
          "label": "LICENSE에 절차를 덧붙입니다.",
          "verdict": "avoid",
          "outcome": "지침이 법률 조항 사이에 묻힙니다.",
          "explain": "라이선스 조건과 기여 절차는 서로 다른 질문에 답합니다."
        },
        {
          "label": "CONTRIBUTING에 설명하고 README에서 연결합니다.",
          "verdict": "best",
          "outcome": "기여자는 프로젝트 개요에서 절차를 찾을 수 있습니다.",
          "explain": "개요가 자세한 기여 지침으로 안내합니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "문서팀은 파일 경로에 따라 검토 요청을 배정하려 합니다. maintainer는 어떤 파일을 확인해야 합니까?",
      "choices": [
        {
          "label": "일치하는 경로와 의도한 팀이 CODEOWNERS에 있는지 확인합니다.",
          "verdict": "best",
          "outcome": "maintainer는 검토 라우팅 규칙을 검증할 수 있습니다.",
          "explain": "소유권 패턴은 파일과 reviewer를 연결합니다. 필수 승인은 적용되는 repository 규칙에 따릅니다."
        },
        {
          "label": "설정 예제에 reviewer 이름만 적습니다.",
          "verdict": "avoid",
          "outcome": "이름은 보이지만 경로 규칙은 없습니다.",
          "explain": "설명 예제는 검토 라우팅을 구성하지 않습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 문제
- **공개 상태를 라이선스로 간주하기.** 재사용을 허용하려면 명시적인 라이선스를 게시하세요.
- **모든 설정 세부 정보를 README에 넣기.** 소개는 유용하게 유지하고 관리 중인 기술 안내서에 연결하세요.
- **CODEOWNERS만으로 승인이 강제된다고 가정하기.** 필수 승인을 위해 저장소 검토 보호 기능을 설정하세요.
- **모니터링되는 경로가 없는 보안 정책 게시하기.** 비공개 신고 채널이 책임 있는 팀에 연결되는지 확인하세요.
- **다른 프로젝트의 기여 안내를 복사하기.** 이 저장소의 실제 작업 흐름에 맞춰 명령과 기대 사항을 검증하세요.
:::

:::exam-lens 시험 핵심 내용
- README, LICENSE, CONTRIBUTING, CODEOWNERS, SECURITY의 대상 독자와 목적을 구분합니다.
- CODEOWNERS는 검토 요청을 전달하고, 필수 승인은 저장소 설정에서 제어한다는 점을 이해합니다.
- 라이선스 조건이 없으면 공개 상태가 재사용 권한을 부여하지 않는 이유를 파악합니다.
- 취약점 신고 안내를 일반적인 기여 절차가 아니라 SECURITY.md에 연결합니다.
:::

## 요약

- 저장소 메타데이터 파일은 사용자, 법률, 기여, 소유권, 보안 관련 질문에 각각 답합니다.
- 각 파일을 간결하고 정확하게 유지하고, 도움이 된다면 README에서 연결하세요.
- CODEOWNERS는 검토 요청 전달을 지원하지만, 액세스 권한을 부여하거나 단독으로 승인을 강제하지 않습니다.
- SECURITY.md는 실제로 사용할 수 있는 비공개 취약점 신고 경로를 제공해야 합니다.
