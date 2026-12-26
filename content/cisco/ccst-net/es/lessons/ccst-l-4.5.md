---
id: ccst-l-4.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.5
lang: es
title: Conceptos básicos de conmutación
summary: Explique las tablas de direcciones MAC, el filtrado MAC y los conceptos básicos de VLAN, incluidos el alcance de difusión y los puertos
  troncales frente a los puertos de acceso.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc826.txt
  title: Ethernet Address Resolution Protocol (RFC 826)
  checked: 2026-12-09
  expect:
  - Address Resolution Protocol
  - Ethernet address
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un switch de laboratorio comienza la mañana sin conocer ninguna dirección. En cuestión de minutos, las PC conectadas, una impresora y una puerta de enlace de router aparecen en su tabla de reenvío. Por la tarde, el tutor mueve una PC a otro punto de pared y la misma dirección aparece en un puerto nuevo mientras el tráfico sigue fluyendo. La conmutación es un comportamiento aprendido con memoria corta. Comprender esa memoria explica el flujo normal de tráfico, los misterios de direcciones duplicadas, las reacciones de seguridad de puerto y por qué existen las VLAN. El examen espera lógica de tabla MAC sin memorizar diseños de pantalla por campo de cada fabricante.
:::

## Lo que necesita saber

### Cómo aprende y reenvía un switch

Un switch construye una tabla de direcciones MAC que asocia direcciones MAC de origen con puertos de entrada e identificadores de VLAN. Cada trama que llega por un puerto enseña al switch que el origen vive más allá de ese puerto en esa VLAN. Cuando llega una trama para un destino conocido, el switch la reenvía únicamente por el puerto aprendido. Las tramas unicast desconocidas se inundan dentro de la VLAN hasta que el aprendizaje se pone al día. Las tramas de difusión se inundan a todos los puertos de la VLAN por definición. El manejo de multidifusión varía desde la inundación hasta diseños con snooping que limitan la entrega a puertos interesados.

Las entradas de la tabla caducan tras un intervalo de inactividad, comúnmente de unos pocos minutos por defecto en muchas plataformas. Un dispositivo silencioso puede necesitar reinundación hasta que vuelva a hablar. Un dispositivo trasladado enseña su puerto nuevo en la siguiente trama saliente, razón por la cual reconectar una PC movida suele restablecer el reenvío sin acción del administrador. Un dispositivo que nunca transmite no puede aprenderse, por lo que equipos de prueba silenciosos pueden parecer inalcanzables hasta que responden o envían. Por ello, las herramientas de sondeo y descubrimiento hacen ping primero y leen tablas después.

Los enlaces conmutados en dúplex completo eliminaron los dominios de colisión de Ethernet ordinario. Cada puerto de switch es su propio dominio de colisión con una ruta dedicada. El ancho de banda de un puerto se comparte únicamente con el dispositivo del otro extremo. La congestión aparece entonces como descartes en colas de salida en puertos ocupados en lugar de colisiones a lo largo de un cable compartido. Los concentradores, por el contrario, repetían bits hacia todos y no aprendían nada. Los contrastes de examen entre el comportamiento de concentrador y switch siguen siendo frecuentes.

### Filtrado MAC y seguridad de puerto

El filtrado MAC compara las direcciones de origen de las tramas contra listas permitidas. Las entradas estáticas pueden fijar una dirección MAC a un puerto para una conexión fija de laboratorio o servidor. La seguridad de puerto limita el número de direcciones MAC permitidas por puerto y reacciona ante infracciones descartando tráfico, generando alertas o apagando el puerto en estilo errdown según la configuración. Un switch de escritorio conectado en cascada desde un puerto protegido puede infringir un límite de una dirección con varios dispositivos detrás. Los síntomas del ticket muestran entonces luces de enlace con rutas de datos mudas.

Filtrar por dirección MAC es un control de identidad débil porque las direcciones pueden suplantarse por software en muchos sistemas operativos. Sirve para disciplina de laboratorio, fijación simple de dispositivos y limitación de daños. No sustituye la autenticación 802.1X, los certificados ni la política de firewall para un control de acceso real. Las direcciones seguras estáticas sobreviven a reinicios en puertos configurados para guardarlas. El aprendizaje persistente registra direcciones aprendidas dinámicamente en la configuración en ejecución cuando es compatible. Se requiere indicación de un ingeniero antes de cambiar reacciones de seguridad en puertos de producción.

Los ataques de agotamiento de tabla de direcciones inundan un switch con direcciones de origen fabricadas hasta llenar la tabla y degradar el comportamiento hacia la inundación. Los límites de seguridad de puerto, el control de tormentas para tasas de difusión y el monitoreo del tamaño de tabla defienden las redes pequeñas. El personal de nivel inicial reconoce en cambio el patrón de síntomas: el tráfico funciona en un día tranquilo y colapsa bajo carga desconocida. El escalado incluye modelo de switch, conteos de tabla cuando el ingeniero los solicita, cambios recientes de cableado y cualquier dispositivo nuevo introducido esa mañana.

### Las VLAN dividen un switch en dominios de difusión lógicos

Una LAN virtual particiona los puertos de switch en dominios de difusión separados dentro de un mismo switch físico. Las tramas en una VLAN no se difunden hacia otra. Los routers o switches de capa 3 enrutan entre VLAN. Los puertos de acceso pertenecen a una VLAN sin etiquetar para dispositivos finales. Los puertos troncales transportan tramas etiquetadas para muchas VLAN entre switches y hacia routers, usando etiquetas 802.1Q por defecto en diseños de estilo Cisco. Una VLAN nativa transporta tramas sin etiquetar en un troncal y debe coincidir en ambos extremos o se producirán fugas e incoherencias.

La asignación típica da a los usuarios una VLAN, a los teléfonos de voz una VLAN de voz, a las impresoras una VLAN de dispositivos, a los servidores una VLAN de servidores y a la administración una VLAN restringida. Los beneficios incluyen dominios de difusión más pequeños, ubicación más clara de firewalls y flexibilidad física cuando el personal se mueve entre puntos de pared cableados a los grupos de puertos correctos. Los costos incluyen disciplina de diseño para planes de direcciones, consistencia troncal y ubicación de puertas de enlace. Una PC conectada a un punto de pared de VLAN de impresoras recibe el ámbito DHCP equivocado y puede parecer cableada pero inutilizable.

Mover un dispositivo entre puertos de la misma VLAN es transparente tras volver a aprender. Moverlo entre VLAN cambia la puerta de enlace, el ámbito DHCP, la ruta de firewall y a menudo la accesibilidad de aplicaciones. Por lo tanto, la documentación debe registrar la VLAN por puerto junto con las etiquetas de switch y toma. Los comandos show para pertenencia a VLAN y tablas MAC, solicitados al ingeniero, confirman suposiciones hechas a partir de los síntomas. El personal de nivel inicial recopila etiquetas y estados. Los ingenieros cambian modos y troncales.

## Cómo funciona en la práctica

Lea la caché de vecinos activa en una PC y luego interprete lo que el switch cercano debe haber aprendido del tráfico que reenvía.

```
Vista de vecinos en Windows
arp -a

Vista de vecinos en Linux
ip neighbor show

Concepto de tabla del conmutador
MAC aa:bb:cc:11:22:33 aprendida en Gi1/0/8 VLAN 20
La trama dirigida a esa MAC solo sale por Gi1/0/8 en VLAN 20
El tráfico unicast desconocido se difunde dentro de VLAN 20
```

La caché de la PC demuestra qué dirección MAC de puerta de enlace usa para tramas remotas. El concepto de tabla de switch explica la entrega después de que esa caché resuelve: el aprendizaje de origen fija cada remitente a un puerto y VLAN, los destinos conocidos salen por un puerto y los desconocidos se inundan dentro del límite de la VLAN. Mueva la PC y la siguiente trama saliente vuelve a aprender su puerto. Muévala a un puerto de VLAN diferente y el direccionamiento cambia porque cambió el dominio de difusión. La observación en el host más la lógica de tabla en el switch explica todo el conjunto de síntomas.

| Mecanismo | Alcance | Efecto en el tráfico | Pista de soporte |
| --- | --- | --- | --- |
| Aprendizaje de origen | Puerto más VLAN | Unicast conocido sale por un puerto | Dispositivo movido se reaprende rápido |
| Inundación | Dominio de difusión VLAN | Desconocido y difusión llegan a todos | Dispositivos silenciosos requieren sondeo |
| Seguridad de puerto | Puerto de acceso único | Limita conteo MAC, acción de infracción | Enlace activo con ruta de datos muda |
| Puerto de acceso | Una VLAN sin etiquetar | Conexión de dispositivo final | VLAN errónea da ámbito DHCP erróneo |
| Puerto troncal | Muchas VLAN etiquetadas | Enlace switch a switch o router | La VLAN nativa debe coincidir en ambos extremos |

:::predict Una PC trasladada aparece ahora en otro puerto del switch, pero su dirección y puerta de enlace cambiaron después del traslado. ¿Qué debería verificar el técnico?
Compara la asignación de VLAN del nuevo puerto con el mapa de puertos documentado, porque otro dominio de difusión puede proporcionar un ámbito DHCP y una puerta de enlace distintos.
:::

:::warning Errores comunes
- Esperar que un switch enrute entre VLAN sin un dispositivo de capa 3.
- Llamar a una dirección IP de administración una entrada de tabla de reenvío para hosts.
- Desconectar dispositivos y esperar que las entradas aprendidas desaparezcan al instante. Los temporizadores de envejecimiento rigen la caducidad.
- Tratar el filtrado MAC como autenticación sólida contra suplantación.
- Conectar una PC a un puerto de VLAN de impresoras y culpar a los servidores DHCP.
:::

:::exam-lens Enfoque del examen
- Los switches aprenden direcciones MAC de origen por puerto y VLAN.
- Unicast conocido sale por un puerto. Unicast desconocido se inunda en la VLAN.
- La difusión permanece dentro del dominio de difusión de la VLAN.
- Las VLAN necesitan routers o switches de capa 3 entre ellas.
- Los puertos de acceso transportan una VLAN. Los troncales transportan muchas VLAN etiquetadas.
:::

## Resumen

- El aprendizaje explica la autorrecuperación tras movimientos.
- El envejecimiento explica la reinundación para dispositivos silenciosos.
- La seguridad de puerto explica patrones de enlace activo pero sin datos.
- Los mapas de VLAN pertenecen junto a los mapas de puertos en la documentación.
- Los comandos show del ingeniero confirman el estado de tabla y VLAN.
