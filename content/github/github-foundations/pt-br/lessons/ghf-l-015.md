---
id: ghf-l-015
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.3
lang: pt-br
title: Configure notificações para gerenciar o trabalho de colaboração
summary: Entenda por que o GitHub envia notificações e ajuste a entrega e o gerenciamento da caixa de entrada para manter o trabalho importante
  visível.
origin: ai-draft
sources:
- url: https://docs.github.com/en/account-and-profile/managing-subscriptions-and-notifications-on-github/setting-up-notifications/about-notifications
  title: About notifications (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Notifications provide updates about the activity on GitHub that you've subscribed to
  - You can use the notifications inbox to customize, triage, and manage your updates
- url: https://docs.github.com/en/subscriptions-and-notifications/get-started/configuring-notifications
  title: Configuring notifications (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Choose the type of activity on GitHub that you want to receive notifications for
  - The notifications inbox in the GitHub web interface
  - Mark completed notifications as Done and remove them from your inbox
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
Um engenheiro de plataforma recebe a tarefa de revisar várias solicitações de pull e também acompanha um repositório usado por outra equipe. Todas as manhãs, o engenheiro encontra uma caixa de entrada cheia de solicitações de revisão, menções em issues, avisos de lançamento e conversas que já foram resolvidas. Algumas atualizações chegam por e-mail, outras pela caixa de entrada do GitHub e algumas passam despercebidas no celular. O engenheiro precisa entender quais atividades criam uma assinatura e configurar um fluxo de entrega que seja fácil de gerenciar.
:::

## O que você precisa saber

### As notificações seguem assinaturas e atividades

As notificações do GitHub fornecem atualizações sobre atividades às quais uma conta está inscrita. Uma notificação não é simplesmente uma cópia de todos os eventos em todos os repositórios. Uma pessoa pode receber uma atualização porque está participando de uma conversa ou está inscrita nela, acompanha um repositório, foi atribuída a uma issue ou solicitação de pull, ou foi mencionada. O rótulo do motivo ajuda a explicar por que um item aparece. Motivos diferentes podem se aplicar, e o GitHub seleciona o motivo exibido de acordo com suas regras.

Uma assinatura controla o interesse em um escopo de atividade. Um usuário pode se inscrever em uma conversa, acompanhar um repositório ou receber atualizações por participação direta e atribuição. Acompanhar um repositório pode gerar atualizações mais abrangentes do que acompanhar uma única issue ou solicitação de pull. Se uma conversa não precisar mais de atenção, o usuário poderá cancelar a inscrição nessa conversa. Deixar de acompanhar um repositório altera a assinatura mais ampla. O usuário deve escolher o escopo mais restrito que atenda ao trabalho e verificar as configurações de notificações quando o volume inesperado persistir.

Uma notificação é um sinal para o gerenciamento do fluxo de trabalho, não uma prova de que alguém concluiu uma tarefa. Uma solicitação de revisão exige que o revisor inspecione a solicitação de pull. Uma menção pode fazer uma pergunta ou apenas fornecer contexto. Uma notificação de lançamento pode ser informativa. Abra a conversa de origem e confira seu estado antes de agir.

### A entrega pode usar a caixa de entrada da Web, o celular e o e-mail

O GitHub oferece uma caixa de entrada de notificações na interface da Web e uma caixa de entrada no GitHub Mobile. A caixa de entrada do celular é sincronizada com a da Web. As notificações também podem ser entregues a um cliente de e-mail por meio de um endereço verificado. As opções de entrega são configuradas nas configurações de notificações. Para usar as caixas de entrada do GitHub e do celular, as configurações relevantes de notificações no GitHub e por e-mail precisam estar ativadas conforme descrito na documentação do GitHub. Usuários que dependem do e-mail devem verificar o endereço de destino e entender como a sincronização de e-mail está configurada.

A caixa de entrada foi projetada para triagem. Os usuários podem marcar uma notificação concluída como Done, salvar uma para depois, cancelar a inscrição em uma conversa ou criar filtros personalizados. Os itens salvos continuam disponíveis para análise posterior. A caixa de entrada também permite que o usuário inspecione a issue ou solicitação de pull que gerou uma atualização e veja por que a recebeu. Essas ações ajudam a separar o trabalho ativo das informações já tratadas.

O e-mail é útil para fluxos de trabalho centrados em um cliente de e-mail e para arquivos pessoais duradouros, sujeitos ao período de retenção desse cliente. Ele também pode criar um segundo lugar para gerenciar atualizações. Se a pessoa ler um e-mail, mas deixar a notificação correspondente do GitHub como não lida, as duas filas poderão divergir, a menos que a opção de sincronização documentada esteja ativada e o cliente de e-mail atenda aos requisitos. Escolha um local principal para a triagem e deixe o processo explícito para a equipe.

### Configure os sinais, não apenas o volume

Um usuário pode selecionar os tipos de atividade que deseja receber e onde recebê-los. Por exemplo, um engenheiro pode precisar receber solicitações de revisão e menções rapidamente, mas preferir menos e-mails sobre atividades rotineiras do repositório. As preferências de notificações podem ser configuradas no nível da conta, e as opções de assinatura podem ser ajustadas para repositórios ou conversas específicos. Os controles exatos dependem da atividade e da interface atual do GitHub, portanto, use as páginas de configurações de notificações em vez de presumir que todas as categorias têm as mesmas opções.

Os filtros organizam a caixa de entrada, mas não alteram a issue, a solicitação de pull ou a assinatura subjacente. Um filtro personalizado pode criar uma visualização para solicitações de revisão ou para um repositório específico. Agrupar por repositório ou data pode reduzir a alternância de contexto. Marcar algo como Done remove o item da visualização ativa da caixa de entrada, mas não fecha uma issue nem mescla uma solicitação de pull. Salvar significa manter a notificação acessível, não atribuí-la a outra pessoa nem alterar o item de trabalho de origem.

| Ação | Efeito na caixa de entrada ou assinatura | Efeito no trabalho de origem |
|---|---|---|
| Marcar notificação como Done | Remove o item concluído da caixa de entrada ativa | Não fecha a issue nem mescla a solicitação de pull |
| Salvar notificação | Mantém o item sinalizado para análise posterior | Não atribui nem altera o item de trabalho |
| Cancelar a inscrição em uma conversa | Interrompe futuras atualizações dessa conversa | Não fecha a conversa |
| Deixar de acompanhar um repositório | Reduz as atualizações abrangentes do repositório | Não altera a visibilidade nem o acesso ao repositório |
| Criar um filtro da caixa de entrada | Organiza quais notificações são exibidas juntas | Não altera o escopo da assinatura |

## Como funciona na prática

Primeiro, o engenheiro abre a caixa de entrada de notificações e consulta o rótulo de motivo de cada item. Uma solicitação de revisão exige ação, uma menção pode precisar de resposta e uma atualização de um repositório acompanhado pode ser informativa. O engenheiro abre cada item que exige trabalho, revisa o estado de origem e conclui a ação solicitada. Depois que a revisão é enviada, o engenheiro marca a notificação como Done. Se uma atualização de lançamento exigir acompanhamento posterior, ele a salva em vez de deixá-la misturada às tarefas imediatas.

Em seguida, o engenheiro verifica as configurações de notificações da conta. Ele ativa a entrega para as caixas de entrada do GitHub e do celular conforme necessário e verifica o endereço de e-mail antes de depender da entrega por e-mail. Ajusta os tipos de atividade selecionados para que solicitações de revisão atribuídas e menções diretas recebam atenção, enquanto as atualizações abrangentes do repositório usem o canal desejado. Ele evita desativar todas as notificações para resolver uma sobrecarga temporária, pois isso pode ocultar trabalhos prioritários junto com as atualizações de baixo valor.

Para o repositório acompanhado apenas por causa de lançamentos ocasionais, o engenheiro avalia se ainda é útil acompanhar o repositório inteiro. Se as atualizações de lançamento forem o único sinal necessário, ele poderá alterar a assinatura ou usar os controles de notificação disponíveis para restringir o que recebe. No repositório ativo da equipe, mantém a assinatura mais abrangente se sua função exigir que esteja informado. Ele cria um filtro da caixa de entrada para notificações que exigem revisão e outro para itens salvos. Os filtros tornam a triagem repetível, mas não substituem a verificação de responsáveis e prazos no projeto da equipe.

Uma rotina prática é analisar primeiro as solicitações diretas, agir na issue ou solicitação de pull de origem e, depois, marcar a notificação como Done. Salve os itens que exigem atenção posterior e registre o acompanhamento no sistema de tarefas da equipe se outra pessoa precisar agir. Revise periodicamente os repositórios acompanhados e as assinaturas. Remova assinaturas obsoletas em vez de deixá-las gerar ruído indefinidamente. Para fluxos de trabalho por e-mail, confirme o comportamento da sincronização nas configurações atuais do GitHub e verifique se há suporte no cliente de e-mail.

### Mantenha a responsabilidade pelo fluxo de trabalho no registro de origem

As notificações informam a uma pessoa que ocorreu uma atividade relevante. Por si só, elas não são um sistema duradouro para atribuir tarefas à equipe. Se uma issue precisar de um responsável ou prazo, atualize a issue ou o projeto. Se uma solicitação de pull precisar de revisão, use o fluxo de revisão do repositório. Uma notificação pode ser marcada como Done depois que a pessoa tratar o sinal, mesmo que o trabalho subjacente continue. Essa diferença evita confundir a limpeza da caixa de entrada com a conclusão do projeto.

:::predict Um revisor quer receber menos emails rotineiros do repositório, mas ainda precisa ver pedidos diretos de revisão. O que deve examinar antes de silenciar uma conversa movimentada?
Confira por que a notificação chegou, as configurações de acompanhamento do repositório e as preferências de entrega de pedidos de revisão. Teste as configurações ajustadas com um pedido real e confirme que ele chega à caixa de entrada pretendida.
:::

:::warning Armadilhas comuns
- **Tratar cada notificação como uma nova tarefa.** Leia o motivo e confira o estado de origem antes de agir.
- **Acompanhar todos os repositórios por padrão.** Escolha o escopo da assinatura com base no trabalho que exige atenção.
- **Entender que marcar como Done fecha a issue.** Done se aplica à notificação da caixa de entrada, não à conversa de origem.
- **Salvar um item sem um plano de acompanhamento.** Registre responsáveis ou prazos no rastreador de trabalho apropriado da equipe.
- **Depender do e-mail sem verificar o endereço confirmado e o comportamento da sincronização.** Confirme a entrega nas configurações atuais de notificações.
- **Criar filtros para alterar assinaturas.** Os filtros organizam a caixa de entrada; as configurações de assinatura controlam quais atualizações são recebidas.
:::

:::exam-lens Foco no exame
- Explique que as notificações correspondem a atividades inscritas ou diretamente relevantes.
- Identifique as opções de entrega pela Web, pelo celular e por e-mail.
- Diferencie as ações de triagem da caixa de entrada das alterações na issue ou solicitação de pull subjacente.
- Escolha controles de assinatura e filtros que reduzam o ruído sem ocultar o trabalho necessário.
:::

## Resumo

- As notificações sinalizam atividades relevantes do GitHub com base em assinaturas e participação.
- A caixa de entrada oferece triagem, itens salvos, status Done e filtros personalizados.
- A entrega pode incluir a caixa de entrada da Web, o GitHub Mobile e um endereço de e-mail verificado.
- As ações na caixa de entrada não fecham, atribuem nem mesclam o trabalho de origem.
- Revise regularmente o escopo das assinaturas e mantenha as responsabilidades da equipe nos registros do projeto.
