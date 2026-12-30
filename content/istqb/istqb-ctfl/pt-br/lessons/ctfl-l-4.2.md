---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: pt-br
title: "Particionamento de equivalência e análise de valor limite (2 valores e 3 valores)"
summary: "Particione entradas e saídas em classes de equivalência disjuntas, calcule cobertura EP e cobertura de cada escolha (Each Choice) e derive testes de análise de valor limite de 2 valores e 3 valores com cálculos resolvidos de cobertura."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral do Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Termo de glossário: teste caixa-preta (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://docs.python.org/3/library/unittest.html
    title: "Framework de testes unitários unittest (Documentação Python)"
    checked: '2026-12-30'
    expect:
      - test case
      - test suite
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Um defeito de deslocamento por um em um cupom de pedido mínimo
Um serviço de checkout de varejo concede 10% de desconto de fidelidade para totais inteiros de pedido de `$10` a `$50`, inclusive. Pedidos abaixo de `$10` não recebem desconto, e pedidos acima de `$50` se qualificam para uma faixa diferente. Um desenvolvedor escreve acidentalmente `if total < 50:` em vez de `if total <= 50:`. Um teste rápido de fumaça com `$25` passa, mas todo cliente que pede exatamente `$50` recebe a faixa errada. O particionamento de equivalência agrupa intervalos sistematicamente, e a análise de valor limite aponta diretamente para as bordas onde defeitos de deslocamento por um se escondem.
:::

## Fundamentos do particionamento de equivalência (FL-4.2.1)

O **particionamento de equivalência (EP)** divide os dados em subconjuntos chamados **partições de equivalência** com base na expectativa de que o objeto de teste trate cada membro de uma partição da mesma maneira. Se testar um valor representativo expõe um defeito, qualquer outro valor da mesma partição deve expor o mesmo defeito. Testar um valor por partição oferece, portanto, ampla cobertura com duplicação mínima.

As partições podem descrever quase qualquer elemento de dados: entradas de usuário, saídas, parâmetros de configuração, estados internos, intervalos relacionados ao tempo ou campos de API. Elas podem ser:

- **Contínuas ou discretas** (faixas de temperatura versus quantidades inteiras)
- **Ordenadas ou não ordenadas** (idades numéricas versus códigos de método de pagamento como `CARD`, `BANK`, `CASH`)
- **Finitas ou infinitas** (códigos de status HTTP válidos versus todos os inteiros acima de `100`)

Duas regras matemáticas regem um particionamento válido: as partições devem ser **não vazias** e **nunca podem se sobrepor**. Cada valor do domínio pertence a exatamente uma partição.

### Partições válidas versus inválidas

- **Partições válidas** contêm valores que a especificação espera que o software aceite e processe normalmente.
- **Partições inválidas** contêm valores que devem ser rejeitados, ignorados ou tratados por caminhos de erro (ou valores sem processamento definido na especificação). As equipes devem acordar explicitamente como definem o que é válido e inválido para cada funcionalidade, porque uma organização pode tratar zero como inválido para um campo de quantidade enquanto outra o trata como uma ação válida para limpar o carrinho.

### Exemplo resolvido de EP: quantidade inteira de pedido (1 a 100)

Suponha que uma API de armazém aceite um inteiro `quantity` entre `1` e `100`, inclusive. Pedidos de `1` a `10` pagam frete padrão, pedidos de `11` a `100` recebem frete em lote, e valores fora de `1..100` são rejeitados.

| ID da partição | Intervalo / valores | Validade | Comportamento esperado | Valor representativo de exemplo |
|---|---|---|---|---|
| **P1** | `< 1` (ex.: `0`, `-5`) | Inválida | Retornar `400 Bad Request` | `0` |
| **P2** | `1` a `10` | Válida | Aceitar com frete padrão | `5` |
| **P3** | `11` a `100` | Válida | Aceitar com frete em lote | `42` |
| **P4** | `> 100` (ex.: `101`, `500`) | Inválida | Retornar `400 Bad Request` | `150` |

Observe que você deve manter as **partições inválidas separadas** em vez de juntar `< 1` e `> 100` em uma única classe inválida genérica. Testar apenas `0` nunca confirmaria que a verificação de rejeição superior sequer existe.

### Medindo a cobertura EP e a cobertura de cada escolha (Each Choice)

Em EP, cada partição identificada (tanto válida quanto inválida) é um **item de cobertura**:

```text
Cobertura EP (%) = (Número de partições exercitadas / Número total de partições identificadas) * 100
```

Se uma suíte de testes exercitar `5` e `42` da tabela acima (cobrindo P2 e P3, ignorando P1 e P4), a cobertura EP será `2 / 4 * 100 = 50%`. Atingir **100% de cobertura EP** exige exercitar cada partição válida e cada partição inválida pelo menos uma vez.

Quando uma funcionalidade possui **múltiplos parâmetros independentes** (por exemplo, `quantity` com 4 partições e `region` com 3 partições), o critério combinado mais simples é a **cobertura de cada escolha (*Each Choice*)**. Esse critério exige que cada partição de cada conjunto de parâmetros apareça em pelo menos um caso de teste. Usando o exemplo acima, **4 casos de teste** bastam para atingir 100% de cobertura *Each Choice* (repetindo um valor de região no quarto caso) em vez de todos os `4 * 3 = 12` pares. A cobertura *Each Choice* **não** verifica combinações de parâmetros; use tabelas de decisão ou abordagens *pairwise* quando as interações representarem risco.

:::predict Um formulário de reserva de passagens aceita contagem de passageiros de 1 a 6, inclusive (inteiros), e classe do assento `Economy`, `Business` ou `First`. Qual é o número **mínimo** de casos de teste para atingir 100% de cobertura Each Choice cobrindo contagens válidas e inválidas de passageiros?
A contagem de passageiros possui **3 partições**: inválida baixa (`< 1`), válida (`1..6`) e inválida alta (`> 6`). A classe do assento possui **3 partições válidas** (mais 1 partição inválida se códigos inválidos forem possíveis). Ignorando uma classe de assento inválida, **3 casos de teste** cobrem em paralelo todas as 3 partições de passageiros e todas as 3 classes de assento, por exemplo: `(0, Economy)`, `(3, Business)` e `(8, First)`. Na prática, evite combinar duas entradas inválidas no mesmo caso de teste caso a primeira verificação mascare a segunda.
:::

## Análise de valor limite (FL-4.2.2)

A **análise de valor limite (BVA)** concentra os dados de teste nas bordas das partições de equivalência porque desenvolvedores frequentemente trocam operadores relacionais (`<` por `<=`, `>` por `>=`), cometem erros de indexação deslocados por um ou omitem completamente verificações de limite.

A BVA aplica-se **somente a partições ordenadas** (nas quais os elementos têm uma sequência significativa, de modo que, se dois valores pertencem a uma partição, todo valor entre eles também pertence a essa partição). É possível aplicar BVA a totais numéricos, idades, tamanhos de string e datas de calendário, mas **não** a conjuntos não ordenados como códigos de país ou cores.

### BVA de 2 valores versus BVA de 3 valores

O CTFL v4.0 define duas variantes de BVA que diferem quanto a quais itens de cobertura pertencem a cada limite:

| Aspecto | BVA de 2 valores | BVA de 3 valores |
|---|---|---|
| **Itens de cobertura por limite** | **2 itens**: o próprio valor limite e seu **vizinho mais próximo** na partição adjacente | **3 itens**: o valor limite mais **ambos** os vizinhos imediatos (um interno e um externo) |
| **Inclui itens não limite?** | Não (cada item está exatamente na borda de uma partição) | Sim (inclui um vizinho interno ao lado de cada limite) |
| **Rigor** | Padrão; menor quantidade de testes | Maior; captura mutações relacionais que a BVA de 2 valores deixa escapar |
| **Fórmula de cobertura** | `(Itens de 2 valores exercitados / Total de itens de 2 valores) * 100` | `(Itens de 3 valores exercitados / Total de itens de 3 valores) * 100` |

### Cálculo resolvido: intervalo inteiro `[10, 50]`

Considere um limite inteiro de código promocional em que valores `< 10` são inválidos/inelegíveis, de `10` a `50` inclusive são elegíveis, e `> 50` caem fora da faixa promocional. O limite mínimo da partição válida é `10` e o limite máximo é `50`.

Vamos enumerar cuidadosamente cada item de cobertura:

| Ponto de limite | Itens de cobertura BVA de 2 valores | Itens de cobertura BVA de 3 valores |
|---|---|---|
| Borda inferior (`10`, inválido adjacente `9`) | `9`, `10` | `9`, `10`, `11` |
| Borda superior (`50`, inválido adjacente `51`) | `50`, `51` | `49`, `50`, `51` |
| **Total de itens de cobertura únicos** | **4 itens**: `{9, 10, 50, 51}` | **6 itens**: `{9, 10, 11, 49, 50, 51}` |

Agora calcule pontuações de cobertura de exemplo:

- Suponha que uma suíte execute `{10, 25, 50}`.
  - Em **BVA de 2 valores**: os itens exercitados são `{10, 50}` (`25` não é um item de limite). Cobertura = `2 / 4 * 100 = 50%`.
  - Em **BVA de 3 valores**: os itens exercitados são `{10, 50}` (`25` não é limite nem vizinho). Cobertura = `2 / 6 * 100 = 33.3%`.
- Suponha que uma suíte execute `{9, 10, 50, 51}`.
  - Em **BVA de 2 valores**: `4 / 4 * 100 = 100%`.
  - Em **BVA de 3 valores**: `4 / 6 * 100 = 66.7%` (faltam `11` e `49`).

### Por que a BVA de 3 valores captura defeitos que a BVA de 2 valores deixa passar

Suponha que a especificação determine: *"Conceda o cupom quando `amount <= 10`."*

Agora suponha que um desenvolvedor codifique acidentalmente: `if amount == 10:` em vez de `if amount <= 10:`.

- A **BVA de 2 valores** escolhe `10` (limite de `<= 10`) e `11` (vizinho mais próximo em `> 10`).
  - Entrada `10`: esperado conceder, obtido conceder (PASS).
  - Entrada `11`: esperado rejeitar, obtido rejeitar (PASS).
  - O defeito **escapa** completamente.
- A **BVA de 3 valores** escolhe `9`, `10` e `11`.
  - Entrada `9`: esperado conceder, obtido **rejeitar** (FAIL: defeito capturado imediatamente).

Guarde bem esse cenário exato: sempre que o operador incorreto transforma um teste de intervalo em um teste de igualdade (ou desloca em duas unidades), a BVA de 2 valores pode passar sem acusar erro, enquanto a BVA de 3 valores captura o defeito no vizinho interno.

:::warning Observe a precisão dos dados ao calcular vizinhos
O "vizinho mais próximo" depende do **incremento do tipo de dado**. Para dólares inteiros, o vizinho abaixo de `10` é `9`. Para moeda arredondada com duas casas decimais, o vizinho mais próximo abaixo de `10.00` é `9.99`, e não `9.00`. Sempre verifique o tipo de dado e a precisão na especificação antes de selecionar valores limite.
:::

## Laboratório interativo em Python: gere conjuntos de BVA de 2 e 3 valores

Corrija `bva_2(low, high)` e `bva_3(low, high)` abaixo para que retornem exatamente as listas de itens de cobertura de limite de 2 valores e de 3 valores para a partição inteira fechada `[10, 50]`. Clique em **Run & Check** para testar seu código no navegador.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Gerar itens de cobertura BVA de 2 valores e 3 valores",
  "prompt": "Corrija bva_2 e bva_3 para que retornem os itens ordenados de 2 valores [9, 10, 50, 51] e de 3 valores [9, 10, 11, 49, 50, 51] para o intervalo inteiro fechado [10, 50].",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "hint": "bva_2 retorna [low-1, low, high, high+1]. bva_3 adiciona os vizinhos internos low+1 e high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua ambos os comentários TODO e retorne as listas completas de valores limite."
    }
  ],
  "tests": [
    {
      "name": "Imprime as listas exatas de BVA de 2 e 3 valores",
      "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]",
      "okMsg": "Os conjuntos de BVA de 2 valores (4 itens) e 3 valores (6 itens) correspondem a [10, 50].",
      "failMsg": "Saída esperada:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"
    },
    {
      "name": "Calcula os vizinhos internos dinamicamente",
      "mustMatch": "low\\s*\\+\\s*1",
      "failMsg": "Use low+1 e high-1 dentro de bva_3 em vez de fixar números no código."
    },
    {
      "name": "Sem lista de saída fixa no código",
      "mustNotMatch": "\\[9,\\s*10,\\s*11",
      "failMsg": "Derive as listas a partir dos parâmetros low e high em vez de fixar literais."
    }
  ]
}
```

## Evite contar duas vezes limites compartilhados

Quando duas partições inteiras **válidas** se tocam diretamente (por exemplo, `P1 = 1..10` e `P2 = 11..20`), seus valores limite se sobrepõem na BVA de 3 valores:

- O limite máximo de `P1` (`10`) gera `{9, 10, 11}` na BVA de 3 valores.
- O limite mínimo de `P2` (`11`) gera `{10, 11, 12}` na BVA de 3 valores.
- O conjunto **único** de itens de cobertura na junção é `{9, 10, 11, 12}` (4 valores únicos, não 6).

Sempre remova duplicatas de valores limite antes de calcular o denominador de um percentual de cobertura BVA, pois cada valor no espaço de entrada conta uma única vez como item de cobertura distinto.

:::exam-lens Verificações rápidas de matemática para CTFL v4.0 FL-4.2.1 e FL-4.2.2
- Conte **cada** partição válida E inválida nas questões de cobertura EP e verifique se os valores listados no enunciado caem dentro da mesma partição (duplicatas contam apenas uma vez na cobertura).
- Confira **ordenado versus não ordenado**: se um enunciado oferecer cores, nomes de SO ou métodos de pagamento, a BVA **não** se aplica.
- Para **BVA de 2 valores** vs **BVA de 3 valores**, verifique se o enunciado pede explicitamente "2 valores", "3 valores" ou descreve um defeito `if x == 10` que exige o vizinho interno (`9`).
- Sempre confira a **precisão** (`1` para inteiros, `0.01` para centavos, `0.1` para décimos) antes de calcular valores adjacentes.
:::
