---
id: ghactions-l-020
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-1
lang: ko
title: 작업에 사용할 사용자 지정 액션 유형 선택
summary: JavaScript, Docker 컨테이너, 복합 액션을 런타임 및 패키징 요구 사항에 따라 비교합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/custom-actions
  title: About custom actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Docker container, JavaScript, and composite actions
  - metadata file to define the inputs, outputs, and runs configuration
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - metadata file that uses YAML syntax
  - runs configuration for your action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-composite-action
  title: Creating a composite action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - series of workflow job steps into a single action
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
한 소프트웨어 팀의 세 저장소에서 동일한 릴리스 노트 검사를 반복합니다. 한 검사는 러너에 이미 있는 셸 명령만 필요합니다. 두 번째 검사는 특정 시스템 라이브러리가 필요하고, 세 번째는 GitHub API를 호출하며 Linux, macOS, Windows에서 실행되어야 합니다. 플랫폼 엔지니어는 각 요구 사항에 적절하게 패키징할 액션 유형을 선택해야 합니다. 반복되는 각 단계를 모두 같은 구현 문제로 취급해서는 안 됩니다.
:::

## 알아야 할 내용

### 액션은 재사용 가능한 작업입니다

액션은 워크플로가 다른 단계와 결합하여 작업을 완료할 수 있는 개별 작업입니다. 사용자 지정 액션은 저장소와 상호작용하거나, GitHub API를 사용하거나, 사용 가능한 다른 API를 호출할 수 있습니다. 입력, 출력 및 환경 변수를 정의할 수 있습니다. 액션 메타데이터 파일은 GitHub에서 액션을 호출하는 방법을 선언하며, 파일 이름은 `action.yml` 또는 `action.yaml`입니다. GitHub 문서에서는 `action.yml`를 권장 표기로 안내합니다.

알아야 할 사용자 지정 액션 유형은 JavaScript, Docker 컨테이너, 복합의 세 가지입니다. 작업에 필요한 런타임 경계에 따라 유형을 선택합니다. 복합 액션은 여러 워크플로 단계를 하나의 액션 호출로 묶습니다. JavaScript 액션은 러너에서 코드를 직접 실행합니다. Docker 액션은 컨테이너 환경과 함께 코드를 패키징하며 Linux 러너로 제한됩니다. 이러한 차이는 이식성, 종속성 및 실행 오버헤드에 영향을 줍니다.

### 복합 액션은 단계를 패키징합니다

팀이 로컬 도구 설정, 검사 실행, 요약 작성처럼 기존 워크플로 단계를 여러 개 패키징하려는 경우 복합 액션이 유용합니다. 작업을 러너에서 실행되는 일련의 단계로 유지하면서 YAML 반복을 줄여 줍니다. 별도의 운영 체제 이미지를 제공하지는 않습니다. 러너에 해당 단계에 필요한 도구가 있어야 하며, 그렇지 않으면 액션에서 도구를 설치해야 합니다.

복합 액션 메타데이터는 `runs.using: composite`을 사용하며, 개별 단계는 그 아래의 `runs.steps`에 배치합니다. 복합 액션에서는 `inputs` 컨텍스트를 통해 입력을 읽을 수 있습니다. 복합 액션이 JavaScript 또는 Docker 액션과 동일한 `INPUT_<NAME>` 환경 변수 규칙을 자동으로 받는다고 가정하지 마세요. 메타데이터 참조 문서에서 이 차이를 설명합니다.

### JavaScript 액션은 러너에서 실행됩니다

JavaScript 액션은 액션 코드를 워크플로 환경과 분리하며 러너에서 직접 실행합니다. GitHub 문서에서는 컨테이너 빌드 및 가져오기 지연이 없으므로 Docker 컨테이너 액션보다 빠르다고 설명합니다. GitHub 호스팅 Ubuntu, Windows, macOS 러너 간 호환성을 확보하려면 패키징된 JavaScript는 순수 JavaScript여야 하며, 추가 바이너리가 설치되어 있다고 가정해서는 안 됩니다.

`runs` 메타데이터는 Node 런타임과 패키징된 진입점을 지정합니다. 예를 들어 현재 튜토리얼에서는 `using: node24` 및 `main: dist/index.js`를 사용합니다. 런타임과 패키징을 액션이 지원하는 환경에 맞추세요. 작업에 모든 대상 이미지에 설치되어 있지 않을 수 있는 네이티브 프로그램이 필요하다면 JavaScript 유형을 선택하는 것만으로 해당 종속성이 생기지는 않습니다.

### Docker 액션은 환경을 패키징합니다

작업에 제어된 운영 체제, 종속성, 도구 또는 이미지에 번들로 포함된 코드가 필요한 경우 Docker 컨테이너 액션이 적합합니다. 이렇게 하면 사용자를 위한 실행 환경을 더 일관되게 만들 수 있습니다. 그 대가로 컨테이너를 빌드하고 가져오는 데 지연이 발생하며, 문서의 비교에서 Docker 액션은 JavaScript 액션보다 느립니다.

Docker 컨테이너 액션은 Linux 러너에서만 실행됩니다. 자체 호스팅 러너는 Linux를 사용하고 Docker가 설치되어 있어야 합니다. 이는 단순한 성능 선호가 아니라 엄격한 플랫폼 제약입니다. Windows 또는 macOS가 포함된 매트릭스 워크플로에서는 모든 변형에서 Docker 액션을 실행할 수 없습니다. 팀은 매트릭스를 변경하거나, 다른 유형을 선택하거나, 플랫폼별 작업을 분리해야 합니다.

| 액션 유형 | 패키징 및 실행 | 플랫폼 제약 | 적합한 용도 |
|---|---|---|---|
| 복합 | 여러 워크플로 단계가 러너에서 실행됩니다 | 러너 플랫폼 및 설치된 도구를 사용합니다 | 기존 명령 및 설정 단계 재사용 |
| JavaScript | 패키징된 JavaScript가 러너에서 직접 실행됩니다 | 순수 JavaScript는 호스팅 Ubuntu, Windows, macOS를 지원합니다 | 외부 바이너리에 대한 가정이 거의 없는 API 로직 |
| Docker 컨테이너 | 코드와 종속성이 컨테이너에서 실행됩니다 | Linux 러너가 필요하며, 자체 호스팅 러너에는 Docker가 필요합니다 | 제어된 운영 체제 및 종속성 환경 |

### 메타데이터는 인터페이스를 설명합니다

세 유형 모두 YAML 형식의 액션 메타데이터가 필요합니다. 파일은 액션의 이름과 설명을 지정합니다. 선택적 입력은 액션이 런타임에 기대하는 값을 설명합니다. 출력은 워크플로에서 사용할 수 있는 값을 설명합니다. `runs` 섹션은 실행 모델과 진입점 또는 단계를 지정합니다. 이 메타데이터를 읽으면 구현 파일을 살펴보기 전에 액션 유형을 파악할 수 있는 경우가 많습니다.

`required: true`로 표시된 입력은 사용자와 도구를 위한 메타데이터이지만, 해당 입력이 생략되었다는 이유만으로 GitHub에서 자동으로 오류를 반환하지는 않습니다. 액션 구현에서 입력을 검증해야 할 수 있습니다. 안전하고 재사용 가능한 액션을 만들 때 이 점이 중요합니다. 유용한 메타데이터를 정의하고, 필수 값이 누락되거나 형식이 잘못된 경우 명확하게 실패하도록 해야 합니다.

## 실제 작동 방식

릴리스 노트 검사는 팀의 호스팅 러너에서 이미 작동하는 세 가지 명령으로 구성됩니다. 엔지니어는 `action.yml` 파일이 있는 복합 액션 디렉터리를 만들고 명령을 `runs.steps` 아래에 배치합니다. 그러면 액션을 사용하는 워크플로는 `uses: ./.github/actions/release-check`를 통해 로컬 액션을 호출합니다. 인터페이스는 `inputs` 컨텍스트를 통해 디렉터리 입력을 받을 수 있으며, 개별 단계는 선택된 러너에서 계속 실행됩니다.

API 주석 액션은 JavaScript 액션으로 구현됩니다. 메타데이터는 Node 런타임과 번들로 묶인 `dist/index.js` 진입점을 선언합니다. 액션에 종속성이 필요한 경우 빌드 프로세스에서 패키징된 출력에 종속성을 포함해야 합니다. 세 가지 호스팅 운영 체제를 모두 지원하기 위해 코드에서는 번들로 묶이지 않은 외부 명령이 설치되어 있다고 가정하지 않습니다. 그러면 테스트 매트릭스에서 Ubuntu, Windows, macOS의 액션을 테스트할 수 있습니다.

시스템 라이브러리 검사기에는 러너 이미지에 일관되게 제공되지 않는 Linux 배포판 패키지가 필요합니다. 팀은 라이브러리와 검사기를 Docker 액션으로 패키징합니다. 메타데이터는 Dockerfile을 가리키며, Dockerfile은 종속성을 설치하고 진입점을 설정합니다. 워크플로는 Linux 작업에서만 이 액션을 실행합니다. 팀은 명시적인 환경을 얻는 대가로 컨테이너 시작 시간이 늘어나는 것을 감수합니다.

요약된 복합 액션은 메타데이터 형식을 보여 줍니다.

```yaml
name: Release note check
description: Validate release notes with runner tools
runs:
  using: composite
  steps:
    - name: Check release notes
      shell: bash
      run: ./scripts/check-release-notes.sh
```

액션을 공유하기 전에 엔지니어는 호출자와 구현 사이의 경계를 검토합니다. 입력은 문서화하고, 출력에는 안정적인 이름을 사용하며, 액션은 필요하지 않은 시크릿에 접근한다고 가정해서는 안 됩니다. 복합 액션에서는 각 `run` 단계의 셸을 지정합니다. JavaScript 또는 Docker 액션에서는 `runs` 필드가 저장소에 있는 패키징 파일 또는 컨테이너 정의를 가리키는지 확인합니다.

액션이 같은 저장소에 있으면 워크플로 참조에 로컬 경로를 사용하고, 별도로 게시된 경우 소유자/저장소 참조를 사용합니다. 사용자는 워크플로 단계 묶음을 호출하는지, 런타임 환경에서 실행되는 코드를 호출하는지 알아야 합니다. 실행 실패를 조사할 때는 먼저 액션 유형과 메타데이터를 확인한 다음 관련 진입점, Dockerfile 또는 복합 단계를 살펴봅니다.

### 작동 진단: package를 런타임 경계와 연결하기

시나리오의 릴리스 검사 세 가지는 경계가 서로 다릅니다. 선택된 runner에서 기존 셸 명령을 재사용하려면 composite action이 적합합니다. 호출자가 runner를 제공하고 composite가 그 안에서 step을 실행합니다. 번들로 제공된 Linux environment가 필요한 시스템 라이브러리 검사에는 Docker action이 적합하지만 Windows 또는 macOS matrix 변형은 지원하지 못합니다. 세 호스팅 운영 체제 모두에서 실행해야 하는 API annotation 도구는 추가 binary가 설치되어 있다는 가정 없이 패키징할 수 있다면 JavaScript action에 적합합니다.

빠르다고 설명되어 있다는 이유만으로 JavaScript를 선택하지 마세요. action이 대상 image마다 일관되게 설치되지 않은 native 프로그램에 의존한다면 JavaScript를 선택해도 해당 프로그램이 설치되지 않습니다. 마찬가지로 이 단원에서 Docker action을 Linux runner로 제한한다고 했는데도 크로스 플랫폼 matrix에 Docker를 선택하지 마세요. 선택한 유형의 metadata와 실제 package 진입점을 검증합니다.

:::predict 증거: 팀은 이미 선택한 runner에서 작동하는 셸 step 세 개를 반복합니다. 다른 검사에는 번들 Linux image에만 있는 시스템 라이브러리가 필요하고 API annotation 도구는 추가 binary를 가정하지 않고 Ubuntu, Windows, macOS에서 실행되어야 합니다. 각 요구 사항에 어떤 action 유형이 적합합니까?
반복되는 runner step에는 composite action, Linux의 시스템 라이브러리에는 Docker container action, 크로스 플랫폼 API annotation에는 JavaScript action을 사용합니다. composite action의 runner는 호출자가 선택하며 Docker는 Windows와 macOS 변형을 지원하지 않습니다. annotation 도구가 추가 binary에 의존하지 않으므로 이 경우 JavaScript가 적합합니다.
:::

```oca-lab
{
  "id": "gha-020-action-type-selection",
  "type": "branch",
  "title": "각 런타임 요구에 맞는 action 유형 선택하기",
  "prompt": "가상 팀 증거: 반복되는 셸 명령은 선택된 각 runner에서 이미 작동합니다. 다른 검사에는 Linux environment에 번들된 시스템 라이브러리가 필요합니다. API annotation 도구는 추가 binary를 가정하지 않고 Ubuntu, Windows, macOS에서 실행되어야 합니다. 반복 step 유형을 고른 다음 크로스 플랫폼 API 로직 유형을 선택하세요.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "호출자가 선택한 runner에서 실행할 반복 셸 순서에 맞는 유형은 무엇입니까?",
      "choices": [
        {
          "label": "모든 재사용 action에 자체 environment가 필요하므로 Docker action입니다.",
          "verdict": "avoid",
          "outcome": "Docker는 container 경계를 추가하고 이 단원에서는 Linux runner로 제한됩니다.",
          "explain": "기존 runner 도구가 요구 사항을 충족하면 OS image를 추가하지 마세요."
        },
        {
          "label": "기존 workflow step을 묶는 composite action입니다.",
          "verdict": "best",
          "outcome": "composite는 step을 묶고 외부 job은 계속 runner를 선택합니다.",
          "explain": "재사용 단위가 runner step 순서라면 composite를 사용합니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "추가 binary가 필요하지 않은 Ubuntu, Windows, macOS용 API annotation에는 어떤 유형이 적합합니까?",
      "choices": [
        {
          "label": "패키징된 순수 JavaScript를 사용하는 JavaScript action입니다.",
          "verdict": "best",
          "outcome": "제시된 제약은 문서에 설명된 크로스 플랫폼 JavaScript 적합성에 맞습니다.",
          "explain": "action이 가져오는 모듈이 런타임 package에 포함되어 있는지 확인합니다."
        },
        {
          "label": "모든 matrix 변형에서 Docker container action을 사용합니다.",
          "verdict": "avoid",
          "outcome": "Docker action은 Linux runner에서만 실행되므로 Windows와 macOS 변형을 충족할 수 없습니다.",
          "explain": "action 유형을 고를 때 플랫폼 경계를 지킵니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **크로스 플랫폼 작업에 Docker를 선택합니다.** Docker 컨테이너 액션에는 Linux 러너가 필요하므로 Linux 작업에 한정하거나 다른 설계를 사용합니다.
- **복합 액션이 이미지를 제공한다고 가정합니다.** 복합 액션은 단계를 패키징하며, 해당 단계는 여전히 러너 도구에 의존합니다.
- **이식 가능한 JavaScript에서 외부 바이너리에 의존합니다.** 순수 JavaScript를 사용하거나 런타임 환경을 명시적으로 제한하고 준비합니다.
- **`required: true`을 런타임 검증으로 취급합니다.** 액션 코드에서 입력을 확인하고 잘못된 값에 대해 명확한 오류를 반환합니다.
- **메타데이터가 번들로 묶이지 않은 진입점을 가리킵니다.** 선언된 기본 파일이 패키징된 액션에 있는지 확인합니다.
:::

:::exam-lens 시험 핵심 내용
- `runs` 메타데이터로 JavaScript, Docker 컨테이너, 복합 액션을 식별합니다.
- 호스트 러너에서 실행되는 워크플로 단계를 묶으려면 복합 액션을 선택합니다.
- 지원되는 호스팅 플랫폼 전반에서 직접 실행할 패키징된 코드에는 JavaScript를 선택합니다.
- Docker 컨테이너 액션을 선택할 때 Linux 전용 제약을 적용합니다.
- 메타데이터 YAML이 입력, 출력 및 실행 구성을 정의하는 방식을 설명합니다.
:::

## 요약

- 사용자 지정 액션은 작업을 재사용 가능하게 만들며 액션 메타데이터 YAML 파일을 통해 인터페이스를 선언합니다.
- 복합 액션은 단계를 결합하지만 별도의 운영 체제 환경을 패키징하지 않습니다.
- JavaScript 액션은 러너에서 직접 실행되며 이식성을 위해 지원되지 않는 바이너리가 있다고 가정하지 않아야 합니다.
- Docker 액션은 종속성을 패키징하지만 Linux 러너가 필요하고 컨테이너 시작 오버헤드가 추가됩니다.
- 종속성, 대상 플랫폼 및 필요한 런타임 경계에 따라 액션 유형을 선택합니다.
