---
id: oci-l-3.2c
exam: oracle-1z0-1072-26
lang: pt-br
title: "Arquitetura do OCI File Storage: mount targets, exportações, protocolos NFS, snapshots e clones"
summary: "Construa sistemas de arquivos POSIX compartilhados com mount targets e export options do OCI File Storage, monte sobre NFSv3/v4 ou TLS em trânsito e recupere dados com snapshots e clones."
---

:::brief Chamado de arquitetura: configuração compartilhada de aplicação e cópia instantânea de homologação
Uma frota de 18 servidores de aplicação Oracle Linux distribuídos por três availability domains em US East (Ashburn) precisa de um sistema de arquivos POSIX compartilhado para PDFs enviados por clientes e modelos compartilhados de configuração. Tentativas anteriores usando um block volume multi-attach falharam porque `ext4` não consegue lidar com segurança com gravações simultâneas de 18 hosts, e a política de segurança agora exige criptografia TLS em trânsito para montagens NFS, além de recuperação rápida horária de arquivos e um clone gravável de homologação.
:::

## Componentes do serviço File Storage: file systems, mount targets e exportações

O **OCI File Storage (FSS)** fornece um sistema de arquivos **NFS** totalmente gerenciado, elástico e durável, capaz de escalar para exabytes automaticamente sem pré-provisionar capacidade. Diferentemente do Block Volume, que se anexa a instâncias de computação dentro de um único availability domain por meio de dispositivos de bloco, o File Storage expõe compartilhamentos de arquivo POSIX padrão sobre uma Virtual Cloud Network (VCN) para que instâncias de computação em **todos os availability domains da região** (e servidores on-premises via VPN ou FastConnect) possam montar o mesmo diretório compartilhado simultaneamente.

Quatro blocos de construção compõem cada implantação do File Storage:

1. **File System**: O contêiner de armazenamento real que guarda diretórios e arquivos dentro de um único **availability domain** (embora acessível por toda a VCN e redes em peering). Você não especifica um tamanho fixo de capacidade na criação; a capacidade cresce e encolhe automaticamente conforme arquivos são gravados ou excluídos.
2. **Mount Target**: Um endpoint NFS altamente disponível implantado dentro de uma **sub-rede** da sua VCN. Um mount target obtém um endereço IP privado (e hostname opcional) nessa sub-rede e atende conexões de clientes NFS para um ou mais file systems. Vários file systems podem compartilhar um mount target usando caminhos de exportação diferentes.
3. **Export Set**: Criado automaticamente para cada mount target, vinculando o mount target à sua lista de exportações.
4. **Export e Export Path**: Mapeia um file system para um **export path** específico (como `/exports/shared`) no mount target e define **opções de exportação NFS (export options)** que controlam o acesso dos clientes.

| Serviço de armazenamento | Protocolo e interface | Suporte a gravação simultânea multi-instância | Modelo de capacidade | Escopo de acesso do cliente |
|---|---|---|---|---|
| Block Volume | Dispositivo de bloco paravirtualizado ou iSCSI | Apenas com sistema de arquivos em cluster (OCFS2/GFS2) | Fixo de 50 GB a 32 TB (redimensionável) | Único availability domain |
| Object Storage | API REST / HTTPS | Sim (PUT atômico em nível de objeto, não POSIX) | Elástico ilimitado | HTTPS regional / global |
| File Storage | NFSv3 / NFSv4 (POSIX) | Sim (travamento de arquivo POSIX nativo) | Elástico ilimitado (pague por bytes usados) | Toda a VCN entre ADs e on-premises |

:::predict Preveja antes de conferir: uma aplicação executa em AD-1, AD-2 e AD-3, enquanto o file system do File Storage e seu mount target ficam no AD-1. Instâncias em AD-2 e AD-3 conseguem montar essa exportação?
Sim. Mesmo que um file system e um mount target residam em um único availability domain, qualquer instância em AD-1, AD-2 ou AD-3 dentro da VCN (ou conectada via peering, VPN ou FastConnect) pode montar o IP privado do mount target mediante regras padrão de roteamento e segurança.
:::

## Protocolos NFSv3/v4 e export options

O OCI File Storage suporta **NFSv3** e **NFSv4** (incluindo recursos de NFSv4.1 dependendo da configuração de montagem, junto às portas padrão NLM/mountd para NFSv3). Sempre abra as portas necessárias nas **Security Lists** ou **Network Security Groups (NSGs)** da VCN entre as sub-redes dos clientes e a sub-rede do mount target:

- **NFSv3**: Exige TCP/UDP **2048** (mountd), **2049** (NFS), **2050** (NLM) e TCP **111** (rpcbind), além da **2051** se estiver usando TLS em trânsito.
- **TLS em trânsito (`oci-fss-utils`)**: Exige TCP **2051** entre as instâncias clientes e o IP do mount target.

**Export options** atuam como uma política granular de acesso por exportação, avaliada em ordem de cima para baixo (o primeiro CIDR correspondente vence, com até 100 entradas por exportação):

- **Source (`source`)**: Endereço IP do cliente ou bloco CIDR (por exemplo `10.0.10.0/24`).
- **Access (`access`)**: `READ_WRITE` ou `READ_ONLY`.
- **Require privileged source port (`requirePrivilegedSourcePort`)**: Quando `true`, clientes precisam originar conexões a partir de portas privilegiadas `1 a 1023` (montagens Linux padrão pertencentes ao root).
- **Identity squash (`identitySquash`)**: Controla como `UID`/`GID` do cliente são mapeados no servidor:
  - `NONE`: Preserva o UID/GID do cliente (padrão; root no cliente age como root no compartilhamento).
  - `ROOT`: Mapeia o root do cliente (`UID 0`) para o UID/GID anônimo (`65534` por padrão) preservando UIDs não-root.
  - `ALL`: Mapeia todo usuário cliente para o UID/GID anônimo.

```bash
oci fs export create \
  --export-set-id ocid1.exportset.oc1.iad.exampleexp \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --path /exports/shared \
  --export-options '[{"source":"10.0.10.0/24","requirePrivilegedSourcePort":true,"access":"READ_WRITE","identitySquash":"ROOT","anonymousUid":65534,"anonymousGid":65534}]'
```

## Laboratório prático: montagem NFS e verificação de TLS com oci-fss-utils

O comando padrão `mount -t nfs` transmite dados de arquivo sem criptografia pela VCN, a menos que seja encapsulado em TLS. Instale o pacote `oci-fss-utils` da Oracle no Oracle Linux e monte com `-t oci-fss` para tunelar o tráfego NFS sobre TLS automaticamente por meio do daemon local `oci-fss-forwarder` até a porta 2051 no mount target. Observe que `mount -t oci-fss` exige o **endereço IP** do mount target, não um hostname DNS.

```oca-lab
{
  "id": "oci-l-3-2c-fss-tls-terminal",
  "type": "terminal",
  "title": "Montar File Storage com criptografia TLS do oci-fss-utils",
  "prompt": "Monte a exportação 10.0.2.15:/exports/shared em /mnt/shared usando TLS em trânsito do oci-fss-utils, inspecione a montagem ativa e verifique o serviço oci-fss-forwarder.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "hostTitle": "admin@app-node-01: ~ (simulação local)",
  "envBadge": "Oracle Linux / Simulação de oci-fss-utils",
  "promptText": "[admin@app-node-01 ~]$",
  "cwd": "/home/admin",
  "welcome": "Simulação local de terminal Linux para montagem TLS do OCI File Storage. Nenhum comando sai do seu navegador.",
  "helpText": "Use Dica para revelar o comando exato para a tarefa ativa, ou clear para limpar a saída.",
  "commands": {
    "findmnt /mnt/shared": "TARGET SOURCE FSTYPE OPTIONS",
    "systemctl status oci-fss-forwarder": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: inactive (dead)"
  },
  "tasks": [
    {
      "id": "mount-oci-fss",
      "prompt": "Monte 10.0.2.15:/exports/shared em /mnt/shared com TLS em trânsito usando o tipo de sistema de arquivos oci-fss.",
      "hint": "sudo mount -t oci-fss 10.0.2.15:/exports/shared /mnt/shared",
      "accept": [
        "^sudo\\s+mount\\s+-t\\s+oci-fss\\s+10\\.0\\.2\\.15:/exports/shared\\s+/mnt/shared(\\s+.*)?$",
        "^mount\\s+-t\\s+oci-fss\\s+10\\.0\\.2\\.15:/exports/shared\\s+/mnt/shared(\\s+.*)?$"
      ],
      "afterCommands": {
        "findmnt /mnt/shared": "TARGET      SOURCE                    FSTYPE OPTIONS\n/mnt/shared 127.0.0.1:/exports/shared nfs4   rw,relatime,vers=4.1,port=2051,addr=127.0.0.1",
        "systemctl status oci-fss-forwarder": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: active (running) since Wed 2026-12-30 17:10:02 UTC\n   Tunnel: 127.0.0.1 -> 10.0.2.15:2051 (TLS 1.3)"
      },
      "output": "oci-fss-utils: starting local TLS tunnel to 10.0.2.15:2051\nMounted 10.0.2.15:/exports/shared on /mnt/shared via oci-fss TLS forwarder.",
      "success": "Exportação do File Storage montada pelo encaminhador TLS local.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?mount\\s+-t\\s+nfs\\b",
          "why": "Usar -t nfs monta sem criptografia TLS do oci-fss-utils. Use -t oci-fss para habilitar TLS em trânsito."
        },
        {
          "match": "10\\.0\\.2\\.15:/exports/shared.*\\.oraclevcn\\.com",
          "why": "mount -t oci-fss exige o endereço IP do mount target (10.0.2.15), não um hostname DNS."
        }
      ]
    },
    {
      "id": "verify-findmnt",
      "prompt": "Verifique o destino do sistema de arquivos montado e as opções em /mnt/shared com findmnt.",
      "hint": "findmnt /mnt/shared",
      "accept": [
        "^findmnt\\s+/mnt/shared(\\s+.*)?$"
      ],
      "output": "TARGET      SOURCE                    FSTYPE OPTIONS\n/mnt/shared 127.0.0.1:/exports/shared nfs4   rw,relatime,vers=4.1,port=2051,addr=127.0.0.1",
      "success": "Confirmado que /mnt/shared roteia localmente por 127.0.0.1 para encaminhamento TLS."
    },
    {
      "id": "verify-forwarder",
      "prompt": "Verifique systemctl status oci-fss-forwarder para confirmar que o daemon de túnel TLS está ativo.",
      "hint": "systemctl status oci-fss-forwarder",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+status\\s+oci-fss-forwarder(\\s+.*)?$"
      ],
      "output": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: active (running) since Wed 2026-12-30 17:10:02 UTC\n   Tunnel: 127.0.0.1 -> 10.0.2.15:2051 (TLS 1.3)",
      "success": "Confirmado túnel TLS 1.3 ativo para o mount target 10.0.2.15 na porta 2051."
    }
  ]
}
```

## Snapshots somente leitura e clones graváveis

O OCI File Storage fornece **snapshots point-in-time somente leitura** dentro de cada file system sem consumir capacidade extra até que arquivos sejam alterados ou excluídos. Quando usuários excluem ou sobrescrevem arquivos críticos acidentalmente, eles podem restaurar versões anteriores diretamente a partir do ponto de montagem sem abrir um chamado de recuperação para a infraestrutura.

- **Recuperação instantânea somente leitura via `.snapshot`**: Todo snapshot aparece automaticamente como um diretório dentro da pasta oculta `.snapshot` na raiz do file system (`/mnt/shared/.snapshot/<nome_do_snapshot>`). Mesmo que `ls -la` não liste `.snapshot` por padrão em alguns clientes, usuários podem executar `cd /mnt/shared/.snapshot/<nome>` e copiar arquivos excluídos ou sobrescritos diretamente com `cp` sem intervenção do administrador.
- **Políticas e limites de snapshot**: Você pode criar snapshots manuais sob demanda ou anexar **políticas de snapshot** (agendamentos horários, diários, semanais, mensais ou anuais com expiração automática). Um file system suporta até **10.000 snapshots**. Você também pode bloquear ou restringir a visibilidade de snapshots se a conformidade exigir ocultar `.snapshot` de pontos de montagem sem privilégios.
- **Medição copy-on-write**: Criar um snapshot adiciona zero bytes imediatamente. Armazenamento adicional (`meteredBytes`) se acumula apenas quando arquivos ativos divergem dos blocos mantidos por snapshots existentes.

Quando uma equipe precisa de uma cópia independente e **gravável** de um file system (como um ambiente de teste de homologação populado a partir da produção, ou um sandbox paralelo de compilação), crie um **File System Clone** a partir de qualquer snapshot:

- Um clone provisiona um novo file system independente no **mesmo availability domain** quase instantaneamente porque compartilha os blocos somente leitura do snapshot pai até que sejam modificados.
- Apenas blocos recém-gravados ou alterados no clone contam como `meteredBytes` exclusivos do clone, mantendo cópias de desenvolvimento e teste leves e rápidas para subir.
- Clones podem eles próprios receber snapshots, ser exportados por meio de um mount target e ser clonados novamente para equipes de QA subsequentes sem impactar a E/S de produção.
- Snapshots tirados para **File System Replication** são gerenciados internamente pela OCI; nunca exclua snapshots ativos de replicação manualmente.

```bash
# Criar um snapshot sob demanda
oci fs snapshot create \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --name pre-release-20261230

# Clonar um file system gravável a partir desse snapshot
oci fs file-system create \
  --availability-domain Uocm:US-ASHBURN-AD-1 \
  --compartment-id ocid1.compartment.oc1..examplestaging \
  --source-snapshot-id ocid1.snapshot.oc1.iad.examplesnap01 \
  --display-name shared-staging-clone
```

:::warning Erros comuns de montagem e snapshot no File Storage
- **Esquecer a porta TCP 2051 ao migrar para `oci-fss-utils`**: O NFS padrão usa a porta 2049, enquanto conexões TLS do `oci-fss-utils` terminam na **porta TCP 2051** no mount target.
- **Usar um hostname DNS com `mount -t oci-fss`**: O `oci-fss-utils` exige o endereço IP privado do mount target no comando de montagem.
- **Esperar que snapshots isolem contra perda de região ou AD**: Snapshots residem dentro do file system pai no mesmo AD. Para recuperação de desastres de AD ou regional, use **File System Replication**.
:::

:::exam-lens Regras-chave de arquitetura do File Storage para a 1Z0-1072-26
Concentre-se em quatro distinções para `oci-3.2`:
1. **Mount target vs file system**: Um mount target em uma sub-rede pode exportar vários file systems usando export paths distintos (como `/app1` e `/app2`).
2. **Export options**: Use `identitySquash: ROOT` para mapear o UID 0 do root do cliente para o UID anônimo 65534 nos nós de aplicação compartilhados.
3. **Snapshots**: Somente leitura, instantâneos, acessíveis em `.snapshot/<nome>`, até 10.000 por file system, faturamento copy-on-write.
4. **Clones**: Novos file systems graváveis criados a partir de um snapshot no mesmo AD, pagando apenas pelos blocos divergentes.
:::
