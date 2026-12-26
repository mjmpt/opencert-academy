---
id: cysa-l-3.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.1
lang: es
title: 'Aplicación de marcos: defensa basada en amenazas, equipos púrpuras y cobertura de detección'
summary: 'Cómo usan ATT&CK y otros marcos los analistas a diario: perfil de amenazas, mapeo de detecciones, ejercicios de equipo púrpura, pruebas
  con metodologías abiertas e informes de cobertura.'
origin: ai-draft
sources:
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-24
  expect:
  - tactics
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10
  checked: 2026-11-24
  expect:
  - web application security risks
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
Después del incidente de phishing, el CISO de la aseguradora financia un pequeño programa de defensa basada en amenazas. El responsable del SOC debe decidir qué técnicas de ataque importan más a la empresa, comprobar si las herramientas actuales las detectarían y realizar en seis semanas el primer ejercicio de equipo púrpura junto con el equipo rojo interno. La junta quiere un resumen de una página cada trimestre.
:::

## Lo que necesita saber

### Defensa basada en amenazas

La defensa basada en amenazas prioriza el trabajo de seguridad según cómo actúan adversarios reales contra organizaciones similares. Sus pasos son:

1. **Cree un perfil de amenazas:** ¿qué grupos adversarios y redes criminales atacan su sector, región y tecnología? Consulte informes de ISAC, proveedores, gobiernos e incidentes propios.
2. **Extraiga técnicas:** enumere las técnicas ATT&CK que usan esos adversarios, como T1566 Phishing, T1059.001 PowerShell, T1003 OS Credential Dumping y T1486 Data Encrypted for Impact.
3. **Evalúe la cobertura:** para cada técnica, registre controles preventivos, reglas de detección, fuentes de datos disponibles y playbooks de respuesta.
4. **Priorice las brechas:** corrija primero las técnicas probables con poca cobertura.
5. **Valide:** pruebe con emulación, no con suposiciones.

### Fuentes de datos y detecciones

ATT&CK relaciona **fuentes de datos** y **componentes de datos** con cada técnica, por ejemplo, creación de procesos, ejecución de comandos, contenido de tráfico de red y registros de autenticación. Antes de escribir una regla, confirme que el SIEM contiene suficientes datos. Muchas brechas de cobertura son brechas de datos: registro de bloques de script de PowerShell desactivado, ausencia de registros DNS o falta de registros de auditoría de nube.

### Ejercicios de equipo púrpura

Los **equipos rojos** emulan adversarios y los **equipos azules** se defienden. En ejercicios de **equipo púrpura**, colaboran: el equipo rojo ejecuta una técnica y el azul comprueba si se previno, registró, detectó y respondió. Ajustan los controles en el momento. Esto acelera las mejoras, crea entendimiento compartido y aporta pruebas para las afirmaciones de cobertura.

Los **planes de emulación de adversarios** describen una secuencia realista de técnicas de un grupo específico. Los ejercicios breves y centrados en cinco a diez técnicas son más fáciles de ejecutar y aprovechar que una campaña completa.

### Metodologías de pruebas

| Metodología | Enfoque |
| --- | --- |
| OSSTMM | Pruebas estructuradas de seguridad operativa con métricas definidas |
| OWASP Web Security Testing Guide y Top 10 | Pruebas de aplicaciones web y riesgos comunes |
| Normas de pruebas de penetración, alcance y reglas de participación | Evaluación autorizada con límites claros |
| Emulación basada en ATT&CK | Pruebas centradas en comportamiento para detección y respuesta |

Toda prueba requiere **autorización escrita**, alcance, horario y reglas de participación, sobre todo en producción.

### Informes de cobertura

Use categorías sencillas para cada técnica: **sin cobertura**, **solo registrada**, **detectada** o **prevenida**. Evite mapas térmicos que parecen completos, pero se basan en suposiciones sin probar. Registre los cambios con el tiempo y relacione cada mejora con un ticket o cambio.

### Elección de técnicas para emular

No todas las técnicas merecen la misma prioridad. Elija técnicas que aparezcan en varios informes recientes de su sector, que puedan causar daños graves, como robo de credenciales, movimiento lateral o cifrado, y que las herramientas afirman detectar, pero nunca se han probado. Incluya al menos una técnica que espera no detectar. Demostrar una brecha es tan útil como demostrar una detección porque permite justificar inversiones. Registre el comando o herramienta, la hora, el host y lo que observó el equipo azul, para poder repetir la prueba después de los cambios.

### Comunicación con la dirección

La dirección no necesita identificadores de técnicas. Traduzca los resultados a términos de negocio: «Ahora detectamos en cinco minutos el método usado en la mayoría de los ataques de ransomware de nuestro sector. El trimestre pasado no lo detectábamos». Relacione cada brecha con su riesgo para el negocio y el costo o esfuerzo de corregirla.

## Cómo funciona en la práctica

```text
Semana 1: perfil de amenazas
  - Informes del sector: afiliados de ransomware, fraude por correo empresarial y robo de credenciales
  - Se seleccionaron las 15 técnicas principales, por ejemplo, T1566, T1059.001, T1003.001, T1021.001 (RDP),
    T1047 (WMI), T1486, T1567 (exfiltración a almacenamiento en la nube)
Semanas 2-3: revisión de cobertura
  - T1003.001 volcado de LSASS: existe alerta de EDR (detectado)
  - T1047 ejecución remota mediante WMI: se registra en EDR, pero no hay regla (solo registro)
  - T1567 exfiltración a almacenamiento en la nube: sin inspección del contenido del proxy (sin cobertura)
Semanas 4-5: ejercicio de equipo púrpura (autorizado, hosts de prueba, horario laboral)
  - El equipo rojo ejecuta 8 técnicas; el equipo azul observa SIEM y EDR en tiempo real
  - Resultados: 5 detectadas, 2 solo registradas, 1 no detectada; se redactaron y probaron 3 reglas nuevas el mismo día
Semana 6: informe
  - Una página: técnicas probadas, estado antes y después y prioridades del próximo trimestre
```

Idea de detección para T1047 que se redactó después del ejercicio:

```text
Regla: creación de procesos WMI remotos
Lógica: process_creation where parent = "WmiPrvSE.exe"
       and child in ("powershell.exe","cmd.exe") and logon_type = network
Ajuste: excluir servidores de administración conocidos; revisar semanalmente los falsos positivos
```

### Continuidad del programa

Repita los ejercicios trimestralmente y rote las técnicas. Vuelva a probar las anteriores después de cambios importantes, como una nueva versión de EDR o una migración del SIEM. Incorpore los incidentes reales al perfil de amenazas. Con el tiempo, el programa se convierte en un registro medible de mejoras de detección y no en un proyecto puntual.

### Relación con la respuesta a incidentes

Los marcos también sirven durante incidentes activos. Cuando se activa una alerta por una técnica, la matriz ATT&CK sugiere acciones posibles del adversario, como movimiento lateral por RDP o SMB después de robar credenciales. Así, los responsables buscan esos comportamientos de inmediato, en vez de esperar otra alerta. Los playbooks pueden incluir identificadores de técnicas para encontrar enseguida los pasos adecuados.

Guarde los resultados en un registro compartido junto al mapa de cobertura. Cada fila incluye técnica, fecha de prueba, resultado, prevenido, detectado, solo registrado o no detectado, regla o control y ticket de seguimiento. Con el tiempo, el registro demuestra ante auditores y aseguradoras que la detección se prueba y no se da por sentada.

Comparta un resumen con el equipo rojo para que el próximo ejercicio aproveche los resultados.

:::predict El mapa de cobertura del SOC marca una técnica como «detectada», pero la fuente de registros subyacente dejó de reenviar eventos durante la prueba del mes pasado. ¿Puede el CISO informar que la cobertura está validada?
No. Marque el estado como no verificado o actualmente sin cobertura, restablezca la fuente de datos y vuelva a ejecutar una prueba autorizada con un evento esperado registrado. Capture si el control previno, registró, detectó y respaldó la respuesta. Una capacidad del proveedor o una prueba antigua satisfactoria no establece cobertura actual cuando falta la telemetría necesaria.
:::
```oca-lab
{
  "id": "cysa-31b-coverage-branch-v1",
  "type": "branch",
  "title": "Valide una afirmación de cobertura de detección",
  "start": "telemetry",
  "nodes": {
    "telemetry": {
      "prompt": "Una técnica aparece como detectada, pero los eventos de endpoint necesarios no llegaron al SIEM durante la revisión más reciente. ¿Qué debe hacer el responsable de cobertura?",
      "choices": [
        {
          "label": "Mantener la marca de detectada porque la regla del SIEM está habilitada",
          "verdict": "avoid",
          "outcome": "El mapa exagera la cobertura operativa.",
          "explain": "Una regla habilitada sin eventos de entrada no demuestra detección."
        },
        {
          "label": "Marcar la afirmación como no verificada y restablecer la recopilación de eventos",
          "verdict": "best",
          "outcome": "El mapa refleja la brecha real de evidencia.",
          "explain": "No se puede validar una detección si falta la telemetría necesaria.",
          "next": "exercise"
        }
      ]
    },
    "exercise": {
      "prompt": "Se restablece el reenvío de eventos en un entorno de prueba. ¿Qué evidencia debe registrar el equipo púrpura durante su comprobación autorizada?",
      "choices": [
        {
          "label": "Evento esperado, alerta observada, tiempo de respuesta y responsable de seguimiento",
          "verdict": "best",
          "outcome": "El resultado se puede repetir y vincular con una mejora concreta.",
          "explain": "La evidencia y la responsabilidad respaldan un estado de cobertura defendible y la siguiente acción."
        },
        {
          "label": "Solo que la herramienta de prueba terminó sin errores",
          "verdict": "avoid",
          "outcome": "No hay prueba de que funcionaran la telemetría, la detección o la respuesta.",
          "explain": "Que la herramienta termine no indica lo que recibió o hizo el equipo azul."
        }
      ]
    }
  }
}
```

### Ejemplo trabajado: hacer comprobable una afirmación de cobertura

El SOC de la aseguradora planifica un pequeño ejercicio de equipo púrpura en torno a un comportamiento identificado en su perfil de amenazas. Antes del ejercicio, el ingeniero de detección confirma qué componente de datos necesita la analítica propuesta, si el endpoint y el SIEM están configurados para recopilarlo y qué equipo puede ver el evento resultante. La persona responsable del ejercicio registra los hosts autorizados, la ventana horaria, los criterios de éxito y las condiciones de detención. Así, «tenemos una regla» se convierte en una pregunta que se puede responder con resultados observables.

Durante la comprobación, el equipo rojo ejecuta solo el paso de emulación aprobado en el host de prueba designado. El equipo azul registra el evento de endpoint, la hora de ingestión del SIEM, la hora de alerta y la acción del analista. Si el endpoint bloquea el comportamiento, el resultado es prevención. Si lo permite pero genera una alerta útil, el resultado puede contar como detección. Si existe un evento sin alerta, solo se registró. Si nunca llegan los datos necesarios, la prueba revela una brecha de recopilación. El equipo debe conservar estas distinciones en el mapa de cobertura.

El ingeniero de detección comprueba entonces si la alerta contiene suficiente contexto para respaldar una respuesta. Una notificación que identifica un host pero omite al usuario, la relación entre procesos o la marca de tiempo puede ser difícil de atender. El SOC registra los campos ausentes y asigna un responsable para mejorar la recopilación o la lógica de la regla. Tras el cambio, el equipo repite la misma comprobación autorizada en condiciones comparables. También anota falsos positivos y cualquier impacto en la administración habitual para que el ajuste no suprima señales útiles sin darse cuenta.

El registro del ejercicio vincula la técnica, la fecha de prueba, el alcance, la fuente de datos, el comportamiento esperado, el resultado observado, la acción del analista y el ticket de seguimiento. El informe trimestral resume en términos empresariales claros la cobertura verificada y las brechas sin resolver. Evita afirmar que toda una técnica está cubierta porque tuvo éxito una prueba limitada. La cobertura solo se aplica al comportamiento, la ruta de datos y el entorno probados. Si se migra el SIEM o cambia el registro de endpoints, el responsable programa una nueva validación. Esa disciplina mantiene actualizado el mapa y ofrece a la dirección una visión honesta de la capacidad defensiva.

:::warning Errores habituales
- **Basar el mapa de cobertura en afirmaciones del proveedor**, no en pruebas.
- **Escribir reglas sin recopilar los datos necesarios.**
- **Hacer pruebas en producción sin autorización** ni reglas de participación.
- **Hacer ejercicios enormes sin seguimiento.** Es mejor trabajar con ejercicios breves, frecuentes y documentados.
- **Ignorar falsos positivos**, que reducen la confianza en las detecciones nuevas.
:::

:::exam-lens Enfoque del examen
- Explique la defensa basada en amenazas y cómo la respalda ATT&CK.
- Describa ejercicios de equipo púrpura y emulación de adversarios.
- Reconozca metodologías de prueba como OSSTMM y guías OWASP, y la necesidad de autorización.
- Informe la cobertura de detección con honestidad y úsela para priorizar el trabajo.
:::

## Resumen

- Empiece por los adversarios que probablemente lo atacarán.
- Relacione sus técnicas con controles preventivos, registros y detecciones.
- Valide con ejercicios de equipo púrpura, no con suposiciones.
- Las fuentes de datos deben existir antes de que funcionen las detecciones.
- Informe la cobertura de forma sencilla y registre los cambios.
