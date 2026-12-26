---
id: ghc-l-2.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.1
lang: pt-br
title: Configurando exclusões de conteúdo na IDE e nas configurações do repositório
summary: Configure exclusões de conteúdo de repositório e organização usando padrões fnmatch, verifique indicadores de status na IDE e entenda
  os limites da exclusão.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/content-exclusion
  title: Content exclusion for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - inline suggestions will not be available
  - filesystem security boundary
  - third-party mcp servers
- url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
  title: Excluding content from GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - fnmatch
  - paths to exclude in this repository
  - repositories owned by an organization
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
Uma equipe de engenharia de serviços financeiros armazena overrides de estado do Terraform de produção, mapeamentos de conformidade específicos de clientes e configurações legadas de assinatura dentro de um repositório pertencente a uma organização. A equipe de segurança exige que o GitHub Copilot nunca leia esses arquivos ao gerar inline completions, respostas no chat ou revisões de código em pull requests. Um desenvolvedor pergunta se criar um arquivo `.copilotignore` no repositório já resolve, e outro relata que o Copilot ainda mostra dicas de tipo derivadas de um arquivo excluído no VS Code. Você precisa configurar as exclusões corretamente e explicar como elas funcionam na IDE.
:::

## O que você precisa saber

### Onde as exclusões de conteúdo são configuradas e quem as controla

A exclusão de conteúdo é um recurso do **Copilot Business** e do **Copilot Enterprise** (não disponível nos planos individuais Free, Pro, Pro+ ou Max). As exclusões são configuradas no GitHub.com em vez de um dotfile avulso no repositório:

- **Exclusões no nível do repositório**: Configuradas por administradores do repositório em **Repository Settings > Copilot > Content exclusion**. Exclusões de repositório aplicam-se apenas a repositórios pertencentes a uma organização com o Copilot habilitado, nunca a repositórios pessoais, e afetam todos os usuários do Copilot que trabalham naquele repositório.
- **Exclusões no nível da organização**: Configuradas por proprietários da organização em **Organization Settings > Copilot > Content exclusion**. Regras da organização aplicam-se a todo usuário que recebe um assento do Copilot dessa organização, mesmo entre repositórios onde trabalhe. Exclusões herdadas da organização ou da empresa aparecem em caixas cinzas somente leitura na página Content exclusion do repositório e não podem ser removidas por administradores do repositório.

Como as exclusões usam padrões de caminho no estilo `fnmatch` (sem diferenciação entre maiúsculas e minúsculas) armazenados nas configurações do GitHub, as equipes gerenciam essas regras centralmente com visibilidade de auditoria em vez de depender de desenvolvedores mantendo arquivos locais de ignore. As alterações podem levar até cerca de 30 minutos para se propagar para sessões ativas da IDE.

### Como as exclusões de conteúdo se comportam dentro da IDE

Quando um desenvolvedor abre um arquivo que corresponde a uma regra de exclusão de conteúdo em uma IDE compatível (VS Code, Visual Studio, IDEs JetBrains, Xcode, Eclipse ou ao usar Copilot CLI, o aplicativo Copilot ou Copilot na nuvem):

1. **Inline suggestions são suprimidas** durante a edição do arquivo excluído.
2. **Conteúdo excluído é retido do contexto** para inline suggestions em *outros* arquivos abertos (normalmente o Copilot lê abas adjacentes abertas para obter contexto; abas excluídas são ignoradas).
3. **Copilot Chat e agentes excluem o arquivo** das respostas e leituras por ferramentas dentro das ferramentas do Copilot controladas pelo GitHub.
4. **Copilot code review pula o arquivo** durante revisões de pull requests no GitHub.com.
5. **Indicador visual na IDE**: O ícone do Copilot na barra de status exibe uma barra diagonal atravessada sempre que o arquivo ativo está excluído. Passar o mouse sobre o ícone exibe uma dica explicando qual regra de repositório ou organização causou a exclusão.

Observe que alguns editores legados ou leves, como Vim/Neovim e Azure Data Studio, não oferecem suporte à aplicação de exclusão de conteúdo.

### Limites e restrições cruciais

O exame GH-300 testa especificamente o que as exclusões de conteúdo *não podem* garantir:

- **Não é uma fronteira de segurança do sistema de arquivos**: A exclusão de conteúdo é uma proteção de aplicação dentro dos clientes do Copilot controlados pelo GitHub, não um controle de acesso do sistema operacional ou cofre de segredos. Usuários que não devem ler um arquivo precisam ser restringidos por permissões de repositório ou permissões do SO.
- **Vazamento semântico indireto na IDE**: O servidor de linguagem de uma IDE (IntelliSense, Pylance, servidor TypeScript) pode extrair tipos de símbolos, docstrings ou assinaturas de hover de um arquivo excluído e exibi-los indiretamente como metadados quando o desenvolvedor trabalha em um arquivo não excluído.
- **Servidores MCP e ferramentas de terceiros**: Servidores Model Context Protocol de terceiros ou clientes que não são do GitHub não têm garantia de respeitar as exclusões de conteúdo do GitHub Copilot.
- **Acesso indireto por comandos/scripts de agentes**: Quando um agente da IDE, a Copilot CLI ou o aplicativo Copilot executa comandos de shell, o Copilot bloqueia leituras diretas de ferramentas e verifica caminhos de arquivo identificáveis em comandos antes da execução, mas scripts complexos ou comandos encadeados ainda podem ler arquivos locais indiretamente, a menos que o sandboxing do SO ou a estrutura do repositório separe os segredos.

| Escopo / aspecto | Exclusão no nível do repositório | Exclusão no nível da organização |
| --- | --- | --- |
| Configurado por | Administrador do repositório | Proprietário da organização |
| Aplica-se a | Repositório da organização para todos os usuários do Copilot nele | Todos os usuários com assento do Copilot da organização |
| Cobre repositórios pessoais? | Não (mesmo que o usuário tenha assento atribuído pela org) | Sim, para usuários cujo assento vem dessa org |
| Admin do repositório pode sobrescrever? | Sim, para regras definidas no repositório | Não; regras herdadas da org ficam somente leitura nas configs do repo |
| Requisito de plano | Copilot Business ou Copilot Enterprise | Copilot Business ou Copilot Enterprise |

## Como funciona na prática

Para proteger os caminhos sensíveis da equipe financeira, configure exclusões usando notação `fnmatch` nas configurações do GitHub em vez de um arquivo local de ignore sem suporte.

Em **Repository Settings > Copilot > Content exclusion**, insira um padrão entre aspas por linha em **Paths to exclude in this repository** (comentários começam com `#`):

```yaml
# Exclude all Terraform state and override files anywhere in the repo
- "*.tfstate"
- "*.tfstate.*"
- "override.tf"

# Exclude everything under /infra/secrets/ and /compliance/mappings/
- "/infra/secrets/**"
- "/compliance/mappings/**"

# Exclude any file whose name starts with secret
- "secret*"
```

Aguarde a sincronização da política (ou recarregue a janela da IDE / reinicie a sessão do Copilot) e verifique a aplicação no VS Code ou JetBrains:

1. Abra `/infra/secrets/prod.tfvars`.
2. Inspecione a barra de status inferior: confirme que o ícone do Copilot mostra uma barra diagonal.
3. Passe o mouse sobre o ícone cortado para verificar se a dica nomeia a política de exclusão do repositório ou da organização.
4. Abra um arquivo não excluído, como `src/billing.ts`, ao lado da aba excluída e teste um prompt no Chat perguntando sobre valores dentro de `prod.tfvars` para confirmar que o Copilot não consegue acessar o conteúdo daquele arquivo.

Se credenciais sensíveis ficarem em arquivos `.env` ou keystores, combine exclusões de conteúdo com `.gitignore`, GitHub push protection e gerenciadores de segredos para que dados sensíveis nunca entrem no controle de versão.

### Verificar uma exclusão sem tratá-la como controle de acesso

Uma regra de exclusão só é útil quando o padrão corresponde ao caminho pretendido do repositório e a superfície ativa do Copilot respeita a regra. Comece confirmando se a regra é do repositório ou herdada de uma organização, e identifique o administrador que pode alterá-la. Depois, compare o caminho literal do arquivo com o padrão configurado. Um padrão amplo pode excluir mais arquivos do que o pretendido; um padrão restrito pode deixar um arquivo de segredos vizinho dentro do escopo. Revise a lista resultante com o responsável por segurança em vez de adivinhar apenas pelo nome do arquivo.

Depois de uma alteração de política, aguarde o período de propagação documentado e atualize a sessão do IDE se necessário. Abra um arquivo excluído e inspecione o indicador de status do Copilot e a dica explicativa. Em seguida, faça uma pergunta inofensiva em um arquivo não excluído cuja resposta exigiria o conteúdo excluído. O comportamento esperado é que o Copilot não use o arquivo excluído como contexto. Não coloque um segredo real no prompt de teste. Um teste negativo deve verificar o limite sem copiar o valor sensível para outro local.

Mantenha a limitação visível para os desenvolvedores. A exclusão de conteúdo não impede que um usuário autorizado ou um processo leia um arquivo pelo sistema de arquivos. Também não garante que ferramentas de terceiros ou todos os recursos semânticos do IDE omitam metadados indiretos. Uma pessoa que não deve ver um arquivo precisa de permissões de repositório ou do sistema operacional que neguem acesso. Credenciais devem ficar em um gerenciador de segredos aprovado e ser removidas do controle de código-fonte se tiverem sido commitadas.

Para agentes e scripts, use um ambiente isolado ou um limite de permissões separado quando um processo local não puder ler arquivos protegidos. Regras de exclusão não são motivo seguro para conceder permissões amplas de shell, caminhos ou URLs. Antes de encerrar o ticket, registre o padrão configurado, o administrador responsável, o caminho do arquivo de teste, o resultado do indicador do IDE e qualquer limite conhecido que a equipe precise comunicar. Assim, o controle pode ser revisado sem registrar o conteúdo protegido.

:::predict Evidência: a política da organização exclui `/infra/secrets/**`, o IDE não mostra indicador de exclusão em `infra/secrets/prod.tfvars` e o responsável pelo repositório pergunta se um arquivo local de exclusão pode substituir a política. O que deve ser verificado primeiro?
Resposta: verifique o padrão de caminho e a configuração herdada da organização ou do repositório nas configurações do GitHub, aguarde a propagação da política e atualize o IDE; depois, inspecione o indicador de status. Um arquivo local de exclusão não é o controle configurado.
:::

:::warning Armadilhas comuns
- **Criar um arquivo `.copilotignore` esperando aplicação pelo GitHub**: A exclusão de conteúdo do GitHub Copilot é configurada nas configurações de repositório, organização ou empresa do GitHub, não por um arquivo `.copilotignore` avulso.
- **Tentar configurar exclusões de repositório em um repositório pessoal**: A exclusão de conteúdo em nível de repositório só funciona em repositórios pertencentes a uma organização com o Copilot habilitado.
- **Presumir que arquivos excluídos bloqueiam servidores MCP de terceiros**: Ferramentas MCP de terceiros rodam fora das garantias de exclusão de conteúdo do GitHub; restrinja registros e servidores MCP separadamente.
- **Deixar segredos em um arquivo excluído no disco ao rodar agentes com acesso amplo ao shell**: Um comando de shell executado por um agente pode inspecionar diretórios locais indiretamente, a menos que esteja em sandbox ou fora do workspace.
- **Esquecer que servidores de linguagem da IDE ainda analisam arquivos excluídos**: Definições de tipo e metadados de hover de um arquivo excluído podem vazar indiretamente quando referenciados por arquivos não excluídos.
:::

:::exam-lens Foco do exame
- Saber que a exclusão de conteúdo exige Copilot Business ou Copilot Enterprise e é configurada nas configurações do GitHub usando padrões `fnmatch` sem distinção de maiúsculas e minúsculas.
- Distinguir exclusões em nível de repositório (repositórios da organização, todos os usuários do Copilot naquele repositório) de exclusões em nível de organização (todos os detentores de assento do Copilot da organização, não sobrescrevíveis por admins do repositório).
- Identificar os quatro efeitos da exclusão (sem inline completions no arquivo, excluído do contexto de outros arquivos, excluído de leituras por chat/ferramentas de agente, ignorado pelo Copilot code review) e o indicador de barra diagonal na barra de status da IDE.
- Explicar por que exclusões de conteúdo não são uma fronteira de segurança do SO ou do sistema de arquivos (informações indiretas de tipo/hover na IDE, servidores MCP de terceiros, editores sem suporte como Vim/Neovim).
:::

## Resumo

- Exclusões de conteúdo instruem o GitHub Copilot a ignorar arquivos correspondentes em inline suggestions, contexto entre arquivos, chat, agentes e Copilot code review.
- As regras usam padrões de caminho `fnmatch` sem distinção de maiúsculas e minúsculas nas configurações do repositório ou da organização nos planos Copilot Business e Enterprise.
- IDEs compatíveis exibem uma barra diagonal sobre o ícone de status do Copilot e mostram a política aplicável ao passar o mouse.
- A exclusão de conteúdo é uma proteção, não uma fronteira de segurança; combine-a com permissões de repositório, gerenciadores de segredos e governança de MCP.
