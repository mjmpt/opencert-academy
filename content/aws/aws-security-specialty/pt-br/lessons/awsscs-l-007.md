---
id: awsscs-l-007
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: pt-br
title: Rastreie eventos ausentes ao longo de um caminho de entrega do CloudTrail
summary: Use o status da trilha e os diagnósticos do destino para localizar o elo com falha em um caminho de entrega de eventos de auditoria.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Troubleshoot security monitoring, logging, and alerting solutions
  - Analyze the functionality, permissions, and configuration of resources
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-troubleshooting.html
  title: Troubleshooting issues with an organization trail (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - LatestDeliveryError
  - LatestCloudWatchLogsDeliveryError
  - fix the bucket policy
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
Uma seguradora regional relata que sua conta central de segurança não tem eventos de gerenciamento recentes de uma conta membro recém-inscrita. A trilha da organização está habilitada e as contas mais antigas continuam entregando eventos. O analista de plantão precisa distinguir uma falha no destino de um problema de inscrição na Região ou de política da organização antes de alterar os controles de acesso.
:::

## O que você precisa saber

### Siga o caminho do evento

A solução de problemas começa pela identificação de onde as evidências devem aparecer. Uma trilha do CloudTrail pode entregar arquivos de log a um bucket do S3 e também pode entregar eventos ao CloudWatch Logs. Esses são destinos separados, com permissões e campos de status distintos. Uma entrega saudável ao S3 não comprova que a entrega ao CloudWatch Logs também está saudável, e um grupo de logs do CloudWatch não comprova que todas as contas da organização estão contribuindo com eventos.

O objetivo de detecção do SCS-C03 inclui explicitamente analisar a funcionalidade, as permissões e a configuração dos recursos, além de corrigir logs ausentes. A página de tarefas da AWS lista como exemplos o registro de logs do Lambda, o registro de logs do API Gateway, as verificações de integridade e o registro de logs do CloudFront. O mesmo método disciplinado se aplica a várias fontes: confirme que o produtor está ativo, inspecione o destino e a função, verifique a política do destino e, em seguida, confira se a conta ou a Região esperada está no escopo.

Para uma trilha da organização, primeiro inspecione os detalhes da trilha e execute `get-trail-status`. `LatestDeliveryError` informa um erro de entrega ao destino do S3. `LatestCloudWatchLogsDeliveryError` informa um erro de entrega ao destino do CloudWatch Logs. Esses campos restringem o domínio da falha. Um tempo limite não aparece necessariamente como `LatestDeliveryError` do S3, portanto a ausência desse campo não comprova que todas as entregas foram concluídas. Use em conjunto o status real da trilha, o histórico de eventos, o horário de entrega e o conteúdo do destino.

### Diferencie falhas no destino de falhas de cobertura

Quando uma conta membro não tem eventos, verifique se a Região inicial da trilha é uma Região opcional. A AWS documenta que uma trilha da organização multirregional baseada em uma Região opcional não recebe atividades de contas membro que não habilitaram essa Região. Isso é um problema de escopo e inscrição, não um problema de política do bucket do S3. Inspecione também as políticas baseadas em recursos da organização. Uma negação explícita pode substituir as permissões concedidas por meio da função vinculada ao serviço do CloudTrail, portanto uma função que parece correta ainda pode estar bloqueada no limite da organização.

Quando não há arquivos no S3, inspecione os detalhes da trilha para verificar se há um aviso de entrega e confira a política do bucket. O CloudTrail precisa ter permissão para gravar no bucket designado. A AWS também documenta que uma trilha configurada incorretamente pode tentar novamente a entrega por 30 dias, portanto deixar um destino com falha sem supervisão pode ter consequências operacionais. Corrija a política do destino ou designe um bucket adequado e, em seguida, valide novas entregas em vez de presumir que as lacunas antigas serão preenchidas imediatamente.

Se a entrega ao S3 funcionar, mas o CloudWatch Logs estiver vazio, confira a política da função do CloudWatch Logs e o erro de entrega ao CloudWatch informado pela trilha. Não corrija a política do bucket para uma falha no caminho separado do Logs. Por outro lado, se apenas uma conta membro estiver ausente, verifique a inscrição dessa conta na Região e a política da organização antes de ampliar uma política central do destino. Solucionar o problema com alterações mínimas mantém a correção restrita ao limite com falha.

### Preserve as evidências durante o reparo

Registre a origem esperada do evento, a conta, a Região, o intervalo de tempo, o ARN da trilha e o destino. Compare esses dados com os horários da última entrega bem-sucedida e os campos de erro. Uma divergência de horário pode indicar que a janela de pesquisa ou a Região está incorreta, em vez de uma falha no pipeline. Uma anotação útil do incidente identifica tanto o comando de diagnóstico quanto o valor observado, pois um operador posterior precisa distinguir um campo vazio de um comando que nunca foi executado.

## Como funciona na prática

Para a conta informada, o analista verifica a trilha em sua Região inicial e, em seguida, executa:

```bash
aws cloudtrail get-trail-status --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-audit --region us-east-1
```

O comando retorna o status de entrega da trilha configurada. O analista registra `LatestDeliveryError`, `LatestCloudWatchLogsDeliveryError` e os horários de entrega mais recentes. Se houver um erro no S3, inspecione a política do bucket e os detalhes da trilha. Se houver um erro no campo do CloudWatch, inspecione a política da função do Logs. Se os dois caminhos de destino parecerem saudáveis, mas a conta membro estiver ausente, verifique se a conta habilitou a Região inicial da trilha e se uma política de recursos da organização não entra em conflito com a função vinculada ao serviço.

Uma sequência segura de reparo é:

1. Confirme o nome da trilha, a Região inicial e o ID da conta membro.
2. Leia o status antes de modificar qualquer política.
3. Associe o campo de status com falha ao respectivo destino.
4. Verifique a política específica ou a inscrição na Região responsável por esse caminho.
5. Corrija o defeito e, em seguida, confirme que um novo evento chega ao destino esperado.
6. Preserve os horários e a saída do status no registro do incidente.

Não trate uma edição de política do IAM como uma primeira medida genérica. Uma conta membro ausente porque não habilitou uma Região opcional continuará ausente após uma alteração na política do bucket. Da mesma forma, uma negação explícita no nível da organização não é corrigida pela concessão de mais permissões a uma função de entrega sem relação com o problema. Identifique o elo com falha antes de editar os controles.

### Comparação de diagnósticos

| Sintoma | Primeiro diagnóstico | Limite provável |
|---|---|---|
| `LatestDeliveryError` está preenchido | Detalhes da trilha e política do bucket do S3 | Acesso de gravação no destino do S3 |
| `LatestCloudWatchLogsDeliveryError` está preenchido | Detalhes da trilha e política da função do CloudWatch Logs | Autorização do destino do Logs |
| Uma conta membro está ausente | Região inicial e inscrição da conta na Região | Escopo de cobertura da organização |
| A política parece permissiva, mas a atividade da organização falha | Política de recursos da organização e interação com a função vinculada ao serviço | Negação explícita ou política da organização |
| Não há erro, mas o intervalo esperado está vazio | Confirme o horário do evento, a Região e o status de entrega | Escopo da pesquisa ou evidências atrasadas |

### Revisão de diagnóstico: compare uma conta-membro funcional com a conta nova

Use a mesma categoria de evento e Região nas duas contas para que a comparação isole a mudança de cadastro. Confirme se a conta nova ainda é membro da organização, se a trilha organizacional a inclui e se as configurações necessárias para eventos de gerenciamento se aplicam. Em seguida, verifique se a trilha informa uma falha de entrega e se a política do bucket central permite que a trilha organizacional esperada grave nele. A ausência de um objeto pode resultar de uma lacuna de cobertura ou de um problema no destino; por isso, não altere a política do bucket antes de conhecer o estado de entrega da trilha. Verifique se o evento foi gerado em uma Região coberta pela trilha e se o intervalo de tempo inclui o evento. Registre no chamado as configurações da trilha, o estado da conta e os detalhes do erro de entrega antes de corrigir uma causa. Após a mudança, verifique se um novo evento aparece centralmente e se as outras contas-membro continuam entregando registros. Essa comparação controlada reduz o risco de tentar resolver o sintoma concedendo acesso amplo de gravação ao destino ou alterando desnecessariamente configurações de toda a organização.

:::predict Contas mais antigas da organização entregam eventos de gerenciamento, mas uma conta cadastrada recentemente não tem registros recentes na conta de segurança. Que verificações distinguem problemas de cobertura de falhas no destino?
Verifique a cobertura da conta-membro e da Região na trilha organizacional; em seguida, inspecione o último estado de entrega da trilha e as permissões do destino na conta de segurança. Compare um evento conhecido e a chegada do objeto com uma conta-membro funcional; preserve as evidências da configuração atual antes de fazer uma correção específica.
:::
```oca-lab
{
  "id": "awsscs-007-member-trail-diagnosis",
  "type": "branch",
  "title": "Diferencie a cobertura da trilha para uma conta nova dos problemas de entrega",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "Uma conta cadastrada recentemente não tem eventos de gerenciamento centrais recentes, mas as contas-membro mais antigas continuam entregando registros. O que o analista de plantão deve comparar?",
      "choices": [
        {
          "label": "Conceda à conta nova acesso amplo ao bucket de segurança antes de verificar o estado da trilha.",
          "verdict": "avoid",
          "outcome": "Uma mudança ampla de permissões é feita sem evidências de que o destino rejeitou a entrega.",
          "explain": "Talvez a conta não esteja coberta ou a Região relevante esteja fora do escopo. Preserve as evidências atuais e identifique primeiro o limite em que ocorre a falha."
        },
        {
          "label": "Verifique o estado de membro, a cobertura da trilha organizacional e o escopo da Região; em seguida, compare o último estado de entrega da conta com o de uma conta-membro funcional.",
          "verdict": "best",
          "outcome": "O analista consegue determinar se a conta está fora da trilha ou se seus registros falham na entrega.",
          "explain": "Tanto a cobertura quanto a entrega podem explicar a ausência de objetos. Comparar as mesmas configurações e o estado com uma conta-membro funcional ajuda a restringir a causa.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "A trilha cobre a conta-membro e a Região, mas o estado de entrega informa uma negação pela política do bucket. Qual deve ser o próximo passo?",
      "choices": [
        {
          "label": "Altere as configurações de Região de toda a organização porque o erro do bucket menciona entrega.",
          "verdict": "avoid",
          "outcome": "A mudança altera o escopo, embora a falha registrada esteja no destino.",
          "explain": "Use o erro para escolher a correção. Uma negação pela política do bucket exige um ajuste específico no destino, não uma mudança de cobertura sem relação com o problema."
        },
        {
          "label": "Faça uma correção específica para quem grava pela trilha organizacional e confirme que um novo evento de gerenciamento chega centralmente.",
          "verdict": "best",
          "outcome": "A política corrigida é validada com novas evidências da conta-membro que antes estava ausente.",
          "explain": "Um erro de entrega aponta para o limite do destino. Corrija somente a condição necessária para quem grava e verifique a chegada de novos objetos e a continuidade da entrega."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Alterar a política do S3 para cada evento ausente.** Diferencie o status do S3 do status do CloudWatch Logs e da cobertura das contas.
- **Presumir que multirregional significa que todas as Regiões estão habilitadas.** Verifique a inscrição em Região opcional para a Região inicial da trilha.
- **Tratar uma função vinculada ao serviço como imune a uma negação explícita.** Inspecione as políticas de recursos da organização quando as permissões da função parecerem adequadas.
- **Interpretar um campo de erro vazio como prova de entrega.** Correlacione o status, os horários, os detalhes da trilha e os dados do destino.
- **Substituir um bucket antes de preservar o diagnóstico.** Capture primeiro o erro e a configuração da trilha e, em seguida, faça a correção específica.
- **Encerrar o incidente apenas após alterar a política.** Confirme que um novo evento chega ao destino pretendido.
:::

:::exam-lens Foco no exame
- Use `get-trail-status` para identificar qual canal de entrega informa um erro.
- Diferencie as permissões do bucket do S3 das permissões da função do CloudWatch Logs.
- Verifique a inscrição em Região opcional quando houver atividade ausente de uma conta membro na trilha da organização.
- Considere as políticas de recursos da organização que podem entrar em conflito com a função vinculada ao serviço do CloudTrail.
- Valide a recuperação com um novo evento e evidências no destino.
:::

## Resumo

- Os caminhos de entrega do CloudTrail ao S3 e ao CloudWatch Logs têm diagnósticos distintos.
- `LatestDeliveryError` indica um problema de entrega ao S3; o campo do CloudWatch Logs identifica o caminho separado.
- Uma trilha da organização pode omitir uma conta membro por causa da inscrição na Região ou de uma política da organização.
- Uma nova entrega bem-sucedida é uma evidência de recuperação mais sólida do que uma alteração de política isolada.
