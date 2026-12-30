---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: pt-br
title: "Teste de transição de estados: diagramas, tabelas de estados e critérios de cobertura"
summary: "Modele ciclos de vida de sistemas com estados, eventos, condições de guarda e ações, traduza diagramas de estados em tabelas de estados que expõem transições inválidas e compare cobertura de todos os estados, transições válidas (0-switch), todas as transições e sequências multi-switch."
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
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Termo de glossário: verificação (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Um reembolso duplicado disparado por uma transição de estado ilegal
Uma loja online modela pedidos que passam de `Rascunho` para `Pago`, `Enviado` e `Entregue`, com a ação `Cancelar` disponível antes do envio. Durante um timeout no aplicativo móvel, um cliente toca em **Cancelar** duas vezes depois que um operador do armazém marca o pacote como `Enviado`. Como a API nunca bloqueou `Cancelar` a partir do estado `Enviado`, o sistema emite um reembolso integral enquanto a mercadoria já está no caminhão de entrega. O teste de transição de estados mapeia tanto caminhos válidos quanto saltos proibidos para que defeitos de ciclo de vida apareçam antes do lançamento.
:::

## Elementos básicos de modelos de transição de estados (FL-4.2.4)

Muitos componentes de software se comportam de modo diferente dependendo do **histórico**, e não apenas da entrada atual. Uma mesma chamada `cancel()` tem sucesso em um pedido `Pago` e deve falhar em um pedido `Entregue`. O **teste de transição de estados** modela esses comportamentos dependentes de histórico usando quatro conceitos centrais:

- **Estado**: uma condição ou modo no qual o sistema permanece aguardando eventos (ex.: `Rascunho`, `Pago`, `Enviado`, `Entregue`, `Cancelado`).
- **Evento**: um gatilho externo ou interno que pode iniciar uma transição (ex.: `pagar`, `enviar`, `entregar`, `cancelar`).
- **Condição de guarda**: uma condição booleana entre colchetes (`[guard]`) que precisa ser verdadeira para a transição disparar (ex.: `[pagamento aprovado]`, `[estoque reservado]`).
- **Ação**: uma operação executada enquanto a transição ocorre, escrita após uma barra (`/action`), como `/cobrar cartão` ou `/enviar recibo`.

A sintaxe padrão do rótulo de transição reúne esses elementos como:

```text
event [guard condition] / action
```

Condições de guarda e ações são opcionais; omita-as quando não existirem ou não agregarem valor ao objetivo do teste. Transições são modeladas como mudanças **instantâneas** de um estado de origem para um estado de destino.

### Percurso interativo do ciclo de vida de um pedido

Avance passo a passo pelas transições válidas do ciclo de vida de um pedido de comércio eletrônico abaixo:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Máquina de Estados do Ciclo de Vida do Pedido",
  "title": "Estados válidos e transições para um pedido de comércio eletrônico",
  "caption": "Acompanhe como eventos, guardas e ações conduzem um pedido de Rascunho até Entregue ou Cancelado.",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "nodes": [
    {"id": "draft", "label": "Rascunho", "sub": "Carrinho criado"},
    {"id": "paid", "label": "Pago", "sub": "Fundos autorizados"},
    {"id": "shipped", "label": "Enviado", "sub": "Entregue à transportadora"},
    {"id": "delivered", "label": "Entregue", "sub": "Recebimento confirmado"},
    {"id": "cancelled", "label": "Cancelado", "sub": "Pedido encerrado"}
  ],
  "steps": [
    {"label": "Rascunho -> Pago", "note": "Evento: submit_payment [cartão aprovado] / capture_funds. Move o pedido de Rascunho para Pago e bloqueia os preços dos itens.", "activeNodes": ["draft", "paid"]},
    {"label": "Pago -> Enviado", "note": "Evento: dispatch [estoque separado] / notify_carrier. Após o envio, o cancelamento padrão pelo cliente não é mais permitido.", "activeNodes": ["paid", "shipped"]},
    {"label": "Enviado -> Entregue", "note": "Evento: confirm_delivery / close_invoice. Conclui o ciclo de vida normal de atendimento.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Rascunho -> Cancelado", "note": "Evento: cancel / release_cart. Rascunhos não pagos abandonados ou retirados encerram-se sem necessidade de reembolso.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Pago -> Cancelado", "note": "Evento: cancel [antes da coleta] / issue_refund. Estorna o pagamento e repõe o estoque quando acionado antes do despacho.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## Diagramas de estados versus tabelas de estados

Um **diagrama de estados** oferece às partes interessadas uma visão visual rápida dos caminhos válidos. Seu ponto cego é o que ele *não* desenha: transições proibidas passam facilmente despercebidas porque não aparecem como setas.

Uma **tabela de estados** é a representação tabular equivalente. Suas **linhas** representam os estados atuais, suas **colunas** representam eventos (incluindo variantes de guarda quando relevante) e suas **células** mostram o estado de destino resultante e as ações. De modo crucial, **células vazias revelam explicitamente transições inválidas** que devem ser rejeitadas ou ignoradas com segurança.

| Estado atual \ Evento | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Rascunho** | Pago / `capture_funds` | *(inválida)* | *(inválida)* | Cancelado / `release_cart` |
| **Pago** | *(inválida)* | Enviado / `notify_carrier` | *(inválida)* | Cancelado / `issue_refund` |
| **Enviado** | *(inválida)* | *(inválida)* | Entregue / `close_invoice` | *(inválida)* |
| **Entregue** | *(inválida)* | *(inválida)* | *(inválida)* | *(inválida)* |
| **Cancelado** | *(inválida)* | *(inválida)* | *(inválida)* | *(inválida)* |

Observe como a tabela de estados expõe rapidamente a contagem do problema:

- **Total de estados**: `5` (`Rascunho`, `Pago`, `Enviado`, `Entregue`, `Cancelado`).
- **Transições válidas**: `5` células preenchidas (`Rascunho->Pago`, `Rascunho->Cancelado`, `Pago->Enviado`, `Pago->Cancelado`, `Enviado->Entregue`).
- **Transições inválidas**: `15` células vazias (`5 * 4 = 20` células totais menos `5` células válidas).

Um caso de teste derivado de um modelo de estados normalmente é escrito como uma **sequência de eventos** partindo de um estado inicial, verificando os estados e ações resultantes em cada passo. Um único caso de teste costuma exercitar múltiplas transições em sequência (por exemplo, `Rascunho -> Pago -> Enviado -> Entregue` cobre 3 transições válidas em um fluxo ponta a ponta).

:::warning Teste apenas uma transição inválida por caso de teste
Ao verificar transições inválidas, coloque **apenas uma** tentativa de evento inválido em cada caso de teste. Se você encadear duas tentativas inválidas e a primeira travar ou deixar o pedido em estado corrompido, você talvez nunca saiba se a segunda verificação inválida funciona. Isolar transições inválidas evita o **mascaramento de defeitos**, no qual um defeito esconde outro.
:::

## Critérios de cobertura comparados

O CTFL v4.0 concentra-se em três critérios formais de cobertura ordenados do mais fraco ao mais forte:

| Critério de cobertura | Itens de cobertura | Fórmula | Força e uso típico |
|---|---|---|---|
| **Cobertura de todos os estados** | Cada estado distinto | `(Estados visitados / Total de estados) * 100` | **Mais fraca**: pode visitar todos os estados enquanto pula setas válidas |
| **Cobertura de transições válidas** *(0-switch)* | Cada transição válida individual | `(Transições válidas exercitadas / Total de transições válidas) * 100` | **Mais amplamente usada**: garante 100% de cobertura de todos os estados |
| **Cobertura de todas as transições** | Cada célula da tabela de estados (válidas + inválidas) | `((Válidas + inválidas tentadas) / Total de células da tabela) * 100` | **Mais forte das três**: garante tanto todos os estados quanto transições válidas; base para software crítico de missão/segurança |

### Cálculo resolvido de cobertura na tabela de pedidos

Suponha que uma equipe execute **dois** casos de teste começando em `Rascunho`:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (visita `Rascunho`, `Pago`, `Enviado`, `Entregue`; cobre 3 transições válidas).
- **TC2**: `cancel` (visita `Rascunho`, `Cancelado`; cobre 1 transição válida: `Rascunho->Cancelado`).

Agora meça cada critério:

1. **Cobertura de todos os estados**: visita `{Rascunho, Pago, Enviado, Entregue, Cancelado}` = `5 / 5 * 100 = 100%`.
2. **Cobertura de transições válidas (0-switch)**: cobre `4` de `5` transições válidas (deixou de fora `Pago->Cancelado`). Cobertura = `4 / 5 * 100 = 80%`.
3. **Cobertura de todas as transições**: cobre `4` válidas + `0` inválidas = `4 / 20 * 100 = 20%`.

Para elevar a **cobertura de transições válidas para 100%**, adicione **TC3**: `submit_payment` -> `cancel` (`Rascunho->Pago->Cancelado`), exercitando a transição ausente `Pago->Cancelado`. Adicionar TC3 alcança `5 / 5 = 100%` de transições válidas e `5 / 20 = 25%` de todas as transições. Alcançar **100% de todas as transições** exige ainda tentar cada uma das 15 células vazias (tipicamente um caso de teste negativo isolado por célula inválida, confirmando uma mensagem de erro e verificando que o pedido permanece em seu estado anterior).

:::predict Por que a cobertura 0-switch (transições válidas) é estritamente mais forte do que a cobertura de todos os estados?
Cada transição válida entra ou sai de estados. Para atingir 100% de cobertura de transições válidas em um modelo conectado, os testes precisam percorrer cada seta individual, o que inevitavelmente visita cada estado pelo menos uma vez. O inverso é falso, como demonstrado por TC1 + TC2 acima: todos os 5 estados foram visitados enquanto o caminho crítico de reembolso `Pago->Cancelado` permaneceu sem teste.
:::

### Além de 0-switch: breve nota sobre sequências 1-switch

Na literatura mais ampla de testes (e além dos três critérios centrais examinados no CTFL v4.0), **0-switch** refere-se a testar transições válidas isoladas (`A -> B`), enquanto **1-switch** testa **pares válidos de transições consecutivas** (`A -> B -> C`). Testar sequências 1-switch captura defeitos sutis de resíduo de estado, como um pedido que segue `Rascunho -> Pago -> Cancelado` e falha ao limpar uma flag de cupom quando um novo checkout começa. No exame CTFL v4.0, lembre-se de que **cobertura de transições válidas equivale a cobertura 0-switch** e concentre seus cálculos nos três critérios do syllabus: todos os estados, transições válidas e todas as transições.

## Dica prática: atenção a setas duplicadas dependentes de guarda

Quando duas transições compartilham o mesmo estado de origem e o mesmo nome de evento, mas carregam **guardas mutuamente exclusivas** (por exemplo, `submit_payment [cartão válido]` -> `Pago` e `submit_payment [cartão recusado]` -> `FalhaPagamento`), trate-as como **duas transições válidas separadas** tanto no diagrama quanto na tabela de estados. Divida o cabeçalho da coluna ou liste cada condição de guarda explicitamente para que nenhum ramo desapareça durante a contagem de cobertura.

:::exam-lens Verificações do exame CTFL v4.0 para FL-4.2.4
- Memorize a sintaxe padrão: **`event [guard] / action`**.
- **Diagramas de estados** ocultam visualmente transições inválidas; **tabelas de estados** as expõem explicitamente como células vazias.
- **Evite o mascaramento de defeitos** testando **uma transição inválida por caso de teste** (e não saltos inválidos encadeados).
- Lembre-se da hierarquia: **100% de todas as transições** implica **100% de transições válidas (0-switch)**, que implica **100% de todos os estados**.
- Verifique sempre se uma pergunta pede o **número mínimo de casos de teste** (sequências de eventos partindo do estado inicial) ou o **total de itens de cobertura** (estados ou transições).
:::
