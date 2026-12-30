---
id: ghs-l-2.3
exam: github-advanced-security
lang: ko
title: "Secret Protection 경고 수명 주기, 수정 및 해제 워크플로"
summary: "자격 증명 해지부터 Git 기록 정리까지 종단 간 시크릿 인시던트 대응을 실행하고, 정확한 경고 해결 사유를 선택하며, Security campaigns로 백로그 종료를 추진합니다."
---

:::brief 월요일 오전 자격 증명 유출 에스컬레이션
한 보안 운영 엔지니어가 공유 분석 리포지토리에서 두 개의 미해결 secret scanning 경고를 발견했습니다. 경고 #41은 4개월 전 `main`에 커밋되어 3개의 릴리스 브랜치에 여전히 남아 있는 `active` AWS IAM 액세스 키를 표시합니다. 경고 #42는 `tests/fixtures/oauth_sample.json` 내부의 샘플 OAuth 클라이언트 시크릿을 표시합니다. 엔지니어링 리드는 새 풀 리퀘스트에서 두 파일을 모두 삭제하면 두 경고가 자동으로 지워지고 감사 요구 사항을 충족하는지 묻습니다.
:::

## 시크릿 수정이 Git 커밋이 아니라 해지(Revocation)로 시작하는 이유

시크릿이 원격 Git 리포지토리에 들어가면 후속 커밋에서 해당 줄을 삭제해도 유출이 **무력화되지 않습니다**. 리포지토리에 대한 읽기 권한이 있는 모든 사람(또는 브랜치를 가져온 모든 CI 러너, 포크, 미러 또는 로컬 개발자 복제본)은 이미 일반 텍스트 자격 증명이 포함된 커밋 개체를 보유하고 있습니다. `git filter-repo`로 Git 기록을 다시 작성하더라도 이미 워크스테이션에 복제되었거나 풀 리퀘스트 캐시에 캡처된 사본은 지울 수 없습니다.

따라서 Secret Protection 인시던트 대응은 엄격한 운영 순서를 따릅니다.

1. **유효성 확인 및 모든 위치 검사**: 경고를 열어 **유효성 상태**(`active`, `inactive` 또는 `unknown`)를 확인하고 **위치(locations)**를 확장해 자격 증명이 포함된 모든 커밋 SHA, 브랜치, 이슈, 풀 리퀘스트 또는 위키 페이지를 확인합니다.
2. **발급 공급자에서 먼저 해지 및 교체**: AWS IAM, Azure, GitHub, Stripe 또는 내부 인증 서버에서 손상된 키를 비활성화하거나 삭제하고, 시크릿 관리자 또는 **GitHub Actions secrets**에 저장된 교체 자격 증명을 발급합니다.
3. **공급자 액세스 로그 감사**: 노출 기간 동안 예상치 못한 IP 주소나 사용자 에이전트에서 유출된 자격 증명이 사용되었는지 확인합니다.
4. **현재 코드에서 제거 및 선택적으로 Git 기록 퍼지**: 활성 브랜치에서 남은 참조를 모두 제거합니다. 규정 준수 또는 회사 정책상 리포지토리 기록에서 blob을 제거해야 하는 경우 `git filter-repo`를 실행하고 재작성된 브랜치를 강제 푸시한 다음 팀 재복제를 조율하고 캐시된 풀 리퀘스트 참조를 지워야 할 경우 GitHub Support에 문의합니다.
5. **정확한 사유로 GitHub 경고 해결**: 일치하는 해결 사유(`revoked`, `false_positive`, `wont_fix` 또는 `used_in_tests`)와 함께 경고 상태를 `resolved`로 업데이트합니다.

## 올바른 해결 상태 및 해제 사유 선택

GitHub는 Secret Protection 경고에 대해 **`open`**과 **`resolved`** 두 가지 상태를 추적합니다. Dependabot이나 코드 스캐닝 경고와 달리 Secret Protection 경고는 `main`에서 코드가 변경되어도 자동으로 `fixed`로 전환되지 않습니다. 해결된 모든 경고에는 리포지토리 타임라인과 조직 감사 로그에 영구적으로 기록되는 네 가지 해결 사유 중 하나가 포함됩니다.

| 해결 사유 | 의미 및 정당한 사용 사례 | 감사 및 운영 후속 조치 |
|---|---|---|
| **`revoked`** | 시크릿이 실제였으며 발급 공급자에서 비활성화 또는 교체됨 | 유효성이 `inactive`로 표시되는지 확인하고(지원되는 경우) 로그 검토 완료 확인 |
| **`used_in_tests`** | 탐지된 문자열이 실제 환경에 대한 액세스가 전혀 없는 합성 모의 값, 더미 자격 증명 또는 테스트 전용 픽스처임 | 픽스처가 명확히 비프로덕션 값을 사용하는지 확인; `secret_scanning.yml`을 통해 픽스처 폴더 제외 고려 |
| **`false_positive`** | 문자열이 우연히 정규식 패턴과 일치했을 뿐(해시, UUID 또는 문서 예제 등) 시크릿이 아님 | 사용자 지정 패턴이나 제외 규칙을 개선할 수 있도록 패턴 소유자에게 피드백 전달 |
| **`wont_fix`** | 조직이 위험을 수용하거나 레거시 정적 식별자를 교체할 수 없음 | 문서화된 예외 승인이 필요함; 활성 자격 증명에 사용 금지 |

:::exam-lens 재개(Reopening) 동작 및 해제 거버넌스
GH-500에서는 해결된 경고에 대한 두 가지 세부 사항을 기억하세요. 첫째, 조직이 **경고 해제 요청(alert dismissal requests)**을 활성화하거나 세분화된 권한(`Dismiss secret scanning alerts`)을 통해 해제를 제한하면 일반 개발자는 단독으로 경고를 닫을 수 없으며 보안 관리자나 지정된 승인자의 검토를 위해 해제 요청을 제출해야 합니다. 둘째, 누군가 경고를 성급하게 해결한 뒤 정확히 동일한 시크릿이 제외되지 않은 채 **새** 커밋이나 위치에 나중에 다시 푸시되면, 기존 `revoked` 경고는 Security Overview에서 계속 감사 가능하게 유지되면서 구성에 따라 팀이 경고를 다시 열거나 새로 기록된 위치를 검토할 수 있습니다.
:::

## Security campaigns로 경고 백로그 정리 조율

대규모 조직이 수백 개의 기존 리포지토리에 Secret Protection을 활성화하면 팀은 수백 개의 과거 경고로 구성된 초기 백로그에 직면하는 경우가 많습니다. 스프레드시트를 통해 리포지토리별로 경고를 수정하는 것은 느리고 추적하기 어렵습니다. **Security campaigns**(보안 캠페인)를 사용하면 보안 관리자가 관련 경고(코드 스캐닝 경고 또는 secret scanning 경고)를 명확한 마감일이 있는 집중 수정 이니셔티브로 묶을 수 있습니다.

- **캠페인 초점**: Security campaigns는 **코드 캠페인**(규칙 또는 심각도별로 CodeQL 경고 그룹화)과 **시크릿 캠페인**(노출된 자격 증명이 SLA 내에 교체되도록 secret scanning 경고 그룹화)을 구분합니다.
- **개발자 가시성**: 캠페인을 생성하면 리포지토리 유지 관리자에게 알림이 전송되고 리포지토리의 **Security** 탭 및 경고 보기 내부에 캠페인 배너가 직접 표시되어 캠페인 마감일까지의 진행 상황을 보여줍니다.
- **역할 경계**: 조직 소유자와 **보안 관리자(security managers)**가 리포지토리 전반에서 캠페인을 생성하고 관리하며, 리포지토리 팀은 수정을 실행하고 할당된 경고를 닫거나 해결 요청을 제출합니다.

:::warning 교체 전에 Git 기록 재작성을 먼저 시도하지 마세요
공급자 측에서 키를 해지하기 전에 `git filter-repo`를 실행하고 강제 푸시하면 유출된 키가 여전히 사용 가능한 상태에서 중요한 대응 시간을 낭비하게 되며, 공격자가 여전히 이전 토큰으로 인증할 수 있는 동안 분산된 개발자 복제본 전반의 열려 있는 풀 리퀘스트를 손상시킬 위험이 있습니다. 항상 **먼저 해지(revoke)**하고, 새 자격 증명으로 서비스 연속성을 확인한 뒤, 필요한 경우에만 Git 기록을 정리하세요.
:::

## GitHub CLI를 통한 시크릿 경고 관리

보안 자동화 파이프라인은 자격 증명 교체 워크플로가 완료되면 `gh api`를 사용하여 경고 세부 정보를 검사하고 유효성을 확인하며 프로그래밍 방식으로 경고를 닫습니다.

```bash
# Inspect details of alert #41 including secret type, validity, and resolution state
gh api repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  --jq '{number: .number, state: .state, validity: .validity, type: .secret_type, push_protection_bypassed: .push_protection_bypassed}'

# Resolve alert #41 as revoked after AWS IAM key deactivation
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  -f state=resolved \
  -f resolution=revoked \
  -f 'resolution_comment=IAM access key deactivated in AWS account 111122223333; CloudTrail verified clean.'

# Resolve alert #42 as used_in_tests for synthetic OAuth fixture
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/42 \
  -f state=resolved \
  -f resolution=used_in_tests \
  -f 'resolution_comment=Verified synthetic fixture in tests/fixtures/oauth_sample.json; never issued in IdP.'
```

`resolution_comment` 필드에 주목하세요. 티켓 ID, 클라우드 계정 검증 메모 또는 교체 타임스탬프를 추가하면 닫힌 경고를 검사하는 SOC 2 및 ISO 27001 감사자를 위한 명확한 증거가 생성됩니다.

:::predict 확인 전에 예측해 보기: 개발자가 UI를 통해 GitHub에서 경고 #41(`active` AWS IAM 키)을 `revoked`로 닫았지만, AWS IAM에서 키를 비활성화하는 것을 잊었습니다. 자동 유효성 검사가 다시 실행되거나 대응자가 **Check validity**를 클릭하면 GitHub는 무엇을 보고합니까?
GitHub는 AWS 파트너 검증 엔드포인트에 쿼리하고 계속해서 **`active`**를 보고합니다. GitHub에서 경고를 `revoked`로 표시해도(공급자가 파트너 알림을 통해 유출된 퍼블릭 리포지토리 자격 증명을 자동으로 해지하지 않는 한) AWS IAM 내부의 자격 증명은 해지되지 **않기** 때문입니다. 팀은 AWS 내부에서 직접 키를 비활성화해야 합니다.
:::

## 의사 결정 실습: 혼합된 secret scanning 경고 트리아지

자격 증명을 노출된 상태로 남기거나 결과를 잘못 분류하지 않고 올바른 순서로 경고 #41과 경고 #42를 모두 처리하려면 아래 인시던트 의사 결정 트리를 진행해 보세요.

```oca-lab
{
  "id": "ghs-l-2-3-secret-incident",
  "type": "branch",
  "title": "Secret scanning 인시던트 대응 트리아지",
  "prompt": "Git 기록에 있는 활성 AWS 키와 테스트 픽스처의 합성 OAuth 시크릿에 대한 올바른 대응 순서를 결정하세요.",
  "trademark": "GitHub 문서를 기반으로 한 예시 인시던트 대응 워크플로입니다. GitHub는 GitHub, Inc.의 상표이며 OpenCert Academy는 GitHub와 제휴하거나 보증받지 않았습니다.",
  "start": "alert-41-first",
  "nodes": {
    "alert-41-first": {
      "prompt": "경고 #41은 4개월 전 3개 브랜치에 걸쳐 커밋된 활성 AWS IAM 키를 보고합니다. 가장 먼저 해야 할 조치는 무엇입니까?",
      "choices": [
        {
          "label": "AWS IAM을 건드리기 전에 git filter-repo를 실행해 main과 3개 릴리스 브랜치에서 커밋을 제거합니다.",
          "verdict": "avoid",
          "outcome": "기록 재작성 중에도 활성 자격 증명이 악용 가능한 상태로 남음",
          "explain": "복제본이나 캐시에 이미 사본이 존재할 수 있으며, 키가 AWS에서 유효한 상태로 남아 있는 동안 기록 재작성에 시간이 걸립니다."
        },
        {
          "label": "AWS IAM에서 키를 비활성화하고 교체한 뒤 CloudTrail 로그를 검사하고, 참조를 제거한 다음 경고 #41을 revoked로 해결합니다.",
          "verdict": "best",
          "outcome": "노출이 즉시 무력화됨",
          "explain": "공급자 측에서 해지하면 무단 액세스가 즉시 차단되며, 이후 코드/기록을 정리하고 경고를 revoked로 닫습니다.",
          "next": "alert-42-next"
        }
      ]
    },
    "alert-42-next": {
      "prompt": "경고 #42는 어떤 ID 공급자에도 해당 항목이 없는 tests/fixtures/oauth_sample.json의 더미 OAuth 시크릿을 표시합니다. 경고 #42는 어떻게 처리해야 합니까?",
      "choices": [
        {
          "label": "철저히 합성 값인지 확인하고 주석과 함께 경고 #42를 used_in_tests로 해결하며, 픽스처가 반복된다면 .github/secret_scanning.yml에서 tests/fixtures/ 제외를 검토합니다.",
          "verdict": "best",
          "outcome": "정확한 분류 및 노이즈 감소",
          "explain": "used_in_tests로 해결하면 감사 정확성이 유지되며, secret_scanning.yml은 승인된 모의 픽스처 경로에서 반복되는 노이즈를 방지합니다."
        },
        {
          "label": "보안 대시보드 수치가 0이 되도록 경고를 false_positive로 삭제합니다.",
          "verdict": "avoid",
          "outcome": "부정확한 감사 기록",
          "explain": "패턴이 시크릿이 아닌 문자열이 아니라 유효해 보이는 테스트 자격 증명과 일치했으므로 used_in_tests가 정확한 해결 사유입니다."
        }
      ]
    }
  }
}
```

## 월요일 에스컬레이션 해결

엔지니어링 리드에게 명확하게 답변하면 다음과 같습니다.

- **새 PR에서 파일을 삭제해도 경고 #41 또는 #42가 닫히지 않음**: 과거 커밋에 여전히 값이 보관되어 있으므로 GitHub는 secret scanning 경고를 열린 상태로 유지합니다.
- **경고 #41 (`active` AWS 키)**: 먼저 AWS IAM 내부에서 키를 교체 및 비활성화하고, CloudTrail 로그를 확인한 뒤, 시크릿을 환경 변수나 Actions 시크릿으로 대체하고, 회사 정책상 필요하면 Git 기록을 정리한 다음 경고를 **`revoked`**로 해결합니다.
- **경고 #42 (테스트 픽스처)**: 해당 값이 철저히 합성 값인지 확인하고 경고를 **`used_in_tests`**로 해결하며, 팀이 의도적으로 비활성 테스트 픽스처를 그곳에 유지한다면 `.github/secret_scanning.yml`을 통해 `tests/fixtures/**`를 제외합니다.
