---
id: sscp-l-6.2
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-6.2
lang: es
title: 'Ataques de red: reconocimiento, suplantación, denegación de servicio e interceptación'
summary: Los ataques de red siguen rutas desde el reconocimiento hasta la explotación y el daño sostenido. La suplantación y los ataques de intermediario
  subvierten la confianza de direcciones, nombres o sesiones. La denegación de servicio agota ancho de banda, conexiones o recursos de aplicación.
  La escucha clandestina prospera donde el tráfico carece de cifrado o protección física. La defensa combina comprensión del ataque con segmentación,
  filtrado, monitorización y límites de ritmo.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/94/final
  title: NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Intrusion Detection and Prevention Systems
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines on Firewalls and Firewall Policy
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: RFC 1035, Domain Names (IETF)
  checked: 2026-12-10
  expect:
  - Domain names
- url: https://www.rfc-editor.org/rfc/rfc793.txt
  title: RFC 793, Transmission Control Protocol (IETF)
  checked: 2026-12-10
  expect:
  - Transmission Control Protocol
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
Las personas usuarias informan de que un portal de pedidos ocupado carga lento en horas punta, los registros de seguridad muestran intentos repetidos de conexión desde muchas direcciones, y una gerencia insiste en que la lentitud es un ataque distribuido mientras las personas desarrolladoras culpan a una consulta de base de datos. La persona analista de guardia debe separar el dolor de capacidad del tráfico hostil usando evidencia de paquetes y flujos antes de que nadie compre mitigación de emergencia. Esta lección explica las principales familias de ataques de red, sus huellas observables y las respuestas defensivas acordes con cada huella.
:::

## Lo que necesita saber

### Reconocimiento y escaneo

Los atacantes mapean objetivos antes de golpear. Los escaneos de puertos descubren servicios abiertos, la captura de banners identifica versiones de software y la enumeración DNS enumera hosts y servidores de correo. El descubrimiento de hosts sondea rangos en busca de sistemas vivos. Las huellas incluyen muchas conexiones cortas a puertos secuenciales, destinos inusuales desde un origen y consultas por registros que la organización no suele publicar. Los escaneos son ruidosos pero inteligencia útil para corregir la exposición: servicios de prueba olvidados, interfaces de gestión orientadas a Internet y subdominios obsoletos que nadie gestiona. La defensa empieza minimizando los servicios expuestos, filtrando las rutas de gestión, monitorizando patrones de escaneo y alertando ante ráfagas de enumeración. Los enunciados de examen sobre sondeos lentos, banners de versión o listas de hosts apuntan a reconocimiento. Trate la evidencia de escaneo como preparación del atacante, verifique qué servicios están realmente expuestos y cierre las puertas innecesarias en lugar de celebrar el firewall que registró el intento.

### Suplantación y ataques de intermediario

La suplantación falsifica la identidad en alguna capa. La suplantación de IP falsifica direcciones de origen, el envenenamiento de ARP redirige el tráfico local a través de una máquina atacante, la suplantación de DNS planta respuestas falsas de nombres, y los puntos de acceso fraudulentos suplantan redes inalámbricas confiables. Los ataques de intermediario interceptan la comunicación entre partes subvirtiendo enrutamiento, resolución de nombres, certificados o asociación inalámbrica, y después leen o alteran el tráfico que carece de protección de extremo a extremo. Las huellas incluyen cambios repentinos de la MAC de la pasarela, advertencias de certificado, direcciones duplicadas y rutas de tráfico con desvíos imposibles. Las defensas se superponen donde se comprueba la confianza: protecciones de red conmutada contra el abuso de ARP, DNS autenticado donde se apoye, disciplina de validación de certificados, transporte cifrado con endpoints verificados y monitorización de cambios en vinculaciones de direcciones. Los enunciados de examen que mencionan inicios redirigidos, pasarelas falsas o pancartas de advertencia apuntan aquí. La corrección autentica la ruta o el endpoint, en lugar de cifrar simplemente hacia quien responda.

### Denegación de servicio y agotamiento de recursos

Los ataques de denegación de servicio agotan algún recurso que los usuarios necesitan. Las inundaciones volumétricas saturan enlaces, los ataques de protocolo agotan tablas de conexión con handshakes a medio abrir, las inundaciones de aplicación consumen trabajadores del servidor con peticiones costosas, y los ataques de amplificación engañan a reflectores para multiplicar el tráfico hacia víctimas. Los ataques distribuidos movilizan muchas fuentes y derrotan los bloqueos simples por origen. Los portales lentos en horas punta pueden ser en cambio capacidad, bloqueos de base de datos o consultas ineficientes, y por eso la evidencia de flujos importa antes de comprar mitigaciones. La defensa se aplica en la capa correcta: filtrado ascendente del proveedor y absorción por red de entrega de contenido para el volumen, cookies SYN y límites de conexión para el agotamiento de protocolo, limitación de ritmo de peticiones y caché para inundaciones de aplicación, y cierre de reflectores abiertos que usted opere. La ingeniería de disponibilidad como redundancia y degradación elegante acota el daño durante los ataques. Las opciones de examen deben hacer corresponder la capa de defensa con la capa de ataque. Bloquear una dirección contra una inundación distribuida, o comprar ancho de banda para un defecto de aplicación, falla esa correspondencia.

### Interceptación, inyección y abuso de puertos

La escucha pasiva lee tráfico sin cifrar en medios compartidos, conmutadores comprometidos o redes inalámbricas fraudulentas. La inyección activa inserta paquetes o altera flujos explotando comprobaciones débiles de sesión. La redirección y el secuestro de sesión roban conversaciones autenticadas donde los tokens están expuestos o son previsibles. El abuso de puertos de conmutador incluye la inundación de MAC que degrada conmutadores a concentradores, servidores DHCP fraudulentos que entregan pasarelas falsas, y manipulación del spanning tree que crea bucles o agujeros negros. Las defensas incluyen cifrado para flujos sensibles, seguridad de puertos que limita direcciones aprendidas, snooping de DHCP con enlaces ascendentes confiables, inspección dinámica de ARP donde se apoye, y monitorización de cambios de configuración en dispositivos de red. Cada defensa mapea a una capa donde se supuso confianza. Los enunciados de examen que mencionan credenciales cruzando redes inalámbricas abiertas, servidores DHCP nuevos repentinos o conmutadores inundando destinos desconocidos apuntan a estas familias. Autentique los servicios de infraestructura, cifre el tráfico sensible y alerte ante cambios de topología que las redes tranquilas nunca deberían producir.

## Cómo funciona en la práctica

La persona analista separa el tráfico legítimo lento de los patrones hostiles en los registros de flujos. El extracto siguiente muestra la evidencia usada para la decisión sobre el portal.

```text
Extracto de revisión de flujo, portal de pedidos en hora punta
Patrón de pico legítimo:
  Muchas sesiones HTTPS breves desde rangos de direcciones de clientes
  Los tiempos de respuesta se asociaron con esperas por bloqueos de base de datos, con el peor resultado en las consultas de pago
También se observó un patrón hostil:
  Intentos de conexión repetidos a 22, 23 y 3389 desde direcciones rotativas
  Ningún inicio de sesión tuvo éxito; los intentos se detuvieron en las reglas de filtrado
Notas de muestra de paquetes capturados en el borde del portal:
  09:41:02 source varied dest portal:443 flags SYN packets large volume
  09:41:03 source varied dest portal:443 flags ACK packets matching replies
  Conclusión: la lentitud del portal seguía las esperas de la base de datos; el ruido de escaneo era independiente
Acciones: se corrigió la consulta de base de datos, se confirmó que los puertos de administración siguen cerrados externamente y se mantuvieron las alertas
```

La evidencia dividió el incidente en dos problemas con responsables distintos. La clientela golpeaba legítimamente las consultas de pago, mientras escáneres sondeaban puertos de gestión cerrados desde direcciones rotativas. Comprar mitigación de inundación para el portal habría dejado intacto el defecto de la base de datos, y ajustar solo la base de datos habría dejado sin preguntar las cuestiones de exposición. Hacer corresponder la defensa con la capa evitó ambos errores. Para el examen, nombre la familia de ataque desde su huella, verifíquela con evidencia de flujos o paquetes y elija la mitigación en la capa que se agota o se engaña. El dolor de capacidad y el tráfico hostil pueden coexistir y suelen necesitar correcciones separadas.

### Comparación

| Familia de ataque | Huella observable | Defensa acorde con la capa |
| --- | --- | --- |
| Escaneo de reconocimiento | Sondeos secuenciales de puertos y peticiones de banner | Minimice servicios expuestos y alerte ante enumeración |
| Suplantación o interceptación | Cambios de pasarela, advertencias de certificado, tráfico desviado | Autentique endpoints y servicios de infraestructura |
| Denegación de servicio volumétrica | Saturación de enlace desde muchas fuentes | Filtrado ascendente, capacidad de absorción y redundancia |
| Agotamiento de protocolo | Conexiones a medio abrir que consumen tablas | Protecciones SYN, tiempos de espera y límites de conexión |
| Inundación de aplicación | Peticiones costosas que consumen trabajadores | Límites de ritmo, caché y correcciones de eficiencia de la aplicación |

Las huellas nombran la familia, y la correspondencia de capas nombra la defensa. La evidencia de flujos y paquetes separa los fallos de capacidad del tráfico hostil antes de gastar.

:::predict Una alerta de supervisión informa de un aumento repentino del tráfico hacia el portal público. El equipo de marketing lanzó una campaña al mismo tiempo. ¿Qué ayudaría a distinguir una demanda legítima de un incidente de disponibilidad del servicio?
Compare las transacciones completadas, las tasas de error, los tiempos de respuesta y los patrones de tráfico con campañas anteriores. Pregunte al responsable del servicio cuál era el público y el horario previstos. Un mayor número de solicitudes por sí solo no permite identificar la intención. Si los usuarios están perdiendo el servicio, active el procedimiento de respuesta a incidentes de disponibilidad mientras el equipo evalúa la causa. Conserve el intervalo pertinente de supervisión para que el personal de respuesta pueda correlacionar cambios entre las capas del proveedor y de la aplicación.
:::

:::warning Errores comunes
- Comprar mitigación volumétrica para lentitudes causadas en realidad por bloqueos o consultas de base de datos.
- Bloquear una sola dirección de origen contra ataques distribuidos con infraestructura rotativa.
- Cifrar tráfico hacia un endpoint no autenticado mientras la interceptación redirige sesiones.
- Celebrar los registros de firewall de escaneos mientras servicios de gestión expuestos permanecen abiertos.
- Ignorar DHCP fraudulento, envenenamiento de ARP o inundación de conmutadores como meras rarezas de red.
:::

:::exam-lens Enfoque del examen
- Reconozca las huellas de reconocimiento y cierre los servicios expuestos que revelan.
- Identifique suplantación, intermediario e interceptación a partir de fallos de confianza.
- Clasifique la denegación de servicio por la capa agotada y haga corresponder la mitigación ahí.
- Use evidencia de flujos y paquetes para separar ataques de fallos de capacidad.
- Refuerce la infraestructura de conmutadores y nombres frente a redirección y servicios fraudulentos.
:::

## Resumen

- Los ataques de red siguen rutas desde el reconocimiento hasta la explotación y el daño sostenido.
- La suplantación y los ataques de intermediario subvierten la confianza de direcciones, nombres o sesiones.
- La denegación de servicio agota ancho de banda, conexiones o recursos de aplicación.
- La escucha clandestina prospera donde el tráfico carece de cifrado o protección física.
- La defensa combina comprensión del ataque con segmentación, filtrado, monitorización y límites de ritmo.
