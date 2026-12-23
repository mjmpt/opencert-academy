---
id: saa-l-2.2b
exam: saa-c03
lang: pt-br
title: "Estratégias de recuperação de desastres: RPO, RTO e os quatro padrões de DR"
summary: "Escolha uma estratégia e verifique seu ponto de recuperação e seu tempo de restauração em um exercício de falha Regional."
---

:::brief O serviço de agendamento tem uma hora para se recuperar
Um grupo hospitalar executa o agendamento de consultas em Frankfurt. Para uma interrupção Regional, o objetivo de ponto de recuperação é de cinco minutos e o de tempo de recuperação é de uma hora. O backup atual é noturno e fica em Frankfurt. O responsável precisa escolher uma estratégia, verificar um agendamento restaurado de ponta a ponta e avisar à recepção quando o sistema está pronto para aceitar novas consultas.
:::

## Defina os dois tempos antes de projetar a recuperação

O objetivo de ponto de recuperação (RPO) é a perda de dados que a empresa tolera, expressa em tempo antes da interrupção. Se a interrupção simulada começa às 14:00 UTC, o objetivo de cinco minutos exige a recuperação das alterações feitas até pelo menos 13:55. Um registro de 13:57 no banco de dados de recuperação serve como evidência se as transações anteriores também estiverem intactas. Inclua registros em sequência nos dados de teste. Verifique o ponto de recuperação mais recente e procure intervalos sem registros. Inclua os dados da consulta e os eventos que o sistema usa para concluir um agendamento.

O objetivo de tempo de recuperação (RTO) é o tempo permitido entre a interrupção e a restauração de um nível de serviço acordado. Inicie a contagem às 14:00 no mesmo exemplo, ainda que o operador só perceba o alarme às 14:06. O intervalo inclui detecção, decisão, preparação de recursos, verificações da aplicação e retomada do serviço para o cliente. Registre quando o fluxo de agendamento é concluído pela primeira vez na Região de recuperação com a carga exigida. A disponibilidade do banco é uma etapa desse processo.

Registre o escopo dos objetivos. O serviço de agendamento pode adiar os lembretes por meio dia e ainda ter só uma hora para restaurar o agendamento. A fila de lembretes terá seu próprio requisito de recuperação e procedimento de reprocessamento. Para uma interrupção Regional, mantenha a definição da infraestrutura, a imagem da aplicação, a configuração de identidade e o runbook disponíveis a partir do ambiente de recuperação.

## Decida o que deve estar em execução

O [whitepaper de recuperação de desastres da AWS](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) compara quatro estratégias. O RTO e o RPO reais dependem da carga de trabalho. Use resultados dos exercícios para verificar se a implementação atinge os objetivos.

| Estratégia | O que fica disponível antes da falha | Como voltar a atender usuários |
|---|---|---|
| Backup e restauração | Dados recuperáveis e uma forma de recriar o ambiente | Restaure os dados, implante o ambiente e teste a aplicação antes de direcionar os usuários |
| Pilot light | Dados replicados e infraestrutura básica para recebê-los | Implante ou inicie os componentes da aplicação, disponibilize os dados recuperados e amplie a capacidade |
| Warm standby | Ambiente completo em execução com capacidade reduzida | Adapte o acesso aos dados ao cenário de recuperação e amplie a capacidade para a demanda de produção |
| Ativo-ativo em vários locais | Vários locais atendem tráfego de produção | Redirecione a capacidade e o tráfego conforme necessário, com o modelo de gravação e consistência já definido |

Em pilot light, a equipe precisa ativar componentes da aplicação antes de processar solicitações. Um warm standby já pode processar solicitações com capacidade reduzida. Em um banco com um único writer, a Região de recuperação pode executar leituras e verificações com o writer ainda na Região principal. Verifique se o ambiente consegue usar o caminho de gravação exigido. Quando uma réplica precisa ser promovida para aceitar agendamentos, meça esse tempo. Uma arquitetura ativo-ativo precisa definir quem grava cada dado ou usar uma camada de dados que suporte o modelo de concorrência da aplicação. Direcionar tráfego para duas Regiões, por si só, não resolve alterações concorrentes na mesma consulta.

Compare a frota em standby com os tempos observados no pilot light. Se implantar recursos levou vinte minutos em um exercício com dados já replicados, meça o restante. Dez minutos para a decisão, dez para recuperar os dados e vinte para as verificações de cliente completam a hora. Registre os tempos no runbook e identifique o responsável por cada decisão. Considere manter capacidade reduzida em standby se a ativação do pilot light for lenta ou inconsistente.

O AWS Elastic Disaster Recovery replica continuamente dados de servidores para uma área de preparação e pode iniciar instâncias de recuperação. Use-o quando a unidade de recuperação for um servidor. Meça os requisitos dos servidores recuperados, como acesso a serviços compartilhados e encaminhamento de tráfego. O AWS Backup pode automatizar backups programados e operações de cópia ou restauração compatíveis. A replicação mantém cópias atualizadas e também pode reproduzir uma exclusão indevida. Os pontos de recuperação permitem consultar e restaurar um estado anterior.

## Leia o registro de restauração e verifique o aplicativo

O [teste de restauração do AWS Backup](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) pode programar restaurações a partir de pontos de recuperação de recursos compatíveis. Ele registra os trabalhos e os tempos de conclusão. Uma validação opcional pode registrar se os dados restaurados passaram nas verificações. Se já existir um teste de restauração no ambiente isolado, consulte o trabalho na mesma Região. O comando de leitura seleciona campos da [referência do AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html). Substitua o identificador ilustrativo pelo ID do trabalho.

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

Anote os horários de criação e conclusão do trabalho e consulte o resultado da validação, quando existir. Execute as verificações no recurso restaurado e isolado antes que a janela de validação termine e o recurso possa ser removido. Use dados sintéticos de agendamento. Confirme se os registros esperados existem e se a aplicação consegue abri-los. Crie e consulte um agendamento descartável quando o recurso de teste permitir. Registre o horário do último registro recuperado e o horário da conclusão do agendamento.

Se o trabalho terminar com sucesso e a validação falhar, investigue a seleção dos dados, as dependências e a configuração da aplicação. Quando o próprio trabalho falhar antes dos testes de aplicação, obtenha o erro do trabalho de restauração. Compare a configuração necessária e o ponto de recuperação antes de tentar novamente.

## Calcule o resultado de um exercício Regional

Este exercício simulado aplica as estratégias da AWS ao ticket do hospital. Os horários são observações fictícias de um ensaio. Use medições próprias para estimar a recuperação da carga de trabalho.

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "Meça os dois objetivos de recuperação",
  "caption": "Ensaio hospitalar simulado com base no whitepaper de recuperação de desastres da AWS.",
  "trademark": "AWS é uma marca comercial da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {
      "id": "outage",
      "label": "Interrupção",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "Verificar o ponto de recuperação",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "Abrir o endpoint de recuperação",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "Concluir um agendamento pelo cliente",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "Inicie a contagem do RTO",
      "note": "A interrupção começa às 14:00 UTC. Inclua o tempo de detecção e aprovação na medição.",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "Meça os dados recuperados",
      "note": "O ponto de recuperação verificado é 13:56 UTC. A diferença de quatro minutos atende ao RPO de cinco minutos.",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "Verifique o endpoint de recuperação",
      "note": "Às 14:46 UTC, a equipe verifica uma gravação na Região de recuperação e autoriza a transferência do tráfego.",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "Meça a restauração do serviço",
      "note": "Às 14:52 UTC, o monitor externo conclui um agendamento no nível de serviço acordado. O RTO de 52 minutos atende ao objetivo de uma hora.",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

Antes de transferir o tráfego, verifique o ponto de recuperação, o endpoint de gravação e as dependências disponíveis. Ensaie a mudança do Route 53 usando um cliente com seu resolvedor DNS habitual. Alguns clientes podem ter respostas anteriores em cache. Planeje como impedir gravações na antiga Região principal depois da interrupção e reconciliar gravações já aceitas antes de redirecionar o tráfego de volta. Verifique a capacidade da aplicação, as cotas Regionais e o acesso de parceiros no ambiente de recuperação.

Se outro exercício restaurar o serviço em 43 minutos com um ponto de recuperação de 13:52, o resultado cumpre o RTO de uma hora e excede o RPO de cinco minutos em três minutos. Investigue o intervalo entre a última cópia acessível e a falha. Aumentar a capacidade da camada web pode reduzir o tempo para voltar a atender solicitações. Para reduzir a perda de dados, investigue a captura e a recuperação dos registros.

:::exam-lens Relacione o custo e o trabalho de recuperação aos requisitos
Quando a questão permite algumas horas para recriar o ambiente, verifique se os pontos de recuperação agendados atendem à perda de dados permitida. Para recuperar o serviço mais rápido, identifique os componentes já em execução e os que precisam ser iniciados ou ampliados. Meça os dados recuperados e a conclusão de uma solicitação de cliente em relação aos seus objetivos.
:::
