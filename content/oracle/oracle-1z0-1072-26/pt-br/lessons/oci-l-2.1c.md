---
id: oci-l-2.1c
exam: oracle-1z0-1072-26
lang: pt-br
title: "Route Tables da VCN e gateways principais"
summary: "Configure route tables de VCN com correspondência de prefixo mais longo e escolha entre Internet Gateway, NAT Gateway, Service Gateway e Dynamic Routing Gateway."
---

:::brief Aplicação em camada privada: patches de saída e backup no Object Storage
Uma plataforma de análise de seguros implanta load balancers web em uma subnet pública, workers em lote Python em uma subnet privada e backups noturnos de banco de dados direcionados ao OCI Object Storage. A política de segurança proíbe endereços IP públicos nas subnets de lote e banco de dados, proíbe o roteamento de backups do Object Storage pela internet pública e exige conectividade IP privada de volta ao data center da matriz corporativa. Escolher o gateway correto da OCI para a route table de cada subnet garante que o tráfego permaneça exatamente no caminho exigido pela política.
:::

## Como as route tables da VCN avaliam o tráfego

Cada subnet em uma VCN é associada a **exatamente uma VCN route table** (se você não selecionar uma tabela personalizada, ela herda a Default Route Table da VCN). Route tables determinam para onde os pacotes vão quando saem da VCN ou cruzam para outra rede; você **não** adiciona uma regra de rota para tráfego local entre subnets dentro da mesma VCN porque a OCI roteia o tráfego intra-VCN automaticamente.

Cada regra de rota contém um **bloco CIDR de destino** (ou um rótulo CIDR de serviço da Oracle Services Network para um Service Gateway) e um **destino** (gateway, LPG ou IP privado). Quando um pacote sai de uma VNIC em direção a um endereço fora da VCN, a OCI avalia a route table da subnet usando **correspondência de prefixo mais longo** (longest prefix match):

- Suponha que uma route table contenha tanto `0.0.0.0/0` apontando para um NAT Gateway quanto `10.50.0.0/16` apontando para um Dynamic Routing Gateway.
- Um pacote destinado a `10.50.12.40` corresponde a `10.50.0.0/16` porque `/16` é mais específico que `/0`.
- Um pacote destinado a `198.51.100.10` corresponde a `0.0.0.0/0` e sai pelo NAT Gateway.

As regras de rota aplicam-se apenas ao tráfego de saída que deixa a subnet rumo a destinos externos (além de route tables de entrada especiais anexadas a gateways para transit routing). Não é possível apontar duas regras conflitantes exatamente para o mesmo CIDR de destino dentro de uma única VCN route table.

## Escolhendo entre os quatro gateways principais da VCN

A OCI fornece quatro gateways principais na borda da VCN, cada um projetado para uma direção de tráfego e uma fronteira de confiança distintas.

| Gateway | Direção do tráfego | Tipo de subnet alvo | IP público exigido na instância? | Caso de uso principal |
|---|---|---|---|---|
| **Internet Gateway (IGW)** | Bidirecional (entrada e saída) | Subnet pública | Sim (IP público na VNIC) | Servidores web públicos, bastion hosts, load balancers públicos |
| **NAT Gateway** | Apenas saída (bloqueia entrada não solicitada) | Subnet privada | Não (usa IP público do NAT Gateway) | Atualizações de pacotes do SO, chamadas a APIs SaaS externas a partir de nós privados |
| **Service Gateway (SGW)** | Caminho privado para a Oracle Services Network | Subnet privada ou pública | Não | Acesso privado ao OCI Object Storage, Autonomous AI Database, Streaming |
| **Dynamic Routing Gateway (DRG)** | Roteamento privado/híbrido bidirecional | Subnet privada ou pública | Não | Site-to-Site VPN, FastConnect, Remote VCN Peering, trânsito multi-VCN |

### Internet Gateway (IGW)

Um **Internet Gateway** conecta a borda da VCN à internet pública para recursos que possuem endereços IP públicos em uma subnet pública. Uma VCN pode ter **apenas um Internet Gateway**. Você roteia `0.0.0.0/0` para o IGW na route table da subnet pública. Mesmo com uma rota para o IGW, uma instância nessa subnet pública não consegue enviar nem receber tráfego da internet a menos que sua VNIC possua um IP público efêmero ou reservado e as regras de segurança permitam as portas.

### NAT Gateway

Um **NAT Gateway** permite que instâncias em uma **subnet privada** (que não possuem IPs públicos) iniciem conexões de saída para a internet para patches de software, downloads de imagens de contêiner ou webhooks de terceiros, enquanto bloqueia quaisquer conexões de entrada não solicitadas vindas da internet. Por padrão, a OCI atribui um IP público efêmero ao NAT Gateway, ou você pode anexar um **IP público reservado** quando parceiros externos exigirem um endereço de saída previsível para allowlist de IP. Um NAT Gateway também inclui uma chave **Block Traffic** para que administradores possam pausar instantaneamente todo o acesso de saída à internet durante um incidente sem excluir regras de rota.

### Service Gateway (SGW)

Um **Service Gateway** oferece aos recursos da VCN acesso privado a serviços públicos da Oracle Cloud Infrastructure sem passar tráfego por um Internet Gateway nem atravessar a internet pública. Em sua route table, você seleciona um **Service CIDR Label** como destino em vez de um bloco CIDR numérico:

- **`OCI <region> Object Storage`**: roteia apenas tráfego do Object Storage pela malha de rede privada da Oracle.
- **`All <region> Services In Oracle Services Network`**: roteia tráfego para Object Storage, Autonomous AI Database, Container Registry e outros endpoints regionais da Oracle Services Network pela malha privada.

Usar `All <region> Services In Oracle Services Network` evita exfiltração de dados pela internet enquanto permite que instâncias privadas chamem APIs da OCI, baixem imagens do OCIR e enviem backups ao Object Storage. Como um Service Gateway também suporta uma **associação de route table** opcional no próprio gateway, você pode combiná-lo com transit routing para backups on-premises.

### Dynamic Routing Gateway (DRG)

Um **Dynamic Routing Gateway (DRG)** atua como um roteador virtual que conecta sua VCN a redes privadas externas. Diferentemente do IGW, do NAT Gateway e do Service Gateway (que residem dentro de uma única VCN), um DRG é um recurso regional autônomo anexado a uma ou mais VCNs. Você anexa um DRG para conectar:

- Redes on-premises via **Site-to-Site VPN** ou **FastConnect**.
- VCNs em outras regiões da OCI via **Remote Peering Connections (RPCs)**.
- Várias VCNs na mesma região para roteamento de trânsito hub-and-spoke.

:::warning Combinando NAT Gateway e Service Gateway na mesma route table privada
Se uma subnet privada tiver `0.0.0.0/0 -> NAT Gateway` e nenhuma regra de rota para Service Gateway, as conexões com o Object Storage ainda sairão para a internet pública através do NAT Gateway. Sempre adicione uma regra de rota explícita para `All <region> Services In Oracle Services Network -> Service Gateway` para que o tráfego de serviços Oracle permaneça no backbone privado da OCI.
:::

:::predict Uma subnet privada possui uma regra de rota `0.0.0.0/0 -> IGW`. Instâncias nessa subnet privada alcançarão a internet?
Não. Instâncias em uma subnet privada não podem receber endereços IP públicos, e um Internet Gateway exige que cada VNIC comunicante tenha um IP público. O acesso de saída à internet a partir de uma subnet privada requer um NAT Gateway.
:::

## Laboratório interativo: árvore de decisão para seleção de gateway

Percorra as decisões de seleção de gateway da plataforma de análise de seguros para verificar qual gateway da OCI corresponde a cada fluxo de tráfego.

```oca-lab
{
  "id": "oci-l-2-1c-gateway-decision",
  "type": "branch",
  "title": "Selecionar o gateway de VCN correto da OCI para cada carga de trabalho",
  "prompt": "Roteie cada requisito de tráfego na VCN de analytics para o gateway apropriado da OCI sem violar as fronteiras de segurança.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Chamado 1: Backups noturnos de banco de dados em uma subnet privada precisam enviar snapshots de 500 GB para o OCI Object Storage sem atravessar a internet pública. Qual gateway a route table privada deve apontar?",
      "choices": [
        {
          "label": "Service Gateway apontando para All <region> Services In Oracle Services Network (ou OCI <region> Object Storage)",
          "next": "step2",
          "verdict": "best",
          "outcome": "Caminho privado pelo backbone da Oracle selecionado",
          "explain": "Um Service Gateway mantém o tráfego do Object Storage dentro da malha de rede privada da Oracle sem exigir IPs públicos ou roteamento pela internet."
        },
        {
          "label": "NAT Gateway apontando para 0.0.0.0/0",
          "verdict": "avoid",
          "outcome": "Sai pela internet pública",
          "explain": "Um NAT Gateway envia tráfego pela internet pública até os endpoints públicos do Object Storage em vez de mantê-lo privado."
        },
        {
          "label": "Internet Gateway apontando para 0.0.0.0/0",
          "verdict": "avoid",
          "outcome": "Bloqueado em subnet privada",
          "explain": "VNICs de subnet privada não podem ter IPs públicos, portanto um Internet Gateway não consegue transportar seu tráfego."
        }
      ]
    },
    "step2": {
      "prompt": "Chamado 2: Workers em lote Python privados precisam de acesso HTTPS de saída para baixar pacotes de um repositório externo de fabricante, com zero conexões de entrada não solicitadas permitidas. Qual gateway se aplica?",
      "choices": [
        {
          "label": "NAT Gateway com 0.0.0.0/0 na route table da subnet privada",
          "next": "step3",
          "verdict": "best",
          "outcome": "Acesso à internet apenas de saída configurado",
          "explain": "Um NAT Gateway permite que recursos em subnet privada iniciem conexões de saída enquanto bloqueia tráfego de internet de entrada não solicitado."
        },
        {
          "label": "Service Gateway apontando para Object Storage",
          "verdict": "avoid",
          "outcome": "Alcança apenas serviços da Oracle",
          "explain": "Um Service Gateway alcança apenas endpoints da Oracle Services Network, não repositórios externos de terceiros na internet."
        }
      ]
    },
    "step3": {
      "prompt": "Chamado 3: Painéis internos de risco na subnet privada precisam trocar tráfego com servidores no data center corporativo on-premises (192.168.0.0/16) por um túnel criptografado. Qual gateway pertence à route table?",
      "choices": [
        {
          "label": "Dynamic Routing Gateway (DRG) apontando para 192.168.0.0/16",
          "verdict": "best",
          "outcome": "Roteamento privado híbrido habilitado",
          "explain": "Um DRG termina conexões Site-to-Site VPN e FastConnect para tráfego híbrido privado entre VCNs da OCI e redes on-premises."
        },
        {
          "label": "Local Peering Gateway (LPG)",
          "verdict": "avoid",
          "outcome": "Apenas VCN para VCN na mesma região",
          "explain": "Um LPG conecta apenas duas VCNs na mesma região da OCI e não termina enlaces VPN ou FastConnect on-premises."
        }
      ]
    }
  }
}
```

## Criando gateways e route tables com a OCI CLI

Crie os gateways dentro da VCN, consulte o OCID regional do serviço para o Service Gateway e associe as regras de rota em route tables públicas e privadas separadas.

```bash
# 1. Criar um Internet Gateway para a subnet pública
oci network internet-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-igw \
  --is-enabled true

# 2. Criar um NAT Gateway para aplicação de patches de saída privados
oci network nat-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-natgw

# 3. Descobrir os rótulos CIDR da Oracle Services Network disponíveis na região
oci network service list --all --output table

# 4. Criar um Service Gateway usando o OCID de All Services do passo 3
oci network service-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-sgw \
  --services '[{"serviceId":"ocid1.service.oc1.iad.exampleallservices"}]'

# 5. Criar uma route table privada combinando NAT GW, Service GW e DRG
oci network route-table create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name app-private-rt \
  --route-rules '[
    {"destination":"0.0.0.0/0","destinationType":"CIDR_BLOCK","networkEntityId":"ocid1.natgateway.oc1.iad.example"},
    {"destination":"all-iad-services-in-oracle-services-network","destinationType":"SERVICE_CIDR_BLOCK","networkEntityId":"ocid1.servicegateway.oc1.iad.example"},
    {"destination":"192.168.0.0/16","destinationType":"CIDR_BLOCK","networkEntityId":"ocid1.drg.oc1.iad.example"}
  ]'
```

Observe os dois valores de `destinationType` no JSON da route table: `CIDR_BLOCK` para prefixos IPv4 (IGW, NAT Gateway, DRG, LPG, IP privado) e `SERVICE_CIDR_BLOCK` para regras de Service Gateway. Após atualizar uma route table, associe-a à subnet de destino (`oci network subnet update --rt-id <route-table-ocid>`).

:::exam-lens O que o exame 1Z0-1072-26 cobra sobre route tables e gateways
Conheça o mapeamento exato entre tipo de subnet, gateway e direção do tráfego: **IGW** para acesso bidirecional em subnet pública, **NAT Gateway** para acesso à internet apenas de saída em subnet privada, **Service Gateway** para acesso privado à Oracle Services Network (como o Object Storage) sem exposição à internet e **DRG** para VPN/FastConnect on-premises e peering remoto. Sempre verifique a correspondência de prefixo mais longo quando várias regras CIDR se sobrepuserem em uma única route table.
:::
