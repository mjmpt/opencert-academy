---
id: ghf-l-024
exam: github-foundations
objective_ids:
- ghf-5.3
lang: pt-br
title: Reutilize respostas cuidadosas e atribua responsabilidades com clareza
summary: Use respostas salvas para manter uma comunicação consistente e responsáveis atribuídos para deixar clara a responsabilidade em issues
  e pull requests.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/working-with-saved-replies/about-saved-replies
  title: About saved replies (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - reusable response to issues and pull requests
  - maximum of 100 saved replies
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/assigning-issues-and-pull-requests-to-other-github-users
  title: Assigning issues and pull requests (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Assignees clarify who is working
  - up to 10 assignees
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Cenário
A equipe de plataforma de uma organização sem fins lucrativos recebe relatos recorrentes sobre documentação inacessível e links quebrados. Os mantenedores perdem tempo digitando novamente o mesmo pedido de etapas para reproduzir o problema, enquanto várias issues não têm um responsável visível. A equipe quer enviar primeiras respostas consistentes e deixar as responsabilidades claras, mantendo a revisão humana de cada relato.
:::

## O que você precisa saber

### Respostas salvas fornecem texto reutilizável para comentários

Uma resposta salva é um texto reutilizável para responder a uma issue ou pull request. Ela pode ajudar um mantenedor a solicitar sempre os mesmos detalhes úteis, como a página afetada, o navegador, as etapas para reproduzir o problema e o resultado esperado. A resposta está vinculada à conta GitHub de cada pessoa, então quem a criou pode usá-la em diferentes repositórios e organizações. O GitHub permite até 100 respostas salvas por conta.

Respostas salvas são úteis para manter uma comunicação consistente, mas não são respostas automáticas. O mantenedor escolhe uma delas enquanto escreve um comentário. O texto pode ser usado como comentário completo ou editado antes da publicação. Essa distinção é importante porque um modelo não deve afirmar que um relato é inválido, foi aceito ou foi resolvido antes de alguém analisá-lo. Use uma linguagem neutra que convide a pessoa que fez o relato a fornecer informações, sem atribuir culpa.

A resposta salva pode ser editada ao longo do tempo. Dê a ela um título claro, fácil de identificar, e mantenha o corpo atualizado conforme o processo de recebimento de issues da equipe. Evite incluir dados privados, detalhes internos de escalonamento ou promessas de prazo de resposta em um modelo reutilizável amplamente, a menos que esses detalhes sejam adequados a todos os contextos em que a resposta possa ser usada.

### Responsáveis atribuídos deixam a responsabilidade visível

Os responsáveis atribuídos deixam claro quem está trabalhando em uma issue ou pull request. Atribuir um item é um sinal útil de transferência de responsabilidade: espera-se que a pessoa responsável investigue ou coordene o trabalho. Pessoas com acesso de escrita a um repositório podem atribuir itens. Entre as pessoas elegíveis para atribuição estão a pessoa usuária atual, quem comentou, pessoas com permissão de escrita e integrantes da organização com acesso de leitura a esse repositório. O GitHub permite até dez responsáveis atribuídos por issue ou pull request.

Uma pessoa responsável atribuída não é necessariamente a única colaboradora, revisora ou aprovadora. Uma equipe pode precisar de várias pessoas para entregar uma alteração complexa, mas adicionar muitos nomes pode deixar a responsabilidade pouco clara. Atribua uma pessoa responsável principal quando essa for a convenção da equipe, ou adicione um grupo pequeno quando o trabalho realmente tiver responsabilidade compartilhada. Use revisores e processos da equipe para as obrigações de revisão; não presuma que a atribuição, por si só, representa aprovação.

Em projetos, as informações de atribuição também podem aparecer como metadados do projeto. Se um projeto estiver agrupado por responsável atribuído, os itens podem ser movidos entre grupos de responsáveis. Dependendo da configuração do projeto e da integração com o status das issues, alterações na atribuição podem afetar o status do projeto. Esse comportamento reforça a necessidade de manter os campos de responsabilidade significativos e entender as configurações de sincronização do projeto.

| Necessidade | Recurso útil | O que não garante |
|---|---|---|
| Solicitar os mesmos detalhes de diagnóstico | Resposta salva | Que a solicitação seja válida ou completa |
| Mostrar quem está cuidando de um item | Responsável atribuído | Que a pessoa responsável tenha aprovado a alteração |
| Encontrar o trabalho de uma pessoa | Agrupamento do projeto ou filtros de issues | Que todos os itens correspondentes estejam avançando ativamente |
| Compartilhar um processo padrão | Um modelo de resposta mantido com cuidado | Que todas as situações exijam a mesma resposta |

### A comunicação ainda precisa de contexto

Um comentário reutilizável deve estabelecer uma base consistente e deixar espaço para uma observação específica. Por exemplo, um mantenedor pode inserir um pedido do URL afetado e dos detalhes do navegador e, em seguida, acrescentar uma frase indicando qual parte do relato atual não está clara. Isso economiza tempo de digitação, mas preserva uma resposta direta ao caso específico relatado.

O mesmo princípio se aplica à atribuição de responsabilidades. Atribua uma issue depois de verificar se a pessoa ou equipe tem o contexto e a capacidade necessários para agir. Quando o trabalho mudar de mãos, atualize a atribuição prontamente. Uma pessoa desatualizada como responsável faz a fila parecer sob responsabilidade de alguém, mesmo quando ninguém está cuidando dela naquele momento. Se a responsabilidade couber a uma equipe rotativa, documente a convenção da equipe e use as opções de atribuição aceitas pelo repositório.

## Como funciona na prática

O mantenedor cria uma resposta salva nas configurações da conta GitHub. Em Settings, na seção “Code, planning, and automation”, o mantenedor abre Saved replies, informa um título descritivo, escreve a resposta, visualiza uma prévia e a salva. Um título útil poderia ser “Solicitar detalhes para reproduzir o problema”. O corpo pode solicitar o URL, o comportamento esperado, o comportamento observado, o navegador e as etapas para reproduzir o problema. Não deve solicitar senhas, tokens de acesso ou outras credenciais.

Quando uma nova issue chega, o mantenedor a abre e seleciona a resposta salva no editor de comentários. Antes de publicar, o mantenedor lê o relato e edita o modelo. Se a pessoa já tiver incluído o navegador e as etapas, o mantenedor remove essa solicitação e pede apenas as informações que faltam. Isso evita que o modelo pareça uma rejeição automática.

Depois que a issue tiver informações suficientes, o mantenedor escolhe uma pessoa responsável. Abre o controle Assignees da issue, pesquisa a pessoa apropriada e seleciona a conta. Se a equipe tiver acordado que uma pessoa coordena cada item, atribua essa pessoa e mencione quaisquer colaboradores na discussão da issue ou nos campos do projeto. Se o mantenedor não tiver certeza de quem deve assumir a responsabilidade, deve encaminhar o item para a triagem em vez de atribuí-lo aleatoriamente.

Por exemplo, a resposta poderia ser adaptada assim:

```text
Thanks for reporting the broken link. Could you share the page URL and the steps
that lead to the error? Please omit credentials or private account data.
I can reproduce the problem on the page linked in your report, so I have assigned
the issue to the documentation maintainer for investigation.
```

A resposta salva em si deve continuar genérica. As duas frases finais são específicas deste relato e só devem ser adicionadas quando forem verdadeiras. Essa separação mantém o texto reutilizável correto e torna o comentário responsável.

Em um projeto, a pessoa coordenadora pode exibir o campo Assignees em uma tabela ou agrupar um quadro por responsável atribuído para analisar a carga de trabalho. Isso ajuda a dar visibilidade, mas não é um controle de horas. Uma coluna com muitos itens atribuídos a uma pessoa deve motivar uma conversa sobre capacidade, prioridades e trabalho parado. Não deve ser interpretada como uma medida precisa de esforço ou produtividade.

A equipe revisa periodicamente as respostas salvas e as práticas de atribuição. Remova instruções obsoletas, atualize links que mudaram e confirme que o texto ainda reflete o processo atual para relatar problemas. Durante a triagem, verifique se as issues ativas têm uma pessoa responsável e se as issues resolvidas já não aparecem como responsabilidade ativa. Esses pequenos hábitos mantêm os atalhos úteis, em vez de criarem registros enganosos.

### Diagnóstico trabalhado: usar uma resposta reutilizável para solicitar evidências

Uma resposta salva é selecionada e publicada por um mantenedor; ela não decide automaticamente sobre um relato. Para relatos recorrentes de acessibilidade e links quebrados, solicite em linguagem neutra a página afetada, o navegador, as etapas de reprodução e o resultado esperado. Depois acrescente uma frase específica ao relato para que a pessoa saiba qual detalhe está faltando. Não classifique o relato como inválido antes de lê-lo nem prometa um prazo de resposta que talvez não se aplique a todos os repositórios.

A atribuição é uma transferência de responsabilidade separada. Escolha uma pessoa responsável principal com contexto e disponibilidade para investigar e use revisores ou processos da equipe para as obrigações de aprovação. Uma pessoa atribuída não aprova automaticamente uma alteração. Se o projeto agrupar itens por responsável, mantenha a atribuição atualizada quando o trabalho mudar para que a visualização continue útil.

:::predict Evidência: um relato diz apenas “a documentação está quebrada”, e o mantenedor tem uma resposta salva que solicita a página, o navegador, as etapas e o resultado esperado. A issue também não tem responsável. Qual é a resposta e a transferência apropriadas?
Use a resposta salva como rascunho, adapte-a ao relato e solicite os detalhes de reprodução ausentes sem declarar que o relato é inválido. Atribua uma pessoa responsável principal adequada para coordenar o acompanhamento. Mantenha as obrigações de revisão e aprovação separadas da atribuição.
:::

```oca-lab
{
  "id": "ghf-024-saved-reply-and-owner",
  "type": "branch",
  "title": "Usar uma resposta salva e atribuir um acompanhamento claro",
  "prompt": "Issue sintética: uma pessoa relata “a documentação está quebrada” sem indicar página, navegador, etapas de reprodução ou resultado esperado. A issue não tem responsável. O mantenedor tem uma resposta salva neutra que solicita esses detalhes. Escolha a resposta e depois a etapa de atribuição.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Como o mantenedor deve usar a resposta salva?",
      "choices": [
        {
          "label": "Publique-a sem alterações e marque o relato como inválido antes de ler mais.",
          "verdict": "avoid",
          "outcome": "Uma resposta salva é um texto reutilizável, não uma decisão automática sobre a validade do relato.",
          "explain": "Adapte o comentário ao relato específico."
        },
        {
          "label": "Use-a como rascunho, adapte-a e solicite as evidências ausentes de forma neutra.",
          "verdict": "best",
          "outcome": "Isso mantém a consistência e responde ao caso real da pessoa que relatou.",
          "explain": "Um mantenedor escolhe e pode editar uma resposta salva.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O que deve acontecer com a responsabilidade?",
      "choices": [
        {
          "label": "Atribua todas as pessoas que poderiam contribuir e trate a atribuição como aprovação.",
          "verdict": "avoid",
          "outcome": "Muitas pessoas atribuídas podem ocultar a responsabilidade, e a atribuição não equivale a aprovação.",
          "explain": "Use revisores e o processo da equipe para as obrigações de revisão."
        },
        {
          "label": "Atribua uma pessoa principal adequada para coordenar a investigação e mantenha as obrigações de aprovação separadas.",
          "verdict": "best",
          "outcome": "Uma atribuição torna a responsabilidade visível sem alegar autoridade para aprovar.",
          "explain": "Escolha alguém com contexto e disponibilidade."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Publicar uma resposta salva sem ler o relato.** Edite o texto para solicitar apenas as informações que faltam e abordar a issue específica.
- **Tratar uma resposta salva como uma decisão automática.** Uma pessoa a seleciona e publica, então ela não deve sugerir uma decisão que ainda não foi tomada.
- **Solicitar credenciais às pessoas que fazem relatos.** Peça detalhes que permitam reproduzir o problema e mantenha segredos e informações privadas da conta fora dos comentários.
- **Atribuir alguém como substituto da aprovação.** Responsáveis atribuídos indicam quem é responsável pelo trabalho; revisão e aprovação seguem processos próprios.
- **Adicionar todos os possíveis colaboradores como responsáveis atribuídos.** Mantenha a responsabilidade clara e siga as convenções da equipe para trabalhos compartilhados.
- **Manter uma pessoa inativa como responsável por uma issue.** Atualize a atribuição quando a responsabilidade mudar, para que as visualizações do projeto continuem úteis.
:::

:::exam-lens Foco no exame
- Explique como as respostas salvas reduzem a digitação repetitiva e continuam sendo comentários editáveis.
- Reconheça que as respostas salvas pertencem à conta da pessoa usuária e podem ser reutilizadas em diferentes repositórios.
- Identifique a atribuição como uma forma de esclarecer quem está trabalhando em uma issue ou pull request.
- Diferencie responsabilidade de aprovação de revisão e de garantia de progresso.
:::

## Resumo

- Respostas salvas fornecem texto reutilizável para comentários em issues e pull requests.
- Revise e adapte o texto antes de publicá-lo em resposta a um relato específico.
- Responsáveis atribuídos deixam a responsabilidade visível e podem ser alterados quando o trabalho muda de mãos.
- A atribuição não substitui revisão, aprovação ou gestão da capacidade.
- Mantenha os modelos e os registros de responsabilidade atualizados para apoiar uma colaboração clara.
