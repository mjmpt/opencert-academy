---
id: oci-l-2.1
exam: oracle-1z0-1072-26
lang: pt-br
title: "VCNs, Subnets, dimensionamento CIDR e IPs reservados"
summary: "Projete Virtual Cloud Networks, dimensione blocos CIDR IPv4, escolha entre subnets regionais ou específicas de AD e públicas ou privadas, e considere os três endereços reservados por subnet na OCI."
---

:::brief Redesenho da VCN do portal hospitalar
Um grupo regional de clínicas está migrando um portal de prontuário eletrônico para a Oracle Cloud Infrastructure em `us-ashburn-1`. A implantação de teste anterior colocou todos os nós de computação em uma única subnet pública `/24` específica de AD, sem espaço para failover multi-AD e expondo interfaces de banco de dados à atribuição de IP público. Antes que a janela de virada para produção abra no domingo, você deve segmentar a VCN em subnets regionais públicas e privadas sem sobreposição e verificar a capacidade exata de endereços para uma camada de aplicação `/26`.
:::

## Arquitetura de VCN e planejamento de blocos CIDR

Uma **Virtual Cloud Network (VCN)** é uma rede privada personalizável e definida por software que reside dentro de uma única região da OCI. Ao criar uma VCN, você atribui um ou mais blocos Classless Inter-Domain Routing (CIDR) IPv4 contíguos e pode, opcionalmente, habilitar IPv6. A OCI suporta blocos CIDR IPv4 de VCN dimensionados de `/16` (65.536 endereços) até `/30` (4 endereços). Embora a OCI permita atribuir espaço IPv4 público caso você seja o titular, a prática padrão utiliza faixas privadas RFC 1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`).

Nunca reutilize faixas CIDR entre VCNs ou redes on-premises que possam vir a se conectar no futuro. Um bloco CIDR sobreposto funciona enquanto a VCN permanece isolada, mas quebra o roteamento quando você adiciona posteriormente um Dynamic Routing Gateway, um Local Peering Gateway ou uma Site-to-Site VPN. Documente um plano de alocação de endereços entre regiões, ambientes e sites on-premises antes de iniciar a primeira instância.

Você pode anexar vários blocos CIDR sem sobreposição a uma única VCN, e pode adicionar ou modificar blocos CIDR após a criação quando as cargas de trabalho ultrapassarem a faixa inicial. Cada VCN também inclui três recursos padrão criados automaticamente:

- **Default Route Table**: inicialmente não contém regras de rota até que você adicione gateways e CIDRs de destino.
- **Default Security List**: inclui regras stateful iniciais permitindo SSH de entrada (porta TCP 22), tráfego ICMP específico e todo tráfego de saída.
- **Default DHCP Options**: fornece configuração de DNS (`Internet and VCN Resolver` por padrão) para instâncias na VCN.

:::warning Evite modificar objetos padrão da VCN para camadas de produção
Mantenha a Default Route Table e a Default Security List intactas ou bloqueadas, e crie route tables e controles de segurança dedicados por camada de subnet. Modificar a security list padrão para abrir uma porta de aplicação afeta todas as subnets que esquecerem de especificar uma security list personalizada.
:::

## Subnets regionais vs específicas de AD e acesso público vs privado

Dentro de uma VCN, você recorta **subnets** usando subconjuntos sem sobreposição dos blocos CIDR da VCN. Cada VNIC de instância Compute, Load Balancer ou sistema de banco de dados reside dentro de uma subnet específica e recebe um endereço IP da faixa dessa subnet. Duas escolhas arquiteturais definem toda subnet na OCI: **escopo geográfico** e **tipo de acesso**.

| Propriedade da subnet | Opção A | Opção B | Impacto operacional |
|---|---|---|---|
| Escopo geográfico | **Regional** (recomendado) | **Específica de AD** | Subnets regionais abrangem todos os Availability Domains na região para que instâncias façam failover entre ADs dentro de uma mesma subnet; subnets específicas de AD restringem recursos a um único AD. |
| Tipo de acesso | **Subnet pública** | **Subnet privada** | Subnets públicas permitem que VNICs possuam endereços IP públicos; subnets privadas proíbem a atribuição de IP público em qualquer VNIC (`prohibitPublicIpOnVnic: true`). |
| Alcance à internet | Subnet pública + IGW | Subnet privada + NAT GW | Uma subnet pública ainda não alcança a internet sem um Internet Gateway e regra de rota; subnets privadas usam um NAT Gateway apenas para saída. |
| Imutabilidade do CIDR da subnet | Dimensionado antecipadamente | Expandido via nova subnet | Não é possível redimensionar o bloco CIDR IPv4 de uma subnet existente após a criação, portanto deixe folga de endereços ou crie uma subnet adicional. |

Em regiões multi-AD, a Oracle recomenda **subnets regionais** para praticamente todas as cargas de trabalho. Com uma subnet regional, um único bloco CIDR suporta servidores web no Availability Domain 1, Availability Domain 2 e Availability Domain 3, e todos os três compartilham a mesma route table e as mesmas security lists da subnet. Não é possível converter uma subnet específica de AD existente em uma subnet regional posteriormente.

Lembre-se de que o status **público vs privado** da subnet é uma propriedade definida no momento da criação que controla se as VNICs dentro daquela subnet podem receber endereços IP públicos. Tornar uma subnet pública não expõe automaticamente as instâncias à internet; o tráfego ainda exige um IP público na VNIC, uma entrada na route table apontando para um Internet Gateway e regras de segurança permitindo o fluxo. Por outro lado, se uma subnet for privada, a OCI bloqueia qualquer tentativa de atribuir um IP público a qualquer VNIC dentro dela, impondo defesa em profundidade para camadas de banco de dados e de aplicação interna.

## Endereços IP reservados da OCI e cálculo de CIDR

Toda subnet IPv4 na OCI reserva **três endereços IP** para funções internas de rede. Como a OCI reserva três endereços por subnet em vez de dois (rede com broadcast tradicional) ou cinco (algumas outras nuvens), questões de prova testam com frequência a contagem exata de hosts utilizáveis.

1. **Primeiro endereço IP** (por exemplo, `.0` em `/24` ou `/26`): reservado como o **endereço de rede**.
2. **Segundo endereço IP** (por exemplo, `.1` em `/24` ou `/26`): reservado como o **endereço de default gateway** da subnet.
3. **Último endereço IP** (por exemplo, `.255` em `/24` ou `.63` em `/26`): reservado como o **endereço de broadcast da rede**.

Os endereços restantes são atribuíveis a IPs privados de VNICs, load balancers e endpoints gerenciados. Para calcular os endereços IPv4 atribuíveis em qualquer subnet da OCI com prefixo `/n`, subtraia 3 de `2^(32-n)`.

| Máscara de subnet | Total de endereços IPv4 | Reservados pela OCI | IPs atribuíveis | Papel típico |
|---|---|---|---|---|
| `/24` | 256 | 3 | 253 | Camada grande de aplicação ou worker nodes Kubernetes |
| `/26` | 64 | 3 | 61 | Camada regional de banco de dados ou DMZ de porte médio |
| `/28` | 16 | 3 | 13 | Subnet pequena de Load Balancer ou bastion |
| `/30` | 4 | 3 | 1 | Subnet mínima ponto a ponto ou de endpoint único |

Analise `10.20.4.0/26` passo a passo. Um prefixo `/26` deixa 6 bits de host (`32-26`), o que produz `2^6 = 64` endereços totais de `10.20.4.0` até `10.20.4.63`. A OCI reserva `10.20.4.0` (rede), `10.20.4.1` (default gateway) e `10.20.4.63` (broadcast). Subtrair esses 3 endereços reservados deixa **61 endereços IP atribuíveis**, começando em `10.20.4.2` e terminando em `10.20.4.62`.

:::predict Uma subnet usa o CIDR `10.20.4.128/28` na OCI. Quantos endereços IP atribuíveis ela fornece e qual é o primeiro IP utilizável?
Um bloco `/28` possui 4 bits de host (`32-28`), gerando `2^4 = 16` endereços totais de `.128` até `.143`. A OCI reserva `.128` (rede), `.129` (default gateway) e `.143` (broadcast), deixando 13 endereços IP atribuíveis (`16-3`) de `10.20.4.130` até `10.20.4.142`.
:::

## Laboratório interativo: verificação de capacidade da subnet /26 na OCI

Use o exercício abaixo para verificar a capacidade exata e os limites de hosts utilizáveis para a subnet de aplicação `/26` do portal da clínica (`10.20.4.0/26`). O cálculo reflete a regra de reserva de três endereços documentada em OCI VCN and Subnet Management.

```oca-lab
{
  "id": "oci-l-2-1-subnet-cidr",
  "type": "subnet",
  "title": "Calcular capacidade IPv4 utilizável em uma subnet /26 da OCI",
  "prompt": "A camada de aplicação hospitalar usa 10.20.4.0/26 como subnet regional na OCI. Determine a contagem de IPs atribuíveis e o primeiro e o último endereço utilizável.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "cidr": "10.20.4.0/26",
  "questions": [
    {
      "field": "usable",
      "label": "Endereços IPv4 atribuíveis",
      "answer": "61",
      "explain": "Uma subnet /26 contém 64 endereços totais (2^6). A OCI reserva 3 endereços por subnet, deixando 61 IPs atribuíveis."
    },
    {
      "field": "first",
      "label": "Primeiro endereço IPv4 atribuível",
      "answer": "10.20.4.2",
      "explain": "A OCI reserva o primeiro endereço (10.20.4.0) para a rede e o segundo endereço (10.20.4.1) para o default gateway."
    },
    {
      "field": "last",
      "label": "Último endereço IPv4 atribuível",
      "answer": "10.20.4.62",
      "explain": "O bloco termina em 10.20.4.63, que a OCI reserva como endereço de broadcast, tornando 10.20.4.62 o último IP atribuível."
    }
  ]
}
```

## Provisionando VCNs e subnets via OCI CLI

Em implantações automatizadas, administradores criam VCNs e subnets regionais com rótulos DNS explícitos e restrições de IP público usando o namespace `oci network` da CLI. Observe como `--prohibit-public-ip-on-vnic true` impõe uma subnet privada, enquanto omitir `--availability-domain` cria uma subnet regional.

```bash
# Criar uma VCN regional com CIDR 10.20.0.0/16
oci network vcn create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name clinic-prod-vcn \
  --cidr-blocks '["10.20.0.0/16"]' \
  --dns-label clinicprod

# Criar uma subnet pública regional (prohibit-public-ip-on-vnic é false)
oci network subnet create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name web-public-subnet \
  --cidr-block 10.20.1.0/26 \
  --dns-label webpub \
  --prohibit-public-ip-on-vnic false

# Criar uma subnet privada regional para a camada de aplicação
oci network subnet create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name app-private-subnet \
  --cidr-block 10.20.4.0/26 \
  --dns-label apppriv \
  --prohibit-public-ip-on-vnic true
```

Quando os rótulos DNS estão habilitados tanto na VCN (`clinicprod`) quanto na subnet (`apppriv`), a OCI atribui FQDNs internos no formato `<hostname>.<subnet_dns_label>.<vcn_dns_label>.oraclevcn.com`. Rótulos DNS não podem exceder 15 caracteres alfanuméricos, devem começar com uma letra e não podem ser alterados depois de atribuídos.

Após criar uma VCN, confirme seus blocos CIDR e subnets antes de provisionar recursos de computação ou banco de dados:

```bash
oci network vcn list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table

oci network subnet list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --output table
```

Se uma VCN existente ficar sem espaço de endereços, você pode anexar um bloco CIDR secundário sem sobreposição com `oci network vcn add-vcn-cidr` sem recriar subnets existentes. Contudo, as subnets existentes mantêm seus limites CIDR originais, portanto a nova capacidade deve ser alocada em novas subnets recortadas a partir do bloco CIDR adicionado à VCN.

:::exam-lens O que o exame 1Z0-1072-26 cobra sobre VCNs e subnets
Espere questões de cenário sobre selecionar **subnets regionais** em vez de subnets específicas de AD para resiliência multi-AD, distinguir **subnets públicas vs privadas** (`prohibitPublicIpOnVnic`), prevenir **sobreposição de CIDR** entre VCNs e redes on-premises e calcular IPs utilizáveis usando a **regra de reserva de 3 endereços** da OCI (`.0`, `.1` e o último endereço de broadcast). Saiba também que CIDRs de subnets existentes não podem ser redimensionados após a criação, enquanto blocos CIDR adicionais sem sobreposição podem ser adicionados a uma VCN.
:::
