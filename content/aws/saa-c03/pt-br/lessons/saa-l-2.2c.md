---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: pt-br
title: "Camada de dados resiliente: RDS Multi-AZ, Aurora, DynamoDB, durabilidade do S3 e RDS Proxy"
summary: "Escolha opções de proteção de dados e failover e verifique se a aplicação consegue se reconectar e proteger pedidos confirmados."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Os pedidos ficaram fora do ar após o banco de dados reiniciar
Um varejista tem uma camada web sem estado e um único banco RDS for MySQL. Durante a manutenção o banco reinicia. Os servidores web abrem conexões ao mesmo tempo e o checkout fica indisponível por 20 minutos. A equipe precisa reduzir o tempo de recuperação após falha da instância preservando pedidos confirmados e provar que uma restauração posterior recupera de uma atualização em massa errada.
:::

## Dê a cada armazenamento um requisito de recuperação

Uma linha de pedido representa uma transação que precisa sobreviver a um host de banco com falha. Uma sessão pode ter requisito diferente se o cliente puder entrar novamente. Um objeto de fatura exige retenção durável e forma de recuperar uma versão anterior após sobrescrita. Comece com expectativa separada de perda e recuperação para cada item para comparar a política com o comportamento esperado pelo negócio.

Durabilidade trata se os bytes gravados sobrevivem. Disponibilidade trata se uma solicitação desses bytes tem sucesso quando feita. O Amazon S3 Standard é projetado para 99,999999999 por cento de durabilidade e 99,99 por cento de disponibilidade ao ano e suporta a perda de uma AZ inteira. O S3 One Zone-IA armazena com redundância em uma AZ e serve para dados recriáveis. Para o histórico de faturas, escolha uma classe que atenda ao requisito de AZ e ative S3 Versioning se precisar de versões antigas após sobrescrita. Peça a uma pessoa da equipe que localize e restaure uma versão anterior em um teste. Defina separadamente as regras de retenção e exclusão exigidas pelo arquivo de faturas.

Uma instância EC2 com volume EBS de AZ única permanece sujeita ao limite dessa AZ. Um snapshot fornece um ponto de recuperação para criar outro volume sem reproduzir pedidos posteriores. Volumes Multi-AZ compatíveis gp3 e io2 replicam de forma síncrona para uma AZ em espera. O [guia de volumes EBS Multi-AZ](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) explica como fazer failover do volume, montá-lo em instância de espera e reiniciar a aplicação. A réplica em espera não serve leituras nem gravações até o failover. Para arquivos compartilhados ativos entre AZs, avalie Regional Amazon EFS ou implantação Multi-AZ adequada do Amazon FSx.

## Selecione o layout do banco e o endpoint

Uma implantação RDS Multi-AZ DB instance possui uma espera síncrona em outra AZ. O RDS pode fazer failover para ela. Leituras da aplicação usam o banco principal porque a espera existe para failover. Se for preciso atender leituras nas instâncias em espera, um cluster RDS Multi-AZ compatível oferece um gravador e duas esperas legíveis em três AZs. Verifique motor, versão e Região antes de escolher. Uma réplica de leitura assíncrona é outra opção de descarga de leituras, com seu próprio atraso e promoção.

O Aurora replica o volume do cluster entre nós de armazenamento em várias AZs mesmo com uma única instância DB. Para failover de computação, coloque uma Aurora Replica em AZ diferente do gravador. O Aurora promove uma réplica existente; sem ela precisa criar uma instância substituta, o que demora mais. Use o endpoint do cluster para gravações de pedidos para reconectar ao novo gravador usando o mesmo endereço. Use o endpoint leitor para relatórios que tolerem atraso. Ele equilibra conexões entre réplicas, então um cliente com conexão persistente não deve esperar troca de réplica a cada consulta.

O Aurora Global Database adiciona Regiões secundárias para leituras e recuperação de desastres. A replicação a partir da Região principal é assíncrona. Switchover planejado e failover não planejado são operações distintas. No exercício de queda, meça a última transação recuperada e o tempo para retomar gravações na Região selecionada.

## Inspecione a configuração de conexão antes de testar failover

O [guia de endpoints do Aurora](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) mostra como obter atributos de endpoint usando `describe-db-clusters`. Esta versão somente leitura limita a inspeção a um cluster de ambiente isolado e projeta endpoints e membros. Substitua `orders-training` e a Região.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

Registre o membro marcado como writer e os endpoints antes do exercício. Após um failover aprovado em ambiente isolado, inspecione a saída novamente. Verifique se o membro selecionado agora tem o papel writer e se a aplicação segue usando o endpoint do cluster ou proxy previsto. Registre qual instância e AZ hospedaram cada membro. A lista sozinha não prova colocação em AZs distintas nem recuperação do checkout.

O RDS Proxy agrupa e reutiliza conexões de banco. Isso evita que rajadas de conexões curtas esgotem o banco e reduz interrupção ao mudar para um novo gravador. Alguns comportamentos fixam (pinning) uma sessão de cliente a uma conexão. Meça contagem de conexões e pinning com o driver real antes de supor que um pool pequeno basta. Uma transação interrompida ainda pode retornar erro: quando o resultado for incerto, consulte o ID estável de envio do cliente antes de tentar novamente e mantenha restrição única no banco.

Em um checkout que grava o pedido e perde a conexão antes do retorno do commit, consulte o ID original no banco antes de reenviar. Se o pedido já existe, devolva o resultado existente ao cliente e preserve a restrição de unicidade no banco. Use o endpoint gravador para evitar atraso de réplica de relatório. Instrumente separadamente aquisição de conexão e execução transacional para distinguir disputa no pool, promoção e consulta pesada.

## Separe failover, replicação e recuperação pontual

Para sessões do DynamoDB que exigem acesso em várias Regiões, decida o modo de consistência das global tables na criação. Multi-Region eventual consistency (MREC) replica de forma assíncrona com comportamento last-writer-wins. Multi-Region strong consistency (MRSC) é uma opção distinta com requisitos de réplicas e Regiões. Verifique Regiões compatíveis e adequação ao orçamento de latência. Uma tabela de Região única ainda pode usar DynamoDB PITR de 1 a 35 dias. Ao restaurar para nova tabela, teste o acesso e confirme configurações antes de atender tráfego.

Uma atualização SQL ruim pode refletir nas cópias redundantes quase na hora. Ensaie restaurar um ponto conhecido antes de uma atualização errada intencional em banco isolado e compare amostra de IDs e totais. No exercício separado de failover, registre o horário do último pedido confirmado, primeira reconexão, primeira gravação após a falha e número de duplicatas. Guarde separadamente as evidências de recuperação da infraestrutura, dos dados e da experiência do cliente.

:::exam-lens Escolha o mecanismo para a falha descrita
Use espera para failover automático, réplica legível ou endpoint leitor para leitura e ponto de recuperação para perda lógica. Adicione RDS Proxy quando a pressão de conexões fizer parte da falha. Pergunte se a resiliência desejada precisa cobrir AZs ou Regiões inteiras antes de escolher o modo do banco.
:::
