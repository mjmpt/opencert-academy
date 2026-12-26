---
id: ghf-l-003
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.3
lang: pt-br
title: Entenda repositórios, commits e branches como partes do Git
summary: Explique como um repositório contém o histórico do projeto, commits registram snapshots e branches oferecem linhas separadas de desenvolvimento.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The file history appears as snapshots in time called commits
  - The commits can be organized into multiple lines of development called branches
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A repository contains all of your code, your files, and each file's revision history
  - parallel version of your code that is contained within the repository
- url: https://docs.github.com/en/pull-requests/reference/branches
  title: Branches (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Branches let you develop features, fix bugs, or safely experiment with new ideas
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
A equipe web de uma biblioteca pública está preparando uma nova página de busca do catálogo enquanto mantém o site atual. Um funcionário vê o termo `main` e presume que ele seja o projeto inteiro; outra pessoa chama cada alteração salva de branch. A pessoa responsável pelo lançamento precisa que todos entendam o repositório como um todo, os commits como snapshots registrados e as branches como linhas separadas para o trabalho proposto.
:::

## O que você precisa saber

### Repositório: arquivos do projeto e seu histórico

Um repositório Git é o contêiner do projeto, que inclui arquivos rastreados e seu histórico de revisões. Os arquivos podem incluir código da aplicação, documentação, testes e configuração. Um repositório pode ser local no computador de um desenvolvedor e também pode ter uma cópia remota hospedada no GitHub. Um clone é uma cópia local dos dados e do histórico de um repositório, para que um desenvolvedor possa inspecionar commits anteriores e trabalhar sem editar diretamente a cópia hospedada.

No GitHub, um repositório também é a unidade em que colaboradores veem os arquivos do projeto e usam recursos da plataforma, como issues e pull requests. A visibilidade e as permissões do repositório determinam quem pode acessá-lo. Essas propriedades da plataforma não alteram o significado básico no Git: o repositório contém o conteúdo do projeto e seu histórico registrado. Não confunda um repositório com uma organização, que pode ser proprietária de muitos repositórios, nem com uma branch, que é uma linha de desenvolvimento dentro de um repositório.

### Commit: um snapshot registrado

Um commit registra um snapshot das alterações preparadas do projeto no histórico do repositório. Ele tem um identificador e metadados, incluindo uma mensagem que deve explicar a finalidade da alteração. Os commits são conectados no histórico, para que a equipe possa comparar um ponto com outro e entender como o projeto evoluiu. Um commit pode incluir uma alteração em um arquivo ou em vários arquivos relacionados.

A área de staging permite que o autor escolha quais modificações o próximo commit conterá. Se um desenvolvedor editou a página do catálogo e um arquivo de implantação sem relação com ela, pode preparar apenas os arquivos pretendidos. Revisar as diferenças preparadas antes de confirmar ajuda a manter cada snapshot compreensível. O commit não inclui automaticamente todos os arquivos do diretório de trabalho, nem significa que a alteração foi mesclada na branch padrão.

### Branch: uma linha de desenvolvimento móvel

Uma branch oferece uma linha separada de desenvolvimento no repositório. As equipes costumam criar uma branch a partir de uma branch padrão para desenvolver um recurso ou correção sem alterar imediatamente essa branch padrão. Os commits feitos na branch de trabalho ampliam seu histórico. Em seguida, um pull request pode comparar essa branch com uma branch base e apresentar as alterações propostas para revisão.

Branches não são repositórios separados. Elas compartilham o histórico do repositório e podem divergir à medida que commits são adicionados. Quando o trabalho é aceito, uma mesclagem combina as alterações em outra branch. Um nome de branch, como `feature/catalog-search`, é um rótulo para uma linha de desenvolvimento, não uma cópia permanente de cada arquivo. A branch padrão é a branch principal do repositório no GitHub e costuma servir como base para novos trabalhos, mas o repositório pode configurar outro nome ou padrão.

| Conceito | O que agrupa ou registra | Exemplo no projeto do catálogo |
|---|---|---|
| Repositório | Arquivos do projeto e histórico de revisões | O projeto completo do site do catálogo |
| Commit | Um snapshot registrado das alterações preparadas | Adicionar um campo de busca e seu teste |
| Branch | Uma linha separada onde commits podem se acumular | `feature/catalog-search` |
| Pull request | Uma proposta no GitHub para mesclar alterações de branches | Revisar o recurso de busca antes da mesclagem |

### Como os três conceitos se relacionam

Pense no repositório como o projeto e sua linha do tempo registrada. Um commit é um ponto nessa linha do tempo. Uma branch é um caminho nomeado pelos commits, no qual novos trabalhos podem prosseguir. Várias branches podem apontar para alguns dos mesmos commits anteriores e depois ganhar commits posteriores diferentes. A branch não duplica o repositório inteiro em um local separado; ela identifica uma linha do histórico.

Essa relação explica por que commit e branch não são intercambiáveis. Uma branch pode conter muitos commits. Um commit pode estar presente em mais de uma branch após uma mesclagem. O repositório pode ter várias branches, e cada branch aponta para um commit específico como seu ponto atual. Alterar arquivos no diretório de trabalho, por si só, não cria um commit nem atualiza o histórico registrado de uma branch.

## Como funciona na prática

A pessoa responsável pela coordenação pede a um desenvolvedor que crie uma branch de recurso, faça uma edição específica e a registre antes de abrir um pull request. O desenvolvedor começa em um clone local e verifica a branch atual. Em seguida, cria e muda para uma nova branch, edita a página de busca, inspeciona a alteração, prepara-a e faz o commit:

```text
git status
git switch -c feature/catalog-search
git diff
git add src/catalog.html tests/catalog-search.test.js
git diff --staged
git commit -m "add catalog search field"
```

A nova branch começa a partir do commit da branch atual. As edições ficam no diretório de trabalho até serem preparadas e confirmadas. Depois do commit, a branch aponta para um novo snapshot que inclui os arquivos selecionados. Agora, o repositório tem o novo commit no histórico local, enquanto a branch padrão permanece inalterada.

Depois de compartilhar a branch no GitHub, o desenvolvedor abre um pull request usando a branch padrão como base. Os revisores inspecionam os arquivos alterados, discutem a implementação e verificam os resultados dos testes. O pull request compara a branch proposta com a branch base. Quando a equipe a aceita, a mesclagem integra o recurso à linha base. O método exato de mesclagem pode variar conforme a política do repositório, mas o objetivo conceitual é integrar as alterações aprovadas.

Se o trabalho precisar ser pausado, a branch preserva seus próprios commits enquanto outras alterações continuam na branch padrão. Antes da mesclagem, talvez o desenvolvedor precise incorporar atualizações da branch base e resolver conflitos. Um conflito ocorre quando o Git não consegue combinar edições automaticamente, como quando duas alterações modificam as mesmas linhas de maneiras incompatíveis. Alguém precisa revisar o resultado pretendido, executar as verificações apropriadas e confirmar a resolução. Nunca resolva um conflito aceitando cegamente um dos lados sem entender o impacto.

A pessoa responsável pela coordenação pode responder com precisão às dúvidas originais sobre a terminologia: `main` é a branch padrão configurada, não o repositório inteiro. Cada commit é um snapshot registrado, e uma branch é uma linha de desenvolvimento que contém commits. O repositório abrange os arquivos do projeto e seu histórico.

:::predict Duas branches apontavam originalmente para o mesmo commit. Uma designer faz commit de uma nova imagem em uma das branches. Um colega na branch que não mudou verá automaticamente a imagem nos arquivos dessa branch?
Não. O novo commit avança a branch usada no trabalho. Compare as pontas das branches para localizar a imagem e revise a alteração antes de incorporá-la à outra branch.
:::

:::warning Erros comuns
- **Chamar uma branch de repositório separado.** Uma branch é uma linha de desenvolvimento dentro de um repositório.
- **Chamar uma edição no diretório de trabalho de commit.** Edições não confirmadas ainda não foram registradas no histórico.
- **Presumir que o nome da branch padrão é universal.** O GitHub usa `main` por padrão em novos repositórios, mas os administradores podem configurar nomes de branches.
- **Tratar um pull request como um commit.** Um pull request é uma proposta do GitHub que compara branches e permite a revisão.
- **Preparar tudo sem inspecionar.** Revise os arquivos e as diferenças preparados para que um commit registre o trabalho pretendido.
:::

:::exam-lens Foco do exame
- Identificar um repositório como os arquivos do projeto e seu histórico de revisões.
- Identificar um commit como um snapshot registrado no histórico.
- Identificar uma branch como uma linha separada de desenvolvimento dentro de um repositório.
- Explicar como um pull request usa branches para propor alterações para revisão.
:::

## Resumo

- Um repositório agrupa os arquivos do projeto e o histórico registrado.
- Um commit registra um snapshot das alterações preparadas.
- Uma branch oferece uma linha em que novos commits podem ser desenvolvidos separadamente.
- Várias branches podem compartilhar o histórico anterior e ser mescladas posteriormente.
- Os pull requests do GitHub comparam uma branch proposta com uma branch base para discussão e revisão.
