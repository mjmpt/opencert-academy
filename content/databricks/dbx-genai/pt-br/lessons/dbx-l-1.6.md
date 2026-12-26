---
id: dbx-l-1.6
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-1.6
lang: pt-br
title: Escolher construtores Agent Bricks para um problema
summary: Knowledge Assistant responde conversacionalmente a partir de um corpus com citações. Um supervisor coordena subagentes especializados
  e ferramentas sob um único coordenador. Information Extraction retorna campos estruturados contra um esquema definido. Formato da saída, necessidades
  de coordenação e necessidades de esquema decidem o construtor. A documentação atual rotula alguns construtores como legados, o que o planejamento
  deve respeitar.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/concepts
  title: What is Agent Bricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - What is Agent Bricks?
  - MLflow Tracing
- url: https://docs.databricks.com/aws/en/agents/agent-bricks/knowledge-assistant
  title: Knowledge Assistant (Databricks docs)
  checked: 2026-12-10
  expect:
  - Knowledge Assistant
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
Uma equipe de plataforma analisa três pedidos. O suporte quer um chatbot que responda a partir de um conjunto de manuais e cite as fontes. As operações querem um coordenador que roteie perguntas para um agente de dados, um agente de documentos e uma ferramenta de busca, e depois combine seus resultados. O financeiro quer campos estruturados extraídos de milhares de PDFs de fornecedores com um esquema definido. A equipe deve decidir qual construtor Agent Bricks serve a cada pedido e qual pedido não deve usar um construtor de baixo código.
:::

## O que você precisa saber

### Agent Bricks é uma família de construtores, e não uma ferramenta única

O exame nomeia três construtores com trabalhos distintos. Knowledge Assistant constrói um chatbot sobre documentos que responde perguntas a partir de um corpus, no estilo de recuperação aumentada. O construtor supervisor multiagente coordena subagentes especializados e ferramentas sob um único coordenador. Information Extraction extrai campos estruturados de documentos não estruturados contra um esquema que o construtor define. Selecionar entre eles começa pelo formato da saída. Uma resposta conversacional com fontes aponta para Knowledge Assistant. Uma resposta combinada montada por especialistas aponta para o padrão supervisor. Uma tabela de campos extraídos aponta para Information Extraction. Familiaridade com a marca nunca deve prevalecer sobre o formato da saída.

### A documentação atual rotula alguns construtores como legados

A documentação do Databricks hoje apresenta alguns desses construtores como ofertas legadas e orienta novos trabalhos para abordagens de agente mais recentes, incluindo agentes baseados em código e Genie Agents. O objetivo do exame ainda testa as distinções clássicas entre Knowledge Assistant, o supervisor multiagente e Information Extraction, então você deve aprender as distinções sabendo que elas podem ser rotuladas como legadas na documentação atual. Em um cenário, o status legado por si só não é o fato decisivo, a menos que o enunciado pergunte sobre a direção de novo desenvolvimento. Os fatos decisivos continuam sendo o formato da saída, a necessidade de coordenação entre especialistas e se a extração contra um esquema é todo o trabalho. Mantenha as duas verdades ao mesmo tempo: vocabulário de exame para a distinção, rótulos atuais para o planejamento real.

### Os construtores servem a problemas delimitados com entradas conhecidas

Cada construtor funciona melhor quando suas entradas são bem delimitadas. Knowledge Assistant precisa de um corpus de documentos definido e se beneficia de tabelas de origem governadas no Unity Catalog. Um supervisor precisa de subagentes nomeados com escopos e descrições claros para que as decisões de roteamento sejam inteligíveis. Information Extraction precisa de um esquema, de documentos representativos e de tolerância para revisar extrações de baixa confiança. Quando um pedido não tem nenhum desses limites, como negociação livre entre sistemas desconhecidos, código personalizado em uma estrutura de agentes é a opção honesta. Opções de exame que forçam um construtor em um problema sem limites, ou que entregam um trabalho delimitado de extração a um construtor geral de chatbot, são as armadilhas deste objetivo.

### Decida pela saída, pela coordenação e pelas necessidades de revisão

Três perguntas resolvem a maioria das seleções. Primeiro, que artefato deve existir no fim: uma resposta de chat citada, uma resposta coordenada por vários especialistas ou um conjunto de dados estruturado. Segundo, vários especialistas precisam ser coordenados e, se sim, quem delega para quem. Terceiro, como uma pessoa revisará resultados limítrofes, o que para extração significa amostrar linhas de baixa confiança e para assistentes significa testar perguntas descobertas. Responda às três e a escolha do construtor costuma se fazer sozinha. Para o pedido do financeiro, a saída é um conjunto de dados e a revisão por confiança é natural, então Information Extraction serve. Para o suporte, a conversa citada serve a Knowledge Assistant. Para as operações, a delegação entre especialistas serve ao padrão supervisor, desde que os subagentes existam e estejam bem descritos.

## Como funciona na prática

O exemplo codifica a seleção de três perguntas como uma função pequena de decisão. A função é um auxílio didático, e não uma API do Databricks, e existe para tornar explícito o teste do formato da saída.

```python
def choose_builder(output_shape, needs_coordination, needs_schema):
    if needs_schema:
        return "information extraction"
    if needs_coordination:
        return "multiagent supervisor"
    if output_shape == "cited chat answer":
        return "knowledge assistant"
    return "custom code agent"
```

Execute mentalmente os três pedidos do cenário pela função. O financeiro precisa de um esquema, então a extração vence mesmo que o chat pareça familiar. As operações precisam de coordenação entre especialistas, então o padrão supervisor vence mesmo que cada especialista possa ser um Knowledge Assistant ou um agente de dados. O suporte precisa de uma resposta de chat citada sobre manuais, então Knowledge Assistant serve. A alternativa também importa: um pedido sem limites retorna código personalizado, o que lembra que construtores são para problemas delimitados. No exame, trabalhe as três perguntas em ordem e deixe o primeiro sim decidir, porque necessidades de esquema e coordenação são sinais mais fortes do que uma interface de chat.

A decisão do construtor também tem uma dimensão de manutenção que vale declarar na seleção. Um construtor de baixo código ainda produz um sistema de produção governado com documentos para atualizar, prompts para manter e saídas para monitorar, então atribua um dono ao corpus ou esquema por trás do construtor desde a primeira semana. Equipes que escolhem um construtor para evitar propriedade descobrem que a propriedade mudou de lugar, em vez de desaparecer, geralmente para documentos desatualizados ou esquemas sem revisão. Registrar o dono ao lado da decisão de seleção, junto com o ciclo de revisão para perguntas descobertas e linhas de baixa confiança, transforma uma escolha de construtor em um plano de serviço operável. Enunciados de exame ocasionalmente codificam ausência de dono como ninguém atualiza os documentos após o lançamento, o que aponta de volta para este momento de seleção.

### Comparação

| Construtor | Formato da saída | Sinal de melhor encaixe |
| --- | --- | --- |
| Knowledge Assistant | Respostas conversacionais citadas | Perguntas sobre um corpus de documentos definido |
| Supervisor multiagente | Resposta combinada de especialistas | Roteamento e delegação entre subagentes distintos |
| Information Extraction | Campos estruturados por documento | Um esquema definido aplicado em volume |
| Código personalizado | O que o código definir | Lógica sem limites ou integrações incomuns |

O formato da saída prevalece sobre a familiaridade com a interface. Uma janela de chat não transforma trabalho de extração em trabalho de chatbot.

:::predict O suporte precisa de respostas citadas com base em manuais, Operações precisa encaminhar perguntas a especialistas de dados e documentos, e Finanças precisa extrair campos de milhares de PDFs de fornecedores conforme um esquema. Como os construtores devem ser associados a essas saídas distintas?
Use Knowledge Assistant para respostas citadas baseadas no corpus, um supervisor Multiagent para encaminhar e combinar resultados de especialistas e Information Extraction para campos definidos por esquema em grande volume. Considere código personalizado somente quando a lógica ou as integrações necessárias não couberem nesses formatos.
:::

```oca-lab
{
  "id": "dbx-genai-1-6-builder-choice",
  "type": "branch",
  "title": "Associe o construtor ao formato da resposta",
  "start": "support",
  "nodes": {
    "support": {
      "prompt": "O suporte quer respostas conversacionais com citações a partir de um corpus definido de manuais. Operações precisa encaminhar perguntas a especialistas de dados e documentos. Qual construtor atende ao pedido do suporte?",
      "choices": [
        {
          "label": "Use Information Extraction porque os manuais têm títulos estruturados.",
          "verdict": "avoid",
          "outcome": "O construtor escolhido não corresponde à saída conversacional com citações",
          "explain": "Information Extraction destina-se a campos definidos por documento. O suporte precisa de respostas conversacionais fundamentadas em um corpus documental, com citações."
        },
        {
          "label": "Escolha Knowledge Assistant para respostas conversacionais citadas com base no corpus.",
          "verdict": "best",
          "outcome": "O construtor corresponde ao formato de entrada e saída do suporte",
          "explain": "O pedido é responder a perguntas sobre um corpus definido com citações. Esse é o uso de Knowledge Assistant descrito para esse caso.",
          "next": "operations"
        }
      ]
    },
    "operations": {
      "prompt": "Operações precisa encaminhar perguntas a especialistas distintos de dados e documentos e combinar os resultados. Qual construtor a equipe de plataforma deve avaliar?",
      "choices": [
        {
          "label": "Use Information Extraction para criar um conjunto fixo de campos a partir de cada pergunta.",
          "verdict": "avoid",
          "outcome": "A extração de campos não coordena os agentes solicitados",
          "explain": "Operações precisa de encaminhamento e combinação de resultados, não de campos estruturados por documento. O construtor deve atender a esse requisito de orquestração."
        },
        {
          "label": "Use um supervisor Multiagent com responsabilidade, fontes e permissões claras para cada subagente.",
          "verdict": "best",
          "outcome": "O construtor dá suporte ao encaminhamento e à delegação de trabalho especializado",
          "explain": "O pedido exige coordenação entre especialistas distintos. As descrições e os limites de acesso precisam deixar cada delegação clara."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Escolher um construtor pelo reconhecimento do nome em vez do formato da saída e das necessidades de coordenação.
- Usar um construtor conversacional para um trabalho de extração por esquema que deve retornar um conjunto de dados.
- Construir um supervisor antes de existirem os subagentes especialistas e suas descrições.
- Forçar um construtor de baixo código em lógica sem limites que precisa de código personalizado.
- Ignorar os rótulos atuais de legado e ao mesmo tempo recusar aprender as distinções do exame.
:::

:::exam-lens Foco do exame
- Distinga Knowledge Assistant, supervisor e Information Extraction pelo formato da saída.
- Use necessidades de esquema e necessidades de coordenação como os sinais mais fortes de seleção.
- Note que a documentação atual pode rotular esses construtores como legados enquanto o exame ainda testa as distinções.
- Reserve código personalizado para problemas sem limites que nenhum construtor delimitado atende.
:::

## Resumo

- Knowledge Assistant responde conversacionalmente a partir de um corpus com citações.
- Um supervisor coordena subagentes especializados e ferramentas sob um único coordenador.
- Information Extraction retorna campos estruturados contra um esquema definido.
- Formato da saída, necessidades de coordenação e necessidades de esquema decidem o construtor.
- A documentação atual rotula alguns construtores como legados, o que o planejamento deve respeitar.
