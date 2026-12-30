---
id: oci-l-3.2d
exam: oracle-1z0-1072-26
lang: pt-br
title: "Segurança do File Storage, análise de uso, medição meteredBytes e replicação"
summary: "Combine IAM, regras de rede, export options, criptografia do Vault e TLS no OCI File Storage; interprete o faturamento por meteredBytes e configure replicação entre ADs ou entre regiões."
---

:::brief Chamado de auditoria e DR: pico inesperado de faturamento do FSS e failover entre regiões
Uma auditoria financeira apontou duas constatações em uma implantação de produção do OCI File Storage. Primeiro, uma equipe de engenharia excluiu 800 GB de artefatos antigos de compilação dentro de `/mnt/builds`, mas o faturamento da OCI e `meteredBytes` permaneceram praticamente inalterados quatro horas depois. Segundo, a equipe de segurança exige chaves gerenciadas pelo cliente no Vault em repouso, TLS 1.3 estrito em trânsito (com modo FIPS em hosts regulados) e replicação entre regiões verificada de US East (Ashburn) para US West (Phoenix) com um runbook de failover documentado.
:::

## Segurança em camadas no File Storage: IAM, rede, export options e criptografia

Proteger o OCI File Storage abrange tanto o **plano de controle** (gerenciar file systems, mount targets, snapshots e exportações) quanto o **plano de dados** (clientes lendo e gravando arquivos por NFS).

| Camada de segurança | Escopo | Controles aplicados |
|---|---|---|
| Políticas do OCI IAM | Plano de controle | Restringe quem pode criar, excluir, tirar snapshots, clonar, replicar ou alterar exportações em `file-systems`, `mount-targets` e `export-sets` |
| Security Lists / NSGs da VCN | Perímetro de rede | Permite portas NFS (`2048-2050`, `111`) ou porta TLS `2051` estritamente de sub-redes ou NSGs de clientes aprovados |
| NFS Export Options | Nível de montagem / exportação | Restringe CIDRs de origem, define `READ_ONLY` vs `READ_WRITE`, impõe portas de origem privilegiadas (`1 a 1023`) e configura `identitySquash` |
| Criptografia em repouso | Servidores de armazenamento | Criptografia AES-256 obrigatória usando chaves gerenciadas pela Oracle ou chaves gerenciadas pelo cliente no **OCI Vault** (`--kms-key-id`) |
| Criptografia em trânsito | Fio de rede (cliente ao mount target) | TLS opcional via `oci-fss-utils` (`mount -t oci-fss`, com `-o fips` opcional) na porta TCP `2051` |

Dois comportamentos críticos de criptografia aparecem com frequência em revisões de arquitetura:

- **Chaves gerenciadas pelo cliente no Vault (`--kms-key-id`)**: Por padrão, o File Storage criptografa cada file system e seus snapshots usando chaves gerenciadas pela Oracle. Atribuir uma chave mestra do OCI Vault na criação (ou atualizar o file system para usar uma) permite que equipes de segurança auditem o uso da chave e revoguem acesso. Mantenha a chave do Vault acessível na região em que o file system (ou o file system de destino replicado) reside.
- **Detalhes da criptografia TLS em trânsito**: Instalar `oci-fss-utils` no Oracle Linux (ou distribuições suportadas) habilita `mount -t oci-fss <ip_do_mount_target>:/<export_path> <montagem_local>`. Em sistemas compatíveis com FIPS, acrescente `-o fips` para impor módulos criptográficos validados por FIPS (`sudo mount -t oci-fss -o fips 10.0.2.15:/exports/shared /mnt/shared`). Você **não** modifica export options nem configurações do mount target para ligar o TLS, porque os mount targets já escutam conexões TLS na **porta TCP 2051** automaticamente; apenas as regras de segurança da VCN precisam permitir a porta 2051.

:::predict Preveja antes de conferir: um administrador adiciona uma chave do OCI Vault a um file system existente, habilita `oci-fss-utils` em clientes Linux e monta com `-t oci-fss`. O mount target exige uma opção separada para ligar TLS na Console da OCI?
Não. O mount target já aceita conexões TLS na porta TCP 2051. Garanta que a Security List ou NSG da sub-rede permita a porta TCP 2051 das instâncias clientes para o IP do mount target.
:::

## Análise de uso e medição por meteredBytes

Diferentemente do Block Volume, em que você paga pelo tamanho do volume provisionado (`50 GB` a `32 TB`), o OCI File Storage cobra puramente pelo **armazenamento consumido**, medido pelo atributo **`meteredBytes`** em cada file system.

Entender o que `meteredBytes` contabiliza resolve quase todo chamado do tipo "arquivos excluídos não reduziram minha fatura":

1. **Dados de arquivos ativos**: O tamanho total dos arquivos atuais armazenados no file system ativo.
2. **Metadados do sistema de arquivos**: Espaço consumido por diretórios, links simbólicos, links físicos (hard links), atributos estendidos e listas de controle de acesso.
3. **Blocos retidos por snapshots**: Como snapshots preservam blocos point-in-time via copy-on-write, **excluir um arquivo ativo não libera `meteredBytes` se qualquer snapshot ainda referenciar esses blocos**. O espaço é recuperado apenas depois que o último snapshot que referencia o arquivo excluído expira ou é excluído.
4. **Dados delta de clones**: Para file systems clonados, o file system pai mantém a propriedade dos blocos compartilhados da linha de base, enquanto o `meteredBytes` do clone reflete seus próprios blocos recém-gravados ou modificados, mais seus próprios metadados e snapshots.
5. **Atualização assíncrona horária**: A propriedade `meteredBytes` (e a saída de `df` no cliente derivada dela) é atualizada de forma assíncrona em um ciclo **horário**, e não instantaneamente após `rm`.

Para inspecionar `meteredBytes` e o consumo de snapshots via OCI CLI:

```bash
oci fs file-system get \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --query "data.{name:\"display-name\", meteredBytes:\"metered-bytes\", state:\"lifecycle-state\"}"

oci fs snapshot list \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --all
```

No nosso chamado de auditoria inicial, excluir 800 GB de artefatos de compilação manteve `meteredBytes` inalterado por dois motivos: primeiro, `meteredBytes` atualiza em cadência horária, e segundo, um snapshot diário ou semanal existente ainda mantinha aqueles 800 GB de blocos excluídos presos até que esse snapshot fosse removido ou expirasse.

## File System Replication entre ADs e regiões

A **File System Replication** copia de forma assíncrona dados e snapshots de um **file system de origem** para um **file system de destino** em um availability domain diferente (mesma região) ou em uma região diferente da OCI.

| Requisito de replicação | Comportamento da File System Replication |
|---|---|
| Estado do file system de destino | Precisa ser recém-criado (vazio, sem exportações, sem snapshots personalizados) e desmontado por gravadores durante a replicação ativa |
| Ciclo de vida do destino antes do failover | O file system de destino é **somente leitura** enquanto a replicação está ativa (você pode montar um destino somente leitura por um mount target de destino para verificar arquivos, ou inspecionar snapshots de replicação) |
| Intervalo de replicação | Intervalo configurável (mínimo de **15 minutos**) conduzido por snapshots automatizados de replicação |
| Direcionalidade | Replicação assíncrona unidirecional da origem para o destino |
| Pré-requisito entre regiões | Exige permissões do Vault/IAM em ambas as regiões; o mount target de destino reside na VCN de destino |

Como funcionam a replicação e o failover passo a passo:

1. **Provisionar o file system de destino**: Crie um file system de destino vazio no AD ou região de destino (alinhando políticas de chave do Vault se usar chaves gerenciadas pelo cliente). Não grave dados no destino antes de vinculá-lo.
2. **Criar o recurso de replicação**: Vincule o file system de origem ao file system de destino com um intervalo de replicação (mínimo de 15 minutos). A OCI cria um snapshot de linha de base inicial na origem e o transfere para o destino.
3. **Sincronização contínua de deltas**: A cada intervalo, a OCI tira um novo snapshot de replicação na origem, calcula o delta a partir do snapshot de replicação anterior e envia apenas os blocos alterados para o destino.
4. **Failover / promoção**: Se o AD ou a região primária ficar indisponível, **desanexe** (exclua) o recurso de replicação no lado de destino (`oci fs replication delete` ou desanexar na Console). Desanexar promove o file system de destino do modo de réplica somente leitura para um file system independente **leitura/gravação**. Crie uma exportação em um mount target na VCN de DR e monte os clientes no file system promovido.

```bash
# Criar um link de replicação da origem em Ashburn para o destino em Phoenix (intervalo de 15 minutos)
oci fs replication create \
  --compartment-id ocid1.compartment.oc1..exampleprod \
  --source-id ocid1.filesystem.oc1.iad.examplefs01 \
  --target-id ocid1.filesystem.oc1.phx.examplefsdr \
  --replication-interval 15 \
  --display-name fs-iad-to-phx

# Inspecionar o status da replicação e o horário de sincronização do último snapshot
oci fs replication get \
  --replication-id ocid1.replication.oc1.iad.examplerep01
```

:::warning Armadilhas de replicação durante simulados de DR e operações diárias
- **O file system de destino precisa estar sem uso antes de habilitar a replicação**: Se alguém gravou arquivos, criou exportações com gravações ou criou snapshots manuais no file system de destino antes, a configuração de replicação falha.
- **Excluir snapshots na origem gerenciados pela replicação**: Nunca exclua snapshots internos de replicação manualmente; quebrar a linha de base comum força uma ressincronização completa.
- **Export options não são replicadas automaticamente**: A File System Replication copia dados e snapshots do file system, não mount targets ou opções de exportação da VCN. Pré-crie ou automatize seu mount target de DR, security lists e regras de exportação na região de destino antes de qualquer failover.
:::

:::exam-lens Reconhecendo regras de medição e replicação do File Storage na 1Z0-1072-26
Espere cenários de `oci-3.2` que testam estes comportamentos operacionais:
1. **`meteredBytes` permanece alto após `rm`**: Verifique tanto o atraso de atualização **horária** da medição quanto **snapshots existentes** que ainda mantêm referências aos blocos excluídos.
2. **Criptografia TLS em trânsito**: Usa `oci-fss-utils` (`mount -t oci-fss`), conecta na **porta TCP 2051** no IP do mount target, não exige alteração de configuração no mount target e suporta `-o fips`.
3. **File System Replication**: Assíncrona (intervalo mínimo de 15 minutos), exige um file system de destino vazio, mantém o destino somente leitura até a replicação ser desanexada/excluída para failover e exige configuração separada de mount target e exportação de DR.
:::
