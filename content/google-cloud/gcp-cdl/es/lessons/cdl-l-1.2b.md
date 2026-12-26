---
id: cdl-l-1.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: es
title: "La red global de Google: direcciones IP, DNS, latencia, ancho de banda, regiones, zonas y ubicaciones perimetrales"
summary: "Las palabras de redes que usa el examen y cómo las regiones, zonas y ubicaciones perimetrales de Google Cloud trabajan juntas para dar velocidad y disponibilidad."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/geography-and-regions
    title: "Geography and regions (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones", "edge"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DNS", "domain"]
  - url: https://cloud.google.com/vpc/docs/ip-addresses
    title: "IP addresses (VPC documentation)"
    checked: 2026-11-24
    expect: ["IP address", "external"]
  - url: https://cloud.google.com/cdn/docs/overview
    title: "Cloud CDN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud CDN", "cache"]
  - url: https://docs.cloud.google.com/load-balancing/docs/application-load-balancer
    title: "Application Load Balancer overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["healthy backend", "capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket de venta de temporada: páginas lentas en la UE y riesgo de un solo centro de datos
Un minorista en línea con sede en Brasil se expande a Portugal y España. Los compradores europeos se quejan de que las páginas de producto tardan más de cuatro segundos en cargar y abandonan el carrito antes de promociones clave. El gerente de operaciones abre un ticket urgente con dos preguntas: "Por qué las páginas de la UE van lentas sobre nuestro enlace de 10 Gbps, y qué ocurre con los pedidos en vivo si el único centro de datos que aloja la tienda sufre una interrupción durante la venta?"
:::

## Conceptos básicos de redes para líderes en la nube

Responder preguntas sobre rendimiento geográfico exige cuatro términos fundamentales:

- **Direcciones IP**: identificadores numéricos únicos que permiten que los paquetes lleguen a su destino (`203.0.113.10` en IPv4; espacio mucho mayor en IPv6). Dentro de redes **Virtual Private Cloud (VPC)** de Google Cloud, las **IPs internas (privadas)** comunican VMs y servicios sin salir a internet, mientras las **IPs externas (públicas)** exponen puntos finales como balanceadores ante los compradores. Las direcciones pueden ser **efímeras** (temporales) o **estáticas** (reservadas de forma persistente).
- **Domain Name System (DNS)**: traduce nombres legibles como `shop.example.com` en direcciones IP. **Cloud DNS** ofrece el servicio DNS autoritativo distribuido globalmente con **zonas administradas**, evitando servidores DNS propios.
- **Latencia**: retraso de ida y vuelta entre usuario y servidor medido en milisegundos. La distancia física domina la latencia: un paquete que cruza el Atlántico desde Lisboa hasta São Paulo y vuelve agrega un retraso inevitable.
- **Ancho de banda**: volumen máximo de datos que transporta un enlace por segundo (como 1 Gbps o 10 Gbps). Piense en una autopista: el **ancho de banda** es la cantidad de carriles; la **latencia** es cuánto dura el viaje. Ampliar de 1 Gbps a 10 Gbps ensancha la vía sin acortar el océano.

## Regiones, zonas, alcances y ubicaciones perimetrales

Google Cloud organiza su infraestructura física mundial en límites de confiabilidad anidados:

| Componente de red | Definición | Propósito principal de negocio |
|---|---|---|
| **Región** | Área geográfica distinta con varias zonas (ej. `europe-southwest1`, `southamerica-east1`) | Baja latencia cerca de clientes, cumplimiento de **residencia de datos** |
| **Zona** | Área de despliegue aislada dentro de una región (ej. `europe-southwest1-a`) | Aislamiento de fallos; energía, refrigeración y red independientes |
| **Ubicación perimetral (PoP)** | Punto de entrada que une la red privada de Google con ISPs locales | Entrada de baja latencia y almacenamiento en caché con **Cloud CDN** |
| **Red privada global** | Backbone dedicado de fibra submarina y terrestre de Google | Mantiene el tráfico fuera de saltos congestionados del internet público |

Los recursos en la nube operan con **alcances** específicos:

- **Recursos zonales**: viven dentro de una sola zona (por ejemplo, una VM de Compute Engine y su disco persistente). Si esa zona falla, la VM se detiene.
- **Recursos regionales**: abarcan múltiples zonas dentro de una región (por ejemplo, un grupo de instancias administrado regional o un bucket regional de Cloud Storage). Sobreviven automáticamente al fallo de una zona.
- **Recursos multirregionales y globales**: se distribuyen entre geografías amplias o redes perimetrales mundiales (por ejemplo, buckets multirregionales de Cloud Storage, bases multirregionales de Spanner, Cloud DNS y Application Load Balancers externos globales).

La regla arquitectónica central de Google Cloud permanece clara: **distribuya en múltiples zonas** dentro de una región para sobrevivir a fallos de zona; **replique en múltiples regiones** para sobrevivir a un desastre regional completo.

## Acelerar tráfico global con Cloud CDN y balanceo de carga

Las solicitudes de un comprador de Madrid entran en la red de Google por un punto de presencia cercano a través de su proveedor de internet. **Cloud CDN** puede responder desde la caché perimetral con una imagen o una hoja de estilos. Un fallo de caché o una solicitud dinámica de pago puede llegar al origen. En este ejemplo, el **global external Application Load Balancer** usa Premium Tier y puede seleccionar un backend cercano, saludable y con capacidad. Si el más cercano no puede atender la solicitud, puede usar otra región configurada.

## Elegir regiones por costo, sostenibilidad y cumplimiento

Seleccionar una región equilibra cuatro criterios de negocio simultáneamente, no solo cercanía:

1. **Latencia hacia usuarios objetivo**: aloje tiendas orientadas al cliente cerca de concentraciones principales de compradores.
2. **Residencia y soberanía de datos**: ciertas leyes de privacidad o reguladores sectoriales exigen que los registros personales permanezcan dentro de países o bloques específicos (por ejemplo, regiones de la UE).
3. **Disponibilidad de servicios y precios**: las tarifas varían levemente según costos locales de energía, impuestos y bienes raíces; ciertas GPUs o funciones nuevas llegan primero a regiones principales.
4. **Huella de carbono**: Google publica métricas regionales de intensidad de carbono para que los equipos ubiquen procesos batch en regiones más limpias cuando la latencia lo permite.

:::predict Un equipo de producto reporta compras lentas en Europa y pide ampliar el enlace del servidor de São Paulo de 1 Gbps a 10 Gbps. Eso resolverá el problema?
**No.** Ampliar el enlace aumenta el **ancho de banda**, no la **latencia**. Como las peticiones europeas siguen cruzando un océano hacia Brasil y regresando, el retraso de ida y vuelta permanece alto. Resuélvalo desplegando un backend regional en Europa (como `europe-southwest1`) detrás de un balanceador global y almacenando activos estáticos en caché con **Cloud CDN**.
:::

## Rediseñar la tienda del minorista en dos regiones

```text
1. DNS (Cloud DNS):
   shop.example.com  A  ->  una única dirección IP externa estática global

2. Enrutamiento (Global external Application Load Balancer):
   Backend 1: southamerica-east1 (grupo de instancias administrado en las zonas a, b, c)
   Backend 2: europe-southwest1  (grupo de instancias administrado en las zonas a, b, c)
   Política: preferir backends regionales saludables cercanos que tengan capacidad disponible

3. Almacenamiento en caché perimetral (Cloud CDN):
   Almacenar imágenes de productos, CSS, JS y fuentes en PoP perimetrales cercanos

4. Capa de datos:
   Catálogo replicado en ambas regiones; pedidos globales en una base de datos multirregional
```

Durante la operación normal, los compradores de Madrid consumen cachés perimetrales y servidores locales en milisegundos. Si falla la zona `europe-southwest1-a` durante la venta, las zonas `b` y `c` absorben la carga sin problemas. Si toda la región de Madrid sufre una interrupción grave, el balanceador global redirige limpiamente hacia São Paulo para mantener los cobros en línea. La empresa obtuvo alcance global y alta disponibilidad en minutos sin comprar centros de datos en el extranjero.

## Evitar fragilidad de una sola zona y sorpresas DNS

Muchas caídas tempranas en la nube no provienen de fallos regionales, sino de topologías evitables. Desplegar una base de datos productiva en una sola zona sin réplica en espera crea un **punto único de fallo**. Asimismo, asignar una IP externa **efímera** directamente a una VM y apuntar el DNS a ella implica que cualquier reconstrucción rompe el acceso hasta que el caché DNS caduque. Usar **IPs externas estáticas** asociadas a balanceadores administrados, junto con verificaciones de estado multizona, mantiene el enrutamiento automático y predecible.

## Conectar oficinas locales a VPCs globales

Los minoristas y empresas híbridas conectan tiendas o sedes centrales a sus VPCs de Google Cloud mediante **Cloud VPN** (túneles IPsec cifrados sobre el internet público para caudal moderado) o **Cloud Interconnect** (enlaces privados dedicados de fibra fuera del internet público para alto ancho de banda predecible). Cuando el tráfico alcanza la ubicación perimetral más cercana, el backbone privado global de Google lo transporta con rapidez hacia las regiones destino. Pruebe siempre las rutas de failover trimestralmente drenando una zona backend con tráfico bajo para confirmar que las verificaciones y registros de Cloud DNS funcionen antes de las campañas pico.

:::warning Las ubicaciones perimetrales no ejecutan toda su pila de aplicación
Las ubicaciones perimetrales terminan conexiones, defienden contra DDoS y almacenan activos estáticos en caché con **Cloud CDN**. El cómputo dinámico, las APIs y las bases relacionales siguen ejecutándose dentro de **regiones y zonas** de Google Cloud. Elija regiones con cuidado porque la ubicación de almacenamiento determina la **residencia de datos** regulatoria.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-1.2b
Explique **direcciones IP (internas vs. externas, estáticas vs. efímeras)**, **Cloud DNS**, **latencia vs. ancho de banda**, y cómo **regiones**, **zonas** y **ubicaciones perimetrales** se combinan para rendimiento y tolerancia a fallos. Recuerde: **multizona = alta disponibilidad zonal**, **multirregión = recuperación regional ante desastres**, y **Cloud CDN** resuelve la latencia de activos estáticos cerca del usuario final.
:::
