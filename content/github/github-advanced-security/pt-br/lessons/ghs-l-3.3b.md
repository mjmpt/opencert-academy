---
id: ghs-l-3.3b
exam: github-advanced-security
lang: pt-br
title: "Dependabot version updates avançado, agrupamento, cooldowns e auto-triage"
summary: "Crie arquivos .github/dependabot.yml prontos para produção com atualizações agrupadas, cooldowns de lançamento, regras ignore e registros privados, e filtre ruído de Dependabot alerts com regras de auto-dismiss e auto-triage."
---

:::brief Ruído de PRs na terça-feira e defesa contra comprometimento da cadeia de suprimentos
Sua equipe de plataforma ativou Dependabot version updates básicos em um monorepo contendo uma aplicação web npm e 12 workflows do GitHub Actions. Em uma semana, o Dependabot abriu 26 pull requests separados para releases menores de patch, sobrecarregando runners de CI e revisores. Pior ainda, a arquitetura de segurança quer um período de carência para que o Dependabot nunca proponha automaticamente um pacote npm recém-publicado poucas horas após o lançamento (reduzindo a exposição a sequestros de registro de curta duração antes que mantenedores removam versões comprometidas), mantendo gerenciável o ruído de Dependabot alerts exclusivos de desenvolvimento.
:::

## Estrutura central de `.github/dependabot.yml`

Os **Dependabot version updates** mantêm pacotes e GitHub Actions atualizados proativamente, mesmo quando não existe nenhuma vulnerabilidade conhecida. Diferente dos Dependabot security updates (ativados por uma chave de configuração), version updates são habilitados apenas ao versionar `.github/dependabot.yml` na **branch padrão** do repositório.

Todo arquivo `dependabot.yml` exige `version: 2` e uma lista `updates:` onde cada entrada declara três chaves obrigatórias:

1. **`package-ecosystem`**: Identificador do gerenciador de pacotes ou ecossistema (`npm`, `pip`, `maven`, `gomod`, `cargo`, `docker`, `terraform`, `github-actions` e outros).
2. **`directory`** (ou lista **`directories`** para monorepos): Localização dos arquivos de manifesto ou workflow relativa à raiz do repositório (por exemplo `"/"`, `"/apps/web"` ou `["/services/auth", "/services/billing"]`).
3. **`schedule.interval`**: Cadência (`daily`, `weekly`, `monthly`, `quarterly`, `semiannually`, `yearly` ou `cron`), com chaves opcionais `day`, `time` e `timezone`.

Lembre-se de adicionar um bloco dedicado `package-ecosystem: "github-actions"` apontando para `directory: "/"` para que actions de workflow de terceiros (como `actions/checkout` ou `actions/dependency-review-action`) permaneçam atualizadas junto com as bibliotecas da aplicação.

## Controlando volume de PRs e risco da cadeia de suprimentos com `groups`, `cooldown` e `ignore`

Version updates sem configuração geram um PR por pacote desatualizado. Equipes maduras combinam `groups`, `cooldown`, `ignore` e `open-pull-requests-limit` dentro de `.github/dependabot.yml` para transformar 26 PRs ruidosos em um pacote semanal limpo:

| Opção de `dependabot.yml` | Finalidade | Também afeta security updates | Comportamento de exemplo |
|---|---|---|---|
| **`groups`** | Combina várias atualizações de pacotes em um único PR agrupado por padrão, tipo de dependência ou tipo de atualização | Sim (quando `applies-to: security-updates` está definido, ou com grouped security updates) | Agrupa todas as atualizações `minor` e `patch` de npm em um PR semanal |
| **`cooldown`** | Atrasa a abertura de PRs de atualização de versão para versões recém-publicadas de pacotes | Não (correções de segurança devem chegar prontamente) | Aguarda 7 dias (`default-days: 7`) antes de abrir PRs para versões recém-lançadas |
| **`ignore`** | Ignora pacotes específicos ou faixas de versão (`semver-major`, `semver-minor`, `semver-patch`) | Sim (para faixas de versão correspondentes) | Ignora `version-update:semver-major` para `react` até uma sprint planejada |
| **`open-pull-requests-limit`** | Limita o máximo de PRs de atualização de versão abertos simultaneamente para uma entrada de ecossistema (padrão 5) | Não (security updates usam uma cota separada de PRs) | Define `open-pull-requests-limit: 10` ou `0` para pausar PRs de versão temporariamente |
| **`allow`** | Restringe atualizações estritamente a `dependency-name` ou `dependency-type` listados (`direct`, `indirect`, `production`, `development`) | Sim | Atualiza apenas dependências `production` em um serviço sensível à estabilidade |
| **`registries`** | Autentica em registros privados npm, Maven, PyPI ou Docker usando Dependabot secrets | Sim | Baixa pacotes internos `@octo/*` do GitHub Packages ou Artifactory |

Observe a opção **`cooldown`** (`default-days`, `semver-major-days`, `semver-minor-days`, `semver-patch-days`, `include`, `exclude`): quando um invasor compromete a conta npm ou PyPI de um mantenedor e publica uma versão de patch envenenada, releases maliciosas frequentemente são detectadas e retiradas do ar em 24 a 72 horas. Definir um `cooldown` de 5 ou 7 dias em atualizações rotineiras de versão evita que o Dependabot apresse um lançamento recém-saído e não verificado para a sua fila de PRs, enquanto **security updates** ignoram atrasos de cooldown para que correções verificadas de CVE ainda cheguem imediatamente.

:::exam-lens Conhecendo `applies-to` em `groups` e `multi-ecosystem-groups`
Na GH-500, preste atenção aos detalhes de configuração de `groups`:
- Por padrão, uma regra `groups` dentro de uma entrada `updates` aplica-se a **`version-updates`** a menos que você defina explicitamente `applies-to: security-updates` (ou habilite grouped security updates).
- A chave de nível superior **`multi-ecosystem-groups`** permite agrupar atualizações entre ecossistemas (como combinar incrementos de imagem base Docker e pacotes Python) em um único PR coordenado quando uma aplicação abrange vários manifestos.
- Definir **`open-pull-requests-limit: 0`** desabilita **version updates** do Dependabot para aquele ecossistema enquanto ainda permite que configurações de `.github/dependabot.yml` como `labels`, `assignees` ou `registries` orientem **security updates**.
:::

## Filtrando ruído de Dependabot alerts com regras de auto-triage

O agrupamento reduz o ruído de pull requests, enquanto **regras de auto-dismiss e auto-triage do Dependabot** reduzem o ruído de **alertas** na aba Security sem desligar a varredura de vulnerabilidades:

- **Regras predefinidas com curadoria do GitHub**: Organizações podem habilitar a regra integrada do GitHub para descartar automaticamente alertas de baixo impacto (por exemplo, vulnerabilidades específicas em dependências apenas de desenvolvimento ou alertas improváveis de afetar o uso padrão) para que as equipes foquem no risco de produção.
- **Regras personalizadas de auto-triage** (disponíveis com **GitHub Code Security** no nível organizacional): Security managers definem regras personalizadas combinando campos de metadados como **ID CVE/GHSA**, **CWE**, **severidade**, **pontuação EPSS**, **nome do pacote**, **ecossistema** ou **escopo da dependência** (`development` vs `runtime`). Alertas correspondentes podem ser descartados automaticamente (`tolerable_risk`, `not_used`, etc.) ou sinalizados para atenção prioritária, permanecendo inspecionáveis e reversíveis na aba Security caso o contexto mude.

:::warning `ignore` em `dependabot.yml` vs regras de auto-triage
Adicionar uma entrada `ignore` em `.github/dependabot.yml` **não** descarta nem oculta um Dependabot alert na aba Security; apenas impede que o Dependabot crie um PR automatizado. Em contrapartida, uma **regra de auto-triage** da organização descarta automaticamente **alertas** correspondentes (o que também impede PRs de atualização de segurança para esses alertas descartados). Escolha `ignore` quando quiser acompanhar o alerta de vulnerabilidade manualmente sem PRs automatizados, e use regras de auto-triage quando a organização aceitar formalmente ou filtrar uma classe de alertas.
:::

## Laboratório de código: configurando atualizações agrupadas e cooldowns em `.github/dependabot.yml`

Complete a configuração `.github/dependabot.yml` abaixo para monitorar tanto `npm` (em `/apps/web`) quanto `github-actions` (em `/`) semanalmente, adicionar um `cooldown` de lançamento de 7 dias, agrupar atualizações minor/patch do npm e limitar PRs abertos de npm a 5.

```oca-lab
{
  "id": "ghs-l-3-3b-dependabot-yml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/dependabot.yml",
  "title": "Configure atualizações agrupadas de versão do Dependabot com cooldown",
  "prompt": "Atualize .github/dependabot.yml para que version seja 2, npm monitore /apps/web semanalmente com cooldown de 7 dias, atualizações minor/patch sejam agrupadas em npm-minor-patch, open-pull-requests-limit seja 5 e github-actions seja monitorado semanalmente em /.",
  "trademark": "Configuração ilustrativa baseada na documentação do GitHub Dependabot. GitHub é uma marca comercial da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "starter": "version: TODO\nupdates:\n  - package-ecosystem: \"npm\"\n    directory: \"/apps/web\"\n    schedule:\n      interval: \"TODO\"\n    open-pull-requests-limit: TODO\n    cooldown:\n      default-days: TODO\n    groups:\n      npm-minor-patch:\n        update-types:\n          - \"minor\"\n          - \"patch\"\n  - package-ecosystem: \"TODO\"\n    directory: \"/\"\n    schedule:\n      interval: \"weekly\"\n",
  "hint": "Defina version: 2, interval: \"weekly\", open-pull-requests-limit: 5, cooldown default-days: 7 e o segundo package-ecosystem: \"github-actions\".",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua cada marcador TODO pelo valor de configuração v2 obrigatório do Dependabot."
    }
  ],
  "tests": [
    {
      "name": "Define a versão de configuração do Dependabot como 2",
      "mustMatch": "^version: +2 *\\r?$",
      "okMsg": "version: 2 no topo corresponde ao esquema atual do Dependabot.",
      "failMsg": "Defina version: 2 no topo de .github/dependabot.yml."
    },
    {
      "name": "Agenda atualizações semanais de npm e limita PRs abertos a 5",
      "mustMatch": "interval: +[\"']?weekly[\"']?[\\s\\S]*open-pull-requests-limit: +5",
      "okMsg": "Agendamento semanal e limite de PRs mantêm o volume de pull requests previsível.",
      "failMsg": "Defina schedule.interval como \"weekly\" e open-pull-requests-limit como 5."
    },
    {
      "name": "Adiciona cooldown de lançamento de 7 dias nas atualizações npm",
      "mustMatch": "cooldown:\\s*\\r?\\n\\s+default-days: +7",
      "okMsg": "O cooldown de 7 dias atrasa PRs de versão para lançamentos recém-publicados.",
      "failMsg": "Defina cooldown default-days: 7."
    },
    {
      "name": "Inclui o package-ecosystem github-actions",
      "mustMatch": "package-ecosystem: +[\"']?github-actions[\"']?",
      "okMsg": "O ecossistema github-actions mantém as versões das actions de workflow atualizadas.",
      "failMsg": "Defina o segundo package-ecosystem como \"github-actions\"."
    }
  ]
}
```

## Verificando o status dos jobs de atualização do Dependabot via CLI

Após fazer merge de `.github/dependabot.yml` na `main`, confirme que o GitHub interpretou o arquivo sem erros de sintaxe e inspecione PRs abertos do Dependabot usando a CLI `gh`:

```bash
# List open pull requests authored by Dependabot in the repository
gh pr list --repo octo-web/monorepo --author "app/dependabot" \
  --json number,title,headRefName,createdAt

# Verify .github/dependabot.yml is present on the default branch
gh api repos/octo-web/monorepo/contents/.github/dependabot.yml \
  --jq '{name: .name, path: .path, html_url: .html_url}'
```

Inspecione também **Insights** -> **Dependency graph** -> **Dependabot** na interface do repositório para verificar o horário da última checagem de atualização e eventuais avisos de parsing YAML ou erros de autenticação em registros privados.

:::predict Preveja antes de conferir: você adiciona `cooldown: { default-days: 7 }` em `.github/dependabot.yml` para `npm`, e dois dias depois um pesquisador de segurança publica `lodash@4.17.21` para corrigir um CVE crítico recém-divulgado, disparando um Dependabot alert. O `cooldown` vai atrasar por sete dias o PR de atualização de segurança do Dependabot para `lodash`?
Não. **`cooldown` aplica-se a Dependabot version updates**, e não a Dependabot security updates. Como `lodash` possui um alerta de segurança aberto do Dependabot e existe uma versão corrigida, os Dependabot security updates abrem o PR de correção prontamente sem esperar o cooldown de 7 dias das atualizações de versão.
:::

## Colocando o volume de PRs e o ruído de alertas sob controle

Voltando à solicitação da engenharia de plataforma da terça-feira:

- **Agrupe atualizações rotineiras**: Defina `groups` para atualizações `minor` e `patch` em `npm` e `github-actions` com agendamento `weekly`, combinados com `open-pull-requests-limit: 5`, reduzindo 26 PRs individuais a lotes semanais previsíveis.
- **Amorteça lançamentos recentes arriscados**: Adicione `cooldown: { default-days: 7 }` para que version updates aguardem uma semana antes de propor pacotes recém-publicados, mantendo security updates desbloqueados.
- **Filtre alertas não acionáveis centralmente**: Habilite **regras personalizadas de auto-triage** do GitHub Code Security no nível da organização para descartar automaticamente alertas de baixo risco documentados em escopo `development`, preservando visibilidade de auditoria.
