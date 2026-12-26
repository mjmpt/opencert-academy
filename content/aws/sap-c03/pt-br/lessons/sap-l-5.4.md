---
id: sap-l-5.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.4
lang: pt-br
title: 'Projetar automação operacional e sistemas resilientes: runbooks, autocura e resposta orientada a eventos'
summary: Runbooks são código operacional revisado. Limites de tentativas impedem que ciclos de cura amplifiquem interrupções. Funções delimitadas
  limitam o raio de impacto da automação. A substituição sem diagnóstico oculta defeitos. Humanos mantêm as decisões novas, a automação mantém
  a repetição.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What is Amazon EventBridge (AWS)
  checked: 2026-12-10
  expect:
  - eventbridge
- url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
  title: What is AWS Lambda (AWS)
  checked: 2026-12-10
  expect:
  - aws lambda
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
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
Operadores repetem à mão as mesmas etapas de incidente: reiniciar um serviço travado, rotacionar um certificado expirado, drenar uma fila, e corrigir uma frota entre contas. Scripts vivem no notebook de uma pessoa, e cada execução depende de quem está de plantão. Você precisa de automação operacional que codifique runbooks, cure falhas conhecidas com segurança, e deixe aos humanos as decisões novas.
:::

## O que você precisa saber

### Runbooks de automação para operações conhecidas

A automação do AWS Systems Manager define runbooks como documentos de etapas, com entradas, aprovações, novas tentativas e notificações, executados sob funções delimitadas do IAM, em instâncias EC2, híbridas e agora em nuvem. A automação substitui os cliques no console para corrigir frotas, rotacionar credenciais vazadas, reiniciar serviços, coletar diagnósticos e executar as etapas de promoção em recuperação de desastres do Domínio 4. Cronogramas de associação executam janelas de manutenção fora do impacto ao negócio, e etapas de aprovação inserem portões humanos para ações destrutivas ou com impacto ao cliente. Versões de runbook são infraestrutura revisada como código, então a mudança operacional herda a disciplina de IaC em vez de scripts de notebook.

A execução orientada a eventos conecta sinais a runbooks. Alarmes do CloudWatch, regras do EventBridge sobre mudanças de estado e cronogramas do Scheduler acionam documentos de automação ou funções Lambda para remediações conhecidas, como reiniciar um membro não saudável de um grupo de destino, ou escalar um consumidor de fila. Barreiras limitam o raio de impacto da automação: alvos delimitados por tag, concorrência máxima, captura de erros e etapas de reversão, e condições automáticas de parada quando a remediação não melhora o sinal. Uma automação que reinicia um serviço com falha em loop, sem um contador, torna-se um amplificador de interrupção, então todo caminho de autocura precisa de limites de tentativas e escalonamento para humanos.

A revisão de segurança da automação merece o mesmo rigor que a revisão de código de produção, porque runbooks executam com privilégios reais contra frotas reais. A seleção de alvos por tag deve ser testada contra erros de tag, já que uma instância de desenvolvimento marcada incorretamente, incluída em um runbook de correção de produção, torna-se uma mudança não planejada, e a validação de parâmetros deve rejeitar alvos vazios ou curinga para documentos destrutivos. Controles de concorrência impedem que execuções sobrepostas disputem entre si durante alarmes oscilantes, e verificações de idempotência tornam a execução repetida segura quando eventos são entregues duas vezes. O projeto de notificações separa resumos rotineiros de sucesso de escalonamentos de exceção, porque operadores condicionados a ignorar automação falante perdem a única execução que precisa deles. Etapas de reversão precisam do mesmo teste que as etapas de ida, incluindo uma parada ensaiada para um runbook no meio da execução. Barreiras de custo fecham o ciclo, alarmando sobre o volume de execução da automação e sobre a capacidade de autocura criada, para que um defeito não possa converter a camada de automação em um motor ilimitado de escalonamento. Organizações que revisam runbooks trimestralmente, podam automações obsoletas e fazem game day dos caminhos perigosos mantêm a automação como um ativo, enquanto ambientes que acumulam scripts não revisados eventualmente encontram o incidente de automação que ensina a lição publicamente.

### Autocura e comportamento de sistemas resilientes

Sistemas resilientes se recuperam de falhas comuns sem envolvimento humano. O Auto Scaling substitui instâncias não saudáveis, verificações de integridade do balanceador de carga drenam destinos com falha, o Multi AZ do RDS faz failover diante da perda de zona, e consumidores de fila escalam a partir de sinais de profundidade. A autocura no nível do aplicativo inclui reciclagem de pools de conexão, atualização de cache diante da detecção de desatualização, e interruptores de recurso (feature flags) que desativam um caminho defeituoso sem reimplantação. Templates de infraestrutura recriam recursos perdidos de forma idêntica, o que é recuperação por substituição em vez de reparo. Esses mecanismos funcionam quando os sinais de integridade testam condições reais do usuário, como enfatizou a lição de observabilidade, e quando existe capacidade de substituição nas zonas sobreviventes.

O projeto de automação distingue cura de ocultação. A substituição repetida de instâncias diante de uma implantação ruim movimenta capacidade enquanto o defeito persiste, então a substituição baseada em integridade combina com sinais de reversão da implantação. A automação de rotação de certificados renova antes da expiração e valida o certificado novo nos alvos, porque uma falha silenciosa de rotação se torna a interrupção de amanhã. A automação de drenagem de fila escala consumidores até um máximo definido, com alarmes de custo, porque o escalonamento ilimitado de consumidores contra uma mensagem venenosa queima dinheiro, enquanto a dead letter queue aguarda inspeção humana. Cada automação registra as ações dela no CloudTrail e no histórico de execução do SSM, para revisão pós-incidente.

### Operações humanas sobre a automação

A automação cuida do conhecido e repetitivo, para que os operadores cuidem do novo e do consequente. A equipe de plantão recebe execuções, com painéis ligados, aprova etapas condicionadas, e escala quando os limites de tentativa da automação disparam. O ChatOps e ferramentas de incidente invocam runbooks, com a mesma delimitação de função da automação programada, mantendo um único caminho auditado de execução. Treinamentos e game days exercitam modos de falha da automação: um runbook, com alvos errados, um ciclo de cura contra uma implantação ruim, e uma regra do EventBridge disparando durante um incidente alheio. O acesso para invocar runbooks destrutivos é um conjunto privilegiado de permissões, revisto como o acesso de produção.

Métricas de excelência operacional provam que o sistema melhora. As medidas incluem tempo médio de detecção, tempo médio de remediação de falhas conhecidas, taxa de sucesso da automação, contagem de intervenções manuais e taxa de repetição de incidentes. Revisões trimestrais aposentam automações que não correspondem mais ao ambiente, e promovem etapas manuais de incidente a runbooks depois da segunda ocorrência. O exame espera que respostas de automação operacional combinem gatilhos do SSM Automation e do EventBridge, funções delimitadas, limites de tentativas, portões de aprovação e auditoria de execução, com humanos retidos para chamadas de julgamento. Essa combinação é o pilar de excelência operacional tornado concreto.

## Como funciona na prática

Codifique os cinco principais procedimentos manuais de incidente como runbooks de automação, acionados por alarmes e cronogramas. O bloco de comandos inicia um formato de execução de automação para um runbook de correção de frota.

```bash
aws ssm start-automation-execution --document-name AWS-RunPatchBaseline --parameters InstanceIds=tag:LogicalEnv=prod --region us-east-1
aws events put-rule --name checkout-auto-remediation --event-pattern file://pattern.json --region us-east-1
```

Passo 1: inventarie os procedimentos manuais repetidos a partir de chamados de incidente, e selecione os cinco principais, por frequência e risco. Reescreva cada um como um runbook versionado de automação, com funções delimitadas, tags de alvo, portões de aprovação e etapas de reversão.

Passo 2: acione remediações seguras conhecidas a partir de alarmes do CloudWatch, pelo EventBridge, com limites de tentativas, tetos de concorrência e escalonamento para o plantão quando os sinais não se recuperam.

Passo 3: adicione pares de autocura: substituição de instância baseada em integridade, com sinais de reversão de implantação, rotação de certificado, com alarmes de validação, e escalonamento de consumidor de fila, com tarefas de inspeção da dead letter queue.

Passo 4: meça mensalmente o sucesso da automação, o tempo médio de remediação e as contagens de intervenção manual, faça game day trimestral das automações perigosas, e promova cada etapa repetida e manual de incidente a um runbook depois da segunda ocorrência.

### Comparação

| Padrão de automação | Trata de | Barreira |
| --- | --- | --- |
| Runbook programado de automação | Correção, rotação e janelas de manutenção | Portões de aprovação e tags delimitadas de alvo |
| Remediação acionada por alarme | Etapas de recuperação de falhas conhecidas de serviço | Limites de tentativas, com escalonamento humano |
| Substituição baseada em integridade | Instâncias e destinos com falha | Sinais de reversão de implantação, para parar ciclos de movimentação |
| Escalonamento orientado a eventos | Profundidade de fila e demanda baseada em cronograma | Concorrência máxima e alarmes de custo |
| Interruptores de recurso (feature flags) | Caminho defeituoso de recurso em produção | Auditoria de mudança de flag e revisão do dono |

:::predict Uma correção automática acionada por um alarme reinicia um serviço com falha a cada minuto, mas a taxa de erros não cai e a capacidade de substituição continua crescendo. Que mudança o responsável pela automação deve fazer?
Interrompa a ação repetida e limite o runbook com um número máximo de tentativas, um limite de simultaneidade e uma condição clara de escalonamento. Verifique se um defeito de implantação ou uma falha de dependência está causando o sinal de integridade antes de reiniciar mais instâncias. Use uma função de escopo restrito e tags de destino, registre cada execução no histórico de auditoria e deixe explícito o comportamento de reversão ou interrupção. Encaminhe o incidente não resolvido a uma pessoa, junto com o painel e o contexto do runbook vinculados. A correção automática deve tratar um modo de falha conhecido, não ampliar um problema desconhecido.
:::

:::warning Armadilhas comuns
- Automatizar um ciclo de reinicialização sem limite de tentativas contra uma implantação defeituosa.
- Rodar runbooks sob funções amplas de administrador, em todas as contas.
- Curar instâncias enquanto se oculta o defeito de implantação que continua falhando nas verificações de integridade.
- Manter runbooks como scripts de notebook, fora do controle de versão e da auditoria.
- Acionar automação destrutiva a partir de alarmes, sem aprovação nem condição de parada.
:::

:::exam-lens Foco do exame
- Codifique procedimentos repetidos como runbooks versionados de automação, com funções delimitadas.
- Acione remediações seguras a partir de alarmes e cronogramas, pelo EventBridge.
- Limite toda automação com limites de tentativas, tetos de concorrência e escalonamento.
- Combine a autocura com sinais de reversão, para que os defeitos apareçam em vez de movimentar.
- Meça o tempo de remediação e promova etapas manuais repetidas a runbooks.
:::

## Resumo

- Runbooks são código operacional revisado.
- Limites de tentativas impedem que ciclos de cura amplifiquem interrupções.
- Funções delimitadas limitam o raio de impacto da automação.
- A substituição sem diagnóstico oculta defeitos.
- Humanos mantêm as decisões novas, a automação mantém a repetição.
