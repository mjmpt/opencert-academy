---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: pt-br
title: "Abordagens de teste baseadas em colaboração: histórias de usuário, critérios de aceitação e ATDD"
summary: "Passe da detecção de defeitos para a prevenção de defeitos usando escrita colaborativa de histórias de usuário (3Cs e INVEST), classifique critérios de aceitação orientados a cenários e a regras, e derive casos de teste ATDD positivos, negativos e não funcionais antes da codificação."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto para Desenvolvimento Ágil de Software"
    checked: '2026-12-30'
    expect:
      - working software
      - customer collaboration
  - url: https://scrumguides.org/scrum-guide.html
    title: "O Guia do Scrum"
    checked: '2026-12-30'
    expect:
      - Product Backlog
      - Definition of Done
      - Scrum Team
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Termo de glossário: rastreabilidade (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Três papéis descobrindo dois significados diferentes para "reembolso instantâneo"
Um product owner pede *"reembolsos instantâneos para pedidos cancelados"*. Os desenvolvedores interpretam isso como disparar um webhook assíncrono de reembolso em até cinco minutos; os testadores assumem que o dinheiro deve aparecer de forma síncrona antes de o indicador de carregamento parar; o suporte ao cliente espera que reembolsos parciais também sejam aceitos. Escrever testes apenas *depois* da codificação garante retrabalho. Reunir negócio, desenvolvimento e teste *antes* da implementação esclarece cada regra desde o início e transforma exemplos compartilhados diretamente em testes executáveis.
:::

## Prevenção de defeitos por meio da colaboração

As técnicas de caixa-preta, caixa-branca e baseadas na experiência concentram-se principalmente na **detecção de defeitos** quando já existe uma especificação ou build. As **abordagens de teste baseadas em colaboração** acrescentam uma alavanca ainda mais forte: a **prevenção de defeitos**. Ao reunir representantes do negócio, desenvolvedores e testadores cedo para esclarecer requisitos e escrever exemplos concretos em conjunto, as equipes eliminam ambiguidades antes que uma única linha de código defeituoso seja escrita.

Essa mudança se apoia diretamente nos princípios ágeis de **colaboração com o cliente** e responsabilidade compartilhada no **Scrum Team** e no **Product Backlog**.

## Escrita colaborativa de histórias de usuário (FL-4.5.1)

Uma **história de usuário** descreve uma parte discreta de funcionalidade valiosa para um usuário ou comprador de um sistema. O modelo amplamente adotado captura **quem**, **o quê** e **por quê**:

> *"Como [papel], eu quero [objetivo/funcionalidade], para que [valor de negócio resultante para esse papel]."*

Por exemplo: *"Como cliente recorrente, eu quero cancelar um pedido ainda não enviado por conta própria, para que eu possa corrigir erros de compra sem esperar pelo suporte."*

### Os 3Cs de toda história de usuário

Os **3Cs** de Ron Jeffries lembram às equipes que o tíquete escrito nunca é o requisito inteiro:

| C | Significado | Artefato ou atividade prática |
|---|---|---|
| **Cartão (*Card*)** | O meio conciso que descreve a história | Cartão de índice, nota adesiva ou item do Product Backlog em uma ferramenta de rastreamento |
| **Conversa (*Conversation*)** | Diálogo contínuo que explica como o software será realmente usado | Refinamento de backlog, mapeamento de exemplos, brainstorming, mapas mentais (verbal ou documentado) |
| **Confirmação (*Confirmation*)** | Condições concretas que comprovam que a história está concluída | **Critérios de aceitação** usados para validação e teste de aceitação |

A escrita colaborativa de histórias costuma empregar técnicas como **brainstorming** e **mapas mentais**. Combinar as **três perspectivas** (os "Três Amigos": **negócio**, **desenvolvimento** e **teste**) constrói um modelo mental compartilhado em que o negócio explica o valor, os desenvolvedores avaliam viabilidade e restrições técnicas, e os testadores expõem caminhos negativos ausentes e lacunas de testabilidade.

### Critérios de qualidade INVEST

Boas histórias de usuário satisfazem o acrônimo **INVEST** (Bill Wake):

| Letra | Propriedade | Verificação prática durante o refinamento |
|---|---|---|
| **I** | **Independente (*Independent*)** | Essa história pode ser construída e entregue sem esperar por outra história ainda não iniciada? |
| **N** | **Negociável (*Negotiable*)** | Ela descreve o resultado sem travar prematuramente detalhes de UI ou código? |
| **V** | **Valiosa (*Valuable*)** | Ela entrega benefício claro a um usuário final ou comprador? |
| **E** | **Estimável (*Estimable*)** | A equipe entende o escopo bem o suficiente para dimensionar o esforço? |
| **S** | **Pequena (*Small*)** | Ela é compacta o bastante para ser concluída em uma única iteração? |
| **T** | **Testável (*Testable*)** | Os stakeholders conseguem explicar claramente como verificar aprovação versus reprovação? |

Observe o sinal de alerta embutido em **Testável**: se os stakeholders não conseguem descrever como testar uma história, ela normalmente está **pouco clara**, **carece de valor real para o usuário** ou indica que o stakeholder precisa de orientação de teste para formular verificações concretas.

:::predict Um item do Product Backlog diz: "Atualizar a camada de cache do banco de dados para melhorar a escalabilidade." Quais propriedades INVEST estão mais fracas?
Ele falha em **Valiosa** (não há benefício declarado ao usuário ou negócio vinculado a um papel) e em **Testável** ("melhorar a escalabilidade" não possui um limiar mensurável de aprovado/reprovado). Também pode falhar em **Pequena** e **Estimável**, a menos que seja delimitado a uma meta específica de latência ou vazão.
:::

## Formatos de critérios de aceitação (FL-4.5.2)

Os **critérios de aceitação** definem as condições exatas que uma implementação de história de usuário precisa atender para ser aceita pelos stakeholders. Em termos de teste, eles representam as **condições de teste** derivadas da fase de **Conversa** da história.

Os critérios de aceitação cumprem cinco propósitos concretos:

1. **Definir o escopo**: esclarecer o que faz parte da história e o que pertence a um tíquete posterior.
2. **Construir consenso entre stakeholders**: alinhar negócio, desenvolvedores e testadores em um único alvo sem ambiguidades.
3. **Cobrir cenários positivos e negativos**: capturar caminhos felizes esperados junto com tratamento de erros e regras de rejeição.
4. **Orientar os testes de aceitação**: servir como base direta para testes de aceitação da história de usuário e ATDD.
5. **Permitir planejamento e estimativa precisos**: revelar complexidade oculta antes do compromisso da sprint.

### Formatos orientados a cenários versus orientados a regras

As equipes costumam documentar critérios de aceitação em um de dois estilos padrão (embora qualquer formato personalizado claro e sem ambiguidades seja aceitável):

| Formato | Estrutura | Melhor uso | Exemplo (cancelamento autônomo de pedido) |
|---|---|---|---|
| **Orientado a cenários** *(ex.: Dado/Quando/Então, do `Given/When/Then` em BDD)* | `Dado` [pré-condição/contexto], `Quando` [ação/evento], `Então` [resultado esperado] | Fluxos de usuário, comportamento dependente de estado, automação BDD executável | **Dado** que um pedido está no status `Paid` e não foi enviado, **Quando** o cliente clica em `Cancel order`, **Então** o status muda para `Cancelled` e um reembolso integral é enfileirado |
| **Orientado a regras** *(lista com marcadores ou tabela entrada-saída)* | Regras de verificação em tópicos ou matriz compacta condição/saída | Regras de validação, fórmulas de negócio, tabelas de parâmetros, regras com múltiplos campos | Apenas pedidos nos status `Draft` ou `Paid` podem ser cancelados; pedidos `Shipped` ou `Delivered` retornam uma mensagem direcionando o usuário para Devoluções |

É comum combinar os dois formatos em uma única história: uma lista concisa orientada a regras para os limites das políticas, além de dois ou três cenários Dado/Quando/Então para os principais fluxos ponta a ponta.

## Desenvolvimento Orientado a Testes de Aceitação (ATDD) (FL-4.5.3)

O **ATDD** é uma prática colaborativa **test-first** em que membros da equipe com diferentes perspectivas (clientes/negócio, desenvolvedores e testadores) criam casos de teste de aceitação **antes de implementar a história de usuário**.

### O fluxo de trabalho do ATDD passo a passo

1. **Workshop de especificação**: negócio, desenvolvedores e testadores analisam a história de usuário e escrevem ou refinam seus critérios de aceitação juntos. Regras ausentes, contradições e redações vagas são resolvidas imediatamente nessa conversa.
2. **Criar casos de teste (exemplos)**: toda a equipe (ou o testador individualmente) transforma os critérios de aceitação em **casos de teste** concretos, frequentemente chamados de **exemplos** porque, no ATDD, o exemplo e o teste são o mesmo artefato. Técnicas clássicas (EP, BVA, tabelas de decisão, transições de estado e suposição de erro) ajudam a selecionar valores precisos sem inchaço.
3. **Ordenar os casos de teste estrategicamente**:
   - Comece pelos casos de teste **positivos**, confirmando o comportamento normal de caminho feliz sem erros.
   - Adicione casos de teste **negativos**, verificando rejeições, estados inválidos, permissões e falhas em limites.
   - Adicione verificações **não funcionais** de qualidade quando relevantes (por exemplo, limites de tempo de resposta, acessibilidade ou regras de usabilidade).
4. **Manter o escopo enxuto e sem redundância**: expresse os testes em linguagem natural compreensível por todos os stakeholders (pré-condições, entradas, pós-condições). Cada característica da história de usuário deve ser coberta, **nenhum teste deve ir além do escopo da história** e **nenhum par de testes deve verificar exatamente a mesma característica de forma redundante**.
5. **Implementar e automatizar**: quando capturados no formato de um framework de automação de testes (como Gherkin/Cucumber ou especificações tabulares), os desenvolvedores escrevem o código de produção e a camada de automação juntos. Os testes de aceitação tornam-se **requisitos executáveis**, mantendo rastreabilidade viva entre regras de negócio e software funcionando.

### Exemplo prático de ATDD: resgate de cupom em e-commerce

**História de usuário**: *"Como cliente logado, eu quero aplicar um código promocional percentual no checkout, para que eu receba um desconto elegível no subtotal do meu pedido."*

**Critérios de aceitação orientados a regras**:
- Códigos ativos válidos reduzem o subtotal dos itens (excluindo o frete) para carrinhos de pelo menos `US$ 50,00`.
- Códigos expirados ou carrinhos abaixo de `US$ 50,00` são rejeitados com um motivo claro e mantêm os totais inalterados.
- Apenas um código promocional se aplica por pedido.
- A validação responde em até 500 ms sob carga normal.

**Casos de teste ATDD derivados (ordenados positivo -> negativo -> não funcional)**:

| ID | Tipo | Técnica aplicada | Dado (pré-condição) | Quando (entrada/ação) | Então (pós-condição/esperado) |
|---|---|---|---|---|---|
| **AT-1** | Positivo | EP (válida) | Usuário logado, subtotal `US$ 100,00`, código ativo de 10% `SAVE10` | Aplica `SAVE10` | Desconto de `US$ 10,00` exibido; subtotal vira `US$ 90,00`; frete inalterado |
| **AT-2** | Positivo (borda) | BVA de 2 valores | Usuário logado, subtotal exatamente `US$ 50,00`, `SAVE10` ativo | Aplica `SAVE10` | Desconto de `US$ 5,00` exibido; subtotal vira `US$ 45,00` |
| **AT-3** | Negativo | BVA de 2 valores | Usuário logado, subtotal `US$ 49,99`, `SAVE10` ativo | Aplica `SAVE10` | Rejeitado com mensagem de valor mínimo; total permanece `US$ 49,99` |
| **AT-4** | Negativo | EP (inválida) | Usuário logado, subtotal `US$ 100,00`, código expirado `OLD20` | Aplica `OLD20` | Rejeitado com mensagem de código expirado; desconto permanece `US$ 0,00` |
| **AT-5** | Negativo | Regra / suposição de erro | Usuário logado, carrinho de `US$ 100,00` com `SAVE10` já aplicado | Tenta aplicar o segundo código `BONUS5` | Rejeitado ou solicita regra de substituição; nunca acumula os dois descontos |
| **AT-6** | Não funcional | Verificação de desempenho | Usuário logado, carrinho de `US$ 100,00`, `SAVE10` ativo | Envia o código promocional | Resposta do desconto é renderizada em até `500 ms` |

Observe como esse exemplo atende claramente a todas as regras do ATDD: os stakeholders conseguem ler cada linha sem esforço, a precisão de caixa-preta (`US$ 50,00` vs `US$ 49,99`) evita erros *off-by-one* antes da codificação, nenhum teste duplica outra regra e nada extrapola o escopo da história do cupom (por exemplo, reembolsos de cartão-presente ficam de fora para outra história).

:::warning Evite transformar workshops de ATDD em scripts inchados de cliques de UI
Escreva testes de aceitação em torno do **comportamento de negócio** (pré-condições, entradas, pós-condições esperadas), não de seletores CSS frágeis ou coordenadas de pixels. Acoplar requisitos executáveis a layouts de UI de baixo nível causa grande desgaste de manutenção toda vez que um botão muda de lugar.
:::

:::exam-lens Armadilhas do CTFL v4.0 para o Capítulo 4.5
- **Prevenção versus detecção de defeitos**: abordagens baseadas em colaboração focam em **prevenir defeitos** por meio do entendimento compartilhado, diferentemente das técnicas puramente voltadas à detecção.
- **3Cs**: **Cartão (*Card*)**, **Conversa (*Conversation*)**, **Confirmação (*Confirmation*)**. Os critérios de aceitação são a **Confirmação**.
- **INVEST**: **Independente, Negociável, Valiosa, Estimável, Pequena, Testável** (*Independent, Negotiable, Valuable, Estimable, Small, Testable*).
- **Formatos de critérios de aceitação**: **orientado a cenários** (`Dado/Quando/Então` ou `Given/When/Then`) vs **orientado a regras** (tópicos ou mapeamento tabular de entrada-saída).
- **Ordenação e higiene no ATDD**: workshop de especificação primeiro -> testes **positivos**, depois **negativos**, depois **não funcionais**. Sem duplicatas e sem escopo além da história de usuário.
:::
