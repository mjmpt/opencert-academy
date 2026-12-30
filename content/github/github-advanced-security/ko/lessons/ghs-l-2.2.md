---
id: ghs-l-2.2
exam: github-advanced-security
lang: ko
title: "Push protection과 유효성 검사로 시크릿 노출 방지하기"
summary: "push protection을 사용하여 하드코딩된 자격 증명이 원격 리포지토리에 도달하기 전에 차단하고, CLI 및 웹 편집 전반에서 차단을 트리거하는 조건을 이해하며, 파트너 유효성 검사로 활성 유출의 우선순위를 지정합니다."
---

:::brief 릴리스 브랜치의 오후 푸시 거부
오후 3시 10분, 한 백엔드 엔지니어가 `git push origin feature/webhook-sync`를 실행하자 GitHub가 `GH013: Repository rule violations found` 오류와 `config/webhooks.json`에서 탐지된 시크릿을 가리키는 URL을 출력하며 푸시를 거부했습니다. 엔지니어는 더 빨리 배포하기 위해 우회 링크를 클릭하려 하고, 보안 리드는 같은 리포지토리에 있는 두 개의 오래된 시크릿 경고가 각각 `active`와 `inactive`로 표시되어 있음을 확인합니다. push protection이 정확히 언제 차단하고, 우회가 언제 경고를 생성하며, 유효성 검사가 무엇을 증명하는지 이해하면 자격 증명이 Git 기록에 들어가지 않도록 지킬 수 있습니다.
:::

## Push protection이 반영 전에 유출을 막는 방식

**Push protection**은 시크릿 탐지를 병합 후 경고에서 수신 전(pre-receive) 예방으로 앞당깁니다. 리포지토리에서 활성화되거나(또는 퍼블릭 리포지토리 푸시에 대해 사용자 수준에서 활성화됨) GitHub는 브랜치 또는 태그 참조를 업데이트하기 전에 들어오는 모든 푸시 개체를 검사합니다. 커밋에 지원되는 시크릿이 포함되어 있으면 GitHub는 푸시를 중단하고 다음을 출력합니다.

- **시크릿 유형**(예: GitHub personal access token, AWS access key 또는 Stripe key).
- 푸시 페이로드 내부의 정확한 **커밋 SHA**, **파일 경로** 및 **줄 번호**.
- 시크릿을 제거하고 커밋을 수정(amend)하거나 리베이스(rebase)하는 방법을 설명하는 수정 지침과 고유한 **우회 URL**(리포지토리 우회 규칙 또는 위임된 우회에 의해 제어됨).

Push protection은 세 가지 진입점 전반에서 커밋을 평가합니다.

1. HTTPS 또는 SSH를 통한 **Git CLI / IDE 푸시**(`git push`).
2. **GitHub 웹 인터페이스 편집**, 파일 생성 및 파일 업로드.
3. 행위자가 명시적인 위임된 우회 면제를 보유하지 않는 한 **API 기반 커밋** 및 자동화 도구 푸시.

거부된 커밋은 원격 참조를 업데이트하지 않으므로, 개발자가 로컬에서 토큰을 제거하고 다시 푸시할 때 secret scanning 경고가 생성되지 않습니다. 푸시하기 전에 단일 커밋에서 토큰을 제거하거나 `HEAD`를 수정(`--amend`)하면 키 교체 오버헤드를 완전히 없앨 수 있습니다.

## Push protection이 차단할 수 있는 패턴

모든 시크릿 패턴이 기본적으로 push protection에서 실행되는 것은 아닙니다. 푸시 차단은 개발자를 즉시 중단시키므로, GitHub는 정밀도가 높고 오탐률이 낮은 패턴이나 차단 대상으로 명시적으로 옵트인된 패턴으로 push protection을 제한합니다.

| 제어 항목 | 시점 | 평가되는 시크릿 유형 | 시크릿 일치 시 동작 |
|---|---|---|---|
| **Push protection (파트너 패턴)** | 수신 전 (푸시 완료 전) | GitHub 파트너 프로그램에서 지원하는 파트너 토큰 | 푸시를 차단함; 사용자는 시크릿을 제거하거나 우회를 요청/실행해야 함 |
| **Push protection (일반 패턴)** | 수신 전 (일반 스캐닝 및 push protection 활성화 시) | 구조화된 비공급자 시크릿(프라이빗 키, DB 연결 문자열) | 리포지토리/조직 구성에서 활성화된 경우 푸시를 차단함 |
| **Push protection (사용자 지정 패턴)** | 수신 전 (사용자 지정 패턴별로 명시적으로 활성화된 경우에만) | 조직/리포지토리/엔터프라이즈 정규식 패턴 | 기본적으로 경고만 생성; 작성자가 패턴을 push protection으로 승격하면 푸시 차단 |
| **과거 기록 secret scanning** | 비동기 (푸시 후 / 재스캔) | 활성화된 모든 파트너, 일반, AI 및 사용자 지정 패턴 | Security 탭에 미해결 경고 생성; 푸시를 되돌리지 않음 |
| **유효성 검사(Validity checks)** | 온디맨드 또는 자동 파트너 검사 | 지원되는 파트너 토큰(예: GitHub, AWS, Azure, Slack, Google) | 파트너 API를 쿼리하여 `active`, `inactive` 또는 `unknown` 상태 보고 |

:::exam-lens 다중 커밋 푸시에서 HEAD가 아닌 커밋의 처리
개발자가 커밋 `A`에서 Stripe 시크릿 키를 커밋했다가 실수를 알아차리고 커밋 `B`에서 키를 삭제한 다음 `git push`를 실행하여 `A`와 `B`를 함께 보낸다고 가정해 봅시다. Push protection은 `B`의 최종 트리뿐만 아니라 **푸시 내의 모든 커밋**을 스캔합니다. 커밋 `A`가 리포지토리의 Git 기록에 들어가게 되므로 GitHub는 전체 푸시를 차단합니다. 개발자는 푸시하기 전에 스쿼시하거나 대화형 리베이스(`git rebase -i`)를 수행해 커밋 `A`에서 시크릿을 제거해야 합니다.
:::

## 더 빠른 트리아지를 위한 유효성 검사 이해

과거 기록 secret scanning에서 수십 개의 경고가 발견되면 팀은 살아 있는 프로덕션 자격 증명과 3년 전에 교체된 키를 구분하는 데 어려움을 겪습니다. **유효성 검사(Validity checks)**는 개발자가 프로덕션 스크립트에서 자격 증명을 수동으로 테스트하지 않고도 탐지된 파트너 자격 증명이 발급 공급자의 검증 엔드포인트에서 여전히 유효한지 확인하여 이 우선순위 문제를 해결합니다.

GitHub는 지원되는 시크릿 경고에 대해 세 가지 유효성 상태를 보고합니다.

- **`active`**: 공급자가 해당 자격 증명이 현재 유효하고 사용 가능함을 확인했습니다. `active` 경고는 키 해지와 액세스 로그 검사가 필요한 즉각적인 P0/P1 인시던트로 취급하세요.
- **`inactive`**: 공급자가 해당 자격 증명이 해지, 만료 또는 비활성화되었음을 확인했습니다. 여전히 문서를 남기고 경고를 닫아야 하지만(동일한 패턴을 공유하는 교체 키가 없음을 확인한 후 보통 `revoked`로 처리), 비활성 키는 실제 악용 위험을 제기하지 않습니다.
- **`unknown`**: 파트너가 아직 유효성 검사에 참여하지 않았거나, 패턴이 검증 엔드포인트가 없는 일반/사용자 지정 패턴이거나, 일시적인 공급자 오류가 발생하여 GitHub가 유효성을 확인할 수 없었습니다.

관리자는 리포지토리 또는 조직 수준에서 **자동 유효성 검사(automatic validity checks)**를 활성화하여(탐지 시 GitHub가 지원 토큰을 자동 확인하도록 함) 클라우드 공급자에서 시크릿을 교체한 후 **Check validity**를 클릭(또는 REST API 호출)하여 온디맨드 재검사를 실행할 수도 있습니다.

:::warning `unknown`을 안전하다고 믿거나 push protection을 가볍게 우회하는 행위
`unknown` 유효성 상태는 시크릿이 무해하다는 뜻이 결코 아닙니다. 사용자 지정 내부 토큰과 일반 데이터베이스 비밀번호는 GitHub에 검증할 외부 엔드포인트가 없으므로 항상 `unknown`으로 표시됩니다. 마찬가지로 개발자가 **"It's used in tests"** 또는 **"I'll fix it later"**를 사용해 push protection을 우회하면 GitHub는 푸시를 통과시키는 **동시에 즉시 경고를 생성**하여(또는 Security Overview와 감사 로그에 우회 이벤트를 기록하여) 보안 팀이 가시성을 유지할 수 있게 합니다.
:::

## 차단된 푸시를 깔끔하게 수정하고 CLI로 유효성 확인하기

push protection이 로컬 푸시를 차단할 때 2분을 아끼려고 우회를 사용해서는 안 됩니다. 대신 문제가 된 커밋에서 자격 증명을 제거하고 값을 환경 변수나 GitHub Actions 시크릿으로 옮긴 다음 다시 푸시하세요. 아래 터미널 시퀀스는 실제 `GH013` 차단, 푸시되지 않은 커밋의 기록 정리, `gh api`를 통한 경고 유효성 조회를 보여줍니다.

```text
remote: error: GH013: Repository rule violations found for refs/heads/feature/webhook-sync.
remote: Review all findings at https://github.com/octo-fintech/billing/security/secret-scanning/unblock-secret/...
remote:
remote:       [GitHub Personal Access Token]
remote:        locations:
remote:          - commit: 9f4c21a8e7b1d302...
remote:            path: config/webhooks.json:14
```

시크릿이 GitHub에 도달하기 전에 로컬에서 수정하려면 다음과 같이 합니다.

```bash
# 1. Remove the secret from config/webhooks.json (use env var reference instead)
# 2. If the secret was in the latest unpushed commit, amend it; if earlier, rebase interactively
git add config/webhooks.json
git commit --amend --no-edit
git push origin feature/webhook-sync

# 3. After enabling validity checks, list all open alerts that are confirmed active
gh api "repos/octo-fintech/billing/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, type: .secret_type_display_name, validity: .validity, created: .created_at}'

# 4. Trigger an on-demand validity check via API after rotating a specific alert's token
gh api --method POST repos/octo-fintech/billing/secret-scanning/alerts/18/check-validity
```

`git commit --amend`는 시크릿이 가장 최근의 푸시되지 않은 커밋에 있을 때만 작동한다는 점에 유의하세요. 시크릿이 푸시되지 않은 3개의 커밋 중 2개 전 커밋에 나타난 경우, `git rebase -i origin/main`을 사용하면 해당 특정 커밋을 `edit`하여 시크릿을 제거하고 나머지 커밋을 깔끔하게 재생할 수 있습니다.

:::predict 확인 전에 예측해 보기: push protection이 `tests/mock_auth.py`에 시크릿이 포함된 푸시를 차단했습니다. 개발자가 우회 URL을 클릭하고 **It's used in tests**를 선택했습니다. GitHub는 secret scanning 경고를 생성합니까, 아니면 억제합니까?
GitHub는 **secret scanning 경고를 생성**하고(우회 사유 및 리포지토리 설정에 따라 닫힘/해결됨 또는 추적 상태로 기록), **감사 로그**와 Security Overview 우회 지표에 우회를 기록합니다. **"I'll fix it later"**를 선택하면 보안 검토자가 수정을 추적할 수 있도록 즉시 **open** 상태의 secret scanning 경고가 열립니다. 푸시하기 전에 시크릿을 제거하는 경우에만 Git 기록에 시크릿 레코드가 남지 않습니다.
:::

## 오후 푸시 인시던트 마무리

`feature/webhook-sync` 브랜치로 돌아가면, 백엔드 엔지니어는 실제 웹훅 토큰에 대해 우회 링크를 클릭해서는 **안 됩니다**.

- **로컬에서 수정(amend) 또는 리베이스**: `config/webhooks.json`에서 토큰을 제거하고 런타임 환경 변수로 바꾼 뒤, 커밋 `9f4c21a8e7b1d302`를 수정하여 깔끔하게 푸시합니다. 자격 증명이 GitHub에 전혀 들어가지 않으므로 교체가 필요하지 않습니다.
- **유효성 기준으로 기존 두 경고 트리아지**: 리포지토리의 오래된 경고에 대해 온디맨드 또는 자동 유효성 검사를 실행합니다. `active` 자격 증명은 즉시 공급자 측에서 해지하고, `inactive` 경고는 이미 비활성화되었는지 확인한 뒤 정확한 종료 사유로 두 경고를 모두 해결합니다.
