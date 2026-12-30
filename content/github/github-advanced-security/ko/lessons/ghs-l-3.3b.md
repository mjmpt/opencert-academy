---
id: ghs-l-3.3b
exam: github-advanced-security
lang: ko
title: "고급 Dependabot version updates, 그룹화, 쿨다운 및 자동 트리아지"
summary: "그룹화된 업데이트, 릴리스 쿨다운, 무시 규칙 및 프라이빗 레지스트리를 갖춘 프로덕션용 .github/dependabot.yml 파일을 작성하고, 자동 해제 및 자동 트리아지 규칙으로 Dependabot 경고 노이즈를 필터링합니다."
---

:::brief 화요일 PR 노이즈 및 공급망 침해 방어
플랫폼 팀이 npm 웹 앱과 12개의 GitHub Actions 워크플로가 포함된 모노레포에 기본 Dependabot version updates를 켰습니다. 일주일 만에 Dependabot이 마이너 패치 릴리스에 대해 26개의 개별 풀 리퀘스트를 열어 CI 러너와 검토자를 압도했습니다. 설상가상으로 보안 아키텍처 팀은 Dependabot이 릴리스 후 몇 시간 이내에 새로 게시된 npm 패키지를 자동 제안하지 않도록 버퍼 기간(유지 관리자가 악성 릴리스를 철회하기 전에 발생하는 단기 레지스트리 하이재킹에 대한 노출 감소)을 원하면서, 동시에 개발 전용 Dependabot 경고 노이즈도 관리 가능한 수준으로 유지하고자 합니다.
:::

## `.github/dependabot.yml`의 핵심 구조

**Dependabot version updates**는 알려진 취약점이 없더라도 패키지와 GitHub Actions를 사전에 최신 상태로 유지합니다. 토글로 활성화되는 Dependabot security updates와 달리 version updates는 리포지토리의 **기본 브랜치**에 `.github/dependabot.yml`을 커밋해야만 활성화됩니다.

모든 `dependabot.yml` 파일은 `version: 2`와 각 항목이 세 가지 필수 키를 선언하는 `updates:` 목록을 요구합니다.

1. **`package-ecosystem`**: 패키지 관리자 또는 에코시스템 식별자(`npm`, `pip`, `maven`, `gomod`, `cargo`, `docker`, `terraform`, `github-actions` 등).
2. **`directory`** (또는 모노레포용 **`directories`** 목록): 리포지토리 루트 기준 매니페스트 또는 워크플로 파일 위치(예: `"/"`, `"/apps/web"` 또는 `["/services/auth", "/services/billing"]`).
3. **`schedule.interval`**: 주기(`daily`, `weekly`, `monthly`, `quarterly`, `semiannually`, `yearly` 또는 `cron`)와 선택적 `day`, `time` 및 `timezone` 키.

애플리케이션 라이브러리와 함께 타사 워크플로 액션(`actions/checkout` 또는 `actions/dependency-review-action` 등)도 패치된 상태를 유지하려면 `directory: "/"`를 대상으로 하는 전용 `package-ecosystem: "github-actions"` 블록을 반드시 추가하세요.

## `groups`, `cooldown` 및 `ignore`로 PR 볼륨과 공급망 위험 줄이기

구성되지 않은 version updates는 오래된 패키지당 하나의 PR을 생성합니다. 성숙한 팀은 `.github/dependabot.yml` 내부에서 `groups`, `cooldown`, `ignore` 및 `open-pull-requests-limit`을 결합하여 26개의 시끄러운 PR을 하나의 깔끔한 주간 번들로 바꿉니다.

| `dependabot.yml` 옵션 | 목적 | 보안 업데이트에도 영향을 주는지 여부 | 동작 예제 |
|---|---|---|---|
| **`groups`** | 패턴, 종속성 유형 또는 업데이트 유형별로 여러 패키지 업데이트를 하나의 그룹화된 PR로 결합 | 예 (`applies-to: security-updates`가 설정되거나 그룹화된 보안 업데이트 사용 시) | 모든 `minor` 및 `patch` npm 업데이트를 하나의 주간 PR로 그룹화 |
| **`cooldown`** | 새로 게시된 패키지 버전에 대해 버전 업데이트 PR을 여는 시점을 지연 | 아니요 (보안 패치는 즉시 반영되어야 함) | 새로 릴리스된 버전에 대해 PR을 열기 전에 7일 대기(`default-days: 7`) |
| **`ignore`** | 지정된 패키지 또는 버전 범위(`semver-major`, `semver-minor`, `semver-patch`)를 건너뜀 | 예 (일치하는 버전 범위에 대해) | 계획된 스프린트 전까지 `react`의 `version-update:semver-major` 무시 |
| **`open-pull-requests-limit`** | 에코시스템 항목당 최대 동시 미해결 버전 업데이트 PR 수 제한 (기본값 5) | 아니요 (보안 업데이트는 별도의 PR 할당량 사용) | `open-pull-requests-limit: 10` 설정 또는 버전 PR을 일시 중지하려면 `0` 설정 |
| **`allow`** | 나열된 `dependency-name` 또는 `dependency-type`(`direct`, `indirect`, `production`, `development`)으로만 업데이트 제한 | 예 | 안정성에 민감한 서비스에서 `production` 종속성만 업데이트 |
| **`registries`** | Dependabot 시크릿을 사용하여 프라이빗 npm, Maven, PyPI 또는 Docker 레지스트리에 인증 | 예 | GitHub Packages 또는 Artifactory에서 내부 `@octo/*` 패키지 가져오기 |

**`cooldown`** 옵션(`default-days`, `semver-major-days`, `semver-minor-days`, `semver-patch-days`, `include`, `exclude`)에 주목하세요. 공격자가 유지 관리자의 npm 또는 PyPI 계정을 탈취해 악성 패치 버전을 게시하면, 악성 릴리스는 보통 24시간에서 72시간 이내에 탐지되어 게시가 취소됩니다. 일상적인 버전 업데이트에 5일 또는 7일의 `cooldown`을 설정하면 Dependabot이 검증되지 않은 신규 릴리스를 PR 대기열에 급히 넣는 것을 방지하는 동시에, **security updates**는 쿨다운 지연을 우회하므로 검증된 CVE 수정은 여전히 즉시 도착합니다.

:::exam-lens `groups` 내부의 `applies-to` 및 `multi-ecosystem-groups` 파악하기
GH-500에서는 `groups` 구성 세부 사항에 주의하세요.
- 기본적으로 `updates` 항목 내부의 `groups` 규칙은 `applies-to: security-updates`를 명시적으로 설정하지 않는 한(또는 그룹화된 보안 업데이트를 활성화하지 않는 한) **`version-updates`**에 적용됩니다.
- 최상위 **`multi-ecosystem-groups`**를 사용하면 애플리케이션이 여러 매니페스트에 걸쳐 있을 때 에코시스템 간 업데이트(예: 일치하는 Docker 베이스 이미지와 Python 패키지 업데이트)를 하나의 조율된 PR로 묶을 수 있습니다.
- **`open-pull-requests-limit: 0`**을 설정하면 해당 에코시스템에 대한 Dependabot **version updates**는 비활성화되지만 `labels`, `assignees` 또는 `registries` 같은 `.github/dependabot.yml` 설정은 계속 **security updates**를 안내할 수 있습니다.
:::

## 자동 트리아지 규칙으로 Dependabot 경고 노이즈 필터링

그룹화는 풀 리퀘스트 노이즈를 줄이는 반면, **Dependabot 자동 해제 및 자동 트리아지 규칙(auto-dismiss and auto-triage rules)**은 취약점 스캐닝을 끄지 않고도 Security 탭의 **경고** 노이즈를 줄여줍니다.

- **GitHub 큐레이션 사전 설정 규칙**: 조직은 팀이 프로덕션 위험에 집중할 수 있도록 영향이 적은 경고(예: 개발 전용 종속성의 특정 취약점이나 표준 사용에 영향을 미칠 가능성이 낮은 경고)를 자동으로 해제하는 GitHub 기본 제공 규칙을 활성화할 수 있습니다.
- **사용자 지정 자동 트리아지 규칙** (조직 수준에서 **GitHub Code Security**와 함께 사용 가능): 보안 관리자가 **CVE/GHSA ID**, **CWE**, **심각도**, **EPSS 점수**, **패키지 이름**, **에코시스템** 또는 **종속성 범위**(`development` 대 `runtime`) 같은 메타데이터 필드와 일치하는 사용자 지정 규칙을 정의합니다. 일치하는 경고는 자동으로 해제(`tolerable_risk`, `not_used` 등)되거나 우선순위 주의 대상으로 표시될 수 있으며, 컨텍스트가 변경되면 Security 탭에서 계속 검사하고 되돌릴 수 있습니다.

:::warning `dependabot.yml`의 `ignore` 대 자동 트리아지 규칙
`.github/dependabot.yml`에 `ignore` 항목을 추가해도 Security 탭의 Dependabot 경고가 해제되거나 숨겨지지 **않으며**, Dependabot이 자동화된 PR을 생성하는 것만 중지됩니다. 반대로 조직 **자동 트리아지 규칙**은 일치하는 **경고**를 자동으로 해제합니다(이는 해당 해제된 경고에 대한 보안 업데이트 PR 생성도 방지함). 자동화된 PR 없이 취약점 경고를 수동으로 추적하려면 `ignore`를 선택하고, 조직이 특정 범주의 경고를 공식적으로 수용하거나 필터링할 때는 자동 트리아지 규칙을 사용하세요.
:::

## 코드 실습: `.github/dependabot.yml`에서 그룹화된 업데이트와 쿨다운 구성

`/apps/web`의 `npm`과 `/`의 `github-actions`를 매주 모니터링하고, 7일 릴리스 `cooldown`을 추가하며, 마이너/패치 npm 업데이트를 그룹화하고, 미해결 npm 풀 리퀘스트를 5개로 제한하도록 아래 `.github/dependabot.yml` 구성을 완성하세요.

```oca-lab
{
  "id": "ghs-l-3-3b-dependabot-yml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/dependabot.yml",
  "title": "쿨다운이 포함된 그룹화된 Dependabot version updates 구성",
  "prompt": "version이 2가 되도록 .github/dependabot.yml을 업데이트하고, npm이 7일 쿨다운으로 매주 /apps/web를 모니터링하며, 마이너/패치 업데이트가 npm-minor-patch 아래에 그룹화되고, open-pull-requests-limit가 5이며, github-actions가 /에서 매주 모니터링되도록 설정하세요.",
  "trademark": "GitHub Dependabot 문서를 기반으로 한 예시 구성입니다. GitHub는 GitHub, Inc.의 상표이며 OpenCert Academy는 GitHub와 제휴하거나 보증받지 않았습니다.",
  "starter": "version: TODO\nupdates:\n  - package-ecosystem: \"npm\"\n    directory: \"/apps/web\"\n    schedule:\n      interval: \"TODO\"\n    open-pull-requests-limit: TODO\n    cooldown:\n      default-days: TODO\n    groups:\n      npm-minor-patch:\n        update-types:\n          - \"minor\"\n          - \"patch\"\n  - package-ecosystem: \"TODO\"\n    directory: \"/\"\n    schedule:\n      interval: \"weekly\"\n",
  "hint": "version: 2, interval: \"weekly\", open-pull-requests-limit: 5, cooldown default-days: 7, 두 번째 package-ecosystem: \"github-actions\"로 설정하세요.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "모든 TODO 자리 표시자를 필수 Dependabot v2 구성 값으로 교체하세요."
    }
  ],
  "tests": [
    {
      "name": "Dependabot 구성 버전을 2로 설정",
      "mustMatch": "^version: +2 *\\r?$",
      "okMsg": "최상위 version: 2가 현재 Dependabot 스키마와 일치합니다.",
      "failMsg": ".github/dependabot.yml 상단에 version: 2를 설정하세요."
    },
    {
      "name": "주간 npm 업데이트 예약 및 미해결 PR을 5개로 제한",
      "mustMatch": "interval: +[\"']?weekly[\"']?[\\s\\S]*open-pull-requests-limit: +5",
      "okMsg": "주간 일정과 PR 제한이 풀 리퀘스트 볼륨을 예측 가능하게 유지합니다.",
      "failMsg": "schedule.interval을 \"weekly\"로 설정하고 open-pull-requests-limit를 5로 설정하세요."
    },
    {
      "name": "npm 업데이트에 7일 릴리스 쿨다운 추가",
      "mustMatch": "cooldown:\\s*\\r?\\n\\s+default-days: +7",
      "okMsg": "7일 쿨다운이 새로 게시된 릴리스의 버전 PR을 지연시킵니다.",
      "failMsg": "cooldown default-days: 7을 설정하세요."
    },
    {
      "name": "github-actions package-ecosystem 포함",
      "mustMatch": "package-ecosystem: +[\"']?github-actions[\"']?",
      "okMsg": "github-actions 에코시스템이 워크플로 액션 버전을 최신 상태로 유지합니다.",
      "failMsg": "두 번째 package-ecosystem을 \"github-actions\"로 설정하세요."
    }
  ]
}
```

## CLI를 통해 Dependabot 업데이트 작업 상태 확인

`.github/dependabot.yml`을 `main`에 병합한 후 `gh` CLI를 사용하여 GitHub가 구문 오류 없이 파일을 파싱했는지 확인하고 열려 있는 Dependabot PR을 검사합니다.

```bash
# List open pull requests authored by Dependabot in the repository
gh pr list --repo octo-web/monorepo --author "app/dependabot" \
  --json number,title,headRefName,createdAt

# Verify .github/dependabot.yml is present on the default branch
gh api repos/octo-web/monorepo/contents/.github/dependabot.yml \
  --jq '{name: .name, path: .path, html_url: .html_url}'
```

또한 리포지토리 UI에서 **Insights** -> **Dependency graph** -> **Dependabot**을 검사하여 마지막 업데이트 확인 타임스탬프와 YAML 구문 분석 경고 또는 프라이빗 레지스트리 인증 오류가 있는지 확인하세요.

:::predict 확인 전에 예측해 보기: `npm`용 `.github/dependabot.yml`에 `cooldown: { default-days: 7 }`을 추가했는데, 이틀 뒤 한 보안 연구원이 새로 공개된 치명적 CVE를 패치하기 위해 `lodash@4.17.21`을 게시하여 Dependabot 경고가 발생했습니다. `cooldown`이 `lodash`에 대한 Dependabot 보안 업데이트 PR을 7일 동안 지연시킬까요?
아니요. **`cooldown`은 Dependabot version updates에 적용**되며 Dependabot security updates에는 적용되지 않습니다. `lodash`에 미해결 Dependabot 보안 경고가 있고 패치된 버전이 존재하므로, Dependabot security updates는 7일간의 버전 업데이트 쿨다운을 기다리지 않고 즉시 패치 PR을 생성합니다.
:::

## PR 볼륨 및 경고 노이즈 통제하기

화요일 플랫폼 엔지니어링 요청으로 돌아가면 다음과 같이 조치합니다.

- **일상적인 업데이트 묶기**: `open-pull-requests-limit: 5`와 함께 `weekly` 일정으로 `npm`과 `github-actions` 전반의 `minor` 및 `patch` 업데이트에 대한 `groups`를 정의하여 26개의 개별 PR을 예측 가능한 주간 배치로 통합합니다.
- **위험한 신규 릴리스 버퍼링**: 보안 업데이트는 차단되지 않은 상태로 두면서 버전 업데이트가 새로 게시된 릴리스를 제안하기 전에 일주일을 기다리도록 `cooldown: { default-days: 7 }`을 추가합니다.
- **조치가 필요 없는 경고 중앙 필터링**: 감사 가시성을 유지하면서 문서화된 저위험 `development` 범위 경고를 자동 해제하도록 조직 수준에서 GitHub Code Security 사용자 지정 **자동 트리아지 규칙**을 활성화합니다.
