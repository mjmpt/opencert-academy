---
id: awsscs-l-011
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: pt-br
title: Crie planos de resposta e automação controlada
summary: Transforme funções de resposta e recursos de serviço em planos documentados, procedimentos operacionais e ações controladas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/incident-manager/latest/userguide/runbooks.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - a runbook drives incident response and mitigation
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/OpsCenter.html
  title: AWS official technical documentation
  checked: '2026-12-13'
  expect:
  - automatically create an OpsItem in OpsCenter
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
Uma empresa de software opera workloads de clientes em 18 contas da AWS. Uma credencial de implantação comprometida poderia afetar várias contas, mas atualmente os responsáveis pela resposta compartilham uma função ampla de administrador, que raramente é usada e nunca foi testada. O arquiteto de segurança deve elaborar um plano de resposta que conceda acesso oportuno aos responsáveis, defina ações automatizadas seguras e mantenha um registro auditável.
:::

## O que você precisa saber

### Separe a coordenação das permissões

Um plano de resposta identifica o fluxo de trabalho e as pessoas envolvidas. Ele não concede, por si só, acesso ilimitado às contas a todos os participantes. Para contas-membro criadas por meio do AWS Organizations, a AWS cria por padrão uma função do IAM chamada `OrganizationAccountAccessRole`, a menos que outro nome seja especificado. Contas convidadas talvez não tenham essa função automaticamente. Abordagens de provisionamento como o Control Tower podem usar um nome de função diferente. Nunca presuma que todas as contas têm o mesmo caminho de acesso; faça o inventário e teste o caminho real.

Use uma função dedicada aos responsáveis pela resposta ou um mecanismo aprovado de acesso a incidentes, com permissões adequadas às tarefas. O acesso de leitura para investigação é diferente da autoridade para isolar um recurso, alterar um grupo de segurança, desativar uma chave ou excluir um objeto. Sempre que possível, separe a capacidade de investigar da capacidade de fazer alterações de alto impacto. Restrinja as políticas de confiança às entidades principais pretendidas e as políticas de permissões às ações e aos recursos necessários. Faça com que a escalada de emergência seja deliberada e registrada.

### Escreva procedimentos operacionais como procedimentos controlados

Os procedimentos operacionais do Systems Manager Automation definem fluxos de trabalho que executam ações em nós gerenciados ou em outros tipos de recursos da AWS. Um procedimento pode dar suporte à manutenção, à implantação ou à correção. O Incident Manager pode associar um procedimento a um plano de resposta e iniciá-lo quando um incidente começa. Isso agiliza o trabalho rotineiro, mas a automação amplia o impacto de uma suposição equivocada. Defina entradas permitidas, valide a identidade do alvo e use uma função de serviço com apenas as permissões necessárias ao fluxo de trabalho.

Comece por etapas somente de leitura ou reversíveis. Um procedimento pode coletar metadados do recurso, adicionar uma tag para investigação ou aplicar um controle de contenção predefinido. Ações destrutivas, como encerrar uma instância, devem exigir aprovação mais rigorosa ou um fluxo de trabalho separado. Registre identificadores de execução, entradas, saídas e falhas no registro do incidente. Inclua um caminho seguro para falhas, para que uma execução parcial não leve os responsáveis a acreditar que a contenção foi bem-sucedida.

O OpsCenter oferece um local para visualizar e investigar OpsItems e pode apresentar procedimentos do Automation para correção. Alarmes do CloudWatch e eventos do EventBridge podem criar OpsItems quando configurados. Um OpsItem ajuda a encaminhar o trabalho operacional; ele não prova que um incidente de segurança foi validado. Faça a triagem da origem e do contexto antes de iniciar uma ação de resposta.

### Trate explicitamente o escopo de várias contas

Se os responsáveis pela resposta trabalham em várias contas, documente a conta central, a função de destino, a relação de confiança e o destino dos logs. A função criada automaticamente pelo AWS Organizations é um ponto de partida para alguns caminhos de criação de contas, não uma arquitetura universal para incidentes. Contas-membro convidadas para uma organização e contas provisionadas por outros mecanismos podem exigir configuração separada. Teste as contas novas durante a integração e o provisionamento de contas.

As permissões das funções devem refletir a decisão de resposta. Um investigador central pode precisar consultar descobertas e logs em várias contas. Um responsável pelo workload pode precisar alterar um controle de rede em uma única conta. Se a equipe usar um caminho de acesso emergencial, documente os critérios de ativação, a notificação, o monitoramento e a revisão após o uso. Evite incorporar chaves de acesso de longa duração em um procedimento ou copiar credenciais para tickets de incidentes.

### Mantenha as pessoas envolvidas nas decisões de maior impacto

A automação é mais adequada para etapas com entradas estáveis e consequências previsíveis. Uma resposta a uma instância de teste exposta pode ser automatizada com segurança após a verificação de uma tag e do limite da conta. Isolar um banco de dados de produção compartilhado ou revogar uma credencial usada por muitos serviços pode exigir uma decisão humana. O plano deve especificar o que pode ser executado automaticamente, o que requer aprovação e como os responsáveis podem interromper ou reverter o fluxo de trabalho.

## Como funciona na prática

A empresa define três recursos de resposta. O primeiro é uma função de investigação somente de leitura para responsáveis pela segurança aprovados. O segundo é uma função de contenção com escopo restrito para um pequeno conjunto de ações reversíveis de rede e credenciais. O terceiro é uma função de acesso emergencial que exige a aprovação do comandante do incidente e gera uma notificação imediata. O inventário de contas registra qual caminho de provisionamento criou cada conta-membro e qual função de resposta ela contém.

Para um workload EC2 suspeito de comprometimento, o responsável abre o incidente e confirma a conta, a região, o ID da instância e o proprietário. Um procedimento valida se o alvo pertence a uma conta aprovada e tem a tag de ambiente esperada. Ele coleta metadados da instância, registra a configuração atual do grupo de segurança e solicita a aprovação do comandante do incidente antes de associar o grupo de segurança de quarentena. Em seguida, o fluxo de trabalho confirma a nova associação e informa o resultado. Se a validação falhar, ele é interrompido sem alterar o recurso.

Um esboço simplificado de um documento do Automation poderia ser assim. Documentos de produção precisam ser válidos de acordo com o esquema e ter uma função de serviço configurada explicitamente; este esboço mostra o fluxo de controle, não um documento completo pronto para implantação.

```yaml
parameters:
  InstanceId:
    type: String
  IncidentId:
    type: String
mainSteps:
  - name: ValidateTarget
    action: aws:executeAwsApi
  - name: CaptureCurrentControls
    action: aws:executeAwsApi
  - name: AwaitApprovedContainment
    action: aws:approve
  - name: ApplyQuarantineControl
    action: aws:executeAwsApi
  - name: ConfirmIsolation
    action: aws:executeAwsApi
```

O responsável pelo fluxo de trabalho testa os casos de acesso negado e de erro, não apenas o caminho bem-sucedido. O alvo pode estar em uma região sem suporte, ter uma tag inesperada ou já estar isolado. A função de serviço deve ter autorização para cada ação de API, e o responsável que inicia o fluxo de trabalho deve ter autorização para iniciar aquele documento. Isso evita conceder permissões amplas a uma pessoa apenas porque a automação precisa delas.

A equipe também configura um evento para criar um OpsItem para um alarme selecionado, com uma chave de deduplicação que impede cópias repetidas do mesmo problema operacional. O OpsItem inclui o identificador da descoberta, o ARN do recurso e um link para o procedimento. O analista ainda confirma se o evento é malicioso e se a contenção é justificável. Distinguir o encaminhamento de sinais da declaração de incidente impede que um alarme ruidoso acione uma ação disruptiva.

### Compare os padrões de execução de resposta

| Padrão | Uso adequado | Controle principal |
|---|---|---|
| Etapa manual documentada | Ação rara que exige contexto ou avaliação | Responsável pela função e lista de verificação |
| Procedimento aprovado do Automation | Ação repetível com um alvo definido | Validação de entradas, privilégio mínimo, etapa de aprovação |
| Correção automática | Ação estável e de baixo risco com condições confiáveis | Proteções, idempotência, monitoramento, reversão testada |
| Acesso emergencial | Ação excepcional fora das permissões rotineiras | Critérios de ativação, registro, notificação, revisão |

:::predict A nova conta de pagamentos tem um fluxo de provisionamento desconhecido e nenhuma função de resposta testada. O manual deve tentar conter o incidente nessa conta?
Não. A liderança do incidente deve pausar antes da etapa que altera recursos, confirmar a identidade da conta e o caminho de acesso aprovado para a equipe de resposta, e usar a função de investigação somente leitura para determinar o escopo. O inventário de contas deve identificar como a conta foi criada e qual função está realmente configurada. Se o manual não puder validar o alvo e a identidade que faz a chamada, deve parar sem alterar recursos. Em seguida, a equipe pode provisionar ou aprovar a função correta, testar sua relação de confiança e permissões, e retomar sob o comando do incidente com um registro de execução.
:::

:::warning Erros comuns
- **Presumir que `OrganizationAccountAccessRole` existe em todas as contas.** Contas convidadas e provisionadas de outra forma talvez não a recebam. Faça o inventário dos métodos de criação de contas e teste o acesso.
- **Conceder permissões de administrador a um procedimento.** A função de serviço deve abranger apenas as ações e os recursos necessários ao fluxo de trabalho.
- **Automatizar com base em um alarme não validado.** Um sinal pode estar desatualizado, duplicado ou ser benigno. Valide o alvo e o contexto do incidente antes de executar uma correção disruptiva.
- **Tratar um OpsItem como uma conclusão sobre o incidente.** O OpsCenter organiza o trabalho operacional. A triagem humana ou uma lógica definida deve estabelecer a resposta de segurança.
- **Ignorar falhas parciais.** Confirme o estado resultante do recurso e torne as falhas visíveis no registro do incidente.
:::

:::exam-lens Foco no exame
- Diferencie a coordenação da resposta da autorização do IAM.
- Selecione um procedimento quando a correção for repetível e suas entradas e permissões puderem ser limitadas.
- Identifique diferenças no provisionamento de contas que afetam o acesso dos responsáveis entre contas.
- Equilibre a correção automática com a aprovação para ações de alto impacto.
:::

## Resumo

- Teste o acesso dos responsáveis em todas as contas e regiões em que se espera uma resposta.
- Restrinja as funções humanas e as funções de serviço do Automation às suas responsabilidades distintas.
- Valide as entradas do procedimento e o estado resultante antes de informar que a contenção foi bem-sucedida.
- Encaminhe sinais operacionais aos responsáveis sem tratar cada sinal como um incidente confirmado.
- Reserve ações de alto impacto para decisões explícitas e controles de auditoria.
