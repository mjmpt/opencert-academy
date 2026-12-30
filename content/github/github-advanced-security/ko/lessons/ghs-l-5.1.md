---
id: ghs-l-5.1
exam: github-advanced-security
lang: ko
title: "CVE, CWE 및 GitHub Advisory Database 수정 워크플로 매핑"
summary: "CVE, CWE, GHSA 식별자를 구분하고, 검토된 GitHub Advisory Database 메타데이터를 분류에 활용하며, 임시 프라이빗 포크를 통해 리포지토리 보안 권고를 조율합니다."
---

:::brief 잘못 분류된 보안 권고에 대한 인시던트 사후 분석
분기별 취약점 검토 중 한 애플리케이션 보안 팀이 같은 날 두 개의 경고를 받습니다. 하나는 Java 로깅 종속성의 `GHSA-jfh8-c2jp-5v3q`(`CVE-2021-44228`)를 참조하는 Dependabot 경고이고, 다른 하나는 내부 직렬화 헬퍼에서 `CWE-502`(`java/unsafe-deserialization`)로 태그된 CodeQL 경고입니다. 주니어 엔지니어들은 내부 헬퍼에 대한 CVE 패치를 찾으려 하고, CVE ID만 중요하다고 여겨 GHSA 식별자를 무시합니다. 약점 유형(weakness class)과 공개된 패키지 취약점을 구분하면 두 수정 트랙을 즉시 정렬할 수 있습니다.
:::

## CVE, CWE 및 GHSA 식별자 구분

GitHub Code Security와 Supply Chain Security 전반의 보안 경고는 세 가지 상호 보완적 분류 표준에 의존합니다. 이를 서로 바꿀 수 있는 동일한 개념으로 취급하면 라이브러리 업그레이드와 자사(first-party) 소스 패치 간에 수정 작업을 라우팅할 때 지연이 발생합니다.

- **CVE(Common Vulnerabilities and Exposures)**: CVE Numbering Authority(CNA)가 **특정 공개 소프트웨어 패키지 또는 제품의 특정 취약점**에 할당하는 표준화된 식별자(예: `CVE-2024-3094`)입니다. Dependabot 경고와 서드파티 컨테이너 스캐너는 공급업체나 메인테이너가 패치된 패키지 버전을 릴리스하기 때문에 CVE를 참조합니다.
- **CWE(Common Weakness Enumeration)**: **근본적인 소프트웨어 약점 유형**의 분류 체계입니다(예: SQL Injection의 `CWE-89`, Cross-Site Scripting의 `CWE-79`, 신뢰할 수 없는 데이터의 역직렬화인 `CWE-502`). 자사 사용자 지정 애플리케이션 코드에는 공개 CVE가 거의 없으므로 CodeQL 규칙은 경고에 CWE ID를 태그합니다. 개발자는 업스트림 패키지를 올리는 대신 코드 패턴을 직접 수정합니다.
- **GHSA(GitHub Security Advisory)**: **GitHub Advisory Database** 내부의 GitHub 네이티브 식별자(예: `GHSA-xxxx-xxxx-xxxx`)입니다. GitHub이 추적하는 모든 패키지 권고에는 CVE 발행 여부와 관계없이 GHSA ID가 부여됩니다. 많은 권고에는 GHSA ID와 매핑된 CVE ID가 모두 포함되며, 결함 범주를 설명하는 CWE 태그도 함께 제공됩니다.

| 식별자 | 범위 | 주요 GitHub 소스 | 일반적 수정 조치 |
|---|---|---|---|
| **CVE** | 릴리스된 서드파티 또는 오픈소스 아티팩트의 특정 결함 | Dependabot 경고, Advisory Database | 종속성을 패치된 버전으로 업그레이드하거나 공급업체 해결 방법 적용 |
| **CWE** | 언어 전반에 걸친 일반적 코딩 약점 패턴 | CodeQL 경고, SARIF 규칙, 권고 메타데이터 | 자사 코드 리팩터링(쿼리 매개변수화, 입력 검증, 안전하지 않은 싱크 제거) |
| **GHSA** | GitHub Advisory Database의 정식 권고 레코드 | Dependabot 경고, Repository Security Advisories | 에코시스템 영향 범위, 패치된 버전, CVSS/EPSS 컨텍스트 추적 |

:::exam-lens 식별자를 GitHub 도구에 매핑
GH-500 문제에서 사용자 지정 애플리케이션 코드에 연결된 **CWE** 태그는 **CodeQL / Code Security** 수정(코드 편집 및 Autofix)을 가리킵니다. 매니페스트 또는 잠금 파일(`pom.xml`, `package-lock.json`)에 매핑된 **CVE** 또는 **GHSA** 레코드는 **Dependabot / Supply Chain Security**(버전 업그레이드 및 보안 업데이트)를 가리킵니다.
:::

## GitHub Advisory Database 내부 구조

**GitHub Advisory Database**는 National Vulnerability Database(NVD), 에코시스템 피드(npm, PyPI, Maven, NuGet, RubyGems, Go, Rust, Composer, Actions, Swift, Erlang 등), 메인테이너가 게시한 리포지토리 권고, GitHub 보안 큐레이션 팀으로부터 취약점 인텔리전스를 집계합니다.

GitHub은 글로벌 권고를 두 계층으로 나눕니다.

1. **GitHub 검토 권고(GitHub-reviewed advisories)**: GitHub 보안 분석가가 정확성, 정확한 영향 시맨틱 버전 범위, 패치된 버전, CWE 매핑 및 CVSS 점수를 검증하고 큐레이션합니다. **종속성 그래프(dependency graph)를 사용하는 리포지토리에서 Dependabot 경고를 생성하는 것은 GitHub 검토 권고뿐입니다.** 이러한 큐레이션은 검증되지 않은 노이즈가 많은 피드가 엔지니어링 팀에 오탐 경고를 쏟아내는 것을 방지합니다.
2. **미검토 권고(Unreviewed advisories)**: NVD 같은 외부 소스에서 자동으로 가져온 항목(종종 비에코시스템 소프트웨어, OS 패키지 또는 불완전한 버전 메타데이터 포함)으로 GitHub 분석가 검토가 아직 완료되지 않은 상태입니다. 위협 인텔리전스를 위해 글로벌 데이터베이스와 API에서 검색할 수는 있지만 자동으로 Dependabot 경고를 발생시키지는 않습니다.

각 검토된 권고는 구조화된 수정 컨텍스트를 제공합니다.

- **에코시스템 및 패키지 좌표**(예: `npm`, `maven`, `pip`, `go`)와 정확한 **영향 버전 범위** 및 **최초 패치 버전(first patched version)**
- **CVSS 벡터 및 심각도**(`Critical`, `High`, `Medium`, `Low`): Dependabot에서는 **EPSS(Exploit Prediction Scoring System)** 확률과 **알려진 악용 취약점(known exploited vulnerability)** 컨텍스트로 보완되어 팀이 발생 가능성이 낮은 이론적 문제보다 도달 가능하고 활발히 악용되는 결함을 우선시하도록 돕습니다.
- **악성코드(Malware) 분류**: GitHub 검토 권고는 악성 패키지에도 플래그를 지정합니다(종종 기존 CVE를 기다리지 않고 직접 GHSA ID를 할당). 이를 통해 팀이 무해한 패치 업그레이드를 찾는 대신 손상된 종속성을 즉시 제거하도록 안내합니다.

```bash
# Query a reviewed advisory directly with the GitHub CLI
gh api /advisories/GHSA-jfh8-c2jp-5v3q \
  --jq '{ghsa_id, cve_id, severity, cwes: [.cwes[].cwe_id], vulnerabilities: [.vulnerabilities[] | {package: .package.name, patched: .first_patched_version}]}'
```

## 경고와 권고 전반의 종단 간 수정 워크플로

취약점을 일관되게 해결하려면 프라이빗 리포지토리와 업스트림 오픈소스 프로젝트 전반에서 탐지 신호를 조율된 수정 사항에 연결해야 합니다.

**내부 자사 코드 및 다운스트림 소비자**의 경우 팀은 4단계 통합 수정 루프를 따릅니다.

1. **탐지 및 보강**: 리포지토리 **Security** 탭과 조직 **Security Overview** 내부에서 CodeQL 경고(CWE 태그 자사 결함), Dependabot 경고(GHSA/CVE 종속성 노출), Secret Protection 경고를 결합합니다.
2. **컨텍스트화**: 종속성의 경우 취약한 패키지가 프로덕션 런타임 종속성에 있는지 개발 전용 테스트 도구(`scope`)에 있는지 확인하고, EPSS 악용 가능성을 점검하며, 패치된 버전이 존재하는지 검증합니다. CodeQL 결과의 경우 **Show paths** 데이터 흐름 그래프를 소스에서 싱크까지 추적합니다.
3. **수정**: Dependabot 보안 업데이트(`first_patched_version`으로 올리는 자동화된 Pull Request)를 적용하거나, CodeQL CWE 결과에 대해 Copilot Autofix / 수동 코드 리팩터링을 적용합니다.
4. **검증 및 종료**: CI 테스트와 Code Security PR 검사가 통과되면 병합하고, 기본 브랜치에서 경고가 `fixed`로 전환되었는지 확인합니다.

조직이 **오픈소스 패키지 또는 공유 내부 라이브러리를 유지 관리**하면서 취약점 보고를 받은 경우, 패치되지 않은 버그를 공개 이슈에 게시하면 수정 사항이 나오기 전에 다운스트림 사용자가 노출됩니다. 대신 GitHub은 **Repository Security Advisories**와 **Private Vulnerability Reporting**을 제공합니다.

1. **Private Vulnerability Reporting 활성화**: 외부 연구자가 공개 GitHub 이슈를 여는 대신 **Security > Advisories** 아래에서 구조화된 초안 권고를 비공개로 제출할 수 있도록 허용합니다.
2. **임시 프라이빗 포크(temporary private fork)에서 협업**: 메인테이너는 초안 권고에서 직접 **임시 프라이빗 포크**를 엽니다. 협업자들은 공개 리포지토리에 커밋이나 브랜치 이름을 유출하지 않고 비공개로 패치를 개발, 테스트 및 동료 검토합니다.
3. **CVE 요청(승인된 CNA인 경우)**: 메인테이너는 공개 전에 초안 권고 양식 내에서 GitHub(CNA 역할 수행)으로부터 직접 CVE 식별자를 요청할 수 있습니다.
4. **게시 및 다운스트림 경고 트리거**: 프라이빗 포크를 공개 리포지토리에 병합하고 **Publish advisory**를 클릭하면 수정 사항이 공개되고, **GHSA**가 GitHub Advisory Database에 게시되며, GitHub이 레코드를 검토한 후 Dependabot 경고를 통해 다운스트림 리포지토리에 자동으로 알립니다.

:::warning 권고 조율 전에 공개 PR로 제로데이 패치 노출 금지
패치된 버전을 릴리스하거나 보안 권고를 준비하기 전에 "Fix SQL injection in auth middleware"라는 제목의 공개 Pull Request를 열면 공개 커밋 스트림을 스캔하는 공격자에게 정보가 노출됩니다. 패치된 아티팩트를 배포할 준비가 될 때까지 초안 Repository Security Advisory에 연결된 **임시 프라이빗 포크**를 사용하십시오.
:::

:::predict 확인 전 예측: 한 연구자가 Private Vulnerability Reporting을 통해 공개 npm 라이브러리의 치명적 취약점을 보고했습니다. 초안 권고에서 임시 프라이빗 포크를 생성하고 거기에 수정 사항을 푸시했습니다. 초대받지 않은 리포지토리 포크나 공개 기여자가 해당 임시 프라이빗 포크의 커밋을 볼 수 있습니까?
**아니요.** 임시 프라이빗 포크는 리포지토리 관리자, 권고 권한이 있는 보안 관리자 및 해당 초안 권고에 명시적으로 초대된 협업자에게만 표시됩니다. 권고를 병합하고 게시할 때까지 그 커밋은 공개 포크와 커밋 피드로부터 격리됩니다.
:::

분기별 검토 사후 분석으로 돌아가면, 팀은 `GHSA-jfh8-c2jp-5v3q`(`CVE-2021-44228`)를 GitHub 검토 권고의 패치 버전을 사용하는 Dependabot 보안 업데이트 PR로 라우팅하고, `CWE-502` CodeQL 경고는 백엔드 팀에 할당하여 안전하지 않은 Java 역직렬화를 엄격한 타입 허용 목록으로 대체합니다.
