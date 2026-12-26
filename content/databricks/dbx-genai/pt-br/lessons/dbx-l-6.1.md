---
id: dbx-l-6.1
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.1
lang: pt-br
title: Selecionar tamanho e arquitetura de LLM a partir de métricas quantitativas de avaliação
summary: A seleção de tamanho de modelo é filtragem por limites sobre um painel quantitativo. Falhas graves eliminam candidatos independentemente
  de liderança em qualidade. Recursos de arquitetura devem ser exercitados pela carga real para justificar custo. Qualidade e custo decidem apenas
  entre sobreviventes aos limites. O registro declara métricas decisórias para mudanças futuras poderem reabrir a escolha.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
- url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
  title: Databricks Foundation Model APIs (Databricks docs)
  checked: 2026-12-10
  expect:
  - Foundation Model APIs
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
Um painel de experimento compara um modelo grande de raciocínio, um modelo de chat médio e um modelo pequeno e rápido no conjunto rotulado da aplicação. O modelo grande lidera por margem estreita em um pontuador de qualidade. O modelo médio o iguala em respostas fundamentadas, vence em latência e custo, e o modelo pequeno falha em verificações de segurança. A equipe deve selecionar tamanho e arquitetura a partir das métricas quantitativas e dos limites da aplicação, em vez de tomar como padrão a maior entrada.
:::

## O que você precisa saber

### Tamanho é troca medida, e não símbolo de status

Modelos maiores costumam comprar margem de qualidade a latência e custo altos, enquanto modelos menores compram velocidade e economia com risco de qualidade. A avaliação quantitativa transforma esse senso comum em números específicos da aplicação: pontuadores de qualidade, falhas de segurança, conformidade de formato, percentis de latência e custo por pedido concluído no mesmo conjunto rotulado. A arquitetura importa ao lado do tamanho, porque um modelo ajustado para chamada de ferramentas ou comportamento de contexto longo pode vencer uma entrada geral maior nos atributos de que esta aplicação precisa. Enunciados de exame dão os números do painel em prosa a você. A seleção lê o painel inteiro contra limites, exatamente como o domínio três ensinou, com tamanho como uma variável entre eles.

### Limites eliminam antes de a classificação de qualidade começar

Falhas de segurança, quebras de formato e violações de orçamento de latência eliminam candidatos independentemente do tamanho. O modelo pequeno e rápido no cenário falha no limite de segurança e sai. Entre sobreviventes, qualidade fundamentada e custo por pedido decidem, com encaixe de arquitetura como evidência. Uma liderança estreita de qualidade do modelo grande não sobrevive a um déficit de custo e latência quando ambos passam nos limites de qualidade que a aplicação definiu antes. Declarar limites antes de ler o painel impede aumentá-los depois para favorecer um modelo preferido. Opções que coroam o modelo maior por um único pontuador, enquanto uma violação de limite está no mesmo enunciado, são a armadilha plantada.

### Encaixe de arquitetura é sondado em tarefas da aplicação

Arquitetura de contexto longo ganha seu custo quando prompts realmente carregam evidência longa, e o desperdiça quando a recuperação mantém prompts curtos. Arquiteturas ajustadas para chamada de ferramentas ganham seu custo quando o agente deve selecionar ferramentas com confiabilidade. Entradas ajustadas para multilíngue ganham o seu quando idiomas de usuários exigem. Sondas do domínio três, executadas em formatos de prompt de produção, revelam quais recursos de arquitetura a carga realmente exercita. Um modelo cujo recurso principal de arquitetura nunca dispara em seus prompts está pagando aluguel por nada. Fatos de exame sobre comprimentos de prompt, contagens de ferramentas e idiomas são entradas de seleção de arquitetura. Leia-os como requisitos, e não como cor de fundo.

### O registro de seleção declara as métricas que decidiram

Feche com um registro nomeando limites aplicados, métricas decisórias, trocas aceitas e gatilhos de revisão, como crescimento de tráfego ou mudança de orçamento de latência. No cenário, o registro seleciona o modelo médio: limites de segurança e formato aprovados, qualidade fundamentada dentro da tolerância do modelo grande, latência e custo materialmente melhores. Essa frase permite que uma equipe futura reabra a decisão quando fatos mudarem, em vez de relitigar gosto. Ela também documenta por que o menor modelo foi rejeitado apesar da velocidade. Opções de exame que descrevem este registro estão corretas. Opções que relatam apenas a pontuação vencedora de qualidade são decisões incompletas.

## Como funciona na prática

O exemplo aplica eliminação por limites sobre um painel de tamanhos. Valores são medições ilustrativas que uma equipe substitui pelos resultados do seu conjunto rotulado em formatos de prompt de produção.

```python
PANEL = {
    'large': {'quality': 0.93, 'safety_fail': 0.00, 'p95_s': 6.0, 'cost': 5.0},
    'mid': {'quality': 0.91, 'safety_fail': 0.00, 'p95_s': 1.9, 'cost': 1.2},
    'small': {'quality': 0.86, 'safety_fail': 0.07, 'p95_s': 0.8, 'cost': 0.4},
}

def survivors(panel):
    return [n for n, r in panel.items() if r['safety_fail'] == 0 and r['p95_s'] <= 2.0]
```

Apenas o modelo médio passa nos limites de segurança e latência neste painel, então a liderança estreita de qualidade dos modelos grandes nunca decide nada. Isso parece contraintuitivo em uma cultura de demonstração que iguala tamanho a qualidade, razão pela qual o exame exercita a ordem dos limites. Em outra aplicação com latência relaxada e um limite de qualidade que só o modelo grande passa, o mesmo método seleciona o grande sem constrangimento. Tamanho é a saída do método, nunca sua entrada. Sondas de arquitetura confirmam então que o sobrevivente exercita os recursos de que esta carga precisa, em comprimentos de prompt que a produção realmente envia. Registre limites, métricas decisórias e gatilhos de revisão, e a conversa sobre tamanho de modelo vira engenharia em vez de moda.

Reexecuções de painel merecem gatilhos agendados, além de decisões de lançamento. Crescimento de tráfego, mudanças de comprimento de prompt e novas classes rotuladas de falha podem mover o conjunto viável entre tamanhos de modelo sem nenhum lançamento de modelo ocorrer. Revisões de painel baseadas em calendário, mais revisões baseadas em eventos após grandes mudanças da aplicação, mantêm a seleção de tamanho honesta ao longo da vida do serviço. Cada revisão arquiva limites e métricas decisórias com a mesma cerimônia da seleção original. Cenários de exame ocasionalmente apresentam resultados de painel de ontem aplicados à carga de hoje alterada. A resposta correta é uma comparação nova e correspondente sob condições atuais, porque escolha de modelo é função de fatos de carga que derivam ao longo do tempo.

### Comparação

| Atributo do painel | Papel do limite | Consequência no cenário |
| --- | --- | --- |
| Falhas de segurança | Eliminador rígido | Modelo pequeno e rápido sai apesar do menor custo |
| Percentil de latência | Rígido sob orçamentos interativos | Modelo grande sai para uso ao vivo |
| Pontuação de qualidade fundamentada | Preferência entre sobreviventes | Decide apenas dentro do conjunto viável |
| Custo por pedido concluído | Preferência com peso financeiro | Favorece materialmente o sobrevivente médio |

Limites primeiro, classificação de qualidade depois. O tamanho decorre do método aplicado aos números da aplicação.

Um modelo compacto cumpre o prazo de resposta em perguntas curtas, mas perde precisão em comparações longas de políticas. Separe a avaliação por tamanho de contexto e meça os dois grupos em relação aos limites exigidos. Informe a composição da carga de trabalho junto com a média.

:::predict No conjunto rotulado, um modelo grande supera por pouco um avaliador de qualidade, um modelo médio iguala as respostas fundamentadas com melhor latência e custo, e um modelo pequeno falha nas verificações de segurança. Qual deve avançar para um assistente interativo?
Aplique primeiro a segurança e a latência interativa como requisitos obrigatórios; depois, compare a qualidade fundamentada entre os candidatos restantes. O modelo pequeno está eliminado; o candidato médio é preferível se atingir o limite de qualidade. A pequena vantagem na pontuação não justifica automaticamente um lançamento mais lento ou caro.
:::

```oca-lab
{
  "id": "dbx-genai-6-1-model-panel",
  "type": "branch",
  "title": "Aplique os critérios eliminatórios antes de classificar os modelos",
  "start": "panel",
  "nodes": {
    "panel": {
      "prompt": "No conjunto rotulado, um modelo grande supera por pouco um avaliador de qualidade, um modelo médio iguala as respostas fundamentadas com melhor latência e custo, e um modelo pequeno falha nas verificações de segurança. Qual candidato deve avançar para uso interativo?",
      "choices": [
        {
          "label": "Avance com o candidato médio se ele atingir o limite de qualidade fundamentada; elimine o modelo que falha na segurança.",
          "verdict": "best",
          "outcome": "O conjunto de candidatos viáveis é classificado após os critérios eliminatórios",
          "explain": "Segurança e latência interativa são requisitos obrigatórios. Entre os candidatos restantes, qualidade e custo podem orientar a seleção.",
          "next": "recheck"
        },
        {
          "label": "Avance com o modelo grande porque ele tem a maior pontuação de qualidade, independentemente da latência e do custo.",
          "verdict": "avoid",
          "outcome": "A escolha ignora as restrições da aplicação",
          "explain": "Uma pequena vantagem na pontuação não supera o orçamento de latência interativa nem o objetivo de custo. Aplique os limites primeiro."
        }
      ]
    },
    "recheck": {
      "prompt": "O painel foi executado antes de uma alteração na carga de trabalho que aumentou o tamanho típico dos prompts. O que a equipe deve fazer antes do lançamento?",
      "choices": [
        {
          "label": "Aplique as classificações de ontem porque as versões dos modelos não mudaram.",
          "verdict": "avoid",
          "outcome": "As condições alteradas da carga de trabalho são ignoradas",
          "explain": "Versões de modelo inalteradas não garantem que latência ou custo permaneçam iguais quando o tamanho dos prompts e as condições da aplicação mudaram."
        },
        {
          "label": "Repita uma comparação equivalente com os tamanhos atuais de prompt e arquive as métricas e os limites que fundamentaram a decisão.",
          "verdict": "best",
          "outcome": "A seleção reflete a carga de trabalho atual",
          "explain": "A escolha do modelo depende de características da carga de trabalho que podem mudar. Reutilizar um painel antigo pode representar incorretamente a latência, o custo ou a qualidade das solicitações atuais."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Selecionar o maior modelo por padrão apenas por uma liderança estreita de qualidade.
- Ignorar violações de limite de segurança ou latência no mesmo painel de experimento.
- Pagar por arquiteturas de contexto longo ou de ferramentas que a carga nunca exercita.
- Mover limites após os resultados para racionalizar um tamanho de modelo preferido.
- Omitir gatilhos de revisão quando tráfego ou orçamentos mudam o conjunto viável.
:::

:::exam-lens Foco do exame
- Compare tamanhos e arquiteturas de modelo em um único painel quantitativo da aplicação.
- Elimine por limites de segurança, formato e latência antes da classificação de qualidade.
- Sonde recursos de arquitetura em formatos de prompt e ferramentas de produção.
- Registre métricas decisórias, trocas e gatilhos de revisão da seleção.
:::

## Resumo

- A seleção de tamanho de modelo é filtragem por limites sobre um painel quantitativo.
- Falhas graves eliminam candidatos independentemente de liderança em qualidade.
- Recursos de arquitetura devem ser exercitados pela carga real para justificar custo.
- Qualidade e custo decidem apenas entre sobreviventes aos limites.
- O registro declara métricas decisórias para mudanças futuras poderem reabrir a escolha.
