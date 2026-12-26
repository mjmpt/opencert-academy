---
id: ghf-l-013
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.1
lang: pt-br
title: Encaminhe o trabalho da equipe por meio de issues, pull requests e discussões
summary: Escolha o espaço de colaboração do GitHub adequado a uma tarefa rastreada, uma mudança proposta ou uma conversa aberta da comunidade.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/about-issues
  title: About issues (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Issues can track bug reports, new features and ideas
  - create issues in your repository to plan, discuss, and track work
- url: https://docs.github.com/en/discussions/collaborating-with-your-community-using-discussions/about-discussions
  title: About discussions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use discussions to ask and answer questions, share information, make announcements
  - an administrator must enable GitHub Discussions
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
Uma pequena empresa de software mantém uma ferramenta de linha de comando pública e um serviço interno de implantação. O suporte informa que uma opção de configuração é ignorada após uma atualização. Ao mesmo tempo, um colaborador propõe uma correção de código, enquanto usuários querem discutir se a opção deve ser renomeada. Os mantenedores precisam de uma forma de rastrear o defeito, revisar a mudança em si e promover uma conversa mais ampla sobre o produto sem misturar esses registros.
:::

## O que você precisa saber

### Issues registram trabalho acionável

Uma issue do GitHub é um registro no repositório para um trabalho que precisa de atenção. As equipes usam issues para bugs, solicitações de recursos, tarefas e ideias. Uma issue fornece à equipe uma URL estável, um título, uma descrição, comentários, rótulos, responsáveis e um estado, como aberta ou fechada. A issue é útil mesmo antes de alguém editar o código. Ela pode registrar como reproduzir uma falha, o comportamento esperado, o impacto e evidências, como um trecho de log.

Uma issue não altera, por si só, os arquivos do repositório. A discussão nela pode ajudar as pessoas a concordar sobre o escopo, identificar uma pessoa responsável e manter o status visível. Os rótulos podem categorizar o trabalho, mas um rótulo não cria, por si só, um fluxo de trabalho obrigatório. Uma equipe também pode usar projetos para planejar e acompanhar trabalhos que abrangem várias issues. É possível criar uma issue pela interface do repositório e por outras rotas compatíveis. As configurações do repositório determinam se Issues está habilitado.

Para o relato da opção ignorada, a pessoa do suporte deve abrir uma issue que identifique a versão afetada e forneça uma reprodução mínima. Quem relata deve evitar incluir credenciais, dados de clientes ou logs confidenciais de produção. Os mantenedores podem fazer perguntas para esclarecer nos comentários e usar um rótulo como `bug` se essa for a convenção do repositório. A issue é o item de trabalho duradouro. Ela não substitui uma proposta de código revisada.

### Pull requests propõem e revisam mudanças

Um pull request (PR) propõe mudanças em uma branch do repositório e oferece aos colaboradores um espaço para discutir essas mudanças antes da mesclagem. O PR apresenta um diff, o histórico de commits, a conversa de revisão e verificações de status, quando configuradas no repositório. Uma pessoa revisora pode comentar em uma linha específica, solicitar mudanças, aprovar ou deixar comentários gerais. O status de mesclagem do PR depende das regras do repositório e das permissões das pessoas envolvidas.

Um PR está associado a uma branch de origem e a uma branch de destino. Ele pode ser aberto como rascunho quando o autor quer receber comentários antecipados antes de solicitar uma revisão final. O PR não significa que a mudança proposta já faça parte da branch de destino. Uma operação de mesclagem integra as mudanças de acordo com as opções e regras de mesclagem do repositório. Testes ou verificações de status podem fornecer evidências, mas não provam que uma mudança está correta em todos os ambientes.

No exemplo da opção, um colaborador pode criar uma branch, alterar o analisador, adicionar um teste específico e abrir um PR direcionado à branch padrão. A descrição do PR deve indicar a issue que ele resolve, explicar a mudança de comportamento e descrever a validação. Em seguida, as pessoas revisoras inspecionam tanto a implementação quanto seu efeito nos usuários existentes. Mantenha no PR as discussões de design e os comentários sobre linhas específicas da implementação quando isso ajudar a avaliar esse diff.

### Discussions permitem conversas abertas

O GitHub Discussions oferece um espaço para conversas sobre a direção e o futuro de um projeto. É adequado para perguntas, anúncios, enquetes e decisões que ainda não têm uma tarefa de implementação definida. Ao contrário de uma issue, uma discussão não é, por natureza, um item de trabalho rastreado. Um mantenedor pode transformar o resultado em uma issue quando o grupo concordar que alguém deve entregar uma mudança concreta. Administradores do repositório ou da organização precisam habilitar Discussions antes que as pessoas possam usá-lo naquele espaço.

Para a proposta de renomear a opção, os usuários talvez precisem comparar os custos de migração, as opções de nomenclatura e as integrações dependentes. Uma discussão permite que vários usuários contribuam sem exigir que a publicação inicial se torne um ticket de bug ou de recurso. Se os mantenedores decidirem fazer a renomeação, poderão criar ou vincular uma issue que registre os critérios de aceitação e, em seguida, usar um PR para o código e a documentação propriamente ditos. Isso preserva uma sequência clara da ideia ao trabalho rastreado e à implementação revisada.

### Escolha o registro de acordo com a etapa do trabalho

Os três recursos podem fazer referência uns aos outros, mas têm finalidades diferentes. Uma issue responde qual trabalho precisa ser rastreado. Um PR responde qual mudança no repositório está sendo proposta e como ela será revisada. Uma discussão responde o que as pessoas pensam ou precisam explorar. Um fluxo de trabalho maduro pode conter os três para uma iniciativa. As descrições devem conectá-los para que uma pessoa possa passar do contexto do usuário à implementação sem precisar adivinhar.

| Necessidade | Melhor ponto de partida | O que o registro deve conter |
|---|---|---|
| Defeito reproduzível ou tarefa atribuída | Issue | Impacto, reprodução, resultado esperado, responsável ou rótulos, se forem úteis |
| Mudança concreta em uma branch para revisão | Pull request | Escopo, diff, trabalho relacionado, validação e conversa de revisão |
| Pergunta, anúncio ou escolha ampla de direção | Discussion | Contexto, alternativas, contribuições da comunidade e resumo da decisão |

## Como funciona na prática

A pessoa do suporte cria uma issue no repositório da ferramenta de linha de comando. O título identifica a regressão observada, e o corpo informa a versão, o sistema operacional, a configuração mínima, o resultado esperado e o resultado real. Um mantenedor confirma o relato e vincula tickets relacionados caso exista uma duplicata. A equipe atribui uma pessoa responsável somente quando alguém aceita essa responsabilidade. A issue permanece aberta enquanto o defeito está sendo investigado.

Em seguida, um colaborador prepara uma branch e envia um PR. A descrição do PR explica a mudança no analisador e o teste adicionado. Ela faz referência à issue usando uma palavra-chave de fechamento compatível, como `Fixes #42`, em que `42` é o número da issue no mesmo repositório. A pessoa revisora verifica se a referência aponta para a tarefa pretendida, examina o diff e confirma que os resultados das verificações se aplicam à branch proposta. Quando o PR é mesclado à branch padrão do repositório, o GitHub pode fechar a issue vinculada por meio da referência de fechamento. Se o PR for fechado sem ser mesclado, a issue pode continuar aberta porque a correção solicitada não foi integrada.

Enquanto isso, a renomeação da opção é apresentada em uma discussão. Os usuários descrevem scripts que dependem do nome existente. Um mantenedor resume as vantagens e desvantagens e, após uma decisão, abre uma issue para o trabalho de compatibilidade. Essa issue pode incluir um link para a discussão. Isso evita que uma longa conversa sobre o produto se torne o único registro de um compromisso concreto.

Antes de usar esses recursos, definam um pequeno conjunto de convenções para o repositório. Peçam a quem relata que forneça detalhes seguros para reprodução, mantenham os PRs suficientemente focados para permitir a revisão e expliquem o que significa o resultado de uma discussão. Não copiem segredos para o corpo de issues ou capturas de tela. Se o assunto for confidencial, usem o canal privado de relato aprovado pela organização, em vez de uma issue ou discussão pública. O acesso e a visibilidade dependem da configuração do repositório e da organização.

### Diferencie a finalidade do estado

Uma issue aberta não garante que o trabalho esteja em andamento. Um PR mesclado não prova que um recurso foi implantado para todos os clientes. Uma discussão com muitos comentários não representa automaticamente uma decisão da equipe. Usem rótulos, campos de projeto, marcos, status de revisão ou um resumo escrito da decisão, quando estiverem configurados. Cada recurso fornece registros de colaboração, enquanto a equipe continua responsável por manter o status correto e a responsabilidade bem definida.

:::predict Uma pessoa da comunidade pergunta se o projeto deve oferecer suporte a outra plataforma. A equipe ainda não decidiu e não há código proposto. Onde a conversa deve começar?
Use uma discussão, se estiver habilitada. Quando a equipe concordar com uma entrega específica, crie uma issue com critérios de aceitação e vincule a ela o pull request posterior.
:::

:::warning Armadilhas comuns
- **Abrir um PR para uma ideia sem diff proposto.** Usem uma discussão para uma exploração ampla ou uma issue quando houver um item de trabalho concreto.
- **Tratar uma issue como revisão de código.** Façam comentários sobre linhas específicas e aprovações no PR que contém as mudanças propostas.
- **Presumir que um PR fecha automaticamente todas as issues relacionadas.** Adicionem uma referência de fechamento compatível e verifiquem o destino e o resultado da mesclagem.
- **Usar discussões como uma lista de tarefas sem acompanhamento.** Convertam o trabalho acordado em issues com uma pessoa responsável e critérios de aceitação.
- **Publicar segredos operacionais em registros públicos.** Removam informações confidenciais dos logs e das credenciais e usem o canal privado de divulgação aprovado para relatos confidenciais.
:::

:::exam-lens Foco do exame
- Associar um bug ou uma tarefa a uma issue, uma proposta de código a um PR e uma conversa aberta da comunidade a uma discussão.
- Explicar como uma revisão de PR difere do acompanhamento de issues.
- Reconhecer que as configurações do repositório afetam a disponibilidade de issues ou discussões.
- Descrever como registros relacionados preservam o contexto ao longo de uma conversa e de uma implementação.
:::

## Resumo

- Issues registram trabalho acionável e seu contexto.
- Pull requests propõem mudanças para discussão e revisão antes da mesclagem.
- Discussions permitem perguntas abertas, anúncios, enquetes e conversas sobre a direção do projeto.
- Um único esforço pode usar os três recursos quando cada registro tem uma finalidade distinta.
- Vinculem os registros com cuidado e mantenham informações operacionais confidenciais fora do conteúdo público.
