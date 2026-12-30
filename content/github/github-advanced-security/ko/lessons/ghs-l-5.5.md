---
id: ghs-l-5.5
exam: github-advanced-security
lang: ko
title: "푸시, PR 및 종속성 계층 전반의 예방적 보안으로 시프트 레프트"
summary: "Secret Protection 푸시 보호, Pull Request CodeQL 및 Dependency Review 검사, 지속적인 Dependabot 자동화를 계층화된 예방 우선 SDLC로 결합합니다."
---

:::brief 병합 후 수정 주기의 악순환 끊기
빠르게 움직이는 한 전자상거래 팀은 이전에 주간 병합 후 스캔과 월간 수동 감사 스프레드시트에 의존했습니다. 매주 월요일마다 엔지니어들은 Git 기록에서 유출된 클라우드 키를 교체하고, GPL 라이선스 또는 취약한 npm 패키지를 가져온 Pull Request를 되돌리며, 이미 스테이징에 배포된 SQL 인젝션을 패치하는 데 몇 시간씩 소비했습니다. 계층화된 예방 우선 검사를 중심으로 SDLC를 재설계하면 `git push` 시점에 시크릿을 차단하고 병합 전에 Pull Request 내부에서 취약한 코드와 종속성을 포착할 수 있습니다.
:::

## 예방 우선 vs. 탐지 후 사후 수정

전통적인 보안 프로그램은 코드가 병합된 후 `main`을 스캔하고 며칠 또는 몇 주 후에 Jira 티켓을 발행합니다. 그때쯤이면 유출된 자격 증명은 이미 Git 기록과 공유 포크에 남아 있고, 취약한 종속성은 스테이징 빌드에 들어갔으며, 개발자들은 이미 다른 기능 작업으로 넘어간 상태입니다.

**시프트 레프트(예방 우선) 보안**은 세 가지 강제 적용 체크포인트 전반에 걸쳐 탐지 시점을 코드 작성 시점에 최대한 가깝게 앞당깁니다.

1. **푸시 시점(`git push` / 웹 편집기 커밋)**: 하드코딩된 자격 증명이 원격 Git 기록에 들어가기 전에 차단합니다.
2. **Pull Request 시점(병합 전)**: 코드가 보호된 브랜치에 반영되기 전에 코드 Diff 취약점, 유입된 종속성 CVE 및 라이선스 규정 준수를 평가합니다.
3. **지속적 기본 브랜치 모니터링**: 기존 코드에서 새로 공개된 CVE와 새로운 CodeQL 쿼리 탐지를 포착하고 자동화된 수정 Pull Request를 엽니다.

| SDLC 체크포인트 | 예방적 GitHub 기능 | `main` 도달 전 차단 대상 | 개발자 수정 속도 |
|---|---|---|---|
| **푸시 / 커밋** | Secret Protection **Push Protection**(및 사용자 지정 패턴) | API 토큰, 클라우드 키, 프라이빗 키, 사용자 지정 내부 시크릿 | 원격 기록에 시크릿이 저장되기 전에 즉시 로컬 제거 및 `git commit --amend` |
| **Pull Request(코드)** | **Code Security(CodeQL)** + **Copilot Autofix** + 심각도 규칙 집합 | 새로 유입된 인젝션, XSS, 인증 및 경로 결함 | 인라인 PR 주석과 원클릭 Autofix 제안을 통해 몇 분 만에 해결 |
| **Pull Request(종속성)** | **Dependency Review**(`dependency-review-action`) | 새로 추가된 취약한 패키지 및 허용되지 않는 오픈소스 라이선스 | 병합 전 PR에서 패키지 버전을 교체하여 몇 분 만에 해결 |
| **기본 브랜치(병합 후)** | **Dependabot 보안 업데이트** + 예약된 CodeQL + **보안 캠페인** | 병합 후 공개된 제로데이 CVE 및 새로 추가된 CodeQL 규칙 | 자동화된 Dependabot PR 및 캠페인 Autofix 배치 |

## 계층 1: 푸시 시점의 시크릿 유출 방지

공유 원격 브랜치의 Git 커밋에 시크릿이 한 번 반영되면 이후 커밋에서 삭제하더라도 폐기되지 않습니다. 기록을 가져간 사람은 누구나 여전히 자격 증명을 보유하게 되므로 전체 자격 증명 교체와 기록 재작성이 불가피해집니다.

**Push Protection**(GitHub Secret Protection의 일부)은 `git push`, 웹 UI 편집 및 API 파일 쓰기 중에 GitHub 파트너 패턴과 **구성된 사용자 지정 패턴**(푸시 보호용으로 활성화된 경우)을 기준으로 커밋을 동기적으로 검사합니다. 일치 항목이 발견되면 다음과 같이 동작합니다.

- GitHub은 커밋이 원격 브랜치에 도달하기 전에 푸시를 거부합니다.
- 터미널 출력은 우회 워크플로가 허용된 경우 일회용 URL과 함께 정확한 파일, 줄 번호 및 시크릿 유형(예: `Amazon AWS Access Key ID` 또는 사용자 지정 내부 서명 토큰)을 식별해 줍니다.
- **위임된 우회(delegated bypass)**가 활성화된 경우 개발자는 스스로 예외를 승인할 수 없으며, 푸시를 허용하기 전에 Security Manager가 근거(예: 의도적인 단위 테스트 픽스처 문자열)를 검토합니다.

:::exam-lens Push Protection이 병합 후 시크릿 스캐닝보다 뛰어난 이유
병합 후 시크릿 스캐닝은 커밋이 이미 원격 기록에 저장된 **후에** 유출된 자격 증명을 탐지하므로 즉각적인 키 폐기 및 교체가 필요합니다. **Push Protection**은 애초에 시크릿이 원격 리포지토리에 들어가는 것 자체를 방지하여 개발자의 실수 커밋에 따른 비용이 큰 인시던트 대응 교체를 없애 줍니다.
:::

## 계층 2: 병합 전 CodeQL 및 Dependency Review 게이트

Pull Request 경계에서는 두 가지 상호 보완적 검사가 무관한 레거시 부채로 개발자의 발목을 잡지 않고 **PR에 의해 유입된 순 보안 변화량(net security delta)만** 검사합니다.

1. **Pull Request Code Security 검사**: `pull_request`에서 CodeQL(및 서드파티 SARIF 도구)을 실행하면 PR 병합 커밋을 분석하고 기본 브랜치와 결과를 비교합니다. **코드 스캐닝 보호 규칙 집합**(보안 경고 `High or higher`)과 결합하면 새로 유입된 결함이 병합을 차단하고 작성자가 동일한 PR 내에서 해결할 수 있도록 인라인으로 **Copilot Autofix**를 제시합니다.
2. **Dependency Review 및 `actions/dependency-review-action`**: Pull Request Diff에서 매니페스트 및 잠금 파일(`package-lock.json`, `pom.xml`, `go.mod`, `requirements.txt`, `Cargo.lock`)의 변경 사항을 검사합니다. 모든 PR은 **Files changed** 탭에 추가, 업데이트 또는 제거된 패키지와 알려진 **GitHub Advisory Database** CVE를 강조 표시하는 풍부한 **Dependency Review** Diff를 표시합니다.

Dependency Review를 엄격한 병합 전 게이트로 적용하려면 **`actions/dependency-review-action`** 워크플로를 추가하고 리포지토리 규칙 집합에서 해당 검사를 필수로 표시해야 합니다.

```yaml
name: "Dependency Review"

on:
  pull_request:
    branches: ["main"]

permissions:
  contents: read

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Repository
        uses: actions/checkout@v4

      - name: Dependency Review
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
          comment-summary-in-pr: always
```

이 워크플로는 `high` 또는 `critical` 취약점이 있는 종속성 버전(`fail-on-severity: high`)이나 제한된 카피레프트 라이선스(`deny-licenses`)가 포함된 패키지를 유입하는 Pull Request를 거부하면서 PR에 직접 명확한 요약 코멘트를 게시합니다. 법무 정책에서 `MIT, Apache-2.0, BSD-3-Clause` 같은 명시적 허용 목록을 의무화하는 경우 `deny-licenses` 대신 `allow-licenses`를 사용할 수도 있습니다(둘은 상호 배타적임).

:::warning 필수 상태 검사에는 일관된 트리거가 필요합니다
리포지토리 규칙 집합이나 브랜치 보호 규칙에서 `dependency-review` 또는 `CodeQL`을 **필수 상태 검사(required status check)**로 표시하는 경우, `on.pull_request.paths`를 통해 매니페스트가 아닌 PR을 건너뛰지 않고 `main`을 대상으로 하는 `pull_request`에서 워크플로가 트리거되도록 하십시오. `dependency-review-action`은 매니페스트 편집이 없는 PR에서도 몇 초 만에 완료되므로 병합 검사를 깔끔하게 충족합니다.
:::

## 계층 3: 지속적인 병합 후 복원력

예방적 푸시 및 PR 게이트는 진입 시점에 **알려진** 시크릿과 취약점을 차단하지만, 1월에 깔끔하게 통과한 코드라도 3월에 GitHub Advisory Database에 새 CVE가 게시되거나 새 CodeQL 쿼리가 출시되면 취약해질 수 있습니다.

이 병합 후 공백을 메우면 시프트 레프트 루프가 완성됩니다.

- **Dependabot 경고 및 보안 업데이트**: 새로 검토된 GHSA 레코드를 기준으로 종속성 그래프를 지속적으로 교차 참조하고 취약한 패키지를 패치된 버전으로 올리는 표적 PR을 자동으로 엽니다.
- **`groups`를 활용한 Dependabot 버전 업데이트**: `.github/dependabot.yml` 일정을 통해 선제적으로 종속성을 최신 상태로 유지하고 마이너/패치 업데이트를 일괄 PR로 그룹화하여 주요 API를 손상시키지 않으면서 보안 업데이트가 원활하게 적용되도록 합니다.
- **예약된 CodeQL 실행**: 주간 또는 야간 `schedule` 트리거가 업데이트된 CodeQL 쿼리 팩을 기준으로 `main`을 재평가하여 새로 탐지 가능한 패턴을 **보안 캠페인**으로 노출하며, 여기서 Agentic 또는 Copilot Autofix가 수정을 가속화합니다.

계층 3의 복원력을 위해 `.github/dependabot.yml`을 설계할 때는 관련 종속성을 단일 일괄 PR로 그룹화하고(예: 매주 `@aws-sdk/*` 마이너 및 패치 업데이트 그룹화), `open-pull-requests-limit`를 신중하게 구성하여 엔지니어링 팀이 수십 개의 파편화된 경고 대신 더 적고 충분히 테스트된 종속성 PR을 검토하도록 하십시오. 계층 1의 푸시 보호 및 계층 2의 PR 검사와 결합된 지속적 기본 브랜치 자동화는 기술 부채가 조용히 누적되는 것을 방지합니다.

:::predict 확인 전 예측: 한 엔지니어가 `main`을 대상으로 하는 PR의 `package.json` 및 `package-lock.json`에 새 종속성 `"evil-utils": "1.0.2"`(알려진 `Critical` CVE 및 `AGPL-3.0` 라이선스)를 추가합니다. Secret Protection Push Protection은 통과하고, CodeQL은 애플리케이션의 `.js` 파일에서 문제를 전혀 찾지 못했습니다. 병합 전에 이 PR을 차단하는 시프트 레프트 통제는 무엇입니까?
리포지토리 규칙 집합의 필수 상태 검사와 짝을 이룬 **Dependency Review(`actions/dependency-review-action`)**입니다. Push Protection은 시크릿만 검사하고, CodeQL은 서드파티 패키지 라이선스나 권고 메타데이터가 아닌 소스 코드를 분석합니다. Dependency Review는 매니페스트 Diff를 검사하고 `fail-on-severity`와 `deny-licenses` 모두에서 PR을 실패 처리합니다.
:::

전자상거래 엔지니어링 팀으로 돌아가면, 모든 리포지토리에서 **Push Protection**을 켜고, **CodeQL PR 규칙 집합**과 **Copilot Autofix**를 짝지으며, High 이상 CVE 및 제한된 라이선스에 대해 `actions/dependency-review-action`을 적용하고, `main`에서 **Dependabot 보안 업데이트**를 활성 상태로 유지함으로써 병합 후 자격 증명 교체를 없애고 검토가 끝나기 전에 위험한 변경 사항을 차단합니다.
