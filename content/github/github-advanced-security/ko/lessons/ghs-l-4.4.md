---
id: ghs-l-4.4
exam: github-advanced-security
lang: ko
title: "CodeQL 운영 사용자 지정 및 스캔 실패 문제 해결"
summary: "CodeQL 메모리, 스레드 할당, 종속성 캐싱을 조정하고, 빈 데이터베이스, autobuild 오류, SARIF 업로드 실패를 체계적으로 진단합니다."
---

:::brief 모노레포 확장 후 야간 빌드 중단
한 로보틱스 회사의 C++ 및 Python 모노레포가 90만 줄의 코드를 넘어서면서 야간 CodeQL 실행이 예측할 수 없이 실패하기 시작했습니다. 월요일에는 빌드 캐시 변경 후 C++ 단계가 `No source code was seen during the build`로 실패했고, 화요일에는 JavaScript 단계가 쿼리 평가 중 메모리 부족 오류에 부딪혔으며, 사용자 지정 서드파티 SARIF 단계는 `413 Payload Too Large`로 실패했습니다. 이러한 운영 오류를 해결하려면 코드 스캐닝을 비활성화하는 대신 표적화된 워크플로 조정이 필요합니다.
:::

## CodeQL 성능 및 리소스 할당 조정

대규모 리포지토리는 데이터베이스 추출과 QL 쿼리 평가 모두에서 CPU, 메모리 및 디스크 I/O에 부담을 줍니다. 리포지토리를 분할하거나 쿼리를 제외하기 전에 `github/codeql-action`에서 세 가지 워크플로 수준 최적화를 적용하십시오.

1. **메모리 및 스레드 명시적 할당(`ram` 및 `threads`)**: 기본적으로 `github/codeql-action/analyze`는 호스트 메모리의 보수적인 비율을 예약하고 모든 논리 코어를 사용합니다. 표준 2-vCPU / 7 GB GitHub 호스팅 러너에서는 대규모 TypeScript 또는 C++ 데이터베이스가 JVM 힙을 고갈시키거나 스왑 스래싱을 일으킬 수 있습니다. 더 큰 GitHub 호스팅 러너(예: 8코어 / 32 GB)로 전환하고 `ram`(MB 단위)과 `threads`를 명시적으로 조정하면 스레드 경합을 제한하면서 메모리 부족 종료를 방지할 수 있습니다.
2. **생성된 파일, 벤더 디렉터리, 테스트 디렉터리 제외(`paths-ignore`)**: 워크플로 트리거에서만 설정하지 말고 CodeQL 구성 파일(`.github/codeql/codeql-config.yml`) 내부에 `paths-ignore`를 구성하십시오. `vendor/**`, `dist/**`, `third_party/**` 및 생성된 protobuf 출력을 제외하면 애플리케이션 로직을 누락하지 않고도 데이터베이스 크기와 쿼리 런타임을 크게 줄일 수 있습니다.
3. **CodeQL 데이터베이스가 아닌 빌드 종속성 캐싱**: `actions/cache`(또는 `setup-java` / `setup-node` 내장 캐시)를 Maven, Gradle, npm, Cargo 종속성에 사용하여 `manual` 또는 `autobuild` 단계가 패키지를 다운로드하는 데 몇 분을 소비하는 대신 몇 초 만에 복원하도록 하십시오. 부분 데이터베이스는 파일 간 데이터 흐름 변경 사항을 놓치므로 서로 다른 커밋 간에 이전 CodeQL 데이터베이스를 재사용하지 마십시오.

```yaml
- name: Initialize CodeQL
  uses: github/codeql-action/init@v3
  with:
    languages: c-cpp
    build-mode: manual
    ram: 24576
    threads: 4
    config-file: ./.github/codeql/codeql-config.yml

- name: Build without reusing stale object files
  run: |
    cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
    cmake --build build --clean-first

- name: Perform CodeQL Analysis
  uses: github/codeql-action/analyze@v3
  with:
    ram: 24576
    threads: 4
    upload-database: false
```

CMake 빌드의 `--clean-first` 플래그에 주목하십시오. 컴파일된 `.o` 오브젝트 파일의 증분 캐싱이 CodeQL을 손상시키는 이유는 CodeQL이 빌드 단계 중에 컴파일러 호출을 계측하여 소스 구문과 타입을 캡처하기 때문입니다. 이전 워크플로 실행에서 캐시된 `.o` 아티팩트가 이미 존재하여 빌드 도구가 `.cpp` 파일 재컴파일을 건너뛰면 CodeQL은 해당 소스 파일을 전혀 보지 못합니다.

:::warning 캐시된 빌드 출력으로 인한 빈 CodeQL 데이터베이스
CI 실행 간에 컴파일된 오브젝트 디렉터리(`build/`, `target/`, `.gradle/caches/build-cache`)를 캐싱하면 `make`, `gradle` 또는 `cmake`가 컴파일을 완전히 건너뛸 수 있습니다. CodeQL 빌드 창 동안 컴파일된 파일이 0개이면 `analyze`는 **`No source code was seen during the build`** 오류로 실패합니다. 항상 클린 빌드를 실행하십시오(또는 종속성 다운로드 캐시는 활성화한 상태로 유지하면서 CodeQL 작업에 대해 빌드 출력 캐싱을 비활성화하십시오).
:::

## 일반적인 실패 모드와 근본 원인

CodeQL 또는 서드파티 스캐닝 작업이 실패할 때 정확한 오류 시그니처를 근본 원인과 일치시키십시오.

| 오류 증상 | 가능한 근본 원인 | 시정 조치 |
|---|---|---|
| `No source code was seen during the build` | 빌드 도구가 컴파일을 건너뜀(캐시된 `.o` 파일), 잘못된 작업 디렉터리 또는 지원되지 않는 컴파일러 래퍼 | 클린 빌드 실행(`--clean-first` / `mvn clean`), `build-mode: manual` 확인 또는 지원되는 경우 `build-mode: none` 테스트 |
| `We were unable to automatically build your code` | `autobuild`가 사용자 지정 빌드 스크립트, 프라이빗 레지스트리 인증 또는 누락된 OS 라이브러리를 추론하지 못함 | 필요한 OS 종속성 설치, `build-mode`를 `manual`로 전환하고 정확한 빌드 명령 호출 |
| 메모리 부족(`Java heap space` / exit 137) | 코드베이스 또는 쿼리 스위트가 러너 RAM을 초과함 | 더 큰 러너로 이동, `ram` 설정 및 `threads` 축소, `paths-ignore`를 통해 `dist/` 및 `vendor/` 제외 |
| `SARIF file is too large` / HTTP 413 | 비압축 업로드 또는 gzip 압축 SARIF가 10 MB를 초과함 | 업로드 전 SARIF를 gzip으로 압축, 디렉터리 및 `category`별로 모노레포 스캔 분할 또는 노이즈가 많은 비보안 규칙 필터링 |
| `Resource not accessible by integration` (HTTP 403) | 작업에 `security-events: write`가 누락되었거나 신뢰할 수 없는 포크 컨텍스트에서 실행 중 | 신뢰할 수 있는 브랜치/PR 실행의 작업 `permissions` 아래에 `security-events: write` 추가 |
| `analyze`에서 데이터베이스 업로드 실패 또는 시간 초과 | 네트워크 프록시, 과도하게 큰 데이터베이스 번들 또는 GHES 디스크 제한 | 데이터베이스 아티팩트 저장이 필요하지 않으면 `upload-database: false` 설정; 러너 아웃바운드 HTTPS 액세스 확인 |

## 진단 워크플로 및 문제 해결 실습

로그가 실패 지점을 즉시 특정하지 못할 때는 `github/codeql-action/init@v3`에 `debug: true`를 전달하거나(또는 리포지토리 시크릿 `ACTIONS_STEP_DEBUG`를 `true`로 설정) `analyze@v3`에서 `upload: false`를 임시로 설정하여 `actions/upload-artifact`로 생성된 SARIF 아티팩트를 로컬에서 검사함으로써 **CodeQL 디버그 로깅**을 활성화하십시오. 또한 다운로드한 데이터베이스 번들에서 `codeql database print-baseline` 명령을 사용하여 CodeQL이 실제로 어떤 파일을 추출했는지 확인할 수 있습니다.

아래의 대화형 문제 해결 의사 결정 트리를 따라가며 로보틱스 모노레포의 다중 증상 실패를 진단해 보십시오.

```oca-lab
{
  "id": "ghs-l-4-4-troubleshoot-branch",
  "type": "branch",
  "title": "실패하는 CodeQL 및 SARIF 스캔 진단",
  "prompt": "로보틱스 모노레포에서 두 작업이 밤사이 실패했습니다. 보안 적용 범위를 약화시키지 않고 각 근본 원인을 해결하는 진단 조치를 선택하십시오.",
  "trademark": "GitHub 문서를 기반으로 한 브라우저 시뮬레이션입니다. GitHub, CodeQL 및 GitHub Advanced Security는 GitHub, Inc.의 상표입니다. OpenCert Academy는 GitHub와 제휴하거나 GitHub의 보증을 받지 않습니다.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "C++ CodeQL 작업이 analyze 중 다음 오류로 실패합니다: 'Error: No source code was seen during the build.' YAML을 보면 cmake --build build 실행 전에 actions/cache가 ./build 디렉터리를 복원합니다. 올바른 수정 방법은 무엇입니까?",
      "choices": [
        {
          "label": "CodeQL이 추적하는 동안 모든 C++ 번역 단위가 컴파일되도록 ./build의 오브젝트 캐싱을 제거(또는 --clean-first 전달)합니다.",
          "next": "step2",
          "verdict": "best",
          "outcome": "컴파일러 추적이 복원되었습니다.",
          "explain": "CodeQL은 init과 analyze 사이에서 컴파일러 호출을 관찰합니다. 캐시된 오브젝트 파일은 컴파일을 건너뛰게 하여 빈 데이터베이스를 생성합니다."
        },
        {
          "label": "./build 캐시를 활성화한 상태로 유지하면서 C++ 매트릭스 단계를 build-mode: autobuild로 전환합니다.",
          "verdict": "avoid",
          "outcome": "실패가 계속됩니다.",
          "explain": "기존 오브젝트 파일이 컴파일러 실행을 방해하면 autobuild도 실패하거나 파일을 누락하며, 사용자 지정 CMake 플래그에는 여전히 수동 명령이 필요합니다."
        },
        {
          "label": "github/codeql-action/analyze@v3에 continue-on-error: true를 추가합니다.",
          "verdict": "avoid",
          "outcome": "조용한 사각지대가 발생합니다.",
          "explain": "analyze 오류를 무시하면 빈 데이터베이스가 숨겨지고 C++ 코드베이스가 스캔되지 않은 채로 남습니다."
        }
      ]
    },
    "step2": {
      "prompt": "다음으로 서드파티 컨테이너 스캐너 단계가 REST API를 통해 38 MB 비압축 SARIF 파일을 업로드하고 HTTP 413(SARIF file is too large)을 수신합니다. 가장 먼저 무엇을 변경해야 합니까?",
      "choices": [
        {
          "label": "SARIF 페이로드를 gzip 압축 및 base64 인코딩(또는 github/codeql-action/upload-sarif@v3 사용)하고, 과도하게 큰 구성 요소를 고유한 category로 분할합니다.",
          "verdict": "best",
          "outcome": "10 MB gzip 제한 내에서 페이로드가 수락되었습니다.",
          "explain": "GitHub은 gzip 압축 SARIF 업로드에 10 MB 제한을 적용합니다. JSON을 압축하면 일반적으로 38 MB가 4 MB 미만으로 줄어들며, category별로 분할하면 run당 5,000개 저장 결과 미만으로 유지할 수 있습니다."
        },
        {
          "label": "SARIF를 비압축 상태로 두고 워크플로 작업의 timeout-minutes를 120으로 늘립니다.",
          "verdict": "avoid",
          "outcome": "HTTP 413 오류가 계속 발생합니다.",
          "explain": "시간 초과 설정은 10 MB gzip 페이로드 제한을 변경하지 않습니다."
        },
        {
          "label": "심각도와 관계없이 JSON 배열을 처음 100개 항목으로 무조건 자릅니다.",
          "verdict": "avoid",
          "outcome": "Critical 경고가 누락됩니다.",
          "explain": "임의로 자르면 높은 심각도의 탐지 결과가 삭제됩니다. 먼저 gzip으로 압축한 다음 구성 요소나 심각도별로 run을 깔끔하게 범위 지정하십시오."
        }
      ]
    }
  }
}
```

:::exam-lens 데이터베이스 추출 오류 vs. 쿼리 평가 오류 구분
GH-500에서는 **추출 실패**(`No source code was seen during the build`, `autobuild` 실패, 캐시된 `.o` 파일, 누락된 SDK)와 **쿼리 평가 또는 업로드 실패**(`OutOfMemoryError`, 시간 초과, 10 MB gzip 초과로 인한 `413 Payload Too Large`, `security-events: write` 누락으로 인한 `403`)를 구분하십시오. 추출 오류는 `init`과 `analyze` 사이에서 수정하고(클린 빌드, `manual` 모드, OS 종속성), 평가 및 업로드 오류는 러너 크기 조정, `ram`/`threads`, `paths-ignore`, gzip 압축, 작업 `permissions`를 통해 수정합니다.
:::

## 반복되는 CodeQL 및 SARIF 실패에 대한 진단 체크리스트

리포지토리가 Pull Request 전반에서 간헐적으로 실패하기 시작하면 시간 제한을 맹목적으로 늘리는 대신 워크플로 로그를 순서대로 확인하십시오.

| 워크플로 로그의 증상 | 가능한 근본 원인 | 표적화된 해결 조치 |
|---|---|---|
| `No source code was seen during the build` | 컴파일러가 소스 파일을 건너뛰었거나 빌드 캐시가 `.o` 아티팩트를 복원함 | CodeQL 실행 중 오브젝트 캐싱을 비활성화하거나 `init`과 `analyze` 사이에서 클린 빌드 명령을 실행 |
| `Error: CodeQL database creation timed out` | 필터링되지 않은 생성 디렉터리, 벤더 번들 또는 부족한 러너 CPU | `codeql-config.yml`에 `paths-ignore` 항목을 추가하고 병렬 매트릭스 작업으로 언어를 분할 |
| `analyze` 중 `java.lang.OutOfMemoryError` | 깊은 데이터 흐름 쿼리를 평가하는 동안 기본 RAM 할당량이 고갈됨 | 더 큰 러너로 이동하고 `github/codeql-action/init@v3`에 명시적인 `ram` 및 `threads` 값을 전달 |
| 업로드 시 HTTP `413` 또는 `Too many results` | 10 MB gzip 제한을 초과하는 비압축 SARIF 페이로드 또는 5,000건 초과 탐지 결과 | `upload-sarif@v3`를 통해 페이로드를 gzip 압축하고 스캐너 또는 모듈별로 고유한 `category` 태그를 할당 |
| HTTP `403 Resource not accessible by integration` | 워크플로 토큰 범위 누락 또는 제한된 브랜치 규칙 | 작업 수준에서 `security-events: write`(및 `contents: read`)를 부여하고 프라이빗 리포지토리의 경우 `actions: read`를 확인 |

예약된 각 스캔 중에 CodeQL CLI 버전, 러너 메모리 및 데이터베이스 크기를 로깅하면 신뢰할 수 있는 기준선이 생성되어 컴파일러 업그레이드, 쿼리 팩 버전 상향 또는 새 모노레포 패키지 가져오기 직후에 성능 저하가 즉시 드러납니다.

:::predict 확인 전 예측: 리포지토리가 `mvn test-compile`로 Java용 `build-mode: manual`을 사용하며, 워크플로가 Maven 컴파일 중이 아니라 **Perform CodeQL Analysis** 단계(`analyze@v3`) 중에 `Java heap space`로 실패합니다. 어떤 설정이 이 실패를 해결합니까?
`init@v3` 및 `analyze@v3`에서 **`ram`**을 조정하는 것(그리고 더 많은 메모리가 있는 러너로 이동하고 생성된 소스에 `paths-ignore`를 적용하는 것)입니다. Maven은 이미 성공했으므로 CodeQL 데이터베이스는 생성되었으며, OOM은 `analyze@v3` 중 CodeQL 쿼리 평가기 내부에서 발생했습니다.
:::

로보틱스 모노레포로 돌아가면, `--clean-first`로 오래된 오브젝트 파일 캐시를 제거하고, 명시적 `ram: 24576` 및 생성된 파일용 `paths-ignore` 규칙으로 JavaScript/C++ 러너를 업그레이드하며, `upload-sarif@v3`가 서드파티 결과를 gzip 압축하도록 함으로써 적용 범위 손실 없이 세 가지 야간 실패를 모두 제거합니다.
