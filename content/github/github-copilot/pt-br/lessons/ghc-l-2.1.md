---
id: ghc-l-2.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.1
lang: pt-br
title: Habilitando o GitHub Copilot na IDE e acionando sugestões
summary: Instale e habilite o GitHub Copilot nas IDEs compatíveis e acione inline completions, Next Edit Suggestions, modos de chat, CLI integrada
  e agent mode.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-in-ides
  title: GitHub Copilot in IDEs (GitHub Docs)
  checked: 2026-12-18
  expect:
  - code suggestions
  - agent mode
  - jetbrains
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/chat-in-ide
  title: Asking GitHub Copilot questions in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - ask mode
  - agent mode
  - plan mode
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - enable or disable github copilot
  - status icon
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
Uma equipe corporativa de plataforma dá suporte a desenvolvedores divididos entre Visual Studio Code, IntelliJ IDEA, Visual Studio e Xcode. Depois de atribuir assentos do Copilot Business, chegam chamados no suporte: um desenvolvedor quer desativar conclusões apenas para arquivos Markdown, outro não vê a opção `Agent` no seletor de modo do chat e um terceiro quer saber quando usar texto fantasma inline versus chat versus CLI integrada. Você precisa de um guia claro de integração cobrindo habilitação na IDE, configurações e cada superfície de acionamento.
:::

## O que você precisa saber

### IDEs compatíveis e habilitação do GitHub Copilot

O GitHub Copilot integra-se aos principais editores desktop por meio de extensões ou plugins oficiais, incluindo Visual Studio Code, Visual Studio, IDEs JetBrains (como IntelliJ IDEA, PyCharm, WebStorm, GoLand, Rider e Android Studio), Eclipse, Xcode e Neovim. A profundidade dos recursos varia conforme o editor, conforme documentado na matriz de recursos do GitHub Copilot: VS Code e Visual Studio oferecem o conjunto mais amplo de capacidades, enquanto o Neovim foca em conclusão de código.

Habilitar o Copilot em uma IDE exige quatro pré-requisitos:

1. Uma licença ativa do Copilot: Copilot Free (sujeito a limites mensais de conclusões e créditos), Copilot Student, um plano individual pago (Pro, Pro+, Max) ou um assento atribuído por uma organização com Copilot Business ou Copilot Enterprise.
2. Uma versão de IDE compatível e atualizada. Extensões antigas de IDE podem falhar ao se comunicar com os endpoints de backend do Copilot.
3. A extensão ou plugin oficial do GitHub Copilot instalado a partir do marketplace da IDE.
4. Autenticação OAuth no GitHub.com (ou no subdomínio GHE.com da sua empresa para Enterprise Managed Users) dentro do editor, desde que as políticas organizacionais permitam aquela IDE.

Após autenticar, o ícone de status do Copilot na barra de status inferior do editor mostra o estado ao vivo. Clicar no ícone de status permite alternar conclusões globalmente ou desativar conclusões apenas para a linguagem do arquivo atual (por exemplo, desligando o preenchimento automático em `markdown` ou `plaintext` enquanto mantém Python e TypeScript habilitados). Em IDEs JetBrains, preferências avançadas ficam em **Settings > Tools > GitHub Copilot**; no VS Code, as configurações ficam nos namespaces `github.copilot.*` e `chat.*`.

### Acionando o Copilot nas superfícies da IDE

Os desenvolvedores interagem com o Copilot na IDE por meio de cinco mecanismos distintos de acionamento, cada um adequado a um escopo diferente de trabalho.

- **Sugestões de código inline (texto fantasma)**: Enquanto você digita código ou comentários em linguagem natural (`// find all images without alternate text`), o Copilot exibe conclusões esmaecidas no cursor. Pressione `Tab` para aceitar toda a sugestão, aceite palavra por palavra ou linha por linha via atalhos do editor, descarte com `Esc` ou percorra alternativas quando disponíveis.
- **Next Edit Suggestions (NES)**: Em vez de prever apenas texto no cursor, o Copilot prevê *onde* sua próxima edição pertence no arquivo e *qual* deve ser essa edição (inserções, modificações ou exclusões), permitindo saltar por edições seguintes, como atualizar chamadores após alterar a assinatura de uma função.
- **Copilot Chat (Ask mode e Inline Chat)**: Abra o painel dedicado de Chat para fazer perguntas sobre arquivos abertos e arquitetura do workspace, ou abra o Inline Chat diretamente sobre um bloco selecionado para refatorar ou explicar código no local. No seletor de modo do chat, o **Ask mode** responde a perguntas e sugere código sem modificar arquivos automaticamente.
- **Plan mode e Agent mode**: Mudar o seletor de modo para **Plan mode** instrui o Copilot a inspecionar a base de código com ferramentas somente leitura e redigir um plano estruturado de implementação antes de tocar em arquivos. Mudar para **Agent mode** permite que o Copilot decida autonomamente quais arquivos ler e editar, faça streaming de alterações em vários arquivos, execute comandos de terminal (sujeito à sua aprovação, salvo configuração em contrário) e itere até os testes passarem. Se **Agent** estiver ausente na lista suspensa, um administrador da organização ou empresa desativou essa política ou a versão da IDE precisa de atualização.
- **Terminal integrado e Copilot CLI**: Dentro do terminal integrado da IDE, os desenvolvedores podem iniciar `copilot` diretamente para fluxos agênticos nativos de terminal ao lado do editor, dos testes e do depurador.

| Superfície de acionamento na IDE | Como você aciona | Mais adequado para | Quem aplica as alterações |
| --- | --- | --- | --- |
| Sugestões inline | Digite código ou comentários em linguagem natural; pressione `Tab` | Linhas únicas, boilerplate, padrões repetitivos, TDD rápido | Desenvolvedor aceita ou ignora imediatamente |
| Next Edit Suggestions | Aceite o local e o diff da edição prevista | Propagar alterações de assinatura ou tipo em um arquivo | Desenvolvedor avança e aceita as edições |
| Inline Chat | Selecione código e invoque o atalho de inline chat | Refatoração pontual, docstring ou correção em um bloco | Desenvolvedor revisa o diff inline |
| Painel de Chat (Ask / Plan) | Abra a barra lateral do Chat; selecione `Ask` ou `Plan` | Perguntas sobre a base de código, trade-offs de arquitetura, planos pré-edição | Desenvolvedor copia trechos ou aprova o plano |
| Agent mode | Selecione `Agent` no menu suspenso do chat | Tarefas em várias etapas exigindo edições e execuções de terminal | Copilot edita; desenvolvedor revisa e aprova comandos |
| Copilot CLI integrada | Execute `copilot` no terminal da IDE | Geração de scripts, diagnóstico de shell, tarefas de Git/PR | Copilot CLI solicita confiança de diretório e ferramenta |

## Como funciona na prática

Siga este fluxo passo a passo de configuração e verificação de acionamentos ao integrar um desenvolvedor no Visual Studio Code ou em uma IDE JetBrains.

Primeiro, instale a extensão e faça login:

```sh
# Install the GitHub Copilot Chat extension in VS Code from the command line
code --install-extension GitHub.copilot-chat
```

Em IDEs JetBrains, abra **Settings > Plugins**, pesquise **GitHub Copilot**, instale o plugin, reinicie a IDE e conclua o fluxo OAuth no navegador a partir do ícone de status do Copilot no canto inferior direito.

Segundo, personalize a habilitação por linguagem no `settings.json` do VS Code para que arquivos de texto corrido fiquem sem distrações enquanto arquivos de código mantêm sugestões inline ativas:

```json
{
  "github.copilot.enable": {
    "*": true,
    "markdown": false,
    "plaintext": false,
    "yaml": true
  },
  "github.copilot.nextEditSuggestions.enabled": true
}
```

Terceiro, verifique todos os caminhos de acionamento em um módulo pequeno:

1. **Conclusão inline**: Abra um arquivo-fonte, digite um comentário descritivo acima de uma função vazia (`// Parse ISO-8601 timestamps and return UTC epoch seconds`), faça uma breve pausa e pressione `Tab` quando o texto fantasma aparecer.
2. **Inline chat e Ask mode**: Destaque uma função, abra o Inline Chat para pedir tratamento explícito de erros ou abra a visualização Chat no modo **Ask** e referencie `#file` para perguntar como os chamadores a invocam.
3. **Agent mode**: Mude o menu suspenso de modo do chat para **Agent**, peça ao Copilot para adicionar validação de entrada e rodar a suíte de testes do projeto, confirme cada comando de terminal proposto antes de executar e inspecione os diffs de arquivo transmitidos antes de mantê-los.
4. **CLI no terminal integrado**: Abra o terminal da IDE e execute `copilot` para confirmar que o acesso pelo terminal funciona com a mesma assinatura.

Se `Agent` não aparecer no menu suspenso de modo, inspecione tanto a versão da extensão na IDE quanto a página **Copilot Policies** da sua organização no GitHub.com antes de investigar configurações locais.

:::predict Evidência: um desenvolvedor quer desativar sugestões somente no Markdown, enquanto outro não encontra o modo Agent depois de entrar. Quais verificações distinguem os dois problemas?
Resposta: desative as completions para a linguagem Markdown, em vez de globalmente; para Agent, verifique as versões do IDE e da extensão e peça ao administrador que confira a política da organização.
:::

```oca-lab
{
  "id": "ghc-l-2.1-ide-onboarding",
  "type": "branch",
  "title": "Resolver dois relatos de integração ao IDE",
  "prompt": "Use os relatos sintéticos dos desenvolvedores para escolher a configuração específica e o encaminhamento correto.",
  "start": "language",
  "nodes": {
    "language": {
      "prompt": "Um desenvolvedor quer sugestões inline em TypeScript, mas não em Markdown. Qual escopo de configuração atende ao pedido?",
      "choices": [
        {
          "label": "Desativar o Copilot globalmente pelo ícone de status.",
          "verdict": "avoid",
          "outcome": "As sugestões também param no TypeScript.",
          "explain": "A desativação global é mais ampla do que o usuário pediu."
        },
        {
          "label": "Desativar as completions do Copilot para a linguagem Markdown e manter habilitadas as configurações das outras linguagens.",
          "verdict": "best",
          "outcome": "Markdown fica sem sugestões e TypeScript continua recebendo sugestões.",
          "explain": "O controle por linguagem corresponde ao escopo solicitado.",
          "next": "agent"
        },
        {
          "label": "Desinstalar a extensão e reinstalá-la para todas as linguagens.",
          "verdict": "avoid",
          "outcome": "A preferência específica não é configurada.",
          "explain": "Use o controle de habilitação por linguagem."
        }
      ]
    },
    "agent": {
      "prompt": "Um segundo desenvolvedor entrou, mas Agent não aparece no seletor de modo do chat. O que o suporte deve verificar antes de alterar configurações sem relação com o problema?",
      "choices": [
        {
          "label": "Presumir que a autenticação falhou e pedir o token de acesso do desenvolvedor.",
          "verdict": "avoid",
          "outcome": "Credenciais sensíveis são solicitadas sem evidências.",
          "explain": "O desenvolvedor já entrou; verifique o suporte do cliente e a política."
        },
        {
          "label": "Verificar se o IDE e a extensão do Copilot estão atualizados e pedir ao administrador que confirme a política da organização.",
          "verdict": "best",
          "outcome": "As causas relacionadas ao cliente e à política são verificadas diretamente.",
          "explain": "A ausência de um modo pode refletir a versão do cliente ou uma política do administrador."
        },
        {
          "label": "Habilitar todas as ferramentas de terminal para fazer a opção Agent aparecer.",
          "verdict": "avoid",
          "outcome": "Uma alteração ampla de permissões não esclarece por que o modo está ausente.",
          "explain": "Permissões de ferramentas e disponibilidade de modo são controles distintos."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Rodar uma IDE ou extensão do Copilot desatualizada**: Versões antigas da extensão perdem compatibilidade com os endpoints do Copilot e não trazem superfícies mais recentes, como Agent mode ou Next Edit Suggestions.
- **Desativar o Copilot globalmente em vez de por linguagem**: Clicar em **Disable Completions** globalmente desliga sugestões em todo lugar quando você queria apenas silenciar Markdown ou notas em texto simples.
- **Usar o Agent mode para edições triviais de uma linha**: O Agent mode orquestra chamadas de ferramentas em várias etapas e consome créditos de IA mais rápido do que inline completions; use texto fantasma inline ou Ask mode para pequenas edições localizadas.
- **Confundir Agent mode ausente com um bug local**: Políticas organizacionais e corporativas podem ocultar o Agent mode ou ferramentas MCP mesmo quando a extensão está instalada e autenticada.
- **Ignorar diferenças de autenticação corporativa GHE.com**: Desenvolvedores usando Enterprise Managed Users em `*.ghe.com` precisam configurar o endpoint do host corporativo antes de fazer login, em vez de autenticar no `github.com` pessoal.
:::

:::exam-lens Foco do exame
- Conhecer as IDEs compatíveis (VS Code, Visual Studio, IDEs JetBrains, Eclipse, Xcode, Neovim) e reconhecer que a disponibilidade de recursos varia conforme o editor.
- Distinguir como alternar o Copilot globalmente versus para uma linguagem específica usando o ícone de status ou as configurações da IDE.
- Associar cada superfície de acionamento da IDE (inline suggestions, Next Edit Suggestions, Ask mode, Plan mode, Agent mode, CLI integrada) ao escopo correto de tarefa.
- Identificar por que o modo `Agent` pode estar ausente no menu suspenso do chat da IDE (restrição de política do administrador ou cliente desatualizado).
:::

## Resumo

- O GitHub Copilot roda no VS Code, Visual Studio, IDEs JetBrains, Eclipse, Xcode e Neovim, autenticado em uma conta pessoal ou corporativa.
- Controles da barra de status e configurações do editor permitem alternar conclusões globalmente ou por linguagem.
- Os desenvolvedores escolhem entre inline suggestions, Next Edit Suggestions, Ask mode, Plan mode, Agent mode e CLI no terminal integrado de acordo com a complexidade da tarefa.
- A disponibilidade dos recursos depende tanto da matriz da IDE quanto das políticas organizacionais ou corporativas.
