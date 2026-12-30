---
id: ghs-l-2.4
exam: github-advanced-security
lang: ko
title: "위임된 우회 정책, 경고 수신자 및 경로 제외"
summary: "push protection을 위한 역할 기반 및 위임된 우회 정책을 구성하고, 추가 보안 수신자에게 경고를 라우팅하며, .github/secret_scanning.yml로 노이즈가 많은 테스트 디렉터리를 억제합니다."
---

:::brief 규정 준수 감사 및 노이즈가 많은 CI 모노레포 티켓
같은 날 오후 두 팀이 플랫폼 보안 데스크를 찾았습니다. 규정 준수팀은 `core-banking` 리포지토리의 일반 개발자가 동료 보안 승인 없이 push protection을 우회하지 못하도록 막되 야간 데이터 마이그레이션 봇은 중단되지 않기를 요구합니다. 한편 별도의 `e2e-suite` 모노레포에 있는 QA 팀은 통합 테스트 사양이 `fixtures/mock-keys/` 내부에 합성 모의 토큰을 커밋할 때마다 시크릿 경고 홍수에 시달리고 있습니다. 두 팀 모두 Secret Protection을 끄지 않고 정밀한 제어를 원합니다.
:::

## 위임된 우회로 push protection 거버넌스하기

기본적으로 push protection은 쓰기 액세스 권한이 있는 모든 협력자가 차단 해제 URL을 클릭하고 사유를 선택해 차단을 우회하도록 허용합니다. 규제를 받는 조직에서는 한 사람이 시크릿을 도입하고 동시에 가드를 면제할 수 있으므로 자체 우회가 규정 준수 격차를 남깁니다.

**Push protection용 위임된 우회(Delegated bypass)**(GitHub Secret Protection이 활성화된 GitHub Team 또는 Enterprise의 조직 소유 리포지토리에서 사용 가능)는 셀프 서비스 재정의를 승인 워크플로로 대체합니다.

- **직접 우회 목록(Direct bypass list)**: 요청을 승인하고 차단을 직접 우회할 수 있는 권한을 보유할 대상을 지정합니다. **조직 소유자(Organization owners)**와 **보안 관리자(security managers)**는 항상 우회 그룹에 속하며, 우회 목록에 추가한 모든 팀, 기본 역할 또는 사용자 지정 역할(및 `"Review and manage secret scanning bypass requests"`를 보유한 사용자 지정 역할이 할당된 사용자)도 포함됩니다.
- **그 외 모든 사용자를 위한 검토 주기**: 우회 목록에 없는 기여자가 `GH013` 차단을 받으면 정당화 사유(`false_positive`, `used_in_tests` 또는 `will_fix_later` 및 메모)와 함께 우회 요청을 제출할 수 있습니다. 지정된 검토자는 리포지토리의 Security 설정이나 경고 검토 대기열에서 요청을 검사하고 승인하거나 거부합니다. 해결되지 않은 우회 요청은 **7일 후 만료**되며, 푸시에 여전히 예외가 필요하면 새 요청이 필요합니다.
- **신뢰할 수 있는 자동화에 대한 면제(Exemptions)**: 리포지토리 미러 봇, 마이그레이션 파이프라인 또는 릴리스 자동화 계정처럼 빈도가 높은 비인간 행위자는 **면제 목록(exemption list)**에 추가하여 자동화 실행을 차단하는 대신 해당 커밋이 push protection을 완전히 건너뛰도록 할 수 있습니다.

| 우회 제어 모델 | 즉시 우회할 수 있는 대상 | 비권한 기여자의 진행 방식 | 가장 적합한 사용 사례 |
|---|---|---|---|
| **표준 push protection (위임 없음)** | `Write` 액세스 권한이 있는 모든 사용자 | 우회 링크를 클릭하고 즉시 사유 선택 | 기준 오탐 지표를 수집하는 초기 도입 단계 |
| **위임된 우회 (우회 목록 + 검토)** | 조직 소유자, 보안 관리자, 목록에 있는 역할/팀 | 우회 요청 제출; 미승인 시 7일 후 만료 | 직무 분리가 필요한 프로덕션 및 규제 리포지토리 |
| **위임된 우회 면제** | 면제된 봇 또는 서비스 계정은 평가를 건너뜀 | 해당 없음 (지정된 비인간/자동화 행위자에만 적용) | 자동화 마이그레이션 도구나 검증된 서비스 계정 |

:::exam-lens 웹 편집에도 적용되는 위임된 우회
위임된 우회가 터미널에서의 `git push`에만 적용되는 것이 아니라는 점을 기억하세요. 이는 **GitHub 웹 인터페이스를 통해 생성, 편집 또는 업로드되는 파일**에도 정확히 동일한 검토 워크플로를 적용합니다. 또한 보류 중인 우회 요청의 **7일 만료** 기간과 **우회 목록(bypass list)**(승인/우회 가능) 대 **면제(exemptions)**(push protection 완전 건너뛰기) 간의 구분에 주의하세요.
:::

## 추가 경고 수신자에게 알림 라우팅

기본적으로 GitHub는 secret scanning이 경고를 발생시킬 때 리포지토리 관리자, 조직 소유자 및 보안 관리자에게 알립니다. 그러나 대규모 엔지니어링 조직에서는 플랫폼 리포지토리 관리자가 어떤 마이크로서비스 팀이 교체된 파트너 키를 소유하는지 모를 수 있으며, 전담 SOC 메일함 팀이 전체 Repository Admin 권한 없이도 즉각적인 알림을 받아야 할 수 있습니다.

Secret Protection은 리포지토리별로 **추가 경고 수신자(additional alert recipients)** 구성을 지원합니다(리포지토리 설정 **Advanced Security** -> **Secret Protection**에서 리포지토리당 최대 5명의 사용자 또는 팀 지정 가능).

- 팀이나 사용자를 경고 수신자로 추가하면 전체 Repository Admin으로 승격하지 않고도 해당 리포지토리의 시크릿 경고에 대한 알림과 가시성을 부여합니다.
- 수신자 팀이 리포지토리 브랜치 규칙이나 웹훅을 수정하지 않고 UI에서 경고 위치를 검사해야 할 때는 `View secret scanning alerts`를 부여하는 사용자 지정 리포지토리 역할과 경고 수신자를 결합하세요.

:::warning 경고 수신자와 우회 승인자를 혼동하지 마세요
**추가 경고 수신자**에 팀을 추가하면 경고가 열릴 때 알림을 받게 되지만, **위임된 우회 요청**을 승인할 권한이 자동으로 부여되지는 **않습니다**. 우회 승인을 위해서는 **우회 목록** 구성원 자격(또는 Organization Owner, Security Manager, 혹은 `"Review and manage secret scanning bypass requests"`를 가진 사용자 지정 역할)이 필요합니다.
:::

## `.github/secret_scanning.yml`로 폴더 및 파일 제외

리포지토리에 자동화 테스트만을 위해 사용되는 합성 키, 모의 페이로드 또는 타사 벤더 픽스처가 정당하게 포함되어 있는 경우, 반복되는 경고를 트리아지하면 보안 시간이 낭비됩니다. 전체 리포지토리에서 Secret Protection을 끄는 대신 **기본 브랜치**에 `.github/secret_scanning.yml` 파일을 추가하세요.

```yaml
# .github/secret_scanning.yml
paths-ignore:
  - "fixtures/mock-keys/**"
  - "docs/examples/*.md"
  - "tests/testdata/synthetic_*.json"
```

`.github/secret_scanning.yml`의 동작 방식을 이해하면 잘못된 구성을 방지할 수 있습니다.

1. **기본 브랜치 배치**: GitHub는 병합되지 않은 피처 브랜치가 아니라 리포지토리의 **기본 브랜치**(`main` 등)에서 `.github/secret_scanning.yml`을 읽습니다.
2. **자동 종료 상태**: 무시된 경로 내부에서 일치한 모든 시크릿은 열린 경고로 남는 대신 **자동으로 `ignored by configuration`으로 닫힙니다**.
3. **웹훅 억제**: `paths-ignore`에 의해 닫힌 경고는 `secret_scanning_alert` 또는 `secret_scanning_alert_location` 웹훅 이벤트를 트리거하지 **않으므로**, 다운스트림 SIEM 또는 Slack 경고 노이즈를 방지합니다.
4. **Push protection 정렬**: 기본 브랜치에 구성되면 `secret_scanning.yml`을 통해 제외된 디렉터리는 push protection 검사에서도 제외되므로, QA 엔지니어가 `GH013` 차단에 걸리지 않고 승인된 모의 픽스처를 커밋할 수 있습니다.
5. **과도한 와일드카드 금지**: `**/*.json`이나 `src/**` 같은 광범위한 패턴을 `paths-ignore` 안에 넣지 마세요. 지나치게 넓은 제외 규칙은 구성 파일과 함께 커밋된 실제 프로덕션 시크릿을 조용히 숨겨버립니다.

:::predict 확인 전에 예측해 보기: 개발자가 `feature/qa-tests` 브랜치에서 `tests/mocks/**`를 무시하는 `.github/secret_scanning.yml`을 추가함과 **동시에** 같은 PR에서 `tests/mocks/sample.env` 안에 모의 AWS 키를 추가하는 PR을 만듭니다. 해당 `git push` 동안 push protection이 모의 키를 무시할까요?
아니요. GitHub는 리포지토리의 **기본 브랜치**(`main`)에서 `.github/secret_scanning.yml`을 읽습니다. `.github/secret_scanning.yml`이 먼저 기본 브랜치에 병합될 때까지는 `feature/qa-tests`의 push protection이 여전히 `tests/mocks/sample.env`를 평가하고 푸시를 차단합니다. 모의 픽스처를 푸시하기 전에 `.github/secret_scanning.yml`을 기본 브랜치에 먼저 병합하세요.
:::

## GitHub CLI로 제외 규칙 및 우회 상태 확인

관리자는 리포지토리 전반에서 `.github/secret_scanning.yml` 존재 여부를 감사하고 닫힌 경고가 구성에 의해 닫혔는지 사람이 해제했는지 검사합니다.

```bash
# Verify .github/secret_scanning.yml exists on the default branch of e2e-suite
gh api repos/octo-qa/e2e-suite/contents/.github/secret_scanning.yml \
  --jq '{name: .name, path: .path, sha: .sha}'

# Inspect resolved secret scanning alerts and group by resolution reason
gh api --paginate "repos/octo-qa/e2e-suite/secret-scanning/alerts?state=resolved" \
  --jq 'group_by(.resolution) | map({resolution: .[0].resolution, count: length})'

# Review audit log entries for push protection bypass events in an organization
gh api "orgs/octo-banking/audit-log?phrase=action:secret_scanning_push_protection" \
  --jq '.[] | {actor: .actor, action: .action, repo: .repo, reason: .bypass_reason, created_at: .created_at}'
```

`secret_scanning_push_protection` 이벤트에 대한 조직 감사 로그를 확인하면 누가 우회를 승인했는지, 어떤 면제 서비스 계정이 검사를 건너뛰었는지, 그리고 `will_fix_later`를 과도하게 사용하는 팀이 있는지 파악할 수 있습니다.

## 오후 요청 두 건 모두 해결

두 팀 모두 시크릿 위생을 약화시키지 않으면서 좁고 감사 가능한 거버넌스를 확보할 수 있습니다.

- **`core-banking` 규정 준수 규칙**: push protection에서 **위임된 우회(Delegated bypass)**를 활성화하고, 우회 목록을 Security Managers와 AppSec 리드 팀으로 제한하며, 다른 모든 피처 개발자는 우회 요청(7일 만료)을 제출하도록 요구하고, 검증된 `nightly-migration-bot` 계정만 **면제(exemptions)** 목록에 추가합니다. 경고가 소유자에게 즉시 도달하도록 Core Banking 당직 팀을 **추가 경고 수신자**로 등록합니다.
- **`e2e-suite` 노이즈 픽스처**: 먼저 `main`에 `"fixtures/mock-keys/**"`에 대한 좁은 범위의 `paths-ignore` 항목을 담은 `.github/secret_scanning.yml`을 병합합니다. 해당 디렉터리 내부의 향후 모의 픽스처는 웹훅을 발생시키거나 QA 푸시를 차단하지 않고 `ignored by configuration`으로 조용히 닫히며, 리포지토리의 나머지 부분은 계속 보호됩니다.
