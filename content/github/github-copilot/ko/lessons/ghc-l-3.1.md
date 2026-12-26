---
id: ghc-l-3.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: ko
title: Copilot 플랜 전반의 데이터 처리, 흐름 및 공유
summary: 개인, Business 및 Enterprise 플랜 전반에서 GitHub Copilot이 프롬프트, 코드 컨텍스트 및 세션 기록을 전송, 저장, 보존하는 방식을 추적합니다.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/4-github-copilot-data
  title: GitHub Copilot data (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - depends on your copilot plan and settings
  - retention periods can change
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/session-data
  title: About GitHub Copilot session data (GitHub Docs)
  checked: 2026-12-18
  expect:
  - session-state
  - ephemeral environment
  - cloud sessions
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot free
  - copilot business
  - copilot enterprise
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
유럽의 한 의료 서비스 제공업체에서 데이터 보호 검토를 진행하는 동안 Data Protection Officer가 GitHub Copilot Business 승인을 앞두고 세 가지 질문을 합니다. GitHub는 VS Code에서 전송된 독점 소스 코드 조각을 보관해 향후 foundation model 학습에 사용하나요? GitHub.com의 채팅 스레드는 며칠 동안 계속 표시되는데 IDE 자동 완성은 그렇지 않은 이유는 무엇인가요? Copilot CLI는 개발자 노트북의 어디에 로컬 세션 기록을 저장하나요? 플랜과 사용 환경 전반에 걸친 명확한 데이터 흐름 및 보존 지도가 필요합니다.
:::

## 알아야 할 내용

### Copilot 사용 환경 전반에서 데이터가 이동하고 공유되는 방식

모든 Copilot 상호작용은 클라이언트(IDE extension, Copilot CLI, Copilot app, GitHub.com 또는 GitHub Mobile)에서 GitHub가 관리하는 Copilot 서비스와 호스팅 LLM endpoint로 암호화된 **HTTPS** 전송을 통해 시작됩니다. 이후 프롬프트, 코드 조각 및 제안이 어떻게 처리되는지는 두 가지 기준, 즉 보유한 **Copilot 플랜**과 사용하는 **사용 환경**에 따라 달라집니다.

- **IDE 인라인 제안(Business 및 Enterprise)**. GitHub는 IDE 입력과 출력을 기본적으로 보관하지 않습니다. 확인된 정책 위반 조사나 서비스 보호를 위해 범위와 기간을 제한한 예외가 적용될 수 있습니다.
- **IDE Chat, Copilot app 및 Copilot CLI(Business 및 Enterprise)**. 서비스 입력과 출력의 기본 처리 방식은 로컬 세션 기록이나 사용량 데이터와 별개입니다. 각 저장 방식을 따로 확인합니다.
- **GitHub.com과 Mobile**. 보존 기간과 기록은 사용 환경, 요금제, 설정, 데이터 종류에 따라 달라집니다. 사용을 승인하기 전에 현재 [GitHub Copilot Trust Center](https://copilot.github.trust.page/faq)를 확인합니다.
- **개인 요금제**. 요금제와 현재 데이터 설정을 확인합니다. 사용자가 옵트아웃하지 않으면 Free, Pro, Pro+, Max의 상호 작용을 AI 모델 학습에 사용할 수 있습니다. GitHub의 표준 정책은 Business 및 Enterprise 고객 데이터를 모델 학습에 사용하지 않습니다.

### 로컬 세션 저장소와 클라우드 세션 저장소

최신 Copilot 워크플로는 개발자가 작업 간에 이어서 작업하거나, 분기하거나, 되돌리거나, 살펴볼 수 있도록 **세션 데이터**(프롬프트, 응답, 도구 호출 및 파일 차이)를 추적합니다.

- **로컬 CLI 및 Copilot app 세션**: Copilot CLI와 GitHub Copilot app은 로컬 SQLite 세션 저장소와 함께 전체 로컬 세션 로그를 `~/.copilot/session-state/`에 기록합니다. 이 저장소는 세션 기록 쿼리와 `/chronicle`을 지원합니다. IDE 채팅 extension은 편집기별 워크스페이스 저장소를 사용해 로컬 대화 기록을 저장합니다. 기본적으로 로컬 CLI/app 세션은 개인 연속 사용을 위해 GitHub 계정과 동기화할 수 있습니다. 동기화해도 세션이 다른 사용자와 공유되지는 않습니다.
- **GitHub Actions의 클라우드 세션**: 이슈 할당 또는 PR 멘션 `@Copilot`을 통해 시작된 클라우드 세션은 GitHub에서 호스팅하는 **임시 환경**에서 실행됩니다. 작업이 끝나면 컴퓨팅 환경은 제거되지만, 세션 로그는 저장소 접근 권한이 있는 사용자에게 GitHub.com에서 계속 표시됩니다.
- **클라우드 샌드박스의 클라우드 세션**: 대화형 클라우드 샌드박스 세션은 중지 시 상태 스냅샷을 보관하는 격리된 GitHub 호스팅 환경에서 실행되므로 파일을 유지한 채 다시 시작할 수 있습니다. 클라우드 샌드박스 세션은 기본적으로 공유되지 않습니다.

### Telemetry 및 사용자 참여 신호

Copilot은 프롬프트 코드 보존과 별도로 제한된 운영 telemetry(제안의 수락, 편집 또는 무시 여부, 지연 시간 지표 및 오류 진단)를 수집해 안정성과 도입 현황을 측정합니다. 조직 소유자는 Copilot Business 및 Enterprise에서 사용자에게 **사용자 피드백 수집에 동의** 프롬프트를 표시할지 제어합니다.

| 플랜 / 사용 환경 | 프롬프트 및 제안 보존(기본값) | foundation model 학습에 사용되나요? | 세션 지속성 모델 |
| --- | --- | --- | --- |
| Business / Enterprise: IDE 인라인 제안 | 서비스 입력 및 출력을 기본적으로 보관하지 않으며 제한된 예외가 있음 | 표준 정책에 따라 사용하지 않음 | 편집기의 로컬 데이터는 별도로 확인 |
| Business / Enterprise: IDE Chat과 로컬 CLI | 서비스 입력 및 출력을 기본적으로 보관하지 않으며 제한된 예외가 있음 | 표준 정책에 따라 사용하지 않음 | 로컬 저장과 세션 기능은 별개 |
| Business / Enterprise: GitHub.com과 Mobile | 기능 및 현재 정책에 따름 | 표준 정책에 따라 사용하지 않음 | 선택한 환경에서 기록 확인 |
| GitHub Actions의 Cloud agent | 저장소 PR/세션 화면에 세션 로그 보관 | 아니요 | 실행 후 임시 runner 제거. 저장소 읽기 권한자와 공유 |
| Individual (Free / Pro / Pro+ / Max) | 개인 개인정보 설정에 따름 | 개인 설정에서 공유 거부 가능 | 로컬 IDE/CLI 및 개인 계정 설정 |

## 실제 작동 방식

배포 전에 조직 설정과 개발자 워크스테이션에서 데이터 공유 및 세션 저장 방식이 정책에 부합하는지 확인하고 구성합니다.

먼저 GitHub.com에서 조직의 데이터 제어 설정을 확인합니다.

1. **Enterprise > AI controls** 또는 **Organization Settings > Copilot > Policies**를 엽니다.
2. 모든 개발자가 **Copilot Business** 또는 **Copilot Enterprise**에서 제공된 좌석을 사용하는지 확인합니다(관리형 노트북에서 개인 계정 사용을 정책으로 금지하는 경우 기업 proxy/firewall에서 개인 Copilot endpoint를 차단합니다).
3. 규정 준수상 명시적인 좋아요/싫어요 대화 샘플 전송이 금지된 경우 **사용자 피드백 수집에 동의**를 비활성화하고, 규제 대상 팀에서는 **Editor preview features**도 비활성화 상태로 유지합니다.

둘째, Linux 또는 macOS 개발자 워크스테이션에서 로컬 세션 저장소와 CLI 구성을 확인합니다.

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

셋째, 기업 네트워크에서 endpoint가 분리되는지 확인합니다. Copilot은 SKU별로 endpoint를 분리하므로 네트워크 관리자는 Copilot 허용 목록 참조를 검토하고, 기업 방화벽이 개인 계정이 아닌 기업 정책으로 관리되는 좌석의 트래픽만 전달하는지 확인할 수 있습니다.

:::predict 명시된 정책에 따르면 Business IDE 완성 제안은 기본적으로 보관되지 않지만, `~/.copilot/session-state/`에는 로컬 CLI 기록이 있고 Actions 기반 클라우드 세션 로그는 저장소 열람자에게 계속 표시됩니다. 이 관찰 중 학습하지 않는다는 설명과 모순되는 것은 무엇입니까?

**답변:** 없습니다. 모델 학습, 서비스의 프롬프트 보관, 로컬 세션 저장, 저장소에서 볼 수 있는 클라우드 세션 로그는 서로 다른 데이터 범주입니다. 표준 정책에 따라 Business 및 Enterprise 데이터는 기반 모델 학습에 사용되지 않지만, 모든 세션 기록이 없는 것은 아닙니다.
:::

```oca-lab
{
  "id": "ghc-l-3.1-session-retention-review",
  "type": "branch",
  "title": "데이터 학습과 세션 저장 구분하기",
  "prompt": "개인정보 검토에 답하기 전에 제공된 각 기록을 데이터 범주별로 분류하세요.",
  "trademark": "합성 증거를 사용하는 GitHub Copilot 관리 및 워크플로 학습용 예시입니다.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Business 사용자의 IDE 완성 제안은 서비스에 기본적으로 보관되지 않습니다. 로컬 CLI 세션 파일은 `~/.copilot/session-state/`에 있고, 저장소 열람자는 GitHub Actions 기반 클라우드 세션 로그를 볼 수 있습니다. 검토자는 어떤 설명을 해야 합니까?",
      "choices": [
        {
          "label": "로컬 및 Actions 세션 기록은 Business 데이터가 기반 모델 학습에 사용된다는 증거입니다.",
          "verdict": "avoid",
          "outcome": "세션 지속성과 모델 학습은 서로 다른 데이터 문제이므로, 이 기록은 학습에 사용되었음을 입증하지 않습니다.",
          "explain": "학습, 서비스 보관, 세션 기록을 서로 다른 범주로 유지하세요."
        },
        {
          "label": "IDE 완성 제안이 기본적으로 보관되지 않으므로 세션 기록도 존재하지 않습니다.",
          "verdict": "avoid",
          "outcome": "이 설명은 IDE 완성 제안 보관 규칙을 로컬 및 클라우드 세션 저장에 잘못 적용합니다.",
          "explain": "각 항목의 표면과 기록 유형을 확인하세요."
        },
        {
          "label": "설명된 저장 규칙에 따라 기록이 존재하면서도 표준 정책상 Business 및 Enterprise 데이터가 학습에서 제외될 수 있습니다.",
          "verdict": "best",
          "outcome": "이 결론은 모든 세션 데이터가 없다고 주장하지 않으면서 명시된 구분을 유지합니다.",
          "explain": "정책 설명은 학습에 관한 것입니다. 로컬 및 클라우드 세션 지속성에는 별도의 규칙이 적용됩니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "DPO가 로컬 CLI 프롬프트가 엔터프라이즈 감사 로그에 표시되는지 묻습니다. 롤아웃 안내에서는 어떻게 설명해야 합니까?",
      "choices": [
        {
          "label": "감사 로그에서 프롬프트 텍스트를 검색하고 결과가 없으면 로컬 파일도 없다고 판단합니다.",
          "verdict": "avoid",
          "outcome": "감사 로그에는 로컬 프롬프트가 기록되지 않으므로, 검색 결과만으로 워크스테이션 세션 파일이 존재하는지 알 수 없습니다.",
          "explain": "표면에 해당하는 저장 위치와 제어를 사용하세요."
        },
        {
          "label": "세션 파일을 열고 내용을 감사 티켓에 붙여 넣습니다.",
          "verdict": "avoid",
          "outcome": "세션 내용에는 프롬프트와 코드가 포함될 수 있습니다. 이를 티켓에 복사하면 불필요하게 노출됩니다.",
          "explain": "민감한 세션 내용을 재현하지 말고 위치와 적용되는 제어를 문서화하세요."
        },
        {
          "label": "로컬 CLI 프롬프트가 해당 감사 로그에 표시될 것으로 예상하지 마세요. 로컬 세션 저장을 별도로 확인하고 명시된 워크스테이션 제어를 적용하세요.",
          "verdict": "best",
          "outcome": "이는 로컬 세션 파일과 엔터프라이즈 감사 이벤트 간의 경계에 부합합니다.",
          "explain": "감사 로그, 로컬 세션 상태, 클라우드 세션 기록은 서로 다른 기록입니다."
        }
      ]
    }
  }
}
```

:::warning 흔히 발생하는 문제
- **IDE 규칙을 다른 모든 환경에 적용하는 경우**. 보존 요구 사항을 정하기 전에 요금제, 기능, 데이터 종류를 확인합니다. 웹과 모바일의 기록은 현재 정책을 확인합니다.
- **로컬 `~/.copilot/session-state/` 파일이 기업 감사 로그에 표시된다고 가정하는 경우**: 로컬 CLI 및 IDE 세션 파일은 개발자의 워크스테이션(또는 개인 동기화 저장소)에 남으며 기업 감사 로그에는 나타나지 않습니다.
- **개발자가 회사 저장소에서 개인 Copilot Free/Pro 계정을 사용하도록 허용하는 경우**: Business 또는 Enterprise 좌석으로 대체하지 않으면 개인 계정에는 기업의 학습 금지 보장, 콘텐츠 제외 또는 정책 잠금이 적용되지 않습니다.
- **클라우드 샌드박스 세션과 GitHub Actions 세션을 혼동하는 경우**: Actions 기반 클라우드 세션은 기본적으로 저장소 협업자와 공유되지만, 클라우드 샌드박스 세션은 기본적으로 공유되지 않습니다.
- **미리보기 기능을 사용하도록 설정해도 GA와 동일한 SLA가 적용된다고 가정하는 경우**: 미리보기 기능에는 별도의 약관이나 동작 방식이 적용될 수 있으므로 조직 전체에서 사용하도록 설정하기 전에 평가해야 합니다.
:::

:::exam-lens 시험 핵심 내용
- Business 및 Enterprise에서 IDE 입력과 출력, 기타 환경, 로컬 세션 상태와 사용량 데이터의 기본 처리를 구분합니다.
- Business 및 Enterprise의 프롬프트와 코드 조각은 GitHub의 foundation model 학습에 **사용되지 않음**을 알아야 합니다. Individual 구독자는 개인 설정에서 공유 여부를 제어합니다.
- 세션 데이터가 저장되는 위치를 구분합니다(로컬 `~/.copilot/session-state/`, 임시 Actions runner, 재개 가능한 클라우드 샌드박스).
- 기업 거버넌스에서 Business/Enterprise 좌석과 네트워크/firewall 제어를 함께 사용해 관리되지 않는 개인 Copilot 플랜을 차단하는 이유를 이해합니다.
:::

## 요약

- 모든 Copilot 트래픽은 HTTPS를 통해 이동하며, 보존 및 학습 규칙은 플랜 등급과 사용 환경에 따라 달라집니다.
- GitHub 표준 정책은 Business 및 Enterprise 고객 데이터를 모델 학습에 사용하지 않습니다. 보존은 기능, 사용 환경, 데이터 종류별로 확인합니다.
- 로컬 CLI/app 세션은 `~/.copilot/session-state/`에 기록을 저장하며, 클라우드 세션은 임시 Actions 환경 또는 재개 가능한 격리 샌드박스에서 실행됩니다.
- 개발자를 Individual에서 Business/Enterprise 좌석으로 옮기면 일관된 기업 개인정보 보호 및 정책 적용이 보장됩니다.
