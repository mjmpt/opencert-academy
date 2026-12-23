---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: pt-br
title: "Estratégias de recuperação de desastres: RPO, RTO e os quatro padrões de DR"
summary: "Escolha uma estratégia de recuperação e verifique seu ponto de recuperação e o tempo para restaurar o serviço durante um exercício Regional."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief O serviço de agendamento precisa se recuperar em uma hora
Um grupo hospitalar executa o agendamento de consultas em Frankfurt. A empresa define um recovery point objective de cinco minutos e um recovery time objective de uma hora para uma interrupção Regional. O backup atual é executado todas as noites e permanece em Frankfurt. A pessoa responsável pela recuperação precisa selecionar uma estratégia, medir uma consulta restaurada de ponta a ponta e informar à recepção quando será seguro aceitar novos agendamentos.
:::

## Defina os dois tempos antes de desenhar o site de recuperação

Recovery point objective (RPO) é a quantidade de perda de dados que a empresa tolera, expressa como o tempo anterior à interrupção. Se a interrupção simulada começa às 14:00 UTC, a meta de cinco minutos exige recuperar mudanças até pelo menos 13:55. Um registro criado às 13:57 no banco de recuperação só é uma evidência útil se as transações anteriores também estiverem intactas. Coloque marcadores ordenados nos dados de treinamento, verifique o ponto recuperável mais recente e procure lacunas. Inclua detalhes da consulta e todos os eventos relacionados necessários para concluir um agendamento.

Recovery time objective (RTO) é o tempo decorrido máximo, desde a interrupção até a restauração de um nível de serviço acordado. No mesmo exemplo, inicie o relógio às 14:00, mesmo que o operador só perceba o alarme às 14:06. O tempo de recuperação inclui detecção, decisão, preparação de recursos, verificações do aplicativo e retorno do cliente ao serviço. Registre a primeira ocasião em que um fluxo de agendamento acordado se completa na Região de recuperação sob a carga exigida. Um banco marcado como disponível é apenas uma etapa dessa linha do tempo.

Documente o escopo de cada objetivo. O serviço de agendamento pode adiar e-mails de lembrete por meio dia, mas ter somente uma hora para restaurar consultas. A fila de lembretes então tem seu próprio requisito de recuperação e procedimento de replay. Em uma interrupção Regional, a equipe também precisa de uma cópia da definição de infraestrutura, imagem do aplicativo, configuração de identidade e runbook acessível pelo ambiente de recuperação.

## Decida o que deve estar em execução

Use o [whitepaper de recuperação de desastres da AWS](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) para comparar quatro arranjos. O RTO e o RPO reais dependem da carga de trabalho. Use medições dos exercícios para decidir se a implementação atende às metas.

| Estratégia | O que existe antes do incidente | Trabalho necessário para atender usuários |
|---|---|---|
| Backup e restore | Dados recuperáveis e uma forma de recriar o stack | Restaurar dados, implantar o ambiente e testar o aplicativo antes de direcionar usuários |
| Pilot light | Dados replicados e infraestrutura principal necessária para recebê-los | Implantar ou iniciar componentes do aplicativo, disponibilizar os dados recuperados e escalar |
| Warm standby | Ambiente completo em execução com capacidade reduzida | Adaptar acesso aos dados ao cenário de recuperação e escalar para a demanda de produção |
| Multi-site active/active | Vários sites já atendem tráfego de produção | Redirecionar capacidade e tráfego conforme necessário, com desenho de gravação e consistência estabelecido |

Um pilot light mantém componentes de aplicativo que precisam ser ativados antes de o site processar solicitações. Um warm standby já pode atender solicitações com capacidade reduzida. Em um desenho de banco com writer único, o standby pode executar leituras e verificações de integridade enquanto o writer normal continua na Região primária. Ao classificar o standby completo, confira como o caminho de gravação necessário pela carga será disponibilizado. Uma réplica que precisa ser promovida antes de aceitar qualquer agendamento ainda é uma dependência de recuperação cujo tempo deve ser medido. Multi-site active/active exige propriedade explícita das gravações ou uma camada de dados compatível com o modelo de concorrência do aplicativo. Enviar tráfego a duas Regiões, por si só, não resolve mudanças concorrentes no mesmo agendamento.

Para o hospital, compare o custo da frota standby com as evidências de tempo do pilot light. Se a equipe já replicou dados e consegue implantar capacidade em 20 minutos durante um ensaio, meça também o restante do fluxo. Uma decisão de dez minutos, dez minutos de recuperação dos dados e vinte minutos de verificações do cliente levam o exercício a exatamente uma hora. Coloque esses tempos em um runbook e atribua um responsável a cada decisão. Mantenha um standby de capacidade reduzida se a ativação do pilot light for lenta demais ou inconsistente nos ensaios repetidos.

AWS Elastic Disaster Recovery replica continuamente dados de servidores de origem para uma área de staging e pode iniciar recovery instances quando necessário. Ele ajuda quando a unidade de recuperação é um servidor. Meça as dependências do stack recuperado, incluindo acesso a serviços compartilhados e como o tráfego chega ao servidor. AWS Backup pode automatizar backups programados e operações compatíveis de cópia ou restore. Replicação mantém cópias atualizadas, mas também pode propagar uma exclusão acidental. Recovery points dão à equipe um estado histórico para inspecionar e restaurar.

## Leia o registro de restore e verifique o aplicativo

AWS Backup [restore testing](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) pode programar restaurações de recovery points para recursos compatíveis. O serviço registra os jobs e seus tempos de conclusão. Uma validação opcional separada pode informar se os dados restaurados passaram nas verificações. Se houver um job de restore testing existente em um sandbox, use a mesma Região do job para inspecioná-lo. O comando a seguir usa a [referência AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html) e projeta campos selecionados. Substitua o ID ilustrativo do job. Esta operação é somente leitura.

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

Registre os timestamps de criação e conclusão do job. Depois, inspecione o resultado de validação, quando um tiver sido enviado, junto das verificações reais dos dados. Execute essas verificações no recurso restaurado e isolado antes que a janela de validação termine e os recursos de teste fiquem elegíveis para limpeza. Use dados sintéticos de consultas. Confirme que os registros marcadores conhecidos estão presentes, que o aplicativo de agendamento consegue abri-los e que uma reserva descartável pode ser criada e lida novamente, se o recurso de teste oferecer suporte à operação. Mantenha no registro do exercício o timestamp do registro recuperado e o horário da reserva bem-sucedida.

Se o job for concluído, mas a validação falhar, use as evidências de validação para decidir se o problema é a seleção de dados, uma dependência ausente ou a configuração do aplicativo. Um job de teste também pode falhar antes de qualquer verificação do aplicativo. Nesse caso, colete o erro do job de restore e compare a configuração obrigatória do recurso e o recovery point com a próxima tentativa.

## Calcule o resultado de um exercício Regional

Este exercício simulado aplica os padrões AWS de recuperação de desastres ao chamado do hospital. Os timestamps representam observações de um ensaio fictício. Eles não predizem os tempos de recuperação de serviços AWS.

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "Meça os dois objetivos de recuperação",
  "caption": "Ensaio simulado de hospital baseado no whitepaper de recuperação de desastres da AWS.",
  "trademark": "AWS é uma marca comercial da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada à AWS.",
  "nodes": [
    {"id": "outage", "label": "Interrupção", "sub": "14:00 UTC"},
    {"id": "data", "label": "Verificar o recovery point", "sub": "13:56 UTC"},
    {"id": "ready", "label": "Abrir endpoint de recuperação", "sub": "14:46 UTC"},
    {"id": "client", "label": "Concluir agendamento do cliente", "sub": "14:52 UTC"}
  ],
  "steps": [
    {"label": "Inicie o relógio do RTO", "note": "A interrupção começa às 14:00 UTC. Inclua no tempo a detecção e a aprovação.", "activeNodes": ["outage"]},
    {"label": "Meça os dados recuperados", "note": "O recovery point verificado é 13:56 UTC. A lacuna de quatro minutos atende ao RPO de cinco minutos.", "activeNodes": ["data"]},
    {"label": "Confira o endpoint de recuperação", "note": "Às 14:46 UTC, a equipe verifica uma gravação na Região de recuperação e habilita o corte de tráfego.", "activeNodes": ["ready"]},
    {"label": "Meça a restauração", "note": "Às 14:52 UTC, o probe externo conclui um agendamento no nível de serviço acordado. O RTO de 52 minutos atende ao objetivo de uma hora.", "activeNodes": ["client"]}
  ]
}
```

Antes de direcionar usuários, confira o ponto no tempo selecionado, o endpoint gravável e as dependências preservadas. Ensaie a mudança do Route 53 a partir de um cliente que usa seu resolver DNS normal. Alguns clientes podem manter em cache a resposta DNS anterior. Revise também como os operadores impedirão gravações de consultas no antigo primary após a interrupção e conciliarão gravações já aceitas antes de direcionar o tráfego de volta. A prontidão do site inclui capacidade do aplicativo, quotas regionais de serviços relevantes e controles de acesso de parceiros no caminho de recuperação.

Se um exercício posterior restaurar o serviço em 43 minutos com um ponto recuperado às 13:52, o resultado atende ao RTO de uma hora e não atende ao RPO de cinco minutos em três minutos. A equipe deve investigar a lacuna entre a cópia mais recente disponível e a interrupção. Comprar mais capacidade web pode melhorar o tempo para atender tráfego, enquanto o ponto de recuperação desatualizado exige trabalho de captura e recuperação de dados.

:::exam-lens Associe custo e trabalho de recuperação aos requisitos
Quando o cenário permite algumas horas para recriar um stack, identifique se recovery points programados atendem à meta de perda de dados. Para um objetivo de serviço mais restrito, pergunte quais componentes já executam no site de recuperação e quais precisam iniciar ou escalar. Meça os dados recuperados e um fluxo completo do cliente em relação aos seus objetivos separados.
:::
