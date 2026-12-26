---
id: ghactions-l-037
exam: github-actions
objective_ids:
- gha-secure-5
lang: ko
title: OIDC로 배포 ID 페더레이션 구성
summary: 제한된 GitHub Actions ID를 신뢰한 후 발급되는 단기 토큰으로 저장된 클라우드 자격 증명을 대체합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-in-cloud-providers
  title: Configuring OpenID Connect in cloud providers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - without having to store any credentials as long-lived GitHub secrets
  - 'id-token: write'
- url: https://docs.github.com/en/actions/reference/security/oidc
  title: OpenID Connect reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Defines the subject claim that is to be validated by the cloud provider
  - This setting only enables fetching and setting the OIDC token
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
미디어 회사가 `release` 브랜치에서 컨테이너 이미지를 클라우드 프로덕션 계정으로 배포합니다. 현재 워크플로는 저장소 시크릿에서 정적 클라우드 액세스 키를 읽으며, 플랫폼 팀은 계약직 담당자가 바뀔 때마다 키를 교체해야 합니다. 보안 검토에서는 의도한 저장소와 배포 컨텍스트만 신뢰하는 페더레이션 인증을 요청합니다.
:::

## 알아야 할 내용

### 저장된 키 대신 ID 교환

OpenID Connect(OIDC)를 사용하면 워크플로가 GitHub에서 서명된 ID 토큰을 요청해 외부 ID 공급자에게 제시할 수 있습니다. 클라우드 측은 토큰을 검증하고, 신뢰 조건이 일치하면 단기 클라우드 액세스 토큰을 발급합니다. 워크플로는 이 액세스 토큰으로 배포합니다. 이렇게 하면 GitHub 시크릿에 장기 클라우드 자격 증명을 보관할 필요가 없어지지만, 워크플로를 신중하게 승인해야 할 필요까지 없어지는 것은 아닙니다.

이 교환에는 두 가지 신뢰 결정이 있습니다. GitHub는 특정 워크플로 실행에 대한 토큰을 발급합니다. 클라우드 공급자는 토큰의 발급자, 대상, 주체 또는 기타 클레임이 구성된 정책을 충족하는지 결정합니다. 클라우드 정책을 실제 경계로 간주하세요. 토큰 요청을 허용하는 워크플로 권한 자체가 클라우드 리소스를 수정할 권한을 부여하지는 않습니다.

### 워크플로 권한 및 공급자 신뢰

OIDC 토큰을 요청하는 워크플로나 작업에는 `id-token: write`이 있어야 합니다. 이 권한을 통해 작업이 토큰을 요청할 수 있습니다. 일반적인 클라우드 쓰기 권한은 아니며 `GITHUB_TOKEN` 저장소 권한도 변경하지 않습니다. 작업에 필요한 최소한의 권한만 사용해 다른 권한을 별도로 설정하세요. 소스를 체크아웃하는 배포에는 `contents: read`도 필요할 수 있습니다.

클라우드 공급자가 GitHub의 OIDC 발급자를 신뢰하고 클레임 조건이 일치할 때만 자격 증명을 발급하도록 구성해야 합니다. 신뢰할 수 없는 저장소가 액세스 권한을 얻지 못하게 하려면 조건을 하나 이상 설정해야 합니다. 워크플로 설계와 공급자가 지원하는 조건에 따라 주체가 저장소와 브랜치 또는 보호된 환경을 식별할 수 있습니다. 광범위한 와일드카드는 실수로 포크나 관련 없는 브랜치까지 포함할 수 있습니다. 의도한 배포 경계를 나타내는 클레임을 일치시키고, 허용되는 경우와 거부되는 경우를 모두 테스트하세요.

GitHub가 발전하면서 클레임과 주체 형식이 바뀔 수 있습니다. 최신 OIDC 참조 문서에는 `iss`, `aud`, `sub` 같은 표준 클레임이 설명되어 있으며, 일부 저장소에 새로 적용된 불변 주체 형식도 안내되어 있습니다. 저장소의 실제 형식을 확인하지 않고 예전 주체 문자열을 새 신뢰 정책에 복사하면 유효한 배포가 실패할 수 있습니다. 반대로 조건이 지나치게 광범위하면 의도보다 많은 워크플로가 알지 못하는 사이에 승인될 수 있습니다. 사용 중인 클라우드의 최신 참조 문서와 공급자별 구성 안내를 확인하세요.

### 환경 및 재사용 가능한 워크플로

GitHub 환경을 사용하면 배포에 브랜치 또는 태그 제한과 승인 규칙을 추가할 수 있습니다. 클라우드 신뢰 정책이 환경 클레임을 기준으로 한다면 워크플로에서 해당 환경을 참조해야 하며 보호 규칙은 변경 프로세스와 일치해야 합니다. 환경 승인과 OIDC 신뢰는 별개의 제어입니다. 하나는 GitHub에서 배포 작업을 진행할 수 있는지 결정하고, 다른 하나는 외부 공급자가 ID 토큰을 수락할지 결정합니다.

재사용 가능한 워크플로로 배포 로직을 중앙화할 수 있지만, 적절한 호출자 또는 작업 컨텍스트에서 토큰 권한을 부여해야 합니다. 외부 재사용 워크플로에는 GitHub 문서에 안내된 추가 권한 고려 사항이 있습니다. 관련된 경우 재사용 워크플로 세부 정보까지 포함해 실제 워크플로 ID에 맞도록 신뢰 조건을 유지하세요. 다른 워크플로가 같은 재사용 파일을 사용한다는 이유만으로 배포 워크플로에 프로덕션 액세스 권한을 부여해서는 안 됩니다.

### 자격 증명 방식 비교

| 방식 | 자격 증명 수명 및 처리 | 검토할 주요 제어 |
|---|---|---|
| 시크릿에 저장된 장기 클라우드 키 | 교체하거나 폐기할 때까지 저장됨 | 시크릿 액세스, 교체, 우발적 노출 |
| OIDC 토큰을 클라우드 액세스로 교환 | 공급자 동작에 따라 ID 토큰과 교환된 자격 증명이 실행에 한정되거나 단기임 | 클레임 조건, 대상, 범위, 클라우드 역할 권한 |
| 광범위하게 공유되는 서비스 계정 | 여러 저장소나 작업에서 재사용되는 경우가 많음 | 큰 영향 범위와 불분명한 소유권 경계 |

OIDC를 사용한다고 클라우드 역할이 자동으로 최소 권한 원칙을 따르게 되는 것은 아닙니다. 공급자 역할에는 실제 배포에 필요한 제한된 권한이 있어야 합니다. 토큰 수명이 짧아도 해당 역할이 관련 없는 리소스를 변경할 수 있다면 그 수명 동안 피해가 발생할 수 있습니다.

OIDC를 사용하면 GitHub에 장기 클라우드 키를 보관할 필요가 없어지지만, 권한 부여 설계는 여전히 필요합니다. GitHub는 워크플로 작업에 서명된 ID 토큰을 발급하고, 클라우드 공급자는 신뢰 구성에 따라 클레임을 확인한 후 클라우드 액세스를 발급합니다. 의도한 저장소와 적절한 경우 브랜치, 환경 또는 재사용 워크플로를 식별하도록 신뢰를 구성하세요. 배포 프로젝트 하나만 대상인데 조직 내 모든 저장소를 허용하는 규칙을 사용하지 마세요. 워크플로에는 ID 토큰을 요청할 권한도 필요하며, 작업에는 해당 작업을 수행하는 데 필요한 최소한의 클라우드 역할을 부여해야 합니다. 공급자가 예상하는 토큰 클레임을 확인하고 워크플로의 주체가 그 클레임과 일치하는지 확인하세요. 프로덕션의 경우 작업을 보호된 환경에 연결하고 공급자 정책도 동일한 배포 경계에 맞추세요. 토큰 교환 성공은 ID 조건이 일치했음을 증명하지만, 작업의 클라우드 권한 범위가 제한적임을 그 자체로 증명하지는 않습니다.

## 실제 작동 방식

플랫폼 팀은 먼저 GitHub 발급자를 위한 클라우드 ID 공급자 항목을 만든 다음, 저장소와 릴리스 컨텍스트에 맞는 신뢰 정책을 가진 역할을 만듭니다. 공급자마다 구문이 다르므로 AWS, Azure, Google의 예제를 서로 바꿔 붙여 넣지 마세요. 워크플로는 OIDC 토큰을 요청하고 공급자 로그인 액션이 이를 클라우드 자격 증명으로 교환합니다. 다음 예시는 GitHub 측 권한의 형태를 보여줍니다. 공급자 액션과 입력값은 해당 공급자의 공식 안내를 따라야 합니다.

```yaml
name: deploy
on:
  push:
    branches: [release]
permissions:
  contents: read
jobs:
  production:
    environment: production
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@FULL_COMMIT_SHA
      - name: Exchange GitHub identity for cloud access
        uses: PROVIDER/OIDC-ACTION@FULL_COMMIT_SHA
```

자리표시자 참조는 의도적으로 남겨 두었습니다. 공급자가 유지 관리하는 액션을 선택해 검증하고, 액션 보안 정책에 따라 버전을 고정하세요. 의도한 저장소와 릴리스 또는 환경 클레임이 일치하도록 외부 신뢰 정책을 구성하세요. 결과로 생성되는 클라우드 역할에는 이 작업에 필요한 배포 작업만 허용하세요. 단일 작업에 OIDC가 필요할 때 워크플로 범위에 관련 없는 권한을 추가하지 마세요.

배포를 시작할 때 허용된 릴리스 컨텍스트에서 실행을 테스트하고 공급자의 감사 로그에 예상한 주체와 역할이 기록되는지 확인하세요. 그런 다음 신뢰할 수 없는 브랜치나 저장소에서 실행해 교환이 거부되는지 확인하세요. 승인이 설계에 포함되어 있다면 환경 승인을 받기 전에 작업이 프로덕션 자격 증명을 얻을 수 없는지 확인하세요. 저장소 이전, 이름 변경 또는 클레임 형식 변경 시 의도적으로 검토를 시작하도록 클레임 값과 역할 경계를 문서화하세요.

### 작동 진단: token 요청 권한과 cloud 승인을 구분하기

OIDC에는 서로 다른 결정이 두 가지 있습니다. job은 GitHub identity token을 요청하기 위해 id-token: write가 필요합니다. 그런 다음 provider가 구성된 issuer, audience, subject 또는 지원되는 다른 claim을 평가한 뒤 cloud 접근을 발급합니다. 교환이 실패하면 workflow가 제시하도록 구성된 token identity를 provider trust 조건과 비교합니다. 교환은 성공했지만 배포가 거부되면 cloud role 권한을 따로 검사합니다. token 요청 권한은 cloud resource 권한이 아닙니다.

production에서는 조건을 의도된 repository와 배포 context에 묶어 둡니다. provider 정책이 조직 전체 wildcard를 신뢰하지만 한 릴리스 repository만 배포해야 한다면 workflow를 활성화하기 전에 범위를 좁힙니다. environment 보호는 GitHub에서 승인 경계를 추가할 수 있지만 provider 측 trust 검사를 대신하지 않습니다. 허용과 거부 테스트 사례를 기록하여 이후 trust 정책 편집이 production 경계를 조용히 넓히지 않게 합니다.

:::predict 증거: production job에는 id-token: write가 있지만 provider는 subject가 release environment를 나타내고 trust 규칙은 branch subject를 예상하므로 token을 거부합니다. GITHUB_TOKEN에 cloud 쓰기 권한을 추가하면 이 교환이 해결됩니까?
아니요. GITHUB_TOKEN repository 권한은 OIDC provider trust와 별개입니다. workflow의 실제 identity claim을 provider의 예상 subject와 비교하고 의도된 repository 및 environment 경계를 구성합니다. identity token을 요청하는 job에만 id-token: write를 둡니다.
:::

```oca-lab
{
  "id": "gha-037-oidc-trust-boundary",
  "type": "branch",
  "title": "OIDC claim을 cloud trust와 일치시키기",
  "prompt": "가상 production 사례: acme/webapp repository만 보호된 production environment에서 배포해야 합니다. job에는 identity token이 필요하지만 provider trust 규칙은 현재 repo:acme/*:ref:refs/heads/release를 허용합니다. 권한 경계를 고른 다음 provider trust 경계를 선택하세요.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "identity token을 요청하는 배포 job에는 어떤 GitHub 권한이 필요합니까?",
      "choices": [
        {
          "label": "배포 job에 id-token: write를 주고 다른 권한은 최소화합니다.",
          "verdict": "best",
          "outcome": "일반 cloud 쓰기 권한으로 바꾸지 않고 token 요청을 허용합니다.",
          "explain": "claim을 신뢰할지는 여전히 provider가 결정합니다.",
          "next": "second"
        },
        {
          "label": "job이 cloud에 접근할 수 있도록 write-all을 부여합니다.",
          "verdict": "avoid",
          "outcome": "넓은 repository 권한은 cloud identity 교환을 승인하지 않으며 명시된 필요를 초과합니다.",
          "explain": "id-token 권한과 cloud role 권한은 별도 제어입니다."
        }
      ]
    },
    "second": {
      "prompt": "명시된 배포 경계에 가장 잘 맞는 trust 조건은 무엇입니까?",
      "choices": [
        {
          "label": "의도된 repository와 보호된 production environment claim에 맞춘 다음 결과 cloud role에 배포에 필요한 권한만 부여합니다.",
          "verdict": "best",
          "outcome": "조건이 provider가 신뢰해야 하는 repository와 배포 context를 식별합니다.",
          "explain": "허용 identity와 거부 identity를 모두 테스트합니다."
        },
        {
          "label": "모든 release branch가 신뢰되므로 넓은 acme wildcard를 유지합니다.",
          "verdict": "avoid",
          "outcome": "wildcard는 acme/webapp 외의 repository도 허용할 수 있습니다.",
          "explain": "필요한 repository와 environment로 trust 범위를 제한합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 문제
- **`id-token: write`을 클라우드 권한 부여로 간주함.** 이 권한은 GitHub 토큰 요청만 허용합니다. 권한 부여는 공급자의 신뢰 정책과 역할 권한으로 결정됩니다.
- **공급자 조건을 광범위하게 설정함.** 모든 브랜치나 저장소와 일치하는 조건은 계획되지 않은 워크플로까지 승인할 수 있습니다. ID 클레임을 배포 경계에 맞게 제한하세요.
- **확인 없이 복사한 주체 값을 재사용함.** 저장소의 현재 클레임 형식과 공급자의 일치 구문을 확인하세요.
- **필요 이상으로 넓은 범위에 권한을 설정함.** OIDC 토큰 액세스는 필요한 배포 작업에 부여하고, 다른 필수 권한도 명시적으로 지정하세요.
- **OIDC가 최소 권한을 대체한다고 가정함.** 클라우드 역할의 범위를 좁게 설정하고 토큰 수명과 별개로 역할 권한을 검토하세요.
- **거부 테스트를 건너뜀.** 승인되지 않은 브랜치, 환경 또는 저장소가 토큰을 교환할 수 없는지 확인하세요.
:::

:::exam-lens 시험 중점 사항
- GitHub 토큰 요청 권한과 클라우드 권한 부여를 구분합니다.
- 토큰 클레임에 대한 공급자 신뢰 조건의 역할을 파악합니다.
- 워크플로에서 저장된 장기 자격 증명 없이 클라우드 액세스가 필요할 때 OIDC 페더레이션을 선택합니다.
- 환경 보호, ID 신뢰, 클라우드 역할 권한이 서로 별개의 제어임을 인식합니다.
:::

## 요약

- OIDC를 사용하면 GitHub Actions가 실행 ID를 외부 단기 액세스로 교환할 수 있습니다.
- 토큰을 요청하는 워크플로에는 `id-token: write`이 필요하지만, 이 권한은 클라우드 리소스 액세스를 부여하지 않습니다.
- 클라우드 공급자는 자격 증명을 발급하기 전에 발급자와 클레임 조건을 검증해야 합니다.
- 신뢰하는 워크플로 ID와 결과로 부여되는 클라우드 역할 모두 범위를 좁게 설정합니다.
- 정책을 적용하기 전에 허용되는 배포와 거부되는 ID를 테스트합니다.
