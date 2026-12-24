---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: pt-br
title: "Projetar bem na AWS: os seis pilares do Well-Architected Framework"
summary: "Excelência operacional, segurança, confiabilidade, eficiência de desempenho, otimização de custos e sustentabilidade, os princípios de projeto e como uma revisão transforma achados em correções."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Análise pós-incidente da plataforma de agendamento odontológico
Uma empresa de software vende um aplicativo de agendamento para clínicas odontológicas. No último trimestre ela teve duas quedas. A primeira veio de uma alteração manual em um balanceador de carga, feita às 2 da manhã por um engenheiro cansado. A segunda veio do único servidor de banco de dados, que falhou sem standby, e a restauração do backup levou cinco horas. No mesmo trimestre, a conta mensal da AWS subiu 40 por cento enquanto o tráfego ficou estável. O CTO abre um chamado: "Revise a carga de trabalho de agendamento com o AWS Well-Architected Framework, liste os achados por pilar e proponha as três correções de maior valor."
:::

## Os seis pilares do AWS Well-Architected Framework

### O que é o framework

O **AWS Well-Architected Framework** é um conjunto de princípios de projeto, perguntas e boas práticas para construir e operar cargas de trabalho na nuvem. A AWS descreve seu objetivo como ajudar você a construir sistemas seguros, confiáveis, eficientes, econômicos e sustentáveis. O framework está organizado em **seis pilares**. Uma revisão é uma conversa sobre trade-offs entre os pilares, não uma auditoria de aprovação ou reprovação. Por exemplo, uma segunda Zona de Disponibilidade aumenta a confiabilidade e também aumenta o custo, e a equipe decide se esse trade-off vale a pena.

### Os seis pilares

| Pilar | Foco | Práticas típicas |
|---|---|---|
| **Excelência operacional** | Operar e monitorar sistemas, e melhorar processos | Fazer mudanças pequenas, frequentes e reversíveis. Automatizar implantações. Conduzir revisões pós-incidente |
| **Segurança** | Proteger dados, sistemas e ativos | Privilégio mínimo, rastreabilidade com logs, criptografia, segurança em todas as camadas |
| **Confiabilidade** | Recuperar-se de falhas e atender à demanda | Recuperação automática, escalabilidade horizontal, backups e failover testados |
| **Eficiência de desempenho** | Usar recursos com eficiência conforme a demanda muda | Escolher o tipo de recurso certo, usar serviços gerenciados e sem servidor, testar opções novas |
| **Otimização de custos** | Evitar custos desnecessários | Pagar só pelo que usa, medir gastos, dimensionar corretamente, desligar recursos ociosos |
| **Sustentabilidade** | Reduzir o impacto ambiental | Aumentar a utilização, escolher hardware e serviços gerenciados eficientes, manter apenas os dados necessários |

### Excelência operacional

Este pilar trata de como você opera a carga de trabalho no dia a dia. As mudanças devem passar por código e pipelines, e não por cliques manuais. Cada mudança deve ser pequena, para ser fácil de desfazer. As equipes documentam runbooks, acompanham métricas e fazem revisões sem culpados após incidentes, para que a mesma falha não aconteça duas vezes. A alteração manual do balanceador às 2 da manhã é um achado clássico de excelência operacional.

### Segurança

O pilar de segurança pergunta como você protege identidades, dados e infraestrutura. As ideias principais são uma base sólida de identidade com privilégio mínimo, rastreabilidade por meio de logs, segurança aplicada em cada camada (rede, instância, aplicação, dados), criptografia em trânsito e em repouso, e preparação para eventos de segurança. A segurança também é onde o modelo de responsabilidade compartilhada encontra o projeto: a AWS protege a infraestrutura, e você protege o que constrói sobre ela.

### Confiabilidade

Confiabilidade significa que a carga de trabalho faz o que deve, quando deve, e se recupera quando algo quebra. As práticas incluem rodar em várias Zonas de Disponibilidade, substituir componentes com falha automaticamente, escalar horizontalmente em vez de usar um servidor grande único, e testar os procedimentos de recuperação antes de precisar deles. O servidor de banco de dados único é um achado de confiabilidade.

### Eficiência de desempenho

Este pilar pergunta se você usa os recursos certos para o trabalho e se continua verificando conforme as necessidades e os serviços mudam. Serviços sem servidor e gerenciados muitas vezes eliminam a necessidade de ajustar servidores. Usar Regiões e locais de borda próximos aos usuários reduz a latência. Testar um novo tipo de instância é barato na nuvem, então as equipes devem fazer isso.

### Otimização de custos

Otimização de custos significa pagar apenas pelo que entrega valor. As práticas incluem medir o custo por carga de trabalho, dimensionar corretamente, usar o modelo de preço certo, parar recursos ociosos e atribuir custos a responsáveis. Uma conta que cresce 40 por cento com tráfego estável aponta diretamente para este pilar.

### Sustentabilidade

Sustentabilidade é o pilar mais recente. Ele foca no impacto ambiental da carga de trabalho: maximizar a utilização para que menos servidores façam o mesmo trabalho, usar serviços gerenciados que compartilham infraestrutura, escolher hardware eficiente e apagar dados que você não precisa mais. Muitas práticas de sustentabilidade também economizam dinheiro.

## Princípios centrais de projeto em vários pilares

- **Projetar para falhas**: presuma que qualquer componente pode falhar e planeje a recuperação automática.
- **Desacoplar componentes**: uma fila entre a camada web e o processador de pedidos significa que um processador lento não derruba o site.
- **Implementar elasticidade**: escale para cima e para baixo conforme a demanda, em vez de dimensionar para o pico.
- **Pensar em paralelo**: muitas instâncias pequenas costumam superar uma grande.
- **Automatizar**: use infraestrutura como código e pipelines para que os ambientes sejam repetíveis.

## Fazer revisões com a AWS Well-Architected Tool gratuita

A **AWS Well-Architected Tool** no console é gratuita. Você define uma carga de trabalho, responde às perguntas de cada pilar, e a ferramenta lista os problemas de alto e médio risco, com links para orientações de melhoria. As **lentes** acrescentam perguntas para tipos específicos de carga de trabalho, como serverless ou SaaS.

## Registrar a revisão da clínica

A equipe faz uma revisão na Well-Architected Tool e registra o resultado.

```text
Top 3 correções da revisão Well-Architected do Booking-app:
1. Reliability:            Ativar banco standby Multi-AZ + testes trimestrais de restauração (trade-off: aceitar custo maior do banco)
2. Operational Excellence: Substituir edições manuais no console por pipelines de infraestrutura como código revisados
3. Cost Optimization:      Parar automaticamente ambientes de dev/teste fora do horário comercial
Próxima sprint (Security): Remover login de administrador compartilhado -> contas individuais no IAM Identity Center + MFA
```

## Verificar a revisão da clínica antes de priorizar um achado

A Well-Architected Tool registra respostas para uma carga de trabalho identificada. Esta verificação somente leitura confirma a identidade e consulta os resumos de respostas. A fixture usa um ID fictício e saída local simulada. Os comandos não alteram a carga de trabalho, não mudam respostas, não criam marcos e não enviam solicitações à AWS. Em uma conta real, use uma identidade somente leitura aprovada e confirme a Região e o responsável antes de confiar no resultado.

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "Inspecionar a revisão Well-Architected da clínica",
  "prompt": "Confirme a carga de trabalho Dental Booking Platform e o responsável em us-east-1. Em seguida, liste apenas as respostas do pilar Reliability para a lente Well-Architected.",
  "trademark": "Fixture local ilustrativa baseada na documentação da AWS CLI. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell read-only review",
  "envBadge": "Simulated local fixture",
  "welcome": "Snapshot da revisão da clínica. Carga de trabalho esperada: Dental Booking Platform, responsável Clinic Cloud Team, Região us-east-1. Nenhuma solicitação é enviada à AWS.",
  "helpText": "A tarefa 1 confirma o nome da carga de trabalho, o responsável e a Região de implantação. A tarefa 2 lê as respostas de Reliability na revisão atual. Nenhuma tarefa cria um marco Well-Architected nem salva uma alteração na AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Tarefa 1: identifique a carga de trabalho da clínica. Confirme se WorkloadId é o ID da fixture, WorkloadName é Dental Booking Platform, ReviewOwner é Clinic Cloud Team e AwsRegions contém us-east-1.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "O nome, o responsável, o ID e a Região correspondem ao chamado da clínica. Isso confirma qual revisão foi consultada; não prova que a arquitetura atende a uma prática do pilar.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Confirme primeiro o nome da carga de trabalho e o responsável pela revisão. Depois, inspecione as respostas do pilar para este ID e esta Região."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "Mantenha o ID exato da carga de trabalho, a Região us-east-1 e os campos de consulta para verificar nome, responsável e escopo."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Tarefa 2: após conferir a identidade, liste as respostas da lente Well-Architected desta carga para o pilar Reliability e examine os valores de risco retornados.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "A consulta está limitada a Reliability e retorna dois resumos simulados. HIGH e MEDIUM são valores de risco da revisão, não probabilidade de interrupção, resultados de teste nem prova de que um controle funciona. Leia a resposta completa e as evidências antes de definir a prioridade da correção.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "O ID da carga de trabalho pertence a us-east-1. Um ResourceNotFoundException em us-west-2 não informa nada sobre as respostas Reliability registradas na Região correta."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security é outro pilar. Esta tarefa pede evidências de Reliability, então use --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Mantenha o ID confirmado da carga de trabalho, a Região, o alias oficial wellarchitected, o pilar reliability e os cinco campos solicitados no resumo das respostas."
        }
      ]
    }
  ]
}
```

Os comandos respondem a perguntas diferentes. `get-workload` confere o registro, incluindo nome, responsável pela revisão e Regiões da AWS associadas. `list-answers` retorna resumos para a lente selecionada, com `PillarId`, `QuestionTitle`, aplicabilidade e um valor de risco como `HIGH` ou `MEDIUM`. Os valores `QuestionId` nesta saída simulada são IDs fictícios da fixture da clínica, não IDs de práticas recomendadas da AWS. Uma classificação `HIGH` indica algo a investigar, não uma probabilidade de falha medida; um resumo não é um teste de recuperação. Para o achado do banco, a clínica ainda precisa executar uma restauração controlada, registrar o tempo de recuperação e validar reservas de exemplo. Defina uma condição de parada e um caminho de recuperação testado antes de alterar produção. O registro organiza o trabalho, mas não reverte uma mudança de arquitetura.


## Transformar achados dos seis pilares em um plano de mudança ordenado

O CTO pediu valor. O standby Multi-AZ elimina a causa da queda de cinco horas. As mudanças baseadas em modelos eliminam a causa da queda das 2 da manhã, e tornam cada alteração revisável. Parar dev e teste fora do horário de expediente corta a maior parte do crescimento de custo em uma única etapa. O usuário administrador compartilhado também é de alto risco, então o líder de segurança agenda sua correção para a próxima sprint, com identidades individuais e MFA.

### Trade-offs que a equipe registra

O banco de dados em standby praticamente dobra o custo do banco, o que vai contra a otimização de custos. A equipe aceita isso porque o tempo parado custa mais caro às clínicas. Ela registra isso na revisão, para que o trade-off seja uma decisão, não um acidente. Depois das correções, a equipe refaz a revisão e a salva como marco na ferramenta, para mostrar o progresso.

:::predict Preveja antes de conferir: a equipe adiciona um banco de dados standby Multi-AZ para melhorar a recuperação após falha de uma instância ou zona e aceita que a estimativa dobre. Quais pilares estão em conflito deliberado e qual ferramenta gratuita do console da AWS registra a decisão e os marcos?
Resposta: consulte os critérios de evidência e os conceitos comparados nesta lição antes de escolher.
:::

:::warning Armadilhas comuns

- **Colocar criptografia e privilégio mínimo em confiabilidade.** Eles pertencem à segurança. Confiabilidade trata de recuperar-se de falhas e atender à demanda.
- **Esquecer a sustentabilidade.** É o sexto pilar e o mais fácil de deixar de fora de uma lista.
- **Tratar a revisão como auditoria.** É uma conversa estruturada que leva a um plano de melhoria, e a ferramenta em si é gratuita.
- **Confundir eficiência de desempenho com otimização de custos.** Escolher o tipo de instância certo para ganhar velocidade é desempenho. Pagar menos pelo mesmo resultado é custo.
- **Corrigir tudo de uma vez.** O framework espera que você priorize os problemas de alto risco e aceite alguns trade-offs.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Nomeie os seis pilares e associe uma prática ou um achado ao pilar certo.
- Reconheça princípios de projeto como projetar para falhas, desacoplamento, elasticidade e pensar em paralelo.
- Saiba que a Well-Architected Tool é um serviço gratuito do console para fazer revisões.
- Entenda que os pilares podem entrar em conflito e que a revisão registra os trade-offs.
- Identifique práticas de sustentabilidade, como aumentar a utilização e usar serviços gerenciados.
:::

## Resumo

- O Well-Architected Framework tem seis pilares: excelência operacional, segurança, confiabilidade, eficiência de desempenho, otimização de custos e sustentabilidade.
- Cada pilar tem princípios de projeto e perguntas; uma revisão encontra riscos altos e médios.
- Mudanças manuais e arriscadas são problemas de excelência operacional; pontos únicos de falha são problemas de confiabilidade.
- Recursos ociosos ou superdimensionados são problemas de custo, e muitas vezes também de sustentabilidade.
- A Well-Architected Tool gratuita registra revisões, riscos, planos de melhoria e marcos.
