---
id: saa-l-2.2b
exam: saa-c03
lang: pt-br
title: "Estratégias de recuperação de desastres: RPO, RTO e os quatro padrões de DR"
summary: "Escolha uma estratégia de recuperação de desastres a partir dos objetivos de tempo e de ponto de recuperação, e projete backup e restauração, pilot light, warm standby e ativo-ativo."
---

## Cenário

Um grupo de hospitais executa seu sistema de agendamento de pacientes na Região de Frankfurt. Depois de um exercício de mesa, o conselho faz três perguntas: quantos dados podemos perder, por quanto tempo o agendamento pode ficar fora do ar e quanto custa cada nível de proteção. O diretor de TI define uma meta: perder no máximo cinco minutos de dados e voltar em até uma hora. O plano atual é um backup noturno copiado para a mesma Região.

## O que você precisa saber

### RPO e RTO

O **objetivo de ponto de recuperação (RPO)** é a quantidade máxima aceitável de perda de dados, medida em tempo. Ele determina com que frequência os dados devem ser copiados ou replicados. Um RPO de cinco minutos significa que a cópia mais recente pode ter no máximo cinco minutos. O **objetivo de tempo de recuperação (RTO)** é o tempo máximo aceitável entre a interrupção e a restauração do serviço. Ele determina quanto da recuperação precisa ser automatizado e quanta capacidade já deve estar em execução. RPO e RTO são decisões de negócio. Valores menores custam mais. Uma carga de trabalho pode ter metas diferentes para componentes diferentes.

Os desastres incluem eventos naturais, grandes falhas de energia ou de rede, erro humano (uma implantação ruim ou dados apagados), atividade maliciosa, como ransomware, e problemas nos serviços de uma Região. Projetos multi-AZ protegem contra falhas de AZ. A recuperação de desastres para outra Região protege contra eventos regionais. Backups com imutabilidade protegem contra exclusão e ransomware.

### As quatro estratégias de DR

O documento técnico da AWS sobre recuperação de desastres descreve quatro padrões, em ordem de custo crescente e tempo de recuperação decrescente.

| Estratégia | O que roda na Região de DR | RPO e RTO típicos | Custo |
|---|---|---|---|
| Backup e restauração | Apenas os backups (e a infraestrutura como código) | RPO de horas, RTO de 24 horas ou mais | Mais baixo |
| Pilot light | Dados replicados e serviços centrais, como bancos de dados, em execução. Servidores de aplicação desligados ou não implantados | RPO de minutos, RTO de dezenas de minutos a horas | Baixo |
| Warm standby | Uma cópia reduzida, mas totalmente funcional, em execução o tempo todo | RPO de segundos a minutos, RTO de minutos | Médio |
| Ativo-ativo multissite | Capacidade total nas duas Regiões, ambas atendendo tráfego | RPO próximo de zero, RTO próximo de zero | Mais alto |

No momento do failover, o pilot light precisa iniciar (ou escalar) os servidores de aplicação. O warm standby só precisa escalar. O ativo-ativo só precisa desviar o tráfego para longe da Região com falha.

### Blocos de construção para DR

- **Replicação de dados**: Replicação entre Regiões do S3 (CRR), réplicas de leitura entre Regiões do RDS, Aurora Global Database (atraso de replicação típico abaixo de um segundo e failover regional gerenciado), tabelas globais do DynamoDB (replicação multiativa), cópias de snapshots do EBS, replicação do EFS e replicação do FSx.
- **Backups**: AWS Backup com cópia entre Regiões e entre contas e um cofre bloqueado.
- **Replicação de servidores**: o **AWS Elastic Disaster Recovery (DRS)** replica continuamente servidores (físicos, virtuais ou EC2) para uma área de preparação de baixo custo e lança instâncias de recuperação sob demanda, com RPO de segundos e RTO de minutos. Ele suporta a migração de ambientes locais para a AWS e a recuperação entre Regiões.
- **Infraestrutura como código**: CloudFormation ou Terraform para recriar o ambiente rapidamente. Os StackSets implantam em muitas contas e Regiões.
- **Gestão de tráfego**: failover do Route 53, roteamento ponderado ou por latência com verificações de integridade. O Global Accelerator pode deslocar o tráfego entre Regiões sem esperar pelos TTLs do DNS. O Route 53 Application Recovery Controller coordena o failover.
- **Configuração e segredos**: replicar AMIs, parâmetros, segredos (réplicas multirregionais do Secrets Manager) e chaves do KMS (chaves multirregionais).

### Escolhendo uma estratégia

Parta do RPO e do RTO e depois verifique o custo. Se o RTO é de horas e o RPO é de um dia, backup e restauração podem bastar. Se o RPO é de minutos e o RTO abaixo de uma hora, pilot light ou warm standby com replicação do banco se encaixam. Se o negócio não tolera nem minutos, use ativo-ativo, aceitando a complexidade da consistência dos dados (por exemplo, tabelas globais do DynamoDB ou Aurora Global Database com encaminhamento de escrita). Considere também as **cotas de serviço** na Região de DR: é preciso ter cota e capacidade, e por isso algumas equipes usam Reservas de Capacidade sob demanda na Região de DR.

### Testes

Um plano não testado é uma esperança. Faça exercícios de failover regularmente, teste restaurações a partir dos backups, meça o RTO e o RPO reais e mantenha os runbooks em um lugar que continue disponível quando a Região principal estiver fora do ar. Automatize o retorno (failback).

## Como funciona na prática

Para o grupo de hospitais (RPO de 5 minutos, RTO de 1 hora), escolha **pilot light ou warm standby**. Um projeto sensato:

1. Na Região principal (Frankfurt), mantenha a arquitetura de três AZs.
2. Em uma segunda Região (Irlanda), crie um cluster secundário do Aurora Global Database, uma réplica do bucket do S3 com CRR, uma cópia das AMIs e a pilha definida com o CloudFormation.
3. Mantenha um warm standby mínimo: uma instância pequena de aplicação e o ALB na Irlanda, com o Auto Scaling group em um mínimo de 1 e um modelo de execução preparado.
4. Crie um registro de failover no Route 53 com uma verificação de integridade no ALB principal, e um runbook para promover o banco de dados.
5. Em caso de falha: promova o cluster Aurora secundário, escale o ASG para o tamanho de produção (aumentando o mínimo) e deixe o Route 53 enviar o tráfego para a Irlanda.

```bash
# promote the Aurora secondary Region during a disaster
aws rds failover-global-cluster --global-cluster-identifier scheduling-global \
  --target-db-cluster-identifier arn:aws:rds:eu-west-1:111122223333:cluster:scheduling-ie \
  --allow-data-loss

# scale up the standby application tier
aws autoscaling update-auto-scaling-group --auto-scaling-group-name sched-ie \
  --min-size 6 --desired-capacity 6
```

Copie também os backups para um cofre bloqueado em uma conta separada, porque a replicação copia erros e ransomware com a mesma fidelidade com que copia dados bons. Faça um game day a cada trimestre e registre o RTO medido.

## Armadilhas comuns

- **Tratar replicação como backup.** Um registro apagado ou criptografado também é replicado. Mantenha backups de ponto no tempo.
- **Ignorar as cotas na Região de DR.** Você não consegue lançar 200 instâncias se a cota é de 20.
- **Depender de passos feitos no console durante um desastre.** Automatize e teste os runbooks.
- **Escolher o ativo-ativo sem uma estratégia de dados.** Escritas conflitantes precisam de regras claras.
- **Definir RPO e RTO por palpite.** Obtenha-os do negócio, com as contrapartidas de custo.
- **Esquecer as dependências.** DNS, identidade, segredos e certificados também precisam existir na Região de DR.

## Foco do exame

- Calcule qual estratégia de DR corresponde a um dado RPO, RTO e orçamento.
- Reconheça os serviços de cada padrão: AWS Backup, Elastic Disaster Recovery, Aurora Global Database, tabelas globais do DynamoDB, CRR do S3, Route 53.
- Distinga backup, replicação e alta disponibilidade.
- Planeje cotas, capacidade e testes na Região de recuperação.
- Saiba que o pilot light mantém os dados e os serviços centrais em execução, e que o warm standby mantém uma cópia completa reduzida.

## Resumo

- O RPO mede a perda de dados tolerável. O RTO mede o tempo de indisponibilidade tolerável.
- Os quatro padrões são backup e restauração, pilot light, warm standby e ativo-ativo.
- RPO e RTO menores exigem replicação contínua e capacidade em execução, e custam mais.
- O Elastic Disaster Recovery replica servidores continuamente para uma recuperação rápida.
- Backups em uma conta e uma Região separadas protegem contra exclusão e ransomware.
- Teste o failover e o failback regularmente.
