---
id: cysa-l-3.3
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.3
lang: es
title: 'Técnicas de respuesta: alcance, adquisición de pruebas y cadena de custodia'
summary: Cómo determinar el alcance de un incidente activo, recopilar pruebas volátiles y no volátiles en el orden correcto, verificar su integridad
  con hashes, mantener la cadena de custodia y conservar registros y pruebas de nube para análisis posterior.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-24
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - chain of custody
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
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
El EDR de una empresa de ingeniería alerta sobre extracción de credenciales en un servidor de archivos a las 14:05. En pocos minutos, el analista ve que la misma cuenta de administrador inicia sesión en otros tres servidores. La dirección quiere borrar y reconstruir los servidores de inmediato «por seguridad». El analista sabe que así destruiría las pruebas necesarias para entender cómo entró el atacante, qué datos consultó y qué otros sistemas están afectados. Esta lección cubre técnicas para actuar rápido sin perder pruebas útiles.
:::

## Lo que necesita saber

### Determinación del alcance

El alcance responde qué sistemas, cuentas, datos y período están implicados. Técnicas:

- **Pivotar entre indicadores:** busque en SIEM y EDR la misma cuenta, hash, IP, dominio o línea de comandos en todos los sistemas.
- **Crear una cronología:** ordene por hora los eventos de todas las fuentes para hallar la primera actividad maliciosa conocida, paciente cero, y la más reciente.
- **Revisar la actividad de cuentas:** inicios de sesión, cambios de privilegios, cuentas y reglas de buzón nuevas y claves API.
- **Revisar la red:** flujos hacia los hosts afectados y desde ellos, conexiones internas inusuales y volumen de datos salientes.
- **Consultar el contexto del activo:** función y datos almacenados en cada sistema afectado.

El alcance cambia a medida que aparecen pruebas. Revíselo con regularidad.

### Orden de volatilidad

Recopile primero las pruebas más volátiles, porque desaparecen antes:

1. Registros y caché de CPU, que rara vez se pueden recoger.
2. **Memoria RAM:** procesos en ejecución, conexiones, código inyectado, datos descifrados y credenciales activas.
3. **Estado de red:** conexiones activas y tablas de rutas y ARP.
4. **Procesos activos y usuarios con sesión iniciada.**
5. **Archivos temporales** y archivos swap o de paginación.
6. Contenido del **disco**.
7. **Registros remotos** y datos de supervisión.
8. **Copias de seguridad y archivos históricos.**

Apagar una máquina antes de capturar la memoria destruye las pruebas más volátiles.

### Métodos de adquisición

- **Captura de memoria** con herramientas confiables ejecutadas desde medios externos o desplegadas por EDR.
- **Imagen de disco:** copia bit a bit con bloqueadores de escritura para discos físicos. Para máquinas virtuales e instancias de nube, use **instantáneas** de disco.
- **Recopilación de respuesta en vivo:** obtenga procesos, servicios, ejecuciones automáticas, conexiones y registros mediante scripts o EDR.
- **Preservación de registros:** exporte datos SIEM, firewall, proxy, DNS y auditoría de nube antes de que los elimine la retención.
- **Pruebas de nube:** tome instantáneas de volúmenes, preserve versiones de almacenamiento de objetos, exporte registros de auditoría del plano de control y registre metadatos de instancias.

### Integridad y cadena de custodia

- Calcule hashes **criptográficos** SHA-256 de cada imagen y archivo al adquirirlos y otra vez antes de analizarlos. Si coinciden, las pruebas no cambiaron.
- Trabaje con **copias**, nunca con el original.
- La **cadena de custodia** registra quién recogió cada elemento, cuándo, dónde y cómo, quién lo manejó después y dónde se almacena. Las interrupciones en la cadena pueden invalidar las pruebas en un proceso legal.
- Guarde las pruebas de forma segura y con acceso controlado.

### Aspectos legales y de privacidad

Involucre pronto al equipo legal cuando pueda haber litigios, informes regulatorios o intervención de las autoridades. Una **retención legal** puede exigir conservar datos más allá del período normal. Respete las reglas de privacidad al recopilar datos de empleados.

### Comparación: decisiones rápidas

| Situación | Mejor opción | Motivo |
|---|---|---|
| Host que está exfiltrando datos | Aislar la red mediante EDR y mantenerlo encendido | Detiene el daño y conserva la memoria |
| Pruebas de una VM en la nube | Crear instantáneas de volúmenes, exportar registros y aislar con un grupo de seguridad | Conserva el estado |
| La dirección exige borrar de inmediato | Capturar memoria e imagen antes de reconstruir | Conserva pruebas sobre la causa raíz |
| Los registros se sobrescriben en siete días | Exportar ahora al almacenamiento de pruebas | Evita perderlos |

### Artefactos habituales

Además de memoria y discos, recopile artefactos específicos que respondan preguntas concretas: registros de eventos de Windows, Security, System, PowerShell Operational y Sysmon si está instalado; archivos prefetch y shimcache que muestran ejecuciones; tareas y servicios; historial del navegador; historial de shell en Linux (`~/.bash_history`); registros de acceso web; registros de autenticación de proveedores de identidad; y registros de auditoría de nube, como llamadas a API del plano de gestión. La respuesta en vivo de EDR puede recopilar muchos de estos datos de decenas de hosts a la vez. Esto ayuda a determinar el alcance antes de decidir qué discos crear como imágenes completas.

### Documentación durante el trabajo

Mantenga un registro del caso con cada acción, comando o herramienta exactos, sistema, hora y persona responsable. Guarde capturas de hallazgos importantes y resultados de consultas en el repositorio de pruebas, junto con sus hashes. Este registro sustenta el informe final y cualquier proceso legal.

## Cómo funciona en la práctica

```text
14:05 Alerta de EDR: acceso a LSASS en FS-01 por proceso desconocido
14:08 Investigación: la misma cuenta de administrador (svc-backup) inició sesión en FS-02, APP-01 y DC-02 desde las 13:40
14:12 El comandante del incidente aprueba aislar FS-01, FS-02 y APP-01 mediante contención de red de EDR
      (DC-02 no se puede aislar sin causar impacto -> supervisar de cerca y restringir svc-backup)
14:15 Deshabilitar svc-backup; restablecer su contraseña; revocar tickets Kerberos (plan krbtgt posterior)
14:20 Captura de memoria en FS-01, FS-02 y APP-01 mediante EDR; hashes registrados
14:50 Instantáneas de VM de los tres; exportación de SIEM de los 7 días anteriores para svc-backup y los hosts
15:30 Formulario de cadena de custodia para cada elemento:
      Elemento: imagen de memoria de FS-01 | SHA-256: 9f2c...e1 | Recogido por: A. Analyst 14:22
      Almacenado: recurso compartido de evidencias \\ev01\case-2211 (restringido) | Transferencias: ninguna todavía
```

Calcule el hash de una imagen en Windows y Linux:

```text
PS> Get-FileHash .\FS-01-mem.raw -Algorithm SHA256
$ sha256sum fs01-disk.img
```

La cronología muestra que la primera actividad maliciosa fue un inicio de sesión VPN de svc-backup a las 13:36 desde un país inusual. El alcance ahora incluye la VPN, y la investigación de causa raíz analiza cómo se filtró la contraseña de la cuenta de servicio.

### Trabajo con recursos limitados

Los equipos pequeños no pueden crear imágenes de todos los sistemas. Priorice sistemas con actividad maliciosa confirmada, sistemas con datos sensibles y sistemas que puedan mostrar el punto de entrada. Use respuesta en vivo de EDR para recopilar rápidamente artefactos específicos de muchos hosts y cree imágenes completas solo cuando haga falta. Si faltan capacidades o herramientas, contacte pronto al proveedor de respuesta, no tarde.

Revise el registro en cada relevo de turno para que el siguiente analista sepa exactamente qué se recopiló y qué sigue pendiente.

### Ejemplo trabajado: preservar un conjunto limitado de evidencias

Un ticket del servicio de asistencia indica que a las 09:10 apareció una solicitud de inicio de sesión inesperada en una estación de trabajo de finanzas. El endpoint sigue encendido y el analista asignado ve un aviso de que los registros centrales rotarán a la mañana siguiente. El analista abre un caso y registra el nombre del host, el usuario asignado, la zona horaria, el número de ticket y la fuente horaria usada por el sistema de supervisión. Estos datos permiten a quienes revisen después comparar registros sin mezclar inadvertidamente la hora local con la central.

El analista exporta primero los registros pertinentes de identidad y alertas de endpoint mediante herramientas aprobadas, conserva las exportaciones originales e indica el intervalo de consulta. Como la información volátil se puede perder al apagar el equipo, se comunica con el líder del incidente y sigue el procedimiento de recopilación aprobado por la organización. No reinicia el dispositivo para facilitar el trabajo. Una persona de respuesta cualificada recopila los datos volátiles autorizados, registra la herramienta y las horas de inicio y finalización, y guarda el resultado en la ubicación de evidencias restringida.

Para cada elemento de evidencia, el registro de custodia identifica quién lo recopiló, cuándo, de qué fuente, dónde se almacenó y cada transferencia posterior. Un hash criptográfico puede ayudar a demostrar que una copia almacenada no cambió desde su adquisición, pero no demuestra que la fuente original fuera exacta ni que la recopilación estuviera completa. Por tanto, las notas del caso deben incluir tanto el hash como el método de adquisición.

El alcance se limita a la estación de trabajo y la cuenta identificada hasta que otras evidencias respalden su ampliación. El analista comprueba si la misma cuenta tiene actividad de autenticación en otros activos administrados y registra los resultados. Si aparece un segundo dispositivo, se documenta como una actualización de alcance con su propio registro de evidencias. Este límite disciplinado mantiene útil la investigación y evita afirmaciones sin respaldo.

:::predict Una estación de trabajo sigue encendida, el usuario informa de un inicio de sesión sospechoso y el almacén central de registros rotará los datos durante la noche; ¿qué evidencia debe priorizar el analista?
Registre la hora del incidente y la identidad del sistema, conserve de inmediato los registros centrales disponibles y coordine la recopilación de datos volátiles antes de apagar o reiniciar, si está autorizada y el equipo puede realizarla. El analista debe capturar para cada elemento la hora de recopilación, quién lo recogió, la fuente, el método y el destino. El alcance puede basarse en el informe del usuario, registros de autenticación, alertas del endpoint y datos de propiedad de activos, pero no debe tratar un indicador como prueba de que todos los dispositivos están afectados. Calcule hashes de los archivos adquiridos cuando corresponda, conserve los originales en modo de solo lectura y mantenga un registro de custodia para cada transferencia. Si la recopilación no se puede completar de forma segura, documente la limitación y escale en vez de improvisar.
:::

:::warning Errores habituales
- **Reiniciar o borrar antes de recopilar la memoria.**
- **Analizar las pruebas originales** en vez de copias verificadas.
- **No calcular hashes ni mantener la cadena de custodia.**
- **Limitar demasiado el alcance** y omitir cuentas y servicios de nube.
- **Dejar que caduquen los registros** durante una investigación larga.
:::

:::exam-lens Enfoque del examen
- Determine el alcance mediante pivotes, cronologías y revisión de cuentas y red.
- Aplique el orden de volatilidad al recopilar pruebas.
- Use hashes y cadena de custodia para proteger la integridad de las pruebas.
- Elija métodos de adquisición para sistemas físicos, virtuales y de nube.
:::

## Resumen

- Determine un alcance amplio y revíselo cuando aparezcan pruebas.
- Recopile memoria y estado de red antes que discos y registros.
- Calcule hashes al adquirir pruebas y analice copias.
- Mantenga una cadena de custodia para cada elemento.
- Preserve registros y pruebas de nube antes de que caduquen.
