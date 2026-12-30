---
id: ghs-l-2.1
exam: github-advanced-security
lang: ko
title: "리포지토리 및 조직 전반에서 GitHub Secret Protection 활성화 및 구성하기"
summary: "리포지토리, 조직 및 엔터프라이즈 수준에서 GitHub Secret Protection을 배포하고, Git 기록과 비코드 영역 전반의 스캐닝 적용 범위를 이해하며, 파트너, 일반 및 AI 탐지 패턴을 구분합니다."
---

:::brief 숨겨진 자격 증명 확산에 대한 인시던트 사후 분석
한 엔터프라이즈 플랫폼 팀이 내부 Git 서버에서 90개의 레거시 리포지토리를 GitHub Enterprise Cloud로 마이그레이션했습니다. 개발자들은 이미 기본 `main` 브랜치에서 `.env` 파일을 정리했기 때문에 경영진은 남아 있는 시크릿이 없다고 가정했습니다. 2주 후, 무료 **Secret risk assessment**(시크릿 위험 평가)에서 오래된 릴리스 브랜치, 닫힌 풀 리퀘스트 설명 및 관리되지 않는 리포지토리 위키 내부에 하드코딩된 34개의 클라우드 토큰이 발견되었습니다. `main`이나 새 커밋에만 Secret Protection을 활성화했다면 모든 과거 유출이 탐지되지 않은 채 남았을 것입니다.
:::

## GitHub Secret Protection이 스캔하는 대상

**GitHub Secret Protection**(과거 GitHub Advanced Security 내 secret scanning으로 제공)은 공격자가 수집하기 전에 리포지토리 전반에서 하드코딩된 자격 증명을 탐지합니다. 기본 브랜치의 최신 소스 파일 스냅샷만 검사하는 정적 코드 분석기와 달리, secret scanning은 리포지토리의 **모든 브랜치에 걸친 전체 Git 기록**과 더불어 엔지니어가 인시던트 디버깅 중 구성 스니펫을 자주 붙여 넣는 비코드 협업 영역까지 평가합니다.

- **모든 브랜치와 태그에 걸친 Git 커밋 기록**: 활성 피처 브랜치뿐만 아니라 고립(orphaned)되거나 병합된 커밋까지 모두 평가합니다.
- **이슈(Issues)**: 열려 있거나 닫힌 과거 이슈 전반의 제목, 설명 및 댓글.
- **풀 리퀘스트(Pull requests)**: 제목, 설명 및 검토 댓글.
- **GitHub Discussions 및 위키(Wikis)**: 설정 지침에 샘플 토큰이 자주 포함되는 Markdown 페이지와 토론 스레드.
- **시크릿 gist**: 해당되는 경우 퍼블릭/파트너 secret scanning 보호 대상으로 평가됩니다.

GitHub가 탐지기 카탈로그에 새 파트너 또는 일반 시크릿 패턴을 추가하면, 수동 재트리거 없이도 이전 커밋이 새로 지원되는 자격 증명 형식에 대해 검사되도록 활성화된 리포지토리를 주기적으로 자동 재스캔합니다. GitHub.com의 퍼블릭 리포지토리도 자동으로 **파트너 secret scanning**에 참여하며, 여기서 GitHub는 커밋, gist 및 퍼블릭 아티팩트를 스캔해 손상된 공개 토큰이 신속히 해지되도록 발급 클라우드 또는 SaaS 파트너에게 직접 알립니다. 프라이빗 및 인터널 리포지토리에서는 Secret Protection이 프라이빗 리포지토리 코드를 외부로 전송하지 않고 해당 결과를 리포지토리 관리자와 보안 관리자에게 직접 표시합니다.

## 파트너 패턴, 일반 패턴 및 AI 탐지

Secret Protection은 단일 정규식 테이블이 아니라 여러 보완적인 탐지 계층에 의존합니다. 각 패턴 패밀리는 정밀도, 오탐률 및 공급자 지원 간의 균형을 맞춥니다.

| 패턴 범주 | 패턴 정의 방식 | 탐지되는 일반적 자격 증명 | 가용성 및 활성화 참고 사항 |
|---|---|---|---|
| **파트너 패턴** | GitHub secret scanning 파트너 프로그램의 클라우드 및 SaaS 공급자와 공동 작성 | AWS 키, Azure 토큰, GitHub PAT, Stripe 키, Slack 토큰, npm 토큰 | Secret Protection과 함께 자동 활성화; 퍼블릭 리포지토리의 파트너 경고 및 참여 파트너에 대한 유효성 검사 지원 |
| **일반(비공급자) 패턴** | 단일 벤더에 묶이지 않는 고엔트로피 또는 구조화된 형식 | 프라이빗 키(RSA, EC, SSH), 데이터베이스 연결 문자열, 베어러 토큰 | 리포지토리 또는 조직 보안 구성에서 비공급자 / 일반 패턴 스캐닝 활성화 필요 |
| **AI 탐지 시크릿** | 구조화되지 않은 비밀번호와 임의의 시크릿을 탐지하는 Copilot 기반 분류기 | 일반 비밀번호, 고정 접두사가 없는 내부 베어러 문자열 | Secret Protection이 있는 조직을 위한 Secret Protection 설정의 옵트인 토글 |
| **사용자 지정 패턴** | 팀이 정의한 조직, 리포지토리 또는 엔터프라이즈 정규식 규칙 | 내부 서비스 토큰, 독점 API 키, 사용자 지정 JWT 접두사 | 수동으로 구성하거나 Copilot 정규식 지원으로 초안 작성; 경고 생성 전 모의 실행(dry run)으로 테스트 |

:::exam-lens 파트너 경고와 프라이빗 시크릿 보호 구분하기
GH-500에서는 **퍼블릭 리포지토리 파트너 스캐닝**과 **프라이빗/인터널 리포지토리용 GitHub Secret Protection**의 차이를 기억하세요. GitHub는 유료 라이선스 없이도 **파트너**에게 알리기 위해(클라우드 공급자가 고객에게 경고하거나 해지할 수 있도록) 퍼블릭 리포지토리와 퍼블릭 gist를 자동으로 스캔합니다. 퍼블릭 리포지토리의 사용자 경고 역시 무료인 반면, 사용자 경고, 일반 패턴, AI 탐지, 사용자 지정 패턴 및 위임된 우회와 함께 프라이빗 및 인터널 리포지토리를 스캔하려면 **GitHub Secret Protection**이 필요합니다.
:::

## 리포지토리 및 조직 규모에서 Secret Protection 활성화

개별 리포지토리에서 Secret Protection을 활성화하거나 조직 수준의 **보안 구성(Security configurations)**을 통해 수백 개 리포지토리를 일관되게 거버넌스할 수 있습니다.

1. **리포지토리 수준**: 리포지토리의 **Settings** 탭으로 이동하여 **Security and quality**(또는 UI 보기에 따라 **Code security**) 다음 **Advanced Security**를 열고 **Secret Protection**(그리고 선택적으로 **Push protection**, **Generic/non-provider patterns** 및 **AI-detected secret scanning**)을 활성화합니다.
2. **조직 보안 구성(Organization Security Configurations)**: 조직 **Settings** -> **Advanced Security** -> **Configurations**에서 관리자는 **GitHub-recommended** 보안 구성을 적용하거나 **Custom security configuration**(사용자 지정 보안 구성)을 만들 수 있습니다. 사용자 지정 구성은 Secret Protection, Push Protection, Validity checks, Generic patterns 및 AI detection에 대한 정확한 상태(`Enabled`, `Disabled` 또는 `Not set`)를 지정하며, 해당 구성이 **새로 생성되는 모든 리포지토리**의 기본값으로 자동 적용될지 아니면 선택된 퍼블릭/프라이빗/인터널 리포지토리에만 적용될지도 지정합니다.
3. **Secret risk assessment(구매 전 또는 배포 감사)**: 조직 전체 경고를 켜기 전에 GitHub Team 또는 Enterprise의 조직 소유자 또는 보안 관리자는 조직 **Security and quality** 탭 -> **Assessments** -> **Scan your organization**을 열어 리포지토리 전반의 노출된 시크릿을 정량화하는 무료 보고서를 생성할 수 있습니다.

:::warning 새 리포지토리에 정책을 적용하지 않고 경고만 활성화하는 경우
한 번에 리포지토리 하나씩 Secret Protection을 켜면 개발자가 금요일 오후에 새 마이크로서비스 리포지토리를 생성할 때마다 적용 사각지대가 생깁니다. 조직 설정에서 새로 생성되는 프라이빗 및 인터널 리포지토리에 대해 항상 기본 **보안 구성(Security configuration)**을 연결하고, 리포지토리 관리자가 로컬에서 비활성화하지 못하도록 하려면 중요 설정을 **Enforced**(적용됨)로 표시하세요.
:::

## GitHub CLI 및 REST API로 Secret Protection 구성

플랫폼 엔지니어링 팀은 `gh api`를 사용하여 리포지토리 온보딩을 자동화하고 리포지토리 전반의 구성 드리프트를 확인합니다. REST API를 통한 옵션 비활성화 및 재활성화는 조직 적용(enforcement) 규칙을 따르므로, 조직 보안 구성이 Secret Protection을 적용 중이면 리포지토리 관리자가 로컬에서 이를 끌 수 없습니다.

```bash
# Enable Secret Protection, push protection, non-provider patterns, and AI detection on one repository
gh api --method PATCH repos/octo-platform/billing-service \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_non_provider_patterns][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_ai_detection][status]=enabled'

# Audit all repositories in an organization where secret scanning is currently disabled
gh api --paginate orgs/octo-platform/repos \
  --jq '.[] | select(.archived == false and .security_and_analysis.secret_scanning.status != "enabled") | {name: .name, visibility: .visibility, secret_scanning: .security_and_analysis.secret_scanning.status}'
```

`orgs/{org}/repos`를 쿼리할 때 `.archived == false`로 필터링하면 수정 목록을 활성 개발 리포지토리에 집중시킬 수 있지만, 보관된 리포지토리가 살아 있는 프로덕션 자격 증명을 보유하고 있다면 마이그레이션 중에 한 번 스캔해야 합니다.

:::predict 확인 전에 예측해 보기: 조직이 Secret Protection을 활성화하는 사용자 지정 보안 구성을 만들고 새 프라이빗 리포지토리의 기본값으로 설정했지만 **Non-provider patterns**는 `Not set`으로 두었습니다. 개발자가 새로 생성된 프라이빗 리포지토리에 접두사가 없는 RSA 프라이빗 키(`-----BEGIN RSA PRIVATE KEY-----`)를 커밋하면 어떻게 됩니까?
**Non-provider (generic) patterns**가 `Not set`(명시적으로 활성화하지 않는 한 기본 비활성화)이므로, Secret Protection은 파트너 접두사가 붙은 토큰(`ghp_` 또는 `AKIA...` 등)은 탐지하지만 보안 구성이나 리포지토리 설정에서 비공급자 패턴 스캐닝이 활성화될 때까지 프라이빗 키나 연결 문자열 같은 일반 구조화 시크릿은 표시하지 **않습니다**.
:::

## 레거시 마이그레이션 격차 해소

Secret Protection을 체계적으로 적용하면 사후 분석에서 발견된 숨겨진 확산을 방지할 수 있습니다.

- **온보딩 시 전체 기록을 한 번 스캔**: Secret Protection을 활성화하면 마이그레이션된 90개 리포지토리의 모든 과거 브랜치, 커밋, 이슈, PR 설명 및 위키가 자동으로 검사되어 숨겨진 34개의 토큰이 즉시 드러납니다.
- **고위험 앱에 대해 일반 및 AI 패턴 켜기**: 백엔드 및 인프라 리포지토리를 대상으로 하는 사용자 지정 보안 구성 내부에 비공급자 패턴(프라이빗 키 및 데이터베이스 URL용)과 AI 탐지를 포함합니다.
- **새 리포지토리에 기본값 적용**: 새 프라이빗 및 인터널 리포지토리의 조직 기본값으로 사용자 지정 보안 구성을 할당하여 향후 서비스가 모니터링 없이 가동되는 일이 없도록 합니다.
