---
id: ghc-l-6.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: ko
title: 공개 코드 필터링과 일치하는 제안 구성하기
summary: 개인 및 조직 정책에서 GitHub Copilot 공개 코드 일치 필터를 활성화하고 구성하며, 허용되는 경우 공개 코드 참조 로그를 확인합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - 150 characters
  - block
  - allow
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/find-matching-code
  title: Finding public code that matches GitHub Copilot suggestions (GitHub Docs)
  checked: 2026-12-18
  expect:
  - '[public code references]'
  - license type
  - log file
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
오픈 소스 컴플라이언스 담당자가 pull request에서 GitHub의 GPL-3.0 공개 저장소와 일치하는 `fizzbuzz.js` 코드 조각을 발견합니다. 담당자는 GitHub Copilot이 공개 코드와 대조해 완성 코드를 어떻게 확인하는지, 다른 팀에서는 일치 코드가 차단된다고 생각했는데 왜 개발자의 JetBrains IDE에 코드 조각이 나타났는지, 그리고 일치 코드가 허용될 때 엔지니어가 정확한 저장소 URL과 라이선스 유형을 어떻게 확인할 수 있는지 질문합니다. 공개 코드 필터링을 올바르게 구성하고 `[Public Code References]`를 감사하는 방법을 보여줘야 합니다.
:::

## 알아야 할 내용

### 공개 코드와 일치하는 제안 필터링의 작동 방식

아웃바운드 후처리 과정에서 GitHub Copilot은 제안 후보 코드를 GitHub에서 공개적으로 제공되는 방대한 코드 색인과 비교할 수 있습니다.

- **비교 범위(~150자)**: 대부분의 Copilot 제품에서 중복 감지기는 생성된 코드 제안과 주변 코드를 포함해 대략 **150자** 범위의 내용을 GitHub 공개 저장소와 비교합니다.
- **두 가지 정책 모드(`Block`과 `Allow`)**:
  - **`Block`(공개 코드 일치 비활성화)**: 일치하거나 거의 일치하는 항목이 감지되면 제안이 **폐기되어 사용자에게 표시되지 않습니다**. 이 설정은 독점 상용 코드베이스에 권장되며, 상용 IP 면책을 위한 필수 완화 조치입니다.
  - **`Allow`(공개 코드 일치 활성화)**: 일치하는 제안이 개발자에게 표시됩니다. 지원되는 IDE에서 Copilot은 일치하는 공개 저장소 URL과 감지된 오픈 소스 라이선스(예: `MIT`, `GPL-3.0`, 라이선스 파일을 찾지 못한 경우 `NOASSERTION`)를 나열하는 **코드 참조**를 기록합니다.
- **짧고 관용적인 코드 조각**: ~150자 비교 기준보다 짧은 코드 조각이나 어디서나 흔히 쓰이는 단순한 표현식은 중요한 일치 항목으로 취급되지 않습니다. 따라서 `for (let i = 0; i < n; i++)` 같은 기본 문법에서 오탐이 발생하지 않습니다.

### 정책 설정 위치와 우선순위 규칙

- **개인 구독자**: **Profile picture > Copilot settings > Suggestions matching public code**에서 설정합니다(`Allow` 또는 `Block`). 조직에서 설정을 재정의하지 않는 한, 사용자가 로그인하는 모든 환경에 변경 사항이 적용됩니다.
- **조직 및 Enterprise 계정**: **Enterprise > AI controls** 또는 **Organization Settings > Copilot > Policies > Suggestions matching public code**에서 설정합니다. Enterprise에서 이 설정을 잠그면 조직 소유자는 변경할 수 없습니다. 또한 조직에서 좌석을 할당받은 사용자는 개인 계정 설정이 조직의 선택으로 재정의되고 잠깁니다.
- **`Block` 모드를 지원하지 않는 제품**: 특정 Copilot 환경이나 클라이언트가 `Block` 모드를 지원하지 않으면 Copilot은 코드 참조가 지원되는 곳에서 공개 코드 참조를 표시하고 기록하는 방식으로 대체합니다(Copilot Feature Matrix를 확인하세요. VS Code, Visual Studio, JetBrains IDEs, Eclipse는 코드 참조를 지원하지만 Xcode와 Neovim은 지원하지 않습니다).

### IDE 로그에서 `[Public Code References]` 확인하기

`Suggestions matching public code`가 `Allow`로 설정되어 있거나 `Block` 적용을 지원하지 않는 환경을 사용하는 경우, 공개 코드와 일치하는 제안을 수락하면 IDE 로그에 **`[Public Code References]`** 항목이 기록됩니다.

- **JetBrains IDEs**: **Help > Show Log in Finder/Explorer**를 열고(예: `idea.log`) `[Public Code References]`를 검색합니다.
- **Visual Studio Code**: **GitHub Copilot** 출력 패널 또는 **GitHub Copilot Log**를 열고 `[Public Code References]` 항목을 찾습니다(코드 참조 UI와 채팅에 클릭 가능한 참조 링크도 표시됩니다).

각 로그 항목에는 다음 내용이 기록됩니다.

1. 제안을 수락한 시각.
2. 대상 파일 경로, 줄 번호, 열 번호.
3. 영구 commit SHA와 저장소의 SPDX 라이선스 레이블이 포함된 일치 공개 GitHub URL 목록(예: `[GPL-3.0]` 또는 `[NOASSERTION]`).

| 모드 / 시나리오 | ~150자 공개 코드 일치 시 동작 | 개발자에게 표시되는 정보 | 가장 적합한 용도 |
| --- | --- | --- | --- |
| `Block`(조직/Enterprise 또는 개인) | 렌더링 전에 제안 차단 | 일치 항목은 표시되지 않으며 원본에 있는 코드 또는 더 짧은 완성 코드만 표시 | 상용 독점 개발 및 컴플라이언스 |
| 지원되는 IDE에서 `Allow`(VS Code, JetBrains, VS, Eclipse) | 제안을 렌더링하며 수락 시 참조를 기록 | `[Public Code References]`에 URL, commit SHA, 라이선스 표시 | 오픈 소스 탐색 또는 라이선스 호환성을 감사하는 팀 |
| `Block`을 지원하지 않는 환경 | 지원되는 경우 참조 표시로 대체 | 코드 참조 지원 여부는 Copilot Feature Matrix에서 확인 | 지원되는 모든 기능을 갖춘 IDE를 표준화하는 팀 |

## 실제 작동 방식

Enterprise 또는 조직 전체에서 공개 코드 필터링을 확인하고 잠근 다음, `Allow`가 의도적으로 허용된 테스트 샌드박스에서 `[Public Code References]`를 감사하는 연습을 합니다.

먼저 GitHub.com에서 조직 전체의 공개 코드 일치를 **차단**합니다.

1. **Organizations > Your Organization > Settings > Copilot > Policies**로 이동합니다(모든 조직에 적용되도록 잠그려면 **Enterprise > AI controls**로 이동).
2. **Suggestions matching public code**를 찾습니다.
3. **Disabled**(또는 UI 컨트롤에 따라 **Blocked**)를 선택하고 **Save**를 눌러 확인합니다.
4. 구성원의 개인 **Copilot settings**에서 드롭다운에 조직에서 상속된 설정 또는 비활성화 상태가 표시되는지 확인합니다.

두 번째로, **Suggestions matching public code**를 **Allowed**로 설정한 오픈 소스 연구 조직에서 일반적인 알고리즘 완성 코드(예: `fizzBuzz`)를 수락한 뒤 IDE 로그를 확인합니다.

```text
2026-12-18 09:22:12,045 [5581906] INFO - #copilot - [Public Code References] Text found matching public code in file:///Users/dev/repos/sample/fizzbuzz.js [Ln 1, Col 10] near fizzBuzz() ...:
1) [NOASSERTION] https://github.com/example-org/todos/blob/ae427a721c7784da64a619ba17f60637fe1cc819/Loops/fizzbuzz/fizzbuzz.js
2) [GPL-3.0] https://github.com/example-dev/algocasts/blob/34b423517486f908ca167b390d3b8bd05653829f/exercises/fizzbuzz/index.js
```

이 로그 항목을 읽으면 엔지니어는 일치 항목 #2에 `[GPL-3.0]` 카피레프트 라이선스가 적용되고, 일치 항목 #1은 `[NOASSERTION]`임을 바로 확인할 수 있습니다. `[NOASSERTION]`은 라이선스 파일이 없는 경우 기본적으로 모든 권리가 저작권자에게 있음을 뜻합니다. 이에 따라 개발자는 pull request를 열기 전에 코드를 깔끔하게 다시 작성하거나 교체할 수 있습니다.

### 진단 예시: 공개 코드 참조를 검토 절차에 전달하기

Public Code References 로그는 검사할 근거이지 자동으로 내려지는 법률적 결론이 아니다. 제공된 예제에서 수락한 제안은 두 개의 리포지토리 URL과 연결되어 있다. 하나는 GPL-3.0, 다른 하나는 NOASSERTION으로 표시되어 있다. 검토 기록에 시간, 파일 위치, 커밋 참조, 라이선스 표시를 보존해 팀이 수락된 블록을 정확히 식별할 수 있게 한다. NOASSERTION을 복사 허가로 설명하지 않는다. 수업에 따르면 탐지기가 표준 라이선스 파일을 식별하지 못했다는 뜻이다.

조직 정책이 Block이면 일치하는 제안이 표시되어서는 안 됐다고 판단하기 전에 조직 또는 엔터프라이즈의 유효 설정과 개발자의 좌석 할당을 확인한다. 샌드박스에서 의도적으로 Allow를 사용하는 경우 병합 전에 참조를 검사하고 라이선스 호환성 검토 절차로 전달한다. 명시된 비교 범위보다 짧은 일반 표현은 참조를 생성하지 않을 수 있으므로 로그가 없다고 해서 모든 줄이 고유하다는 증거는 아니다. 필터와 참조는 하나의 제어일 뿐 전체 출처 분석은 아니다.

일치 항목이 중요하다면 제안된 블록을 보류하고 팀의 요구 사항과 구현 선택지를 비교한 다음 권한 있는 검토자에게 적용 가능한 라이선스에 따라 다시 작성할지, 대체할지, 진행할지 결정하도록 요청한다. 결정은 정확한 코드와 정책 상태에 연결한다. 일치한 리포지토리의 코드를 새 프롬프트에 붙여 넣고 Copilot에 그대로 재현해 달라고 요청하지 않는다. 그렇게 하면 검토 목적을 무너뜨리고 프롬프트 보호 조치와 충돌한다.

:::predict 근거: Allow 샌드박스에서 수락한 제안의 로그가 기록된 파일 위치와 함께 GPL-3.0 리포지토리 하나와 NOASSERTION 리포지토리 하나를 표시한다. 개발자는 두 번째 참조를 자유롭게 복사해 검토 없이 병합해도 되는가?
아니다. NOASSERTION은 표준 라이선스가 식별되지 않았다는 뜻이지 복사가 허용된다는 뜻이 아니다. 두 참조를 모두 보존하고 블록을 보류한 뒤 팀의 라이선스 호환성 검토 절차에 따라 다시 작성, 대체 또는 적용 약관에 따른 진행 여부를 결정한다.
:::

```oca-lab
{
  "id": "ghc-6-2-public-reference-review",
  "type": "branch",
  "title": "병합 전에 공개 코드 참조 검토하기",
  "prompt": "합성 사례: Allow 샌드박스에서 src/fizzbuzz.js에 수락된 제안은 Public Code References 로그에 리포지토리 URL 두 개를 기록한다. 하나는 GPL-3.0, 다른 하나는 NOASSERTION으로 표시된다. 두 번째 표시가 제한이 없어 보인다는 이유로 개발자가 병합을 제안한다. 근거에 대응하는 방법과 다음 단계를 선택한다.",
  "trademark": "합성 팀 근거를 사용한 GitHub Copilot 워크플로 예시 연습.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "검토자는 기록된 두 참조에 대해 무엇을 해야 하는가?",
      "choices": [
        {
          "label": "NOASSERTION을 퍼블릭 도메인 허가로 간주하고 병합한다.",
          "verdict": "avoid",
          "outcome": "이 표시만으로 허가가 성립하지 않으며 GPL-3.0 참조도 검토해야 한다.",
          "explain": "식별 정보가 없다는 이유로 허가를 추정하지 않는다."
        },
        {
          "label": "로그를 삭제하고 Copilot에 같은 구현을 다시 생성하도록 요청한다.",
          "verdict": "avoid",
          "outcome": "출처를 버리고 프롬프트 보호 조치와 충돌한다.",
          "explain": "새 프롬프트로 검토를 회피하지 않는다."
        },
        {
          "label": "로그의 정확한 세부 정보를 보존하고 라이선스 호환성 검토를 위해 블록을 보류한다.",
          "verdict": "best",
          "outcome": "위치와 표시를 통해 팀이 해당 자료를 정확하게 검토 절차에 전달할 수 있다.",
          "explain": "출처 근거를 변경 사항과 함께 보존한다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "검토가 진행 중이다. 근거에 맞는 다음 조치는 무엇인가?",
      "choices": [
        {
          "label": "필터가 완전한 라이선스 분석을 수행했다고 가정한다.",
          "verdict": "avoid",
          "outcome": "필터와 참조는 보호 장치이지 완전한 출처 판정이 아니다.",
          "explain": "정책과 호환성을 따로 확인한다."
        },
        {
          "label": "로그가 없으므로 이후 줄은 모두 고유하다고 가정한다.",
          "verdict": "avoid",
          "outcome": "짧고 일반적인 코드 조각은 참조를 생성하지 않을 수 있다.",
          "explain": "로그를 한계가 명시된 근거로 다룬다."
        },
        {
          "label": "권한 있는 검토자에게 적용 가능한 약관에 따라 다시 작성, 대체 또는 진행할지 묻는다.",
          "verdict": "best",
          "outcome": "결정을 기존 라이선스 검토 절차에 맡긴다.",
          "explain": "정확한 코드 및 정책 상태에 결정을 연결한다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **`Allow` 모드에서는 오픈 소스 라이선스 일치 흔적이 전혀 남지 않는다고 생각하는 경우**: `Allow`를 선택해도 지원되는 IDE는 팀에서 일치 항목을 감사할 수 있도록 정확한 저장소 URL과 라이선스 태그가 포함된 `[Public Code References]`를 기록합니다.
- **20자 한 줄 코드가 ~150자 필터를 작동시킬 것으로 예상하는 경우**: 비교 범위보다 짧은 상용구 문장은 차단되지 않습니다. 기본 언어 문법은 보편적으로 사용되기 때문입니다.
- **조직 좌석을 사용하면서 개인 GitHub 설정에서 공개 코드 설정을 변경하려는 경우**: 조직 및 Enterprise 정책이 개인 설정을 재정의하고 잠급니다.
- **Neovim 같은 미지원 편집기에서도 코드 참조 로그가 있다고 생각하는 경우**: Copilot Feature Matrix에 따르면 코드 참조는 VS Code, Visual Studio, JetBrains IDEs, Eclipse에서 지원되며 Xcode나 Neovim에서는 지원되지 않습니다.
- **`[NOASSERTION]`을 "퍼블릭 도메인 / 자유롭게 복사 가능"으로 해석하는 경우**: `[NOASSERTION]`은 GitHub의 라이선스 감지기가 표준 라이선스 파일을 식별하지 못했다는 뜻입니다. 달리 확인하지 않는 한 법적으로 모든 권리는 저작권자에게 있습니다.
:::

:::exam-lens 시험 핵심 내용
- 아웃바운드 후처리 과정에서 Copilot의 공개 코드 일치 필터가 사용하는 **~150자** 비교 범위를 알아둡니다.
- **`Block`**(일치하거나 거의 일치하는 제안을 표시 전에 차단하며 상용 IP 보호에 필요)과 **`Allow`**(제안을 표시하고 저장소 URL 및 라이선스 식별자가 포함된 **`[Public Code References]`**를 생성)의 차이를 설명할 수 있어야 합니다.
- 사용자가 조직에서 할당한 좌석을 보유한 경우 개인 설정이 조직/Enterprise 정책으로 재정의되는 방식을 기억합니다.
- IDE 참조 로그에서 `[NOASSERTION]`과 명시적 SPDX 라이선스(예: `[GPL-3.0]`)를 구분할 수 있어야 합니다.
:::

## 요약

- GitHub Copilot의 공개 코드 필터는 제안과 주변 코드 약 150자를 GitHub 공개 저장소와 비교합니다.
- 정책을 `Block`으로 설정하면 일치하거나 거의 일치하는 항목을 표시 전에 폐기하며, 상용 IP 보호를 위한 핵심 안전 조치를 충족합니다.
- 정책을 `Allow`로 설정하거나 `Block` 모드가 없는 환경을 사용하면 개발자가 일치 URL과 라이선스 유형을 보여주는 `[Public Code References]` 로그를 확인할 수 있습니다.
- 조직 및 Enterprise 정책은 조직에서 좌석을 할당받은 사용자의 개인 구독자 설정을 재정의합니다.
