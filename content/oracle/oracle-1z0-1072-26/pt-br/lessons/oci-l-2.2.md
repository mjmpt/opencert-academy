---
id: oci-l-2.2
exam: oracle-1z0-1072-26
lang: pt-br
title: "Local e Remote VCN Peering"
summary: "Conecte VCNs na mesma região por meio de Local Peering Gateways ou DRGs e faça peering de VCNs entre regiões da OCI usando Remote Peering Connections sobre o backbone privado da Oracle."
---
:::brief Peering de Serviços Compartilhados Multirregião
Uma organização de varejo opera uma VCN de processamento de pedidos (`10.10.0.0/16`) e uma VCN de inventário (`10.20.0.0/16`) em `us-ashburn-1`, além de uma VCN de recuperação de desastres (`10.30.0.0/16`) em `us-phoenix-1`. Os engenheiros inicialmente conectaram as VCNs de Ashburn com Local Peering Gateways e esperavam que a VCN de Phoenix alcançasse ambas as VCNs de Ashburn por meio de um único link de peering. Em vez disso, o tráfego para na primeira VCN porque o peering por LPG é estritamente não transitivo. Escolher entre LPGs e peering via DRG corrige tanto o roteamento na mesma região quanto entre regiões.
:::

## Local VCN peering: LPG vs DRG na mesma região

O **Local VCN peering** conecta duas VCNs dentro da mesma região da OCI pela rede privada da Oracle sem atravessar a internet pública nem exigir endereços IP públicos. A OCI oferece suporte a duas arquiteturas distintas para conectividade entre VCNs na mesma região:

1. **Local Peering Gateway (LPG)**: um gateway dedicado de peering 1 para 1 posicionado em cada VCN.
2. **Dynamic Routing Gateway (DRG v2)**: um roteador virtual centralizado que anexa várias VCNs na mesma região.

| Propriedade | Local Peering Gateway (LPG) | Dynamic Routing Gateway (DRG v2) |
|---|---|---|
| Escopo | Apenas na mesma região | Mesma região (multi-VCN) e entre regiões (via RPC) |
| Modelo de topologia | Ponto a ponto (um LPG por relação de peering) | Hub-and-spoke (um DRG anexa várias VCNs) |
| Transitividade | **Não transitivo** entre VCNs em peering | **Transitivo** entre VCNs anexadas por meio de DRG route tables |
| Requisito de CIDR | CIDRs não sobrepostos obrigatórios | CIDRs não sobrepostos obrigatórios para roteamento geral |
| Uso típico | Link direto simples entre 2 VCNs em uma região | 3 ou mais VCNs, hub de serviços compartilhados ou acesso híbrido |

Com LPGs, cada conexão de peering liga **um LPG na VCN A** a **um LPG na VCN B**. Se a VCN A faz peering com a VCN B por meio de um LPG e a VCN B faz peering com a VCN C por meio de outro LPG, **a VCN A não consegue alcançar a VCN C** passando pela VCN B. Para montar uma malha completa entre `N` VCNs usando apenas LPGs, seriam necessários `N*(N-1)/2` pares separados de LPG. Ao conectar três ou mais VCNs na mesma região, a Oracle recomenda anexar todas as VCNs a um único **DRG** em vez de gerenciar dezenas de LPGs.

## Remote VCN peering entre regiões da OCI

O **Remote VCN peering** conecta duas VCNs localizadas em **regiões diferentes da OCI** (por exemplo, `us-ashburn-1` e `us-phoenix-1`, ou `eu-frankfurt-1` e `uk-london-1`) para que as instâncias se comuniquem usando endereços IP privados pelo backbone privado global da Oracle. Não é possível usar um LPG entre regiões.

Para estabelecer remote VCN peering:

1. Garanta que cada região tenha um **DRG** anexado à VCN que você deseja conectar em peering (o DRG v2 moderno oferece suporte direto a remote peering sem precisar criar um DRG legado separado).
2. Crie uma **Remote Peering Connection (RPC)** no DRG da Região 1 e uma segunda RPC no DRG da Região 2.
3. Conecte as duas RPCs a partir de um dos lados informando o OCID da RPC remota e o nome da região (o peering entre tenancies também exige políticas de IAM correspondentes em ambas as tenancies).
4. Atualize as **VCN subnet route tables** em ambas as VCNs para direcionar o tráfego destinado ao bloco CIDR da VCN remota para o **DRG** local e verifique se as DRG route tables importam rotas dos anexos de RPC e VCN.
5. Adicione **regras de Security List ou NSG** em ambas as VCNs permitindo as portas necessárias a partir do CIDR da VCN remota (referências de origem NSG para NSG não atravessam fronteiras de peering; use o bloco CIDR da VCN ou sub-rede remota).

:::warning O peering falha ou para quando os blocos CIDR das VCNs se sobrepõem
Antes de conectar um LPG ou uma RPC, verifique se os blocos CIDR de ambas as VCNs não se sobrepõem. Mesmo que apenas uma única sub-rede `/24` dentro de uma VCN `/16` se sobreponha a outra VCN, a OCI rejeita ou interrompe a conexão de peering.
:::

## Peering entre tenancies e requisitos de IAM

Tanto o local peering (LPG) quanto o remote peering (RPC) funcionam entre **tenancies diferentes da OCI**, bem como dentro da mesma tenancy. Ao conectar em peering VCNs pertencentes a duas tenancies distintas, uma tenancy atua como **solicitante (requestor)** e a outra atua como **aceitante (acceptor)**:

- **Tenancy aceitante (acceptor)**: cria uma política de IAM usando instruções `Define tenancy`, `Endorse group` e `Admit`. Especificamente, a tenancy aceitante admite que o grupo solicitante associe e conecte ao LPG ou à RPC da aceitante (`Admit group <requestor_group> of tenancy <requestor> to associate local-peering-gateways in compartment <comp>` ou `remote-peering-connections`).
- **Tenancy solicitante (requestor)**: escreve `Define tenancy <acceptor>` e `Endorse group <requestor_group> to associate local-peering-gateways in tenancy <acceptor>` (ou `remote-peering-connections`) antes de executar a operação `connect`.

Sem políticas `Endorse` e `Admit` correspondentes em ambas as tenancies, o handshake de peering retorna um erro de autorização mesmo que os blocos CIDR e as route tables estejam configurados corretamente.

## Lista de verificação de roteamento e segurança após o peering

Criar e conectar um LPG ou uma RPC estabelece apenas o link de Camada 2/3; nenhum tráfego flui até que os controles de roteamento e segurança permitam ambas as direções:

1. **VCN subnet route tables (ambas as VCNs)**: adicione uma regra de rota nas route tables das sub-redes da VCN A apontando o CIDR remoto (`10.20.0.0/16` ou `10.30.0.0/16`) para o **LPG** (no local peering) ou **DRG** (no remote peering ou local peering via DRG), e adicione a rota recíproca na VCN B.
2. **DRG route tables (para peering via DRG ou RPC)**: verifique se a DRG route table anexada a cada VCN e RPC inclui uma distribuição de rotas de importação cobrindo o anexo remoto.
3. **Security Lists e NSGs (ambas as VCNs)**: adicione regras de entrada e saída correspondentes ao bloco CIDR da VCN ou sub-rede remota. Lembre-se de que referências NSG para NSG funcionam apenas dentro da mesma VCN; entre VCNs em peering, é necessário especificar o bloco CIDR remoto.
4. **Auditoria de CIDR sobreposto**: confirme que nenhuma das VCNs possui qualquer bloco CIDR secundário que se sobreponha à VCN remota ou a qualquer rede on-premises anexada.

| Sintoma de falha após o peering | Causa mais provável | Correção |
|---|---|---|
| O comando `connect` do peering falha com erro de permissão | Ausência de política de IAM `Endorse` / `Admit` entre tenancies | Adicione políticas pareadas de tenancy nos compartimentos raiz da solicitante e da aceitante |
| O comando `connect` do peering é rejeitado por conflito de CIDR | Blocos CIDR primários ou secundários sobrepostos entre VCNs | Reenderece uma das VCNs com um CIDR não sobreposto antes do peering |
| Estado `PEERED` ativo, mas o tráfego expira por timeout | Regra de rota recíproca da VCN ou regra de segurança para o CIDR remoto ausente | Adicione a rota de retorno na route table da sub-rede de destino e a regra de permissão por CIDR no NSG ou na Security List |
| VCN hub alcançada, terceira VCN inacessível | Expectativa de roteamento transitivo entre dois LPGs | Anexe todas as VCNs a um único DRG v2 ou configure roteamento de trânsito explícito na VCN hub |

:::predict A VCN A (`10.10.0.0/16`) está em peering via LPG com a VCN B (`10.20.0.0/16`) em `us-ashburn-1`. A VCN B está anexada a um DRG que possui uma Remote Peering Connection com a VCN C (`10.30.0.0/16`) em `us-phoenix-1`. A VCN A consegue alcançar a VCN C através da VCN B sem configuração de roteamento de trânsito?
Não. Uma conexão por LPG é não transitiva por padrão, e o LPG da VCN A não encaminha tráfego automaticamente pelo DRG da VCN B. Você deve anexar a VCN A diretamente ao DRG de Ashburn ou configurar roteamento de trânsito explícito na VCN B.
:::

## Configurando local e remote peering via OCI CLI

Os comandos abaixo criam e conectam dois Local Peering Gateways em uma região e, em seguida, criam e conectam uma Remote Peering Connection entre regiões.

```bash
# Local peering: criar LPG na VCN A e LPG na VCN B (mesma região)
oci network local-peering-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.examplevcna \
  --display-name lpg-to-vcn-b

oci network local-peering-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.examplevcnb \
  --display-name lpg-to-vcn-a

# Conectar LPG A ao LPG B
oci network local-peering-gateway connect \
  --local-peering-gateway-id ocid1.localpeeringgateway.oc1.iad.examplelpga \
  --peer-id ocid1.localpeeringgateway.oc1.iad.examplelpgb

# Remote peering: criar RPC no DRG de Ashburn e conectar à RPC de Phoenix
oci network remote-peering-connection create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --drg-id ocid1.drg.oc1.iad.exampledrgiad \
  --display-name rpc-to-phoenix

oci network remote-peering-connection connect \
  --remote-peering-connection-id ocid1.remotepeeringconnection.oc1.iad.examplerpciad \
  --peer-id ocid1.remotepeeringconnection.oc1.phx.examplerpcphx \
  --peer-region-name us-phoenix-1
```

Assim que o LPG ou a RPC reportar o status `PEERED`, adicione as rotas de CIDR recíprocas na route table de cada sub-rede da VCN e atualize as regras de segurança. Sempre teste a conectividade nas duas direções (`ping` ou teste de porta TCP) para verificar as rotas de ida e volta e as security lists.

:::exam-lens O que a prova 1Z0-1072-26 cobra sobre VCN peering
Lembre-se de que o **LPG** trata de local peering **1 para 1 não transitivo** na mesma região, o **DRG** trata de local peering **transitivo entre múltiplas VCNs** e **RPCs entre regiões**, e **CIDRs não sobrepostos** são obrigatórios para todas as VCNs em peering. Saiba também que regras de segurança entre VCNs em peering devem referenciar blocos CIDR em vez de NSGs da VCN remota, e o peering entre tenancies exige políticas de IAM pareadas `Endorse` e `Admit`.
:::
