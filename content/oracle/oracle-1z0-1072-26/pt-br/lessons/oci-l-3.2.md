---
id: oci-l-3.2
exam: oracle-1z0-1072-26
lang: pt-br
title: "Arquitetura do OCI Object Storage: namespaces, buckets, tiers de armazenamento, auto-tiering e uploads multiparte"
summary: "Organize namespaces e buckets do OCI Object Storage, escolha entre os tiers Standard, Infrequent Access ou Archive, configure auto-tiering e envie arquivos grandes com uploads multiparte."
---

:::brief Chamado de arquitetura de armazenamento: uploads de pipeline de mídia e arquivo frio de conformidade
Uma equipe de radiodifusão envia matrizes de vídeo de 200 GB para US East (Ashburn) toda semana. Matrizes ativas são baixadas com frequência por 20 dias, acessadas esporadicamente pelos quatro meses seguintes e depois mantidas por sete anos para atender a regras de auditoria. Uploads em fluxo único sofreram timeout em arquivos de 80 GB, e manter tudo no tier Standard está inflando as faturas mensais de armazenamento. Você precisa de uma arquitetura de bucket que lide com uploads grandes de forma confiável e alinhe cada fase do ciclo de vida da mídia com o tier correto do OCI Object Storage.
:::

## Namespaces, compartimentos e buckets regionais

O OCI Object Storage é uma plataforma de armazenamento em escala de internet e alta durabilidade para dados não estruturados de qualquer tipo de conteúdo, incluindo logs, backups, exportações de banco de dados, arquivos de mídia e tabelas de data lake. Ao contrário do Block Volume (que tem escopo de um único availability domain), o Object Storage é um **serviço regional** que replica dados automaticamente entre vários availability domains (ou vários fault domains em regiões de AD único) com forte consistência read-after-write.

Cada tenancy da OCI recebe um único e imutável **namespace do Object Storage** na criação. O namespace abrange todas as regiões da tenancy e atua como o contêiner de nível superior para todos os buckets. Dentro de uma região, você cria **buckets** dentro de um compartimento específico.

Regras estruturais fundamentais para namespaces e buckets:

- **Unicidade global do bucket dentro de um namespace**: Um nome de bucket precisa ser único dentro do namespace da sua tenancy e da região, embora o namespace de outra tenancy possa usar o mesmo nome de bucket.
- **Posicionamento em compartimento**: Um bucket pertence a um compartimento para limites de políticas do IAM, e você pode mover um bucket entre compartimentos após a criação sem mover seus objetos.
- **Hierarquia plana de objetos**: Objetos residem diretamente dentro de buckets identificados por um nome de chave. Barras nos nomes de objetos (como `2026/12/master.mov`) criam prefixos lógicos para navegação na console e filtragem na CLI, não diretórios verdadeiros de sistema de arquivos.
- **Limites de tamanho de objeto**: Uma única chamada padrão da API `PutObject` envia objetos de até **50 GiB**. Usando **uploads multiparte**, um único objeto pode escalar até **10 TiB**.

Para verificar o namespace do Object Storage da sua tenancy e criar um bucket em um tier específico via OCI CLI:

```bash
oci os ns get

oci os bucket create \
  --compartment-id ocid1.compartment.oc1..examplemedia \
  --name media-masters-iad \
  --storage-tier Standard \
  --public-access-type NoPublicAccess
```

:::predict Preveja antes de conferir: um engenheiro tenta criar um bucket chamado `backups` em US West (Phoenix) depois que outro departamento criou um bucket chamado `backups` em US East (Ashburn) dentro da mesma tenancy. A criação tem sucesso?
Sim. Dentro de um mesmo namespace de tenancy, os nomes de buckets precisam ser únicos por região. Uma região diferente na mesma tenancy pode reutilizar o nome `backups`, embora manter nomes descritivos globalmente evite confusão em scripts.
:::

## Tiers de armazenamento: Standard, Infrequent Access e Archive

Cada bucket possui um tier de armazenamento padrão atribuído na criação (`Standard` ou `Archive`), enquanto objetos individuais dentro de um bucket Standard podem residir em `Standard` ou `InfrequentAccess` (ou fazer transição para `Archive` por meio de regras de ciclo de vida). Você não pode alterar o tier padrão de um bucket de Standard para Archive ou vice-versa após a criação, embora objetos individuais possam transitar entre tiers.

| Tier de armazenamento | Padrão de acesso | Disponibilidade e atraso de recuperação | Retenção mínima | Cobranças de recuperação |
|---|---|---|---|---|
| Standard | Dados quentes acessados com frequência | Acesso imediato | Nenhuma | Nenhuma |
| Infrequent Access | Dados mais frios acessados raramente, mas necessários de imediato | Acesso imediato | 31 dias | Tarifa de recuperação de dados por GiB |
| Archive | Retenção fria de longo prazo e arquivos de conformidade | Offline; exige `restore` (até 1 hora) antes da leitura | 90 dias | Nenhuma para restauração (cobranças de armazenamento continuam) |

Entender as regras operacionais de **Infrequent Access** e **Archive** evita surpresas de faturamento e falhas de leitura em aplicações:

- **Infrequent Access**: Os dados permanecem online para requisições GET imediatas sem etapa de restauração, sendo útil para relatórios mensais ou backups recentes que não podem esperar uma hora pela recuperação. Contudo, a OCI impõe um **período mínimo de retenção de 31 dias** e cobra uma **tarifa de recuperação de dados** por GiB lido. Excluir ou sobrescrever um objeto antes de 31 dias dispara uma cobrança proporcional de exclusão antecipada pelos dias restantes.
- **Archive**: Projetado para backups de longo prazo e registros regulatórios lidos raramente ou nunca. Objetos em Archive não podem ser lidos diretamente com uma requisição GET; você precisa enviar primeiro uma requisição de **restore**. A restauração leva até **1 hora** (Time-to-First-Byte). Uma vez restaurado, o objeto permanece legível em estado restaurado temporário por **24 horas** por padrão (configurável de 1 hora até **240 horas**), após o qual retorna ao status arquivado. O Archive impõe um **período mínimo de retenção de 90 dias**; excluir ou sobrescrever um objeto arquivado antes do prazo gera cobrança proporcional pelo restante dos 90 dias.

```bash
# Restaurar um objeto arquivado por 48 horas antes de ler
oci os object restore \
  --namespace-name examplens \
  --bucket-name media-archive-iad \
  --name 2025/q4/audit-export.tar.gz \
  --hours 48

# Verificar o status de restauração antes de tentar o download
oci os object head \
  --namespace-name examplens \
  --bucket-name media-archive-iad \
  --name 2025/q4/audit-export.tar.gz
```

## Auto-tiering entre Standard e Infrequent Access

Muitas equipes sabem que seus dados esfriam ao longo do tempo, mas os padrões de acesso variam por arquivo e escrever regras fixas de idade de ciclo de vida vira adivinhação. O **Auto-Tiering** resolve isso para buckets criados no tier **Standard** monitorando automaticamente os padrões de acesso aos objetos.

Quando você habilita o Auto-Tiering em um bucket:

1. **Rebaixamento automático**: Objetos maiores que **1 MiB** no tier Standard que não foram acessados por um período determinado pela OCI são movidos automaticamente para o tier **Infrequent Access** para reduzir custos de armazenamento.
2. **Promoção automática**: Quando um objeto rebaixado é lido, o Auto-Tiering o move de volta para **Standard** para que leituras subsequentes não gerem tarifas de recuperação de Infrequent Access e se beneficiem do comportamento de acesso do tier Standard.
3. **Exclusão de objetos pequenos**: Objetos menores que **1 MiB** permanecem no tier Standard porque mover arquivos minúsculos gera sobrecarga sem economia significativa.
4. **Sem transição para Archive**: O Auto-Tiering gerencia apenas **Standard** e **Infrequent Access**. Para mover objetos frios para **Archive**, combine o Auto-Tiering com regras de **Object Lifecycle Management**.

```bash
oci os bucket update \
  --namespace-name examplens \
  --bucket-name media-masters-iad \
  --auto-tiering InfrequentAccess
```

## Uploads multiparte para objetos grandes e throughput

Enviar um arquivo de vídeo de 200 GB em um único HTTP PUT falha sempre que uma queda temporária de rede reinicia a conexão, e o `PutObject` padrão rejeita objetos maiores que **50 GiB**. O **upload multiparte** divide um objeto grande em partes independentes menores, envia-as em paralelo e faz commit delas de forma atômica em um único objeto de até **10 TiB**.

Mecânicas e limites principais do upload multiparte:

- **Tamanho máximo de objeto**: **10 TiB** via upload multiparte (contra 50 GiB no `PutObject` em parte única).
- **Limites de partes**: Até **10.000 partes** por objeto, com cada parte individual de até **50 GiB** (e mínimo de 10 MiB para todas as partes, exceto a parte final, ao usar os limites da API compatível com S3 ou nativa).
- **Paralelismo e resiliência a novas tentativas**: Enviar partes simultaneamente satura a largura de banda de rede disponível. Se uma parte falhar no meio da transferência, apenas aquela única parte é reenviada em vez de reiniciar toda a transferência de 200 GB.
- **Visibilidade atômica**: Até que a chamada final `CommitMultipartUpload` seja concluída, o upload parcial fica invisível para leitores e não sobrescreve nenhum objeto existente na chave de destino.

O comando `oci os object put` da OCI CLI alterna automaticamente para upload multiparte quando um arquivo excede o limite multiparte (padrão de 128 MiB), ou você pode controlar o tamanho das partes e o paralelismo explicitamente:

```bash
oci os object put \
  --namespace-name examplens \
  --bucket-name media-masters-iad \
  --file /mnt/staging/master-2026-12.mov \
  --name 2026/12/master-2026-12.mov \
  --part-size 128 \
  --parallel-upload-count 8
```

:::warning Uploads multiparte sem commit ainda consomem armazenamento faturado
Se um script cliente travar ou cancelar no meio de um upload multiparte sem chamar `abort`, as partes já enviadas permanecem armazenadas no bucket como **uploads multiparte não confirmados (uncommitted multipart uploads)** e continuam acumulando cobranças de armazenamento. Configure sempre uma regra de **Object Lifecycle Management** para abortar e excluir uploads multiparte não confirmados após uma janela curta (como 7 dias).
:::

:::exam-lens Reconhecendo escolhas de tier e upload do Object Storage na 1Z0-1072-26
Fique atento a quatro sinais de alta frequência nas questões de `oci-3.2`:
1. **Acesso imediato necessário para arquivos grandes lidos raramente (sem espera de 1 hora)**: Escolha **Infrequent Access** (ou **Auto-Tiering**), nunca Archive.
2. **Armazenamento frio de longo prazo que tolera atraso de restauração de até 1 hora**: Escolha **Archive** e lembre a retenção mínima de **90 dias** e a janela padrão de restauração de **24 horas** (até 240 horas).
3. **Padrões de acesso desconhecidos ou variáveis entre Standard e Infrequent Access**: Habilite **Auto-Tiering** (aplica-se a objetos > 1 MiB; não move objetos para Archive).
4. **Arquivos maiores que 50 GiB ou redes instáveis**: Use **Multipart Upload** (suporta objetos de até 10 TiB divididos em até 10.000 partes) e limpe uploads interrompidos via regras de ciclo de vida.
:::
