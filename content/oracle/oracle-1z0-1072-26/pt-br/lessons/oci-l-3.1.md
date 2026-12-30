---
id: oci-l-3.1
exam: oracle-1z0-1072-26
lang: pt-br
title: "Fundamentos de Block Storage na OCI: boot volumes, block volumes, modos de anexo e criptografia"
summary: "Escolha entre boot volumes e block volumes, selecione anexos paravirtualizados ou iSCSI, configure acesso compartilhável multi-attach e verifique a criptografia em repouso e em trânsito."
---

:::brief Chamado de incidente de armazenamento: volume de banco de dados órfão após encerramento de instância
Uma equipe de aplicações encerrou uma instância de computação de teste durante uma janela de manutenção noturna, esperando que o disco do sistema operacional e o disco de banco de dados anexado desaparecessem juntos. Na manhã seguinte, a equipe percebeu que o disco de dados da aplicação de 500 GB ainda constava no compartimento, enquanto o disco de inicialização do sistema operacional havia sumido. Outra equipe também pediu para montar um conjunto de dados de referência somente leitura em quatro nós de trabalho simultaneamente sem construir um servidor NFS. Ambos os chamados exigem domínio claro de como o Oracle Cloud Infrastructure Block Volume separa boot volumes, volumes de dados em bloco, protocolos de anexo e modos de acesso multi-attach.
:::

## Boot volumes versus block volumes em um availability domain

O serviço Oracle Cloud Infrastructure (OCI) Block Volume fornece armazenamento em bloco persistente e durável para instâncias do Compute. Cada block volume e boot volume reside dentro de um único **availability domain (AD)**, portanto ele se anexa apenas a instâncias executadas nesse mesmo AD. A OCI replica os dados do volume em vários servidores de armazenamento dentro do AD para proteger contra falhas de hardware sem exigir configuração manual de RAID.

Quando você inicia uma instância de computação, a OCI cria um **boot volume** a partir da imagem de plataforma ou imagem personalizada escolhida e o anexa como disco raiz do sistema operacional. Ao encerrar a instância, você escolhe entre excluir ou preservar o boot volume. Preservar um boot volume permite anexá-lo como volume de dados a uma instância de resgate para reparo offline ou iniciar uma instância substituta a partir dele.

**Block volumes** comuns armazenam dados persistentes de aplicações, arquivos de banco de dados ou logs de forma independente do ciclo de vida da instância. Encerrar uma instância desanexa automaticamente seus block volumes, mantendo-os intactos no compartimento até serem reanexados ou excluídos. Volumes individuais escalam de **50 GB** até **32 TB** em incrementos de **1 GB**.

| Atributo de armazenamento | Boot volume | Block volume |
|---|---|---|
| Gatilho de criação | Criado automaticamente na inicialização da instância | Criado explicitamente via Console, CLI, API ou Terraform |
| Finalidade principal | Sistema operacional e sistema de arquivos raiz | Dados persistentes de aplicações, bancos de dados e logs |
| Faixa de tamanho | 50 GB a 32 TB (o mínimo depende da imagem de origem) | 50 GB a 32 TB em incrementos de 1 GB |
| Comportamento ao encerrar instância | Mantido ou excluído conforme opção no encerramento | Desanexado automaticamente e preservado intacto |
| Escopo de availability domain | AD único; anexa apenas a instâncias nesse AD | AD único; anexa apenas a instâncias nesse AD |
| Máximo de anexos por instância | Um boot volume por instância | Até 32 volumes por instância de computação |

:::predict Preveja antes de conferir: um engenheiro encerra uma VM Oracle Linux e marca a opção "Permanently delete the attached boot volume", enquanto dois block volumes de 2 TB permanecem anexados. Quais volumes sobrevivem ao encerramento?
O boot volume é excluído permanentemente junto com a instância. Ambos os block volumes de 2 TB são desanexados automaticamente durante o encerramento e permanecem intactos no compartimento até que alguém os exclua explicitamente.
:::

## Anexos paravirtualizados versus iSCSI

Ao anexar um block volume a uma instância de computação, você seleciona um tipo de anexo: **paravirtualizado** ou **iSCSI**. Sua escolha afeta as etapas de configuração no sistema operacional, o throughput bruto de armazenamento e a forma como o sistema operacional convidado interage com a rede de armazenamento.

O **anexo paravirtualizado** usa o hypervisor para apresentar o volume a uma máquina virtual como um dispositivo de bloco PCI virtual (como `/dev/oracleoci/oraclevdb`). Como o hypervisor cuida do transporte de rede por baixo, o sistema operacional reconhece o disco imediatamente após o anexo, sem executar comandos `iscsiadm` de descoberta ou login. Anexos paravirtualizados simplificam a automação e scripts de cloud-init, embora tenham tetos máximos de IOPS e largura de banda menores que iSCSI em shapes grandes. Instâncias bare metal não suportam anexos paravirtualizados; elas sempre usam iSCSI.

O **anexo iSCSI** conecta o sistema operacional convidado diretamente ao destino de armazenamento do Block Volume pela rede virtual da instância usando o protocolo Internet Small Computer Systems Interface. Em VMs Linux, anexar um volume iSCSI exige executar os comandos `iscsiadm` gerados pela Console ou CLI da OCI (imagens de plataforma Oracle Linux também podem usar o serviço `ocid` via `oracle-cloud-agent` para automatizar o login iSCSI). O iSCSI entrega o desempenho nativo completo do volume e do shape de computação, sendo obrigatório para cargas Ultra High Performance que exigem multipath I/O.

| Fator de anexo | Paravirtualizado | iSCSI |
|---|---|---|
| Tipos de instância suportados | Somente máquinas virtuais | Máquinas virtuais e instâncias bare metal |
| Etapas de conexão no SO | Automático; aparece imediatamente como dispositivo de bloco local | Exige comandos `iscsiadm` de descoberta e login (ou automação do agente) |
| Perfil de desempenho máximo | Limite de IOPS menor em volumes de tiers altos | IOPS e largura de banda nativos completos; suporta multipath |
| Compromisso operacional | Configuração mais rápida e zero manutenção iSCSI no convidado | Configuração extra no SO; maior desempenho para E/S pesada |
| Opção de criptografia em trânsito | Configurável por anexo de VM | Disponível em bare metal e shapes VM suportados |

Para inspecionar anexos ou anexar um volume via OCI CLI, verifique primeiro o OCID do volume e o OCID da instância de destino:

```bash
oci compute volume-attachment list \
  --compartment-id ocid1.compartment.oc1..exampleprod \
  --instance-id ocid1.instance.oc1.iad.examplevm01

oci compute volume-attachment attach-paravirtualized-volume \
  --instance-id ocid1.instance.oc1.iad.examplevm01 \
  --volume-id ocid1.volume.oc1.iad.exampledata01 \
  --display-name app-data-pv \
  --is-read-only false \
  --is-pv-encryption-in-transit-enabled true
```

Sempre desmonte o sistema de arquivos dentro do sistema operacional convidado (e execute logout de `iscsiadm` para volumes iSCSI) antes de desanexar um volume no plano de controle. Desanexar um sistema de arquivos ativo e montado traz risco de gravações em buffer não serem descarregadas em disco e pode causar erros de E/S ou corrupção do sistema de arquivos.

## Volumes multi-attach e acesso compartilhável somente leitura

Por padrão, um block volume é anexado em modo **leitura/gravação** a uma única instância de computação. O OCI Block Volume também suporta **multi-attach** (volumes compartilháveis), permitindo que um block volume seja anexado a várias instâncias de computação no mesmo availability domain ao mesmo tempo.

Ao configurar o multi-attach, você escolhe entre dois modos de acesso:

- **Compartilhável leitura/gravação (`--is-shareable true`, `--is-read-only false`)**: Várias instâncias podem ler e gravar no mesmo dispositivo de bloco simultaneamente. Como o armazenamento em bloco expõe blocos brutos sem travamento em nível de arquivo, sistemas de arquivos padrão como `ext4` ou `XFS` corrompem os metadados imediatamente se dois hosts montarem o mesmo dispositivo de bloco em leitura/gravação. Você precisa implantar um sistema de arquivos ciente de cluster, como **OCFS2** (Oracle Cluster File System 2) ou **GFS2**, ou usar Oracle ASM, para coordenar gravações simultâneas com segurança.
- **Compartilhável somente leitura (`--is-shareable true`, `--is-read-only true`)**: Várias instâncias anexam o mesmo volume estritamente para leitura. Gravações a partir das instâncias anexadas são bloqueadas na camada de armazenamento, portanto nenhum sistema de arquivos em cluster é necessário se o volume for populado previamente e nunca modificado enquanto compartilhado.

Anexos compartilháveis somente leitura resolvem padrões operacionais comuns, como distribuir grandes conjuntos de dados de referência estáticos, pesos de machine learning ou pacotes imutáveis de configuração por uma frota de nós de trabalho sem duplicar capacidade de armazenamento em cada nó. Se você precisar atualizar o conjunto de dados de referência mais tarde, desanexe os anexos somente leitura ou atualize o volume de origem por meio de uma única instância gravadora controlada antes de reexpô-lo como somente leitura.

```bash
oci compute volume-attachment attach-iscsi-volume \
  --instance-id ocid1.instance.oc1.iad.exampleworker02 \
  --volume-id ocid1.volume.oc1.iad.examplerefdata \
  --is-shareable true \
  --is-read-only true
```

:::warning Requisito de sistema de arquivos em cluster para gravações simultâneas
Nunca monte um block volume compartilhável leitura/gravação com sistemas de arquivos locais padrão como `ext4`, `XFS` ou `NTFS` em duas instâncias ao mesmo tempo. Cada kernel do SO faz cache de metadados do sistema de arquivos de forma independente e sobrescreve as tabelas de alocação do outro. Use um sistema de arquivos em cluster (OCFS2 ou GFS2) para acesso compartilhado leitura/gravação em bloco, ou migre para o OCI File Storage para diretórios NFS compartilhados padrão.
:::

## Criptografia em repouso e criptografia em trânsito

O OCI Block Volume impõe **criptografia em repouso** para cada boot volume, block volume e backup usando criptografia **AES-256**, que não pode ser desabilitada. Por padrão, a OCI usa **chaves gerenciadas pela Oracle** e as rotaciona automaticamente.

Para cargas de trabalho que exigem controle do ciclo de vida da chave, revogação ou logs de auditoria, atribua uma **chave mestra de criptografia gerenciada pelo cliente** armazenada no **OCI Vault**. Cada volume recebe uma chave de criptografia de dados encapsulada pela sua chave mestra do Vault (envelope encryption). Você pode atribuir uma chave do Vault na criação (`--kms-key-id`), trocar os tipos de chave posteriormente ou revogar o acesso desabilitando a versão da chave no OCI Vault.

A **criptografia em trânsito** protege o tráfego entre instâncias de computação e os servidores de armazenamento do Block Volume:

- Em **máquinas virtuais com anexos paravirtualizados**, habilite a criptografia em trânsito por anexo (`--is-pv-encryption-in-transit-enabled true`) ou na criação do boot volume.
- Em **instâncias bare metal** e shapes suportados usando anexos iSCSI, a criptografia em trânsito executa nativamente quando habilitada no anexo.
- Volumes que usam chaves gerenciadas pelo cliente no Vault também aplicam essa configuração de chave à criptografia em trânsito.

A criptografia do Block Volume protege contra exposição física da mídia e interceptação de rede entre hosts de computação e armazenamento; ela não substitui permissões do sistema operacional ou criptografia de banco de dados para usuários privilegiados no convidado.

:::exam-lens Reconhecendo decisões de arquitetura de Block Storage na 1Z0-1072-26
Espere questões de cenário em `oci-3.1` que testam três fronteiras arquiteturais:
1. **Escopo de availability domain**: Boot volumes e block volumes pertencem a um único AD. Você não pode anexar um block volume do AD-1 diretamente a uma instância no AD-2; é necessário clonar ou restaurar um backup para o AD-2 primeiro (ou usar replicação entre ADs).
2. **Paravirtualizado vs iSCSI**: Escolha paravirtualizado para anexo rápido em VM sem configuração de `iscsiadm`; escolha iSCSI para instâncias bare metal ou cargas que exigem o máximo de IOPS nativo e multipath.
3. **Shareable vs File Storage**: Escolha block volumes compartilháveis somente leitura para discos de referência compartilhados imutáveis em um único AD, OCFS2/sistemas de arquivos em cluster para acesso compartilhado leitura/gravação em bloco, e OCI File Storage quando compartilhamento NFS padrão entre ADs de uma região for necessário.
:::

## Lista de verificação operacional

Antes de encerrar um chamado de provisionamento ou recuperação de block volume, confirme quatro pontos na saída da Console ou CLI da OCI:

1. O `availability-domain` do volume corresponde ao `availability-domain` da instância de computação de destino.
2. O tipo de anexo (`paravirtualized` ou `iscsi`) e os sinalizadores de compartilhamento (`is-read-only`, `is-shareable`) correspondem à configuração do SO convidado e ao desenho do sistema de arquivos em cluster.
3. O campo `kms-key-id` reflete a chave mestra exigida no OCI Vault quando a conformidade determina criptografia em repouso gerenciada pelo cliente.
4. Para boot volumes mantidos após encerramento da instância, o boot volume preservado está explicitamente marcado com tags ou reanexado antes que a próxima varredura de limpeza exclua discos não anexados.
