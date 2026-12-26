---
id: sap-l-2.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.2
lang: pt-br
title: 'Criptografia e gerenciamento de chaves com AWS KMS: chaves, concessões e criptografia em envelope'
summary: Chaves KMS criptografam chaves de dados, chaves de dados criptografam dados. Política de chave mais política do IAM juntas decidem o
  acesso de descriptografia. A rotação automática recriptografa chaves de dados sem mudanças no aplicativo. Desativar uma chave torna os dados
  dela indisponíveis até ela ser reativada. Chaves separadas preservam fronteiras de ambiente e de classificação.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
  title: AWS KMS concepts (AWS)
  checked: 2026-12-10
  expect:
  - kms keys
- url: https://docs.aws.amazon.com/cloudhsm/latest/userguide/overview.html
  title: AWS CloudHSM (AWS)
  checked: 2026-12-10
  expect:
  - cloudhsm
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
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
Um sistema financeiro armazena tokens adjacentes a cartões no RDS e arquivos no S3. A configuração padrão de criptografia existe em alguns recursos, mas não em outros, a equipe do aplicativo compartilha uma única chave KMS entre desenvolvimento e produção, e um auditor pergunta quem pode descriptografar, como as chaves rotacionam, e o que acontece se uma chave for desativada durante um incidente. Você precisa de um projeto de gerenciamento de chaves que separe ambientes, imponha privilégio mínimo sobre as chaves, e explique a criptografia em envelope.
:::

## O que você precisa saber

### Chaves KMS e as políticas que as controlam

O AWS KMS cria e controla chaves criptográficas para criptografia em envelope e operações de assinatura. Uma chave KMS é identificada por um ARN e um ID de chave, tem uma política de chave que é o controle primário de acesso à chave, e é usada por concessões que delegam operações criptográficas limitadas a serviços e principais. Chaves gerenciadas pela AWS são criadas por serviços para um propósito. Chaves gerenciadas pelo cliente dão a você controle sobre política, rotação, aliases e compartilhamento entre contas. Uma chave em uso não pode ser excluída casualmente: agendar a exclusão de uma chave e desativar uma chave são ações governadas, e desativar uma chave torna os dados criptografados sob ela indisponíveis até ela ser reativada, o que é uma alavanca de disponibilidade e uma preocupação com ransomware a proteger de acordo.

O projeto da política de chave segue o privilégio mínimo, com uma instrução de habilitação para o root da conta, para que a chave nunca fique inutilizável por erros de política, e depois concessões explícitas por serviço ou função consumidora. O uso entre contas exige tanto a política de chave quanto políticas do IAM que permitam kms:Decrypt ou a operação específica sobre a chave. Concessões são mais estreitas do que instruções de política de chave e podem carregar restrições e condições de aposentadoria, o que atende integrações de serviços como RDS, EBS, S3 e Secrets Manager delegando a criptografia ao KMS em seu nome. O CloudTrail registra toda chamada ao KMS, então o uso da chave é auditável, e cotas do KMS e taxas de requisição devem ser consideradas em projetos de criptografia de alto volume.

O comportamento em incidentes em torno de chaves merece ensaio antes que uma auditoria encontre as lacunas. Desativar uma chave protege os dados apenas quando o plano de resposta entende que todo serviço que usa essa chave perde o acesso criptográfico de uma vez, incluindo backups cujas chaves de dados foram embrulhadas sob ela. A sequência de incidente mais segura isola primeiro os principais afetados por controles do IAM e de rede, preserva um estado conhecido e bom da chave para recuperação, e só então considera a desativação da chave, com o dono dos dados aceitando o impacto de disponibilidade. A exclusão de chave é ainda mais estrita: uma chave não pode ser usada durante a janela de exclusão pendente, e, após a exclusão, as chaves de dados embrulhadas sob ela são irrecuperáveis por projeto. A destruição criptográfica (crypto shredding) usa exatamente essa irreversibilidade para conjuntos de dados cuja retenção terminou, razão pela qual a autoridade de exclusão de chave pertence a uma função de segurança separada, com aprovação e alarmes. Concessões também precisam de cuidado no ciclo de vida, porque uma concessão criada para uma migração pode persistir depois que a migração termina e preservar silenciosamente caminhos de descriptografia que ninguém revisa. Revisões periódicas de concessões e de políticas de chave por análise do CloudTrail fecham esse ciclo.

### Criptografia em envelope e separação de chaves

A criptografia em envelope criptografa os dados com uma chave de dados e depois criptografa essa chave de dados com uma chave KMS. A chave de dados nunca sai da fronteira criptográfica em texto puro, exceto dentro do serviço chamador, e rotacionar ou mudar o acesso aos invólucros mestres exige recriptografar apenas as chaves de dados em vez de cada objeto. S3, RDS, EBS e serviços similares implementam padrões de envelope para você quando a criptografia em repouso está ativada. A rotação automática de chaves para chaves KMS gerenciadas pelo cliente cria material novo de chave anualmente e recriptografa as chaves de dados, o que reduz a janela de exposição sem mudanças no aplicativo. Políticas de chave, concessões e CloudTrail juntos provam quem podia descriptografar em qualquer momento.

O projeto de separação espelha o projeto de contas. Use chaves gerenciadas pelo cliente separadas por ambiente e por classificação de dados, com aliases que nomeiam o propósito, para que um comprometimento de chave de desenvolvimento não possa descriptografar tokens de produção. Uma única chave compartilhada entre ambientes colapsa a fronteira que o auditor está testando. Chaves externas por clusters CloudHSM ou um armazenamento externo de chaves oferecem controle dedicado de hardware, isolamento multi-tenant em um cluster compartilhado, e propriedades de custódia do cliente que algumas regulamentações exigem, ao custo operacional do gerenciamento do cluster. O exame distingue a conveniência gerenciada pela AWS, o controle gerenciado pelo cliente e a custódia pelo CloudHSM, e espera que candidatos associem requisitos de custódia à opção em vez de usar como padrão uma chave padrão compartilhada.

### Decisões de criptografia entre serviços

As respostas de criptografia em repouso são específicas por serviço. Buckets S3 podem usar SSE-S3 com chaves gerenciadas pela Amazon ou SSE-KMS com chaves gerenciadas pelo cliente para auditoria do uso da chave e controle por política de chave, e chaves de bucket reduzem o custo de requisições ao KMS em escala. A criptografia do RDS é escolhida na criação de uma instância de DB, e cópias herdam opções com restrições. Volumes EBS carregam configurações de criptografia dos snapshots e AMIs de origem deles. O Secrets Manager criptografa segredos com o KMS na rotação. O projeto registra, por armazenamento de dados, a configuração de algoritmo, a identidade da chave, quem pode descriptografar, e como a desativação da chave afetaria a disponibilidade.

A criptografia em trânsito é uma camada separada: TLS para conexões de cliente, validação de certificados, e desativação de endpoints em texto puro onde a política exige. Um recurso criptografado em repouso, mas legível por chamadas internas em texto puro, ainda pode falhar em um projeto de conformidade. O gerenciamento de chaves também se cruza com o backup: um snapshot restaurado precisa de uma chave disponível na conta e Region de destino, e cópias entre contas ou entre Regions exigem concessões de chave e planejamento de replicação. Esses vínculos operacionais são onde respostas profissionais ganham pontos, porque uma escolha de chave que quebra restauração ou replicação em outra conta é um projeto com falha.

## Como funciona na prática

Crie chaves gerenciadas pelo cliente separadas por ambiente e conceda ao serviço financeiro apenas as operações de que ele precisa. O bloco de comandos cria uma chave, ativa a rotação automática, e coloca um alias nela.

```bash
aws kms create-key --description "finance-prod-data" --enable-key-rotation --region us-east-1
aws kms create-alias --alias-name alias/finance-prod --target-key-id 1234abcd-12ab-34cd-56ef-1234567890ab --region us-east-1
```

Passo 1: inventarie todo armazenamento de dados, registre o modo de criptografia dele, o dono da chave e os principais de descriptografia. Substitua chaves compartilhadas de desenvolvimento e produção por chaves gerenciadas pelo cliente por ambiente para os armazenamentos que guardam dados sensíveis.

Passo 2: escreva políticas de chave com uma instrução de habilitação do root, concessões explícitas de descriptografia apenas para a função do serviço financeiro, e negações para desativar chave e agendar exclusão fora da função da conta de segurança. Adicione políticas do IAM do lado do chamador para casos entre contas.

Passo 3: ative a rotação automática, crie aliases de chaves por propósito, e alarme sobre picos de AccessDenied do KMS e sobre mudanças de política de chave. Teste as funções de serviço de descriptografia após cada mudança de política em homologação.

Passo 4: ensaie o caminho de incidente. Desative a chave de homologação em um game day, observe o comportamento do aplicativo e os alarmes, depois reative e registre as etapas de recuperação, para que um incidente com chave de produção seja um procedimento, e não improviso.

### Comparação

| Opção de chave | Controle que você ganha | Melhor encaixe |
| --- | --- | --- |
| Chave gerenciada pela AWS | Menor administração, criada pelo serviço | Criptografia padrão onde a auditoria do uso da chave não é exigida |
| Chave KMS gerenciada pelo cliente | Política de chave, rotação, aliases, concessões entre contas | Dados regulados que precisam de controle comprovável de descriptografia |
| Chave de cluster CloudHSM | Custódia dedicada de hardware na sua conta | Mandatos de custódia e controle personalizado de chave |
| Armazenamento externo de chaves | Material de chave mantido externamente com interface KMS | Custódia ligada a um ambiente externo de HSM |
| Chave compartilhada entre ambientes | Nada útil | Evite: colapsa a separação de ambientes |

:::predict O aplicativo precisa de uma conexão privada a um serviço da AWS, e a solicitação de alteração propõe um novo gateway NAT e uma rota pública. Qual projeto o revisor deve avaliar?
Avalie primeiro um endpoint de VPC do serviço, pois ele pode fornecer acesso privado sem enviar esse tráfego por um gateway de internet ou caminho NAT. Verifique se o serviço e o tipo de endpoint dão suporte às operações necessárias. Em seguida, restrinja a política do endpoint e o grupo de segurança ou a tabela de rotas ao aplicativo. Inclua a resolução DNS e a alcançabilidade do endpoint no plano de validação. Um gateway NAT ainda pode ser necessário para destinos de saída aprovados, mas adicioná-lo não torna necessária uma rota pública para a conexão com o serviço. Antes de aprovar a alteração, a revisão deve verificar as rotas efetivas, a política do endpoint, as regras do grupo de segurança e os logs de fluxo da sub-rede do aplicativo.
:::

```oca-lab
{
  "id": "sap-c03-private-kms-access",
  "type": "branch",
  "title": "Mantenha privado e estritamente autorizado o acesso ao KMS",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Um aplicativo precisa chamar o AWS KMS a partir de uma sub-rede privada. A alteração propõe um gateway NAT e uma rota pública para esse tráfego. Qual projeto o revisor deve aprovar?",
      "choices": [
        {
          "label": "Avalie um endpoint de interface de VPC para o KMS, restrinja-o ao aplicativo e teste a resolução de nomes privada e a alcançabilidade.",
          "verdict": "best",
          "outcome": "O aplicativo pode acessar o KMS por um caminho privado para o serviço, sem adicionar uma rota pública para essas chamadas.",
          "explain": "Um endpoint de interface fornece conectividade privada ao serviço compatível. A política do endpoint e o grupo de segurança ainda precisam de escopo de privilégio mínimo, e a equipe deve verificar o DNS e a alcançabilidade efetiva.",
          "next": "second"
        },
        {
          "label": "Envie as solicitações ao KMS pelo novo gateway NAT e adicione uma rota pública a partir da sub-rede do aplicativo.",
          "verdict": "avoid",
          "outcome": "O tráfego do KMS seguiria o caminho de saída proposto, embora o requisito seja acesso privado ao serviço.",
          "explain": "Um gateway NAT fornece conectividade de saída, mas não torna privado o caminho. Avalie um endpoint de interface de VPC para o KMS e valide o DNS privado, o grupo de segurança, a política do endpoint e a alcançabilidade da rota."
        }
      ]
    },
    "second": {
      "prompt": "O endpoint está acessível, mas a função do aplicativo recebe AccessDenied ao chamar Decrypt na chave de produção. O que o proprietário da chave deve inspecionar?",
      "choices": [
        {
          "label": "Verifique a política da chave e a autorização do IAM da função para a operação necessária nessa chave específica.",
          "verdict": "best",
          "outcome": "A revisão verifica tanto o controle do lado da chave quanto a autorização do solicitante para a operação negada.",
          "explain": "A política da chave é o principal controle de acesso a uma chave do KMS. Para uso entre contas, tanto a política da chave quanto a política do IAM do solicitante devem permitir a operação específica. Ampliar permissões sem relação com o caso não ajudaria a diagnosticar essa negação."
        },
        {
          "label": "Associe kms:* à função do aplicativo e tente novamente sem revisar a política da chave.",
          "verdict": "avoid",
          "outcome": "A função recebe permissões amplas no KMS, enquanto a negação do lado da chave pode continuar sem alteração.",
          "explain": "Uma ação ampla do IAM não substitui a política da chave nem explica qual verificação de autorização negou Decrypt. Inspecione a chave, a operação e as políticas do solicitante exatas antes de alterar o acesso."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Compartilhar uma única chave KMS entre desenvolvimento e produção para dados sensíveis.
- Conceder kms:* a funções de aplicativo quando apenas GenerateDataKey e Decrypt em uma chave são necessários.
- Desativar uma chave de produção como primeira resposta a ransomware sem entender os efeitos de indisponibilidade da criptografia.
- Criptografar em repouso e ignorar texto puro em trânsito ou em chamadas internas de serviço.
- Criar cópias entre contas sem planejar a disponibilidade da chave na conta de destino.
:::

:::exam-lens Foco do exame
- Use criptografia em envelope e permita que os serviços gerem chaves de dados sob chaves KMS.
- Controle chaves com políticas de chave e concessões estreitas por função de serviço.
- Separe chaves por ambiente e classificação de dados, com rotação ativada.
- Associe necessidades de custódia às opções gerenciada pela AWS, gerenciada pelo cliente ou CloudHSM.
- Planeje a disponibilidade da chave para caminhos de restauração, replicação e recuperação de incidentes.
:::

## Resumo

- Chaves KMS criptografam chaves de dados, chaves de dados criptografam dados.
- Política de chave mais política do IAM juntas decidem o acesso de descriptografia.
- A rotação automática recriptografa chaves de dados sem mudanças no aplicativo.
- Desativar uma chave torna os dados dela indisponíveis até ela ser reativada.
- Chaves separadas preservam fronteiras de ambiente e de classificação.
