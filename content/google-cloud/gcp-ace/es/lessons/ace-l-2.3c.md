---
id: ace-l-2.3c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: es
title: "Balanceo de carga, DNS y conectividad híbrida"
summary: "Elija un tipo de balanceador de carga, cree backends con comprobaciones de estado, publique nombres con Cloud DNS y conecte las instalaciones locales con VPN o Interconnect."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["interconnect"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El nivel web de la tienda se ejecuta en un grupo de instancias gestionado en dos regiones. Los clientes de todo el mundo usan `shop.retail.example`, y la empresa quiere que responda la región sana más cercana, que el TLS termine en el borde y que un servicio interno solo sea accesible desde dentro de la VPC. Mientras tanto, el centro de datos tiene que conectarse a la VPC con enlaces cifrados ahora y con un enlace dedicado más adelante.
:::

## Balanceadores, Cloud DNS y conectividad híbrida
### Cloud Load Balancing

Los balanceadores de carga de Google son servicios gestionados, no VM que usted ejecute. Elija según el **tipo de tráfico** (HTTP(S), TCP/SSL, UDP), el **ámbito** (externo o interno) y el **alcance de despliegue** (global o regional). La denominación de los productos se hace por función, por ejemplo **Application Load Balancer externo global**, **Application Load Balancer interno regional**, **Network Load Balancer externo de paso directo** y **Network Load Balancer interno de paso directo**.

| Necesidad | Elección habitual |
|---|---|
| Sitio web público, HTTP(S), varias regiones, una sola IP anycast | Application Load Balancer externo global |
| HTTP(S) entre servicios internos de una región | Application Load Balancer interno regional |
| TCP o UDP, conservar la IP del cliente, alto rendimiento | Network Load Balancer de paso directo (externo o interno) |
| Proxy TCP con descarga de TLS para tráfico que no es HTTP | Network Load Balancer de proxy |

Partes de un Application Load Balancer: una **regla de reenvío** con una dirección IP, un **proxy HTTPS de destino** con un certificado SSL, un **mapa de URL** para enrutar por host y ruta, **servicios de backend** con comprobaciones de estado, y **backends** como grupos de instancias gestionados, NEG sin servidor (Cloud Run) o buckets de Cloud Storage. Los balanceadores globales pueden activar **Cloud CDN** y las políticas de seguridad de **Cloud Armor** para el almacenamiento en caché y la protección WAF.

### Comprobaciones de estado

Una **comprobación de estado** prueba los backends en un puerto y una ruta a intervalos regulares. Tras un número de fallos, un backend se marca como no saludable y deja de recibir tráfico nuevo, y cuando se recupera vuelve a entrar. Las sondas se originan en los rangos de Google `130.211.0.0/22` y `35.191.0.0/16`, así que las reglas de cortafuegos deben permitirlas.

### Cloud DNS

**Cloud DNS** aloja zonas DNS autoritativas en la red de Google. Una **zona pública** responde a internet. Una **zona privada** responde solo para las redes VPC que selecciones, lo que encaja con nombres de servicios internos. Los conjuntos de registros asocian nombres con direcciones, y el SLA y el servicio anycast los gestiona Google. El **reenvío y el peering de DNS** permiten que las VPC resuelvan nombres locales y compartan zonas.

### Conectividad híbrida

| Opción | Qué es | Uso |
|---|---|---|
| HA VPN | Túneles IPsec sobre internet, SLA del 99,99 por ciento cuando se configura con dos túneles | Rápida, cifrada, ancho de banda moderado |
| Dedicated Interconnect | Conexión física directa en una instalación de colocation | Ancho de banda alto, baja latencia, usted gestiona la conexión cruzada |
| Partner Interconnect | Conexión a través de un proveedor de servicios | Cuando no puede llegar a una instalación de Google |
| Cross-Cloud Interconnect | Enlace con otro proveedor de nube | Multinube |

Todas usan **Cloud Router**, que intercambia rutas con el router local mediante **BGP**, así que las rutas se actualizan solas. Dedicated y Partner Interconnect no van cifrados por defecto; MACsec o HA VPN sobre Interconnect añade cifrado.

**VPC Network Peering** conecta dos VPC de forma privada. El peering no es transitivo, y los rangos no pueden solaparse. **Shared VPC** comparte una red desde un proyecto host con proyectos de servicio (lección 3.3).

## Enrutar tráfico externo y local

Cree un Application Load Balancer externo global delante de un grupo de instancias gestionado existente `web-mig` en `europe-west4`:

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz

gcloud compute backend-services create web-be --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --protocol=HTTP --health-checks=web-hc
gcloud compute backend-services add-backend web-be --global \
  --instance-group=web-mig --instance-group-region=europe-west4

gcloud compute url-maps create web-map --default-service=web-be
gcloud compute ssl-certificates create web-cert --domains=shop.retail.example --global
gcloud compute target-https-proxies create web-proxy --url-map=web-map --ssl-certificates=web-cert
gcloud compute addresses create web-ip --global
gcloud compute forwarding-rules create web-fr --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --network-tier=PREMIUM \
  --address=web-ip --target-https-proxy=web-proxy --ports=443
```

Apunte el nombre a la dirección con Cloud DNS:

```bash
gcloud dns managed-zones create retail-zone --dns-name=retail.example. --description="public zone"
gcloud dns record-sets create shop.retail.example. --zone=retail-zone --type=A --ttl=300 \
  --rrdatas=$(gcloud compute addresses describe web-ip --global --format="value(address)")
```

Cree una HA VPN al centro de datos con dos túneles y un Cloud Router para BGP:

```bash
gcloud compute vpn-gateways create ha-gw --network=retail-vpc --region=europe-west4
gcloud compute routers create vpn-router --network=retail-vpc --region=europe-west4 --asn=64514
gcloud compute external-vpn-gateways create onprem-gw --interfaces=0=203.0.113.10,1=203.0.113.11
gcloud compute vpn-tunnels create tun0 --region=europe-west4 --vpn-gateway=ha-gw --interface=0 \
  --peer-external-gateway=onprem-gw --peer-external-gateway-interface=0 \
  --shared-secret="$SECRET" --router=vpn-router --ike-version=2
```

Un segundo túnel en la interfaz 1 completa el par, y las sesiones BGP del router intercambian rutas. Use Secret Manager para el secreto compartido.

### Guía de decisión para enlaces híbridos

| Situación | Elección |
|---|---|
| Necesita conectividad cifrada esta semana | HA VPN |
| Tráfico sostenido de varios gigabits, baja latencia | Dedicated Interconnect |
| No tiene presencia de colocation cerca de Google | Partner Interconnect |
| Dos VPC en Google Cloud | Peering de VPC o Shared VPC |

### Niveles de red Premium y Standard

El tráfico entre los usuarios y Google puede viajar por la red troncal de Google durante la mayor parte de su recorrido (nivel Premium) o salir de la red de Google cerca de la región de origen y cruzar internet público (nivel Standard). Premium es el predeterminado y es necesario para el balanceo de carga global con una única dirección anycast. El nivel Standard es más barato y encaja con servicios regionales donde la latencia hacia usuarios lejanos importa menos. El nivel se elige en la dirección IP o en la regla de reenvío, y una pregunta de examen que menciona "el coste más bajo para una herramienta interna regional" puede apuntar al nivel Standard, mientras que "la latencia más baja en todo el mundo" apunta a Premium.

### Proteger la puerta de entrada

Asocie una política de seguridad de **Cloud Armor** al servicio de backend para filtrar por rango de IP, país o un conjunto de reglas WAF predefinidas, y para limitar la frecuencia de los clientes abusivos. Use **certificados gestionados por Google**, para que la renovación no requiera ninguna acción, y configure una redirección de HTTP a HTTPS con una segunda regla de reenvío o con una redirección en el mapa de URL. Para servicios privados, un **Application Load Balancer interno** usa una subred solo-proxy en la región, que debe crearse antes de que el balanceador funcione. Un error habitual es crear el balanceador interno, ver que no hay backends sanos y olvidar la regla de cortafuegos de la comprobación de estado o la subred solo-proxy.

### Resolución de nombres dentro y fuera

Las zonas DNS privadas de Cloud DNS se asocian a redes VPC, así que `db.internal.retail.example` solo se resuelve dentro. Para resolver nombres locales desde Google Cloud, cree una **zona de reenvío** que envíe las consultas de `corp.example` a los servidores DNS locales a través de la VPN o de Interconnect. Para que los equipos locales resuelvan nombres privados de Google Cloud, cree una **política de servidor de entrada** que ofrezca una dirección interna a la que consultar. Además, mantenga los TTL bajos antes de una migración o de un corte, por ejemplo 60 segundos un día antes, para que los clientes recojan un cambio con rapidez.

## Puntos críticos operativos

- **Olvidar las reglas de cortafuegos de las comprobaciones de estado.** El balanceador informa de que no hay backends sanos.
- **Elegir un balanceador HTTP(S) para tráfico que no es HTTP.** Use un Network Load Balancer para TCP o UDP.
- **Esperar que el peering de VPC sea transitivo.** Haga peering de cada pareja o use un diseño de concentrador.
- **Un único túnel VPN.** El SLA del 99,99 por ciento exige la configuración HA con redundancia en ambos lados.
- **Suponer que el tráfico de Interconnect va cifrado.** Añade MACsec o una VPN superpuesta.
- **Esperar a un certificado gestionado.** Los certificados gestionados por Google se aprovisionan después de que el DNS apunte al balanceador.

:::warning Adapte el alcance y el protocolo del balanceador a la ubicación del cliente
Use un **Application Load Balancer externo** para el enrutamiento HTTP/HTTPS global con mapas de URL y el WAF de Cloud Armor, un **Application Load Balancer interno regional** para cargas HTTP privadas de VPC, y un **Network Load Balancer passthrough** cuando los clientes deban conservar la IP de origen o utilizar protocolos TCP/UDP que no sean HTTP.
:::

:::predict Un centro de datos local necesita conectividad privada cifrada con una VPC de Google Cloud a través de internet público en un plazo de dos horas para una prueba piloto. ¿Qué opción híbrida se puede desplegar más rápido?
**Cloud VPN** (HA VPN) puede desplegarse en minutos sobre internet público mediante túneles IPsec. Reserve **Cloud Interconnect** (Dedicated o Partner) para circuitos privados coherentes, de alto ancho de banda y baja latencia, que tardan más en aprovisionarse.
:::

:::exam-lens Qué evalúa el examen
- Elija un balanceador de carga según el protocolo, el ámbito y las necesidades de IP del cliente.
- Describa los bloques de construcción de un balanceador HTTP(S) y sus comprobaciones de estado.
- Elija zonas de Cloud DNS públicas o privadas.
- Elija entre HA VPN, Dedicated y Partner Interconnect.
- Sabe que el peering no es transitivo y que los rangos no pueden solaparse.
:::
