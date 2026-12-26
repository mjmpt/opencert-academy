---
id: ghc-l-5.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.2
lang: ko
title: 단위 및 통합 테스트, 엣지 케이스, 단언 생성
summary: GitHub Copilot을 사용하여 단위, 통합 및 엔드투엔드 테스트를 스캐폴딩하고, 숨겨진 엣지 케이스를 찾아내며, 의존성을 모의(mock) 처리하고, 정확한 단언을 작성합니다.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/write-tests
  title: Writing tests with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - unit and integration tests
  - edge cases
  - bankaccount
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/testing-code/generate-unit-tests
  title: Generating unit tests (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /tests
  - success and failure
  - edge cases
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/testing-code/create-mock-objects
  title: Creating mock objects (GitHub Docs)
  checked: 2026-12-18
  expect:
  - mock object
  - vitest
  - /tests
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
한 결제 팀이 새로운 `BankAccount`와 체크아웃 서비스를 배포했지만, 코드 커버리지가 32%에 머물러 있고 CI에는 0원 금액, 초과 인출 경계, 모의 데이터베이스 오류, UI 오류 렌더링에 대한 테스트가 빠져 있습니다. 개발자가 세부 정보 없이 `/tests`만 실행하자 Copilot은 모든 실패 분기를 놓치는 사소한 정상 경로 테스트 세 개만 생성합니다. 여러분은 엣지 케이스, 모의 객체(mock), 의미 있는 단언(assertion)을 포함해 Copilot으로 철저한 단위, 통합, 엔드투엔드 테스트를 생성하는 방법을 팀에 안내해야 합니다.
:::

## 알아야 할 핵심 내용

### Copilot으로 단위 및 통합 테스트 생성하기

GitHub Copilot은 테스트 피라미드의 세 계층 전반에 걸친 테스트 작성을 지원합니다.

- **단위 테스트(Unit tests)**: 메모리 내에서 격리된 함수나 클래스를 검증합니다. IDE Chat에서 `/tests` 슬래시 명령(또는 `#file`을 참조하는 구체적 자연어 프롬프트)을 사용하면 프로젝트의 테스트 러너(`pytest`, `unittest`, `jest`, `vitest`, `xUnit`, `go test`)에 맞는 테스트 스위트를 스캐폴딩할 수 있습니다.
- **외부 의존성 모의(Mocking) 처리**: 데이터베이스, 결제 게이트웨이, HTTP API를 호출하는 서비스의 경우 Copilot이 **모의 객체(mock objects)**와 스텁(stub)을 생성하므로 단위 테스트가 실제 DB에 연결하지 않고 오프라인에서 결정적으로 실행됩니다. `#file:path/to/example.test.ts`로 기존 테스트 파일을 제공하면 Copilot이 팀의 모의 라이브러리와 설정 훅을 그대로 따릅니다.
- **통합 및 엔드투엔드(E2E) 테스트**: Copilot Chat과 Agent mode는 다중 컴포넌트 통합 테스트(예: 테스트 컨테이너나 인메모리 라우터를 대상으로 API 라우트 테스트) 및 브라우저 E2E 테스트(예: API 응답을 모의 처리하고 로딩, 성공, 오류 상태에 대한 DOM 렌더링을 단언하는 Playwright 또는 Cypress 스크립트)를 스캐폴딩할 수 있습니다.

### 엣지 케이스 식별 및 엄격한 단언 작성

흔한 실수는 Copilot이 정상 경로만 확인하는 테스트를 생성하도록 내버려 두는 것입니다. 가치가 높은 테스트 프롬프트는 **성공 경로와 실패 경로를 모두** 명시적으로 요구하고 경계 범주를 열거합니다.

1. **경계 값**: 0(`0`), 음수(`-10`), 허용 최대 임계값(예: 정확히 `1000` 대 `1000.01`), 빈 문자열, 빈 배열.
2. **예외 및 오류 단언**: 단순히 오류가 발생했는지만 확인하지 말고, **정확한 예외 타입과 메시지**(또는 HTTP 상태 코드와 오류 페이로드)가 명세와 일치하는지 검증합니다.
3. **Null, 누락, 잘못된 형식의 입력**: 필수 필드 누락, 잘못된 타입, 중복 항목, 유효하지 않은 상태 전이.
4. **동시성 및 순서**: 중복 요청에 대한 멱등성, 정렬 시 동점 처리(tie-breaking), 부분 실패 후 정리 작업.

### Copilot을 활용한 테스트 주도 개발(TDD)

Copilot은 **테스트 주도 개발(TDD)**과 특히 잘 맞습니다. 구현을 작성하기 *전에* 예상 입력, 출력, 예외를 기술하는 단위 테스트를 먼저 작성(또는 생성 후 검증)하십시오. 테스트 단언을 검토해 확정한 뒤 Copilot에게 해당 테스트를 통과하도록 함수를 구현해 달라고 요청하고, 스위트를 실행해 모든 케이스가 통과하는지 확인합니다. 테스트가 실행 가능한 퓨샷 명세 역할을 하므로 구현이 엣지 케이스에 훨씬 더 정확하게 부합합니다.

| 테스트 목표 | 권장 Copilot 접근 방식 | 필요한 프롬프트 세부 정보 | 검증 확인 |
| --- | --- | --- | --- |
| 순수 로직 단위 테스트 | `/tests` 또는 `#file`을 포함한 Chat | 대상 프레임워크 + 성공, 실패 및 경계 사례 | 단언 검사, 코드 변이(mutation) 시 테스트 실패 확인 |
| DB / API 호출 격리 | `#file:existing.test.ts`를 포함한 Chat | 모의 라이브러리(`vitest`, `unittest.mock`) + 실패 모드 명시 | 모의 객체 초기화 여부 및 오류 분기 테스트 확인 |
| E2E 웹 UI 흐름 | Chat / Agent mode | 도구(Playwright), 로딩/성공/오류 UI 상태 지정 | 모의/스테이징 API 대상으로 헤드리스 브라우저 테스트 실행 |
| 테스트 주도 개발(TDD) | 테스트 먼저 생성 -> 두 번째로 구현 | 코드를 생성하기 전에 단언을 검토하고 고정 | 테스트가 먼저 실패(red)한 뒤 통과(green)하는지 확인 |

## 실무 작동 방식

Python `BankAccount` 클래스를 예로 들어 정상 동작, 경계 한도, 모의 감사 로깅을 포괄하는 완전한 테스트 스위트를 생성해 보겠습니다.

```python
# bank_account.py
class BankAccount:
    def __init__(self, initial_balance: float = 0):
        if initial_balance < 0:
            raise ValueError("Initial balance cannot be negative.")
        self.balance = initial_balance

    def deposit(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Deposit amount must be positive.")
        self.balance += amount

    def withdraw(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Withdrawal amount must be positive.")
        if amount > self.balance:
            raise ValueError("Cannot withdraw more than the current balance.")
        self.balance -= amount
```

단순히 `/tests`만 입력하는 대신 프레임워크, 엣지 케이스, 예외 단언을 명시하십시오.

```text
/tests Develop a pytest unit test suite for #file:bank_account.py.
Include:
1. Happy-path deposit and withdrawal updates to `balance`.
2. Boundary cases: `initial_balance=0`, withdrawing the exact full balance (`balance == 0` afterward), and `deposit(0)` / `withdraw(0)` raising `ValueError`.
3. Exception handling: negative initial balance, negative deposit, negative withdrawal, and overdraft withdrawal, asserting exact `ValueError` messages with `pytest.raises(..., match=...)`.
4. Parameterized tests for multiple invalid amounts using `@pytest.mark.parametrize`.
```

Copilot은 예외 클래스와 메시지 텍스트를 모두 단언하는 초점이 명확하고 검증 가능한 테스트를 생성합니다.

```python
import pytest
from bank_account import BankAccount


def test_withdraw_exact_balance_leaves_zero():
    account = BankAccount(100)
    account.withdraw(100)
    assert account.balance == 0


@pytest.mark.parametrize("bad_amount", [0, -0.01, -50])
def test_deposit_non_positive_raises(bad_amount):
    account = BankAccount(50)
    with pytest.raises(ValueError, match="Deposit amount must be positive."):
        account.deposit(bad_amount)


def test_overdraft_raises_value_error():
    account = BankAccount(25)
    with pytest.raises(ValueError, match="Cannot withdraw more than the current balance."):
        account.withdraw(25.01)
```

통합 및 E2E 커버리지(예: Playwright로 React 체크아웃 컴포넌트 테스트)에서는 모의 처리할 API 엔드포인트를 지정하고 화면에 표시되는 오류 상태를 단언합니다.

```text
Using Playwright and following #file:tests/e2e/cart.spec.ts, write an E2E test for `ProductDetails` covering:
1. Mocking `/api/product/1` with HTTP 200 and asserting name, description, and formatted price render.
2. Mocking `/api/product/99` with HTTP 404 and asserting the loading indicator disappears and the error banner renders.
```

터미널에서 `pytest`와 `npx playwright test`를 실행하거나(또는 승인 후 Agent mode가 실행하도록 하고) 커버리지 공백을 점검하십시오.

### 진단 예시: 통과한 테스트 파일을 의미 있는 근거로 만들기

생성된 테스트 모음은 문법적으로 유효해도 중요한 분기를 테스트하지 않을 수 있다. BankAccount 예제에서 양수 입금과 잔액보다 적은 출금 테스트는 0, 음수 금액, 잔액 전액 출금, 초과 인출의 동작을 입증하지 않는다. 구현을 검토하고 결과를 바꾸는 각 조건을 나열한다. 각 조건에 대해 동작이 반전되거나 제거될 경우 실패하는 어서션을 포함한 테스트를 만든다.

예상 결과는 Copilot이 생성한 코드와 독립적으로 유지한다. 수업에 나온 정확한 예외 메시지는 제공된 클래스에서 가져온다. 메시지 문구가 계약의 일부일 때만 정확한 텍스트를 확인하고, 그렇지 않으면 예외 유형을 확인하는 편이 덜 취약할 수 있다. 통합 테스트에서는 모의 처리 대상과 실제로 검증하는 애플리케이션 로직을 구분한다. 모의 데이터베이스 오류에서도 서비스 응답을 확인해야 하며, 통합 테스트에는 연결 오류를 찾을 수 있도록 실제 라우팅이나 직렬화 과정이 충분히 남아 있어야 한다.

TDD에서는 Copilot에 함수를 구현하도록 요청하기 전에 어서션을 검토한다. 결과가 None이 아니라고만 확인하는 테스트는 요구 사항을 거의 설명하지 못한다. 중요하다면 정확한 잔액, 상태 코드, 오류 범주를 명시한다. 새 테스트를 먼저 현재 구현에 실행하고 각 실패가 잘못 생성된 기대값이 아니라 실제 누락 동작을 가리키는지 살핀다. 테스트 결과는 코드와 어서션을 함께 평가하는 근거이므로 둘 다 검토해야 한다.

:::predict 근거: BankAccount 생성 테스트 세 개가 모두 통과했고 양수 입금과 출금만 다룬다. deposit(0), 잔액 전액 출금, 초과 인출에 대한 어서션은 없다. 통과 결과가 요청된 경계 사례의 커버리지를 입증하는가?
아니다. 정상 경로 어서션 세 개가 통과했다는 것만 보여 준다. 클래스 계약에서 도출한 어서션으로 명시된 경계 및 실패 사례를 추가하고 각 테스트가 경계 변경을 감지하는지 확인한다.
:::

:::warning 흔한 실수
- **프레임워크나 실패 시나리오를 명시하지 않고 `/tests` 실행하기**: 제약 없는 `/tests` 프롬프트는 다른 테스트 러너를 기본값으로 선택하거나 정상 입력만 테스트하는 경우가 많습니다.
- **느슨한 단언(`assert result is not None`)을 그대로 수락하기**: 느슨한 단언은 값이 틀려도 통과하므로 정확한 값, 상태 코드, 예외 메시지 단언을 요청해야 합니다.
- **버그가 있는 코드에 맞춰 테스트를 생성하고 통과 결과만 믿기**: Copilot이 버그가 있는 구현 코드에서 단언을 도출하면 테스트가 오히려 버그를 고착화하므로, 예상 출력은 요구사항을 기준으로 독립적으로 검증해야 합니다.
- **통합 테스트 내부를 과도하게 모의 처리하기**: 통합 테스트에서 모든 내부 계층을 모의 객체로 바꾸면 실제 직렬화, SQL, 라우팅 버그가 가려지므로 모의 처리는 외부 경계에만 사용하십시오.
- **Copilot에게 어떤 엣지 케이스가 *빠졌는지* 물어보는 단계를 잊기**: 테스트를 생성한 뒤 아직 테스트되지 않은 경계 조건이나 실패 경로가 무엇인지 묻는 후속 프롬프트를 실행하십시오.
:::

:::exam-lens 시험 핵심 포인트
- Copilot(`/tests`, Chat, Agent mode, 인라인 주석)을 사용해 **단위 테스트**, **모의 객체**, **통합 / E2E 테스트**(예: Playwright)를 생성하는 방법을 파악하십시오.
- 테스트 프레임워크, **성공 및 실패 경로**, **경계/엣지 케이스**(0, 음수, 정확한 최댓값, null), 엄격한 **예외/값 단언**을 지정하는 테스트 프롬프트를 작성할 수 있어야 합니다.
- **Copilot을 활용한 TDD** 작동 방식(구현 생성 전에 실행 가능한 컨텍스트로 단위 테스트를 먼저 작성하고 검토)을 설명하십시오.
- AI가 생성한 테스트 단언도 개발자가 비즈니스 요구사항에 비추어 반드시 검토해야 하는 이유를 이해하십시오.
:::

## 요약

- Copilot은 대상 프레임워크와 모범 파일을 제공하면 단위 테스트, 의존성 모의 객체, 통합/E2E 테스트를 빠르게 스캐폴딩합니다.
- 효과적인 테스트 프롬프트는 정상 경로 검사만이 아니라 경계 값, 오류 경로, 정확한 단언을 명시적으로 요구합니다.
- TDD 방식에 따라 구현 전에 단위 테스트를 작성하면 Copilot에 구체적인 퓨샷 기대치를 제공할 수 있습니다.
- 개발자는 생성된 단언을 직접 점검하고 테스트를 실행하여 실제 실패가 누락 없이 포착되는지 확인해야 합니다.
