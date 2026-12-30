---
id: ghs-l-1.1
exam: github-advanced-security
lang: pt-br
title: "Suítes do GitHub Security, níveis de licenciamento e arquitetura de varredura"
summary: "Diferencie recursos básicos dos planos do GitHub do GitHub Secret Protection e do GitHub Code Security, entenda o licenciamento por active committer e mapeie onde as cargas de varredura são executadas."
---

:::brief Revisão de compras e auditoria na segunda-feira de manhã
Um diretor de engenharia de uma fintech está migrando 180 repositórios privados e 12 repositórios públicos de SDK para o GitHub Enterprise Cloud. A área financeira quer limitar as licenças pagas adicionais apenas às equipes que realmente precisam de bloqueio de segredos e análise com CodeQL, enquanto a área de conformidade presume que todos os recursos da aba Security estejam incluídos automaticamente no preço base do assento Enterprise. Antes de atribuir repositórios às configurações de segurança, você precisa separar o que executa em qualquer plano do GitHub daquilo que exige GitHub Secret Protection ou GitHub Code Security.
:::

## Como o GitHub empacota os recursos de segurança

O GitHub divide seu catálogo de segurança em três níveis: recursos básicos incluídos em todo plano do GitHub, **GitHub Secret Protection** e **GitHub Code Security**. Historicamente, as organizações compravam uma única licença agrupada chamada GitHub Advanced Security (GHAS). No empacotamento atual do produto, o GitHub separa a segurança de segredos e a segurança de código de aplicação em dois produtos independentes disponíveis para organizações GitHub Team e GitHub Enterprise Cloud, mantendo diversos recursos de varredura sem custo para repositórios públicos no GitHub.com.

Entender a fronteira entre recursos básicos e suítes pagas evita erros de arquitetura durante o onboarding de repositórios. Recursos básicos como políticas de segurança `SECURITY.md`, o **dependency graph** (grafo de dependências), **Dependabot alerts**, **Dependabot security updates** e **Dependabot version updates** funcionam em todos os planos do GitHub, inclusive em repositórios privados no GitHub Free, GitHub Team e GitHub Enterprise. Você não precisa comprar nenhum dos produtos pagos do Advanced Security para receber alertas de vulnerabilidade do Dependabot nem pull requests automatizados de atualização de segurança.

O **GitHub Secret Protection** cobre prevenção e detecção de vazamento de credenciais para repositórios privados e internos. Ele fornece secret scanning em todo o histórico do Git, issues, pull requests, discussões e wikis, além de push protection, verificações de validade de parceiros, detecção de padrões genéricos, detecção de segredos assistida por IA, padrões regex personalizados e fluxos de delegated bypass. O **GitHub Code Security** cobre descoberta de vulnerabilidades e imposição na cadeia de suprimentos, incluindo varredura de código com CodeQL, upload de arquivos SARIF de terceiros, Copilot Autofix para alertas de code scanning, **dependency review** em pull requests e recursos premium do Dependabot como regras personalizadas de auto-triage.

| Recurso | Todos os planos do GitHub (públicos e privados) | Repositórios públicos no GitHub.com (grátis) | GitHub Secret Protection | GitHub Code Security |
|---|---|---|---|---|
| **Política de segurança (`SECURITY.md`) e advisories** | Incluído | Incluído | Incluído | Incluído |
| **Dependency graph e Dependabot alerts** | Incluído | Incluído | Incluído | Incluído |
| **Dependabot security updates e version updates** | Incluído | Incluído | Incluído | Incluído |
| **Alertas de secret scanning e push protection** | Apenas público | Incluído | Incluído (privado/interno) | Não incluído |
| **Padrões secretos personalizados e delegated bypass** | Público (limitado) / Orgs pagas | Parcial | Incluído | Não incluído |
| **CodeQL code scanning e upload SARIF** | Apenas público | Incluído | Não incluído | Incluído (privado/interno) |
| **Dependency review e bloqueio em PR** | Apenas público | Incluído | Não incluído | Incluído (privado/interno) |
| **Painéis e campanhas no Security Overview** | Apenas avaliação de risco | N/A | Visões e campanhas de segredos | Visões e campanhas de código e cadeia de suprimentos |

:::exam-lens Reconhecendo os limites de cada produto na GH-500
Cenários da prova frequentemente testam se um requisito exige **GitHub Secret Protection**, **GitHub Code Security** ou nenhuma licença adicional. Se um repositório privado precisa apenas de alertas de vulnerabilidade em dependências e atualizações automáticas de versão, o Dependabot básico resolve em qualquer plano. Se uma equipe quer verificações de dependency review em pull requests, SAST com CodeQL ou ingestão de SARIF em um repositório privado, ela precisa do **GitHub Code Security**. Bloquear tokens hardcoded antes que cheguem a uma branch privada exige o **GitHub Secret Protection**.
:::

## Visibilidade do repositório e mecânica de licenciamento

A visibilidade do repositório altera diretamente o que fica habilitado e o que consome uma licença paga. No GitHub.com, repositórios públicos recebem análise do CodeQL, dependency review e alertas de secret scanning sem consumir assentos pagos adicionais. Além disso, o GitHub executa automaticamente a varredura de segredos de parceiros em todos os repositórios públicos e gists públicos para notificar provedores de credenciais quando chaves vazam publicamente, e os usuários contam com push protection habilitado por padrão para seus pushes pessoais em repositórios públicos.

Para repositórios privados e internos dentro de uma organização no GitHub Team ou GitHub Enterprise Cloud, o GitHub cobra o **GitHub Secret Protection** e o **GitHub Code Security** por **active committer** (committer ativo). Um active committer é um usuário que criou um commit enviado por push para pelo menos um repositório com esse produto habilitado durante os últimos 90 dias. Um único desenvolvedor que envia commits para dez repositórios protegidos na mesma empresa consome apenas uma licença para cada produto habilitado que utilizar. Por outro lado, arquivar ou desabilitar o recurso em um repositório impede que novos commits contem para o total de active committers após o vencimento da janela deslizante de 90 dias, enquanto revisores somente leitura, comentaristas de issues e security managers que inspecionam alertas sem enviar código por push não consomem assentos de committer.

Organizações também podem executar gratuitamente um **Secret risk assessment** (avaliação de risco de segredos) na aba Security da organização antes de comprar licenças. Essa avaliação analisa os repositórios acessíveis e relata o volume de segredos históricos expostos sem habilitar push protection contínuo ou fluxos de alertas, fornecendo à liderança evidências concretas para o orçamento de licenças.

:::warning Surpresa de licenciamento com bots e múltiplos aliases de e-mail
A medição de active committers rastreia endereços de e-mail únicos de autores de commits Git vinculados a contas do GitHub (ou e-mails de commit não vinculados ao contar assentos corporativos). Bots automatizados de CI que enviam bumps de versão com e-mails de autor separados, ou desenvolvedores que fazem push usando endereços de e-mail pessoais não verificados na configuração local do Git, podem inflar o consumo de active committers se não estiverem mapeados para suas contas de usuário do GitHub ou consolidados.
:::

## Onde os motores de varredura são executados

Nem todos os recursos do GHAS executam no mesmo ambiente computacional. Separar **varreduras de serviço gerenciadas pelo GitHub** de **jobs de CI executados em runners** explica por que alguns recursos começam a funcionar segundos após ativar uma opção, enquanto outros exigem minutos de workflow e ferramentas de build.

1. **Serviços de plataforma hospedados pelo GitHub**: O analisador do dependency graph, a correspondência de Dependabot alerts com o GitHub Advisory Database, a criação de pull requests do Dependabot, o secret scanning em commits e superfícies não relacionadas a código (issues, PRs, wikis, discussões) e as verificações pre-receive de push protection executam diretamente na infraestrutura gerenciada pelo GitHub. O push protection avalia objetos Git recebidos de forma síncrona durante `git push` antes de atualizar referências remotas, portanto não adiciona tempo de espera de workflow do GitHub Actions e não requer nenhum arquivo `.github/workflows/*.yml`.
2. **GitHub Actions e runners externos de CI**: O **CodeQL code scanning** (tanto default setup quanto advanced setup), ferramentas de análise estática de terceiros que emitem arquivos **SARIF**, a **Dependency Review Action** (`actions/dependency-review-action`) e snapshots da **Dependency Submission API** em tempo de build executam dentro de runners de CI. Linguagens compiladas como Java, C#, C/C++, Go e Swift frequentemente exigem uma etapa completa de build durante a análise do CodeQL para que o extrator rastreie chamadas do compilador, o que consome minutos do Actions ou capacidade de self-hosted runners.

:::predict Preveja antes de conferir: uma organização habilita o GitHub Secret Protection em um monorepo privado, e um desenvolvedor pergunta por que nenhum arquivo `.github/workflows/` apareceu e se a varredura vai consumir os minutos mensais de runners do GitHub Actions. Qual é a resposta precisa?
O secret scanning e o push protection executam como **serviços da plataforma GitHub**, não como workflows do GitHub Actions. Nenhum arquivo YAML de workflow é necessário, e as verificações de secret scanning ou push protection consomem zero minutos do GitHub Actions. Em contraste, habilitar o default ou advanced setup do CodeQL ou a Dependency Review Action executa jobs em runners do GitHub Actions (ou CI externo) e consome capacidade de runner.
:::

## Inspecionando o status de segurança com a GitHub CLI

Administradores auditam visibilidade de repositórios, recursos do plano e habilitação atual de segurança de forma programática usando a CLI `gh` e a REST API antes de aplicar políticas em toda a organização. Os comandos abaixo inspecionam as configurações de segurança de um repositório da organização e atualizam a configuração de um único repositório.

```bash
# Inspect security_and_analysis status for a repository
gh api repos/octo-fintech/payments-api \
  --jq '{visibility: .visibility, security_and_analysis: .security_and_analysis}'

# Check whether vulnerability alerts (Dependabot alerts) are active (HTTP 204 = enabled, 404 = disabled)
gh api -i repos/octo-fintech/payments-api/vulnerability-alerts

# Enable secret scanning and push protection on a private repository via REST API
gh api --method PATCH repos/octo-fintech/payments-api \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled'
```

Na resposta JSON de `repos/{owner}/{repo}`, o objeto `security_and_analysis` expõe chaves individuais como `secret_scanning`, `secret_scanning_push_protection`, `secret_scanning_non_provider_patterns`, `secret_scanning_ai_detection` e `dependabot_security_updates`. Observe que `vulnerability-alerts` utiliza um endpoint dedicado separado que retorna `204 No Content` quando habilitado porque os Dependabot alerts pertencem ao nível básico da plataforma, e não a um produto pago do Advanced Security.

## Resolvendo a revisão de compras da segunda-feira

Aplicar essa arquitetura à migração da fintech entrega às áreas financeira e de conformidade um plano de implantação limpo:

- **12 repositórios públicos de SDK**: Deixe sem licenças pagas atribuídas, pois repositórios públicos no GitHub.com recebem CodeQL, dependency review e secret scanning sem custo adicional.
- **Todos os 180 repositórios privados**: Habilite os recursos básicos Dependabot alerts e Dependabot security updates em toda a organização sem custo extra de licença.
- **Repositórios privados que guardam chaves de nuvem, tokens de pagamento ou código regulado**: Aplique o **GitHub Secret Protection** para barrar credenciais hardcoded no momento do push e o **GitHub Code Security** onde as equipes precisam de SAST com CodeQL e portões de dependency review em pull requests.
- **Planejamento de capacidade de runners**: Orce minutos do GitHub Actions ou self-hosted runners especificamente para builds do CodeQL e verificações da `dependency-review-action`, contando com a infraestrutura nativa da plataforma GitHub para push protection, secret scanning e Dependabot alerts.
