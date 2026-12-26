---
id: ghf-l-009
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.2
lang: pt-br
title: Crie repositórios com uma estrutura inicial padronizada
summary: Escolha as configurações de propriedade, visibilidade, inicialização e modelo do repositório para oferecer a um novo projeto um ponto
  de partida fácil de manter.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository
  title: Creating a new repository
  checked: '2026-12-13'
  expect:
  - You can create a new repository on your personal account or any organization where you have sufficient permissions
  - You can create a new repository on your personal account or any organization where you have sufficient permissions
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository
  checked: '2026-12-13'
  expect:
  - You can make an existing repository a template
  - Branches created from a template have unrelated histories
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-branches-in-your-repository
  title: Managing branches in your repository
  checked: '2026-12-13'
  expect:
  - Whenever you propose a change in Git, you create a new branch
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
Um grupo de tecnologia sem fins lucrativos lança vários serviços pequenos mantidos por diferentes equipes de voluntários. Atualmente, cada novo repositório tem uma branch padrão diferente, documentação ausente e arquivos iniciais inconsistentes. Os mantenedores querem que novos projetos comecem com a mesma estrutura útil, mantendo o histórico e a propriedade de cada projeto independentes.
:::

## O que você precisa saber

### Crie o repositório com o proprietário e a visibilidade pretendidos

Um repositório pode pertencer a uma conta pessoal ou a uma organização na qual quem o cria tenha permissão suficiente. Antes de criá-lo, decida quem deve ser seu proprietário, quem será responsável pela manutenção e se o conteúdo é seguro para a visibilidade selecionada. Repositórios públicos podem ser acessados por qualquer pessoa na internet. Repositórios privados são limitados ao proprietário e às pessoas que recebem acesso, de acordo com regras de acesso específicas da organização. No GitHub Enterprise Cloud, uma organização pertencente a uma empresa também pode ter a opção de visibilidade interna. A visibilidade é uma configuração importante, portanto, verifique-a antes de adicionar dados reais.

O fluxo de criação pela web permite que um administrador defina o proprietário, o nome do repositório, a descrição, a visibilidade e o conteúdo inicial opcional. Um novo projeto pode ser pré-preenchido com um README, `.gitignore` e uma licença. Essas escolhas facilitam a compreensão do repositório inicial, mas cada uma deve corresponder ao projeto. Uma licença não deve ser escolhida sem cuidado, e as regras de exclusão devem ser adequadas aos artefatos gerados e às práticas de tratamento de segredos do projeto.

Ao importar um repositório existente, evite inicializar arquivos conflitantes no destino se eles puderem entrar em conflito com o histórico importado. As orientações de criação do GitHub alertam que selecionar itens pré-preenchidos opcionais durante a importação pode introduzir um conflito de mesclagem. Para um repositório com histórico local existente, verifique primeiro o algoritmo de hash e escolha uma opção compatível. Os algoritmos de hash não podem ser alterados no local após a criação do repositório, e repositórios com algoritmos diferentes não podem enviar nem buscar dados entre si.

### Modelos copiam a estrutura, não uma linhagem de desenvolvimento compartilhada

Um repositório modelo fornece uma estrutura de diretórios e arquivos reutilizável para novos projetos. Um administrador com permissão de administrador do repositório pode marcá-lo como modelo. Uma pessoa com acesso pode gerar outro repositório a partir dele. Por padrão, o repositório gerado usa a branch padrão do modelo; quem o cria pode escolher incluir outras branches. Um modelo é adequado para estruturas iniciais reutilizáveis, como o esqueleto de um serviço, um site de documentação ou uma tarefa de aula.

Um repositório gerado a partir de um modelo tem um histórico sem relação com o original. O novo projeto não é um fork com uma relação compartilhada com o repositório de origem, e não é possível abrir pull requests entre as branches do repositório gerado e as branches do modelo. Esse comportamento costuma ser desejável para projetos independentes. Use um fork quando a intenção for contribuir para um projeto existente e preservar a relação com o fork. Use um modelo quando a intenção for criar um projeto novo inicializado com arquivos reutilizáveis.

| Necessidade | Escolha de criação | Resultado esperado |
|---|---|---|
| Iniciar um novo serviço independente com arquivos padrão | Repositório modelo | Novo repositório com estrutura copiada e histórico sem relação com o original |
| Contribuir com alterações para um projeto de origem existente | Fork | Repositório relacionado, destinado à colaboração com o projeto de origem |
| Enviar um projeto que já tem histórico do Git | Importar repositório existente | O histórico existente é transferido; evite inicializações conflitantes |
| Criar manualmente um repositório pequeno | Novo repositório com arquivos iniciais selecionados | Um repositório novo com apenas o conteúdo inicial escolhido |

### Branches fornecem linhas paralelas de trabalho

Uma branch é uma versão paralela do código do repositório. Ela permite que colaboradores proponham alterações sem modificar imediatamente a branch principal. Uma equipe normalmente cria uma branch de curta duração para uma alteração específica, abre um pull request, revisa e testa a proposta e, então, faz a mesclagem de acordo com as regras do projeto. Branches fazem parte do fluxo de trabalho do Git; elas não são repositórios separados e, por si só, não estabelecem uma política de revisão.

A branch padrão do repositório é a base exibida em visitas comuns e costuma ser a branch de destino dos pull requests. Um administrador do repositório pode alterar a branch padrão. As equipes devem escolher um nome estável para a branch padrão e configurar a automação e a documentação de acordo com ele. Excluir branches obsoletas após a mesclagem reduz a desordem, mas verifique se uma branch foi mesclada ou não é mais necessária antes de removê-la. O GitHub permite que usuários com acesso de gravação excluam branches associadas a pull requests fechados ou mesclados, enquanto branches associadas a pull requests abertos não podem ser excluídas por esse fluxo.

## Como funciona na prática

A organização sem fins lucrativos cria um repositório inicial chamado `service-template`. Primeiro, os mantenedores adicionam um README com as etapas de configuração, um `.gitignore` para os arquivos de saída da compilação local, orientações de contribuição e uma licença aprovada para reutilização. Eles confirmam que o material inicial não contém credenciais, URLs privadas nem dados específicos da organização. Um administrador abre as configurações do repositório e seleciona a opção de repositório modelo. Os mantenedores mantêm sua branch padrão organizada e pronta para gerar novos repositórios.

Uma nova equipe de voluntários cria um projeto a partir desse modelo. No fluxo de criação do novo repositório, seleciona a organização como proprietária, informa um nome exclusivo, revisa a visibilidade e escolhe o modelo. A equipe seleciona Include all branches somente se o material inicial mantiver deliberadamente branches alternativas úteis. Ela inspeciona o resultado antes de convidar colaboradores. Como o repositório gerado tem um histórico sem relação com o modelo, a equipe não espera que os pull requests sejam enviados de volta ao modelo. As melhorias ao material inicial são feitas diretamente no modelo e usadas em futuros projetos gerados.

Para um projeto separado que precisa contribuir com uma correção para um repositório de código aberto estabelecido, a equipe escolhe um fork. Ela mantém a relação com o repositório de origem, cria uma branch de trabalho no fork e abre um pull request para o repositório original. A escolha segue a relação de colaboração, e não apenas a conveniência.

No novo projeto dos voluntários, a equipe define sua branch padrão, cria os diretórios `docs/` e `src/` e usa branches de curta duração, como `docs/install-guide`. Um pull request descreve a alteração e aponta para a branch base escolhida. Após a revisão e as verificações, a equipe faz a mesclagem e remove a branch de trabalho obsoleta. Se um processo de lançamento depender do nome da branch padrão, os mantenedores atualizam esse processo quando alterarem a branch padrão.

### Revisão antes da criação

Antes de clicar em Create repository, confirme o proprietário, o nome, a visibilidade, a escolha de modelo ou importação, os arquivos iniciais e, no caso de importação, o algoritmo de hash. Após a criação, verifique a branch padrão, as permissões e as configurações do repositório. Essa breve revisão detecta erros enquanto o repositório ainda está vazio e reduz a chance de expor arquivos ou criar automações para a branch errada.

:::predict Quatro equipes precisam de repositórios independentes com a mesma estrutura inicial de diretórios e o mesmo guia de contribuição. Cada equipe deve reconstruir a estrutura a partir de uma captura de tela?
Use um repositório de modelo aprovado e revise o proprietário e a visibilidade de cada novo repositório. Confira os arquivos gerados antes de convidar colaboradores. Um ponto de partida compartilhado não elimina as decisões de acesso de cada projeto.
:::

:::warning Erros comuns
- **Escolher um modelo para contribuir com um projeto de origem.** Um modelo cria um histórico sem relação com o original; use um fork quando a colaboração com o projeto de origem for pretendida.
- **Presumir que um modelo sempre copia apenas a branch padrão.** Quem cria o repositório pode optar por incluir todas as branches.
- **Pré-preencher uma importação com arquivos duplicados.** O histórico existente pode entrar em conflito com arquivos README ou de licença inicializados recentemente.
- **Alterar a visibilidade do repositório sem revisar o conteúdo.** A visibilidade pública expõe o repositório a qualquer pessoa na internet.
- **Tratar branches como limites de permissão separados.** As permissões e regras do repositório continuam valendo para todas as branches.
:::

:::exam-lens Foco do exame
- Escolha um modelo para obter uma estrutura inicial reutilizável e um fork para contribuir com um projeto de origem.
- Explique que repositórios gerados a partir de modelos têm históricos sem relação com o original.
- Identifique as principais decisões na criação de um repositório: proprietário, nome, visibilidade, inicialização e compatibilidade da importação.
- Descreva branches como trabalho paralelo e a branch padrão como metadado configurável do repositório.
:::

## Resumo

- A criação de um repositório começa com o proprietário, o nome, a visibilidade e o conteúdo inicial adequado.
- Modelos criam repositórios independentes a partir de uma estrutura reutilizável; forks mantêm uma relação com o projeto de origem.
- Branches isolam o trabalho proposto até a revisão e a mesclagem.
- Verifique a visibilidade, a escolha do histórico e as configurações das branches antes de convidar colaboradores.
