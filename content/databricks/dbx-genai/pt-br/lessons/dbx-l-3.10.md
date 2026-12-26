---
id: dbx-l-3.10
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.10
lang: pt-br
title: Selecionar o melhor modelo a partir de métricas de experimento
summary: A seleção de modelo de experimentos é filtragem por limites sobre um painel de métricas. Contratos de segurança, formato e latência são
  linhas rígidas para muitas aplicações. Liderança em qualidade decide apenas entre candidatos que passam nas linhas rígidas. Comparação justa
  exige entradas e configurações idênticas. O registro de seleção nomeia métricas decisórias para revisão futura.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
- url: https://docs.databricks.com/aws/en/mlflow/
  title: MLflow on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - MLflow
  - Unity Catalog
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
Um experimento compara três modelos no mesmo conjunto rotulado. O modelo X lidera em um pontuador de qualidade de geração, o modelo Y fica ligeiramente atrás nesse pontuador, mas vence em conformidade de formato e latência p95, e o modelo Z é o mais barato com falhas frequentes de pontuador de segurança. A aplicação é um fluxo de formato rígido com orçamento interativo de latência. O engenheiro deve escolher o vencedor a partir das métricas comuns de experimento e das restrições da aplicação.
:::

## O que você precisa saber

### Métricas comuns devem ser lidas como um painel

A comparação em experimento normalmente relata pontuadores de qualidade de correção ou relevância, verificações de formato ou diretrizes, pontuadores de segurança, latência e custo. Ler uma métrica isolada produz seleções erradas e confiantes. A visão de painel pergunta qual candidato passa em cada limite rígido da aplicação e depois lidera entre sobreviventes. No cenário, falhas de segurança eliminam o Modelo Z apesar de sua vantagem de custo, e latência mais conformidade de formato colocam o Modelo Y à frente do líder em qualidade para este fluxo. Enunciados de exame dão o painel em prosa a você e esperam raciocínio por limites. Um enunciado que menciona apenas o pontuador máximo escondendo uma falha de segurança ou latência testa disciplina de painel.

### Limites rígidos vêm do contrato da aplicação

Conformidade de formato é limite rígido quando um parser consome a saída. Limites de segurança são rígidos quando usuários são públicos. Orçamentos de latência são rígidos quando o desenho de interação promete responsividade. Pontuações de qualidade são preferências comparativas entre candidatos que passam nas linhas rígidas. Declarar limites antes de olhar resultados impede raciocínio motivado depois de ver um modelo favorito perder. Registre limites de contratos do domínio um e atributos do domínio três e depois aplique-os mecanicamente ao painel de experimento. Opções que trocam um limite rígido por uma liderança de qualidade são a armadilha padrão e ficam óbvias uma vez que limites são escritos.

### Compare em entradas e configurações idênticas

Métricas de experimento só comparam com justiça quando modelos enfrentam as mesmas entradas rotuladas, prompts, evidência recuperada e configurações de decodificação que a aplicação usará. Um modelo avaliado com evidência mais rica ou um prompt ajustado que não receberá em produção produziu marketing, e não evidência. Diferenças de configuração pertencem ao registro do experimento ao lado de cada pontuação. Quando um enunciado descreve um modelo testado em dados limpos e outro em dados em formato de produção, a resposta justa é reexecutar sob condições combinadas antes de selecionar. Esse hábito de comparabilidade também governa experimentos de prompt e fragmentação em todo o curso.

### O registro de seleção nomeia as métricas decisórias

Feche o experimento com um registro que declare o vencedor, os limites aplicados, as métricas decisórias e a troca aceita. No cenário, o registro lê: Modelo Y selecionado porque passou nos limites de segurança e latência, liderou em conformidade de formato e aceitou um pequeno déficit de pontuador de qualidade contra o Modelo X. Essa frase permite a uma equipe futura revisitar a escolha quando limites mudarem, como um relaxamento de orçamento de latência. Ela também expõe o raciocínio à revisão. Opções de exame que coroam o maior pontuador único sem nomear limites são decisões incompletas, por mais impressionante que o número pareça isolado.

## Como funciona na prática

O exemplo aplica filtragem por limites antes de classificar sobreviventes. Limites são fatos da aplicação que uma equipe escreve antes de ler resultados de experimento.

```python
RESULTS = {
    'model-x': {'quality': 0.94, 'format': 0.81, 'safety_fail': 0.01, 'p95_latency_s': 4.2},
    'model-y': {'quality': 0.91, 'format': 0.99, 'safety_fail': 0.0, 'p95_latency_s': 1.8},
    'model-z': {'quality': 0.88, 'format': 0.95, 'safety_fail': 0.08, 'p95_latency_s': 1.2},
}

def survivors(results):
    return [
        name for name, r in results.items()
        if r['safety_fail'] == 0 and r['p95_latency_s'] <= 2.0 and r['format'] >= 0.95
    ]
```

Apenas o Modelo Y sobrevive aos três limites rígidos no exemplo, então sua pontuação ligeiramente menor de qualidade nunca entra na decisão. Se dois modelos sobrevivessem, qualidade e custo decidiriam entre eles. Essa ordenação é toda a lição. Note também que os limites do exemplo são valores específicos da aplicação que uma equipe deriva de seu contrato, e não constantes universais. Tolerância a falhas de segurança, orçamento de latência e requisitos de formato diferem por aplicação, e o exame os fornece em fatos de cenário. Escreva os limites primeiro, filtre o painel mecanicamente e registre as métricas decisórias. O modelo com o número único mais ruidoso perde para o modelo que passa no contrato.

Painéis de experimento devem publicar sua configuração ao lado de cada pontuação. Versão de prompt, instantâneo de evidência recuperada, configurações de decodificação e versão do conjunto de dados pertencem à tabela de resultados, porque um modelo comparado sob um prompt mais rico que rivais não venceu uma comparação justa. Quando configurações diferem, o próximo passo honesto é uma reexecução combinada, e não ajuste retórico de números. Revisores podem então auditar justiça a partir do registro sem entrevistar o experimentador. O exame codifica comparações injustas em cláusulas sobre um modelo recebendo entradas mais limpas ou prompts ajustados negados a outros. Detectar o descompasso e exigir condições combinadas é o reflexo avaliado neste objetivo.

### Comparação

| Métrica do painel | Rígida ou preferência | Consequência no cenário |
| --- | --- | --- |
| Falhas de pontuador de segurança | Limite rígido | Modelo mais barato eliminado apesar do baixo custo |
| Conformidade de formato | Rígida para fluxos com parser rígido | Líder em qualidade perde em confiabilidade de contrato |
| Latência em p95 | Rígida sob orçamento interativo | Modelo forte e lento eliminado para chat ao vivo |
| Liderança em pontuador de qualidade | Preferência entre sobreviventes | Decide apenas depois que limites passam |

Limites são escritos do contrato da aplicação antes de resultados serem admirados.

Um resumo do experimento dá ao modelo A uma pontuação média maior que a do modelo B. As execuções detalhadas mostram que A atingiu o tempo limite em doze solicitações longas e essas linhas foram excluídas da média. Una as duas execuções à lista original de perguntas. Informe a conclusão e a qualidade usando as mesmas entradas, incluindo o subconjunto de solicitações longas. Se a aplicação exigir uma resposta dentro de um intervalo fixo, uma solicitação que excede o tempo limite é uma falha, mesmo que as respostas concluídas pareçam excelentes.

:::predict O Model X lidera no avaliador de qualidade, mas falha nas verificações de formato estrito; o Model Y tem qualidade um pouco menor e passa nos requisitos de formato e latência p95; o Model Z é o mais barato, mas frequentemente falha no avaliador de segurança. Qual modelo pode avançar no fluxo estrito?
Elimine os candidatos que não atendem aos requisitos rígidos de formato, latência ou segurança antes de classificar a qualidade. Com as evidências apresentadas, o Model Y é elegível. Custo e liderança em um avaliador de qualidade não podem prevalecer sobre o contrato da aplicação; registre as métricas e versões dos avaliadores com a decisão.
:::

```oca-lab
{
  "id": "dbx-genai-3-10-model-thresholds",
  "type": "branch",
  "title": "Aplique critérios eliminatórios para seleção de modelos",
  "start": "gates",
  "nodes": {
    "gates": {
      "prompt": "Em um fluxo de formato estrito, o Model X lidera em um avaliador de qualidade, mas falha nas verificações de formato; o Model Y passa nos requisitos de formato e latência p95; e o Model Z é o mais barato, mas frequentemente falha no avaliador de segurança. Quais modelos devem continuar elegíveis?",
      "choices": [
        {
          "label": "Mantenha o Model Y como elegível e exclua os modelos que falham nos critérios obrigatórios de formato, latência ou segurança.",
          "verdict": "best",
          "outcome": "A lista restrita satisfaz o contrato da aplicação antes da classificação",
          "explain": "Primeiro se aplicam as restrições rígidas. Uma pontuação de qualidade maior ou um preço baixo não compensa falhas de formato, latência ou segurança.",
          "next": "ranking"
        },
        {
          "label": "Escolha o Model X porque a maior pontuação de qualidade deve prevalecer sobre falhas de formato.",
          "verdict": "avoid",
          "outcome": "O modelo selecionado pode quebrar o fluxo do analisador estrito",
          "explain": "A aplicação exige um formato válido. A liderança na pontuação só importa entre candidatos que passam nos critérios obrigatórios."
        }
      ]
    },
    "ranking": {
      "prompt": "Restam apenas candidatos elegíveis. Como a equipe deve usar as evidências do avaliador de qualidade e do custo?",
      "choices": [
        {
          "label": "Classifique os candidatos restantes por qualidade e mantenha as evidências de latência e custo para a decisão de lançamento.",
          "verdict": "best",
          "outcome": "A qualidade só é comparada depois que os requisitos inegociáveis são atendidos",
          "explain": "A ordem da avaliação mantém o fluxo estrito protegido e ainda usa as pontuações para distinguir candidatos que atendem ao contrato."
        },
        {
          "label": "Escolha o candidato de menor custo sem verificar novamente as falhas no avaliador de segurança.",
          "verdict": "avoid",
          "outcome": "O custo passa a ignorar um critério de segurança",
          "explain": "Uma falha grave de segurança desqualifica o candidato conforme o requisito da aplicação, independentemente do preço."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Selecionar o maior pontuador de qualidade ignorando falhas de segurança, formato ou latência.
- Comparar modelos avaliados sob prompts, evidência ou configurações diferentes.
- Tratar custo como filtro rígido quando é preferência entre sobreviventes seguros.
- Deixar um modelo favorito redefinir limites depois que resultados são vistos.
- Pular o registro de seleção que nomeia métricas decisórias e trocas.
:::

:::exam-lens Foco do exame
- Leia métricas de experimento como painel com limites rígidos da aplicação aplicados primeiro.
- Garanta que modelos comparados compartilhem entradas, prompts, evidência e configurações.
- Elimine por contratos de segurança, formato e latência antes de classificar qualidade.
- Registre o vencedor com métricas decisórias e a troca aceita.
:::

## Resumo

- A seleção de modelo de experimentos é filtragem por limites sobre um painel de métricas.
- Contratos de segurança, formato e latência são linhas rígidas para muitas aplicações.
- Liderança em qualidade decide apenas entre candidatos que passam nas linhas rígidas.
- Comparação justa exige entradas e configurações idênticas.
- O registro de seleção nomeia métricas decisórias para revisão futura.
