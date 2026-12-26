---
id: dbx-l-6.2
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.2
lang: pt-br
title: Selecionar métricas-chave para monitorar em um cenário específico de implantação de LLM
summary: Métricas de monitoramento combinam com promessas e decisões de implantação. Qualidade de produção amostrada usa pontuadores de avaliação
  em traces ao vivo. Métricas de latência de cauda e conclusão em lote protegem promessas específicas do cenário. Custo é acompanhado na unidade
  em que cada carga é consumida. Sinais de deriva acionam ciclos de avaliação por donos nomeados.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
  title: Set up production monitoring (Databricks docs)
  checked: 2026-12-10
  expect:
  - production monitoring
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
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
Três implantações compartilham um modelo de dashboard por hábito. Um assistente de chat público, um classificador em lote durante a noite e um auxiliar interno de codificação relatam o mesmo widget médio de satisfação, enquanto incidentes de latência, falhas em lote e picos de custo passam despercebidos. O engenheiro deve selecionar métricas-chave de monitoramento por cenário de implantação, combinadas às decisões que cada serviço deve apoiar.
:::

## O que você precisa saber

### Métricas seguem a decisão que cada implantação apoia

Uma métrica de monitoramento ganha coleta quando uma decisão nomeada depende dela: chamar por violação de latência, segurar promoção de prompt por queda de qualidade, reagendar um trabalho em lote por taxa de falha ou alertar o financeiro sobre gasto em tokens. Cenários de implantação diferem nessas decisões, então conjuntos de métricas diferem. Chat público prioriza latência interativa, qualidade amostrada de respostas, correção de recusas e custo por pedido. Classificação em lote prioriza conclusão de trabalhos, taxa de falha de linhas, deriva de distribuição de rótulos e custo por mil linhas. Ajuda interna de codificação prioriza aceitação e latência dentro do fluxo de trabalho do editor. Copiar um modelo único entre cenários garante pontos cegos, que o dashboard do cenário demonstra. Enunciados de exame nomeiam o formato da implantação e esperam seu conjunto de métricas, e não uma lista genérica.

### Métricas de qualidade em produção são julgamentos amostrados por pontuadores

O monitoramento em produção não pode rotular cada resposta manualmente, então traces amostrados recebem avaliações de pontuadores em uma agenda que a equipe pode pagar. O desenho de amostragem declara quais fatias de tráfego são pontuadas, quais pontuadores executam e qual limite aciona investigação. Fatias não amostradas carregam pontos cegos conhecidos que a equipe aceita explicitamente. Os mesmos pontuadores da avaliação mantêm números de produção comparáveis aos números de lançamento, conforme o domínio três. Um enunciado que descreve um serviço monitorando apenas volume de tokens escolheu visibilidade de custo em vez de visibilidade de qualidade, o que pode estar certo para um trabalho em lote estável e errado para um assistente público. Combine a intenção de amostragem com o risco do cenário.

### Métricas operacionais protegem a promessa do serviço

Percentis de latência, taxas de erro, taxas de tempo limite, saturação de fila ou capacidade e disponibilidade de endpoint medem se o serviço mantém sua promessa de responsividade. Médias escondem dor de cauda, então o pensamento por percentis do domínio três se transfere para escolhas de monitoramento. Cenários em lote substituem percentis interativos por janelas de conclusão, vazão e prazos perdidos. Métricas de custo se juntam a métricas operacionais por endpoint e classe de carga, para picos irem à equipe que pode agir. Opções de exame costumam oferecer um único número médio de satisfação para um serviço sensível a latência. Esse número não pode acionar as decisões operacionais de que o cenário precisa, e detectar o descompasso é a habilidade avaliada.

### Sinais de deriva conectam monitoramento de volta à avaliação

Deriva de distribuição de entrada, padrões de falha de recuperação e quebras de tendência de pontuadores dizem à equipe que o mundo mudou ao redor de uma versão lançada. Esses sinais acionam ciclos de avaliação com amostras rotuladas novas colhidas de traces de produção. Monitoramento sem rota de volta à avaliação vira um cemitério de dashboards. Declare os limites de acionamento e o dono que converte um sinal de deriva em tarefa de avaliação. A deriva de custo entra no mesmo ciclo quando a mistura de tráfego muda. O exame espera este ciclo fechado: métricas combinadas ao cenário, qualidade amostrada com pontuadores compartilhados, promessas operacionais medidas em percentis e deriva roteada para o próximo conjunto de avaliação.

## Como funciona na prática

O exemplo constrói conjuntos de métricas por cenário como dados. Cada conjunto nomeia a família de métricas que protege aquela promessa de implantação, substituindo o modelo compartilhado do cenário.

```python
SCENARIO_METRICS = {
    'public chat': ['p95 latency', 'sampled quality', 'refusal checks', 'cost per request'],
    'batch classification': ['completion window', 'row failures', 'label drift', 'cost per thousand rows'],
    'internal coding helper': ['editor latency', 'acceptance rate', 'error rate', 'cost per session'],
}
```

Compare as linhas com a falha do modelo compartilhado. A linha de chat público pode chamar por latência de cauda e quedas de pontuador de qualidade. A linha em lote pode chamar por prazos perdidos e linhas com falha antes de a revisão da manhã descobrir saída vazia. A linha de codificação mede aceitação dentro do editor, que um widget de satisfação nunca vê. Cada linha também nomeia sua unidade de custo, porque decisões de custo são tomadas por pedido, por mil linhas ou por sessão, dependendo de como o serviço é consumido. Quando um enunciado de exame descreve uma implantação, esboce sua linha antes de ler as opções. Opções que oferecem métricas de outro cenário, ou uma média misturada única, falham na correspondência ao cenário que este objetivo testa.

Limites de alerta precisam de exercícios de propriedade antes de incidentes reais. Execute um simulado em que uma tendência amostrada de qualidade quebra, um percentil de latência viola e um pico de custo aparece na mesma semana, e percorra cada sinal até seu dono e manual. Simulados expõem limites que ninguém observa, manuais nomeando pessoal que saiu e métricas sem decisão anexada. Corrija essas lacunas enquanto são hipotéticas. Enunciados de exame às vezes apresentam artefatos de monitoramento que existem no papel enquanto ninguém responde na prática. O hábito avaliado emparelha cada métrica com uma decisão, um dono e uma resposta ensaiada, que é o que transforma seleção de métricas combinada ao cenário em valor operacional.

### Comparação

| Cenário de implantação | Promessa a proteger | Família de métricas-chave |
| --- | --- | --- |
| Chat público interativo | Respostas responsivas, fundamentadas e seguras | Latência de cauda, qualidade amostrada, taxas de recusa e segurança, custo por pedido |
| Pontuação em lote durante a noite | Arquivos completos e corretos pela manhã | Conclusão na janela, falhas de linhas, deriva de rótulos, custo por lote |
| Ferramentas internas para desenvolvedores | Ajuda rápida dentro do fluxo de edição | Latência do editor, aceitação, erros, custo por sessão |
| Assistente executivo de relatórios | Números confiáveis em agenda | Atualidade dos dados, verificações de números, latência, custo por público |

Conjuntos de métricas são específicos do cenário porque promessas e decisões diferem por implantação.

Em um assistente de suporte, uma baixa taxa de erros pode coexistir com um número crescente de conversas abandonadas. Compare o tempo até a primeira resposta útil, a frequência de encaminhamentos e as resoluções confirmadas por categoria de solicitação. Antes de interpretar conversas mais curtas como maior eficiência, revise uma amostra de sessões abandonadas com a equipe de suporte. Compare com uma referência das mesmas horas de serviço.

:::predict Um assistente de chat público, um classificador em lote noturno e uma ferramenta de ajuda com código compartilham um único indicador de satisfação. Incidentes de latência, falhas em lote e picos de custo passam despercebidos. Que mudança de monitoramento é necessária?
Defina métricas por implantação: latência interativa, erros e segurança para o chat; conclusão, qualidade e custo para o lote; e êxito da tarefa, validade das ferramentas e segurança para a assistência de código. Mantenha sinais compartilhados quando forem úteis, mas não use uma única média para representar riscos operacionais distintos.
:::

:::warning Armadilhas comuns
- Copiar um modelo de dashboard entre implantações com promessas diferentes.
- Relatar latência média que esconde dor de cauda para usuários interativos.
- Monitorar volume de tokens sem nunca amostrar qualidade de respostas em produção.
- Ignorar métricas de conclusão e falha em lote até a revisão da manhã encontrar lacunas.
- Coletar sinais de deriva sem dono ou rota de volta à avaliação.
:::

:::exam-lens Foco do exame
- Derive métricas de monitoramento da promessa e das decisões de cada cenário de implantação.
- Amostre traces de produção com os mesmos pontuadores usados na avaliação.
- Meça promessas operacionais em percentis e por unidades de custo por carga.
- Roteie deriva e quebras de qualidade para tarefas de avaliação com donos nomeados.
:::

## Resumo

- Métricas de monitoramento combinam com promessas e decisões de implantação.
- Qualidade de produção amostrada usa pontuadores de avaliação em traces ao vivo.
- Métricas de latência de cauda e conclusão em lote protegem promessas específicas do cenário.
- Custo é acompanhado na unidade em que cada carga é consumida.
- Sinais de deriva acionam ciclos de avaliação por donos nomeados.
