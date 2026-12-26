---
id: dbx-l-6.9
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.9
lang: pt-br
title: Usar pontuadores personalizados para avaliar agentes e LLMs
summary: Pontuadores personalizados codificam regras locais que juízes gerais não podem declarar. Traces armazenados tornam a iteração de pontuadores
  barata e reproduzível. Verificações determinísticas pertencem a pontuadores de código; julgamentos semânticos, a juízes. Versões de pontuadores
  são artefatos de lançamento que protegem a comparabilidade de pontuações. Amostras revisadas por pessoas ancoram pontuadores novos antes de
  bloquearem lançamentos.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/custom-scorer-dev-workflow
  title: Develop code-based scorers (Databricks docs)
  checked: 2026-12-10
  expect:
  - custom code-based scorers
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
Juízes embutidos perdem os requisitos decisivos da empresa. Respostas devem citar a cláusula exata usada, recusas devem carregar um código de motivo específico e chamadas de ferramentas nunca devem visar endpoints aposentados. A equipe precisa de pontuadores personalizados que codifiquem essas regras sobre traces, iterando na lógica do pontuador sem reexecutar todo o agente a cada ajuste.
:::

## O que você precisa saber

### Pontuadores personalizados codificam julgamentos específicos da organização

Pontuadores embutidos e registrados cobrem qualidades gerais como correção, relevância e segurança. Pontuadores personalizados codificam regras que só a organização pode declarar: identificadores de citação devem corresponder a trechos recuperados, registros de recusa devem carregar códigos de motivo aprovados e argumentos de ferramentas devem evitar endpoints aposentados. Pontuadores baseados em código implementam verificações determinísticas sobre entradas, saídas e metadados de traces, retornando feedback estruturado que o harness de avaliação registra. O pontuador é uma função Python decorada no padrão MLflow, aplicada a traces gerados pelo agente. Enunciados de exame que descrevem uma regra local decisiva que juízes gerais não enxergam apontam para pontuadores personalizados como mecanismo. Declare a regra, os campos de trace que ela lê e o feedback que retorna.

### Itere pontuadores em traces armazenados, e não em execuções novas do agente

O fluxo documentado de desenvolvimento separa geração de traces de iteração de pontuadores. Execute o agente uma vez sobre o conjunto de avaliação com um pontuador provisório para capturar traces, armazene-os e depois refine o pontuador personalizado contra traces armazenados até seus julgamentos corresponderem à revisão humana. Somente então execute a avaliação completa com o pontuador finalizado. Esse ciclo torna a depuração do pontuador barata e reproduzível, porque os mesmos traces julgam cada versão do pontuador. Enunciados que descrevem iteração lenta reexecutando o agente a cada ajuste de limite perdem essa separação. Capture traces uma vez, itere pontuadores localmente contra eles e reserve execuções completas para comparações de versões.

### Regras determinísticas pertencem a pontuadores de código

Correspondência de citações, verificações de código de motivo, listas de permissão de endpoints, validação de formato e restrições de argumentos são determinísticos e devem ser codificados, e não delegados a um juiz LLM com um prompt esperançoso. Pontuadores de código dão vereditos idênticos em traces idênticos, que portões e testes de regressão exigem. Reserve pontuadores juiz LLM para qualidades que realmente precisam de julgamento semântico e mesmo assim emparelhe-os com verificações determinísticas para os fatos contáveis. Opções de exame que pedem a um modelo juiz verificar identificadores exatos escolhem teatro em vez de aritmética. O hábito avaliado é combinar mecanismo de pontuador com tipo de julgamento: código para regras contáveis, juízes para qualidades semânticas.

### O versionamento de pontuadores protege a comparabilidade da avaliação

Mudar um pontuador personalizado muda o significado das pontuações, então código e limites do pontuador são versionados junto com o conjunto de avaliação que os usa. Uma melhora de pontuação após afrouxar secretamente um pontuador de citações é fraude contra o registro de lançamento. Mantenha implementações de pontuadores, limites e versões de conjuntos de dados no registro do experimento ao lado dos resultados promovidos no domínio quatro. Amostras revisadas por pessoas ancoram pontuadores novos antes de bloquearem lançamentos. Enunciados que descrevem pontuações incomparáveis entre lançamentos apontam para mudanças não versionadas de pontuadores. Trate pontuadores como artefatos de lançamento com a mesma disciplina que prompts e modelos, porque mudar a régua muda cada medição feita com ela.

## Como funciona na prática

O exemplo mostra um formato mínimo de pontuador de código no padrão MLflow retornando um veredito baseado em comprimento. Pontuadores de produção leem entradas e saídas de traces para impor as regras da empresa descritas no texto.

```python
from mlflow.genai.scorers import scorer

@scorer
def cites_retrieved_passage(outputs: str) -> int:
    # Placeholder verdict shape: production checks read trace metadata
    # for the passage identifiers actually retrieved on this run.
    return 1 if outputs.strip() else 0
```

O provisório existe para mostrar o contrato: uma função decorada recebendo entradas de pontuador e retornando um veredito que o harness anexa ao trace. Note a disciplina de iteração ao redor dele: gere traces uma vez com um provisório, refine a regra real contra traces armazenados e amostras revisadas por pessoas, e depois avalie versões com o pontuador finalizado. Regras determinísticas como correspondência de identificadores e códigos de motivo nunca precisam de um modelo juiz, então seus vereditos permanecem estáveis entre execuções e modelos. No exame, quando um enunciado nomeia uma regra local contável, escolha um pontuador de código personalizado com limites versionados e iteração baseada em traces. Respostas baseadas em juiz para fatos contáveis, e edições não versionadas de pontuadores, são as falhas plantadas.

Conjuntos de teste de pontuadores personalizados merecem a mesma curadoria que conjuntos de dados de aplicação. Mantenha traces revisados com vereditos conhecidos por regra, incluindo casos de limite em que a regra quase dispara, e execute cada versão de pontuador contra esse conjunto dourado antes de bloquear lançamentos. Um pontuador que passa no conjunto de dados da aplicação falhando em traces dourados de borda está descalibrado precisamente nos casos que importam. Conjuntos dourados crescem de incidentes com pontuadores, em que traces de produção receberam vereditos surpreendentes que a revisão humana reverteu. Enunciados de exame às vezes descrevem comportamento de pontuador que ninguém explica após uma mudança de limite. O hábito do conjunto dourado transforma depuração de pontuadores em evidência de regressão, em vez de folclore sobre por que números se moveram entre execuções.

### Comparação

| Necessidade do pontuador | Mecanismo | Método de iteração |
| --- | --- | --- |
| Identificadores exatos de citação | Pontuador de código personalizado sobre metadados de trace | Refine contra traces armazenados e amostras revisadas |
| Códigos de motivo de recusa | Verificação determinística em código | Conjunto fixo esperado de códigos por versão de conjunto de dados |
| Qualidade semântica da resposta | Pontuador juiz LLM | Ajuste de prompt e limite em amostras revisadas |
| Restrições de argumentos de ferramentas | Pontuador de código sobre spans de trajetória | Fixtures de trajetória armazenadas por classe de falha |

Regras contáveis são código. Qualidades semânticas são juízes. Versões de pontuadores protegem comparabilidade.

Um avaliador personalizado verifica se há uma citação no final da resposta. Forneça três casos de teste: um com a fonte correta, outro com uma fonte sem relação no formato esperado e outro sem fonte alguma. Se os dois primeiros receberem a mesma pontuação, o avaliador mede apenas a formatação. Acrescente uma verificação separada da relevância da fonte e preserve os três casos de teste de regressão para futuras revisões do avaliador.

:::predict Avaliadores integrados deixam passar três requisitos: citar a cláusula exata, retornar um código de motivo de recusa obrigatório e nunca chamar um endpoint aposentado. O que a avaliação personalizada deve codificar?
Acrescente avaliadores que considerem os rastros para comparar citações com trechos, validar códigos de recusa e verificar listas de destinos permitidos para ferramentas. Teste cada um com casos positivos e negativos rotulados; depois, condicione a promoção a esses requisitos determinísticos junto com a qualidade geral das respostas e a segurança.
:::

:::warning Armadilhas comuns
- Pedir a um juiz LLM verificar identificadores exatos que código pode corresponder deterministicamente.
- Reexecutar todo o agente a cada ajuste de limite do pontuador durante o desenvolvimento.
- Afrouxar um pontuador personalizado silenciosamente e comparar pontuações entre versões da régua.
- Bloquear lançamentos com um pontuador novo que ninguém ancorou contra amostras revisadas por pessoas.
- Codificar regras locais apenas em prompts, em vez de no feedback de pontuação de traces.
:::

:::exam-lens Foco do exame
- Codifique regras contáveis específicas da organização como pontuadores de código personalizados sobre traces.
- Gere traces uma vez e itere a lógica do pontuador contra traces armazenados.
- Reserve juízes LLM para qualidades semânticas e emparelhe-os com verificações determinísticas.
- Versione código e limites do pontuador junto com os conjuntos de dados que os usam.
:::

## Resumo

- Pontuadores personalizados codificam regras locais que juízes gerais não podem declarar.
- Traces armazenados tornam a iteração de pontuadores barata e reproduzível.
- Verificações determinísticas pertencem a pontuadores de código; julgamentos semânticos, a juízes.
- Versões de pontuadores são artefatos de lançamento que protegem a comparabilidade de pontuações.
- Amostras revisadas por pessoas ancoram pontuadores novos antes de bloquearem lançamentos.
