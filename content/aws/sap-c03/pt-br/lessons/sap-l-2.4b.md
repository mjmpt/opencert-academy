---
id: sap-l-2.4b
exam: sap-c03
lang: pt-br
title: "Arquiteturas de conformidade para cargas reguladas: estruturas, proteção de dados e ciclo de vida"
summary: "['O escopo de auditoria segue os dados regulados para onde as cópias forem.', 'O Macie responde onde os dados sensíveis realmente estão.', 'Ferramentas centrais compartilhadas podem atender escopos regulados separados.', 'Retenção e descarte são controles com evidência, e não limpeza doméstica.', 'Caminhos de quebra-vidro precisam de alarmes e revisão para continuar comprováveis.']"
---

## Cenário

Um provedor de tecnologia de saúde e um processador de pagamentos com cartão compartilham uma única equipe de plataforma. Os dois enfrentam auditorias externas, uma para o tratamento de dados de saúde e outra para controles de cartão de pagamento, e os dois armazenam dados regulados nas mesmas contas que dados comuns de aplicativo. A equipe precisa de segregação, descoberta de dados sensíveis, evidência de vulnerabilidade e retenção que satisfaça dois calendários de auditoria diferentes. Você precisa de uma arquitetura de conformidade que separe escopos regulados sem duplicar a plataforma inteira.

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

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Misturar dados regulados e comuns em buckets compartilhados, o que expande o escopo de auditoria para tudo.
- Executar a descoberta de dados uma vez antes de uma auditoria e perder dados sensíveis que chegam depois.
- Tratar um relatório de varredura de vulnerabilidades como remediação, com achados envelhecendo além dos prazos de auditoria.
- Manter backups e réplicas fora das Regions aprovadas enquanto a primária permanece dentro do escopo.
- Usar o acesso de quebra-vidro rotineiramente, sem alarme nem revisão pós-uso.

## Foco do exame

- Segregue dados regulados em contas dedicadas, com controles preventivos mais estritos.
- Mapeie cada requisito de estrutura para um mecanismo, um controle detectivo e evidência retida.
- Execute a descoberta do Macie continuamente e remedie dados sensíveis fora do escopo.
- Governe retenção, Object Lock, cópias de backup e exclusão segura por conjunto de dados.
- Mantenha a evidência contínua, para que as auditorias amostrem o histórico em vez de acionarem projetos.

## Resumo

- O escopo de auditoria segue os dados regulados para onde as cópias forem.
- O Macie responde onde os dados sensíveis realmente estão.
- Ferramentas centrais compartilhadas podem atender escopos regulados separados.
- Retenção e descarte são controles com evidência, e não limpeza doméstica.
- Caminhos de quebra-vidro precisam de alarmes e revisão para continuar comprováveis.
