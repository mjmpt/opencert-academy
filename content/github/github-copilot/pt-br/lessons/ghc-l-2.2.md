---
id: ghc-l-2.2
exam: github-copilot
lang: pt-br
title: "Configuração, recursos e comandos da GitHub Copilot CLI"
summary: "Instale, autentique e opere a GitHub Copilot CLI no Linux, macOS e Windows usando subcomandos principais e fluxos personalizados."
---

## Cenário

Uma equipe de DevOps gerencia manifestos Kubernetes, pipelines de CI e scripts de implantação em bash principalmente via SSH e multiplexadores de terminal, em vez de trabalhar dentro de uma IDE gráfica. Eles pedem um guia padronizado de configuração para implantar a GitHub Copilot CLI nos laptops dos desenvolvedores (macOS, Windows PowerShell e Ubuntu Linux), autenticar de forma limpa, conectar custom instructions e servidores MCP e saber quais subcomandos da CLI substituem consultas manuais no terminal.

## O que você precisa saber

### O que é a GitHub Copilot CLI e como ela beneficia desenvolvedores

A GitHub Copilot CLI é um agente de codificação por IA autônomo e nativo de terminal (`copilot`) incluído em todos os planos do GitHub Copilot (incluindo Copilot Free, Student, Pro, Pro+, Max, Business e Enterprise, sujeito à política da organização ou empresa). Em vez de forçar engenheiros que trabalham pesado no terminal a alternar para um navegador ou IDE, a Copilot CLI roda diretamente no shell para responder a perguntas sobre a base de código, planejar implementações, editar arquivos, executar comandos de build e teste e interagir com issues e pull requests do GitHub.

Os principais benefícios incluem:

- **Zero troca de editor**: Funciona em shells Linux, Terminal do macOS, Windows PowerShell, WSL e por SSH ou terminais integrados de IDE.
- **Dois modelos de execução**: Suporta tanto **sessões interativas** conversacionais (`copilot`) quanto **automação programática** em chamada única (`copilot -p "..."`) para scripts e pipelines de CI.
- **Integração nativa com o GitHub e extensibilidade**: Conecta-se a custom instructions (`copilot init`), servidores MCP (`copilot mcp`), plugins (`copilot plugin`), agent skills (`copilot skill`) e fluxos dinâmicos (`copilot workflow run`).

### Pré-requisitos de plataforma e etapas de instalação

A Copilot CLI oferece suporte a Linux, macOS (macOS 14 ou posterior; Ventura 13.5+ em melhor esforço) e Windows (PowerShell 5.1 ou PowerShell mais recente, além de WSL). No Linux, são necessárias bibliotecas de tempo de execução do OpenSSL (`libssl` e `libcrypto` para OpenSSL 3 ou OpenSSL 1.1.1 correspondente). Se você recebe o Copilot por meio de uma organização ou empresa, o administrador deve manter a política **Copilot CLI** habilitada (observe que essa política é separada da política do aplicativo GitHub Copilot).

O GitHub oferece quatro métodos oficiais de instalação:

1. **npm (todas as plataformas, exige Node.js 22 ou posterior)**: `npm install -g @github/copilot` (se `~/.npmrc` definir `ignore-scripts=true`, sobrescreva com `npm_config_ignore_scripts=false npm install -g @github/copilot`).
2. **WinGet (Windows)**: `winget install GitHub.Copilot`.
3. **Homebrew (macOS e Linux)**: `brew install --cask copilot-cli`.
4. **Script de instalação (macOS e Linux)**: `curl -fsSL https://gh.io/copilot-install | bash` (ou `wget -qO- https://gh.io/copilot-install | bash`), com variáveis de ambiente opcionais `PREFIX` ou `VERSION`.

Para autenticar, execute `copilot login` no shell (com `--host HOST` opcional para ambientes GHE.com) ou digite `/login` dentro de uma sessão interativa para concluir o OAuth. Windows e macOS também oferecem suporte a login elegível via Microsoft Entra ou provedores de modelo personalizados (BYOK).

### Principais subcomandos da CLI e recursos interativos

Fora de uma sessão interativa, o binário `copilot` expõe subcomandos dedicados para configuração, personalização e atualizações:

- `copilot`: Inicia a interface interativa de terminal, que alterna via `Shift + Tab` entre três modos: **ask/execute mode** padrão, **plan mode** (analisa requisitos e constrói um plano antes de editar) e **Autopilot mode** (executa tarefas em várias etapas de forma autônoma).
- `copilot config [KEY] [VALUE]`: Lê ou atualiza configurações da CLI de maneira não interativa.
- `copilot init`: Gera custom instructions do Copilot adaptadas ao repositório atual.
- `copilot mcp`: Gerencia configurações de servidores Model Context Protocol a partir da linha de comando.
- `copilot plugin` e `copilot skill`: Lista, instala, habilita, desabilita ou remove plugins e agent skills.
- `copilot completion SHELL`: Imprime scripts de autocompletar por tabulação para `bash`, `zsh` ou `fish`.
- `copilot update` / `copilot version`: Atualiza o binário ou verifica o status da versão.
- `copilot app`: Abre diretamente o diretório atual em uma nova sessão no aplicativo desktop do GitHub Copilot.
- `copilot help [TOPIC]`: Exibe ajuda focada para `billing`, `config`, `commands`, `environment`, `logging`, `monitoring`, `permissions`, `providers` e `sandbox`.

| Instalação / comando | Plataforma ou escopo alvo | Finalidade principal |
| --- | --- | --- |
| `npm install -g @github/copilot` | Linux, macOS, Windows (Node.js 22+) | Instalação multiplataforma via npm |
| `winget install GitHub.Copilot` | Windows | Instalação nativa de pacote no Windows |
| `brew install --cask copilot-cli` | macOS e Linux | Instalação via cask do Homebrew |
| `curl -fsSL https://gh.io/copilot-install \| bash` | macOS e Linux | Instalador oficial em shell (suporta `PREFIX` e `VERSION`) |
| `copilot login` / `/login` | Todas as plataformas | Autenticação OAuth (`--host` para GHE.com) |
| `copilot init` | Raiz do repositório | Estrutura custom instructions do repositório |
| `copilot mcp` | Ambiente da CLI | Configura ferramentas MCP externas e fontes de dados |

## Como funciona na prática

Percorra uma configuração completa de desenvolvedor no Linux/macOS e a integração inicial do repositório pelo terminal:

```sh
# 1. Install GitHub Copilot CLI via the official script or npm
curl -fsSL https://gh.io/copilot-install | bash

# 2. Verify installation and enable bash tab completion
copilot version
copilot completion bash >> ~/.bashrc

# 3. Authenticate with GitHub via OAuth
copilot login

# 4. Initialize repository custom instructions and inspect CLI settings
cd ~/repos/platform-infra
copilot init
copilot config
```

Após autenticar, inspecione os tópicos de ajuda antes de iniciar automações da equipe:

```sh
# Review permission rules and sandbox controls
copilot help permissions
copilot help sandbox

# Check configured custom instructions and MCP servers in the repo
copilot instruction
copilot mcp
```

Executar `copilot instruction` lista todas as fontes de custom instructions descobertas para o diretório de trabalho atual (nível de usuário, `.github/copilot-instructions.md` e regras específicas de caminho), confirmando que as sessões de terminal seguem exatamente os mesmos padrões da IDE.

## Armadilhas comuns

- **Instalar com Node.js anterior à versão 22 ou scripts do npm bloqueados**: Usar `npm install -g @github/copilot` em um runtime Node antigo ou com `ignore-scripts=true` em `~/.npmrc` quebra a instalação, a menos que seja corrigido.
- **Confundir a política do Copilot CLI com a política do aplicativo GitHub Copilot**: As organizações controlam `Copilot CLI` e `The GitHub Copilot app` com políticas separadas; habilitar uma não habilita automaticamente a outra.
- **Ignorar dependências de runtime do OpenSSL no Linux**: A falta de pacotes `libssl`/`libcrypto` em contêineres Linux mínimos impede o binário da CLI de iniciar.
- **Usar login com Microsoft Entra no Linux**: A autenticação com Microsoft Entra para a Copilot CLI tem suporte apenas no Windows e no macOS; ambientes Linux usam OAuth do GitHub ou caminhos de token/provedor compatíveis.
- **Ignorar `copilot help permissions` antes de rodar scripts**: Deixar de configurar ou entender regras de aprovação de ferramentas gera prompts interativos inesperados ou automação bloqueada em scripts.

## Foco do exame

- Definir a GitHub Copilot CLI e distinguir seu modo interativo (`copilot` com modos ask/execute, plan e Autopilot) de seu modo programático (`copilot -p`).
- Conhecer os caminhos oficiais de instalação (`npm install -g @github/copilot` exigindo Node.js 22+, `winget install GitHub.Copilot`, `brew install --cask copilot-cli` e o script `gh.io/copilot-install`) e o pré-requisito de OpenSSL no Linux.
- Associar subcomandos da CLI (`copilot login`, `copilot init`, `copilot config`, `copilot mcp`, `copilot plugin`, `copilot skill`, `copilot update`) às suas tarefas.
- Reconhecer que administradores de organização ou empresa podem desabilitar a Copilot CLI de forma independente via política.

## Resumo

- A GitHub Copilot CLI leva codificação agêntica, exploração de código e execução de tarefas do GitHub diretamente para terminais Linux, macOS e Windows.
- A instalação funciona via npm (Node.js 22+), WinGet, Homebrew ou o script oficial de instalação, seguida por `copilot login`.
- Os principais subcomandos gerenciam configuração (`config`), custom instructions (`init`, `instruction`), servidores MCP (`mcp`), plugins (`plugin`), skills (`skill`) e atualizações (`update`).
- O modo interativo oferece suporte aos modos ask/execute, plan e Autopilot alternados com `Shift + Tab`, enquanto o modo programático atende a scripts não interativos.
