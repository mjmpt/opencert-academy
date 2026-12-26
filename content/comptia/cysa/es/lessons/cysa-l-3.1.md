---
id: cysa-l-3.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.1
lang: es
title: 'Marcos de metodología de ataque: Kill Chain, Diamond Model y MITRE ATT&CK'
summary: Cómo describen ataques Cyber Kill Chain, Diamond Model of Intrusion Analysis y MITRE ATT&CK, en qué se diferencian y cómo los analistas
  los usan para estructurar investigaciones, detecciones e informes.
origin: ai-draft
sources:
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-24
  expect:
  - tactics
- url: https://attack.mitre.org/techniques/T1566/
  title: Phishing, technique T1566 (MITRE ATT&CK)
  checked: 2026-11-24
  expect:
  - phishing
- url: https://attack.mitre.org/techniques/T1059/001/
  title: 'Command and Scripting Interpreter: PowerShell, technique T1059.001 (MITRE ATT&CK)'
  checked: 2026-11-24
  expect:
  - powershell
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
El SOC de una aseguradora regional cierra un incidente: un correo de phishing llevó a una macro maliciosa que ejecutó un comando PowerShell codificado, descargó un loader y comenzó a escanear servidores de archivos internos antes de que EDR aislara el portátil. El CISO pide al equipo dos cosas: explicar claramente a la junta cómo funcionó el ataque e identificar dónde las defensas podrían haberlo detenido antes. Un marco común transforma un conjunto de alertas en una historia sobre la que pueden actuar directivos e ingenieros.
:::

## Lo que necesita saber

### Por qué importan los marcos

Los marcos de ataque aportan un lenguaje común. Ayudan a:

- **Estructurar una investigación:** ¿qué ocurrió antes y después de la alerta que analiza?
- **Encontrar brechas:** ¿qué etapas carecían de detección o prevención?
- **Comunicar:** explicar un incidente de forma coherente a directivos, otros equipos y socios.
- **Planificar detecciones y pruebas:** relacionar reglas, búsquedas y ejercicios con comportamientos conocidos de adversarios.

### Cyber Kill Chain

**Cyber Kill Chain** de Lockheed Martin describe una intrusión en siete etapas:

1. **Reconocimiento:** investigar el objetivo, como empleados, formatos de correo y servicios expuestos.
2. **Preparación de armas:** crear la carga, por ejemplo, un documento malicioso con macro.
3. **Entrega:** enviarla mediante correo, web o USB.
4. **Explotación:** la carga se ejecuta mediante una falla o una acción del usuario.
5. **Instalación:** el malware establece persistencia.
6. **Comando y control (C2):** el atacante establece un canal para controlar el sistema.
7. **Acciones sobre los objetivos:** robo de datos, cifrado o sabotaje.

La idea clave es que **romper cualquier eslabón detiene la cadena** y que defenderse en las primeras etapas cuesta menos. Sus límites: es lineal, se centra en intrusiones perimetrales con malware y detalla menos la actividad interna después de que se establece el primer acceso.

### Diamond Model of Intrusion Analysis

**Diamond Model** describe cada evento de intrusión mediante cuatro características conectadas como un diamante:

- **Adversario:** quién está detrás.
- **Capacidad:** herramientas y técnicas usadas, como malware y exploits.
- **Infraestructura:** recursos que usa el adversario para entregar y controlar, como dominios, IP y cuentas de correo.
- **Víctima:** organización, persona o sistema objetivo.

Otras características incluyen hora, fase, resultado, dirección, método y recursos. Los analistas **pivotan** de un vértice a otro: de un dominio malicioso, la infraestructura, a otras víctimas que se comunicaron con él, o a otro malware, la capacidad, que use el mismo servidor. Diamond Model es útil para inteligencia de amenazas y para relacionar eventos con actividad conectada.

### MITRE ATT&CK

**MITRE ATT&CK** es una base de conocimiento pública sobre comportamientos adversarios observados en el mundo real. Se organiza así:

- **Tácticas:** objetivos del adversario, como Initial Access, Execution, Persistence, Privilege Escalation, Defense Evasion, Credential Access, Discovery, Lateral Movement, Collection, Command and Control, Exfiltration e Impact.
- **Técnicas y subtécnicas:** cómo se alcanzan los objetivos. Cada una tiene un identificador, como **T1566 Phishing** y **T1059.001 PowerShell**.
- **Procedimientos:** ejemplos específicos del uso de una técnica por parte de grupos y software.
- Datos sobre **grupos**, **software**, **mitigaciones** y **detecciones**.

Hay matrices para Enterprise, que abarca Windows, macOS, Linux, nube, red y contenedores, además de Mobile e ICS. ATT&CK ofrece más detalles que Kill Chain y cubre bien la actividad posterior a la vulneración.

### Comparación

| Marco | Estructura | Ventaja | Uso habitual |
| --- | --- | --- | --- |
| Cyber Kill Chain | Siete etapas lineales | Sencillo, muestra oportunidades tempranas de interrupción | Explicación a directivos y planificación de defensa |
| Diamond Model | Cuatro vértices por evento | Permite pivotar y relacionar eventos | Inteligencia, atribución y seguimiento de campañas |
| MITRE ATT&CK | Tácticas, técnicas y procedimientos | Identificadores compartidos y detallados, mapeo de detecciones | Ingeniería de detección, búsqueda, equipos rojos y púrpuras, análisis de brechas |

### Metodologías de pruebas

Las organizaciones también usan metodologías abiertas de evaluación. **OSSTMM** (Open Source Security Testing Methodology Manual) cubre pruebas de seguridad operativa y las guías de pruebas de **OWASP** se centran en aplicaciones web. Los equipos rojos y púrpuras suelen planificar ejercicios con técnicas ATT&CK para relacionar los resultados directamente con las detecciones.

### Relación entre marcos e inteligencia de amenazas

Los informes cada vez más indican identificadores de técnicas ATT&CK para cada campaña. Los analistas comparan esas listas con el mapa de cobertura propio y buscan técnicas que aún no pueden detectar.

## Cómo funciona en la práctica

Relacione el incidente de la aseguradora con ambos marcos:

```text
Kill Chain stage        ATT&CK tactic / technique                     Evidence
Delivery                Initial Access / T1566.001 Spearphishing Attachment   Email gateway log
Exploitation            Execution / T1204.002 Malicious File                  User opened .docm
Installation            Execution / T1059.001 PowerShell (encoded command)    EDR process tree
C2                      Command and Control / T1071.001 Web Protocols         Proxy log to new domain
Actions (start)         Discovery / T1135 Network Share Discovery             SMB scanning in EDR
```

Con esta relación, el equipo identifica brechas:

- **Entrega:** el gateway permitió documentos con macros desde Internet. Acción: bloquearlos o ejecutarlos en sandbox.
- **Ejecución:** PowerShell ejecutó comandos codificados desde Office. Acción: regla de reducción de superficie de ataque que bloquee procesos secundarios de Office y registro de PowerShell.
- **C2:** el dominio tenía dos días. Acción: bloquear dominios recién registrados en el proxy.
- **Detección:** se detectó tarde la búsqueda de recursos compartidos. Acción: alertar antes ante enumeración SMB inusual.

Una vista de Diamond del mismo evento relaciona el dominio C2, la infraestructura, con informes de dos clientes más en una fuente ISAC. Esto sugiere una campaña contra el sector de seguros.

### Uso de ATT&CK para cobertura

Los equipos suelen crear un **mapa de cobertura**: enumeran las técnicas más relevantes para su perfil de amenazas e indican cuáles tienen prevención, detección o ninguna cobertura. El resultado orienta el trabajo de detección del siguiente trimestre y el alcance de ejercicios de equipo púrpura. Sea realista: cubrir todas las técnicas es imposible. Céntrese en las que usan probablemente los adversarios.

Incluya el mapeo en el informe del incidente para que los analistas futuros puedan buscar casos por identificador ATT&CK y comprobar qué controles fallaron o funcionaron.

Revise los mapeos cada año.

### Ejemplo trabajado: informar evidencia sin exagerar una campaña

Un analista revisa el informe de un empleado sobre un archivo adjunto sospechoso. La pasarela de correo guardó el mensaje y la hora de entrega. La telemetría de endpoint muestra que el destinatario abrió un documento y que un proceso de oficina inició un intérprete de scripts. Los registros del proxy muestran una conexión a un dominio que la organización no conocía. El endpoint se aisló antes de que los analistas confirmaran acceso a archivos más allá de la estación local.

La Kill Chain ofrece al comandante del incidente una secuencia concisa: entrega, ejecución, intento de comunicación y contención. También orienta preguntas sobre interrupciones anteriores. ¿Podría la pasarela haber retenido el archivo adjunto? ¿El control del endpoint bloqueó el proceso secundario? ¿La política del proxy impidió o alertó sobre el destino nuevo? El equipo no debe afirmar etapas posteriores, como recopilación o exfiltración, cuando la evidencia disponible termina en el intento de conexión.

ATT&CK proporciona etiquetas de comportamiento para el informe. El mensaje se puede describir mediante la técnica de phishing pertinente y, si la evidencia del proceso lo respalda, el comportamiento observado del intérprete de scripts se puede asignar a la técnica de ejecución aplicable. El equipo registra los ID de técnicas junto al evento de origen y su marca de tiempo. No asigna una técnica solo porque sea común en informes de amenazas. La asignación debe ayudar a otro analista a encontrar la misma evidencia y evaluar la detección.

El Modelo Diamante ayuda a organizar las posibles relaciones del evento. La víctima es la estación de trabajo del empleado. El script observado aporta evidencia sobre la capacidad, mientras que el dominio de destino es un posible indicador de infraestructura. El adversario sigue siendo desconocido. Los analistas pueden buscar antecedentes del dominio en telemetría interna autorizada y canales de intercambio confiables. Si otro evento contiene el mismo indicador, podría respaldar una relación, pero la infraestructura compartida también se puede reutilizar o atribuir erróneamente. Conserve la fuente y el nivel de confianza de cada pivote.

El informe final usa una cronología, un mapeo de marcos y una declaración clara de confianza. Enumera las acciones confirmadas, los controles que funcionaron, las preguntas sin resolver y las tareas de seguimiento. El SOC asigna una tarea para revisar el manejo de correo, otra para validar la política de endpoints y una tercera para comprobar si el proxy generó la alerta esperada. El informe sirve a la dirección porque describe puntos de interrupción y a los ingenieros porque cada comportamiento mapeado señala evidencia que pueden inspeccionar. Los marcos organizan el trabajo; no sustituyen la evidencia.

:::predict El SOC tiene una alerta de correo, un registro de proceso del endpoint y tráfico del proxy hacia un dominio nuevo, pero no existe un vínculo confirmado entre el dominio y otro incidente. ¿Qué marco debe orientar el informe inmediato del incidente?
Use ATT&CK para etiquetar los comportamientos observados y la Kill Chain para explicar su secuencia y posibles puntos de interrupción. Mantenga como hipótesis el pivote de infraestructura del Modelo Diamante hasta que la evidencia vincule el dominio con otros eventos. Indique por separado lo observado y lo inferido para que un marco útil no convierta una correlación en atribución.
:::

:::warning Errores habituales
- **Tratar Kill Chain como un marco completo.** Da poca atención a amenazas internas y actividad posterior a la intrusión.
- **Asignar alertas a ATT&CK sin pruebas**, lo que crea una falsa sensación de cobertura.
- **Buscar cobertura ATT&CK del 100 %.** Priorice según la pertinencia de la amenaza.
- **Usar marcos solo en informes.** Su valor también está en planificar detecciones y pruebas.
- **Ignorar los pivotes de Diamond Model**, lo que hace pasar por alto actividades relacionadas.
:::

:::exam-lens Enfoque del examen
- Describa las etapas de Cyber Kill Chain y dónde pueden interrumpirla las defensas.
- Explique los vértices de Diamond Model y cómo pivotan los analistas entre ellos.
- Use tácticas e identificadores de técnicas MITRE ATT&CK para describir comportamientos.
- Elija el marco adecuado para una tarea y reconozca que existen guías de pruebas OSSTMM y OWASP.
:::

## Resumen

- Kill Chain muestra siete etapas y oportunidades tempranas para detener ataques.
- Diamond Model relaciona adversario, capacidad, infraestructura y víctima.
- ATT&CK ofrece tácticas y técnicas detalladas con identificadores compartidos.
- Relacione incidentes con marcos para encontrar brechas de control.
- Use mapas de cobertura para planificar detecciones y ejercicios.
