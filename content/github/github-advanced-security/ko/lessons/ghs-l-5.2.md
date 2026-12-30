---
id: ghs-l-5.2
exam: github-advanced-security
lang: ko
title: "심각도 규칙 집합, 보안 캠페인 및 자동 해제를 통한 경고 우선순위 지정"
summary: "Pull Request에 심각도 기반 코드 스캐닝 규칙 집합을 적용하고, GitHub 제한 내에서 범위 지정된 보안 캠페인을 시작하며, 일괄 분류 및 자동 해제를 관리합니다."
---

:::brief 2,400개 보안 백로그 정리
90개 리포지토리에 CodeQL과 Dependabot을 활성화한 후 한 엔터프라이즈 보안 팀은 380개의 Critical/High 결과와 테스트 스위트 내부의 수백 개 저영향 경고를 포함하여 총 2,400개의 열려 있는 경고에 직면했습니다. 기존 백로그 부채 때문에 모든 Pull Request를 차단하면 기능 릴리스가 중단되고, 반대로 경고를 담당자 없이 방치하면 오래된 취약점이 무기한 열려 있게 됩니다. 새 코드에 대한 PR 심각도 규칙 집합을 범위 지정된 보안 캠페인 및 자동 해제 규칙과 결합하면 사전 예방과 체계적인 백로그 소진을 분리할 수 있습니다.
:::

## 심각도 및 수정 규칙 집합 적용

새로운 취약점은 병합 전에 차단해야 하며, 레거시 부채는 체계적으로 일정을 잡아 처리해야 합니다. GitHub **코드 스캐닝 보호 규칙 집합(code scanning protection rulesets)**(리포지토리 또는 조직 **Settings > Rules > Rulesets** 또는 코드 스캐닝 구성 내에서 설정)을 사용하면 `main` 및 `release/*` 같은 대상 브랜치에 정확한 심각도 게이트를 정의할 수 있습니다.

모든 정보성 린트 메모마다 빌드를 실패시키는 대신, 코드 스캐닝 규칙 집합은 두 가지 경고 클래스에 걸쳐 임계값을 분리합니다.

- **Security alerts 임계값**: `Critical`, `High or higher`, `Medium or higher`, `All` 또는 `None`을 선택합니다. 대부분의 프로덕션 팀은 **High or higher**(또는 초기 롤아웃 시 **Critical**)에서 Pull Request를 차단하여 SQL 인젝션, 명령 인젝션, 경로 탐색이 검토 없이 병합되지 않도록 합니다.
- **Standard alerts(코드 품질 / 오류)**: 비보안 SARIF 또는 `security-and-quality` 결과에 대해 `Errors`, `Errors and warnings`, `All` 또는 `None`을 선택합니다. Standard alerts를 `None` 또는 `Errors`로 설정하면 스타일 경고가 긴급 핫픽스를 지연시키는 것을 방지할 수 있습니다.

핵심 운영 규칙을 기억하십시오. **Pull Request 코드 스캐닝 검사는 기본 브랜치의 다른 곳에 남아 있는 무관한 레거시 경고가 아니라 Pull Request에 의해 유입되거나 수정된 경고에 대해서만 차단합니다.** 기존 코드베이스 전반의 레거시 경고를 제거하기 위해 보안 관리자는 **보안 캠페인(security campaigns)**을 사용합니다.

## 대규모 보안 캠페인 실행

**보안 캠페인(Security campaigns)**을 통해 조직 소유자와 보안 관리자는 여러 리포지토리에 걸쳐 관련된 열려 있는 경고를 기한이 정해진 수정 드라이브로 묶고, 명확한 소유권을 할당하며, 개발자가 **Copilot Autofix**로 배치를 신속하게 수정하도록 지원할 수 있습니다.

GitHub은 보안 캠페인에 두 가지 엄격한 운영 제한을 적용합니다.

| 캠페인 매개변수 | 적용 제한 | 운영상 시사점 |
|---|---|---|
| **캠페인당 최대 경고 수** | **1,000개 경고** | 백로그가 1,000개를 초과하면 CWE, 규칙 ID, 심각도, 팀 또는 `autofix:supported`로 필터 범위를 좁힘 |
| **최대 활성 캠페인 수** | 조직당 **10개 활성 캠페인** | 새 캠페인 웨이브를 시작하기 전에 완료된 캠페인을 닫거나 삭제 |

모든 보안 캠페인에는 다음이 필요합니다.

1. **범위 및 선택**: **Security Overview**에서 필터링하여(예: `severity:critical,high`, `cwe:89`, 또는 *SQL Injection*이나 *High-confidence Autofixable alerts* 같은 기본 제공 캠페인 템플릿) 선택한 리포지토리 전반에서 최대 1,000개의 경고를 포함합니다.
2. **캠페인 관리자 및 마감일**: 한 명 이상의 캠페인 관리자를 연락 담당자로 지정하고 목표 마감일을 설정하여 엔지니어링 관리자가 스프린트 용량을 계획할 수 있도록 합니다.
3. **개발자 실행**: 리포지토리 팀은 **Security** 탭 내부에서 전용 캠페인 배너를 보게 되며, 스프린트당 파일 하나씩 수정하는 대신 여러 경고에 대해 한 번에 Autofix Pull Request를 생성할 수 있습니다(또는 활성화된 경우 **Agentic Autofix**에 경고를 할당할 수 있습니다).
4. **진행 상황 추적**: Security Overview는 수동 스프레드시트 내보내기 없이도 리포지토리 전반의 완료율(`Fixed`, `Dismissed`, `In progress`, `Open`)을 표시합니다.

:::exam-lens 보안 캠페인 vs. PR 규칙 집합
GH-500에서는 **새 경고 방지**와 **기존 경고 부채 소진**을 구분하십시오. **코드 스캐닝 보호 규칙 집합**은 들어오는 Pull Request에 심각도 임계값을 적용합니다. **보안 캠페인**은 과거 백로그를 수정하기 위해 마감일, 관리자 연락처, Autofix 워크플로와 함께 리포지토리 전반에 걸쳐 최대 **1,000개**의 기존 열려 있는 경고를 그룹화합니다(최대 **10개**의 활성 캠페인 허용).
:::

## 일괄 분류, 자동 해제 및 문서화된 예외

대용량 경고 피드는 테스트 디렉터리, 개발 전용 종속성 또는 수용된 아키텍처 패턴에서 예측 가능한 노이즈를 누적합니다. 이를 일관되게 처리하면 감사 추적을 유지하면서도 경고 피로를 방지할 수 있습니다.

**Supply Chain Security(Dependabot)**의 경우 GitHub은 **Dependabot 경고 자동 분류 규칙(auto-triage rules)**(GitHub 사전 설정 규칙 및 사용자 지정 조직 규칙 포함)을 제공합니다. 자동 분류 규칙은 **개발 종속성에만** 영향을 미치는 취약점(`scope: development`)이나 엄격한 조건을 충족하는 Low/Medium 권고 등 명시적 기준과 일치하는 저위험 경고를 자동으로 해제하며, 자동 Dependabot 보안 업데이트 PR을 우선순위가 높은 대상으로 제한할 수 있습니다.

**Code Security(CodeQL 및 SARIF)**의 경우 일괄 분류는 **Security** 탭 또는 **Code Scanning REST API**(`PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}`)를 통해 수행됩니다. 경고를 일괄 해제할 때는 항상 두 가지 문서화 표준을 적용하십시오.

1. **정확한 `dismissed_reason` 사용**: 모든 해제를 기본값 `false positive`로 처리하지 말고 `used in tests`, `won't fix` 또는 `false positive` 중에서 정확하게 선택하십시오.
2. **의미 있는 `dismissed_comment` 필수 입력**: 티켓 ID, 보완 통제 또는 검증 메모를 기록하십시오(예: `"Verified mock fixture only under tests/fixtures; excluded from prod bundle per SEC-412"`). 자동화된 스크립트와 Security Manager는 Security Overview 및 조직 감사 로그에서 일괄 해제를 정기적으로 감사해야 합니다.

:::warning 프로덕션 Critical 또는 High 경고를 맹목적으로 자동 해제하지 마십시오
90일이 지난 모든 경고나 특정 심각도 계층의 모든 경고를 자동으로 해제하는 cron 스크립트를 작성하면 위험 가시성이 파괴되고 규정 준수 감사 통제를 위반하게 됩니다. 명확하게 범위가 지정되고 비악용성이 검증된 범주(예: 개발 전용 종속성 규칙 또는 검증된 비프로덕션 테스트 픽스처)에 대해서만 명시적 코멘트와 함께 해제를 자동화하십시오.
:::

아래 가이드 터미널에서 `gh api`를 사용하여 경고를 분류하고 일괄 해제 대상 사례를 문서화하는 실습을 진행하십시오.

```oca-lab
{
  "id": "ghs-l-5-2-gh-api-triage",
  "type": "terminal",
  "guidedCLI": true,
  "hostTitle": "secops@audit-ws: ~ (gh CLI)",
  "envBadge": "GitHub CLI",
  "promptText": "secops@audit-ws:~$",
  "inputLabel": "GitHub CLI 명령 입력",
  "placeholder": "이 단계에 맞는 gh api 명령을 입력하십시오...",
  "welcome": "GitHub CLI v2.65가 'acme-fintech' 조직에 인증되었습니다.\n대상 리포지토리: acme-fintech/checkout-api\n세 가지 경고 분류 작업을 순서대로 완료하십시오.",
  "title": "gh api로 테스트 픽스처 경고 분류 및 해제",
  "prompt": "gh api를 사용하여 열려 있는 critical 코드 스캐닝 경고를 나열하고, 경고 #42 인스턴스를 검사한 뒤, 문서화된 사유와 함께 경고 #42를 'used in tests'로 해제하십시오.",
  "trademark": "GitHub 문서를 기반으로 한 브라우저 시뮬레이션입니다. GitHub 및 GitHub Advanced Security는 GitHub, Inc.의 상표입니다. OpenCert Academy는 GitHub와 제휴하거나 GitHub의 보증을 받지 않습니다.",
  "tasks": [
    {
      "id": "list-critical",
      "prompt": "acme-fintech/checkout-api에서 열려 있는 critical 코드 스캐닝 경고 목록 조회",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts?state=open&severity=critical",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts\\?state=open&severity=critical$"
      ],
      "output": "[{\"number\":42,\"rule\":{\"id\":\"js/sql-injection\",\"security_severity_level\":\"critical\"},\"most_recent_instance\":{\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19}}}]",
      "diagnostics": [
        {
          "match": "state=open",
          "why": "/repos/acme-fintech/checkout-api/code-scanning/alerts에 state=open과 severity=critical 쿼리 매개변수를 모두 포함하십시오."
        }
      ]
    },
    {
      "id": "get-instances",
      "prompt": "코드 스캐닝 경고 #42의 모든 브랜치 인스턴스 목록 조회",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances$"
      ],
      "output": "[{\"ref\":\"refs/heads/main\",\"state\":\"open\",\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19,\"end_line\":19}}]",
      "diagnostics": [
        {
          "match": "alerts/42",
          "why": "영향을 받는 모든 ref와 경로를 확인하려면 경고 42의 /instances 하위 리소스를 쿼리하십시오."
        }
      ]
    },
    {
      "id": "dismiss-alert",
      "prompt": "PATCH를 통해 state=dismissed, dismissed_reason='used in tests' 및 dismissed_comment와 함께 경고 #42 해제",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api -X PATCH /repos/acme-fintech/checkout-api/code-scanning/alerts/42 -f state=dismissed -f dismissed_reason='used in tests' -f dismissed_comment='Mock fixture only, excluded from build'",
      "accept": [
        "^gh\\s+api\\s+(-X|--method)\\s+PATCH\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42\\b.*state=dismissed.*dismissed_reason=[\"']?used in tests[\"']?.*dismissed_comment="
      ],
      "output": "{\"number\":42,\"state\":\"dismissed\",\"dismissed_reason\":\"used in tests\",\"dismissed_comment\":\"Mock fixture only, excluded from build\"}",
      "diagnostics": [
        {
          "match": "PATCH",
          "why": "-f state=dismissed, -f dismissed_reason='used in tests' 및 -f dismissed_comment='...'를 포함하십시오."
        }
      ]
    }
  ]
}
```

## 지속 가능한 분류 워크플로 및 SLA 버킷 설계

대규모 경고 백로그는 일회성 정리 스프린트만으로는 거의 줄어들지 않습니다. 보안 운영 팀은 (Pull Request에서 새로운 회귀를 차단하는) **보호 규칙 집합(protection rulesets)**을 악용 가능성 및 노출 수준에 연결된 **계층화된 수정 SLA(tiered remediation SLAs)**와 결합합니다. 실용적인 운영 주기는 경고를 세 가지 대기열로 그룹화합니다.

1. **즉각적인 격리 (24~72시간)**: Secret Protection이 탐지한 유효한 프로덕션 시크릿 노출, 높은 EPSS 점수를 가진 인터넷 노출 서비스의 Critical Dependabot 경고, 그리고 외부에서 도달 가능한 엔드포인트의 Critical CodeQL 결과.
2. **예약된 캠페인 대기열 (7~30일)**: 여러 서비스에 걸쳐 반복되는 High 심각도 코드 스캐닝 패턴으로, 각 소유 팀이 명확한 마감일, 수정 지침 및 Copilot Autofix Pull Request 제안을 받을 수 있도록 1,000개 경고 캠페인 상한 아래의 표적화된 **보안 캠페인**으로 그룹화됩니다.
3. **정책 기반 위생 관리 (분기별)**: 저위험 유지 관리성 경고, Dependabot 자동 분류 규칙이 적용되는 검증된 개발 전용 종속성, 그리고 관리 티켓을 참조하는 감사 코멘트와 함께 구조화된 `dismissed_reason` 값(`used in tests`, `false positive` 또는 `won't fix`)으로 닫힌 문서화된 테스트 픽스처.

매월 Security Overview에서 해제율을 검토하십시오. 한 팀 내부에서 `won't fix` 또는 `false positive` 종료가 급증하는 것은 진정한 위험 감소가 아니라 조정이 필요한 노이즈 많은 쿼리 스위트 또는 개발자 지침 부족을 나타내는 경우가 많습니다.

:::predict 확인 전 예측: 보안 팀이 Security Overview에서 60개 리포지토리에 걸쳐 열려 있는 High 심각도 XSS 경고 1,450개를 선택하고 **Create security campaign**을 클릭합니다. GitHub이 1,450개의 경고를 모두 포함하는 하나의 캠페인을 생성합니까?
**아니요.** 단일 보안 캠페인에는 최대 **1,000개 경고**만 포함할 수 있습니다. 조직당 **10개 활성 캠페인** 제한 내에서 유지하면서 두 개의 별도 캠페인으로 분할하도록 필터(예: 조직 팀, 리포지토리 그룹 또는 `autofix:supported` 기준)를 좁혀야 합니다.
:::

2,400개 경고의 엔터프라이즈 백로그로 돌아가면, 보안 팀은 `main`에서 새로운 **High or higher** 보안 경고를 차단하는 코드 스캐닝 보호 규칙 집합을 활성화하고, 검증된 개발 전용 경고에 대해 Dependabot 자동 분류 규칙을 구성하며, `used in tests`를 통해 테스트 픽스처 제외를 문서화하고, Copilot Autofix와 결합된 범위 지정 **보안 캠페인**(각 1,000개 경고 미만)을 시작하여 380개의 Critical 및 High 결과를 소진합니다.
