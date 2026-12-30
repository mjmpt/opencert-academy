---
id: ghs-l-2.1
exam: github-advanced-security
lang: pt-br
title: "Habilitando e configurando o GitHub Secret Protection em repositórios e organizações"
summary: "Implante o GitHub Secret Protection nos níveis de repositório, organização e empresa, entenda a cobertura de varredura no histórico do Git e em superfícies fora de código, e diferencie padrões de parceiros, genéricos e detectados por IA."
---

:::brief Análise pós-incidente sobre proliferação oculta de credenciais
Uma equipe de plataforma corporativa migrou 90 repositórios legados de um servidor Git interno para o GitHub Enterprise Cloud. Os desenvolvedores já haviam limpado os arquivos `.env` da branch padrão `main`, então a liderança assumiu que nenhum segredo permanecia exposto. Duas semanas depois, um **Secret risk assessment** gratuito revelou 34 tokens de nuvem hardcoded dentro de branches antigas de release, descrições de pull requests fechados e uma wiki de repositório sem manutenção. Habilitar a proteção de segredos apenas na `main` ou somente para novos commits teria deixado cada vazamento histórico sem detecção.
:::

## O que o GitHub Secret Protection analisa

O **GitHub Secret Protection** (anteriormente empacotado dentro do GitHub Advanced Security como secret scanning) detecta credenciais hardcoded em repositórios antes que invasores possam coletá-las. Diferente de analisadores estáticos de código que inspecionam apenas o snapshot mais recente dos arquivos-fonte na branch padrão, o secret scanning avalia **todo o histórico do Git de um repositório em todas as branches**, além de superfícies de colaboração fora do código onde engenheiros costumam colar trechos de configuração durante depuração de incidentes:

- **Histórico de commits do Git em todas as branches e tags**: Avalia tanto branches de feature ativas quanto commits órfãos ou já mesclados.
- **Issues**: Títulos, descrições e comentários em issues abertas e fechadas historicamente.
- **Pull requests**: Títulos, descrições e comentários de revisão.
- **GitHub Discussions e Wikis**: Páginas Markdown e threads de discussão onde instruções de configuração frequentemente trazem tokens de exemplo.
- **Secret gists**: Avaliados pelas proteções de secret scanning público/de parceiros quando aplicável.

Quando o GitHub adiciona um novo padrão secreto de parceiro ou genérico ao seu catálogo de detectores, ele revarre periodicamente os repositórios habilitados de forma automática para que commits antigos sejam verificados contra formatos de credenciais recém-suportados sem disparos manuais. Repositórios públicos no GitHub.com também participam automaticamente do **partner secret scanning**, em que o GitHub analisa commits, gists e artefatos públicos e notifica diretamente o parceiro de nuvem ou SaaS emissor para que tokens públicos comprometidos sejam revogados rapidamente. Em repositórios privados e internos, o Secret Protection exibe esses achados diretamente aos administradores do repositório e security managers sem enviar código de repositório privado externamente.

## Padrões de parceiros, padrões genéricos e detecção por IA

O Secret Protection combina múltiplas camadas complementares de detecção em vez de depender de uma única tabela regex. Cada família de padrões equilibra precisão, taxa de falsos positivos e suporte do provedor:

| Categoria de padrão | Como os padrões são definidos | Credenciais típicas detectadas | Notas de disponibilidade e habilitação |
|---|---|---|---|
| **Padrões de parceiros (Partner patterns)** | Criados com provedores de nuvem e SaaS no programa de parceiros de secret scanning do GitHub | Chaves AWS, tokens Azure, PATs do GitHub, chaves Stripe, tokens Slack, tokens npm | Habilitados automaticamente com Secret Protection; suporta alertas a parceiros em repos públicos e verificações de validade para parceiros participantes |
| **Padrões genéricos (não provedor)** | Formatos de alta entropia ou estruturados não ligados a um único fabricante | Chaves privadas (RSA, EC, SSH), strings de conexão de banco, bearer tokens | Exige habilitar a varredura de padrões não provedores/genéricos na configuração de segurança do repositório ou organização |
| **Segredos detectados por IA** | Classificador apoiado pelo Copilot que detecta senhas não estruturadas e segredos arbitrários | Senhas genéricas, strings bearer internas sem prefixos fixos | Opção opt-in nas configurações do Secret Protection para organizações com Secret Protection |
| **Padrões personalizados** | Regras regex de organização, repositório ou empresa definidas pela sua equipe | Tokens de serviço internos, chaves de API proprietárias, prefixos JWT customizados | Configurados manualmente ou rascunhados com apoio de regex do Copilot; testados com dry runs antes de gerar alertas |

:::exam-lens Separando alertas a parceiros do Secret Protection privado
Na GH-500, lembre-se da distinção entre **varredura de parceiros em repositórios públicos** e **GitHub Secret Protection para repositórios privados e internos**. O GitHub analisa repositórios públicos e gists públicos automaticamente para notificar **parceiros** (avisando o provedor de nuvem para que ele possa revogar ou alertar o cliente) mesmo sem licença paga. Alertas para usuários em repositórios públicos também são gratuitos, enquanto analisar repositórios privados e internos com alertas ao usuário, padrões genéricos, detecção por IA, padrões personalizados e delegated bypass exige o **GitHub Secret Protection**.
:::

## Habilitando o Secret Protection em escala de repositório e organização

Você pode habilitar o Secret Protection em um repositório individual ou governar centenas de repositórios de forma consistente por meio de **Security configurations** no nível da organização:

1. **Nível de repositório**: Acesse a aba **Settings** do repositório, abra **Security and quality** (ou **Code security** conforme a visualização da interface) e depois **Advanced Security**, habilitando **Secret Protection** (e opcionalmente **Push protection**, **Generic/non-provider patterns** e **AI-detected secret scanning**).
2. **Organization Security Configurations**: Em **Settings** -> **Advanced Security** -> **Configurations** na organização, administradores podem aplicar a configuração recomendada pelo GitHub (**GitHub-recommended**) ou criar uma **Custom security configuration**. Uma configuração personalizada define estados exatos (`Enabled`, `Disabled` ou `Not set`) para Secret Protection, Push Protection, Validity checks, Generic patterns e AI detection, além de definir se a configuração se aplica automaticamente como padrão para **todos os repositórios recém-criados** ou apenas para repositórios públicos, privados ou internos selecionados.
3. **Secret risk assessment (auditoria pré-compra ou pré-implantação)**: Antes de ativar alertas em toda a organização, organization owners ou security managers no GitHub Team ou Enterprise podem abrir a aba **Security and quality** da organização -> **Assessments** -> **Scan your organization** para gerar um relatório gratuito quantificando segredos expostos entre os repositórios.

:::warning Habilitando alertas sem impor política em novos repositórios
Ativar o Secret Protection um repositório por vez cria lacunas de cobertura sempre que um desenvolvedor cria um novo repositório de microsserviço na sexta-feira à tarde. Sempre vincule uma **Security configuration** padrão para novos repositórios privados e internos nas configurações da organização e marque definições críticas como **Enforced** caso administradores de repositório não devam desabilitá-las localmente.
:::

## Configurando o Secret Protection com a GitHub CLI e REST API

Equipes de engenharia de plataforma automatizam o onboarding de repositórios e verificam desvios de configuração entre repositórios usando `gh api`. Observe que desabilitar e reabilitar opções pela REST API respeita as regras de imposição da organização: se uma security configuration da organização impõe o Secret Protection, um administrador do repositório não consegue desligá-lo localmente.

```bash
# Enable Secret Protection, push protection, non-provider patterns, and AI detection on one repository
gh api --method PATCH repos/octo-platform/billing-service \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_non_provider_patterns][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_ai_detection][status]=enabled'

# Audit all repositories in an organization where secret scanning is currently disabled
gh api --paginate orgs/octo-platform/repos \
  --jq '.[] | select(.archived == false and .security_and_analysis.secret_scanning.status != "enabled") | {name: .name, visibility: .visibility, secret_scanning: .security_and_analysis.secret_scanning.status}'
```

Ao consultar `orgs/{org}/repos`, filtrar `.archived == false` mantém as listas de remediação focadas nos repositórios em desenvolvimento ativo, embora ainda seja necessário analisar repositórios arquivados uma vez durante a migração caso eles guardem credenciais ativas de produção.

:::predict Preveja antes de conferir: sua organização cria uma custom security configuration habilitando Secret Protection e a define como padrão para novos repositórios privados, mas deixa **Non-provider patterns** como `Not set`. O que acontece quando um desenvolvedor faz commit de uma chave privada RSA sem prefixo (`-----BEGIN RSA PRIVATE KEY-----`) em um repositório privado recém-criado?
Como **Non-provider (generic) patterns** está como `Not set` (desabilitado por padrão a menos que explicitamente habilitado), o Secret Protection detectará tokens com prefixo de parceiros (como `ghp_` ou `AKIA...`), mas **não** sinalizará segredos estruturados genéricos como chaves privadas ou strings de conexão até que a varredura de padrões não provedores seja habilitada na security configuration ou nas configurações do repositório.
:::

## Fechando a lacuna da migração legada

Aplicar o Secret Protection sistematicamente elimina a proliferação oculta identificada na análise pós-incidente:

- **Analise todo o histórico uma vez no onboarding**: Habilitar o Secret Protection inspeciona automaticamente todas as branches históricas, commits, issues, descrições de PR e wikis nos 90 repositórios migrados, revelando imediatamente os 34 tokens ocultos.
- **Ative padrões genéricos e de IA para aplicações de alto risco**: Inclua padrões não provedores (para chaves privadas e URLs de banco de dados) e detecção por IA em uma custom security configuration direcionada a repositórios de backend e infraestrutura.
- **Imponha padrões para novos repositórios**: Atribua a custom security configuration como padrão da organização para novos repositórios privados e internos para que nenhum serviço futuro entre em operação sem monitoramento.
