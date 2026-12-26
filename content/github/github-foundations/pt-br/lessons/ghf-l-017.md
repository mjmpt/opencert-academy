---
id: ghf-l-017
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.1
lang: pt-br
title: Automatize o trabalho no repositório com o GitHub Actions
summary: Entenda workflows, eventos, jobs, runners e actions para que verificações rotineiras sejam executadas no momento certo do ciclo de vida
  de um repositório.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/get-started/understand-github-actions
  title: Understanding GitHub Actions
  checked: '2026-12-13'
  expect:
  - automate your build, test, and deployment pipeline
- url: https://docs.github.com/en/actions/writing-workflows/choosing-when-your-workflow-runs/events-that-trigger-workflows
  title: Events that trigger workflows
  checked: '2026-12-13'
  expect:
  - specific activity on GitHub happens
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
Uma equipe de software financeiro tem um pull request que altera um serviço de reconciliação de pagamentos. Atualmente, os revisores pedem que o autor execute manualmente a formatação e os testes unitários, e às vezes uma mesclagem é feita sem nenhuma dessas verificações. A equipe quer um workflow repetível que seja executado em pull requests e apresente um resultado visível antes da mesclagem.
:::

## O que você precisa saber

### Um workflow descreve o trabalho automatizado do repositório

O GitHub Actions é uma plataforma de integração contínua e entrega contínua. Um workflow é um processo automatizado configurável, definido em um arquivo YAML no repositório. Ele pode compilar e testar pull requests, implantar alterações mescladas ou responder a outras atividades do repositório. Os workflows são versionados junto com o código-fonte, então uma alteração na automação pode ser revisada e revertida como qualquer outra alteração de código.

Um workflow começa quando ocorre um evento de disparo configurado. Os eventos incluem atividades do repositório, como um push ou pull request. Dependendo do disparador, os workflows também podem ser executados em uma programação ou em resposta a um evento externo ao GitHub. Escolher o disparador é uma decisão operacional: uma verificação de pull request deve ser executada antes da integração, enquanto uma implantação pode ser restrita a uma branch confiável após a revisão. Filtros podem limitar quais branches, caminhos ou tipos de atividade iniciam uma execução. Evite um disparador tão abrangente que alterações não relacionadas consumam tempo ou exponham credenciais de implantação sem necessidade.

### Jobs, steps, runners e actions têm funções distintas

Um workflow contém um ou mais jobs. Cada job é executado em um runner, que fornece o ambiente de execução. Um job contém steps que executam comandos ou usam actions reutilizáveis. Um job pode ser executado independentemente de outros jobs ou depender de jobs anteriores quando a ordem importa. Os steps de um mesmo job são executados em sequência e compartilham o workspace desse job, permitindo que um step de checkout disponibilize os arquivos do repositório para comandos de compilação posteriores.

Uma action é uma unidade reutilizável que realiza uma tarefa, como fazer checkout do código ou configurar uma ferramenta. Um comando de shell em um step `run` não é, por si só, uma action. Um runner pode ser hospedado pelo GitHub ou ser autohospedado e mantido pela organização. Escolha um runner com o sistema operacional e as ferramentas de que o job precisa. Runners autohospedados dão à organização controle sobre a máquina, mas também criam responsabilidades de aplicação de patches, isolamento e limpeza. Não exponha um runner interno persistente a código de pull requests não confiáveis sem um projeto de segurança deliberado.

### Os resultados ajudam nas decisões de revisão e lançamento

Um workflow de CI pode executar verificações de formatação, testes e etapas de compilação quando um pull request é aberto ou atualizado. Sua conclusão aparece na execução do workflow do repositório e pode ser exibida como uma verificação de status. A proteção de branch pode exigir verificações selecionadas antes da mesclagem. Isso vincula o processo a um critério concreto de revisão, em vez de depender de um comentário do autor dizendo que os testes passaram localmente.

Um workflow de implantação tem consequências diferentes. Ele pode publicar artefatos ou alterar um ambiente, então seu disparador, permissões, secrets e proteções de ambiente merecem uma revisão cuidadosa. Restrinja as permissões às operações necessárias. Armazene credenciais nos recursos de secrets e variables do GitHub em vez de colocá-las no YAML do workflow. Defina dependências explícitas entre jobs de implantação e verificações bem-sucedidas quando a implantação só deve ocorrer após uma compilação validada.

Os workflows podem usar condições e expressões para decidir se jobs ou steps serão executados. Isso ajuda a evitar implantações a partir de uma branch não confiável, mas a condição precisa refletir o limite de confiança real. Um arquivo de workflow é uma automação executável. Revise as alterações nele com o mesmo cuidado que as alterações no código da aplicação, especialmente quando envolver permissões de gravação ou acesso à produção.

## Como funciona na prática

A equipe quer executar testes unitários em pull requests e fazer uma implantação somente depois que as alterações chegarem à branch de produção. Um workflow simplificado pode tornar a verificação visível:

```yaml
name: Validate
on:
  pull_request:
    branches: [main]
jobs:
  tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
```

O evento `pull_request` é o disparador. O job `tests` é executado em um runner Ubuntu hospedado pelo GitHub. A action de checkout recupera o conteúdo do repositório e, em seguida, o step `run` executa o comando de teste do projeto. O exemplo é intencionalmente limitado à validação. Uma equipe real deve usar versões de actions e rótulos de runner compatíveis com sua política de manutenção.

Um workflow de implantação separado poderia escutar um push para `main`, mas também deveria usar controles de ambiente adequados e permissões de privilégio mínimo. Se a implantação exigir resultados de testes, coloque o job relevante no mesmo workflow e declare que a implantação depende do job de teste. Essa dependência impede que o job de implantação seja iniciado antes de o pré-requisito ser concluído com sucesso. Revise qualquer acesso a secrets e confirme que pull requests originados de forks não conseguem acessar credenciais de implantação.

| Necessidade | Elemento do workflow | Decisão a tomar |
|---|---|---|
| Iniciar a automação | Evento de disparo | Qual atividade deve iniciar esta execução? |
| Agrupar trabalho relacionado | Job | Essas tarefas podem ser executadas independentemente? |
| Escolher o ambiente de execução | Runner | Qual sistema operacional e nível de confiança são adequados? |
| Executar tarefas ordenadas | Steps | Quais comandos ou actions reutilizáveis são necessários? |
| Aplicar a política de revisão | Verificação de status e regras de branch | Quais verificações bem-sucedidas são exigidas antes da mesclagem? |

Ao depurar uma execução com falha, inspecione o evento e o step que falhou antes de alterar o workflow. Uma falha de teste pode indicar que o código está incorreto, enquanto uma falha de configuração pode indicar uma ferramenta ausente ou uma dependência indisponível. Um job ignorado pode estar seguindo exatamente uma condição ou dependência definida. Verifique o resumo da execução, o grafo de jobs e a saída do step; em seguida, reproduza a falha específica em uma branch segura. Evite executar novamente um job de implantação apenas para remover um indicador vermelho antes de entender se ele fez alterações antes de falhar. Para um workflow que processa pull requests e pushes, rastreie qual contexto de evento está presente e se os filtros de branch correspondem. Workflows pequenos e explícitos são mais fáceis de os revisores compreenderem do que um único arquivo grande com muitas condições indiretas. Documente o que uma verificação obrigatória valida para que os revisores saibam o que um resultado verde comprova e o que não comprova.

:::predict Um workflow deve verificar alterações propostas, mas seu único evento configurado é uma execução agendada. O job funciona todas as noites. Por que não há uma execução quando um pull request é aberto?
O agendamento configurado não inscreve o workflow em eventos de pull request. Revise a declaração de eventos e os filtros pertinentes, depois confirme que um pull request elegível inicia o job esperado.
:::

:::warning Armadilhas comuns
- Executar a implantação em todos os pull requests. Restrinja a implantação a um evento e uma branch confiáveis e use proteções de ambiente quando necessário.
- Confundir um workflow com uma action. O workflow coordena jobs; as actions realizam tarefas reutilizáveis dentro dos steps.
- Presumir que os jobs compartilham um sistema de arquivos. Jobs são unidades de execução separadas, a menos que sejam usados artefatos ou outros mecanismos de transferência.
- Deixar um resultado de teste como mera recomendação quando a segurança da mesclagem depende dele. Configure verificações de status obrigatórias nas regras do repositório.
- Conceder permissões amplas de gravação a todos os workflows. Conceda somente as permissões necessárias para cada job.
- Tratar um runner autohospedado como se não exigisse manutenção. Aplique patches, isole os jobs e controle qual código não confiável pode ser executado nele.
:::

:::exam-lens Foco no exame
- Identifique workflows como processos de automação definidos em YAML.
- Relacione disparadores a atividades do repositório, programações ou eventos externos.
- Diferencie jobs, steps, runners e actions reutilizáveis.
- Explique como verificações de CI podem apoiar a revisão de pull requests e as regras de branch.
- Reconheça por que disparadores de implantação, secrets e permissões precisam de controles mais rigorosos.
:::

## Resumo

- O GitHub Actions automatiza tarefas de compilação, teste, implantação e outras tarefas do repositório.
- Um evento de disparo inicia um workflow.
- Jobs são executados em runners e contêm steps ordenados.
- Actions agrupam tarefas reutilizáveis, enquanto os steps `run` executam comandos.
- Verificações de status podem dar suporte às regras de mesclagem, e jobs de implantação exigem limites de confiança bem definidos.
