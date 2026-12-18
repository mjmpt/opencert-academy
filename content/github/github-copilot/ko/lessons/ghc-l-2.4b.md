---
id: ghc-l-2.4b
exam: github-copilot
lang: ko
title: REST API를 사용해 Copilot 활동을 감사하고 구독 관리하기
summary: 엔터프라이즈 및 조직 감사 로그로 정책과 좌석 변경을 추적하고 GitHub REST API로 Copilot 좌석 관리를 자동화합니다.
---

## 시나리오

컴플라이언스 감사가 끝난 후 보안팀은 Copilot 좌석이 할당되거나 회수된 시점, 모든 정책 토글 변경, GitHub.com의 모든 에이전트 활동을 보여 주는 주간 보고서를 원합니다. 한편 IT 운영팀은 GitHub UI를 직접 클릭하는 대신 API를 통해 좌석 총수를 확인하고 엔지니어링 팀의 Copilot Business 라이선스를 할당하거나 회수하는 자동 온보딩 스크립트를 원합니다. 감사 로그 쿼리와 GitHub Copilot REST API를 함께 사용해야 합니다.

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

## 자주 발생하는 문제

- **개발자의 로컬 IDE 프롬프트를 감사 로그에서 검색**: 로컬 자동 완성과 IDE 채팅 프롬프트는 엔터프라이즈 감사 로그에 저장되지 않습니다. 플랜, 정책, 좌석, GitHub.com 에이전트 이벤트만 여기에 표시됩니다.
- **Copilot 결제 엔드포인트에 `repo` 범위만 있는 토큰 사용**: Copilot 사용자 관리 엔드포인트에는 classic 토큰의 경우 `manage_billing:copilot`이 필요하며, 읽기 전용 호출에는 `read:org`를 사용할 수 있습니다. Fine-grained 토큰에는 **GitHub Copilot Business** 권한이 필요합니다.
- **첫 IDE 로그인 시점부터 좌석 요금이 청구된다고 가정**: 사용자가 Copilot을 한 번도 실행하지 않더라도 좌석이 할당되면 요금 청구가 시작됩니다.
- **다년간의 컴플라이언스에 GitHub 감사 로그의 180일 보존 기간만 의존**: SIEM 스트리밍을 구성하지 않으면 180일이 지난 이벤트는 GitHub 감사 로그에서 만료됩니다.
- **`selected_usernames` 대신 `selected_users` 페이로드 전송**: `selected_users` 엔드포인트는 JSON 키로 `selected_usernames`를 요구하며, `selected_teams` 엔드포인트는 `selected_teams`를 요구합니다.

## 시험 핵심 내용

- 감사 로그 한정자(`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), **180일** 보존 기간, SIEM 스트리밍 권장 사항, 로컬 프롬프트는 기록되지 않는다는 점을 알아 둡니다.
- `/orgs/{org}/copilot/billing` 아래의 핵심 Copilot REST API 엔드포인트(`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`)와 해당 HTTP 메서드를 기억합니다.
- 필요한 토큰 권한(`manage_billing:copilot`, `read:org` 또는 fine-grained **GitHub Copilot Business** 조직 권한)을 파악합니다.
- Copilot 좌석 요금은 좌석을 할당할 때 시작되며, 주기 중간에 추가하면 일할 계산된다는 점을 이해합니다.

## 요약

- 엔터프라이즈 및 조직 감사 로그는 Copilot 정책 변경, 좌석 이벤트(`action:copilot`), GitHub.com 에이전트 작업(`actor:Copilot`)을 180일 동안 추적합니다.
- 로컬 클라이언트 프롬프트는 GitHub 감사 로그에서 제외됩니다. 장기 보존 및 알림을 위해 감사 로그를 SIEM으로 스트리밍합니다.
- Copilot 사용자 관리 REST API(`/orgs/{org}/copilot/billing*`)를 사용하면 조직 소유자가 좌석을 확인하고 `last_activity_at`을 추적하며 팀과 사용자를 추가하거나 제거할 수 있습니다.
- Fine-grained 토큰에는 `GitHub Copilot Business` 조직 권한이 필요하고, classic 토큰에는 `manage_billing:copilot` 또는 `read:org`가 필요합니다.
