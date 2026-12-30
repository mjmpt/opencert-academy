---
id: ghs-l-4.2
exam: github-advanced-security
lang: ko
title: "GitHub Actions 및 외부 CI에서 Code Security 활성화"
summary: "기본 설정(default setup), 고급 GitHub Actions 워크플로, 외부 CI SARIF 업로드 중 적절한 방식을 선택하고 Code Security에 필요한 토큰 권한을 구성합니다."
---

:::brief 혼합 CI 환경 전반의 코드 스캐닝 표준화
한 리테일 엔지니어링 그룹은 GitHub Enterprise Cloud에서 180개의 리포지토리를 관리하고 있습니다. 약 140개의 마이크로서비스는 GitHub Actions에서 직접 빌드되고, 25개의 레거시 C# 서비스는 GitHub Actions에서 사용자 지정 빌드 단계가 필요하며, 15개의 규제 대상 결제 서비스는 이번 분기에 Actions 러너로 마이그레이션할 수 없는 격리된 Jenkins 클러스터 내부에서 여전히 컴파일됩니다. 보안 팀은 단일한 경직된 빌드 파이프라인을 강제하지 않으면서 세 그룹 모두에 CodeQL 범위를 적용해야 합니다.
:::

## 기본 설정 vs. 고급 설정 vs. 외부 CI

GitHub Code Security는 CodeQL 분석을 위한 세 가지 배포 경로를 제공합니다. 바로 **기본 설정(default setup)**, 커밋된 워크플로 파일을 통한 **고급 설정(advanced setup)**, 독립 실행형 CodeQL CLI를 사용하는 **외부 CI(external CI)**입니다. 적절한 모델 선택은 리포지토리 언어 요구 사항, 빌드 복잡성, 그리고 GitHub Actions가 빌드를 호스팅할 수 있는지 여부에 달려 있습니다.

**기본 설정(Default setup)**은 워크플로 파일이 필요 없는 가장 빠른 옵션입니다. 리포지토리의 **Settings > Code security**(또는 조직 수준 일괄 설정)에서 GitHub은 리포지토리의 지원 언어를 자동으로 감지하고, 쿼리 스위트(`default` 또는 `security-extended`)를 선택하며, 원하는 경우 위협 모델을 활성화하고 `.github/workflows/*.yml` 파일을 추가하지 않고도 GitHub Actions에서 CodeQL 분석을 실행합니다. 컴파일 언어의 경우 기본 설정은 지원되는 언어(C/C++, C#, Java, Rust)에 대해 `build-mode: none`을 사용하므로 사용자 지정 빌드 스크립트가 필요하지 않습니다. GitHub은 기본 CodeQL 엔진을 자동으로 업데이트하며 코드베이스에 새 언어가 추가될 때 자동으로 대응합니다.

**고급 설정(Advanced setup)**은 리포지토리에 `.github/workflows/codeql.yml`을 생성하고 커밋합니다. 사용자 지정 빌드 명령, 혼합 빌드 모드가 있는 매트릭스 구성, 사용자 지정 `.ql` 쿼리 팩, `paths-ignore` 필터, 특정 러너 레이블(예: `runs-on: [self-hosted, linux]`) 또는 서드파티 SARIF 업로드가 필요할 때마다 고급 설정을 사용하십시오. 동일한 리포지토리에서 기본 설정과 고급 CodeQL Actions 워크플로를 동시에 실행할 수 없으며, 고급 설정을 활성화하면 CodeQL에 대한 기본 설정이 비활성화됩니다.

**외부 CI(External CI)**는 독립 실행형 **CodeQL CLI**(릴리스 번들로 다운로드하거나 Jenkins, Azure Pipelines, CircleCI, GitLab CI 에이전트에 사전 설치)를 사용하여 로컬에서 데이터베이스를 빌드하고 분석을 실행한 뒤 생성된 SARIF 파일을 HTTPS를 통해 GitHub에 업로드합니다. 이 경로는 기존 온프레미스 도구 체인, 특수 하드웨어 러너, 에어갭 아티팩트 미러를 유지하면서도 경고를 GitHub에 중앙 집중화할 수 있게 해 줍니다.

| 배포 옵션 | 리포지토리 내 워크플로 파일 | 빌드 사용자 지정 | 러너 위치 | 일반적 사용 사례 |
|---|---|---|---|---|
| **기본 설정(Default setup)** | 없음(GitHub에서 관리) | 쿼리 스위트(`default` / `security-extended`) 및 언어 토글만 가능 | GitHub 호스팅 또는 구성된 조직 러너 | 표준 리포지토리 전반의 신속한 롤아웃 |
| **고급 설정(Advanced setup)** | 있음(`.github/workflows/codeql.yml`) | 전체 YAML 제어, 사용자 지정 빌드 단계, 사용자 지정 팩, 서드파티 SARIF | GitHub Actions(`ubuntu-latest`, 자체 호스팅) | 복잡한 빌드, 사용자 지정 쿼리, 모노레포 category 구분 |
| **외부 CI(External CI)** | Jenkins / Azure DevOps 등에서 관리 | `codeql` CLI를 통한 전체 네이티브 CI 파이프라인 제어 | 외부 CI 에이전트 | GitHub Actions 외부의 규제 또는 레거시 빌드 팜 |

:::exam-lens 기본 설정 vs. 고급 설정 결정 트리거
GH-500에서는 **기본 설정**을 배제해야 하는 세 가지 단서를 찾으십시오. 빌드 중 사용자 지정 컴파일 플래그 또는 프라이빗 아티팩트 레지스트리 인증, 사용자 지정 CodeQL 쿼리 또는 `.github/codeql/codeql-config.yml` 파일, 비표준 스캔 일정 또는 경로 제외가 이에 해당합니다. 이 중 하나라도 해당하면 **고급 설정**(또는 CodeQL CLI를 사용하는 외부 CI)이 필요합니다.
:::

## 고급 CodeQL Actions 워크플로의 구조

고급 CodeQL 워크플로는 작업 내부에서 세 가지 주요 단계를 실행합니다. 리포지토리 체크아웃 및 도구 초기화, 소스 추출 또는 컴파일, 그리고 데이터베이스 분석 및 SARIF 업로드입니다.

```yaml
name: "CodeQL"

on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "30 2 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ubuntu-latest
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: javascript-typescript
            build-mode: none

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

워크플로 또는 작업 수준의 **`permissions`** 블록에 각별히 주의하십시오. 리포지토리가 기본 `GITHUB_TOKEN`을 읽기 전용 권한으로 제한하는 경우(표준 보안 강화 기준), 다음 권한을 명시적으로 부여하지 않으면 CodeQL 작업이 업로드 단계에서 실패합니다.

- **`security-events: write`**: SARIF 분석 결과를 리포지토리의 Code Security 경고 저장소에 업로드하는 데 필요합니다.
- **`contents: read`**: 프라이빗 또는 내부 리포지토리에서 `actions/checkout`이 소스 파일을 읽는 데 필요합니다.
- **`actions: read`**: 프라이빗 리포지토리에서 `github/codeql-action/init`이 워크플로 상태를 확인하고 구성 세부 정보를 검색하는 데 필요합니다.

:::warning 포크된 Pull Request에서의 최소 권한 토큰 제어
퍼블릭 **포크(fork)**에서 시작된 Pull Request는 읽기 전용 `GITHUB_TOKEN`으로 실행되므로 업스트림 리포지토리의 `security-events`에 쓸 수 없습니다. GitHub은 신뢰할 수 없는 PR 브랜치에 쓰기 토큰을 부여하지 않고도 포크 기반 PR 분석을 안전하게 처리합니다. 이 경계를 우회하기 위해 신뢰할 수 없는 체크아웃과 함께 `pull_request_target`을 사용하지 마십시오. 그렇게 하면 리포지토리 시크릿과 쓰기 토큰이 임의의 포크 코드에 노출됩니다.
:::

이제 브라우저 워크벤치에서 불완전한 CodeQL 워크플로 파일을 복구하는 실습을 진행해 보십시오.

```oca-lab
{
  "id": "ghs-l-4-2-workflow-yaml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/workflows/codeql.yml",
  "title": "codeql.yml에서 권한 및 CodeQL 액션 수정",
  "prompt": "analyze 작업이 security-events: write 권한을 부여하고, python용 github/codeql-action/init@v3로 CodeQL을 초기화하며, github/codeql-action/analyze@v3로 분석을 완료하도록 워크플로를 업데이트하십시오.",
  "trademark": "GitHub 문서를 기반으로 한 브라우저 시뮬레이션입니다. GitHub, CodeQL 및 GitHub Advanced Security는 GitHub, Inc.의 상표입니다. OpenCert Academy는 GitHub와 제휴하거나 GitHub의 보증을 받지 않습니다.",
  "starter": "name: CodeQL\non:\n  push:\n    branches: [main]\njobs:\n  analyze:\n    runs-on: ubuntu-latest\n    permissions:\n      contents: read\n      security-events: TODO\n    steps:\n      - uses: actions/checkout@v4\n      - name: Initialize CodeQL\n        uses: TODO_INIT\n        with:\n          languages: python\n      - name: Perform CodeQL Analysis\n        uses: TODO_ANALYZE\n",
  "hint": "TODO를 write로, TODO_INIT을 github/codeql-action/init@v3로, TODO_ANALYZE를 github/codeql-action/analyze@v3로 바꾸십시오.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "모든 TODO 자리 표시자를 유효한 권한 및 액션 참조로 바꾸십시오."
    }
  ],
  "tests": [
    {
      "name": "security-events: write 권한 부여",
      "mustMatch": "^\\s+security-events:\\s*write\\s*$",
      "okMsg": "작업 토큰이 GitHub Code Security에 SARIF 결과를 업로드할 수 있습니다.",
      "failMsg": "permissions 아래에 security-events: write를 설정하십시오."
    },
    {
      "name": "init@v3로 CodeQL 초기화",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/init@v3\\s*$",
      "okMsg": "CodeQL 초기화 단계가 구성되었습니다.",
      "failMsg": "Initialize CodeQL 단계에 uses: github/codeql-action/init@v3를 설정하십시오."
    },
    {
      "name": "analyze@v3로 데이터베이스 분석",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/analyze@v3\\s*$",
      "okMsg": "CodeQL 분석 및 SARIF 업로드 단계가 구성되었습니다.",
      "failMsg": "Perform CodeQL Analysis 단계에 uses: github/codeql-action/analyze@v3를 설정하십시오."
    }
  ]
}
```

## CodeQL CLI를 사용한 외부 CI 시스템 통합

빌드가 Jenkins, Azure Pipelines 또는 온프레미스 빌드 서버 내부에서 실행되는 경우 GitHub Actions 래퍼를 **CodeQL CLI**(`codeql`)로 대체합니다. CLI는 Actions 워크플로의 정확한 세 단계를 그대로 반영합니다.

1. **데이터베이스 생성(`codeql database create`)**: 인터프리터 언어(`python`, `javascript-typescript`, `ruby`)에는 빌드 명령이 필요하지 않습니다. 컴파일 언어의 경우 CodeQL이 컴파일러 호출을 추적하도록 네이티브 빌드 스크립트를 감싸는 `--command`를 전달합니다.
2. **데이터베이스 분석(`codeql database analyze`)**: 대상 쿼리 스위트(예: `codeql/java-queries:codeql-suites/java-security-extended.qls`)를 실행하고 `--format=sarif-latest`를 출력합니다.
3. **SARIF 업로드(`codeql github upload-results`)**: `security_events` 범위(또는 세분화된 토큰의 `code-scanning` 쓰기 권한)가 있는 GitHub App 설치 토큰이나 개인 액세스 토큰으로 인증하고 정확한 `--commit`, `--ref`, `--repository` 메타데이터를 전달합니다.

```bash
# 1. Create a CodeQL database while running the external Maven build
codeql database create codeql-db-java \
  --language=java-kotlin \
  --source-root=. \
  --command="mvn clean package -DskipTests"

# 2. Analyze the database and write a SARIF 2.1.0 file
codeql database analyze codeql-db-java \
  codeql/java-queries:codeql-suites/java-security-extended.qls \
  --format=sarif-latest \
  --output=java-results.sarif

# 3. Upload results to GitHub Code Security
codeql github upload-results \
  --repository=retail-org/payments-core \
  --ref="refs/heads/main" \
  --commit="$(git rev-parse HEAD)" \
  --sarif=java-results.sarif \
  --github-auth-stdin < /run/secrets/ghas-token
```

`--github-auth-stdin`을 전달하면 자격 증명이 프로세스 명령줄과 Jenkins 콘솔 로그에 남지 않습니다. 또한 경고가 Pull Request Diff에 깔끔하게 매핑되도록 `--ref` 값은 GitHub이 기대하는 정확한 Git ref 형식(브랜치 푸시의 경우 `refs/heads/<branch>`, Pull Request 검증의 경우 `refs/pull/<pr_number>/merge`)과 일치해야 합니다.

:::predict 확인 전 예측: Jenkins 파이프라인이 로컬에서 Pull Request 브랜치를 빌드하고 `main`을 대상으로 하는 PR에 대해 `refs/pull/412/merge` 대신 `--ref=refs/heads/feature/checkout`으로 `codeql github upload-results`를 실행합니다. 경고는 어디에 표시됩니까?
경고는 PR #412의 **Pull Request 검사**가 아니라 `feature/checkout` 브랜치에 기록됩니다. 외부 CI 시스템에서 Pull Request 주석을 채우고 PR 상태 검사를 트리거하려면 GitHub이 평가한 커밋 SHA와 일치하는 `refs/pull/<number>/merge`(또는 Pull Request 분석용으로 구성된 PR 헤드 ref)에 결과를 업로드하십시오.
:::

리테일 엔지니어링 그룹으로 돌아가면, 팀은 140개의 표준 마이크로서비스에 **기본 설정**을 몇 분 만에 활성화하고, 25개의 사용자 지정 C# 서비스에는 `security-events: write`가 포함된 **고급 설정** `.github/workflows/codeql.yml` 파일을 커밋하며, 15개의 규제 대상 결제 서비스에는 **CodeQL CLI**를 실행하고 `codeql github upload-results`를 통해 SARIF를 게시하도록 Jenkins를 구성합니다.
