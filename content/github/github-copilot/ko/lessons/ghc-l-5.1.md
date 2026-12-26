---
id: ghc-l-5.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.1
lang: ko
title: 코드 생성, 리팩터링, 문서화 및 컨텍스트 전환 감소
summary: GitHub Copilot을 사용하여 상용구 코드를 생성하고, 읽기 어려운 함수를 리팩터링하며, 문서를 작성하고, 익숙하지 않은 코드베이스에서도 흐름을 유지합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/improve-code-readability
  title: Improving code readability and maintainability (GitHub Docs)
  checked: 2026-12-18
  expect:
  - descriptive variable names
  - nested logic
  - code readability
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/refactor-design-patterns
  title: Refactoring code to use design patterns (GitHub Docs)
  checked: 2026-12-18
  expect:
  - design patterns
  - maintainable
  - factory
- url: https://learn.microsoft.com/en-us/training/modules/developer-use-cases-for-ai-with-github-copilot/
  title: Developer use cases for AI with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - productivity
  - software development lifecycle
  - github copilot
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
새로 합류한 풀스택 엔지니어가 깊게 중첩된 `if/else` 체인, 암호 같은 한 글자 매개변수(`a`, `b`, `c`), API 독스트링(docstring) 전무 상태의 문서화되지 않은 4,000줄 규모 Python 및 TypeScript 서비스를 인수받습니다. 익숙하지 않은 정규 표현식을 이해하거나 모듈을 추적하거나 README 섹션을 초안 작성할 때마다 브라우저 탭 10개를 오가느라 작업 흐름이 끊깁니다. 여러분은 GitHub Copilot이 개발자가 워크스페이스 안에서 흐름을 유지한 채 코드 생성, 리팩터링, 문서화, 코드베이스 학습을 어떻게 가속하는지 시연해야 합니다.
:::

## 알아야 할 핵심 내용

### 코드 생성 및 컨텍스트 전환 감소

GitHub Copilot은 문법 조회, 정규 표현식 작성, 상용구 스캐폴딩, 리포지토리 질의응답을 에디터, 터미널 CLI, 풀 리퀘스트 화면 내부에 유지하여 컨텍스트 전환을 줄여 줍니다.

- **상용구 코드, 데이터 모델 및 정규 표현식**: 설명적인 주석이나 타입 정의와 함께 인라인 자동 완성을 사용하여 파일을 떠나 포럼을 검색하지 않고도 DTO, 직렬화기(serializer), CLI 인자 파서, 검증된 정규 표현식을 빠르게 스캐폴딩할 수 있습니다.
- **익숙하지 않은 코드베이스 학습 가속**: 수십 개 파일을 순서대로 읽거나 동료의 업무를 방해하는 대신, 복잡한 모듈을 선택한 뒤 Copilot Chat(**Ask** 모드 또는 `@workspace` / `#file` 사용)에 리포지토리의 실제 타입을 기준으로 실행 흐름 요약, 의존성 매핑, 관용적 언어 기능(예: Go 채널, Rust 라이프타임, Python 데코레이터) 설명을 요청합니다.
- **SDLC 흐름 유지**: 소프트웨어 개발 수명 주기(SDLC) 전반에서 개발자는 도구를 반복해서 전환하지 않고도 IDE에서 초기 스캐폴드를 생성하고, Copilot CLI나 Copilot Spaces에서 리포지토리 기록이나 이슈를 확인하며, GitHub.com에서 PR diff를 요약할 수 있습니다.

### 가독성과 유지보수성을 위한 리팩터링

GitHub는 관찰 가능한 동작을 변경하지 않으면서 Copilot으로 유지보수성을 높이는 구체적이고 가치 높은 리팩터링 워크플로를 안내합니다.

- **불명확한 식별자 이름 변경**: 인라인 채팅이나 Chat 프롬프트를 통해 암호 같은 매개변수 이름(`a, b, c`)을 자기 문서화된 이름(`name, age, revealAge`)으로 바꿉니다.
- **중첩 조건문 및 순차적 `if/else` 체인 평탄화**: 다단계 중첩 `if` 블록을 조기 반환(early return, 가드 절)으로 변환하고, 길게 이어진 순차 `if/elif` 분기문을 딕셔너리/맵 조회나 다형성으로 대체합니다.
- **거대한 함수 분할**: 모놀리식 함수를 단위 테스트하기 쉬운, 단일 책임을 가진 간결한 헬퍼 함수로 나눕니다.
- **디자인 패턴 적용**: 복잡도가 추상화를 정당화하는 경우 반복적인 객체 생성이나 강하게 결합된 이벤트 핸들러를 **Factory**, **Strategy**, **Observer** 같은 표준 패턴으로 리팩터링합니다.

### 문서 생성

Copilot은 세 가지 세분화 수준에서 기술 문서 작성을 가속합니다.

1. **인라인 독스트링 및 API 주석**: `/doc`이나 인라인 채팅을 사용해 구현 코드로부터 매개변수, 반환 값, 발생 예외를 정확히 기술하는 JSDoc, Google 스타일 Python 독스트링, Go doc 주석을 생성합니다.
2. **템플릿 및 README 파일**: Copilot Chat에 리포지토리의 실제 스크립트를 기반으로 설정, 구성, 사용 예시, 기여 절차를 다루는 `README.md` 템플릿 초안 작성을 요청합니다.
3. **아키텍처 다이어그램 및 PR 요약**: 기존 모듈로부터 Mermaid 플로차트나 시퀀스 다이어그램을 생성하고, Copilot 풀 리퀘스트 요약을 사용해 리뷰어가 의도를 즉시 파악할 수 있게 합니다.

| 생산성 작업 | 최적의 Copilot 표면 | 권장 프롬프트 전략 | 사람의 검증 단계 |
| --- | --- | --- | --- |
| 상용구 및 정규 표현식 생성 | 인라인 제안 또는 Inline Chat | 타입 시그니처, 설명 주석, 테스트 케이스 2개 작성 | 정상 입력과 잘못된 입력에 대해 단위 테스트 실행 |
| 중첩 로직 리팩터링 | Inline Chat 또는 Edit mode | "정확한 반환 값 유지, 조기 반환 / 맵 조회 사용" 명시 | 리팩터링 전후 기존 테스트 스위트 실행 |
| 디자인 패턴 리팩터링 | Chat / Agent mode | 목표 패턴(Factory, Strategy)을 명시하고 `#file`로 호출자 첨부 | 추상화가 과도한 설계가 아니라 결합도를 실제로 낮추는지 확인 |
| 독스트링 및 README | `/doc` 또는 Chat(`Ask` mode) | 명령어가 실제와 일치하도록 `#file:package.json` 또는 `#file:src/` 참조 | 문서화된 모든 플래그, 명령, 반환 오류가 코드와 일치하는지 확인 |
| 익숙하지 않은 코드베이스 온보딩 | Chat(`Ask` mode) 또는 Copilot Spaces | 선택한 모듈의 진입점, 데이터 흐름, 부수 효과 질문 | 에디터에서 인용된 파일 경로와 줄 번호를 표본 확인 |

## 실무 작동 방식

인수받은 서비스에서 실제 리팩터링과 문서화 순서를 따라가 보겠습니다. `src/pricing/discount.py`에 암호 같고 깊게 중첩된 함수가 있다고 가정합니다.

```python
def calc(a, b, c, d):
    if a is not None:
        if b > 0:
            if c == "vip":
                return b * 0.8
            elif c == "partner":
                return b * 0.85
            elif c == "staff":
                if d:
                    return b * 0.7
                else:
                    return b * 0.9
            else:
                return b
        else:
            return 0
    else:
        return 0
```

리팩터링 전에 기존 테스트가 없다면 Ask mode를 사용해 먼저 특성화 테스트(characterization tests)를 생성하여 현재 동작을 고정합니다. 그런 다음 함수를 선택하고 Inline Chat(또는 Edit mode의 Chat)을 열어 제약 조건이 명확한 프롬프트를 제공합니다.

```text
Refactor this function in #file:src/pricing/discount.py without changing any return values or edge-case behavior:
1. Rename parameters to descriptive names (`account_id`, `subtotal`, `tier`, `is_verified`).
2. Use early returns to eliminate deep nesting.
3. Replace the tier `if/elif` chain with a dictionary mapping for fixed rates.
4. Add a concise Python docstring documenting parameters and return behavior.
```

Copilot은 깔끔하고 평탄한 로직을 제안합니다.

```python
TIER_RATES = {
    "vip": 0.8,
    "partner": 0.85,
}


def calculate_discounted_total(
    account_id: str | None,
    subtotal: float,
    tier: str,
    is_verified: bool,
) -> float:
    """Return the discounted subtotal for a customer tier while preserving zero floors."""
    if account_id is None or subtotal <= 0:
        return 0
    if tier in TIER_RATES:
        return subtotal * TIER_RATES[tier]
    if tier == "staff":
        return subtotal * (0.7 if is_verified else 0.9)
    return subtotal
```

다음으로 `grep -rn "calc(" src/ tests/`를 실행하거나(또는 Agent mode / Edit mode에 작업 세트의 호출자를 업데이트하도록 요청하고), `pytest`를 다시 실행하여 모든 호출자와 테스트가 통과하는지 확인하십시오.

### 진단 예시: 리팩터링을 수락하기 전에 동작 확인하기

리팩터링은 구조를 개선하면서 계약을 바꾸지 않을 때만 성공이다. 예제의 calc(a,b,c,d)는 None, 양수, vip 범주, 기본 경로에 따라 동작이 달라지는 분기를 포함한다. calculate_discounted_total이라는 생성된 함수가 더 명확해 보여도 0을 누락값으로 처리하거나, vip가 아닌 고객에게 할인을 적용하거나, 기본 경로의 반환값을 바꿀 수 있다. 버전을 비교하기 전에 기존 분기 조건을 검토하고 예상 결과를 적어 둔다.

동작 표를 만들면 검토가 구체적이 된다. None 입력, 0, VIP 고객의 양수 금액, VIP가 아닌 고객의 양수 금액, 현재 함수가 허용하는 음수 사례를 포함한다. 각 입력에 대한 기존 출력을 기록하고 동일한 입력으로 두 구현을 실행한다. 음수 금액을 거부해야 한다면 별도의 동작 변경으로 명시적으로 제안하고 테스트해야 하며 정리 작업에 숨겨서는 안 된다. 함수 이름이나 매개 변수 순서를 바꾸기 전에 호출 지점을 검색한다.

생성된 주석과 문서에도 같은 원칙이 적용된다. docstring은 제안된 설계가 해야 할 일이 아니라 예외와 경계 동작을 포함해 현재 코드가 하는 일을 설명해야 한다. 리팩터링 후 diff를 확인하고 기존 테스트 모음을 실행하며 커버리지가 없던 분기에 집중 테스트를 추가한다. 테스트가 통과했다는 사실은 어서션이 생성된 구현과 독립적으로 요구 사항을 나타내는 범위에서만 유용한 근거가 된다.

:::predict 근거: calc는 subtotal이 0이면 0을 반환하지만 제안된 calculate_discounted_total은 0을 누락값으로 간주해 None을 반환한다. 기존 테스트에는 0이 없다. 안전한 리팩터링인가? 어떤 근거를 추가해야 하는가?
동작을 보존하지 않는다. 기존 계약을 바탕으로 subtotal이 0인 사례를 추가하고 이전 결과와 새 결과를 비교한다. 구현을 수정하거나 의도적인 계약 변경에 대한 승인을 받는다. 기존 테스트 모음은 이 분기를 다루지 않는다.
:::

:::warning 흔한 실수
- **기존 테스트 없이 리팩터링하기**: 테스트로 동작을 검증하기 전에 Copilot이 중첩 조건문을 다시 작성하게 하면 `subtotal == 0` 대 음수 값 같은 엣지 케이스가 조용히 뒤집힐 수 있습니다.
- **단순한 코드에 무거운 디자인 패턴 적용하기**: 두 개의 단순한 클래스에 Copilot더러 Factory나 Observer를 도입하라고 요청하면 명확성 대신 불필요한 상용구 코드만 늘어납니다.
- **생성된 문서를 명령어 검증 없이 수락하기**: `package.json`이나 `Makefile`이 컨텍스트에 없으면 Copilot이 README에 그럴듯하지만 실제로는 없는 CLI 플래그나 환경 변수 이름을 만들어 낼 수 있습니다.
- **장애 대응 중 Copilot 설명을 맹신하기**: 압박이 큰 상황에서 익숙하지 않은 코드베이스를 파악할 때는 Copilot의 요약을 지도로 활용하되 정확한 분기 조건은 소스 파일에서 직접 확인해야 합니다.
- **리포지토리 전체의 호출자를 업데이트하지 않고 공개 함수 이름 변경하기**: 단일 함수에 대한 인라인 채팅은 IDE 이름 변경 리팩터링이나 호출자 전반에 걸친 Edit/Agent mode를 사용하지 않는 한 닫힌 파일의 호출 지점을 자동으로 바꾸지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- GH-300의 핵심 생산성 워크플로를 파악하십시오: **코드 생성**(상용구, 주석 기반 코드 변환, 정규 표현식), **리팩터링**(설명적인 이름, 가드 절, `if/else` 체인 평탄화, 디자인 패턴), **문서화**(독스트링, README 템플릿, 다이어그램).
- Copilot이 IDE와 CLI 내부에서 어떻게 **학습을 가속**(익숙하지 않은 코드 요약, 컨텍스트 내 문법/API 설명)하고 **컨텍스트 전환을 줄이는지** 설명할 수 있어야 합니다.
- 리팩터링 중 동작을 보존하려면 기존 테스트와 명시적 제약 조건("모든 반환 값 유지")이 왜 필요한지 이해하십시오.
:::

## 요약

- GitHub Copilot은 에디터 안에서 바로 상용구 코드를 생성하고, 익숙하지 않은 모듈을 설명하며, 지저분한 코드를 리팩터링하고, 문서 초안을 작성하여 개발자의 작업 흐름을 유지합니다.
- 효과가 큰 리팩터링 기법으로는 설명적인 변수명 변경, 조기 반환 가드 절, 긴 `if/elif` 체인 대신 딕셔너리 분기 사용, 목적에 맞는 디자인 패턴 적용이 있습니다.
- 문서화 프롬프트의 근거를 실제 프로젝트 파일에 두면 README, 독스트링, 다이어그램이 실제 명령과 시그니처를 반영하게 됩니다.
- 리팩터링 전에 항상 테스트로 동작을 고정하고, 이름이 바뀐 심볼은 모든 호출자에서 검증하십시오.
