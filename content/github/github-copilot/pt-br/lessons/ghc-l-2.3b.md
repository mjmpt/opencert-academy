---
id: ghc-l-2.3b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.3
lang: pt-br
title: Revisão de código, Spaces, Spark, instruções personalizadas e arquivos de prompt
summary: Padronize a qualidade do repositório com Copilot code review, Spaces, resumos de PR, instruções personalizadas, arquivos de prompt e
  comandos de barra do Chat, entendendo o ciclo de vida do Spark.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-code-review
  title: Using GitHub Copilot code review (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot code review
  - fix with copilot
  - comment
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/spaces
  title: About GitHub Copilot Spaces (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot spaces
  - evergreen expert
  - copilot free
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/custom-instructions
  title: Custom instructions for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - personal instructions
  - repository custom instructions
  - organization custom instructions
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-files
  title: Prompt files for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - .prompt.md
  - .github/prompts/
  - standalone markdown templates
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
Uma equipe de engenharia quer padronizar as revisões de pull requests, acelerar a integração de novos funcionários que leem microsserviços legados e uniformizar prompts de geração de testes no VS Code e no GitHub.com. Atualmente, os desenvolvedores colam as mesmas regras de estilo no Copilot Chat todas as manhãs, escrevem descrições vagas de PR e perguntam como o Copilot Spaces difere do chat normal ou como o GitHub Spark se encaixa na prototipagem. Você precisa padronizar o fluxo de trabalho da equipe com Copilot usando code review, Spaces, resumos de PR, instruções personalizadas, arquivos de prompt e comandos do Chat.
:::

## O que você precisa saber

### Copilot code review e resumos de Pull Request

No GitHub.com e em IDEs compatíveis, o **Copilot code review** analisa diffs e metadados de pull requests em menos de 30 segundos, em média, deixando comentários em linha marcados com a gravidade **High**, **Medium** ou **Low**, além de sugestões de correção clicáveis. Dois detalhes importantes para a prova:

- **Estado da revisão**: Por padrão, o Copilot publica uma revisão `Comment`, em vez de `Approve` ou `Request changes`, portanto não atende aos requisitos de aprovação humana, a menos que seja configurado explicitamente de outra forma. Ao clicar em **Fix with Copilot** em um comentário de revisão, o Copilot cria um rascunho de comentário de pull request que delega a correção ao agente na nuvem do Copilot, quando habilitado.
- **Padrões personalizados de revisão**: O Copilot code review respeita as instruções personalizadas do repositório, a menos que essa opção esteja desativada nas preferências pessoais, permitindo que as equipes apliquem automaticamente listas de verificação de acessibilidade, segurança ou logging em cada PR.

Para autores de pull requests, os **resumos de pull request do Copilot** geram uma visão geral diretamente em uma descrição ou comentário de PR, por meio do ícone do Copilot (`Summary`). Como o Copilot ignora o texto existente no campo de descrição ao gerar um resumo, comece com a descrição em branco e edite o resultado antes de publicar.

### Copilot Spaces e GitHub Spark

- **Copilot Spaces**: Spaces são contêineres de conhecimento organizados e compartilháveis, disponíveis para qualquer licença do Copilot, incluindo Copilot Free. Um Space reúne repositórios, arquivos de código, pull requests, issues, notas ou transcrições em texto livre, imagens e arquivos enviados, criando contexto fundamentado para o Copilot Chat. As fontes baseadas no GitHub dentro de um Space são sincronizadas automaticamente conforme o repositório muda, transformando o Space em um assistente especializado sempre atualizado para integração de novos funcionários, runbooks de incidentes ou arquitetura entre repositórios. Spaces de propriedade de uma organização oferecem compartilhamento baseado em funções (`admin`, `editor`, `viewer` ou `no access`), enquanto Spaces pessoais podem permanecer privados, ser compartilhados com usuários nomeados ou ser compartilhados publicamente somente para visualização.
- **GitHub Spark**: O GitHub Spark foi apresentado como um criador de microaplicativos em linguagem natural para criar e visualizar protótipos web full-stack ("sparks"), com armazenamento e inferência gerenciados, antes de exportá-los para um repositório do GitHub. Em agosto de 2026, o GitHub anunciou o encerramento da experiência independente do Spark em `github.com` (desativando a criação de novos Sparks em 4 de agosto de 2026 e encerrando as exportações do painel em 31 de agosto de 2026), transferindo a prototipagem de aplicativos em linguagem natural diretamente para os fluxos de trabalho do GitHub Copilot no VS Code, Copilot CLI e no aplicativo GitHub Copilot. Para o GH-300, entenda o conceito do Spark, isto é, prototipagem rápida de aplicativos em linguagem natural com exportação para um repositório, junto com os fluxos de trabalho modernos de agentes do Copilot.

### Instruções personalizadas e arquivos de prompt

As equipes personalizam o comportamento do Copilot usando dois mecanismos complementares em Markdown:

- **Instruções personalizadas (contexto sempre ativo)**: São inseridas automaticamente nas interações com o Copilot dentro do escopo definido. O GitHub oferece **instruções pessoais** (preferências do usuário no GitHub.com ou na CLI local), **instruções personalizadas do repositório** (`.github/copilot-instructions.md` para todo o repositório, `.github/instructions/*.instructions.md` com padrões `applyTo` para caminhos e `AGENTS.md` para agentes) e **instruções personalizadas da organização** (padrões de segurança e conformidade aplicáveis a toda a organização). Quando existem instruções para todo o repositório e instruções específicas para o caminho correspondente, ambas são aplicadas.
- **Arquivos de prompt (`.github/prompts/*.prompt.md`)**: Modelos Markdown reutilizáveis e independentes, invocados manualmente sob demanda no chat (compatíveis com VS Code, Visual Studio, IDEs JetBrains e Xcode). Arquivos de prompt podem aceitar variáveis de entrada, declarar `tools` permitidas (como `runSubagent`) e padronizar fluxos de trabalho repetíveis, como revisões de segurança de API ou criação de estruturas para formulários React.

### Limites, opções, feedback e comandos do Copilot Chat

O Copilot Chat foi projetado para programação, depuração, testes e fluxos de trabalho com repositórios, e não para assuntos gerais que não envolvem programação. O inglês é o principal idioma compatível. Os usuários adicionam contexto direcionado com menções **`@`** (arquivos, issues, PRs, repositórios, extensões) ou variáveis `#` (`#file`, `#selection`) e aceleram tarefas comuns com **comandos de barra `/`**, como `/new`, `/clear`, `/delete` e `/rename` no GitHub.com, ou comandos de IDE como `/tests`, `/fix`, `/explain` e `/doc`, quando compatíveis. Quando a política da organização habilita **Opt in to user feedback collection**, os usuários podem enviar avaliações de positivo ou negativo nas respostas, enquanto os menus suspensos de seleção de modelo e os limites de uso determinam o consumo de créditos por solicitação.

| Recurso | Acionamento ou local | Escopo ou persistência | Melhor uso |
| --- | --- | --- | --- |
| `.github/copilot-instructions.md` | Automático | Repositório inteiro | Stack tecnológica, comandos de build e teste, convenções de código |
| `.github/instructions/*.instructions.md` | Automático por padrão de caminho | Arquivos correspondentes no repositório | Regras específicas de linguagem ou diretório |
| `.github/prompts/*.prompt.md` | Seleção manual no Chat | Uma única tarefa invocada | Listas de verificação repetíveis, geração de testes, revisões de API |
| Copilot Spaces | Abrir ou consultar Space no GitHub ou IDE | Contêiner de conhecimento sincronizado entre repositórios | Integração de novos funcionários, perguntas sobre arquitetura, runbooks compartilhados da equipe |
| Copilot code review | Solicitar o revisor `Copilot` no PR | Diff e metadados do pull request | Comentários de revisão automatizados com rótulos de gravidade e sugestões de correção |

## Como funciona na prática

Padronize as instruções do repositório, os padrões de revisão específicos para caminhos e um arquivo de prompt reutilizável em `.github/`.

Primeiro, crie `.github/copilot-instructions.md` para regras permanentes de build e estilo:

```markdown
# Project Standards
- Language: TypeScript 5 with strict mode enabled.
- Build and verify changes with `npm run lint && npm test`.
- Never log raw authorization headers, JWTs, or user email addresses.
```

Segundo, adicione `.github/instructions/sql-review.instructions.md` para que o Copilot code review e o Chat da IDE apliquem regras de banco de dados sempre que houver alterações em SQL ou nas camadas do repositório:

```markdown
---
applyTo: "src/db/**/*.ts"
---
- Enforce parameterized queries on every database call.
- Require explicit query timeouts and transaction rollback handling on multi-step writes.
```

Terceiro, crie `.github/prompts/api-security-review.prompt.md` para verificações de segurança sob demanda:

```markdown
---
mode: ask
---
Review the selected endpoint or #file for:
1. Authentication and authorization enforcement before data access.
2. Input schema validation and safe error responses without stack traces.
3. Rate-limiting or pagination guards on list endpoints.
```

Por fim, crie um **Copilot Space** de propriedade da organização chamado `Payments Architecture`, anexe os repositórios dos serviços principais e as notas do runbook de incidentes em Markdown e conceda acesso `viewer` à organização de engenharia. Assim, os novos funcionários poderão fazer perguntas fundamentadas em arquivos ativos e sincronizados, sem interromper os engenheiros seniores.

### Dar a cada superfície de colaboração uma função clara

As instruções personalizadas do repositório são adequadas para regras estáveis que devem se aplicar repetidamente, como runtime compatível, comando de build, restrições de log e forma de adicionar dependências. Arquivos de instruções específicos de caminhos podem adaptar essas regras a um subconjunto de arquivos. Um arquivo de prompt é mais adequado para uma lista de verificação pontual, como revisar um endpoint de API ou gerar um plano de testes. Ele deve declarar claramente as entradas da tarefa e evitar exemplos sensíveis. Nenhum desses mecanismos deve ser tratado como aplicação obrigatória: proteção de branches, CI, permissões e revisão humana continuam sendo os controles que determinam o que pode ser mesclado.

Um Copilot Space pode reunir repositórios e notas selecionados como contexto compartilhado sobre um tema. Para um Space de integração, escolha repositórios e runbooks que o público pretendido tenha permissão para ver; depois, verifique se as fontes anexadas estão atualizadas e se o compartilhamento está limitado aos visualizadores pretendidos. O Space facilita fundamentar perguntas recorrentes em materiais da equipe, mas não substitui a verificação de uma afirmação no arquivo-fonte nem a aprovação de uma alteração de produção.

Comentários de revisão e resumos de pull request também são entradas para um fluxo humano. Um resumo gerado deve ser conferido com o diff real antes da publicação. Os comentários de revisão devem ser avaliados quanto à correção e relevância, inclusive para saber se identificam um defeito real ou apenas repetem uma preferência de estilo. Autores devem manter precisa a descrição final e revisores devem conservar a responsabilidade de aprovação exigida pelo repositório.

Spark é mencionado nesta lição como tema do ciclo de vida de um produto. Ao ensinar um status do ciclo de vida, use as datas e o anúncio oficial já citados na fonte do curso em vez de apresentar, sem verificação, um status histórico como atual. Na prática cotidiana, concentre-se nas distinções duradouras abordadas aqui: um Space fornece contexto selecionado, instruções oferecem orientação recorrente, arquivos de prompt fornecem modelos reutilizáveis de tarefas e revisão de código ou resumos apoiam um fluxo de pull request. Mantenha essas funções separadas para que um recurso de conveniência não se torne silenciosamente o limite de segurança da equipe.

:::predict Evidência: a equipe repete as mesmas regras de SQL no chat, quer uma lista de verificação sob demanda para endpoints e pergunta se um resumo de IA de pull request pode satisfazer uma aprovação obrigatória. Quais ferramentas correspondem a essas necessidades?
Resposta: coloque regras recorrentes nas instruções personalizadas do repositório ou específicas de caminho, use um arquivo de prompt para a lista de verificação do endpoint e mantenha a aprovação humana, pois um resumo gerado ou comentário de revisão não a substitui.
:::

:::warning Erros comuns
- **Colocar prompts específicos de tarefas em `.github/copilot-instructions.md`**: Reunir todos os modelos de uso único nas instruções sempre ativas aumenta cada prompt de chat e dilui as orientações. Mova as tarefas sob demanda para `.github/prompts/*.prompt.md`.
- **Digitar parte da descrição do PR antes de clicar em Copilot Summary**: O Copilot ignora o texto existente no campo de descrição do PR ao gerar o resumo. Comece com o campo vazio ou gere o resumo primeiro e depois adicione observações.
- **Misturar repositórios privados de várias organizações em um único Space**: Misturar dados de organizações diferentes ou de limites entre espaços privados e organizacionais em um Space pode prejudicar a compatibilidade do chat no Copilot na nuvem.
- **Presumir que o Copilot code review bloqueia merges por padrão**: Como o Copilot publica revisões `Comment` por padrão, as proteções de branch do repositório ainda exigem regras de aprovação humana.
- **Usar o Copilot Chat para curiosidades que não envolvem programação ou fatos não verificados**: O Chat é voltado para tarefas de programação e está sujeito a resultados não determinísticos e limites do modelo.
:::

:::exam-lens Foco da prova
- Diferencie **instruções personalizadas** (sempre ativas e automáticas: pessoais, para todo o repositório em `.github/copilot-instructions.md`, específicas de caminho em `.github/instructions/*.instructions.md`, `AGENTS.md` e da organização) de **arquivos de prompt** (`.github/prompts/*.prompt.md`, invocados manualmente).
- Saiba como funciona o **Copilot code review** (rótulos de gravidade, estado padrão de revisão `Comment`, `Fix with Copilot`, suporte a instruções personalizadas) e como os **resumos de PR** ignoram o texto de descrição existente.
- Entenda o **Copilot Spaces** (contêineres de contexto com várias fontes sincronizadas, disponíveis em todos os planos, incluindo Free, e funções de compartilhamento para organizações e espaços pessoais) e o **GitHub Spark** (conceito de prototipagem de aplicativos em linguagem natural e sua transição para os fluxos de trabalho do Copilot).
- Identifique os mecanismos de contexto do Copilot Chat (menções `@`, comandos de barra `/`, seleção de modelo e coleta de feedback).
:::

## Resumo

- O Copilot code review fornece feedback com rótulos de gravidade e sugestões de `Fix with Copilot`, respeitando as instruções personalizadas do repositório.
- Copilot Spaces reúne repositórios, PRs, issues, documentos e notas em um contexto compartilhável da equipe, com sincronização automática.
- As instruções personalizadas são aplicadas automaticamente nos escopos pessoal, do repositório, do caminho e da organização, enquanto os arquivos `.prompt.md` fornecem modelos reutilizáveis de prompt sob demanda.
- O Copilot Chat oferece menções de contexto `@`, comandos de barra `/`, seleção de modelo e feedback opcional, mantendo-se limitado pelos planos e voltado para tarefas de programação.
