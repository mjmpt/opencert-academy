---
id: ghactions-l-013
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-1
lang: pt-br
title: Leia os gatilhos e o histórico de execuções como um único registro
summary: Reconstrua por que um fluxo de trabalho foi executado, relacionando a configuração do evento aos detalhes da execução e ao histórico
  do repositório.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_dispatch
  - Last commit on the GITHUB_REF branch or tag
- url: https://docs.github.com/en/actions/how-tos/troubleshoot-workflows
  title: Troubleshooting workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - 'review your workflow''s on: field'
  - skipped if the commit message contains a skip annotation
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
Após uma manhã agitada, um engenheiro de lançamento vê duas execuções de implantação, mas apenas uma corresponde à ramificação de lançamento aprovada. Um desenvolvedor também relata que uma verificação de solicitação de pull não apareceu após um commit que alterou somente a documentação. A equipe precisa determinar qual configuração e evento produziram cada execução antes de alterar o fluxo de trabalho.
:::

## O que você precisa saber

### Comece pela declaração do evento

A chave `on` de um fluxo de trabalho lista os eventos que podem iniciá-lo. O nome do evento, por si só, não define toda a regra. Um fluxo de trabalho também pode restringir ramificações, tags, caminhos ou tipos de atividade. Leia o bloco completo do evento e compare os filtros com o evento do repositório. Um filtro `push` pode restringir as execuções a ramificações selecionadas. Um filtro `pull_request` pode limitar a ramificação base ou os caminhos. Se uma alteração não corresponder ao filtro configurado, talvez não haja nenhuma execução para inspecionar.

Por exemplo, `push` e `pull_request` descrevem eventos diferentes do repositório. Um push é uma atualização de ref. Um evento de solicitação de pull reflete atividade em uma alteração proposta, como sua abertura ou sincronização. Um único commit pode estar associado tanto a um push quanto a uma atualização de solicitação de pull; portanto, duas execuções podem ser esperadas quando ambos os eventos estão configurados. Para determinar por que uma execução começou, use o rótulo do evento e a ref da execução junto com os filtros de evento do fluxo de trabalho. Não deduza o gatilho apenas pelo nome do job ou pelo nome da ramificação.

### Leia o registro da execução com atenção

A página de execução do Actions fornece o nome do fluxo de trabalho, o evento, a ramificação ou tag, o commit, o status e os horários. Abra primeiro o resumo da execução e, em seguida, inspecione os logs do job e das etapas. Esses campos respondem a perguntas diferentes. O evento identifica o tipo de gatilho; a ref indica o contexto da ramificação ou tag; o commit identifica a revisão avaliada. Uma execução iniciada manualmente tem uma ramificação ou tag selecionada. O GitHub documenta o SHA da execução manual como o último commit nessa ref selecionada. A pessoa que clicou no botão e o commit da execução são contextos úteis, mas nenhum deles comprova que uma etapa de implantação foi concluída.

Use o número da tentativa da execução ao comparar novas tentativas. Uma nova execução cria outra tentativa associada a uma execução, e seus logs podem diferir dos da tentativa original se as condições externas tiverem mudado. Preserve a saída da etapa com falha antes de iniciar outra tentativa. Em geral, o evento e o commit continuam sendo os fatos iniciais relevantes para o diagnóstico, enquanto a tentativa indica qual execução gerou o log atual. Registre também o caminho e a revisão do arquivo do fluxo de trabalho, especialmente quando ele tiver sido editado durante o incidente.

### Há várias causas possíveis para a ausência de execuções

A ausência de uma execução não significa automaticamente uma falha do executor. Primeiro, verifique se o arquivo do fluxo de trabalho existe na ramificação padrão quando o evento exigir isso. Em seguida, compare o evento e os filtros. O GitHub também documenta que uma anotação de exclusão no texto do commit pode fazer com que um fluxo de trabalho que, de outra forma, seria executado em `push` ou `pull_request` seja ignorado. Solicitações de pull com conflitos de mesclagem não são executadas em `pull_request`. Um fluxo de trabalho também pode ter sido desativado. Essas são explicações de fluxo de controle, distintas de uma execução que começou e falhou em um job.

Os eventos agendados podem sofrer atrasos em períodos de alta carga. Um fluxo de trabalho agendado não garante um horário de início preciso. Se a tarefa for sensível ao tempo, use o histórico de execuções para distinguir um início atrasado de uma entrada de agendamento ausente ou de um job com falha. Evite iniciar manualmente uma implantação de produção apenas para testar um agendamento, a menos que o caminho manual do fluxo de trabalho tenha proteções equivalentes e a alteração esteja autorizada.

### Trate o contexto do evento como evidência, não como intenção

Um arquivo de fluxo de trabalho declara o que deve corresponder, enquanto uma execução mostra o que o GitHub avaliou. O commit pode alterar o próprio fluxo de trabalho; portanto, inspecione a versão associada à execução, em vez de presumir que ela seja idêntica à cópia na ramificação padrão. Compare o payload do evento, os filtros, a ref selecionada, o commit e os logs. Se um fluxo de trabalho usar expressões ou condições, inspecione-as também: o evento pode iniciar o fluxo de trabalho enquanto uma condição no nível do job impede a execução de um job específico.

Um job ignorado é diferente de um fluxo de trabalho ignorado. Se houver uma execução, mas um job indicar que foi ignorado, verifique sua condição `if` e suas dependências. Se não houver execução, inspecione a disponibilidade do gatilho, os filtros de ramificação e caminho, as anotações de exclusão, os conflitos e a ativação do fluxo de trabalho. Essa distinção delimita a investigação sem alterar a configuração antes da hora.

## Como funciona na prática

Uma equipe de repositório espera validação em solicitações de pull destinadas a `main` e publicação em pushes para tags de versão. O fluxo de trabalho começa assim:

```yaml
name: Validate and publish
on:
  pull_request:
    branches: [main]
  push:
    tags: ['v*']
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/validate.sh
```

Uma execução mostra o evento `push`, a ref `refs/tags/v2.4.0` e o commit `4e6a...`. Essas evidências correspondem ao filtro de tag. Um push para `main` não satisfaria o filtro de push configurado, embora uma solicitação de pull destinada a `main` possa iniciar o fluxo de trabalho. O revisor deve inspecionar o arquivo exato do fluxo de trabalho no commit registrado, confirmar que a tag aponta para o commit de lançamento pretendido e ler o resultado do job antes de descrever o resultado da implantação.

Para investigar a ausência de uma execução de solicitação de pull, siga esta sequência:

1. Confirme se a solicitação de pull tem como destino `main` e não tem conflitos de mesclagem.
2. Abra o arquivo do fluxo de trabalho na ramificação padrão e confirme se o evento `pull_request` está declarado.
3. Compare os filtros de ramificação e caminho com a ramificação base e os caminhos alterados da solicitação de pull.
4. Verifique se o texto do commit contém uma anotação de exclusão e confirme se o fluxo de trabalho está ativado.
5. Se houver uma execução, inspecione as condições dos jobs e os resultados das dependências, em vez de tratar um job ignorado como ausência de gatilho.

Anote as conclusões antes de alterar os filtros. Se a causa tiver sido uma anotação de exclusão intencional, não será necessário editar o fluxo de trabalho. Se o filtro de ramificação excluir um destino pretendido, proponha a menor alteração possível ao filtro e revise a cobertura de eventos resultante.

## Tabela comparativa

| Evidência | O que informa | O que não comprova |
|---|---|---|
| Declaração e filtros `on` | Quais formatos de evento podem corresponder | Que um evento realmente ocorreu |
| Evento e ref da execução | Que tipo de evento e ref o GitHub associou a uma execução | Que todos os jobs começaram ou foram concluídos com sucesso |
| SHA do commit | Qual revisão do repositório foi avaliada pela execução | Que o arquivo do fluxo de trabalho na ramificação padrão era idêntico |
| Logs do job e das etapas | Onde um job executado parou ou falhou | Por que nenhuma execução foi criada |
| Número da tentativa | Qual execução produziu os logs de tentativa exibidos | Que é seguro iniciar outra tentativa em produção |

:::predict Evidência: um registro de execução mostra o evento `push`, a referência `refs/tags/v2.4.0` e o commit `4e6a...`; o filtro de `push` do workflow é `tags: ['v*']`, enquanto `pull_request` tem como alvo `main`. Qual declaração corresponde à execução e o que deve ser verificado antes de afirmar que a publicação teve sucesso?
Resposta: o push da tag corresponde ao filtro `push`. Inspecione os resultados do job e das etapas da execução e a revisão do workflow naquele commit antes de afirmar que a publicação foi concluída.
:::

```oca-lab
{
  "id": "ghactions-l-013-trigger-evidence",
  "type": "branch",
  "title": "Explique uma execução e investigue uma verificação ausente",
  "prompt": "Use evidências sintéticas do evento e da execução para distinguir um gatilho correspondente de uma execução de workflow ausente.",
  "trademark": "Exercício de aprendizado ilustrativo do GitHub Actions com evidências sintéticas da equipe.",
  "start": "tag-run",
  "nodes": {
    "tag-run": {
      "prompt": "O registro da execução informa evento `push`, referência `refs/tags/v2.4.0` e commit `4e6a...`. O workflow declara `push.tags: ['v*']` e `pull_request.branches: [main]`. Como a execução deve ser classificada?",
      "choices": [
        {
          "label": "Atribuir a execução ao filtro de branch `pull_request` porque a release veio de uma alteração.",
          "verdict": "avoid",
          "outcome": "A explicação contradiz o evento registrado na execução.",
          "explain": "Use o rótulo do evento e a referência no registro da execução, em vez de inferir um gatilho a partir do histórico do repositório."
        },
        {
          "label": "Associe a referência da tag ao filtro de tag `push` e depois inspecione os jobs e as etapas para verificar o resultado.",
          "verdict": "best",
          "outcome": "O gatilho é explicado pelo padrão de tag configurado sem presumir que a implantação teve sucesso.",
          "explain": "O evento e a referência identificam o gatilho correspondente; os resultados de jobs e etapas estabelecem o resultado da execução.",
          "next": "missing-check"
        }
      ]
    },
    "missing-check": {
      "prompt": "Um pull request de documentação direcionado a `main` não tem registro de execução. A equipe ainda não verificou os caminhos alterados nem a mensagem do commit. Qual é a próxima etapa de diagnóstico?",
      "choices": [
        {
          "label": "Reexecutar a tentativa de implantação mais recente e tratá-la como teste do gatilho ausente do pull request.",
          "verdict": "avoid",
          "outcome": "Uma tentativa de implantação existente não explica por que um evento diferente não gerou execução.",
          "explain": "Investigue a ausência do gatilho com base na disponibilidade do workflow, nos filtros de evento e nas evidências do repositório."
        },
        {
          "label": "Compare a versão do workflow no branch padrão e seus filtros de evento com o pull request; depois verifique caminhos e anotações de skip.",
          "verdict": "best",
          "outcome": "A equipe verifica causas documentadas de uma execução ausente antes de alterar a configuração.",
          "explain": "Filtros e anotações de skip no commit podem impedir uma execução; um log do runner não explica uma execução que nunca foi criada."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Presumir que um push para uma ramificação aciona todos os fluxos de trabalho. Verifique os filtros de evento e diferencie um push para uma ramificação de um push para uma tag.
- Tratar a ausência de uma execução como indisponibilidade do executor. Primeiro, verifique as anotações de exclusão, os conflitos de mesclagem, os filtros, o estado de ativação e os requisitos da ramificação padrão.
- Consultar somente a versão atual do fluxo de trabalho. Compare o arquivo no commit da execução, pois o próprio fluxo de trabalho pode ter sido alterado.
- Tratar a condição `if` de um job ignorado como uma falha do gatilho. Pode haver uma execução mesmo quando um job é ignorado intencionalmente.
- Iniciar outra tentativa antes de salvar as evidências da falha original. Preserve os logs da primeira tentativa e identifique qualquer estado externo que possa fazer uma nova tentativa se comportar de modo diferente.
:::

:::exam-lens Foco do exame
- Inferir quais eventos configurados podem produzir determinada execução.
- Relacionar o evento, a ref e o commit de uma execução à configuração do fluxo de trabalho.
- Diagnosticar por que um push ou uma solicitação de pull não criou uma execução.
- Diferenciar a ausência de uma execução de fluxo de trabalho de um job ignorado ou de uma etapa com falha.
:::

## Resumo

- Leia o bloco completo de `on`, incluindo filtros e tipos de atividade.
- Use em conjunto o evento, a ref, o commit e a revisão do fluxo de trabalho para explicar uma execução.
- Inspecione as condições dos jobs quando houver uma execução, mas um job não tiver sido executado.
- Quando não houver uma execução, verifique as anotações de exclusão, os conflitos, as regras da ramificação padrão e o estado de ativação.
- Preserve os logs das tentativas antes de repetir ações operacionais.
