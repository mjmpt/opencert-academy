---
id: ghc-l-2.4b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: ko
title: REST API를 사용해 Copilot 활동을 감사하고 구독 관리하기
summary: 엔터프라이즈 및 조직 감사 로그로 정책과 좌석 변경을 추적하고 GitHub REST API로 Copilot 좌석 관리를 자동화합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-enterprise/review-audit-logs
  title: Reviewing audit logs for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - action:copilot
  - actor:copilot
  - 180 days
- url: https://docs.github.com/en/rest/copilot/copilot-user-management
  title: REST API endpoints for Copilot user management (GitHub Docs)
  checked: 2026-12-18
  expect:
  - get copilot seat information and settings for an organization
  - manage_billing:copilot
  - github copilot business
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
컴플라이언스 감사가 끝난 후 보안팀은 Copilot 좌석이 할당되거나 회수된 시점, 모든 정책 토글 변경, GitHub.com의 모든 에이전트 활동을 보여 주는 주간 보고서를 원합니다. 한편 IT 운영팀은 GitHub UI를 직접 클릭하는 대신 API를 통해 좌석 총수를 확인하고 엔지니어링 팀의 Copilot Business 라이선스를 할당하거나 회수하는 자동 온보딩 스크립트를 원합니다. 감사 로그 쿼리와 GitHub Copilot REST API를 함께 사용해야 합니다.
:::

## 알아야 할 내용

### Copilot 감사 로그 이벤트 활용

엔터프라이즈 및 조직 관리자는 GitHub.com의 **Settings > Audit log**에서 Copilot 거버넌스 이벤트를 확인합니다. 감사 로그에는 Copilot 활동이 크게 두 가지 범주로 기록됩니다.

- **플랜, 정책 및 라이선스 변경(`action:copilot`)**: 좌석 할당(`copilot.cfb_seat_assignment_created`), 좌석 회수, Copilot 정책 또는 설정 변경과 같은 이벤트가 기록됩니다. 팀 기반 좌석 할당의 경우 `copilot.cfb_seat_added` 이벤트의 작업자는 팀 구성원을 변경한 개인이 아니라 시스템이나 자동화 흐름으로 표시될 수 있습니다.
- **GitHub.com의 에이전트 활동(`actor:Copilot`)**: GitHub 웹사이트에서 Copilot 에이전트가 수행한 저장소 작업(예: 브랜치 또는 pull request 생성)이 기록됩니다.

감사 로그를 사용할 때 알아야 할 주요 운영 범위는 다음과 같습니다.

1. **보존 기간**: GitHub는 감사 로그 기록을 **180일** 동안 보존합니다. 더 긴 컴플라이언스 기간이 필요한 조직은 감사 로그를 외부 SIEM 플랫폼으로 지속적으로 스트리밍해야 합니다.
2. **로컬 클라이언트 프롬프트는 제외됨**: GitHub 감사 로그에는 IDE나 로컬 Copilot CLI에 입력한 프롬프트와 같은 로컬 클라이언트 세션 데이터가 **기록되지 않습니다**. 로컬 CLI 원격 측정 데이터가 필요한 팀은 별도로 사용자 지정 훅이나 OpenTelemetry 및 모니터링 통합을 구성해야 합니다.

### REST API로 Copilot 구독 관리

GitHub는 `/orgs/{org}/copilot/billing` 아래에 전용 REST API 엔드포인트를 제공합니다. 조직 소유자와 자동화 파이프라인은 이 엔드포인트를 사용해 구독을 확인하고 좌석 할당을 프로그래밍 방식으로 관리할 수 있습니다.

- **`GET /orgs/{org}/copilot/billing`**: 좌석 내역(총수, 이번 주기에 추가된 좌석, 취소 예정 좌석)과 활성 기능 정책을 포함해 조직의 Copilot 구독 요약을 반환합니다.
- **`GET /orgs/{org}/copilot/billing/seats`**: 담당자, 할당 팀, `last_activity_at`, `last_activity_editor`를 포함해 현재 Copilot 좌석 할당을 모두 나열하므로 관리자가 비활성 라이선스를 회수할 수 있습니다.
- **`POST /orgs/{org}/copilot/billing/selected_teams`** 및 **`DELETE /orgs/{org}/copilot/billing/selected_teams`**: 지정한 팀 slug에 Copilot 좌석을 부여하거나 회수합니다(`selected_teams` JSON 배열).
- **`POST /orgs/{org}/copilot/billing/selected_users`** 및 **`DELETE /orgs/{org}/copilot/billing/selected_users`**: 개별 사용자 이름에 Copilot 좌석을 부여하거나 회수합니다(`selected_usernames` JSON 배열).

조직 소유자가 구성원에게 액세스 권한을 부여하면 해당 사용자가 Copilot을 처음 실행하는 시점과 관계없이 좌석 요금이 즉시 청구되기 시작합니다. 주기 중간에 추가된 좌석은 남은 청구 주기 기간에 따라 일할 계산됩니다.

### 인증 및 필요한 API 권한

조직 소유자 또는 소유자를 대신해 동작하도록 승인된 토큰만 REST API를 통해 Copilot Business 또는 Copilot Enterprise 구독을 관리할 수 있습니다.

- **Classic PAT 또는 OAuth 토큰**: 읽기 엔드포인트에는 `manage_billing:copilot` 또는 `read:org`가 필요합니다. 쓰기 엔드포인트에는 `manage_billing:copilot`이 필요합니다.
- **Fine-grained PAT 또는 GitHub App 토큰**: **GitHub Copilot Business** 조직 권한이 필요합니다(`GET` 엔드포인트에는 `read`, `POST` 및 `DELETE` 엔드포인트에는 `write`). 해당하는 경우 **Administration** 조직 권한도 사용할 수 있습니다.

| 엔드포인트 / 쿼리 | 용도 | 필요한 권한 / 필터 | 주요 출력 또는 효과 |
| --- | --- | --- | --- |
| `action:copilot` | 감사 정책 및 라이선스 이벤트 확인 | Enterprise 또는 Org 감사 로그 | 지난 `180`일 동안의 `copilot.*` 이벤트 표시 |
| `actor:Copilot` | GitHub.com 에이전트 작업 감사 | Enterprise 또는 Org 감사 로그 | Copilot이 수행한 브랜치, PR 및 작업 나열 |
| `GET /orgs/{org}/copilot/billing` | 좌석 수와 조직 정책 확인 | `manage_billing:copilot` / `read:org` | 좌석 내역 및 정책 요약 |
| `GET /orgs/{org}/copilot/billing/seats` | 활성 좌석과 유휴 좌석 감사 | `manage_billing:copilot` / `read:org` | 담당자, `last_activity_at`, `last_activity_editor` |
| `POST .../selected_teams` | 팀에 좌석 할당 | `manage_billing:copilot`(쓰기) | 액세스 권한을 부여하고 좌석 요금을 일할 계산해 청구 시작 |
| `DELETE .../selected_users` | 개별 좌석 회수 | `manage_billing:copilot`(쓰기) | 주기 종료 시 좌석 취소 예약 |

## 실제 작동 방식

먼저 GitHub Enterprise 감사 로그 UI에서 또는 감사 로그 API와 GitHub 검색 한정자를 사용해 최근 라이선스 및 에이전트 이벤트를 확인합니다.

```text
# View all Copilot policy and seat assignment changes
action:copilot

# Narrow to newly created seat assignments
action:copilot.cfb_seat_assignment_created

# Review GitHub.com agentic activity
actor:Copilot
```

둘째, `curl`을 사용해 조직의 구독 상태를 조회하고 할당된 좌석을 나열하여 비활성 좌석을 찾습니다.

```sh
# 1. Fetch Copilot subscription summary and policy settings
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing

# 2. List all assigned seats to inspect last_activity_at
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  "https://api.github.com/orgs/acme-eng/copilot/billing/seats?per_page=100"
```

셋째, 새 엔지니어링 팀을 온보딩하거나 퇴사하는 계약직 직원의 좌석을 자동으로 회수합니다.

```sh
# Assign Copilot seats to the backend-platform team
curl -L -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_teams \
  -d '{"selected_teams":["backend-platform"]}'

# Revoke a single user's Copilot seat
curl -L -X DELETE \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_users \
  -d '{"selected_usernames":["contractor-alex"]}'
```

라이선스 정리를 자동화할 때는 좌석 회수 전에 `/billing/seats`의 `last_activity_at`을 대조하여 임시 휴직 중인 개발자가 HR 정책에 따라 처리되도록 하고, 180일을 넘는 기간의 감사 이벤트는 SIEM에 보관합니다.

### 청구 작업 전에 기록을 대조하기

주간 보고서에서는 감사 로그가 입증하는 내용과 좌석 엔드포인트가 설명하는 내용을 구분해야 합니다. `copilot` 이벤트는 정책 또는 할당 이벤트가 발생했음을 입증할 수 있습니다. 팀 기반 할당에는 자동화된 주체가 표시될 수 있으므로, 이 이벤트만으로 사람의 작업이라고 항상 판단할 수는 없습니다. 좌석 응답에는 현재 할당 및 활동 필드가 포함되지만, 오래된 활동 시각은 검토 신호일 뿐 자동 회수 결정의 근거는 아닙니다.

온보딩 또는 정리 워크플로에서는 읽기 단계와 쓰기 단계를 분리합니다. 먼저 구독 요약, 할당된 좌석, 관련 멤버십 이벤트를 수집합니다. 합성 데이터 또는 승인된 검토 대상에 조직의 문서화된 휴가 및 회수 규칙을 적용합니다. 그 후에만 권한이 있고 범위가 제한된 할당 변경을 수행합니다. 보고서에 결정과 결과가 모두 드러나도록 요청 결과와 후속 감사 이벤트를 보존합니다. API 호출이 성공했다는 이유만으로 정책 결정이 적절했다고 간주하지 마세요.

:::predict 감사 로그에는 주체가 자동화 시스템인 좌석 할당 이벤트가 표시되고, 좌석 엔드포인트에는 한 사용자의 `last_activity_at`이 92일 전으로 기록되어 있습니다. 이 증거만으로 할당자를 특정하거나 좌석을 취소할 수 있습니까?

**답변:** 아닙니다. 팀 기반 할당 이벤트에는 멤버십을 변경한 사람이 아니라 시스템 또는 자동화 흐름이 표시될 수 있으며, 비활성 상태만으로는 HR 정책상 취소가 허용되는지 확인할 수 없습니다. 조치 전에 팀 멤버십 증거와 조직의 휴가 및 회수 규칙을 대조하세요.
:::

```oca-lab
{
  "id": "ghc-l-2.4b-audit-seat-review",
  "type": "branch",
  "title": "액세스를 변경하기 전에 좌석 증거 검토하기",
  "prompt": "합성 감사 기록과 좌석 기록을 사용해 검토 가능한 관리 결정을 내리세요.",
  "trademark": "합성 증거를 사용하는 GitHub Copilot 관리 및 워크플로 학습용 예시입니다.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "`backend-platform`의 팀 기반 할당 이벤트에 `actor: github-actions[bot]`이 표시되어 있습니다. 좌석 엔드포인트에는 한 사용자의 오래된 `last_activity_at`이 있지만 팀 멤버십 이벤트나 휴가 상태는 첨부되어 있지 않습니다. 다음으로 취할 수 있는 근거 있는 조치는 무엇입니까?",
      "choices": [
        {
          "label": "활동이 오래되었다는 이유만으로 좌석을 즉시 취소합니다.",
          "verdict": "avoid",
          "outcome": "활동이 오래되었다는 사실만으로는 사용자가 휴가 중인지, HR 정책상 좌석 회수가 허용되는지 알 수 없습니다.",
          "explain": "활동 기록을 검토 신호로 사용하고, 취소 전에 조직의 휴가 및 회수 규칙을 적용합니다."
        },
        {
          "label": "`github-actions[bot]`을 좌석을 할당한 개인으로 보고합니다.",
          "verdict": "avoid",
          "outcome": "주체 필드는 이 팀 기반 할당에서 사람인 의사 결정자를 식별하지 않습니다.",
          "explain": "감사 이벤트에는 자동화 흐름이 표시될 수 있습니다. 해당 주체를 사람으로 추정하지 마세요."
        },
        {
          "label": "할당을 팀 멤버십 감사 이벤트와 대조하고, 변경 전에 승인된 휴가 및 회수 정책을 확인합니다.",
          "verdict": "best",
          "outcome": "이렇게 하면 시스템 주체를 사람으로 잘못 기록하지 않고 좌석에 조치를 취할 수 있는지 확인할 수 있습니다.",
          "explain": "팀 기반 할당 이벤트에는 자동화된 주체가 표시될 수 있습니다. 멤버십 증거와 정책을 확인하세요.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "사용자가 팀을 떠났습니다. 새 좌석 검토 결과 별도의 직접 할당이 있고, 팀을 통한 액세스는 남아 있지 않으며, 취소 보류 상태도 아닙니다. 정책상 이 좌석의 회수가 허용됩니다. 관리자는 무엇을 수행하고 어떤 기록을 보존해야 합니까?",
      "choices": [
        {
          "label": "팀에 할당된 좌석을 모두 삭제한 다음 누군가 불만을 제기하는지 확인합니다.",
          "verdict": "avoid",
          "outcome": "팀 전체 좌석 삭제는 증거가 뒷받침하는 범위를 벗어나며 활성 멤버의 액세스도 제거할 수 있습니다.",
          "explain": "검토한 계정과 승인된 작업으로 쓰기 범위를 제한합니다."
        },
        {
          "label": "`repo` 액세스만 있는 토큰을 사용하고 응답에 텍스트가 없으면 요청이 성공했다고 간주합니다.",
          "verdict": "avoid",
          "outcome": "문서화된 청구 작업에는 청구 관리 권한이 필요하며, 빈 출력만으로는 성공을 입증할 수 없습니다.",
          "explain": "필수 권한을 사용하고 응답과 감사 이벤트를 확인합니다."
        },
        {
          "label": "승인된 쓰기 권한으로 해당 사용자 이름의 취소를 예약한 다음 감사 기록과 API 결과를 보존합니다.",
          "verdict": "best",
          "outcome": "작업 범위를 지정된 좌석으로 제한하고 결정과 기록을 연결하는 증거를 남깁니다.",
          "explain": "선택된 사용자를 제거하면 청구 주기 종료 시 취소가 예약됩니다. 보류 상태를 확인하고 적용 날짜를 기록하세요. 팀 멤버십으로 액세스가 별도로 유지될 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 자주 발생하는 문제
- **개발자의 로컬 IDE 프롬프트를 감사 로그에서 검색**: 로컬 자동 완성과 IDE 채팅 프롬프트는 엔터프라이즈 감사 로그에 저장되지 않습니다. 플랜, 정책, 좌석, GitHub.com 에이전트 이벤트만 여기에 표시됩니다.
- **Copilot 결제 엔드포인트에 `repo` 범위만 있는 토큰 사용**: Copilot 사용자 관리 엔드포인트에는 classic 토큰의 경우 `manage_billing:copilot`이 필요하며, 읽기 전용 호출에는 `read:org`를 사용할 수 있습니다. Fine-grained 토큰에는 **GitHub Copilot Business** 권한이 필요합니다.
- **첫 IDE 로그인 시점부터 좌석 요금이 청구된다고 가정**: 사용자가 Copilot을 한 번도 실행하지 않더라도 좌석이 할당되면 요금 청구가 시작됩니다.
- **다년간의 컴플라이언스에 GitHub 감사 로그의 180일 보존 기간만 의존**: SIEM 스트리밍을 구성하지 않으면 180일이 지난 이벤트는 GitHub 감사 로그에서 만료됩니다.
- **`selected_usernames` 대신 `selected_users` 페이로드 전송**: `selected_users` 엔드포인트는 JSON 키로 `selected_usernames`를 요구하며, `selected_teams` 엔드포인트는 `selected_teams`를 요구합니다.
:::

:::exam-lens 시험 핵심 내용
- 감사 로그 한정자(`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), **180일** 보존 기간, SIEM 스트리밍 권장 사항, 로컬 프롬프트는 기록되지 않는다는 점을 알아 둡니다.
- `/orgs/{org}/copilot/billing` 아래의 핵심 Copilot REST API 엔드포인트(`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`)와 해당 HTTP 메서드를 기억합니다.
- 필요한 토큰 권한(`manage_billing:copilot`, `read:org` 또는 fine-grained **GitHub Copilot Business** 조직 권한)을 파악합니다.
- Copilot 좌석 요금은 좌석을 할당할 때 시작되며, 주기 중간에 추가하면 일할 계산된다는 점을 이해합니다.
:::

## 요약

- 엔터프라이즈 및 조직 감사 로그는 Copilot 정책 변경, 좌석 이벤트(`action:copilot`), GitHub.com 에이전트 작업(`actor:Copilot`)을 180일 동안 추적합니다.
- 로컬 클라이언트 프롬프트는 GitHub 감사 로그에서 제외됩니다. 장기 보존 및 알림을 위해 감사 로그를 SIEM으로 스트리밍합니다.
- Copilot 사용자 관리 REST API(`/orgs/{org}/copilot/billing*`)를 사용하면 조직 소유자가 좌석을 확인하고 `last_activity_at`을 추적하며 팀과 사용자를 추가하거나 제거할 수 있습니다.
- Fine-grained 토큰에는 `GitHub Copilot Business` 조직 권한이 필요하고, classic 토큰에는 `manage_billing:copilot` 또는 `read:org`가 필요합니다.
