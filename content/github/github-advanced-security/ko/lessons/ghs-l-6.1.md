---
id: ghs-l-6.1
exam: github-advanced-security
lang: ko
title: "엔터프라이즈, 조직 및 리포지토리 전반에 GitHub Security 스위트 롤아웃"
summary: "GHEC 및 GHES 아키텍처 차이를 고려하여 엔터프라이즈, 조직 및 리포지토리 계층 전반에 걸쳐 GitHub Code Security와 GitHub Secret Protection의 단계별 롤아웃을 계획합니다."
---

:::brief 클라우드 및 온프레미스 환경 전반의 엔터프라이즈 보안 롤아웃
한 글로벌 제조 엔터프라이즈는 GitHub Enterprise Cloud(GHEC)에서 14개의 조직을 운영하면서 동시에 독점 임베디드 펌웨어 리포지토리를 실행하는 에어갭 GitHub Enterprise Server(GHES) 어플라이언스를 운영하고 있습니다. 경영진은 1,200명의 모든 개발자를 위한 독립형 **GitHub Secret Protection** 시트와 고객 대면 플랫폼을 구축하는 450명의 엔지니어를 위한 **GitHub Code Security** 시트를 구매했습니다. 플랫폼 팀은 라이선스 경계를 준수하고, 퍼블릭 vs. 프라이빗 리포지토리 사용 권한을 구분하며, GHES 인프라 제약을 고려한 단계별 롤아웃 계획이 필요합니다.
:::

## GitHub Security 스위트 및 라이선스 범위 이해

GitHub은 애플리케이션 보안 기능을 두 가지 모듈형 보안 제품(이전에는 **GitHub Advanced Security**, 즉 GHAS로 단독 번들 제공)을 통해 제공합니다.

- **GitHub Secret Protection**: 시크릿 스캐닝 경고, 푸시 보호(Push Protection), 지원되는 파트너 토큰의 유효성 검사, 사용자 지정 시크릿 패턴, AI 지원 일반 비밀번호 탐지를 포괄합니다.
- **GitHub Code Security**: CodeQL 및 서드파티 SARIF 코드 스캐닝, Copilot Autofix, Dependabot 보안 업데이트 및 자동 분류 규칙, Dependency Review 강제 적용을 포괄합니다.

두 스위트 모두 제품이 활성화된 **프라이빗 및 내부(internal) 리포지토리** 전반에서 최근 **90일** 동안의 **활성 커미터(active committers)** 수에 따라 라이선스 소비량을 산정합니다. 한 개발자가 동일한 엔터프라이즈 내에서 제품이 활성화된 5개의 프라이빗 리포지토리에 커밋하더라도 GitHub은 해당 개발자를 **단일(1개)** 라이선스 커미터 시트로 계산합니다. GitHub.com에서 **퍼블릭 리포지토리**는 유료 시트를 소비하지 않고 추가 라이선스 비용 없이 핵심 코드 스캐닝, 시크릿 스캐닝 및 종속성 보안 기능을 제공받습니다.

GitHub은 Code Security와 Secret Protection을 독립적으로 제공하므로, 엔터프라이즈는 **Secret Protection**을 모든 조직에 광범위하게 활성화하여 어디서나 자격 증명 유출을 차단하면서, **Code Security**는 고위험 애플리케이션 조직이나 단계적 롤아웃 웨이브에 범위를 지정하여 적용할 수 있습니다.

## 다계층 롤아웃 계층 구조: 엔터프라이즈, 조직 및 리포지토리

리포지토리를 한 번에 하나씩 롤아웃하면 구성 드리프트가 발생하고 새로 생성된 리포지토리가 보호되지 않은 상태로 남습니다. 대신 GitHub은 세 개의 중첩된 계층으로 관리를 구조화합니다.

1. **엔터프라이즈 수준**: 엔터프라이즈 소유자는 총 활성 커미터 소비량을 모니터링하고, **엔터프라이즈 보안 정책(enterprise security policies)**(조직이 Code Security 또는 Secret Protection을 활성화할 수 있는지 제어하거나 특정 조직에서 비활성화)을 정의하며, 멤버 조직에 게시할 수 있는 **엔터프라이즈 보안 구성(enterprise security configurations)**을 생성합니다.
2. **조직 수준**: 조직 소유자와 **Security Managers**는 모든 리포지토리, 선택된 리포지토리 그룹 또는 기본적으로 새로 생성되는 리포지토리에 걸쳐 **보안 구성(security configurations)**(예: *GitHub recommended* 또는 사용자 지정 구성)을 생성하거나 적용합니다. 또한 **Security Overview**에서 도입 현황, 경고 추세 및 적용 범위 격차를 추적합니다.
3. **리포지토리 수준**: 조직 또는 엔터프라이즈 보안 구성이 강제 적용(enforcement)을 통해 해당 설정을 명시적으로 잠그지 않는 한, 리포지토리 관리자가 기능을 활성화하거나 사용자 지정합니다(예: CodeQL을 기본 설정에서 고급 `.github/workflows/codeql.yml` 워크플로로 전환).

검증된 엔터프라이즈 롤아웃 순서는 4단계로 진행됩니다.

1. **기준 가시성 확보(1주차)**: 강제 적용 토글을 켜기 전에 대상 조직 전반에서 **Security Overview**와 종속성 그래프를 활성화하고, **Enterprise Settings > Billing**(또는 REST API)에서 활성 커미터 수를 추정합니다.
2. **푸시 시점 자격 증명 방어(2~3주차)**: 팀이 과거 시크릿 경고를 분류하는 동안 새 유출을 즉시 차단할 수 있도록 프라이빗 및 내부 리포지토리에 **Push Protection**이 포함된 **Secret Protection**을 먼저 롤아웃합니다.
3. **비차단 Code Security 파일럿(4~6주차)**: 병합 차단 규칙 집합 없이 파일럿 리포지토리에 **Code Security**(CodeQL **기본 설정** 및 `default` 쿼리 스위트로 시작)를 활성화하여 러너 용량과 Autofix 도입을 검증합니다.
4. **강제 적용 및 캠페인(7주차 이후)**: `main`에서 새로 유입된 High/Critical 경고를 차단하는 브랜치 **규칙 집합(rulesets)**을 연결하고, **위임된 경고 해제**를 활성화하며, 레거시 경고를 소진하기 위한 **보안 캠페인**을 시작합니다.

:::exam-lens 퍼블릭 vs. 프라이빗 리포지토리 동작
GH-500에서 가시성이 기능 가용성과 라이선싱을 어떻게 바꾸는지 기억하십시오. GitHub.com에서 **퍼블릭 리포지토리**는 유료 시트 없이 CodeQL 스캐닝, 시크릿 스캐닝, Dependency Review를 포함하는 반면, **프라이빗 및 내부 리포지토리**는 90일 활성 커미터당 유효한 **GitHub Code Security** 또는 **GitHub Secret Protection** 라이선스가 필요합니다. 또한 엔터프라이즈 Security Overview 및 사용자 지정 엔터프라이즈 거버넌스 규칙 집합과 같은 **엔터프라이즈 전용 기능**은 여전히 엔터프라이즈 라이선스 계층을 필요로 합니다.
:::

## GitHub Enterprise Cloud(GHEC)와 GitHub Enterprise Server(GHES) 비교

GHEC와 GHES 모두 동일한 핵심 CodeQL, Secret Protection 및 Dependabot 워크플로를 공유하지만, 자체 호스팅 GHES 환경에는 관리자가 보안 기능을 롤아웃하고 유지 관리하는 방식을 바꾸는 운영상 종속성이 존재합니다.

| 운영 기능 | GitHub Enterprise Cloud (GHEC) | GitHub Enterprise Server (GHES) |
|---|---|---|
| **Actions 러너 호스팅** | GitHub 호스팅 표준 및 대규모 러너 즉시 사용 가능 | CodeQL RAM/CPU에 맞춰 자체 호스팅 Actions 러너를 프로비저닝하고 크기를 조정해야 함 |
| **CodeQL CLI 및 쿼리 업데이트** | `github/codeql-action` 및 기본 설정을 통해 자동 업데이트 | 에어갭 네트워크에서는 주기적인 CodeQL 액션 번들 동기화 또는 오프라인 번들 업로드 필요 |
| **GitHub Advisory Database** | 자동으로 실시간 동기화 | **GitHub Connect**를 통해 동기화; 완전한 에어갭 어플라이언스에서는 수동 권고 번들 가져오기 필요 |
| **AI 기반 기능(Copilot Autofix, AI 시크릿 탐지)** | GitHub 클라우드 서비스를 통해 네이티브로 사용 가능(정책으로 활성화된 경우) | 지원되는 GHES 버전 및 클라우드 연결 / Copilot 통합 정책 필요; 엄격하게 에어갭된 오프라인 어플라이언스에서는 사용 불가 |
| **독립형 모듈형 SKU** | GitHub Code Security 및 Secret Protection을 독립적으로 사용 가능 | 최신 GHES 릴리스(3.17+)에서 지원; 이전 GHES 버전은 통합 GHAS 라이선싱 사용 |
| **시크릿 스캐닝 파트너 유효성 검사** | HTTPS를 통해 직접 활성화 | 외부 파트너 검증 엔드포인트에 도달하기 위한 아웃바운드 연결(또는 GitHub Connect / 프록시 규칙) 필요 |

**GHES**에서는 용량 계획이 가장 큰 단일 롤아웃 제약 사항입니다. 충분한 자체 호스팅 Actions 러너를 프로비저닝하지 않고 500개 리포지토리에 CodeQL 기본 설정을 동시에 활성화하면 빌드가 몇 시간 동안 대기열에 쌓입니다. 관리자는 조직 배치 단위로 롤아웃을 분산하고, 대규모 C++ 또는 Java 모노레포를 위해 충분한 RAM(최소 16 GB~32 GB)을 갖춘 자체 호스팅 러너를 구성하며, 아웃바운드 인터넷 액세스가 제한된 경우 러너 이미지나 내부 패키지 레지스트리에 CodeQL 번들을 미리 캐싱해야 합니다.

:::warning 에어갭 GHES 및 클라우드 의존 기능
GitHub.com으로의 아웃바운드 HTTPS 연결이 없는 격리 또는 에어갭 GHES 배포에서는 자동 **GitHub Connect** 동기화, 시크릿 스캐닝을 위한 실시간 **파트너 유효성 검사**, 클라우드 호스팅 **Copilot Autofix** 서비스가 외부 엔드포인트에 도달할 수 없습니다. 수동 CodeQL 번들 및 Advisory Database 동기화 일정을 계획하고, 에어갭 어플라이언스에서는 결정론적 CodeQL 분석과 내부 수정 가이드에 의존하십시오.
:::

## Security Overview로 롤아웃 범위 추적

조직 또는 엔터프라이즈 롤아웃 중 **Security Overview**가 중앙 제어 평면 역할을 합니다. **Organization > Security > Overview**(또는 **Enterprise > Code Security**)에서 Security Manager는 네 가지 주요 보기를 검사합니다.

- **Coverage 보기**: Code Security(CodeQL 기본 또는 고급 설정), Secret Protection, Push Protection, Dependabot 경고, Dependency Review가 활성화된 리포지토리와 비활성화된 리포지토리를 보여 줍니다.
- **Risk 보기**: 팀, 리포지토리 가시성, 심각도 또는 경고 경과 기간별로 필터링할 수 있는 세 가지 영역(`Code scanning`, `Secret scanning`, `Dependabot`) 전체의 열려 있는 경고 수를 표시합니다.
- **Alerts 보기**: Security Manager가 **보안 캠페인**을 시작하거나 시스템적 약점(예: 20개 프론트엔드 리포지토리 전반의 `CWE-79`)을 파악할 수 있도록 리포지토리 간 경고를 나열합니다.
- **Metrics / Enablement trends**: 시간 경과에 따른 경고 열림 vs. 닫힘 속도, 시크릿 푸시 보호 차단 및 우회율을 추적합니다.

```bash
# Check organization Code Security coverage summary via GitHub CLI
gh api /orgs/acme-mfg/code-security/configurations \
  --jq '.[] | {id, name, target_type, code_scanning_default_setup, secret_scanning, secret_scanning_push_protection}'
```

:::predict 확인 전 예측: 엔터프라이즈에 `org-web`(Secret Protection만 활성화됨)의 프라이빗 리포지토리에 커밋하는 300명의 개발자가 있고, 그중 동일한 100명의 개발자가 `org-core`(Secret Protection과 Code Security가 모두 활성화됨)의 프라이빗 리포지토리에도 커밋합니다. 엔터프라이즈 전체에서 **Secret Protection** 시트와 **Code Security** 시트는 각각 몇 개 소비됩니까?
엔터프라이즈는 **300개**의 Secret Protection 시트(중복되는 100명의 개발자를 이중 계산하지 않고 두 조직 전체의 고유 활성 커미터를 계산)와 **100개**의 Code Security 시트(Code Security가 활성화된 리포지토리에 커밋하는 개발자만 계산)를 소비합니다.
:::

글로벌 제조 롤아웃으로 돌아가면, 플랫폼 팀은 먼저 14개의 모든 GHEC 조직에 **Secret Protection**을 활성화하고, 파일럿 리포지토리에 **Code Security** 기본 설정을 단계적으로 배치하며, 에어갭 GHES 펌웨어 환경을 위해 전용 32 GB 자체 호스팅 Actions 러너와 함께 예약된 오프라인 CodeQL 및 Advisory Database 번들 가져오기를 구성합니다.
