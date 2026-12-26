---
id: ghf-l-020
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.4
lang: ko
title: 개발 컨테이너로 Codespaces의 재현성 확보
summary: 개발 컨테이너 구성을 사용하여 기여자가 Codespaces를 만들 때 도구 체인과 설정 단계가 일관되도록 하세요.
origin: ai-draft
sources:
- url: https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
  title: What are GitHub Codespaces? (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A codespace is a development environment that's hosted in the cloud
  - Each codespace you create is hosted by GitHub in a Docker container
- url: https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/adding-a-dev-container-configuration/introduction-to-dev-containers
  title: Introduction to dev containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - the default dev container configuration is used
  - If you don’t define a configuration in the repository then GitHub Codespaces uses a default configuration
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
제품 팀은 로컬 데이터베이스와 명령줄 테스트 모음을 사용하는 Node.js 기반 서비스를 지원합니다. 신입 직원은 첫날을 서로 다른 런타임과 누락된 도구를 해결하는 데 보냅니다. 저장소 소유자는 기여자가 프로젝트 요구 사항을 일관되게 포함하는 클라우드 환경에서 작업을 시작하기를 바랍니다.
:::

## 알아야 할 내용

### codespace는 호스팅되는 개발 환경입니다

GitHub Codespaces는 클라우드에서 호스팅되는 개발 환경을 제공합니다. codespace는 가상 머신의 Docker 컨테이너에서 실행됩니다. 개발자는 브라우저, Visual Studio Code 또는 GitHub CLI에서 연결할 수 있으며, 개발 컨테이너는 Linux 환경을 제공합니다. 이를 통해 기여자는 프로젝트를 자신의 컴퓨터에서 실행하지 않아도 컴퓨팅 리소스와 터미널을 사용할 수 있습니다.

codespace는 저장소의 브랜치나 커밋 또는 템플릿에서 만들 수 있습니다. 이러한 유연성은 실제 프로젝트와 임시 실험 모두를 지원합니다. 클라우드 환경은 사용자의 노트북과 분리되어 있으므로 로컬 편집기 선택이 컨테이너 내부 운영 체제를 결정하지 않습니다. 개발자는 저장소와 프로젝트에 필요한 서비스에 액세스할 수 있는 권한과 적절한 네트워크 액세스 권한이 여전히 필요합니다.

### 개발 컨테이너 구성은 공유 환경을 정의합니다

개발 컨테이너는 개발 환경을 제공하도록 구성된 Docker 컨테이너입니다. 저장소 구성은 해당 저장소에서 만든 codespace에 사용할 도구와 런타임을 정의할 수 있습니다. 일반적인 위치는 `.devcontainer` 디렉터리이며, `devcontainer.json`은 기본 구성 파일입니다. 이 파일은 Dockerfile을 참조하거나 이미지를 직접 지정할 수 있습니다.

자체 개발 컨테이너 구성이 없는 저장소는 일반 도구가 포함된 기본 구성을 사용합니다. 단순한 프로젝트에는 충분할 수 있지만, 특정 애플리케이션에 필요한 정확한 런타임이나 종속 항목이 제공된다는 보장은 없습니다. 프로젝트별 구성은 공통 요구 사항을 명시적으로 지정합니다. 여기에는 필수 프레임워크, 도구, 확장 및 포트 전달을 포함할 수 있으며, 테마와 같은 개인 설정은 일반적으로 사용자 개인화 설정에 두는 것이 좋습니다.

작업에 따라 다른 환경이 필요한 경우 저장소에서 여러 구성을 제공할 수 있습니다. 예를 들어 백엔드 서비스와 문서 사이트에는 서로 다른 도구 체인이 필요할 수 있습니다. 여러 구성을 사용할 수 있으면 사용자는 codespace를 만들 때 하나를 선택합니다. 각 codespace는 선택한 구성을 사용하며, 모든 구성을 자동으로 결합하지 않습니다.

### 변경 사항을 적용해야 합니다

구성을 변경해도 이미 실행 중인 환경이 자동으로 다시 작성되지는 않습니다. 구성을 편집한 후 기여자는 컨테이너를 다시 빌드하여 변경 사항을 적용합니다. 다시 빌드하면 업데이트된 구성을 기반으로 codespace 환경이 만들어집니다. 파일은 변경했지만 실행 중인 컨테이너를 다시 빌드하지 않아 패키지가 누락되었는지 디버깅할 때 이 점이 중요합니다.

개발 컨테이너는 반복 가능한 환경을 개선하지만 종속 항목 관리나 보안 관리 업무를 대체하지는 않습니다. 팀은 적절히 종속 항목 버전을 고정하고, 설정 스크립트를 검토하며, 자격 증명을 보호하고, 환경에 필요한 네트워크 액세스를 결정해야 합니다. 코드로 구성을 관리하면 개발 환경을 표준화할 수 있지만, 설치된 소프트웨어를 신뢰할 수 있거나 프로덕션 환경이 개발 환경과 일치한다는 점을 그 자체로 입증하지는 않습니다.

## 실제 작동 방식

팀은 저장소에 구성을 추가합니다. 간단한 예에서는 기존 개발 컨테이너 이미지와 프로젝트 설정 기능을 선택합니다. 이미지가 프로젝트 및 조직에서 구성한 이미지 정책과 일치해야 합니다.

```json
{
  "name": "Service development",
  "image": "mcr.microsoft.com/devcontainers/javascript-node:1-20"
}
```

저장소 소유자는 `.devcontainer/devcontainer.json`에 구성을 커밋합니다. 그런 다음 팀원이 저장소를 열고 codespace를 만듭니다. GitHub는 호스팅된 가상 머신에서 선택된 환경을 빌드합니다. 이후 소유자가 이미지를 변경하거나 프로젝트 도구를 추가하면 변경 사항을 커밋하고, 사용자는 컨테이너를 다시 빌드하여 적용합니다.

설정이 더 복잡한 경우 `devcontainer.json`에서 같은 디렉터리의 Dockerfile을 참조할 수 있습니다. Dockerfile을 사용하여 시스템 패키지를 설치하거나 저장소 설정 스크립트를 복사할 수 있습니다. 설정은 이해하기 쉽게 유지하세요. 설치 단계가 추가될 때마다 시작 시간이 늘고 공급망 종속 항목이 하나 더 생길 수 있습니다. 변경 사항을 코드로 검토하고, 관리자가 이미 맞춤 설정한 환경에만 의존하지 말고 깨끗한 codespace에서 구성을 테스트하세요.

## 비교

| 접근 방식 | 제공 내용 | 적합한 경우 |
| --- | --- | --- |
| 기본 구성 | 일반 환경의 공통 도구 | 빠른 탐색 또는 일반적인 요구 사항이 있는 프로젝트 |
| 저장소 개발 컨테이너 | 프로젝트별 도구와 런타임 | 일관된 온보딩과 공유 프로젝트 워크플로 |
| 개인 dotfiles 또는 Settings Sync | 개인별 셸 및 편집기 설정 | 사용자의 여러 환경에서 개인화 설정 유지 |

관리자는 팀 요구 사항을 저장소 구성에 두고 개인 별칭이나 테마는 각 개발자에게 맡겨야 합니다. 이렇게 구분하면 서로 다른 설정을 선호하는 기여자도 프로젝트를 사용할 수 있습니다.

### 구성을 안전하고 유지 관리하기 쉽게 만들기

개발 환경 정의는 저장소 소프트웨어 공급망의 일부입니다. 기여자는 이미지 생성이나 컨테이너 시작 중에 명령을 실행할 수 있습니다. Dockerfile, 기능, 수명 주기 스크립트 및 참조된 이미지를 다른 실행 가능한 저장소 변경 사항과 마찬가지로 신중하게 검토하세요. 팀이 이해하고 필요로 하는 구성 요소만 사용하세요. 검토되지 않은 설치 스크립트를 모아 둔 구성보다 짧고 명확한 설정이 문제를 해결하기 쉽습니다.

저장소 소유자는 지원되는 구성 선택 항목을 문서화해야 합니다. 프로젝트에 데이터베이스 서비스가 있다면 기여자가 서비스를 시작하는 방법과 샘플 데이터를 안전하게 사용할 수 있는지를 명시하세요. 개발 컨테이너 파일에 프로덕션 자격 증명을 넣지 마세요. 저장소에 커밋된 구성은 읽기 권한이 있는 누구나 볼 수 있으므로 자격 증명과 테스트 계정에는 승인된 비밀 관리 방식을 사용하세요.

재현성은 외부 종속 항목의 상태에도 영향을 받습니다. 빌드할 때마다 도구의 최신 버전을 설치하는 구성은 다음 달에 다르게 동작할 수 있습니다. 안정성이 중요하다면 적절한 버전을 지정하고 검토를 거쳐 업데이트하세요. 이는 일반적인 유지 관리 방식이며, 정확한 속성 및 버전 구문은 사용 중인 이미지와 도구에 따라 다릅니다.

codespace가 시작되지 않으면 관련 없는 설정을 반복해서 변경하지 말고 빌드 순서를 진단하세요. 선택한 구성, 참조된 이미지 또는 Dockerfile, 빌드 출력을 확인하세요. 필요한 파일이 구성에 지정된 경로에 있는지 확인하세요. 저장소에서 여러 구성을 제공하면 기여자가 작업에 맞는 구성을 선택했는지 확인하세요.

codespace가 성공적으로 시작되었다고 해서 프로덕션 배포 테스트가 완료된 것은 아닙니다. 컨테이너는 개발용입니다. 프로덕션과 권한, 서비스 엔드포인트, 데이터가 다를 수 있습니다. 배포 검증은 프로젝트의 실제 CI 및 릴리스 프로세스에서 수행하세요. 이렇게 구분하면 개발 환경에서 프로덕션 자격 증명을 안전하게 사용하거나 모든 운영 조건을 검증할 수 있다고 잘못 판단하는 일을 막을 수 있습니다.

### 작동 진단: 도구 누락과 적용되지 않은 구성을 구분하기

신입 직원은 repository의 dev container 구성에서 Node.js environment와 프로젝트 도구를 지정했는데도 이미 실행 중인 codespace에는 이전 runtime이 남아 있다고 합니다. 선택된 구성과 설정 변경 후 container를 다시 빌드했는지 확인합니다. devcontainer.json을 편집해도 기존 environment가 그 자리에서 바뀌지는 않습니다. 구성이 요청된 도구가 없는 image나 Dockerfile을 가리키면 편집기 테마나 관련 없는 개인 설정보다 해당 참조와 build 출력을 살펴봅니다.

setup 명령과 참조 image는 실행 가능한 공급망 입력으로 다룹니다. 검토하고 production 자격 증명은 피하며 깨끗한 codespace에서 구성을 테스트합니다. 시작에 성공했다고 해서 environment가 production과 일치하거나 배포를 검증하는 것은 아닙니다. build 및 release 검증은 CI에 맡깁니다.

:::predict 증거: 필수 도구를 추가하도록 devcontainer.json을 갱신했지만 기존 codespace는 여전히 도구가 없다고 표시합니다. 파일은 의도한 구성을 가리키고 image도 존재합니다. Dockerfile을 바꾸기 전에 기여자는 무엇을 해야 합니까?
기존 codespace를 다시 빌드해 갱신된 구성을 적용한 다음 선택된 구성을 확인합니다. 재빌드 후에도 도구가 없으면 참조 image나 setup 단계와 build 출력을 살펴봅니다. 다시 빌드하지 않은 environment를 새 구성 실패의 증거로 취급하지 마세요.
:::

```oca-lab
{
  "id": "ghf-020-rebuild-devcontainer",
  "type": "branch",
  "title": "dev container 변경을 안전하게 적용하기",
  "prompt": "가상 온보딩 사례: 필수 runtime 도구를 추가하도록 repository의 devcontainer 구성을 변경했습니다. 기존 codespace는 여전히 도구가 없다고 표시하며 참조 image는 사용할 수 있습니다. 다음 확인 작업을 고르고 결과를 검증하세요.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Dockerfile을 변경하기 전에 신입 직원은 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "관련 없는 도구를 하나 더 추가하고 편집기를 다시 시작합니다.",
          "verdict": "avoid",
          "outcome": "편집기를 다시 시작해도 repository container 변경이 적용되지 않으며 도구 구성이 아직 테스트되지 않았습니다.",
          "explain": "기존 environment가 commit된 구성을 적용했는지 확인합니다."
        },
        {
          "label": "선택한 구성을 확인하고 기존 codespace를 다시 빌드합니다.",
          "verdict": "best",
          "outcome": "재빌드는 갱신된 구성을 실행 중인 codespace에 적용합니다.",
          "explain": "구성 파일 편집은 기존 environment를 바꾸지 않습니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "재빌드가 완료되었습니다. 온보딩 issue를 닫기 전에 소유자는 어떤 증거를 모아야 합니까?",
      "choices": [
        {
          "label": "시작 성공을 production과 codespace가 일치한다는 증거로 취급합니다.",
          "verdict": "avoid",
          "outcome": "codespace는 권한, 서비스, 데이터가 다를 수 있는 개발 environment입니다.",
          "explain": "CI와 release 검증은 별도의 검사로 유지합니다."
        },
        {
          "label": "재빌드된 environment에서 필수 도구를 사용할 수 있는지 확인하고 깨끗한 codespace에서 테스트합니다.",
          "verdict": "best",
          "outcome": "사용자 지정 container에 의존하지 않고 새 기여자를 위해 구성된 environment를 검증합니다.",
          "explain": "도구가 계속 없으면 image와 setup 단계를 검토합니다."
        }
      ]
    }
  }
}
```

:::warning 일반적인 실수
- codespace가 로컬 컨테이너라고 가정합니다. codespace는 GitHub가 가상 머신에서 호스팅합니다.
- 기본 이미지에 모든 프로젝트 종속 항목이 있다고 가정합니다. 저장소 구성에 공통 요구 사항을 지정하세요.
- `devcontainer.json`를 편집한 뒤 이전 환경에서 계속 작업합니다. 구성을 변경한 후 다시 빌드하여 적용하세요.
- 개인 테마와 별칭을 팀 공유 구성에 넣습니다. 개인 설정에는 dotfiles 또는 편집기 설정을 사용하세요.
- 검토 없이 설치 스크립트를 추가합니다. 설정 구성을 실행 가능한 코드로 취급하고 출처와 영향을 검토하세요.
:::

:::exam-lens 시험 핵심 내용
- Codespaces를 클라우드에서 호스팅되는 개발 환경으로 설명합니다.
- 저장소 개발 컨테이너 파일이 반복 가능한 프로젝트 설정을 제공한다는 점을 파악합니다.
- 기본 구성이 있는 위치를 확인합니다: `.devcontainer/devcontainer.json`.
- 공유 프로젝트 요구 사항과 개인 편집기 사용자 지정을 구분합니다.
- 구성 변경 사항을 적용하려면 컨테이너를 다시 빌드해야 할 수 있음을 이해합니다.
:::

## 요약

- codespace는 호스팅된 가상 머신의 컨테이너에서 실행됩니다.
- 저장소 구성은 프로젝트 기여자에 맞게 환경을 조정합니다.
- `devcontainer.json`은 기본 구성 파일입니다.
- 저장소에 구성이 없을 때는 기본 구성을 사용하여 빠르게 시작할 수 있습니다.
- 구성 변경 후 컨테이너를 다시 빌드하고 설정 스크립트를 검토하세요.
