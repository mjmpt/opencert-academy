---
id: awsscs-l-008
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: pt-br
title: Reparar a entrega de logs do Lambda verificando a função e o grupo de logs
summary: Diagnostique o registro de logs do Lambda verificando as permissões da função de execução, o grupo de destino e o tempo para as evidências
  aparecerem.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Remediate misconfiguration of resources
  - troubleshooting missing logs
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda Event Function logs to CloudWatch Logs
  checked: '2026-12-13'
  expect:
  - logs:CreateLogGroup
  - logs:CreateLogStream
  - logs:PutLogEvents
  - 5 to 10 minutes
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
Uma equipe de serviços de pagamento implanta uma função do Lambda para inspecionar metadados de transações suspeitas. A função retorna invocações bem-sucedidas, mas o grupo do CloudWatch Logs está vazio durante a análise de um incidente. O engenheiro de plataforma precisa determinar se a função não está emitindo logs, se não tem permissões de envio ou se grava em outro grupo configurado.
:::

## O que você precisa saber

### O produtor e o destino

O Lambda captura automaticamente os logs de invocação e os envia ao CloudWatch Logs quando a função de execução tem as permissões necessárias. O nome padrão do grupo de logs é `/aws/lambda/<function-name>`. Uma função pode ser configurada para usar outro grupo de logs, portanto um grupo padrão vazio não é evidência suficiente de que a entrega falhou. Comece pela configuração da função e pela função de execução realmente associada à versão ou ao alias implantado.

A AWS documenta três ações necessárias do CloudWatch Logs para o envio de logs pelo Lambda: `logs:CreateLogGroup`, `logs:CreateLogStream` e `logs:PutLogEvents`. Cada uma corresponde a uma etapa diferente. Uma função pode conseguir criar um fluxo, mas não gravar eventos, ou pode não conseguir criar o grupo no primeiro uso. Adicionar permissões administrativas amplas oculta qual ação está faltando e amplia desnecessariamente a autoridade da função. Compare a política efetiva da função com as ações necessárias e o escopo de recursos usado pelo grupo de logs configurado.

A política gerenciada `AWSLambdaBasicExecutionRole` é uma forma documentada de fornecer essas permissões. Em um ambiente rigidamente controlado, a organização pode gerenciar uma política equivalente com privilégios mínimos. O diagnóstico importante não é apenas o nome da política. Confirme se a função assume a função de execução pretendida e se as permissões efetivas permitem as operações de envio para o grupo e os fluxos selecionados.

### Diferencie logs ausentes de visibilidade atrasada

A AWS observa que os logs podem levar de 5 a 10 minutos para aparecer após uma invocação. Registre o horário da invocação e aguarde um intervalo adequado antes de declarar perda. Verifique o grupo de logs configurado para a função e consulte esse grupo para o intervalo de tempo relevante. Confirme também se a invocação ocorreu na conta e na Região esperadas. Uma métrica de invocação bem-sucedida não comprova que os eventos de log foram entregues, e uma consulta vazia na Região ou no grupo errado não prova muita coisa.

Se o grupo de logs existir, mas não houver novos fluxos ou eventos, verifique as permissões da função e a saída do ambiente de execução. Se houver eventos em outro grupo, o problema provavelmente está em uma suposição na busca de monitoramento ou no painel. Se apenas uma função nova estiver sem grupo, a falta de permissão para criar o grupo pode ser a causa. Se o grupo existir, mas o fluxo estiver ausente ou desatualizado, inspecione a autorização para criar fluxos e gravar eventos.

Instruções personalizadas de registro podem adicionar contexto à saída capturada pelo ambiente de execução. Mantenha os logs de segurança úteis e limitados: inclua identificadores de correlação e categorias de falha, mas não grave credenciais, dados completos de pagamento nem cargas úteis sensíveis em um log operacional geral. O reparo do registro de logs não deve criar um incidente de exposição de dados. Quando uma função registra eventos estruturados, verifique se a consulta e o alerta usam os nomes de campo realmente emitidos por essa versão.

## Como funciona na prática

Use uma invocação de teste controlada com um identificador de solicitação inofensivo. Primeiro, leia a configuração da função e identifique sua função de execução e seu grupo de logs. Em seguida, inspecione a política da função e invoque a função uma vez. Após o intervalo de visibilidade documentado, consulte o grupo identificado pelo horário do teste.

```bash
aws lambda get-function-configuration --function-name risk-inspector --region us-east-1
aws iam get-role --role-name risk-inspector-execution
aws lambda invoke --cli-binary-format raw-in-base64-out --function-name risk-inspector --payload '{"requestId":"log-check-2026-12-13"}' response.json --region us-east-1
```

O arquivo de resposta descreve o resultado da invocação; ele não é o registro de log. O analista usa a configuração retornada da função para determinar o grupo de destino e verifica se a função de execução tem as três ações necessárias do Logs. Importa a função de execução implantada, não uma função de nome semelhante associada a uma função de desenvolvimento.

Uma correção de escopo restrito pode adicionar apenas a ação de log que falta para os recursos de log esperados. Se a função usar um grupo de logs personalizado, verifique se a configuração e a política são compatíveis. Se a política gerenciada básica for selecionada, confira se ela está associada à função usada atualmente pela função do Lambda. Evite editar a função de um operador humano, pois o produtor assume sua função de execução durante a invocação.

Após corrigir a política, invoque a função novamente e pesquise o novo identificador de solicitação. Confirme o horário do evento, o grupo e o fluxo. Se o grupo estiver preenchido, mas o alerta de segurança ainda não for acionado, examine a consulta do alerta, o filtro de métrica ou a configuração do alarme. A entrega do produtor e a detecção subsequente são etapas distintas. O envio bem-sucedido de logs não comprova que uma consulta reconheça o evento nem que uma ação de alarme seja válida.

### Comparação de diagnóstico

| Observação | Verificação | Interpretação |
|---|---|---|
| Não há grupo padrão, mas há um destino personalizado configurado | Configuração de registro de logs da função | A busca pode estar usando o grupo errado |
| Uma função nova não tem grupo após a invocação | Permissão `CreateLogGroup` e função efetiva | A criação inicial do destino pode estar bloqueada |
| O grupo existe, mas nenhum fluxo de eventos aparece | `CreateLogStream` e horário da invocação | Problema de criação do fluxo ou de tempo |
| O fluxo existe, mas nenhum evento é gravado | `PutLogEvents` e saída do ambiente de execução | Permissão de gravação ou comportamento do produtor |
| Os logs aparecem após vários minutos | Intervalo de tempo da consulta e atraso de ingestão | Atraso de visibilidade, não necessariamente perda |

### Use uma comparação controlada

Quando a função tiver várias versões ou aliases publicados, compare a configuração de registro de logs e a função de execução da versão que realmente recebeu tráfego. Às vezes, as equipes corrigem a função associada a `$LATEST` enquanto a produção invoca uma versão numerada com outra configuração de função. Verifique juntos o destino da invocação, a versão da função e o ARN da função. Um teste com o nome da função sem qualificador pode usar uma configuração diferente daquela usada por um mapeamento de origem de eventos ou por uma integração de API que usa um alias.

Para manter um registro conciso das evidências, capture o nome e a versão da função, a Região, o horário da invocação, o ARN da função de execução, o grupo de logs configurado e o identificador de solicitação de teste. Oculte cargas úteis e credenciais. Se a função foi atualizada, registre a alteração da política e teste somente depois que a nova configuração estiver ativa. Em seguida, confirme que o evento correspondente aparece no fluxo de destino. Isso evita uma falsa declaração de recuperação com base em logs de outra implantação ou em uma invocação manual que não seguiu o caminho de produção.

### Revisão de logs: verifique separadamente a origem e o destino

O estado de invocação bem-sucedida confirma que o manipulador terminou, mas não que um registro de log chegou ao grupo em análise. Inspecione a Região configurada para a função e o nome do grupo de logs, e verifique se a função cria ou usa outro grupo. Confira se a função de execução tem as ações necessárias do CloudWatch Logs e o escopo de recursos correto; em seguida, examine erros recentes que indiquem gravações negadas. Conceder permissões amplas não é a primeira etapa de diagnóstico. Compare uma invocação controlada que emita um marcador distinto e sem dados confidenciais com o grupo e o horário esperados. Se o marcador aparecer em outro lugar, corrija a suposição ou configuração do destino; se nenhum registro aparecer e houver um erro de permissão, faça a menor alteração aprovada na função e teste novamente. Não grave segredos nem dados de transações na saída de diagnóstico. Concentre a revisão em saber se a origem emitiu o registro, se a função pôde entregá-lo e se a pessoa que revisa consultou o destino correto.

:::predict As invocações do Lambda são bem-sucedidas, mas o grupo esperado do CloudWatch Logs está vazio durante a revisão. O que a pessoa responsável pela plataforma deve comparar antes de alterar permissões?
Verifique se a função emite dados na saída padrão ou pela biblioteca de registro, inspecione o grupo de logs e a Região configurados e compare as permissões de log da função de execução com erros recentes de entrega. Confirme o grupo esperado e uma invocação recente antes de concluir que a causa é a falta de permissões.
:::

:::warning Armadilhas comuns
- **Inspecionar apenas o grupo padrão.** Leia o destino configurado para a função, pois ele pode ser alterado.
- **Conceder amplo acesso ao Logs imediatamente.** Identifique qual ação necessária está faltando e limite o escopo da correção.
- **Verificar a função do desenvolvedor.** O Lambda usa sua função de execução, portanto inspecione a função associada à função implantada.
- **Pesquisar imediatamente após a invocação.** Considere o intervalo documentado de 5 a 10 minutos para a visibilidade.
- **Confundir sucesso da invocação com sucesso do registro de logs.** A execução do ambiente de execução e a entrega ao CloudWatch têm evidências distintas.
- **Registrar entradas sensíveis para comprovar a entrega.** Use um marcador de correlação inofensivo e mantenha os dados de cargas úteis fora dos logs de diagnóstico.
:::

:::exam-lens Foco no exame
- Identifique a função de execução do Lambda e o grupo de logs do CloudWatch configurado.
- Lembre-se das três permissões de envio: criar grupo, criar fluxo e inserir eventos de log.
- Diferencie falhas de autorização da função de um grupo, Região ou intervalo de tempo incorretos.
- Considere o atraso documentado antes de os logs aparecerem.
- Verifique a entrega com um novo evento de teste sem dados sensíveis.
:::

## Resumo

- O registro de logs do Lambda depende das permissões associadas à função de execução.
- O destino padrão é `/aws/lambda/<function-name>`, mas outro grupo pode ser configurado.
- A criação de grupos, a criação de fluxos e a gravação de eventos exigem ações distintas do Logs.
- Confirme novas evidências após uma invocação de teste segura antes de encerrar o problema.
