---
id: dbx-l-3.11
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.11
lang: pt-br
title: Usar MLflow e a estrutura de agentes para sistemas agênticos
summary: Código agêntico precisa de tracing desde a primeira execução para ser depurável. Um contrato de entrada permite a um único código servir
  notebooks e endpoints. Pontuadores de avaliação consomem os traces que o desenvolvimento já produziu. O registro transforma código de agente
  em uma versão implantável governada. Traces, contratos ou registro ausentes são falhas nomeadas de desenvolvimento.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/
  title: Develop agents on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - Agent Bricks
  - MLflow Tracing
- url: https://docs.databricks.com/aws/en/mlflow3/genai/tracing/overview
  title: MLflow Tracing overview (Databricks docs)
  checked: 2026-12-10
  expect:
  - MLflow Tracing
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
Uma equipe constrói um agente de suporte que usa ferramentas em código, e não com um construtor de baixo código. O agente chama um modelo, um recuperador e duas funções Unity Catalog, e deve ser depurável, avaliável e implantável. O responsável pergunta como MLflow e as peças da estrutura de agentes do Databricks se encaixam durante o desenvolvimento, para o agente não ser uma demonstração em notebook que não pode ser rastreada nem promovida.
:::

## O que você precisa saber

### O desenvolvimento precisa de tracing desde a primeira execução

Código agêntico ramifica e chama ferramentas dinamicamente, então texto final sozinho não pode explicar o comportamento. O tracing do MLflow registra spans para chamadas de modelo, chamadas de recuperador e execuções de ferramentas, dando ao desenvolvedor uma árvore de etapas para cada execução. Habilitar autologging de framework, como a integração LangChain, ou instrumentar os padrões da estrutura de agentes do Databricks, deve acontecer na primeira versão funcionante. Adaptar observabilidade depois que o comportamento é ajustado significa que a evidência de ajuste nunca foi registrada. Enunciados de exame que descrevem um agente que não pode ser depurado apontam para tracing ausente. O hábito corretivo é traces ligados desde o dia um, armazenados no experimento que acompanha as versões do agente.

### O padrão de estrutura de agentes separa comportamento de serviço

O desenvolvimento de agentes do Databricks espera um ponto de entrada de aplicação que a estrutura pode servir, comumente uma função estilo predict ou uma interface estilo ResponsesAgent dependendo do padrão em uso, envolvida para Model Serving ou Agent Runtime poder invocá-la. Manter a lógica de negócio atrás desse contrato de entrada permite ao mesmo agente executar em avaliação em notebook e atrás de um endpoint de serviço sem reescrita. Definições de ferramentas, modelos de prompt e nomes de endpoints de modelo permanecem como configuração que o ponto de entrada lê. Enunciados que descrevem reescrever o agente para implantação descrevem um contrato de entrada ausente. Nomeie o contrato primeiro e depois implemente comportamento dentro dele.

### A avaliação consome os mesmos traces que o desenvolvimento produziu

A avaliação GenAI do MLflow executa o agente em um conjunto rotulado de dados, captura traces e aplica pontuadores a esses traces. Como tracing de desenvolvimento e tracing de avaliação compartilham formato, um trace de falha em produção pode se tornar uma amostra de avaliação sem tradução. Essa continuidade é razão pela qual a disciplina de tracing precede a disciplina de avaliação na ordem do domínio. Um agente construído sem tracing não pode ser avaliado propriamente, apenas amostrado quanto à qualidade do texto final. Opções de exame que propõem avaliação por adivinhação de prompt, sem traces, perdem o mecanismo que a plataforma fornece e a evidência que ele preserva. Construa o hábito de trace e então a avaliação vira rotina.

### Promoção move versões registradas, e não notebooks

Quando o agente está pronto, o artefato de código é registrado e publicado por mecanismos de modelo do MLflow, com sua assinatura, dependências e exemplos de entrada, e depois servido a partir da versão registrada. O registro no Unity Catalog governa quem pode implantar e chamar. Arquivos de notebook são superfícies de desenvolvimento, e não artefatos de lançamento. Essa disciplina de promoção espelha o domínio quatro e é declarada aqui porque sistemas agênticos frequentemente a pulam sob pressão de demonstração. Um enunciado que descreve um notebook copiado à mão implantado em produção perdeu registro, assinatura e serviço a partir de um artefato versionado, e essa cadeia ausente é a falha avaliada.

## Como funciona na prática

O exemplo habilita autologging LangChain, define um experimento Databricks e executa um formato de cadeia estilo chamada de ferramentas. Um agente completo adiciona definições de ferramentas atrás do mesmo regime de tracing.

```python
import mlflow
from langchain_openai import ChatOpenAI
from langchain_core.tools import tool
from langgraph.prebuilt import create_react_agent

mlflow.set_tracking_uri('databricks')
mlflow.set_experiment('/Shared/support-agent')
mlflow.langchain.autolog()

@tool
def lookup_warranty(serial: str) -> str:
    'Return warranty status for a serial number.'
    return 'in warranty'

agent = create_react_agent(ChatOpenAI(model='gpt-4o-mini'), [lookup_warranty])
result = agent.invoke({'messages': [{'role': 'user', 'content': 'Is AB123 covered?'}]})
```

Foque no regime em vez do nome específico de modelo, que uma implantação Databricks substituiria por um wrapper de endpoint da plataforma. O autologging é ligado antes de o agente executar, o caminho do experimento é explícito e a ferramenta é uma função tipada que a estrutura pode chamar e traçar. Cada execução deixa, portanto, uma árvore de spans mostrando a decisão do modelo, a chamada de ferramenta com seus argumentos e a mensagem final. Esses traces alimentam avaliação e diagnóstico de incidentes sem nova instrumentação. Em revisão de desenho, pergunte três coisas a qualquer proposta agêntica: onde estão os traces, onde está o contrato de entrada e qual versão registrada servirá. Perder qualquer resposta é uma lacuna no plano de desenvolvimento que o exame espera que você nomeie.

Testes de contrato de entrada merecem um lugar ao lado de testes de comportamento do agente. Chame o ponto de entrada de serviço com entradas em formato de assinatura em um notebook, confirme que traces de ferramentas aparecem e só então julgue a qualidade da resposta. Falhas de contrato como nomes de campos errados ou saídas não serializáveis aparecem imediatamente nessa chamada, enquanto demonstrações de ponta a ponta em torno de funções internas pulam a costura que a produção usará. Mantenha um teste rápido de contrato no pipeline para cada versão de agente. Enunciados de exame que descrevem agentes que funcionam em notebooks e falham em endpoints normalmente remontam a um contrato de entrada não testado. Provar a costura cedo converte uma surpresa de implantação em uma observação de desenvolvimento com correção barata.

### Comparação

| Preocupação de desenvolvimento | Hábito de framework | Evidência produzida |
| --- | --- | --- |
| Depurar comportamento dinâmico | Tracing do MLflow desde a primeira execução | Árvore de spans por execução de agente |
| Servir o mesmo código | Contrato de entrada que a estrutura pode invocar | Paridade notebook e endpoint |
| Avaliar o agente | Pontuadores sobre traces capturados | Pontuações rotuladas ligadas a versões |
| Promover com segurança | Versão registrada servida, e não um notebook | Artefato implantável governado |

Tracing, contrato de entrada, avaliação e registro formam um único regime de desenvolvimento para código agêntico.

Um agente de suporte cita o manual correto, mas informa a data de substituição errada. Abra o rastro dessa solicitação e localize a primeira etapa que contém a data incorreta. Uma resposta correta da ferramenta seguida de uma resposta final incorreta direciona a revisão à síntese. Um argumento errado para a ferramenta aponta para uma decisão anterior. Salve a referência do rastro junto com o caso de teste corrigido.

:::predict Um agente chama um modelo, um componente de recuperação e duas funções do Unity Catalog, mas uma execução com falha mostra apenas um erro final e não pode ser avaliada por versão. O que a equipe deve acrescentar ao caminho de desenvolvimento e lançamento?
Use o rastreamento do MLflow e o contrato de entrada do framework de agentes Databricks para capturar os trechos de execução dos componentes, entradas, saídas e falhas. Avalie os rastreamentos capturados com avaliadores vinculados às versões e sirva o mesmo artefato registrado, em vez de depender apenas do comportamento no notebook.
:::

:::warning Armadilhas comuns
- Construir um agente sem tracing e depois adivinhar falhas pelo texto final.
- Reescrever lógica do agente para implantação em vez de servir atrás de um contrato de entrada.
- Avaliar apenas respostas finais, sem traces para pontuadores consumirem.
- Promover uma cópia de notebook em vez de uma versão registrada de modelo.
- Esconder definições de ferramentas e endpoints como literais espalhados, em vez de configuração.
:::

:::exam-lens Foco do exame
- Habilite tracing do MLflow para execuções agênticas desde a primeira versão funcionante.
- Implemente comportamento atrás de um contrato de entrada de framework que o serviço possa invocar.
- Reuse traces de desenvolvimento como evidência de avaliação e de incidentes.
- Promova versões registradas com assinaturas e dependências, e não notebooks.
:::

## Resumo

- Código agêntico precisa de tracing desde a primeira execução para ser depurável.
- Um contrato de entrada permite a um único código servir notebooks e endpoints.
- Pontuadores de avaliação consomem os traces que o desenvolvimento já produziu.
- O registro transforma código de agente em uma versão implantável governada.
- Traces, contratos ou registro ausentes são falhas nomeadas de desenvolvimento.
