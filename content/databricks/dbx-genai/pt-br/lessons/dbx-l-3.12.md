---
id: dbx-l-3.12
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.12
lang: pt-br
title: Comparar fases de avaliação e monitoramento do ciclo de vida GenAI
summary: A avaliação prova uma versão em dados rotulados antes do lançamento. O monitoramento observa comportamento lançado sob tráfego ao vivo
  descontrolado. A prova offline expira quando corpus, tráfego ou mundo mudam. Pontuadores compartilhados mantêm resultados de fases comparáveis
  sem mesclá-los. Descobertas de monitoramento se tornam o próximo conjunto de dados de avaliação.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
  title: Set up production monitoring (Databricks docs)
  checked: 2026-12-10
  expect:
  - production monitoring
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
Uma revisão de lançamento mistura dois relatórios. Um mostra pontuações de conjunto rotulado de antes do lançamento comparando versões de prompt. O outro mostra qualidade de tráfego ao vivo amostrada de traces de produção, latência e gasto em tokens em tendência de alta após uma atualização de corpus. Um gerente pergunta por que ambos os relatórios existem se a avaliação já aprovou o lançamento. O engenheiro deve separar a fase de avaliação da fase de monitoramento e declarar o que cada uma prova.
:::

## O que você precisa saber

### A avaliação prova prontidão antes do lançamento

A avaliação executa experimentos controlados em conjuntos rotulados de dados antes de lançamento ou promoção. Entradas são fixas, comportamento esperado é conhecido e mudanças são isoladas uma variável de cada vez. Sua prova carrega um escopo de versão: esta combinação de prompt, modelo, índice e código atingiu estes limites nestas amostras. A avaliação responde à pergunta esta versão deve ser lançada? É por isso que artefatos de avaliação incluem versões de conjuntos de dados e configurações de pontuadores ao lado das pontuações. Enunciados de exame que descrevem comparações antes do lançamento, conjuntos rotulados ou portões de limites pertencem à avaliação. Opções que movem essas atividades para depois do lançamento, ou que chamam dashboards ao vivo de evidência pré-lançamento, confundem as fases de propósito.

### O monitoramento observa comportamento após o lançamento

O monitoramento observa tráfego de produção por traces, registros de inferência, amostragem de qualidade, latência, erros e sinais de custo. Entradas são descontroladas e expectativas são estatísticas, e não exatas, porque usuários ao vivo fazem perguntas sem roteiro contra um corpus em mudança. O monitoramento responde à pergunta a versão lançada ainda se comporta bem, e o mundo ao redor dela está mudando? A atualização de corpus no cenário é uma descoberta de monitoramento, e não uma falha de avaliação, porque a avaliação delimitou corretamente sua prova ao corpus que testou. Enunciados que mencionam deriva, incidentes ao vivo, tendências de gasto ou qualidade amostrada de produção pertencem ao monitoramento, e a resposta correta nomeia o sinal de produção que detectou a mudança.

### As fases compartilham pontuadores, mas não conclusões

Um bom desenho de ciclo de vida reusa os mesmos pontuadores e formatos de trace nas duas fases, para uma queda de qualidade em produção ser comparável com a pontuação offline que justificou o lançamento. Maquinário compartilhado não mescla as conclusões. Um passe offline nunca garante comportamento de produção sob tráfego novo, e uma semana calma de produção nunca prova que a próxima versão candidata é melhor. Manter explícito o limite de fase evita dois erros: lançar por vibrações de monitoramento sem avaliação controlada, e relaxar após avaliação como se a prova fosse permanente. Opções de exame frequentemente trocam os verbos, e a troca é o sinal.

### O feedback flui do monitoramento para a avaliação

Traces de produção que surpreendem a equipe se tornam novas amostras rotuladas de avaliação após revisão humana. O monitoramento encontra as perguntas, falhas e comportamentos que o conjunto original de dados perdeu. A avaliação prova então correções contra um conjunto expandido antes do próximo lançamento. Esse ciclo é o ciclo de vida em uma frase: avalie para lançar, monitore para aprender, avalie outra vez para corrigir. Sinais de custo e latência entram no ciclo porque uma correção de qualidade que dobra gasto em tokens precisa de uma decisão monitorada, e não de uma regressão silenciosa. Cenários que terminam com relatos de usuários de respostas erradas esperam que você roteie esses relatos para amostras de monitoramento e depois para o próximo conjunto de avaliação.

## Como funciona na prática

O exemplo codifica o limite de fase como duas funções com entradas diferentes. A avaliação recebe dados rotulados e uma versão, o monitoramento recebe traces ao vivo ao longo do tempo.

```python
def evaluate_version(labelled_set, scorers):
    # Pre-release: fixed inputs, known expectations, threshold decision.
    return {'phase': 'evaluation', 'inputs': 'labelled', 'decision': 'ship or hold'}

def monitor_live(traces, scorers):
    # Post-release: sampled live traces, drift and cost signals.
    return {'phase': 'monitoring', 'inputs': 'production', 'decision': 'stay or investigate'}
```

As funções parecem similares porque o maquinário de pontuadores é compartilhado. Seus contratos diferem em tudo que importa: fonte de entrada, conhecimento de expectativa, momento relativo ao lançamento e decisão que cada um apoia. No cenário, o relatório pré-lançamento prova a combinação lançada em seu conjunto rotulado, enquanto o relatório de produção detecta que uma mudança de corpus alterou o comportamento ao vivo depois. Ambos os relatórios podem estar corretos ao mesmo tempo. Um gerente que pergunta por que monitoramento existe após avaliação aprovada detectou o limite, e a resposta é que prova de avaliação expira quando o mundo muda. Nomeie a fase, suas entradas e sua decisão, e perguntas de ciclo de vida no exame se resolvem rápido.

Confusão de fase frequentemente se esconde em decks de slides que mesclam pontuações offline e gráficos ao vivo em uma única história de sucesso. Separe os artefatos fisicamente: relatórios de avaliação carregam versões de conjunto de dados e pontuador com decisões de limites, enquanto relatórios de monitoramento carregam janelas de tempo, segmentos de tráfego e tendências alinhadas à mudança. Um slide combinado convida o público a tratar um passe offline como garantia ao vivo, que expira silenciosamente quando corpora ou tráfego mudam. Manter artefatos distintos força a conversa de expiração em cada revisão de lançamento. O exame codifica essa confusão misturando tipos de relatório em um enunciado. Nomear fase, entradas e decisão de cada artefato é o jeito mais rápido de desembaraçá-lo corretamente sob pressão de tempo.

### Comparação

| Dimensão | Fase de avaliação | Fase de monitoramento |
| --- | --- | --- |
| Momento | Antes de lançamento ou promoção | Após lançamento, continuamente |
| Entradas | Conjuntos rotulados de dados com expectativas conhecidas | Traces ao vivo de produção e sinais de uso |
| Decisão apoiada | Lançar, segurar ou comparar versões | Permanecer, investigar ou fazer rollback |
| Falha descoberta | Defeitos de versão candidata | Deriva, incidentes, custo e mudança de tráfego |

Pontuadores compartilhados não mesclam fases. A prova de avaliação é delimitada à sua versão e conjunto de dados.

Um candidato passa em um teste offline composto por perguntas do trimestre passado. Em produção, clientes começam a perguntar sobre um produto novo que nunca apareceu no conjunto de teste. Compare amostras de perguntas reais com as categorias de avaliação e meça a frequência com que o produto novo aparece. Peça aos revisores que rotulem uma seleção representativa e acrescente um subconjunto separado à próxima avaliação. Preserve o conjunto anterior para que a equipe ainda possa detectar regressões em produtos conhecidos.

:::predict Antes do lançamento, um conjunto rotulado compara versões de prompt; depois de uma atualização do corpus, rastreamentos de produção mostram aumento de latência e gasto de tokens. Por que a revisão de lançamento deve manter os dois relatórios?
A avaliação rotulada apoia uma decisão antes do lançamento: comparar, reter ou publicar, com base em expectativas conhecidas. O monitoramento de produção mostra alterações, deriva, incidentes, latência e custo no uso real. Use esses sinais para investigar ou reverter e acrescente falhas confirmadas à avaliação de regressão.
:::

:::warning Armadilhas comuns
- Tratar um passe pré-lançamento como garantia permanente sob tráfego de produção em mudança.
- Chamar observação ao vivo de dashboard de avaliação da próxima versão candidata.
- Usar pontuadores diferentes offline e online para quedas não poderem ser comparadas.
- Ignorar sinais de custo e latência porque pontuações de qualidade passaram na avaliação.
- Não rotear traces surpreendentes de produção de volta a conjuntos rotulados de avaliação.
:::

:::exam-lens Foco do exame
- Coloque experimentos rotulados pré-lançamento em avaliação e sinais ao vivo em monitoramento.
- Declare a decisão que cada fase apoia e o escopo de versão de sua prova.
- Reuse pontuadores e formatos de trace entre fases sem mesclar conclusões.
- Feche o ciclo promovendo falhas de produção revisadas a conjuntos de avaliação.
:::

## Resumo

- A avaliação prova uma versão em dados rotulados antes do lançamento.
- O monitoramento observa comportamento lançado sob tráfego ao vivo descontrolado.
- A prova offline expira quando corpus, tráfego ou mundo mudam.
- Pontuadores compartilhados mantêm resultados de fases comparáveis sem mesclá-los.
- Descobertas de monitoramento se tornam o próximo conjunto de dados de avaliação.
