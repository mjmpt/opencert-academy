---
id: dbx-l-4.12
exam: dbx-genai
lang: pt-br
title: "Aplicar práticas de CI e CD a índices, prompts e componentes de agentes"
summary: "['Mudanças de índice são eventos verificados de pipeline, e não edições manuais.', 'Aliases de prompt movem-se apenas após a avaliação da candidata passar nos limites.', 'Fixtures de componentes localizam falhas antes de testes montados julgá-las.', 'Versões de modelo, prompt e índice promovem como um conjunto coerente único.', 'Rollback por alias ou versão é ensaiado antes do dia do lançamento.']"
---
## Cenário

Etapas manuais de lançamento continuam quebrando o assistente. Um desenvolvedor atualiza o índice de busca em produção à mão, uma edição de prompt entra ao vivo sem avaliação e uma mudança de ferramenta é lançada enquanto seu consumidor ainda espera os argumentos antigos. O engenheiro deve colocar atualizações de índice, promoção de prompt e testes por componente de agente em um pipeline repetível com portões.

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

Leia as etapas como uma única unidade de lançamento. Sincronização de índice é verificada antes de testes de recuperação confiarem nela. Prompt candidato é avaliado antes de seu alias mover-se. Componentes são testados com fixtures antes de comportamento montado ser julgado. Promoção acontece por último, com rollback ensaiado, em vez de esperado. Um prompt de produção editado à mão contorna as etapas dois e quatro de uma vez, razão pela qual lançamentos manuais continuam produzindo comportamento inexplicável. Em revisão de desenho, peça evidência de portão por etapa e operação de rollback por promoção. Portões ausentes ou rollback ausente são as falhas de pipeline que enunciados de exame plantam em propostas de outro modo com som moderno. Teste componentes em isolamento antes de testar a aplicação montada. Chame o recuperador com uma consulta fixa e inspecione os trechos. Chame o endpoint de modelo com um prompt fixo e inspecione a resposta bruta. Depois execute a cadeia. Essa ordem transforma uma reclamação vaga sobre qualidade de respostas em uma falha localizada em uma camada, e é a ordem que o exame espera quando um enunciado descreve um resultado correto de recuperação seguido de uma resposta final malformada. Deriva de configuração é o inimigo silencioso de sistemas montados. Nomes de endpoints, identidades de índices, aliases de prompt e vínculos de embedding são registrados no lançamento e depois editados informalmente durante incidentes e esquecidos. Agende auditorias de deriva que comparem configuração ao vivo com o registro de lançamento e investiguem cada diferença como mudança aprovada sem papelada ou atalho de incidente precisando reversão. Auditorias de deriva são baratas quando vínculos são nomeados em código e configuração, e quase impossíveis quando vivem em estado de notebook. Trate o registro de lançamento como fonte da verdade de configuração e faça edições de produção fluírem pelas mesmas etapas de pipeline que criaram o registro originalmente. Permissões de pipeline seguem a mesma lógica de privilégio mínimo da própria aplicação. A identidade do pipeline precisa de direitos para sincronizar o índice nomeado, avaliar candidatos de prompt e mover aliases nomeados, e nada mais amplo. Identidades de pipeline com privilégios excessivos transformam um trabalho comprometido em um editor de toda a produção, incluindo correções urgentes que ninguém atribui. Delimite credenciais de pipeline por etapa onde a plataforma permite, registre cada promoção com ator e conjunto de versões e revise direitos de pipeline trimestralmente. Enunciados de exame às vezes escondem edições de produção dentro de superusuários convenientes de pipeline. O desenho disciplinado torna o pipeline poderoso apenas dentro de sua faixa nomeada, com trilhas de auditoria que revisores podem repetir após qualquer incidente.

### Comparação

| Etapa do pipeline | Portão que deve passar | Caminho de rollback |
| --- | --- | --- |
| Sincronização ou reconstrução de índice | Testes rápidos rotulados de recuperação | Restaure vínculo anterior de identidade do índice |
| Avaliação de prompt candidato | Mesmos limites da avaliação de lançamento | Mova o alias de prompt de volta |
| Testes de componentes | Fixtures para recuperação, ferramentas, parsers | Segure promoção, corrija a versão do componente |
| Promoção de versão | Conjunto coerente de modelo, prompt e índice | Movimento de alias ao conjunto anterior registrado |

Promoção sem portões é editar produção. Portões sem ensaio de rollback é meio pipeline.

## Armadilhas comuns

- Atualizar índices de produção à mão sem verificação de prontidão nem recuperação.
- Editar prompts ao vivo diretamente, em vez de avaliar e promover versões.
- Testar apenas comportamento montado de agente sem fixtures de componentes.
- Promover mudanças de modelo, prompt e índice independentemente em conjuntos incoerentes.
- Pular ensaio de rollback até um incidente estender a interrupção.

## Foco do exame

- Execute sincronização e reconstruções de índice como eventos verificados de pipeline com testes rápidos.
- Promova prompts por portões de avaliação e movimento de alias.
- Teste componentes de recuperação, ferramentas, prompt e parser com fixtures fixas.
- Registre conjuntos coerentes de versões com operações ensaiadas de rollback.

## Resumo

- Mudanças de índice são eventos verificados de pipeline, e não edições manuais.
- Aliases de prompt movem-se apenas após a avaliação da candidata passar nos limites.
- Fixtures de componentes localizam falhas antes de testes montados julgá-las.
- Versões de modelo, prompt e índice promovem como um conjunto coerente único.
- Rollback por alias ou versão é ensaiado antes do dia do lançamento.
