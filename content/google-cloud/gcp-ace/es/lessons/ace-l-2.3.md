---
id: ace-l-2.3
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: es
title: "Redes VPC, subredes y direccionamiento IP"
summary: "Diseñe y cree redes VPC en modo personalizado y subredes, reserve direcciones IP y use Private Google Access."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud)"
    checked: 2026-11-23
    expect: ["auto mode", "custom mode"]
  - url: https://cloud.google.com/vpc/docs/private-google-access
    title: "Private Google Access (Google Cloud)"
    checked: 2026-11-23
    expect: ["private google access"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Google Cloud)"
    checked: 2026-11-23
    expect: ["region", "zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un entorno de producción nuevo necesita una red. La empresa tiene un rango local de 10.0.0.0/8 en parte ya utilizado, espera ejecutar cargas de trabajo en dos regiones y quiere VM sin IP públicas que aun así lleguen a las API de Google. La red predeterminada del proyecto nuevo usa subredes creadas automáticamente que se solapan con partes del rango local. La sustituyes por un diseño planificado.
:::

## Diseño de VPC, subredes y direccionamiento IP
### Conceptos básicos de VPC

Una **red de nube privada virtual (VPC)** es una red definida por software, global, dentro de un proyecto. A diferencia de otras nubes, una VPC de Google Cloud es **global**: una misma red puede tener subredes en muchas regiones, y las VM de regiones distintas en la misma VPC pueden comunicarse por IP internas sin enrutamiento adicional. Las **subredes** son **regionales**, y cada subred tiene un rango IPv4 principal y, opcionalmente, rangos secundarios (usados para los Pods y los Services de GKE). El rango de una subred puede ampliarse, pero no reducirse.

### Modo automático y modo personalizado

| Modo | Qué hace | Uso |
|---|---|---|
| Modo automático | Crea una subred por región automáticamente a partir de un bloque fijo (10.128.0.0/9) | Solo pruebas rápidas |
| Modo personalizado | Crea cada subred y elige sus rangos | Producción y cualquier configuración híbrida |

Los rangos del modo automático pueden solaparse con redes locales u otras VPC, lo que bloquea el peering y la VPN. Los diseños de producción usan el modo personalizado. Una red en modo automático puede convertirse a modo personalizado, y ese cambio no se puede revertir. Google también crea una red `default` en los proyectos nuevos salvo que una política de organización lo evite, y viene con reglas de cortafuegos permisivas, así que la mayoría de las organizaciones la eliminan.

### Direcciones IP

- Las **IP internas** proceden de los rangos de las subredes. Pueden ser efímeras o estáticas reservadas.
- Las **IP externas** son públicas. Pueden ser efímeras o estáticas reservadas, y se facturan. Las VM sin una pueden usar Cloud NAT para salir a internet.
- Algunas direcciones de cada subred están reservadas: la dirección de red, la puerta de enlace predeterminada, la penúltima dirección y la de difusión. Eso significa que las primeras y las dos últimas direcciones que parecen utilizables no están disponibles para las VM.
- Los **rangos de IP de alias** permiten que una interfaz de VM tenga varias IP, que GKE usa para los Pods.

### Private Google Access

Una VM sin IP externa no puede llegar a las API de Google por internet. Activar **Private Google Access** en su subred permite que esas VM lleguen a las API y los servicios de Google mediante enrutamiento interno. Es un ajuste de la subred, no de la VM, y es la razón por la que una VM muy restringida puede seguir llegando a Cloud Storage o Artifact Registry. Para el acceso privado a servicios concretos de Google o de socios, **Private Service Connect** ofrece endpoints dentro de su VPC.

### Planificar los rangos

Planifique los rangos como una tabla antes de crear nada. Mantenga los rangos sin solapamientos con la red local, con otras VPC con las que podría hacer peering y entre ellos. Deje espacio para crecer: una /24 aloja unas 250 VM, y un clúster de GKE puede necesitar rangos secundarios de /14 o mayores según el número de Pods.

## Crear subredes en modo personalizado

Cree la VPC personalizada y dos subredes regionales con Private Google Access, registros de flujo y un rango secundario para GKE:

```bash
gcloud compute networks create retail-vpc --subnet-mode=custom --bgp-routing-mode=global

gcloud compute networks subnets create app-eu4 --network=retail-vpc \
  --region=europe-west4 --range=10.20.0.0/20 \
  --enable-private-ip-google-access --enable-flow-logs \
  --secondary-range=pods=10.64.0.0/14,services=10.68.0.0/20

gcloud compute networks subnets create app-eu1 --network=retail-vpc \
  --region=europe-west1 --range=10.21.0.0/20 \
  --enable-private-ip-google-access
```

Compruebe, reserve una dirección y amplíe una subred que se ha llenado:

```bash
gcloud compute networks subnets list --network=retail-vpc
gcloud compute addresses create ingress-ip --region=europe-west4
gcloud compute networks subnets expand-ip-range app-eu4 --region=europe-west4 --prefix-length=19
```

Elimine la red `default` insegura, después de confirmar que nada la usa:

```bash
gcloud compute firewall-rules list --filter="network:default" --format="value(name)" | xargs -r gcloud compute firewall-rules delete -q
gcloud compute networks delete default
```

La misma red en Terraform:

```hcl
resource "google_compute_network" "retail" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
  routing_mode            = "GLOBAL"
}

resource "google_compute_subnetwork" "app_eu4" {
  name                     = "app-eu4"
  region                   = "europe-west4"
  network                  = google_compute_network.retail.id
  ip_cidr_range            = "10.20.0.0/20"
  private_ip_google_access = true
}
```

### Un plan de rangos

| Finalidad | Rango | Región |
|---|---|---|
| Subred de aplicaciones | 10.20.0.0/20 | europe-west4 |
| Subred de aplicaciones | 10.21.0.0/20 | europe-west1 |
| Pods de GKE | 10.64.0.0/14 | europe-west4 |
| Services de GKE | 10.68.0.0/20 | europe-west4 |
| Local | 10.0.0.0/16 | fuera de Google Cloud |

Ninguno se solapa, lo que mantiene posibles la VPN y el peering más adelante.

### Leer un plan de red como un administrador

Al revisar un diseño, compruebe cuatro cosas. La primera es el **solapamiento**: liste todos los rangos, incluidos los locales, los de socios y los de otras VPC, y confirme que ninguno colisiona. La segunda es el **margen**: para cada subred estime el número de VM, de direcciones de balanceadores de carga internos y de nodos de GKE, y multiplíquelo por el crecimiento que espera en dos años. La tercera es la **ubicación**: subredes en las regiones donde se ejecutan las cargas, con una segunda región para la recuperación. La cuarta es la **salida**: decida cómo llegan a internet las VM privadas (Cloud NAT) y a las API de Google (Private Google Access o Private Service Connect).

Dos detalles provocan errores en el examen. El DNS interno funciona dentro de una VPC sin ninguna configuración: cada VM recibe un nombre como `web-tool.europe-west4-a.c.ecom-web-dev-4822.internal`, y Cloud DNS puede añadir zonas privadas para sus propios nombres. Y la VPC enruta automáticamente entre subredes, así que las VM de `europe-west4` y `europe-west1` pueden comunicarse cuando las reglas de cortafuegos lo permiten, y el tráfico entre regiones usa la red troncal de Google.

Para GKE, use clústeres nativos de VPC con rangos secundarios definidos en la subred. Así los Pods reciben IP de alias enrutables, lo que permite que las reglas de cortafuegos y los registros de flujo vean las direcciones de los Pods. Una subred con `purpose=PRIVATE` es una subred normal, mientras que existen propósitos especiales para las subredes solo-proxy que usan los balanceadores basados en Envoy y para Private Service Connect.

Los registros de flujo merecen una mención. Activar los registros de flujo de VPC en una subred muestrea los registros de tráfico para la resolución de problemas y el análisis de seguridad, con un coste proporcional al volumen. Actívelos en las subredes sensibles con una tasa de muestreo y unas opciones de metadatos que equilibren coste y detalle, y envíelos a un destino que gestione su equipo de seguridad.

## Puntos críticos operativos

- **Mantener la red predeterminada.** Tiene reglas amplias y rangos solapados. Sustitúyala.
- **Usar el modo automático en producción.** El solapamiento con la red local rompe los enlaces híbridos.
- **Planificar /24 para todo.** GKE y los clústeres grandes pueden agotar un rango pequeño, y no es posible reducirlo.
- **Olvidar Private Google Access.** Las VM privadas no llegarán a Cloud Storage ni a Artifact Registry.
- **Suponer que las subredes son globales.** Las subredes son regionales, mientras que la VPC es global.
- **Liberar una IP estática reservada que usa un registro DNS.** Lleve un registro de las reservas.

:::warning Las redes VPC son globales y las subredes son regionales
Una VPC de Google Cloud se extiende automáticamente por todo el mundo, sin dispositivos de enrutamiento adicionales entre regiones. Cada subred pertenece a **una región** y aloja VM en cualquier zona de esa región. Planifique rangos CIDR que no se solapen entre todas las subredes que podrían conectarse mediante peering con redes locales u otras VPC.
:::

:::predict Dos equipos crean VPC de modo personalizado y usan el rango de subred predeterminado `10.128.0.0/20` en `us-central1` porque parecía inocuo en sus notas de laboratorio. Más tarde intentan configurar **VPC Network Peering**. ¿Qué ocurre?
El peering falla porque los rangos IP de subred **no pueden solaparse** entre VPC emparejadas. Cambie el direccionamiento de una VPC antes de crear el peering, o reserve bloques CIDR únicos y sin solapamiento en un inventario central de IPAM antes de crear las subredes.
:::

:::exam-lens Qué evalúa el examen
- Elija el modo personalizado frente al automático y explique por qué.
- Sabe que las VPC son globales y las subredes son regionales.
- Use Private Google Access para que las VM sin IP externa lleguen a las API de Google.
- Cree redes, subredes y direcciones reservadas con gcloud.
- Planifique rangos sin solapamientos para híbridos y peering.
:::
