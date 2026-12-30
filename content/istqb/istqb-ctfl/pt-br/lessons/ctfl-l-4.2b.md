---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: pt-br
title: "Teste de tabela de decisão: tabelas completas, reduzidas, de entrada limitada e de entrada estendida"
summary: "Modele regras de negócio complexas com múltiplas condições usando tabelas de decisão de entrada limitada e estendida, remova regras inviáveis, minimize colunas redundantes, calcule a cobertura sobre regras viáveis e pratique com um avaliador interativo de políticas de checkout."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Termo de glossário: validação (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Uma colisão silenciosa de promoções durante o checkout de feriado
Uma equipe de comércio eletrônico define três tarefas de promoção separadas: membros do programa de fidelidade recebem 10% de desconto, pedidos de `$100` ou mais têm direito a frete grátis, e itens de oferta relâmpago não podem ser combinados com descontos de membro. Ninguém mapeia as três regras juntas em um só lugar. No fim de semana de lançamento, um membro de fidelidade compra `$120` em eletrônicos de oferta relâmpago e recebe tanto o desconto proibido quanto o frete expresso grátis, corroendo margens até a área financeira suspender as promoções. Tabelas de decisão transformam regras emaranhadas em prosa em uma única matriz sem ambiguidade que expõe cada combinação ausente ou conflitante.
:::

## Quando usar o teste de tabela de decisão (FL-4.2.3)

Particionamento de equivalência e análise de valor limite se destacam em campos e intervalos individuais. Softwares corporativos, porém, combinam rotineiramente **múltiplas condições interativas** para decidir quais ações ocorrem. O **teste de tabela de decisão** é uma técnica caixa-preta criada especificamente para requisitos nos quais os resultados dependem de combinações de condições.

Cada tabela de decisão organiza a lógica em linhas e colunas:

- **Linhas superiores (condições)**: entradas, flags ou predicados de negócio avaliados antes da ação.
- **Linhas inferiores (ações)**: saídas resultantes, cálculos, permissões ou atualizações de estado.
- **Colunas (regras de decisão)**: cada coluna define uma combinação única de valores de condição associada às ações exatas que devem ocorrer.

Tabelas de decisão também funcionam como uma poderosa **verificação de teste estático** durante a análise de requisitos: células de ação vazias expõem omissões, regras duplicadas com saídas diferentes expõem contradições, e colunas inviáveis expõem redações imprecisas.

### Notação padrão de tabela no CTFL v4.0

| Seção | Símbolo | Significado |
|---|---|---|
| **Condição** | `T` | A condição é verdadeira (satisfeita) |
| **Condição** | `F` | A condição é falsa (não satisfeita) |
| **Condição** | `-` | **Irrelevante** ("tanto faz"): o valor não afeta o resultado da ação |
| **Condição** | `N/A` | **Inviável**: a condição não pode ocorrer logicamente nem se aplicar nesta regra |
| **Ação** | `X` | A ação deve ocorrer |
| **Ação** | *(em branco)* | A ação **não** deve ocorrer |

As equipes podem adotar símbolos personalizados (como `V`/`F` ou `Sim`/`Não`), desde que a legenda permaneça inequívoca.

## Tabelas de decisão de entrada limitada versus entrada estendida

As tabelas de decisão existem em dois estilos estruturais, conforme as linhas guardem apenas flags booleanas ou categorias com múltiplos valores:

| Característica | Tabela de decisão de entrada limitada | Tabela de decisão de entrada estendida |
|---|---|---|
| **Valores de condição** | Estritamente booleanos (`T`, `F`, além de `-` ou `N/A`) | Múltiplos valores (intervalos, partições, códigos discretos como `Gold`, `Silver`, `Guest`) |
| **Valores de ação** | Estritamente booleanos (`X` ou em branco) | Múltiplos valores (ex.: percentual de desconto `0%`, `10%`, `20%`, ou modalidade de frete `Padrão`, `Expresso`) |
| **Número de regras na tabela completa** | `2^n` para `n` condições booleanas | Produto da quantidade de valores (`k1 * k2 * ... * kn`) |
| **Melhor aplicação** | Flags binárias de política, travas de elegibilidade, verificações de acesso | Preços por faixa, alíquotas de imposto, matrizes de frete |

Por exemplo, uma tabela de frete de **entrada estendida** pode codificar uma única linha `Total do pedido` com valores `< $50`, `$50 a $99`, `>= $100` em vez de três linhas booleanas separadas. Tabelas de entrada estendida permanecem compactas quando as entradas representam partições de equivalência bem definidas.

## Exemplo resolvido: tabela de decisão completa versus reduzida

Considere uma regra de checkout de comércio eletrônico com **três condições booleanas** (`n = 3`), produzindo `2^3 = 8` colunas em uma **tabela de decisão completa (não minimizada)**:

- **C1**: o cliente é **membro de fidelidade**?
- **C2**: o pedido contém **item perigoso ou de grande porte**?
- **C3**: o subtotal do pedido é **`>= $100`**?

Regras de negócio:
1. Itens perigosos ou de grande porte **nunca** recebem frete grátis ou descontos de frete expresso (a taxa de frete se aplica; o desconto de fidelidade de 10% continua valendo para membros elegíveis).
2. Pedidos não perigosos **`>= $100`** recebem **frete grátis**.
3. Membros de fidelidade recebem **10% de desconto** independentemente do subtotal.

### Tabela de decisão completa de entrada limitada (8 regras)

| Condição / Ação | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: Membro de fidelidade?** | T | T | T | T | F | F | F | F |
| **C2: Perigoso/grande porte?** | T | T | F | F | T | T | F | F |
| **C3: Subtotal >= $100?** | T | F | T | F | T | F | T | F |
| **A1: Aplicar desconto de 10%** | X | X | X | X | | | | |
| **A2: Conceder frete grátis** | | | X | | | | X | |
| **A3: Cobrar frete padrão** | X | X | | X | X | X | | X |

Observe atentamente os pares de colunas cujos resultados coincidem de forma idêntica:

- **R1 e R2** aplicam `A1` e `A3` independentemente de C3 (`T` ou `F`). Elas se fundem em uma única regra com `C3 = -`.
- **R5 e R6** aplicam apenas `A3` independentemente de C3 (`T` ou `F`). Elas se fundem em uma única regra com `C3 = -`.

### Tabela de decisão reduzida (minimizada) (6 regras)

| Condição / Ação | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: Membro de fidelidade?** | T | T | T | F | F | F |
| **C2: Perigoso/grande porte?** | T | F | F | T | F | F |
| **C3: Subtotal >= $100?** | `-` | T | F | `-` | T | F |
| **A1: Aplicar desconto de 10%** | X | X | X | | | |
| **A2: Conceder frete grátis** | | X | | | X | |
| **A3: Cobrar frete padrão** | X | | X | X | | X |

Fundir colunas nas quais uma condição não altera o resultado reduz os casos de teste de **8 para 6** sem perder completude lógica. (Algoritmos formais de minimização algébrica estão fora do escopo do syllabus CTFL v4.0; portanto, no exame você funde pares óbvios visualmente.)

### Lidando com combinações inviáveis

Agora suponha que adicionemos uma regra de domínio a uma funcionalidade de checkout **diferente**: *"Uma conta de visitante não pode possuir nível de membro de fidelidade."* Se C1 for `Usuário autenticado?` e C2 for `Nível de fidelidade ativo?`, a combinação `(C1 = F, C2 = T)` é **logicamente impossível** (uma regra **inviável**).

- Marque a célula da condição inviável com `N/A` ou **remova a coluna inteira** ao construir a suíte de testes executáveis.
- Colunas inviáveis **devem ser excluídas** do denominador de cobertura porque nenhuma entrada válida de teste poderá jamais exercitá-las.

:::predict Uma tabela de política começa com 4 condições booleanas (`2^4 = 16` colunas completas). A análise revela que 4 colunas são logicamente inviáveis (combinações impossíveis). Qual é o índice de cobertura se a sua suíte de testes exercitar 9 colunas viáveis distintas?
A cobertura contabiliza **apenas colunas viáveis** no denominador: `16-4 = 12` colunas viáveis. Portanto, a cobertura é `9 / 12 * 100 = 75%` (e não `9 / 16 = 56.25%`).
:::

## Cálculo de cobertura e crescimento exponencial

No teste de tabela de decisão, os **itens de cobertura** são as colunas que contêm combinações **viáveis** de condições:

```text
Cobertura de Tabela de Decisão (%) = (Colunas viáveis exercitadas / Total de colunas viáveis) * 100
```

Atingir **100% de cobertura** significa executar pelo menos um caso de teste para cada coluna viável (seja na tabela viável completa, seja em sua forma corretamente reduzida).

Uma limitação prática exige atenção: a tabela completa cresce **exponencialmente** com o número de condições booleanas (`2^n`).

| Condições booleanas (`n`) | Colunas da tabela completa (`2^n`) | Mitigação prática |
|---|---|---|
| 3 | 8 | Testar todas as colunas viáveis diretamente |
| 4 | 16 | Remover regras inviáveis; colapsar condições irrelevantes |
| 6 | 64 | Minimizar de forma rigorosa e priorizar regras de alto risco |
| 10 | 1.024 | Dividir em subtabelas independentes ou aplicar seleção baseada em risco |

Dividir uma tabela gigante em tabelas menores e coesas (por exemplo, regras de preço separadas das regras de frete) mantém a manutenção dos testes realista preservando uma cobertura sólida.

## Laboratório interativo: avalie regras de política de desconto e frete no checkout

Use o avaliador de políticas abaixo para simular como regras de negócio interativas produzem decisões **ALLOW** ou **DENY** (usando avaliação **deny-overrides**, na qual qualquer regra explícita `DENY` habilitada sobrepõe uma regra `ALLOW`, e requisições sem correspondência caem em `DENY` implícito). Alterne as caixas de seleção para que cada requisição de checkout corresponda à decisão esperada.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Avaliador de regras de decisão para desconto e frete no checkout",
  "prompt": "Configure as regras para que membros de fidelidade recebam descontos e frete grátis em pedidos padrão, pedidos grandes de visitantes recebam frete grátis e itens perigosos mais descontos de fidelidade para visitantes permaneçam bloqueados.",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "rules": [
    {
      "id": "r1-member-discount",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    },
    {
      "id": "r2-member-free-ship",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r3-guest-large-free-ship",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r4-block-hazardous-free",
      "effect": "DENY",
      "subject": "*",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "enabled": false
    },
    {
      "id": "r5-legacy-guest-discount",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Membro de fidelidade compra carrinho padrão (10% de desconto)",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "A regra ativa de fidelidade r1 concede os 10% de desconto para membros."
    },
    {
      "label": "Membro de fidelidade envia carrinho padrão >= $100 (frete grátis)",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Habilite r2 para que pedidos elegíveis de fidelidade recebam frete padrão grátis."
    },
    {
      "label": "Visitante compra carrinho padrão >= $100 (frete grátis)",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Habilite r3 para conceder frete padrão grátis a carrinhos qualificados de visitantes."
    },
    {
      "label": "Membro de fidelidade solicita frete grátis em carrinho perigoso",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "expect": "DENY",
      "explain": "Habilite r4 para que a regra explícita DENY sobreponha benefícios de frete para itens perigosos."
    },
    {
      "label": "Visitante solicita 10% de desconto de fidelidade em carrinho padrão",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "DENY",
      "explain": "Desabilite a regra legada mal configurada r5 para que visitantes não recebam descontos de membro."
    }
  ]
}
```

Observe como uma regra explícita `DENY` para carrinhos perigosos bloqueia com clareza o frete grátis mesmo quando uma regra `ALLOW` corresponde ao nível do cliente. Isso reflete como motores reais de políticas codificam linhas de exceção em tabelas de decisão reduzidas.

:::warning Não funda regras que diferem em efeitos colaterais
Antes de fundir duas colunas, verifique se **cada linha de ação individual** corresponde nas duas colunas, incluindo registros de log, notificações de auditoria ou mensagens de erro. Fundir colunas que compartilham o mesmo valor principal de retorno enquanto diferem em um alerta por e-mail esconde silenciosamente um defeito.
:::

:::exam-lens Armadilhas de tabela de decisão no CTFL v4.0 FL-4.2.3
- O tamanho da tabela completa para `n` condições booleanas é **`2^n`**. Confira a aritmética duas vezes antes de subtrair colunas inviáveis.
- **Exclua regras inviáveis** do denominador de cobertura e verifique se uma regra reduzida `-` representa duas colunas fundidas ao mapear quais casos de teste correspondem a quais regras.
- Diferencie **entrada limitada** (`T`/`F`, `X`/em branco) de **entrada estendida** (partições de múltiplos valores, intervalos ou resultados nomeados).
- Lembre-se de que tabelas de decisão se destacam em **encontrar lacunas e contradições nos requisitos**, tornando-as úteis tanto em revisões estáticas quanto na modelagem dinâmica de testes.
:::
