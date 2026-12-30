---
id: ghs-l-5.3
exam: github-advanced-security
lang: ko
title: "CodeQL 쿼리 스위트 및 언어별 분석 사용자 지정"
summary: "default, security-extended, security-and-quality 스위트 중 적절한 스위트를 선택하고, paths-ignore, query-filters 및 사용자 지정 CodeQL 팩을 구성하며, 위협 모델을 조정합니다."
---

:::brief 레거시 Python 및 Java 코드베이스의 신호 대 잡음비 조정
한 보험 엔지니어링 팀이 15년 된 Java 및 Python 플랫폼 전반에서 `security-and-quality` 쿼리 스위트로 CodeQL을 실행하고 있습니다. Pull Request에 수십 개의 비보안 유지 관리 경고와 `tests/fixtures/` 및 `legacy/vendor/` 내부의 노이즈가 많은 결과가 쏟아지면서 개발자들이 CodeQL 알림을 음소거하기 시작했습니다. 한편 보안 팀은 취약한 암호화 알고리즘과 로컬 CLI 명령 인젝션에 대한 더 강력한 탐지를 원합니다. CodeQL 쿼리 스위트, 경로 필터 및 위협 모델을 맞춤 설정하면 경고를 실제 운영 위험과 일치시킬 수 있습니다.
:::

## 기본 제공 CodeQL 쿼리 스위트 비교

CodeQL은 언어별로 세 가지 기본 제공 쿼리 스위트를 제공합니다. 각 스위트는 정밀도(낮은 오탐)와 재현율(더 넓은 규칙 적용 범위) 및 유지 관리 진단 간의 균형을 달리합니다.

| 쿼리 스위트 | 포함된 쿼리 | 오탐 프로필 | 최적의 운영 적합성 |
|---|---|---|---|
| **`default`** | 핵심 고정밀도, 고심각도 보안 쿼리 | 매우 낮은 오탐 | 초기 조직 롤아웃, 엄격한 PR 차단 게이트 |
| **`security-extended`** | 모든 `default` 쿼리와 낮은 심각도 또는 중간 정밀도 보안 쿼리 | 보통; 미묘한 암호화, SSRF, 엣지 케이스 결함 탐지 | 보안에 민감한 서비스, AppSec 검토 팀, 캠페인 |
| **`security-and-quality`** | 모든 `security-extended` 쿼리와 코드 품질, 죽은 코드 및 유지 관리성 검사 | 높은 경고량; 품질 결함과 보안 결함이 혼합됨 | 비보안 규칙이 PR을 차단하지 않는 코드 상태 감사 |

**기본 설정(default setup)**에서는 YAML을 작성하지 않고도 리포지토리 또는 조직 설정에서 `default`와 `security-extended` 사이를 직접 전환할 수 있습니다. `security-and-quality`를 실행하거나, 개별 규칙을 필터링하거나, 사용자 지정 `.ql` 쿼리를 로드하거나, CodeQL 분석기 내부에서 경로 제외를 조정하려면 **고급 설정(advanced setup)**으로 전환하고 구성 파일을 제공하십시오(또는 `github/codeql-action/init@v3`에서 `queries` / `packs`를 직접 전달하십시오).

## `.github/codeql/codeql-config.yml` 구성

전용 CodeQL 구성 파일(일반적으로 `.github/codeql/codeql-config.yml`에 저장되고 `init@v3`에서 `config-file: ./.github/codeql/codeql-config.yml`을 통해 참조됨)은 쿼리 거버넌스를 CI 러너 메커니즘과 분리해 줍니다. 같은 조직 내 다른 프라이빗 리포지토리에 저장된 중앙 구성 파일을 참조할 수도 있으므로(예: `config-file: my-org/security-configs/.github/codeql/org-config.yml@main`) 수십 개의 리포지토리가 일관된 쿼리 규칙을 상속할 수 있습니다.

주요 구성 블록은 다음과 같습니다.

- **`queries` 및 `disable-default-queries`**: 기본적으로 추가 `queries`를 지정하면 `default` 스위트와 함께 추가 실행됩니다. 기본 스위트를 완전히 대체하려면(예: `default`를 `security-extended`로 대체하거나 엄선된 내부 쿼리 팩만 실행) `disable-default-queries: true`를 설정하십시오. `uses: security-extended`에는 이미 `default` 쿼리가 포함되어 있으므로 `disable-default-queries: true`를 설정하면 `default` 쿼리가 두 번 실행되거나 제외 규칙과 충돌하는 것을 피할 수 있습니다.
- **`paths` 및 `paths-ignore`**: CodeQL이 스캔할 소스 경로(인터프리터 언어) 또는 결과를 보고할 소스 경로(컴파일 언어)를 제어합니다. 컴파일 언어의 경우 `paths-ignore`는 컴파일을 건너뛰는 대신 분석 중 경고를 필터링합니다.
- **`query-filters`**: `id`, `tags`, `severity` 또는 `precision`별로 특정 쿼리를 포함하거나 제외합니다(예: 비보안 테스트 모듈에서 `py/weak-sensitive-data-hashing` 제외, 또는 `experimental` 태그가 있는 모든 쿼리 제외).
- **`packs`**: `my-org/custom-java-queries@1.2.0`처럼 GitHub Container Registry(`ghcr.io`)에 게시된 버전 지정 CodeQL 쿼리 팩이나 모델 확장을 가져옵니다.

```yaml
name: "Enterprise AppSec CodeQL Config"

disable-default-queries: true

queries:
  - uses: security-extended
  - uses: ./custom-queries/internal-auth.ql

paths:
  - src
  - services
paths-ignore:
  - "**/test/**"
  - "tests/fixtures/**"
  - "legacy/vendor/**"

query-filters:
  - exclude:
      id: java/overly-permissive-file-permissions
  - exclude:
      tags contain:
        - maintainability
```

:::exam-lens `disable-default-queries`와 `queries`의 상호 작용 이해
`disable-default-queries: true`를 설정하지 않고 `queries:` 아래에 `uses: security-extended`를 추가하면 CodeQL이 암묵적 `default` 스위트와 `security-extended`를 모두 실행합니다(제외를 지정한 `query-filters`는 여전히 작동하지만 불필요한 스위트 확인이 발생합니다). 더 나쁜 경우로, 사용자 지정 내부 쿼리 팩(`my-org/custom-pack`) *만* 실행하려 할 때 `disable-default-queries: true`를 생략하면 모든 기본 제공 `default` 쿼리도 계속 실행됩니다.
:::

이제 브라우저 워크벤치에서 리포지토리 CodeQL 구성 파일을 설정해 보십시오.

```oca-lab
{
  "id": "ghs-l-5-3-codeql-config",
  "type": "code",
  "lang": "yaml",
  "file": ".github/codeql/codeql-config.yml",
  "title": "CodeQL 쿼리 스위트, 경로 제외 및 쿼리 필터 사용자 지정",
  "prompt": "CodeQL이 암묵적 기본 스위트를 비활성화하고, security-extended를 사용하며, test/** 파일을 무시하고, 노이즈가 많은 쿼리 ID인 js/redundant-operation을 제외하도록 codeql-config.yml을 업데이트하십시오.",
  "trademark": "GitHub 문서를 기반으로 한 브라우저 시뮬레이션입니다. GitHub, CodeQL 및 GitHub Advanced Security는 GitHub, Inc.의 상표입니다. OpenCert Academy는 GitHub와 제휴하거나 GitHub의 보증을 받지 않습니다.",
  "starter": "name: Custom CodeQL Config\ndisable-default-queries: TODO_DISABLE\nqueries:\n  - uses: TODO_SUITE\npaths-ignore:\n  - TODO_PATH\nquery-filters:\n  - exclude:\n      id: TODO_QUERY_ID\n",
  "hint": "disable-default-queries: true, uses: security-extended, paths-ignore: test/** 및 id: js/redundant-operation을 설정하십시오.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "모든 TODO 자리 표시자를 필요한 구성 값으로 바꾸십시오."
    }
  ],
  "tests": [
    {
      "name": "암묵적 기본 쿼리 비활성화",
      "mustMatch": "^disable-default-queries:\\s*true\\s*$",
      "okMsg": "암묵적 기본 스위트가 비활성화되었습니다.",
      "failMsg": "disable-default-queries: true를 설정하십시오."
    },
    {
      "name": "security-extended 쿼리 스위트 활성화",
      "mustMatch": "^\\s+-\\s+uses:\\s*security-extended\\s*$",
      "okMsg": "security-extended 스위트가 선택되었습니다.",
      "failMsg": "queries 아래에 uses: security-extended를 설정하십시오."
    },
    {
      "name": "test/** 경로 무시",
      "mustMatch": "^\\s+-\\s+[\"']?test/\\*\\*[\"']?\\s*$",
      "okMsg": "테스트 경로가 분석에서 제외되었습니다.",
      "failMsg": "paths-ignore 아래에 test/**를 추가하십시오."
    },
    {
      "name": "js/redundant-operation 제외",
      "mustMatch": "^\\s+id:\\s*js/redundant-operation\\s*$",
      "okMsg": "노이즈가 많은 쿼리 ID가 필터링되었습니다.",
      "failMsg": "query-filters exclude 아래에 id: js/redundant-operation을 설정하십시오."
    }
  ]
}
```

## 위협 모델 및 언어별 분석 조정

쿼리를 선택하는 것 외에도 CodeQL은 **위협 모델(threat models)**을 사용하여 **어떤 입력 소스를 신뢰할 수 없는 것으로 간주할지** 모델링합니다. 기본적으로 CodeQL은 **`remote`** 위협 모델을 활성화하여 네트워크 소켓, HTTP 요청 헤더, URL 매개변수 및 외부 웹훅 페이로드를 신뢰할 수 없는 오염 소스로 취급합니다.

신뢰할 수 없는 로컬 파일, 환경 변수 또는 표준 입력을 처리하는 CLI 도구, 데스크톱 클라이언트, 배치 프로세서 또는 CI 헬퍼의 경우 `github/codeql-action/init@v3`(또는 `codeql-config.yml` 내부)에서 **`local`** 위협 모델을 활성화할 수 있습니다.

```yaml
- name: Initialize CodeQL with extended threat model
  uses: github/codeql-action/init@v3
  with:
    languages: java-kotlin, python
    threat-models: remote, local
    config-file: ./.github/codeql/codeql-config.yml
```

`remote`와 함께 `local`을 활성화하면 CodeQL이 명령줄 인수(`sys.argv`, `args[]`), 로컬 파일 읽기 및 환경 변수를 잠재적인 공격자 제어 소스로 추적하도록 지시합니다. 엄격하게 격리된 백엔드 서비스에서는 `local` 소스가 무해하므로 모든 웹 마이크로서비스에 전역적으로 켜기보다는 CLI 유틸리티, 파서 및 개발자 도구에 선택적으로 `local`을 켜십시오.

**언어별 프레임워크 적용 범위**를 위해 CodeQL은 **모델 팩(데이터 확장)**을 사용하여 독점 내부 래퍼(예: 사내 Java RPC 프레임워크 또는 사용자 지정 Python 데이터베이스 헬퍼)를 이해합니다. 보안 팀은 복잡한 `.ql` 쿼리를 다시 작성하는 대신 사용자 지정 `sourceModel`, `sinkModel` 및 `summaryModel` 시그니처를 선언하는 YAML 데이터 확장 모델을 작성하여 CodeQL 확장 팩으로 게시하며, 이를 통해 표준 `security-extended` 쿼리가 내부 회사 SDK 전반에서 오염을 깔끔하게 추적할 수 있습니다.

또한 **쿼리 팩(query packs)**을 사용하면 AppSec 팀이 `qlpack.yml` 매니페스트와 함께 사용자 지정 `.ql` 규칙 및 `.qll` 라이브러리를 패키징하고 버전을 지정하여 GitHub Packages(`ghcr.io`)에 게시할 수 있습니다. `codeql-config.yml` 내부에서 `packs: [my-org/internal-auth-queries@1.4.0]`를 통해 게시된 팩을 참조하면 수십 개의 리포지토리에 원시 `.ql` 파일을 중복 저장하지 않아도 되며 제품 라인 전반에서 시맨틱 버전 고정이 가능해집니다.

:::warning 경로 필터는 워크플로 트리거에서 CodeQL 실행을 중단시키지 않습니다
`.github/workflows/codeql.yml`의 `on.pull_request.paths-ignore`와 `codeql-config.yml` 내부의 `paths-ignore`의 차이를 기억하십시오. `codeql-config.yml` 내부에 `tests/fixtures/**`를 넣으면 워크플로는 계속 실행하여 필수 PR 상태 검사를 충족하면서 CodeQL에 해당 디렉터리의 결과를 건너뛰거나 필터링하도록 지시합니다. GitHub Actions 워크플로 트리거에 `paths-ignore`를 넣으면 워크플로 실행 자체가 건너뛰어집니다.
:::

## 사용자 지정 쿼리 팩 거버넌스 및 롤아웃 검증

수십 개의 리포지토리에 걸쳐 사용자 지정 `.ql` 쿼리 팩이나 수정된 `codeql-config.yml`을 승격하는 것은 차단 모드로 새 WAF 규칙을 배포하는 것과 동일한 운영 위험을 수반합니다. 탐지 변경 사항을 세 가지 통제된 단계로 롤아웃하십시오.

1. **대표 리포지토리에서 벤치마킹**: 서로 다른 프레임워크를 사용하는 두세 개의 활성 서비스에 대해 후보 쿼리 팩을 실행하고, 기준 `security-extended` 스위트 대비 런타임 오버헤드와 경고량을 기록합니다.
2. **시맨틱 버전 태그를 통한 릴리스**: 팀이 검증된 정상 버전(`@1.4.0`)을 고정하고 새 규칙이 오탐을 유발할 경우 깔끔하게 롤백할 수 있도록 불변 태그를 사용하여 GitHub Packages(`ghcr.io`)에 쿼리 팩과 확장 팩을 게시합니다.
3. **게이트 적용 전 신호 대 잡음비 측정**: 차단 리포지토리 규칙 집합에 쿼리 범주를 추가하기 전에 권고 기간 동안 분류 결과(`fixed` 대 `false positive`)를 수집합니다.

이러한 단계적 롤아웃은 조직별 프레임워크와 내부 보안 불변성에 대한 탐지 적용 범위를 꾸준히 확장하면서도 CodeQL 검사에 대한 개발자의 신뢰를 유지합니다.

:::predict 확인 전 예측: Java CLI 도구가 디스크에서 신뢰할 수 없는 `.xml` 구성 파일을 읽고(`Files.readString`) 값을 XML 파서에 전달합니다. 기본 CodeQL 설정(`threat-models: remote`)에서는 XXE 취약점이 플래그 지정되지 않습니다. 그 이유는 무엇이며 어떤 단일 변경으로 이를 노출할 수 있습니까?
기본 **`remote`** 위협 모델에서는 로컬 파일 시스템 읽기가 신뢰할 수 있는 것으로 취급됩니다. (`init@v3` 또는 `codeql-config.yml`에서) **`threat-models: remote, local`**을 추가하면 로컬 파일 읽기와 CLI 인수가 신뢰할 수 없는 소스로 표시되어 기존 XXE 쿼리가 오염 경로를 추적할 수 있습니다.
:::

보험 엔지니어링 팀으로 돌아가면, `.github/codeql/codeql-config.yml` 내부에서 `security-and-quality`를 `security-extended`로 교체하고, `tests/fixtures/**` 및 `legacy/vendor/**`를 제외하며, 노이즈가 많은 유지 관리 태그를 필터링하고, CLI 수집 유틸리티에만 `local` 위협 모델링을 활성화함으로써 더 높은 위험의 결함을 포착하면서 개발자의 신뢰를 회복합니다.
