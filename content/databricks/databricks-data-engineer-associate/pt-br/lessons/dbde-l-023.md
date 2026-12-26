---
id: dbde-l-023
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-3
lang: pt-br
title: Promover recursos do bundle entre destinos de workspace
summary: Promover recursos do bundle entre destinos de workspace.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/settings
  title: Declarative Automation Bundles configuration
  checked: '2026-12-13'
  expect:
  - databricks.yml
  - databricks bundle deploy -t prod
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/overrides
  title: Override with target settings
  checked: '2026-12-13'
  expect:
  - takes precedence over
  - target settings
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
Uma equipe de análise de dados da área da saúde aprovou um pipeline diário de sinistros em seu workspace de desenvolvimento. Agora, a equipe precisa testar as mesmas definições de recursos em um workspace de qualidade e, posteriormente, promovê-las para produção. Em versões anteriores, notebooks e configurações de tarefas eram copiados manualmente, o que resultava em agendamentos e políticas de novas tentativas diferentes em cada workspace. O gerente de releases quer um único bundle declarativo, destinos de implantação explícitos e uma separação clara entre promover configurações e mover dados.
:::

## O que você precisa saber

### Um bundle descreve recursos implantáveis

Um Declarative Automation Bundle agrupa configurações e ativos de código-fonte para implantação. Seu arquivo raiz `databricks.yml` define o bundle e pode incluir arquivos de configuração de recursos. Os recursos podem descrever tarefas, pipelines e outros ativos de workspace compatíveis. Manter essas definições no controle de versão permite que a equipe revise as alterações junto com o código do aplicativo e implante a revisão aprovada em mais de um workspace.

Um destino é um contexto de implantação nomeado. Ele pode fornecer configurações de conexão com o workspace e valores ou substituições específicos do destino. Os destinos não são cópias independentes de um projeto. São seleções que combinam configurações compartilhadas com definições específicas de um destino. Um bundle pode ter um destino padrão, mas uma implantação em produção ainda deve especificar o destino em uma etapa de release controlada. O comando deve identificar o destino pretendido, e a credencial ou entidade de serviço usada nessa etapa deve ter apenas as permissões necessárias para realizar o trabalho.

Os destinos permitem que uma organização separe os workspaces de desenvolvimento, teste e produção, mas somente o nome do destino não comprova que o workspace correto está configurado. Um host ou perfil incorreto pode direcionar um bundle válido para o local errado. Revise tanto o destino lógico quanto a identidade efetiva do workspace. Quando apropriado, defina um caminho de implantação distinto para cada ambiente. Substituições de bundle, como `${bundle.target}`, podem ajudar a criar caminhos distintos e reduzir colisões quando vários destinos implantam o mesmo nome de bundle.

### Promover significa implantar a mesma revisão aprovada

Um processo seguro de promoção avança uma revisão versionada do código-fonte pelos ambientes. A equipe valida e implanta um commit no destino de teste, executa as verificações de aceitação e, após a aprovação, implanta esse mesmo commit em produção. Recompilar ou editar arquivos entre o teste e a produção enfraquece as evidências: a implantação em produção deixa de ser o artefato aprovado nas verificações anteriores.

Uma implantação de bundle gerencia os recursos configurados do workspace. Ela não copia os dados de origem do desenvolvimento para a produção e não torna os dados de produção seguros para testes. A promoção de dados, a migração de esquema e a implantação de recursos de workspace são questões distintas. Use catálogos e locais de armazenamento específicos para cada ambiente, para que um teste de integração não sobrescreva tabelas de produção. Quando o aplicativo precisar de dados iniciais ou representativos, associe a promoção da configuração a uma estratégia de dados explícita.

As configurações de destino do bundle podem substituir valores compartilhados. Por exemplo, um destino pode alterar um caminho de workspace, uma variável, uma configuração de cluster de tarefa ou uma configuração de artefato. A configuração no nível do destino tem precedência quando a mesma configuração compatível é definida nos dois níveis. Algumas configurações de recursos são combinadas usando chaves correspondentes, como uma chave de tarefa ou de cluster de tarefa. Um erro de digitação no identificador correspondente pode impedir a combinação das configurações pretendidas. Valide o bundle e inspecione a configuração resolvida, em vez de presumir que chaves YAML visualmente semelhantes são combinadas conforme esperado.

### Planeje o acesso e o ciclo de vida com cuidado

Uma identidade de implantação deve ser gerenciada pelo processo de autenticação aprovado pela organização. Não coloque um token de acesso pessoal no controle de versão nem em uma variável comum do bundle. Separe as identidades entre ambientes quando a política exigir limites diferentes de aprovação ou acesso. Limite o acesso de gravação aos recursos de produção e preserve o registro de release que vincula o commit, o destino, o aprovador e o resultado da implantação.

Uma implantação em um destino pode atualizar os recursos do workspace descritos pelo bundle. Remover um recurso da configuração ou alterar definições relacionadas à identidade pode ter consequências que vão além de uma simples edição. Antes de usar comandos que removem recursos implantados, revise cuidadosamente o comportamento do ciclo de vida documentado da CLI e a alteração proposta. Lançamentos em produção devem incluir um plano explícito de reversão ou recuperação do pipeline de dados, e não apenas um arquivo YAML anterior. Para dados com estado, reverter o código não necessariamente desfaz os registros já gravados.

## Como funciona na prática

Suponha que a equipe de sinistros defina uma tarefa e um pipeline no bundle. As configurações do destino selecionam o workspace e o catálogo de cada ambiente. O exemplo abreviado ilustra a estrutura do destino; use identificadores reais de workspace e de recursos somente na configuração protegida da equipe.

```yaml
bundle:
  name: claims_curated

workspace:
  host: ${var.workspace_host}

variables:
  workspace_host:
    description: Workspace URL for selected deployment target
  claims_catalog:
    description: Governed catalog for the selected environment

targets:
  test:
    variables:
      workspace_host: https://test-workspace.example
      claims_catalog: claims_test
  prod:
    variables:
      workspace_host: https://prod-workspace.example
      claims_catalog: claims
```

A definição do recurso faz referência à variável do catálogo. Para um candidato a release, a CI faz checkout do commit aprovado, autentica no workspace de teste e executa a validação do bundle para `test`. O revisor confirma que a saída identifica o bundle, o destino e o workspace esperados. O pipeline é implantado com `databricks bundle deploy -t test` e, em seguida, executa verificações de aceitação em ambiente não produtivo no catálogo de teste. Se uma verificação falhar, a equipe corrige o código-fonte, revisa um novo commit e repete a implantação de teste.

Após a aprovação, a promoção para produção faz checkout do mesmo commit testado. A CI usa a identidade de implantação de produção, valida com `-t prod` e confirma o workspace informado antes da implantação. O registro de release guarda o hash do commit, o destino, a identidade e o resultado. Em seguida, o pipeline é monitorado para confirmar que foi iniciado com sucesso e gravou as tabelas esperadas. Se a implantação for concluída, mas a verificação de qualidade dos dados falhar, a resposta ao incidente deve levar em conta os dados já gravados. Uma reversão do código-fonte pode restaurar uma definição anterior da tarefa, mas não desfaz automaticamente as alterações nas tabelas.

É importante distinguir a promoção de ativos do workspace da promoção de dados. Um bundle pode implantar uma tarefa que faz referência a um catálogo, mas isso não transforma um conjunto de dados de desenvolvimento em um conjunto de dados de produção só porque o recurso foi implantado. Mantenha as credenciais de produção e as permissões sobre os dados fora da etapa de teste. Use dados sintéticos ou de teste aprovados nos ambientes inferiores e verifique a resolução do catálogo antes de qualquer operação de gravação.

| Atividade de release | O que avança | Evidências a reter |
|---|---|---|
| Validar o destino | Configuração e contexto de implantação selecionado | Saída da CLI, destino, identidade do workspace |
| Implantar em teste | Recursos do bundle no workspace de teste | Commit, resultado da implantação, relatório de teste |
| Aprovar a promoção | Revisão testada do código-fonte | Revisão e aprovação do release |
| Implantar em produção | A mesma revisão do bundle em produção | Commit, destino, identidade, resultado da implantação |
| Verificar a operação | Comportamento em tempo de execução e resultados dos dados | Execução da tarefa, verificações de dados, registro de incidente se necessário |

:::predict O commit `a71c9d2` passou nos testes de aceitação do workspace de teste, mas uma edição posterior alterou a política de novas tentativas do job antes do comando de produção. O registro de lançamento ainda aponta para `a71c9d2`. Que evidência falta e o que deve acontecer?
A origem de produção já não corresponde à revisão testada; portanto, a aceitação existente não cobre a política de tentativas editada. Crie e revise um novo commit, implante essa mesma revisão no ambiente de teste, repita a aceitação e só então promova-a após aprovação. Mantenha a implantação de produção parada até que as revisões testada e implantada coincidam.
:::

```oca-lab
{
  "id": "dbde-023-promotion-branch",
  "type": "branch",
  "title": "Promova a revisão aprovada do bundle",
  "start": "test",
  "nodes": {
    "test": {
      "prompt": "O commit a71c9d2 passou na aceitação de teste, mas a ramificação agora contém uma alteração não testada na política de tentativas. O que o responsável pelo lançamento deve fazer?",
      "choices": [
        {
          "label": "Implantar a ramificação editada em produção porque o bundle já passou na validação.",
          "verdict": "avoid",
          "outcome": "A produção receberia uma revisão não testada",
          "explain": "A validação e a aceitação de a71c9d2 não abrangem a alteração posterior na política de tentativas. Uma verificação de configuração bem-sucedida não prova que o comportamento alterado passou nos testes."
        },
        {
          "label": "Crie e revise um novo commit, implante esse mesmo commit no ambiente de teste e repita os testes de aceitação.",
          "verdict": "best",
          "outcome": "A evidência de teste pode ser vinculada à revisão candidata",
          "explain": "A promoção é justificável quando a revisão testada é a mesma aprovada para produção. A política de tentativas alterada precisa de evidência própria de aceitação.",
          "next": "production"
        }
      ]
    },
    "production": {
      "prompt": "O novo commit passa no teste. Durante a validação, o destino de produção informa um host de workspace inesperado. Qual é a próxima ação de lançamento?",
      "choices": [
        {
          "label": "Pare, confira o host e a identidade do destino com o chamado de lançamento e valide novamente antes da implantação.",
          "verdict": "best",
          "outcome": "O destino de produção é verificado antes de qualquer alteração",
          "explain": "O rótulo do destino não comprova a identidade do workspace. Resolva a divergência do host enquanto nenhum recurso de produção tiver sido alterado."
        },
        {
          "label": "Implante mesmo assim e confira o workspace depois que os recursos aparecerem.",
          "verdict": "avoid",
          "outcome": "Um bundle válido poderia ser aplicado ao workspace errado",
          "explain": "Inspecionar depois da implantação é tarde demais para impedir uma gravação no destino incorreto. Confirme a identidade efetiva antes da implantação."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Copiar recursos manualmente entre workspaces.** Implante a revisão aprovada do bundle em cada destino pretendido.
- **Presumir que o rótulo do destino identifica o workspace.** Verifique o host efetivo e a identidade autenticada antes de implantar.
- **Tratar a promoção de recursos como promoção de dados.** Gerencie conjuntos de dados, esquemas e dados de teste com um plano de dados separado.
- **Testar um commit e implantar outro.** Promova a mesma revisão aprovada do código-fonte que passou nas verificações de aceitação.
- **Dar ao pipeline de teste acesso de gravação à produção.** Use catálogos específicos para cada ambiente e identidades de implantação com privilégios mínimos.
- **Presumir que todas as substituições de destino são combinadas automaticamente.** Faça a correspondência correta das chaves dos recursos e inspecione a configuração resolvida.
:::

:::exam-lens Foco no exame
- Explique como os destinos de bundle representam contextos de implantação.
- Escolha uma abordagem que promova recursos aprovados entre workspaces de forma consistente.
- Identifique por que é necessário verificar tanto a identidade do workspace quanto a seleção do destino.
- Diferencie a implantação de ativos do workspace da movimentação ou migração de dados.
- Descreva como as configurações no nível do destino afetam a configuração compartilhada dos recursos.
:::

## Resumo

- Um bundle mantém as definições de recursos em um projeto versionado que pode ser implantado em vários destinos.
- Um destino combina configurações compartilhadas com definições de workspace e recursos específicas do ambiente.
- Promova a mesma revisão testada do código-fonte em cada ambiente e retenha as evidências da implantação.
- A implantação de recursos não move nem higieniza os dados subjacentes.
- Verifique a identidade do workspace, os limites de acesso e os efeitos nos dados antes de gravar em produção.
