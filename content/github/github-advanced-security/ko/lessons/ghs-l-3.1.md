---
id: ghs-l-3.1
exam: github-advanced-security
lang: ko
title: "Dependency graph, GitHub Advisory Database 및 SBOM 내보내기"
summary: "GitHub가 매니페스트, 잠금 파일 및 Dependency Submission API에서 dependency graph를 구축하는 방식, GitHub Advisory Database와 패키지를 대조하는 방식, 그리고 SPDX SBOM을 내보내는 방법을 이해합니다."
---

:::brief 엔터프라이즈 고객 조달 설문지
한 엔터프라이즈 헬스케어 고객이 계약 갱신 전에 Java 및 Node.js 백엔드 서비스에 대한 기계 판독 가능한 **Software Bill of Materials(SBOM)**를 요청했습니다. 릴리스 관리자가 Java 리포지토리에서 SBOM을 내보내자 `pom.xml`의 직접 패키지 14개만 나타나고 빌드 시 Maven이 가져오는 110개의 전이적(transitive) 라이브러리는 누락되었습니다. 반면 Node.js 서비스는 모든 중첩 종속성을 깔끔하게 내보냅니다. GitHub가 **dependency graph**(종속성 그래프)를 구축하는 방식을 이해하면 이 차이를 즉시 설명할 수 있습니다.
:::

## GitHub가 dependency graph를 구축하는 방식

**dependency graph**는 Dependabot alerts, Dependabot security updates, Dependency Review 및 SBOM 내보내기의 기반입니다. 모든 GitHub 플랜에서 사용할 수 있으며(퍼블릭 리포지토리는 기본 활성화, 프라이빗 리포지토리는 리포지토리 또는 조직 수준에서 옵트인), 리포지토리의 **기본 브랜치**에 대한 두 가지 관계를 추적합니다.

- **Dependencies(종속성)**: 리포지토리가 의존하는 업스트림 에코시스템, 라이브러리 및 GitHub Actions 워크플로.
- **Dependents(피종속 항목)**: 해당 리포지토리에 의존하는 GitHub의 퍼블릭 또는 인터널 리포지토리와 패키지(패키지가 게시되고 추적될 때 표시됨).

GitHub는 세 가지 고유한 입력 메커니즘을 사용하여 dependency graph를 채우며, 각 메커니즘은 **직접(direct)** 패키지 대 **전이적(transitive/간접)** 패키지에 대해 서로 다른 수준의 가시성을 제공합니다.

| 입력 소스 | 일반적 파일 또는 메커니즘 | 직접 종속성 | 전이적 종속성 | 정확한 고정 버전 |
|---|---|---|---|---|
| **매니페스트 파일만** | `package.json`, `pom.xml`, `requirements.txt`, `pyproject.toml` | 예 | 아니요 (잠금 파일 또는 빌드 제출이 없는 한) | 종종 버전 범위(`^4.18.0`) |
| **잠금 파일(Lockfiles)** | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `go.sum`, `Cargo.lock`, `poetry.lock` | 예 | 예 | 예 (정확히 해석된 버전) |
| **Dependency Submission API** | 빌드 시점에 종속성 스냅샷을 게시하는 CI 워크플로 또는 빌드 도구(Maven/Gradle 플러그인, Go/C++ 탐지기) | 예 | 예 (실제 빌드 중 해석됨) | 예 (빌드 플래그 및 OS 매트릭스 반영) |

`pom.xml`은 직접 종속성만 선언하고 커밋되는 표준 잠금 파일이 없기 때문에, GitHub의 정적 파서만으로는 해당 14개의 직접 Java 아티팩트만 확인됩니다. Maven 또는 Gradle 종속성 제출 액션(또는 GitHub Code Security에서 지원되는 에코시스템용 **자동 종속성 제출**)을 사용하는 GitHub Actions 워크플로를 실행하면 빌드 중 전체 Maven 종속성 트리를 해석하고 GitHub의 **Dependency Submission API**에 스냅샷을 제출하여 110개의 전이적 종속성을 모두 그래프에 가져옵니다.

:::exam-lens 잠금 파일과 빌드 스냅샷이 경고 정확도를 결정하는 이유
GH-500 시나리오는 Node.js나 Go 리포지토리가 취약한 전이적 라이브러리에 대한 Dependabot 경고를 받는 반면 Maven 또는 Gradle 리포지토리는 전이적 취약점을 놓치는 이유를 자주 묻습니다. `package-lock.json`이나 `go.sum`의 정적 구문 분석은 전이적 패키지를 자동으로 드러내는 반면, 커밋된 잠금 파일이 없는 에코시스템(Maven, Gradle 또는 C/C++ 빌드 등)은 전이적 종속성을 포착하기 위해 CI 빌드 중 **Dependency Submission API**가 필요합니다.
:::

## GitHub Advisory Database에서 패키지 매칭

dependency graph가 패키지 좌표(에코시스템, 패키지 이름, 버전)를 파악하면 GitHub는 이를 **GitHub Advisory Database**와 지속적으로 교차 참조합니다. 단순한 원시 CVE 피드와 달리 GitHub Advisory Database는 검증된 여러 인텔리전스 스트림을 결합합니다.

1. **GitHub 검토 권고(GitHub-reviewed advisories)**: 검증된 패키지 이름, 정확한 영향 버전 범위, 패치된 버전, CVSS 점수, CWE 분류, 그리고 표준 **CVE** ID와 함께 제공되는 에코시스템별 **GHSA** 식별자를 포함하여 GitHub 보안 연구원이 큐레이션합니다.
2. **NVD(National Vulnerability Database) 및 벤더 권고**: 지원되는 패키지 에코시스템(`npm`, `pip`, `maven`, `nuget`, `rubygems`, `go`, `cargo`, `composer`, `pub`, `actions` 등)에 매핑됩니다.
3. **악성코드 권고(Malware advisories)**: 퍼블릭 레지스트리에 게시된 악성 패키지를 표시하는 항목으로, 팀이 즉시 제거할 수 있도록 보통 critical 심각도가 할당됩니다.

GitHub가 데이터베이스에 권고를 추가하거나 업데이트할 때마다, 또는 기본 브랜치로의 푸시가 매니페스트, 잠금 파일 또는 제출된 종속성 스냅샷을 수정할 때마다 Dependabot은 예약된 CI 작업을 기다리지 않고 dependency graph를 다시 평가합니다.

:::warning 포크 및 벤더링된 코드의 한계
dependency graph는 인식된 패키지 매니페스트, 잠금 파일, GitHub Actions 워크플로 파일(`.github/workflows/*.yml`) 및 Dependency Submission API 스냅샷을 구문 분석합니다. 팀이 매니페스트나 빌드 스냅샷 없이 타사 C 라이브러리나 JavaScript 번들을 `vendor/`에 직접 복사하면 dependency graph는 해당 벤더링된 사본을 자동으로 인벤토리에 넣지 **않습니다**.
:::

## SPDX Software Bills of Materials(SBOM) 내보내기

Executive Order 14028, FDA 의료기기 지침, 엔터프라이즈 조달 설문지 같은 규정 준수 표준은 점점 더 기계 판독 가능한 **SBOM**을 요구하고 있습니다. GitHub는 리포지토리 UI(**Insights** -> **Dependency graph** -> **Export SBOM**) 또는 REST API를 통해 모든 리포지토리의 dependency graph를 업계 표준 **SPDX**(System Package Data Exchange) JSON 형식으로 직접 내보냅니다.

내보낸 각 SPDX 문서에는 다음이 포함됩니다.

- **문서 메타데이터**: `spdxVersion` (`SPDX-2.3`), 생성 타임스탬프, 생성 도구 (`GitHub.com-Dependency-Graph`) 및 문서 네임스페이스.
- **Packages 배열**: 추적된 모든 종속성과 그 이름, 해석된 `versionInfo`, 선언/탐지된 `licenseConcluded` 또는 `licenseDeclared`(레지스트리 메타데이터에서 사용 가능한 경우), 그리고 **Package URL(`purl`)** 외부 참조(예: `pkg:npm/express@4.19.2`).
- **Relationships**: 루트 리포지토리 패키지를 직접 및 전이적 구성 요소에 연결하는 `DESCRIBES` 및 `DEPENDS_ON` 엣지.

SBOM은 기반이 되는 dependency graph만큼만 완전하다는 점을 기억하세요. 리포지토리에 잠금 파일이나 빌드 시점 종속성 제출이 빠져 있으면 내보낸 SPDX JSON에서도 전이적 구성 요소가 누락됩니다. SBOM을 내보내면 조달 및 인시던트 대응 팀은 제로데이 공개 시 과거 태그를 다시 복제하거나 이전 컨테이너 이미지를 다시 빌드하지 않고도 보관된 모든 릴리스 SBOM에서 새로 영향을 받은 패키지 이름과 버전을 오프라인으로 검색할 수 있는 특정 시점의 인벤토리를 확보하게 됩니다. 엔터프라이즈 포트폴리오 전반에서 SBOM 완전성을 평가할 때는 모든 컴파일 서비스가 릴리스 태깅 전에 스냅샷을 생성하는지 확인하세요.

:::predict 확인 전에 예측해 보기: 리포지토리가 잠금 파일 없이 고정되지 않은 `>=` 범위의 `requirements.txt`를 사용하고 있으며 `Dependabot`이 활성화되어 있습니다. GitHub가 SPDX SBOM을 내보낼 수 있으며, 내보낸 `packages` 목록 내부에는 어떤 한계가 나타납니까?
정적 매니페스트 파서가 여전히 직접 종속성을 채우기 때문에 GitHub는 `requirements.txt`에서 SPDX JSON SBOM을 내보낼 수 **있습니다**. 그러나 잠금 파일이나 Dependency Submission API 빌드 스냅샷이 없으므로 SBOM에는 정확히 해석된 버전과 **전이적** Python 종속성 대신 선언된 제약 조건 문자열이 포함된 **직접** 패키지만 나열됩니다.
:::

## CLI로 dependency graph 검사 및 SBOM 내보내기

플랫폼 및 릴리스 엔지니어는 태그가 지정된 모든 릴리스가 검증된 SPDX 아티팩트를 보관하도록 `gh api`를 사용하여 릴리스 파이프라인 전반의 SBOM 수집을 자동화합니다.

```bash
# Export a repository's current dependency graph as SPDX JSON
gh api /repos/octo-health/patient-portal/dependency-graph/sbom > sbom-patient-portal.spdx.json

# Summarize package count and sample PURLs from the exported SPDX SBOM
jq '{
  spdxVersion: .sbdxVersion // .sbom.spdxVersion,
  name: .sbom.name,
  packageCount: (.sbom.packages | length),
  samplePackages: (.sbom.packages[:5] | map({name: .name, version: .versionInfo, license: .licenseConcluded}))
}' sbom-patient-portal.spdx.json

# Check whether automatic dependency graph is enabled via repository metadata
gh api repos/octo-health/patient-portal \
  --jq '{dependency_graph: .security_and_analysis.dependency_graph.status}'
```

REST 엔드포인트 `/repos/{owner}/{repo}/dependency-graph/sbom`은 최상위 `.sbom` 개체 아래에 SPDX 페이로드를 감싸서 반환합니다. 릴리스 자동화에서 `.sbom`의 래핑을 풀면 다운스트림 규정 준수 스캐너나 고객 제공 포털에 바로 사용할 수 있는 독립형 SPDX 2.3 JSON 문서가 생성됩니다.

## 헬스케어 조달 SBOM 격차 해소

계약 갱신 전에 Node.js 및 Java 서비스 모두에 대해 완전한 SBOM을 제공하려면 다음과 같이 조치합니다.

- **Node.js 서비스**: `main`에 `package-lock.json`을 커밋하고 동기화된 상태로 유지합니다. GitHub의 네이티브 파서가 이미 SPDX 내보내기에서 직접 및 전이적 npm 패키지를 모두 포착합니다.
- **Java 서비스**: CI 빌드 중에 Maven 종속성 트리를 해석하고 **Dependency Submission API**를 통해 스냅샷을 게시하는 GitHub Actions 워크플로 단계를 추가합니다(또는 GitHub Code Security를 사용하는 경우 Java용 자동 종속성 제출 활성화).
- **릴리스 아카이빙**: 릴리스 워크플로에서 `gh api /repos/{owner}/{repo}/dependency-graph/sbom`을 실행하여 서명된 빌드 아티팩트와 함께 완전한 `.sbom` SPDX JSON을 저장합니다.
