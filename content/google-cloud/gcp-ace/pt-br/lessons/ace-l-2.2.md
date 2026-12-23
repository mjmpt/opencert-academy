---
id: ace-l-2.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: pt-br
title: "Buckets do Cloud Storage, classes e controle de acesso"
summary: "Crie buckets com a localização e a classe de armazenamento certas e escolha entre acesso uniforme no nível do bucket, IAM e URLs assinadas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Google Cloud)"
    checked: 2026-11-23
    expect: ["standard", "nearline", "coldline", "archive"]
  - url: https://cloud.google.com/storage/docs/creating-buckets
    title: "Create buckets (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage buckets create"]
  - url: https://cloud.google.com/storage/docs/uniform-bucket-level-access
    title: "Uniform bucket-level access (Google Cloud)"
    checked: 2026-11-23
    expect: ["uniform bucket-level access"]
  - url: https://cloud.google.com/storage/docs/discover-object-storage-gcloud
    title: "Discover object storage with the gcloud CLI (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Uma empresa de mídia guarda fotos de produtos que são lidas o dia inteiro, faturas mensais que quase não são lidas e registros jurídicos que precisam ser mantidos por anos. Uma agência também precisa enviar alguns arquivos durante uma semana sem ter uma conta Google. Você escolhe as localizações e as classes de armazenamento, define o acesso e dá à agência uma forma segura de enviar os arquivos.
:::

## Classes, locais e controle de acesso

### Buckets e objetos

O **Cloud Storage** guarda **objetos** (arquivos com metadados) em **buckets**. Os nomes dos buckets são globalmente únicos e não podem ser alterados. Não existem pastas reais: um caminho como `2026/11/invoice.pdf` é apenas parte do nome do objeto, embora o console e as ferramentas o exibam como pastas. Os objetos são imutáveis. Para alterar um, você grava um novo objeto, e é por isso que o versionamento (lição 3.2) é uma rede de segurança útil.

Um bucket tem um **tipo de localização**:

| Tipo de localização | Exemplo | Uso |
|---|---|---|
| Região | `europe-west4` | Dados próximos da computação, menor custo, necessidades de residência de dados |
| Dupla região | `eur4` (Holanda e Finlândia) | Maior disponibilidade entre duas regiões, com escolha de regiões ou pares predefinidos |
| Multirregião | `EU`, `US` | Conteúdo servido em um continente, máxima disponibilidade |

A localização é permanente depois que o bucket é criado. Para mover os dados, você copia para um novo bucket.

### Classes de armazenamento

Todas as classes têm a mesma API e a mesma latência de acesso, na casa de milissegundos. Elas diferem no preço por GB, na duração mínima de armazenamento e nas cobranças de recuperação:

| Classe | Acesso previsto | Duração mínima de armazenamento |
|---|---|---|
| Standard | Dados frequentes, quentes | Nenhuma |
| Nearline | Cerca de uma vez por mês | 30 dias |
| Coldline | Cerca de uma vez por trimestre | 90 dias |
| Archive | Menos de uma vez por ano | 365 dias |

As classes mais frias custam menos para armazenar e mais para ler, e excluir um objeto antes do prazo ainda cobra o restante da duração mínima. Um bucket tem uma **classe padrão**, e objetos individuais podem ter outra. O **Autoclass** move os objetos entre classes automaticamente, com base em como eles são acessados, o que serve para dados com padrões de acesso imprevisíveis. As **regras de ciclo de vida** (lição 3.2) mudam a classe ou excluem os objetos pela idade.

### Controle de acesso

Existem dois sistemas. O **IAM** concede papéis no nível do projeto, do bucket ou da pasta gerenciada. As **ACLs** são o sistema antigo, por objeto. O **acesso uniforme no nível do bucket** desativa as ACLs, para que o IAM seja o único sistema, o que é a configuração recomendada e mais simples de auditar. Ela pode ser imposta por uma política da organização.

Papéis comuns: `roles/storage.objectViewer` (ler objetos), `roles/storage.objectCreator` (apenas criar), `roles/storage.objectUser` (ler, gravar e listar objetos) e `roles/storage.admin`. Tornar os dados públicos significa conceder um papel de leitura a `allUsers`, e a **prevenção de acesso público** bloqueia isso.

Para acesso temporário sem uma conta Google, use uma **URL assinada**, que concede acesso com prazo a um objeto, usando as permissões da identidade que assinou. Um **documento de política assinado** oferece suporte a envios por formulário no navegador.

### Criptografia

Os dados são criptografados em repouso por padrão com chaves gerenciadas pelo Google. Você pode usar **chaves de criptografia gerenciadas pelo cliente (CMEK)** do Cloud KMS quando a política exigir controle sobre a chave.

## Criar e proteger um bucket do Cloud Storage

Crie três buckets para os três tipos de dados, com acesso uniforme e prevenção de acesso público:

```bash
gcloud storage buckets create gs://retail-photos-prod --location=EU \
  --default-storage-class=STANDARD --uniform-bucket-level-access --public-access-prevention

gcloud storage buckets create gs://retail-invoices-prod --location=europe-west4 \
  --default-storage-class=NEARLINE --uniform-bucket-level-access

gcloud storage buckets create gs://retail-legal-prod --location=europe-west4 \
  --default-storage-class=ARCHIVE --uniform-bucket-level-access
```

Copie e inspecione arquivos com `gcloud storage`, que substitui a ferramenta antiga `gsutil` na maioria dos trabalhos:

```bash
gcloud storage cp ./photos/*.jpg gs://retail-photos-prod/catalog/
gcloud storage ls --long gs://retail-photos-prod/catalog/
gcloud storage rsync ./photos gs://retail-photos-prod/catalog --recursive
gcloud storage objects describe gs://retail-photos-prod/catalog/shoe-001.jpg
```

Dê à aplicação web acesso de leitura e à equipe de conteúdo acesso de gravação, usando grupos e contas de serviço:

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="serviceAccount:web-frontend-sa@ecom-web-prod-4821.iam.gserviceaccount.com" \
  --role="roles/storage.objectViewer"
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="group:content-team@retail.example" --role="roles/storage.objectUser"
```

Para a agência, emita uma URL assinada que permita um envio por 7 dias. A assinatura exige uma identidade de conta de serviço, seja com um arquivo de chave, seja por personificação:

```bash
gcloud storage sign-url gs://retail-photos-prod/agency/banner.png \
  --http-verb=PUT --duration=7d \
  --impersonate-service-account=signer-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

Uma URL assinada não pode durar mais que as permissões de quem a assinou, e a duração máxima é de sete dias quando você assina com uma conta de serviço. Qualquer pessoa que tenha a URL pode usá-la, então envie-a por um canal privado.

No Terraform, um bucket é um recurso `google_storage_bucket`:

```hcl
resource "google_storage_bucket" "photos" {
  name                        = "retail-photos-prod"
  location                    = "EU"
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
}
```

### Escolhendo a classe

Para os três tipos de dados: as fotos de produtos ficam em Standard (lidas o tempo todo), as faturas em Nearline ou Coldline, conforme a frequência com que as finanças as reabrem, e os registros jurídicos em Archive, com uma política de retenção (lição 3.2). Se você não conhece o padrão, o Autoclass deixa o Google decidir e evita cobranças de exclusão antecipada nas classes que você escolheu errado.

### Outras formas de mover dados

| Ferramenta | Uso |
|---|---|
| `gcloud storage cp` e `rsync` | Cópias automatizadas a partir de servidores e estações de trabalho |
| Storage Transfer Service | Transferências grandes e agendadas de outras nuvens ou de ambientes locais |
| Transfer Appliance | Transferência offline de conjuntos de dados muito grandes |
| Upload pelo console | Arquivos manuais ocasionais |

### Percorrendo uma revisão de design de bucket

Uma revisão de design para a empresa de mídia faria cinco perguntas, nesta ordem. Onde vivem os usuários e a computação, para que a localização fique perto deles ou dentro da regra de residência? Com que frequência cada conjunto de dados é lido, para que a classe combine com o padrão de acesso? Quem precisa de qual acesso, para que os papéis sejam concedidos a grupos e contas de serviço, e não a pessoas? O que precisa sobreviver a erros, para que o versionamento, a exclusão suave ou uma política de retenção sejam ativados (lição 3.2)? Como os dados vão chegar, para que a ferramenta de transferência certa seja escolhida? Responder a essas perguntas por escrito antes de criar qualquer coisa evita as duas mudanças que são impossíveis depois: o nome e a localização.

Considere o envio da agência. Uma URL assinada para um único objeto serve para um arquivo. Se a agência tem cinquenta arquivos e nenhuma conta Google, um padrão melhor é um pequeno serviço do Cloud Run que verifica quem são eles e emite uma URL assinada por arquivo, ou um bucket dedicado com uma chave de conta de serviço de curta duração emitida por personificação. O exame tende a premiar a resposta mais simples que evita criar contas ou tornar o bucket público.

Também cabe aqui pensar no custo. O armazenamento é cobrado por GB-mês, as operações como leituras e gravações são cobradas por mil, e os dados que saem do Google Cloud para a internet ou para outro continente têm uma cobrança de rede. Um bucket em `EU` que atende um público dos Estados Unidos por meio de uma CDN vai gerar mais custo de saída do que o armazenamento economiza, então o Cloud CDN ou uma localização mais próxima pode ser o melhor desenho. Ler dados de uma computação na mesma região não gera cobrança de saída, mais um motivo para manter buckets e cargas de trabalho juntos.

## Pontos de atenção operacionais

- **Escolher a localização por palpite.** Ela não pode ser alterada. Decida primeiro sobre residência e latência.
- **Colocar dados lidos com frequência no Archive.** As cobranças de recuperação e as durações mínimas o tornam caro.
- **Misturar ACLs e IAM.** Ative o acesso uniforme no nível do bucket e use apenas o IAM.
- **Tornar um bucket público para compartilhar um arquivo.** Use uma URL assinada ou um caminho autenticado.
- **Tratar prefixos como pastas.** Renomear uma "pasta" copia todos os objetos dentro dela.
- **Esquecer que os nomes dos buckets são globais.** Um nome pode já estar em uso, e um nome excluído pode não poder ser reutilizado por você de imediato.

:::exam-lens O que o exame testa
- Associe um padrão de acesso aos dados a uma classe de armazenamento e a um tipo de localização.
- Reconheça que o acesso uniforme no nível do bucket remove as ACLs e que os papéis do IAM passam a decidir.
- Conceda acesso temporário com uma URL assinada.
- Use os comandos `gcloud storage` para criar, copiar, listar e alterar o IAM.
- Saiba que a localização e o nome do bucket são imutáveis.
:::
