---
id: sscp-l-6.1
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-6.1
lang: es
title: 'Fundamentos de redes: capas, direccionamiento y conmutación'
summary: Los modelos por capas separan el transporte físico, el encuadrado, el enrutamiento y los servicios de aplicación. El direccionamiento
  IP y la subdivisión en subredes deciden qué hosts comparten una red local y cuáles necesitan enrutamiento. Los conmutadores reenvían por dirección
  MAC dentro de un dominio de difusión; los routers reenvían por IP entre redes. Los servicios de nombres, direcciones y hora como DNS, DHCP y
  NTP hacen utilizables las redes. Las capturas de paquetes y los planes de direcciones convierten quejas vagas de conectividad en fallos localizados.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc791.txt
  title: RFC 791, Internet Protocol (IETF)
  checked: 2026-12-10
  expect:
  - Internet Protocol
- url: https://www.rfc-editor.org/rfc/rfc8200.txt
  title: RFC 8200, Internet Protocol Version 6 (IETF)
  checked: 2026-12-10
  expect:
  - Internet Protocol, Version 6
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: RFC 1035, Domain Names (IETF)
  checked: 2026-12-10
  expect:
  - Domain names
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: RFC 2131, Dynamic Host Configuration Protocol (IETF)
  checked: 2026-12-10
  expect:
  - Dynamic Host Configuration Protocol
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
Una sucursal nueva tiene cuarenta escritorios, impresoras que desaparecen de la lista de red y portátiles que pueden alcanzar Internet pero no el servidor de archivos de la habitación contigua. La empresa de cableado insiste en que todo está conectado correctamente y la gerencia pregunta si el fallo es inalámbrico, de direccionamiento o del conmutador nuevo. Esta lección ofrece el método por capas que localiza el fallo: enlace físico primero, después conmutación y direccionamiento, después enrutamiento y servicios, con cada capa probada antes de culpar a la siguiente.
:::

## Lo que necesita saber

### Capas y encapsulación

Los modelos de red dividen la comunicación en capas para que cada problema tenga un hogar. El modelo OSI nombra siete capas desde las señales físicas hasta el encuadrado de enlace de datos, el enrutamiento de red, las sesiones de transporte, la presentación y los servicios de aplicación. La práctica TCP/IP suele colapsar las capas superiores en servicios de aplicación sobre transporte sobre Internet sobre enlace. La encapsulación envuelve los datos en cada capa con encabezados que portan información de control para esa capa, como direcciones MAC en tramas, direcciones IP en paquetes, puertos en segmentos y encabezados de aplicación en mensajes. La disciplina de capas acelera la localización de fallos. Sin luz de enlace significa medios físicos, conectores o energía. Enlace sin conmutación de tráfico apunta a ajustes de VLAN o puerto. Conmutación correcta sin alcanzabilidad enrutada apunta a direccionamiento IP o pasarelas. Los enunciados de examen señalan las capas con síntomas: daños en cables, aprendizaje de MAC, límites de subred, sesiones TCP o errores de aplicación. Nombre primero la capa defectuosa más baja, porque las capas superiores no pueden compensar las inferiores rotas. Los modelos son mapas de diagnóstico, no diagramas de marketing.

### IPv4, subdivisión en subredes y rangos privados

Las direcciones IPv4 dividen los hosts en una porción de red y una porción de host, con máscaras de subred que marcan el límite. Dos hosts en la misma subred pueden intercambiar tráfico directamente en la capa dos. Los hosts en subredes distintas necesitan un router para reenviar paquetes entre redes. La subdivisión divide bloques para departamentos, sedes y zonas de seguridad, intercambiando espacio de direcciones frente a alcance de difusión y claridad de enrutamiento. Los rangos privados definidos para uso interno, incluidos los conocidos bloques 10.0.0.0/8, 172.16.0.0/12 y 192.168.0.0/16 en la documentación de RFC 1918, deben traducirse en los bordes de Internet mediante traducción de direcciones de red. Las direcciones de difusión y multidifusión sirven a la entrega en grupo dentro de alcances definidos. IPv6 rediseña el direccionamiento con un espacio mucho mayor, descubrimiento de vecinos que sustituye los hábitos de ARP y encabezados simplificados para el enrutamiento. Los profesionales deben calcular hosts utilizables, valores de red y difusión, y colocación de pasarela con confianza, porque los clientes mal direccionados se presentan como fallos misteriosos de aplicación. Las preguntas de examen pueden pedir un rango de subred o un juicio sobre la pasarela. Trabaje la aritmética de la máscara con lentitud y nombre red, rango de hosts y difusión antes de elegir.

### Conmutación, VLAN y enrutamiento

Los conmutadores aprenden qué direcciones MAC viven en qué puertos y reenvían tramas solo hacia el puerto necesario dentro de un dominio de difusión. Las VLAN dividen un conmutador físico en dominios de difusión separados, contienen el tráfico de difusión y separan departamentos o zonas de seguridad en la capa dos. Los enlaces troncales portan varias VLAN entre conmutadores con etiquetado, mientras los puertos de acceso entregan una VLAN sin etiquetar a un endpoint. Los routers reenvían paquetes entre redes IP usando tablas de enrutamiento construidas desde rutas conectadas, entradas estáticas y protocolos dinámicos. Las pasarelas por defecto atraen el tráfico hacia destinos fuera de la subred local. El spanning tree o equivalentes modernos evitan bucles de conmutación que funden dominios de difusión. Los síntomas de la sucursal apuntan aquí: impresoras que desaparecen sugiere desajuste de VLAN o aislamiento de puerto, Internet sin servidor local sugiere errores de pasarela o subred disfrazados de fallos de aplicación. Los enunciados de examen que distinguen la misma subred de las rutas enrutadas deciden si se espera comportamiento de conmutador o de router. Mantenga claras las claves de reenvío: MAC dentro del dominio, IP entre dominios.

### Transporte y servicios de apoyo

TCP presta un flujo de bytes fiable y ordenado con establecimiento de conexión, control de flujo y retransmisión, adecuado para web, correo y transferencia de archivos. UDP envía datagramas sin garantías de conexión y conviene a consultas DNS, streaming, voz y servicios horarios donde la rapidez y la sencillez superan a las promesas de entrega. Los puertos identifican endpoints de aplicación en los hosts, con asignaciones conocidas como DNS en 53, servidor y cliente DHCP en 67 y 68, y NTP en 123. Los servicios de apoyo hacen utilizable el direccionamiento. DHCP asigna direcciones, pasarelas y servidores DNS automáticamente. DNS traduce nombres a direcciones mediante una jerarquía distribuida con resolvedores en caché. NTP mantiene los relojes alineados para registros, certificados y ventanas de autenticación. ARP mapea direcciones IPv4 a direcciones MAC localmente, mientras el descubrimiento de vecinos de IPv6 maneja el rol equivalente. Los fallos en cualquier servicio de apoyo imitan interrupciones de aplicación, de modo que las pruebas deben consultar cada servicio directamente. Las respuestas de examen que aíslan el servicio fallido, en lugar de reinstalar aplicaciones, demuestran diagnóstico por capas.

## Cómo funciona en la práctica

La persona técnica prueba capa por capa en la sucursal. El extracto siguiente muestra comprobaciones de direcciones y observaciones de paquetes registradas en el ticket.

```text
Notas de aislamiento de fallos de sucursal
Comprobaciones de capas 1 y 2:
  Los indicadores de enlace coinciden en el conmutador y los escritorios; los cables dieron buen resultado en las pruebas
  La dirección MAC de la impresora se aprendió en el puerto 12 del conmutador en VLAN 20; se esperaba VLAN 30
  Al corregir la VLAN del puerto de acceso se restableció la visibilidad de la impresora
Comprobaciones de capa 3:
  Dirección del portátil 192.168.30.44, máscara 255.255.255.0, puerta de enlace 192.168.30.1
  Servidor de archivos 192.168.20.10, subred distinta; se requiere enrutamiento
  Faltaba la ruta de la puerta de enlace a la subred del servidor; se añadió mediante un cambio de red
Comprobaciones del servicio:
  DHCP proporcionó al portátil la puerta de enlace y el servidor DNS correctos
  La consulta DNS de fileserver.branch.local devolvió 192.168.20.10
  El ping por dirección y por nombre funcionó después de corregir la ruta
```

Dos fallos se ocultaron tras una sola queja. La impresora estaba en la VLAN equivocada en la capa dos, mientras los portátiles necesitaban una ruta ausente en la capa tres. Las comprobaciones de servicio despejaron después DHCP y DNS, lo cual evitó una reconstrucción innecesaria de la aplicación. El método importa más que las correcciones concretas: pruebe la capa más baja, avance un paso cada vez y registre observaciones que apunten a la siguiente prueba. Para el examen, calcule las subredes con cuidado, separe conmutación de enrutamiento por tipo de dirección y pruebe los servicios de apoyo directamente. Las historias de conectividad son historias de capas con ropa de aplicación.

### Comparación

| Preocupación de capa | Clave de reenvío | Síntoma típico de fallo |
| --- | --- | --- |
| Enlace físico | Señales sobre medios y puertos | Sin luz de enlace, errores tras daños en cables |
| Conmutación y VLAN | Dirección MAC dentro de un dominio de difusión | Una impresora en la VLAN equivocada desaparece para los usuarios |
| Enrutamiento | Dirección IP entre redes | Internet funciona, un servidor local en otra subred no |
| Transporte | Puertos TCP o UDP para aplicaciones | Host alcanzable, puerto de servicio rechazado o silencioso |
| Servicios de nombres y direcciones | Nombres DNS, concesiones DHCP, hora NTP | Los nombres fallan mientras las direcciones funcionan, los relojes derivan |

Diagnostique desde la capa más baja hacia arriba. El reenvío por MAC permanece dentro de un dominio de difusión; el reenvío por IP cruza redes mediante routers y pasarelas.

:::predict Una estación de trabajo puede acceder a una impresora de su propia subred, pero no a un servidor de otra subred. Otra estación conectada al mismo conmutador llega a ambas. ¿Qué configuración del host se debe comparar primero?
Compare la dirección, la longitud del prefijo y la puerta de enlace predeterminada con la configuración aprobada. La entrega local puede funcionar sin usar la puerta de enlace. Un equipo equivalente que funciona ofrece una comparación útil al comprobar cómo el dispositivo afectado selecciona una ruta.
:::

:::warning Errores comunes
- Culpar a las aplicaciones antes de probar enlace, VLAN, direccionamiento y pasarela.
- Confundir el reenvío del conmutador por dirección MAC con el del router por dirección IP.
- Calcular mal los límites de subred para que las pasarelas queden en la red equivocada.
- Tratar fallos de DNS o DHCP como interrupciones del servidor sin probar los servicios.
- Situar endpoints en la VLAN equivocada y cazar fallos enrutados que no existen.
:::

:::exam-lens Enfoque del examen
- Use modelos por capas para localizar fallos desde señales físicas hasta servicios de aplicación.
- Calcule subredes IPv4, pasarelas, rangos privados y rutas locales frente a enrutadas.
- Distinga conmutación, VLAN y enrutamiento por el comportamiento de reenvío por MAC e IP.
- Compare las garantías de TCP y UDP y los puertos conocidos de servicios.
- Pruebe DNS, DHCP, ARP o descubrimiento de vecinos y NTP como servicios separados.
:::

## Resumen

- Los modelos por capas separan el transporte físico, el encuadrado, el enrutamiento y los servicios de aplicación.
- El direccionamiento IP y la subdivisión en subredes deciden qué hosts comparten una red local y cuáles necesitan enrutamiento.
- Los conmutadores reenvían por dirección MAC dentro de un dominio de difusión; los routers reenvían por IP entre redes.
- Los servicios de nombres, direcciones y hora como DNS, DHCP y NTP hacen utilizables las redes.
- Las capturas de paquetes y los planes de direcciones convierten quejas vagas de conectividad en fallos localizados.
