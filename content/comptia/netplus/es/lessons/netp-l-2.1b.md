---
id: netp-l-2.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: es
title: "Selección de rutas, NAT en routers y redundancia del primer salto"
summary: "Cómo los routers eligen entre rutas competidoras, cómo se configuran NAT y PAT, y cómo HSRP y VRRP mantienen activa una puerta de enlace predeterminada."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 for IPv4 and IPv6 (IETF)"
    checked: 2026-12-23
    expect: ["Active Router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/network-services/network-services/m_fhp-hsrp-0.html
    title: "Configuring HSRP (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["First Hop Redundancy Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2663
    title: "RFC 2663, IP Network Address Translator Terminology and Considerations (IETF)"
    checked: 2026-12-23
    expect: ["nat"]
  - url: https://www.rfc-editor.org/rfc/rfc5880
    title: "RFC 5880, Bidirectional Forwarding Detection (BFD) (IETF)"
    checked: 2026-12-23
    expect: ["bidirectional forwarding detection"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers (IETF)"
    checked: 2026-12-23
    expect: ["router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/ip-addressing/ip-addressing/m_iadnat-stateful-int-chass.html
    title: "Configuring Stateful Interchassis Redundancy (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["NAT sessions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Conmutación de router causa 45 segundos de corte sin FHRP
A las 03:12 el router principal de una sucursal pierde la alimentación. Los teléfonos del servicio de asistencia empiezan a sonar: nadie puede llegar a Internet, aunque hay un segundo router instalado junto al primero. Los hosts tienen `192.168.10.1` configurada como puerta de enlace predeterminada, y esa dirección vivía en el router averiado. El segundo router está sano, pero inactivo. La sucursal necesita una dirección de puerta de enlace que se mueva automáticamente, y mientras el ingeniero está allí, la regla de sobrecarga de NAT del equipo averiado debe reproducirse en el equipo de reserva.
:::

## Configurar redundancia de gateway con HSRP, VRRP y grupos NAT

### Selección de rutas en orden

Cuando un router tiene más de un candidato para un destino, aplica estas pruebas en orden:

1. **Coincidencia de prefijo más largo.** `/28` gana a `/24`, que gana a `0.0.0.0/0`, sea cual sea el protocolo.
2. **Distancia administrativa.** Entre rutas con la misma longitud de prefijo, gana la AD más baja.
3. **Métrica.** Entre rutas del mismo protocolo, gana la métrica más baja.
4. **Métricas iguales.** El router puede instalar varias rutas y repartir la carga.

Una tabla de ejemplo:

| Ruta | Origen | AD | Métrica |
|---|---|---|---|
| 10.5.0.0/16 | OSPF | 110 | 30 |
| 10.5.1.0/24 | RIP | 120 | 2 |
| 10.5.0.0/16 | Estática (flotante) | 200 | 0 |

Un paquete hacia `10.5.1.20` sigue la ruta RIP `/24` porque es más específica, aunque OSPF tenga una AD más baja. Un paquete hacia `10.5.9.9` usa la ruta OSPF `/16`, ya que la estática tiene una AD más alta y no se instala.

### Decisiones basadas en política y en origen

Normalmente el enrutamiento usa solo la dirección de destino. El **enrutamiento basado en políticas** (PBR) puede elegir un siguiente salto según la dirección de origen, el puerto o el protocolo, por ejemplo enviando el tráfico de invitados por un enlace más barato. Las **rutas estáticas a null** (`Null0`) descartan el tráfico deliberadamente.

### NAT en un router

- **Inside local**: la dirección privada de un host interno.
- **Inside global**: la dirección pública que lo representa.
- **Outside global**: la dirección real del host externo.

Patrón de configuración, usando sobrecarga en la interfaz externa:

```
interface GigabitEthernet0/0
 ip address 198.51.100.2 255.255.255.252
 ip nat outside
interface GigabitEthernet0/1
 ip address 192.168.10.2 255.255.255.0
 ip nat inside
access-list 1 permit 192.168.10.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0 overload
```

La redirección de puertos para un servidor web es una entrada estática:

```
ip nat inside source static tcp 192.168.10.50 443 198.51.100.2 443
```

### Protocolos de redundancia del primer salto (FHRP)

Los hosts tienen una única dirección de puerta de enlace predeterminada y no pueden cambiarla rápidamente. Un FHRP da a dos o más routers una **IP virtual** y una **MAC virtual** compartidas. Un router está activo, los demás están en espera y toman el relevo si dejan de llegar los mensajes Hello.

| Protocolo | Estándar | Roles | Notas |
|---|---|---|---|
| HSRP | Propietario de Cisco | Activo, en espera | La versión 2 admite IPv6 |
| VRRP | Abierto (RFC 9568) | Activo, backup | Multifabricante, protocolo IP 112 |
| GLBP | Propietario de Cisco | Gateway virtual activo más reenviadores | Reparte la carga dando distintas MAC virtuales |

La prioridad decide el router activo (gana el más alto, por defecto 100). La **preempción** permite que un router con mayor prioridad recupere el papel tras recuperarse. Los hosts mantienen la misma IP y MAC de puerta de enlace, así que sus cachés ARP siguen siendo válidas.

### Otras herramientas de redundancia y de rutas

- **Varias rutas predeterminadas** con distinta AD para un proveedor principal y otro secundario.
- **Agregación de enlaces** para enlaces redundantes entre conmutadores.
- **IP SLA o seguimiento (tracking)** elimina una ruta estática cuando un destino remoto deja de responder, de modo que una ruta flotante puede tomar el relevo (el enlace puede estar "arriba" mientras el proveedor está caído).
- **BFD** (RFC 5880) detecta fallos en milisegundos y avisa a los protocolos de enrutamiento.

## Evitar enrutamiento asimétrico y rutas de retorno perdidas

El ingeniero configura VRRP en los dos routers de la sucursal con la IP virtual `192.168.10.1`. Las direcciones reales de las interfaces pasan a ser `.2` y `.3`.

```
R1(config)# interface GigabitEthernet0/1
R1(config-if)# ip address 192.168.10.2 255.255.255.0
R1(config-if)# vrrp 10 ip 192.168.10.1
R1(config-if)# vrrp 10 priority 110
R2(config)# interface GigabitEthernet0/1
R2(config-if)# ip address 192.168.10.3 255.255.255.0
R2(config-if)# vrrp 10 ip 192.168.10.1
```

Verificación:

```
R1# show vrrp brief
Interface   Grp Pri Time Own Pre State   Master addr     Group addr
Gi0/1       10  110 3570      Y   Master  192.168.10.2    192.168.10.1
R2# show vrrp brief
Gi0/1       10  100 3609      Y   Backup  192.168.10.2    192.168.10.1
```

Cuando R1 pierde la alimentación, R2 deja de recibir anuncios, espera aproximadamente tres veces el intervalo de anuncio y se convierte en master. En un PC el fallo es casi invisible:

```
C:\> arp -a 192.168.10.1
  192.168.10.1   00-00-5e-00-01-0a   dynamic
```

La MAC `00-00-5e-00-01-0a` es la MAC virtual IPv4 de VRRP para el grupo 10. Los clientes conservan la puerta de enlace virtual mientras el router de respaldo pasa a estar activo. El tráfico puede interrumpirse durante la detección del fallo y la transición. Mide ese intervalo y comprueba si se mantienen las sesiones NAT existentes.

La configuración de NAT también se copia a R2, y se usa una ruta estática con seguimiento para el enlace con el proveedor:

```
ip sla 1
 icmp-echo 198.51.100.1 source-interface GigabitEthernet0/0
 frequency 5
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability
ip route 0.0.0.0 0.0.0.0 198.51.100.1 track 1
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

Si el siguiente salto del proveedor deja de responder a los pings durante el periodo configurado, la ruta con seguimiento se retira y se instala la ruta de AD 250 a través del segundo proveedor. Recuerde que NAT debe existir en ambos enlaces ascendentes y en ambos routers, porque las traducciones no se comparten salvo que se configure una función de NAT con estado. Las sesiones existentes se rompen en la conmutación, las nuevas funcionan.

### FHRP de un vistazo

| Pregunta | Respuesta |
|---|---|
| ¿Qué usan los hosts como puerta de enlace? | La IP virtual |
| ¿Quién responde a ARP por ella? | El router activo o master |
| ¿Qué desencadena la conmutación? | Falta de mensajes Hello o de anuncios, o fallo de un objeto con seguimiento |
| ¿Cómo preferir un router? | Mayor prioridad, con preempción |

Vincule temporizadores HSRP/VRRP a la alcanzabilidad real del enlace ascendente y pruebe tablas NAT durante la conmutación.

### Verificar la conmutación de todo el recorrido, no solo el estado del gateway

Durante la prueba en la sucursal, registre los roles activo y en espera antes del cambio y vuelva a comprobarlos después de que falle la sonda de salida. En IOS, `show standby brief` o `show vrrp brief` identifica quién posee el gateway; `show track` y `show ip route 0.0.0.0` muestran si cambiaron la ruta predeterminada y el seguimiento del enlace ascendente. Un router puede seguir apareciendo activo si su interfaz LAN está operativa aunque la ruta del proveedor haya caído. Por eso, supervise una condición real del enlace ascendente y configure la reducción de prioridad o retirada de ruta que admita la plataforma. Haga la prueba en una ventana programada y no dependa de desconectar un cable durante la jornada. Desde un cliente de prueba, verifique DNS y una aplicación externa aprobada; después inspeccione `show ip nat translations` para confirmar que las sesiones nuevas usan la política de traducción del router promovido. Las sesiones PAT existentes pueden reiniciarse si no se configuró y validó la sincronización de estado de traducciones. Revise también el tráfico de retorno y el estado del firewall: una solicitud saliente correcta con una respuesta fallida puede indicar una ruta asimétrica. Registre duración del corte, cambios de estado, flujos de prueba correctos y fallidos, y condiciones de reversión. Si el router en espera asume el rol pero no reenvía tráfico, mantenga aislada la ruta anterior hasta corregir la ruta de retorno y la política NAT.

:::predict ¿Cuál es el objetivo principal de protocolos FHRP como HSRP y VRRP?
Comparten una IP virtual de gateway entre dos o más routers para mantener la conectividad si falla el activo.
:::

:::warning Evitar olvidar rutas de retorno o reglas NAT en el router en espera
- **Apuntar los hosts a la dirección física de un router.** Usa la IP virtual, o la conmutación no servirá de nada.
- **Sin preempción ni seguimiento.** El router con el enlace ascendente caído puede seguir activo y descartar el tráfico.
- **Olvidar NAT en el equipo de reserva.** La conmutación funciona, pero el acceso a Internet sigue fallando.
- **Suponer que las sesiones NAT sobreviven a la conmutación.** Sin sincronización de estado se reinician.
- **Empates de prioridad.** Gana el router con la IP de interfaz más alta, lo que quizá no era lo que se pretendía.
- **Mezclar HSRP y VRRP.** No son interoperables. Use VRRP entre distintos fabricantes.
:::

:::exam-lens Diagnosticar transiciones FHRP, preemption y comportamiento NAT
- Aplique el orden de prefijo más largo, distancia administrativa y métrica.
- Describa cómo un protocolo de redundancia del primer salto mantiene disponible una puerta de enlace predeterminada.
- Distingue HSRP, VRRP y GLBP y su terminología.
- Lea una configuración sencilla de NAT e identifica las direcciones inside local e inside global.
- Describa la finalidad del seguimiento y de BFD.

Puntos clave:

- Un router elige primero el prefijo más específico, luego la AD más baja y después la métrica más baja.
- La sobrecarga de NAT asigna muchos hosts internos a una sola dirección pública mediante puertos.
- Los FHRP comparten una IP y una MAC virtuales entre routers, para que el fallo de una puerta de enlace no deje aislados a los hosts.
- VRRP es el estándar abierto; HSRP y GLBP son protocolos de Cisco.
- El seguimiento y BFD hacen que la conmutación reaccione rápido ante problemas reales de la ruta.
:::
