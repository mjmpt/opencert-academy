---
id: ghc-l-6.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: ko
title: 개인정보 보호 설정, 콘텐츠 제외 및 편집기 구성 관리
summary: 개인 및 조직 계정 전반에서 GitHub Copilot 개인정보 보호 정책, 콘텐츠 제외 및 IDE 편집기 설정을 구성합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot settings
  - suggestions matching public code
  - organization or enterprise
- url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
  title: Excluding content from GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - content exclusion
  - fnmatch
  - organization settings
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - configure advanced settings
  - disable completions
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
한 엔지니어링 팀에는 사이드 프로젝트에서 Copilot Free를 사용한 개인 기여자와 회사 조직에서 Copilot Business 좌석을 할당받은 엔터프라이즈 개발자가 함께 있습니다. 보안팀은 어떤 개인정보 보호 설정이 개인 GitHub 계정에 있고 어떤 설정이 조직 정책에 속하는지, 여러 저장소에서 Copilot이 민감한 디렉터리를 제외하도록 설정하는 방법, 규정 준수를 약화하지 않으면서 개발자가 안전하게 조정할 수 있는 로컬 IDE 편집기 설정을 보여 주는 단일 기준 문서를 원합니다.
:::

## 알아야 할 내용

### 개인정보 보호 설정: 개인 계정과 Business 및 Enterprise 비교

개발자가 Copilot 액세스 권한을 받는 방식에 따라 개인정보 보호 설정을 관리하는 위치가 달라집니다.

- **개인 플랜(Free, Student, Pro, Pro+, Max)**: 구독자는 GitHub 프로필의 **Profile picture > Copilot settings**에서 기본 설정을 관리합니다. 공개 코드와 일치하는 제안을 허용할지 차단할지, 개인 저장소에서 Copilot cloud agent를 활성화할지 비활성화할지, GitHub가 모델 개선을 위해 프롬프트와 제안을 사용할 수 있도록 허용할지 선택합니다. 개인 설정에서 사용을 거부할 수 있습니다.
- **조직이 할당한 좌석(Copilot Business 및 Copilot Enterprise)**: 조직이 사용자에게 Copilot 좌석을 할당하면 정책으로 제어되는 기능의 **개인 설정은 조직 또는 엔터프라이즈 정책에 의해 재정의되고 잠깁니다**. 예를 들어 Enterprise Cloud 조직을 통해 좌석을 할당받은 개발자는 개인 계정 페이지에서 **Suggestions matching public code** 설정을 재정의할 수 없습니다. 또한 Business 및 Enterprise 좌석은 프롬프트나 완성 내용을 GitHub의 파운데이션 모델 학습에 사용하지 않으며, 관리자는 **Opt in to user feedback collection**과 **Opt in to preview features**를 별도로 제어합니다.

### 저장소 및 조직 범위에서 콘텐츠 제외 구성

콘텐츠 제외를 설정하면 Copilot이 민감한 파일과 디렉터리 내부 내용을 읽거나 완성 내용을 제안하지 못하게 할 수 있습니다(Copilot Business 및 Enterprise 전용).

- **조직 전체 제외**: 조직 소유자가 **Organization Settings > Copilot > Content exclusion**에서 구성합니다. 해당 조직에서 좌석을 받은 모든 사용자는 작업하는 저장소 전반에 이 규칙을 상속하며, 저장소 관리자는 규칙을 읽기 전용 회색 상자로 확인할 수 있습니다.
- **저장소 수준 제외**: 저장소 관리자가 **Repository Settings > Copilot > Content exclusion**에서 구성합니다(Copilot이 활성화된 조직 소유 저장소에서만 가능). 이 규칙은 해당 저장소에서 작업하는 모든 Copilot 사용자에게 적용됩니다.
- **패턴 구문**: 규칙은 대소문자를 구분하지 않는 `fnmatch` 경로 매칭을 사용합니다. 줄마다 따옴표로 묶은 경로 하나를 지정하고, 주석에는 `#`을 사용합니다. 예: `"/secrets/**"`, `"*.env"`, `"credentials.*"`.

### 로컬 동작을 제어하는 편집기 설정

엄격한 엔터프라이즈 정책을 적용하는 경우에도 개발자는 개인정보 보호 경계를 약화하지 않으면서 로컬 IDE 사용 환경을 구성할 수 있습니다.

- **언어별 활성화**: IDE 상태 표시줄 아이콘이나 편집기 설정을 통해 특정 파일 형식(예: `markdown`, `plaintext`, `dotenv`)의 인라인 완성을 비활성화합니다(VS Code에서는 `github.copilot.enable`, JetBrains에서는 **Settings > Tools > GitHub Copilot**).
- **인라인 제안 표시 및 키 바인딩**: 고스트 텍스트 표시 방식을 조정하고, Next Edit Suggestions를 켜거나 끄고, 제안 수락 및 무시 단축키를 재지정합니다(`Tab`, `Esc`, 부분 단어 또는 줄 수락).
- **프록시 및 사용자 지정 인증서 설정**: TLS 검사를 수행하는 프록시를 사용하는 기업 네트워크에서는 암호화된 Copilot 연결의 검증을 유지하고 인증서 검사를 비활성화하지 않도록 개발자 또는 관리 설정 배포를 통해 IDE에서 HTTP 프록시 URL과 CA 인증서를 구성합니다.

| 설정 / 제어 항목 | 구성 담당자 | 범위 | Business/Enterprise 조직에서 잠기나요? |
| --- | --- | --- | --- |
| 공개 코드 일치(`Allow` / `Block`) | 개인 또는 조직/엔터프라이즈 관리자 | 사용자 또는 조직 전체 | 예. 조직/엔터프라이즈 설정이 개인 설정을 재정의 |
| 원격 분석 / 모델 학습 거부 | 개인 구독자 | 개인 계정 | 필요 없음. Business/Enterprise는 학습에서 제외 |
| 피드백 및 미리 보기 기능 사용 동의 | 조직 또는 엔터프라이즈 소유자 | 조직 또는 엔터프라이즈 사용자 | 관리자만 제어 |
| 콘텐츠 제외(`fnmatch` 경로) | 저장소 관리자 또는 조직 소유자 | 조직 소유 저장소 또는 조직 좌석 보유자 | 조직 규칙은 잠김. 저장소 관리자는 더 엄격한 규칙을 추가할 수 있음 |
| 언어별 완성 전환 및 단축키 | IDE의 개발자 | 로컬 편집기 | 로컬 사용 환경 설정. 정책으로 IDE 기능이 비활성화된 경우는 제외 |

## 실제 작동 방식

새 조직 저장소에 적용할 개인정보 보호 및 편집기 기준을 구성합니다.

먼저 GitHub.com에서 **Organization Settings > Copilot > Policies**로 이동해 조직 수준의 개인정보 보호 기본값을 구성합니다.

1. **Suggestions matching public code**를 **Blocked**로 설정합니다.
2. 내부 보안 정책에서 프롬프트 및 응답 샘플 공유를 금지하는 경우 **Opt in to user feedback collection**을 비활성화 상태로 둡니다.
3. **Organization Settings > Copilot > Content exclusion**에서 모든 저장소에 적용할 일반적인 비밀 정보 및 규정 준수 패턴을 제외합니다.

```yaml
# Organization-wide Copilot content exclusions
- "*.pem"
- "*.key"
- "*.p12"
- "**/.env*"
- "/compliance/pii-schemas/**"
```

둘째, 서비스별 경로(예: `"/config/billing-keys.json"`)를 **Repository Settings > Copilot > Content exclusion**에서 추가로 제외합니다. 상속된 조직 패턴은 저장소 입력란 위에 읽기 전용 회색 상자로 자동 표시됩니다.

셋째, 보안을 약화하지 않도록 IDE 사용 환경 설정용 권장 `.vscode/settings.json` 조각이나 엔터프라이즈 관리 설정을 배포합니다.

```json
{
  "github.copilot.enable": {
    "*": true,
    "plaintext": false,
    "markdown": true,
    "scminput": false
  },
  "github.copilot.editor.enableAutoCompletions": true
}
```

개발자 계정 하나로 GitHub.com의 개인 Copilot 설정에서 공개 코드 필터링이 조직에 의해 잠겨 있는지 확인하고, VS Code에서 `.env.production` 파일을 열었을 때 Copilot 상태 표시줄 아이콘에 대각선 줄이 표시되는지 확인합니다. 또한 JetBrains IDE 또는 Visual Studio에서 Copilot을 사용하는 개발자가 해당 IDE에 맞는 언어별 완성 설정과 프록시 CA 인증서를 적용해 팀 내 누구도 안전하지 않은 SSL 우회 플래그를 사용하지 않는지 확인합니다. 이 기준 구성을 온보딩 체크리스트에 기록하면 좌석을 할당받은 개인이 새 워크스테이션을 설정하거나 편집기를 바꿀 때 조직의 개인정보 보호 표준에서 벗어나는 일을 방지할 수 있습니다.

### 진단 예시: 정책과 편집기 설정 구분하기

범위를 기준으로 예상치 못한 결과를 진단한다. 팀 구성원은 조직 콘텐츠 제외 항목에 *.env가 있지만 다른 개발자가 Markdown 파일에서 제안을 요청할 수 있다고 보고한다. 이것만으로 제외 규칙이 실패했다고 볼 수 없다. 패턴은 환경 파일을 대상으로 하지 Markdown을 대상으로 하지 않으며 로컬 언어별 설정이 해당 파일 형식의 인라인 완성을 제어한다. 정책을 바꾸기 전에 정확한 경로, 일치해야 하는 규칙, 좌석과 리포지토리 컨텍스트, 편집기 상태 표시를 확인한다.

개인정보 보호 제어와 편의 설정을 별개의 검토 항목으로 다룬다. 조직 제외 규칙은 해당 좌석 및 리포지토리 컨텍스트에 상속되는 경계다. 로컬 언어 전환 설정은 편집기가 해당 언어의 완성을 표시할지 바꾼다. 사용자 설정만으로 민감한 경로가 제외됐다고 주장해서는 안 되며 규칙 소유자가 의도된 범위를 확인하기 전에 일치하는 제외 규칙을 약화해서도 안 된다. 설정과 상태 표시의 도구 설명을 확인하고 일치해야 하는 무해한 경로와 일치하지 않아야 하는 경로를 테스트한다.

두 번째 편집기를 도입할 때는 설정 조각이 모든 제품에서 동일하게 지원된다고 가정하지 말고 실제 동작을 비교한다. 중앙에서 제어되는 정책, 로컬 설정, 각 항목을 개발자가 확인하는 방법을 기록한다. 샘플 경로, 예상 일치 여부, 관찰된 상태 표시를 포함한다. 이렇게 하면 민감한 소스 코드를 지원 티켓에 복사하지 않고도 이후 정책 변경을 검토할 수 있다.

:::predict 근거: 조직 정책은 *.env를 제외한다. 개발자는 제외 표시 없이 README.md에서 제안을 볼 수 있고 로컬 Markdown 인라인 완성 설정만 꺼져 있다. 조직 제외 규칙이 고장 났다는 점이 입증됐는가?
아니다. README.md는 *.env 규칙과 일치하지 않으며 Markdown 전환 설정은 별도의 로컬 설정이다. 범위 내 환경 파일로 정책을 확인하고 로컬 언어 설정을 따로 검사한 뒤 어느 제어가 실패했는지 결론 내린다.
:::

:::warning 흔히 발생하는 문제
- **개발자의 개인 GitHub 거부 설정이 업무용 노트북에도 적용된다고 가정**: 개발자가 조직 좌석 대신 개인 Copilot Free/Pro 계정으로 로그인하면 기업 콘텐츠 제외 및 조직 정책이 적용되지 않습니다.
- **IDE 프록시 설정에서 TLS 인증서 검증을 비활성화**: 기업 프록시 오류를 우회하기 위해 `http.proxyStrictSSL: false`로 설정하면 전송 보안이 약화됩니다. 대신 기업 루트 CA 인증서를 올바르게 설치합니다.
- **저장소 콘텐츠 제외가 개인 저장소도 보호한다고 기대**: 저장소 수준 콘텐츠 제외는 조직 소유 저장소에서만 사용할 수 있습니다.
- **`*.ENV`가 제외되지 않게 대소문자를 구분하는 제외 규칙을 작성**: GitHub Copilot의 `fnmatch` 콘텐츠 제외 패턴은 대소문자를 구분하지 않습니다.
- **시끄러운 Markdown 완성 제안을 막으려고 IDE에서 Copilot을 전역으로 끄기**: 코드 언어까지 모두 비활성화하는 대신 언어별 설정(`"plaintext": false`, `"markdown": false`)을 사용합니다.
:::

:::exam-lens 시험 중점 사항
- **개인 구독자**가 관리하는 개인정보 보호 제어와 **Copilot Business** 및 **Copilot Enterprise** 조직이 시행하고 잠그는 정책을 구분합니다.
- **콘텐츠 제외**를 구성하는 위치(조직 설정 또는 조직 소유 저장소 설정), 대소문자를 구분하지 않는 `fnmatch` 패턴을 사용한다는 점, 조직 규칙이 저장소에 읽기 전용으로 상속되는 방식을 알아둡니다.
- 안전한 IDE **편집기 설정**(언어별 완성 전환, 단축키 바인딩, Next Edit Suggestions, 프록시/CA 설정)을 파악합니다.
- 좌석 할당으로 개인 플랜이 취소되고 조직의 개인정보 보호 상태가 적용되는 이유를 이해합니다.
:::

## 요약

- 개인 구독자는 공개 코드 필터링과 학습 거부를 직접 제어하지만, Business 및 Enterprise 좌석은 잠긴 조직/엔터프라이즈 정책을 상속하며 기본적으로 학습에서 제외됩니다.
- 콘텐츠 제외는 조직 또는 조직 소유 저장소 수준에서 대소문자를 구분하지 않는 `fnmatch` 패턴을 사용합니다.
- 개발자는 조직의 보호 조치를 재정의하지 않으면서 로컬 IDE 설정(언어별 전환, 단축키, 표시 기본 설정, 프록시 구성)을 사용자 지정할 수 있습니다.
- 기업 좌석, 콘텐츠 제외, 검증된 프록시 인증서를 함께 사용하면 개발자 생산성과 개인정보 보호 규정 준수를 모두 유지할 수 있습니다.
