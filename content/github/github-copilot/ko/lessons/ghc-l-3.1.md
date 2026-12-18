---
id: ghc-l-3.1
exam: github-copilot
lang: ko
title: Copilot 플랜 전반의 데이터 처리, 흐름 및 공유
summary: 개인, Business 및 Enterprise 플랜 전반에서 GitHub Copilot이 프롬프트, 코드 컨텍스트 및 세션 기록을 전송, 저장, 보존하는 방식을 추적합니다.
---

## 시나리오

유럽의 한 의료 서비스 제공업체에서 데이터 보호 검토를 진행하는 동안 Data Protection Officer가 GitHub Copilot Business 승인을 앞두고 세 가지 질문을 합니다. GitHub는 VS Code에서 전송된 독점 소스 코드 조각을 보관해 향후 foundation model 학습에 사용하나요? GitHub.com의 채팅 스레드는 며칠 동안 계속 표시되는데 IDE 자동 완성은 그렇지 않은 이유는 무엇인가요? Copilot CLI는 개발자 노트북의 어디에 로컬 세션 기록을 저장하나요? 플랜과 사용 환경 전반에 걸친 명확한 데이터 흐름 및 보존 지도가 필요합니다.

## 알아야 할 내용

### Copilot 사용 환경 전반에서 데이터가 이동하고 공유되는 방식

모든 Copilot 상호작용은 클라이언트(IDE extension, Copilot CLI, Copilot app, GitHub.com 또는 GitHub Mobile)에서 GitHub가 관리하는 Copilot 서비스와 호스팅 LLM endpoint로 암호화된 **HTTPS** 전송을 통해 시작됩니다. 이후 프롬프트, 코드 조각 및 제안이 어떻게 처리되는지는 두 가지 기준, 즉 보유한 **Copilot 플랜**과 사용하는 **사용 환경**에 따라 달라집니다.

- **IDE 인라인 코드 제안**: Copilot Business 및 Copilot Enterprise에서는 물론, Individual 구독자가 telemetry/training 공유를 거부한 경우에도 인라인 자동 완성 생성에 사용된 프롬프트와 코드 컨텍스트는 제안이 반환되는 즉시 **폐기됩니다**. 이 데이터는 **GitHub의 foundation model 학습에 절대 사용되지 않습니다**.
- **IDE Copilot Chat 및 Copilot CLI (Business 및 Enterprise)**: Copilot Business 및 Copilot Enterprise에서는 기본적으로 완료된 결과가 전달된 후 GitHub가 서버에 프롬프트나 응답을 **보존하지 않습니다**.
- **GitHub.com 및 GitHub Mobile의 Copilot**: 웹 및 모바일 채팅 대화는 기기와 세션 간에 유지되므로, Copilot Business 및 Copilot Enterprise에서 GitHub는 기본적으로 프롬프트와 제안을 **최대 28일 동안** 보존합니다(기업 정책 및 trust center 정책 적용).
- **Individual 플랜(Free, Student, Pro, Pro+, Max)**: Individual 구독자는 개인 GitHub Copilot 설정에서 모델 개선을 위해 GitHub와 프롬프트 및 코드 조각을 공유하지 않도록 설정할 수 있습니다. Individual 사용자가 Copilot Business 또는 Copilot Enterprise 조직에 가입하면 Individual 구독은 취소되고, 조직의 데이터 처리 보호 정책이 해당 사용자 좌석에 자동 적용됩니다.

### 로컬 세션 저장소와 클라우드 세션 저장소

최신 Copilot 워크플로는 개발자가 작업 간에 이어서 작업하거나, 분기하거나, 되돌리거나, 살펴볼 수 있도록 **세션 데이터**(프롬프트, 응답, 도구 호출 및 파일 차이)를 추적합니다.

- **로컬 CLI 및 Copilot app 세션**: Copilot CLI와 GitHub Copilot app은 로컬 SQLite 세션 저장소와 함께 전체 로컬 세션 로그를 `~/.copilot/session-state/`에 기록합니다. 이 저장소는 세션 기록 쿼리와 `/chronicle`을 지원합니다. IDE 채팅 extension은 편집기별 워크스페이스 저장소를 사용해 로컬 대화 기록을 저장합니다. 기본적으로 로컬 CLI/app 세션은 개인 연속 사용을 위해 GitHub 계정과 동기화할 수 있습니다. 동기화해도 세션이 다른 사용자와 공유되지는 않습니다.
- **GitHub Actions의 클라우드 세션**: 이슈 할당 또는 PR 멘션 `@Copilot`을 통해 시작된 클라우드 세션은 GitHub에서 호스팅하는 **임시 환경**에서 실행됩니다. 작업이 끝나면 컴퓨팅 환경은 제거되지만, 세션 로그는 저장소 접근 권한이 있는 사용자에게 GitHub.com에서 계속 표시됩니다.
- **클라우드 샌드박스의 클라우드 세션**: 대화형 클라우드 샌드박스 세션은 중지 시 상태 스냅샷을 보관하는 격리된 GitHub 호스팅 환경에서 실행되므로 파일을 유지한 채 다시 시작할 수 있습니다. 클라우드 샌드박스 세션은 기본적으로 공유되지 않습니다.

### Telemetry 및 사용자 참여 신호

Copilot은 프롬프트 코드 보존과 별도로 제한된 운영 telemetry(제안의 수락, 편집 또는 무시 여부, 지연 시간 지표 및 오류 진단)를 수집해 안정성과 도입 현황을 측정합니다. 조직 소유자는 Copilot Business 및 Enterprise에서 사용자에게 **사용자 피드백 수집에 동의** 프롬프트를 표시할지 제어합니다.

| 플랜 / 사용 환경 | 프롬프트 및 제안 보존(기본값) | foundation model 학습에 사용되나요? | 세션 지속성 모델 |
| --- | --- | --- | --- |
| Business / Enterprise: IDE 인라인 제안 | 응답 후 즉시 폐기 | 아니요 | 서버에는 저장되지 않음. 메모리에서만 임시 처리 |
| Business / Enterprise: IDE Chat 및 로컬 CLI | 기본적으로 GitHub가 보존하지 않음 | 아니요 | 로컬 저장소(CLI/app의 경우 `~/.copilot/session-state/`) |
| Business / Enterprise: GitHub.com 및 Mobile | 기본적으로 최대 `28`일 보존 | 아니요 | 클라우드 세션 기록 또는 샌드박스 스냅샷 |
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

## 흔히 발생하는 문제

- **IDE 인라인 자동 완성이 28일 동안 저장된다고 가정하는 경우**: 인라인 제안은 반환 후 폐기됩니다. 기본 28일 보존 기간은 Business/Enterprise의 GitHub.com 및 GitHub Mobile 채팅 기록에 적용됩니다.
- **로컬 `~/.copilot/session-state/` 파일이 기업 감사 로그에 표시된다고 가정하는 경우**: 로컬 CLI 및 IDE 세션 파일은 개발자의 워크스테이션(또는 개인 동기화 저장소)에 남으며 기업 감사 로그에는 나타나지 않습니다.
- **개발자가 회사 저장소에서 개인 Copilot Free/Pro 계정을 사용하도록 허용하는 경우**: Business 또는 Enterprise 좌석으로 대체하지 않으면 개인 계정에는 기업의 학습 금지 보장, 콘텐츠 제외 또는 정책 잠금이 적용되지 않습니다.
- **클라우드 샌드박스 세션과 GitHub Actions 세션을 혼동하는 경우**: Actions 기반 클라우드 세션은 기본적으로 저장소 협업자와 공유되지만, 클라우드 샌드박스 세션은 기본적으로 공유되지 않습니다.
- **미리보기 기능을 사용하도록 설정해도 GA와 동일한 SLA가 적용된다고 가정하는 경우**: 미리보기 기능에는 별도의 약관이나 동작 방식이 적용될 수 있으므로 조직 전체에서 사용하도록 설정하기 전에 평가해야 합니다.

## 시험 핵심 내용

- **Copilot Business** 및 **Copilot Enterprise**에서 사용 환경별 데이터 보존을 비교합니다. IDE 제안은 즉시 폐기되고, IDE Chat 및 CLI는 기본적으로 보존되지 않으며, GitHub.com 및 Mobile은 기본적으로 최대 **28일** 보존됩니다.
- Business 및 Enterprise의 프롬프트와 코드 조각은 GitHub의 foundation model 학습에 **사용되지 않음**을 알아야 합니다. Individual 구독자는 개인 설정에서 공유 여부를 제어합니다.
- 세션 데이터가 저장되는 위치를 구분합니다(로컬 `~/.copilot/session-state/`, 임시 Actions runner, 재개 가능한 클라우드 샌드박스).
- 기업 거버넌스에서 Business/Enterprise 좌석과 네트워크/firewall 제어를 함께 사용해 관리되지 않는 개인 Copilot 플랜을 차단하는 이유를 이해합니다.

## 요약

- 모든 Copilot 트래픽은 HTTPS를 통해 이동하며, 보존 및 학습 규칙은 플랜 등급과 사용 환경에 따라 달라집니다.
- Business 및 Enterprise에서는 IDE 자동 완성이 즉시 폐기되고, IDE/CLI 채팅은 기본적으로 GitHub가 보존하지 않으며, 웹/모바일 채팅은 foundation model 학습에 사용되지 않은 채 기본적으로 최대 28일 보존됩니다.
- 로컬 CLI/app 세션은 `~/.copilot/session-state/`에 기록을 저장하며, 클라우드 세션은 임시 Actions 환경 또는 재개 가능한 격리 샌드박스에서 실행됩니다.
- 개발자를 Individual에서 Business/Enterprise 좌석으로 옮기면 일관된 기업 개인정보 보호 및 정책 적용이 보장됩니다.
