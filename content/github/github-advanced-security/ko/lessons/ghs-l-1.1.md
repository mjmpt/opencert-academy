---
id: ghs-l-1.1
exam: github-advanced-security
lang: ko
title: "GitHub Security 제품군, 라이선스 계층 및 스캐닝 아키텍처"
summary: "기본 GitHub 플랜 기능과 GitHub Secret Protection 및 GitHub Code Security를 구분하고, 활성 커미터(active committer) 라이선스 방식과 스캐닝 워크로드 실행 위치를 이해합니다."
---

:::brief 월요일 오전 조달 및 감사 검토
핀테크 기업의 엔지니어링 디렉터가 180개의 프라이빗 리포지토리와 12개의 퍼블릭 SDK 리포지토리를 GitHub Enterprise Cloud로 마이그레이션하고 있습니다. 재무팀은 유료 추가 기능 라이선스를 실제로 시크릿 차단과 CodeQL 분석이 필요한 팀으로 제한하려 하고, 규정 준수팀은 모든 Security 탭 기능이 기본 Enterprise 시트 요금에 자동 포함된다고 생각하고 있습니다. 리포지토리에 보안 구성을 할당하기 전에, 모든 GitHub 플랜에서 기본으로 실행되는 기능과 GitHub Secret Protection 또는 GitHub Code Security가 필요한 기능을 명확히 구분해야 합니다.
:::

## GitHub의 보안 기능 패키징 방식

GitHub는 보안 카탈로그를 모든 GitHub 플랜에 포함된 기본 기능, **GitHub Secret Protection**, **GitHub Code Security**의 세 계층으로 구분합니다. 과거에는 조직이 GitHub Advanced Security(GHAS)라는 단일 번들 라이선스를 구매했습니다. 현재 제품 패키징에서는 GitHub가 시크릿 보안과 애플리케이션 코드 보안을 GitHub Team 및 GitHub Enterprise Cloud 조직용 두 개의 독립 제품으로 분리하는 한편, GitHub.com의 퍼블릭 리포지토리에 대해서는 많은 스캐닝 기능을 계속 무료로 제공합니다.

기본 기능과 유료 제품군 간의 경계를 이해하면 리포지토리 온보딩 중 아키텍처 오류를 방지할 수 있습니다. `SECURITY.md` 보안 정책, **dependency graph**(종속성 그래프), **Dependabot alerts**, **Dependabot security updates**, **Dependabot version updates** 같은 기본 기능은 GitHub Free, GitHub Team, GitHub Enterprise의 프라이빗 리포지토리를 포함한 모든 GitHub 플랜에서 작동합니다. Dependabot 취약점 경고나 자동화된 보안 업데이트 풀 리퀘스트를 받기 위해 유료 Advanced Security 제품을 구매할 필요는 없습니다.

**GitHub Secret Protection**은 프라이빗 및 인터널 리포지토리의 자격 증명 유출 방지 및 탐지를 담당합니다. Git 기록, 이슈, 풀 리퀘스트, 토론 및 위키 전반에 걸친 secret scanning과 함께 push protection, 파트너 유효성 검사, 일반 패턴 탐지, AI 기반 시크릿 탐지, 사용자 지정 정규식 패턴, 위임된 우회 워크플로를 제공합니다. **GitHub Code Security**는 CodeQL 코드 스캐닝, 타사 SARIF 업로드, 코드 스캐닝 경고를 위한 Copilot Autofix, 풀 리퀘스트의 **dependency review**(종속성 검토), 사용자 지정 자동 트리아지 규칙과 같은 고급 Dependabot 기능을 포함하여 취약점 발견과 공급망 적용을 담당합니다.

| 기능 | 모든 GitHub 플랜 (퍼블릭 및 프라이빗) | GitHub.com 퍼블릭 리포지토리 (무료) | GitHub Secret Protection | GitHub Code Security |
|---|---|---|---|---|
| **보안 정책 (`SECURITY.md`) 및 권고** | 포함 | 포함 | 포함 | 포함 |
| **Dependency graph 및 Dependabot alerts** | 포함 | 포함 | 포함 | 포함 |
| **Dependabot security 및 version updates** | 포함 | 포함 | 포함 | 포함 |
| **Secret scanning 경고 및 push protection** | 퍼블릭만 | 포함 | 포함 (프라이빗/인터널) | 미포함 |
| **사용자 지정 시크릿 패턴 및 위임된 우회** | 퍼블릭(제한됨) / 유료 조직 | 부분 지원 | 포함 | 미포함 |
| **CodeQL 코드 스캐닝 및 SARIF 업로드** | 퍼블릭만 | 포함 | 미포함 | 포함 (프라이빗/인터널) |
| **Dependency review 및 PR 강제 적용** | 퍼블릭만 | 포함 | 미포함 | 포함 (프라이빗/인터널) |
| **Security Overview 대시보드 및 캠페인** | 위험 평가만 | 해당 없음 | 시크릿 보기 및 캠페인 | 코드 및 공급망 보기 및 캠페인 |

:::exam-lens GH-500에서 제품 경계 식별하기
시험 시나리오는 특정 요구 사항에 **GitHub Secret Protection**이 필요한지, **GitHub Code Security**가 필요한지, 아니면 추가 라이선스가 전혀 필요하지 않은지를 자주 묻습니다. 프라이빗 리포지토리에 종속성 취약점 경고와 자동 버전 업데이트만 필요하다면 기본 Dependabot이 모든 플랜에서 처리합니다. 프라이빗 리포지토리에서 풀 리퀘스트 dependency review 검사, CodeQL SAST 또는 SARIF 수집을 원한다면 **GitHub Code Security**가 필요합니다. 하드코딩된 토큰이 프라이빗 브랜치에 들어오기 전에 차단하려면 **GitHub Secret Protection**이 필요합니다.
:::

## 리포지토리 가시성과 라이선스 메커니즘

리포지토리 가시성은 활성화되는 기능과 유료 라이선스 소비 여부를 직접 결정합니다. GitHub.com에서 퍼블릭 리포지토리는 유료 추가 시트를 소비하지 않고도 CodeQL 분석, dependency review, secret scanning 경고를 받습니다. 또한 GitHub는 모든 퍼블릭 리포지토리와 퍼블릭 gist에서 파트너 secret scanning을 자동으로 실행하여 공개 환경에 키가 유출될 때 자격 증명 공급자에게 알리며, 사용자는 퍼블릭 리포지토리에 대한 개인 푸시에 대해 기본적으로 push protection이 활성화되어 있습니다.

GitHub Team 또는 GitHub Enterprise Cloud 조직 내 프라이빗 및 인터널 리포지토리의 경우, GitHub는 **활성 커미터(active committer)**당 **GitHub Secret Protection** 및 **GitHub Code Security** 비용을 청구합니다. 활성 커미터는 지난 90일 동안 해당 제품이 활성화된 하나 이상의 리포지토리에 푸시된 커밋을 작성한 사용자입니다. 동일한 엔터프라이즈 내에서 보호되는 10개의 리포지토리에 커밋하는 단일 개발자는 자신이 건드린 각 활성화 제품에 대해 라이선스 하나만 소비합니다. 반대로 리포지토리를 보관하거나 기능을 비활성화하면 90일 슬라이딩 윈도우가 지난 후 새 커밋이 활성 커미터 합계에 집계되지 않으며, 코드를 푸시하지 않고 경고만 검사하는 읽기 전용 검토자, 이슈 댓글 작성자 및 보안 관리자는 커미터 시트를 소비하지 않습니다.

조직은 라이선스를 구매하기 전에 조직 Security 탭에서 무료 **Secret risk assessment**(시크릿 위험 평가)을 실행할 수도 있습니다. 이 평가는 액세스 가능한 리포지토리를 스캔하여 지속적인 push protection이나 경고 워크플로를 활성화하지 않고도 노출된 과거 시크릿의 규모를 보고하므로, 리더십이 라이선스 예산을 산정할 때 구체적인 근거를 제공합니다.

:::warning 봇과 다중 이메일 별칭으로 인한 라이선스 예상 초과
활성 커미터 집계는 GitHub 계정에 연결된 고유한 Git 커밋 작성자 이메일 주소(또는 엔터프라이즈 시트를 계산할 때 연결되지 않은 커밋 이메일)를 추적합니다. 별도의 작성자 이메일로 버전 업데이트를 푸시하는 자동화 CI 봇이나, 로컬 Git 구성에서 확인되지 않은 개인 이메일 주소로 푸시하는 개발자는 GitHub 사용자 계정에 매핑하거나 통합하지 않으면 활성 커미터 소비량을 부풀릴 수 있습니다.
:::

## 스캐닝 엔진이 실행되는 위치

GHAS 기능은 모두 동일한 컴퓨팅 환경에서 실행되지 않습니다. **GitHub 관리형 서비스 스캔**과 **러너에서 실행되는 CI 작업**을 구분하면, 어떤 기능은 설정을 켜자마자 몇 초 만에 작동하는 반면 다른 기능은 왜 워크플로 시간과 빌드 도구가 필요한지 설명할 수 있습니다.

1. **GitHub 호스팅 플랫폼 서비스**: dependency graph 파서, GitHub Advisory Database와 대조하는 Dependabot 경고 매칭, Dependabot 풀 리퀘스트 생성, 커밋과 비코드 영역(이슈, PR, 위키, 토론) 전반의 secret scanning, 그리고 push protection 사전 수신(pre-receive) 검사는 GitHub의 관리형 인프라에서 직접 실행됩니다. Push protection은 원격 참조를 업데이트하기 전에 `git push` 중 들어오는 Git 개체를 동기식으로 평가하므로 GitHub Actions 워크플로 대기 시간을 추가하지 않으며 `.github/workflows/*.yml` 파일도 필요하지 않습니다.
2. **GitHub Actions 및 외부 CI 러너**: **CodeQL 코드 스캐닝**(기본 설정 및 고급 설정 모두), **SARIF** 파일을 출력하는 타사 정적 분석 도구, **Dependency Review Action**(`actions/dependency-review-action`), 빌드 시점 **Dependency Submission API** 스냅샷은 CI 러너 내부에서 실행됩니다. Java, C#, C/C++, Go, Swift 같은 컴파일 언어는 추출기가 컴파일러 호출을 추적할 수 있도록 CodeQL 분석 중 전체 빌드 단계가 필요한 경우가 많아 Actions 분(minute) 또는 자체 호스팅 러너 용량을 소비합니다.

:::predict 확인 전에 예측해 보기: 한 조직이 프라이빗 모노레포에 GitHub Secret Protection을 활성화했는데, 개발자가 `.github/workflows/` 파일이 생성되지 않은 이유와 스캔이 월별 GitHub Actions 러너 분을 소비하는지 묻습니다. 정확한 답변은 무엇입니까?
Secret scanning과 push protection은 GitHub Actions 워크플로가 아니라 **GitHub 플랫폼 서비스**로 실행됩니다. 워크플로 YAML 파일이 필요하지 않으며, secret scanning 및 push protection 검사는 GitHub Actions 분을 전혀 소비하지 않습니다. 반면 CodeQL 기본/고급 설정이나 Dependency Review Action을 활성화하면 GitHub Actions 러너(또는 외부 CI)에서 작업이 실행되어 러너 용량을 소비합니다.
:::

## GitHub CLI로 보안 상태 검사하기

관리자는 조직 전체 정책을 적용하기 전에 `gh` CLI와 REST API를 사용하여 리포지토리 가시성, 플랜 기능 및 현재 보안 활성화 상태를 프로그래밍 방식으로 감사합니다. 아래 명령은 조직의 리포지토리 보안 설정을 검사하고 단일 리포지토리의 구성을 업데이트합니다.

```bash
# Inspect security_and_analysis status for a repository
gh api repos/octo-fintech/payments-api \
  --jq '{visibility: .visibility, security_and_analysis: .security_and_analysis}'

# Check whether vulnerability alerts (Dependabot alerts) are active (HTTP 204 = enabled, 404 = disabled)
gh api -i repos/octo-fintech/payments-api/vulnerability-alerts

# Enable secret scanning and push protection on a private repository via REST API
gh api --method PATCH repos/octo-fintech/payments-api \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled'
```

`repos/{owner}/{repo}`의 JSON 응답에서 `security_and_analysis` 개체는 `secret_scanning`, `secret_scanning_push_protection`, `secret_scanning_non_provider_patterns`, `secret_scanning_ai_detection`, `dependabot_security_updates` 같은 개별 키를 노출합니다. Dependabot alerts는 유료 Advanced Security 제품이 아니라 기본 플랫폼 계층에 속하기 때문에, `vulnerability-alerts`는 활성화되었을 때 `204 No Content`를 반환하는 별도의 전용 엔드포인트를 사용합니다.

## 월요일 조달 검토 해결

이 아키텍처를 핀테크 마이그레이션에 적용하면 재무팀과 규정 준수팀에 명확한 배포 계획을 제시할 수 있습니다.

- **12개 퍼블릭 SDK 리포지토리**: GitHub.com의 퍼블릭 리포지토리는 추가 비용 없이 CodeQL, dependency review, secret scanning을 제공하므로 유료 라이선스를 할당하지 않은 상태로 둡니다.
- **180개 전체 프라이빗 리포지토리**: 추가 라이선스 비용 없이 전체 조직에 기본 Dependabot alerts와 Dependabot security updates를 활성화합니다.
- **클라우드 키, 결제 토큰 또는 규제 대상 코드를 보유한 프라이빗 리포지토리**: 푸시 시점에 하드코딩된 자격 증명을 차단하려면 **GitHub Secret Protection**을 적용하고, 팀에 CodeQL SAST 및 풀 리퀘스트 dependency review 게이트가 필요한 경우 **GitHub Code Security**를 적용합니다.
- **러너 용량 계획**: push protection, secret scanning, Dependabot alerts는 GitHub 네이티브 플랫폼 인프라에 맡기면서, CodeQL 빌드와 `dependency-review-action` 검사를 위한 GitHub Actions 분 또는 자체 호스팅 러너 예산을 별도로 편성합니다.
