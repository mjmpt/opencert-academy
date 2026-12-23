---
id: cc-l-4.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-4.2
lang: es
title: 'Arquitectura de seguridad de red: segmentación, DMZ, VLAN, confianza cero y acceso remoto seguro'
summary: 'Cómo diseñar redes que limiten el daño: segmentación con subredes y VLAN, una DMZ para los servicios públicos, microsegmentación, control de acceso a la red, principios de confianza cero y acceso remoto seguro, además de dónde deben ubicarse los dispositivos IoT y OT.'
sources:
- url: https://csrc.nist.gov/glossary/term/demilitarized_zone
  title: Demilitarized zone (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - demilitarized zone
- url: https://csrc.nist.gov/pubs/sp/800/207/final
  title: SP 800-207, Zero Trust Architecture (NIST)
  checked: 2026-12-23
  expect:
  - zero trust
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-12-23
  expect:
  - firewall
---

:::brief Una red plana permite que el malware alcance la VLAN financiera
Una universidad tiene una sola red plana y grande. Las laptops de los estudiantes, las PC del personal, los instrumentos de laboratorio, las cámaras del edificio, el servidor de nóminas y el sitio web público comparten el mismo rango de direcciones. Cuando la laptop de un estudiante se infecta con un gusano, llega al servidor de nóminas y a dos instrumentos de laboratorio en menos de una hora. La revisión del incidente concluye que el diseño de la red convirtió una infección pequeña en una grande. Al arquitecto de seguridad de red se le pide rediseñar la red para que un solo dispositivo comprometido no pueda alcanzarlo todo.
:::

## Diseñar segmentación, DMZ, VLAN, Zero Trust y acceso remoto seguro

### Por qué importa la arquitectura

Una **red plana** permite que cualquier dispositivo hable con cualquier otro. Si un dispositivo se ve comprometido, el atacante puede moverse libremente, lo que se llama **movimiento lateral**. La arquitectura de seguridad usa la **segmentación** y rutas controladas entre zonas para limitar lo que cada dispositivo puede alcanzar. Esto respalda la defensa en profundidad y el mínimo privilegio a nivel de red.

### Segmentación

La **segmentación de red** divide una red en zonas más pequeñas con controles entre ellas:

- Las **subredes** dividen los rangos de direcciones IP, y los enrutadores o cortafuegos controlan el tráfico entre ellas.
- Las **VLAN (redes locales virtuales)** separan lógicamente el tráfico en los mismos conmutadores físicos, en la capa 2. Cada VLAN es su propio dominio de difusión. El tráfico entre VLAN pasa por un enrutador o un cortafuegos, donde se aplican las reglas.
- La **separación física (air gap)** mantiene las redes críticas completamente desconectadas. Es poco frecuente, pero se usa en algunos sistemas industriales y clasificados.

Zonas típicas: usuarios, servidores, gestión, invitados, IoT, sistemas de pago, desarrollo y producción. Cada zona recibe reglas basadas en lo que necesita.

### La DMZ

Una **zona desmilitarizada (DMZ)**, también llamada **subred filtrada**, es un segmento de red entre internet y la red interna. Aloja **servicios expuestos al público**, como servidores web, retransmisores de correo y servidores DNS. Los cortafuegos permiten:

- De internet a la DMZ: solo los puertos necesarios (como el 443 hacia el servidor web).
- De la DMZ a la red interna: muy poco, solo conexiones específicas (como el servidor web hacia un puerto de la base de datos).
- De internet a la red interna: nada directamente.

Si un servidor de la DMZ se ve comprometido, el atacante sigue fuera de la red interna.

### Microsegmentación

La **microsegmentación** aplica reglas muy finas, hasta cargas de trabajo o aplicaciones individuales, a menudo mediante redes definidas por software o cortafuegos de host en centros de datos y nubes. Dos servidores en la misma subred aún pueden tener bloqueada la comunicación entre sí, a menos que una regla lo permita.

### Control de acceso a la red

El **control de acceso a la red (NAC)** verifica los dispositivos antes de que se unan a la red. Mediante estándares como **802.1X**, puede autenticar al usuario o al dispositivo, comprobar su estado (con parches, antivirus en ejecución) y colocar el dispositivo en la VLAN correcta, o en una VLAN de cuarentena si no cumple.

### Confianza cero

La **confianza cero** supone que no hay confianza implícita basada en la ubicación en la red. NIST SP 800-207 describe la arquitectura de confianza cero como el paso de defensas basadas en perímetros de red estáticos a defensas centradas en usuarios, activos y recursos. Ideas clave:

- Cada solicitud de acceso se autentica y se autoriza, usando la identidad, el estado del dispositivo y el contexto.
- El acceso se concede por sesión y por recurso, con mínimo privilegio.
- Se supone que la red es hostil, así que el tráfico se cifra y se monitoriza.
- Un **punto de decisión de políticas** decide, y un **punto de aplicación de políticas** permite o bloquea.

La confianza cero no elimina la segmentación; agrega verificaciones basadas en la identidad en cada acceso.

### Acceso remoto seguro

El personal que trabaja desde casa o viaja necesita acceso a los recursos internos:

- **VPN** con MFA: un túnel cifrado hacia la red. Es tradicional, pero a menudo da acceso amplio a la red.
- **Acceso a red de confianza cero (ZTNA)**: da acceso solo a aplicaciones específicas, después de verificar la identidad y el dispositivo, sin colocar el dispositivo en la red interna.
- **Servidores de salto / bastiones**: servidores reforzados por los que deben pasar los administradores para llegar a las interfaces de gestión, con registro.
- **Pasarelas de escritorio remoto** en lugar de RDP abierto a internet.

### Dispositivos IoT y OT

Los dispositivos de **Internet de las cosas (IoT)** (cámaras, sensores, televisores inteligentes) y la **tecnología operativa (OT)**, como los controles de edificios y los instrumentos de laboratorio, a menudo no pueden ejecutar antivirus, tienen configuraciones predeterminadas débiles y reciben pocas actualizaciones. Colóquelos en **segmentos dedicados** con reglas estrictas, cambie las credenciales predeterminadas y monitorícelos.

### Redes embebidas y en la nube

Las mismas ideas se aplican en la nube: redes virtuales, subredes, grupos de seguridad y puntos finales privados. La arquitectura en la nube puede facilitar la segmentación porque las reglas se definen como código.

### Documentar el diseño

Los diagramas de red y los mapas de flujos de datos deben mantenerse actualizados para que quienes responden sepan qué puede alcanzar a qué.

```oca-walkthrough
{
  "id": "cc-l-4-2-segmentation-zones",
  "mode": "flow",
  "platform": "Network Security Architecture",
  "title": "Segmentación por zonas desde Internet hasta la capa de datos",
  "caption": "Las zonas aisladas reducen el radio de impacto y obligan a inspeccionar cada frontera.",
  "trademark": "Diagrama ilustrativo alineado con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "nodes": [
    {
      "id": "inet",
      "label": "Internet no confiable",
      "sub": "Clientes externos"
    },
    {
      "id": "dmz",
      "label": "DMZ / Subred protegida",
      "sub": "Proxys web públicos"
    },
    {
      "id": "app",
      "label": "Zona interna de apps",
      "sub": "VLAN segmentada"
    },
    {
      "id": "data",
      "label": "Capa de datos restringida",
      "sub": "Sin Internet directo"
    }
  ],
  "steps": [
    {
      "label": "1. Llega una solicitud externa",
      "note": "El tráfico no confiable ingresa solo por controles perimetrales aprobados.",
      "activeNodes": [
        "inet"
      ]
    },
    {
      "label": "2. Terminación en DMZ",
      "note": "Los servidores públicos residen en la DMZ para no exponer directamente la LAN interna.",
      "activeNodes": [
        "dmz"
      ]
    },
    {
      "label": "3. Reenvío a zona de apps",
      "note": "Solo los protocolos autorizados cruzan hacia la VLAN interna de aplicaciones.",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "4. Consulta a capa de datos",
      "note": "La capa de datos acepta conexiones únicamente de identidades autorizadas.",
      "activeNodes": [
        "data"
      ]
    }
  ]
}
```

## Aplicar fronteras explícitas de confianza entre zonas

El nuevo diseño del arquitecto:

```text
Internet
  |
Cortafuegos perimetral (denegar por defecto)
  |-- DMZ: sitio web público, retransmisor de correo  (entrada 443/25; web -> BD 5432 solamente)
  |
Cortafuegos central entre las zonas internas
  |-- VLAN 10 PC del personal     -> servidores solo en puertos de aplicación
  |-- VLAN 20 Dispositivos de estudiantes -> solo internet; portal de la biblioteca 443
  |-- VLAN 30 Servidores (nóminas) <- desde la subred de la aplicación del personal y el servidor de salto de administración
  |-- VLAN 40 Instrumentos de laboratorio <- solo desde las PC del laboratorio; sin internet
  |-- VLAN 50 Cámaras/IoT        -> solo el grabador de video
  |-- VLAN 60 Gestión            <- solo el servidor de salto de administración con MFA
  |-- VLAN 99 Cuarentena (NAC)   -> solo el servidor de remediación
Acceso remoto: ZTNA para las aplicaciones del personal; VPN + MFA para administradores vía servidor de salto
NAC: 802.1X para el Wi-Fi del personal y de estudiantes; dispositivos desconocidos a cuarentena
```

### Repetir el gusano

Con el nuevo diseño, la laptop infectada de un estudiante está en la VLAN 20. Puede alcanzar internet y el portal de la biblioteca, pero el cortafuegos central le bloquea el acceso a las VLAN de servidores y laboratorio. El gusano queda contenido en una zona, y el IDS genera alertas por los intentos de escaneo en el cortafuegos.

### Despliegue

El equipo migra una zona por ventana de cambio de fin de semana, empezando por las cámaras y los instrumentos de laboratorio, que eran los más fáciles de aislar. Las reglas del cortafuegos primero se registran en modo "monitoreo", para encontrar los flujos necesarios antes de bloquear.

Antes de aprobar una regla, el ingeniero de red registra la zona de origen, el destino, el protocolo y el puerto, el responsable del negocio y la justificación. Una regla como «subred de aplicaciones del personal al servidor de nóminas por TCP 5432» se puede revisar; «cualquier red interna a cualquier servidor» no. La política predeterminada sigue siendo denegar, y cada excepción se vincula a un ticket y a una fecha de caducidad o revisión. Durante la ventana de cambio, pruebe un flujo permitido representativo y otro prohibido desde cada zona afectada. Confirme que la aplicación funciona, que el cortafuegos registra la decisión prevista y que el tráfico rechazado no encuentra otra ruta por una segunda interfaz. Use el modo de supervisión solo si la plataforma lo admite y el riesgo lo permite; después aplique la regla aprobada y vuelva a revisar los registros. La guía de NIST sobre cortafuegos destaca definir políticas, probarlas, desplegarlas y gestionarlas de forma continua. Zero Trust añade una comprobación de identidad y dispositivo antes del acceso; una dirección interna por sí sola no demuestra confianza.

:::predict ¿Por qué una arquitectura Zero Trust sigue verificando solicitudes originadas dentro de la oficina?
Zero Trust asume que ninguna ubicación de red es confiable por defecto y evalúa identidad, postura del dispositivo y mínimo privilegio en cada solicitud.
:::

:::warning No confiar en el tráfico solo porque procede de la red interna
- **Redes planas** donde cualquier dispositivo puede alcanzar a cualquier otro.
- **VLAN sin filtrado entre ellas.** La separación necesita reglas de cortafuegos o de ACL.
- **Dar a la DMZ acceso amplio** a la red interna.
- **Pensar que la confianza cero es un solo producto.** Es una arquitectura y un conjunto de principios.
- **Colocar dispositivos IoT en la red del personal** con contraseñas predeterminadas.
:::

:::exam-lens Ubicar activos públicos e internos en la zona correcta
- Explicar la segmentación con subredes, VLAN y separación física.
- Describir el propósito y las reglas de una DMZ.
- Describir la microsegmentación, el NAC y la confianza cero.
- Elegir un acceso remoto seguro: VPN, ZTNA, servidores de salto.
- Ubicar los dispositivos IoT y OT en segmentos protegidos.

Puntos clave:

- La segmentación limita el movimiento lateral tras un compromiso.
- Las VLAN y las subredes separan zonas; los cortafuegos controlan el tráfico entre ellas.
- Una DMZ aloja servicios públicos entre internet y la red interna.
- La confianza cero verifica la identidad y el dispositivo en cada acceso, no la ubicación en la red.
- Aísle los dispositivos IoT y OT y use VPN, ZTNA o servidores de salto para el acceso remoto.
:::
