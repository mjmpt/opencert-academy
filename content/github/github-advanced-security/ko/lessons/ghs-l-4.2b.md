---
id: ghs-l-4.2b
exam: github-advanced-security
lang: ko
title: "매트릭스 빌드, 스캔 빈도 및 컴파일 언어 구성"
summary: "다중 언어 CodeQL 매트릭스 전략을 설계하고, 푸시, Pull Request 및 예약 스캔 주기의 균형을 맞추며, none, autobuild, manual 빌드 모드를 선택합니다."
---

:::brief 다중 언어 백엔드 빌드 지연
한 물류 회사는 Go 라우팅 엔진, 사용자 지정 CMake 플래그가 있는 C++ 원격 측정 파서, Java 청구 API, TypeScript 웹 포털을 포함하는 모노레포를 유지 관리합니다. 단일 작업 순차 CodeQL 워크플로는 Pull Request당 48분이 소요되었고, C++ `autobuild` 휴리스틱이 잘못된 프리셋을 선택할 때마다 시간이 초과되었으며, 한 개발자가 모든 언어를 `build-mode: none`으로 전환한 후에는 Go 분석에 실패했습니다. 파이프라인을 명시적 빌드 모드와 조정된 트리거를 갖춘 언어별 매트릭스로 분할하면 적용 범위와 속도를 모두 해결할 수 있습니다.
:::

## 언어 매트릭스 전략 설계

GitHub Actions에서 **전략 매트릭스(strategy matrix)**는 언어별(또는 모노레포 구성 요소별)로 병렬 러너에 CodeQL 추출 및 분석을 분산합니다. 각 언어가 자체 CodeQL 데이터베이스를 독립적으로 빌드하므로 `matrix`를 통해 병렬화하면 Pull Request 총 소요 시간을 모든 언어의 합산 시간에서 가장 느린 단일 언어의 소요 시간으로 단축할 수 있습니다.

매트릭스 안정성을 제어하는 두 가지 설정은 다음과 같습니다.

- **`fail-fast: false`**: CodeQL 매트릭스에는 항상 `fail-fast: false`를 설정하십시오. 기본적으로 GitHub Actions는 한 작업이 실패하는 즉시 나머지 모든 매트릭스 작업을 취소합니다. 손상된 C++ 빌드 헤더로 인해 `c-cpp` 매트릭스 단계가 실패하더라도 `fail-fast: false`를 설정하면 Go, Java, TypeScript 보안 스캔이 계속 완료되어 Pull Request 결과를 보고합니다.
- **언어별 `build-mode`가 포함된 `matrix.include`**: 단순한 `language: [c-cpp, go, java-kotlin, javascript-typescript]` 목록 대신 `matrix.include`를 사용하면 각 언어를 정확한 `build-mode`(`none`, `autobuild` 또는 `manual`) 및 조건부 빌드 단계와 짝지을 수 있습니다.

또한 `github/codeql-action/analyze@v3`에 고유한 `category` 값(예: `category: "/language:${{ matrix.language }}/service:${{ matrix.service }}"`)을 전달하여 매트릭스 내에서 **모노레포 하위 프로젝트**를 분리할 수 있습니다. 고유한 category는 동일한 언어에 대한 병렬 작업이 같은 커밋에서 서로의 경고를 덮어쓰는 것을 방지합니다.

## 컴파일 언어용 빌드 모드: none, autobuild, manual

인터프리터 언어(`javascript-typescript`, `python`, `ruby`)는 컴파일 없이 항상 소스 파일에서 직접 추출합니다(`build-mode: none`). 컴파일 언어(`c-cpp`, `csharp`, `go`, `java-kotlin`, `rust`, `swift`)는 선택한 `build-mode`에 따라 컴파일러 관찰 또는 소스 전용 추출기에 의존합니다.

| 빌드 모드 | 데이터베이스 빌드 방식 | 지원되는 컴파일 언어 | 장단점 및 운영 적합성 |
|---|---|---|---|
| **`none`** | 컴파일러를 호출하지 않는 소스 전용 추출 | `c-cpp`, `csharp`, `java-kotlin`, `rust`(및 인터프리터 언어; `go`, `swift`, `kotlin`은 **미지원**) | 가장 빠른 설정; 사용자 지정 빌드 도구 체인을 건너뛰지만 생성된 코드, 전처리기 매크로 확장, 미해결 외부 타입을 놓침 |
| **`autobuild`** | CodeQL이 표준 빌드 도구(`mvn`, `gradle`, `dotnet`, `go build`, `cmake`)를 감지하여 자동 컴파일 | 모든 컴파일 언어 | 프로젝트 레이아웃이 표준일 때 사용자 지정 스크립트 불필요; 사용자 지정 빌드 스크립트, 프라이빗 인증 레지스트리, 다중 타깃 CMake 프리셋에서 실패 |
| **`manual`** | `init`과 `analyze` 사이에서 정확한 컴파일 명령을 직접 실행 | 모든 컴파일 언어 | 복잡한 빌드 및 생성된 코드에 대해 가장 높은 분석 정확도; 빌드 플래그가 변경될 때 YAML 업데이트 필요 |

`build-mode: none`의 정확한 언어 경계를 파악하십시오. `none`은 Java, C#, C/C++, Rust에서는 작동하지만 **`go`, `swift`, `kotlin`은 CodeQL 워크플로에서 `build-mode: none`을 지원하지 않으므로** `autobuild` 또는 `manual` 컴파일이 필요합니다. Java와 Kotlin 소스 파일이 혼합된 `java-kotlin` 리포지토리에서 `build-mode: none`을 선택하면 Kotlin 파일이 분석되지 않거나 불완전하게 남는 반면, `autobuild` 또는 `manual`은 둘 다 컴파일합니다.

:::exam-lens 컴파일 코드용 빌드 모드 선택
시험 문제에서 독점 SDK 환경 변수, 프라이빗 NuGet/Maven 피드 또는 사용자 지정 CMake 플래그가 필요하여 `autobuild` 단계가 실패하는 C/C++ 또는 Java 프로젝트를 설명하는 경우, 올바른 해결책은 `build-mode`를 **`manual`**로 전환하고 `init`과 `analyze` 사이에 명시적 빌드 단계를 추가하는 것입니다. 리포지토리가 생성 코드 검사 없이 표준 Java 또는 C#을 사용하고 빌드 유지 관리를 없애고자 한다면 **`none`**이 유효하며, Go 또는 Swift의 경우 **`autobuild`** 또는 **`manual`**이 필수입니다.
:::

다음은 물류 모노레포 요구 사항을 해결하는 완전한 다중 언어 매트릭스 워크플로입니다.

```yaml
name: "CodeQL Matrix"

on:
  push:
    branches: ["main", "release/*"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "15 3 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ${{ matrix.os }}
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: c-cpp
            build-mode: manual
            os: ubuntu-latest
          - language: go
            build-mode: autobuild
            os: ubuntu-latest
          - language: java-kotlin
            build-mode: none
            os: ubuntu-latest
          - language: javascript-typescript
            build-mode: none
            os: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Build C++ telemetry parser
        if: matrix.language == 'c-cpp'
        run: |
          sudo apt-get update && sudo apt-get install -y cmake ninja-build
          cmake -S telemetry -B build -G Ninja -DENABLE_TELEMETRY=ON
          cmake --build build

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

`if: matrix.language == 'c-cpp'`가 사용자 지정 CMake 단계를 C++ 러너로 격리하는 동안, `go`는 CodeQL의 내장 `autobuild`(`init@v3`에 `build-mode: autobuild`가 전달될 때 `analyze@v3` 내부에서 자동 처리됨)에 의존하고, `java-kotlin`과 `javascript-typescript`는 컴파일 없이 추출되도록 하는 방식에 주목하십시오.

:::warning autobuild와 수동 단계를 결합하지 마십시오
`build-mode: autobuild`를 지정하거나(또는 `github/codeql-action/autobuild@v3`을 호출하는 이전 v2/v3 템플릿에서 `build-mode`를 생략하고) 동시에 같은 작업에 수동 컴파일 명령을 추가하면, CodeQL이 작업을 중복 수행하거나 `autobuild`가 사용자 지정 빌드 아티팩트와 충돌하여 실패합니다. `build-mode: manual`은 반드시 명시적 빌드 단계와 짝짓고, `build-mode: autobuild`는 수동 빌드 단계 없이 사용하십시오.
:::

## 스캔 빈도 및 이벤트 트리거 정의

CodeQL 스캔 주기는 **개발자 피드백 속도**와 **러너 사용 시간 소비** 및 **새로 게시된 쿼리 적용 범위** 사이의 균형을 맞춥니다. 표준 워크플로는 세 가지 트리거를 결합합니다.

1. **`pull_request`(branches: `["main"]`)**: 보호된 브랜치를 대상으로 하는 모든 Pull Request에서 병합 커밋(`refs/pull/<n>/merge`)을 스캔합니다. 이를 통해 병합 전에 새로 유입된 취약점을 포착하고 인라인 Pull Request 주석과 Copilot Autofix 제안을 활성화합니다.
2. **`push`(branches: `["main", "release/*"]`)**: 기본 브랜치와 릴리스 브랜치에 직접 반영된 커밋을 스캔하여 리포지토리의 기준 경고 상태를 동기화하고 종료된 경고가 `fixed`로 전환되도록 합니다.
3. **`schedule`(`cron`)**: 기본 브랜치를 대상으로 주기적으로(일반적으로 활성 리포지토리에서 주 1회 또는 매일 밤) 실행됩니다. 변경되지 않은 코드를 일정에 따라 스캔하는 이유는 GitHub이 액션 번들을 통해 **새롭고 개선된 CodeQL 쿼리**를 지속적으로 배포하기 때문입니다. 예약된 스캔은 업데이트된 쿼리로 기존 코드를 재분석하여 해당 주에 애플리케이션 코드가 변경되지 않았더라도 새로 탐지 가능한 취약점 패턴을 발견합니다.

| 트리거 | 스캔 대상 | 주요 보안 목표 | 빈도 지침 |
|---|---|---|---|
| **`pull_request`** | 대상 브랜치에 대한 병합 커밋 | 병합 전 새 취약점 차단 | 보호된 브랜치 대상 모든 PR; 필요 시 문서용 `paths` / `paths-ignore`로 범위 지정 |
| **`push`** | 기본 브랜치 및 릴리스 브랜치 | 정확한 기준 경고 상태(`open` / `fixed`) 유지 | `main` 및 릴리스 브랜치로의 모든 푸시 |
| **`schedule`** | 기본 브랜치(`HEAD`) | 새로 출시된 CodeQL 쿼리를 기존 코드에 적용 | 중요도가 높은 리포지토리는 주간(기본) 또는 야간 |

`schedule`을 사용할 때는 `paths-ignore`에 주의하십시오. Cron으로 트리거되는 `schedule` 이벤트는 GitHub Actions 워크플로 트리거 수준의 `paths` 및 `paths-ignore` 필터를 무시하므로(`push` 및 `pull_request`와 다름), 예약 실행은 여전히 전체 코드베이스를 실행하고 업데이트된 CodeQL 쿼리로 검사합니다. 한편 `push` 및 `pull_request`에 `paths-ignore: ["**/*.md", "docs/**"]`를 추가하면 테크니컬 라이터가 문서를 업데이트할 때 러너 시간을 절약할 수 있지만, **단** 리포지토리 브랜치 보호 또는 규칙 집합이 모든 PR에서 CodeQL 상태 검사를 통과하도록 요구하는 경우는 예외입니다. `paths-ignore`를 통해 워크플로를 건너뛰면 필수 상태 검사가 영구적인 `Expected` 상태에 머물러 문서 PR의 병합이 차단됩니다.

:::predict 확인 전 예측: 브랜치 보호 규칙에서 `main`으로의 모든 Pull Request가 `Analyze (javascript-typescript)` 검사를 통과하도록 요구합니다. `codeql.yml`의 `on.pull_request` 아래에 `paths-ignore: ['docs/**']`를 추가했고, 한 개발자가 `docs/architecture.md`만 편집하는 PR을 열었습니다. 이 PR은 병합할 수 있습니까?
**아니요.** `paths-ignore`가 PR에서 워크플로 트리거를 차단하면 필수 상태 검사가 전혀 실행되지 않고 영구적으로 대기 상태(`Expected: Waiting for status to be reported`)로 남아 병합을 차단합니다. 필수 CodeQL 상태 검사가 있는 리포지토리의 경우 `on.pull_request`에서 `paths-ignore`를 제거하거나, 워크플로 트리거를 완전히 건너뛰는 대신 작업 내부에서 경량 경로 필터링 단계를 사용하십시오.
:::

`fail-fast: false`, 언어별 `build-mode` 쌍(C++용 `manual`, Go용 `autobuild`, Java 및 TypeScript용 `none`), 균형 잡힌 `push`, `pull_request`, `schedule` 트리거를 통해 물류 팀은 네 가지 언어를 모두 안정적으로 분석하면서 Pull Request 스캔 시간을 48분에서 12분 미만으로 단축했습니다.
