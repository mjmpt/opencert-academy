---
id: oci-l-2.2d
exam: oracle-1z0-1072-26
lang: pt-br
title: "OCI DNS e Políticas de Direcionamento do Traffic Management"
summary: "Configure zonas públicas e privadas do OCI DNS, views, listening e forwarding endpoints e distribua tráfego global usando políticas de direcionamento do Traffic Management."
---
:::brief Resolução de Nomes Híbrida e Failover Ativo-Passivo Multirregião
Uma plataforma de reservas aéreas opera clusters em `us-ashburn-1` e `eu-frankfurt-1` mantendo servidores de diretório legados on-premises (`corp.internal`). Dois requisitos surgiram durante os testes de recuperação de desastres: instâncias da VCN devem resolver nomes `corp.internal` por meio de servidores DNS on-premises enquanto hosts on-premises resolvem registros privados `db.oci.internal` na OCI, e usuários externos acessando `book.example.com` devem ser roteados automaticamente para servidores europeus na Europa e fazer failover para Ashburn em segundos se Frankfurt falhar em um health check.
:::

## Zonas públicas do OCI DNS e registros alias

O **OCI Public DNS** oferece hospedagem DNS autoritativa baseada em Anycast e distribuída globalmente. Você cria zonas **primárias** (gerenciadas diretamente na OCI) ou zonas **secundárias** (transferindo registros via AXFR a partir de um servidor de nomes mestre externo) e protege a integridade da zona com **DNSSEC**.

Dois recursos aparecem com frequência em cenários de arquitetura:

- **Registros Alias (`ALIAS`)**: os RFCs padrão de DNS proíbem colocar um registro `CNAME` no ápice da zona (domínio raiz como `example.com`). O OCI DNS oferece suporte a registros `ALIAS` para que o ápice da zona possa apontar diretamente para um OCI Load Balancer ou uma política de direcionamento do Traffic Management sem fixar endereços IP estáticos.
- **DNS secundário e chaves TSIG**: autenticam transferências de zona entre servidores DNS primários externos e zonas secundárias da OCI usando Transaction Signatures (TSIG).

## Private DNS: views, resolvers, listening e forwarding endpoints

Toda VCN recebe automaticamente um **Private DNS Resolver** e uma **default private view** contendo registros `oraclevcn.com` gerados pelo sistema para sub-redes e instâncias da VCN. Você pode criar **custom private zones** (como `oci.internal`) dentro de **custom private views** e anexar essas views a um ou mais resolvers de VCN na mesma região, permitindo que várias VCNs em peering compartilhem nomes privados de DNS split-horizon sem expô-los na internet pública.

Para conectar o Private DNS com **servidores DNS on-premises** (ou resolvers em regiões remotas via VPN/FastConnect/RPC), configure endpoints e regras de encaminhamento no Private Resolver da VCN.

### Compartilhamento de Private DNS multi-VCN vs resolução híbrida

Dentro de uma única região da OCI, você **não** precisa de forwarding endpoints apenas para compartilhar nomes privados entre duas VCNs em peering. Em vez disso, crie uma **custom private view** contendo suas zonas internas (como `db.oci.internal`) e anexe essa mesma private view ao **Private DNS Resolver** de cada VCN que precisa desses registros. Cada resolver de VCN avalia suas views anexadas em ordem de prioridade antes de recorrer às regras de encaminhamento ou ao resolver da internet.

Quando as consultas precisam cruzar entre a OCI e um **data center on-premises** (ou uma VCN em uma **região remota da OCI**), use endpoints **listening** e **forwarding**:

| Componente do Private DNS | Direção do tráfego | Onde fica | Finalidade |
|---|---|---|---|
| **Private Zone & View** | Escopo interno da VCN | Anexada ao VCN Resolver | Armazena registros privados `A`, `AAAA`, `CNAME`, `SRV` e `PTR` invisíveis na internet pública |
| **Listening Endpoint** | **Entrada (Inbound)** na VCN | IP privado alocado em uma sub-rede da VCN | Recebe consultas DNS enviadas por servidores DNS on-premises ou VCNs remotas para resolver `oraclevcn.com` ou zonas privadas personalizadas |
| **Forwarding Endpoint** | **Saída (Outbound)** da VCN | IP privado alocado em uma sub-rede da VCN | Envia consultas DNS da VCN para servidores DNS externos/on-premises quando uma regra do resolver corresponde |
| **Forwarding Rule** | Condição de correspondência de domínio | No VCN Private Resolver | Corresponde a domínios específicos (por exemplo, `corp.internal`) ou consultas catch-all e os envia aos IPs DNS on-premises de destino por um forwarding endpoint |

Lembre-se de liberar as portas **UDP e TCP 53** nas Security Lists ou NSGs da sub-rede que hospeda seus listening e forwarding endpoints. Sem regras na porta 53 permitindo o CIDR do servidor DNS on-premises, as consultas DNS híbridas sofrem timeout mesmo quando o roteamento e as regras de encaminhamento estão configurados corretamente.

:::warning Evite loops de encaminhamento entre o DNS da OCI e o DNS on-premises
Se a OCI encaminha `corp.internal` para um servidor DNS on-premises e o servidor DNS on-premises possui um encaminhador condicional enviando `corp.internal` (ou um curinga amplo) de volta para o listening endpoint da OCI, as consultas entram em loop indefinido até o TTL expirar. Restrinja as regras de encaminhamento estritamente a sufixos de domínio não sobrepostos (`corp.internal` para on-premises; `oci.internal` e `oraclevcn.com` para o listening endpoint da OCI).
:::

:::predict Uma instância na `App-VCN` precisa resolver `erp.corp.internal` hospedado em um servidor DNS Active Directory on-premises (`192.168.10.53`) pelo FastConnect. Quais componentes de Private DNS você deve configurar no resolver da `App-VCN`?
Crie um **Forwarding Endpoint** dentro de uma sub-rede da `App-VCN` e adicione uma **Forwarding Rule** para `corp.internal` apontando para `192.168.10.53` (garantindo que Security Lists ou NSGs permitam saída nas portas UDP/TCP 53 para `192.168.10.53`). Um Listening Endpoint só é necessário para consultas de entrada vindas do ambiente on-premises para a OCI.
:::

## Políticas de direcionamento do Traffic Management e health checks

Enquanto o Private DNS resolve nomes internos, as **OCI Traffic Management Steering Policies** controlam como respostas de DNS públicas (ou privadas) são retornadas aos clientes no mundo todo. Você anexa uma política de direcionamento a um registro de domínio (como `book.example.com`) e a combina com **OCI Health Checks** (sondas HTTP, HTTPS ou TCP a partir de pontos de observação distribuídos) para que endpoints não saudáveis sejam excluídos automaticamente das respostas DNS.

| Tipo de política de direcionamento | Como seleciona os endpoints | Cenário mais indicado |
|---|---|---|
| **Failover** | Pools ordenados por prioridade; direciona todo o tráfego ao Pool 1 a menos que os health checks marquem o Pool 1 como não saudável, fazendo failover para o Pool 2 | Recuperação de desastres ativo-passivo entre duas regiões da OCI |
| **Load Balancer** | Distribui respostas entre endpoints saudáveis conforme pesos numéricos atribuídos | Divisão de tráfego ativo-ativo (por exemplo, 80% região primária, 20% região canário) |
| **Geolocation** | Corresponde a região geográfica do cliente (continente, país ou estado/província) ao pool regional mais próximo | Conformidade de residência de dados ou roteamento de usuários europeus para Frankfurt e dos EUA para Ashburn |
| **ASN** | Corresponde ao Autonomous System Number (provedor ou rede corporativa) do resolver do cliente | Direcionamento de redes de parceiros ou operadoras específicas para pontos de entrada dedicados |
| **IP Prefix** | Corresponde ao prefixo CIDR IP de origem do cliente (`198.51.100.0/24`) | Envio de filiais específicas ou faixas de IP de teste para um endpoint de homologação |

O Traffic Management avalia políticas no caminho de consulta DNS usando TTLs baixos (normalmente de 30 a 60 segundos) para que os clientes consultem novamente com frequência quando um endpoint degrada. Cada política aceita cadeias aninhadas de regras (por exemplo, filtrando primeiro por Geolocation e aplicando Failover dentro de cada pool regional) e registra histórico de health checks para revisão pós-incidente. Lembre-se de que o direcionamento por DNS influencia qual endereço IP os clientes resolvem, enquanto um OCI Load Balancer trata health checks HTTP/TCP por requisição e drenagem imediata de conexões dentro de uma única região.

## Gerenciando zonas DNS, resolvers e direcionamento via OCI CLI

Use comandos `oci dns` para criar zonas públicas ou privadas, inspecionar private resolvers de VCN e provisionar políticas de direcionamento.

```bash
# 1. Criar uma zona DNS primária pública
oci dns zone create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --name example.com \
  --zone-type PRIMARY \
  --scope GLOBAL

# 2. Criar uma zona DNS privada dentro de uma custom private view
oci dns zone create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --name oci.internal \
  --zone-type PRIMARY \
  --scope PRIVATE \
  --view-id ocid1.dnsview.oc1.iad.exampleview

# 3. Inspecionar endpoints e views anexadas de um resolver de VCN
oci dns resolver get \
  --resolver-id ocid1.dnsresolver.oc1.iad.exampleresolver \
  --scope PRIVATE

# 4. Listar políticas de direcionamento do Traffic Management no compartimento
oci dns steering-policy list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table
```

Observe a flag `--scope PRIVATE` em `oci dns zone create` e `oci dns resolver get`: recursos de DNS privado exigem escopo privado explícito e referências de view para que nunca vazem para zonas DNS públicas.

:::exam-lens O que a prova 1Z0-1072-26 cobra sobre DNS e Traffic Management
Separe claramente **Listening Endpoints** (consultas DNS de entrada vindas do ambiente on-premises ou de VCNs remotas para o OCI Private DNS) de **Forwarding Endpoints + Rules** (consultas DNS de saída de uma VCN para servidores externos ou on-premises). Saiba quando usar registros **ALIAS** no ápice de uma zona pública e associe cada **política de direcionamento do Traffic Management** (**Failover**, **Load Balancer**, **Geolocation**, **ASN**, **IP Prefix**) pareada com **Health Checks** ao requisito exato de negócio.
:::
