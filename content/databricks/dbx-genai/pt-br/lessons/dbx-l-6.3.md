---
id: dbx-l-6.3
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.3
lang: pt-br
title: Avaliar desempenho de agentes com pontuação e tracing do MLflow
summary: Falhas de agentes vivem em etapas que respostas finais escondem. Traces do MLflow tornam escolhas e argumentos de ferramentas evidência
  inspecionável. Pontuadores de desfecho, trajetória e etapa capturam classes diferentes de falha. A avaliação executa o agente, captura traces
  e pontua por versão. Traces de incidentes se tornam casos de regressão com expectativas de trajetória.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/tracing/overview
  title: MLflow Tracing overview (Databricks docs)
  checked: 2026-12-10
  expect:
  - MLflow Tracing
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
Um agente de suporte baseado em ferramentas se comporta de forma inconsistente diante da mesma pergunta. Respostas finais às vezes citam a ferramenta de garantia, às vezes a pulam e às vezes a chamam com um número de série malformado. A equipe precisa de avaliação no nível do agente, e não apenas pontuação de respostas. O engenheiro deve usar traces do MLflow para observar cada etapa e pontuadores para avaliar comportamento em um conjunto rotulado de agentes.
:::

## O que você precisa saber

### Traces expõem comportamento de etapas que respostas escondem

A avaliação de agentes começa de traces porque as falhas vivem em etapas: ferramenta errada escolhida, argumentos malformados, evidência ignorada ou caminho correto seguido devagar demais. O tracing do MLflow registra spans para decisões de modelo, chamadas de ferramentas com argumentos e resultados e chamadas de recuperador, para uma execução rotulada se tornar evidência inspecionável por etapa. Pontuar apenas o texto final rotula erroneamente uma resposta sortuda de caminho quebrado como sucesso. Enunciados de exame que descrevem respostas certas alcançadas por uso errado de ferramentas, ou perguntas idênticas respondidas de forma inconsistente, apontam para avaliação de agentes baseada em traces. Capture traces para o conjunto de dados de avaliação primeiro e depois pontue o comportamento a partir deles com conhecimento completo do que o agente fez.

### Pontuadores avaliam etapas, trajetórias e desfechos

O desenho de pontuadores para agentes cobre três níveis. Pontuadores de desfecho avaliam a resposta final quanto a correção e fundamentação, como antes. Pontuadores de trajetória verificam se ferramentas exigidas foram chamadas, ferramentas proibidas foram evitadas e argumentos corresponderam às expectativas. Pontuadores de etapa inspecionam chamadas individuais quanto a validade e uso de evidência. Pontuadores juiz LLM embutidos tratam qualidades de desfecho, enquanto pontuadores baseados em código tratam fatos contáveis de trajetória de forma determinística. O conjunto rotulado de agentes declara comportamento esperado no nível que cada pontuador verifica. Enunciados que mencionam um agente alcançando boas respostas por ferramentas proibidas testam pontuação de trajetória, porque pontuações de desfecho sozinhas aprovariam o lançamento.

### A avaliação executa o agente, captura traces e depois pontua

O fluxo de avaliação GenAI do MLflow executa a aplicação em entradas do conjunto de dados, com tracing ligado, e aplica o conjunto de pontuadores aos traces resultantes dentro do experimento. A avaliação direta chama a função predict do agente, enquanto a avaliação por endpoint envolve um endpoint implantado, mantendo o método alinhado ao artefato sob teste. Resultados se anexam como feedback a traces e resumem por versão, o que apoia as comparações de modelo e prompt do domínio três. Opções de exame que pontuam respostas finais salvas sem reexecutar o agente perdem por completo a evidência de etapas. Execute, trace, pontue e compare versões é a sequência avaliada.

### Falhas se tornam casos de conjunto de dados com trajetórias esperadas

Cada falha inspecionada entra no conjunto rotulado com seu caminho esperado de ferramentas e restrições de argumentos, para correções serem testadas quanto a regressão no nível da trajetória. O crescimento do conjunto de dados segue o histórico de incidentes, e não a imaginação. Limites de pontuadores então bloqueiam a promoção no pipeline do domínio quatro. Isso fecha o ciclo de amostras de monitoramento em produção para conjuntos de avaliação de agentes. O exame codifica a conclusão do ciclo em enunciados em que um incidente de campo se repete porque nenhum caso de conjunto de dados o capturou. A resposta corretiva adiciona a falha rastreada à avaliação com expectativas de trajetória e depois bloqueia a próxima versão com base nela.

## Como funciona na prática

O exemplo mostra o formato executar, traçar e pontuar em pseudocódigo ligando objetos reais do espaço de trabalho. Pontuadores nomeados aqui ilustram níveis de desfecho e trajetória que uma equipe configura no MLflow.

```python
import mlflow

# dataset: labelled agent inputs with expected behaviour
# predict_fn: the agent entry point under test
results = mlflow.genai.evaluate(
    data=dataset,
    predict_fn=predict_fn,
    scorers=[Correctness(), Safety(), ToolPathScorer()],
)
```

A chamada de avaliação é curta porque o maquinário é o ponto: o harness executa o agente em entradas rotuladas, o tracing captura cada span de modelo e ferramenta e pontuadores anexam julgamentos a esses traces para comparação de versões. Em revisão, pergunte qual pontuador teria capturado o argumento malformado de número de série. Se a resposta é nenhum, o conjunto de pontuadores tem um ponto cego de trajetória independentemente das pontuações de desfecho. Adicione um pontuador de trajetória baseado em código para ferramentas exigidas e argumentos válidos, mantenha juízes LLM para qualidade de respostas e bloqueie promoção com ambos. Enunciados de exame recompensam exatamente essa completude. Respostas certas por caminhos errados devem falhar, e a pontuação de traces do MLflow é como a falha se torna visível e repetível.

Expectativas de trajetória devem ser escritas com o mesmo cuidado que expectativas de resposta. Para cada caso rotulado de agente, registre quais ferramentas devem ser chamadas, quais são proibidas e quais campos de argumentos devem corresponder à evidência de origem. Revisores julgam então se o agente se comportou corretamente mesmo quando a resposta final lê bem. Revisores do conjunto de dados também devem incluir trajetórias quase corretas, em que o agente chamou a ferramenta certa com um argumento sutilmente errado, porque esses casos ensinam limites de pontuadores onde eles importam. Cenários de exame codificam falhas de trajetória em cláusulas únicas sobre chamadas puladas ou malformadas. Caminhos esperados explícitos no conjunto de dados transformam essas cláusulas em portões determinísticos de lançamento.

### Comparação

| Nível de avaliação | Exemplos de pontuadores | Falha que captura |
| --- | --- | --- |
| Desfecho | Juízes de correção, segurança e relevância | Respostas finais erradas ou inseguras |
| Trajetória | Verificações de ferramenta exigida e ferramenta proibida | Resposta certa alcançada por caminho proibido |
| Etapa e argumentos | Verificações baseadas em código de argumentos e evidência | Números de série malformados e evidência ignorada |
| Comparação de versões | Mesmos pontuadores sobre o conjunto rotulado | Regressões ligadas a uma versão candidata |

A avaliação de agentes pontua trajetórias e etapas a partir de traces, e não apenas desfechos de texto final.

Um agente recebe uma pontuação alta pela resposta final, mas invoca a mesma consulta quatro vezes. Compare o rastro com uma execução bem-sucedida de consulta única. Verifique se os argumentos mudaram, se chamadas anteriores falharam e quanto tempo cada chamada acrescentou. Uma chamada repetida após um erro transitório tem uma explicação diferente de um ciclo sobre resultados bem-sucedidos idênticos. Acompanhe separadamente o êxito da tarefa e as chamadas desnecessárias para que uma correção de desempenho não oculte uma queda na qualidade das respostas para perguntas difíceis.

:::predict Às vezes, um agente de suporte cita a ferramenta de garantia, às vezes a ignora e, em outras ocasiões, envia um número de série malformado; a pontuação da resposta final não detecta esse comportamento. Que evidências de avaliação devem ser acrescentadas?
Capture rastros do MLflow e pontue os caminhos obrigatórios de ferramenta e a validade dos argumentos, além da correção e da segurança da resposta. Use casos rotulados que incluam o número de série malformado e o caminho que ignora a ferramenta; em seguida, compare as mesmas métricas entre versões e condicione a promoção aos resultados do percurso.
:::

```oca-lab
{
  "id": "dbx-genai-6-3-agent-trajectory",
  "type": "branch",
  "title": "Pontue o percurso do agente além da resposta",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "A mesma pergunta sobre garantia às vezes ignora a ferramenta e às vezes a chama com um número de série malformado, mas o avaliador da resposta final aprova algumas execuções. Que evidências devem ser acrescentadas?",
      "choices": [
        {
          "label": "Mantenha somente a pontuação da correção da resposta porque os usuários veem a resposta final.",
          "verdict": "avoid",
          "outcome": "Chamadas ignoradas e malformadas à ferramenta continuam invisíveis",
          "explain": "A mesma resposta pode ser obtida por um percurso inseguro ou sem suporte. O requisito do fluxo de trabalho inclui o caminho da ferramenta."
        },
        {
          "label": "Capture rastros do MLflow e acrescente uma métrica de percurso para o uso obrigatório da ferramenta e a validade do argumento de número de série.",
          "verdict": "best",
          "outcome": "Uma resposta aparentemente correta obtida por um caminho defeituoso pode ser detectada",
          "explain": "A pontuação somente do resultado não mostra se o agente chamou a ferramenta obrigatória ou usou argumentos válidos. A avaliação que considera os rastros torna o comportamento visível.",
          "next": "gate"
        }
      ]
    },
    "gate": {
      "prompt": "A nova métrica de percurso identifica chamadas ignoradas. Como ela deve afetar a avaliação de lançamento?",
      "choices": [
        {
          "label": "Revise um rastro informalmente e promova se a resposta final parecer plausível.",
          "verdict": "avoid",
          "outcome": "A decisão de lançamento não tem evidências reproduzíveis do percurso",
          "explain": "Um único rastro informal não mostra se o defeito se repete nem se o candidato regrediu em relação ao caminho de ferramenta esperado."
        },
        {
          "label": "Execute a avaliação em casos rotulados fixos e condicione a promoção aos resultados do percurso e da qualidade da resposta.",
          "verdict": "best",
          "outcome": "As evidências do lançamento cobrem etapas e resultados",
          "explain": "Casos fixos tornam o comportamento repetível entre versões. Tanto as respostas corretas quanto o comportamento obrigatório da ferramenta importam para esse agente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Pontuar respostas finais enquanto mau uso de ferramentas se esconde atrás de desfechos sortudos.
- Avaliar sem tracing, para falhas de etapas não poderem ser inspecionadas nem rotuladas.
- Omitir verificações de trajetória para caminhos exigidos e proibidos de ferramentas.
- Comparar versões em conjuntos de dados ou conjuntos de pontuadores diferentes entre execuções.
- Deixar incidentes de campo se repetirem porque nenhum caso rastreado entrou no conjunto de dados.
:::

:::exam-lens Foco do exame
- Capture traces do MLflow para cada execução rotulada de avaliação de agentes.
- Pontue desfechos, trajetórias e argumentos de etapas como níveis separados.
- Execute o agente pelo harness de avaliação em vez de apenas avaliar texto salvo.
- Promova falhas rastreadas a casos de conjunto de dados com trajetórias esperadas.
:::

## Resumo

- Falhas de agentes vivem em etapas que respostas finais escondem.
- Traces do MLflow tornam escolhas e argumentos de ferramentas evidência inspecionável.
- Pontuadores de desfecho, trajetória e etapa capturam classes diferentes de falha.
- A avaliação executa o agente, captura traces e pontua por versão.
- Traces de incidentes se tornam casos de regressão com expectativas de trajetória.
