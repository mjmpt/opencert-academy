---
id: ghc-l-5.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.2
lang: pt-br
title: Gerando testes unitários e de integração, casos extremos e assertions
summary: Use o GitHub Copilot para estruturar testes unitários, de integração e end-to-end, revelar casos extremos ocultos, simular dependências
  e escrever assertions precisas.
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

:::brief Cenário
Uma equipe de pagamentos lança um novo serviço de checkout e `BankAccount`, mas a cobertura de código está em 32% e o CI não tem testes para valores zero, limites de saque a descoberto, falhas simuladas de banco de dados e renderização de erros na UI. Quando um desenvolvedor executa `/tests` sem fornecer detalhes, o Copilot gera três testes triviais de happy path que não cobrem nenhum dos caminhos de falha. Você precisa orientar a equipe a gerar testes unitários, de integração e end-to-end completos com o Copilot, incluindo casos extremos, mocks e assertions significativas.
:::

## O que você precisa saber

### Gerando testes unitários e de integração com o Copilot

O GitHub Copilot oferece suporte a testes em três níveis da pirâmide de testes:

- **Unit tests**: Validam funções ou classes isoladas em memória. No IDE Chat, o comando `/tests` (ou prompts em linguagem natural direcionados que façam referência a `#file`) estrutura suítes de testes de acordo com o test runner do seu projeto (`pytest`, `unittest`, `jest`, `vitest`, `xUnit`, `go test`).
- **Simulando dependências externas**: Para serviços que chamam bancos de dados, gateways de pagamento ou APIs HTTP, o Copilot gera **mock objects** e stubs para que os unit tests sejam executados de forma determinística e offline, sem acessar bancos de dados ativos. Fornecer um arquivo de teste existente com `#file:path/to/example.test.ts` garante que o Copilot use a biblioteca de mocking e os hooks de configuração da sua equipe.
- **Testes de integração e end-to-end (E2E)**: O Copilot Chat e o Agent mode podem estruturar testes de integração com vários componentes (por exemplo, testar uma rota de API usando um container de teste ou um router em memória) e testes E2E no navegador (como scripts de Playwright ou Cypress que simulam respostas da API e verificam a renderização do DOM nos estados de carregamento, sucesso e erro).

### Identificando casos extremos e escrevendo assertions rigorosas

Um erro comum é permitir que o Copilot gere testes que confirmam apenas o happy path. Prompts de teste de alto valor exigem explicitamente **caminhos de sucesso e de falha** e enumeram categorias de casos extremos:

1. **Valores limite**: Zero (`0`), números negativos (`-10`), limites máximos permitidos (por exemplo, exatamente `1000` versus `1000.01`), strings vazias e arrays vazios.
2. **Assertions de exceções e erros**: Verifique não apenas se um erro é lançado, mas também se o **tipo e a mensagem exatos da exceção** (ou o status HTTP e o payload de erro) correspondem à especificação.
3. **Entradas nulas, ausentes e malformadas**: Campos obrigatórios ausentes, tipos incorretos, entradas duplicadas e transições de estado inválidas.
4. **Concorrência e ordenação**: Idempotência em solicitações duplicadas, desempate em ordenações e limpeza após falhas parciais.

### Desenvolvimento orientado a testes (TDD) com o Copilot

O Copilot funciona especialmente bem com **desenvolvimento orientado a testes**: escreva (ou gere e verifique) unit tests que descrevam as entradas, saídas e exceções esperadas *antes* de escrever a implementação. Depois de revisar e definir as assertions dos testes, peça ao Copilot para implementar a função de modo que passe nesses testes e, em seguida, execute a suíte para comprovar que todos os casos passam. Como os testes atuam como especificações executáveis few-shot, a implementação corresponde aos casos extremos com muito mais precisão.

| Objetivo do teste | Abordagem recomendada com o Copilot | Detalhes necessários no prompt | Verificação |
| --- | --- | --- | --- |
| Unit tests para lógica pura | `/tests` ou Chat com `#file` | Framework alvo + casos de sucesso, falha e limite | Inspecione as assertions; verifique se uma mutação faz um teste falhar |
| Isolar chamadas de DB / API | Chat com `#file:existing.test.ts` | Nome da biblioteca de mocking (`vitest`, `unittest.mock`) + modo de falha | Confirme que os mocks são redefinidos e que os caminhos de erro são testados |
| Fluxo de UI web E2E | Chat / Agent mode | Especifique a ferramenta (Playwright) e os estados de UI de carregamento, sucesso e erro | Execute os testes em um navegador headless contra uma API simulada ou de staging |
| Desenvolvimento orientado a testes | Gerar os testes primeiro -> implementar depois | Revise e defina as assertions antes de gerar o código | Observe o teste falhar primeiro em vermelho e depois passar em verde |

## Como funciona na prática

Considere uma classe Python `BankAccount` e gere uma suíte de testes completa que cubra operações normais, limites e logging de auditoria simulado.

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

Em vez de digitar apenas `/tests`, especifique o framework, os casos extremos e as assertions de exceções:

```text
/tests Develop a pytest unit test suite for #file:bank_account.py.
Include:
1. Happy-path deposit and withdrawal updates to `balance`.
2. Boundary cases: `initial_balance=0`, withdrawing the exact full balance (`balance == 0` afterward), and `deposit(0)` / `withdraw(0)` raising `ValueError`.
3. Exception handling: negative initial balance, negative deposit, negative withdrawal, and overdraft withdrawal, asserting exact `ValueError` messages with `pytest.raises(..., match=...)`.
4. Parameterized tests for multiple invalid amounts using `@pytest.mark.parametrize`.
```

O Copilot gera testes direcionados e verificáveis que verificam tanto a classe da exceção quanto o texto da mensagem:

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

Para cobertura de integração e E2E (como testar um componente React de checkout com Playwright), especifique endpoints de API simulados e verifique os estados de erro visíveis:

```text
Using Playwright and following #file:tests/e2e/cart.spec.ts, write an E2E test for `ProductDetails` covering:
1. Mocking `/api/product/1` with HTTP 200 and asserting name, description, and formatted price render.
2. Mocking `/api/product/99` with HTTP 404 and asserting the loading indicator disappears and the error banner renders.
```

Execute `pytest` e `npx playwright test` no terminal (ou permita que o Agent mode os execute após sua aprovação) e inspecione as lacunas de cobertura.

### Diagnóstico guiado: transformar uma suíte de testes verde em evidência

Uma suíte de testes gerada pode ser sintaticamente válida e ainda deixar ramificações importantes sem teste. No exemplo BankAccount, testes de depósitos positivos e saques abaixo do saldo não estabelecem o comportamento para zero, um valor negativo, o saque do saldo exato ou um saque a descoberto. Revise a implementação e liste cada condição que altera o resultado. Para cada condição, identifique um teste com uma asserção que falharia se o comportamento fosse invertido ou removido.

Mantenha os resultados esperados independentes do código gerado pelo Copilot. As mensagens de exceção exatas mostradas na lição vêm da classe fornecida. Verifique essas mensagens apenas quando o texto fizer parte do contrato esperado; caso contrário, verificar o tipo da exceção pode ser menos frágil. Nos testes de integração, diferencie o limite simulado da lógica da aplicação exercitada. Uma falha simulada do banco de dados ainda deve verificar a resposta do serviço, enquanto um teste de integração precisa manter roteamento ou serialização reais suficientes para detectar problemas de conexão.

Em TDD, revise as asserções antes de pedir ao Copilot que implemente a função. Um teste que apenas diz que um resultado não é None fornece pouca orientação. Especifique os saldos, códigos de status ou categorias de erro exatos quando forem importantes. Execute os novos testes primeiro contra a implementação atual; em seguida, verifique se cada falha aponta para um comportamento realmente ausente, e não para uma expectativa gerada incorretamente. O resultado do teste é uma evidência sobre o código e as asserções em conjunto, então ambos precisam ser revisados.

:::predict Evidência: a suíte gerada para BankAccount tem três testes aprovados, todos para depósitos e saques positivos; não há asserções para deposit(0), sacar o saldo inteiro ou saque a descoberto. O resultado verde comprova a cobertura dos casos de limite solicitados?
Não. Ele só comprova que as asserções do caminho feliz passaram. Adicione os casos de limite e de falha indicados, com asserções derivadas do contrato da classe, e verifique se cada teste detectaria uma alteração no limite.
:::

:::warning Armadilhas comuns
- **Executar `/tests` sem informar o framework ou os cenários de falha**: Prompts `/tests` sem restrições muitas vezes usam outro test runner por padrão ou testam apenas entradas válidas.
- **Aceitar assertions fracas (`assert result is not None`)**: Assertions fracas passam mesmo quando os valores estão incorretos; peça assertions exatas para valores, status codes e mensagens de exceção.
- **Gerar testes com base em código com bugs e confiar em execuções verdes**: Se o Copilot derivar as assertions das linhas de uma implementação com bugs, os testes consolidam o bug; verifique as saídas esperadas de forma independente, com base nos requisitos.
- **Usar mocks em excesso nos testes de integração**: Simular todas as camadas internas em um teste de integração oculta bugs reais de serialização, SQL ou roteamento; reserve mocks para as fronteiras externas.
- **Esquecer de perguntar ao Copilot quais casos extremos estão faltando**: Depois de gerar os testes, faça um prompt de acompanhamento perguntando quais condições limite ou caminhos de falha ainda não foram testados.
:::

:::exam-lens Foco do exame
- Use o Copilot (`/tests`, Chat, Agent mode, comentários inline) para gerar **unit tests**, **mock objects** e testes de integração / E2E (como Playwright).
- Elabore prompts de teste que especifiquem o test framework, **caminhos de sucesso e falha**, **casos limite e extremos** (zero, negativos, máximo exato, null) e **assertions rigorosas para exceções e valores**.
- Explique como funciona o **TDD com o Copilot** (escrever e revisar os unit tests primeiro como contexto executável antes de gerar a implementação).
- Identifique por que os desenvolvedores ainda precisam revisar as assertions geradas por IA à luz dos requisitos de negócio.
:::

## Resumo

- O Copilot estrutura rapidamente unit tests, mocks de dependências e testes de integração/E2E quando recebe o framework alvo e um arquivo de exemplo.
- Prompts de teste sólidos pedem explicitamente valores limite, caminhos de erro e assertions exatas, em vez de verificar apenas o happy path.
- Escrever unit tests antes da implementação fornece ao Copilot expectativas concretas few-shot durante o TDD.
- Os desenvolvedores precisam inspecionar as assertions geradas e executar os testes para garantir que as falhas sejam realmente detectadas.
