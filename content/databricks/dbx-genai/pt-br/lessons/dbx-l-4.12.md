---
id: dbx-l-4.12
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.12
lang: pt-br
title: Aplicar práticas de CI e CD a índices, prompts e componentes de agentes
summary: Mudanças de índice são eventos verificados de pipeline, e não edições manuais. Aliases de prompt movem-se apenas após a avaliação da
  candidata passar nos limites. Fixtures de componentes localizam falhas antes de testes montados julgá-las. Versões de modelo, prompt e índice
  promovem como um conjunto coerente único. Rollback por alias ou versão é ensaiado antes do dia do lançamento.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/prompt-version-mgmt/prompt-registry
  title: MLflow Prompt Registry (Databricks docs)
  checked: 2026-12-10
  expect:
  - Prompt Registry
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
  - Delta Sync Index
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
Etapas manuais de lançamento continuam quebrando o assistente. Um desenvolvedor atualiza o índice de busca em produção à mão, uma edição de prompt entra ao vivo sem avaliação e uma mudança de ferramenta é lançada enquanto seu consumidor ainda espera os argumentos antigos. O engenheiro deve colocar atualizações de índice, promoção de prompt e testes por componente de agente em um pipeline repetível com portões.
:::

## O que você precisa saber

### Atualizações de índice são eventos de pipeline com verificação de sincronização

Quando tabelas de origem ou escolhas de embedding mudam, atualizações de índice pertencem ao pipeline: reconstrua ou ressincronize deliberadamente, verifique prontidão e status e depois execute verificações de recuperação em perguntas rotuladas. Edições manuais em produção pulam verificação e deixam a aplicação vinculada a um índice que ninguém registrou. Etapas de pipeline declaram gatilho, identidade do índice, espera por prontidão e testes rápidos de recuperação que devem passar. Enunciados de exame que descrevem índices obsoletos ou meio reconstruídos após mudanças manuais apontam para este evento ausente de pipeline. Trate identidade do índice como dependência versionada que o pipeline promove ao lado da versão da aplicação.

### Promoção de prompt segue avaliação, e não acesso de edição

Prompts são promovidos entre ambientes pela disciplina de registro da próxima lição: uma versão candidata é avaliada e depois um alias se move. O portão do pipeline executa o conjunto rotulado contra o prompt candidato com seu vínculo de modelo e índice e bloqueia promoção em falhas de limites. Editar o prompt de produção diretamente contorna cada portão e trilha de auditoria. Enunciados que descrevem redação não testada ao vivo em produção testam disciplina de promoção. O artefato do pipeline é o registro de avaliação ligado à versão do prompt, para revisores verem por que o alias se moveu e revertê-lo movendo o alias outra vez.

### Testes de componentes isolam etapas de recuperação, ferramentas e modelo

Pipelines de agentes testam componentes antes do comportamento montado: chamadas de recuperador contra um instantâneo fixo de índice, funções de ferramentas com argumentos gravados, modelos de prompt com evidência fixa e parsers com gerações enlatadas. Falhas de componentes localizam então sem jogo de adivinhação de ponta a ponta. Testes montados ainda executam, mas confirmam integração, em vez de diagnosticá-la. Enunciados de exame que descrevem um agente quebrado sem etapa localizada apontam para testes de componentes ausentes. Declare as fixtures de teste que cada componente mantém, incluindo instantâneos de índice e amostras de argumentos de ferramentas, para execuções de pipeline permanecerem reproduzíveis enquanto dados de produção mudam por baixo.

### Rollback é uma operação de alias e versão ensaiada com antecedência

Cada etapa de pipeline que promove algo, uma versão de modelo, um alias de prompt ou um vínculo de índice, deve também declarar a operação de rollback e ensaiá-la. Rollback por movimento de alias ou reimplantação de versão são minutos de trabalho. Rollback reconstruindo estado de notebook da semana passada é extensão de interrupção. Registros de lançamento ligam versão de modelo, versão de prompt, identidade de índice e resultados de avaliação em um conjunto promovível único, para rollback restaurar um conjunto coerente, em vez de misturar código novo com prompts antigos. Enunciados que elogiam promoção rápida sem ensaio de rollback descrevem meio pipeline. O exame espera ambas as direções desenhadas antes do dia do lançamento.

## Como funciona na prática

O exemplo lista etapas de pipeline como dados com portões e notas de rollback. Um pipeline real vincula cada etapa a trabalhos e notificações de espaço de trabalho sob propriedade da equipe.

```python
PIPELINE = [
    {'stage': 'sync and verify index', 'gate': 'retrieval smoke tests pass'},
    {'stage': 'evaluate prompt candidate', 'gate': 'quality thresholds pass'},
    {'stage': 'test agent components', 'gate': 'component fixtures pass'},
    {'stage': 'promote versions and aliases', 'gate': 'rollback rehearsed'},
]
```

Leia as etapas como uma única unidade de lançamento. Sincronização de índice é verificada antes de testes de recuperação confiarem nela. Prompt candidato é avaliado antes de seu alias mover-se. Componentes são testados com fixtures antes de comportamento montado ser julgado. Promoção acontece por último, com rollback ensaiado, em vez de esperado. Um prompt de produção editado à mão contorna as etapas dois e quatro de uma vez, razão pela qual lançamentos manuais continuam produzindo comportamento inexplicável. Em revisão de desenho, peça evidência de portão por etapa e operação de rollback por promoção. Portões ausentes ou rollback ausente são as falhas de pipeline que enunciados de exame plantam em propostas de outro modo com som moderno.

Permissões de pipeline seguem a mesma lógica de privilégio mínimo da própria aplicação. A identidade do pipeline precisa de direitos para sincronizar o índice nomeado, avaliar candidatos de prompt e mover aliases nomeados, e nada mais amplo. Identidades de pipeline com privilégios excessivos transformam um trabalho comprometido em um editor de toda a produção, incluindo correções urgentes que ninguém atribui. Delimite credenciais de pipeline por etapa onde a plataforma permite, registre cada promoção com ator e conjunto de versões e revise direitos de pipeline trimestralmente. Enunciados de exame às vezes escondem edições de produção dentro de superusuários convenientes de pipeline. O desenho disciplinado torna o pipeline poderoso apenas dentro de sua faixa nomeada, com trilhas de auditoria que revisores podem repetir após qualquer incidente.

### Comparação

| Etapa do pipeline | Portão que deve passar | Caminho de rollback |
| --- | --- | --- |
| Sincronização ou reconstrução de índice | Testes rápidos rotulados de recuperação | Restaure vínculo anterior de identidade do índice |
| Avaliação de prompt candidato | Mesmos limites da avaliação de lançamento | Mova o alias de prompt de volta |
| Testes de componentes | Fixtures para recuperação, ferramentas, parsers | Segure promoção, corrija a versão do componente |
| Promoção de versão | Conjunto coerente de modelo, prompt e índice | Movimento de alias ao conjunto anterior registrado |

Promoção sem portões é editar produção. Portões sem ensaio de rollback é meio pipeline.

Um prompt candidato começa a solicitar o título da fonte, mas o índice ativo retorna apenas um identificador de documento. O prompt passa nos testes isolados porque o conjunto de teste inclui os dois campos. Acrescente uma verificação de compatibilidade que envie uma consulta representativa pelo recuperador candidato e verifique os campos fornecidos ao prompt. Execute-a com a configuração de índice pretendida para o ambiente de destino. Registre juntos a revisão do índice, a versão do prompt e a compilação da aplicação. Em um ensaio de lançamento com falha, restaure a combinação anterior e repita uma consulta conhecida. Se o prompt antigo exigir um campo removido do índice atual, restaurar somente o prompt deixará a aplicação quebrada. Informe o campo ausente nas evidências de lançamento para que o responsável corrija a ordem da implantação.

:::predict Um índice de produção foi editado manualmente, um prompt ignorou a avaliação e uma alteração de ferramenta foi lançada com argumentos incompatíveis. O que o pipeline de lançamento deve impor?
Versione o índice e as dependências da aplicação em conjunto, avalie os candidatos a prompt com dados rotulados e teste os componentes de ferramenta com argumentos fixos. Registre um conjunto coerente de modelo, prompt e índice, exija aprovações e ensaie a reversão.
:::

```oca-lab
{
  "id": "dbx-genai-4-12-release-pipeline",
  "type": "branch",
  "title": "Controle a promoção do índice e do prompt",
  "start": "index",
  "nodes": {
    "index": {
      "prompt": "Um desenvolvedor alterou manualmente o índice de produção após uma atualização da fonte. O registro de lançamento ainda aponta para uma identidade anterior do índice. O que o pipeline deve fazer antes da promoção?",
      "choices": [
        {
          "label": "Execute a sincronização ou reconstrução controlada, verifique a prontidão e o estado e, em seguida, passe por testes rápidos de recuperação com rótulos.",
          "verdict": "best",
          "outcome": "A identidade do índice é reconciliada com as evidências atuais de recuperação",
          "explain": "Alterações de índice são eventos de implantação. A prontidão e as consultas rotuladas verificam a nova dependência antes de a aplicação apontar para ela.",
          "next": "prompt"
        },
        {
          "label": "Aceite a edição manual porque o endpoint informa que existe um índice.",
          "verdict": "avoid",
          "outcome": "Um estado de índice desatualizado ou incompleto pode ser promovido",
          "explain": "A existência não comprova sincronização completa, prontidão nem qualidade da recuperação no conjunto rotulado."
        }
      ]
    },
    "prompt": {
      "prompt": "Um prompt candidato ainda não passou na avaliação rotulada. O que o pipeline de lançamento deve fazer?",
      "choices": [
        {
          "label": "Mantenha a movimentação do alias bloqueada até que os limites da avaliação sejam atingidos e preserve a versão anterior para uma reversão ensaiada.",
          "verdict": "best",
          "outcome": "A promoção e a recuperação têm controles explícitos",
          "explain": "O candidato deve ser avaliado com o vínculo ao modelo e ao índice. Um caminho de reversão registrado impede que um prompt não testado se torne uma edição de produção impossível de revisar."
        },
        {
          "label": "Mova o alias de produção agora e deixe a avaliação para a próxima versão.",
          "verdict": "avoid",
          "outcome": "A edição de produção ignora seu controle de qualidade",
          "explain": "Uma avaliação após a promoção não impede que o candidato afete os usuários. O pipeline deve bloquear a promoção quando um limite não for atingido."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Atualizar índices de produção à mão sem verificação de prontidão nem recuperação.
- Editar prompts ao vivo diretamente, em vez de avaliar e promover versões.
- Testar apenas comportamento montado de agente sem fixtures de componentes.
- Promover mudanças de modelo, prompt e índice independentemente em conjuntos incoerentes.
- Pular ensaio de rollback até um incidente estender a interrupção.
:::

:::exam-lens Foco do exame
- Execute sincronização e reconstruções de índice como eventos verificados de pipeline com testes rápidos.
- Promova prompts por portões de avaliação e movimento de alias.
- Teste componentes de recuperação, ferramentas, prompt e parser com fixtures fixas.
- Registre conjuntos coerentes de versões com operações ensaiadas de rollback.
:::

## Resumo

- Mudanças de índice são eventos verificados de pipeline, e não edições manuais.
- Aliases de prompt movem-se apenas após a avaliação da candidata passar nos limites.
- Fixtures de componentes localizam falhas antes de testes montados julgá-las.
- Versões de modelo, prompt e índice promovem como um conjunto coerente único.
- Rollback por alias ou versão é ensaiado antes do dia do lançamento.
