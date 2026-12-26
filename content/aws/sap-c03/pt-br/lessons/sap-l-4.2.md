---
id: sap-l-4.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.2
lang: pt-br
title: 'Projetar arquiteturas de recuperação de desastres: RTO, RPO e as quatro estratégias de DR'
summary: O RTO limita a indisponibilidade, o RPO limita a perda de dados. Estratégias mais baratas trocam recuperação mais longa por custo corrente
  menor. Pilot light, standby morno e ativo-ativo formam um espectro de custo. A medição do atraso define o RPO honesto. DR não testado é DR presumido,
  o que não é DR nenhum.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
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
Uma plataforma de pagamentos opera em uma única Region. A liderança define objetivos de recuperação depois de um achado do regulador: serviços críticos de pagamento devem se recuperar em quatro horas, com no máximo quinze minutos de perda de dados, enquanto sistemas de relatórios podem tolerar um dia. O plano atual de backup restaura um banco de dados em nove horas e nunca foi testado. Você precisa de estratégias de DR associadas por carga aos objetivos de tempo de recuperação e ponto de recuperação, com o custo subindo apenas onde os objetivos exigem.
:::

## O que você precisa saber

### Objetivos de recuperação orientam a seleção de estratégias

O objetivo de tempo de recuperação, RTO, é o tempo máximo aceitável para restaurar o serviço após um desastre. O objetivo de ponto de recuperação, RPO, é a perda máxima aceitável de dados, medida para trás a partir do momento do desastre. O custo da estratégia sobe conforme os dois números encolhem. O backup e restauração mantém cópias dos dados, com infraestrutura corrente mínima, alcançando um RTO longo e um RPO definido pela frequência de backup e pela duração da restauração. O pilot light mantém um ambiente central mínimo pronto na Region de recuperação, como um banco de dados reduzido e a rede, para que os sistemas de negócio possam escalar rapidamente. O standby morno roda uma cópia reduzida, porém funcional, do ambiente, cortando o tempo de recuperação a um custo estável. O multi-site ativo-ativo atende a produção em várias Regions ao mesmo tempo, alcançando o menor RTO e RPO, com o maior custo e a maior complexidade de consistência de dados.

As quatro estratégias são um espectro aplicado por carga, e não uma única escolha de ambiente. Camadas de autorização de pagamentos, com um RTO de quatro horas e um RPO de quinze minutos, podem se encaixar em standby morno, com replicação frequente. Relatórios, com um dia de tolerância, se encaixam em backup e restauração. O exame espera que candidatos leiam os valores de RTO e RPO no enunciado e selecionem a estratégia mais barata que os atenda, resistindo à resposta padrão de ativo-ativo em todo lugar. A infraestrutura como código torna os ambientes do pilot light e do standby morno implantáveis e testáveis, o que encolhe o tempo de recuperação sem o custo permanente de produção duplicada.

A seleção de estratégia fica mais afiada quando os objetivos de recuperação são questionados pelos donos em vez de aceitos como pedidos iniciais. Um RTO de quatro horas que ninguém precificou pode exigir silenciosamente gasto com standby morno para sistemas cujo impacto de negócio tolera um dia, enquanto um RPO de quinze minutos aceito casualmente pode impor replicação contínua para dados cuja janela de perda o negócio aceitaria de bom grado trocar pela economia de backup. O workshop de arquitetura apresenta, portanto, cada objetivo com a curva de custo da estratégia dele, e os donos assinam a combinação que financiam. A gravidade dos dados complica o caminho mais barato, porque um standby morno em uma Region distante ainda precisa de camadas de aplicativo, segredos, certificados e endpoints de integração implantados lá, e essas dependências empurram, com frequência, projetos de pilot light para standby morno na prática. A cadência de testes deve acompanhar a taxa de mudança, já que um standby exercitado anualmente em um ambiente que implanta semanalmente é um artefato histórico. Deveres de comunicação com reguladores e clientes também entram nos objetivos de recuperação, porque um serviço tecnicamente recuperado, cuja comunicação de status atrasa, cria um segundo incidente. O projeto profissional de DR registra objetivos, estratégias financiadas, atraso medido e resultados de exercícios por carga, para que a liderança revise a recuperação como uma capacidade comprada, com evidência, em vez de um diagrama com intenções.

### Escolhas de replicação de dados por trás de cada estratégia

A movimentação de dados por trás de uma estratégia de DR deve corresponder ao RPO. Backups automáticos do RDS e do Aurora, com recuperação point-in-time, suportam estratégias baseadas em restauração, com o RPO determinado pela retenção de backups e de logs de transações. Réplicas de leitura entre Regions e bancos de dados globais do Aurora replicam continuamente, com atraso mensurável, suportando pilot light e standby morno, com RPO em minutos ou segundos, conforme o atraso. A replicação entre Regions do S3 e cópias em cofres de backup suportam a recuperação de objetos e arquivos. Tabelas globais do DynamoDB replicam mudanças de itens entre Regions para padrões multi-site, com aceitação de consistência por item. O atraso medido sob carga, e não adjetivos de fabricante, define o número honesto do RPO.

A prontidão da camada de aplicativo completa a estratégia. Um banco de dados do standby morno, sem uma arquitetura de aplicativo implantável atrás do failover do Route 53, é um projeto pela metade. Templates de infraestrutura como código, AMIs, imagens de contêiner e configurações devem existir na Region de recuperação, sob o mesmo controle de mudanças da produção, testados fazendo failover de fato em exercícios de DR. O failover de DNS, com verificações de integridade e valores curtos de TTL, direciona os usuários, enquanto as etapas de promoção da camada de dados são runbooks automatizados, com portões cronometrados. O achado do regulador no cenário só é respondido quando um exercício cronometrado prova a recuperação dentro de quatro horas, com perda de dados de quinze minutos.

### Custo, complexidade e disciplina de testes

O custo de DR é dominado por rodar capacidade duplicada e replicar dados continuamente. O pilot light minimiza o custo corrente, aceitando o tempo de escalonamento durante a recuperação. O standby morno paga capacidade reduzida, em execução, continuamente. O multi-site ativo-ativo paga perto do dobro do custo de produção, mais a transferência entre Regions e a engenharia de consistência. O backup e restauração paga armazenamento pelas cópias e o tempo de recuperação durante a restauração. O projeto declara o custo mensal de DR por carga, ao lado do RTO e do RPO dela, para que a liderança financie os objetivos conscientemente em vez de descobri-los na fatura.

Os testes são um componente da estratégia, e não um extra opcional. Game days e exercícios programados de DR fazem failover de ambientes pilot light, restauram backups em contas isoladas, medem o RTO e o RPO alcançados, e registram lacunas como chamados de engenharia. Um standby morno não testado decai conforme a produção muda, porque AMIs, esquemas e DNS derivam para longe da cópia de recuperação. A automação de runbooks pelo Systems Manager e implantações acionadas por pipeline mantêm os ambientes de recuperação atuais. O exame recompensa repetidamente respostas que incluem recuperação testada, objetivos medidos e seleção de estratégia por carga, em vez de projetos monolíticos.

## Como funciona na prática

Atribua estratégias por carga a partir dos objetivos, replique os dados para corresponder a cada RPO, e prove a recuperação por exercício. O bloco de comandos inicia um formato de ponto de recuperação sob demanda do AWS Backup para a camada baseada em restauração.

```bash
aws backup list-recovery-points-by-backup-vault --backup-vault-name payments-vault --region us-west-2
aws backup describe-recovery-point --recovery-point-arn arn:aws:backup:us-west-2:111122223333:recovery-point/0123456789abcdef0 --region us-west-2
```

Passo 1: registre o RTO e o RPO por carga, com os donos de negócio. Relatórios aceitam backup e restauração. Serviços de pagamento exigem standby morno. Camadas de conteúdo estático, com atendimento multi-Region, já atendem aos objetivos por CDN e objetos replicados.

Passo 2: replique os dados de pagamento continuamente para a Region de recuperação, com alarmes de atraso medido atrelados ao RPO de quinze minutos. Implante a capacidade de aplicativo do pilot e do standby a partir dos mesmos templates de infraestrutura da produção.

Passo 3: publique o failover de DNS, com verificações de integridade do Route 53 e um TTL curto para o endpoint de pagamento, e automatize as etapas de promoção do standby como runbooks, com portões cronometrados e critérios de reversão.

Passo 4: execute um exercício cronometrado de failover em uma janela de manutenção, meça o RTO e o RPO alcançados em relação aos objetivos, corrija as lacunas, e repita trimestralmente, para que a deriva não invalide silenciosamente o projeto.

### Comparação

| Estratégia | Formato típico de RTO e RPO | Custo corrente |
| --- | --- | --- |
| Backup e restauração | Horas a um dia; RPO pela frequência de backup | Apenas cópias de armazenamento |
| Pilot light | Dezenas de minutos a horas para escalar | Ambiente central mínimo |
| Standby morno | Minutos a dezenas de minutos | Ambiente funcional reduzido |
| Multi-site ativo-ativo | Indisponibilidade quase zero, segundos de risco de perda de dados | Quase produção duplicada em todo lugar |

:::predict Um serviço de pagamentos precisa de um RTO de 4 horas e um RPO de 15 minutos. O exercício de restauração mais recente levou 9 horas, enquanto a camada de relatórios tolera um dia para a recuperação. Qual estratégia o responsável deve financiar para cada carga de trabalho?
Use uma estratégia de recuperação que atenda ao objetivo de cada carga de trabalho. A camada de pagamentos precisa de uma recuperação mais rápida do que o plano testado de backup e restauração. Portanto, avalie uma warm standby com replicação contínua e atraso medido inferior a 15 minutos. Mantenha backup e restauração para relatórios se a duração da restauração e a frequência dos backups atenderem aos objetivos de um dia. Registre o custo mensal e comprove o caminho de recuperação dos pagamentos em um exercício cronometrado. Não escolha active-active como padrão, pois custa mais e exige trabalho adicional de consistência sem evidências de que esses objetivos o exijam.
:::

:::warning Armadilhas comuns
- Selecionar ativo-ativo para toda carga, independentemente dos objetivos declarados dela.
- Citar o RPO a partir do marketing da replicação em vez do atraso medido sob carga de produção.
- Manter um banco de dados standby sem uma camada de aplicativo implantável nem failover de DNS atrás dele.
- Tratar a existência de backups como prova de recuperação, sem um exercício cronometrado de restauração.
- Permitir que ambientes standby derivem das AMIs, dos esquemas e da configuração de produção.
:::

:::exam-lens Foco do exame
- Derive a estratégia por carga a partir dos valores de RTO e RPO dela.
- Associe o atraso da replicação de dados ao RPO e meça-o continuamente.
- Implante os ambientes de recuperação a partir dos mesmos templates da produção.
- Faça o failover dos usuários com verificações de integridade e valores curtos de TTL.
- Prove os objetivos com exercícios cronometrados e feche as lacunas encontradas.
:::

## Resumo

- O RTO limita a indisponibilidade, o RPO limita a perda de dados.
- Estratégias mais baratas trocam recuperação mais longa por custo corrente menor.
- Pilot light, standby morno e ativo-ativo formam um espectro de custo.
- A medição do atraso define o RPO honesto.
- DR não testado é DR presumido, o que não é DR nenhum.
