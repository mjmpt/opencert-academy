---
id: ghactions-l-003
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-3
lang: pt-br
title: Dependências entre jobs e caminhos condicionais do fluxo de trabalho
summary: Modele dependências e condições de jobs para que verificações obrigatórias sejam pré-requisitos para as publicações e os diagnósticos
  tratem falhas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.needs
  - if conditional
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference
  checked: '2026-12-13'
  expect:
  - Contains the outputs of all jobs that are defined as a dependency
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
Uma empresa de agendamento médico publica uma aplicação web a partir de um monorepo. O fluxo de trabalho atual executa testes unitários, empacota a aplicação e implanta uma prévia para cada pull request. Uma falha no empacotamento não interrompe a implantação porque os jobs não têm relação de dependência. O gerente de releases precisa que os testes sejam pré-requisito para o empacotamento e que o empacotamento seja pré-requisito para a implantação da prévia, enquanto um job de diagnóstico continua sendo executado após falhas.
:::

## O que você precisa saber

### Jobs e etapas têm funções diferentes

Um fluxo de trabalho contém jobs, e cada job contém etapas ordenadas. Uma etapa pode executar um comando de shell ou invocar uma ação. As etapas de um job compartilham o espaço de trabalho do executor, mas cada etapa é executada em seu próprio processo. Esse limite entre processos é importante: alterar uma variável de shell em uma etapa não a torna uma variável de ambiente na etapa seguinte. Use um arquivo de ambiente ou uma saída explícita quando uma etapa posterior precisar de um valor calculado.

Jobs são unidades separadas agendadas em executores. Eles podem ser executados simultaneamente, a menos que o fluxo de trabalho declare dependências. `jobs.<job_id>.needs` nomeia os jobs pré-requisitos. Um job dependente normalmente aguarda até que seus pré-requisitos sejam concluídos com sucesso. Um grafo de dependências pode expressar uma sequência de release sem obrigar verificações não relacionadas a aguardar. Se `package` depender de `test`, e `deploy` depender de `package`, a ordem fica clara. Um job de lint independente desses jobs pode ser executado ao mesmo tempo.

O contexto `needs` expõe resultados e saídas dos jobs pré-requisitos. Um job pode ler uma saída nomeada somente quando o job que a produz a declara como saída. Uma dependência entre jobs não copia arquivos entre executores. Se um job criar um pacote e outro precisar dos dados desse pacote, use o gerenciamento de artefatos; uma dependência apenas estabelece a ordem e fornece metadados do job.

### As condições selecionam o trabalho

A chave `if` avalia uma expressão para decidir se um job ou uma etapa deve ser executado. O GitHub avalia a condição antes de encaminhar essa unidade ao executor. Uma condição pode referenciar contextos como `github`, `needs` ou `vars`, conforme a disponibilidade de contexto documentada para essa chave. Variáveis de ambiente do shell existem no executor e não ficam automaticamente disponíveis enquanto o GitHub decide se deve encaminhar um job.

Um job ignorado informa um resultado de ignorado. Isso pode afetar jobs subsequentes, pois as dependências normalmente exigem conclusão bem-sucedida. As funções de status `success()`, `failure()`, `cancelled()` e `always()` permitem que um fluxo de trabalho expresse comportamentos em relação ao trabalho anterior. Elas não são intercambiáveis. Uma ação de diagnóstico ou limpeza que deva ser executada após uma dependência com falha precisa de uma condição que permita esse resultado, muitas vezes com `always()` e uma condição de guarda mais específica. Use `always()` com cuidado para trabalhos que realmente devam ser executados mesmo quando tarefas anteriores falharem ou forem canceladas. Uma implantação não deve usá-la para ignorar uma falha na barreira de testes.

Para condicionais de `if`, o invólucro `${{ }}` é opcional na posição condicional documentada. Na maioria dos outros campos do fluxo de trabalho, as expressões usam o invólucro. Mantenha a sintaxe das expressões explícita quando isso ajudar os revisores a distinguir a avaliação de expressões do texto YAML literal. Uma condição como `if: github.ref == 'refs/heads/main'` é avaliada pelo Actions, não pelo Bash. Escrever `if: $BRANCH == main` não invoca a avaliação do shell.

### A política de falhas deve estar no grafo

Um fluxo de trabalho deve deixar sua política de falhas visível. `continue-on-error` em uma etapa ou job permite que a execução prossiga apesar de uma falha, mas altera a semântica do resultado. `strategy.fail-fast` afeta jobs de matriz, não uma cadeia comum de jobs. Um grafo de release robusto explicita as barreiras obrigatórias e limita falhas toleradas a trabalhos realmente opcionais, como um relatório de compatibilidade que não bloqueia a publicação.

Um job que depende de vários pré-requisitos aguarda os resultados das dependências exigidas. Uma condição pode substituir o comportamento padrão de sucesso, então a expressão deve ser revisada junto com `needs`. Se um job usar `always()` sem verificar os resultados anteriores, ele poderá publicar apesar de uma falha na compilação. Por outro lado, um job de auditoria que deva coletar logs após uma falha pode ser configurado para ser executado, enquanto a implantação permanece bloqueada.

## Como funciona na prática

O gerente de releases define testes, empacotamento, prévia e diagnósticos. Os vínculos `needs` codificam a ordem exigida. O job de diagnóstico pode ser executado após o término do job de testes, independentemente do resultado. A prévia não tem essa substituição, portanto uma falha no empacotamento a bloqueia.

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test.sh

  package:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/package.sh

  preview:
    needs: package
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/deploy-preview.sh

  diagnostics:
    needs: test
    if: ${{ always() }}
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/collect-diagnostics.sh
```

Este exemplo simples demonstra a ordem, mas não transfere um pacote de `package` para `preview`. Se os comandos forem executados em executores hospedados separados, o job de empacotamento deverá enviar um artefato e o job da prévia deverá baixá-lo. Caso contrário, cada job começa com seu próprio sistema de arquivos do executor. A equipe também deve decidir se os diagnósticos precisam de checkout, credenciais ou apenas dos metadados da execução. Dar segredos de implantação ao job de diagnóstico criaria acesso desnecessário.

Durante a revisão, percorra os caminhos de sucesso e de falha. Se os testes forem bem-sucedidos, o empacotamento começa e, em seguida, a prévia é iniciada. Se um teste falhar, o empacotamento será ignorado e a prévia não poderá ser implantada. Os diagnósticos ainda começam depois que o resultado dos testes é conhecido. Se alguém cancelar a execução, talvez a política de diagnóstico precise distinguir cancelamento de falha. A função de status selecionada deve corresponder a essa política, em vez de atuar como uma permissão geral para ignorar bloqueios.

Uma implantação geralmente precisa de uma condição de branch ou evento além das dependências entre jobs. Por exemplo, execuções de pull request podem compilar prévias, enquanto apenas uma branch protegida pode publicar em produção. Mantenha a condição de evento ou ref no limite da implantação. Não dependa de um job anterior para tornar impossível uma implantação insegura, caso o próprio job de implantação possa ser invocado em outro evento.

### Escolha de uma estrutura

| Requisito | Mecanismo do fluxo de trabalho | Significado operacional |
|---|---|---|
| Ordenar jobs | `needs` | Aguardar os jobs pré-requisitos e inspecionar seus resultados |
| Selecionar um job ou uma etapa | `if` | Avaliar uma expressão antes da execução no executor |
| Evitar que análises opcionais bloqueiem | `continue-on-error` | Registrar a falha e permitir que o trabalho configurado prossiga |
| Preservar arquivos entre jobs | Enviar e baixar artefatos | Mover dados entre ambientes isolados de execução |

### Revise os dois caminhos no grafo de dependências

Para o workflow de agendamento, monte uma pequena tabela de execução antes de alterar o YAML. Registre o que deve acontecer quando os testes passam, falham ou são cancelados. Em caso de sucesso, a cadeia de dependências permite o empacotamento e depois a implantação de visualização. Se o teste falhar, o comportamento padrão das dependências impede o empacotamento e, portanto, a visualização não pode prosseguir. O job de diagnóstico tem outro objetivo e pode ser executado depois que o resultado do teste for conhecido. Sua condição deve ser específica o bastante para coletar evidências sem se tornar uma rota alternativa de implantação.

Um job ignorado não é o mesmo que um job com falha. Um check obrigatório ignorado porque um filtro de caminho ou uma condição não correspondeu pode exigir tratamento diferente de um job que foi executado e retornou falha. Revise as expectativas de proteção de branch junto com as condições do workflow para que um gate de release ignorado não seja confundido com validação bem-sucedida. Se um job usa saídas de `needs`, confirme que o produtor realmente executou e declarou a saída. Se um job posterior precisar de um arquivo de pacote, transfira o artefato em vez de presumir que o grafo de dependências copiou o workspace do runner.

Depois da alteração, inspecione uma execução bem-sucedida e uma execução de falha controlada fora de produção. Confirme que os diagnósticos são executados conforme o esperado, que a visualização continua bloqueada quando o job de empacotamento não tem sucesso e que nenhum job com segredos fica acessível por uma condição destinada apenas a relatórios. Essa revisão dos caminhos é mais precisa do que testar somente uma compilação bem-sucedida.

:::predict Evidência: `preview` depende de `package`, `package` depende de `test`, e `diagnostics` depende de `test` com `if: ${{ always() }}`. Quando `test` falha, quais jobs devem prosseguir?
Resposta: `package` e `preview` continuam bloqueados pela dependência malsucedida, enquanto `diagnostics` pode ser executado após o resultado do teste para coletar evidências; `always()` não deve ser adicionado à implantação.
:::

:::warning Armadilhas comuns
- **Presumir que os jobs são executados sequencialmente porque estão listados nessa ordem no YAML.** Adicione `needs` para cada dependência exigida; a ordem das declarações, por si só, não estabelece um grafo de jobs.
- **Presumir que `needs` transporta um diretório de compilação.** Os jobs podem usar executores diferentes. Transfira arquivos como artefatos ou reconstrua-os deliberadamente.
- **Usar `always()` na implantação.** Isso pode permitir que trabalhos posteriores prossigam após a falha de um pré-requisito. Restrinja seu uso a diagnósticos ou limpeza e proteja a implantação com barreiras de sucesso.
- **Colocar sintaxe de shell em uma condição do Actions.** As condições são expressões avaliadas pelo Actions antes do encaminhamento ao executor. Use o contexto e os operadores de expressão corretos.
- **Definir `continue-on-error` em uma barreira obrigatória.** Isso altera se uma falha bloqueia o trabalho subsequente. Mantenha as verificações obrigatórias como bloqueadoras e documente as verificações opcionais.
:::

:::exam-lens Foco no exame
- Leia um fluxo de trabalho como um grafo de jobs, não como um script de cima para baixo.
- Identifique a função de `needs` e os metadados disponíveis por meio de `needs`.
- Preveja se as condições `if` são executadas no momento da orquestração do fluxo de trabalho ou no executor.
- Diferencie um pré-requisito ignorado ou com falha de uma transferência de artefato.
- Selecione uma função de status que permita diagnósticos sem ignorar uma barreira de implantação.
:::

## Resumo

- As etapas são ordenadas dentro dos jobs, enquanto os jobs precisam de dependências explícitas para definir a ordem.
- Os jobs não compartilham automaticamente os sistemas de arquivos dos executores.
- As condições são avaliadas pelo GitHub Actions antes da execução do trabalho selecionado.
- As funções de status podem permitir diagnósticos após falhas, portanto use-as de forma restrita.
- Um grafo de release deve facilitar a inspeção das barreiras obrigatórias e das verificações opcionais.
