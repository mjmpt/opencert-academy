---
id: sap-l-2.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: pt-br
title: 'Arquiteturas de conformidade para cargas reguladas: estruturas, proteção de dados e ciclo de vida'
summary: O escopo de auditoria segue os dados regulados para onde as cópias forem. O Macie responde onde os dados sensíveis realmente estão. Ferramentas
  centrais compartilhadas podem atender escopos regulados separados. Retenção e descarte são controles com evidência, e não limpeza doméstica.
  Caminhos de quebra-vidro precisam de alarmes e revisão para continuar comprováveis.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie (AWS)
  checked: 2026-12-10
  expect:
  - macie
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: Amazon Inspector (AWS)
  checked: 2026-12-10
  expect:
  - inspector
- url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
  title: What is Amazon GuardDuty (AWS)
  checked: 2026-12-10
  expect:
  - guardduty
- url: https://docs.aws.amazon.com/detective/latest/adminguide/what-is-detective.html
  title: What is Amazon Detective (AWS)
  checked: 2026-12-10
  expect:
  - detective
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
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
Um provedor de tecnologia de saúde e um processador de pagamentos com cartão compartilham uma única equipe de plataforma. Os dois enfrentam auditorias externas, uma para o tratamento de dados de saúde e outra para controles de cartão de pagamento, e os dois armazenam dados regulados nas mesmas contas que dados comuns de aplicativo. A equipe precisa de segregação, descoberta de dados sensíveis, evidência de vulnerabilidade e retenção que satisfaça dois calendários de auditoria diferentes. Você precisa de uma arquitetura de conformidade que separe escopos regulados sem duplicar a plataforma inteira.
:::

## O que você precisa saber

### Segregação de escopo para dados regulados

O escopo de conformidade é uma fronteira de arquitetura. Dados regulados pertencem a contas dedicadas, com SCPs mais estritas, apenas sub-redes privadas, chaves KMS gerenciadas pelo cliente por classe de dados, e nenhum banco de dados compartilhado com dados comuns. Um ambiente de dados de titulares de cartão e um ambiente de dados de saúde podem compartilhar logging central e ferramentas de segurança mantendo os dados de carga separados, o que mantém o escopo de auditoria pequeno e a evidência focada. O projeto de rede suporta o escopo: camadas reguladas ficam em sub-redes privadas alcançadas por balanceadores de carga e endpoints, com saída controlada por políticas de endpoint e inspeção NAT onde for exigida. A separação de contas por regulamentação é, com frequência, a redução de auditoria disponível mais barata.

O mapeamento de estruturas traduz o texto da regulamentação em controles que a nuvem pode impor. Requisitos de cartão de pagamento mapeiam para MFA, criptografia em trânsito e em repouso, retenção de logging, varredura de vulnerabilidades e evidência de segmentação de rede. Requisitos de dados de saúde mapeiam para controle de acesso, trilhas de auditoria, criptografia, controles de integridade e revisões de acesso da força de trabalho. O documento de projeto combina cada requisito com o mecanismo da AWS, a regra do Config ou o controle do Security Hub que o evidencia, e o período de retenção. Controles compartilhados, como o logging central, atendem às duas estruturas, enquanto controles específicos de escopo permanecem nas contas reguladas. O exame espera essa disciplina de mapeamento em vez de apenas nomear uma estrutura e parar.

O mapeamento de estruturas ganha credibilidade quando controles compartilhados e específicos de escopo são distinguidos explicitamente. Logging central, identidade sustentada por MFA e agregação do Config são controles compartilhados cuja evidência atende aos dois programas de auditoria, enquanto segregação, criptografia por conjunto de dados e cadência de varredura diferem por escopo. Misturar as duas categorias em uma única lista de controles faz as equipes aplicarem o controle do escopo mais estrito em todo lugar a um custo desnecessário, ou o controle compartilhado mais frouxo dentro do escopo regulado, com risco de auditoria. Achados de descoberta de dados precisam de um fluxo de disposição com o mesmo rigor: um achado do Macie em um bucket geral é movido para o escopo regulado com os controles dele, mascarado ou excluído sob regras de retenção, ou aceito como uma exceção documentada, com um dono, e cada disposição deixa evidência. A cadência de varredura de vulnerabilidades mapeia de modo semelhante para expectativas das estruturas, então o escopo do scanner é comprovadamente completo para ativos dentro do escopo, incluindo contêineres e instâncias criados por pipelines depois do último inventário manual. Prova contínua de escopo, reutilização de controles compartilhados e retenção no nível do conjunto de dados formam juntos a arquitetura de auditoria que os dois reguladores podem amostrar.

### Serviços de descoberta e proteção de dados

O Amazon Macie usa aprendizado de máquina e correspondência de padrões para descobrir dados sensíveis, como informações pessoais e números de cartão de pagamento, no S3, relatando achados por bucket e objeto. Ele responde onde os dados regulados realmente estão, o que com frequência é mais amplo do que o projeto presumiu. O AWS Config e o Security Hub então acompanham o estado de proteção desses buckets, como configurações de criptografia e de acesso público. O Inspector oferece evidência de vulnerabilidade para instâncias e imagens de contêiner, que os programas de auditoria exigem em uma cadência. O suporte detectivo investiga correlacionando achados do GuardDuty, logs de fluxo de VPC e eventos do CloudTrail quando um incidente toca o escopo regulado.

A proteção de dados se estende ao ciclo de vida. O S3 Object Lock suporta necessidades de retenção e retenção legal, regras de ciclo de vida expiram dados cuja retenção terminou, e planos de backup sob o AWS Backup copiam snapshots regulados apenas para cofres e Regions aprovados. A exclusão também é um ato de conformidade: expirar dados em cronograma, destruir criptograficamente destruindo uma chave KMS dedicada onde o projeto suporta isso, e registrar a exclusão na trilha de evidência. Descobrir, proteger, monitorar e expirar são os quatro verbos que um projeto de dados regulados deve cobrir, e cada um mapeia para serviços nomeados e evidência.

### Evidência contínua em vez de projetos de temporada de auditoria

Auditorias externas amostram evidência ao longo de um período, então os controles devem operar continuamente e reter a prova. As pontuações dos padrões do Security Hub evoluem ao longo do tempo, o histórico do Config mostra o estado da configuração em qualquer data amostrada, e o CloudTrail no arquivo de logs preserva a evidência de API além da janela. Avaliações do Audit Manager mantêm a evidência de controles organizada entre auditorias, e registros de mudança do pipeline ligam implantações a aprovações. Revisões trimestrais de acesso, por saídas do Identity Center e relatórios de acesso não usado do Access Analyzer, oferecem a evidência de acesso da força de trabalho que as auditorias de saúde e de pagamento pedem.

Modos de falha operacional são previsíveis. Dados regulados que migram para um bucket de uso geral derrotam a segregação de contas até o Macie encontrá-los, razão pela qual a descoberta roda continuamente em vez de no momento da auditoria. Caminhos de acesso de emergência que contornam o MFA criam lacunas não comprováveis, então o acesso de quebra-vidro é guardado em cofre, alarmeado e revisado após o uso. O acesso de fabricantes e de suporte a contas reguladas precisa de conjuntos de permissões delimitados, com expiração. O projeto profissional de conformidade trata a prontidão para auditoria como um subproduto da arquitetura diária: escopo segregado, evidência central imutável, descoberta contínua e exceções expirantes.

## Como funciona na prática

Segregue as contas reguladas, execute a descoberta do Macie sobre os buckets de dados, e mantenha atual a evidência de vulnerabilidade do Inspector. O bloco de comandos ativa o Macie para a conta, para que os achados de descoberta alimentem a revisão de conformidade.

```bash
aws macie2 enable-macie --status ENABLED --region us-east-1
aws macie2 get-macie-session --region us-east-1
```

Passo 1: mova os conjuntos de dados regulados para contas dedicadas, com rede somente privada, chaves KMS por classe e SCPs de restrição de região. Mantenha logging central, agregação do Config e Security Hub na conta de segurança atendendo aos dois escopos.

Passo 2: ative o Macie nas contas reguladas e revise os buckets com achados de dados sensíveis. Remedie localizações inesperadas movendo os dados para dentro do escopo ou excluindo-os sob regras de retenção, e repita a descoberta em um cronograma.

Passo 3: ative o Inspector para varredura de EC2 e de imagens de contêiner, roteie os achados para o Security Hub, e defina prazos de remediação que satisfaçam a cadência de auditoria de cada estrutura.

Passo 4: aplique políticas de ciclo de vida e de Object Lock por conjunto de dados, com retenção alinhada ao requisito aplicável mais estrito, teste uma restauração a partir do cofre regulado, e monte a evidência do Audit Manager para um controle amostrado de cada estrutura.

### Comparação

| Necessidade de controle | Exemplo de mapeamento para dados de saúde | Exemplo de mapeamento para cartão de pagamento |
| --- | --- | --- |
| Controle de acesso e MFA | Revisões de acesso da força de trabalho e identidades únicas | MFA para acesso administrativo e remoto |
| Criptografia | Em repouso com chaves gerenciadas, em trânsito com TLS | Criptografia forte para dados de conta armazenados e transmitidos |
| Logging de auditoria | Registros de atividade do sistema de informação retidos | Logs retidos e revisados para sistemas dentro do escopo |
| Tratamento de vulnerabilidades | Análise de risco e evidência de correção | Evidência trimestral de varredura interna e externa |
| Ciclo de vida dos dados | Procedimentos de retenção e descarte | Limites de retenção e prova de descarte seguro |

:::predict Uma descoberta do Macie identifica um número de cartão de pagamento em um bucket de uso geral. O bucket está criptografado e não tem acesso público. Qual é a próxima ação de conformidade?
Trate a descoberta como um problema de posicionamento de dados fora do escopo, embora a criptografia e os controles de privacidade estejam habilitados. Identifique o responsável pelo conjunto de dados, determine se o objeto deve ser movido para a conta regulamentada dedicada ou excluído conforme a política de retenção e registre a decisão, o responsável e a data limite. Após a correção, repita a descoberta e guarde o resultado como evidência. A criptografia reduz a exposição, mas não restabelece a segregação de contas nem restringe o escopo da auditoria. Verifique também se cópias de backup e réplicas seguem as mesmas regras de localização aprovadas e atualize o inventário de dados para que futuras varreduras confirmem o limite pretendido.
:::

```oca-lab
{
  "id": "sap-c03-macie-data-disposition",
  "type": "branch",
  "title": "Decida o destino dos dados confidenciais e comprove o limite regulamentado",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O Macie encontra um número de cartão de pagamento em um bucket S3 de uso geral. O bucket está criptografado e não tem acesso público. O que o responsável pelos dados deve fazer em seguida?",
      "choices": [
        {
          "label": "Considere suficientes a criptografia e o bloqueio do acesso público e encerre a descoberta como estando em conformidade.",
          "verdict": "avoid",
          "outcome": "O objeto confidencial continua em uma conta e um bucket fora do limite regulamentado pretendido.",
          "explain": "A criptografia e os controles de acesso público reduzem a exposição, mas não resolvem o posicionamento dos dados nem o escopo da auditoria. Identifique o responsável e decida se a política exige mover ou excluir o objeto."
        },
        {
          "label": "Identifique o responsável pelo conjunto de dados, escolha uma transferência ou exclusão conforme a política e registre a decisão e a data limite.",
          "verdict": "best",
          "outcome": "A descoberta tem uma decisão atribuída a um responsável que coloca o objeto no escopo aprovado ou o remove conforme as regras de retenção.",
          "explain": "O Macie identifica onde há dados confidenciais. O responsável deve aplicar a decisão sobre retenção e limite da conta. Registre a decisão para que a correção possa ser verificada.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O objeto foi movido ou excluído. Que evidências o responsável pela conformidade deve verificar antes de encerrar a descoberta?",
      "choices": [
        {
          "label": "Repita a descoberta e verifique se backups e réplicas seguem as mesmas regras aprovadas de localização e retenção.",
          "verdict": "best",
          "outcome": "O responsável verifica se a descoberta original foi resolvida e se cópias não mantiveram a mesma lacuna de escopo.",
          "explain": "A decisão fica incompleta se um backup ou uma réplica ainda mantiver os dados fora do limite aprovado. Guarde o resultado da descoberta de acompanhamento e as evidências da localização das cópias."
        },
        {
          "label": "Encerre a descoberta assim que o objeto principal deixar de aparecer no bucket original.",
          "verdict": "avoid",
          "outcome": "A equipe pode não perceber cópias retidas ou não ter provas de que a decisão final seguiu a política.",
          "explain": "A visualização de um único objeto não comprova que a descoberta esteja limpa em todas as cópias nem que a ação de retenção exigida tenha sido registrada. Verifique a decisão e guarde as evidências antes de encerrar."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Misturar dados regulados e comuns em buckets compartilhados, o que expande o escopo de auditoria para tudo.
- Executar a descoberta de dados uma vez antes de uma auditoria e perder dados sensíveis que chegam depois.
- Tratar um relatório de varredura de vulnerabilidades como remediação, com achados envelhecendo além dos prazos de auditoria.
- Manter backups e réplicas fora das Regions aprovadas enquanto a primária permanece dentro do escopo.
- Usar o acesso de quebra-vidro rotineiramente, sem alarme nem revisão pós-uso.
:::

:::exam-lens Foco do exame
- Segregue dados regulados em contas dedicadas, com controles preventivos mais estritos.
- Mapeie cada requisito de estrutura para um mecanismo, um controle detectivo e evidência retida.
- Execute a descoberta do Macie continuamente e remedie dados sensíveis fora do escopo.
- Governe retenção, Object Lock, cópias de backup e exclusão segura por conjunto de dados.
- Mantenha a evidência contínua, para que as auditorias amostrem o histórico em vez de acionarem projetos.
:::

## Resumo

- O escopo de auditoria segue os dados regulados para onde as cópias forem.
- O Macie responde onde os dados sensíveis realmente estão.
- Ferramentas centrais compartilhadas podem atender escopos regulados separados.
- Retenção e descarte são controles com evidência, e não limpeza doméstica.
- Caminhos de quebra-vidro precisam de alarmes e revisão para continuar comprováveis.
