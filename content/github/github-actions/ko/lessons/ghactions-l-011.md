---
id: ghactions-l-011
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-11
lang: ko
title: 워크플로 작업 간 빌드 결과를 안전하게 전달하기
summary: 작은 값에는 출력을, 파일에는 아티팩트를 선택한 다음, 각 값을 올바른 작업 또는 단계 경계를 통해 사용합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/store-and-share-data
  title: Store and share data with workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use artifacts to share data between jobs in a workflow
  - Passing data between jobs in a workflow
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - output values used by other actions
  - GITHUB_OUTPUT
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
한 소프트웨어 회사는 모든 풀 리퀘스트에서 명령줄 도구를 빌드합니다. 테스트 작업은 릴리스 레이블을 계산하고 패키지를 생성하며, 이후 게시 작업은 둘 다 필요로 합니다. 현재 워크플로는 이전 러너의 파일을 직접 읽으려 하지만, 각 작업이 별도의 러너 환경을 받기 때문에 실패합니다.
:::

## 알아야 할 내용

### 서로 다른 세 가지 경계

단계는 러너에서 작업 내부에 실행됩니다. 단계의 프로세스는 같은 작업의 이후 단계에서 볼 수 있는 파일을 만들 수 있습니다. 이후 단계는 이전 단계에서 전달된 이름 있는 작은 출력값도 받을 수 있습니다. 단, 생산 단계가 러너에서 제공하는 `GITHUB_OUTPUT` 파일에 해당 값을 기록하고 워크플로가 이를 단계 출력으로 매핑해야 합니다. 단계 간에 셸 변수는 자동으로 공유되지 않습니다. 새 셸 프로세스는 이전 프로세스에만 존재했던 변수를 상속하지 않습니다.

작업은 더 강한 경계입니다. GitHub는 작업을 독립적으로 예약하며, 각기 다른 머신에서 실행하는 경우가 많습니다. 한 작업의 작업 공간에 있는 파일은 다른 작업에 자동으로 전달되지 않습니다. 작은 문자열의 경우 단계 출력을 선언하고 작업 출력으로 노출합니다. 종속 작업은 `needs` 컨텍스트를 통해 이를 읽을 수 있습니다. 컴파일된 패키지, 테스트 보고서, 스크린샷 같은 파일은 아티팩트를 업로드한 다음 이를 사용하는 작업에서 다운로드합니다. 아티팩트는 워크플로 실행에 저장되며 다른 작업에서 가져올 수 있습니다.

이러한 방식은 서로 다른 데이터 형태를 처리합니다. 출력은 버전, 부울 결정값, 생성된 이미지 이름과 같은 짧은 메타데이터에 편리합니다. 아티팩트에는 파일 내용과 디렉터리 트리가 담깁니다. 큰 패키지를 출력 문자열로 전달하려 하지 마세요. 파일을 읽고 출력을 설정하는 명시적 단계가 없다면 아티팩트 다운로드가 이름 있는 표현식 값을 만들 것이라고 기대하지 마세요.

### 단계 출력과 작업 출력

단계 안에서 `name=value` 줄을 `GITHUB_OUTPUT`라는 파일에 추가합니다. 러너는 단계가 끝난 후 해당 파일을 읽고, 단계에 `id`가 있으면 그 값을 단계의 `outputs` 컨텍스트에 노출합니다. 같은 작업의 이후 단계는 `steps.<id>.outputs.<name>`을 참조할 수 있습니다. 작업 경계를 넘어 전달하려면 생산 작업이 단계 출력을 `jobs.<job_id>.outputs` 아래에 매핑해야 합니다. 소비 작업은 `needs`을 사용해 생산 작업에 종속되어야 하며, 그런 다음 `needs.<job_id>.outputs.<name>`을 사용합니다.

작업 종속성은 두 가지 역할을 합니다. 작업 실행 순서를 정하고, 생산 작업에서 선언한 출력을 소비 작업에서 사용할 수 있게 합니다. 파일을 복사하지는 않습니다. 출력은 문자열 값입니다. 셸 코드가 아니라 데이터로 취급하세요. 값을 셸 명령에 삽입할 경우 해당 용도에 맞게 인용하고 검증하세요. 구문상 가능하다는 이유만으로 자격 증명이나 기타 민감한 값을 작업 출력에 넣지 마세요. 출력은 워크플로 메타데이터와 로그에 표시될 수 있습니다.

### 아티팩트와 보존 기간

아티팩트는 워크플로 실행과 연결된 업로드 파일입니다. 다운스트림 작업은 러너 머신이 바뀐 뒤에도 아티팩트를 다운로드할 수 있습니다. 한 번의 실행에 여러 파일이 있다면 설명이 잘 드러나는 이름을 지정하세요. 업로드 단계가 작업 공간의 관련 없는 내용을 실수로 수집하지 않도록 명시적인 경로를 사용하세요. 알려진 디렉터리에 다운로드하고 파일을 사용하기 전에 결과 디렉터리 구조를 확인하세요. 글로브 패턴이나 디렉터리는 패키징 명령에 중요한 구조를 유지할 수 있습니다.

아티팩트는 빌드 결과물을 배포 작업으로 전달하고, 진단 출력을 보존하고, 테스트 보고서를 공유하는 데 유용합니다. 캐시를 대체하지는 않습니다. 아티팩트는 이후 작업이나 사용자가 소비할 수 있는 워크플로 출력입니다. 캐시는 키가 일치할 때 실행 간 데이터를 재사용하여 작업 속도를 높입니다. 빌드 결과를 테스트에서 검증한 그대로 게시해야 한다면 테스트된 패키지를 아티팩트로 업로드하고 해당 아티팩트를 배포하세요. 게시 작업에서 별도로 다시 빌드하면 다른 파일이 생성될 수 있습니다.

아티팩트 보존 기간은 업로드 시 설정할 수 있으며 저장소 또는 조직의 보존 설정도 적용됩니다. 운영상 필요와 정책에 맞는 기간을 선택하세요. 수명이 짧은 테스트 결과는 릴리스 패키지와 같은 보존 기간이 필요하지 않을 수 있습니다. 워크플로 아티팩트가 보관 시스템이며 영구히 유지된다고 가정하지 마세요. 장기 배포 위치로는 릴리스 자산이나 외부 패키지 저장소가 더 적절할 수 있습니다.

### 환경 파일

GitHub는 단계 출력을 위한 `GITHUB_OUTPUT` 및 이후 단계에서 사용할 환경 변수를 위한 `GITHUB_ENV` 같은 러너 파일 경로를 제공합니다. `GITHUB_ENV`에 값을 기록해도 현재 프로세스의 환경은 변경되지 않습니다. 같은 작업의 이후 단계에서 사용할 환경이 업데이트됩니다. 이 두 파일 모두 그 자체로 작업 간 상태를 만들지는 않습니다. 작업 간 통신에는 출력을 매핑하거나 아티팩트를 전송하세요.

여러 줄 값의 경우 환경 파일 형식은 구분자를 사용하는 형식을 지원합니다. 값에서 구분자가 단독으로 한 줄을 차지해서는 안 됩니다. 임의의 데이터는 취약한 여러 줄 출력을 만드는 것보다 파일을 작성해 업로드하는 편이 더 안전합니다. 신뢰할 수 없는 풀 리퀘스트에서 나온 값을 명령어로 취급하거나 스크립트에 직접 삽입해서는 안 됩니다.

## 실제 작동 방식

릴리스 워크플로는 준비 작업에서 버전을 계산한 다음, 패키지를 빌드하고 버전과 함께 게시 작업으로 보낼 수 있습니다. 이 간단한 예제는 출력 매핑과 아티팩트 전송을 보여 줍니다. 프로덕션 환경의 액션 참조는 저장소의 고정 정책을 따라야 합니다.

```yaml
jobs:
  prepare:
    runs-on: ubuntu-latest
    outputs:
      release_label: ${{ steps.label.outputs.release_label }}
    steps:
      - id: label
        run: echo "release_label=2.4.0" >> "$GITHUB_OUTPUT"

  build:
    needs: prepare
    runs-on: ubuntu-latest
    steps:
      - run: mkdir -p dist && printf 'package data\n' > dist/tool.txt
      - uses: actions/upload-artifact@v4
        with:
          name: cli-package
          path: dist/tool.txt

  publish:
    needs: [prepare, build]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: cli-package
          path: dist
      - name: Show inputs
        run: printf 'Publishing %s from %s\n' '${{ needs.prepare.outputs.release_label }}' 'dist/tool.txt'
```

준비 작업은 출력을 선언하고 단계의 이름 있는 출력을 작업 출력으로 매핑합니다. 빌드 작업은 파일을 업로드하며, 레이블을 계산하는 작업과 같을 필요는 없습니다. 게시 작업은 두 작업이 모두 끝날 때까지 기다립니다. 이름으로 아티팩트를 가져오고 `needs.prepare.outputs`에서 레이블을 읽습니다. 이렇게 하면 종속성 그래프와 데이터 전송이 명시적으로 드러납니다. 실제 릴리스에서는 게시 전에 아티팩트와 레이블이 릴리스 정책을 따르는지 확인하세요.

한 작업 안에 유지할 데이터라면 출력을 사용하는 편이 아티팩트를 만들고 업로드하는 것보다 간단한 경우가 많습니다. 예를 들어 테스트 단계에서 부울 문자열을 계산하고 이후 단계에서 조건에 따라 보고서 업로드를 실행할 수 있습니다. 이후 단계가 해당 출력에 접근할 수 있도록 생산 단계에 `id`이 필요합니다. 값이 사용자가 제어하는 입력에서 생성된다면 경로, 옵션 또는 명령 인수로 사용하기 전에 검증하세요.

| 요구 사항 | 방식 | 범위와 일반적인 내용 |
|---|---|---|
| 작업 간 버전 문자열 전달 | 작업 출력 | `needs`을 통해 노출되는 작은 메타데이터 |
| 컴파일된 아카이브를 배포로 전달 | 아티팩트 | 워크플로 실행과 연결된 파일 |
| 이후 단계에서 변수를 사용할 수 있게 하기 | `GITHUB_ENV` | 이후 단계에서 사용하는 작업별 환경 |
| 서로 다른 실행 간에 종속성 재사용 | 캐시 | 캐시 키로 선택하는 성능 데이터 |

:::predict 증거: `label` step은 `release_label=2.4.0`을 `GITHUB_OUTPUT`에 쓰고 `prepare` job은 `steps.label.outputs.release_label`을 매핑하며 `publish`는 `needs: [prepare, build]`을 선언합니다. label과 package 파일은 각각 무엇으로 전달됩니까?
답변: 선언된 job output이 작은 label을 `needs.prepare.outputs.release_label`로 전달합니다. 업로드한 artifact가 package 파일을 전달하며 소비자 job에서 다운로드해야 합니다.
:::

```oca-lab
{
  "id": "ghactions-l-011-boundary-transfer",
  "type": "branch",
  "title": "각 workflow 경계에 맞는 전달 수단 선택하기",
  "prompt": "가상의 빌드 파이프라인은 label과 테스트된 package를 후속 job에 전달해야 합니다. 각 데이터 유형을 명시적인 방식과 연결하세요.",
  "trademark": "가상의 팀 증거를 사용하는 GitHub Actions 학습 예제입니다.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "`prepare` step의 `id: label`이고 `release_label=2.4.0`을 `GITHUB_OUTPUT`에 씁니다. `publish` job에 이 문자열이 필요합니다. workflow에서 무엇을 선언해야 합니까?",
      "choices": [
        {
          "label": "publish job에서 `steps.label.outputs.release_label`을 직접 읽습니다.",
          "verdict": "avoid",
          "outcome": "소비자가 다른 job에 속한 step context를 참조합니다.",
          "explain": "job 간 접근에는 `needs` context를 통해 매핑된 job output을 사용합니다."
        },
        {
          "label": "step output을 `prepare` job output으로 매핑하고 소비자 job의 `needs`에 `prepare`를 나열합니다.",
          "verdict": "best",
          "outcome": "짧은 값이 job 경계를 넘어 명시적으로 노출됩니다.",
          "explain": "생산 job이 종속 소비자를 위해 매핑할 때까지 step output은 해당 job 안에서만 사용할 수 있습니다.",
          "next": "package"
        }
      ]
    },
    "package": {
      "prompt": "build job은 `dist/cli.tar.gz`도 만들며 publish job은 이를 배포해야 합니다. 파일 내용을 전달하기에 적합한 방식은 무엇입니까?",
      "choices": [
        {
          "label": "선택한 package를 artifact로 업로드한 다음 publish job에서 해당 이름의 artifact를 다운로드합니다.",
          "verdict": "best",
          "outcome": "현재 실행에서 만들어진 정확한 파일이 소비자에게 전달됩니다.",
          "explain": "artifact는 job 간 파일을 전달하고 job output은 작은 문자열 값을 전달합니다."
        },
        {
          "label": "archive 바이트를 job output으로 쓰고 publish 명령에 삽입합니다.",
          "verdict": "avoid",
          "outcome": "파일을 내용 전달용으로 설계되지 않은 메타데이터 채널에 억지로 넣습니다.",
          "explain": "package에는 artifact를 사용하고 버전 label 같은 값에만 output을 사용합니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **다음 작업이 작업 공간을 상속한다고 가정함.** 작업은 서로 다른 머신에서 실행될 수 있습니다. 경계를 넘어 파일을 전달하려면 업로드하고 다운로드하세요.
- **단계 ID 없이 `GITHUB_OUTPUT`에 기록함.** 러너는 출력값을 기록하지만, 워크플로에는 이를 참조할 편리한 단계 이름이 없습니다.
- **단계 출력을 선언했지만 작업 출력은 선언하지 않음.** 다운스트림 작업은 다른 작업의 단계 컨텍스트를 사용할 수 없습니다. 생산 작업에서 매핑하고 종속성을 선언하세요.
- **바이너리 파일에 출력을 사용함.** 출력에는 문자열이 담깁니다. 패키지는 아티팩트로 업로드하고 이름이나 관련 메타데이터만 출력으로 전달하세요.
- **`GITHUB_ENV`을 작업 간 저장소로 취급함.** 이는 해당 작업의 이후 단계에 적용됩니다. 종속 작업에는 명시적인 출력 또는 아티팩트 전송이 필요합니다.
- **내용을 확인하지 않고 광범위한 디렉터리를 업로드함.** 빌드 디렉터리에는 임시 파일이나 민감한 파일이 들어 있을 수 있습니다. 대상 경로와 보존 기간을 신중하게 선택하세요.
:::

:::exam-lens 시험 핵심 내용
- 다른 종속 작업에 필요한 작은 값에는 작업 출력을 선택합니다.
- 워크플로에서 하나 이상의 파일을 작업 간에 전달해야 한다면 아티팩트를 선택합니다.
- 생산 단계 출력을 작업 출력 매핑을 거쳐 `needs`까지 추적합니다.
- 환경 파일의 동작을 아티팩트 저장 및 캐싱과 구분합니다.
:::

## 요약

- 단계는 작업 러너를 공유하지만, 별도 작업은 서로 다른 작업 공간으로 취급해야 합니다.
- `GITHUB_OUTPUT`은 단계 출력을 기록하고, 작업 출력은 선택한 값을 종속 작업에 노출합니다.
- 아티팩트는 작업 간에 파일을 전달하며 설정된 보존 기간 동안 워크플로 실행에 연결된 상태로 유지됩니다.
- `GITHUB_ENV`은 같은 작업의 이후 단계를 업데이트하며 다른 작업에는 적용되지 않습니다.
- 전송 경로, 아티팩트 이름, 데이터 민감도, 보존 기간을 명시적으로 설정하세요.
