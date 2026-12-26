---
id: dbde-l-024
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-4
lang: pt-br
title: Validar e implantar bundles com a Databricks CLI
summary: Validar e implantar bundles com a Databricks CLI.
origin: ai-draft
sources:
- url: https://docs.databricks.com/gcp/en/dev-tools/cli/bundle-commands
  title: bundle command group
  checked: '2026-12-13'
  expect:
  - databricks bundle validate
  - Deploy a bundle to the remote workspace
- url: https://docs.databricks.com/aws/en/dev-tools/ci-cd/flows
  title: CI/CD workflows on Databricks
  checked: '2026-12-13'
  expect:
  - Validate notebook and workflow functionality with tools, such as Databricks CLI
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
O pipeline de lançamento de uma empresa de logística implanta um bundle que define um job de ingestão de remessas e um pipeline de monitoramento. Um merge recente passou pela análise sintática de YAML, mas falhou durante a implantação porque um campo de recurso estava escrito incorretamente. O pipeline também selecionou o workspace de desenvolvimento quando o operador de lançamento esperava o de staging. O engenheiro de plataforma precisa estabelecer uma sequência repetível da Databricks CLI que detecte problemas de configuração antecipadamente, torne visível a seleção do destino e registre um resultado de implantação controlado.
:::

## O que você precisa saber

### Use o ciclo de vida da CLI de forma deliberada

A Databricks CLI fornece comandos de bundle para validar a configuração, implantar recursos configurados e executar recursos do bundle. A validação verifica se os arquivos de configuração do bundle estão sintaticamente corretos e retorna um resumo da identidade do bundle, do destino, do workspace e do caminho. Também pode emitir avisos quando uma propriedade não está presente no esquema do objeto correspondente. Uma validação bem-sucedida é uma evidência valiosa, mas não prova que todo comportamento em tempo de execução ou regra de negócio esteja correto.

O comando `bundle deploy` implanta os recursos configurados do bundle no destino selecionado. O comando `bundle run` executa um recurso declarado na configuração do bundle, como um job ou pipeline. Esses comandos têm efeitos diferentes. Uma equipe não deve usar um comando que executa um recurso quando a solicitação de lançamento pede apenas a validação da configuração. Da mesma forma, uma implantação bem-sucedida não comprova que as verificações de qualidade de dados do job foram aprovadas.

Use a opção explícita de destino `-t` na automação. Um destino padrão pode ser conveniente para o desenvolvimento local, mas o CI deve indicar o ambiente pretendido em cada comando. Um comando sem destino explícito pode usar qualquer destino configurado como padrão. Esse comportamento passa facilmente despercebido quando a máquina de um desenvolvedor e um executor de CI têm configurações ou arquivos diferentes. Repetir o destino na validação e na implantação facilita a inspeção do registro de lançamento.

### Valide a identidade e o código-fonte antes da implantação

Um pipeline robusto começa em uma revisão conhecida do repositório e em um diretório de trabalho controlado que contém `databricks.yml`. Ele se autentica pelo mecanismo aprovado pela organização, seleciona o destino e valida. Examine a saída da validação para conferir o nome do bundle, o destino, o host do workspace e o caminho de implantação. Um bundle sintaticamente válido direcionado ao workspace errado ainda é um lançamento inseguro.

A CLI pode usar perfis de autenticação configurados ou credenciais baseadas em variáveis de ambiente. Mantenha as credenciais fora do repositório e limite seu escopo à tarefa. Evite imprimir segredos nos logs de compilação. Use credenciais de produção separadas ou etapas de aprovação, se exigidas pela política de acesso da organização. Um pipeline de lançamento deve falhar de forma segura se a autenticação ou a resolução do destino forem ambíguas. Não use um login bem-sucedido como prova de que a identidade tem as permissões corretas ou pretendidas.

A validação não pode comprovar todos os resultados em tempo de execução. Ela não substitui a revisão de código, os testes de integração, as verificações de qualidade de dados nem a análise operacional das alterações nos recursos. O pipeline deve executar as verificações apropriadas para o lançamento: validação da configuração antes da implantação, implantação no workspace pretendido e verificações separadas em tempo de execução ou de dados após a implantação. Preserve a saída dos comandos e a identidade do commit no registro de lançamento, evitando incluir informações confidenciais.

### Trate avisos e falhas como sinais que exigem ação

O comando de validação da CLI pode avisar sobre propriedades não encontradas em um esquema de objeto. Esses avisos podem indicar um erro de digitação, uma propriedade não compatível ou uma incompatibilidade entre o recurso pretendido e o esquema do bundle. Não silencie nem ignore um aviso apenas porque o comando termina com sucesso. Consulte a referência atual de configuração de recursos e corrija a origem ou documente o motivo intencional do aviso.

Quando a validação falhar, não implante ignorando essa etapa. A falha deve bloquear o lançamento até que o bundle seja corrigido e validado novamente. Quando uma implantação falhar parcialmente, examine a saída do comando e o estado do workspace antes de tentar novamente. Evite iniciar lançamentos simultâneos que possam competir para atualizar os mesmos recursos. O log da execução deve distinguir validação, implantação e verificações pós-implantação para que os operadores saibam qual fase falhou.

## Como funciona na prática

A equipe de logística usa um único job de lançamento para uma implantação em staging. A sequência simplificada abaixo pressupõe que o repositório já tenha feito checkout do commit revisado e que a CLI tenha sido instalada e autenticada por um mecanismo seguro do pipeline.

```bash
set -euo pipefail

# Confirm configuration and selected staging destination.
databricks bundle validate -t staging

# Deploy configured assets only after validation succeeds.
databricks bundle deploy -t staging

# Run a declared job when the release procedure calls for it.
databricks bundle run -t staging shipment_ingest
```

A equipe captura o hash do commit antes desta sequência e retém o status dos comandos e as saídas úteis no registro de lançamento. Ela verifica se a validação informa `staging`, o host de workspace esperado e o caminho de bundle esperado. Se o destino ou o workspace não corresponder ao chamado, o lançamento é interrompido antes da implantação. Se a validação informar uma propriedade desconhecida, o engenheiro compara a chave com o esquema de objeto compatível e corrige o bundle, em vez de tratar o aviso como um problema cosmético inofensivo.

A execução do job após a implantação é uma ação operacional separada. Alguns lançamentos podem implantar recursos sem executar imediatamente um job de produção, especialmente quando a execução é controlada pela agenda. Uma verificação em staging pode executar explicitamente o job do bundle e, em seguida, inspecionar o estado e as saídas da execução. Um lançamento de produção deve seguir a política de execução aprovada e proteger os dados de produção. A linha de comando não deve incluir segredos disfarçados de argumentos `--var`, pois argumentos de comandos podem ficar expostos em listagens de processos ou logs. Use um mecanismo seguro para fornecer credenciais e mantenha os valores das variáveis sem informações confidenciais sempre que possível.

Se o bundle definir vários destinos, valide e implante com o mesmo destino explícito. Não valide `staging` e depois implante sem informar o destino, pois um padrão pode apontar para outro lugar. Para um lançamento de produção, use `databricks bundle validate -t prod` seguido de `databricks bundle deploy -t prod`, com uma etapa de aprovação entre eles se a política exigir. Valide novamente após qualquer alteração no código-fonte; um resultado de validação de uma revisão anterior não aprova edições posteriores.

| Ação da CLI | Objetivo principal | O que não comprova |
|---|---|---|
| `databricks bundle validate -t staging` | Verificar a configuração do bundle e mostrar a identidade da implantação | Sucesso em tempo de execução, lógica de negócio correta ou resultado seguro para os dados |
| `databricks bundle deploy -t staging` | Implantar os recursos configurados do bundle no destino selecionado | Que a execução de um job ou a verificação de qualidade de dados foi bem-sucedida |
| `databricks bundle run -t staging shipment_ingest` | Executar um recurso declarado | Que outro destino foi implantado ou testado |
| Revisar a saída do comando | Confirmar o destino e investigar avisos | Que as credenciais ou permissões sejam apropriadas por si só |

:::predict O chamado de lançamento indica `staging`, mas `databricks bundle validate -t staging` informa um host de workspace que pertence ao ambiente de desenvolvimento e alerta sobre uma propriedade de recurso desconhecida. Ainda não houve implantação. O que o operador deve fazer antes de continuar?
Pare antes da implantação. Compare o host efetivo e a identidade autenticada com o chamado, verifique a propriedade desconhecida no esquema compatível e corrija o bundle ou a configuração do destino. Valide novamente o mesmo destino explícito e a mesma revisão de origem. O comando terminar sem erro não comprova que o workspace ou os recursos estão corretos.
:::

:::warning Armadilhas comuns
- **Validar sem especificar o destino no CI.** Indique explicitamente o destino para que um padrão configurado não altere o destino silenciosamente.
- **Tratar a validação como um teste de integração.** Execute separadamente as verificações necessárias do job ou pipeline e examine os resultados.
- **Ignorar avisos do esquema.** Verifique se uma propriedade é compatível e corrija erros de digitação antes da implantação.
- **Implantar após uma validação malsucedida.** Configure a etapa de validação para bloquear a implantação.
- **Validar uma revisão e implantar outra.** Vincule as duas etapas ao mesmo commit revisado e execute novamente as verificações após alterações.
- **Imprimir valores confidenciais de comandos nos logs.** Use o tratamento seguro de credenciais e mantenha informações secretas fora da saída dos comandos.
:::

:::exam-lens Foco do exame
- Diferencie os comandos de validação, implantação e execução pelos seus efeitos.
- Use os comandos de bundle da Databricks CLI com um destino explícito na automação.
- Interprete a saída e os avisos da validação como sinais de configuração.
- Identifique quais verificações devem ocorrer fora da validação do bundle, incluindo verificações em tempo de execução e de dados.
- Crie uma sequência de lançamento que bloqueie a implantação quando a validação falhar.
:::

## Resumo

- `bundle validate` verifica a configuração e informa a identidade do bundle, do destino e do workspace.
- `bundle deploy` implanta recursos, enquanto `bundle run` executa um recurso declarado.
- A seleção explícita do destino torna a automação mais previsível e fácil de revisar.
- A validação é necessária, mas não comprova a correção em tempo de execução nem a qualidade dos dados.
- Preserve a revisão do código-fonte e as evidências do lançamento, e mantenha as credenciais fora dos logs.
