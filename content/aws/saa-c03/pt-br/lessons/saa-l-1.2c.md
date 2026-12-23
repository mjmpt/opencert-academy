---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: pt-br
title: "Detecção de ameaças e governança: GuardDuty, Macie, Inspector, Security Hub CSPM, Config e CloudTrail"
summary: "Associe cada serviço de segurança da AWS às evidências que produz e verifique um fluxo da detecção à revisão com uma descoberta de treinamento."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A fila de segurança tem várias descobertas sobre a mesma conta
Um varejista recebe uma descoberta de detecção de ameaças, uma descoberta de vulnerabilidade de imagem e um relatório de que um bucket do S3 contém dados sensíveis. A auditoria também pergunta quem alterou um security group. O ticket de resposta deve identificar qual serviço produziu cada sinal, quem é o responsável pelo recurso afetado e como a equipe verificará que o problema foi resolvido.
:::

## Selecione a fonte de evidência a partir da pergunta

| Pergunta | Serviço | Evidência |
|---|---|---|
| Há atividade que exige investigação de ameaças? | Amazon GuardDuty | Uma descoberta de detecção de ameaças com contexto de serviço, recurso e evento |
| Qual carga de trabalho compatível tem vulnerabilidade de software ou exposição indesejada? | Amazon Inspector | Uma descoberta para uma instância EC2, imagem ECR ou função Lambda compatível |
| Onde o ambiente do S3 pode conter dados sensíveis? | Amazon Macie | Resultados de descoberta ou uma descoberta de dados sensíveis |
| A configuração atual do recurso cumpriu a regra aprovada? | AWS Config | Histórico de configuração e conformidade para recursos registrados compatíveis |
| Quem fez uma solicitação de API ou de conta registrada? | AWS CloudTrail | Um evento com identidade, hora e detalhes da API registrada |
| Como revisar descobertas e controles de segurança configurados em um só lugar? | AWS Security Hub CSPM | Descobertas centrais e resultados de controles para contas e Regiões configuradas |

O GuardDuty usa fontes fundamentais que incluem eventos de gerenciamento do CloudTrail, logs de fluxo da VPC associados ao EC2 e logs DNS. Planos de proteção podem adicionar cobertura para outras fontes relevantes. Determine a habilitação e a cobertura para as contas e Regiões que a equipe suporta. Uma descoberta é um sinal contextualizado para revisão de um analista. Ela não prova sozinha o impacto no negócio nem identifica a correção adequada. Compare o carimbo de data e hora da descoberta com mudanças aprovadas, conta afetada e sessão de função envolvida antes de decidir qual ação o incidente exige.

O Inspector verifica cargas de trabalho compatíveis e relata problemas de software ou exposição onde há cobertura. A resposta a uma imagem vulnerável deve incluir verificar qual digest está realmente implantado, reconstruir a partir de uma base atualizada adequada e verificar o novo digest implantado e o status da nova verificação. Corrigir uma tag de imagem em um registro não substitui tarefas que já executam camadas antigas. Se um problema documentado não tiver correção prática disponível, encaminhe o caso pelo processo de revisão da organização e registre a carga de trabalho afetada separadamente do serviço que a relatou.

O Macie pode descobrir dados sensíveis no S3 usando descoberta automatizada ou trabalhos de descoberta configurados. Confirme o escopo de busca e se há amostragem. Use dados sintéticos para treinamento e verifique se as descobertas são entregues à fila de revisão com controle de acesso. Evite incluir dados pessoais reais nas notas de investigação. Uma descoberta de dados pode levar a verificar quais principais têm acesso e se os responsáveis pelo bucket, classificação e retenção conseguem localizar o objeto com segurança. Ela não determina sozinha qual grupo de negócios deve ver cada conjunto de dados envolvido.

## Recupere uma descoberta de treinamento da sua conta e Região de origem

O [exemplo do GuardDuty na AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html) recupera detalhes de uma descoberta existente. Esta adaptação exibe apenas seu ID, categoria, severidade e última atualização. Ela pressupõe um detector existente e uma descoberta de treinamento aprovada em um ambiente isolado. Substitua o ID do detector e o ID da descoberta na Região correta. O comando lê a descoberta e mantém seu estado inalterado.

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

Registre o serviço de origem, ID da descoberta, conta proprietária, Região e carimbo de data e hora. Compare-os com a cópia no sistema central se essa integração estiver habilitada. Verifique se o fluxo de revisão cria um incidente para a descoberta esperada e registra uma atualização no mesmo incidente se recebê-la novamente. Um evento repetido pode ser um estado posterior de uma descoberta existente. Remova duplicidades usando os identificadores de origem conforme apropriado e mantenha contexto suficiente para distinguir eventos distintos que afetam o mesmo recurso.

Teste como o ticket recebe um responsável. Por exemplo, uma descoberta do ECR segue o responsável pela implantação da aplicação, enquanto uma descoberta de classificação de dados segue o proprietário dos dados e a equipe de segurança em nuvem. Uma descoberta grave compartilhada deve chegar rapidamente ao fluxo de incidentes acordado. Anote quais evidências o responsável deve capturar na resolução, como um novo identificador de implantação e nova verificação válida ou uma política de acesso corrigida e verificação a partir do cliente pretendido. Atribuir um ticket e provar a recuperação são etapas distintas.

## Compare mudanças, estado atual e expectativas de política

Use o CloudTrail para identificar a atividade registrada que modificou um security group e verificar a identidade e o horário. Use o AWS Config para a configuração registrada do recurso compatível antes ou depois de uma mudança e para conformidade em relação à regra esperada. Inspecione as configurações de registro e entrega. Algumas operações em nível de objeto exigem coleta de eventos de dados, então verifique a cobertura relevante antes de supor que a trilha deve conter um acesso a dados específico. Se um evento não aparecer, use as configurações de registro e o status de entrega para avaliar quais evidências estão disponíveis.

O Security Hub CSPM avalia padrões de segurança configurados e pode agregar descobertas de serviços compatíveis e contas e Regiões habilitadas. A revisão central simplifica atribuir responsáveis, mas o serviço de detecção original continua útil para detalhes. Antes de relatar cobertura em toda a organização, compare contas membro e Regiões com o inventário pretendido e avalie casos em que o serviço de origem estava desabilitado ou não configurado. Faça uma amostra de descoberta sintética em cada segmento importante de cobertura e verifique a propagação pela integração configurada. Verifique também a ausência de dados pessoais sensíveis em notificações e títulos de incidentes.

:::exam-lens Escolha um serviço pela evidência necessária
Use o GuardDuty para detecção de ameaças, Inspector para descobertas de cargas de trabalho compatíveis, Macie para dados sensíveis no S3, Config para configuração registrada e CloudTrail para atividade registrada. Use o Security Hub CSPM para revisar controles configurados e descobertas agregadas. Verifique qual conta, Região e plano de proteção produziram a evidência.
:::

## Transfira uma descoberta com evidências e responsabilidade

Quem responde deve registrar o ARN da descoberta, Região do detector, conta de origem, tipo, recurso e janela do evento. Mantenha identificadores brutos da carga de trabalho no registro restrito do incidente. Use uma descoberta de teste aprovada para o ensaio. Atribua um responsável para preservar a telemetria e um proprietário da aplicação para verificar o comportamento esperado da carga de trabalho. Eles podem comparar a janela da descoberta com a linha do tempo de implantações e decidir se a atividade do recurso era esperada.

Suponha que uma mudança agendada de security group ocorreu em uma carga de trabalho adjacente na mesma hora. Recupere o evento de API relevante no CloudTrail e compare seu ID de recurso e carimbo de data e hora com o recurso do GuardDuty. Em seguida, consulte o histórico do AWS Config para ver o estado do security group naquele momento. Isso estabelece se as mudanças envolveram a mesma carga de trabalho. Se o vínculo não puder ser feito, mantenha a observação de baixa confiança na linha do tempo e evite encerrar o caso apenas com essa evidência.

Revise o encerramento tanto na fila da equipe de segurança quanto na conta afetada. Um ticket concluído deve incluir status da correção, evidência de verificação de acompanhamento e um responsável explícito pela investigação de qualquer alerta restante.
