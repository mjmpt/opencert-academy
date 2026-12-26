---
id: ghactions-l-041
exam: github-actions
objective_ids:
- gha-secure-9
lang: ko
title: 의존성을 안전하게 재사용하고 유용한 워크플로 증거를 보존합니다
summary: 재사용 가능한 입력에는 캐시를, 실행 결과에는 아티팩트를 선택하고 운영 요구에 맞는 보존 설정을 사용합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Caching these files can speed up your workflow runs
  - Use artifacts when you want to save files produced by a job
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - An artifact is a file or collection of files produced during a workflow run
  - share that data with another job in the same workflow
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
  title: Managing GitHub Actions settings for a repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Configuring the retention period for checks, workflow runs, commit statuses, artifacts, and logs in your repository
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
한 소프트웨어 회사는 모든 풀 리퀘스트에서 테스트 워크플로를 실행합니다. 새 호스팅 러너는 매번 동일한 패키지 의존성을 다운로드하고, 릴리스 작업은 감사 담당자를 위해 서명된 빌드와 테스트 보고서를 업로드합니다. 팀은 캐시를 필수 입력으로 만들지 않으면서 실행 속도를 높이고, 릴리스 증거에 명확한 보존 규칙을 적용하려고 합니다.
:::

## 알아야 할 내용

### 캐시와 아티팩트는 서로 다른 문제를 해결합니다

의존성 캐시는 패키지 관리자의 다운로드 디렉터리처럼 다운로드하거나 다시 생성하는 데 비용이 많이 드는 파일을 재사용합니다. 이후 실행에서 네트워크 트래픽과 경과 시간을 줄일 수 있습니다. 이는 최적화일 뿐입니다. 캐시 항목을 사용할 수 없거나, 제거되거나, 키 변경으로 무효화될 수 있으므로 일치하는 캐시가 없어도 워크플로는 성공해야 합니다. 캐시 미스가 발생하면 빌드는 일반 잠금 파일과 레지스트리에서 의존성을 확인해야 합니다.

아티팩트는 실행에서 생성된 파일을 보존합니다. 일반적인 예로 컴파일된 패키지, 테스트 결과, 스크린샷, 로그 또는 코드 검사 보고서가 있습니다. 아티팩트는 작업이 끝난 뒤에도 보관할 수 있고, 한 작업에서 다른 작업으로 데이터를 전달할 수 있습니다. 반면 캐시는 이후 실행에서 재사용할 입력을 제공합니다. 캐시는 재사용을 위해 설계되어 교체되거나 제거될 수 있으므로 특정 릴리스 바이너리나 감사 보고서를 보관하는 용도로 적합하지 않습니다.

### 키, 범위 및 신뢰

캐시 키는 관련 의존성 입력이 변경될 때 바뀌어야 합니다. 일반적인 패턴은 잠금 파일을 해시하는 것입니다. 이렇게 하면 의존성 그래프가 업데이트될 때 다른 키가 생성됩니다. 범위가 넓은 키는 오래되었거나 호환되지 않는 파일을 복원할 수 있습니다. 범위가 지나치게 좁은 키는 매번 캐시 미스를 일으킬 수 있습니다. 이전 캐시 데이터도 안전하게 재사용할 수 있을 때만 복원 키를 사용하고, 패키지 관리자가 자체 콘텐츠를 검증하게 하세요. 자격 증명, 토큰, 개인 키 또는 기타 비밀을 캐시에 넣지 마세요. 캐시를 읽을 수 있는 워크플로에는 캐시 내용이 입력으로 제공되므로, 복원된 파일을 신뢰할 수 없는 것으로 취급하고 필요에 따라 빌드가 이를 검증하거나 다시 생성하도록 하세요.

캐시 액세스에는 브랜치 제한을 비롯한 범위 규칙이 적용됩니다. 풀 리퀘스트 워크플로에 공유 캐시 데이터를 쓸 불필요한 권한을 부여해서는 안 됩니다. 특히 신뢰할 수 없는 변경 사항이 캐시에 쓰도록 허용하고 이후 신뢰된 워크플로가 그 캐시를 사용하면 오염 경로가 생깁니다. 코드와 트리거를 검토한 워크플로에만 쓰기 권한을 제한하세요. 캐시가 있다는 이유로 검토된 소스의 체크아웃이나 빌드 출력 검증을 생략해서는 안 됩니다.

### 보존은 운영 정책입니다

아티팩트와 로그에는 보존 기간이 있습니다. 저장소 설정은 새로 생성되는 항목의 기간을 정하며, 조직 또는 엔터프라이즈 제한이 적용될 수 있습니다. 업로드 액션에서 지원하는 경우 워크플로가 개별 아티팩트에 더 짧은 보존 기간을 설정할 수도 있습니다. 저장소 설정을 변경해도 기존 아티팩트에는 소급 적용되지 않습니다. 감사에 더 긴 기록이 필요하다면 적용되는 상한을 확인하고, 설정 변경으로 이전 실행까지 연장된다고 가정하지 말고 승인된 보관 절차를 통해 필요한 기록을 보존하세요.

보존 기간은 용도에 맞아야 합니다. 단기간 진단 출력은 팀이 실패 원인을 파악하는 데 필요한 시간만 보존하면 될 수 있습니다. 릴리스 아티팩트는 지원되는 배포 및 롤백 기간 동안 사용할 수 있어야 할 수 있습니다. 지나치게 긴 보존은 저장 공간 사용량을 늘리고 민감한 빌드 출력을 더 오래 사용할 수 있게 합니다. 기간을 정하기 전에 필요한 증거, 다운로드 권한이 있는 사람, 만료 시 처리 방법을 정의하세요.

### API 관리 및 권한

GitHub는 Actions 설정과 아티팩트 관리를 위한 REST 엔드포인트를 제공합니다. 관리 엔드포인트에는 적절한 인증과 권한이 필요합니다. 빌드 아티팩트를 업로드하기 위해 워크플로에 저장소 관리 권한을 부여해서는 안 됩니다. 일반적인 아티팩트 업로드에는 작업에 제공되는 최소 권한 토큰을 사용하세요. 저장소 전체의 보존 설정은 관리자나 별도로 통제되는 유지 관리 절차에서 변경하세요. 자동화가 설정 엔드포인트를 호출하는 경우 정책이 변경된 것으로 간주하기 전에 해당 엔드포인트의 권한 요구 사항과 응답을 확인하세요.

## 실제 작동 방식

팀은 커밋된 잠금 파일이 있는 Node 프로젝트를 사용합니다. 의존성 캐시 키에는 운영 체제와 잠금 파일 해시가 포함됩니다. 빌드는 항상 패키지 관리자 설치 명령을 실행하여 의존성 그래프를 검증하고 캐시에 없는 항목을 채웁니다. 릴리스 작업은 최종 아카이브와 테스트 보고서를 아티팩트로 업로드하고, 대응 담당자가 출처를 식별할 수 있도록 워크플로 실행 또는 커밋 식별자를 이름에 포함합니다.

```yaml
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-node@v4
    with:
      node-version: '22'
      cache: npm
      cache-dependency-path: package-lock.json
  - run: npm ci
  - run: npm test
```

이 setup-node 캐시는 릴리스 아카이브가 아니라 npm의 패키지 데이터를 위한 것입니다. 표시된 정확한 액션 버전은 예시이며, 운영 워크플로는 저장소의 액션 고정 정책을 따라야 합니다. 캐시 미스가 발생해도 `npm ci`을 건너뛰지 않으므로 패키지 관리자는 잠금 파일에서 설치를 계속 수행합니다. 의존성이 업데이트되면 잠금 파일 해시가 바뀌어 이전 의존성 집합을 정확히 일치하는 항목으로 취급하지 않게 됩니다.

빌드와 테스트가 통과하면 출력을 별도로 보존합니다.

```yaml
- name: Upload release evidence
  uses: actions/upload-artifact@v4
  with:
    name: release-evidence-${{ github.sha }}
    path: |
      dist/application.tar.gz
      reports/junit.xml
    retention-days: 30
```

저장소 소유자는 조직에서 이 기간을 허용하는지, 릴리스 롤백이나 감사 요구 사항에 더 긴 기간이 필요한지 확인합니다. 별도의 유지 관리 작업이 REST API를 통해 조직 보존 설정을 변경하는 경우, 적절한 범위의 관리 ID를 사용하고 반환된 상태를 검증합니다. 풀 리퀘스트 코드에는 해당 자격 증명을 노출하지 않습니다.

실행 페이지에서 캐시 단계가 적중 또는 미스를 보고하는지 확인한 다음, 여러 대표 실행의 소요 시간을 비교합니다. 한 번의 적중만으로 유용한 속도 향상이 입증되지는 않습니다. 복구 가능성도 설계의 일부이므로 캐시를 일시적으로 제거한 뒤에도 클린 빌드가 통과하는지 확인하세요. 아티팩트는 완료된 실행에서 하나를 다운로드하고 파일 목록과 출처를 검사합니다. 아티팩트 만료일이 릴리스 절차에 맞는지 확인하세요. 팀은 보존 결정을 캐시 키에 내재된 가정이 아니라 저장소 운영 문서에 기록합니다.

### 비교 표

| 요구 사항 | 사용 항목 | 이유 |
|---|---|---|
| 패키지 다운로드 재사용 | 의존성 캐시 | 입력을 재사용해 이후 실행 속도를 높일 수 있으며, 캐시 미스 후 다시 생성할 수 있습니다 |
| 작업 간 테스트 보고서 전달 | 워크플로 아티팩트 | 실행에서 생성된 출력을 보존합니다 |
| 검토를 위해 특정 릴리스 패키지 보관 | 워크플로 아티팩트 | 파일이 특정 실행 또는 커밋에 연결됩니다 |
| 임시 컴파일러 다운로드 보존 | 의존성 캐시 | 재사용할 수 있고 복구할 수 있습니다 |
| 배포 자격 증명 저장 | 둘 다 아님 | 비밀은 보호된 비밀 저장소나 ID 흐름에 보관해야 합니다 |

### cache 복구 가능성과 artifact 신원 확인하기

테스트 job의 package 다운로드 디렉터리는 재사용 입력이므로 lock file 및 관련 플랫폼에 키를 맞춘 dependency cache가 적합합니다. 릴리스 package와 테스트 보고서는 한 실행의 출력이므로 후속 job이나 감사자가 정확한 파일을 필요로 하면 artifact로 보존합니다. 어느 위치에도 자격 증명을 저장하지 마세요. cache 적중은 올바름의 증거가 아닙니다. package manager가 dependency를 검증해야 하며 cache가 없는 상태에서도 build가 통과해야 합니다.

후속 단계에서 사용하기 전에 artifact 경로와 실행 신원을 검토합니다. 여러 commit에서 비슷한 이름으로 artifact를 만들었다면 release-evidence 같은 파일 이름만으로는 충분하지 않습니다. 적절한 경우 run 또는 commit 식별자를 포함하고 다운로드한 파일 목록과 감사 필요에 맞는 보존 기간을 확인합니다. repository 설정 변경은 기존 artifact의 보존 기간을 소급해 늘리지 않으므로 필요한 기록은 승인된 archive 절차로 보존합니다.

:::predict 증거: npm ci는 package-lock.json을 사용하고 cache 없이도 정상 실행됩니다. release job은 정확한 tarball과 JUnit 보고서를 audit step에 전달해야 합니다. 어떤 출력은 cache를 사용하고 어떤 출력은 artifact로 보존해야 합니까?
lock file과 관련 플랫폼을 key로 삼아 재사용 가능한 package-manager 다운로드에 dependency cache를 사용합니다. 생성된 tarball과 JUnit 보고서는 실행에 연결된 artifact로 보존합니다. cache 적중이 실패해도 설치가 되어야 하며 artifact 이름, source commit, 보존 기간을 기록합니다.
:::

```oca-lab
{
  "id": "gha-041-cache-artifact-boundary",
  "type": "branch",
  "title": "dependency 재사용과 릴리스 증거 분리하기",
  "prompt": "가상 실행: npm ci는 package-lock.json을 읽고 cache가 없어도 성공합니다. release job은 audit job이 검사할 tarball과 JUnit 보고서를 만듭니다. 재사용 입력 저장 방식을 고른 다음 출력 보존 방법을 선택하세요.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "팀은 무엇을 cache해야 합니까?",
      "choices": [
        {
          "label": "lock file과 관련 플랫폼을 기준으로 한 package-manager 다운로드입니다.",
          "verdict": "best",
          "outcome": "반복 설정이 빨라지며 적중하지 않아도 npm ci가 dependency를 해결할 수 있습니다.",
          "explain": "cache는 최적화 수단이지 필수 입력이 아닙니다.",
          "next": "second"
        },
        {
          "label": "후속 실행이 build를 건너뛰도록 정확한 릴리스 tarball을 저장합니다.",
          "verdict": "avoid",
          "outcome": "cache는 교체 가능한 재사용 입력이지 정확한 릴리스 출력을 보관하는 archive가 아닙니다.",
          "explain": "cache가 없어도 복구할 수 있게 하고 lock file에서 다시 build합니다."
        }
      ]
    },
    "second": {
      "prompt": "audit job을 위해 tarball과 보고서를 어떻게 보존해야 합니까?",
      "choices": [
        {
          "label": "dependency cache에 넣고 audit가 끝날 때까지 유지될 것이라고 가정합니다.",
          "verdict": "avoid",
          "outcome": "cache 항목은 교체, 제거, 무효화될 수 있으며 필요한 릴리스 기록을 제공하지 않습니다.",
          "explain": "보존해야 하는 출력에는 artifact를 사용합니다."
        },
        {
          "label": "추적 가능한 이름과 감사 필요에 맞는 보존 기간으로 실행 artifact에 업로드합니다.",
          "verdict": "best",
          "outcome": "artifact는 이 실행에서 만든 출력을 후속 사용과 검토를 위해 보존합니다.",
          "explain": "파일에 연결된 run과 commit을 기록합니다."
        }
      ]
    }
  }
}
```

:::warning 일반적인 문제
- **캐시 적중을 정확성의 증거로 취급.** 현재 소스와 잠금 파일은 여전히 테스트해야 합니다. 캐시 내용은 오래되었거나 신뢰할 수 없을 수 있습니다.
- **캐시에 빌드 증거 저장.** 캐시는 제거되거나 대체될 수 있습니다. 필요한 출력을 아티팩트로 업로드하세요.
- **변경되는 의존성 집합에 하나의 키 사용.** 관련 잠금 파일 해시를 포함하여 업데이트 때마다 자연스럽게 새로운 정확 일치 키가 생성되도록 하세요.
- **패키지 파일과 함께 비밀 캐싱.** 캐시를 읽는 사용자는 저장된 데이터를 가져올 수 있습니다. 자격 증명을 제외하고 실수로 포함된 비밀은 교체하세요.
- **정책 제한을 확인하지 않고 보존 기간 연장.** 조직 및 엔터프라이즈 설정이 저장소에서 선택한 기간에 상한을 둘 수 있습니다.
- **정책 변경이 이전 실행에도 적용된다고 가정.** 보존 설정은 새로 생성되는 항목에 적용됩니다. 기존 증거는 별도로 확인하세요.
:::

:::exam-lens 시험 핵심
- 재사용 가능한 의존성에는 캐시를, 실행에서 생성된 파일에는 아티팩트를 선택합니다.
- 캐시 미스가 발생해도 워크플로가 올바르게 동작해야 하는 이유를 설명합니다.
- 의존성 입력에 따라 바뀌는 캐시 키를 선택합니다.
- 증거 요구 사항, 액세스 권한 및 설정된 제한에 따라 보존 기간을 적용합니다.
- 일반적인 아티팩트 액세스와 관리 목적의 보존 설정 변경을 구분합니다.
:::

## 요약

- 캐시는 복구할 수 있는 파일을 재사용해 이후 워크플로 실행 속도를 높일 수 있습니다.
- 아티팩트는 출력을 보존하고 작업 간에 전달할 수 있습니다.
- 캐시 키는 캐시 내용의 기준이 되는 입력을 반영해야 합니다.
- 캐시 데이터를 비밀 저장소나 신뢰할 수 있는 릴리스 아카이브로 취급하지 마세요.
- 보존 기간에는 저장소, 조직 및 엔터프라이즈 제한이 적용됩니다.
- 보존 설정을 변경해도 이미 생성된 아티팩트의 기간은 연장되지 않습니다.
