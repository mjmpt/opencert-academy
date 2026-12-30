---
id: oci-l-2.2e
exam: oracle-1z0-1072-26
lang: pt-br
title: "Load Balancers, Network Load Balancers e Web Application Acceleration"
summary: "Escolha entre OCI Flexible Load Balancer (L7) e Flexible Network Load Balancer (L4), ajuste health checks de backend e acelere entregas HTTP com cache e compressão do WAA."
---
:::brief Ingestão de Telemetria de Alta Frequência vs Portal Web Acelerado
Uma plataforma de veículos conectados expõe dois endpoints públicos em `us-ashburn-1`: um portal HTTP/HTTPS para motoristas que serve ativos estáticos do painel junto com chamadas dinâmicas de API, e um listener bruto UDP/TCP de telemetria veicular cujos daemons de IDS e logging no backend exigem o endereço IP de origem original do cliente nos cabeçalhos do pacote sem parsing de cabeçalho proxy. A equipe precisa escolher o load balancer adequado da OCI para cada carga de trabalho, verificar os health checks e reduzir o uso de CPU na origem do portal de motoristas.
:::

## Flexible Load Balancer (L7) vs Flexible Network Load Balancer (L4)

A OCI oferece dois serviços gerenciados distintos de balanceamento de carga. Escolher a camada errada quebra os requisitos de protocolo e IP de origem ou faz você perder o roteamento de Camada 7 e o descarregamento de TLS.

| Recurso | Flexible Load Balancer | Flexible Network Load Balancer (NLB) |
|---|---|---|
| Camada OSI | Camada 7 (HTTP, HTTPS, HTTP/2, gRPC, WebSockets) e TCP de Camada 4 | Pass-through de Camada 4 (**TCP, UDP e ICMP**) |
| Escalonamento de banda | Shape flexível (define mínimo e máximo em Mbps, ex. 10 Mbps a 8.000 Mbps) | Escalonamento elástico automático com latência ultrabaixa |
| Visibilidade do IP de origem do cliente | Encerra o TCP e insere o cabeçalho HTTP `X-Forwarded-For` (Proxy Protocol opcional) | **Preserva o IP de origem original do cliente** diretamente nos cabeçalhos do pacote |
| Tratamento de TLS/SSL | Suporta SSL termination, end-to-end SSL e SSL tunneling | Apenas pass-through (os backends tratam a terminação TLS) |
| Roteamento L7 e persistência | Roteamento por hostname, por caminho de URL, persistência de sessão por cookie, regras de cabeçalho | Persistência por hash de 5-tupla L4 (sem inspeção de caminho HTTP ou cookie) |
| Web Application Acceleration (WAA) | Suportado (anexe uma política WAA ao LB HTTP/HTTPS) | Não suportado |

Use o **Flexible Load Balancer** sempre que sua aplicação precisar de terminação HTTPS, HTTP/2, roteamento baseado em caminho ou hostname, afinidade de sessão baseada em cookie ou Web Application Acceleration. Use o **Flexible Network Load Balancer (NLB)** quando as cargas de trabalho usarem **UDP ou ICMP**, exigirem latência ultrabaixa em pass-through, demandarem **preservação do IP de origem do cliente** na camada de pacote IP ou servirem como destino para espelhamento de pacotes **VTAP** e appliances inline de firewall.

### Modos SSL/TLS no Flexible Load Balancer

Ao configurar listeners HTTPS em um Flexible Load Balancer de Camada 7, escolha um dos três modos TLS conforme a posse do certificado e os requisitos de conformidade:

- **SSL Termination (Edge SSL)**: o Load Balancer armazena o certificado TLS, descriptografa o tráfego HTTPS de entrada, aplica roteamento por cabeçalho/caminho HTTP ou cache WAA e encaminha HTTP simples (ou tráfego recriptografado em redes internas) aos backends.
- **End-to-End SSL**: o Load Balancer descriptografa o HTTPS de entrada usando o certificado público no listener, inspeciona cabeçalhos de Camada 7 e abre uma nova sessão TLS usando um certificado de backend configurado no backend set.
- **SSL Tunneling**: o Load Balancer encaminha bytes TLS criptografados diretamente em nível TCP para os backends sem descriptografá-los (os backends tratam os certificados diretamente, e recursos HTTP de L7 como roteamento por caminho e WAA não podem ser executados).

### Visibilidade pública vs privada e alta disponibilidade

Ambos os tipos de Load Balancer podem ser provisionados como **públicos** (com um endereço IP público em uma sub-rede pública, roteando para backends em sub-redes privadas entre ADs) ou **privados** (com apenas um endereço IP privado dentro de uma sub-rede privada para microsserviços internos). Quando implantados em uma **sub-rede regional** em uma região multi-AD, a OCI provisiona automaticamente os nós primário e standby do load balancer em Availability Domains separados para alta disponibilidade. Em uma região de AD único, a OCI implanta os nós primário e standby em Fault Domains separados.

## Backend sets, listeners e ajuste de health check

Todo load balancer separa o tratamento de tráfego em três camadas de configuração vinculadas:

1. **Listeners**: escutam em uma porta e protocolo específicos (por exemplo, porta HTTPS 443) e anexam certificados SSL, conjuntos de cifras e políticas de roteamento.
2. **Backend Sets**: grupos lógicos de servidores de backend pareados com um algoritmo de balanceamento (Weighted Round Robin, Least Connections ou IP Hash para L7; hash de 5-tupla, 3-tupla ou 2-tupla para NLB) e uma **Health Check Policy**.
3. **Backends**: instâncias Compute individuais (por IP privado e porta) registradas dentro de um backend set.

Health checks determinam se o tráfego entra em um backend:

- **Opções de protocolo**: HTTP, HTTPS ou TCP (além de UDP no NLB quando suportado).
- **Critérios de health check HTTP**: configure `URL Path` (como `/healthz`), `Status Code` esperado (`200`), `Response Body Regex` opcional, `Interval` (ms), `Timeout` (ms) e `Retries`.
- **Regra de timeout**: mantenha sempre o `Timeout` do health check estritamente menor que o `Interval` para que sondas sobrepostas não esgotem as threads de trabalho do backend.
- **Regras de segurança**: garanta que os NSGs ou Security Lists dos backends permitam tráfego vindo do **CIDR da sub-rede do load balancer** (ou do NSG do LB) tanto na porta da aplicação quanto na porta de health check. Observe uma distinção clássica do NLB: como um NLB preserva os IPs de origem do cliente, os NSGs de backend em um backend de NLB devem permitir o **CIDR de origem do cliente** (como `0.0.0.0/0` para tráfego público) para o tráfego de dados, além do CIDR/sub-rede do verificador de saúde do NLB para health checks.

:::warning NSGs de backend bloqueando tráfego NLB devido à preservação do IP de origem
Em um Flexible Load Balancer L7, os backends enxergam conexões originadas do IP privado do Load Balancer, portanto permitir o NSG do Load Balancer é suficiente. Em um NLB com preservação de IP de origem habilitada, os backends enxergam o **IP original do cliente**, portanto permitir apenas a sub-rede do NLB faz os pacotes do cliente serem descartados no NSG do backend.
:::

:::predict Um administrador implanta um Flexible Load Balancer público em uma sub-rede pública regional e coloca as instâncias web do Compute em uma sub-rede privada regional. As instâncias web precisam de IPs públicos para que o Load Balancer atenda clientes da internet?
Não. Apenas o Load Balancer público precisa de um endereço IP público na sub-rede pública. O Load Balancer encerra as conexões dos clientes e encaminha requisições por IPs privados para as instâncias de backend na sub-rede privada.
:::

## Acelerando entregas HTTP com Web Application Acceleration (WAA)

O **OCI Web Application Acceleration (WAA)** se anexa diretamente a um **Flexible Load Balancer** de Camada 7 existente para reduzir a carga no servidor de origem e melhorar a latência de resposta por meio de dois recursos principais configurados em uma **WAA Policy**:

1. **Cache de Respostas HTTP**: armazena respostas elegíveis diretamente na camada do load balancer. Por padrão, o WAA armazena respostas HTTP `200` para requisições `GET` e `HEAD` até um limite máximo padrão de objeto em cache (capacidade total de cache padrão de 100 MB, removendo entradas menos acessadas quando cheio). O WAA respeita automaticamente os cabeçalhos da origem e **não** armazena respostas contendo `Set-Cookie`, `Cache-Control: private` ou `Cache-Control: no-cache` (a menos que seja configurado por regra de cache).
2. **Compressão HTTP**: aplica compressão gzip a tipos MIME de resposta HTTP elegíveis antes de transmiti-los aos clientes, reduzindo largura de banda de saída e tempo de carregamento das páginas sem alterar o código da aplicação no backend.

Você cria uma **WAA Policy** reutilizável definindo regras de cache e compressão e depois a vincula a um ou mais Load Balancers criando um recurso **Web Application Acceleration**. Observe que o WAA opera estritamente em listeners HTTP/HTTPS de Load Balancers de Camada 7 e não se aplica a Network Load Balancers nem a tráfego TCP/UDP não HTTP.

## Provisionando Load Balancers e WAA via OCI CLI

Automatize a criação de Load Balancer L7 com shapes de banda flexível, o provisionamento de NLB L4 e a criação de políticas WAA usando `oci lb`, `oci nlb` e `oci waa`.

```bash
# 1. Criar um Flexible Load Balancer L7 público (10 Mbps mín. a 100 Mbps máx.)
oci lb load-balancer create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name driver-portal-lb \
  --shape-name flexible \
  --shape-details '{"minimumBandwidthInMbps":10,"maximumBandwidthInMbps":100}' \
  --subnet-ids '["ocid1.subnet.oc1.iad.examplepubsubnet"]' \
  --is-private false

# 2. Criar um Flexible Network Load Balancer L4 público
oci nlb network-load-balancer create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name vehicle-telemetry-nlb \
  --subnet-id ocid1.subnet.oc1.iad.examplepubsubnet \
  --is-private false \
  --is-preserve-source-destination false

# 3. Criar uma WAA Policy habilitando cache e compressão gzip
oci waa web-app-acceleration-policy create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name portal-waa-policy \
  --response-caching-policy '{"isResponseCachingEnabled":true}' \
  --response-compression-policy '{"gzipCompression":{"isEnabled":true}}'
```

Após criar a política WAA, vincule-a ao Flexible Load Balancer com `oci waa web-app-acceleration create --load-balancer-id <lb-ocid> --web-app-acceleration-policy-id <policy-ocid>`.

:::exam-lens O que a prova 1Z0-1072-26 cobra sobre balanceamento de carga e WAA
Escolha **Flexible Load Balancer** para roteamento HTTP/HTTPS em L7, terminação SSL, persistência por cookie e **Web Application Acceleration** (cache + compressão gzip). Escolha **Flexible Network Load Balancer** para TCP/UDP/ICMP em L4, latência ultrabaixa e **preservação do IP de origem do cliente**. Lembre-se de que os NSGs de backend do NLB devem permitir os CIDRs originais dos clientes quando a preservação de IP de origem estiver ativa, e Load Balancers públicos protegem backends com segurança dentro de sub-redes privadas.
:::
