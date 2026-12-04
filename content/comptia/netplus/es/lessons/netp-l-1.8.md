---
id: netp-l-1.8
exam: netplus
lang: es
title: "Entornos de red modernos: SDN, SASE, IoT y automatización"
summary: "Redes definidas por software, infraestructura como código, confianza cero, SASE, IoT y tecnología operativa, VXLAN y otras tendencias que cambian la forma de construir redes."
---


## Escenario

Un minorista abre diez tiendas nuevas al mes. Cada tienda necesita un router, Wi-Fi, lectores de tarjetas, cámaras y sensores inteligentes de estantería. Configurar cada sede a mano lleva a un técnico un día entero y produce pequeñas diferencias que causan caídas. El responsable de TI quiere que las tiendas nuevas se pongan en línea a partir de una plantilla, aislar los lectores de tarjetas de las cámaras y permitir que el personal de la tienda llegue a las aplicaciones en la nube sin una VPN hacia la sede central. Las herramientas son los temas de "red moderna": SDN y automatización, confianza cero, SASE y segmentación de IoT.

## Lo que necesita saber
### Redes definidas por software (SDN)

SDN separa el **plano de control** (donde se toman las decisiones) del **plano de datos** (donde se reenvían los paquetes). Un **controlador** programa los dispositivos mediante APIs. Una tercera capa es el **plano de gestión**, usado para la configuración. Sus beneficios son la política central, los cambios más rápidos y la visibilidad.

- **API norte**: de las aplicaciones al controlador (a menudo REST).
- **API sur**: del controlador a los dispositivos (NETCONF, RESTCONF, OpenFlow, gNMI).
- **Superposición y subyacente**: la red IP física es la subyacente, y los túneles como VXLAN forman la superposición y transportan los segmentos virtuales. VXLAN usa un identificador de red de 24 bits (VNI), lo que da unos 16 millones de segmentos frente a 4094 VLAN.
- Los **tejidos de centros de datos** usan EVPN con VXLAN. **SD-WAN** aplica la misma idea a la WAN.

### Infraestructura como código y automatización

La configuración se guarda como texto en un control de versiones, la revisan y la aplican herramientas, lo que proporciona cambios repetibles y auditables.

- Las **plantillas y variables** generan la configuración de cada dispositivo a partir de una sola fuente.
- La **orquestación** coordina muchos pasos entre dispositivos. La **automatización** realiza una sola tarea.
- Las **herramientas** incluyen Ansible, Terraform y scripts de Python, que se comunican con los dispositivos por SSH, NETCONF o APIs REST. NETCONF (RFC 6241) proporciona operaciones estándar para leer y editar la configuración.
- **Formatos de datos**: JSON, YAML y XML.
- El **aprovisionamiento sin contacto (ZTP)** permite que un dispositivo nuevo obtenga su configuración y su firmware en el primer arranque.
- La **deriva de configuración** es la diferencia entre la configuración prevista y la real. Compárela y corríjala de forma automática.

### Arquitectura de confianza cero

La confianza cero no asume confianza implícita por la ubicación en la red. NIST SP 800-207 describe la verificación continua de cada solicitud de acceso usando identidad, estado del dispositivo y contexto, con un punto de decisión de políticas y un punto de aplicación de políticas para cada recurso. Los objetivos: mínimo privilegio, microsegmentación y ninguna red interna plana. El **acceso de red de confianza cero (ZTNA)** da a un usuario acceso a una aplicación concreta en lugar de a toda la red.

### SASE y SSE

El **servicio de acceso seguro en el borde (SASE)** combina las capacidades de WAN (SD-WAN) con la seguridad entregada desde la nube: puerta de enlace web segura, agente de seguridad de acceso a la nube (CASB), ZTNA y cortafuegos como servicio. El **servicio de seguridad en el borde (SSE)** es la mitad de seguridad. El tráfico de las sucursales y de los usuarios remotos va al punto de presencia del proveedor más cercano, en lugar de dar un rodeo por la sede central.

### IoT y tecnología operativa

Los dispositivos del Internet de las cosas (cámaras, sensores, pantallas inteligentes, controles de edificios) son numerosos, a menudo tienen una seguridad débil y rara vez reciben actualizaciones. Segméntelos en su propia VLAN o SSID con listas de permitidos estrictas. Las tecnologías inalámbricas habituales son Zigbee, Z-Wave, Bluetooth de bajo consumo y Wi-Fi. La **tecnología operativa (OT)** y los sistemas **SCADA/ICS** controlan procesos físicos, usan protocolos especiales como Modbus y necesitan un aislamiento fuerte respecto de la red corporativa.

### Otros casos de uso en evolución

- **Adopción de IPv6** y **doble pila**.
- La **computación en el borde y en la niebla (fog)** sitúa el procesamiento cerca de la fuente de datos para reducir la latencia.
- **5G y redes celulares privadas** proporcionan WAN inalámbricas de baja latencia y redes de campus.
- Los **servicios de red como servicio** y la **red gestionada desde la nube** reducen los controladores locales.
- El **acceso definido por software** y el **NAC** asignan automáticamente usuarios y dispositivos a grupos.

### Tabla comparativa

| Enfoque | Problema que resuelve | Idea clave |
|---|---|---|
| SDN | Cambios lentos e inconsistentes | Controlador central y APIs |
| IaC / automatización | Errores manuales, deriva | Configuración como código en control de versiones |
| Confianza cero | Confianza plana interna | Verificar cada solicitud, mínimo privilegio |
| SASE | Retorno de tráfico y proliferación de herramientas | Red y seguridad entregadas desde la nube |
| Segmentación de IoT | Dispositivos débiles | Aislar y restringir por política |

## Cómo funciona en la práctica

El minorista construye una plantilla de tienda.

1. **Archivo de variables** de una tienda (YAML):

```yaml
store: S0412
wan_ip: 203.0.113.42/30
vlans:
  - { id: 10, name: pos,      subnet: 10.4.12.0/26 }
  - { id: 20, name: cameras,  subnet: 10.4.12.64/26 }
  - { id: 30, name: guest,    subnet: 10.4.12.128/25 }
```

2. Una plantilla genera la configuración del router y del conmutador, y una herramienta de automatización la aplica. Una tarea simplificada de Ansible:

```yaml
- name: Push store configuration
  hosts: store_routers
  gather_facts: false
  tasks:
    - name: Apply rendered config
      cisco.ios.ios_config:
        src: templates/store.j2
```

3. Con **ZTP** el router descarga su archivo en el primer arranque, así que ningún técnico tiene que iniciar sesión.
4. **Segmentación**: las reglas del cortafuegos permiten que `pos` llegue solo a la pasarela de pagos por TCP 443, permiten que `cameras` llegue solo al servidor de vídeo, y deniegan cualquier camino entre ellas.
5. **SASE**: el tráfico de la tienda hacia aplicaciones en la nube sale localmente por el punto de presencia de seguridad más cercano, sin pasar por la sede central.
6. **Verificación** de la política prevista:

```
$ ansible-playbook check.yml --check --diff
changed: [S0412] => (diff shows 2 lines differ on interface Vlan20)
```

Un diff en modo de comprobación muestra la deriva sin cambiar nada. El minorista lo ejecuta cada noche y abre una incidencia por cada diferencia.

Cuando se descubrió una cámara que hablaba con Internet, la segmentación lo convirtió en una corrección de una línea: añadir la regla de denegación en la VLAN `cameras` y enviarla a todas las tiendas en minutos.

## Errores comunes

- **Automatizar un mal diseño.** La automatización multiplica los errores tan rápido como multiplica los buenos cambios. Pruebe antes en un laboratorio o con el modo de comprobación.
- **Tratar la confianza cero como un solo producto.** Es una estrategia construida con identidad, estado del dispositivo, segmentación y monitorización.
- **Dejar IoT en la VLAN principal.** Una cámara comprometida llega entonces a la red del punto de venta.
- **Exponer el controlador.** Un controlador SDN con una contraseña débil controla toda la red. Protéjalo con MFA y una red de gestión.
- **Ignorar las credenciales de API.** Guarda los tokens en una bóveda, no en los scripts.
- **Suponer que SASE elimina la necesidad de SD-WAN o de un buen diseño local.** Lo complementa.

## Enfoque del examen

- Explique los planos de control, de datos y de gestión, y dónde encaja un controlador SDN.
- Nombre los usos de VXLAN, la infraestructura como código, ZTP y la detección de deriva.
- Describa la confianza cero y distíngala de la seguridad perimetral.
- Reconoce los componentes de SASE, SSE, ZTNA y CASB.
- Elija la segmentación para dispositivos IoT y OT.

## Resumen

- SDN centraliza las decisiones en un controlador y programa los dispositivos mediante APIs.
- La infraestructura como código y ZTP hacen que los cambios de red sean repetibles y auditables.
- La confianza cero verifica cada solicitud y limita el acceso a la aplicación.
- SASE entrega WAN y seguridad desde la nube, cerca de los usuarios.
- Los dispositivos IoT y OT pertenecen a segmentos aislados con un acceso mínimo.
