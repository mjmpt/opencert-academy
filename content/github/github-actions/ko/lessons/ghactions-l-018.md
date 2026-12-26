---
id: ghactions-l-018
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-6
lang: ko
title: 스타터 워크플로, 재사용 가능한 워크플로, 복합 액션 구분하기
summary: 각 공유 자동화 구성 요소를 저장 위치, 호출 방법, 복사되는지 중앙에서 실행되는지를 기준으로 분류합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Each reusable workflow is a single file
  - action.yml file
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_call
  - directly within a job
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-composite-action
  title: Creating a composite action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - single job step
  - build a composite action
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
한 미디어 회사의 저장소에는 세 종류의 공유 자동화가 있습니다. 새 프로젝트는 Actions 페이지에서 사전 제작된 테스트 워크플로를 선택합니다. 릴리스 워크플로는 중앙에서 관리하는 배포 파이프라인 하나를 호출합니다. 개별 작업도 명령줄 도구를 설치하고 출력을 기록하는 짧은 설정 시퀀스를 재사용합니다. 감사 중 한 엔지니어가 세 메커니즘을 모두 “워크플로 템플릿”이라고 불러, 누가 업데이트를 소유하고 각 메커니즘이 어디서 실행되는지 불분명해졌습니다.
:::

## 알아야 할 내용

### 스타터 워크플로는 저장소에 복사됩니다

GitHub 스타터 워크플로와 조직 워크플로 템플릿은 저장소 관리자가 작동하는 워크플로 파일로 시작하도록 돕습니다. 사용자는 Actions 설정 환경에서 하나를 선택하고 해당 저장소에 맞게 구성합니다. 대상 저장소는 자체 워크플로를 커밋합니다. 그 후 저장소는 원본 템플릿을 변경하지 않고 복사본을 수정할 수 있습니다. 반대로 원본을 업데이트해도 이미 사용 중인 복사본은 자동으로 수정되지 않습니다.

이는 온보딩과 일관된 설정에 도움이 됩니다. 템플릿은 설계 시점의 보조 수단이지, 실행할 때마다 호출되는 서비스가 아닙니다. 주석과 자리 표시자는 구성을 안내할 수 있지만, 관리자는 생성된 동작, 도구 전제 조건, 비밀 이름을 검토해야 합니다.

조직 워크플로 템플릿은 `.github` 저장소와 `workflow-templates` 디렉터리를 사용합니다. 템플릿 워크플로에는 표시 방식을 제어하는 동반 메타데이터 파일이 있습니다. GitHub는 일반적인 생태계를 위한 공개 스타터 워크플로도 제공합니다. 두 경로 모두 워크플로 생성에 도움이 되지만, 조직 경로를 이용하면 조직이 저장소에 제공할 선택지를 맞춤 설정할 수 있습니다.

### 재사용 가능한 워크플로는 작업 수준에서 호출됩니다

재사용 가능한 워크플로는 작업이 포함된 완전한 워크플로 파일입니다. 이 파일은 `.github/workflows`에 직접 저장되며 `on` 아래에 `workflow_call`을 선언합니다. 호출자는 `uses` 값으로 워크플로를 지정하는 작업을 추가합니다. 입력과 비밀은 호출 워크플로와 호출되는 워크플로 사이에 명확한 경계를 형성합니다. 호출되는 워크플로는 호출자의 실행에서 실행됩니다.

이 워크플로는 실행기, 단계, 작업 종속성, 출력을 정의할 수 있습니다. 호출자는 해당 단계를 자신의 파일에 붙여 넣지 않습니다. 플랫폼 팀이 여러 저장소에서 공유하는 릴리스 시퀀스나 규정 준수 검사를 소유할 때 사용합니다.

호출 위치는 유용한 진단 기준입니다. `uses: owner/repo/.github/workflows/file.yml@ref`가 있는 작업은 단계가 아니라 워크플로를 호출합니다. 참조에는 브랜치, 태그 또는 커밋 SHA를 사용할 수 있습니다. SHA는 고정되어 있으며, 동일한 저장소를 가리키는 상대 경로 호출은 호출자의 커밋을 사용합니다. 입력 유형과 필수 비밀을 API 계약으로 검토합니다. 선언 방식에 따라 값이 누락되면 유효성 검사 실패가 발생하거나 비밀이 빈 값이 될 수 있습니다.

### 복합 액션은 단계 수준에서 호출됩니다

복합 액션은 여러 단계를 하나의 액션으로 묶습니다. 메타데이터 파일은 `runs.using: composite`을 사용하고 단계를 나열합니다. 워크플로는 작업의 `steps` 배열 안에서 액션 `uses` 구문을 통해 이를 호출합니다. 복합 액션은 입력을 받고 출력을 정의할 수 있습니다. 바깥 작업은 계속 실행기를 선택하며, 이 단계가 체크아웃, 빌드, 테스트 단계와 어떤 순서로 배치될지 결정합니다.

복합 액션은 입력을 읽고, 도구를 설치하고, 버전 출력을 노출하는 것과 같은 반복 단계 시퀀스에 적합합니다. 호출자의 작업 그래프를 대체할 수는 없습니다. 액션은 별도 저장소나 호출자 디렉터리에 둘 수 있으며, 보통 `.github/actions` 아래에 둡니다.

이 차이는 파일 확장자만이 아니라 재사용되는 단위에 관한 것입니다. 세 메커니즘 모두 YAML을 사용할 수 있습니다. 가장 분명한 단서는 호출자와 상호작용하는 방식입니다. 스타터는 선택 후 복사하고, 재사용 가능한 워크플로는 작업 수준에서 `uses`로 호출하며, 복합 액션은 단계 수준에서 `uses`로 호출합니다.

| 속성 | 스타터 워크플로 또는 조직 템플릿 | 재사용 가능한 워크플로 | 복합 액션 |
|---|---|---|---|
| 주요 목적 | 워크플로 구성으로 저장소의 초기 상태 만들기 | 중앙에서 관리하는 워크플로 재사용 | 단계 집합 재사용 |
| 사용 시점 | 설정 또는 작성 중 | 워크플로 실행 중 | 워크플로 실행 중 |
| 호출자 위치 | Actions 워크플로 선택기에서 선택 | `uses`가 있는 작업 | `uses`가 있는 단계 |
| 주요 콘텐츠 | 호출자 저장소에 복사되는 워크플로 파일 | `workflow_call`가 있는 워크플로 파일 | `runs.using: composite`이 있는 액션 메타데이터 |
| 전체 작업 소유 여부 | 복사된 파일이 작업을 정의할 수 있음 | 예, 호출된 워크플로가 작업을 정의함 | 아니요, 호출자가 작업을 정의함 |

이 세 가지 재사용 메커니즘은 엔지니어링 프로세스의 서로 다른 지점에서 작동합니다. 스타터 워크플로는 팀이 초기 워크플로 파일을 만드는 데 도움이 되는 저장소 템플릿이며, 복사한 뒤에는 저장소가 복사본을 소유합니다. 재사용 가능한 워크플로는 호출 가능한 워크플로 파일로 남아 호출자를 위한 작업 수준 로직을 중앙 집중화할 수 있습니다. 복합 액션은 단계 시퀀스를 액션 메타데이터 뒤에 묶어 단계에서 사용합니다. 이 차이는 소유권과 업데이트에 영향을 줍니다. 스타터 템플릿을 변경해도 이미 복사한 저장소의 파일이 자동으로 바뀌지 않습니다. 중앙에서 호스팅하는 재사용 가능한 워크플로나 액션을 변경하면 변경 가능한 참조를 사용하는 호출자에게 영향을 줄 수 있으므로 릴리스와 검토 절차가 중요합니다. 무엇을 선택할지 결정할 때 팀에 필요한 것이 기본 골격인지, 완전한 작업 파이프라인인지, 재사용 가능한 단계 시퀀스인지 확인합니다. 그런 다음 접근 규칙, 필수 입력, 비밀, 권한, 버전 참조를 확인합니다. 명확한 이름과 문서로 호출자가 어떤 경계를 채택하는지 알 수 있어야 합니다.

## 실제 작동 방식

감사 담당 엔지니어는 세 파일을 열고 저장소가 각 구성 요소에 도달하는 경로를 추적합니다. 첫 번째 파일은 설정 템플릿을 선택해 생성했습니다. 현재 경로는 `.github/workflows/ci.yml`이며, 이제 해당 저장소가 소유하는 일반 워크플로입니다. 실행 시점에 원래 스타터를 다시 참조하지 않습니다.

두 번째 파일에는 재사용 가능한 워크플로 선언이 있습니다.

```yaml
name: Shared release
on:
  workflow_call:
    inputs:
      environment:
        required: true
        type: string
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: ./deploy.sh "$ENVIRONMENT"
        env:
          ENVIRONMENT: ${{ inputs.environment }}
```

호출자에는 작업 수준 참조가 있습니다.

```yaml
jobs:
  release:
    uses: media-platform/automation/.github/workflows/release.yml@v2
    with:
      environment: production
```

이 증거는 재사용 가능한 워크플로임을 나타냅니다. 호출되는 파일이 작업과 그 단계를 소유합니다. 호출자는 입력을 제공합니다. 검토자는 이제 참조된 저장소를 누가 변경할 수 있는지, `v2`이 어떤 값으로 해석되는지, 호출자와 피호출자가 의도한 권한을 사용하는지 확인합니다. 더 엄격한 불변 참조가 필요하면 검토된 전체 커밋 SHA를 사용할 수 있습니다.

세 번째 구성 요소에는 액션 메타데이터가 있으며 작업 단계에 표시됩니다.

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: ./.github/actions/setup-cli
        with:
          version: '4.2'
      - run: cli-tool test
```

액션 디렉터리 안에서 `action.yml`은 `runs.using: composite`을 선언하고 단계를 설명합니다. 호출자가 이를 `steps`에 배치하므로 복합 액션입니다. `test` 작업은 여전히 `runs-on`을 소유하며, 체크아웃과 테스트 명령 주위의 순서는 호출자가 제어합니다. 검토자는 액션 입력이 안전하게 매핑되는지, 필요한 경우 스크립트 경로가 액션 자체 디렉터리를 기준으로 확인되는지 점검합니다.

사고 검토 중에는 추적 표를 사용합니다.

| 발견된 증거 | 분류 | 운영상 결과 |
|---|---|---|
| 관리자가 설정 UI에서 워크플로를 선택하고 결과 파일을 커밋함 | 스타터 또는 조직 템플릿 | 이후 템플릿 수정 사항은 이 저장소의 복사본을 업데이트하지 않음 |
| 작업에 `.github/workflows` 파일 참조가 있음 | 재사용 가능한 워크플로 | 공유 워크플로가 호출자의 실행 일부로 실행됨 |
| 단계에 복합 액션 메타데이터가 있는 폴더 참조가 있음 | 복합 액션 | 재사용 단계가 호출자의 작업 안에서 실행됨 |

이 분류를 바탕으로 장애 발생 후 소유자를 지정합니다. 복사된 CI 파일을 현재 템플릿과 비교합니다. 재사용 가능한 워크플로는 버전과 호출자 입력을 검사합니다. 복합 액션은 메타데이터, 스크립트, 실행기 컨텍스트를 검사합니다. 비슷한 오류라도 소유자는 다를 수 있습니다.

표준화하기 전에 구성 요소를 중앙에서 얼마나 관리해야 하는지 결정합니다. 템플릿을 사용하면 팀이 자유롭게 맞춤 설정할 수 있습니다. 재사용 가능한 워크플로는 작업을 공유하지만 안정적인 인터페이스와 참조 정책이 필요합니다. 복합 액션은 단계를 공유하면서 호출자가 자체 작업을 구성하도록 합니다. 소스 소유자와 변경 절차를 문서화합니다.

### 작동 진단: 호출자가 무엇을 호출하는지로 분류하기

가장 빠른 분류 방법은 공유 파일의 확장자가 아니라 호출자를 살피는 것입니다. Actions 설정 경험에서 선택한 workflow는 시작 또는 조직 template이며 repository에 복사됩니다. uses 값이 .github/workflows 아래 workflow를 가리키고 해당 파일이 workflow_call을 선언하면 job이 재사용 가능한 workflow를 호출합니다. uses 값이 action 디렉터리나 repository를 가리키는 step은 composite action을 포함한 action을 호출합니다. 모두 YAML을 포함할 수 있으므로 파일 형식만으로 판단할 수 없습니다.

이 구분으로 유지 관리 경계도 알 수 있습니다. 복사된 template는 각 대상 repository에서 편집합니다. 재사용 가능한 workflow는 job 순서를 중앙화하고 호출자는 인터페이스로 입력과 secret을 전달합니다. composite action은 step을 묶지만 호출자의 runner와 job graph는 그대로 둡니다. 감사에서 setup 순서가 공유된다는 이유만으로 재사용 workflow라고 표시했다면 job 아래에서 호출되는지 아니면 job의 steps 안에서 호출되는지 확인하세요.

:::predict 증거: 감사에서 Actions 선택기에서 복사된 workflow, workflow_call을 선언한 media-platform/automation/.github/workflows/release.yml@v2를 사용하는 호출 job, 그리고 steps 안에서 uses로 호출되는 setup 묶음이 발견되었습니다. 이 중 재사용 workflow는 무엇입니까?
media-platform/automation/.github/workflows/release.yml@v2를 job 수준에서 호출하는 항목이 재사용 workflow입니다. Actions 선택기 항목은 복사된 시작 workflow이고 step 수준 호출은 composite action 같은 action입니다. 구현에 YAML이 있는지가 아니라 호출자가 어디서 어떻게 호출하는지로 각각 분류하세요.
:::

```oca-lab
{
  "id": "gha-018-reuse-boundary",
  "type": "branch",
  "title": "호출 경계로 workflow 재사용 분류하기",
  "prompt": "가상 감사 증거: 한 workflow는 Actions 선택기에서 가져와 복사본으로 commit되었습니다. 다른 호출 job은 workflow_call을 선언한 media-platform/automation/.github/workflows/release.yml@v2를 사용합니다. setup 묶음은 job의 steps 목록 안에서 uses로 호출됩니다. 중앙에서 실행되는 mechanism을 고른 다음 step 묶음을 분류하세요.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "어느 항목이 재사용 workflow입니까?",
      "choices": [
        {
          "label": "Actions 선택기에서 복사한 workflow입니다.",
          "verdict": "avoid",
          "outcome": "선택한 뒤 대상 repository가 복사된 workflow 파일을 소유합니다.",
          "explain": "시작 template는 repository의 초기 파일을 만들며 공유 실행으로 호출되는 것이 아닙니다."
        },
        {
          "label": "대상에서 workflow_call을 선언한 media-platform/automation/.github/workflows/release.yml@v2를 사용하는 호출 job입니다.",
          "verdict": "best",
          "outcome": "job 수준 호출은 호출자 실행의 일부로 workflow 파일을 실행합니다.",
          "explain": "job 수준 uses와 workflow_call이 재사용 workflow 경계를 식별합니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "steps 안에서 호출된 setup 묶음은 어떻게 분류해야 합니까?",
      "choices": [
        {
          "label": "호출자가 job 안에서 실행하므로 composite action 같은 step 수준 action으로 분류합니다.",
          "verdict": "best",
          "outcome": "action은 step을 묶지만 호출자는 job과 runner를 계속 소유합니다.",
          "explain": "호출 위치가 YAML 형식이 아니라 재사용 단위를 식별합니다."
        },
        {
          "label": "repository들이 공유하므로 또 다른 재사용 workflow로 분류합니다.",
          "verdict": "avoid",
          "outcome": "공유만으로 workflow가 되는 것은 아닙니다. 호출자는 job이 아니라 steps 안에서 사용합니다.",
          "explain": "job 수준과 step 수준 배치로 mechanism을 구분합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 문제
- **재사용 파일을 모두 템플릿이라고 부르기.** 파일이 설정 중 복사되는지 실행 중 호출되는지 확인합니다.
- **액션 단계를 워크플로 작업으로 혼동하기.** 복합 액션은 `steps`에 속하고, 재사용 가능한 워크플로는 작업에 속합니다.
- **스타터 템플릿 업데이트가 전파될 것으로 기대하기.** 기존 저장소는 커밋된 복사본을 소유하므로 의도적으로 업데이트해야 합니다.
- **복합 액션이 전체 작업 그래프를 만들 것으로 기대하기.** 주변 워크플로가 여전히 실행기와 작업 종속성을 선택합니다.
- **인터페이스 값을 무시하기.** 워크플로 경계에서 필수 입력, 데이터 유형, 비밀 전달, 출력을 검증합니다.
- **YAML이 구성 요소 유형을 결정한다고 가정하기.** 메타데이터와 호출 위치를 기준으로 메커니즘을 판단합니다.
:::

:::exam-lens 시험 핵심 내용
- 워크플로 파일과 호출자를 바탕으로 구성 요소 유형을 추론합니다.
- 재사용 가능한 워크플로 선언이 `workflow_call`임을 식별합니다.
- 작업 수준 워크플로 호출과 단계 수준 액션 호출을 구분합니다.
- 템플릿이 독립된 워크플로 복사본을 만든다고 설명합니다.
- 공유 단계에는 복합 액션을, 공유 작업에는 재사용 가능한 워크플로를 선택합니다.
:::

## 요약

- 스타터 워크플로는 설정 중 저장소가 소유하는 워크플로 파일을 만드는 데 도움이 됩니다.
- 재사용 가능한 워크플로는 `workflow_call`을 선언하고 작업에서 참조합니다.
- 복합 액션은 복합 메타데이터를 선언하고 단계에서 참조합니다.
- 템플릿, 워크플로, 액션은 서로 다른 수준의 자동화를 묶습니다.
- 문제를 해결할 때 호출 위치, 인터페이스, 소스 소유자, 참조를 확인합니다.
