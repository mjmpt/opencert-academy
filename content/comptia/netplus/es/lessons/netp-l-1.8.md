---
id: netp-l-1.8
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.8]
lang: es
title: "Entornos de red modernos: SDN, SASE, IoT y automatización"
summary: "Redes definidas por software, infraestructura como código, confianza cero, SASE, IoT y tecnología operativa, VXLAN y otras tendencias que cambian la forma de construir redes."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["software"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, NETCONF (IETF)"
    checked: 2026-12-23
    expect: ["netconf"]
  - url: https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html
    title: "Validating tasks: check mode and diff mode (Ansible Community Documentation)"
    checked: 2026-12-23
    expect: ["check mode", "diff mode"]
  - url: https://docs.ansible.com/projects/ansible/latest/collections/cisco/ios/ios_config_module.html
    title: "Ansible Cisco IOS configuration module"
    checked: 2026-12-23
    expect: ["Apply templated configuration using content parameter", "set of commands"]
  - url: https://docs.ansible.com/projects/ansible/latest/network/user_guide/platform_ios.html
    title: "Ansible Cisco IOS platform connection settings"
    checked: 2026-12-23
    expect: ["network_cli", "cisco.ios.ios"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Despliegue en sucursales automatiza políticas VLAN con SDN y SASE
Un minorista abre diez tiendas nuevas al mes. Cada tienda necesita un router, Wi-Fi, lectores de tarjetas, cámaras y sensores inteligentes de estantería. Configurar cada sede a mano lleva a un técnico un día entero y produce pequeñas diferencias que causan caídas. El responsable de TI quiere que las tiendas nuevas se pongan en línea a partir de una plantilla, aislar los lectores de tarjetas de las cámaras y permitir que el personal de la tienda llegue a las aplicaciones en la nube sin una VPN hacia la sede central. Las herramientas son los temas de "red moderna": SDN y automatización, confianza cero, SASE y segmentación de IoT.
:::

## Comparar SDN, SD-WAN, SASE, IaC y redes IoT segmentadas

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

## Mantener dispositivos OT e IoT aislados de la LAN corporativa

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

Use `inventory.yml` para seleccionar el equipo piloto con IOS XE. Proporcione las credenciales del laboratorio por separado en la configuración del inventario. Este ejemplo usa `cisco.ios` 11.7.1 y la colección de conexión `ansible.netcommon`.

```yaml
stores:
  hosts:
    S0412:
      ansible_host: 192.0.2.12
  vars:
    ansible_connection: ansible.netcommon.network_cli
    ansible_network_os: cisco.ios.ios
```

Guarde el playbook como `check.yml` y la configuración breve de IOS XE como `templates/store.j2`. El ejemplo cambia una descripción y conserva la asignación VLAN existente del puerto.

```yaml
- name: Revisar la configuración del puerto de acceso de punto de venta
  hosts: stores
  gather_facts: false
  tasks:
    - name: Comparar la plantilla prevista con la configuración del dispositivo
      cisco.ios.ios_config:
        content: "{{ lookup('ansible.builtin.template', 'templates/store.j2') }}"
      register: proposed
    - name: Mostrar los comandos propuestos en modo de comprobación
      ansible.builtin.debug:
        var: proposed.commands
      when: ansible_check_mode
```

```text
interface GigabitEthernet1/0/20
 description POS checkout
```

3. Con **ZTP** el router descarga su archivo en el primer arranque, así que ningún técnico tiene que iniciar sesión.
4. **Segmentación**: las reglas del cortafuegos permiten que `pos` llegue solo a la pasarela de pagos por TCP 443, permiten que `cameras` llegue solo al servidor de vídeo, y deniegan cualquier camino entre ellas.
5. **SASE**: el tráfico de la tienda hacia aplicaciones en la nube sale localmente por el punto de presencia de seguridad más cercano, sin pasar por la sede central.
6. **Verificación** de la política prevista:

```
$ ansible-playbook -i inventory.yml check.yml --limit S0412 --check
changed: [S0412]
ok: [S0412] => {
    "proposed.commands": [
        "interface GigabitEthernet1/0/20",
        "description POS checkout"
    ]
}
```

Este resultado simulado muestra los comandos previstos. La tarea admite el modo de comprobación y en ese modo no aplica los comandos. Si la revisión requiere comparar el antes y el después, configure una tarea independiente que compare la configuración activa con la prevista. El minorista abre un ticket si aparecen cambios inesperados.

Cuando se descubrió una cámara que hablaba con Internet, la segmentación lo convirtió en una corrección de una línea: añadir la regla de denegación en la VLAN `cameras` y enviarla a todas las tiendas en minutos.

Guarde plantillas IaC en control de versiones con pruebas de laboratorio y revisión por pares antes de desplegar.

### Desplegar la automatización por etapas y conservar una reversión

Cada solicitud de cambio para las tiendas debe indicar la revisión de la plantilla, los sitios afectados, el responsable, la ventana, las VLAN esperadas y la revisión de recuperación. Otra persona revisa la configuración generada antes de llevarla a producción. Ejecute `ansible-playbook -i inventory.yml check.yml --syntax-check` y use el modo de comprobación en una tienda piloto. Revise los comandos y confirme que solo afectan a la interfaz prevista antes de aplicar cambios. Tras la aprobación, despliegue en la tienda piloto y confirme que el segmento de punto de venta llega al gateway de pagos por TCP 443, que las cámaras solo alcanzan su grabador y que las dos zonas no se comunican entre sí. Compruebe el estado del controlador y la configuración del dispositivo después del envío. Si aparece una ruta inesperada o una regla permisiva amplia, detenga el lote y restaure la última plantilla revisada mediante el proceso normal de cambios. Amplíe el despliegue en grupos pequeños solo cuando la tienda piloto pase las pruebas. Guarde la diferencia, los resultados, la aprobación y la revisión de reversión en el ticket.

:::predict ¿Qué cambio arquitectónico separa el plano de control del plano de datos para programación central?
Software-defined networking (SDN) centraliza el plano de control mientras los dispositivos ejecutan reenvío rápido.
:::

:::warning Evitar conectar sensores IoT sin gestionar a VLAN de usuarios o servidores
- **Automatizar un mal diseño.** La automatización multiplica los errores tan rápido como multiplica los buenos cambios. Pruebe antes en un laboratorio o con el modo de comprobación.
- **Tratar la confianza cero como un solo producto.** Es una estrategia construida con identidad, estado del dispositivo, segmentación y monitorización.
- **Dejar IoT en la VLAN principal.** Una cámara comprometida llega entonces a la red del punto de venta.
- **Exponer el controlador.** Un controlador SDN con una contraseña débil controla toda la red. Protéjalo con MFA y una red de gestión.
- **Ignorar las credenciales de API.** Guarda los tokens en una bóveda, no en los scripts.
- **Suponer que SASE elimina la necesidad de SD-WAN o de un buen diseño local.** Lo complementa.
:::

:::exam-lens Identificar paradigmas modernos de red y ventajas de automatización
- Explique los planos de control, de datos y de gestión, y dónde encaja un controlador SDN.
- Nombre los usos de VXLAN, la infraestructura como código, ZTP y la detección de deriva.
- Describa la confianza cero y distíngala de la seguridad perimetral.
- Reconoce los componentes de SASE, SSE, ZTNA y CASB.
- Elija la segmentación para dispositivos IoT y OT.

Puntos clave:

- SDN centraliza las decisiones en un controlador y programa los dispositivos mediante APIs.
- La infraestructura como código y ZTP hacen que los cambios de red sean repetibles y auditables.
- La confianza cero verifica cada solicitud y limita el acceso a la aplicación.
- SASE entrega WAN y seguridad desde la nube, cerca de los usuarios.
- Los dispositivos IoT y OT pertenecen a segmentos aislados con un acceso mínimo.
:::
