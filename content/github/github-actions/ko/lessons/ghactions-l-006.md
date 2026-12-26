---
id: ghactions-l-006
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-6
lang: ko
title: 통제된 범위를 위한 매트릭스 전략
summary: 작업 변형을 계획적으로 확장하고, include와 exclude로 조합을 조정하며, 실패 및 동시성 동작을 제어합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - use jobs.<job_id>.strategy.matrix.include
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.strategy.fail-fast
  - jobs.<job_id>.strategy.max-parallel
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
데스크톱 제품 팀은 세 가지 운영 체제와 두 가지 컴파일러 릴리스를 지원합니다. 현재 워크플로에는 거의 동일한 작업이 여섯 개 중복되어 있습니다. 블록 하나를 복사해 일곱 번째 작업을 추가했지만, 아티팩트 이름에 여전히 Linux라고 적혀 있어 릴리스 번들이 잘못된 출력을 조용히 덮어씁니다. 팀은 지원되는 조합을 표현하고, 지원되지 않는 조합 하나를 제외하고, 특수 진단 빌드를 추가하며, 바쁜 릴리스 주간에 러너 사용량을 제한하는 단일 작업 정의를 원합니다. 또한 실패 하나가 다른 변형을 중단해야 하는지도 알아야 합니다. 매트릭스 전략을 사용하면 이를 간결하게 표현할 수 있지만, 조합이 어떻게 구성되고 실패 제어가 실제로 무엇을 의미하는지 이해해야 합니다.
:::

## 알아야 할 내용

### 데카르트 곱과 작업 식별

매트릭스 전략은 값 배열을 바탕으로 하나의 작업을 여러 번 실행합니다. `os: [ubuntu-latest, windows-latest]`와 `compiler: [clang, gcc, msvc]`이 있으면 GitHub는 데카르트 곱을 만듭니다. 모든 운영 체제를 모든 컴파일러와 짝지어 여섯 번 실행합니다. 매트릭스 값은 `matrix` 컨텍스트를 통해 사용할 수 있습니다. 예를 들면 `${{ matrix.os }}`입니다. 이를 사용해 `runs-on`, 설정 입력값, 레이블 및 아티팩트 이름을 지정하면 생성된 각 작업이 자체 변형을 나타냅니다.

축을 더 추가하기 전에 조합 수를 계산하세요. 운영 체제 네 개, 언어 버전 세 개, 데이터베이스 버전 두 개가 있으면 기본 곱은 작업 24개를 포함합니다. 축을 하나 추가할 때마다 실행 수가 늘어납니다. 매트릭스는 반복마다 하나의 머신을 공유하는 루프가 아닙니다. 각 조합은 자체 러너 할당, 단계, 로그 및 출력을 갖는 별도의 작업 실행입니다. 따라서 독립적인 테스트를 쉽게 수행할 수 있지만, 용량과 비용도 고려해야 합니다.

### 무조건 곱을 늘리지 않고 include로 확장

`include`는 원래 매트릭스 조합에 적용되는 객체 목록입니다. include 객체는 기존 매트릭스 값을 덮어쓰지 않는 경우 조합에 메타데이터를 추가할 수 있습니다. 충돌하지 않는 필드가 일치하는 조합에 값을 선택적으로 추가할 수 있습니다. 기존 값을 대체하지 않고는 원래 조합에 추가할 수 없는 include 객체는 GitHub가 새 조합으로 추가합니다. include 항목은 순서대로 처리되며, 이후 항목은 원래 조합과 일치하는 경우 앞선 항목이 추가한 값을 덮어쓸 수 있습니다.

이 동작은 특수 빌드에서 중요합니다. 모든 조합에 `experimental: true` 속성을 추가하려면 해당 새 속성만 포함하는 include 객체를 넓게 적용할 수 있습니다. 기존 축 값과 충돌하는 추가 플랫폼 값을 넣으면 include는 기존 조합을 대체하는 대신 추가 구성을 만들 수 있습니다. 특히 여러 include 항목이 겹치는 경우 확장된 매트릭스를 검토하세요. 문법적으로 유효한 워크플로라도 릴리스 계획에서 예상한 것보다 많은 작업을 생성할 수 있습니다.

### exclude로 일치하는 조합 제거

`exclude`에는 확장된 집합에서 제거할 부분 매트릭스 조합이나 전체 매트릭스 조합이 나열됩니다. 지정된 키와 값이 일치하면 해당 조합이 제외됩니다. 제품을 빌드할 수 없는 운영 체제와 컴파일러 조합처럼 지원되지 않는 조합에 유용합니다. 모든 단계에 복잡한 조건부 건너뛰기를 넣기보다는 먼저 의미 있는 테스트 축을 선언한 다음, 지원되지 않는 특정 조합을 제거하는 편이 더 명확할 때가 많습니다.

제외 항목은 실제 호환성 또는 지원 경계를 문서화해야 합니다. 제외를 지나치게 사용하면 의도한 범위의 공백을 감출 수 있습니다. 축을 생략하면 제외가 한 조합만 제거하는지 여러 조합을 제거하는지 확인하세요. 워크플로 실행에서 최종 작업 목록을 검토하거나, 이에 의존하기 전에 매트릭스 로직을 검증하세요. 지원되는 변형 집합이 바뀌면 지원 결정에 맞춰 제외 항목도 업데이트하여 향후 유지 관리자가 해당 조합이 없는 이유를 알 수 있게 하세요.

### 실패 정책과 병렬 실행 제한

기본적으로 매트릭스의 fail-fast 동작은 continue-on-error가 아닌 작업 하나가 실패하면 대기 중이거나 진행 중인 매트릭스 작업을 취소합니다. `fail-fast: false`을 설정하면 나머지 조합이 완료될 때까지 실행되므로 각 플랫폼의 실패 세부 정보가 모두 필요할 때 유용합니다. 이 설정은 실패한 작업을 성공으로 바꾸지 않으며 실패한 조합의 결과도 변경하지 않습니다. `continue-on-error`를 사용해 작업을 실험용으로 지정하면 해당 작업의 실패가 동일한 fail-fast 응답을 유발하지 않도록 할 수 있지만, 이 상태는 신중하게 사용하세요. 워크플로 실패가 보고되는 방식이 달라집니다.

`max-parallel`은 동시에 실행되는 매트릭스 작업 수를 제한합니다. 전체 조합 수를 줄이지는 않습니다. 매트릭스가 작업 12개로 확장되고 `max-parallel`이 3이면, 매트릭스 작업은 한 번에 최대 세 개씩 실행되며 총 12개가 모두 실행될 수 있습니다. 제한된 자체 호스팅 러너 풀의 자원이 바닥나는 것을 방지하거나 공유 테스트 서비스의 부하를 줄이는 데 사용하세요. 제한을 낮게 설정하면 워크플로가 길어질 수 있으므로 용량과 릴리스 기한을 기준으로 설정하세요.

### 제어 설정 비교

| 설정 | 변경 사항 | 변경하지 않는 사항 |
|---|---|---|
| `include` | 호환되는 구성에 속성을 추가하거나 구성을 추가합니다 | 충돌하는 기존 축 값을 자동으로 대체하지 않습니다 |
| `exclude` | 일치하는 구성을 제거합니다 | 매트릭스 작업을 유지하면서 작업 단계 하나만 건너뛰지 않습니다 |
| `fail-fast` | 활성화된 경우 실패 후 다른 매트릭스 작업을 취소합니다 | 실패한 구성을 수정하거나 그 결과를 통과로 바꾸지 않습니다 |
| `max-parallel` | 동시에 실행되는 매트릭스 작업 수를 제한합니다 | 전체 매트릭스 조합 수를 줄이지 않습니다 |

## 실제 작동 방식

팀은 Ubuntu에서 Clang과 GCC를, Windows에서 MSVC를 지원합니다. macOS 진단 빌드도 유용하지만 아티팩트는 게시하지 않습니다. Ubuntu와 MSVC 조합은 지원되지 않습니다. 팀은 필요한 모든 플랫폼에서 전체 실패 정보를 얻고 작업을 동시에 세 개까지만 실행하려 합니다. 매트릭스는 기본 축을 표현하고, 지원되지 않는 조합을 제거한 다음, 진단 구성을 추가합니다. 단계는 매트릭스 값을 사용해 도구를 선택하고 아티팩트 이름을 지정합니다.

```yaml
jobs:
  build:
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      max-parallel: 3
      matrix:
        os: [ubuntu-latest, windows-latest]
        compiler: [clang, gcc, msvc]
        exclude:
          - os: ubuntu-latest
            compiler: msvc
          - os: windows-latest
            compiler: clang
          - os: windows-latest
            compiler: gcc
        include:
          - os: macos-latest
            compiler: clang
            diagnostic: true
    steps:
      - uses: actions/checkout@v4
      - name: Build
        run: ./scripts/build.sh "${{ matrix.compiler }}"
      - name: Name output
        run: echo "artifact=${{ matrix.os }}-${{ matrix.compiler }}" >> "$GITHUB_OUTPUT"
```

병합 전에 의도한 조합을 나열합니다. Linux 필수 빌드 두 개, Windows 필수 빌드 한 개, macOS 진단 빌드 한 개입니다. include 객체에는 새 OS 값이 있으며, `os`을 덮어쓰지 않고는 원래 OS 및 컴파일러 쌍과 합칠 수 없으므로 별도의 구성을 추가합니다. 제외 세 개를 적용하면 필요한 쌍이 남고 지원되지 않는 쌍은 제거됩니다. 병렬 실행 제한은 범위가 아니라 실행 일정을 제어합니다. fail-fast가 false이므로 컴파일러 하나가 실패해도 나머지 구성이 취소되지 않아 유지 관리자가 전체 플랫폼 보고서를 받을 수 있습니다.

이 예제의 셸 명령은 선택된 컴파일러 값을 사용하는 방법을 보여 주지만, 실제 운영 워크플로에서는 신뢰할 수 없는 값을 주의해서 전달하고 진단 변형의 아티팩트 게시를 별도로 관리해야 합니다. 실제 빌드에서는 `matrix.diagnostic != true`에 따라 아티팩트 업로드를 조건부로 수행하거나, 진단 행에 `publish: false`와 같은 매트릭스 속성을 포함하세요. 불완전한 차원으로 아티팩트 이름을 만들지 마세요. 이름을 고유하게 만드는 데 필요한 모든 값을 포함하세요. 두 작업이 동일한 아티팩트 이름을 업로드하면 후속 수집이 모호해지거나 업로드 작업의 동작에 따라 실패할 수 있습니다.

매트릭스에 예상보다 작업이 너무 많으면 먼저 기본 곱을 계산한 다음 include 추가 항목과 exclude 제거 항목을 반영하세요. 작업이 너무 적으면 범위가 넓은 제외 항목과 충돌을 덮어쓴다고 예상했던 include 객체를 살펴보세요. 확장된 작업 목록을 운영 산출물로 취급하세요. 검토자는 각 실행이 어떤 플랫폼과 도구 체인을 다루는지 예측할 수 있어야 합니다. 비용이 많이 드는 통합 테스트 모음이라면 풀 리퀘스트용 매트릭스를 작게 분리하고 전체 실행은 예약 실행으로 유지하는 방안을 고려하세요.

:::predict 증거: 기본 matrix는 Ubuntu와 Windows를 Clang, GCC, MSVC와 교차합니다. 지원되지 않는 세 쌍은 제외되고 macOS 진단 행 하나가 추가됩니다. `fail-fast`는 false이고 `max-parallel`은 3입니다. 팀은 어떤 테스트 범위와 동시 실행을 예상해야 합니까?
답변: 지원되는 기본 조합 세 개가 남고 충돌하는 macOS include가 진단 조합 하나를 추가합니다. 네 조합 모두 예약되며 한 번에 최대 세 개가 실행됩니다. 하나가 실패해도 나머지는 취소되지 않습니다.
:::

```oca-lab
{
  "id": "ghactions-l-006-matrix-review",
  "type": "branch",
  "title": "matrix 확장과 실패 동작 예측하기",
  "prompt": "가상의 지원 플랫폼 목록과 명시된 릴리스 요구 사항을 사용하세요.",
  "start": "expand",
  "nodes": {
    "expand": {
      "prompt": "기본 축은 Ubuntu와 Windows를 Clang, GCC, MSVC와 교차합니다. 제외 항목은 Ubuntu/MSVC, Windows/Clang, Windows/GCC입니다. `diagnostic: true`인 macOS/Clang 조합을 include합니다. 몇 개 조합이 남습니까?",
      "choices": [
        {
          "label": "네 개입니다. Ubuntu/Clang, Ubuntu/GCC, Windows/MSVC와 추가된 macOS/Clang 진단 조합입니다.",
          "verdict": "best",
          "outcome": "지원되는 기본 쌍이 남고 OS 값이 충돌하는 include가 별도 행을 추가합니다.",
          "explain": "OS 값을 바꾸지 않는 한 include는 기본 행에 병합될 수 없습니다.",
          "next": "failure"
        },
        {
          "label": "세 개입니다. `include`가 원래 운영 체제 중 하나를 대체하기 때문입니다.",
          "verdict": "avoid",
          "outcome": "추가 진단 구성이 계산에서 빠졌습니다.",
          "explain": "충돌하는 include는 축 값을 대체하는 대신 새 matrix 조합을 추가할 수 있습니다."
        }
      ]
    },
    "failure": {
      "prompt": "workflow는 `fail-fast: false`와 `max-parallel: 3`을 설정합니다. 필수 컴파일러 job 하나가 실패하고 네 조합이 모두 예약되어 있습니다. 운영자는 무엇을 예상해야 합니까?",
      "choices": [
        {
          "label": "다른 조합은 계속 끝날 수 있습니다. 동시에 실행되는 matrix job은 최대 세 개이며 실패한 조합의 상태는 실패로 남습니다.",
          "verdict": "best",
          "outcome": "동시 실행 한도를 넘지 않으면서 더 넓은 진단 정보를 수집합니다.",
          "explain": "`max-parallel`은 동시에 실행되는 job 수를 제한하고 `fail-fast: false`는 나머지 변형을 취소하지 않게 합니다."
        },
        {
          "label": "`max-parallel`이 전체 job 수를 제한하므로 세 job 뒤에 matrix가 중지됩니다.",
          "verdict": "avoid",
          "outcome": "동시 실행 한도를 테스트 범위 한도로 오해합니다.",
          "explain": "예약된 모든 조합은 유지됩니다. 한도는 한 번에 실행되는 수만 제어합니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **매트릭스 축이 위치에 따라 짝지어진다고 가정합니다.** 여러 배열은 모든 가능한 조합을 만듭니다.
- **`include`이 충돌하는 축 값을 대체한다고 예상합니다.** 대신 새 구성을 추가할 수 있습니다.
- **일치 여부를 확인하지 않고 광범위한 제외를 사용합니다.** 남아 있는 조합을 모두 나열하세요.
- **fail-fast를 테스트 성공 여부와 혼동합니다.** 다른 매트릭스 작업의 취소를 제어합니다.
- **`max-parallel`을 작업 수 제한으로 취급합니다.** 모든 조합이 예약된 상태에서 동시 실행 수를 제한합니다.
- **변형 간에 아티팩트 이름을 재사용합니다.** 출력을 고유하게 만드는 데 필요한 매트릭스 차원을 충분히 포함하세요.
:::

:::exam-lens 시험 중점 사항
- 여러 매트릭스 축으로 생성되는 작업 수를 계산합니다.
- `include`가 원래 조합을 수정하는 경우와 새 조합을 추가하는 경우를 예측합니다.
- `exclude` 항목이 어떤 구성을 제거하는지 파악합니다.
- 전체 진단 정보가 필요한지에 따라 fail-fast 동작을 선택합니다.
- `max-parallel`를 사용해 테스트 범위를 줄이지 않고 러너 용량에 맞춥니다.
:::

## 요약

- 매트릭스 축은 작업 구성의 데카르트 곱을 만듭니다.
- include는 호환되는 조합을 보강하거나 값이 충돌할 때 새 조합을 추가할 수 있습니다.
- exclude는 지정된 값과 일치하는 조합을 제거합니다.
- fail-fast는 실패 후 취소를 제어하고, max-parallel은 동시에 실행되는 작업 수를 제한합니다.
- 서로 다른 매트릭스 값으로 러너 선택과 고유한 출력 이름을 지정해야 합니다.
