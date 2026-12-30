---
id: oci-l-2.2b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Conectividade Híbrida com Site-to-Site VPN e FastConnect"
summary: "Conecte data centers on-premises à OCI usando túneis IPSec redundantes de Site-to-Site VPN ou circuitos virtuais dedicados de peering privado e público do FastConnect."
---
:::brief Migração de Data Center Híbrido sem Exposição à Internet Pública
Uma empresa de manufatura precisa migrar servidores de aplicação ERP para a OCI mantendo os bancos de dados MES da planta industrial on-premises (`172.24.0.0/16`). A conformidade de segurança exige largura de banda previsível e de baixa latência que nunca atravesse a internet pública para o tráfego de produção, além de um caminho de backup criptografado pela internet caso o circuito de fibra principal falhe. Combinar OCI FastConnect com Site-to-Site VPN em um Dynamic Routing Gateway compartilhado atende às metas de disponibilidade e segurança.
:::

## Arquitetura do Site-to-Site VPN e túneis redundantes

O **OCI Site-to-Site VPN** estabelece um túnel IPSec criptografado pela internet pública entre o roteador ou firewall on-premises e um **Dynamic Routing Gateway (DRG)** da OCI. Toda conexão IPSec consiste em três objetos principais na OCI:

1. **DRG**: o roteador virtual no lado da nuvem anexado à sua VCN (ou a várias VCNs).
2. **Customer-Premises Equipment (CPE)**: um objeto lógico da OCI que armazena o endereço IP público e metadados opcionais de fabricante/shape do seu dispositivo VPN on-premises.
3. **IPSec Connection**: vincula o CPE ao DRG e provisiona automaticamente **dois túneis IPSec redundantes** terminados em headends VPN distintos da Oracle em fault domains ou availability domains separados.

Para cada túnel, você configura um segredo compartilhado (pre-shared key), a versão de IKE (`IKEv1` ou `IKEv2`) e o modo de roteamento:

- **Roteamento dinâmico BGP**: troca prefixos CIDR da VCN e on-premises automaticamente via BGP usando ASNs privados (`16500` ou o padrão `31898` da Oracle conforme a configuração, pareado com o ASN on-premises) e IPs de peering BGP `/30` ou `/31` dentro do túnel. O BGP detecta túneis inativos rapidamente e realiza failover automático.
- **Roteamento estático**: especifica manualmente os prefixos CIDR on-premises na conexão IPSec sem executar BGP no CPE.
- **Baseado em políticas vs baseado em rotas**: a Oracle recomenda VPNs baseadas em rotas (usando domínios de criptografia `0.0.0.0/0` com rotas BGP ou estáticas) em vez do modelo legado baseado em políticas com múltiplas associações de segurança phase-2.

Quando o CPE estiver atrás de um dispositivo NAT on-premises, habilite NAT Traversal (**NAT-T**, porta UDP 4500) juntamente com IKE (porta UDP 500) e ESP (protocolo IP 50).

## Conectividade privada dedicada com FastConnect

O **OCI FastConnect** fornece uma conexão de rede dedicada, privada, de alta largura de banda e baixa latência entre sua rede on-premises e a OCI sem atravessar a internet pública. O FastConnect termina em um **DRG** para conectividade com VCNs ou diretamente na borda da rede de serviços públicos da Oracle.

| Atributo | Site-to-Site VPN | FastConnect |
|---|---|---|
| Caminho de transporte | Internet pública (criptografado via IPSec) | Circuito físico privado dedicado (sem criptografia por padrão; MACsec ou VPN sobre FastConnect opcionais) |
| Largura de banda típica | Até várias centenas de Mbps por túnel | Velocidades dedicadas de porta de alta capacidade (por exemplo, 1 Gbps, 10 Gbps, 100 Gbps, 400 Gbps) |
| Consistência de latência | Sujeita a jitter de roteamento na internet | Latência baixa previsível com opções de SLA |
| Velocidade de provisionamento | Minutos via Console ou CLI | Dias a semanas dependendo de cross-connects com parceiro ou operadora |
| Protocolo de roteamento | BGP ou roteamento estático | BGP obrigatório |
| Tipos de peering | Tráfego privado de VCN via DRG | **Private peering** (VCNs via DRG) e **Public peering** (serviços públicos da OCI) |

### Modelos de conexão do FastConnect

A Oracle oferece suporte a três modelos físicos para alcançar um ponto de presença do OCI FastConnect:

1. **Oracle FastConnect Partner**: conecte-se por meio de um provedor de rede ou cloud exchange parceiro da Oracle (como Megaport ou Equinix) que já possui circuitos até a OCI.
2. **Third-Party Network Carrier**: contrate um circuito dedicado de uma operadora de telecomunicações que se estenda até uma instalação do OCI FastConnect.
3. **Colocation with Oracle**: se o seu equipamento estiver no mesmo data center de colocation de um ponto OCI FastConnect, solicite um cross-connect físico direto (Letter of Authorization) até a gaiola da Oracle.

### Virtual circuits de private peering vs public peering

Assim que a conexão física ou o circuito de parceiro estiver pronto, você provisiona um ou mais **Virtual Circuits** sobre ele:

- **Private Peering Virtual Circuit**: conecta a um **DRG** para que servidores on-premises alcancem endereços IPv4/IPv6 privados dentro das suas VCNs usando BGP. Você configura endereços de peering BGP privados `/30` ou `/31` e seu ASN BGP on-premises.
- **Public Peering Virtual Circuit**: conecta redes on-premises a **serviços públicos da OCI** (como Object Storage, endpoints públicos do Autonomous AI Database ou APIs da OCI) pela fibra dedicada do FastConnect em vez da internet pública. O public peering **não** se anexa a um DRG ou a uma VCN; em vez disso, você anuncia seus prefixos IPv4 públicos próprios via BGP, e a Oracle verifica a titularidade antes de anunciar de volta os prefixos dos serviços públicos da OCI.

:::warning O FastConnect é privado, mas não é criptografado por padrão
O FastConnect trafega por circuitos privados dedicados em vez da internet pública, portanto o tráfego fica isolado do roteamento público, mas não recebe criptografia IPSec automaticamente. Quando a conformidade exigir criptografia no enlace, habilite MACsec em portas físicas compatíveis ou execute IPSec Site-to-Site VPN sobre um virtual circuit de FastConnect Public Peering (ou dentro do private peering).
:::

## MTU do FastConnect, ajustes de BGP e verificação operacional

Antes de migrar tráfego de produção para o FastConnect ou Site-to-Site VPN, valide as características do caminho de Camada 3 e o comportamento de anúncio BGP:

- **MTU e MSS clamping**: o FastConnect oferece suporte ao MTU padrão de 1500 bytes (e jumbo frames de 9000 bytes em configurações compatíveis de private peering quando a infraestrutura ponta a ponta suportar). O encapsulamento IPSec do Site-to-Site VPN adiciona sobrecarga de cabeçalho, portanto mantenha ICMP Type 3 Code 4 (Fragmentation Needed) permitido e configure TCP MSS clamping (normalmente em torno de 1387 bytes ou menos, dependendo da sobrecarga da cifra) no CPE para evitar descarte silencioso de pacotes grandes.
- **ASN BGP e limites de prefixo**: o ASN BGP padrão do DRG da OCI é `31898` para regiões comerciais. Certifique-se de que seu roteador on-premises não anuncie `0.0.0.0/0` sem intenção, a menos que planeje deliberadamente forçar todo o tráfego de saída para a internet pelos firewalls on-premises, e verifique se as VCN subnet route tables encaminham os CIDRs on-premises para o DRG.
- **Verificação de túneis**: mesmo quando apenas o Tunnel 1 carrega tráfego ativo, verifique se ambos os túneis IPSec reportam `UP` e o BGP está em `ESTABLISHED` no OCI Console ou na CLI antes de encerrar sua janela de manutenção. Se o firewall on-premises realizar checagens de caminho assimétrico, configure preferências de rota idênticas ou métricas BGP ativo-passivo (AS-path prepending) para que o tráfego de retorno siga o túnel esperado.

## Projetando failover híbrido redundante

Um único circuito FastConnect ou um único túnel VPN cria um ponto único de falha. Para cargas de trabalho de produção, siga as diretrizes de redundância da Oracle:

- **Circuitos FastConnect duplos**: termine dois virtual circuits em **locais de FastConnect distintos** ou em roteadores físicos/parceiros separados sempre que disponível, usando BGP local preference ou AS-path prepending para controlar tráfego ativo/ativo ou ativo/passivo.
- **FastConnect + backup Site-to-Site VPN**: anexe tanto o private peering do FastConnect quanto uma conexão IPSec de Site-to-Site VPN ao **mesmo DRG**. Como o BGP no FastConnect e o BGP no Site-to-Site VPN anunciam o mesmo CIDR on-premises, o FastConnect vence naturalmente quando está saudável (ou por meio de AS path mais curto / maior preferência), e o tráfego faz failover automático para os túneis IPSec criptografados se o link do FastConnect cair.

:::predict Uma empresa precisa fazer backup diário de 20 TB de arquivos de banco de dados on-premises para o OCI Object Storage por um link dedicado FastConnect de 10 Gbps sem passar pela internet pública. Qual tipo de virtual circuit atende melhor sem rotear através de uma VCN?
Um **Public Peering Virtual Circuit**. O public peering oferece conectividade privada direta sobre o FastConnect para serviços públicos da Oracle como o Object Storage sem passar por uma VCN ou DRG. (Como alternativa, private peering por meio de um DRG e um Service Gateway em uma VCN hub consegue alcançar o Object Storage usando IPs privados.)
:::

## Provisionando CPE e IPSec VPN via OCI CLI

Automatize a integração híbrida registrando o IP público do CPE, criando a conexão IPSec com dois túneis no DRG e listando os status dos túneis.

```bash
# 1. Criar o objeto Customer-Premises Equipment (CPE)
oci network cpe create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --ip-address 203.0.113.50 \
  --display-name hq-firewall-cpe

# 2. Criar uma conexão IPSec ligando o CPE ao DRG
oci network ip-sec-connection create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --cpe-id ocid1.cpe.oc1.iad.examplecpe \
  --drg-id ocid1.drg.oc1.iad.exampledrg \
  --static-routes '["172.24.0.0/16"]' \
  --display-name hq-to-ashburn-vpn

# 3. Inspecionar ambos os túneis IPSec criados automaticamente (IPs de headend VPN e status)
oci network ip-sec-tunnel list \
  --ipsc-id ocid1.ipsecconnection.oc1.iad.exampleipsc \
  --output table

# 4. Listar virtual circuits do FastConnect no compartimento
oci network virtual-circuit list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table
```

Após criar a conexão IPSec, recupere os dois endereços IP públicos dos headends VPN da Oracle e as chaves pré-compartilhadas usando `oci network ip-sec-tunnel list` e `oci network ip-sec-psk get`. Configure ambos os túneis no seu firewall on-premises para que o failover ocorra automaticamente caso um headend da Oracle passe por manutenção.

:::exam-lens O que a prova 1Z0-1072-26 cobra sobre conectividade híbrida
Saiba que o **Site-to-Site VPN** cria **dois túneis IPSec redundantes** pela internet entre um **CPE** e um **DRG**, com suporte a rotas BGP ou estáticas. Compare **FastConnect Private Peering** (IPs privados de VCN via DRG) com **Public Peering** (serviços públicos da OCI como Object Storage sobre FastConnect usando prefixos públicos verificados), lembre os três modelos do FastConnect (Partner, Carrier, Colocation) e reconheça o pareamento de **FastConnect com Site-to-Site VPN** no mesmo DRG para failover resiliente.
:::
