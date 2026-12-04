---
id: cissp-l-6.2
exam: isc2-cissp
lang: es
title: "Realizar pruebas de controles de seguridad"
summary: "Las principales técnicas de prueba de controles: evaluación de vulnerabilidades, pruebas de penetración, revisión de registros, transacciones sintéticas, revisión de código, casos de uso indebido, análisis de cobertura, pruebas de interfaces, simulación de brechas y ataques y comprobaciones de cumplimiento."
---

## Escenario

Un proveedor sanitario lanza un portal para pacientes el próximo mes. El jefe de proyecto pide al equipo de seguridad "una prueba de penetración" antes de la puesta en producción. El responsable de seguridad le explica que una sola prueba no puede responder a todas las preguntas. Una prueba de penetración muestra lo que un atacante podría hacer en unos pocos días, pero no demostrará que los registros se revisan, que el portal sigue activo por la noche, que el código está libre de fallos de inyección ni que la configuración coincide con la norma de endurecimiento. Ella propone un conjunto de técnicas, cada una elegida por lo que puede demostrar, y un plan para ejecutarlas en las cuatro semanas que quedan.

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

## Errores comunes

- **Tratar un escaneo como una prueba de penetración.** Los escaneos encuentran problemas conocidos; las pruebas de penetración muestran el impacto.
- **Probar solo la interfaz de usuario.** Las API que hay detrás suelen carecer de comprobaciones.
- **Ignorar la detección.** Una prueba que nadie notó es en sí misma un hallazgo.
- **Informar de "sin hallazgos" sin datos de cobertura.** Una cobertura baja oculta problemas.
- **Ejecutar pruebas intrusivas en producción sin aprobación.** Siga las reglas de compromiso.
- **Equiparar cumplimiento con seguridad.** Superar una lista de comprobación no significa resistir a los atacantes.

## Enfoque del examen

- Distingue la evaluación de vulnerabilidades de la prueba de penetración.
- Conoce las fases de una prueba de penetración y los enfoques de caja negra, gris y blanca.
- Elija transacciones sintéticas, revisión de registros, revisión de código, casos de uso indebido o pruebas de interfaces para una necesidad concreta.
- Explique el análisis de cobertura, la simulación de brechas y ataques y las comprobaciones de cumplimiento.

## Resumen

- Las evaluaciones de vulnerabilidades encuentran y ordenan las debilidades conocidas; las pruebas de penetración las explotan para mostrar el impacto.
- Las pruebas de caja negra, gris y blanca se diferencian por el conocimiento del evaluador; las pruebas doblemente ciegas también comprueban la detección.
- Las revisiones de registros y BAS comprueban si la monitorización funciona.
- Las transacciones sintéticas prueban la disponibilidad y el funcionamiento según un calendario.
- SAST, DAST, fuzzing, los casos de uso indebido y las pruebas de interfaces cubren la seguridad de las aplicaciones.
- El análisis de cobertura muestra cuánto se probó; las comprobaciones de cumplimiento muestran la conformidad con la norma.
