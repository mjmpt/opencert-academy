---
id: dbx-l-4.5
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.5
lang: pt-br
title: Registrar um modelo no Unity Catalog usando MLflow
summary: Registro no Unity Catalog publica modelos como ativos governados. Versões e aliases tornam promoção e rollback operações limpas. Colocação
  em catálogo e privilégios governam o ciclo de vida do modelo. Linhagem liga comportamento de produção a evidência produtora. Artefatos de execução
  são saída de desenvolvimento, versões registradas são lançamentos.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow/models/
  title: Log, load, and register MLflow models (Databricks docs)
  checked: 2026-12-10
  expect:
  - Python MLflow models
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
  title: What is Unity Catalog (Databricks docs)
  checked: 2026-12-10
  expect:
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
O artefato RAG é registrado e testado em um experimento. Equipes de produção agora precisam de uma versão governada e nomeada que possam implantar, permisionar e reverter sem caçar execuções em notebooks. O engenheiro deve registrar o modelo no Unity Catalog pelo MLflow, com disciplina de catálogo e esquema, aliases ou versões que o processo de implantação possa mirar e permissões que revisores possam auditar.
:::

## O que você precisa saber

### Registro publica uma identidade governada de modelo

Registrar um modelo em um experimento registra um artefato de execução. Registrar no Unity Catalog publica esse artefato sob um nome em três partes em um catálogo e esquema, onde o acesso é governado como outros ativos de dados. O modelo registrado se torna a unidade implantável que endpoints de serviço, aliases e processos de promoção referenciam. Equipes param de implantar identificadores de execução copiados de notebooks e começam a implantar versões nomeadas com linhagem de volta à execução que as produziu. Enunciados de exame que contrastam artefatos de experimento com modelos governados de produção apontam para esta etapa. Registro é o momento em que um modelo se torna ativo organizacional, em vez de saída pessoal de execução.

### Disciplina de versão e alias orienta a implantação

Modelos registrados carregam versões, e aliases podem apontar para versões por ambiente, como um alias de produção que o processo de serviço mira. Implantação promove então um alias após avaliação, e rollback move o alias de volta, sem reconstruir artefatos. A disciplina é implantar versões registradas por aliases e manter imutável a versão que satisfaz a avaliação. Editar uma versão no lugar destrói a cadeia de evidência que justificou o lançamento. Enunciados que descrevem implantações reconstruídas à mão por ambiente, ou rollbacks que exigem arqueologia de código, perdem a disciplina de alias. Nomeie o alias que o endpoint consome e a versão para a qual ele deve apontar em cada ambiente.

### Permissões no objeto de catálogo governam o ciclo de vida

Privilégios do Unity Catalog decidem quem pode ver, implantar ou gerenciar o modelo registrado, espelhando a disciplina de acesso da lição de endpoint. Registro em um esquema governado torna esses privilégios aplicáveis e auditáveis. Um modelo registrado em um esquema pessoal com compartilhamento amplo recria o problema do notebook em escala de catálogo. Escolha deliberadamente catálogo e esquema de produção, conceda direitos de implantação estreitamente e registre o dono. O exame codifica falhas de propriedade como cláusulas sobre qualquer pessoa poder substituir o modelo de produção. A cura é colocação em catálogo mais disciplina de privilégios, declarada no desenho.

### Linhagem conecta o modelo a sua evidência

Um modelo registrado deve remontar à execução, código, dados e avaliação que o produziram por linhagem do MLflow e governança do Unity Catalog. Quando um incidente pergunta qual corpus ou prompt produziu este comportamento, linhagem é o caminho de resposta. Registro sem linhagem força reexecutar histórico a partir de registros de chat. Mantenha links de experimento, identificadores de conjuntos de dados e resultados de avaliação anexados ao registro de registro. Esse hábito de rastreabilidade completa o ciclo de vida da avaliação do domínio três à implantação do domínio quatro. Opções que registram um artefato nu sem linhagem nem plano de alias descrevem metade de um processo de lançamento, e o exame espera a cadeia inteira nomeada.

## Como funciona na prática

O exemplo define o registro do Unity Catalog, registra o modelo com uma assinatura e o registra sob um nome em três partes. Nomes de catálogo, esquema e modelo são valores de implantação que uma equipe substitui.

```python
import mlflow

mlflow.set_registry_uri('databricks-uc')
model_name = 'main.rag.manuals_chain'

with mlflow.start_run():
    mlflow.pyfunc.log_model(
        artifact_path='model',
        python_model=ChainModel(),
        signature=signature,
        input_example={'question': 'how do returns work?'},
        registered_model_name=model_name,
    )
```

A chamada de registro vincula três decisões de uma vez: o nome governado em três partes, a assinatura que clientes miram e o exemplo de entrada que testes de implantação repetem. ChainModel representa a classe pyfunc da lição anterior. Após o registro, processos de implantação miram versões e aliases de main.rag.manuals_chain, em vez de artefatos de execução. Revisores verificam colocação em catálogo, privilégios e links de linhagem ao lado da chamada. No exame, quando um enunciado pergunta como um modelo testado em notebook se torna o modelo de produção, percorra esta sequência: registre com assinatura e exemplos, registre no Unity Catalog sob um nome governado, implante uma versão por um alias e mantenha linhagem à execução produtora.

Governança de alias precisa do mesmo cuidado que colocação de modelo. Aliases de produção devem mover-se apenas pelos portões de pipeline da avaliação, com identidade móvel e motivo registrados, porque um alias é efetivamente um ponteiro de produção que qualquer pessoa com direitos pode balançar. Revise histórico de alias durante incidentes para reconstruir qual versão serviu a qual janela de tráfego. Equipes que movem aliases casualmente perdem a capacidade de responder perguntas básicas de responsabilidade após um incidente. O exame codifica caos de alias como confusão de versão durante rollback. Mantenha movimento de alias estreito, registrado e reversível, e o modelo registrado se torna a unidade estável de implantação que o registro prometeu em primeiro lugar.

### Comparação

| Elemento de registro | Propósito | Falha quando pulado |
| --- | --- | --- |
| Nome de catálogo em três partes | Identidade e colocação governadas de modelo | Artefatos pessoais de execução caçados no momento da implantação |
| Versão e alias | Promoção e rollback sem reconstruções | Implantações reconstruídas à mão por ambiente |
| Privilégios sobre o modelo | Quem pode implantar ou substituir produção | Qualquer pessoa pode trocar o artefato de produção |
| Linhagem à execução e avaliação | Rastrear incidentes a evidência produtora | Histórico reconstruído a partir de registros de chat |

Registro transforma um artefato de experimento em uma identidade governada, implantável e pronta para rollback de modelo.

Um ticket de lançamento indica uma versão do modelo, mas omite o catálogo e o esquema. Dois ambientes contêm modelos com o mesmo nome abreviado e número de versão. Comece pela execução aprovada e registre o nome completo registrado, a versão e o artefato de origem. Carregue essa versão específica usando a identidade de implantação pretendida e compare o resultado de uma entrada conhecida com o registro de validação. Se a equipe usar um alias para promoção, capture a versão resolvida antes e depois da alteração. Assim, outro operador poderá determinar se uma resposta inesperada veio de um artefato registrado diferente ou de uma mudança fora do modelo.

:::predict Um modelo RAG testado existe apenas em uma execução de experimento, mas a produção precisa de um nome governado, versão, permissões e reversão. Que etapa de registro está faltando?
Registre o modelo MLflow testado no Unity Catalog, revise a responsabilidade e o acesso e implante uma versão registrada específica. Preserve as evidências de execução e avaliação e mantenha uma versão anterior disponível para reversão controlada.
:::

:::warning Armadilhas comuns
- Implantar artefatos de execução de experimento diretamente, em vez de versões governadas registradas.
- Reconstruir por ambiente, em vez de promover versões por aliases.
- Registrar em esquemas pessoais sem disciplina de privilégios nem propriedade.
- Editar versões no lugar e destruir cadeias de evidência de avaliação.
- Registrar sem linhagem a registros de execução, dados e avaliação.
:::

:::exam-lens Foco do exame
- Registre artefatos registrados no Unity Catalog sob nomes governados em três partes.
- Implante versões imutáveis por aliases de ambiente para promoção e rollback.
- Aplique privilégios de catálogo e propriedade ao modelo registrado.
- Preserve linhagem do registro de volta a execução, dados e avaliação.
:::

## Resumo

- Registro no Unity Catalog publica modelos como ativos governados.
- Versões e aliases tornam promoção e rollback operações limpas.
- Colocação em catálogo e privilégios governam o ciclo de vida do modelo.
- Linhagem liga comportamento de produção a evidência produtora.
- Artefatos de execução são saída de desenvolvimento, versões registradas são lançamentos.
