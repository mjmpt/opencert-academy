---
id: ghactions-l-022
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-3
lang: ko
title: 메타데이터와 명확한 파일 구조로 액션 계약을 구축합니다
summary: 호출자가 안정적인 계약을 사용하도록 액션 메타데이터, 입력, 출력 및 런타임 파일을 정의합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - action metadata files use YAML syntax
  - the metadata filename must be either action.yml or action.yaml
  - Specifies whether this is a JavaScript action, a composite action, or a Docker container action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-javascript-action
  title: Creating a JavaScript action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Create a new file named action.yml
  - basic components needed to create and use a packaged JavaScript action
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
플랫폼 팀은 빌드 레이블 단계를 여섯 개 저장소에 복사해 두었습니다. 복사본마다 입력 이름이 다르고, 한 저장소는 릴리스에 포함되지 않은 JavaScript 파일을 가리킵니다. 팀은 명확한 디렉터리 구조와 호출자가 이해하고 유지 관리할 수 있는 인터페이스를 갖춘 재사용 가능한 액션을 원합니다.
:::

## 알아야 할 내용

### 메타데이터는 액션의 진입 계약입니다

사용자 지정 액션에는 `action.yml` 또는 `action.yaml`라는 메타데이터 파일이 필요합니다. GitHub는 `action.yml`를 권장합니다. 이 파일은 액션의 이름과 설명을 지정하고, 선택적 입력과 출력을 선언하며, 액션의 실행 방식을 식별합니다. 이 파일은 워크플로 파일이 아닙니다. 워크플로는 단계를 통해 액션을 호출하고, 메타데이터는 해당 단계가 호출하는 액션 구현을 설명합니다.

`runs` 섹션에서 구현 유형과 실행 세부 정보를 결정합니다. JavaScript 액션은 `node24`와 같은 런타임 및 `main` 파일을 지정합니다. 복합 액션은 `using: composite`를 사용하고 단계를 나열합니다. Docker 액션은 이미지 또는 Dockerfile과 진입점을 설명합니다. 메타데이터와 구현 파일은 서로 일치해야 합니다. 런타임 유형을 변경하는 것은 외관상의 수정이 아닙니다. 액션에 필요한 파일과 런타임 설정이 달라집니다.

메타데이터는 호출자 계약의 일부입니다. 입력 ID는 입력 맵 내에서 고유해야 하며 지원되는 식별자 문자를 사용해야 합니다. `working-directory` 또는 `report-path`와 같이 안정적이고 의미가 분명한 소문자 ID를 사용합니다. 모든 입력에 유용한 설명을 제공합니다. `required`를 사용해 예상되는 호출자 계약을 전달하고, 안전한 기본값이 있는 경우 `default`을 사용합니다. 설정 누락을 감추려고 기본값을 임의로 만들지 마세요. 올바른 동작에 필요한 값은 액션 구현에서도 계속 검증해야 합니다.

JavaScript 액션에서는 선언된 입력을 문서화된 입력 메커니즘으로 사용할 수 있습니다. 복합 액션은 동일한 `INPUT_<NAME>` 환경 변수를 자동으로 받지 않습니다. 복합 액션의 단계는 `inputs` 컨텍스트를 통해 입력을 읽을 수 있습니다. 액션을 한 구현 유형에서 다른 유형으로 조정할 때 이 차이가 중요합니다. 호출자가 문법적으로 유효한 `with` 키를 전달해도 구현에서 다른 메커니즘이나 식별자를 읽으면 값이 비어 있을 수 있습니다.

### 출력은 이후 단계에서 사용할 값을 설명합니다

액션은 후속 단계에 출력을 제공할 수 있습니다. JavaScript 및 Docker 액션은 메타데이터에서 출력 식별자와 설명을 선언할 수 있습니다. 복합 액션은 표현식을 사용해 출력 값을 단계 출력에 매핑합니다. 그러면 호출자는 액션 단계 ID와 출력 ID를 참조합니다. 예를 들면 `steps.label.outputs.short-name`와 같습니다. 메타데이터, 구현 및 워크플로의 이름이 서로 일치해야 합니다.

출력은 작고 목적에 맞게 유지합니다. 이후 워크플로 단계에서 생성된 태그, 보고서 경로 또는 판단 값이 필요하다면 출력으로 제공합니다. 대용량 빌드 파일을 전달하는 용도로 출력을 사용하지 마세요. 파일에는 아티팩트가 적합하고, 값에는 출력이 적합합니다. 출력 선언은 계약을 문서화하며, 구현은 런타임에 해당 값을 설정해야 합니다.

### 디렉터리 구조는 액션의 사용 방식에 따라 달라집니다

JavaScript 액션으로 게시하는 저장소에는 일반적으로 `action.yml`, 소스 코드, 배포 번들, 패키지 파일, 테스트 및 README가 포함됩니다. 메타데이터는 보통 `dist/` 아래의 빌드된 파일을 가리킵니다. 소스 디렉터리는 유지 관리에 유용하지만, GitHub가 참조된 경로의 패키징된 런타임 파일을 받아야 합니다. 종속성을 배포 파일에 번들로 포함하면 워크플로 중에 최종 사용자가 패키지를 설치한다고 가정하지 않아도 됩니다.

로컬 액션은 `.github/actions/create-label`과 같은 저장소 디렉터리에 둘 수 있습니다. 저장소를 체크아웃한 후 호출자는 `uses: ./.github/actions/create-label`을 사용해 해당 경로를 참조합니다. 해당 폴더에는 메타데이터와 구현에 필요한 파일이 있어야 합니다. 체크아웃이 없거나 경로가 잘못되면 GitHub가 로컬 액션을 불러올 수 없습니다. 원격 액션은 저장소와 참조를 사용해 호출합니다. 선택한 참조의 릴리스에는 동일하게 메타데이터와 런타임 파일이 필요합니다.

README에는 목적, 입력, 출력, 환경 변수, 시크릿 및 호출 예시를 설명합니다. README는 기계 판독 가능한 메타데이터를 대체하지 않습니다. 예시는 실제 계약과 일치하도록 유지합니다.

### 재사용 시 예측 가능한 동작을 유지해야 합니다

호출자의 작업 디렉터리, 도구, 운영 체제 또는 저장소 구조에 대한 숨은 가정을 피하세요. 필요한 가정을 문서화하거나 감지합니다. 입력 경로가 워크스페이스 기준인지 액션 폴더 기준인지 정의하고, 제한된 값은 검증합니다.

출력 이름은 내부 변수명이 아니라 결과를 나타내도록 지정합니다. 호출자가 구현 세부 정보에 의존하지 않는다면 JavaScript 구현에서 복합 구현으로 리팩터링해도 인터페이스가 유지되어야 합니다. 반대로 새 구현에서 기본 동작, 입력 해석 또는 출력의 의미가 달라진다면 호환된다고 주장하지 마세요. 버전을 변경할 때 기존 호출자를 기준으로 검토해야 합니다.

## 실제 작동 방식

플랫폼 팀은 이미 러너에서 사용할 수 있는 셸 단계 두 개로 작업을 구성하므로 로컬 복합 액션으로 `.github/actions/build-label`를 만듭니다. 호출자는 소스를 체크아웃하고, 액션을 호출하며, 이후 단계에서 출력 하나를 읽습니다. 액션 디렉터리에는 `action.yml`, README 및 단계에서 참조하는 스크립트 파일이 포함됩니다. 각 실행 명령은 셸을 지정하며, 스크립트 경로는 액션 디렉터리 또는 명시적인 액션 경로를 기준으로 확인됩니다.

간략한 메타데이터 계약은 다음과 같습니다.

```yaml
name: Build label
description: Create a short label from a release name
inputs:
  release-name:
    description: Release name to normalize
    required: true
outputs:
  short-label:
    description: Normalized label for later steps
    value: ${{ steps.normalize.outputs.label }}
runs:
  using: composite
  steps:
    - id: normalize
      shell: bash
      env:
        RELEASE_NAME: ${{ inputs.release-name }}
      run: echo "label=${RELEASE_NAME}" >> "$GITHUB_OUTPUT"
```

이 예시는 매핑 방식을 보여 줍니다. 실제 운영 액션이라면 입력도 검증하고 `GITHUB_OUTPUT`에 기록하는 형식에 맞게 출력 값을 안전하게 인코딩해야 합니다. 값을 환경 변수로 전달하면 표현식을 셸 소스에 직접 넣지 않아도 됩니다. 워크플로는 `uses: ./.github/actions/build-label`으로 액션을 호출하고, `label`와 같은 ID를 할당하며, `with` 아래에 `release-name`를 전달합니다. 후속 단계는 `steps.label.outputs.short-label`을 읽습니다.

복사본을 대체하기 전에 팀은 식별자를 표준화하고 메타데이터, 구현, README 및 예시 호출을 함께 업데이트합니다. 테스트 워크플로에서는 유효한 값, 형식이 잘못된 값, 후속 단계에서 받은 출력을 확인합니다.

팀이 나중에 복합 액션을 JavaScript로 변환해도 공개 `with` 입력 및 출력 이름은 유지할 수 있습니다. 메타데이터에서는 `runs` 섹션을 지원되는 Node 런타임으로 변경하고 `main`이 번들된 진입 파일을 가리키도록 합니다. JavaScript 코드는 선언된 입력을 읽고 Actions 툴킷 또는 문서화된 워크플로 명령을 통해 출력을 기록합니다. 배포 번들과 필수 패키지는 저장소 참조에 포함되어야 합니다. README에는 새 런타임 또는 플랫폼에 대한 가정을 명시해야 합니다.

| 계약 항목 | 메타데이터 또는 위치 | 호출자 상호작용 |
|---|---|---|
| 표시 이름 및 설명 | `name`, `description` | 작업 로그에서 액션을 식별합니다 |
| 입력 | `inputs.<id>` | 단계의 `with` 맵으로 전달됩니다 |
| 출력 | `outputs.<id>` 및 구현 | 액션 단계 ID로 읽습니다 |
| 구현 유형 | `runs.using` | 액션 실행 모델을 결정합니다 |
| JavaScript 진입 파일 | `runs.main` | 선택한 액션 참조에 있어야 합니다 |
| 복합 단계 | `runs.steps` | 작업에서 하나의 단계로 실행됩니다 |
| 사용자 안내 | `README.md` | 사용법, 동작 및 가정을 설명합니다 |

:::predict 증거: 6개 repository가 같은 build-label action을 호출하지만 한 복사본은 다른 입력 ID를 사용하고 다른 하나는 선택한 release ref에 없는 파일을 `runs.main`으로 가리킵니다. 호출자를 이전하기 전에 무엇을 수정해야 합니까?
답변: 공개 입력 및 출력 ID를 표준화하고 선택한 ref에 metadata 진입 파일과 패키징된 런타임 파일이 있는지 확인한 다음 README와 호출자를 같은 계약으로 갱신합니다.
:::

:::warning 일반적인 문제
- **`action.yml`을 워크플로처럼 취급합니다.** 워크플로는 작업과 트리거를 정의합니다. 액션 메타데이터는 입력, 출력 및 액션 구현을 정의합니다.
- **메타데이터가 배포되지 않은 소스를 가리킵니다.** 생성된 번들을 포함해 선택한 참조에 정확한 진입 파일이 있는지 확인합니다.
- **복합 액션 입력이 자동으로 환경 변수가 된다고 가정합니다.** `inputs` 컨텍스트로 읽거나 단계의 `env`에 명시적으로 매핑합니다.
- **출력을 선언했지만 설정하지 않습니다.** 구현이 출력을 기록하고 호출자가 일치하는 ID를 사용하는지 확인합니다.
- **검증 없이 모든 입력을 필수로 설정합니다.** 메타데이터는 의도를 전달하며, 필수 데이터가 없을 때 코드는 유용한 오류를 표시해야 합니다.
- **README에 다른 인터페이스를 문서화합니다.** 예시가 메타데이터의 ID 및 기본값과 일치하도록 유지합니다.
:::

:::exam-lens 시험 핵심 내용
- 필수 메타데이터 파일 이름과 `name`, `description`, `inputs`, `outputs` 및 `runs`의 목적을 파악합니다.
- JavaScript 메타데이터를 런타임 및 `main` 진입 파일에 연결합니다.
- 복합 액션과 JavaScript 액션의 메타데이터 구조를 구분합니다.
- 워크플로 호출에서 구현까지 입력 또는 출력 식별자를 추적합니다.
- 로컬 액션 또는 릴리스 액션에 적절한 디렉터리 및 패키지 구조를 선택합니다.
:::

## 요약

- `action.yml`은 워크플로 정의가 아니라 사용자 지정 액션의 메타데이터 계약입니다.
- `runs` 선언은 구현 유형과 필요한 런타임 파일을 식별합니다.
- 입력 ID, 출력 ID, 구현 코드 및 호출자 참조가 일치해야 합니다.
- 복합 액션은 자체 `inputs` 컨텍스트를 사용하고 단계 출력에서 복합 출력을 매핑합니다.
- 호출자가 사용하는 정확한 액션 참조에 메타데이터가 지정한 파일을 패키징합니다.
- README 예시를 기계 판독 가능한 계약과 일치시킵니다.
