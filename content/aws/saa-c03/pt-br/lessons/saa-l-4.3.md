---
id: saa-l-4.3
exam: saa-c03
lang: pt-br
title: "Bancos de dados com custo otimizado: modos de capacidade, opções sem servidor, capacidade reservada e o motor certo"
summary: "Como reduzir os custos de bancos de dados na AWS escolhendo o motor certo, o modo de capacidade do DynamoDB, o Aurora Serverless v2, instâncias reservadas, réplicas de leitura e cache, e dimensionando corretamente o armazenamento e os backups."
---

## Cenário

Uma startup de software como serviço (SaaS) roda três bancos de dados. Uma instância grande do RDS para PostgreSQL atende a aplicação principal; a CPU fica em média em 20%, mas tem picos nos relatórios de fim de mês. Uma tabela do DynamoDB para dados de sessão está provisionada para o pico de tráfego o tempo todo, embora o tráfego seja alto apenas durante o horário comercial europeu. E um cluster Aurora de desenvolvimento roda 24 horas por dia, embora os desenvolvedores o usem algumas horas por dia. Os fundadores querem reduzir a conta de bancos de dados sem deixar o produto mais lento.

## O que você precisa saber

### Escolha primeiro o motor certo

A otimização mais barata é usar o banco de dados certo para a carga:

| Necessidade | Boa escolha | Por quê |
|---|---|---|
| Relacional, transações, junções | Amazon RDS ou Aurora | Motores SQL gerenciados |
| Chave-valor ou documentos em qualquer escala | Amazon DynamoDB | Sem servidor, paga por requisição ou capacidade |
| Análises sobre grandes conjuntos de dados | Amazon Redshift, ou Athena sobre o S3 | Colunar ou consulta no próprio local |
| Cache de leituras quentes | Amazon ElastiCache | Em memória, reduz a carga do banco |
| Séries temporais, grafos, livro-razão | Serviços específicos para a finalidade | Evite forçá-los em um único motor |

Rodar análises no banco de produção (OLTP) costuma forçar uma instância superdimensionada. Mover os relatórios para uma réplica de leitura ou para serviços de análise pode reduzir o primário.

### Modos de capacidade do DynamoDB

- **Sob demanda** (On-demand): paga por cada requisição de leitura e escrita; sem planejamento de capacidade. Bom para cargas desconhecidas, irregulares ou novas.
- **Provisionado** (Provisioned): define unidades de capacidade de leitura e escrita; use o **auto scaling** para acompanhar uma utilização alvo. Mais barato para tráfego previsível e constante. A **capacidade reservada** oferece um desconto adicional para o throughput provisionado comprometido.
- Classes de tabela: **Standard** e **Standard-Infrequent Access** (custo de armazenamento menor para tabelas que são mais armazenadas do que lidas).
- O **TTL** apaga itens expirados automaticamente, sem custo de escrita, o que se encaixa bem em sessões.

### Opções relacionais

- **Dimensione corretamente** as instâncias com o CloudWatch e o Performance Insights.
- **Instâncias reservadas** para RDS e Aurora dão descontos por 1 ou 3 anos de uso constante.
- O **Aurora Serverless v2** ajusta a capacidade em unidades finas de capacidade do Aurora (ACUs), entre um mínimo e um máximo, então você paga pelo que usa. É útil para cargas variáveis e de desenvolvimento.
- **Réplicas de leitura** tiram o tráfego de leitura do primário, que pode então ser menor; réplicas custam dinheiro, então adicione-as somente para uma carga de leitura real.
- **Armazenamento**: gp3 para o RDS quando for adequado; exclua snapshots manuais que não são mais necessários; defina a retenção de backups automatizados conforme a política exigir.
- **Pare** as instâncias RDS que não são de produção quando não estiverem em uso (elas são reiniciadas automaticamente depois de um período, então agende as paradas).

### Cache

O **ElastiCache** (Redis OSS, Valkey ou Memcached) armazena leituras frequentes na memória. Um cache pode reduzir o tamanho da instância do banco e o número de réplicas de leitura, e melhora a latência. O **DynamoDB Accelerator (DAX)** armazena em cache as leituras do DynamoDB. Cache acrescenta custo e complexidade, então use-o quando os padrões de leitura se repetirem.

## Como funciona na prática

Plano da startup:

```text
RDS PostgreSQL principal (db.r6g.4xlarge, 20% de CPU):
  - Performance Insights: relatórios de fim de mês causam os picos
  - Adicionar uma réplica de leitura para relatórios; apontar a ferramenta de BI para ela
  - Dimensionar o primário para db.r6g.2xlarge após testes; comprar uma RI de 1 ano para o primário
Tabela de sessões no DynamoDB (provisionada para o pico 24/7):
  - Mudar para provisionado com auto scaling (alvo de 70%) ou para sob demanda se o tráfego for irregular
  - Ativar o TTL em expires_at para que as sessões antigas sejam apagadas sem custo
Cluster Aurora de desenvolvimento:
  - Converter para Aurora Serverless v2 com mínimo de 0,5 ACU e máximo de 8 ACU
  - Escalonamento programado ou parada fora do horário de trabalho, onde houver suporte
Leituras quentes do catálogo de produtos:
  - ElastiCache na frente do RDS para a API do catálogo; taxa de acerto de cache de 85% medida
```

Ativando o TTL do DynamoDB pela CLI:

```text
aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification "Enabled=true, AttributeName=expires_at"
```

### Medindo antes e depois

Registre as métricas de linha de base (CPU, IOPS de leitura e escrita, capacidade consumida, taxa de acerto do cache) e o custo mensal de cada banco antes das mudanças. Após cada etapa, compare os dois. Uma mudança de banco que economiza dinheiro, mas aumenta a latência para os clientes não é uma vitória, então acompanhe os tempos de resposta da aplicação junto com a conta.

### Transferência de dados e backups

Os custos de bancos de dados incluem mais do que as instâncias. A replicação entre AZs, as réplicas entre Regiões, as cópias de snapshots para outras Regiões e a transferência de dados para os clientes geram cobranças adicionais. Mantenha as réplicas de leitura na mesma Região, a menos que haja necessidade de recuperação de desastres ou de latência, e defina a retenção de backups com base nos objetivos de recuperação, e não em "o máximo possível".

### Armazenamento, E/S e licenciamento

O custo do banco também vem do armazenamento e da E/S. O **Aurora** oferece duas configurações de armazenamento: o Aurora Standard, que cobra pelas requisições de E/S, e o **Aurora I/O-Optimized**, que elimina as cobranças por requisição de E/S em troca de um preço maior por instância e por armazenamento; cargas com muita E/S costumam economizar com o I/O-Optimized. No RDS, escolha o tipo de armazenamento pelo IOPS medido, e evite provisionar IOPS que você não usa. Motores comerciais acrescentam custos de licença: o preço **license-included** já inclui as licenças, enquanto o **bring your own license** usa licenças que você já tem. Mover cargas adequadas de motores comerciais para motores de código aberto, como PostgreSQL ou MySQL, ou para o Aurora, pode eliminar os custos de licença por completo, embora o esforço de migração precise ser considerado.

### Arquivando dados antigos

Linhas antigas que quase nunca são consultadas podem sair do banco de produção e ir para um armazenamento mais barato, como exportações para o S3 consultadas com o Athena. Isso mantém o primário menor, o que reduz os custos de instância, de armazenamento e de backup, e muitas vezes melhora o desempenho dos dados atuais.

### Responsável e revisão

Atribua um responsável a cada banco de dados e revise o custo e a utilização dele a cada trimestre com essa pessoa. Verifique a cobertura de instâncias reservadas, réplicas de leitura sem uso, a retenção de backups, os snapshots manuais e o crescimento do armazenamento. Grande parte do desperdício vem de recursos criados para um projeto curto que ninguém lembrou de remover, então marque os bancos com um projeto e uma data de expiração sempre que possível.

Registre as decisões de cada revisão no relatório de custos do responsável.

## Armadilhas comuns

- **Provisionar o DynamoDB para o pico 24/7**, em vez de usar auto scaling ou sob demanda.
- **Rodar relatórios no primário**, forçando uma instância superdimensionada.
- **Comprar RIs antes de dimensionar corretamente.**
- **Adicionar réplicas de leitura quase sem uso.**
- **Manter bancos de desenvolvimento ligados o tempo todo.**
- **Ignorar o TTL** para dados que expiram naturalmente.

## Foco do exame

- Escolha o motor de banco e o modo de capacidade que minimizam o custo de uma carga.
- Compare o DynamoDB sob demanda, o provisionado com auto scaling e a capacidade reservada.
- Use o Aurora Serverless v2, as RIs do RDS, réplicas de leitura e o dimensionamento correto.
- Aplique cache com ElastiCache ou DAX quando ele reduzir o custo do banco.

## Resumo

- Escolha o motor certo antes de otimizar as instâncias.
- O DynamoDB sob demanda atende tráfego irregular; o provisionado com auto scaling atende tráfego constante.
- O Aurora Serverless v2 atende cargas variáveis e de desenvolvimento.
- Réplicas de leitura e caches permitem que o primário seja menor.
- Use TTL, retenção de backups e agendamento para eliminar desperdícios.
