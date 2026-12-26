---
id: ghactions-l-002
exam: github-actions
objective_ids:
- gha-author-2
lang: ko
title: 재사용 가능한 워크플로에 형식이 지정된 입력과 비밀 전달하기
summary: 릴리스 구성과 자격 증명을 명시적으로 유지하는 디스패치 입력 및 재사용 가능한 워크플로 계약을 정의합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
  - You can configure your workflows to run when specific activity on GitHub happens
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A workflow is a configurable automated process made up of one or more jobs
  - You must create a YAML file to define your workflow configuration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief 시나리오
한 소프트웨어 회사에는 동일한 서명 패키지 형식을 릴리스하는 제품 저장소가 여섯 개 있습니다. 각 저장소에는 수동 릴리스 워크플로가 필요하지만, 보안 팀은 서명 단계를 하나의 중앙 워크플로에서 관리하려고 합니다. 호출자는 모든 저장소에 구현을 복사하지 않고 릴리스 채널과 서명 자격 증명을 전달해야 합니다. 릴리스가 실패하면 호출자가 선택한 값과 호출된 워크플로의 계약을 추적할 수 있어야 합니다.
:::

## 알아야 할 내용

### 수동 입력은 사용자 인터페이스입니다

워크플로는 사람이나 자동화 운영자가 실행 시 제공할 `workflow_dispatch` 입력을 선언할 수 있습니다. 입력 정의에는 설명, 필수 여부, 기본값, 유형을 지정할 수 있습니다. 선택 입력은 사용자 인터페이스에서 허용된 값만 선택하도록 제한합니다. 불리언과 숫자는 텍스트가 아닌 데이터를 검증되지 않은 문자열보다 정확하게 표현합니다. 입력은 의도된 작업을 설명하는 데 도움이 되지만, 호출자가 해당 작업을 수행할 권한이 있음을 증명하지는 않습니다.

수동으로 디스패치된 워크플로가 실행되면 `inputs` 컨텍스트를 통해 입력에 접근할 수 있습니다. 이전 버전과의 호환성을 위해 `github.event.inputs` 컨텍스트도 제공되지만, 이 이전 컨텍스트를 통한 불리언 값은 문자열로 표현됩니다. 선언한 유형이 중요하다면 `inputs` 컨텍스트를 우선 사용하세요. 배포, 파일 경로 또는 명령에 영향을 주는 지점에서 값을 검증하세요. 자유 형식 입력을 셸 구문에 직접 끼워 넣지 마세요.

### 재사용 가능한 워크플로에는 계약이 있습니다

재사용 가능한 워크플로는 `on` 아래에 `workflow_call`를 선언하는 YAML 워크플로 파일입니다. 이 파일은 `.github/workflows` 바로 아래에 있어야 합니다. 그 아래의 하위 디렉터리는 재사용 가능한 워크플로 파일에서 지원되지 않습니다. 호출되는 워크플로는 허용할 입력과 비밀을 선언합니다. 입력에는 유형이 있으며 필수로 지정할 수 있습니다. 호출자는 이를 단계가 아니라 `uses`를 사용하는 작업으로 호출합니다.

호출자는 일반 구성을 `with`을 통해 전달합니다. 비밀은 각각 이름을 지정하거나, 지원되는 조직 또는 엔터프라이즈 컨텍스트에서 `inherit`을 사용하여 `secrets`을 통해 전달합니다. 이름을 지정해 전달하면 인터페이스가 명확해지고 검토자가 워크플로 경계를 넘는 자격 증명을 확인하기 쉽습니다. 호출자가 생략한 비밀은 빈 값으로 처리될 수 있으므로 필수 선언과 런타임 검증이 모두 중요합니다. `required` 선언은 값이 전달되었는지 확인하지만, 저장된 비밀에 값이 채워져 있음을 보장하지는 않습니다.

호출된 워크플로는 해당 워크플로의 작업에 환경을 설정해 환경 비밀을 사용할 수 있습니다. 호출자는 재사용 가능한 워크플로 호출 작업에 `environment` 키워드를 지정할 수 없습니다. 이는 환경이 조직 또는 저장소 비밀과 같은 이름의 비밀을 제공하는 경우 중요합니다. 해당 환경을 선택하는 작업에서는 환경 수준 값이 우선합니다. 검토자가 적용되는 보호 규칙을 알 수 있도록 호출된 워크플로에서 소유 환경을 명확히 표시하세요.

비밀은 필요한 워크플로에만 전달해야 합니다. 작은 이름 지정 인터페이스로 충분하다면 `secrets: inherit`을 사용하지 마세요. 조직 내에서 엄격하게 관리되는 워크플로에는 상속 방식이 편리하지만, 호출 지점에서 사용할 수 있는 자격 증명 집합이 덜 명확해집니다. 재사용 가능한 워크플로는 코드 재사용을 위한 것이며 자동으로 신뢰 경계를 형성하지는 않습니다. 호출된 워크플로를 수정할 수 있는 사람은 누구나 입력과 비밀이 사용되는 방식에 영향을 줄 수 있습니다.

| 데이터 | 호출된 워크플로에서 선언 | 호출자에서 전달 | 일반적인 용도 |
|---|---|---|---|
| 문자열 입력 | `type: string` | `with` | 릴리스 채널 또는 아티팩트 이름 |
| 불리언 입력 | `type: boolean` | `with` | 제어된 선택적 검사 활성화 |
| 숫자 입력 | `type: number` | `with` | 범위가 제한된 재시도 횟수 또는 버전 구성 요소 |
| 비밀 | `workflow_call.secrets` 아래 | `secrets` | 서명 토큰 또는 배포 자격 증명 |
| 환경 비밀 | 호출된 작업에서 환경 선택 | 호출자가 값을 소유한 경우에만 전달 | 환경 규칙의 적용을 받는 자격 증명 |

### 계약을 안정적으로 유지하세요

재사용 가능한 워크플로 선언을 API처럼 다루세요. 의미를 설명하는 입력 이름을 지정하고, 허용되는 값을 문서화하며, 하나의 입력을 서로 관련 없는 동작에 사용하지 마세요. 필수 입력을 변경하면 모든 호출자가 영향을 받을 수 있습니다. 계약을 변경할 때는 종속 저장소를 검색하고 호출자를 신중하게 업데이트하며, 호환성을 유지할 기간을 고려하세요. 변경 관리 절차에 적합한 안정적인 참조에 원격 재사용 워크플로를 고정하세요. 이동하는 브랜치 참조는 호출자를 수정하지 않아도 동작을 바꿀 수 있습니다.

선언된 각 입력을 버전이 지정된 인터페이스의 일부로 다루세요. 명확한 이름, 유형, 설명, 필수 여부를 지정하고, 생략해도 안전한 경우에는 보수적인 기본값을 설정하세요. 불리언과 선택 입력은 제한 없는 문자열보다 모호성을 줄여 주지만, 이를 소비하는 워크플로의 검증을 대신하지는 않습니다. 호출자는 구문상 유효하지만 배포 대상에 안전하지 않은 값을 전달할 수 있습니다. 재사용 가능한 워크플로 입력은 `workflow_call` 아래에서 선언하며 호출자는 `with`을 통해 값을 제공합니다. 비밀은 별도의 매핑을 사용하며 호출된 워크플로에 필요한 경우에만 전달해야 합니다. 계약을 검토하지 않고 전체 비밀 컨텍스트를 전달하지 마세요. 워크플로 변경으로 입력 이름이나 의미가 달라지면 모든 호출자를 함께 업데이트하거나 호환되는 전환 방식을 도입하세요. 검토할 때는 선언, 호출자 값, 수신 작업의 권한을 비교하여 인터페이스를 이해하기 쉽고 제한된 범위로 유지하세요.

## 실제 작동 방식

릴리스 워크플로는 제한된 채널을 입력받아 중앙 워크플로를 호출합니다. 중앙 파일은 필요한 입력과 비밀을 선언합니다. 실제 환경에서는 호출자가 적절한 저장소 또는 조직 범위에 저장된 비밀을 전달하고, 호출된 배포 작업이 보호된 환경을 선택해야 합니다.

```yaml
name: Release package
on:
  workflow_dispatch:
    inputs:
      channel:
        description: Release channel
        required: true
        type: choice
        options: [candidate, stable]
jobs:
  publish:
    uses: acme/automation/.github/workflows/publish.yml@v2
    with:
      channel: ${{ inputs.channel }}
    secrets:
      signing_key: ${{ secrets.PACKAGE_SIGNING_KEY }}
```

호출된 워크플로에는 다음과 같은 선언이 있을 수 있습니다.

```yaml
name: Publish package
on:
  workflow_call:
    inputs:
      channel:
        required: true
        type: string
    secrets:
      signing_key:
        required: true
jobs:
  sign:
    runs-on: ubuntu-latest
    environment: package-production
    steps:
      - name: Validate release channel
        env:
          CHANNEL: ${{ inputs.channel }}
        run: |
          case "$CHANNEL" in
            candidate|stable) ;;
            *) echo "Unsupported channel" >&2; exit 1 ;;
          esac
      - name: Sign release
        env:
          SIGNING_KEY: ${{ secrets.signing_key }}
        run: ./scripts/sign-and-publish.sh
```

재사용 가능한 워크플로는 이 수동 진입점 외의 호출자도 사용할 수 있으므로 채널을 다시 검증합니다. 비밀은 명령 문자열에 삽입하지 않고 환경 변수를 통해 서명 단계에 전달합니다. 호출된 작업의 환경은 보호 규칙과 환경 범위 값을 적용합니다. 실제 파이프라인에서는 서명 프로그램이 비밀을 출력하지 않고 지원되는 보안 메커니즘을 통해 사용해야 합니다.

워크플로를 활성화하기 전에 두 저장소와 원격 참조에 대한 접근 권한을 검토하세요. 선택한 버전에서 재사용 가능한 워크플로를 사용할 수 있으며 조직 정책에 따라 호출자에게 사용 권한이 있는지 확인하세요. 필요한 비밀이 의도한 범위에 존재하는지 확인하세요. 무해한 자격 증명을 사용해 비프로덕션 테스트를 실행하고 로그에서 값이 실수로 노출되지 않았는지 살펴보세요. 이 예제는 명확성을 위해 버전 태그를 보여 줍니다. 공급망을 더 강력하게 통제하려면 전체 커밋 SHA에 고정할 수 있습니다.

호출이 실패하면 순서대로 계약을 진단하세요. 호출된 파일이 `workflow_call`을 선언하는지, `uses`이 올바른 저장소 경로와 참조를 가리키는지, 모든 필수 입력에 선언된 유형이 지정되어 있는지 확인하세요. 다음으로 비밀이 예상한 이름으로 전달되었는지 확인하세요. 마지막으로 작업 권한과 환경 보호를 살펴보세요. 이 순서로 확인하면 구문 문제, 누락된 값, 정책 차단을 구분할 수 있습니다.

:::predict 증거: 6개 저장소가 `workflow_dispatch` 선택 항목으로 `channel` 값을 전달하고 공유 `workflow_call` 워크플로를 호출합니다. 호출된 job은 `signing_key`를 필수로 선언했지만, 한 호출자는 값이 비어 있다고 보고합니다. 관리자는 무엇을 확인해야 합니까?
답변: 호출자의 `secrets.signing_key` 매핑을 호출된 워크플로의 선언된 secret 이름과 비교하고, secret이 의도한 범위에 있는지 확인합니다. 값을 출력하거나 자격 증명을 광범위하게 상속하지 마세요.
:::

```oca-lab
{
  "id": "ghactions-l-002-reusable-contract",
  "type": "branch",
  "title": "재사용 가능한 릴리스 계약 추적하기",
  "prompt": "가상 릴리스 호출과 secret 선언을 사용하세요. 구성과 자격 증명은 각각 의도된 전달 경로에 두세요.",
  "start": "call",
  "nodes": {
    "call": {
      "prompt": "호출자는 형식이 지정된 `channel` 선택 항목을 가지고 `publish.yml`을 job으로 호출합니다. `channel`은 `with`로 전달하고 서명 자격 증명은 `secrets`로 전달합니다. 어떤 계약 형태가 유효합니까?",
      "choices": [
        {
          "label": "`uses`를 사용해 workflow를 job으로 호출하고, 일반 값은 `with`에, 이름이 지정된 자격 증명은 `secrets`에 매핑합니다.",
          "verdict": "best",
          "outcome": "호출자와 재사용 가능한 workflow 사이에 명시적이고 검토 가능한 인터페이스가 생깁니다.",
          "explain": "재사용 가능한 workflow 호출은 step 호출이 아니라 job 경계입니다.",
          "next": "secret"
        },
        {
          "label": "재사용 가능한 workflow를 step으로 호출하고 두 값을 모두 `env`에 넣습니다.",
          "verdict": "avoid",
          "outcome": "호출자가 지원되는 재사용 workflow 호출 형식을 사용하지 않습니다.",
          "explain": "호출된 workflow는 job 수준에서 `uses`, `with`, `secrets`로 호출합니다."
        }
      ]
    },
    "secret": {
      "prompt": "호출된 workflow는 필수 secret `signing_key`를 선언했지만 릴리스 job에서 값이 비어 있습니다. 호출자는 `PACKAGE_SIGNING_KEY`를 다른 키 이름으로 매핑합니다. 다음에 무엇을 확인해야 합니까?",
      "choices": [
        {
          "label": "호출자 값을 선언된 `signing_key`에 매핑하고 secret이 의도한 범위에 있는지 확인한 뒤 로그에 노출하지 않습니다.",
          "verdict": "best",
          "outcome": "값을 공개하지 않고도 이름이 지정된 secret 계약을 충족할 수 있습니다.",
          "explain": "필수 선언이 있다고 해서 구성된 secret에 값이 채워져 있다는 뜻은 아닙니다."
        },
        {
          "label": "사용 가능한 모든 자격 증명에 `secrets: inherit`를 사용하고 불일치를 디버깅하려고 값을 출력합니다.",
          "verdict": "avoid",
          "outcome": "필요하지 않은 자격 증명까지 사용할 수 있게 되고 secret이 노출됩니다.",
          "explain": "필요한 secret만 이름으로 전달하고 절대 출력하지 않습니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **재사용 가능한 워크플로를 단계로 호출함.** `uses`를 사용해 작업으로 호출하며 작업 수준에서 `with` 및 `secrets`을 받습니다.
- **습관적으로 모든 비밀을 전달함.** 상속 방식이 정당하고 통제되는 경우가 아니라면 워크플로에 필요한 자격 증명만 이름을 지정해 전달하세요.
- **`required: true`이 비어 있지 않은 비밀을 보장한다고 가정함.** 호출 경계에서 선언 여부를 확인할 뿐, 비밀 저장소의 값을 확인하지 않습니다.
- **자유 형식 입력을 셸 명령 줄에 삽입함.** 허용되는 값을 검증하고 따옴표로 묶은 환경 변수를 통해 데이터를 전달하세요.
- **재사용 파일을 중첩된 디렉터리에 넣음.** `.github/workflows` 바로 아래에 저장하세요.
:::

:::exam-lens 시험 핵심 내용
- 재사용 가능한 워크플로의 선언 측면과 호출 측면을 구분합니다.
- 입력 유형을 맞추고 `with`로 값을 전달합니다.
- 비밀을 신중하게 전달하고 상속된 비밀의 영향을 설명합니다.
- 환경 보호는 호출된 워크플로의 작업에 적용된다는 점을 파악합니다.
- 누락된 선언, 유형 불일치, 비밀 누락 또는 보호 규칙에서 실패 원인을 추적합니다.
:::

## 요약

- `workflow_dispatch`는 수동 실행 시 운영자가 제공하는 입력을 표시합니다.
- 재사용 가능한 워크플로는 `workflow_call`를 선언하고 작업으로 호출됩니다.
- 입력과 비밀에는 별도의 계약이 있으며 서로 다른 키워드로 전달됩니다.
- 필수 비밀 선언은 저장된 값이 비어 있지 않음을 증명하지 않습니다.
- 입력을 검증하고 자격 증명 노출을 최소화하며 호출된 참조를 신뢰할 수 있는지 검토하세요.
