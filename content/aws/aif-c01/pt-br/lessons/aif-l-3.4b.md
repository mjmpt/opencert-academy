---
id: aif-l-3.4b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.4
lang: pt-br
title: 'Avaliação de aplicações com FMs e de resultados de negócio: RAG, agentes, fluxos de trabalho e métricas de alinhamento'
summary: Como avaliar uma aplicação completa com FM (recuperação e geração em RAG, agentes e fluxos de trabalho de várias etapas), e como mostrar
  que ela atende aos objetivos de negócio com taxa de conclusão de tarefas, satisfação do usuário, custo por interação e produtividade.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
  title: Evaluate RAG sources with Amazon Bedrock evaluations
  checked: 2026-11-24
  expect:
  - retrieve only
  - retrieve and generate
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/evaluations.html
  title: AgentCore Evaluations (Amazon Bedrock AgentCore)
  checked: 2026-11-24
  expect:
  - evaluations
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
  title: AgentCore Observability (Amazon Bedrock AgentCore)
  checked: 2026-11-24
  expect:
  - observability
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - task completion rate
  - cost per interaction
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
Uma operadora de telecomunicações lançou há três meses um assistente de IA no seu aplicativo. Ele responde perguntas com base em uma base de conhecimento e também pode agir: alterar um plano móvel, pedir um chip SIM ou agendar a visita de um técnico. O modelo teve boa nota nos testes antes do lançamento. Agora a diretoria quer uma revisão trimestral: "Está funcionando, para os clientes e para nós?" A dona do produto digital descobre que a equipe só mediu a qualidade das respostas do modelo em um conjunto de testes fixo. Ninguém mediu se os clientes realmente concluíram suas tarefas, quanto custa cada conversa, nem em qual etapa as coisas falham quando dão errado.
:::

## O que você precisa saber

### Por que a nota do modelo não basta

Um modelo de fundação é uma parte de uma aplicação. Um assistente com RAG pode falhar porque a recuperação encontrou o documento errado, mesmo que o modelo escreva bem. Um agente pode falhar porque chamou a ferramenta errada ou porque a ferramenta devolveu um erro. Um fluxo de trabalho pode falhar em uma passagem entre etapas. Avaliar a aplicação significa medir cada componente e o resultado de ponta a ponta.

### Avaliando aplicações de RAG

Avalie a recuperação e a geração separadamente, e depois em conjunto.

- **Qualidade da recuperação**: o sistema buscou os trechos que contêm a resposta? As medidas incluem relevância do contexto (os trechos recuperados falam da pergunta?) e cobertura do contexto (eles contêm tudo o que é necessário?).
- **Qualidade da geração**: a resposta está correta, completa, fiel ao texto recuperado (sem fatos acrescentados) e é útil?
- **Qualidade das citações**: as citações apontam para trechos que sustentam as afirmações?

As avaliações do Amazon Bedrock oferecem dois tipos de job de avaliação de RAG: **somente recuperação**, que avalia o que a base de conhecimento devolve, e **recuperação e geração**, que avalia a recuperação mais a resposta gerada. Você fornece prompts com a verdade de referência (trechos ou respostas esperados), e o job calcula as métricas usando um LLM como avaliador. Você pode avaliar uma base de conhecimento do Bedrock ou trazer respostas de um sistema RAG externo.

### Avaliando agentes

Agentes precisam de verificações no nível da trajetória, e não apenas da resposta final:

- **Sucesso da tarefa**: o agente atingiu o objetivo?
- **Seleção de ferramentas**: ele chamou a ferramenta certa com os parâmetros corretos?
- **Eficiência nas etapas**: quantas etapas e tokens ele usou?
- **Segurança**: ficou dentro da política, pediu confirmação quando exigido e recusou pedidos fora do escopo?
- **Tratamento de erros**: ele se recuperou de falhas de ferramentas ou passou o caso a um humano?

O **AgentCore Evaluations** mede o quão bem agentes e ferramentas executam tarefas, lidam com casos limite e mantêm a saída confiável, trabalhando sobre sessões, traces e spans. O **AgentCore Observability** registra cada etapa do fluxo de um agente para que você possa inspecionar o caminho de execução e encontrar as falhas.

### Avaliando fluxos de trabalho

Para fluxos de trabalho de várias etapas (por exemplo: classificar, recuperar, rascunhar, aprovar), meça a saída de cada etapa e a taxa de sucesso de ponta a ponta. Encontre primeiro a etapa com a maior taxa de falha; um modelo melhor raramente conserta uma passagem quebrada.

### O FM atende aos objetivos de negócio?

O guia da prova enquadra isso em produtividade, engajamento do usuário e engenharia de tarefas:

- **Produtividade**: tempo economizado por tarefa, tarefas atendidas por funcionário, redução do tempo de atendimento.
- **Engajamento do usuário**: uso recorrente, duração das conversas, parcela de usuários que voltam.
- **Engenharia de tarefas**: se as tarefas são desenhadas para que o FM consiga concluí-las de forma confiável: escopo claro, as ferramentas certas, passagens corretas entre etapas.

### Métricas de alinhamento com objetivos de negócio

| Métrica | Definição | Pergunta de exemplo que ela responde |
|---|---|---|
| Taxa de conclusão de tarefas | Parcela das conversas em que a tarefa do usuário foi concluída sem um humano | Os clientes conseguiram mudar o plano? |
| Satisfação do usuário | Avaliações, joinha positivo ou negativo, pesquisa de CSAT após o chat | Os clientes gostaram? |
| Custo por interação | Custo total de modelo, recuperação, ferramentas e hospedagem dividido pelas conversas | Quanto custa cada conversa para nós? |
| Taxa de contenção / desvio | Parcela dos contatos resolvidos sem um atendente humano | Quantas ligações evitamos? |
| Taxa de escalonamento | Parcela encaminhada a um humano | Onde o assistente desiste? |

## Como funciona na prática

A dona do produto monta uma revisão trimestral usando traces de produção e um conjunto de teste novo.

```text
Revisão trimestral do assistente (T3): fontes de dados
  Traces do AgentCore Observability: 410.000 sessões
  Widget de feedback do app: joinha positivo/negativo, comentário opcional
  Faturamento: tokens do modelo, base de conhecimento, hospedagem, custos das Lambdas de ferramentas
  Central de atendimento: ligações marcadas como "após assistente do app"

Avaliação dos componentes
  RAG (job de recuperação e geração do Bedrock, 500 perguntas reais com verdade de referência)
    Relevância do contexto 0,86   Correção 0,88   Fidelidade 0,95
  Agente (AgentCore Evaluations em 2.000 sessões amostradas)
    Troca de plano:    sucesso 91%, média de 4,2 etapas
    Pedido de SIM:     sucesso 88%
    Visita de técnico: sucesso 63%  <- o mais baixo
```

### Métricas de negócio

```text
                                  Resultado T3   Meta
Taxa de conclusão de tarefas      74%            70%
Satisfação do usuário (% de joinhas) 81%         80%
Custo por interação               0,11           0,15
Taxa de escalonamento             19%            20%
Ligações evitadas (est.)          96.000         80.000
Custo de agente dessas ligações evitadas a 4,50 cada: 432.000
Custo total do assistente no T3 (410.000 x 0,11): 45.100
```

### Encontrando a etapa fraca

As visitas de técnico são as que mais falham. Os traces mostram que o agente chama `book_visit` antes de verificar se o endereço do cliente está em área coberta, recebe um erro e desiste. Isso é um problema de engenharia de tarefas, e não do modelo. A correção é uma mudança no fluxo: sempre chamar `check_coverage` primeiro e, se falhar, oferecer um retorno de ligação. Depois da mudança, uma nova execução do AgentCore Evaluations em sessões novas mostra a taxa de sucesso das visitas de técnico subindo.

### Relatando à diretoria

O relatório tem três linhas: o assistente conclui três de cada quatro tarefas sem um humano, os clientes avaliam positivamente e ele custa cerca de um décimo do que as ligações evitadas custariam. Ele também lista o fluxo fraco e a correção em andamento.

:::predict Qual problema a pessoa responsável pelo produto deve priorizar após analisar os resultados trimestrais do assistente?
Evidência: o sucesso no agendamento de visitas de técnicos é de 63 por cento, abaixo da alteração de plano, com 91 por cento, e do pedido de cartão SIM, com 88 por cento; os rastros mostram que o agendamento é tentado antes da verificação de cobertura e, em seguida, a ferramenta retorna um erro. Corrija a ordem do fluxo de trabalho para verificar a cobertura primeiro e defina uma resposta segura quando o endereço estiver fora da área de atendimento. Depois, execute novamente a avaliação por amostragem e compare o sucesso no agendamento de visitas de técnicos, a taxa de encaminhamento, a conclusão da tarefa e o custo por interação. Não deduza o sucesso apenas pela pontuação de qualidade da resposta do modelo. Um rastro pode identificar a etapa com falha, enquanto as métricas comerciais mostram se a alteração melhorou a tarefa do cliente e permaneceu dentro das metas de custo. Mantenha o resultado original como referência e confirme que a amostra de acompanhamento inclui endereços dentro e fora da área de atendimento.
:::

:::warning Armadilhas comuns
- **Medir apenas a qualidade do modelo.** Recuperação, ferramentas e desenho do fluxo causam muitas falhas.
- **Julgar o RAG só pela resposta.** Se a recuperação está errada, uma resposta fluente continua errada. Meça a recuperação separadamente.
- **Ignorar o custo por interação.** Um assistente que resolve tarefas, mas custa mais do que um atendente humano, não atende ao objetivo.
- **Não ter traces.** Sem traces em nível de etapa, você não vê onde os agentes falham.
- **Avaliação pontual.** O comportamento em produção muda com novos conteúdos, ferramentas e usuários; revise com periodicidade.
:::

:::exam-lens Foco do exame
- Explique como avaliar RAG (recuperação e geração), agentes (sucesso da tarefa, uso de ferramentas, segurança) e fluxos de trabalho (por etapa e de ponta a ponta).
- Reconheça os tipos de avaliação de RAG do Bedrock: somente recuperação, e recuperação e geração.
- Julgue se um FM atende aos objetivos de negócio por meio de produtividade, engajamento e engenharia de tarefas.
- Use métricas de alinhamento: taxa de conclusão de tarefas, satisfação do usuário e custo por interação.
:::

## Resumo

- Uma aplicação com FM é avaliada componente por componente e de ponta a ponta.
- O RAG precisa de métricas de recuperação e de geração; o Bedrock oferece suporte aos dois tipos de job.
- Agentes são julgados por sucesso da tarefa, escolha de ferramentas, eficiência e permanência na política; os traces mostram onde falham.
- O alinhamento com o negócio aparece na taxa de conclusão de tarefas, na satisfação, no custo por interação e na taxa de escalonamento.
- Muitas falhas se corrigem com um desenho de tarefa melhor, e não com um modelo maior.
