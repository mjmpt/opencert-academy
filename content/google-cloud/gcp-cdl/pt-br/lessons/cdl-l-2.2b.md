---
id: cdl-l-2.2b
exam: gcp-cdl
lang: pt-br
title: "Classes de armazenamento do Cloud Storage, Autoclass e migração de bancos de dados para o Google Cloud"
summary: "Como Standard, Nearline, Coldline e Archive trocam preço de armazenamento por custo de acesso, o que o Autoclass faz e as formas de migrar ou modernizar um banco de dados existente."
---

## Cenário

Um escritório de advocacia guarda todos os arquivos de processos por pelo menos sete anos. Arquivos novos são abertos diariamente pelos advogados. Arquivos de processos encerrados são abertos algumas vezes por ano, para recursos. Arquivos com mais de três anos quase nunca são tocados, mas precisam ser mantidos. O escritório também roda seu sistema de faturamento em um servidor MySQL autogerenciado no próprio escritório, e a garantia do servidor termina no próximo trimestre. O gerente de TI tem dois chamados: "Reduzir a conta de armazenamento sem perder nada" e "Tirar o faturamento do servidor antigo com o mínimo possível de indisponibilidade."

## O que você precisa saber

### Classes de armazenamento no Cloud Storage

Todo objeto no Cloud Storage tem uma **classe de armazenamento**. Todas as classes têm a mesma alta durabilidade e o mesmo acesso de baixa latência: você lê um objeto Archive tão rápido quanto um Standard. O que muda é o modelo de preço e a meta de disponibilidade.

- **Standard**: sem duração mínima de armazenamento e sem taxa de recuperação. Melhor para dados "quentes" lidos com frequência, como processos ativos, conteúdo de site ou dados em análise.
- **Nearline**: preço de armazenamento menor, uma taxa de recuperação e **duração mínima de armazenamento de 30 dias**. Para dados lidos cerca de uma vez por mês ou menos, como backups recentes.
- **Coldline**: ainda mais barato, custo de recuperação maior, **duração mínima de 90 dias**. Para dados lidos cerca de uma vez por trimestre, como cópias de recuperação de desastres.
- **Archive**: o menor preço de armazenamento, o maior custo de acesso e **duração mínima de 365 dias**. Para dados mantidos por motivos legais ou de longo prazo e lidos menos de uma vez por ano.

A duração mínima significa que você paga por pelo menos aquele número de dias, mesmo se apagar ou mover o objeto antes.

| Classe | Duração mínima de armazenamento | Acesso típico | Exemplo |
|---|---|---|---|
| Standard | Nenhuma | Frequente | Processos ativos |
| Nearline | 30 dias | Cerca de mensal | Backups do mês passado |
| Coldline | 90 dias | Cerca de trimestral | Processos encerrados |
| Archive | 365 dias | Menos de uma vez por ano | Arquivos mantidos por retenção legal |

### A troca de custos

Classes mais frias custam menos para armazenar e mais para ler. Colocar dados lidos com frequência no Archive custa mais, não menos, por causa das cobranças de recuperação e de operações. A classe certa depende de com que frequência os dados são realmente lidos.

### Regras de ciclo de vida e Autoclass

Você pode definir a classe por objeto ou deixar regras fazerem isso:

- O **Object Lifecycle Management** aplica regras que você escreve, como "mover para Coldline após 365 dias" ou "apagar após sete anos".
- O **Autoclass** deixa o Cloud Storage gerenciar a classe por você. Ele move objetos não acessados para classes mais frias com o tempo e devolve um objeto ao Standard quando ele é lido. Serve a buckets com padrões de acesso desconhecidos ou mistos.

Use regras de ciclo de vida quando conhece o padrão e tem uma política de retenção. Use o Autoclass quando não conhece o padrão e quer que o Google otimize por você.

### Formas de mover um banco de dados

O guia do exame pergunta como uma organização pode **migrar ou modernizar** um banco de dados. Há três caminhos comuns:

1. **Lift and shift para uma VM**: instalar o mesmo motor de banco de dados no Compute Engine. Mais rápido, mas você continua aplicando patches e fazendo backup.
2. **Ir para um serviço gerenciado com o mesmo motor**: por exemplo MySQL para Cloud SQL for MySQL, ou PostgreSQL para AlloyDB ou Cloud SQL for PostgreSQL. O Google cuida da operação; a aplicação quase não muda.
3. **Modernizar para outro banco de dados**: por exemplo de um banco comercial para o AlloyDB compatível com PostgreSQL, ou para o Spanner em busca de escala global. Mais trabalho, mais benefício no longo prazo.

### Database Migration Service

O **Database Migration Service** move bancos de dados para o Google Cloud com o mínimo de indisponibilidade. Ele suporta:

- **Migrações homogêneas**: mesma família de motor, como MySQL para Cloud SQL for MySQL, ou PostgreSQL para AlloyDB for PostgreSQL.
- **Migrações heterogêneas**: motores diferentes, como Oracle para PostgreSQL. Ajuda a converter esquemas e código, com recursos de conversão com Gemini.

Ele funciona copiando os dados existentes e depois replicando as mudanças continuamente, para que a origem continue no ar até um corte rápido.

| Caminho | Esforço | Operação depois | Quando serve |
|---|---|---|---|
| Banco em uma VM | Baixo | Você opera | Versão sem suporte, saída rápida do hardware |
| Mesmo motor, gerenciado | Baixo a médio | O Google opera | MySQL, PostgreSQL, SQL Server padrão |
| Novo motor (modernizar) | Alto | O Google opera | Cortar custos de licença, precisar de nova escala ou recursos |

## Como funciona na prática

O gerente de TI escreve os dois planos em uma única solicitação de mudança.

```text
CR-2208  Case files and billing database
Part A: storage
  Bucket: firm-case-files (region: europe-west2)
  New files: Standard
  Lifecycle rules:
    age 365 days   -> Coldline
    age 1095 days  -> Archive
    age 2555 days  -> delete (7-year retention), legal hold excluded
  Bucket: firm-scans-misc  -> Autoclass on (access pattern unknown)
Part B: billing database
  Source: MySQL 8.0 on office server
  Target: Cloud SQL for MySQL, high availability on
  Tool: Database Migration Service (homogeneous, continuous)
  Steps: full copy -> continuous replication -> test reports
         -> freeze writes 18:00 Friday -> promote -> repoint app
  Expected downtime: minutes during cutover
```

### Por que essas escolhas

Arquivos ativos ficam no Standard porque os advogados os abrem todos os dias. Depois de um ano, a maioria dos processos fica parada, então o Coldline economiza dinheiro e continua legível na hora se chegar um recurso. Depois de três anos, o Archive é o lugar mais barato para cumprir a regra de retenção. Um bucket de digitalizações variadas, sem padrão claro, recebe o Autoclass.

Para o faturamento, o escritório mantém o MySQL, então uma migração homogênea para o Cloud SQL é o caminho de menor risco. O Google assume backups, patches e failover. A string de conexão da aplicação é a principal mudança.

### Conferindo a conta

No mês seguinte, o relatório de armazenamento mostra a maior parte dos bytes em Coldline e Archive. O escritório também deixa de pagar o contrato de suporte do servidor antigo. A opção de modernização (mover o faturamento para outro motor) fica anotada para uma revisão posterior, não é feita agora.

## Armadilhas comuns

- **Achar que o Archive é lento para ler.** No Cloud Storage, todas as classes têm acesso de baixa latência; a diferença é preço e duração mínima.
- **Ignorar durações mínimas de armazenamento.** Mover ou apagar um objeto antes ainda cobra os dias restantes.
- **Colocar dados lidos com frequência em uma classe fria.** As taxas de recuperação podem custar mais do que a economia no armazenamento.
- **Reescrever um banco de dados quando uma migração gerenciada bastaria.** Comece pelo caminho de menor risco que atenda ao objetivo.
- **Planejar uma longa indisponibilidade para migrar.** A replicação contínua mantém a origem no ar até um corte rápido.

## Foco do exame

- Escolher Standard, Nearline, Coldline ou Archive pela frequência de acesso e pela retenção.
- Lembrar as durações mínimas de 30, 90 e 365 dias.
- Explicar quando o Autoclass é melhor do que regras de ciclo de vida escritas à mão.
- Descrever os caminhos para migrar ou modernizar um banco de dados e o que o Database Migration Service faz.

## Resumo

- As classes de armazenamento trocam preço de armazenamento por custo de acesso; a durabilidade é a mesma.
- Nearline, Coldline e Archive têm durações mínimas de 30, 90 e 365 dias.
- Regras de ciclo de vida aplicam políticas conhecidas; o Autoclass gerencia classes automaticamente.
- Bancos de dados podem ir para uma VM, para um serviço gerenciado com o mesmo motor ou para um novo motor.
- O Database Migration Service suporta migrações homogêneas e heterogêneas com o mínimo de indisponibilidade.
