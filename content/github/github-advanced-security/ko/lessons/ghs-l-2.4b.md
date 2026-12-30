---
id: ghs-l-2.4b
exam: github-advanced-security
lang: ko
title: "사용자 지정 시크릿 패턴 생성, 테스트 및 관리"
summary: "독점 토큰을 위한 고정밀 사용자 지정 정규식 패턴을 구축하고, 전후 컨텍스트 및 추가 일치 요구 사항으로 정확도를 높이며, 모의 실행(dry run)으로 검증한 뒤 패턴을 push protection으로 승격합니다."
---

:::brief 파트너 탐지기가 놓친 내부 결제 토큰 유출
플랫폼 팀이 `OCTO_LIVE_` 뒤에 32자리의 16진수 문자가 이어지는 형식(예: `OCTO_LIVE_9a4f...`)의 내부 서비스 토큰을 발급하고 있습니다. 이 토큰은 GitHub 파트너 프로그램의 외부 클라우드 벤더가 발급한 것이 아니라 회사 독점 형식이므로 표준 파트너 패턴이 인식하지 못합니다. 지난주 한 개발자가 공유 배포 스크립트에 이 토큰을 붙여 넣었고, 첫 번째로 시도한 정규식(`[A-Za-z0-9_]{42}`)은 함수 이름과 커밋 해시에서 1,800건의 오탐을 발생시켰습니다.
:::

## 사용자 지정 시크릿 패턴의 범위 수준

사용자 지정 패턴은 독점 자격 증명, 내부 서명 키 및 사용자 지정 환경 문자열까지 Secret Protection을 확장합니다. 세 가지 계층 수준에서 사용자 지정 패턴을 정의할 수 있습니다(**GitHub Secret Protection**이 활성화된 리포지토리에서 사용 가능).

- **리포지토리 수준**: **Settings** -> **Advanced Security** -> **Secret Protection** -> **Custom patterns** 아래에서 리포지토리 관리자가 생성합니다. 해당 단일 리포지토리에만 엄격히 적용됩니다.
- **조직 수준**: 조직 **Settings** -> **Advanced Security** -> **Global settings**(또는 **Custom patterns**) 아래에서 조직 소유자 또는 보안 관리자가 생성합니다. 조직 내 모든 Secret Protection 리포지토리 전반에서 평가됩니다.
- **엔터프라이즈 수준**: 엔터프라이즈 **Code security** / **Secret Protection** 정책 아래에서 엔터프라이즈 관리자가 생성하여 엔터프라이즈 내 모든 조직에 균일한 탐지를 적용합니다.

패턴 범위는 깔끔하게 유지하세요. `OCTO_LIVE_` 같은 회사 전체 토큰은 120개 리포지토리에 정규식을 복제하는 대신 **조직** 또는 **엔터프라이즈** 수준에서 한 번만 정의하세요. 리포지토리 수준 패턴은 다른 곳에서 노이즈를 일으킬 수 있는 단일 앱 레거시 시크릿용으로 남겨 두세요.

## 고정밀 사용자 지정 패턴의 구조

임의의 영숫자 문자열을 일치시키는 단순한 정규식은 팀에 잘못된 경고를 쏟아냅니다. GitHub는 깨지기 쉬운 거대한 단일 표현식을 작성하지 않고도 컨텍스트를 고정하고 자리 표시자 값을 걸러낼 수 있도록 사용자 지정 패턴을 네 가지 별도 일치 필드로 구조화합니다.

| 패턴 필드 | 목적 | `OCTO_LIVE_` 내부 토큰 예제 |
|---|---|---|
| **Pattern name** | 경고, `GH013` 차단 및 API 출력에 표시되는 사람이 읽을 수 있는 레이블 | `Octo Internal Live Service Token` |
| **Secret format** | 시크릿 값 자체와 일치하는 정규식 | `OCTO_LIVE_[0-9a-f]{32}` |
| **Before secret** | 시크릿 바로 앞에 와야 하는 필수 텍스트를 일치시키는 정규식 (기본값 `\A\|[^A-Za-z0-9_]`) | `(?:OCTO_TOKEN\|api_key)\s*[:=]\s*["']?` |
| **After secret** | 시크릿 바로 뒤에 와야 하는 필수 텍스트를 일치시키는 정규식 (기본값 `\z\|[^A-Za-z0-9_]`) | `["']?(?:\s\|$\|;)` |
| **Additional match requirements** | 후보 시크릿에 대해 테스트되는 보조 **Must match** 또는 **Must not match** 정규식 | Must not match: `^OCTO_LIVE_(?:0{32}\|deadbeef)` |

**Secret format**에서 **Before secret**과 **After secret**을 분리하면 경고 하이라이트와 push protection 줄 일치가 자격 증명 자체만을 깔끔하게 격리할 수 있습니다. **Additional match requirements**(`Must match` / `Must not match`)를 사용하면 주 정규식을 복잡하게 만들지 않고도 `OCTO_LIVE_00000000000000000000000000000000` 같은 예측 가능한 자리 표시자 문자열이나 `OCTO_LIVE_example...` 같은 문서 예제를 제거할 수 있습니다.

:::exam-lens 제한된 수량자와 정규식 안전성
GitHub는 전체 리포지토리 기록 전반에서 고처리량 선형 시간 정규식 엔진(Hyperscan/RE2 스타일)을 사용해 사용자 지정 패턴을 평가합니다. 시크릿 형식 내부의 제한 없는 반복(`.*` 또는 `.+`), 임의의 전방/후방 탐색(lookaheads/lookbehinds) 또는 `(a+)+` 같은 모호한 중첩 수량자는 거부되거나 유효성 검사에 실패합니다. 항상 **제한된 수량자**(예: `{32}` 또는 `{16,64}`), 명시적 문자 클래스(`.` 대신 `[0-9a-f]`) 및 단순한 비역추적 그룹을 사용하세요.
:::

## 모의 실행(Dry runs) 및 Copilot 정규식 생성으로 테스트

조직 전체에서 실시간 경고를 생성하거나 푸시를 차단하도록 사용자 지정 패턴을 게시하기 전에 **모의 실행(dry run)**을 수행하세요.

1. **정규식 초안 작성 (선택적으로 Copilot 활용)**: GitHub Custom Patterns 양식에서 시크릿 형식을 일반 텍스트로 설명하고 샘플 일치 항목을 제공하면 Copilot이 시작 정규식을 생성해 주며, 그 후 직접 문자 클래스를 검토하고 강화합니다.
2. **대표 테스트 리포지토리 선택**: 3개에서 10개의 리포지토리(트래픽이 많은 모노레포, 테스트가 많은 리포지토리, 해당 토큰을 사용하는 서비스 리포지토리 포함)를 선택하고 **Save and dry run**을 클릭합니다.
3. **모의 실행 일치 항목 검사**: 모의 실행은 **눈에 보이는 경고를 생성하거나 개발자에게 알리지 않고** 과거 커밋을 스캔합니다. 반환된 샘플 일치 항목을 검토하여 UUID, 빌드 해시 또는 단위 테스트 자리 표시자가 보이면 **Before secret**을 강화하거나 **Must not match** 필터를 추가해 모의 실행을 다시 수행합니다.
4. **먼저 경고 전용으로 게시한 다음 push protection 활성화**: 모의 실행 정밀도가 깔끔해 보이면 패턴을 게시합니다. 며칠 동안 경고를 수집하게 두고 노이즈 많은 오탐이 전혀 나타나지 않으면 해당 사용자 지정 패턴에서 **Push protection**을 활성화하여 `OCTO_LIVE_` 토큰이 포함된 향후 커밋이 반영되기 전에 차단되도록 합니다.

:::warning 테스트되지 않은 사용자 지정 패턴에 push protection 활성화
문서 스니펫이나 해시가 우연히 일치할 때 새롭고 광범위한 사용자 지정 패턴에서 push protection을 즉시 켜면 조직 내 모든 개발자의 푸시가 중단될 수 있습니다. 항상 먼저 **모의 실행(dry run)**으로 오탐률을 확인하고, 실제 신호를 확인하기 위해 경고 모드로 게시한 다음, 그 이후에만 패턴을 push protection에 옵트인하세요.
:::

## 코드 실습: 깔끔한 사용자 지정 패턴 사양 작성

`OCTO_LIVE_` 내부 토큰을 위해 정확한 제한 16진수 일치를 사용하고, 현실적인 할당 접두사를 요구하며, 모두 0인 자리 표시자 토큰을 거부하고, push protection 전에 모의 실행 검증을 활성화하도록 아래 예시 사용자 지정 패턴 YAML 사양을 완성하세요.

```oca-lab
{
  "id": "ghs-l-2-4b-custom-pattern",
  "type": "code",
  "lang": "yaml",
  "file": "custom-pattern-spec.yaml",
  "title": "고정밀 GitHub 사용자 지정 시크릿 패턴 설계",
  "prompt": "custom-pattern-spec.yaml을 업데이트하여 OCTO_LIVE_ 뒤에 정확히 32자리의 소문자 16진수가 오는 값을 일치시키고, before_secret이 할당 키를 요구하도록 설정하며, must_not_match에서 모두 0인 자리 표시자를 제외하고, dry_run: true를 설정하세요.",
  "trademark": "GitHub Secret Protection 필드를 모델링한 예시 사용자 지정 패턴 사양입니다. GitHub는 GitHub, Inc.의 상표이며 OpenCert Academy는 GitHub와 제휴하거나 보증받지 않았습니다.",
  "starter": "name: Octo Internal Live Service Token\nscope: organization\nsecret_format: TODO_REGEX\nbefore_secret: TODO_BEFORE\nafter_secret: \"[\\\"']?(?:\\\\s|$)\"\nadditional_match_requirements:\n  must_not_match: \"TODO_PLACEHOLDER\"\ndry_run: false\npush_protection: false\n",
  "hint": "secret_format을 OCTO_LIVE_[0-9a-f]{32}로, before_secret을 (?:OCTO_TOKEN|api_key)\\s*[:=]\\s*[\"']?로, must_not_match를 ^OCTO_LIVE_0{32}$로, 그리고 dry_run: true로 설정하세요.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "모든 TODO 자리 표시자를 구체적인 정규식이나 불리언 값으로 교체하세요."
    },
    {
      "match": "\\.\\*",
      "why": "secret_format에서 제한 없는 .* 와일드카드를 피하고 명시적 문자 클래스와 {32} 수량자를 사용하세요."
    }
  ],
  "tests": [
    {
      "name": "제한된 32자 소문자 16진수 secret_format 사용",
      "mustMatch": "^secret_format: +[\"']?OCTO_LIVE_\\[0-9a-f\\]\\{32\\}[\"']? *\\r?$",
      "okMsg": "secret_format이 OCTO_LIVE_와 32자리의 소문자 16진수를 일치시킵니다.",
      "failMsg": "secret_format: OCTO_LIVE_[0-9a-f]{32}를 설정하세요."
    },
    {
      "name": "before_secret을 할당 컨텍스트에 고정",
      "mustMatch": "^before_secret: +.*(?:OCTO_TOKEN|api_key).*[:=].*\\r?$",
      "okMsg": "before_secret이 할당 컨텍스트를 확인하여 오탐을 줄입니다.",
      "failMsg": "before_secret이 OCTO_TOKEN 또는 api_key 뒤에 : 또는 =가 오도록 설정하세요."
    },
    {
      "name": "must_not_match에서 모두 0인 자리 표시자 토큰 제외",
      "mustMatch": "^ {2}must_not_match: +[\"']?\\^?OCTO_LIVE_0\\{32\\}\\$?[\"']? *\\r?$",
      "okMsg": "must_not_match가 모두 0인 더미 토큰을 걸러냅니다.",
      "failMsg": "must_not_match를 ^OCTO_LIVE_0{32}$로 설정하세요."
    },
    {
      "name": "push protection 활성화 전에 dry_run 활성화",
      "mustMatch": "^dry_run: +true *\\r?$",
      "okMsg": "경고 전에 과거 일치 항목을 검토할 수 있도록 dry_run이 활성화되었습니다.",
      "failMsg": "먼저 샘플 리포지토리에 대해 검증하도록 dry_run: true를 설정하세요."
    }
  ]
}
```

## REST API를 통한 사용자 지정 패턴 검사 자동화

조직 관리자는 `gh api`를 사용하여 조직 수준의 사용자 지정 패턴을 프로그래밍 방식으로 나열, 검사 및 관리할 수 있습니다.

```bash
# List custom secret patterns defined for an organization
gh api orgs/octo-platform/secret-scanning/custom-patterns \
  --jq '.[] | {id: .id, name: .name, version: .version, push_protection_enabled: .push_protection_enabled}'

# Inspect a specific custom pattern definition and its match rules
gh api orgs/octo-platform/secret-scanning/custom-patterns/42 \
  --jq '{name: .name, secret_format: .secret_format, before_secret: .before_secret, push_protection_enabled: .push_protection_enabled}'
```

자동화에서 `.version`과 `.push_protection_enabled`를 추적하면 보안 팀은 어떤 패턴이 푸시를 적극적으로 차단하고 있고 어떤 패턴이 경고 전용 모드로 실행 중인지 파악할 수 있습니다.

## 리포지토리 전반에서 사용자 지정 패턴 품질 검증

사용자 지정 시크릿 패턴을 프로덕션 방화벽 규칙처럼 다루어 특이성을 테스트하고, 일치량을 측정하며, 대체된 표현식은 깔끔하게 폐기하세요. 조직 또는 엔터프라이즈 수준에서 규칙을 게시하기 전에 스테이징 샘플에서 세 가지 검사를 확인하세요. 첫째, `.*` 같은 제한 없는 수량자를 제한된 문자 클래스와 명시적 길이로 대체하여 정규식이 치명적 역추적(ReDoS)을 유발할 수 없는지 확인하세요. 둘째, 최소 다섯 개의 현실적인 긍정 문자열과 함께 다섯 개의 유사한 부정 픽스처(커밋 해시, UUID, 마스킹된 로그 줄 및 문서 자리 표시자)를 테스트하여 `before_secret` 및 `must_not_match` 규칙이 노이즈를 거의 0으로 유지하도록 하세요. 셋째, 모든 사용자 지정 패턴에 대해 내부 소유 팀과 교체 플레이북 URL을 기록하여 push protection 차단에 부딪힌 개발자가 예외를 추측하는 대신 노출된 내부 자격 증명을 즉시 폐기하고 교체하는 방법을 알 수 있도록 하세요.

:::predict 확인 전에 예측해 보기: `OCTO_LIVE_[0-9a-f]{32}`에 대한 조직 사용자 지정 패턴을 정의하고 깔끔한 모의 실행 후 해당 사용자 지정 패턴의 push protection 토글은 활성화하지 않은 채 게시했습니다. 개발자가 새 브랜치에 일치하는 토큰을 커밋하고 `git push`를 실행하면 어떻게 됩니까?
해당 사용자 지정 패턴에 push protection이 아직 활성화되지 않았으므로 푸시는 **성공**하며, GitHub는 리포지토리의 Security 탭에 비동기적으로 **secret scanning 경고**를 생성합니다. `OCTO_LIVE_` 토큰이 포함된 향후 커밋이 리포지토리에 도달하기 전에 막으려면 사용자 지정 패턴 설정을 열고 해당 패턴에 대해 **Push protection**을 활성화하세요.
:::

## 내부 결제 토큰 격차 해결

사용자 지정 패턴 모범 사례를 적용하면 누락된 유출과 1,800건의 오탐을 모두 제거할 수 있습니다.

- **일반 정규식을 `OCTO_LIVE_[0-9a-f]{32}`로 교체**: 모든 서비스 리포지토리가 하나의 신뢰할 수 있는 규칙을 공유하도록 **조직** 수준에서 정의합니다.
- **`before_secret` / `after_secret` 컨텍스트 추가**: 더미 0(`^OCTO_LIVE_0{32}$`)과 알려진 테스트 접두사에 대한 **`must_not_match` 규칙**도 함께 추가합니다.
- **대표 리포지토리에서 모의 실행으로 검증**: 먼저 경고 모드로 게시하여 기존 유출을 감사하고 노출된 토큰을 교체한 다음 패턴을 **push protection**으로 승격합니다.
