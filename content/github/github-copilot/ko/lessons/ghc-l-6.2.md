---
id: ghc-l-6.2
exam: github-copilot
lang: ko
title: 공개 코드 필터링과 일치하는 제안 구성하기
summary: 개인 및 조직 정책에서 GitHub Copilot 공개 코드 일치 필터를 활성화하고 구성하며, 허용되는 경우 공개 코드 참조 로그를 확인합니다.
---

## 시나리오

오픈 소스 컴플라이언스 담당자가 pull request에서 GitHub의 GPL-3.0 공개 저장소와 일치하는 `fizzbuzz.js` 코드 조각을 발견합니다. 담당자는 GitHub Copilot이 공개 코드와 대조해 완성 코드를 어떻게 확인하는지, 다른 팀에서는 일치 코드가 차단된다고 생각했는데 왜 개발자의 JetBrains IDE에 코드 조각이 나타났는지, 그리고 일치 코드가 허용될 때 엔지니어가 정확한 저장소 URL과 라이선스 유형을 어떻게 확인할 수 있는지 질문합니다. 공개 코드 필터링을 올바르게 구성하고 `[Public Code References]`를 감사하는 방법을 보여줘야 합니다.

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

## 흔히 발생하는 문제

- **`Allow` 모드에서는 오픈 소스 라이선스 일치 흔적이 전혀 남지 않는다고 생각하는 경우**: `Allow`를 선택해도 지원되는 IDE는 팀에서 일치 항목을 감사할 수 있도록 정확한 저장소 URL과 라이선스 태그가 포함된 `[Public Code References]`를 기록합니다.
- **20자 한 줄 코드가 ~150자 필터를 작동시킬 것으로 예상하는 경우**: 비교 범위보다 짧은 상용구 문장은 차단되지 않습니다. 기본 언어 문법은 보편적으로 사용되기 때문입니다.
- **조직 좌석을 사용하면서 개인 GitHub 설정에서 공개 코드 설정을 변경하려는 경우**: 조직 및 Enterprise 정책이 개인 설정을 재정의하고 잠급니다.
- **Neovim 같은 미지원 편집기에서도 코드 참조 로그가 있다고 생각하는 경우**: Copilot Feature Matrix에 따르면 코드 참조는 VS Code, Visual Studio, JetBrains IDEs, Eclipse에서 지원되며 Xcode나 Neovim에서는 지원되지 않습니다.
- **`[NOASSERTION]`을 "퍼블릭 도메인 / 자유롭게 복사 가능"으로 해석하는 경우**: `[NOASSERTION]`은 GitHub의 라이선스 감지기가 표준 라이선스 파일을 식별하지 못했다는 뜻입니다. 달리 확인하지 않는 한 법적으로 모든 권리는 저작권자에게 있습니다.

## 시험 핵심 내용

- 아웃바운드 후처리 과정에서 Copilot의 공개 코드 일치 필터가 사용하는 **~150자** 비교 범위를 알아둡니다.
- **`Block`**(일치하거나 거의 일치하는 제안을 표시 전에 차단하며 상용 IP 보호에 필요)과 **`Allow`**(제안을 표시하고 저장소 URL 및 라이선스 식별자가 포함된 **`[Public Code References]`**를 생성)의 차이를 설명할 수 있어야 합니다.
- 사용자가 조직에서 할당한 좌석을 보유한 경우 개인 설정이 조직/Enterprise 정책으로 재정의되는 방식을 기억합니다.
- IDE 참조 로그에서 `[NOASSERTION]`과 명시적 SPDX 라이선스(예: `[GPL-3.0]`)를 구분할 수 있어야 합니다.

## 요약

- GitHub Copilot의 공개 코드 필터는 제안과 주변 코드 약 150자를 GitHub 공개 저장소와 비교합니다.
- 정책을 `Block`으로 설정하면 일치하거나 거의 일치하는 항목을 표시 전에 폐기하며, 상용 IP 보호를 위한 핵심 안전 조치를 충족합니다.
- 정책을 `Allow`로 설정하거나 `Block` 모드가 없는 환경을 사용하면 개발자가 일치 URL과 라이선스 유형을 보여주는 `[Public Code References]` 로그를 확인할 수 있습니다.
- 조직 및 Enterprise 정책은 조직에서 좌석을 할당받은 사용자의 개인 구독자 설정을 재정의합니다.
