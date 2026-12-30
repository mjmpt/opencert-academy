---
id: ghs-l-1.2
exam: github-advanced-security
lang: ko
title: "보안 SDLC 적용과 예방 우선 전략 대 게이트 기반 전략 비교"
summary: "예방 우선 푸시/PR 차단과 병합 후 탐지 및 게이트 기반 워크플로 간의 균형을 맞춰 코딩, 풀 리퀘스트 및 병합 전반에 시프트 레프트(shift-left) 제어를 설계합니다."
---

:::brief 인시던트 후 엔지니어링 회고
분기별 릴리스 중 한 개발자가 피처 브랜치에 스테이징 데이터베이스 비밀번호를 실수로 커밋하고 후속 커밋에서 이를 제거한 뒤 풀 리퀘스트를 병합했습니다. 팀이 병합 후 secret scanning 경고를 주 1회만 검토했기 때문에, 해당 자격 증명은 인시던트 대응자가 발견하기 전까지 5일 동안 Git 기록 내부에 남아 있었습니다. 한편 다른 팀은 모든 낮은 심각도의 코드 린트 경고에 엄격한 차단 검사를 구성하여 긴급 핫픽스를 지연시키고 엔지니어들이 관리자 재정의를 요청하게 만들었습니다.
:::

## SDLC에 보안 제어 매핑하기

**보안 소프트웨어 개발 수명 주기(SDLC)**는 프로덕션 배포 직전에 수동 감사로 보안을 처리하는 대신 모든 개발자 단계에 검증을 내장합니다. GitHub에서 각 단계는 서로 다른 피드백 지연 시간과 수정 비용을 갖는 고유한 메커니즘에 매핑됩니다.

1. **작성 및 로컬 커밋**: 개발자는 `.gitignore`, pre-commit 훅, IDE 검사를 구성하고 소스 파일, 테스트 또는 워크플로 정의에 토큰을 넣지 않도록 합니다. 로컬 훅은 실수를 조기에 포착하는 데 도움이 되지만 `--no-verify`로 건너뛸 수 있으므로 조직은 클라이언트 측 검사에만 의존할 수 없습니다.
2. **원격 저장소로 푸시 (`git push`)**: **Push protection**은 GitHub에서 참조를 업데이트하기 전에 서버 측에서 커밋을 평가합니다. 여기서 시크릿을 차단하면 자격 증명이 원격 Git 기록에 아예 들어가지 않으므로 노출된 키를 교체하거나 `git filter-repo`로 커밋 기록을 다시 작성할 필요가 없습니다.
3. **풀 리퀘스트 및 병합 (`pull_request`)**: **CodeQL 풀 리퀘스트 스캔**, **Dependency Review Action** 검사 및 **브랜치 규칙 세트(branch rulesets)**는 코드가 `main`에 반영되기 전에 브랜치가 도입한 변경 사항만 검사합니다. 풀 리퀘스트가 심각도 `Critical` 라이브러리나 `High` SQL 인젝션을 추가할 때 병합을 차단하면 `main`을 깨끗하게 유지할 수 있습니다.
4. **병합 후 및 지속적 모니터링**: 예약된 **CodeQL** 실행, 과거 기록 **secret scanning**, **Dependabot alerts**는 병합 당시에는 안전했던 코드에서 새로 공개된 CVE와 새로 추가된 시크릿 패턴을 포착합니다.

보안을 왼쪽으로 이동(shift-left)하면 엔지니어링 노력과 인시던트 영향 범위(blast radius)가 모두 줄어듭니다. `git push`가 성공하기 전에 시크릿을 제거하는 데는 30초가 걸리지만, 유출된 프로덕션 키를 해지하고 클라우드 로그를 감사하며 개발자 복제본 전반에서 Git 기록을 제거하고 열린 인시던트 티켓을 닫는 데는 몇 시간이 걸릴 수 있습니다.

## 예방 우선 전략 대 게이트 기반 전략

보안 아키텍트는 **예방 우선(prevention-first)** 제어(위험한 변경 사항이 브랜치나 리포지토리에 들어가기 전에 중지)와 **게이트 기반 / 탐지(gate-based / detection)** 워크플로(커밋이나 빌드는 진행하되 검토를 위해 결과를 표시하거나 릴리스 게이트에서만 차단) 중에서 선택합니다. 어느 모델도 모든 코드베이스에 무조건 맞지는 않습니다. 보정되지 않은 노이즈 많은 규칙에 강력한 병합 차단을 적용하면 개발자의 신뢰가 무너지고, 수동적인 경고에만 의존하면 프로덕션 브랜치가 노출된 상태로 남습니다.

| 전략 차원 | 예방 우선 제어 | 게이트 기반 및 탐지 제어 |
|---|---|---|
| **주요 메커니즘** | Push protection, PR Dependency Review 강제 실패, CodeQL PR 검사를 요구하는 브랜치 규칙 세트 | 병합 후 시크릿 경고, 예약된 CodeQL 스캔, Dependabot alerts, 수동 보안 검토 게이트 |
| **실행 시점** | 커밋 반영 전 (`git push`) 또는 PR 병합 전 | 코드가 브랜치에 들어간 후 또는 예약/릴리스 체크포인트 |
| **수정 비용** | 매우 낮음 (시크릿이 원격 기록에 들어가지 않음; 문제 패키지가 병합되지 않음) | 보통에서 높음 (키 교체, 기록 정리 또는 핫픽스 PR 필요) |
| **오탐(False-positive) 영향** | 보정되지 않으면 마찰이 큼 (개발자 워크플로를 즉시 차단) | 즉각적 마찰은 낮으나 미검토 시 경고 백로그가 증가함 |
| **가장 적합한 대상** | 높은 신뢰도 규칙: 파트너 시크릿 토큰, 치명적 CVE, 금지 라이선스, 고정밀 CodeQL 쿼리 | 탐색적 규칙 팩, 레거시 기술 부채 정리, 기존 종속성에서 새로 공개된 CVE |

:::exam-lens 위험에 맞는 적절한 제어 선택하기
GH-500에서는 **신뢰도(confidence)**와 **영향 범위(blast radius)**에 관한 신호를 찾으세요. 하드코딩된 파트너 API 키가 Git 기록에 들어가는 것처럼 신뢰도가 높고 되돌릴 수 없는 결과를 낳는 검사는 push protection을 통한 **예방 우선** 차단이 필요합니다. 광범위한 레거시 기술 부채나 노이즈가 많은 정보성 규칙은 팀이 보안 캠페인을 통해 기존 경고를 소진하는 동안 먼저 **탐지/권고(detection/advisory)** 모드로 실행(또는 새 PR diff에만 범위 지정)해야 합니다.
:::

## 레거시 부채를 막지 않고 풀 리퀘스트 게이트 적용하기

10년 된 모놀리스에 GitHub Code Security를 도입하는 팀은 리포지토리에 이미 400개의 기존 CodeQL 경고나 30개의 오래된 패키지가 있기 때문에 필수 상태 검사를 활성화하는 것을 망설이는 경우가 많습니다. GitHub는 건드리지 않은 줄의 기존 문제로 PR을 실패시키는 대신 **풀 리퀘스트 diff**를 평가하여 이 긴장을 해소합니다.

- **풀 리퀘스트의 CodeQL**: 기본적으로 CodeQL 풀 리퀘스트 분석은 관련 없는 버그를 수정하는 개발자를 차단하는 대신, **풀 리퀘스트에서 새로 도입된 경고**(및 `Critical and High` 또는 `All`처럼 리포지토리 CodeQL 설정에 구성된 심각도 임계값을 충족하는 경고)를 기준으로 보고하고 상태 검사를 실패 처리합니다.
- **Dependency Review Action**: `package-lock.json`, `pom.xml`, `go.sum` 또는 기타 매니페스트에서 기준 브랜치와 헤드 브랜치 간의 차분(delta)을 검사합니다. diff가 허용되지 않는 취약점이나 라이선스를 포함한 종속성을 **추가하거나 업그레이드**할 때만 풀 리퀘스트가 실패합니다.
- **리포지토리 규칙 세트(Repository rulesets)**: 레거시 브랜치 보호 규칙을 조합 가능한 조직 또는 리포지토리 **규칙 세트**로 대체하여 `main` 또는 `release/*` 같은 보호된 브랜치에 병합하기 전에 특정 상태 검사(`CodeQL` 또는 `Dependency Review` 등)와 코드 스캐닝 경고 임계값을 요구합니다.

아래는 실패 범위를 high/critical 위험으로 제한하면서 `pull_request`에서 병합 전 보안 게이트를 적용하는 실용적인 GitHub Actions 워크플로 패턴입니다.

```yaml
name: PR Security Gates
on:
  pull_request:
    branches: [ main ]

permissions:
  contents: read
  pull-requests: write
  security-events: read

jobs:
  dependency-gate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      - name: Check added dependencies and licenses
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
```

:::warning 거버넌스 없는 push protection 우회
쓰기 권한이 있는 모든 개발자가 감독 없이 **우회(bypass)**를 클릭할 수 있다면 push protection을 활성화하는 것만으로는 시크릿 유출 제로를 보장할 수 없습니다. 일상적인 푸시는 빠르게 유지하면서도 예외 처리는 지정된 보안 검토자나 팀의 승인을 거치도록 예방 우선 push protection과 **위임된 우회(delegated bypass)**를 함께 구성하세요.
:::

## 팀 전반의 마찰과 적용 범위 균형 맞추기

조직 전반에 보안 SDLC 관행을 배포할 때는 **Security Overview**에서 **예방적 차단**과 **경고 해결 속도**를 함께 측정하세요.

- **활성화 적용 범위**: 인터넷에 노출된 서비스와 규제 데이터를 보유한 리포지토리를 우선으로 하여, 어떤 리포지토리에 push protection, Dependabot security updates 및 CodeQL이 활성화되어 있는지 추적합니다.
- **우회율과 오탐**: Security Overview의 secret scanning 지표에서 개발자가 push protection을 얼마나 자주 우회하는지, 그리고 그 사유(`false_positive`, `used_in_tests` 또는 `will_fix_later`)를 모니터링합니다. 사용자 지정 패턴에서 `false_positive` 우회가 급증하면 차단 모드로 유지하기 전에 해당 패턴에 더 엄격한 컨텍스트 규칙이 필요하다는 신호입니다.
- **평균 해결 시간(MTTR)**: 팀이 새로 도입된 경고와 과거 백로그 경고를 얼마나 빨리 닫는지 비교합니다. PR 검사가 새 결함을 깔끔하게 차단하는 동시에 보안 캠페인이 스프린트당 상위 20개 레거시 경고를 대상으로 삼으면 속도와 보안 태세가 함께 향상됩니다.

:::predict 확인 전에 예측해 보기: 한 팀이 `pull_request`에서 `fail-on-severity: high`로 `actions/dependency-review-action@v4`를 활성화했고, 개발자가 `package-lock.json`에 이미 15개의 high 심각도 Dependabot 경고가 있는 리포지토리에서 `README.md`를 수정하는 PR을 엽니다. Dependency Review 작업이 해당 PR을 실패 처리할까요?
아니요. Dependency Review는 대상 브랜치 대비 풀 리퀘스트가 도입한 **종속성 변경 사항(delta)**만 평가합니다. `README.md`는 취약한 매니페스트나 잠금 파일 변경을 도입하지 않으므로 PR 검사가 통과하여 기존 백로그 부채와 무관한 기능 작업이 분리됩니다.
:::

## 의사 결정 실습: 워크로드별 SDLC 제어 선택

아래 의사 결정 트리를 사용하여 다양한 엔지니어링 시나리오에서 예방 우선 차단과 게이트 기반 탐지 사이의 적절한 균형을 선택해 보세요.

```oca-lab
{
  "id": "ghs-l-1-2-sdlc-strategy",
  "type": "branch",
  "title": "엔지니어링 팀을 위한 SDLC 전략 선택기",
  "prompt": "각 리포지토리 시나리오를 평가하고 무관한 엔지니어링 작업을 중단시키지 않으면서 실제 유출을 방지하는 GitHub 제어 전략을 선택하세요.",
  "trademark": "GitHub 문서를 기반으로 한 예시 보안 워크플로 시나리오입니다. GitHub는 GitHub, Inc.의 상표이며 OpenCert Academy는 GitHub와 제휴하거나 보증받지 않았습니다.",
  "start": "payments-repo",
  "nodes": {
    "payments-repo": {
      "prompt": "시나리오 1: 결제 마이크로서비스에서 스테이징 토큰이 피처 브랜치에 푸시되었다가 두 번째 커밋에서 제거되었습니다. 자격 증명이 원격 Git 기록에 들어가는 것 자체를 막는 제어는 무엇입니까?",
      "choices": [
        {
          "label": "리포지토리에서 push protection과 함께 GitHub Secret Protection을 활성화합니다.",
          "verdict": "best",
          "outcome": "예방 우선 시크릿 차단 적용됨",
          "explain": "Push protection은 원격 참조가 업데이트되기 전에 서버 측에서 푸시를 검사하여 파트너 및 일반 시크릿이 Git 기록에 들어가기 전에 중지시킵니다.",
          "next": "legacy-monolith"
        },
        {
          "label": "병합 후 secret scanning 경고에 대한 주간 Security Overview 검토를 예약합니다.",
          "verdict": "avoid",
          "outcome": "병합 후 노출이 남아 있음",
          "explain": "병합 후 경고는 커밋이 이미 Git 기록에 저장된 뒤에야 유출된 시크릿을 탐지하므로 자격 증명 교체와 기록 정리가 필요합니다."
        }
      ]
    },
    "legacy-monolith": {
      "prompt": "시나리오 2: 레거시 Java 모놀리스에 기존 CodeQL 경고 250개와 미해결 Dependabot 경고 18개가 있습니다. 리더십은 오늘 모든 버그 수정을 중단시키지 않으면서 풀 리퀘스트의 새로운 high 심각도 결함을 차단하려 합니다. 무엇을 구성해야 합니까?",
      "choices": [
        {
          "label": "기존 부채는 보안 캠페인으로 정리하면서 풀 리퀘스트에서 CodeQL PR 분석(새 high/critical 경고만 차단)과 Dependency Review Action을 필수로 지정합니다.",
          "verdict": "best",
          "outcome": "차분 범위 PR 게이트와 캠페인 수정 결합",
          "explain": "PR 검사는 PR diff가 도입한 변경 사항을 평가하여 무관한 수정을 차단하지 않고 회귀를 방지하며, 보안 캠페인은 기존 경고를 소진합니다."
        },
        {
          "label": "기본 브랜치에 미해결 Dependabot 또는 CodeQL 경고가 하나라도 있으면 리포지토리의 모든 풀 리퀘스트를 차단합니다.",
          "verdict": "avoid",
          "outcome": "무관한 백로그로 인해 개발이 중단됨",
          "explain": "기존 기본 브랜치 부채 때문에 모든 PR을 차단하면 긴급 패치가 지연되고 팀이 검사를 비활성화하게 됩니다."
        }
      ]
    }
  }
}
```

## 회고에서 얻은 교훈 적용

분기별 릴리스 인시던트로 돌아가면, 두 가지 구체적인 변경으로 두 가지 실패 모드를 모두 제거할 수 있습니다.

- **입구에서 시크릿 차단**: 며칠 뒤 병합 후 경고 검토를 기다리는 대신 **push protection**을 활성화하여 스테이징 데이터베이스 비밀번호나 API 키가 개발자의 워크스테이션을 떠나 첫 커밋으로 기록되기 전에 거부되도록 합니다.
- **PR 게이트 범위를 diff와 고신호 심각도로 제한**: 리포지토리 규칙 세트를 통해 `high` 또는 `critical` 심각도에서 CodeQL PR 검사와 `actions/dependency-review-action`을 필수로 지정하고, 낮은 심각도의 정보성 결과와 과거 부채는 예약 스캔과 보안 캠페인으로 관리합니다.
