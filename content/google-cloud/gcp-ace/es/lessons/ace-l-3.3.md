---
id: ace-l-3.3
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.3]
lang: es
title: "Gestionar redes: Shared VPC, peering y Private Service Connect"
summary: "Comparta redes entre proyectos con Shared VPC, conecte VPC con peering, publica servicios de forma privada y diagnostica la conectividad."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/shared-vpc
    title: "Shared VPC (Google Cloud)"
    checked: 2026-11-23
    expect: ["shared vpc", "host project"]
  - url: https://cloud.google.com/vpc/docs/vpc-peering
    title: "VPC Network Peering (Google Cloud)"
    checked: 2026-11-23
    expect: ["peering"]
  - url: https://cloud.google.com/vpc/docs/private-google-access
    title: "Private Google Access (Google Cloud)"
    checked: 2026-11-23
    expect: ["private google access"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El minorista tiene ahora doce proyectos repartidos en tres departamentos, y cada uno creó su propia VPC. Los rangos solapados bloquean un peering previsto, las reglas de cortafuegos difieren entre equipos y el ingeniero de red no puede ver el tráfico entre proyectos. La dirección quiere una red gestionada de forma centralizada que los equipos de aplicaciones usen sin ser sus propietarios, además de una conexión privada con el servicio de un socio.
:::

## Shared VPC, peering y Private Service Connect
### Shared VPC

**Shared VPC** permite que una organización conecte recursos de varios proyectos a una misma red VPC que vive en un **proyecto host**. Los proyectos que la usan son **proyectos de servicio**. Las subredes pertenecen a la red del proyecto host, y los recursos de los proyectos de servicio, como VM y clústeres de GKE, obtienen IP internas de esas subredes. Los ingenieros centrales de red y seguridad gestionan las subredes, las reglas de cortafuegos, las rutas y la VPN en el proyecto host, y los equipos de aplicaciones crean recursos en sus propios proyectos de servicio, con su propia facturación, IAM y cuotas.

Requisitos y roles:

| Elemento | Detalle |
|---|---|
| Necesita una organización | Shared VPC solo está disponible dentro de una organización |
| Shared VPC Admin | `roles/compute.xpnAdmin`, habilita el proyecto host y asocia los proyectos de servicio |
| Acceso a nivel de subred | `roles/compute.networkUser` sobre una subred o el proyecto host permite a un usuario de un proyecto de servicio usarla |
| Un host por proyecto de servicio | Un proyecto de servicio se asocia a exactamente un proyecto host |
| El proyecto host no puede ser de servicio | Los roles son excluyentes |

Las concesiones `networkUser` a nivel de subred son el diseño de mínimo privilegio: el equipo de finanzas puede usar solo las subredes de finanzas, aunque la red sea compartida.

### VPC Network Peering

**VPC Network Peering** conecta dos redes VPC, en el mismo proyecto u organización o en otros distintos, mediante IP internas, a través de la red de Google sin pasarelas. Ambos lados deben crear un peering para que quede activo. Reglas clave:

- Las subredes con peering no pueden solaparse.
- El peering **no es transitivo**. Si A hace peering con B y B con C, A no puede llegar a C a través de B.
- Cada red mantiene sus propias reglas de cortafuegos y sus rutas, y las rutas personalizadas solo se intercambian si activa la importación y la exportación.
- El peering tiene límites en el número de peerings y de reglas de reenvío, que importan en diseños grandes.

### Elegir entre compartir y hacer peering

| Necesidad | Elección |
|---|---|
| Control central de una red que usan muchos equipos | Shared VPC |
| Conectar redes con propietarios independientes (socios, otras unidades de negocio) | Peering de VPC |
| Publicar un servicio a muchos consumidores sin exponer la red | Private Service Connect |
| Llegar a las API de Google de forma privada | Private Google Access o un endpoint de Private Service Connect |

### Private Service Connect

**Private Service Connect (PSC)** expone un servicio mediante un **endpoint** con una IP interna en la VPC del consumidor. El productor publica un **adjunto de servicio**. Los consumidores se conectan sin peering y sin preocuparse por los solapamientos, porque el tráfico pasa por traducción de direcciones de red. PSC también puede llegar a las API de Google y a servicios gestionados como Cloud SQL con direcciones privadas.

### Pruebas de conectividad y datos de flujo

**Network Intelligence Center** incluye Connectivity Tests, Network Topology y el panel de rendimiento. Los registros de flujo de VPC, el registro de reglas de cortafuegos y el duplicado de paquetes ofrecen evidencias para la resolución de problemas y la seguridad.

## Conectar proyectos sin solapar CIDRs

Cree el proyecto host y asocie dos proyectos de servicio. Necesita el rol Shared VPC Admin en la organización o en la carpeta:

```bash
gcloud compute shared-vpc enable net-hub-prod
gcloud compute shared-vpc associated-projects add ecom-web-prod-4821 --host-project=net-hub-prod
gcloud compute shared-vpc associated-projects add fin-app-prod-5530 --host-project=net-hub-prod
```

Permita a un equipo usar solo su propia subred:

```bash
gcloud compute networks subnets add-iam-policy-binding fin-eu4 \
  --project=net-hub-prod --region=europe-west4 \
  --member="group:finance-devs@retail.example" --role="roles/compute.networkUser"
```

Cree una VM en un proyecto de servicio sobre la subred compartida indicando la ruta completa de la subred:

```bash
gcloud compute instances create fin-report-1 --project=fin-app-prod-5530 --zone=europe-west4-a \
  --subnet=projects/net-hub-prod/regions/europe-west4/subnetworks/fin-eu4 --no-address
```

Para GKE en un proyecto de servicio, el agente de servicio de GKE y la cuenta de servicio de las API de Google también necesitan `roles/compute.networkUser` y `roles/container.hostServiceAgentUser` en el proyecto host.

Conecte por peering dos VPC independientes. El comando debe ejecutarse en ambos lados:

```bash
gcloud compute networks peerings create to-partner --network=retail-vpc \
  --peer-project=partner-prod-1 --peer-network=partner-vpc \
  --import-custom-routes --export-custom-routes
# the partner runs the mirror command from their project
gcloud compute networks peerings list --network=retail-vpc
```

Publique un servicio interno con Private Service Connect. El productor crea un adjunto de servicio, y el consumidor crea un endpoint:

```bash
gcloud compute service-attachments create orders-api \
  --region=europe-west4 --producer-forwarding-rule=orders-ilb-fr \
  --connection-preference=ACCEPT_MANUAL --consumer-accept-list=partner-prod-1=5 \
  --nat-subnets=psc-nat-subnet

gcloud compute addresses create orders-endpoint-ip --region=europe-west4 --subnet=partner-subnet
gcloud compute forwarding-rules create orders-endpoint --region=europe-west4 \
  --network=partner-vpc --address=orders-endpoint-ip \
  --target-service-attachment=projects/ecom-web-prod-4821/regions/europe-west4/serviceAttachments/orders-api
```

Revise las rutas y los cortafuegos efectivos de una VM, una vista rápida cuando falla una conexión:

```bash
gcloud compute networks get-effective-firewalls retail-vpc
gcloud compute routes list --filter="network:retail-vpc" --format="table(name,destRange,nextHopGateway,nextHopPeering,priority)"
```

### Orden de diagnóstico

1. ¿El origen y el destino comparten una VPC, un peering o una asociación de Shared VPC?
2. ¿Se solapan los rangos? El peering y la VPN no funcionarán si se solapan.
3. ¿Existe una ruta? Revise las rutas efectivas.
4. ¿Una regla de cortafuegos permite el flujo en la dirección correcta?
5. ¿Escucha el servicio, y está de acuerdo la comprobación de estado?

### Migrar doce redes de proyecto a una sola

El minorista no puede cambiar de golpe. Un plan realista tiene cuatro pasos. Primero, inventariar los rangos de cada proyecto y elegir un plan sin solapamientos para el nuevo proyecto host, con rangos que también eviten el centro de datos local. Segundo, construir la red del proyecto host con subredes personalizadas, una base de cortafuegos (denegar por defecto, y permisos de IAP y de comprobación de estado) y Cloud NAT. Tercero, mover las cargas de trabajo poco a poco: las VM no pueden cambiar de red en el sitio, así que cree instancias nuevas o plantillas de grupos de instancias gestionados en las subredes compartidas, desplace el tráfico mediante el balanceador de carga y elimine las antiguas. Los clústeres de GKE se recrean en las subredes compartidas con rangos secundarios. Cuarto, eliminar las VPC antiguas de los proyectos y, cuando una red antigua deba mantenerse un tiempo, hacerle peering con la VPC compartida como puente temporal, siempre que los rangos no se solapen.

La centralización también cambia las responsabilidades. El equipo de red es propietario de las subredes, las rutas y las reglas de cortafuegos, así que los equipos de aplicaciones deben pedir una regla para abrir un puerto. Resuélvalo con un proceso de autoservicio: un repositorio de Terraform para las reglas de cortafuegos revisado por el equipo de red, con destinos por cuenta de servicio para que cada equipo abra puertos solo para sus propias cargas. Use restricciones de política de organización como `compute.restrictSharedVpcSubnetworks` y `compute.restrictVpcPeering` para impedir que los proyectos creen conexiones no planificadas.

```oca-walkthrough
{
  "id": "ace-l-3-3-shared-vpc-psc",
  "mode": "flow",
  "platform": "Google Cloud VPC",
  "title": "Flujo de enrutamiento con Shared VPC y proyectos de servicio",
  "caption": "Cómo un proyecto host central comparte subredes con varios proyectos de servicio manteniendo el firewall centralizado.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "nodes": [
    {
      "id": "host",
      "label": "Proyecto host",
      "sub": "net-hub-prod (VPC + FW)"
    },
    {
      "id": "sub",
      "label": "Subred compartida",
      "sub": "europe-west1 /22"
    },
    {
      "id": "svc",
      "label": "Proyecto de servicio",
      "sub": "ecom-web-prod-4821"
    },
    {
      "id": "psc",
      "label": "Private Service Connect",
      "sub": "APIs privadas"
    }
  ],
  "steps": [
    {
      "label": "1. Proyecto host central",
      "note": "El equipo de red administra VPCs, subredes, Cloud Router, Cloud NAT y firewall en un proyecto central.",
      "activeNodes": [
        "host"
      ]
    },
    {
      "label": "2. Compartir subredes",
      "note": "Conceda compute.networkUser en subredes específicas a cada proyecto de servicio.",
      "activeNodes": [
        "sub"
      ]
    },
    {
      "label": "3. Desplegar cargas",
      "note": "Los equipos crean VMs y clústeres GKE en su propio proyecto de servicio conectado a la subred compartida.",
      "activeNodes": [
        "svc"
      ]
    },
    {
      "label": "4. Alcanzar APIs gestionadas",
      "note": "Private Service Connect expone endpoints privados sin límites de transitividad del peering VPC.",
      "activeNodes": [
        "psc"
      ]
    }
  ]
}
```

## Puntos críticos operativos

- **Suponer que el peering es transitivo.** Conecte cada pareja o use un concentrador con proxy o VPN.
- **Conceder `networkUser` sobre todo el proyecto host.** Prefiere las concesiones a nivel de subred.
- **Rangos solapados.** Bloquean el peering y los enlaces híbridos, y no se pueden arreglar sin recrear las subredes.
- **Olvidar el segundo lado de un peering.** El estado sigue INACTIVE hasta que existen ambos lados.
- **Usar Shared VPC sin una organización.** No está disponible.
- **Faltan los roles del agente de servicio de GKE.** La creación del clúster falla con errores de permisos en el proyecto host.

:::warning VPC Network Peering no es transitivo
Si la VPC A tiene peering con la VPC B y la VPC B tiene peering con la VPC C, las VM de A **no pueden** llegar automáticamente a las VM de C a través de B. Conecte A directamente con C, use **Private Service Connect** para API administradas o enrute mediante un dispositivo de red o una arquitectura de hub dedicada.
:::

:::predict Cinco equipos de aplicaciones necesitan un proyecto de Google Cloud propio para separar IAM y facturación, pero un equipo central de redes debe controlar todas las subredes, Cloud NAT y las reglas de firewall. ¿Qué arquitectura encaja?
**Shared VPC**. Cree un **proyecto host** central que contenga la VPC y sus subredes, adjunte cada proyecto de equipo como **proyecto de servicio** y conceda `roles/compute.networkUser` solo en las subredes que necesita cada equipo.
:::

:::exam-lens Qué evalúa el examen
- Elija Shared VPC, peering o Private Service Connect a partir del requisito.
- Nombre los roles de administración de Shared VPC y de uso de subredes.
- Enuncie los límites del peering: solapamiento, no transitividad y creación en ambos lados.
- Diagnostique la accesibilidad con rutas, cortafuegos y Connectivity Tests.
- Reconoce cuándo Private Google Access o PSC sustituyen a las rutas públicas.
:::
