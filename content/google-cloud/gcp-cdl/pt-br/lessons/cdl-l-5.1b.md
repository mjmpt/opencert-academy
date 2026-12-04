---
id: cdl-l-5.1b
exam: gcp-cdl
lang: pt-br
title: "Identidade e operações de segurança: autenticação, autorização, auditoria, IAM e termos de SecOps"
summary: "Como autenticação, autorização e auditoria diferem, como funcionam a autenticação multifator e a verificação em duas etapas, como o IAM concede privilégio mínimo e as palavras de operações de segurança postura, inteligência de ameaças e resposta a ameaças."
---

## Cenário

Um auditor revisa o ambiente Google Cloud de uma empresa de software e escreve três apontamentos. Primeiro, doze engenheiros têm o papel Owner no projeto de produção "porque era mais fácil". Segundo, dois ex-terceirizados ainda têm contas. Terceiro, quando o auditor perguntou quem apagou um backup de banco de dados no mês passado, ninguém soube responder rápido. O CISO abre um chamado de correção: "Corrigir quem pode entrar, o que pode fazer e como provamos o que aconteceu."

Esses três apontamentos correspondem exatamente às três ideias desta lição: **autenticação**, **autorização** e **auditoria**.

## O que você precisa saber

### Autenticação: quem é você?

A **autenticação** verifica a identidade de um usuário ou serviço. Senhas sozinhas são fracas, porque podem ser adivinhadas, reutilizadas ou roubadas por phishing.

- A **autenticação multifator (MFA)** exige dois ou mais tipos diferentes de evidência: algo que você sabe (uma senha), algo que você tem (um celular ou uma chave de segurança) e algo que você é (uma impressão digital).
- A **verificação em duas etapas (2SV)** é o nome que o Google dá a acrescentar uma segunda etapa depois da senha, como uma notificação no celular, um código ou uma chave de segurança de hardware. Chaves de segurança são a opção mais forte contra phishing.

Para o segundo apontamento do auditor, a correção começa aqui: remover as contas dos ex-terceirizados e exigir 2SV de todos os demais.

### Autorização: o que você pode fazer?

A **autorização** decide o que uma identidade autenticada pode fazer. No Google Cloud, isso é o **Identity and Access Management (IAM)**.

O IAM funciona com três peças:

- Um **principal**: quem recebe o acesso, como um usuário, um grupo ou uma conta de serviço (uma identidade usada por uma aplicação).
- Um **papel (role)**: um conjunto de permissões, como "ver objetos do Cloud Storage" ou "administrar o Cloud SQL".
- Um **recurso**: a que o acesso se aplica, como um projeto, uma pasta, um bucket ou um banco de dados.

Uma **política de permissão (allow policy)** associa principais a papéis em um recurso. Políticas definidas em uma organização ou pasta são herdadas pelos projetos e recursos abaixo.

Tipos de papel:

| Tipo de papel | Exemplo | Quando usar |
|---|---|---|
| Papéis básicos | Owner, Editor, Viewer | Muito amplos; evite em produção |
| Papéis predefinidos | Cloud SQL Client, Storage Object Viewer | A maioria das necessidades; mantidos pelo Google |
| Papéis personalizados | Um papel com exatamente as permissões que você lista | Quando os predefinidos dão acesso demais |

**Privilégio mínimo** significa conceder o papel mais restrito no menor recurso que permita à pessoa fazer o trabalho. Doze Owners em produção violam isso. Um desenho melhor dá à maioria dos engenheiros Viewer mais papéis predefinidos específicos, e dá a um pequeno grupo de plantão papéis administrativos extras apenas quando necessário.

### Auditoria: o que aconteceu?

A **auditoria** registra quem fez o quê, onde e quando, para que você possa investigar e comprovar conformidade. No Google Cloud, o **Cloud Audit Logs** registra a atividade no Cloud Logging. Os principais tipos incluem:

- Logs de **Admin Activity**: mudanças de configuração ou metadados, como criar uma VM ou alterar uma política do IAM. Sempre ativados.
- Logs de **Data Access**: leituras de configuração ou de dados, e alterações de dados feitas por usuários. Muitas vezes precisam ser ativados, porque podem ser volumosos.
- Logs de **System Event**: ações feitas por sistemas do Google, como a migração em tempo real de uma VM.
- Logs de **Policy Denied**: requisições recusadas por causa de uma política de segurança.

Com esses logs, a pergunta sobre o backup apagado vira uma busca de dois minutos.

| Conceito | Pergunta que responde | Exemplo no Google Cloud |
|---|---|---|
| Autenticação | Quem é você? | Login na conta Google com 2SV ou chave de segurança |
| Autorização | O que você pode fazer? | Associação de papel do IAM em um projeto |
| Auditoria | O que você fez? | Entrada do Cloud Audit Logs no Cloud Logging |

### Zero trust na prática

Em um modelo **zero trust**, estar na rede corporativa não concede acesso. Cada requisição é verificada usando identidade, estado do dispositivo e contexto. O Google construiu essa abordagem para os próprios funcionários (conhecida como BeyondCorp). No Google Cloud, o Identity-Aware Proxy a aplica às aplicações, para que os usuários cheguem a apps internos sem VPN depois que sua identidade e contexto são verificados.

### Termos de operações de segurança (SecOps)

- **Postura de segurança**: a força geral da sua segurança em um dado momento: configurações, vulnerabilidades, controles e riscos. Ferramentas como o Security Command Center a medem e melhoram.
- **Inteligência de ameaças**: informações sobre atacantes, seus métodos e indicadores (como endereços IP maliciosos ou hashes de arquivos) que ajudam a antecipar e detectar ataques.
- **Resposta a ameaças**: as ações tomadas quando uma ameaça é detectada: investigar, conter, remover e recuperar, e depois aprender com isso.

## Como funciona na prática

A equipe de nuvem trabalha nos apontamentos da auditoria.

```text
Finding 1: 12 Owners on prod
  remove roles/owner from individuals
  grant group eng-prod-viewers  -> roles/viewer
  grant group eng-oncall        -> specific predefined admin roles
  break-glass account: Owner, security key only, use is alerted
Finding 2: ex-contractors still active
  disable accounts; HR offboarding now triggers removal from all groups
  enforce 2-step verification for every account in the organization
Finding 3: who deleted the backup?
  query Cloud Audit Logs (Admin Activity) for the backup delete method
  result: principal, time, source IP found in under 2 minutes
  enable Data Access logs on production databases
Review: quarterly access review per group owner
```

### Por que grupos, e não pessoas

Conceder papéis a grupos em vez de indivíduos simplifica as revisões: o dono de cada grupo confirma os membros a cada trimestre, e quem sai perde todas as concessões ao sair do grupo.

### Medindo o resultado

Na auditoria de acompanhamento, há uma única conta Owner de emergência protegida por chave de segurança, todas as contas humanas usam 2SV e as evidências de auditoria saem em minutos. A postura de segurança melhorou sem atrasar os engenheiros.

## Armadilhas comuns

- **Confundir autenticação com autorização.** Fazer login comprova a identidade; não concede permissões.
- **Usar papéis básicos em produção.** Owner e Editor concedem muito mais do que a maioria das pessoas precisa.
- **Conceder acesso a indivíduos.** Use grupos, para que o acesso acompanhe a participação na equipe.
- **Deixar os logs de Data Access desativados para dados sensíveis.** Sem eles, você não consegue mostrar quem leu os dados.
- **Usar códigos por SMS para administradores.** Prefira chaves de segurança para contas privilegiadas.

## Foco do exame

- Diferenciar autenticação, autorização e auditoria, com exemplos.
- Explicar MFA e verificação em duas etapas e por que impedem a maioria das tomadas de conta.
- Descrever principais, papéis e recursos do IAM, e como o privilégio mínimo é aplicado.
- Definir postura de segurança, inteligência de ameaças e resposta a ameaças.

## Resumo

- A autenticação comprova a identidade; MFA e 2SV a tornam forte.
- A autorização concede permissões; o IAM associa principais a papéis em recursos.
- A auditoria registra ações; o Cloud Audit Logs responde quem fez o quê e quando.
- Privilégio mínimo: o papel mais restrito, no menor escopo, concedido a grupos.
- Zero trust verifica toda requisição, não importa a localização na rede.
- Termos de SecOps: postura, inteligência de ameaças, resposta a ameaças.
