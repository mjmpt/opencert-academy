---
id: dbx-l-6.7
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.7
lang: pt-br
title: Identificar juízes de avaliação que exigem verdade de referência
summary: Juízes baseados em referência comparam saídas com respostas esperadas conhecidas. Juízes sem referência pontuam propriedades intrínsecas
  sem respostas esperadas. Pontuadores de código validam estruturas e trajetórias de forma determinística. Verdade de referência obsoleta pode
  inverter pontuações sobre comportamento novo correto. Conjuntos híbridos combinam classes de juízes com necessidades de fases offline e ao vivo.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/custom-scorer-dev-workflow
  title: Develop code-based scorers (Databricks docs)
  checked: 2026-12-10
  expect:
  - custom code-based scorers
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
Uma equipe monta pontuadores para um assistente de manuais. A lista mistura um juiz de relevância, um juiz de segurança, um juiz de correção que espera respostas conhecidas e um pontuador de código personalizado que verifica citações. Revisores perguntam quais juízes precisam de verdade de referência fornecida e quais podem pontuar traces ao vivo sem respostas de referência. O engenheiro deve classificar juízes pela exigência de verdade de referência antes de ligar o monitoramento em produção.
:::

## O que você precisa saber

### Juízes baseados em referência comparam contra expectativas conhecidas

Alguns pontuadores precisam de verdade de referência porque seu julgamento é uma comparação: texto de resposta esperada, fatos esperados ou citações esperadas fornecidos com a amostra de avaliação. Juízes estilo correção em modo de referência perguntam se a saída corresponde ao que se sabe estar certo para aquela entrada. Sem a referência, o juiz não tem contra o que comparar e a pontuação vira impressão. Conjuntos de verdade de referência são, portanto, ativos curados com donos, versões e disciplina de cobertura. Enunciados de exame sinalizam esta classe com frases como resposta esperada fornecida, fatos corretos conhecidos ou resposta de referência. Essas frases significam que o juiz não pode executar em tráfego de produção nu até amostras serem rotuladas.

### Juízes sem referência pontuam propriedades da própria saída

Outros pontuadores julgam propriedades intrínsecas que não precisam de resposta esperada: relevância da resposta à pergunta, segurança do conteúdo, fluência, conformidade com diretrizes e validade de formato. Um juiz de segurança pode triar uma resposta ao vivo diretamente. Um juiz de relevância pode comparar pergunta e resposta como dadas. Verificações baseadas em código podem validar estruturas de citações, campos obrigatórios e sinalizadores de recusa de forma determinística. Esses juízes servem ao monitoramento em produção porque o tráfego ao vivo chega sem referências. Enunciados que descrevem pontuação ao vivo de perguntas arbitrárias de usuários apontam para esta classe. Selecionar juízes pela exigência de verdade de referência evita desenhar monitoramento em torno de referências que o tráfego de produção não carrega.

### A qualidade da verdade de referência limita pontuações baseadas em referência

Um juiz de correção é confiável apenas quanto às referências contra as quais compara. Respostas esperadas obsoletas fazem saídas certas pontuarem errado após atualização de corpus, e referências ralas fazem respostas parciais pontuarem certo. A curadoria da verdade de referência inclui, portanto, revisão de atualidade ligada a documentos de origem, cobertura de temas e casos-limite e tratamento de discordância entre rotuladores. Deveres de atualização pertencem ao ciclo de vida de avaliação do domínio três. Cenários de exame que descrevem pontuações caindo após atualização correta de corpus costumam acusar verdade de referência obsoleta, e não a aplicação. Verifique a atualidade da referência antes de culpar modelo, prompt ou índice.

### Conjuntos híbridos cobrem profundidade offline e amplitude ao vivo

Conjuntos maduros de pontuadores combinam classes deliberadamente. A avaliação offline usa correção baseada em referência para profundidade em conjuntos rotulados, juízes sem referência de qualidade e segurança para amplitude e pontuadores de código para estrutura e fatos de trajetória. O monitoramento em produção apoia-se em pontuadores sem referência e de código sobre traces amostrados, escalando casos surpreendentes para verdade de referência rotulada para o próximo ciclo offline. Esse desenho híbrido é a resposta prática sobre quais juízes precisam de verdade de referência: nomeie a classe por pontuador, sua exigência de conjunto de dados e seu encaixe de fase. Opções de exame que exigem referências para cada juiz, ou proíbem referências em qualquer lugar, perdem cada uma metade do espaço de desenho.

## Como funciona na prática

O exemplo codifica classes de pontuadores com suas necessidades de verdade de referência. Uma equipe estende a lista com seus juízes configurados e vínculos de conjuntos de dados antes de ligar avaliação ou monitoramento.

```python
JUDGES = [
    {'name': 'correctness with reference', 'needs_ground_truth': True},
    {'name': 'relevance to query', 'needs_ground_truth': False},
    {'name': 'safety screen', 'needs_ground_truth': False},
    {'name': 'citation structure check', 'needs_ground_truth': 'code based'},
]
```

Classifique antes de ligar. A entrada de correção exige um conjunto rotulado de dados com respostas esperadas, então pertence à avaliação offline e a amostras de produção colhidas uma vez rotuladas. Entradas de relevância e segurança podem executar sobre traces amostrados ao vivo imediatamente. A verificação de citações é baseada em código, precisando de regras de estrutura em vez de referências humanas. Conjuntos híbridos como este explicam como uma equipe pode alegar evidência profunda de correção offline e monitoramento amplo ao vivo sem contradição. No exame, frases sobre respostas esperadas, fatos de referência ou respostas conhecidas marcam a classe de verdade de referência. Opções que executam juízes de referência em tráfego ao vivo não rotulado, ou que recusam todas as referências offline, falham na classificação que este objetivo ensina.

A curadoria da verdade de referência precisa de tratamento de discordância construído no fluxo de rotulagem. Quando rotuladores entram em conflito, roteie o caso para uma decisão de especialista com justificativa registrada e depois atualize o guia de rotulagem para a mesma ambiguidade ser decidida consistentemente depois. Votação por maioria sem justificativa codifica ruído como verdade e ensina aos juízes o limite errado. Rotulagem periódica de uma amostra congelada mede deriva de rótulos enquanto diretrizes evoluem. Cenários de exame ocasionalmente apresentam pontuações de correção caindo enquanto especialistas dizem que respostas melhoraram, o que normalmente significa referências obsoletas ou ruidosas. A resposta disciplinada audita atualidade da verdade de referência e concordância entre rotuladores antes de questionar a aplicação que as referências foram construídas para julgar.

### Comparação

| Classe de juiz | Verdade de referência necessária | Encaixe de fase |
| --- | --- | --- |
| Correção contra respostas esperadas | Sim, referências curadas por amostra | Avaliação offline e amostras rotuladas de incidentes |
| Juízes de relevância e segurança | Não, propriedades de pergunta e saída | Monitoramento amostrado ao vivo e amplitude offline |
| Verificações de diretriz e formato | Regras e limites, sem referências | Ambas as fases, determinístico onde codificado |
| Verificações de estrutura baseadas em código | Estruturas e restrições esperadas | Ambas as fases, fatos de trajetória e citações |

A exigência de referência é propriedade por pontuador que decide necessidades de conjuntos de dados e encaixe de fase.

Um revisor consegue avaliar se a resposta repete o trecho fornecido, mas não sabe se ele ainda está vigente. Para testar a data efetiva real, forneça uma referência verificada para cada exemplo. Inclua um caso em que o trecho recuperado esteja obsoleto. Uma resposta pode refletir esse texto com precisão e ainda assim falhar na questão comercial. Informe os dois julgamentos separadamente e identifique qual deles exige a referência.

:::predict Um conjunto de avaliadores inclui relevância, segurança, correção em relação a respostas conhecidas e uma verificação de código para citações exatas. Qual avaliador precisa de respostas esperadas e o que a equipe deve preservar para análise?
O avaliador de correção precisa de respostas de referência para comparar. Preserve expectativas rotuladas para essa métrica, mantendo a verificação de citações determinística no código e analisando as evidências separadamente. Não trate a pontuação de um avaliador como verdade de referência quando a resposta esperada estiver ausente.
:::

:::warning Armadilhas comuns
- Executar juízes de correção baseados em referência sobre tráfego de produção não rotulado.
- Rejeitar toda verdade de referência e perder evidência profunda de correção offline.
- Confiar em pontuações de referências obsoletas após uma atualização de corpus mudar a verdade.
- Classificar verificações de estrutura baseadas em código como tarefas de julgamento humano.
- Ligar monitoramento de produção em torno de referências que o tráfego ao vivo não carrega.
:::

:::exam-lens Foco do exame
- Classifique cada juiz pela necessidade de respostas ou fatos de referência.
- Reserve correção baseada em referência para conjuntos offline rotulados e colhidos.
- Use juízes sem referência para amplitude de monitoramento amostrado ao vivo.
- Cure a atualidade da verdade de referência junto com a atualidade dos documentos de origem.
:::

## Resumo

- Juízes baseados em referência comparam saídas com respostas esperadas conhecidas.
- Juízes sem referência pontuam propriedades intrínsecas sem respostas esperadas.
- Pontuadores de código validam estruturas e trajetórias de forma determinística.
- Verdade de referência obsoleta pode inverter pontuações sobre comportamento novo correto.
- Conjuntos híbridos combinam classes de juízes com necessidades de fases offline e ao vivo.
