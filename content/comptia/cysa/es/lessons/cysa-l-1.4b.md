---
id: cysa-l-1.4b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.4
lang: es
title: 'Búsqueda de amenazas: hipótesis, datos y técnicas'
summary: Cómo iniciar una búsqueda a partir de una hipótesis, qué datos y métodos usar y cómo convertir hallazgos en detecciones permanentes.
origin: ai-draft
sources:
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-23
  expect:
  - tactics
- url: https://csrc.nist.gov/pubs/sp/800/150/final
  title: SP 800-150, Guide to Cyber Threat Information Sharing (NIST)
  checked: 2026-11-23
  expect:
  - cyber threat information sharing
- url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
  title: Indicator of compromise (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - indicator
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
El SOC lleva tres meses sin incidentes confirmados y el panel está en verde. El CISO pregunta si la organización está protegida o tiene puntos ciegos. Las alertas solo cubren lo que conocen las reglas. La búsqueda de amenazas investiga actividad adversaria no detectada. Esta semana comprobará si hay servidores con tareas programadas usadas para persistir.
:::

## Lo que necesita saber

### Qué es la búsqueda de amenazas y qué no es

La búsqueda de amenazas es una investigación proactiva, guiada por un analista, que busca señales de vulneración en datos que las herramientas automatizadas no marcaron. Parte de la posibilidad de que ya exista una intrusión, el enfoque «asuma la vulneración», y pregunta dónde se escondería. No es lo mismo que el triaje, que responde a una alerta, ni que un escaneo de vulnerabilidades, que busca debilidades.

Una búsqueda tiene un inicio, una pregunta, y un cierre: una respuesta, una detección nueva, una brecha documentada o un incidente. Una búsqueda sin hallazgos sigue siendo útil si registra qué datos se comprobaron y qué brechas existen.

### Motivos para iniciar una búsqueda

- **Basada en inteligencia.** Un informe describe una campaña o técnica nueva. Empiece con indicadores o TTP.
- **Basada en hipótesis.** «Si un atacante robó una credencial de administrador de dominio, veríamos inicios de sesión de esa cuenta fuera del horario laboral y desde hosts inusuales».
- **Basada en anomalías.** Las líneas base y las estadísticas señalan valores atípicos, como un servidor con un proceso muy poco frecuente.
- **Basada en activos críticos.** Empiece por lo más importante, como sistemas de pago o código fuente, y pregunte quién puede acceder y cómo.
- **Posterior a un incidente.** Después de un incidente, busque la misma técnica en otros sistemas.

### Ciclo de búsqueda

1. **Hipótesis.** Una frase verificable vinculada a una técnica y a los datos disponibles.
2. **Datos.** Identifique los registros necesarios. Si no existen, ese es un hallazgo.
3. **Investigación.** Consulte, filtre y pivote. Use líneas base para separar la actividad normal.
4. **Resolución.** Clasifique el resultado como benigno, sospechoso, para escalar, o malicioso, como incidente.
5. **Puesta en operación.** Convierta consultas útiles en detecciones programadas, cierre brechas de visibilidad y documente la búsqueda.

### Técnicas

- **Agrupación por frecuencia (stacking).** Cuente una actividad en toda la flota y revise los valores menos comunes. Un proceso presente en 1 de 900 servidores merece más atención que otro presente en 899.
- **Agrupación y clústeres.** Agrupe por usuario, host, proceso padre o destino.
- **Análisis de cronología y secuencia.** ¿Qué ocurrió antes y después del evento sospechoso?
- **Línea base y desviación.** Compare con el comportamiento histórico de la misma entidad.
- **Búsqueda de indicadores.** Busque retrospectivamente hashes, dominios e IP.
- **Análisis de valores infrecuentes y cadenas.** Revise los agentes de usuario, líneas de comandos y nombres de tareas programadas menos frecuentes.

### Objetivos habituales de búsqueda

- Uso malicioso de herramientas legítimas del sistema, como PowerShell, WMI, `certutil`, `bitsadmin` y `mshta`.
- Persistencia mediante tareas programadas, servicios, claves Run y claves SSH nuevas.
- Acceso a credenciales mediante memoria de LSASS, Kerberoasting, es decir, muchas solicitudes de tickets de servicio, o DCSync.
- Movimiento lateral mediante creación de servicios remotos, recursos compartidos administrativos SMB y RDP entre estaciones de trabajo.
- Comando y control mediante beaconing, certificados TLS infrecuentes y anomalías DNS.
- Preparación y exfiltración de datos mediante archivos comprimidos seguidos de cargas grandes.

### Datos y herramientas de búsqueda

Los principales repositorios son SIEM, consolas de consulta EDR, registros Zeek, DNS, autenticación y auditoría de nube. Los notebooks, como Jupyter, ayudan con estadísticas y visualizaciones. Documente cada búsqueda en un expediente o biblioteca con hipótesis, técnica ATT&CK, fuentes de datos, consultas, resultado y acciones posteriores.

## Cómo funciona en la práctica

Hipótesis: «Un atacante con acceso administrativo a un servidor creó una tarea programada que ejecuta un script desde una carpeta modificable por el usuario». Técnica ATT&CK: Scheduled Task/Job (T1053). Datos: eventos 4698 de Windows Security, que registran la creación de tareas, y creación de procesos de Sysmon.

**1. Busque la creación de tareas.**

```text
index=wineventlog EventCode=4698 earliest=-30d
| rex field=TaskContent "<Command>(?<cmd>[^<]+)</Command>"
| rex field=TaskContent "<Arguments>(?<args>[^<]*)</Arguments>"
| stats count dc(host) as hosts values(user) as creators by cmd
| sort count
```

**2. Agrupe y revise los valores menos frecuentes.** Las tareas comunes, como el agente de copias de seguridad, aparecen en cientos de servidores. El extremo menos frecuente muestra:

```text
cmd                                   count hosts creators
C:\Windows\System32\cleanmgr.exe        312   312  SYSTEM
C:\Program Files\Veeam\...\agent.exe    241   241  SYSTEM
C:\ProgramData\upd\svcupd.bat             1     1  svc-deploy
C:\Windows\System32\cmd.exe               2     2  jlima
```

`svcupd.bat`, en `ProgramData`, se creó en un servidor con la cuenta de servicio `svc-deploy`, que nunca debería crear tareas. También resulta extraño que un usuario con nombre creara dos tareas `cmd.exe`.

**3. Investigue las relaciones.** En el host del archivo por lotes, averigüe qué ejecuta la tarea, quién inició sesión como `svc-deploy` antes y desde dónde.

```text
index=wineventlog host=SRV-FIN-07 EventCode=4624 user=svc-deploy earliest=-30d
| table _time LogonType IpAddress WorkstationName
```

El inicio de sesión llegó por RDP (tipo 10) desde la estación WS-0231 a las 02:11. Una cuenta de servicio no debería iniciar una sesión interactiva. El contenido del archivo, leído desde el disco, descarga un script desde una IP externa.

**4. Resuelva.** Es un verdadero positivo. Abra un incidente, aísle SRV-FIN-07 y WS-0231, restablezca la cuenta de servicio y busque en otros servidores el hash del archivo y los inicios de sesión de `svc-deploy` desde estaciones de trabajo.

**5. Ponga el resultado en operación.** Cree dos detecciones: creación de tareas por cuentas fuera de una lista de permitidas e inicios de sesión tipo 10 de cualquier cuenta de servicio. Añada cobertura de Sysmon a los servidores que no la tenían. Registre la fecha, la hipótesis, los datos, el resultado y las reglas nuevas.

### Búsqueda y actividades relacionadas

| Actividad | Motivo de inicio | Resultado |
| --- | --- | --- |
| Triaje de alertas | Se activa una detección | Cerrar o escalar la alerta |
| Búsqueda de amenazas | Hipótesis | Hallazgo, detección nueva o brecha |
| Escaneo de vulnerabilidades | Calendario | Lista de debilidades |
| Prueba de penetración | Encargo | Prueba de rutas explotables |
| Respuesta a incidentes | Incidente confirmado | Contención y recuperación |

:::predict Un evento de tarea programada menciona una cuenta de servicio, pero el servidor no tiene registros de creación de procesos para esa hora. ¿La tarea es legítima y cuál es el siguiente paso útil?
La ausencia del registro del proceso no vuelve legítima la tarea. Limita lo que puede establecer la búsqueda. Conserve el evento de creación de la tarea e inspeccione quién la creó, su definición, la función del host y los registros de cambios aprobados. Compruebe si el registro de procesos estaba habilitado y en buen estado en ese servidor a esa hora. Luego compare el nombre y la configuración de la tarea con la referencia conocida de la organización y consulte otras fuentes, como el inventario de endpoints o los registros centralizados de configuración de tareas. Escale si el creador o la acción no están autorizados e indique qué detalles de ejecución siguen siendo desconocidos. Registre la brecha de telemetría como resultado de la búsqueda y restablezca la cobertura faltante antes de afirmar que la búsqueda fue completa.
:::

```oca-lab
{
  "id": "cysa-hunt-branch-01",
  "type": "branch",
  "title": "Clasifique una tarea programada inusual",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una cuenta de servicio creó una tarea fuera de su ventana de despliegue habitual. Los registros de procesos están incompletos. ¿Cuál es la acción más segura?",
      "choices": [
        {
          "label": "Conserve el evento de la tarea, revise su definición y el registro de cambios, y documente la brecha de registro.",
          "verdict": "best",
          "outcome": "La búsqueda reúne contexto sin exagerar lo que demuestran los registros.",
          "explain": "El evento de la tarea es una pista. Hay que registrar y comprobar la falta de telemetría de procesos.",
          "next": "second"
        },
        {
          "label": "Cierre el caso porque no hay ningún evento de proceso.",
          "verdict": "avoid",
          "outcome": "Se descarta evidencia potencialmente pertinente pese a que la visibilidad es incompleta.",
          "explain": "La ausencia de un registro no demuestra actividad legítima cuando la recopilación está incompleta."
        }
      ]
    },
    "second": {
      "prompt": "La acción de la tarea no está en la referencia aprobada y no existe un ticket de cambio. ¿Qué debe hacer el analista?",
      "choices": [
        {
          "label": "Elimine la tarea inmediatamente e informe que el host está limpio.",
          "verdict": "avoid",
          "outcome": "Se puede perder evidencia y la causa queda sin examinar.",
          "explain": "Eliminar sin un paso de respuesta aprobado puede borrar contexto útil y no determina el alcance."
        },
        {
          "label": "Escale mediante el proceso de gestión de incidentes, conserve la evidencia y busque actividad relacionada en las fuentes disponibles.",
          "verdict": "best",
          "outcome": "El hallazgo se investiga y quedan claras la evidencia y la incertidumbre.",
          "explain": "Una tarea no aprobada requiere escalamiento; la falta de datos de proceso sigue siendo una limitación."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Buscar sin hipótesis.** «Busque cosas malas» no define cuándo terminar. Escriba primero la pregunta.
- **Buscar sin datos necesarios.** Si faltan registros, documente la brecha y añada la fuente en vez de investigar a ciegas.
- **No guardar las consultas.** Una búsqueda que no se puede repetir pierde valor. Guárdela, etiquétela y revísela.
- **Tratar algo infrecuente como malicioso.** La baja frecuencia merece investigación. Confirme el contexto antes de declarar un incidente.
- **Omitir la retroalimentación.** Una búsqueda útil debe convertirse en una detección. Si no encuentra nada, documente también las brechas.
- **Buscar solo indicadores.** Las búsquedas de comportamiento y técnicas encuentran variantes nuevas que las listas de indicadores no detectan.
:::

:::exam-lens Enfoque del examen
- Explique el propósito de la búsqueda y el enfoque de asumir que puede haber una vulneración.
- Formule una hipótesis a partir de un informe de amenazas o técnica ATT&CK e identifique los datos necesarios.
- Reconozca técnicas de búsqueda como agrupación por frecuencia, líneas base y análisis de relaciones.
- Describa cómo un hallazgo se convierte en detección, ticket o incidente.
- Compare la búsqueda con el triaje, el escaneo y las pruebas.
:::

## Resumen

- La búsqueda investiga lo que las detecciones no encontraron, a partir de una hipótesis y datos disponibles.
- La agrupación por frecuencia y las líneas base muestran comportamientos raros en grandes conjuntos de datos.
- Cada búsqueda termina en un incidente, una detección nueva, una mejora de visibilidad o un resultado negativo documentado.
- Los identificadores de técnicas ATT&CK vinculan las búsquedas con la cobertura.
- Documente hipótesis, consultas y resultados para que el trabajo se pueda ampliar y repetir.
