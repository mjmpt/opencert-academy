---
id: oci-l-1.1b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Iniciando, configurando e conectando a instâncias OCI Compute"
summary: "Provisione instâncias OCI Compute com boot volumes, dados de usuário cloud-init, endpoints de metadados IMDSv2 e pares de chaves SSH, e solucione problemas de acesso com segurança."
---

:::brief Script de inicialização com falha em um nó privado de aplicação
Após uma implantação de rotina, uma nova instância Linux em uma sub-rede privada falha ao se registrar no serviço interno de configuração, e as tentativas de SSH atingem tempo limite porque o engenheiro testou com o nome de usuário errado e esqueceu uma regra de firewall. Para diagnosticar por que o script de bootstrap falhou sem reconstruir toda a pilha, você precisa inspecionar a configuração da instância pela OCI CLI, consultar o Instance Metadata Service (IMDSv2) e verificar como o boot volume e as chaves SSH estão provisionados.
:::

## Configurações principais de inicialização e posicionamento

Iniciar uma instância OCI Compute exige decisões entre computação, rede, armazenamento e identidade. Ao criar uma instância via Console, CLI ou Terraform, você especifica:

- **Compartimento e posicionamento**: O compartimento que armazena o recurso da instância, o **availability domain** (AD) e, opcionalmente, um **fault domain** (FD) dentro desse AD. Cada availability domain contém três fault domains que separam hardware físico, energia e rede para reduzir falhas correlacionadas.
- **Imagem e shape**: A imagem de plataforma, imagem personalizada ou do Marketplace para o sistema operacional, combinada com um shape VM ou bare metal compatível.
- **Rede (VCN, sub-rede e VNIC)**: A Virtual Cloud Network e a sub-rede de destino. Sub-redes públicas permitem atribuir um endereço IPv4 público efêmero ou reservado à VNIC primária, enquanto sub-redes privadas restringem a instância apenas a endereços IP privados.
- **Chaves SSH e script de inicialização**: Uma ou mais chaves SSH públicas para acesso Linux, além de `user_data` opcional (script cloud-init) executado na primeira inicialização.

Os nomes de usuário padrão de login SSH dependem da imagem de plataforma selecionada. Em imagens de plataforma OCI baseadas em Oracle Linux e CentOS, o usuário privilegiado padrão é **`opc`**. Em imagens de plataforma Canonical Ubuntu, o usuário padrão é **`ubuntu`**. Conectar diretamente como `root` falha nas imagens Linux padrão da OCI porque o login SSH como root é desabilitado por padrão; você conecta como `opc` ou `ubuntu` e eleva privilégios com `sudo`.

## Volumes de inicialização e comportamento na terminação

Toda instância OCI Compute inicializa a partir de um **boot volume** remoto do serviço Block Volume (exceto configurações bare metal ou DenseIO usando modos de boot específicos, embora VMs padrão e instâncias bare metal usem boot volumes gerenciados). A OCI cria o boot volume automaticamente quando a instância é iniciada.

Várias regras operacionais aplicam-se a boot volumes:

- **Tamanho mínimo personalizado**: Se você especificar um tamanho personalizado de boot volume na inicialização, ele deve ter pelo menos o tamanho padrão da imagem ou **50 GB** para imagens Linux (**256 GB** para imagens Microsoft Windows), o que for maior.
- **Preservação na terminação**: Por padrão, encerrar uma instância de computação **preserva seu boot volume** junto com a configuração do sistema operacional e os dados locais. Para excluir o boot volume automaticamente quando a instância for encerrada, você deve marcar explicitamente a opção de excluir permanentemente o boot volume anexado durante a terminação.
- **Desanexação e recuperação**: Como os boot volumes existem de forma independente do ciclo de vida da instância de computação, você pode desanexar um boot volume de uma instância parada (ou encerrada) e anexá-lo como volume de dados secundário a uma instância de recuperação íntegra. Isso permite que administradores corrijam entradas quebradas em `/etc/fstab`, configurações SSH corrompidas ou scripts de rede mal configurados sem perder dados.
- **Redimensionamento e clonagem**: Você pode expandir um boot volume online ou offline (e então estender a partição e o sistema de arquivos no sistema operacional convidado), ou cloná-lo para iniciar uma nova instância com um disco de sistema operacional idêntico.

:::warning Volumes de inicialização órfãos após testes automatizados
Como a OCI preserva boot volumes por padrão quando uma instância é encerrada, scripts de automação que criam e encerram instâncias efêmeras de teste sem passar `--preserve-boot-volume false` acumulam boot volumes órfãos que continuam consumindo cota e gerando custos de armazenamento.
:::

## Cloud-init e Instance Metadata Service v2 (IMDSv2)

Na inicialização, você pode passar scripts de startup ou diretivas de configuração usando o campo de metadados `user_data`, que o **cloud-init** executa durante o boot inicial em instâncias Linux (ou Cloudbase-Init no Windows). Usos comuns incluem instalar pacotes, gravar arquivos de configuração, montar sistemas de arquivos ou registrar o host em um serviço de gerenciamento. Evite colocar segredos de longo prazo ou senhas estáticas dentro de `user_data`, pois qualquer processo local dentro do sistema operacional convidado consegue ler os metadados da instância.

Dentro de uma instância em execução, softwares e scripts de diagnóstico consultam atributos da instância por meio do **Instance Metadata Service (IMDS)** no endereço IPv4 link-local `169.254.169.254` (ou `fd00:c1::a9fe:a9fe` em VNICs somente IPv6). A OCI impõe regras de segurança **IMDSv2** nos endpoints `/opc/v2/`:

- **Cabeçalho de autorização obrigatório**: Toda requisição para `/opc/v2/` deve incluir `-H "Authorization: Bearer Oracle"`. Requisições sem esse cabeçalho são rejeitadas.
- **Sem cabeçalhos de encaminhamento de proxy**: Requisições contendo cabeçalhos como `X-Forwarded-For`, `Forwarded` ou `X-Forwarded-Host` são negadas para evitar server-side request forgery (SSRF) via proxies reversos.
- **Descontinuação da v1 legada**: Os endpoints legados `/opc/v1/` ficam desabilitados em instâncias modernas e retornam `404 Not Found` quando o IMDSv1 está desativado.

| Endpoint IMDSv2 | Informação retornada |
|---|---|
| `http://169.254.169.254/opc/v2/instance/` | OCID da instância, OCID do compartimento, AD, fault domain, região, shape e estado |
| `http://169.254.169.254/opc/v2/instance/metadata/` | Pares chave-valor de metadados personalizados e `ssh_authorized_keys` |
| `http://169.254.169.254/opc/v2/vnics/` | IDs das VNICs anexadas, IPs privados, endereços MAC e OCIDs de sub-rede |
| `http://169.254.169.254/opc/v2/identity/` | Certificado X.509 de identidade da instância e cadeia intermediária de CA |

## Gerenciando chaves SSH e conectando com segurança

Quando você inicia uma instância Linux, fornece uma ou mais chaves SSH públicas (`.pub`). A OCI injeta essas chaves em `/home/opc/.ssh/authorized_keys` (ou `/home/ubuntu/.ssh/authorized_keys` no Ubuntu) durante o boot inicial. Se um membro da equipe rotacionar chaves ou deixar o projeto após a inicialização, atualizar o campo de metadados `ssh_authorized_keys` em uma instância em execução **não** sobrescreve automaticamente `~/.ssh/authorized_keys` em um disco já provisionado, a menos que um agente ou script de configuração busque alterações de metadados. Em vez disso, um administrador conecta com uma chave válida existente (ou via **Oracle Cloud Agent** / **OCI Bastion** / console serial) para atualizar `~/.ssh/authorized_keys` diretamente.

Para instâncias posicionadas em **sub-redes privadas** sem endereço IP público, conecte através de:

1. **Serviço OCI Bastion**: Cria sessões SSH com tempo limitado e autenticadas por IAM para instâncias privadas usando o plugin Bastion no Oracle Cloud Agent (sem VM bastion pública para aplicar patches). Você cria um recurso Bastion na VCN da sub-rede privada, inicia uma sessão SSH gerenciada ou de port-forwarding para um OCID de instância de destino e conecta com um comando SSH gerado usando uma chave de sessão de curta duração.
2. **Site-to-Site VPN ou FastConnect**: Conecta da sua rede corporativa diretamente ao IP privado da instância sobre roteamento privado via um Dynamic Routing Gateway (DRG).
3. **Instance Console Connection (Serial Console)**: Fornece acesso fora de banda ao console serial via autenticação por chave SSH quando regras de rede ou firewall no sistema convidado bloqueiam o SSH padrão. Após criar uma conexão de console na página de detalhes da instância, você estabelece um túnel SSH para o endpoint regional de console para visualizar mensagens de boot, entrar em modo de recuperação single-user ou corrigir regras quebradas de `iptables` ou `firewalld`.

## Inspecionando logs do cloud-init e reparando falhas de boot

Quando um script de inicialização em `user_data` falha ao instalar um pacote ou registrar o nó, inspecione os logs do sistema convidado antes de remover a instância. Em imagens Oracle Linux e Ubuntu, o cloud-init grava seu log de execução em `/var/log/cloud-init-output.log` e o status detalhado dos estágios em `/var/log/cloud-init.log`. Comparar esses logs com o `user_data` decodificado de base64 retornado pelo IMDSv2 ou `oci compute instance get` revela rapidamente erros de sintaxe, falta de resolução DNS ou saída bloqueada para repositórios yum ou apt.

Se um parâmetro de kernel incorreto, um `/etc/fstab` corrompido ou um firewall bloqueado impedir completamente a inicialização do SSH, siga o fluxo de recuperação de boot volume da OCI:

1. Pare a instância com problema no Console ou via `oci compute instance action --action SOFTSTOP`.
2. Desanexe seu boot volume da instância parada.
3. Anexe esse boot volume como volume de dados **paravirtualized** ou **iSCSI** a uma instância de recuperação Linux íntegra no mesmo availability domain.
4. Monte a partição raiz na instância de recuperação, repare `/etc/fstab` ou `/home/opc/.ssh/authorized_keys`, desmonte de forma limpa, desanexe o volume e reanexe-o como boot volume na instância original antes de iniciá-la novamente.

```bash
# Criar uma instância com user-data cloud-init e um boot volume de 100 GB
oci compute instance launch \
  --compartment-id ocid1.compartment.oc1..appprod \
  --availability-domain "Uocm:PHX-AD-1" \
  --shape "VM.Standard.E5.Flex" \
  --shape-config '{"ocpus":2,"memoryInGBs":16}' \
  --image-id ocid1.image.oc1.phx.exampleol9 \
  --subnet-id ocid1.subnet.oc1.phx.examplepriv \
  --assign-public-ip false \
  --boot-volume-size-in-gbs 100 \
  --ssh-authorized-keys-file ~/.ssh/id_ed25519.pub \
  --user-data-file ./bootstrap.yaml
```

## Verificação prática de CLI e metadados

Use o laboratório somente leitura abaixo para praticar a sequência exata usada durante um incidente de acesso ou bootstrap: listar instâncias no compartimento da aplicação, inspecionar o shape e o estado de ciclo de vida de uma instância específica e consultar o IMDSv2 de dentro do host convidado.

```oca-lab
{
  "id": "oci-l-1-1b-instance-metadata-terminal",
  "type": "terminal",
  "title": "Inspecionar uma instância OCI Compute e consultar o IMDSv2",
  "prompt": "Execute verificações somente leitura na OCI CLI para identificar a instância privada de aplicação, inspecionar seus detalhes e consultar o IMDSv2 de dentro do host simulado.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "promptText": "oci-admin@lab:~$",
  "hostTitle": "OCI CLI e Shell Convidado (cenário somente leitura)",
  "envBadge": "Ambiente local simulado",
  "welcome": "Sessão de diagnóstico somente leitura para o compartimento ocid1.compartment.oc1..appprod. Nenhuma chamada real à API da OCI é feita.",
  "helpText": "Complete cada etapa em ordem: liste as instâncias no compartimento, obtenha o registro da instância app-node-01 e depois consulte o IMDSv2 usando o cabeçalho Oracle obrigatório.",
  "commands": {
    "curl -sS http://169.254.169.254/opc/v2/instance/": "HTTP 401 Unauthorized: Missing Authorization: Bearer Oracle header for IMDSv2.",
    "curl -sS -H \"Authorization: Bearer Oracle\" http://169.254.169.254/opc/v1/instance/": "HTTP 404 Not Found: Legacy IMDSv1 endpoint is disabled on this instance."
  },
  "tasks": [
    {
      "id": "oci-list-instances",
      "prompt": "Tarefa 1: Liste todas as instâncias de computação no compartimento ocid1.compartment.oc1..appprod.",
      "hint": "oci compute instance list --compartment-id ocid1.compartment.oc1..appprod",
      "accept": [
        "^oci\\s+compute\\s+instance\\s+list\\s+(--compartment-id|-c)\\s+ocid1\\.compartment\\.oc1\\.\\.appprod(\\s+--all|\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"availability-domain\": \"Uocm:PHX-AD-1\",\n      \"display-name\": \"app-node-01\",\n      \"fault-domain\": \"FAULT-DOMAIN-2\",\n      \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n      \"lifecycle-state\": \"RUNNING\",\n      \"shape\": \"VM.Standard.E5.Flex\"\n    }\n  ]\n}",
      "success": "A lista de instâncias confirma que app-node-01 está em estado RUNNING no AD-1, FAULT-DOMAIN-2, usando VM.Standard.E5.Flex.",
      "diagnostics": [
        {
          "match": "^oci\\s+compute\\s+instance\\s+list$",
          "why": "oci compute instance list exige --compartment-id (ou -c) especificando ocid1.compartment.oc1..appprod."
        },
        {
          "match": "^oci\\s+compute\\s+instance\\s+get",
          "why": "Comece listando as instâncias no compartimento para confirmar o OCID da instância antes de chamar get."
        }
      ]
    },
    {
      "id": "oci-get-instance",
      "prompt": "Tarefa 2: Recupere os detalhes completos de configuração da instância ocid1.instance.oc1.phx.appnode01.",
      "hint": "oci compute instance get --instance-id ocid1.instance.oc1.phx.appnode01",
      "accept": [
        "^oci\\s+compute\\s+instance\\s+get\\s+--instance-id\\s+ocid1\\.instance\\.oc1\\.phx\\.appnode01(\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": {\n    \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n    \"display-name\": \"app-node-01\",\n    \"lifecycle-state\": \"RUNNING\",\n    \"shape\": \"VM.Standard.E5.Flex\",\n    \"shape-config\": {\"ocpus\": 2.0, \"memory-in-gbs\": 16.0},\n    \"metadata\": {\"user_data\": \"I2Nsb3VkLWNvbmZpZw==\"}\n  }\n}",
      "success": "O registro da instância confirma 2 OCPUs, 16 GB de RAM e user_data codificado em base64 anexado na inicialização.",
      "diagnostics": [
        {
          "match": "^oci\\s+compute\\s+instance\\s+get$",
          "why": "Informe --instance-id ocid1.instance.oc1.phx.appnode01 para recuperar o registro específico da instância."
        }
      ]
    },
    {
      "id": "oci-imds-v2-check",
      "prompt": "Tarefa 3: Consulte o endpoint de metadados de instância IMDSv2 de dentro do host convidado com o cabeçalho Bearer obrigatório.",
      "hint": "curl -H \"Authorization: Bearer Oracle\" -L http://169.254.169.254/opc/v2/instance/",
      "accept": [
        "^curl\\s+.*-H\\s+[\"']Authorization:\\s*Bearer\\s+Oracle[\"'].*http://169\\.254\\.169\\.254/opc/v2/instance/?$",
        "^curl\\s+.*http://169\\.254\\.169\\.254/opc/v2/instance/?.*-H\\s+[\"']Authorization:\\s*Bearer\\s+Oracle[\"'].*$"
      ],
      "output": "{\n  \"availabilityDomain\": \"Uocm:PHX-AD-1\",\n  \"faultDomain\": \"FAULT-DOMAIN-2\",\n  \"compartmentId\": \"ocid1.compartment.oc1..appprod\",\n  \"displayName\": \"app-node-01\",\n  \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n  \"region\": \"phx\",\n  \"shape\": \"VM.Standard.E5.Flex\",\n  \"state\": \"Running\"\n}",
      "success": "O IMDSv2 retornou a identidade verificada da instância e os metadados de posicionamento usando o cabeçalho de autorização obrigatório Bearer Oracle.",
      "diagnostics": [
        {
          "match": "169\\.254\\.169\\.254/opc/v1",
          "why": "Use /opc/v2/instance/ em vez do caminho legado /opc/v1, que está desabilitado em instâncias com IMDSv2 obrigatório."
        },
        {
          "match": "^curl\\s+.*169\\.254\\.169\\.254",
          "why": "O IMDSv2 rejeita requisições sem -H \"Authorization: Bearer Oracle\"."
        }
      ]
    }
  ]
}
```

:::exam-lens Verificações de boot volume e metadados na prova
Na `1Z0-1072-26`, espere questões que testam três comportamentos práticos em conjunto: `Authorization: Bearer Oracle` em `169.254.169.254/opc/v2/` para consulta de metadados, o usuário padrão de login `opc` ou `ubuntu` via SSH ou Bastion, e a desanexação de um boot volume preservado para reparar um disco de sistema operacional mal configurado em uma instância de recuperação.
:::
