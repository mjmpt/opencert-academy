---
id: dbx-l-6.3
exam: dbx-genai
lang: pt-br
title: "Avaliar desempenho de agentes com pontuação e tracing do MLflow"
summary: "['Falhas de agentes vivem em etapas que respostas finais escondem.', 'Traces do MLflow tornam escolhas e argumentos de ferramentas evidência inspecionável.', 'Pontuadores de desfecho, trajetória e etapa capturam classes diferentes de falha.', 'A avaliação executa o agente, captura traces e pontua por versão.', 'Traces de incidentes se tornam casos de regressão com expectativas de trajetória.']"
---
## Cenário

Um agente de suporte baseado em ferramentas se comporta de forma inconsistente diante da mesma pergunta. Respostas finais às vezes citam a ferramenta de garantia, às vezes a pulam e às vezes a chamam com um número de série malformado. A equipe precisa de avaliação no nível do agente, e não apenas pontuação de respostas. O engenheiro deve usar traces do MLflow para observar cada etapa e pontuadores para avaliar comportamento em um conjunto rotulado de agentes.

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

A chamada de avaliação é curta porque o maquinário é o ponto: o harness executa o agente em entradas rotuladas, o tracing captura cada span de modelo e ferramenta e pontuadores anexam julgamentos a esses traces para comparação de versões. Em revisão, pergunte qual pontuador teria capturado o argumento malformado de número de série. Se a resposta é nenhum, o conjunto de pontuadores tem um ponto cego de trajetória independentemente das pontuações de desfecho. Adicione um pontuador de trajetória baseado em código para ferramentas exigidas e argumentos válidos, mantenha juízes LLM para qualidade de respostas e bloqueie promoção com ambos. Enunciados de exame recompensam exatamente essa completude. Respostas certas por caminhos errados devem falhar, e a pontuação de traces do MLflow é como a falha se torna visível e repetível. Sinais de custo pertencem ao lado de sinais de qualidade, e não em relatório financeiro separado que chega um mês depois. Volume de tokens por endpoint, por grupo de usuários e por tipo de pedido mostra se uma correção de qualidade, como mais contexto recuperado, multiplicou silenciosamente a conta. Revisar custo e qualidade juntos transforma um aviso abstrato sobre prompts caros em uma troca concreta sobre a qual decidir com números do mesmo período. Revisões de custo pertencem à mesma reunião que revisões de qualidade. Uma correção de qualidade que dobra tokens de prompt, uma correção de latência que dobra gasto com modelo e um pico de tráfego que parece uma interrupção ficam mais claros quando tendências de qualidade, latência, erro e custo compartilham uma linha do tempo alinhada a eventos de mudança. Equipes que revisam custo trimestralmente em um fórum financeiro descobrem multiplicadores meses depois de engenheiros poderem removê-los. Equipes que revisam semanalmente com construtores presentes corrigem tempestades de novas tentativas e inchaço de contexto enquanto a evidência está quente. Coloque as quatro famílias de tendências em uma página, marque cada lançamento e evento de corpus e deixe as pessoas donas dos componentes decidirem a alavanca segura mais barata por quebra. Expectativas de trajetória devem ser escritas com o mesmo cuidado que expectativas de resposta. Para cada caso rotulado de agente, registre quais ferramentas devem ser chamadas, quais são proibidas e quais campos de argumentos devem corresponder à evidência de origem. Revisores julgam então se o agente se comportou corretamente mesmo quando a resposta final lê bem. Revisores do conjunto de dados também devem incluir trajetórias quase corretas, em que o agente chamou a ferramenta certa com um argumento sutilmente errado, porque esses casos ensinam limites de pontuadores onde eles importam. Cenários de exame codificam falhas de trajetória em cláusulas únicas sobre chamadas puladas ou malformadas. Caminhos esperados explícitos no conjunto de dados transformam essas cláusulas em portões determinísticos de lançamento.

### Comparação

| Nível de avaliação | Exemplos de pontuadores | Falha que captura |
| --- | --- | --- |
| Desfecho | Juízes de correção, segurança e relevância | Respostas finais erradas ou inseguras |
| Trajetória | Verificações de ferramenta exigida e ferramenta proibida | Resposta certa alcançada por caminho proibido |
| Etapa e argumentos | Verificações baseadas em código de argumentos e evidência | Números de série malformados e evidência ignorada |
| Comparação de versões | Mesmos pontuadores sobre o conjunto rotulado | Regressões ligadas a uma versão candidata |

A avaliação de agentes pontua trajetórias e etapas a partir de traces, e não apenas desfechos de texto final.

## Armadilhas comuns

- Pontuar respostas finais enquanto mau uso de ferramentas se esconde atrás de desfechos sortudos.
- Avaliar sem tracing, para falhas de etapas não poderem ser inspecionadas nem rotuladas.
- Omitir verificações de trajetória para caminhos exigidos e proibidos de ferramentas.
- Comparar versões em conjuntos de dados ou conjuntos de pontuadores diferentes entre execuções.
- Deixar incidentes de campo se repetirem porque nenhum caso rastreado entrou no conjunto de dados.

## Foco do exame

- Capture traces do MLflow para cada execução rotulada de avaliação de agentes.
- Pontue desfechos, trajetórias e argumentos de etapas como níveis separados.
- Execute o agente pelo harness de avaliação em vez de apenas avaliar texto salvo.
- Promova falhas rastreadas a casos de conjunto de dados com trajetórias esperadas.

## Resumo

- Falhas de agentes vivem em etapas que respostas finais escondem.
- Traces do MLflow tornam escolhas e argumentos de ferramentas evidência inspecionável.
- Pontuadores de desfecho, trajetória e etapa capturam classes diferentes de falha.
- A avaliação executa o agente, captura traces e pontua por versão.
- Traces de incidentes se tornam casos de regressão com expectativas de trajetória.
