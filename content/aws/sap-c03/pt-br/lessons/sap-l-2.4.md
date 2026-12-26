---
id: sap-l-2.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: pt-br
title: 'Projetar arquiteturas para atender a requisitos de conformidade: logging, residência e evidência'
summary: Trilhas centrais sobrevivem ao comprometimento da conta de carga. Prevenção, detecção e evidência são três camadas separadas. A residência
  inclui toda cópia dos dados, e não só a primária. Eventos de dados são delimitados a armazenamentos sensíveis para controlar o custo. A retenção
  deve cobrir a janela de auditoria ou a evidência desaparece.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/what_is_cloudtrail.html
  title: What is AWS CloudTrail (AWS)
  checked: 2026-12-10
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts (AWS)
  checked: 2026-12-10
  expect:
  - management events
  - data events
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
  title: Blocking public access to Amazon S3 storage (AWS)
  checked: 2026-12-10
  expect:
  - block public access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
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
Uma empresa de pagamentos deve provar ao regulador que administradores são autenticados com MFA, a atividade de API é registrada por um ano na Region, os dados de titulares de cartão nunca saem de Regions aprovadas, e a exposição pública do armazenamento é impossível por política. Auditores vão amostrar contas sem aviso. Você precisa de uma arquitetura em que os controles de conformidade sejam preventivos, detectivos e probatórios ao mesmo tempo.
:::

## O que você precisa saber

### Logging que sobrevive ao comprometimento da conta

O AWS CloudTrail registra chamadas de API da AWS como eventos de gerenciamento por padrão em uma trilha, e, opcionalmente, eventos de dados para serviços como S3 e Lambda, com volume e custo maiores. Uma trilha organizacional criada a partir da conta de gerenciamento ou de um administrador delegado registra toda conta membro em um bucket S3 central na conta de arquivo de logs, onde administradores de carga não podem parar o logging nem excluir o histórico. A validação de integridade dos arquivos de log usa arquivos de resumo (digest) para que a adulteração seja detectável. O CloudTrail Lake e a entrega para CloudWatch Logs ou EventBridge suportam consultas e alertas, como alertas de uso do root e alertas de login no console sem MFA.

O projeto de logging de conformidade especifica escopo, retenção e proteção juntos. Eventos de gerenciamento cobrem o plano de controle que o auditor amostra. Eventos de dados são ativados seletivamente para armazenamentos sensíveis, cujo acesso a objetos deve ser provado. A retenção no S3 usa regras de ciclo de vida para classes de arquivo após o período quente, com Object Lock onde a regulamentação exige imutabilidade por um período. SCPs negam cloudtrail:StopLogging e a exclusão da trilha fora da função de segurança. Uma trilha que um administrador de carga pode desligar na conta que ela monitora falha no requisito de evidência, independentemente do que ela registre enquanto está rodando.

A retenção de evidência interage com processos de incidente e jurídicos de maneiras que um número simples de retenção oculta. Uma retenção de log de um ano satisfaz um mínimo do regulador, mas uma investigação aberta no mês treze sobre atividade do mês onze precisa de logs que as regras de ciclo de vida podem ter movido para classes de arquivo com latência de recuperação, o que deve ser planejado nos runbooks de investigação. Os modos de retenção do Object Lock diferem quanto a se até o root da conta pode encurtar a retenção, então a escolha do modo é uma decisão de arquitetura jurídica registrada com o setor jurídico em vez de um padrão. A exclusão após o fim da retenção também deve alcançar cópias derivadas, como armazenamentos de dados de eventos do CloudTrail Lake, exportações de resultados de consulta do Athena e cópias ingeridas no SIEM, ou a organização retém registros regulados além da política na camada analítica. A entrega regional de eventos de serviços globais adiciona outro detalhe sutil, porque uma trilha configurada para uma Region de origem pode perder eventos que o auditor amostra em outro contexto, a menos que o escopo da trilha organizacional seja projetado e testado. São nessas bordas que respostas de conformidade se separam de respostas de lista de verificação.

### Conformidade preventiva por SCPs, endpoints e política de criptografia

Controles preventivos tornam difícil criar estados não conformes. SCPs restringem Regions, negam caminhos de criação de armazenamento sem criptografia onde as condições suportam, e exigem condições aprovadas como aws:PrincipalOrgID em políticas sensíveis de recurso. O Block Public Access do S3 no nível da conta remove a exposição pública como um estado alcançável. Políticas de endpoint de VPC e políticas de bucket do S3 com aws:SourceVpce e condições de organização impedem caminhos de exfiltração que contornam o perímetro de rede. Políticas e concessões do KMS limitam os principais de descriptografia por classe de dados. Esses controles compõem a fronteira de conformidade que um auditor pode inspecionar como política, e não como respostas de entrevista.

A residência de dados é uma decisão de posicionamento e replicação. SCPs de restrição de região mantêm os recursos em Regions aprovadas, buckets S3 e chaves KMS são construtos regionais que devem ser replicados deliberadamente, e cópias de backup, logs e réplicas contam cada um como localizações de dados a governar. Uma cópia de backup entre Regions para uma Region não aprovada pode falhar na residência mesmo quando a primária está conforme. Serviços globais complicam o quadro porque alguns relatam uma Region de origem e armazenam metadados globalmente, o que o projeto deve reconhecer junto ao regulador em vez de ocultar. Respostas de residência nomeiam toda cópia: primária, réplica, backup, arquivo de logs e artefato de suporte.

### Controles detectivos e evidência de auditoria

Controles detectivos provam que os controles preventivos funcionam. Regras do AWS Config avaliam configurações de criptografia, acesso público e logging continuamente, o Security Hub pontua contas em relação a padrões que o regulador reconhece, e GuardDuty, Macie e Inspector adicionam evidência de ameaça, de dados e de vulnerabilidade. Avaliações do Audit Manager montam evidência de controles a partir dessas fontes automatizadas, além de evidência manual revisada, organizada por controle da estrutura. A amostragem se torna uma consulta sobre evidência retida em vez de uma correria, desde que os períodos de retenção cubram a janela de auditoria e as contas de evidência sejam resistentes a adulteração.

O tratamento de exceções faz parte do projeto de conformidade. Um controle que falha sem um caminho de dispensa incentiva soluções silenciosas alternativas. Registre exceções com dono, expiração e controle compensatório no sistema de governança, e deixe o Config registrar o estado não conforme abertamente enquanto a exceção está ativa. A evidência de incidente se junta à mesma trilha: o CloudTrail captura as ações de resposta, e a reconstrução da linha do tempo depende de logs centralizados que sobrevivem à conta comprometida. A resposta profissional de conformidade combina, portanto, cada requisito com um mecanismo preventivo, um mecanismo detectivo e um local de evidência, e declara a retenção de cada um.

## Como funciona na prática

Crie a trilha organizacional na conta de arquivo de logs, bloqueie o acesso público, e restrinja Regions e caminhos de exfiltração por endpoint. O bloco de comandos cria uma trilha multi-Region com o formato de entrega de validação de integridade.

```bash
aws cloudtrail create-trail --name org-trail --s3-bucket-name audit-log-archive-111122223333 --is-multi-region-trail --enable-log-file-validation --include-global-service-events --region us-east-1
```

Passo 1: entregue uma trilha organizacional a partir da conta delegada de arquivo de logs para o bucket S3 dela, com validação de integridade de arquivos de log, retenção com Object Lock pelo período regulatório, e transição de ciclo de vida para armazenamento de arquivo após a janela quente.

Passo 2: aplique o Block Public Access do S3 no nível da conta em toda conta de carga pela linha de base da conta, e negue mudanças públicas de ACL e de política com SCPs onde exceções não são aprovadas.

Passo 3: restrinja as contas de carga a Regions aprovadas com uma SCP sobre aws:RequestedRegion, roteie o tráfego para S3 e DynamoDB por endpoints de gateway com políticas de endpoint limitadas à organização, e exija condições de organização em políticas sensíveis de bucket e de chave.

Passo 4: ative pacotes de conformidade do Config e padrões do Security Hub em uma conta delegada de segurança, monte a avaliação do Audit Manager para a estrutura, e execute uma extração de amostra de evidência para uma conta antes que o auditor chegue.

### Comparação

| Requisito | Mecanismo preventivo | Mecanismo detectivo e de evidência |
| --- | --- | --- |
| Registrar toda atividade de API de forma imutável | SCP nega adulteração da trilha, arquivo de logs delegado | Trilha organizacional com validação e Object Lock |
| Sem exposição pública de armazenamento | Block Public Access da conta e negações de SCP | Regras do Config para configurações de acesso público |
| Dados permanecem em Regions aprovadas | SCP de restrição de região e cópias cientes de residência | Avaliação pelo Config das Regions dos recursos |
| Sem caminhos de contorno de exfiltração | Políticas de endpoint e de bucket por organização | Eventos de dados do CloudTrail em armazenamentos sensíveis |
| Amostragem do auditor sem correria | Retenção alinhada à janela de auditoria | Avaliações do Audit Manager a partir de evidência automatizada |

:::predict O auditor solicita provas de que um bucket de armazenamento permaneceu privado durante todo o trimestre. A configuração atual está em conformidade, mas uma conta não tem histórico de configuração retido. Que lacuna de evidência permanece?
O estado atual comprova apenas a configuração presente. Sem histórico retido, não é possível determinar o estado do bucket em datas anteriores selecionadas para amostragem. Habilite e retenha o registro do AWS Config para os tipos de recursos relevantes, agregue esse histórico de forma centralizada e preserve no arquivo de logs as evidências do CloudTrail sobre alterações de API. Use um controle preventivo, como uma SCP ou o Block Public Access, para reduzir a possibilidade de exposição pública, enquanto uma regra de detecção informa desvios. Valide o período de retenção e os controles de acesso do próprio repositório de evidências. Assim, o auditor poderá comparar estados de configuração amostrados com eventos de alteração e demonstrar prevenção e detecção ao longo do tempo.
:::

:::warning Armadilhas comuns
- Registrar em um bucket na mesma conta de carga que um administrador sob investigação pode alterar.
- Contar a Region do recurso primário para residência e esquecer backups, réplicas e cópias de log.
- Ativar regras detectivas sem nenhuma SCP preventiva, de modo que estados não conformes são criados livremente e encontrados depois.
- Ativar eventos de dados para todo armazenamento a um custo alto em vez de delimitá-los a dados sensíveis.
- Deixar exceções viverem em conversas de chat, sem dono, expiração ou visibilidade no Config.
:::

:::exam-lens Foco do exame
- Registre centralmente sob administração delegada, com validação de integridade e retenção imutável.
- Previna estados não conformes com SCPs, Block Public Access e políticas de endpoint.
- Governe toda cópia de dados quanto à residência, incluindo backups e logs.
- Prove controles com evidência do Config, do Security Hub e do Audit Manager.
- Trate exceções como dispensas registradas e expirantes, com controles compensatórios.
:::

## Resumo

- Trilhas centrais sobrevivem ao comprometimento da conta de carga.
- Prevenção, detecção e evidência são três camadas separadas.
- A residência inclui toda cópia dos dados, e não só a primária.
- Eventos de dados são delimitados a armazenamentos sensíveis para controlar o custo.
- A retenção deve cobrir a janela de auditoria ou a evidência desaparece.
