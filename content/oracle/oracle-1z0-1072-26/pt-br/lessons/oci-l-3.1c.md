---
id: oci-l-3.1c
exam: oracle-1z0-1072-26
lang: pt-br
title: "Backups de block volume, clones, volume groups e replicação entre regiões"
summary: "Proteja block volumes e boot volumes da OCI com backups incrementais e completos, clones instantâneos, volume groups consistentes contra falhas e replicação assíncrona entre regiões."
---

:::brief Revisão de arquitetura: recuperação de ERP multi-volume e DR entre regiões
Um cluster de ERP corporativo executa em três instâncias de computação em US East (Ashburn) AD-1. Um nó anexa um boot volume mais quatro block volumes contendo arquivos de dados do banco, redo logs, índices e archive logs. Ontem, uma atualização de aplicação corrompeu o banco de dados, e restaurar volumes individuais a partir de horários separados deixou os redo logs dessincronizados em relação aos arquivos de dados. O diretor de operações também quer backups noturnos automatizados retidos por 90 dias, clones rápidos para testes de homologação e uma cópia em espera em US West (Phoenix) que atenda a uma meta regional de recuperação de desastres.
:::

## Backups de block volume: completo, incremental e baseado em política

Um **backup de block volume** (ou backup de boot volume) cria uma cópia point-in-time de um volume e a armazena de forma durável no **OCI Object Storage**, de maneira independente do availability domain em que o volume de origem executa. Como os backups residem no Object Storage regional, você pode restaurar um backup em **qualquer availability domain da mesma região**, ou copiar um backup para outra região para recuperação de desastres ou migração.

A OCI suporta dois tipos de backup:

- **Backup completo (Full)**: Copia todos os blocos de dados gravados do volume para o Object Storage. Criar um backup completo leva mais tempo e armazena uma linha de base completa.
- **Backup incremental**: Captura apenas os blocos que mudaram desde o backup imediatamente anterior. O primeiro backup incremental de um volume captura todos os blocos gravados (atuando como linha de base inicial), e backups incrementais subsequentes armazenam apenas os deltas.

As **políticas de backup** da OCI automatizam backups completos e incrementais agendados com períodos de retenção configuráveis. Você pode anexar uma das três **políticas de backup definidas pela Oracle** (Bronze, Silver ou Gold) ou criar **políticas de backup definidas pelo usuário** com agendamentos cron personalizados e janelas de retenção:

- **Bronze**: Backups incrementais mensais retidos por 12 meses, mais um backup completo anual retido por 5 anos.
- **Silver**: Backups incrementais semanais retidos por 4 semanas, backups incrementais mensais por 12 meses e um backup completo anual por 5 anos.
- **Gold**: Backups incrementais diários retidos por 7 dias, backups incrementais semanais por 4 semanas, backups incrementais mensais por 12 meses e um backup completo anual por 5 anos.

Você pode realizar backups enquanto o volume está anexado e em execução (backup online), embora, para consistência estrita do sistema de arquivos em bancos de dados movimentados, descarregar buffers do SO ou congelar o sistema de arquivos antes de disparar o backup evite transações parciais em andamento. Restaurar um backup sempre cria um **novo** block volume ou boot volume; isso não sobrescreve um volume anexado existente in-place.

```bash
# Criar um backup incremental sob demanda
oci bv backup create \
  --volume-id ocid1.volume.oc1.iad.exampleerpdata \
  --type INCREMENTAL \
  --display-name erp-data-pre-upgrade

# Atribuir a política de backup Gold definida pela Oracle a um volume
oci bv volume-backup-policy-assignment create \
  --asset-id ocid1.volume.oc1.iad.exampleerpdata \
  --policy-id ocid1.volumebackuppolicy.oc1..goldpolicyexample
```

## Clones versus backups para provisionamento rápido

Um **clone de volume** cria uma cópia exata e independente de um block volume ou boot volume diretamente dentro do **mesmo availability domain**, sem aguardar que os dados façam ida e volta pelo Object Storage. Você pode clonar um volume anexado ou desanexado, e o volume clonado torna-se `AVAILABLE` para anexo quase imediatamente enquanto a hidratação de dados em segundo plano é concluída.

| Recurso | Backup de block volume | Clone de block volume |
|---|---|---|
| Local de armazenamento | Armazenado no Object Storage regional | Armazenado no serviço Block Volume dentro do mesmo AD |
| Portabilidade entre availability domains | Restaura em qualquer AD da região | Apenas no mesmo AD (origem e clone compartilham um AD) |
| Cópia entre regiões | Suportada (`oci bv backup copy`) | Não direta; use replicação entre regiões ou cópia de backup |
| Velocidade de provisionamento | Mais lenta (precisa hidratar do Object Storage na restauração) | Quase instantânea; utilizável imediatamente durante a hidratação |
| Melhor caso de uso | Retenção agendada, migração entre ADs, backup regional | Ambientes rápidos de dev/teste, cópias de rollback pré-patch |

:::predict Preveja antes de conferir: um desenvolvedor em US Ashburn AD-1 precisa de uma cópia gravável imediata de um volume de produção de 4 TB para testar uma migração de esquema no AD-1, enquanto um engenheiro de DR precisa de uma cópia no AD-2. Qual operação atende cada engenheiro?
O desenvolvedor no AD-1 deve usar um **clone** (`oci bv volume create --source-volume-id`) porque clones permanecem no AD-1 e ficam utilizáveis quase imediatamente. O engenheiro de DR que está movendo para o AD-2 deve restaurar um **backup** para o AD-2, porque clones diretos não atravessam availability domains.
:::

## Volume groups para proteção multi-volume consistente contra falhas

Aplicações corporativas e bancos de dados frequentemente distribuem dados em faixa entre vários block volumes ou separam dados, redo logs e o boot volume do SO. Tirar backups individuais de um volume por vez produz horários que diferem por segundos ou minutos, causando falhas de recuperação do banco de dados quando redo logs e arquivos de dados divergem.

Um **volume group** da OCI agrupa até **32 volumes** (qualquer combinação de block volumes e boot volumes no **mesmo availability domain**, até **128 TB** de tamanho combinado) em uma única unidade lógica.

Quando você faz backup ou clona um volume group:

- **Coordenação consistente contra falhas (crash-consistent)**: A OCI captura instantâneos de todos os volumes membros exatamente no mesmo ponto no tempo, garantindo consistência contra falhas em todos os discos do grupo como se a energia fosse cortada simultaneamente.
- **Backups de volume group**: Criam backups sincronizados para todos os volumes membros e permitem restaurar o grupo inteiro de volumes junto em qualquer AD da região (ou copiar o backup do volume group para outra região).
- **Clones de volume group**: Clonam todos os volumes membros juntos em uma única operação no mesmo AD, ideal para subir uma cópia de homologação consistente e com múltiplos discos de um servidor de banco de dados.
- **Políticas de volume group**: Anexar uma única política de backup ao volume group evita gerenciar políticas separadas em 10 ou 20 discos individuais.

```bash
# Criar um backup consistente contra falhas de um volume group
oci bv volume-group-backup create \
  --volume-group-id ocid1.volumegroup.oc1.iad.exampleerpgrp \
  --type INCREMENTAL \
  --display-name erp-grp-nightly

# Clonar o volume group inteiro no mesmo AD para homologação
oci bv volume-group create \
  --compartment-id ocid1.compartment.oc1..examplestaging \
  --availability-domain Uocm:US-ASHBURN-AD-1 \
  --source-details '{"type":"volumeGroupId","volumeGroupId":"ocid1.volumegroup.oc1.iad.exampleerpgrp"}' \
  --display-name erp-staging-clone
```

## Replicação assíncrona entre regiões e entre ADs

Enquanto a cópia de backup (`oci bv backup copy`) transfere backups point-in-time sob demanda ou por meio de políticas agendadas, a **Block Volume Replication** fornece replicação contínua e **assíncrona** de block volumes ativos, boot volumes ou volume groups inteiros para um **availability domain** de destino (entre ADs na mesma região) ou uma **região** de destino (entre regiões).

Como funciona a Block Volume Replication:

1. **Habilitar a replicação na origem**: Você especifica uma região de destino e um AD de destino em um volume ou volume group existente (`--block-volume-replicas` ou `--volume-group-replicas`).
2. **Criação da réplica**: A OCI provisiona automaticamente uma **réplica de block volume** (ou réplica de volume group) no AD ou região de destino. Enquanto a replicação está ativa, a réplica fica em estado **somente leitura / não anexável** no destino até que você a ative.
3. **Transferência contínua de deltas**: A OCI rastreia blocos alterados na origem e copia deltas de forma assíncrona para a réplica, normalmente alcançando um RPO bem abaixo de uma hora dependendo da taxa de alteração e da distância.
4. **Ativação para failover ou simulado de DR**: Durante um desastre ou teste de DR, você **ativa** a réplica na região de destino (`oci bv volume create` referenciando o `blockVolumeReplicaId`). A ativação promove a réplica para um block volume (ou volume group) autônomo e gravável, pronto para ser anexado a instâncias de computação no AD de destino.

| Mecanismo de proteção | Escopo | Característica de RPO | Estado no destino antes do failover | Caso de uso típico |
|---|---|---|---|---|
| Política de backup automatizada + cópia entre regiões | Backups point-in-time | Agendado (horário/diário/semanal) | Armazenado no Object Storage; exige restauração para criar volume | Retenção de conformidade de longo prazo e cópias agendadas de DR |
| Block Volume Replication | Volume ou volume group contínuo | Deltas assíncronos contínuos | Volume réplica pré-provisionado no AD/região de destino | Recuperação de desastres regional ou entre ADs com baixo RTO/baixo RPO |
| Clone de volume | Apenas no mesmo AD | Point-in-time instantâneo | Volume imediatamente gravável no AD de origem | Atualizações rápidas de teste/dev e cópias pré-mudança |

:::warning Ressalvas de replicação e backup
- **Ativar uma réplica quebra o vínculo de replicação**: Depois que você ativa uma réplica para criar um volume gravável na região de destino, esse volume promovido torna-se independente. Restabelecer a proteção após o failover exige configurar a replicação na direção inversa de volta para a região primária.
- **Alinhamento de membros do volume group**: Cada volume dentro de um volume group precisa residir no mesmo AD. Se você adicionar um novo disco a um nó do ERP, adicione-o ao volume group imediatamente para que backups, clones e replicação do grupo permaneçam completos.
- **Acessibilidade de chave de criptografia entre regiões**: Ao copiar backups criptografados ou replicar volumes com chaves gerenciadas pelo cliente no Vault para outra região, verifique se a região de destino possui uma chave mestra autorizada no Vault ou especifique um `--kms-key-id` de destino conforme exigido.
:::

:::exam-lens Escolhendo a ferramenta certa de proteção no Block Storage na 1Z0-1072-26
Mapeie as palavras-chave da prova diretamente para o recurso correspondente do Block Volume:
- **"Backup consistente contra falhas entre disco do SO e vários discos de dados"** -> Backup de Volume Group.
- **"Cópia gravável imediata no mesmo AD"** -> Clone de Block Volume (ou clone de Volume Group).
- **"Mover ou recuperar um único volume para um AD diferente na mesma região"** -> Restaurar um backup no AD de destino ou usar Block Volume Replication entre ADs.
- **"Cópia contínua assíncrona de DR em uma região remota com ativação rápida"** -> Block Volume Replication entre regiões (ou Volume Group Replication).
- **"Reter backups diários, semanais, mensais e anuais automaticamente"** -> Política de backup Gold definida pela Oracle (ou política personalizada definida pelo usuário).
:::
