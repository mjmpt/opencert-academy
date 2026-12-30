---
id: ghs-l-6.3
exam: github-advanced-security
lang: pt-br
title: "Aplicando governança corporativa, limites de contorno e acesso de Security Manager"
summary: "Defina políticas de segurança corporativas e de organização, configure limites de contorno de rulesets e Push Protection, audite exceções de segurança e delimite equipes de Security Manager."
---

:::brief Preparando a governança corporativa do GitHub para conformidade financeira
Um grupo bancário executa seis organizações GitHub sob uma única conta do GitHub Enterprise Cloud. Auditores internos exigem limites estritos de imposição: nenhum proprietário de organização pode desabilitar GitHub Code Security ou Secret Protection em repositórios bancários Tier-1, pull requests para branches protegidos devem impor portas High+ do CodeQL sem contornos auto-aprovados por desenvolvedores de funcionalidades, e todo contorno de Push Protection ou descarte de alerta deve gerar um registro imutável no log de auditoria revisado pela equipe de AppSec. Definir políticas corporativas, listas de contorno de rulesets e acesso delimitado de Security Manager estabelece controle verificável.
:::

## Hierarquia de políticas corporativas e de organização

A governança no GitHub Security abrange **políticas corporativas (enterprise policies)**, **configurações de segurança impostas (enforced security configurations)** e **conjuntos de regras de repositório (repository rulesets)**. Cada camada restringe uma parte diferente da fronteira administrativa:

| Camada de governança | Escopo | O que controla | Quem pode sobrepor |
|---|---|---|---|
| **Políticas de segurança corporativas** | Todas as organizações em uma empresa | Se as orgs estão como `Allowed`, `Disallowed` ou `No policy` para recursos de Code Security / Secret Protection e configurações corporativas | Apenas Enterprise owners |
| **Configuração de segurança imposta** | Repositórios anexados dentro de uma org (ou entre orgs se gerenciada pela empresa) | Habilitação de recursos (`Enabled`/`Disabled`), default setup, contorno delegado, descarte delegado de alertas | Org owners (para configs da org) ou Enterprise owners (para configs corporativas) |
| **Rulesets de repositório / org** | Branches alvo (`main`, `release/*`) e tags em repositórios selecionados | Portas de merge em PR: limites de severidade de code scanning, verificações obrigatórias de CodeQL/Dependency Review, histórico linear, commits assinados | Apenas **atores de contorno (bypass actors)** explicitamente listados (ou nenhum) |

Observe como as **políticas corporativas** funcionam como a barreira externa. Definir uma política corporativa para Code Security ou Secret Protection como **`Disallowed`** impede que proprietários de organização habilitem ou consumam licenças em organizações de sandbox ou de terceiros. Por outro lado, implantar uma **configuração de segurança corporativa imposta** impede até mesmo que Organization Owners enfraqueçam controles de linha de base em organizações Tier-1 regulamentadas.

## Configurando fronteiras de imposição, atores de contorno e exceções

Imposição estrita sem um caminho controlado de exceção paralisa correções emergenciais durante incidentes em produção. O GitHub evita a desativação pontual de regras incorporando **limites de contorno (bypass boundaries)** explícitos e auditáveis tanto em rulesets quanto em configurações de segurança:

1. **Listas de contorno de rulesets de repositório**: Dentro de um **Ruleset** da organização ou do repositório (`Settings > Rules > Rulesets`), os administradores especificam quais funções, equipes ou GitHub Apps aparecem na **Bypass list** (por exemplo, `Organization admin`, uma equipe dedicada `release-emergency` ou um GitHub App de implantação), e se o contorno se aplica **Always** ou **Pull requests only**. Qualquer equipe que **não** esteja na lista de contorno não consegue fazer push direto para `main` nem concluir o merge de um PR reprovado na porta de limite de **Code scanning results**.
2. **Contorno delegado para Push Protection**: Em vez de permitir que todo desenvolvedor clique em "It's used in tests" durante um `git push`, as organizações habilitam o **contorno delegado (delegated bypass)** dentro de sua configuração de segurança e designam **Security Managers** ou uma equipe específica de revisão para aprovar ou negar solicitações de contorno.
3. **Descarte delegado de alertas**: Impede que desenvolvedores com acesso `Write` descartem unilateralmente alertas abertos do CodeQL ou Dependabot para deixar verde uma verificação de PR reprovada. As solicitações de descarte seguem para Security Managers ou revisores designados.

:::exam-lens Separando contorno de ruleset de exceções delegadas
No GH-500, distinga cuidadosamente os três mecanismos de contorno:
- **Atores de contorno de ruleset (Ruleset bypass actors)** permitem merges emergenciais de PR ou pushes em branches além das verificações de ruleset de branch/code scanning.
- **Contorno delegado (Delegated bypass)** controla quem pode aprovar a sobreposição de um bloqueio de **Secret Protection Push Protection** no momento do `git push`.
- **Descarte delegado de alertas (Delegated alert dismissal)** controla quem pode aprovar o fechamento de um alerta do **Code Security** ou **Dependabot**.
Nunca coloque equipes amplas de desenvolvedores em uma lista de contorno de ruleset apenas para liberar falsos positivos ocasionais; use o **descarte delegado de alertas** para falsos positivos verificados, mantendo intacta a fronteira de contorno.
:::

## Definindo funções de administrador, Security Manager e desenvolvedor

Conceder permissões com privilégio mínimo nos níveis corporativo, de organização e de repositório garante que as equipes de segurança tenham alcance operacional completo sem poderes de infraestrutura não intencionais:

- **Enterprise Owner**: Gerencia licenciamento corporativo, políticas de segurança corporativas, configurações de segurança em toda a empresa e streaming do log de auditoria corporativo. Não possui automaticamente acesso de escrita ao código em todos os repositórios das organizações, salvo se também for adicionado como org owner ou colaborador.
- **Organization Owner**: Gerencia membros da organização, cria configurações de segurança e rulesets no nível da org, atribui a função Security Manager e retém autoridade administrativa sobre os repositórios da organização.
- **Security Manager**: Uma função de organização (atribuída a até 10 equipes por organização, ou delimitada por funções personalizadas de organização quando suportado) que concede **acesso de leitura a todos os repositórios**, **acesso de escrita a todos os alertas de segurança** em toda a organização, acesso completo ao **Security Overview** e a **Security campaigns**, e autoridade de revisão para solicitações de **descarte delegado de alertas** e **contorno delegado de Push Protection**.
- **Repository Admin / Maintainer**: Configura workflows locais do repositório (`.github/workflows/codeql.yml`), revisa PRs e ajusta configurações do repositório que não estejam bloqueadas por uma configuração imposta.
- **Developer (`Write` / `Maintain`)**: Escreve código, visualiza alertas nos repositórios atribuídos, aplica patches do Copilot Autofix e envia solicitações de descarte ou contorno de push quando controles delegados estão ativos.

Administradores corporativos e de organização também podem compor **funções personalizadas de repositório** ou **funções personalizadas de organização** quando equipes precisam de fatias mais estreitas de visibilidade de segurança (por exemplo, conceder acesso somente leitura a alertas de code scanning para um auditor externo de conformidade sem conceder permissões de escrita para descartar alertas). Alinhar essas concessões de função à associação a equipes garante que o acesso seja revogado automaticamente quando engenheiros mudam de grupo de produto.

## Auditando exceções e aplicando visibilidade de conformidade

Toda alteração administrativa, descarte de alerta, contorno de ruleset e sobreposição de Push Protection emite eventos estruturados para o **GitHub Audit Log** (pesquisável na interface, via REST API ou transmitido continuamente por streaming para um SIEM externo como Splunk, Microsoft Sentinel ou Datadog).

Principais eventos de auditoria que equipes de governança de segurança monitoram semanalmente incluem:

- **`org.enable_code_scanning` / `security_configuration.*`**: Detecta quem criou, modificou, desvinculou ou relaxou uma configuração de segurança imposta.
- **`repository_ruleset.*`**: Alerta quando um ruleset é editado ou quando um ator de contorno conclui o merge de um PR além de uma porta de severidade reprovada do CodeQL.
- **`code_scanning_alert.dismissed` e `secret_scanning_alert.resolved`**: Registra o ator, o carimbo de data/hora, o número do alerta, `dismissed_reason` e `dismissed_comment`.
- **`git.push_protection_bypass` / `secret_scanning_push_protection_bypass_request.*`**: Rastreia quem solicitou e quem aprovou a sobreposição do Push Protection.

```bash
# Query organization audit log for Push Protection bypass and ruleset changes
gh api "/orgs/acme-bank/audit-log?phrase=action:secret_scanning_push_protection_bypass_request+action:repository_ruleset" \
  --jq '.[] | {timestamp: .created_at, actor: .actor, action: .action, repo: .repo}'
```

:::warning Atores de contorno não monitorados corroem a integridade do ruleset
Se uma organização adicionar um departamento inteiro de engenharia à **Bypass list** de um ruleset ou deixar o **descarte delegado de alertas** desativado, os desenvolvedores podem rotineiramente contornar portas reprovadas do CodeQL sob pressão de sprint. Mantenha listas de contorno de rulesets restritas a equipes emergenciais de break-glass ou bots automatizados de release, e revise os eventos de auditoria de contorno em uma cadência fixa.
:::

:::predict Preveja antes de verificar: uma organização habilita uma configuração de segurança personalizada **imposta (enforced)** exigindo **Delegated alert dismissal** e atribui a função **Security Manager** à equipe `appsec-core`. Um Repository Admin (que **não** é Organization Owner e **não** faz parte de `appsec-core`) abre um PR onde o CodeQL sinaliza uma vulnerabilidade High e tenta descartar o alerta diretamente para fazer o merge. A função Repository Admin sobrepõe o descarte delegado de alertas?
**Não** quando o descarte delegado de alertas é imposto sem adicionar Repository Admins à lista de revisores designados. Sob uma configuração imposta com descarte delegado de alertas ativo, **Organization Owners** e **Security Managers** (além de quaisquer funções ou equipes revisoras explicitamente configuradas) aprovam solicitações de descarte, impedindo o descarte unilateral até mesmo por mantenedores locais.
:::

Retornando à implantação de conformidade bancária, o Enterprise Owner aplica uma política corporativa bloqueando Code Security e Secret Protection nas organizações Tier-1, atribui `appsec-team` como **Security Managers** com direitos de aprovação para descarte delegado e contorno delegado de push, restringe contornos de rulesets a um ator break-glass rigorosamente auditado e transmite todos os eventos de auditoria de contorno e descarte para o SIEM do banco.
