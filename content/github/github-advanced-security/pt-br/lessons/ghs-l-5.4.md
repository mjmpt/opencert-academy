---
id: ghs-l-5.4
exam: github-advanced-security
lang: pt-br
title: "Coordenando funções de segurança, exceções delegadas e governança entre suítes"
summary: "Atribua permissões com privilégio mínimo para Security Manager e repositórios, aplique descarte delegado de alertas e contornos de push protection, e unifique a governança entre suítes."
---

:::brief Separando a velocidade de engenharia da aprovação de auditoria
Durante uma auditoria SOC 2 em uma organização de software médico, os auditores descobrem duas lacunas de governança: desenvolvedores com acesso de escrita ao repositório conseguem descartar alertas CodeQL diretamente sem aprovação por pares, e engenheiros de segurança recebiam anteriormente direitos completos de Organization Owner apenas para visualizar o Security Overview em 120 repositórios. Conceder Organization Owner a analistas de AppSec viola o privilégio mínimo, enquanto o descarte irrestrito por desenvolvedores quebra a segregação de funções. A função Security Manager do GitHub e os fluxos de exceção delegada fecham ambas as lacunas.
:::

## Funções de segurança e limites de privilégio mínimo

A governança eficaz separa **autoria de código**, **supervisão de segurança** e **administração da organização** entre funções distintas do GitHub para que nenhuma equipe concentre poderes destrutivos desnecessários:

| Função | Acesso ao código na organização | Visibilidade e triagem de alertas de segurança | Configurações de segurança da org e cobrança | Destinatário típico |
|---|---|---|---|---|
| **Organization Owner** | Administração completa em todos os repositórios da org (se habilitado) | Acesso completo em todos os repositórios da org e Security Overview | Configurações completas da org, cobrança, atribuição de funções | Líderes de engenharia de plataforma (grupo pequeno) |
| **Security Manager** | **Acesso de leitura** em todos os repositórios da org (não pode enviar código por push nem excluir repositórios por padrão) | **Acesso de escrita** em todos os alertas de segurança, Security Overview, campanhas e aprovações de descarte/contorno | Configura definições de segurança, regras de alerta e padrões personalizados (quando permitido) | Equipes de AppSec / SecOps (atribuído via equipes do GitHub) |
| **Repository Admin** | Administração completa apenas no repositório atribuído | Visualiza e gerencia alertas no repositório atribuído (salvo restrição por configuração aplicada ou descarte delegado) | Gerencia configurações no nível do repositório não bloqueadas por imposição da org | Líder técnico ou mantenedor do repositório |
| **Developer (Write / Maintain)** | Envia branches por push e abre PRs no repositório atribuído | Visualiza alertas (se receber acesso a alertas de segurança); não pode editar configurações da org | Nenhuma | Engenheiros de funcionalidades |

Atribuir a função **Security Manager** a uma equipe dedicada de AppSec (em **Organization Settings > Security > Security managers** ou **Access > Organization roles**) concede aos analistas acesso de leitura ao código dos repositórios e acesso de escrita a todos os alertas de verificação de código, verificação de segredos e Dependabot em cada repositório da organização, sem dar a eles capacidade de excluir repositórios, alterar cobrança ou modificar membros em toda a organização.

## Exceções delegadas: descarte de alertas e contorno de push protection

Quando políticas de governança proíbem desenvolvedores de silenciar portas de segurança unilateralmente, o GitHub oferece dois mecanismos paralelos de **exceção delegada**:

1. **Descarte delegado de alertas (Code Security)**: Configurado dentro de configurações de segurança ou configurações do repositório. Quando habilitado, desenvolvedores com acesso `Write` ou `Maintain` **não conseguem descartar alertas de verificação de código ou do Dependabot diretamente**. Em vez disso, clicar em **Dismiss** envia uma **solicitação de descarte (dismissal request)** especificando o motivo (`false positive`, `won't fix` ou `used in tests`) e o comentário de justificativa. Revisores designados, especificamente **Organization Owners** e **Security Managers** (ou equipes/funções personalizadas designadas), recebem a solicitação, analisam as evidências e **aprovam** ou **negam** o descarte. Até a aprovação, o alerta permanece aberto e a verificação de proteção do PR continua bloqueada.
2. **Contorno delegado (Secret Protection Push Protection)**: Configurado em configurações de segurança sob Secret Protection. Quando habilitado, um desenvolvedor cujo `git push` aciona o Push Protection não consegue fazer auto-contorno com um clique casual. Ele envia uma **solicitação de contorno (bypass request)** explicando por que o segredo é um falso positivo, credencial de teste ou risco temporário. Um **Security Manager** ou revisor designado inspeciona a solicitação na fila **Security > Requests** do repositório e aprova ou nega o contorno temporário de push, criando um registro permanente no log de auditoria.

:::exam-lens Descarte delegado vs. contorno delegado
Ambos os recursos impõem **integridade em duas etapas** sem paralisar trabalhos legítimos. O **descarte delegado de alertas (delegated alert dismissal)** governa o fechamento de alertas de **Code Security** (e Dependabot) após a detecção; o **contorno delegado (delegated bypass)** governa a sobreposição do bloqueio de **Secret Protection Push Protection** no momento do `git push`. Em ambos os fluxos, **Security Managers** atuam como revisores centrais padrão ao lado de Organization Owners.
:::

Teste como permissões de funções e políticas delegadas interagem no avaliador de políticas abaixo.

```oca-lab
{
  "id": "ghs-l-5-4-delegated-policy",
  "type": "policy",
  "title": "Avaliar descarte delegado e governança de Security Manager",
  "prompt": "Alterne as regras para impor o privilégio mínimo: Developers podem ler alertas e enviar solicitações de descarte, Security Managers aprovam solicitações de descarte e gerenciam campanhas de segurança sem excluir repositórios, e o descarte direto por desenvolvedores é explicitamente bloqueado.",
  "trademark": "Simulação no navegador baseada na documentação do GitHub. GitHub e GitHub Advanced Security são marcas registradas da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "rules": [
    {
      "id": "dev-submit-dismiss-req",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "dev-direct-dismiss",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "delegated-dismiss-lock",
      "effect": "DENY",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": false
    },
    {
      "id": "sec-mgr-approve-dismiss",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "enabled": false
    },
    {
      "id": "sec-mgr-delete-repo",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Developer envia uma solicitação de descarte de alerta de code scanning",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "expect": "ALLOW",
      "explain": "Developers ainda devem poder enviar solicitações de descarte justificadas para revisão."
    },
    {
      "label": "Developer tenta descartar um alerta diretamente sem revisão",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "expect": "DENY",
      "explain": "Habilite delegated-dismiss-lock para impor DENY explícito sobre o descarte direto pelo desenvolvedor."
    },
    {
      "label": "Security Manager aprova uma solicitação de descarte pendente",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "expect": "ALLOW",
      "explain": "Habilite sec-mgr-approve-dismiss para que Security Managers possam revisar e aprovar exceções."
    },
    {
      "label": "Security Manager tenta excluir um repositório",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "expect": "DENY",
      "explain": "Desabilite sec-mgr-delete-repo para que Security Managers mantenham supervisão com privilégio mínimo sem poderes administrativos destrutivos."
    }
  ]
}
```

## Propriedade de alertas entre equipes e conjuntos de regras entre suítes

A governança falha quando os alertas ficam sem dono em um painel global. Organizações GitHub de alto desempenho conectam três mecanismos para direcionar responsabilidades com clareza:

1. **Propriedade de equipe e filtragem no Security Overview**: Mapeie cada repositório às equipes de engenharia proprietárias (concessões de equipe `admin`, `maintain` ou `write`) e atribua `CODEOWNERS` em caminhos críticos como `.github/workflows/`, `.github/codeql/` e `auth/`. Security Managers filtram o **Security Overview** por equipe para medir a exposição a alertas e o tempo médio de remediação por unidade de negócio.
2. **Campanhas de segurança para colaboração entre equipes**: Gerentes de campanha criam campanhas delimitadas visando os repositórios de uma equipe específica, anexando orientações e prompts de Autofix enquanto líderes de engenharia acompanham prazos dentro da guia Security do repositório.
3. **Conjuntos de regras e imposição entre suítes**: Combine **Repository Rulesets** (exigindo verificações de status CodeQL, limites de severidade de code scanning e commits assinados ou revisões de PR antes do merge em `main`) com **Enforced Security Configurations** (travando Secret Protection, Push Protection, contorno delegado, Dependency Review e default setup do CodeQL em todos os repositórios da organização). Como uma configuração imposta impede que administradores individuais de repositórios desativem Push Protection ou Code Security, e conjuntos de regras de repositório impedem contornar verificações obrigatórias de status, ambas as camadas se reforçam mutuamente em Code Security, Secret Protection e Supply Chain Security.

:::warning Administradores de repositório podem desabilitar recursos não impostos
Se você aplicar uma configuração de segurança personalizada na organização **sem** selecionar **Enforce configuration**, um Repository Admin pode navegar até **Settings > Code security** do repositório e desativar o Push Protection ou o default setup do CodeQL. Use **Enforce** em camadas de repositórios de produção e regulamentados para que as definições permaneçam bloqueadas.
:::

## Auditando exceções e limites de funções ao longo do tempo

Mesmo fluxos de delegação bem projetados sofrem desvios quando equipes se reorganizam ou exceções temporárias sobrevivem aos tickets de incidente que as originaram. Estabeleça uma revisão mensal enxuta de governança usando três sinais concretos:

- **Log de auditoria de contorno delegado**: Exporte eventos de contorno do push protection e aprovações de descarte do log de auditoria da organização. Confirme que toda exceção aprovada está vinculada a um ticket de mudança válido, registra o Security Manager aprovador e aciona a rotação do segredo quando uma credencial real foi exposta brevemente.
- **Revisão de membros das funções**: Verifique se a função **Security Manager** está atribuída a equipes dedicadas de AppSec ou engenharia de segurança, e não a grupos amplos de desenvolvedores, e confirme que a participação como Organization Owner permanece estritamente limitada a administradores de acesso emergencial (break-glass).
- **Verificação de desvio de configuração**: Consulte a API de configurações de segurança da organização para confirmar que repositórios recém-criados herdam automaticamente a configuração **Default for new repositories** pretendida, seja pública, privada ou interna, sem nenhum serviço de produção não gerenciado fora dos limites de imposição.

Combinar uma separação clara de funções com auditorias recorrentes de exceções fornece aos auditores evidências verificáveis de que os controles preventivos permanecem eficazes conforme repositórios, equipes e modelos de ameaça evoluem.

:::predict Preveja antes de verificar: um Organization Owner atribui a função Security Manager à equipe `appsec-analysts` e habilita **Delegated alert dismissal** na configuração de segurança imposta da organização. Um desenvolvedor com acesso `Write` tenta descartar um alerta Medium de SQL injection em `main` como `Won't fix`. O que acontece?
O GitHub bloqueia o descarte imediato e converte a ação em uma **solicitação de descarte (dismissal request)**. O alerta permanece `open`, e um membro de `appsec-analysts` (como **Security Manager**) ou um Organization Owner deve revisar e aprovar a solicitação antes que o alerta transicione para `dismissed`.
:::

Retornando à auditoria de software médico, a organização substitui as concessões de Organization Owner aos analistas de AppSec pela função **Security Manager**, impõe **descarte delegado de alertas** e **contorno delegado de push protection**, e trava Code Security e Secret Protection por meio de uma configuração de segurança personalizada imposta combinada com conjuntos de regras no branch `main`.
