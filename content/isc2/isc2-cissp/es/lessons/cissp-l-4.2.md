---
id: cissp-l-4.2
exam: isc2-cissp
lang: es
title: "Componentes de red seguros"
summary: "Operar el hardware de red de forma segura, elegir y proteger los medios de transmisión, control de acceso a la red con 802.1X y postura, seguridad de los endpoints, y el papel y la ubicación de los dispositivos de seguridad de red."
---

## Escenario

Una visitante que espera una reunión conecta un portátil a una toma de red de la sala de conferencias. El portátil obtiene de inmediato una dirección de la VLAN de finanzas y puede navegar por la carpeta compartida de contabilidad. Nadie se da cuenta hasta que un pentester, contratado para la prueba anual, hace lo mismo a propósito y lo incluye en el informe como hallazgo de alto riesgo. El informe también señala que los conmutadores principales se gestionan por Telnet desde los PC de usuarios, que un cortafuegos no ha recibido una actualización de firmware en cuatro años y que el cableado de cobre entre dos edificios pasa por un conducto público compartido. El responsable de red debe abordar todo ello en el próximo trimestre. Esta lección cubre los componentes implicados y cómo proteger cada uno.

## Lo que necesita saber
### Operar el hardware de forma segura

Los dispositivos de red son sistemas en sí mismos y necesitan el mismo cuidado que los servidores.

- **Energía redundante**: doble fuente de alimentación en circuitos distintos, protección por SAI y respaldo con generador para los dispositivos centrales.
- **Garantía y soporte**: contratos de soporte con tiempos de sustitución que encajen con la necesidad del negocio, y repuestos para los enlaces críticos.
- **Actualizaciones de firmware y de software**: seguir los avisos del fabricante y parchear según un calendario, con actualizaciones de emergencia para los fallos críticos.
- **Gestión segura**: gestionar los dispositivos mediante una red de gestión **fuera de banda** o dedicada, con SSH y SNMPv3, autenticación centralizada (AAA con RADIUS o TACACS+), cuentas nominales y registro de comandos.
- **Gestión de configuración**: configuraciones de línea base, copias de seguridad y control de cambios.

### Medios de transmisión

| Medio | Riesgos principales | Protecciones |
|---|---|---|
| Par trenzado de cobre | Emanaciones electromagnéticas, intercepción, diafonía, interferencias | Cable apantallado, conductos protegidos, tramos cortos |
| Coaxial | Intercepción, interferencias | Protección física |
| Fibra óptica | Difícil de interceptar sin ser detectado; daños por doblado o corte | Rutas protegidas, caminos diversos |
| Inalámbrico | Señal de difusión; cualquiera dentro del alcance puede recibirla | Cifrado fuerte, autenticación, planificación de la señal |

La fibra es inmune a las interferencias electromagnéticas y mucho más difícil de interceptar, lo que la convierte en la opción habitual entre edificios y para tramos largos o sensibles. Todo el cableado necesita protección física: salas de parcheo cerradas, conductos protegidos y etiquetas que ayuden al personal sin ayudar a los atacantes.

### Control de acceso a la red

El **control de acceso a la red (NAC)** decide si un dispositivo puede unirse a la red y en qué lugar queda. Normalmente combina:

- **Autenticación** con IEEE 802.1X: el conmutador o el punto de acceso (autenticador) pasa las credenciales del dispositivo, a menudo certificados, a un servidor RADIUS (servidor de autenticación).
- **Evaluación de postura**: se comprueba el estado del dispositivo, como el nivel de parches, el cifrado de disco, la presencia de EDR y el estado del cortafuegos.
- **Aplicación de la política**: los dispositivos conformes reciben su VLAN o política habitual; los dispositivos desconocidos van a una red de invitados; los no conformes van a una red de remediación hasta que se corrijan.

El NAC puede actuar **antes de la admisión**, antes de que el dispositivo obtenga acceso, y **después de la admisión**, vigilando el comportamiento una vez que se ha unido. Los dispositivos que no pueden usar 802.1X, como impresoras o cámaras, pueden admitirse por dirección MAC con perfilado, colocados en un segmento restringido, porque las direcciones MAC son fáciles de suplantar.

### Seguridad de los endpoints

Los endpoints son el lugar donde trabajan los usuarios y donde empiezan la mayoría de los ataques. La seguridad de la red depende de que estén endurecidos: líneas base de configuración segura, EDR, cortafuegos del host, cifrado de disco completo, parcheo, control de aplicaciones y derechos de administrador locales limitados. Las comprobaciones de postura del NAC vinculan el estado del endpoint con el acceso a la red.

### Dispositivos de seguridad de red

| Dispositivo | Qué hace | Ubicación típica |
|---|---|---|
| Cortafuegos de filtrado de paquetes | Permite o deniega según direcciones, puertos y protocolo | Routers, límites sencillos |
| Cortafuegos con estado | Sigue las conexiones; permite el tráfico de retorno | Perímetro y entre zonas |
| Proxy de aplicación | Termina e inspecciona las sesiones de aplicación | Acceso de salida controlado |
| Cortafuegos de nueva generación | Añade conciencia de aplicación, identidad del usuario, IPS | Perímetro y segmentación interna |
| Cortafuegos de aplicaciones web (WAF) | Inspecciona el HTTP en busca de ataques como la inyección | Delante de las aplicaciones web |
| IDS | Detecta y avisa | En puertos espejo (span) o en derivaciones (taps) |
| IPS | Detecta y bloquea en línea | En línea, en los límites |
| Proxy y pasarela web segura | Filtra el tráfico web y aplica la política | Entre los usuarios e internet |
| Pasarela de seguridad de correo | Filtra spam, phishing y malware | Delante de los servidores de correo |
| Balanceador de carga | Reparte la carga, puede terminar TLS | Delante de los grupos de servidores |
| Concentrador VPN | Termina el acceso remoto y los túneles entre sedes | Perímetro |

La NIST SP 800-41 cubre los tipos de cortafuegos y su política, y la NIST SP 800-94 la detección y prevención de intrusiones. La ubicación sigue el modelo de zonas: los dispositivos se sitúan donde el tráfico cruza fronteras de confianza, como internet a DMZ, DMZ a interna, y entre zonas internas.

## Cómo funciona en la práctica

### El plan trimestral de corrección

```text
Hallazgo                                     Corrección
Visitante obtiene la VLAN de finanzas       802.1X en todos los puertos de acceso; dispositivos
desde cualquier puerto                       desconocidos -> VLAN de invitados; no conformes ->
                                             VLAN de remediación; impresoras y cámaras -> VLAN
                                             IoT con perfilado
Gestión por Telnet desde PC de usuarios     Desactivar Telnet; SSH solo desde la red de gestión;
                                             TACACS+ con cuentas nominales y registro de comandos
Cortafuegos con firmware de hace cuatro años Renovar el soporte del fabricante; actualizar en la
                                             ventana de cambios; revisión trimestral de avisos
Cobre entre edificios por conducto público   Sustituir por fibra en una ruta protegida; segundo
                                             camino diverso para la resiliencia
```

### Desplegar 802.1X de forma segura

El equipo empieza en **modo monitor**: los puertos se autentican pero siguen permitiendo el acceso, mientras los registros muestran qué dispositivos fallarían. Tras dos semanas, corrigen los certificados y perfilan los dispositivos que no pueden autenticarse, y después pasan edificio por edificio al modo de aplicación. Una VLAN de invitados de respaldo evita bloquear a usuarios reales durante el cambio.

## Errores comunes

- **Confiar en el puerto porque está dentro del edificio.** El acceso físico no es autenticación; use NAC.
- **Confiar solo en las direcciones MAC.** Son fáciles de suplantar; combínelas con perfilado y segmentos restringidos.
- **Gestionar los dispositivos desde la red de usuarios.** El tráfico de gestión necesita su propia ruta protegida.
- **Dejar envejecer el firmware de los dispositivos.** Los dispositivos de red son objetivos frecuentes de los exploits publicados.
- **Elegir cobre para tramos largos o expuestos.** La fibra resiste la intercepción y las interferencias.
- **Colocar un IDS donde no puede ver el tráfico.** Planifique las derivaciones y los puertos espejo en los límites correctos.

## Enfoque del examen

- Explique cómo el NAC usa la autenticación 802.1X y las comprobaciones de postura para ubicar los dispositivos.
- Compare los medios de transmisión y sus propiedades de seguridad.
- Describa el funcionamiento seguro del hardware de red: energía, soporte, actualizaciones, gestión.
- Relacione los tipos de cortafuegos, IDS, IPS, WAF y proxies con su finalidad y su ubicación.

## Resumen

- Los dispositivos de red necesitan redundancia, soporte, parcheo y gestión segura fuera de banda.
- La fibra resiste la intercepción y las interferencias; el cobre y el inalámbrico necesitan protección adicional.
- El NAC combina la autenticación 802.1X con comprobaciones de postura y ubica los dispositivos según el resultado.
- Los endpoints forman parte de la seguridad de la red; el NAC vincula su estado con el acceso.
- Los cortafuegos, IDS, IPS, WAF, proxies y pasarelas se sitúan en las fronteras de confianza.
- Despliega 802.1X primero en modo monitor y después en modo de aplicación.
