---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: pt-br
title: "Teste de caixa-branca: cobertura de instruções, cobertura de ramos e valor prático"
summary: "Explique o teste de instruções e o teste de ramos usando grafos de fluxo de controle, demonstre por que 100% de cobertura de ramos garante 100% de cobertura de instruções (e não o contrário), avalie os pontos fortes e os pontos cegos do teste de caixa-branca e pratique como atingir cobertura total de ramos em Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Documentação de cobertura de ramos (coverage.py)"
    checked: '2026-12-30'
    expect:
      - branch coverage
      - statement
      - exit
  - url: https://coverage.readthedocs.io/en/latest/
    title: "Documentação geral do coverage.py"
    checked: '2026-12-30'
    expect:
      - code coverage
      - branch coverage
      - coverage.py
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "Termo de glossário: teste de caixa-branca (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Um painel de cobrança exibindo 100% das linhas em verde logo antes de uma falha fiscal
Uma equipe de engenharia SaaS exige 100% de cobertura de linhas na CI antes de fazer merge de pull requests. Um desenvolvedor escreve uma função auxiliar que inicializa `tax_rate = 0`, verifica `if is_taxable:` para buscar a alíquota estadual (sem ramo `else`) e divide por `net_amount`. Um único teste unitário passa `is_taxable = True` e `net_amount = 100`, deixando todas as linhas executáveis verdes com 100% de cobertura de instruções. Quando uma organização sem fins lucrativos isenta de impostos envia um pedido, o ramo implícito `False` não exercitado deixa passar um defeito de arredondamento não tratado diretamente para produção.
:::

## Teste de instruções e cobertura de instruções (FL-4.3.1)

As técnicas de teste de caixa-branca (também chamadas de técnicas baseadas na estrutura) analisam a **estrutura interna** do código em vez de depender apenas de especificações externas. No CTFL v4.0, duas técnicas baseadas em código sustentam o conhecimento de nível básico: o **teste de instruções** e o **teste de ramos**. (Domínios críticos de segurança e especializados adicionam critérios mais rigorosos, como MC/DC ou cobertura de redes neurais, que ficam fora do escopo do nível Foundation.)

No **teste de instruções**, os **itens de cobertura** são as **instruções executáveis** dentro do objeto de teste (declarações, comentários e linhas em branco não são instruções executáveis). A cobertura mede quantas dessas instruções foram executadas pelo menos uma vez durante os testes:

```text
Cobertura de instruções (%) = (Instruções executáveis exercitadas / Total de instruções executáveis) * 100
```

Quando uma suíte atinge **100% de cobertura de instruções**, cada instrução executável rodou pelo menos uma vez. Se uma linha contiver um erro incondicional de sintaxe ou lógica que sempre lança exceção ao ser alcançada, executá-la expõe o defeito.

### O que 100% de cobertura de instruções ainda deixa passar

Atingir 100% de cobertura de instruções é útil, mas nunca garante um código livre de defeitos por dois motivos críticos:

1. **Defeitos dependentes de dados**: uma linha como `ratio = total / count` é executada sem problemas durante um teste com `count = 4`, alcançando 100% de cobertura de instruções enquanto esconde uma falha de divisão por zero quando `count = 0`.
2. **Resultados de decisão não testados**: sempre que uma instrução `if` não possui um bloco `else`, um único teste que torne a condição `True` executa todas as linhas da função sem **nunca testar o que acontece quando a condição é `False`**.

:::predict Considere uma função de três linhas: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Se um teste chamar a função com `amount = 20`, qual será a cobertura de instruções?
**100% de cobertura de instruções.** Todas as linhas executáveis rodam quando `amount = 20`. Ainda assim, o caminho implícito `False` (quando `amount >= 50`) nunca foi exercitado, deixando metade da lógica condicional completamente sem teste.
:::

## Teste de ramos e cobertura de ramos (FL-4.3.2)

Para modelar os resultados de decisão com rigor, testadores de caixa-branca representam o código como um **grafo de fluxo de controle (CFG)**, em que os nós representam blocos básicos de instruções e as arestas direcionadas representam possíveis transferências de controle.

Um **ramo** é uma **transferência de controle entre dois nós** no grafo de fluxo de controle. Os ramos assumem duas formas:

- **Ramos incondicionais**: fluxo linear de um bloco para o próximo, sem nenhuma decisão envolvida.
- **Ramos condicionais**: transferências governadas pelo resultado de uma decisão, como:
  - resultados `True` e `False` de uma decisão `if ... then` ou `if ... else`
  - opções `case` individuais (e padrão) de um bloco `switch`/`match`
  - decisões para **entrar ou continuar** em um laço em vez de **sair** dele

No **teste de ramos**, os **itens de cobertura** são os **ramos** no grafo de fluxo de controle:

```text
Cobertura de ramos (%) = (Ramos exercitados / Total de ramos) * 100
```

Quando uma suíte atinge **100% de cobertura de ramos**, todas as transferências de controle incondicionais e condicionais foram executadas pelo menos uma vez.

### Por que 100% de cobertura de ramos implica 100% de cobertura de instruções

Questões de exame costumam testar a **relação de subsunção** matemática entre essas duas métricas:

> **100% de cobertura de ramos garante 100% de cobertura de instruções, mas 100% de cobertura de instruções NÃO garante 100% de cobertura de ramos.**

O motivo decorre diretamente da estrutura do fluxo de controle. Cada instrução executável alcançável fica dentro de um nó do CFG acessado por pelo menos um ramo. Se os seus testes percorrem **todos os ramos**, eles inevitavelmente entram em **todos os nós** e, portanto, executam **todas as instruções alcançáveis**. O inverso falha sempre que uma condicional omite o corpo do `else` (um ramo vazio não contém instruções extras para disparar, de modo que a cobertura de instruções atinge 100% enquanto a cobertura de ramos estaciona em 50%).

### Exemplo prático comparando cobertura de instruções e de ramos

Observe esta pequena função de desconto com duas instruções `if` independentes (sem blocos `else`):

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Conte os resultados de decisão condicionais:
- Decisão **D1** (`amount >= 100`): ramo `D1_T` (para S3) e ramo `D1_F` (pulando S3 diretamente para S4).
- Decisão **D2** (`is_member`): ramo `D2_T` (para S5) e ramo `D2_F` (pulando S5 diretamente para S6).
- Total de ramos condicionais: **4** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Entradas do caso de teste | Instruções exercitadas (de 6) | Cobertura de instruções | Ramos exercitados (de 4) | Cobertura de ramos |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66,7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 combinados** | S1 até S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

Veja como a matriz comprova claramente as duas regras:
- **1 caso de teste** (`TC1`) basta para **100% de cobertura de instruções**.
- **2 casos de teste** (`TC1` + `TC2`) são o **mínimo** necessário para **100% de cobertura de ramos**.
- Mesmo com 100% de cobertura de ramos, **combinações de caminhos** específicas (como `(120, False)` e `(80, True)`) ainda ficam sem execução. É por isso que o teste de ramos não consegue capturar todos os defeitos que exigem uma sequência específica de múltiplos ramos.

### Resumo: cobertura de instruções versus cobertura de ramos

| Dimensão | Cobertura de instruções | Cobertura de ramos |
|---|---|---|
| **Item de cobertura** | Instruções executáveis | Transferências de fluxo de controle (condicionais + incondicionais) |
| **Testa `else` implícito vazio?** | Não | Sim |
| **Subsume a outra?** | Não (mais fraca) | Sim (100% de ramos implica 100% de instruções) |
| **Detecta falhas dependentes de dados (ex.: `/ 0`)?** | Não garantido | Não garantido |
| **Garante todas as combinações de caminhos?** | Não | Não |
| **Ferramentas comuns** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Laboratório interativo em Python: atinja 100% de cobertura de ramos

O script abaixo rastreia se ambas as decisões condicionais (`amount >= 100` e `is_member`) percorrem tanto o ramo `True` quanto o ramo `False`. Atualmente, `cases` contém apenas um caso de teste, resultando em **2 de 4 ramos (50%)**. Adicione um caso de teste mínimo para que todos os **4 ramos (100%)** sejam executados.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Atinja 100% de cobertura de ramos com o mínimo de entradas de teste",
  "prompt": "Adicione um caso de teste à lista cases para que amount >= 100 e is_member acionem os ramos True e False, imprimindo: 4 100",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "hint": "Mantenha [120, True] e adicione [80, False] em cases para que ambas as decisões condicionais executem os resultados True e False.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Remova o comentário TODO após adicionar o segundo caso de teste à lista cases."
    }
  ],
  "tests": [
    {
      "name": "Atinge 4 de 4 ramos (100%)",
      "expectOutput": "4 100",
      "okMsg": "Todos os 4 ramos condicionais foram exercitados (100% de cobertura de ramos).",
      "failMsg": "Saída esperada: '4 100'. Adicione um caso de teste em que amount < 100 e is_member seja False."
    },
    {
      "name": "Usa a função hit_member",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "Chame hit_member(c[1]) em vez de fixar covered = 4 diretamente."
    }
  ]
}
```

## O valor mais amplo e os limites do teste de caixa-branca (FL-4.3.3)

O teste de caixa-branca oferece três vantagens distintas de engenharia que o teste de caixa-preta sozinho não consegue entregar:

1. **Funciona mesmo quando as especificações são fracas ou desatualizadas**: como as técnicas de caixa-branca inspecionam a implementação real, os testadores conseguem analisar ramos, laços e tratadores de erro mesmo quando os documentos de requisitos ficam atrás da realidade do código.
2. **Medição objetiva de cobertura**: executar apenas testes de caixa-preta não dá visibilidade sobre quanto do código-fonte realmente rodou. Ferramentas de cobertura apontam linhas e ramos concretos não exercitados, direcionando os testadores aos pontos cegos para que testes direcionados aumentem a confiança.
3. **Aplicável estaticamente durante execuções a seco (dry runs)**: as equipes nem precisam esperar por builds executáveis. Revisar pseudocódigo, fluxogramas de design ou código ainda não pronto para compilação usando simulações mentais aplica raciocínio de caixa-branca durante o teste estático.

Ainda assim, o teste de caixa-branca carrega um grande ponto cego estrutural: **defeitos de omissão**. Se um requisito disser *"aplique uma sobretaxa de 5% para pedidos internacionais"* e o desenvolvedor esquecer completamente de escrever essa instrução `if`, as ferramentas de cobertura de ramos exibem 100% em verde sobre a funcionalidade ausente. É por isso que técnicas de caixa-branca e de caixa-preta sempre devem caminhar juntas dentro de uma única estratégia de teste.

:::warning Perseguir 100% de cobertura sem asserções significativas vira encenação
Um teste que executa todos os ramos sem verificar valores de retorno, exceções ou efeitos colaterais atinge 100% de cobertura de ramos e 0% de detecção de defeitos. Meça a cobertura de código para localizar **áreas não testadas**, nunca como substituta para asserções sólidas e verificações de caixa-preta baseadas em risco.
:::

:::exam-lens Verificações de alto rendimento do CTFL v4.0 para o Capítulo 4.3
- **A cobertura de ramos subsume a cobertura de instruções**: 100% de ramos -> 100% de instruções; 100% de instruções **não** garante 100% de ramos.
- Lembre-se dos **defeitos de omissão**: o teste de caixa-branca inspeciona o que **existe** no código, por isso tem dificuldade em detectar **requisitos completamente ausentes**.
- Lembre-se do **uso estático**: o raciocínio de caixa-branca se aplica a **execuções a seco (dry runs)** de pseudocódigo ou código não finalizado durante revisões.
- Em questões de mínimo de casos de teste com CFG, verifique com cuidado se os blocos `if` são **sequenciais** (muitas vezes podem ser combinados em 2 testes: tudo `True` e tudo `False`) ou **aninhados** (conte cada ramificação distinta).
:::
