---
id: cdl-l-2.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: pt-br
title: "Classes do Cloud Storage, Autoclass e migração de bancos de dados para o Google Cloud"
summary: "Como Standard, Nearline, Coldline e Archive equilibram o preço de armazenamento e o acesso, o que o Autoclass faz e os caminhos para migrar ou modernizar um banco de dados existente."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Nearline", "Coldline", "Archive", "30-day", "90-day", "365-day"]
  - url: https://cloud.google.com/storage/docs/autoclass
    title: "Autoclass (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Autoclass"]
  - url: https://cloud.google.com/database-migration/docs/overview
    title: "Database Migration Service overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Database Migration Service", "minimal downtime"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/storage/docs/availability-durability
    title: "Data availability and durability (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["asynchronous", "replication"]
  - url: https://cloud.google.com/database-migration/docs/mysql/promote-migration
    title: "Promote a MySQL migration (Database Migration Service documentation)"
    checked: 2026-12-23
    expect: ["Stop all writes", "replication delay"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES
    title: "gcloud storage objects describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a Cloud Storage object", "--raw"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES
    title: "gcloud storage buckets describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["Describe a Cloud Storage bucket", "--raw"]
  - url: https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status
    title: "View a bucket's Autoclass status (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["terminalStorageClass", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket
    title: "Get the lifecycle configuration for a bucket (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["lifecycle_config", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/objects#resource
    title: "Cloud Storage JSON API Objects resource"
    checked: 2026-12-23
    expect: ["storageClass", "timeCreated"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/buckets#resource
    title: "Cloud Storage JSON API Buckets resource"
    checked: 2026-12-23
    expect: ["autoclass.terminalStorageClass", "lifecycle"]
  - url: https://cloud.google.com/storage/docs/object-holds
    title: "Object holds (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["individual objects", "temporary holds"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["SetStorageClass", "object hold"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Custos de armazenamento e garantia MySQL prestes a vencer
Um escritório de advocacia tem uma política interna para reter arquivos de clientes por pelo menos sete anos após o encerramento do processo. Arquivos ativos são abertos diariamente; encerrados, algumas vezes por ano; acima de três anos, quase nunca. Além disso, o faturamento roda em MySQL autogerenciado cuja garantia vence no próximo trimestre. Você precisa reduzir custos de storage e migrar o banco com downtime mínimo.
:::

## Classes de Cloud Storage, Lifecycle e Autoclass

Cada objeto no **Cloud Storage** possui uma **classe de armazenamento**. Todas as quatro classes oferecem **a mesma alta durabilidade e acesso rápido em milissegundos**: ler um objeto no Archive leva milissegundos, não horas. O que muda é a **tarifa mensal de armazenamento**, as **taxas de leitura/recuperação** e a **duração mínima de armazenamento** (apagar ou mover cedo cobra os dias restantes):

| Classe | Duração mínima | Frequência típica | Exemplo |
|---|---|---|---|
| **Standard** | Nenhuma | Acesso frequente ("quente") | Processos ativos e arquivos web |
| **Nearline** | **30 dias** | ~1 vez por mês ou menos | Backups mensais recentes |
| **Coldline** | **90 dias** | ~1 vez por trimestre ou menos | Processos encerrados (1 a 3 anos) |
| **Archive** | **365 dias** | < 1 vez por ano | Retenção legal (3 a 7 anos) |

Classes mais frias cobram **menos por gigabyte armazenado** e **mais por leitura**. Colocar arquivos consultados todo dia no Archive pode **aumentar** a fatura total por causa das taxas de acesso.



- **Object Lifecycle Management**: aplica regras explícitas definidas pelo administrador (por exemplo, mover para Coldline após 365 dias e para Archive após 1.095 dias). Ideal quando regras de retenção e redução de acesso são previsíveis.
- **Autoclass**: monitora o acesso real automaticamente, movendo objetos parados para camadas frias e trazendo arquivos acessados de volta ao Standard conforme as regras de transição do Autoclass. Ideal para buckets mistos e imprevisíveis.

## Verificando a classe do objeto e a política do bucket com Google Cloud CLI

Antes de alterar um bucket, inspecione os metadados do objeto e a configuração do bucket que governa transições futuras. O projeto fictício `oca-law-review-2026` do escritório contém dois buckets simulados. `firm-case-files` usa regras explícitas de ciclo de vida. `firm-scans-misc` tem Autoclass habilitado porque advogados abrem digitalizações antigas de forma imprevisível. Nomes e resultados abaixo são dados didáticos adaptados, não recursos ativos.

Todos os comandos no terminal são somente leitura. Cada comando define o contexto do projeto da CLI com `--project`. A URI `gs://` identifica o bucket ou objeto a inspecionar. `--raw` solicita metadados no formato retornado pela API Cloud Storage. Isso afeta os nomes dos campos: metadados raw usam nomes da API como `storageClass`, `timeCreated` e `terminalStorageClass`. Sem `--raw`, o CLI padroniza nomes como `storage_class`. As respostas exibidas são simulações abreviadas de metadados no formato da API; valores reais dependem do bucket.

Comece por `storageClass` e `timeCreated` do próprio objeto. O exemplo foi criado em junho de 2024 e informa atualmente `COLDLINE`. Isso é coerente com as regras do bucket mostradas depois: após 365 dias, o objeto vai para Coldline; a regra de 1.095 dias o move para Archive. Não deduza a classe do objeto pela classe padrão do bucket. Em um bucket com Autoclass, inspecione as configurações `autoclass` separadamente. `storageClass: STANDARD` é a classe padrão do bucket exigida com Autoclass; não prova que todos os objetos existentes estejam em Standard. Além disso, ler metadados do objeto não provoca uma transição do Autoclass.

```oca-lab
{
  "id": "cdl-l-2-2b-gcloud-storage-evidence",
  "type": "terminal",
  "title": "Inspecione metadados de objetos e buckets do Cloud Storage",
  "prompt": "Leia os metadados do objeto, as configurações do Autoclass e as regras de ciclo de vida dos buckets simulados. Não altere recursos.",
  "promptText": "gcloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Projeto simulado: oca-law-review-2026",
  "welcome": "Simulação do Google Cloud CLI. Todos os comandos são somente leitura. Nomes e resultados são exemplos adaptados, não recursos ativos.",
  "helpText": "Use Hint para ver o comando exato da etapa atual. Os comandos apenas inspecionam metadados simulados.",
  "trademark": "Google Cloud e Cloud Storage são marcas comerciais de Google LLC. OpenCert Academy é independente.",
  "commands": {
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nbucket: firm-case-files\nname: closed/2024/appeal-0042/brief.pdf\nsize: '1048576'\ntimeCreated: '2024-06-15T09:30:00+00:00'\nstorageClass: COLDLINE",
    "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-scans-misc\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nautoclass:\n  enabled: true\n  terminalStorageClass: ARCHIVE\n  toggleTime: '2026-12-01T10:00:00+00:00'",
    "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-case-files\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nlifecycle:\n  rule:\n  - action:\n      type: SetStorageClass\n      storageClass: COLDLINE\n    condition:\n      age: 365\n  - action:\n      type: SetStorageClass\n      storageClass: ARCHIVE\n    condition:\n      age: 1095",
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/missing.pdf --project=oca-law-review-2026 --raw": "# SIMULATED NEGATIVE PATH\nERROR: object not found (simulated HTTP 404; exact CLI diagnostics vary by SDK version).",
    "gcloud storage objects describe --help": "# SIMULATED HELP EXCERPT, based on the official command reference\ngcloud storage objects describe URL [--raw] [GCLOUD_WIDE_FLAG ...]\nDescribe a Cloud Storage object.\n--raw: Shows metadata in the format returned by the API instead of standardizing it."
  },
  "tasks": [
    {
      "id": "inspect-object-class",
      "prompt": "Etapa 1: inspecione o arquivo do processo de 2024 encerrado. Registre storageClass e timeCreated. Não deduza a classe pela classe padrão do bucket.",
      "hint": "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+objects\\s+describe\\s+gs://firm-case-files/closed/2024/appeal-0042/brief\\.pdf\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "O objeto informa storageClass COLDLINE e um valor timeCreated de junho de 2024. Os metadados do próprio objeto são a evidência da classe atual.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files",
          "why": "Os metadados do bucket mostram o padrão e as regras de ciclo de vida, não a classe atual deste objeto. Consulte a URI do objeto com objects describe."
        },
        {
          "match": "missing\\.pdf",
          "why": "Este caminho adaptado não existe e retorna o 404 simulado. Confira o nome do bucket e do objeto e tente a URI brief.pdf listada."
        }
      ]
    },
    {
      "id": "inspect-autoclass",
      "prompt": "Etapa 2: inspecione firm-scans-misc. Confirme se Autoclass está habilitado e identifique terminalStorageClass. Explique o que storageClass STANDARD do bucket indica e o que não indica.",
      "hint": "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-scans-misc\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Autoclass está habilitado e ARCHIVE é a classe terminal. STANDARD é a classe padrão do bucket; ela não identifica a classe atual de todos os objetos.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+objects\\s+describe",
          "why": "Os metadados do objeto respondem sobre um objeto. Esta etapa pede a configuração Autoclass do bucket."
        }
      ]
    },
    {
      "id": "inspect-lifecycle",
      "prompt": "Etapa 3: inspecione firm-case-files. Compare as regras SetStorageClass nas idades 365 e 1095 com a classe COLDLINE atual do objeto. Diga qual transição posterior está configurada e lembre que as ações de ciclo de vida são assíncronas.",
      "hint": "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "As regras configuradas movem objetos elegíveis para COLDLINE aos 365 dias e ARCHIVE aos 1095. Esta mudança apenas configura transições de classe de armazenamento. O objeto de 2024 aparece como COLDLINE; os metadados do bucket não garantem uma transição imediata no limite exato de idade."
    }
  ]
}
```

Os padrões de comando modelam três perguntas distintas: qual classe este objeto informa agora, como Autoclass gerencia outro bucket e quais ações de ciclo de vida estão configuradas para o arquivo jurídico? O Google documenta o comando [`gcloud storage objects describe`](https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES), incluindo `--raw`, e o comando [`gcloud storage buckets describe`](https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES). Os guias do Cloud Storage mostram o [comando de status do Autoclass](https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status) e como [obter a configuração de ciclo de vida do bucket](https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket). O guia de ciclo de vida usa `lifecycle_config` para o campo padronizado pelo CLI; na representação raw da API, o campo do bucket se chama `lifecycle`. Os caminhos de ajuda e de objeto ausente foram incluídos para diferenciar sintaxe documentada de um caminho incorreto. Todos os nomes e valores de saída são simulados.

## Localização de buckets, rotas de migração e Database Migration Service

Combine classe de storage com localização: **regional** (menor custo junto ao cómputo local), **dual-region** (replicação assíncrona entre duas regiões para recuperação) e **multi-region** (distribuição ampla como UE ou EUA).

As três rotas para migrar bancos são **lift and shift para VM** (**Compute Engine**), **serviço gerenciado com o mesmo motor** (**Cloud SQL / AlloyDB**) e **modernização para novo motor** (**AlloyDB / Spanner**). O **Database Migration Service (DMS)** reduz downtime com cópia inicial seguida de replicação contínua (CDC), cobrindo migrações **homogêneas** (MySQL para Cloud SQL for MySQL) e **heterogêneas** (Oracle para PostgreSQL com assistência Gemini).

Planeje o corte em cinco passos: conectividade privada e IAM mínimo, acompanhamento do atraso CDC até quase zero, testes da aplicação em clone de ensaio, breve congelamento de escritas para promoção e manutenção temporária da origem em somente leitura para rollback seguro.

## Entendendo a economia real entre classes de armazenamento

Muitas empresas erram ao olhar apenas para o preço por gigabyte armazenado. No **Cloud Storage**, a fatura mensal soma três componentes principais: armazenamento parado, **operações/leituras de recuperação** e duração mínima. Todas as quatro classes oferecem a mesma durabilidade elevada e entrega em milissegundos, mas com perfis econômicos opostos:

- **Standard**: tarifa mensal maior por GB, porém **sem taxa de recuperação** e **sem duração mínima**. Perfeita para arquivos quentes, páginas web, imagens de catálogo e dados lidos várias vezes por semana.
- **Nearline (30 dias)**: bom equilíbrio para backups mensais ou arquivos consultados cerca de uma vez por mês. Remover ou sobrescrever um objeto antes de 30 dias gera cobrança proporcional pelo tempo restante.
- **Coldline (90 dias)**: voltada para dados acessados trimestralmente, como processos encerrados ou logs de auditoria recentes.
- **Archive (365 dias)**: menor custo mensal de armazenamento do portfólio, mas com maior taxa de recuperação e permanência mínima de um ano. Ideal para retenção legal de longo prazo (3 a 7 anos) raramente aberta.

Quando um bucket mistura arquivos quentes e frios de maneira imprevisível (como digitalizações antigas acessadas ocasionalmente por equipes jurídicas), ativar o **Autoclass** remove o trabalho manual de criar e ajustar regras. O serviço acompanha a frequência real de leitura e promove ou rebaixa automaticamente cada objeto para a classe mais econômica.

## Escolhendo a localização correta para buckets de dados

Além da classe, defina a localização considerando latência, resiliência e residência de dados:

- **Regional**: armazena em uma única região geográfica (com replicação entre zonas). Oferece menor custo e desempenho ideal quando o compute (VMs, GKE ou Cloud Run) roda na mesma região.
- **Dual-region**: replica de forma assíncrona entre duas regiões específicas. Verifique se as regiões e a janela de replicação atendem aos requisitos de residência dos dados e recuperação.
- **Multi-region**: distribui cópias em uma grande área geográfica (como UE ou EUA) para atender usuários espalhados com alta disponibilidade.

## Detalhes práticos da migração de bancos com DMS

Ao tirar o MySQL autogerenciado do escritório antes do vencimento da garantia, compare as três rotas clássicas:

1. **Lift and shift para VM (Compute Engine)**: rápido em emergências extremas, porém mantém patches de sistema operacional, backups manuais e gestão de réplicas sob responsabilidade da sua equipe.
2. **Serviço gerenciado com o mesmo motor (migração homogênea)**: usar o **Database Migration Service (DMS)** para replicar continuamente do MySQL local para o **Cloud SQL for MySQL** transfere a manutenção da infraestrutura para o Google e ajuda a reduzir a indisponibilidade. No corte, pare as gravações na origem, espere o atraso de replicação chegar a zero e promova o destino antes de conectar o aplicativo.
3. **Modernização para novo motor (migração heterogênea)**: trocar um banco proprietário caro (como Oracle ou SQL Server) por **PostgreSQL** no **AlloyDB** ou **Cloud SQL** reduz licenciamento e prepara a base para recursos modernos de análise e IA.

Durante o corte final, mantenha a base de origem congelada em modo somente leitura por alguns dias como plano seguro de rollback, valide somatórios financeiros críticos e documente o novo fluxo de backup automático e failover regional. Combine isso com alertas de custo no **Cloud Billing** para acompanhar o gasto real de armazenamento e banco nas primeiras faturas após a virada.

```text
CR-2208: Case-file storage optimization and billing DB migration

Part A: Cloud Storage optimization
  Bucket: firm-case-files (regional: europe-west2)
    Initial upload class: Standard
    Lifecycle rule 1: age 365 days   -> Coldline
    Lifecycle rule 2: age 1,095 days -> Archive
    Deletion: outside this change, pending verification of closure dates and holds
  Bucket: firm-scans-misc -> Autoclass enabled (unpredictable read patterns)

Part B: Billing database migration
  Source: Self-managed MySQL 8.0 on expiring office server
  Target: Cloud SQL for MySQL (regional High Availability enabled)
  Tool:   Database Migration Service (homogeneous continuous replication)
  Cutover: full copy -> continuous CDC sync -> verify reports ->
           brief write freeze Friday 18:00 -> promote replica -> update app DNS
  Indisponibilidade estimada: medir no ensaio da migração
```

## Guardrails de governança para retenção e retenções legais

Mantenha a exclusão fora desta mudança. O escritório conta a retenção a partir do encerramento do processo, enquanto a condição `age` do ciclo de vida conta desde a criação do objeto. Verifique a data de encerramento registrada antes de propor qualquer regra de exclusão. Um [object hold temporário](https://cloud.google.com/storage/docs/object-holds) se aplica a um objeto individual e bloqueia sua exclusão ou substituição enquanto estiver ativo. Revise as políticas de retenção aplicáveis separadamente. Confira metadados de objetos amostrados para confirmar transições de classe de armazenamento e use o Cloud Billing para procurar cobranças inesperadas.

:::predict Um desenvolvedor coloca logs lidos toda manhã no Archive para economizar. O que acontece com a fatura?
A fatura **tende a subir**, pois o **Archive** tem taxas de recuperação e duração mínima de 365 dias. Mantenha logs consultados toda manhã em **Standard** enquanto forem lidos com frequência.
:::

:::warning Archive é rápido para leitura, não é fita offline
O **Archive** entrega em **milissegundos**; a diferença está apenas no preço de leitura e na duração mínima de 365 dias.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-2.2b
Memorize **Standard (nenhuma)**, **Nearline (30)**, **Coldline (90)** e **Archive (365)** dias, diferencie **Lifecycle** de **Autoclass** e conheça **Database Migration Service** (homogêneo vs. heterogêneo).
:::
