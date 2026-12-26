---
id: ghc-l-5.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.2
lang: ja
title: unit tests と integration tests の生成、edge cases、assertions
summary: GitHub Copilot を使って unit、integration、end-to-end tests を scaffold し、見落とされがちな edge cases を見つけ、dependencies を mock して、正確な assertions を記述する方法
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

:::brief シナリオ
ある payments team が新しい `BankAccount` と checkout service をリリースしましたが、code coverage は 32% にとどまり、CI には zero amounts、overdraft の境界、mocked database failures、UI error rendering を対象にした tests がありません。開発者が詳細を指定せずに `/tests` を実行すると、Copilot は単純な happy-path tests を3つ生成し、すべての failure branch を見落としました。edge cases、mocks、意味のある assertions を含む、徹底した unit、integration、end-to-end tests を Copilot で生成する方法をチームに説明する必要があります。
:::

## 知っておくべきこと

### Copilot による unit tests と integration tests の生成

GitHub Copilot は、test pyramid の3つのレベルで testing をサポートします。

- **Unit tests**: 関数や class をメモリ上で分離して検証します。IDE Chat では、`/tests` slash command（または `#file` を参照する具体的な自然言語 prompt）を使うと、プロジェクトの test runner（`pytest`、`unittest`、`jest`、`vitest`、`xUnit`、`go test`）に合った test suite を scaffold できます。
- **外部 dependencies の mocking**: database、payment gateway、HTTP API を呼び出す service では、Copilot は **mock objects** と stubs を生成し、live database に接続せず、offline で決定論的に unit tests を実行できるようにします。既存の test file を `#file:path/to/example.test.ts` で指定すると、Copilot はチームの mocking library と setup hooks を使用します。
- **Integration tests と end-to-end (E2E) tests**: Copilot Chat と Agent mode は、複数 component にまたがる integration tests（test container や in-memory router に対する API route の testing など）や、browser E2E tests（API responses を mock し、loading、success、error states の DOM rendering を assert する Playwright や Cypress scripts など）を scaffold できます。

### edge cases の特定と厳密な assertions の記述

よくある間違いは、Copilot に happy path だけを確認する tests を生成させることです。価値の高い test prompts では、**success と failure の両方の paths** を明示的に要求し、edge のカテゴリを列挙します。

1. **Boundary values**: Zero (`0`)、negative numbers (`-10`)、許容される最大 threshold（たとえば `1000` と `1000.01` の厳密な境界）、empty strings、empty arrays。
2. **Exception と error の assertions**: error が raise されることだけでなく、**正確な exception type と message**（または HTTP status code と error payload）が specification と一致することも検証します。
3. **Null、missing、malformed inputs**: 必須 fields の欠落、誤った types、重複 entries、無効な state transitions。
4. **Concurrency と ordering**: duplicate requests に対する idempotency、sorting における tie-breaking、partial failure 後の cleanup。

### Copilot を使った test-driven development (TDD)

Copilot は **test-driven development** と特に相性がよく、実装を書く前に、期待する inputs、outputs、exceptions を記述した unit tests を作成（または生成して検証）します。assertions をレビューして確定したら、それらの tests を満たす function を実装するよう Copilot に依頼し、suite を実行してすべての case が pass することを確認します。tests が実行可能な few-shot specifications として機能するため、実装は edge cases にもはるかに正確に対応します。

| Test goal | Recommended Copilot approach | Prompt detail required | Verification check |
| --- | --- | --- | --- |
| 純粋な logic の unit tests | `/tests` または `#file` を使った Chat | 対象 framework と success、failure、boundary cases | assertions を確認し、mutation によって test が fail することを検証 |
| DB / API calls の分離 | `#file:existing.test.ts` を使った Chat | mocking library（`vitest`、`unittest.mock`）の名前と failure mode | mocks が reset され、error branches が test されていることを確認 |
| E2E web UI flow | Chat / Agent mode | tool（Playwright）と loading / success / error UI states を指定 | mocked / staging API に対して headless browser tests を実行 |
| Test-driven development | 最初に tests を生成 -> 次に実装 | code を生成する前に assertions をレビューして確定 | test が最初に red で fail し、その後 green で pass することを確認 |

## 実際の使用例

Python の `BankAccount` class を使って、通常の操作、境界値、mocked audit logging を含む完全な test suite を生成します。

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

`/tests` だけを入力するのではなく、framework、edge cases、exception assertions を指定します。

```text
/tests Develop a pytest unit test suite for #file:bank_account.py.
Include:
1. Happy-path deposit and withdrawal updates to `balance`.
2. Boundary cases: `initial_balance=0`, withdrawing the exact full balance (`balance == 0` afterward), and `deposit(0)` / `withdraw(0)` raising `ValueError`.
3. Exception handling: negative initial balance, negative deposit, negative withdrawal, and overdraft withdrawal, asserting exact `ValueError` messages with `pytest.raises(..., match=...)`.
4. Parameterized tests for multiple invalid amounts using `@pytest.mark.parametrize`.
```

Copilot は、exception class と message text の両方を assert する、焦点の絞られた検証可能な tests を生成します。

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

Integration と E2E の coverage（Playwright を使った React checkout component の testing など）では、mocked API endpoints を指定し、画面に表示される error states を assert します。

```text
Using Playwright and following #file:tests/e2e/cart.spec.ts, write an E2E test for `ProductDetails` covering:
1. Mocking `/api/product/1` with HTTP 200 and asserting name, description, and formatted price render.
2. Mocking `/api/product/99` with HTTP 404 and asserting the loading indicator disappears and the error banner renders.
```

terminal で `pytest` と `npx playwright test` を実行する（または Agent mode に許可した後で実行させる）と、coverage の不足を確認できます。

### 実例診断: 成功するテストファイルを証拠に変える

生成されたテストスイートは構文的に正しくても、重要な分岐をテストしていないことがあります。BankAccountの例では、正の入金と残高未満の引き出しのテストだけでは、ゼロ、負の金額、残高ちょうどの引き出し、当座貸越の動作を確認できません。実装を見直し、結果が変わる条件をそれぞれ列挙します。条件ごとに、動作が反転または削除された場合に失敗するアサーションを持つテストを特定します。

期待結果はCopilotが生成したコードから独立させます。このレッスンの例外メッセージは提示されたクラスに由来します。文面が契約の一部である場合に限り、メッセージまでアサートしてください。そうでなければ、例外の型だけを確認する方が壊れにくい場合があります。統合テストでは、モックする境界と実行するアプリケーションロジックを区別します。データベース障害をモックする場合でもサービス応答を検証し、統合テストでは配線ミスを検出できる程度の実際のルーティングやシリアライズを残します。

TDDでは、Copilotに関数実装を依頼する前にアサーションを確認します。結果が None ではないとしか述べないテストでは、指針がほとんど得られません。重要な場合は正確な残高、ステータスコード、エラーカテゴリを指定します。まず新しいテストを現在の実装で実行し、各失敗が実際に未実装の動作を指すのか、生成された期待値の誤りなのかを確認します。テスト出力はコードとアサーションの両方に関する証拠なので、どちらもレビューが必要です。

:::predict 証拠: 生成されたBankAccountテストスイートには成功するテストが三つありますが、すべて正の入金と引き出しです。deposit(0)、残高全額の引き出し、当座貸越のアサーションはありません。テスト成功は要求された境界カバレッジを示していますか。
いいえ。正常系のアサーションが成功したことだけを示します。提示されたクラス契約に基づいて、境界ケースと失敗ケースを追加し、各テストが境界変更を検出できるか確認します。
:::

:::warning よくある落とし穴
- **framework や failure scenarios を指定せずに `/tests` を実行する**: 制約のない `/tests` prompts では、別の test runner が選ばれたり、有効な inputs だけが test されたりすることがよくあります。
- **弱い assertions（`assert result is not None`）を受け入れる**: 弱い assertions は値が間違っていても pass することがあります。正確な値、status code、exception message を assert するよう prompt で指定してください。
- **buggy code に対して tests を生成し、green runs を信頼する**: Copilot が buggy implementation の行から assertions を導き出すと、tests が bug を固定化します。期待する outputs が requirements に基づいているか、独立して確認してください。
- **integration tests の内部を過剰に mock する**: integration test ですべての内部 layer を mock すると、実際の serialization、SQL、routing の bugs が見えなくなります。mocks は外部との境界に限定してください。
- **Copilot に未対応の edge cases を尋ね忘れる**: tests を生成した後、どの boundary conditions や failure paths が未検証のままかを尋ねる follow-up prompt を実行してください。
:::

:::exam-lens 試験での重要ポイント
- Copilot（`/tests`、Chat、Agent mode、inline comments）を使って **unit tests**、**mock objects**、**integration / E2E tests**（Playwright など）を生成する。
- test prompts では test framework、**success と failure の paths**、**boundary / edge cases**（zero、negative、exact max、null）、厳密な **exception / value assertions** を指定する。
- **Copilot を使った TDD** の進め方を説明する。実装を生成する前に unit tests を書いてレビューし、実行可能な context として使う。
- AI が生成した test assertions も、business requirements に照らして開発者がレビューする必要がある理由を特定する。
:::

## まとめ

- 対象 framework と手本となる file を指定すると、Copilot は unit tests、dependency mocks、integration / E2E tests をすばやく scaffold できます。
- 優れた testing prompts は happy-path checks だけでなく、boundary values、error paths、正確な assertions を明示的に要求します。
- 実装前に unit tests を書くことで、TDD のもとで Copilot に具体的な few-shot expectations を与えられます。
- failures を確実に検出できているか確認するため、開発者は生成された assertions を調べ、tests を実行する必要があります。
