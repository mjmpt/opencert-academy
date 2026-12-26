---
id: sap-l-3.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.4
lang: pt-br
title: 'Otimizar custos de armazenamento e de banco de dados: ciclos de vida, classes e economia de mecanismos'
summary: O preço da classe de armazenamento sozinho nunca decide o custo total. Regras de ciclo de vida devem respeitar durações mínimas de cobrança.
  Snapshots e volumes órfãos são valor puro sem retorno. O Aurora otimizado para E/S troca o preço do armazenamento por zero de taxas de E/S.
  O modo de cobrança do DynamoDB segue a previsibilidade do tráfego.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
- url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
  title: Amazon EBS volumes (AWS)
  checked: 2026-12-10
  expect:
  - ebs volumes
  - amazon ebs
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
Cobranças de armazenamento e de banco de dados agora excedem a computação. Um bucket S3 guarda sete anos de objetos na classe de acesso frequente, milhares de snapshots EBS desanexados se acumulam, uma tabela DynamoDB paga taxas sob demanda para um tráfego plano e estável, e as cobranças de E/S do Aurora surpreendem a revisão financeira. Você precisa de economia de ciclo de vida e de mecanismos que alinhe cada conjunto de dados ao comportamento de armazenamento correto mais barato.
:::

## O que você precisa saber

### Classes de armazenamento S3 e transições de ciclo de vida

O Amazon S3 oferece classes de armazenamento ao longo de linhas de custo de acesso e de recuperação. O S3 Standard atende dados acessados com frequência. O S3 Intelligent-Tiering move objetos entre acesso frequente e infrequente automaticamente, com base nos padrões de acesso, com uma taxa de monitoramento por objeto que atende padrões imprevisíveis. O S3 Standard-IA e o S3 One Zone-IA trocam a resiliência entre zonas por um preço menor de armazenamento em dados que podem ser recriados ou não precisam de redundância entre zonas. O S3 Glacier Instant Retrieval, Flexible Retrieval e Deep Archive reduzem o custo para dados frios, com taxas de recuperação e latência apropriadas ao acesso de arquivo. Regras de ciclo de vida transitam objetos por idade, expiram dados cuja retenção terminou, e cancelam uploads multipart incompletos que de outro modo cobram invisivelmente.

O projeto de ciclo de vida começa da medição de acesso. A análise de classe de armazenamento do S3 e o logging de acesso mostram quais prefixos esfriam e quando, para que as transições aconteçam na idade que os dados provam, em vez de em noventa dias presumidos. Durações mínimas de cobrança por classe punem transições prematuras para fora, então uma regra que move objetos para uma classe de arquivo aos trinta e cinco dias, enquanto os usuários ainda os recuperam mensalmente, pode custar mais do que ficar onde está. Abortes de upload multipart, limpeza de versões não atuais, e decisões de escopo de replicação completam a higiene da fatura de armazenamento. O exame espera que candidatos calculem o custo total, incluindo efeitos de recuperação e de exclusão prematura, e não o preço do armazenamento isoladamente.

A economia de recuperação merece modelagem explícita, porque classes de arquivo invertem a intuição usual de que armazenamento mais barato é sempre mais barato. Um conjunto de dados lido mensalmente em porções grandes pode custar mais a partir de uma classe glacier, com taxas de recuperação, do que a partir de armazenamento de acesso infrequente, enquanto um conjunto gravado uma vez e lido durante auditorias se encaixa no Deep Archive, apesar da recuperação lenta. A automação do Intelligent-Tiering remove o fardo de previsão para padrões imprevisíveis, a uma taxa de monitoramento por objeto que penaliza ambientes com muitos objetos minúsculos, então a distribuição de tamanhos de objeto entra na decisão de ciclo de vida. Versionamento e replicação multiplicam toda decisão de classe, porque versões não atuais e cópias de réplica herdam o comportamento da classe de armazenamento pelas próprias regras, e podem manter silenciosamente o preço de acesso frequente para dados que o ciclo de vida primário moveu. Incompletos de upload multipart são a linha invisível clássica, acumulando cobranças de armazenamento por uploads abandonados por trabalhos com falha, até existir uma regra de abort. Uma revisão de armazenamento que relata o custo por bucket, sem classe, versão e artefatos de upload, ainda não encontrou a fatura. O padrão profissional relata o custo total por conjunto de dados, entre classes e cópias, e depois ajusta as transições pela idade de acesso medida, e não por palpites de calendário.

### Economia de bloco, arquivo e snapshots

O preço de volumes EBS segue o tipo e o tamanho: io2 Block Express e io2 para cargas de alto IOPS, gp3 para desempenho e preço equilibrados, com opções de vazão, gp2 com preço legado, e opções HDD frias sc1 ou st1 onde IOPS não justificam o custo de SSD. Volumes desanexados e snapshots antigos são desperdício puro, com relatórios dedicados, e o ciclo de vida de snapshots por políticas do AWS Backup ou do Data Lifecycle Manager os expira por regra. Redimensionar volumes para baixo exige trabalho no sistema de arquivos, então o dimensionamento correto na criação, a partir da vazão e dos IOPS medidos, importa mais do que a correção posterior. O armazenamento de instância incluído em certas instâncias é efêmero e precificado dentro da instância, o que atende dados de cache e de rascunho, mas nunca armazenamento durável por acidente.

Sistemas de arquivos têm a própria economia. O EFS cobra armazenamento por classe, entrando no acesso infrequente automaticamente com comportamento no estilo Intelligent-Tiering, mais cobranças de vazão sob modos provisionado ou elástico. O preço do FSx para Windows inclui a capacidade do servidor de arquivos e o armazenamento de backup. A alavanca de projeto é associar a necessidade de protocolo ao serviço, medir a vazão realmente consumida, e expirar compartilhamentos obsoletos. A economia de backup entra na mesma revisão: o armazenamento de backup em cofres, por serviço, carrega cobranças por GB-mês, cópias entre Regions as duplicam, e a retenção além da necessidade regulatória é desperdício pago, com um sabor de risco de auditoria.

### Economia de mecanismos de banco de dados e modos de capacidade

O preço relacional separa horas de computação, GB-meses de armazenamento e E/S. O Aurora adiciona cobranças de E/S por milhão de requisições, atenuadas pela opção otimizada para E/S, que eleva o preço do armazenamento e remove as cobranças de E/S por requisição para clusters pesados em E/S. Implantações Multi AZ duplicam aproximadamente o custo de instância para o standby, precificado como seguro contra falha de zona, que deve ser justificado por carga, e não aplicado em todo lugar por hábito. A capacidade reservada desconta formatos estáveis de banco de dados. Réplicas de leitura adicionam o custo completo de instância e de armazenamento, então a separação de relatórios é precificada honestamente em relação à alternativa de uma cópia em warehouse.

A economia do DynamoDB gira em torno do modo de cobrança e do formato de acesso. O preço sob demanda remove o planejamento de capacidade e atende tráfego com picos ou imprevisível, a um custo maior por requisição. O preço provisionado, com escalonamento automático, atende alto volume estável, onde a capacidade reservada, por reservas de capacidade, desconta a linha de base. Classes de armazenamento para itens de acesso infrequente do DynamoDB cortam o custo de armazenamento de tabelas frias. As horas de nó do ElastiCache dominam o custo de cache, então as decisões de dimensionamento de nó e de modo cluster seguem a memória e a vazão medidas. O preço do Redshift, por horas de nó ou por uso de armazenamento gerenciado, recompensa pausar clusters de desenvolvimento e escolher formatos RA3 ou grupos de trabalho serverless por carga. A economia de mecanismos é um cálculo por carga, e a resposta profissional mostra a aritmética dos medidores.

## Como funciona na prática

Aplique regras de ciclo de vida a partir do acesso medido, exclua snapshots e volumes órfãos, e repreço a tabela estável do DynamoDB. O bloco de comandos coloca uma regra de transição e expiração de ciclo de vida no bucket de arquivo.

```bash
aws s3api put-bucket-lifecycle-configuration --bucket example-archive --lifecycle-configuration file://lifecycle.json
```

Passo 1: relate o armazenamento por bucket, prefixo, classe e idade, a partir do inventário e da análise de classe de armazenamento. Identifique os dados quentes que provam que o Standard está correto, e os dados frios pagando preços de acesso frequente há anos.

Passo 2: escreva regras de ciclo de vida por padrão comprovado, com transições que respeitem as durações mínimas, expiração para dados cuja retenção terminou, limpeza de versões não atuais, e regras de abort de multipart. Remida as taxas de recuperação após o primeiro mês.

Passo 3: exclua volumes EBS desanexados e snapshots expirados pelos relatórios, coloque a criação de snapshots sob políticas do Data Lifecycle Manager ou do AWS Backup, com expiração, e dimensione corretamente os volumes gp3 a partir dos IOPS e da vazão medidos.

Passo 4: repreço os bancos de dados: teste o Aurora otimizado para E/S para o cluster pesado em E/S, avalie o modo provisionado do DynamoDB, com escalonamento automático e reservas de capacidade, para a tabela estável, e desative réplicas de relatório fora das janelas de relatório, onde a carga permite.

### Comparação

| Conjunto de dados | Alavanca de custo | Fique atento |
| --- | --- | --- |
| Objetos frios na classe Standard | Transição de ciclo de vida para classes IA ou Glacier | Duração mínima e taxas de recuperação |
| Padrão de acesso imprevisível | S3 Intelligent-Tiering | Taxa de monitoramento por objeto em contagens pequenas de objetos |
| Volumes e snapshots órfãos | Relatórios de inventário e políticas de expiração por ciclo de vida | Excluir snapshots ainda necessários à recuperação |
| Cluster Aurora pesado em E/S | Opção de preço otimizado para E/S | Cruzamento entre a alta do preço do armazenamento e a economia de E/S |
| DynamoDB estável de alto volume | Modo provisionado com escalonamento automático | Picos com throttling sem planejamento de margem |

:::predict Um inventário do S3 mostra que muitos objetos não são lidos há meses, mas a equipe da aplicação não mediu o requisito de tempo de restauração e alguns objetos podem ser recuperados durante auditorias. O que a pessoa responsável pelo armazenamento deve fazer antes de movê-los?
Meça as necessidades de acesso e retenção com os responsáveis pela aplicação e auditoria; depois compare as classes de armazenamento candidatas, incluindo tarifas de recuperação e durações mínimas de armazenamento. Faça um piloto de uma regra de ciclo de vida delimitada e valide o comportamento de recuperação antes de aplicá-la amplamente.
:::

```oca-lab
{
  "id": "sap-l-3.4-branch",
  "type": "branch",
  "title": "Revise a proposta de ciclo de vida",
  "prompt": "Leia as evidências em cada ponto de decisão e escolha a ação correspondente.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O inventário mostra um grupo de objetos lidos com pouca frequência, mas as necessidades de recuperação para auditoria e o tempo de restauração não estão documentados. O que a pessoa responsável pelo armazenamento deve fazer?",
      "choices": [
        {
          "label": "Mova imediatamente o bucket inteiro para uma classe de arquivamento porque os objetos são antigos.",
          "verdict": "avoid",
          "outcome": "A mudança em todo o bucket pode gerar custos de recuperação ou ignorar necessidades de acesso de auditoria ainda não estabelecidas.",
          "explain": "A idade do objeto, sozinha, não mostra a frequência de recuperação, as obrigações de retenção nem os requisitos de tempo de restauração; confirme esses pontos antes de escolher uma classe."
        },
        {
          "label": "Confirme os requisitos de retenção e recuperação, compare todos os custos de armazenamento e recuperação e faça um piloto de regra de ciclo de vida com escopo limitado.",
          "verdict": "best",
          "outcome": "Um piloto limitado testa o custo e o comportamento de recuperação em relação aos requisitos conhecidos antes de uma transição mais ampla.",
          "explain": "Inclua os custos de armazenamento, recuperação, duração mínima e exclusão antecipada; depois valide a regra em um grupo delimitado de objetos.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Vários snapshots não têm responsável listado, mas um plano de recuperação depende de uma cadeia recente de snapshots. Que ação a pessoa responsável deve tomar antes de expirar qualquer snapshot?",
      "choices": [
        {
          "label": "Exclua agora os snapshots sem responsável listado para reduzir o custo de armazenamento.",
          "verdict": "avoid",
          "outcome": "Um snapshot sem responsável ainda pode dar suporte ao plano de recuperação de uma carga de trabalho; excluí-lo imediatamente pode remover um ponto de restauração necessário.",
          "explain": "Associe os snapshots às cargas de trabalho e aos objetivos de recuperação, valide os pontos de restauração necessários e confirme a responsabilidade antes de expirar candidatos órfãos."
        },
        {
          "label": "Associe os snapshots às cargas de trabalho e aos objetivos de recuperação, valide os pontos de restauração necessários e confirme a responsabilidade antes de expirar candidatos órfãos.",
          "verdict": "best",
          "outcome": "A cadeia de snapshots necessária para recuperação permanece protegida, enquanto candidatos realmente órfãos podem ser avaliados para expiração.",
          "explain": "Valide os pontos de restauração e a responsabilidade com base no plano de recuperação antes de aplicar uma política de expiração."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Mover objetos para classes de arquivo em um cronograma presumido, enquanto as taxas de recuperação excedem a economia.
- Esquecer uploads multipart incompletos e versões não atuais que cobram invisivelmente.
- Manter todo snapshot para sempre porque excluir parece arriscado, sem nenhuma política de expiração.
- Pagar taxas sob demanda do DynamoDB para tráfego plano que as reservas de capacidade descontariam.
- Aplicar Multi AZ e réplicas por hábito a cargas de desenvolvimento que não precisam de nenhum dos dois.
:::

:::exam-lens Foco do exame
- Meça padrões de acesso antes de escrever transições de ciclo de vida.
- Inclua taxas de recuperação, durações mínimas e efeitos de exclusão prematura na conta do armazenamento.
- Expire por política volumes, snapshots, versões órfãos e uploads multipart.
- Escolha opções de preço de banco de dados a partir da E/S e dos formatos de tráfego medidos.
- Dimensione corretamente volumes em bloco e nós de cache a partir dos dados de utilização.
:::

## Resumo

- O preço da classe de armazenamento sozinho nunca decide o custo total.
- Regras de ciclo de vida devem respeitar durações mínimas de cobrança.
- Snapshots e volumes órfãos são valor puro sem retorno.
- O Aurora otimizado para E/S troca o preço do armazenamento por zero de taxas de E/S.
- O modo de cobrança do DynamoDB segue a previsibilidade do tráfego.
