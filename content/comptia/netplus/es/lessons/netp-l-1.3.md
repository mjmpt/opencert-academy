---
id: netp-l-1.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: es
title: "Conceptos de nube: modelos, servicios y redes virtuales"
summary: "Modelos de despliegue y de servicio, funciones de red virtualizadas y los bloques básicos de una red virtual en un proveedor de nube."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/cloud_computing
    title: "Cloud computing (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["cloud"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Migración lift-and-shift expone subredes públicas mal configuradas
Un minorista quiere lanzar una tienda web de temporada en seis semanas. Comprar servidores, instalarlos en rack y esperar a que llegue un circuito tardaría doce. El arquitecto propone alojar la tienda en una nube pública, mantener por ahora la base de datos de clientes en las instalaciones propias y conectar ambos lados de forma privada. El técnico de red debe entender el vocabulario de ese diseño: qué modelo es, quién administra cada capa y cómo es una red virtual dentro del proveedor.
:::

## Comparar IaaS, PaaS, SaaS y modelos de despliegue en la nube

### La definición del NIST

El NIST describe la computación en la nube como un modelo de acceso de red bajo demanda a un conjunto compartido de recursos configurables, que se pueden aprovisionar con un esfuerzo de gestión mínimo. Las características clásicas son el autoservicio bajo demanda, el acceso amplio a la red, la agrupación de recursos, la elasticidad rápida y el servicio medido.

### Modelos de despliegue

| Modelo | Quién lo usa | Implicación para la red |
|---|---|---|
| Público | Muchos clientes comparten la infraestructura de un proveedor | Se accede por Internet o por enlaces privados |
| Privado | Una sola organización, en las instalaciones o alojado | Usted diseña la red |
| Híbrido | Privado más público, conectados | Necesita un enlace seguro y un direccionamiento coherente |
| Comunitario | Organizaciones con requisitos compartidos | Gobierno compartido |
| Multinube | Varios proveedores | Necesita un plan de conectividad y seguridad por proveedor |

### Modelos de servicio

| Modelo | Lo gestiona usted | Lo gestiona el proveedor | Ejemplo |
|---|---|---|---|
| IaaS | SO, middleware, aplicaciones, reglas de red | Hardware, virtualización, centro de datos | Máquinas virtuales, redes virtuales |
| PaaS | Aplicación y datos | Entorno de ejecución, SO, hardware | Base de datos gestionada, plataforma de aplicaciones |
| SaaS | Configuración y usuarios | Todo lo demás | Correo electrónico alojado, CRM |
| DaaS | Imágenes de escritorio y políticas | Alojamiento de los escritorios virtuales | Escritorios alojados en la nube |

El **modelo de responsabilidad compartida** dice que el proveedor protege la nube en sí y el cliente protege lo que pone en ella. Una regla de cortafuegos del cliente que expone una base de datos es responsabilidad del cliente.

### Características que menciona el examen

- La **elasticidad** añade y quita recursos de forma automática según cambia la demanda. La **escalabilidad** es la capacidad de crecer, ya sea escalando verticalmente (una máquina más grande) u horizontalmente (más máquinas).
- La **multitenencia** permite que varios clientes compartan la misma infraestructura con aislamiento lógico.
- La **agrupación de recursos** y el **uso medido** permiten al proveedor facturar según el consumo.

### Funciones de red virtualizadas

La **virtualización de funciones de red (NFV)** ejecuta funciones como routers, cortafuegos y balanceadores de carga como software en servidores estándar, en lugar de equipos dedicados. La **red definida por software (SDN)** separa el plano de control (las decisiones) del plano de datos (el reenvío) y los gestiona mediante un controlador central y APIs.

### Bloques básicos de la red virtual

Los proveedores de nube usan objetos parecidos con nombres distintos:

| Concepto | Significado |
|---|---|
| Nube privada virtual / red virtual (VPC, VNet) | Un espacio de direcciones privado y aislado que usted define, como `10.20.0.0/16` |
| Subred | Una porción de la VPC colocada en una zona de disponibilidad |
| Tabla de rutas | Reglas que envían el tráfico a destinos locales, Internet, NAT o VPN |
| Puerta de enlace de Internet | Da a las subredes públicas una ruta hacia Internet y desde Internet |
| Puerta de enlace NAT | Permite que las instancias privadas inicien conexiones salientes sin ser accesibles desde fuera |
| Grupo de seguridad | Reglas de permiso con estado sobre una NIC virtual o una instancia |
| ACL de red | Reglas de permiso y denegación sin estado sobre una subred |
| NIC virtual e IP elástica o pública | Conectan las instancias a las subredes y les dan direcciones públicas |

La planificación de direcciones usa el espacio privado de la RFC 1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`). Si los rangos se solapan con los de las instalaciones propias, el enrutamiento híbrido es imposible, así que primero planifica bloques únicos. Dentro del centro de datos, tecnologías de superposición como VXLAN (RFC 7348) transportan segmentos de capa 2 sobre una red de capa 3 y permiten muchos más segmentos que las 4094 VLAN de 802.1Q.

## Diseñar subredes VPC, grupos de seguridad y tablas de rutas

Para la tienda web, el arquitecto diseña esto:

```
On-premises 192.168.0.0/16                Cloud VPC 10.20.0.0/16
  DB server 192.168.5.20   <== VPN ==>     public subnet  10.20.1.0/24 (load balancer)
                                           private subnet 10.20.2.0/24 (web servers)
                                           NAT gateway for patches
```

1. Cree la VPC `10.20.0.0/16`. No se solapa con `192.168.0.0/16`.
2. Cree una subred pública (la tabla de rutas tiene `0.0.0.0/0` apuntando a la puerta de enlace de Internet) y una subred privada (ruta `0.0.0.0/0` hacia la puerta de enlace NAT).
3. Coloque el balanceador de carga en la subred pública y los servidores web en la privada.
4. Añada reglas en los grupos de seguridad: el balanceador de carga permite TCP 443 desde cualquier origen, los servidores web permiten TCP 8080 solo desde el grupo del balanceador, y la base de datos local permite TCP 5432 solo desde la subred web a través de la VPN.
5. Verifique desde un servidor web:

```
$ ip -br addr
eth0   UP   10.20.2.15/24
$ ip route
default via 10.20.2.1 dev eth0
10.20.0.0/16 dev eth0 proto kernel scope link src 10.20.2.15
$ nc -zv 192.168.5.20 5432
Connection to 192.168.5.20 5432 port [tcp/postgresql] succeeded!
```

Una subred pública se diferencia de una privada solo por su ruta hacia la puerta de enlace de Internet, no por su nombre. Si los servidores web no pudieran llegar a la base de datos, comprobarías en este orden: el estado del túnel VPN, la entrada de la tabla de rutas para `192.168.0.0/16`, el grupo de seguridad y, por último, el cortafuegos de las instalaciones propias.

### Modelos de nube comparados en un escenario

| Si el requisito es | Elija |
|---|---|
| Control del SO y de las reglas de red, migración directa de servidores (lift-and-shift) | IaaS |
| Los desarrolladores quieren un entorno de ejecución sin gestionar servidores | PaaS |
| Los usuarios necesitan correo electrónico sin trabajo de infraestructura | SaaS |
| Los datos deben quedarse en las instalaciones propias, pero se quiere capacidad adicional en picos | Híbrido |

Etiquete cada subred y tabla de rutas con su propietario y separe zonas públicas de ingreso de subredes privadas de bases de datos.

:::predict En una VPC en la nube, ¿qué distingue un grupo de seguridad con estado de una NACL sin estado?
El grupo de seguridad rastrea el estado de conexión y permite tráfico de retorno automáticamente; la NACL evalúa entrada y salida por separado.
:::

:::warning Evitar asumir que las subredes por defecto bloquean puertos de gestión
- **Espacios de direcciones solapados.** Dos sedes que usan `10.0.0.0/16` no se pueden enrutar entre sí sin NAT.
- **Suponer que el proveedor lo protege todo.** Los grupos de seguridad mal configurados y el almacenamiento abierto son responsabilidad del cliente.
- **Creer que una subred privada es privada por su nombre.** Solo decide la tabla de rutas.
- **Confundir filtros con estado y sin estado.** Los grupos de seguridad siguen las conexiones; las ACL de red no, y necesitan reglas de retorno.
- **Escalar verticalmente cuando hace falta escalar horizontalmente.** Una VM más grande no da alta disponibilidad.
- **Ignorar el coste de salida y la latencia.** Los datos que salen del proveedor normalmente se facturan, y la distancia añade retraso.
:::

:::exam-lens Alinear modelos de nube con la responsabilidad compartida
- Identifique el modelo de despliegue y el modelo de servicio a partir de una descripción.
- Sabe qué cambian NFV y SDN frente a los equipos dedicados.
- Nombre los bloques básicos de red en la nube (VPC, subred, puerta de enlace, grupo de seguridad, ACL) y explique qué hace cada uno.
- Explique con sus propias palabras la elasticidad, la escalabilidad y la multitenencia.
- Aplique la idea de responsabilidad compartida a una mala configuración.

Puntos clave:

- Público, privado, híbrido y comunitario describen dónde se ejecuta la nube; IaaS, PaaS y SaaS describen cuánto gestiona usted.
- El cliente siempre sigue siendo responsable de configurar el acceso a sus propios recursos.
- NFV virtualiza los equipos y SDN separa el control del reenvío.
- Una VPC es un espacio de direcciones aislado con subredes, tablas de rutas, puertas de enlace y filtros.
- La planificación de direcciones únicas y sin solapamientos es el primer paso de cualquier diseño híbrido.
:::
