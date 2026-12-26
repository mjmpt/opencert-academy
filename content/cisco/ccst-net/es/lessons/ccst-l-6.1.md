---
id: ccst-l-6.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-6.1
lang: es
title: Cómo filtran el tráfico los firewalls
summary: Describir cómo operan los firewalls para filtrar tráfico usando reglas de denegación y permiso, puertos y protocolos bloqueados, e inspección
  con estado.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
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
Una oficina de sucursal puede navegar por sitios de proveedores y recibir correo, pero un técnico no logra abrir el recurso compartido del servidor de archivos y un escaneo desde internet informa un host silencioso. Un solo firewall explica los tres comportamientos mediante listas de permisos y denegaciones aplicadas a direcciones, puertos y protocolos. Los firewalls son motores de políticas situados en las rutas. Comprender el orden de reglas, el manejo de retorno con estado y los puertos comúnmente bloqueados convierte una conectividad parcial misteriosa en una conversación legible sobre políticas. El personal de nivel inicial rara vez escribe reglas de producción, pero cada ticket necesita evidencia de firewall recopilada con claridad.
:::

## Lo que necesita saber

### Reglas, orden y postura predeterminada

Un firewall evalúa paquetes o flujos contra una lista ordenada de reglas. Cada regla compara condiciones como direcciones de origen y destino, puertos, protocolos, aplicaciones, horarios e identidad de usuario en plataformas modernas. La primera regla coincidente decide permitir o denegar, salvo que también se disparen reglas de registro posteriores. Una denegación implícita al final rechaza todo lo que no coincidió. Las reglas explícitas de denegación ubicadas antes de permisos pueden ocultar autorizaciones previstas, un error clásico de configuración donde una denegación amplia gana en silencio frente a un permiso específico escrito más abajo.

El diseño de reglas sigue el principio de mínimo privilegio. Permita solo los flujos necesarios entre zonas nombradas para servicios nombrados. Registre las denegaciones en el perímetro durante incidentes. Revise las reglas para detectar objetos sin uso y permisos any to any acumulados durante emergencias. Los registros de cambios indican propósito de negocio, propietario y vencimiento para aperturas temporales. Las reglas ocultas, los objetos superpuestos y los permisos de prueba olvidados son hallazgos habituales en auditorías. La evidencia de nivel inicial incluye números de regla cuando un administrador de firewall los solicita, nunca puertos adivinados ofrecidos como hechos.

Las zonas describen niveles de confianza. Las interfaces orientadas a internet se ubican en zonas no confiables. Las LAN de usuarios se ubican en zonas internas. Los segmentos de servidores se ubican en zonas protegidas con permisos más estrictos. Las redes de gestión se separan aparte. Un paquete que cruza zonas encuentra la política. Un paquete dentro de una misma zona en un mismo switch no encuentra ningún firewall en absoluto. Por lo tanto, atribuir la culpa al firewall exige conocer la ruta. El tráfico dentro de una misma VLAN que nunca cruza un límite enrutado no puede ser una decisión de firewall.

### Puertos, protocolos y tráfico de retorno con estado

Los puertos de transporte nombran servicios. Bloquear el puerto TCP 25 saliente interrumpe el envío directo de correo desde estaciones de trabajo mientras fluye el tráfico del navegador por el puerto 443. Bloquear el puerto TCP 3389 entrante detiene intentos de RDP desde internet mientras funciona el RDP transportado por VPN dentro del túnel. Los bloqueos de protocolo van más allá de los puertos. Los números de protocolo IPsec, los tipos ICMP y el tráfico encapsulado ESP o AH requieren manejo explícito en diseños más antiguos. Las VPN basadas en UDP y los medios de voz sufren cuando solo los hábitos de TCP moldean el conjunto de reglas.

Los firewalls con estado rastrean conversaciones. Una solicitud saliente permitida crea un estado que admite paquetes de respuesta coincidentes con el flujo aunque ninguna regla entrante abra el servidor. Los paquetes entrantes no solicitados sin estado encuentran la denegación implícita y desaparecen. El estado de NAT suele convivir junto al estado del firewall en dispositivos de borde. El comportamiento con estado explica las ilusiones de seguridad en redes domésticas y la necesidad de reenvío de puertos o VPN para servicios entrantes. Los filtros de paquetes sin estado reenvían cada paquete según sus propias cabeceras y tienen dificultades con la política de tráfico de retorno.

Los firewalls de capa de aplicación y las plataformas de próxima generación inspeccionan cargas útiles más profundas, identidades y señales de amenaza. Pueden permitir el puerto 443 solo para categorías web aprobadas, aplicar firmas de prevención de intrusiones y registrar la identidad del usuario desde la integración con el directorio. La profundidad aumenta el poder de las políticas y el riesgo de falsos positivos. La interpretación de nivel inicial aún comienza por direcciones, puertos, dirección del flujo y orden de reglas antes que los veredictos de aplicación. La mayoría de las historias de conectividad parcial se resuelven en esa capa superficial.

### Lectura de evidencia bloqueada sin supersticiones

Los síntomas se separan por servicio. Que falle una aplicación mientras otras pasan sugiere política de puerto o protocolo. Que falle todo lo remoto mientras funciona el tráfico local sugiere política de puerta de enlace, túnel o ruta ascendente. Que falle la resolución de nombres con éxito por dirección sugiere política de puerto DNS o resolvedor. Que haya silencio de ping con servicios funcionando sugiere filtrado de ICMP por diseño. Cada patrón dirige el ticket al administrador de firewall con tuplas de flujo precisas: origen, destino, protocolo, puerto, dirección y hora.

Los registros superan a las opiniones. Los registros de sesión del firewall anotan permisos y denegaciones con identificadores de regla. Una línea de registro de denegación que nombra la regla exacta cierra discusiones sobre qué dispositivo bloqueó un flujo. La ausencia de cualquier línea de registro para un flujo sugiere que la ruta nunca cruzó ese firewall. Los registros de traducción NAT añaden evidencia de mapeo de direcciones en los bordes. La sincronización de relojes entre dispositivos hace posible correlacionar registros a través del tiempo. Pegue tuplas y marcas de tiempo literalmente en las escalaciones.

Los permisos temporales de prueba siguen disciplina de cambios. Abra el flujo más estrecho por la ventana más corta con un propietario y una fecha de vencimiento. Vuelva a probar el flujo original. Retire el permiso y confirme el retiro en los registros. Las aperturas permanentes any any instaladas durante interrupciones regresan como vulnerabilidades del mañana cuando nadie se responsabiliza de retirarlas. Las respuestas del examen premian reglas estrechas, registradas y con vencimiento por encima de huecos permanentes amplios en todo escenario que ofrezca esa elección.

## Cómo funciona en la práctica

Demuestre el comportamiento de reglas con pruebas acotadas de eco y pruebas de servicio desde Windows. El silencio de eco junto a tráfico web funcionando demuestra política ICMP en lugar de muerte del servidor.

```
Pruebas de flujo en Windows
ping 192.168.20.1
ping 10.30.5.25
nslookup fileserver

Tupla de flujo para escalamiento
PC de origen 192.168.20.44 al servidor 10.30.5.25
Puerto de destino TCP 445 a la hora del incidente
Resultado: tiempo de espera agotado, puerta de enlace responde normalmente
Solicitud: línea de registro del cortafuegos para la tupla
```

El éxito de eco de la puerta de enlace demuestra la ruta local. El silencio de eco remoto es evidencia débil bajo tradiciones de filtrado ICMP. La tupla de escalación nombra protocolo y puerto para que los registros puedan confirmar una denegación o la ausencia de enrutamiento. El éxito de `nslookup` descarta sospechas sobre el DNS. Volver a probar el navegador o recurso compartido tras un permiso reglado cierra el ciclo. El orden de evidencia respeta cada capa en la que el firewall pueda residir.

| Elemento de regla | Ejemplo | Efecto | Indicio en el ticket |
| --- | --- | --- | --- |
| Permitir flujo estrecho | LAN hacia servidor TCP 445 | El servicio nombrado abre | Funciona tras cambio reglado |
| Denegación antes de permiso | Denegación amplia oculta permiso estrecho | El flujo previsto sigue bloqueado | Número de regla en registros |
| Denegación implícita | Sin coincidencia al final de la lista | Tráfico entrante no solicitado cae | El estado cubre solo respuestas |
| Cruce de zona | Internet hacia segmento de servidores | La política aplica en el límite | Flujo intra VLAN exento |

### Explicar por qué funciona HTTPS cuando falla ping

Separa las dos pruebas antes de asignar el caso a un responsable. Ping usa solicitudes de eco de ICMP, mientras que el portal usa TCP en el puerto de su servicio. Un firewall con estado puede permitir la solicitud HTTPS y sus respuestas correspondientes sin permitir tráfico entrante no solicitado ni diagnósticos por ICMP. La respuesta de la puerta de enlace confirma una ruta de prueba local, y el portal funcional confirma un intercambio correcto con el servicio. Ninguno de esos resultados demuestra que se permita cualquier protocolo hacia el servidor. Un tiempo de espera agotado no equivale a un rechazo registrado, así que describe el resultado con precisión.

Si el servicio que usa la persona está disponible, no solicites una apertura general del firewall solo para obtener respuesta a ping. Si un diseño de supervisión aprobado requiere eco para diagnóstico, comprueba la política y los registros correspondientes a la combinación de origen, destino y protocolo de ICMP. Si no hay una entrada en el registro del firewall, confirma que la prueba haya atravesado ese dispositivo y que la hora y los filtros del registro abarquen el intervalo correcto. Un flujo que nunca llegó al firewall no puede aparecer como rechazado por este. En una escalación, incluye la dirección de origen, la dirección de destino, el protocolo, la dirección del tráfico, el puerto cuando corresponda y la hora, para que el administrador del firewall pueda buscar un evento concreto.

Ante una interrupción de una aplicación, prueba la ruta real del servicio y conserva su resultado por separado del de ping. Si el navegador falla y ping responde, investiga el puerto del servicio, el proceso que escucha, la resolución de nombres, el certificado o las capas de autenticación. Si ping falla pero el servicio funciona, documenta la política de ICMP y evita afirmar que el host no es accesible. Las reglas temporales controladas requieren un flujo limitado, un responsable, una fecha de vencimiento y la verificación de su eliminación. Así se evita que una excepción de diagnóstico se convierta en un permiso permanente sin revisar.

### Distinguir la evidencia de las reglas de la evidencia de conectividad

La decisión de un firewall se aplica a un flujo concreto. Anota las direcciones de origen y destino, el protocolo, el puerto de destino cuando corresponda, la dirección del tráfico y la hora antes de pedir a un administrador que busque en los registros. Una frase como «la red lo bloquea» no identifica una regla ni demuestra que un paquete haya atravesado el firewall. La tabla de sesiones puede mostrar un estado establecido para el intercambio HTTPS permitido, mientras que una prueba ICMP independiente no tiene una sesión correspondiente. Esto concuerda con una política que permite la aplicación y bloquea los diagnósticos.

Haz una comparación controlada. Prueba el mismo portal desde la misma estación de trabajo antes y después de un cambio de política limitado y aprobado, y registra la hora exacta y el resultado. Si el cambio no está autorizado, no añadas por tu cuenta un permiso temporal. Pide al responsable del firewall que revise la regla y los registros pertinentes. Una excepción temporal debe tener un responsable identificado y una fecha de vencimiento, y se debe verificar su eliminación al terminar la prueba. No abras un rango amplio de origen o destino para hacer desaparecer un síntoma: una regla más extensa puede exponer otros servicios y volver ambiguo el resultado.

Si falla la propia solicitud HTTPS, compara la evidencia de resolución de nombres, ruta, certificado y proceso que escucha en el servicio antes de concluir que la causa es una regla del firewall. Es posible que el firewall permita el flujo y que el servidor rechace la solicitud de la aplicación. A la inversa, un error del navegador local puede producirse antes de que ningún paquete llegue al firewall. La evidencia de varias capas evita que una prueba de ping, sea correcta o fallida, se convierta en el único fundamento de una solicitud de cambio.

:::predict Una persona informa que HTTPS funciona hacia el portal interno, pero ping al mismo servidor agota el tiempo de espera. La puerta de enlace responde y el registro del firewall no contiene ningún rechazo del flujo HTTPS. ¿Cuál es la siguiente conclusión mejor respaldada?
El resultado de ping por sí solo no demuestra un fallo total de la ruta. Es posible que se filtre el eco de ICMP y se permita TCP 443. Registra el protocolo, el origen, el destino y la hora, y comprueba por separado la política de ICMP del firewall o del endpoint. La sesión HTTPS correcta demuestra que la ruta de la aplicación funciona para ese servicio en ese momento.
:::

:::warning Errores comunes
- Culpar a un firewall por tráfico intra VLAN que nunca lo atraviesa.
- Abrir permisos any to any durante caídas sin fecha de vencimiento.
- Leer el silencio de ping como fallo total de ruta.
- Escribir denegaciones amplias encima de permisos estrechos y perseguir fantasmas.
- Escalar sin la tupla de origen, destino, protocolo y puerto.
:::

:::exam-lens Enfoque del examen
- La primera coincidencia gana en listas ordenadas de reglas.
- La denegación implícita cierra el tráfico sin coincidencia.
- Los firewalls con estado admiten respuestas a flujos permitidos.
- Los puertos nombran servicios en las tuplas de política.
- Las zonas definen dónde se aplica la política.
:::

## Resumen

- Los fallos parciales suelen significar permisos parciales.
- Las líneas de registro identifican reglas decisivas por número.
- Los permisos de prueba estrechos y con vencimiento superan a los huecos permanentes.
- El silencio de ICMP es evidencia compatible con políticas de filtrado.
- Las tuplas y marcas de tiempo hacen accionables las escalaciones.
