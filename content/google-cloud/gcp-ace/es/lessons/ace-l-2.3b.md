---
id: ace-l-2.3b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: es
title: "Reglas de cortafuegos, rutas y Cloud NAT"
summary: "Controle el tráfico con reglas de cortafuegos de VPC y etiquetas o cuentas de servicio, entienda el enrutamiento y dé a las VM privadas acceso saliente con Cloud NAT."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/firewalls
    title: "VPC firewall rules (Google Cloud)"
    checked: 2026-11-23
    expect: ["implied", "priority"]
  - url: https://cloud.google.com/vpc/docs/routes
    title: "Routes (Google Cloud)"
    checked: 2026-11-23
    expect: ["routes"]
  - url: https://cloud.google.com/nat/docs/overview
    title: "Cloud NAT overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud nat"]
  - url: https://cloud.google.com/vpc/docs/using-firewalls
    title: "Use VPC firewall rules (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute firewall-rules create"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un nivel web en `app-eu4` debe aceptar HTTPS desde internet a través de un balanceador de carga, el nivel de base de datos solo debe aceptar conexiones del nivel web, y los administradores deben llegar a las VM sin IP públicas. Las VM privadas también necesitan descargar actualizaciones del sistema operativo. Una revisión de seguridad encontró una regla que permite SSH desde `0.0.0.0/0`. Tiene que rehacer las reglas y añadir acceso saliente.
:::

## Evaluación de firewall, rutas y Cloud NAT
### Reglas de cortafuegos de VPC

Las reglas de cortafuegos de VPC permiten o deniegan el tráfico hacia y desde las interfaces de las VM. Son **con estado**: cuando una conexión se permite en un sentido, las respuestas se permiten automáticamente. Cada regla tiene una dirección (entrada o salida), una prioridad de 0 a 65535 (gana el número más bajo), una acción (permitir o denegar), un destino (a qué VM se aplica la regla), un origen o destino, y protocolos y puertos.

Cada VPC tiene dos **reglas implícitas** que no puede eliminar: permitir toda la salida y denegar toda la entrada, ambas con la prioridad más baja (65535). Así que, por defecto, las VM pueden salir y nada puede entrar hasta que añada reglas de permiso. Los proyectos nuevos con la red `default` incluyen además reglas como `default-allow-ssh` y `default-allow-icmp`, que la mayoría de los equipos eliminan.

Los **destinos** pueden ser todas las instancias de la red, las instancias con una **etiqueta de red** concreta o las que ejecutan una **cuenta de servicio** concreta. Las cuentas de servicio son más sólidas que las etiquetas, porque solo las personas con el permiso de IAM adecuado pueden cambiar la cuenta que usa una VM, mientras que cualquiera que pueda editar una VM puede cambiar sus etiquetas. Los orígenes pueden ser rangos de IP, etiquetas o cuentas de servicio.

Las reglas de cortafuegos se aplican a nivel de VM, dentro de la VPC. Para reglas compartidas entre muchos proyectos, se pueden asociar **políticas de cortafuegos** a la organización o a las carpetas (políticas jerárquicas) o a una VPC, y pueden usar etiquetas seguras parecidas a las etiquetas de recursos. Orden de evaluación: primero las políticas jerárquicas, después las reglas de la VPC y las políticas de red según se hayan configurado, y por último las reglas implícitas.

### Rutas

Una **ruta** indica adónde enviar los paquetes para un rango de destino. Cada VPC tiene una **ruta predeterminada generada por el sistema** hacia la puerta de enlace de internet (`0.0.0.0/0`) y una **ruta de subred** para cada subred, que hace funcionar el tráfico interno. Puede añadir **rutas estáticas personalizadas**, por ejemplo para enviar tráfico a un dispositivo virtual de red, y **rutas dinámicas** aprendidas mediante Cloud Router y BGP desde VPN o Interconnect. Gana el destino más específico, y la prioridad desempata. Eliminar la ruta predeterminada quita el acceso a internet de las VM que la usan, lo que es una forma documentada de aislar una red.

### Cloud NAT

Una VM sin IP externa no puede llegar a internet para actualizaciones ni a API externas. **Cloud NAT** proporciona traducción de direcciones de red saliente mediante un **Cloud Router**, sin que ninguna VM esté en la ruta de datos. Permite que las VM privadas y los nodos de GKE inicien conexiones salientes, pero no permite conexiones entrantes no solicitadas desde internet. Cloud NAT es regional y se aplica a las subredes elegidas o a todas. No gestiona el tráfico hacia las API de Google cuando Private Google Access está activo, porque ese tráfico usa rutas internas.

### Acceso de administración sin IP públicas

El **reenvío TCP de Identity-Aware Proxy (IAP)** permite a los administradores llegar por SSH y RDP a las VM privadas después de que IAP compruebe su identidad. El cortafuegos debe permitir la entrada desde el rango de IAP `35.235.240.0/20` en el puerto correspondiente. OS Login vincula el acceso SSH a roles de IAM en lugar de claves gestionadas a mano.

## Rastrear tráfico de entrada, salida y privado

Elimine la regla peligrosa y cree las reglas específicas:

```bash
gcloud compute firewall-rules delete allow-ssh-anywhere -q

# HTTPS from Google Front Ends and health check ranges to web VMs (load balancer ranges)
gcloud compute firewall-rules create allow-lb-to-web \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:443 \
  --source-ranges=130.211.0.0/22,35.191.0.0/16 \
  --target-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Web tier to database tier only
gcloud compute firewall-rules create allow-web-to-db \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:5432 \
  --source-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com \
  --target-service-accounts=db-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Admin access through IAP
gcloud compute firewall-rules create allow-iap-ssh \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 --target-tags=admin-ssh
```

Conéctese mediante IAP:

```bash
gcloud compute ssh web-tool --zone=europe-west4-a --tunnel-through-iap
```

Dé a las VM privadas acceso saliente con un router y una puerta de enlace NAT:

```bash
gcloud compute routers create nat-router --network=retail-vpc --region=europe-west4
gcloud compute routers nats create nat-eu4 --router=nat-router --region=europe-west4 \
  --auto-allocate-nat-external-ips --nat-all-subnet-ip-ranges --enable-logging
```

Pruebe y depure. La herramienta **Connectivity Tests** analiza la accesibilidad según la configuración sin enviar paquetes, y el registro de las reglas de cortafuegos anota las coincidencias:

```bash
gcloud compute firewall-rules update allow-web-to-db --enable-logging
gcloud network-management connectivity-tests create web-to-db \
  --source-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1 \
  --destination-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/db-1 \
  --destination-port=5432 --protocol=TCP
```

### Ejemplo de prioridad de reglas

| Prioridad | Dirección | Acción | Coincidencia | Resultado |
|---|---|---|---|---|
| 1000 | Entrada | Permitir | tcp:443 desde los rangos del LB | VM web accesibles |
| 900 | Entrada | Denegar | tcp:443 desde 203.0.113.0/24 | Bloqueado, anula la prioridad 1000 |
| 65535 | Entrada | Denegar | todo (implícita) | Todo lo demás bloqueado |

Gana el número más bajo, así que la denegación de prioridad 900 vence al permiso de prioridad 1000 para ese rango.

El equivalente en Terraform de una regla es `google_compute_firewall` con `allow { protocol = "tcp" ports = ["5432"] }`, `source_service_accounts` y `target_service_accounts`.

### Diagnosticar una conexión bloqueada

Cuando el nivel web no puede llegar a la base de datos, trabaja desde el punto de vista del paquete. Primero confirma que ambas VM están en la misma VPC y que existe una ruta, lo que es automático para las subredes de una misma VPC. Segundo, lista las reglas de entrada que afectan a la base de datos: ¿hay alguna que permita tcp:5432 desde el origen del nivel web (rango, etiqueta o cuenta de servicio)? Tercero, revisa las prioridades: una denegación con un número más bajo que su permiso gana. Cuarto, comprueba si la VM de destino escucha realmente en ese puerto, porque un cortafuegos que permite el tráfico no puede ayudar a un servicio que no está en ejecución. Una prueba de conectividad cubre las tres primeras comprobaciones e informa de la regla exacta que descarta el paquete, y el registro de las reglas de cortafuegos muestra las coincidencias en directo en Cloud Logging, bajo el registro `compute.googleapis.com/firewall`.

La salida merece el mismo cuidado. La regla implícita que permite toda la salida a menudo se sustituye en entornos regulados por una regla explícita de denegación total de salida con prioridad baja, más permisos estrechos, por ejemplo hacia los rangos de las API de Google y la ruta de NAT. Si añade una denegación de salida, recuerde los destinos de Private Google Access, el servidor de metadatos en 169.254.169.254 y el DNS, o las VM dejarán de arrancar correctamente. En un escenario de examen que dice que una VM "no puede descargar paquetes", piense primero en Cloud NAT o en una IP externa que falta, después en las reglas de salida y por último en el DNS.

Las políticas de cortafuegos jerárquicas añaden una segunda capa para los equipos de seguridad. Una política en la organización puede permitir los rangos de IAP en todas partes y denegar rangos conocidos como maliciosos, con una acción `goto_next` que pasa el resto del tráfico a las reglas de la VPC. Así los administradores imponen una base común sin editar reglas en cada proyecto, mientras que los equipos de proyecto gestionan las reglas de la aplicación dentro de ella.

```oca-lab
{
  "id": "ace-l-2-3b-firewall-policy",
  "type": "policy",
  "title": "Auditoría de prioridades y etiquetas de firewall VPC",
  "prompt": "Configure las reglas mínimas para permitir HTTPS hacia VMs web, SSH solo desde el rango IAP y mantener denegado SSH público (0.0.0.0/0).",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "rules": [
    {
      "id": "fw-allow-https",
      "effect": "ALLOW",
      "subject": "0.0.0.0/0",
      "action": "tcp:443",
      "resource": "tag:web",
      "enabled": true
    },
    {
      "id": "fw-allow-ssh-iap",
      "effect": "ALLOW",
      "subject": "35.235.240.0/20",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": false
    },
    {
      "id": "fw-legacy-ssh-any",
      "effect": "ALLOW",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": true
    },
    {
      "id": "fw-deny-ssh-public",
      "effect": "DENY",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Cliente público conecta por HTTPS 443",
      "subject": "0.0.0.0/0",
      "action": "tcp:443",
      "resource": "tag:web",
      "expect": "ALLOW",
      "explain": "El acceso HTTPS público hacia las VMs etiquetadas como web está permitido."
    },
    {
      "label": "SSH administrativo vía Identity-Aware Proxy (IAP)",
      "subject": "35.235.240.0/20",
      "action": "tcp:22",
      "resource": "tag:web",
      "expect": "ALLOW",
      "explain": "Habilite la regla del rango IAP (35.235.240.0/20) para reenvío SSH seguro."
    },
    {
      "label": "Internet público intenta SSH directo 22",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "expect": "DENY",
      "explain": "Deshabilite la regla heredada 0.0.0.0/0 de SSH y bloquee el acceso público."
    }
  ]
}
```

## Puntos críticos operativos

- **Creer que la VPC permite todo el tráfico interno por defecto.** Solo la red `default` incluye esa regla. Las VPC personalizadas empiezan con entrada denegada.
- **Usar etiquetas como límites de seguridad.** Cualquiera que pueda editar una instancia puede añadir una etiqueta. Use cuentas de servicio para los niveles sensibles.
- **Olvidar los rangos de comprobación de estado.** El balanceador de carga marca los backends como no saludables si se bloquean las sondas desde `130.211.0.0/22` y `35.191.0.0/16`.
- **Permitir SSH desde internet.** Use el reenvío de IAP y OS Login.
- **Esperar que Cloud NAT permita la entrada.** Solo gestiona los flujos iniciados desde dentro.
- **La misma prioridad para permitir y denegar.** Con igual prioridad gana la denegación, así que mantenga una separación intencionada.

:::exam-lens Qué evalúa el examen
- Escriba una regla a partir de los requisitos: dirección, prioridad, destino, origen y puertos.
- Conoce las reglas implícitas y el efecto de la prioridad.
- Elija destinos por cuenta de servicio para un aislamiento más fuerte que con etiquetas.
- Dé acceso saliente a las VM privadas con Cloud NAT, y acceso de administración con IAP.
- Use las pruebas de conectividad y los registros de cortafuegos para diagnosticar el tráfico bloqueado.
:::
