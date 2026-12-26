---
id: dbx-l-6.6
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.6
lang: pt-br
title: Acompanhar um endpoint LLM ao vivo com tabelas de inferência e Agent Monitoring
summary: Tabelas de inferência fornecem evidência governada de payload para endpoints ao vivo. O Agent Monitoring interpreta tráfego amostrado
  em sinais de qualidade e operação. A economia da amostragem torna o julgamento contínuo acessível e honesto. Tendências alinhadas à versão atribuem
  quebras a lançamentos e atualizações. Propriedade de alertas transforma sinais em resposta operacional.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
  title: Set up production monitoring (Databricks docs)
  checked: 2026-12-10
  expect:
  - production monitoring
- url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
  title: Governance for model serving endpoints (Databricks docs)
  checked: 2026-12-10
  expect:
  - Enable inference tables
  - Rate limits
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
Um endpoint voltado ao cliente precisa de supervisão contínua após o lançamento. Produto quer tendências de qualidade, operações quer visibilidade de latência e erro, e conformidade quer registros de pedidos e respostas retidos sob governança. O engenheiro deve combinar tabelas de inferência para registros de payload com Agent Monitoring para sinais de qualidade e operação sobre o endpoint ao vivo.
:::

## O que você precisa saber

### Tabelas de inferência são o registro governado de payload

Habilitar tabelas de inferência em um endpoint registra pedidos e respostas em tabelas Delta gerenciadas no Unity Catalog, dando a operadores um registro consultável do que o serviço ao vivo realmente recebeu e retornou. Esse registro apoia diagnóstico de incidentes, pontuação amostral de qualidade e retenção de conformidade sob permissões de tabela. Limites de registro de payload e detalhes de esquema seguem a documentação atual de gateway, em vez de suposições, e o desenho declara retenção junto com habilitação. Enunciados de exame que descrevem evidência ao vivo ausente apontam para registro de payload não habilitado. A primeira decisão de configuração é ligar o registro com colocação governada, porque cada recurso posterior de monitoramento lê de evidência como essa.

### O Agent Monitoring transforma registros em sinais gerenciados

O Agent Monitoring constrói supervisão contínua de qualidade e operação sobre tráfego de agentes e endpoints, amostrando traces de produção, aplicando pontuadores e acompanhando latência, erros e sinais de custo com ganchos de alerta. Onde tabelas de inferência fornecem registros duráveis, o monitoramento fornece a camada gerenciada de interpretação que equipes observam em operações. A distinção importa em revisões de desenho: habilitar registros sem monitoramento deixa a interpretação para consultas ad hoc durante incidentes, enquanto monitoramento sem registros governados não tem base durável de evidência. Enunciados que perguntam como um endpoint ao vivo é acompanhado esperam as duas camadas nomeadas com seus papéis, e não uma captura de dashboard rotulada como estratégia.

### Amostragem de qualidade, e não julgamento exaustivo, cabe na economia ao vivo

Pontuar cada resposta de produção com modelos juízes costuma ser antieconômico, então o monitoramento amostra tráfego por volume, risco ou segmento e acompanha os sinais amostrados de qualidade. Regras de amostragem, conjuntos de pontuadores e limites de alerta são decisões de desenho registradas ao lado da habilitação. Payloads sensíveis em traces amostrados seguem disciplina de mascaramento e retenção do domínio cinco. Limites de alerta se conectam a donos e manuais de resposta, como avaliação de rollback ou revisão de alias de prompt. Opções de exame que propõem julgar todo o tráfego para sempre, ou monitorar nada até reclamações chegarem, falham respectivamente nos testes de economia e evidência. Amostre deliberadamente e acompanhe com honestidade.

### Operações lê tendências contra eventos de mudança

O valor do monitoramento aparece quando quebras de tendência se alinham a lançamentos, movimentos de alias de prompt, atualizações de índice e mudanças de tráfego. Dashboards devem permitir a operadores fatiar por vínculos de versão, endpoint, segmento de espaço de trabalho e tempo, unindo qualidade com latência e custo. A resposta a incidentes começa então da quebra alinhada, em vez de relatos de usuários. Essa leitura alinhada à mudança é o contraponto ao vivo das comparações por versão da avaliação no domínio três. Enunciados que descrevem queda de qualidade sem caminho de atribuição testam se o monitoramento registra os vínculos necessários para atribuir. Desenhe as fatias antes do incidente, ou a tendência é um mistério com gráficos bons.

## Como funciona na prática

O exemplo lista as camadas da pilha de monitoramento e seus papéis. Habilitação e colocação de tabelas seguem a documentação atual de gateway e monitoramento para o espaço de trabalho em uso.

```python
MONITORING_STACK = [
    {'layer': 'inference tables', 'role': 'governed request and response records'},
    {'layer': 'agent monitoring', 'role': 'sampled quality, latency, error, and cost signals'},
    {'layer': 'alert ownership', 'role': 'thresholds routed to named responders'},
]
```

Percorra os pedidos do cenário pela pilha. A conformidade recebe registros Delta governados com retenção e permissões da camada de inferência. Operações recebe tendências de latência, erro e custo fatiadas por versão da camada de monitoramento. Produto recebe tendências amostradas de qualidade com definições de pontuadores compartilhadas com a avaliação. Ninguém recebe um fluxo bruto e um desejo. No exame, quando um enunciado pergunta como um endpoint ao vivo é acompanhado, responda com camadas e papéis primeiro, amostragem e fatiamento depois e propriedade por último. Opções que nomeiam apenas um dashboard, apenas uma tabela de registros ou apenas feedback de usuários cobrem cada uma uma camada de uma resposta de três camadas e devem perder para a pilha completa.

Revisões de acompanhamento ao vivo devem fechar com um ensaio de registro de mudanças. Escolha uma janela passada de lançamento e reconstrua, apenas de tabelas de inferência e tendências de monitoramento, quais vínculos de modelo, prompt e índice serviram em cada hora e onde qualidade ou latência se moveram. Lacunas nessa reconstrução são defeitos de instrumentação a corrigir antes de o próximo incidente exigir o mesmo truque sob pressão. Equipes que podem repetir sua própria história com confiança respondem perguntas de reguladores e clientes em horas. As que não podem discutem de memória. Enunciados de exame sobre comportamento ao vivo irrastreável tratam realmente de vínculos ausentes no desenho de monitoramento. Ensaie a reconstrução até o registro contar a história sem ajuda.

### Comparação

| Camada | Papel no acompanhamento ao vivo | Falha quando ausente |
| --- | --- | --- |
| Tabelas de inferência | Registros governados de payload em tabelas Delta do Unity Catalog | Incidentes discutidos de memória, sem evidência durável |
| Agent Monitoring | Sinais amostrados de qualidade e operação com tendências | Registros existem, mas ninguém os acompanha nem alerta sobre eles |
| Amostragem e limites | Julgamento acessível com regras de alerta com dono | Julgamento completo antieconômico ou decadência silenciosa de qualidade |
| Fatiamento alinhado à mudança | Quebras atribuídas a lançamentos e atualizações | Quebras de tendência investigadas sem âncoras de atribuição |

Registros, interpretação, regras de amostragem e alinhamento à mudança formam uma única pilha de acompanhamento ao vivo.

Um painel não mostra solicitações de uma aplicação recém-implantada durante sua primeira hora. O responsável pela aplicação tem três IDs de resposta bem-sucedidos. Compare o nome do endpoint e a hora da implantação com a configuração do monitoramento. Procure os identificadores nos registros de inferência aprovados e verifique a hora da ingestão mais recente. Um atraso no registro pode fazer um endpoint funcional parecer ocioso. Se os registros estiverem presentes, mas o gráfico estiver vazio, verifique o filtro de versão e o fuso horário do gráfico. Mantenha o intervalo marcado como incompleto até explicar a discrepância. Registre uma solicitação conhecida e a hora em que ela ficou visível para fornecer uma referência medida ao próximo operador.

:::predict Após o lançamento, o produto precisa acompanhar tendências de qualidade, operações precisa enxergar latência e erros, e conformidade exige registros governados de solicitações e respostas. Que projeto de monitoramento deve atender a essas necessidades?
Combine tabelas de inferência e Agent Monitoring com regras de acesso e retenção de escopo restrito. Acompanhe sinais de qualidade e operacionais no tráfego real, verifique a governança dos registros e defina responsáveis e limites de resposta. O monitoramento em produção complementa a avaliação pré-lançamento, não a substitui.
:::

:::warning Armadilhas comuns
- Habilitar registros de payload sem interpretação de monitoramento ou propriedade de alertas.
- Prometer julgar cada resposta ao vivo independentemente da economia de pontuadores.
- Reter registros de inferência sem governança, retenção ou disciplina de mascaramento.
- Fatiar tendências sem vínculos de versão, bloqueando atribuição de mudanças.
- Tratar reclamações de usuários como o sistema de monitoramento de registro.
:::

:::exam-lens Foco do exame
- Habilite tabelas de inferência para registros governados de pedidos e respostas ao vivo.
- Sobreponha sinais de qualidade e operação do Agent Monitoring a esses registros.
- Amostre tráfego deliberadamente com pontuadores compartilhados e limites de alerta com dono.
- Fatie tendências por versão e eventos de mudança para atribuição de incidentes.
:::

## Resumo

- Tabelas de inferência fornecem evidência governada de payload para endpoints ao vivo.
- O Agent Monitoring interpreta tráfego amostrado em sinais de qualidade e operação.
- A economia da amostragem torna o julgamento contínuo acessível e honesto.
- Tendências alinhadas à versão atribuem quebras a lançamentos e atualizações.
- Propriedade de alertas transforma sinais em resposta operacional.
