---
id: ghf-l-007
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.7
lang: pt-br
title: Escolha um cliente do GitHub para o trabalho que você precisa realizar
summary: Selecione o Desktop para operações em repositórios locais e o Mobile para revisão, triagem e notificações quando estiver longe de uma
  estação de trabalho.
origin: ai-draft
sources:
- url: https://docs.github.com/en/desktop/overview/about-github-desktop
  title: About GitHub Desktop
  checked: '2026-12-13'
  expect:
  - GitHub Desktop helps you work with projects hosted on GitHub
  - Use GitHub Desktop to download a GitHub repository to your computer and create a new branch
- url: https://docs.github.com/en/get-started/using-github/github-mobile
  title: GitHub Mobile
  checked: '2026-12-13'
  expect:
  - Triage, collaborate, and manage your work on GitHub from your mobile device
  - Read, review, and collaborate on issues and pull requests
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
Uma equipe regional de suporte lida com alterações em repositórios a partir de uma estação de trabalho segura no escritório e faz a triagem de problemas urgentes durante viagens. Os funcionários começaram a editar arquivos de produção pelo celular porque confundem a colaboração móvel com um fluxo completo de desenvolvimento para desktop. O responsável pelo serviço precisa de uma regra clara para escolher entre GitHub Desktop, GitHub Mobile ou um navegador sem enfraquecer os controles de revisão.
:::

## O que você precisa saber

### GitHub Desktop é um cliente Git local

O GitHub Desktop oferece uma forma gráfica de trabalhar com repositórios hospedados no GitHub e em outros serviços de hospedagem Git. Ele pode clonar um repositório, criar e alternar entre branches, exibir alterações locais, ajudar a selecionar linhas alteradas para um commit e fazer commit e push de alterações. Um desenvolvedor pode continuar usando um editor ou ferramentas de linha de comando em conjunto com ele. O Desktop está disponível para Windows e macOS, portanto, é adequado a um fluxo de trabalho aprovado em estações de trabalho com esses sistemas.

A distinção importante é o trabalho com repositórios locais. Um clone é uma cópia completa dos dados do repositório, incluindo o histórico de arquivos e pastas. O Desktop permite que o usuário inspecione e prepare alterações nessa cópia e, em seguida, envie commits para um repositório remoto. A interface torna as ações do Git visíveis, mas não determina se uma alteração é segura, não satisfaz uma revisão obrigatória nem concede acesso que o usuário ainda não tenha. A proteção de branches e as permissões do repositório continuam determinando o que pode ser mesclado.

### GitHub Mobile oferece suporte à colaboração remota de alto impacto

O GitHub Mobile está disponível para Android e iOS. Ele oferece suporte à triagem de notificações, revisão de issues e pull requests, colaboração, edição de arquivos em pull requests, navegação por repositórios e organizações e pesquisa de código em um repositório. Também pode oferecer suporte a tarefas de segurança da conta, como autenticação de dois fatores e verificação de tentativas de entrada em dispositivos não reconhecidos. Isso o torna útil quando um administrador precisa responder a uma menção, revisar uma correção proposta ou encontrar um arquivo longe de uma estação de trabalho.

O acesso móvel não significa que todas as tarefas de desenvolvimento devam ser feitas no celular. Uma alteração que exija uma compilação, um ambiente de teste local, a inspeção de diferenças complexas ou a edição de vários arquivos geralmente é mais adequada a uma estação de trabalho com as ferramentas normais do projeto. Siga a política de dispositivos da organização e os requisitos de revisão. Uma resposta rápida em uma issue é diferente de aprovar uma alteração de código arriscada sem as evidências exigidas.

### Escolha de acordo com a tarefa e o ambiente

| Necessidade | Cliente adequado | Motivo |
|---|---|---|
| Clonar um projeto e inspecionar diferenças locais | GitHub Desktop | Ele apresenta visualmente as alterações e o histórico do Git local |
| Preparar linhas selecionadas e criar um commit | GitHub Desktop | Ele disponibiliza essas operações do Git em um fluxo gráfico |
| Fazer triagem de menções durante uma interrupção | GitHub Mobile | Ele oferece notificações e acesso a issues ou pull requests pelo celular |
| Revisar um pull request durante uma viagem | GitHub Mobile | Ele oferece suporte à leitura, revisão e colaboração em pull requests |
| Executar um conjunto de testes local ou depurar uma compilação | Ferramentas da estação de trabalho, opcionalmente Desktop | Um cliente móvel não substitui o ambiente de execução local do projeto |
| Usar um sistema operacional sem suporte | Navegador ou outro cliente Git aprovado | A disponibilidade do GitHub Desktop é limitada a Windows e macOS |

O cliente é uma escolha de fluxo de trabalho, não um limite de permissões. A identidade da conta, a visibilidade do repositório, a função na equipe, a política da organização e as regras de branch determinam quais ações estão disponíveis. Um cliente móvel também pode ter limitações relacionadas ao ambiente. Por exemplo, o GitHub informa que o GitHub Mobile pode não funcionar com uma empresa que exige acesso por VPN, e as notificações móveis do Enterprise Server podem sofrer atrasos devido à atualização em segundo plano. Verifique o método de acesso compatível com a organização antes de depender do celular durante um incidente.

## Como funciona na prática

Um desenvolvedor recebe uma solicitação de pull request para atualizar o tempo limite de uma verificação de integridade. Em uma estação de trabalho Windows aprovada, o desenvolvedor abre o GitHub Desktop, clona o repositório se necessário e cria uma branch de curta duração. O desenvolvedor abre o projeto no editor aprovado, altera a configuração, executa o comando de teste documentado pelo projeto e retorna ao Desktop para inspecionar as diferenças. Se apenas uma linha deve ser alterada, o desenvolvedor verifica se nenhum arquivo gerado sem relação com a alteração foi incluído. O desenvolvedor faz commit com uma mensagem útil e envia a branch com push. Em seguida, um pull request conduz a alteração pelas verificações e revisões exigidas pela equipe.

Durante a mesma janela de alteração, o responsável pelo serviço recebe uma notificação móvel de que um revisor solicitou evidências. O responsável usa o GitHub Mobile para abrir o pull request, ler o comentário e responder com o resultado do teste. O responsável não faz merge pelo celular apenas para limpar a notificação se a política exigir uma verificação de implantação pela estação de trabalho. A ação móvel mantém a colaboração em andamento, enquanto o fluxo do repositório continua responsável pela validação e autorização.

Em uma issue urgente, uma pessoa responsável pela resposta pode usar o Mobile para localizar o repositório, inspecionar uma issue relacionada e mencionar a equipe de plantão. Se a solução proposta for uma correção de documentação de uma linha e o projeto permitir editar um arquivo em um pull request, o Mobile pode ser suficiente para a edição. Se a solução alterar o comportamento da aplicação, a pessoa responsável pela resposta deve usar o ambiente de desenvolvimento compatível e concluir os testes normais. A expressão “pode editar arquivos” descreve um recurso, não uma exceção recomendada ao controle de alterações.

### Uma transferência prática

Ao transferir uma tarefa do celular para a estação de trabalho, deixe um registro duradouro. Inclua um link para a issue ou o pull request, descreva o sintoma observado e identifique quais evidências ainda são necessárias. Não copie um segredo ou registro de cliente em um comentário para facilitar a revisão pelo celular. Use o canal de incidentes aprovado pelo repositório para detalhes operacionais confidenciais. Uma transferência clara evita correções duplicadas e permite que outra pessoa reproduza o raciocínio.

:::predict Um mantenedor longe da estação de trabalho precisa fazer a triagem de uma issue agora e depois examinar alterações sem commit em um laptop. Qual cliente atende a cada tarefa?
Use o GitHub Mobile para revisar e encaminhar a issue. Use o GitHub Desktop no laptop para examinar as alterações no repositório local. Uma notificação de issue não mostra arquivos que nunca saíram do diretório de trabalho.
:::

:::warning Erros comuns
- **Tratar um cliente gráfico como uma verificação de segurança.** O Desktop torna as alterações visíveis, mas alguém ainda precisa inspecioná-las e seguir os controles de revisão.
- **Presumir que o Mobile é apenas um visualizador de notificações.** Ele também oferece suporte à colaboração em issues e pull requests, à edição de arquivos em pull requests, à navegação por repositórios e à pesquisa de código.
- **Presumir que o Mobile substitui uma estação de trabalho de desenvolvimento.** Use o ambiente normal do projeto quando uma tarefa exigir compilações, testes ou edições amplas.
- **Presumir que disponibilidade significa compatibilidade de rede.** Confirme os requisitos de VPN, versão empresarial e política da organização antes de depender do acesso móvel.
- **Fazer commit de todas as linhas alteradas de uma só vez.** Revise as diferenças e prepare apenas a alteração pretendida quando houver trabalho sem relação com ela.
:::

:::exam-lens Foco no exame
- Associe o Desktop a fluxos de trabalho com repositórios locais e operações visuais do Git.
- Associe o Mobile a notificações, colaboração em issues e pull requests, navegação e edições de arquivos compatíveis.
- Diferencie os recursos do cliente das permissões do repositório e das políticas de branch.
- Escolha um fluxo de trabalho em estação de trabalho quando a tarefa exigir ferramentas locais ou validação substancial.
:::

## Resumo

- O GitHub Desktop oferece suporte ao trabalho com repositórios locais por meio de um fluxo gráfico do Git.
- O GitHub Mobile oferece suporte à triagem e à colaboração em Android e iOS.
- Nenhum dos clientes substitui permissões, revisões obrigatórias ou proteções de branch.
- Escolha o cliente com base na tarefa, na política de dispositivos e na validação exigida.
