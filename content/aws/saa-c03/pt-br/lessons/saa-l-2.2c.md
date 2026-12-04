---
id: saa-l-2.2c
exam: saa-c03
lang: pt-br
title: "Camada de dados resiliente: RDS Multi-AZ, Aurora, DynamoDB, durabilidade do S3 e RDS Proxy"
summary: "Escolha as opções de banco de dados e armazenamento que mantêm os dados disponíveis e duráveis diante de falhas, e use proxies para proteger o banco durante o failover."
---

## Cenário

Uma plataforma de e-commerce tem uma camada de aplicação sem estado, que escala bem, mas o banco de pedidos é uma única instância RDS MySQL. Durante um evento de manutenção, o banco reiniciou e a aplicação abriu milhares de novas conexões, o que o manteve fora do ar por 20 minutos. O histórico de pedidos está no S3, e uma tabela de sessões está no DynamoDB. A equipe quer um failover em cerca de um minuto, sem ação manual e sem perda de pedidos confirmados.

## O que você precisa saber

### Durabilidade versus disponibilidade

A **durabilidade** é a chance de os dados armazenados sobreviverem. A **disponibilidade** é se você consegue acessá-los agora. O Amazon S3 é projetado para 99,999999999% (11 noves) de durabilidade, armazenando os dados de forma redundante em vários dispositivos e em pelo menos três AZs para a maioria das classes de armazenamento (a S3 One Zone-IA usa uma única AZ). A disponibilidade muda conforme a classe. Os volumes EBS são replicados dentro da própria AZ, então a falha de uma AZ ainda pode deixar um volume inacessível. Use snapshots (armazenados no S3) e projetos multi-AZ para resiliência.

### RDS Multi-AZ

Em uma **implantação de instância Multi-AZ** do RDS, a instância primária tem um **standby síncrono** em outra AZ. As escritas são confirmadas nas duas, não há atraso de replicação, e o failover acontece automaticamente em caso de falha da instância, da AZ, de patches do sistema operacional ou de um problema de armazenamento. O endpoint DNS muda para o standby, normalmente em alguns minutos. O standby não atende leituras nesse modo, ele existe para a disponibilidade. Existe também a implantação de **cluster Multi-AZ de DB** (para MySQL e PostgreSQL), com um gravador e dois standbys legíveis em AZs diferentes, que oferece failover mais rápido e escala de leitura. Backups e a restauração de ponto no tempo protegem contra erros lógicos, o que o Multi-AZ não faz.

### Amazon Aurora

O Aurora armazena os dados em um volume compartilhado do cluster, replicado seis vezes em três AZs, que se recupera sozinho. As instâncias (um gravador e até muitas Aurora Replicas) se conectam ao volume. Se o gravador falha, uma Aurora Replica é promovida, normalmente em menos de um minuto; sem réplicas, o Aurora cria uma nova instância, o que leva mais tempo. As aplicações usam o **endpoint do cluster** para escritas e o **endpoint de leitor** para leituras balanceadas. O **Aurora Global Database** replica para até várias Regiões secundárias, com atraso típico abaixo de um segundo, e suporta failover entre Regiões e leituras locais em cada Região. O **Aurora Serverless v2** escala a capacidade em pequenos incrementos para cargas variáveis. O **Backtrack** (para Aurora MySQL) rebobina um banco no próprio lugar, sem restaurar a partir de um backup.

### Amazon DynamoDB

O DynamoDB replica os dados automaticamente em três AZs dentro de uma Região e oferece um SLA de alta disponibilidade. A **recuperação de ponto no tempo** restaura uma tabela a qualquer segundo dos últimos 35 dias. Os **backups sob demanda** mantêm cópias completas. As **tabelas globais** replicam entre Regiões com escritas multiativas (vence a última escrita), o que dá acesso local de baixa latência e resiliência regional, com RPO de cerca de um segundo. Os **Streams** capturam as alterações dos itens. Para cache, o DAX fica na frente.

### RDS Proxy e gestão de conexões

Um banco de dados tem um número finito de conexões, e cada conexão usa memória. Quando muitas instâncias de aplicação ou funções Lambda abrem conexões ao mesmo tempo, o banco pode ficar sem elas. O **RDS Proxy** é um pool de conexões gerenciado entre a aplicação e o RDS ou o Aurora. Ele mantém um pool de conexões já estabelecidas e multiplexa as sessões da aplicação sobre elas. Durante um failover, o proxy mantém as conexões da aplicação abertas e se reconecta ao novo primário, reduzindo o tempo de failover e evitando a tempestade de conexões. Ele se integra ao Secrets Manager e à autenticação do IAM e pode exigir TLS. Ele fica na mesma VPC, e as aplicações se conectam ao endpoint do proxy. Use-o para o Lambda e para aplicações com muitas conexões de curta duração.

### Resiliência de armazenamento e de arquivos

- O **EFS** armazena os dados em várias AZs de uma Região (ou em uma única AZ, nas classes One Zone), e pode replicar para outra Região.
- O **FSx** oferece sistemas de arquivos Multi-AZ para as opções Windows File Server, ONTAP e OpenZFS.
- Os snapshots do **EBS** podem ser copiados entre Regiões. O Multi-Attach (volumes io1 e io2) permite que algumas instâncias Nitro na mesma AZ compartilhem um volume para aplicações em cluster.
- O **S3**: versionamento, replicação (CRR e SRR) e Object Lock acrescentam proteção contra exclusão, e as classes de armazenamento multi-AZ dão resiliência à perda de uma AZ.

### Como escolher

| Requisito | Opção |
|---|---|
| Relacional, failover automático entre AZs, mesmo mecanismo | RDS Multi-AZ |
| Failover mais rápido, maior escala de leitura, nativo da nuvem | Aurora com réplicas |
| DR relacional entre Regiões com RPO baixo | Aurora Global Database ou réplica de leitura entre Regiões |
| Chave-valor, ativo-ativo em várias Regiões | Tabelas globais do DynamoDB |
| Muitas conexões de curta duração ou Lambda | RDS Proxy |
| Sistema de arquivos compartilhado entre AZs | EFS ou FSx Multi-AZ |

## Como funciona na prática

Corrigindo o banco de dados do e-commerce:

1. Converta a instância MySQL para Aurora MySQL, com um gravador na AZ a e um leitor na AZ b (use uma restauração de snapshot ou uma réplica de leitura Aurora da instância RDS e promova-a).
2. Crie um RDS Proxy para o cluster, com as credenciais no Secrets Manager. A aplicação se conecta ao endpoint do proxy com TLS.
3. Aponte os relatórios somente leitura para o endpoint de leitor.
4. Ative a retenção de backup de ponto no tempo de 14 dias e copie os snapshots para outra Região com o AWS Backup.
5. Ative a recuperação de ponto no tempo do DynamoDB na tabela de sessões, e converta-a em tabela global se as sessões precisarem sobreviver à perda de uma Região.
6. Teste o failover pelo console ou pela CLI em uma janela de baixo movimento e meça o tempo de recuperação:

```bash
aws rds failover-db-cluster --db-cluster-identifier orders-cluster
aws dynamodb update-continuous-backups --table-name sessions \
  --point-in-time-recovery-specification PointInTimeRecoveryEnabled=true
```

A aplicação deve se reconectar com novas tentativas e recuo exponencial, para que um failover seja uma pausa curta, e não uma indisponibilidade.

## Armadilhas comuns

- **Tratar o standby Multi-AZ como uma réplica de leitura.** No modo de instância, ele não atende leituras.
- **Esperar que o Multi-AZ cubra exclusões acidentais.** Use backups, recuperação de ponto no tempo e snapshots.
- **Codificar endpoints de instância no código.** Use os endpoints do cluster, do leitor e do proxy para que o failover seja transparente.
- **Deixar o Lambda se conectar diretamente a um banco pequeno.** Use o RDS Proxy.
- **Confundir durabilidade com disponibilidade.** Onze noves de durabilidade não significam que os dados estão acessíveis durante uma interrupção.
- **Ignorar o atraso de replicação em projetos entre Regiões.** Ele define o seu RPO real.

## Foco do exame

- Escolha RDS Multi-AZ, Aurora e tabelas globais do DynamoDB para as necessidades declaradas de disponibilidade e RPO.
- Distinga Multi-AZ (disponibilidade) de réplicas de leitura (desempenho).
- Use o RDS Proxy para lidar com tempestades de conexões e reduzir o impacto do failover.
- Conheça o projeto de durabilidade do S3 e quando replicação ou versionamento são necessários.
- Reconheça as janelas de recuperação de ponto no tempo e os recursos de backup.

## Resumo

- O RDS Multi-AZ oferece standby síncrono e failover automático. No modo de instância, não atende leituras.
- O Aurora usa um volume compartilhado com seis cópias, promoção rápida de réplicas e o Global Database para DR regional.
- O DynamoDB é multi-AZ por padrão, com recuperação de ponto no tempo de 35 dias e tabelas globais multiativas.
- O RDS Proxy agrupa conexões e suaviza os failovers.
- A durabilidade do S3 é de onze noves. Versionamento e replicação protegem contra perda lógica.
- Use endpoints que acompanham o failover e tente novamente com recuo.
