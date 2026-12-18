---
id: ghc-l-2.3
exam: github-copilot
lang: pt-br
title: "Agent mode, Copilot Edits, MCP e delegação para subagentes"
summary: "Compare Copilot Edits e Agent mode, integre ferramentas externas via MCP, gerencie sessões de agentes e delegue subtarefas para subagentes mantendo janelas de contexto limpas."
---

## Cenário

Um engenheiro de backend precisa migrar um serviço interno de faturamento de callbacks legados para async/await, buscar requisitos de chamados diretamente do Jira sem copiar e colar e verificar todos os testes de integração. Em uma única sessão de chat, ler quinze arquivos de esquema e log estoura a janela de contexto e deixa o Copilot lento. Você precisa escolher de forma limpa entre Edit mode, Agent mode, integrações Model Context Protocol (MCP), Agent Sessions e Subagents.

## O que você precisa saber

### Copilot Edits (Edit mode) vs Agent mode

O GitHub Copilot oferece dois fluxos distintos de edição de vários arquivos dentro das IDEs compatíveis (observe na matriz de recursos do Copilot que o Edit mode está disponível no VS Code e em IDEs JetBrains, enquanto o Agent mode abrange VS Code, Visual Studio, IDEs JetBrains, Eclipse e Xcode):

- **Edit mode (Copilot Edits)**: Projetado para atualizações granulares e controladas em vários arquivos. Você monta explicitamente um **working set** de arquivos (por exemplo, adicionando editores abertos ou módulos específicos), envia um prompt em linguagem natural e revisa os diffs propostos por arquivo para escolher **Accept** ou **Discard** em cada edição. O Edit mode não explora arquivos arbitrários nem executa comandos de terminal autonomamente em seu nome.
- **Agent mode**: Projetado para tarefas complexas em várias etapas com iteração e recuperação de erros. Dado um objetivo de alto nível, o Copilot descobre arquivos relevantes autonomamente, atualiza o working set, transmite edições em streaming, propõe comandos de terminal (exigindo confirmação do usuário, salvo aprovação automática por configurações ou política administrativa), lê falhas de testes ou compilação e itera até a tarefa ter sucesso. Cada prompt no Agent mode consome GitHub AI Credits.

### Estendendo o Copilot com Model Context Protocol (MCP)

Model Context Protocol (MCP) é um padrão aberto que define como aplicações expõem fontes de dados e ferramentas externas para LLMs. Em vez de colar manualmente esquemas de banco de dados, descrições de issues ou logs de observabilidade no chat, o MCP permite que o Copilot chame servidores externos nas IDEs, na Copilot CLI, no aplicativo GitHub Copilot e no Copilot na nuvem (sandboxes em nuvem oferecem suporte a conectores MCP verificados do GitHub, embora runners do GitHub Actions não).

Fatos operacionais importantes para o exame GH-300:

- **Controle por política**: No Copilot Business e no Copilot Enterprise, a política organizacional/corporativa **MCP servers in Copilot** vem **desabilitada por padrão**. Planos individuais (Free, Pro, Pro+, Max) não são regidos por essa política corporativa.
- **Caminhos de configuração**: Os desenvolvedores adicionam servidores MCP por meio do **GitHub MCP Registry** (nas extensões do VS Code, pesquise `@mcp`) ou manualmente em um arquivo de configuração `mcp.json`. As empresas também podem impor uma lista de permissão de registro MCP privado.
- **Conectores vs custom instructions**: O MCP fornece ferramentas ao vivo e conexões de dados externas; ele complementa, em vez de substituir, a orientação de `.github/copilot-instructions.md` sobre padrões de codificação.

### Gerenciando Agent Sessions e delegando para Subagents

Uma **agent session** é um registro persistente de conversa e execução que abrange prompts, alterações de arquivos e chamadas de ferramentas. Na janela Agents do VS Code, na Copilot CLI, no aplicativo GitHub Copilot e no Copilot na nuvem, você pode pausar, retomar, bifurcar, retroceder ou executar várias sessões isoladas em paralelo (cada uma em sua própria worktree ou branch), ou transferir uma sessão em nuvem entre web, dispositivo móvel, CLI e IDE.

Pesquisas longas ou tarefas em vários módulos saturam rapidamente uma única janela de contexto com saídas de ferramentas. **Subagents** resolvem isso permitindo que o agente orquestrador principal gere um agente isolado com sua própria janela de contexto dedicada:

- **Como os subagentes funcionam**: Um subagente executa de forma independente sem pausar para feedback do usuário, usa as mesmas ferramentas e o mesmo modelo de IA da sessão principal (não pode gerar subagentes aninhados) e retorna apenas seu resultado final conciso à sessão de chat pai.
- **Disponibilidade e habilitação**: Subagentes funcionam no VS Code, IDEs JetBrains, Xcode e Eclipse (atualmente não no Visual Studio). No Copilot Chat do VS Code, habilite a ferramenta `runSubagent` pelo ícone de ferramentas (ou inclua `runSubagent` no frontmatter `tools` de arquivos de prompt personalizados ou agentes personalizados).
- **Padrões de invocação**: Subagentes são acionados por **delegação automática** (correspondendo à descrição de um agente personalizado), **invocação direta em linguagem natural** ("Use the testing subagent to write unit tests..."), chamadas explícitas a `#runSubagent` ou o comando **`/fleet`** na Copilot CLI e no aplicativo GitHub Copilot para paralelizar subtarefas independentes entre subagentes.

| Capacidade | Edit mode (Copilot Edits) | Agent mode | Subagente (`#runSubagent` / `/fleet`) |
| --- | --- | --- | --- |
| Controle do working set | Working set explícito curado pelo usuário | Agente descobre e modifica arquivos autonomamente | Ferramentas herdadas; janela de contexto isolada |
| Executa comandos de terminal | Não | Sim (com aprovação do usuário ou lista de permissão) | Usa ferramentas permitidas pelo pai; sem pausas para usuário |
| Isolamento da janela de contexto | Compartilhada na thread atual do chat | Compartilhada na sessão atual do agente | Janela isolada dedicada; retorna apenas resumo |
| Mais adequado para | Atualizações rápidas e previsíveis em arquivos conhecidos | Builds multi-etapa, ciclos teste-correção, tarefas MCP | Pesquisa pesada na base de código ou subtarefas paralelas independentes |

## Como funciona na prática

Percorra o cenário de migração de faturamento usando Agent mode, MCP e subagentes em conjunto.

Primeiro, configure um servidor MCP em `.vscode/mcp.json` (desde que o proprietário da sua organização tenha habilitado **MCP servers in Copilot**):

```json
{
  "servers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "jira-internal": {
      "command": "npx",
      "args": ["-y", "@example/jira-mcp-server"],
      "env": {
        "JIRA_BASE_URL": "https://jira.internal.example.com"
      }
    }
  }
}
```

Segundo, verifique se `runSubagent` está habilitado no seletor de ferramentas do Chat, mude o seletor de modo da visualização Chat de `Ask` para `Agent` e envie um prompt que mantenha sua janela de contexto principal limpa delegando a inspeção pesada de esquemas:

```text
Fetch acceptance criteria from Jira ticket PAY-412 via MCP.
Use #runSubagent to audit all callback-based handlers under #file:src/billing/ and return a summary of affected callers.
Then convert the handlers to async/await, update unit tests, and run `npm test`.
```

Acompanhe o fluxo do agente passo a passo:

1. O agente principal consulta o Jira via ferramenta MCP para `PAY-412`.
2. Ele inicia um subagente isolado para ler todos os arquivos legados de faturamento e retornar um inventário compacto de chamadores sem encher a sessão principal com despejos brutos de arquivos.
3. O agente principal propõe edições nos módulos afetados e pede permissão antes de rodar `npm test`.
4. Se os testes falharem, ele lê a saída de erro, corrige o caso extremo assíncrono com falha e reexecuta os testes até ficarem verdes.
5. Você inspeciona o diff no Controle de Código-Fonte e aceita ou desfaz trechos individuais.

Para edições menores e puramente determinísticas (como renomear uma interface de configuração em três arquivos conhecidos), mude para o **Edit mode**, adicione esses três arquivos ao working set e aceite os diffs diretamente sem invocar comandos de terminal.

## Armadilhas comuns

- **Tentar usar MCP em uma org Business/Enterprise sem habilitar a política**: A política `MCP servers in Copilot` vem desabilitada por padrão para organizações Business e Enterprise; entradas locais em `mcp.json` falham até que um administrador a habilite.
- **Lotar a sessão principal do agente com logs grandes e buscas em muitos arquivos**: Deixar de delegar pesquisas para `#runSubagent` ou `/fleet` esgota a janela de contexto principal e degrada a precisão de raciocínio.
- **Esperar que subagentes gerem subagentes aninhados ou façam perguntas interativas**: Subagentes executam autonomamente sem pausar para confirmação do usuário e não podem criar subagentes filhos.
- **Usar Agent mode quando Edit mode se encaixa melhor**: O Agent mode custa mais créditos de IA e pode modificar arquivos extras ou rodar comandos quando você só queria edições controladas em um working set de dois arquivos.
- **Presumir que o Edit mode funciona no Visual Studio**: Segundo a matriz de recursos do GitHub Copilot, o Edit mode tem suporte no VS Code e em IDEs JetBrains, não no Visual Studio, onde os usuários usam Agent mode ou Chat.

## Foco do exame

- Contrastar **Copilot Edits (Edit mode)** (working set definido pelo usuário, sem execução autônoma de terminal) com **Agent mode** (descoberta autônoma de arquivos, execução de terminal, autocorreção iterativa).
- Saber o que o **MCP** faz, que a política corporativa/organizacional **MCP servers in Copilot** vem desabilitada por padrão e como `mcp.json` ou o GitHub MCP Registry integram ferramentas externas.
- Explicar como **Agent Sessions** persistem, pausam, retomam ou rodam em paralelo entre superfícies locais e na nuvem.
- Entender por que **Subagentes** (`#runSubagent`, `/fleet`) usam janelas de contexto isoladas e retornam apenas resultados finais para otimizar o contexto da sessão principal.

## Resumo

- O Edit mode aplica diffs controlados em um working set curado pelo usuário, enquanto o Agent mode planeja, edita, executa comandos e itera sobre erros autonomamente.
- O Model Context Protocol (MCP) conecta o Copilot a ferramentas externas e fontes de dados na IDE, CLI, aplicativo desktop e sandboxes em nuvem, controlado por uma política organizacional/corporativa desligada por padrão.
- Sessões de agentes rastreiam trabalhos persistentes em várias etapas que podem ser direcionados, retomados ou paralelizados.
- Subagentes isolam pesquisas pesadas ou subtarefas paralelas em janelas de contexto separadas e não podem gerar novos subagentes.
