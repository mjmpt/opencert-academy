---
exam: aws-security-specialty
lang: pt-br
id: awsscs-l-003
title: Crie alarmes que produzam sinais de segurança úteis
summary: Escolha alarmes de métricas ou de logs, trate deliberadamente os dados ausentes e valide as notificações antes de
  depender de um alerta.
---

## Cenário

Uma empresa de logística vê o painel do CloudWatch ficar cinza para o alarme da taxa de erros de uma API crítica durante uma implantação. A equipe de plantão presumiu que cinza significava que estava tudo bem e não percebeu que a métrica havia parado de chegar. Um segundo alarme fica permanentemente vermelho porque usa um ARN de tópico do SNS inválido. O responsável pelo monitoramento precisa tornar os estados interpretáveis e verificar se as ações dos alarmes chegam a um responsável real.

## O que você precisa saber

### Métricas e logs respondem a perguntas diferentes

Um alarme de métrica do CloudWatch monitora uma métrica ou o resultado de uma expressão de matemática de métricas. Ele compara valores com um limite ao longo dos períodos de avaliação. Isso é útil quando uma carga de trabalho emite um sinal numérico estável, como falhas de solicitações ou profundidade da fila. As dimensões são importantes: uma métrica com namespace, nome ou conjunto de dimensões incorretos talvez não contenha os dados esperados pelo alarme.

Um alarme de log avalia os resultados de uma consulta agendada do CloudWatch Logs Insights. Ele pode detectar padrões nos dados de log sem criar primeiro filtros de métricas. Use-o quando a condição puder ser expressa naturalmente como uma consulta sobre eventos, como um padrão recorrente de rejeições de autenticação. Inclua no projeto a análise do custo da consulta, do agendamento, da retenção dos logs e do tempo de avaliação. Nem os alarmes de métricas nem os de logs entendem o contexto de negócios, a menos que o sinal ou a consulta o expressem.

Alarmes compostos combinam os estados de outros alarmes usando uma expressão de regra. Eles podem reduzir o ruído ao notificar somente quando uma combinação de condições for atendida. Por exemplo, um alarme de infraestrutura e um alarme de erros da aplicação podem precisar estar ambos em estado de alarme antes que uma notificação ampla de incidente seja enviada. Alarmes compostos podem enviar notificações do SNS e criar registros de investigação ou de incidentes, mas não podem executar ações do EC2 ou do Auto Scaling. Mantenha os alarmes subjacentes visíveis para diagnóstico.

### Estado e dados ausentes

Um alarme pode estar em `OK`, `ALARM` ou `INSUFFICIENT_DATA`. `INSUFFICIENT_DATA` não equivale automaticamente a sucesso nem a falha. Alguns recursos emitem métricas somente sob determinadas condições. A AWS cita como exemplo um volume do EBS desconectado, que talvez não envie dados de métrica. A interpretação correta depende do recurso monitorado e da cadência esperada do sinal.

Decida como os dados ausentes devem ser tratados. Para uma métrica de heartbeat, dados ausentes podem indicar falha da carga de trabalho ou do caminho de telemetria. Para uma métrica emitida somente quando há atividade, a ausência de um ponto de dados pode ser normal. Documente o comportamento esperado e configure adequadamente o tratamento de dados ausentes do alarme. Crie também monitoramento separado para os pipelines de telemetria quando uma falha neles puder tornar cegos alertas importantes.

### Ações e confiabilidade das notificações

Os alarmes do CloudWatch podem invocar ações como publicar no SNS, iniciar uma investigação ou criar um OpsItem ou incidente, dependendo do tipo de alarme. O CloudWatch não valida se as ações configuradas existem nem detecta todos os erros ao tentar invocar ações inexistentes. Salvar a configuração de um alarme não comprova que a notificação foi entregue.

Em geral, as ações dos alarmes são executadas quando o alarme muda de estado. As ações do Auto Scaling são uma exceção e podem continuar sendo invocadas uma vez por minuto enquanto o alarme permanecer no novo estado. Essa diferença é importante ao diagnosticar notificações duplicadas ou comportamentos repetidos de escalabilidade. Use o histórico do alarme para examinar as mudanças de estado e os horários. O CloudWatch retém o histórico dos alarmes por 30 dias. Portanto, exporte ou capture evidências separadamente se a política exigir uma retenção maior.

Alarmes de métricas entre contas podem monitorar métricas em outras contas quando a funcionalidade entre contas está habilitada. Algumas combinações têm limitações, incluindo alarmes compostos entre contas. A arquitetura de monitoramento centralizado deve levar em conta os tipos de alarme compatíveis e o acesso às métricas, sem presumir que todo alarme possa ser transferido sem alterações para a conta de segurança.

| Tipo de alarme | Entrada avaliada | Útil quando | Consideração de projeto |
|---|---|---|---|
| Alarme de métrica | Métrica ou resultado de matemática de métricas | Um sinal numérico tem significado estável | Namespace, dimensões, períodos e escolha de tratamento de dados ausentes corretos |
| Alarme de log | Resultado de consulta agendada do Logs Insights | Um padrão é mais fácil de expressar sobre eventos de log | Escopo da consulta, agendamento, permissões e disponibilidade dos logs |
| Alarme composto | Estados de outros alarmes | Uma combinação deve reduzir o ruído | Os estados subjacentes precisam continuar diagnosticáveis; não há suporte a ações do EC2 |

## Como funciona na prática

A equipe de logística monitora a contagem de erros de uma API e um heartbeat de telemetria. O alarme de erros avisa o responsável pelo serviço quando o limite definido é excedido nos períodos selecionados. O alarme de heartbeat trata dados ausentes como um problema, pois se espera que o agente publique continuamente. Isso impede que um coletor silencioso faça o painel principal parecer tranquilo.

A equipe configura um destino de notificação e, em seguida, valida esse destino em uma alteração controlada. Ela confirma o ARN e a política do tópico do SNS, verifica a assinatura e provoca uma transição segura de estado usando um alarme de teste que não seja de produção ou o mecanismo documentado `SetAlarmState`. Um estado forçado é temporário até a próxima comparação do alarme. Portanto, ele testa o caminho da notificação, mas não comprova que a métrica está correta. A equipe verifica separadamente se o alarme tem o namespace, o nome da métrica e as dimensões pretendidos.

Por exemplo, a revisão da definição do alarme registra estas decisões:

```text
Signal: Api5xxCount
Source: application metric from production service
Dimensions: Service=shipping-api, Environment=prod
Missing data: breaching for the independent telemetry heartbeat
Action: SNS topic owned by the on-call platform group
Test evidence: state transition, notification receipt, owner acknowledgement
```

A equipe evita configurar dados ausentes como violação do limite para todas as métricas. Algumas métricas são esparsas por natureza. Para essas métricas, o responsável compara o período do alarme com a emissão esperada e decide se um ponto ausente deve ser ignorado, tratado como violação do limite ou tratado como não violação. O motivo fica documentado para que alterações futuras não reduzam diferentes padrões de telemetria a uma única política.

Para reduzir notificações repetidas, a equipe cria um alarme composto com base em um alarme de integridade do serviço e um alarme de anomalia relevante para a segurança. O alarme composto envia uma notificação quando a combinação documentada é atendida. Os alarmes subjacentes permanecem no painel para consulta do responsável pela resposta. A equipe não usa um alarme composto para executar uma ação do EC2, pois esse tipo de ação não é compatível com ele.

Após a implantação, o responsável pelo monitoramento revisa o histórico do alarme, as transições de estado e as evidências de entrega. Se um alarme permanecer em `INSUFFICIENT_DATA`, a investigação verifica as condições de publicação de métricas do recurso, as dimensões, o acesso à conta e a Região. Se permanecer em `ALARM` sem notificação, a equipe verifica a ação configurada, as permissões do tópico, o status da assinatura e o histórico. Esses são caminhos de falha distintos e não devem ser reduzidos à afirmação vaga de que o CloudWatch está com problemas.

## Erros comuns

- **Interpretar `INSUFFICIENT_DATA` como um estado saudável.** Determine se a métrica deveria ter sido emitida e alerte sobre a ausência de telemetria quando apropriado.
- **Presumir que a ação do alarme foi validada.** Confirme se o destino existe e faça um teste seguro de notificação de ponta a ponta.
- **Usar um alarme de métrica para um padrão de eventos sem uma métrica.** Considere um alarme de log ou um fluxo de descobertas do serviço quando isso corresponder melhor ao sinal.
- **Deixar que um alarme composto oculte os estados de seus componentes.** Mantenha os alarmes subjacentes visíveis para diagnóstico.
- **Aplicar a mesma política de dados ausentes a todas as métricas.** Ajuste o comportamento à cadência esperada do sinal.
- **Confundir o teste do estado do alarme com a validação da métrica.** Um estado forçado testa a entrega da ação, não a definição da métrica.

## Foco no exame

- Escolha alarmes de métricas, de logs ou compostos de acordo com o sinal e a decisão pretendida.
- Interprete `INSUFFICIENT_DATA` em relação à publicação esperada da métrica.
- Verifique os destinos das ações e diferencie a avaliação do alarme da entrega da notificação.
- Use condições compostas para reduzir o ruído e manter os detalhes necessários ao diagnóstico.
- Considere as limitações entre contas e os tipos de ação em projetos centralizados.

## Resumo

- Alarmes de métricas avaliam valores de métricas, enquanto alarmes de logs avaliam resultados de consultas agendadas.
- Alarmes compostos combinam estados de alarmes e podem reduzir o ruído das notificações.
- O tratamento de dados ausentes precisa corresponder ao padrão esperado de publicação do sinal.
- O CloudWatch não valida as ações configuradas. Portanto, teste a entrega real.
- O histórico dos alarmes ajuda a diagnosticar transições de estado, mas tem retenção limitada.
