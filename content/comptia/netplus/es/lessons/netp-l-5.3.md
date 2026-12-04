---
id: netp-l-5.3
exam: netplus
lang: es
title: "Solución de problemas de servicios de red: direccionamiento, DHCP, DNS, enrutamiento y VLAN"
summary: "Cómo diagnosticar problemas comunes de servicio: conflictos de IP, máscaras y puertas de enlace incorrectas, agotamiento de DHCP y servidores no autorizados, fallos de DNS, errores en VLAN y troncales, bucles de enrutamiento y rutas faltantes, bloqueos por ACL y problemas de NTP."
---

## Escenario

El técnico de TI de un hotel tiene cinco tickets abiertos en un mismo turno: un huésped dice "conectado, sin internet"; la impresora de recepción no responde desde que se unió una laptop nueva; los usuarios de la sala de conferencias reciben direcciones de un rango desconocido 192.168.0.x; la nueva VLAN para los televisores inteligentes no tiene conectividad alguna; y el personal remoto alcanza el sistema de reservas por IP, pero no por nombre. Cada ticket es un problema de servicio distinto. Esta lección explica cómo identificarlos rápidamente.

## Lo que necesita saber
### Problemas de direccionamiento

| Síntoma | Causa probable | Verificación |
|---|---|---|
| Dirección 169.254.x.x | DHCP inalcanzable | Servidor DHCP, relay, ámbito, VLAN |
| Alcanza hosts locales, pero no otras subredes | Puerta de enlace predeterminada incorrecta o faltante | `ipconfig`, puerta de enlace alcanzable |
| Algunos hosts locales inalcanzables | Máscara de subred incorrecta | Comparar la máscara con el plan de subredes |
| Conectividad intermitente, advertencias de "IP duplicada" | Conflicto de dirección IP | Tabla ARP, reservas DHCP, asignaciones estáticas |
| Dirección de un rango inesperado | Servidor DHCP no autorizado | DHCP snooping, localizar el dispositivo por MAC |
| Clientes nuevos no reciben dirección, los demás sí | Ámbito DHCP agotado | Uso del ámbito, tiempo de concesión |

### Problemas de DNS

- El nombre falla, pero la IP funciona: el servidor DNS es inalcanzable, se configuró un servidor DNS incorrecto, falta un registro o hay una caché obsoleta.
- Respuesta incorrecta: registro desactualizado, configuración de split-horizon incorrecta, envenenamiento de caché.
- Primer acceso lento: tiempos de espera en un servidor DNS primario caído antes de que responda el secundario.
- Herramientas: `nslookup`, `dig`, `ipconfig /flushdns`, revisar el TTL.

### Problemas de VLAN y conmutación

- Puerto en la **VLAN incorrecta** (puerto de acceso mal configurado): el dispositivo obtiene una dirección de otra subred o no obtiene ninguna.
- VLAN **ausente de la lista de permitidas** del troncal: los dispositivos de esa VLAN en un conmutador remoto no pueden alcanzar la puerta de enlace.
- **Discrepancia de VLAN nativa**: el tráfico se filtra entre VLAN y los conmutadores registran errores.
- VLAN no creada en un conmutador, o la SVI está apagada.
- **Spanning tree** bloquea el puerto equivocado después de un cambio de topología, lo que provoca una ruta subóptima.

### Problemas de enrutamiento

- **Ruta faltante**: el router no tiene camino hacia una subred; traceroute se detiene en ese router.
- **Bucle de enrutamiento**: traceroute muestra los mismos saltos repetidos hasta que el TTL expira.
- **Enrutamiento asimétrico**: el tráfico sale por una ruta y regresa por otra, lo que a menudo rompe los firewalls con estado.
- **Ruta predeterminada incorrecta** o falta una ruta de regreso desde el lado remoto.
- Los vecinos de enrutamiento dinámico no se forman (área no coincidente, temporizadores, autenticación).

### Otros problemas de servicio

- **Regla de ACL o de firewall** que bloquea un puerto: el ping funciona, pero la aplicación falla. Pruebe el puerto con `Test-NetConnection` o `nc`.
- **NTP**: una hora incorrecta rompe la autenticación Kerberos, los certificados y los registros.
- **Problemas de certificados**: los certificados vencidos o con nombres que no coinciden impiden que los servicios HTTPS funcionen.
- **Agotamiento del pool de NAT o PAT**: las nuevas sesiones de salida fallan en las horas de mayor carga.

### Secuencia de solución de problemas de servicios

Cuando un usuario dice "la red está caída", revisa los servicios en el orden en que los usa un cliente:

1. **Enlace**: ¿la interfaz está activa, a la velocidad correcta?
2. **Dirección**: ¿el cliente tiene una dirección en la subred correcta, con la máscara correcta? Una dirección APIPA o un rango inesperado apunta a DHCP.
3. **Puerta de enlace**: ¿el cliente puede hacer ping a su puerta de enlace predeterminada? Si no puede, revisa la VLAN, la SVI y ARP.
4. **Más allá de la puerta de enlace**: ¿puede alcanzar una IP de otra subred o de internet? Si no puede, revisa las rutas, las ACL y el NAT.
5. **Nombres**: ¿la resolución de nombres funciona y devuelve la dirección correcta? Si no, revise la configuración de DNS, los registros y las cachés.
6. **Aplicación**: ¿el puerto está abierto y el servicio responde? Pruebe el puerto y lea los registros de la aplicación.

El primer paso que falla indica qué servicio examinar. Escriba el resultado de cada paso en el ticket para que un escalamiento se base en hechos.

## Cómo funciona en la práctica

El turno del técnico:

1. **Huésped con "sin internet"**: la laptop muestra `169.254.33.7`. Los demás huéspedes están bien. El ámbito DHCP de huéspedes indica que 250 de 250 direcciones están concedidas, con una concesión de 7 días. **Causa**: agotamiento del ámbito. **Solución**: se redujo el tiempo de concesión a 4 horas y se amplió el ámbito a un /22.
2. **Impresora de recepción**: la nueva laptop se configuró con la IP estática de la impresora. `arp -a` en la puerta de enlace del conmutador muestra que la IP de la impresora cambia entre dos direcciones MAC. **Causa**: conflicto de IP. **Solución**: la laptop pasó a DHCP, la impresora recibió una reserva y la dirección se excluyó del ámbito.
3. **Sala de conferencias 192.168.0.x**: un huésped conectó un router de viaje. `show ip dhcp snooping binding` está vacío porque el snooping está desactivado en ese conmutador. **Solución**: se retiró el router de viaje, se activó DHCP snooping y solo se marcó como confiable el enlace troncal de subida.
4. **VLAN de los televisores inteligentes**: la VLAN existe en el conmutador de acceso, pero:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

La VLAN 40 falta en el troncal hacia el núcleo. **Solución**: `switchport trunk allowed vlan add 40`.

5. **Personal remoto por nombre**: en una laptop remota:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

El perfil de VPN usa túnel dividido y no envía el servidor DNS interno. **Solución**: se actualizó el perfil de VPN para enviar los servidores DNS internos y el sufijo de dominio interno.

Cada solución se verifica con el usuario afectado, y el ticket anota la causa para la base de conocimiento.

## Errores comunes

- **Suponer que "sin internet" significa el enlace a internet.** Revisa primero la dirección del cliente.
- **Direcciones estáticas dentro de los rangos DHCP.** Aparecen conflictos. Exclúyalas o reserva la dirección.
- **Olvidar el troncal al agregar una VLAN.** La VLAN funciona solo en un conmutador.
- **Probar solo con ping.** ICMP puede pasar mientras el puerto de la aplicación está bloqueado. Pruebe el puerto.
- **Vaciar DNS solo en el cliente.** Los registros obsoletos pueden estar en el servidor o en una caché del resolvedor con un TTL largo.
- **Ignorar la ruta de regreso.** Una ruta que existe en un sentido no basta; revise ambas direcciones.
- **Cambiar varias configuraciones a la vez.** Cuando se editan al mismo tiempo una VLAN, una ruta y un registro DNS, no puede saber cuál arregló o rompió el servicio. Haga un solo cambio, pruébelo y luego siga.

## Enfoque del examen

- Diagnostique direcciones APIPA, máscaras o puertas de enlace incorrectas, conflictos de IP, DHCP no autorizado y agotamiento de ámbitos.
- Diagnostique problemas de DNS: servidor incorrecto, registro faltante, caché obsoleta, DNS de túnel dividido.
- Diagnostique problemas de VLAN: VLAN de acceso incorrecta, listas permitidas del troncal, discrepancia de VLAN nativa.
- Diagnostique problemas de enrutamiento: rutas faltantes, bucles, caminos asimétricos.
- Reconoce problemas de ACL, NTP, certificados y agotamiento de NAT.

## Resumen

- Empiece por la configuración propia del cliente: dirección, máscara, puerta de enlace, DNS.
- Los problemas de DHCP se ven como direcciones APIPA, rangos extraños o ninguna dirección para los clientes nuevos.
- Los problemas de DNS se ven como "funciona por IP, no por nombre".
- Los problemas de VLAN suelen esconderse en la configuración del troncal.
- Los problemas de enrutamiento aparecen en traceroute; revise ambas direcciones.
