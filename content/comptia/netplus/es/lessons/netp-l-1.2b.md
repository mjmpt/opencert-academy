---
id: netp-l-1.2b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: es
title: "Funciones de red: VPN, QoS, NTP, caché y otros servicios"
summary: "Las aplicaciones y funciones que corren sobre los dispositivos de red o junto a ellos, desde VPN y QoS hasta distribución de contenido y modelado de tráfico."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Differentiated Services Field (IETF)"
    checked: 2026-11-23
    expect: ["differentiated services"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2026-11-23
    expect: ["stratum"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Las llamadas de voz se entrecortan hasta que QoS prioriza tiempo real
Después de pasar a la telefonía IP, los usuarios se quejan de que las llamadas se escuchan entrecortadas a las 10:00, cuando el equipo de finanzas sube copias de seguridad a un proveedor en la nube. El enlace de subida no está caído. Está saturado. El equipo de redes tiene que decidir si compra más ancho de banda o si aplica calidad de servicio. Al mismo tiempo, un trabajador remoto necesita acceso seguro, y los registros de dos switches muestran marcas de tiempo que difieren tres minutos. Los tres problemas pertenecen al mismo objetivo: las funciones que los dispositivos de red ofrecen más allá del simple reenvío.
:::

## Comparar VPN, QoS, NTP, proxy, caché y CDN

### Redes privadas virtuales

Una VPN crea una conexión lógica protegida sobre una red no confiable. NIST define una VPN como una red virtual construida sobre redes existentes que proporciona comunicaciones seguras.

- **VPN de sitio a sitio** une dos redes, por ejemplo una sucursal y la casa matriz, usando pasarelas en cada extremo. Los usuarios no lo notan.
- **VPN de cliente a sitio (acceso remoto)** permite que un dispositivo se conecte a la red corporativa. Use un cliente o el propio sistema operativo.
- **VPN sin cliente** da acceso a través de un navegador web, normalmente a aplicaciones seleccionadas.
- **Túnel completo** envía todo el tráfico por la VPN; **túnel dividido** solo envía el tráfico corporativo y deja salir el tráfico de Internet directamente.
- Las tecnologías comunes son IPsec (capa 3, definido en RFC 4301) y las VPN basadas en TLS. IPsec usa ESP para cifrar y autenticar.

### Calidad de servicio

La QoS decide qué tráfico tiene prioridad cuando un enlace está congestionado. No crea ancho de banda.

1. **Clasificar** el tráfico, por ejemplo la voz como prioridad alta, la videoconferencia como media y las copias de seguridad como baja.
2. **Marcar** el tráfico, normalmente con un valor DSCP en el encabezado IP. El RFC 2474 define el campo de Servicios Diferenciados. La voz suele marcarse como EF (Reenvío Acelerado, DSCP 46).
3. **Encolar** el tráfico para que las colas de alta prioridad se atiendan primero.
4. **Vigilar o modelar** el tráfico. La vigilancia (policing) descarta el tráfico por encima de una tasa. El modelado (shaping) lo almacena en búfer y lo envía a una tasa constante.

La voz es sensible a la **latencia**, al **jitter** (variación del retardo) y a la **pérdida de paquetes**. Las copias de seguridad no lo son.

### Tiempo de vida (TTL)

El TTL es un campo del encabezado IPv4 (límite de saltos en IPv6). Cada router lo reduce en uno. Cuando llega a cero, el paquete se descarta y se devuelve un mensaje ICMP de "tiempo excedido". El TTL evita que los bucles circulen para siempre, y `traceroute` lo aprovecha para mapear la ruta. En DNS, un TTL distinto controla cuánto tiempo puede guardarse en caché un registro.

### Protocolo de tiempo de red

NTP (RFC 5905) sincroniza relojes. Use una jerarquía de **estratos**: el estrato 0 son relojes de referencia como GPS o relojes atómicos, los servidores de estrato 1 están conectados directamente a ellos, y cada salto adicional suma uno. La hora precisa es necesaria para correlacionar registros, para la autenticación Kerberos y para la validez de los certificados. NTP usa el puerto UDP 123.

### Redes de distribución de contenido y caché

Una **CDN** coloca copias del contenido estático en servidores de borde cerca de los usuarios. Reduce la latencia y protege al servidor de origen. Los proxies de caché y las cachés de los navegadores siguen el mismo principio.

### Modelado de tráfico, ancho de banda y limitación de tasa

El modelado consiste en retrasar deliberadamente los paquetes para ajustarse a una tasa contratada. Los ISP suelen vigilar el tráfico a la tasa contratada. La limitación de tasa también ayuda a proteger los servicios contra el abuso.

### Otras funciones que debe reconocer

| Función | Qué hace |
|---|---|
| NAT / PAT | Traduce direcciones privadas a públicas, muchos hosts a una dirección usando puertos |
| Relé DHCP | Reenvía los broadcast de DHCP a un servidor de otra red |
| Duplicación de puertos (SPAN) | Copia el tráfico de un puerto a un analizador |
| Agregación de enlaces | Agrupa varios enlaces en un solo enlace lógico |
| Balanceo de carga | Reparte sesiones entre servidores o enlaces |
| Filtrado de contenido | Bloquea categorías de contenido web |
| Geocercas | Permite o bloquea según la geografía o la ubicación |
| Wake on LAN | Enciende un PC mediante un paquete mágico |

## Ajustar servicios de soporte de red para mayor fiabilidad

**Arreglar la calidad de las llamadas.** El equipo clasifica el tráfico de voz SIP y RTP y lo marca como EF en el switch de acceso, y luego confía en esa marca solo cuando viene de la VLAN de los teléfonos. En el router de borde WAN crean una cola de prioridad para EF y una cola más pequeña para el tráfico de copias de seguridad. Una política simplificada con estilo Cisco se ve así:

```
class-map match-any VOICE
 match dscp ef
policy-map WAN-OUT
 class VOICE
  priority percent 20
 class class-default
  fair-queue
interface GigabitEthernet0/0
 service-policy output WAN-OUT
```

La cola de voz ahora se atiende primero y está limitada al 20 por ciento para que no deje sin recursos a otro tráfico. La verificación se hace con `show policy-map interface`, donde los descartes deberían aparecer en la clase predeterminada y no en VOICE.

**Dar acceso al trabajador remoto.** Una VPN de cliente a sitio permite que el trabajador se autentique con un certificado o MFA y reciba una dirección del pool de la VPN. Con túnel dividido, un ping a un servidor corporativo pasa por el túnel, mientras que las videollamadas a Internet público no.

```
C:\> route print 10.*
Network Destination  Netmask         Gateway        Interface
10.0.0.0             255.0.0.0       172.16.99.1    172.16.99.2
```

El rango corporativo `10.0.0.0/8` tiene una ruta a través del adaptador VPN (`172.16.99.2`), que es la señal de un túnel dividido.

**Arreglar los relojes.** Ambos switches apuntan a los mismos servidores NTP internos, que se sincronizan con dos fuentes externas de estrato 1 o 2:

```
ntp server 10.0.0.10
ntp server 10.0.0.11
show ntp status
Clock is synchronized, stratum 3, reference is 10.0.0.10
```

Después de esto, el syslog de todos los dispositivos se ordena correctamente en el SIEM.

### Comparación de tipos de VPN

| Tipo | Conecta | Uso típico |
|---|---|---|
| IPsec de sitio a sitio | Red con red | Sucursal con casa matriz |
| Cliente a sitio | Un dispositivo de usuario con una red | Trabajadores remotos |
| SSL/TLS sin cliente | Navegador con aplicaciones seleccionadas | Portal de contratistas |
| Siempre activa | El dispositivo se conecta automáticamente | Portátiles administradas |

Documente las colas DSCP extremo a extremo en switches, routers y salidas WAN.

:::predict ¿Por qué fallan Kerberos y la correlación de registros cuando NTP se desvía más de cinco minutos?
Kerberos rechaza tickets fuera del margen horario y los relojes desfasados impiden reconstruir líneas temporales en el SIEM.
:::

:::warning Evitar aplicar marcado QoS sin confiarlo extremo a extremo en troncales
- **Tratar la QoS como ancho de banda adicional.** Solo elija quién espera. Si el enlace está saturado de forma crónica, compre capacidad.
- **Marcar sin límites de confianza.** Los usuarios pueden marcar sus propios paquetes como EF. Vuelva a marcarlos en el borde.
- **Usar túnel completo para todo.** Sobrecarga el concentrador VPN y ralentiza las videollamadas. Use túnel dividido cuando la política lo permita.
- **Ignorar la sincronización horaria.** Kerberos tolera solo un desfase pequeño (cinco minutos por defecto), y la correlación de registros falla si no se cumple.
- **Confundir los dos TTL.** El TTL de IP cuenta saltos; el TTL de DNS cuenta segundos de caché.
- **Mezclar modelado y vigilancia.** El modelado retrasa; la vigilancia descarta.
:::

:::exam-lens Elegir el servicio de red que resuelve cada brecha operativa
- Relacione un requisito (acceso remoto seguro, prioridad para la voz, registros sincronizados, descarga de contenido estático) con la función correcta.
- Explique la diferencia entre VPN de sitio a sitio, de cliente a sitio, de túnel completo y de túnel dividido.
- Describa qué hacen la clasificación, el marcado y el encolamiento de QoS, y qué métricas necesita la voz.
- Explique el TTL y la jerarquía de estratos de NTP.
- Identifique la función de NAT, de la duplicación de puertos y de la agregación de enlaces en un escenario.

Puntos clave:

- Las VPN protegen el tráfico a través de redes no confiables, en forma de sitio a sitio o de cliente a sitio.
- La QoS clasifica, marca y encola el tráfico para que los flujos sensibles a la latencia salgan primero durante la congestión.
- El TTL evita los bucles y permite traceroute, mientras que los estratos de NTP distribuyen la hora precisa.
- Las CDN y las cachés acercan el contenido a los usuarios y reducen la carga sobre el origen.
- La duplicación de puertos, la agregación de enlaces y NAT son funciones de apoyo comunes que debe reconocer.
:::
