---
id: cissp-l-6.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.2
lang: es
title: Realizar pruebas de controles de seguridad
summary: 'Las principales técnicas de prueba de controles: evaluación de vulnerabilidades, pruebas de penetración, revisión de registros, transacciones
  sintéticas, revisión de código, casos de uso indebido, análisis de cobertura, pruebas de interfaces, simulación de brechas y ataques y comprobaciones
  de cumplimiento.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-25
  expect:
  - information security testing
- url: https://csrc.nist.gov/glossary/term/penetration_testing
  title: Penetration testing (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - penetration
- url: https://owasp.org/www-project-web-security-testing-guide/
  title: Web Security Testing Guide (OWASP)
  checked: 2026-11-25
  expect:
  - testing guide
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
Un proveedor sanitario lanza un portal para pacientes el próximo mes. El jefe de proyecto pide al equipo de seguridad "una prueba de penetración" antes de la puesta en producción. El responsable de seguridad le explica que una sola prueba no puede responder a todas las preguntas. Una prueba de penetración muestra lo que un atacante podría hacer en unos pocos días, pero no demostrará que los registros se revisan, que el portal sigue activo por la noche, que el código está libre de fallos de inyección ni que la configuración coincide con la norma de endurecimiento. Ella propone un conjunto de técnicas, cada una elegida por lo que puede demostrar, y un plan para ejecutarlas en las cuatro semanas que quedan.
:::

## Lo que necesita saber
### Evaluación de vulnerabilidades

Una **evaluación de vulnerabilidades** identifica debilidades conocidas, normalmente con escáneres automáticos que comparan los sistemas con bases de datos de vulnerabilidades y con comprobaciones de configuración. Los escaneos pueden ser **no autenticados** (la visión desde fuera) o **autenticados** (con credenciales, lo que permite encontrar parches que faltan y configuraciones débiles con más fiabilidad). Los escáneres generan falsos positivos, así que los resultados necesitan validación y priorización. La evaluación encuentra y ordena las debilidades; no las explota.

### Pruebas de penetración

Una **prueba de penetración** simula a un atacante que intenta explotar debilidades para alcanzar objetivos definidos. NIST SP 800-115 describe las fases: **planificación** (alcance, reglas de compromiso), **descubrimiento** (recopilación de información y análisis de vulnerabilidades), **ataque** (explotación, escalada de privilegios, movimiento lateral) e **informe**. Niveles de conocimiento:

| Tipo de prueba | Conocimiento del evaluador | Simula |
|---|---|---|
| Caja negra (sin conocimiento) | Nada más que el nombre del objetivo | Un atacante externo |
| Caja gris (conocimiento parcial) | Parte de la documentación o una cuenta de usuario | Un atacante con un punto de apoyo o un empleado con acceso limitado |
| Caja blanca (conocimiento completo) | Arquitectura, código, credenciales | Una revisión exhaustiva en un tiempo limitado |

El conocimiento del personal de seguridad también varía: en una prueba **ciega**, los evaluadores saben poco; en una prueba **doblemente ciega**, los defensores tampoco saben que hay una prueba en marcha, lo que pone a prueba la detección y la respuesta. Los ejercicios de **equipo rojo** van más allá: persiguen objetivos durante semanas y con sigilo, mientras que un **equipo azul** defiende y el enfoque de **equipo púrpura** comparte los resultados en tiempo real para mejorar la detección.

### Revisiones de registros

Revisar los registros permite comprobar si los controles de monitorización funcionan: si se registran los eventos adecuados, si se recopilan de forma centralizada, si se disparan alertas y si alguien actúa en consecuencia. Una revisión de registros tras una prueba de penetración es especialmente útil: ¿se dio cuenta alguien?

### Transacciones sintéticas y monitorización de usuarios reales

Las **transacciones sintéticas** son acciones programadas que se ejecutan con una frecuencia fija contra un sistema, como iniciar sesión y reservar una cita cada cinco minutos, para comprobar la disponibilidad, el rendimiento y el correcto funcionamiento. La **monitorización de usuarios reales** observa las sesiones reales de los usuarios. Las pruebas sintéticas detectan problemas de noche y antes que los usuarios; la monitorización de usuarios reales muestra lo que los usuarios experimentan de verdad.

### Revisión y pruebas de código

- **Revisión manual de código**: personas leen el código, a menudo centrándose en las partes sensibles para la seguridad.
- **Pruebas de seguridad de aplicaciones estáticas (SAST)**: herramientas analizan el código fuente o binario sin ejecutarlo.
- **Pruebas de seguridad de aplicaciones dinámicas (DAST)**: herramientas prueban la aplicación en ejecución desde fuera.
- **Fuzzing**: envío de entradas malformadas o aleatorias para encontrar fallos y comportamientos inesperados.

La Web Security Testing Guide de OWASP ofrece un método estructurado para probar aplicaciones web.

### Pruebas de casos de uso indebido

Un **caso de uso** describe cómo un usuario legítimo logra un objetivo. Un **caso de uso indebido** describe cómo un atacante abusaría de la misma función, por ejemplo, cambiar el ID de un paciente en una URL para ver el historial de otro paciente. Las pruebas derivadas de los casos de uso indebido comprueban que la aplicación resiste esos abusos.

### Análisis de cobertura de las pruebas

El **análisis de cobertura** mide qué parte del sistema ejercitan las pruebas: rutas de código, funciones, requisitos o interfaces. Un informe que dice "no se encontraron problemas" significa poco si las pruebas cubrieron solo el 30 por ciento del código.

### Pruebas de interfaces

Los sistemas se encuentran en sus interfaces: interfaces de usuario, API, interfaces de red, conexiones a bases de datos e interfaces físicas. Las **pruebas de interfaces** comprueban que cada una aplica la autenticación, la autorización y la validación de entradas, y que gestiona los errores de forma segura. Las API suelen tener controles más débiles que la interfaz de usuario que tienen delante.

### Simulación de brechas y ataques

Las herramientas de **simulación de brechas y ataques (BAS)** ejecutan de forma continua técnicas de ataque automatizadas y seguras contra el entorno, para comprobar si los controles las detectan y las bloquean. Complementan las pruebas de penetración periódicas con comprobaciones frecuentes y repetibles.

### Comprobaciones de cumplimiento

Las **comprobaciones de cumplimiento** comparan configuraciones y procesos con una línea base exigida, como un estándar de endurecimiento, una normativa o una norma interna. Responden a la pregunta "¿cumplimos la norma?", que no es lo mismo que "¿estamos seguros?", aunque ambas cosas importan.

## Cómo funciona en la práctica

### El plan de pruebas del portal

```text
Semana 1  Análisis de vulnerabilidades autenticado de los servidores del portal; comprobación
          de cumplimiento frente a la línea base de endurecimiento; SAST sobre el código del portal
Semana 2  DAST del portal de staging; pruebas de interfaces de la API (autorización en cada
          endpoint); pruebas de casos de uso indebido: cambiar el ID del paciente, repetir una
          reserva, saltarse el paso de MFA
Semana 3  Prueba de penetración de caja gris por una empresa externa con una cuenta de paciente
          de prueba; el SOC no conoce la hora exacta (prueba la detección)
Semana 4  Revisión de registros: ¿qué acciones de la prueba generaron alertas? Corregir las
          lagunas; volver a probar los hallazgos; monitores de transacciones sintéticas
          desplegados para el inicio de sesión y la reserva
```

### Asociar la técnica a la pregunta

| Pregunta | Técnica |
|---|---|
| ¿Qué fallos conocidos existen? | Evaluación de vulnerabilidades |
| ¿Qué podría lograr un atacante? | Prueba de penetración |
| ¿Nos daríamos cuenta? | Revisión de registros, prueba doblemente ciega, BAS |
| ¿El servicio funciona ahora mismo? | Transacciones sintéticas |
| ¿El código es seguro? | Revisión de código, SAST, DAST, fuzzing |
| ¿Puede un usuario abusar de una función? | Pruebas de casos de uso indebido |
| ¿Hemos probado lo suficiente? | Análisis de cobertura |
| ¿Cumplimos la norma? | Comprobaciones de cumplimiento |

### Interpretar resultados de prueba distintos

El equipo del portal recibe tres resultados de la misma versión candidata. Un análisis autenticado detecta un componente obsoleto en el nivel web. Una transacción sintética de inicio de sesión se completa cada cinco minutos y la revisión del código detecta que un controlador de API no tiene pruebas que cubran su decisión de autorización. Estos resultados responden a preguntas distintas. El análisis identifica una debilidad conocida que debe validarse y priorizarse. La transacción sintética demuestra que la ruta supervisada está disponible en ese momento, pero no establece que todas las operaciones de API estén protegidas. La falta de cobertura significa que el equipo no puede usar el resultado limpio de la revisión como evidencia para ese controlador. La persona responsable registra el hallazgo del componente para validarlo, añade una prueba autorizada para la decisión de API y mantiene la supervisión del inicio de sesión. Ningún resultado sustituye a los demás. Así, la decisión sobre la versión puede apoyarse en evidencia diferenciada de exposición, estado del servicio y cobertura de pruebas, en lugar de una afirmación general de que se probó el portal.

:::predict El inicio de sesión programado del portal se completa, pero el informe de cobertura del código muestra que no se ejercitó la rama de autorización de la API de registros de pacientes. ¿Puede el equipo concluir que la API está protegida?
No. La transacción sintética demuestra que la ruta de inicio de sesión supervisada funcionó en ese momento, no que todas las rutas de autorización de la API rechacen solicitudes no autorizadas. Añada una prueba de interfaz o de caso de uso indebido dentro del alcance para esa rama, revise el resultado y conserve el monitor de transacciones como evidencia de disponibilidad.
:::

:::warning Errores comunes
- **Tratar un escaneo como una prueba de penetración.** Los escaneos encuentran problemas conocidos; las pruebas de penetración muestran el impacto.
- **Probar solo la interfaz de usuario.** Las API que hay detrás suelen carecer de comprobaciones.
- **Ignorar la detección.** Una prueba que nadie notó es en sí misma un hallazgo.
- **Informar de "sin hallazgos" sin datos de cobertura.** Una cobertura baja oculta problemas.
- **Ejecutar pruebas intrusivas en producción sin aprobación.** Siga las reglas de compromiso.
- **Equiparar cumplimiento con seguridad.** Superar una lista de comprobación no significa resistir a los atacantes.
:::

:::exam-lens Enfoque del examen
- Distingue la evaluación de vulnerabilidades de la prueba de penetración.
- Conoce las fases de una prueba de penetración y los enfoques de caja negra, gris y blanca.
- Elija transacciones sintéticas, revisión de registros, revisión de código, casos de uso indebido o pruebas de interfaces para una necesidad concreta.
- Explique el análisis de cobertura, la simulación de brechas y ataques y las comprobaciones de cumplimiento.
:::

## Resumen

- Las evaluaciones de vulnerabilidades encuentran y ordenan las debilidades conocidas; las pruebas de penetración las explotan para mostrar el impacto.
- Las pruebas de caja negra, gris y blanca se diferencian por el conocimiento del evaluador; las pruebas doblemente ciegas también comprueban la detección.
- Las revisiones de registros y BAS comprueban si la monitorización funciona.
- Las transacciones sintéticas prueban la disponibilidad y el funcionamiento según un calendario.
- SAST, DAST, fuzzing, los casos de uso indebido y las pruebas de interfaces cubren la seguridad de las aplicaciones.
- El análisis de cobertura muestra cuánto se probó; las comprobaciones de cumplimiento muestran la conformidad con la norma.
