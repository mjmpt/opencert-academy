---
id: sscp-l-7.1
exam: isc2-sscp
lang: es
title: "Código malicioso y análisis de actividad maliciosa"
summary: "['Las familias de malware difieren por propagación y carga, desde virus y gusanos hasta ransomware y rootkits.', 'La identificación combina firmas, comportamiento, reputación y contexto de la telemetría de endpoints.', 'El análisis en aislamiento revela capacidades sin arriesgar sistemas de producción.', 'Los indicadores deben manejarse con cuidado porque envejecen, colisionan y necesitan corroboración.', 'La respuesta retira la persistencia y las vías de entrada, y después caza la actividad relacionada en todo el entorno.']"
---

## Escenario

Una estación de trabajo empieza a cifrar documentos mientras una segunda oficina informa del mismo mensaje emergente tras abrir adjuntos de facturas. El antivirus señala una máquina, pasa por alto otra, y la mesa de ayuda quiere eliminar archivos y seguir adelante. La persona líder del incidente aísla en cambio ambos hosts, preserva muestras por canales aprobados y pregunta qué hace cada programa, cómo llegó y dónde más aparece su huella. Esta lección cubre la identificación de malware y la disciplina de análisis que convierte la limpieza en erradicación.

## Lo que necesita saber

### Familias de malware por comportamiento

La clasificación por comportamiento guía la respuesta mejor que el folclore de nombres de archivo. Los virus se unen a archivos anfitriones y se propagan cuando esos archivos se ejecutan. Los gusanos se propagan solos por redes sin acción del usuario, explotando servicios o credenciales débiles. Los troyanos se disfrazan de software útil mientras portan cargas. El ransomware cifra o amenaza datos para pedir pago, a menudo con presión añadida de robo. Los rootkits ocultan su presencia y subvierten las vistas del sistema operativo. El spyware y los ladrones cosechan credenciales y documentos. Las herramientas de acceso remoto conceden canales de control al atacante. Las campañas modernas mezclan familias: un adjunto de phishing instala un cargador, que descarga un ladrón, que abre acceso remoto. Los enunciados de examen señalan las familias con pistas de propagación y carga. El tráfico de red que se propaga solo apunta a gusanos, los procesos ocultos apuntan a rootkits, y el cifrado para pago apunta a ransomware. Nombre el comportamiento antes de nombrar detecciones del proveedor, porque la erradicación sigue cómo persiste y se propaga el código.

### Identificación desde telemetría y muestras

La identificación empieza con la telemetría de endpoints: árboles de procesos, creación de archivos, cambios en el registro o en el arranque automático, conexiones de red y veredictos de detección de herramientas anti-malware. Los hashes dan huella a las muestras para compararlas, las firmas emparejan patrones conocidos, y los servicios de reputación añaden contexto, mientras el análisis de comportamiento observa lo que revelan la heurística y las ejecuciones en sandbox. Ninguna señal única zanja la identidad. Una actualización legítima firmada y una copia troyanizada pueden compartir nombres, y un veredicto limpio sobre una firma vieja prueba poco frente a código nuevo. Las personas analistas preservan muestras en almacenamiento aislado de evidencia cuando la política y la ley lo permiten, registran hashes sin ejecutar en hosts de producción, y correlacionan indicadores en todo el entorno para encontrar más hosts. Los informes de usuarios sobre mensajes emergentes o archivos renombrados son también evidencia, capturada antes de que la limpieza borre la historia. Las respuestas de examen deben corroborar entre fuentes de endpoint, red y correo. Eliminar el archivo visible y perder la persistencia es cosmético.

### Métodos seguros de análisis

El análisis determina las capacidades en entornos controlados. El análisis estático inspecciona la estructura del código, las cadenas y las importaciones sin ejecutar la muestra. El análisis dinámico ejecuta la muestra en un sandbox aislado con simulación monitorizada de archivos, registro y red. Los informes de comportamiento responden a preguntas prácticas: mecanismos de persistencia, acceso a credenciales, intentos de movimiento lateral, vías de robo de datos y canales de comando. La profundidad de ingeniería inversa se elige por necesidad. Los equipos de incidente suelen necesitar rápido el punto de entrada, la persistencia y los indicadores, mientras los casos legales pueden necesitar una procedencia más profunda. Las reglas de seguridad son absolutas: redes aisladas, instantáneas reversibles, sin credenciales de producción, y manejo de muestras mediante procedimientos aprobados de malware. Las personas analistas deben resistir ejecutar por curiosidad en máquinas de oficina. Los enunciados de examen ponen a prueba la disciplina de entorno con peticiones de abrir adjuntos sospechosos en estaciones de trabajo de analistas. Rechace. Analice en aislamiento, documente métodos y permita que los hallazgos impulsen la erradicación y las cacerías.

### Indicadores, caza y erradicación

Indicadores como hashes de archivo, dominios, direcciones y nombres de mutex apoyan las cacerías de hosts relacionados. Los indicadores decaen cuando los atacantes rotan la infraestructura, colisionan inocentemente cuando hay servicios compartidos, y necesitan etiquetas de confianza. Una caza consulta la telemetría de endpoints y de red buscando la huella, incluidas coincidencias conductuales más débiles más allá de hashes exactos, como el mismo método de persistencia o patrón de comando. La erradicación retira después muestras, entradas de persistencia, cuentas de atacante, tareas programadas y restos en navegador o correo, parchea la vulnerabilidad de entrada y rota las credenciales expuestas. La validación de la recuperación vigila señales de reinfección y confirma la integridad de los datos de negocio. Las lecciones alimentan el filtrado de correo, el control de aplicaciones y el coaching de usuarios donde los adjuntos fueron la entrada. Las respuestas de examen deben cazar más allá del paciente cero, erradicar la persistencia en lugar de los archivos visibles, y cerrar la vía de entrada. La respuesta al malware termina cuando cambia el ecosistema que admitió el código, no cuando un host parece tranquilo.

## Cómo funciona en la práctica

La respuesta sigue aislamiento, análisis y caza en todo el entorno. El extracto siguiente muestra el registro saneado de hallazgos usado por quienes responden.

```text
Malware findings extract, invoice attachment campaign
Patient hosts: WS-118 and WS-204, both isolated before cleanup began
Telemetry observed in sandbox analysis:
  Attachment macro dropped loader executable to user profile path
  Loader created persistence through a scheduled task, contacted rare external domain
  Credential access behaviour against browser stores observed in sandbox
Estate hunt:
  Hash hunt found no further hosts, behaviour hunt found one host with same task name
  Email gateway search found 14 recipients, 3 opened attachments, users contacted
Eradication recorded:
  Hosts rebuilt from clean image, task and loader removed by rebuild
  Exposed credentials rotated, mail filtering rule added for attachment pattern
  Entry path review: macros blocked by policy for external documents, update ticket raised
```

El análisis cambió el alcance. La coincidencia por hash sola habría perdido el segundo host con una copia distinta del cargador, mientras la caza por comportamiento lo encontró mediante el patrón de persistencia. La búsqueda en correo amplió el coaching a destinatarios que aún no habían informado de nada. Reconstruir retiró la persistencia con más fiabilidad que eliminar archivos, y el ticket de política de macros cerró la vía de entrada para la próxima campaña. Para el examen, clasifique por comportamiento, identifique mediante telemetría corroborada, analice solo en aislamiento, cace por indicadores y comportamiento, y erradique la persistencia más la entrada. Limpiar sin esa secuencia invita a la reinfección.

### Comparación

| Pista de familia | Comportamiento | Énfasis de respuesta |
| --- | --- | --- |
| Gusano | Se propaga solo por servicios de red | Segmente, parchee servicios, cace rutas de propagación |
| Ransomware | Cifra y amenaza datos para pago | Aísle, preserve copias, cace entrada y robo |
| Cargador troyano | Un disfraz útil deja caer más cargas | Retire el cargador y las herramientas entregadas, compruebe la persistencia |
| Rootkit | Oculta procesos y subverte vistas del sistema | Análisis sin conexión y reconstrucción desde medios confiables |
| Ladrón | Cosecha credenciales y documentos | Rote los secretos expuestos y cace el uso de accesos |

Las pistas de propagación y carga nombran la familia. La erradicación debe retirar la persistencia y las vías de entrada, y cazar más allá del primer host infectado.

## Errores comunes

- Eliminar archivos visibles mientras tareas programadas y entradas de persistencia sobreviven.
- Abrir muestras sospechosas en máquinas de analistas de producción para ver qué ocurre.
- Confiar en un solo veredicto limpio de firma frente a código nuevo o mutado.
- Tratar los hosts iniciales como alcance total sin cacerías en correo y por comportamiento.
- Reconstruir hosts dejando abierta la vía de entrada de macros, parches o credenciales.

## Enfoque del examen

- Clasifique el malware por comportamiento de propagación, persistencia y carga.
- Identifique muestras mediante hashes, telemetría, reputación y corroboración.
- Analice estática y dinámicamente solo dentro de entornos aislados.
- Cace en todo el entorno por indicadores y patrones de comportamiento, con etiquetas de confianza.
- Erradique la persistencia y las vías de entrada, rote los secretos expuestos y después valide la recuperación.

## Resumen

- Las familias de malware difieren por propagación y carga, desde virus y gusanos hasta ransomware y rootkits.
- La identificación combina firmas, comportamiento, reputación y contexto de la telemetría de endpoints.
- El análisis en aislamiento revela capacidades sin arriesgar sistemas de producción.
- Los indicadores deben manejarse con cuidado porque envejecen, colisionan y necesitan corroboración.
- La respuesta retira la persistencia y las vías de entrada, y después caza la actividad relacionada en todo el entorno.
