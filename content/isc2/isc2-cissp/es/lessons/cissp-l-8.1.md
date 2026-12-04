---
id: cissp-l-8.1
exam: isc2-cissp
lang: es
title: "Integrar la seguridad en el ciclo de vida del desarrollo de software"
summary: "Cómo incorporar la seguridad en cada fase y en cada metodología del SDLC (cascada, espiral, ágil, DevOps y DevSecOps), usando modelos de madurez como CMMI y OWASP SAMM, el SSDF de NIST, y la seguridad en las operaciones, la gestión de cambios y los equipos de producto integrados."
---

## Escenario

Una empresa fintech publica funciones nuevas cada semana mediante un pipeline automatizado. La seguridad es un equipo aparte que ejecuta una prueba de penetración dos veces al año. La última prueba encontró un fallo de autorización que permitía a cualquier cliente con sesión iniciada ver los extractos de otros clientes. El fallo llevaba cinco meses en producción, introducido en un sprint en el que el equipo se apresuró con un rediseño. El CTO y el CISO coinciden en que las pruebas dos veces al año no pueden seguir el ritmo de las publicaciones semanales. Deciden incorporar la seguridad en el propio ciclo de vida del desarrollo, medir su madurez y dar a cada equipo de producto las habilidades y las herramientas para detectar los problemas antes de la publicación.

## Lo que necesita saber
### Por qué integrar la seguridad en el SDLC

Corregir un defecto cuesta mucho menos en los requisitos y en el diseño que en producción. La seguridad añadida al final se convierte en una barrera que frena las publicaciones y encuentra los problemas demasiado tarde. Integrar significa que cada fase tiene actividades de seguridad, a cargo de las personas que hacen el trabajo, con especialistas en seguridad como coaches y revisores.

### Actividades de seguridad por fase

| Fase | Actividades de seguridad |
|---|---|
| Requisitos | Requisitos de seguridad y de privacidad, casos de abuso, necesidades de cumplimiento, clasificación de datos |
| Diseño | Modelado de amenazas, principios de diseño seguro, revisión de la arquitectura de seguridad |
| Implementación | Estándares de codificación segura, revisión entre pares, análisis estático, comprobación de dependencias, gestión de secretos |
| Pruebas | Casos de prueba de seguridad, pruebas dinámicas, fuzzing, pruebas de penetración para cambios de alto riesgo |
| Despliegue | Configuración endurecida, artefactos firmados, proceso de publicación seguro |
| Operaciones y mantenimiento | Monitorización, respuesta a vulnerabilidades, parcheado de componentes, gestión de incidentes |
| Retirada | Retención y borrado de datos, desmantelamiento de servicios y claves |

### Metodologías de desarrollo

- **Cascada (waterfall)**: fases secuenciales, cada una completada antes de la siguiente. La seguridad encaja de forma natural en las puertas entre fases, pero descubrir los fallos tarde es costoso.
- **Espiral**: ciclos iterativos con un **análisis de riesgos** explícito en cada vuelta. El riesgo de seguridad puede revisarse en cada iteración.
- **Ágil** (por ejemplo, Scrum): iteraciones cortas y retroalimentación continua. La seguridad se gestiona mediante historias de seguridad, criterios de aceptación, una definición de "terminado" que incluya la seguridad y campeones de seguridad en cada equipo.
- **DevOps**: desarrollo y operaciones trabajan juntos con automatización y entrega continua.
- **DevSecOps**: DevOps con la seguridad integrada y automatizada en todo el pipeline: pruebas automáticas, comprobaciones de políticas y retroalimentación rápida para los desarrolladores.

También existen el prototipado y el desarrollo rápido de aplicaciones; el principio es el mismo: cuanto más rápido es el ciclo, más debe automatizarse la seguridad e integrarse en la rutina del equipo.

### Modelos de madurez

Los modelos de madurez ayudan a una organización a evaluar en qué punto se encuentra y a planificar la mejora.

- **CMMI (Capability Maturity Model Integration)** describe cinco niveles: Inicial (ad hoc), Gestionado, Definido, Gestionado cuantitativamente y Optimizado.
- **OWASP SAMM (Software Assurance Maturity Model)** es un modelo abierto para la seguridad del software. Organiza las prácticas en funciones de negocio, como gobernanza, diseño, implementación, verificación y operaciones, cada una con niveles de madurez, para que los equipos midan y mejoren paso a paso.
- **BSIMM** describe las prácticas observadas en muchas organizaciones y se usa para compararse con ellas.

### El Secure Software Development Framework de NIST

NIST SP 800-218, el **SSDF**, agrupa las prácticas de desarrollo seguro en cuatro áreas: preparar la organización, proteger el software, producir software bien protegido y responder a las vulnerabilidades. Está basado en resultados, así que puede aplicarse a cualquier metodología, y a menudo se usa para describir lo que se espera de los proveedores de software.

### Operaciones, mantenimiento y gestión de cambios

La seguridad del software continúa después de la publicación. Los cambios en el código de producción pasan por la **gestión de cambios**: se revisan, se prueban y se aprueban, con capacidad de revertirlos. Las vulnerabilidades notificadas después de la publicación, procedentes de pruebas, de clientes o de investigadores, se clasifican y se corrigen mediante un proceso definido de respuesta a vulnerabilidades. El mantenimiento incluye actualizar los componentes de terceros, que pueden necesitar cambios incluso cuando el código de la aplicación no cambia.

### Equipos de producto integrados

Un **equipo de producto integrado (IPT)** reúne en un mismo equipo, con objetivos compartidos, las disciplinas necesarias para un producto: desarrolladores, testers, operaciones, seguridad, responsables de producto y a veces jurídico. La seguridad como miembro del equipo, y no como una barrera externa, detecta los problemas antes y reparte el conocimiento. Muchas organizaciones usan **campeones de seguridad**: desarrolladores con formación adicional en seguridad que actúan como primer punto de contacto en su equipo.

### Requisitos de seguridad y criterios de aceptación

El trabajo de seguridad es más fácil de gestionar cuando se escribe en el mismo lugar que el resto del trabajo. Una historia de usuario para una función de restablecimiento de contraseña puede incluir criterios de aceptación como "el enlace de restablecimiento caduca a los 30 minutos", "el enlace funciona una sola vez" y "la respuesta no revela si el correo existe". Los testers pueden comprobar cada criterio, y el responsable de producto no puede marcar la historia como terminada mientras alguno falle. Los casos de abuso, escritos desde el lado del atacante ("como atacante, pido restablecimientos para muchas cuentas para encontrar correos válidos"), ayudan a los equipos a pensar en los controles antes de que exista el código. Los requisitos vinculados a pruebas también ofrecen a los auditores una trazabilidad limpia desde el riesgo hasta el control y la evidencia.

## Cómo funciona en la práctica

### El plan de integración de la fintech

```text
Requisitos:   cada historia de usuario que toque datos de clientes tiene criterios de aceptación
              de autorización ("el usuario solo puede ver sus propios extractos")
Diseño:       modelo de amenazas para cada función nueva que cambie los flujos de datos; sesión
              de 30 minutos con el campeón de seguridad
Código:       estándar de codificación segura; revisión entre pares obligatoria; SAST y escaneo
              de dependencias en cada solicitud de incorporación de cambios; el escaneo de secretos
              bloquea las confirmaciones que contengan claves
Pruebas:      pruebas automáticas de autorización (el usuario A no puede leer los datos del usuario B);
              DAST en staging cada noche
Publicación:  artefactos de compilación firmados; el pipeline bloquea los hallazgos críticos sin aprobación
Operación:    monitorización en tiempo de ejecución; acuerdo de nivel de servicio para la respuesta a
              vulnerabilidades; programa de recompensas por errores (bug bounty)
Medición:     autoevaluación con SAMM cada año; objetivo: subir un nivel en verificación
```

### Dónde se habría detectado el fallo original

El fallo de autorización no superaría los criterios de aceptación de autorización, las pruebas automáticas entre usuarios y, probablemente, el modelo de amenazas del rediseño. Tres comprobaciones independientes, todas antes de la publicación.

## Errores comunes

- **Probar la seguridad solo al final.** Los hallazgos tardíos son caros y retrasan las publicaciones.
- **Adoptar lo ágil sin adaptar la seguridad.** La seguridad debe encajar en los sprints mediante historias, criterios y automatización.
- **Tratar DevSecOps como una compra de herramientas.** Es una forma de trabajar, apoyada por herramientas.
- **Medir la madurez una vez y archivar el resultado.** Use los modelos para planificar y siga la mejora.
- **Olvidar el trabajo posterior a la publicación.** La respuesta a vulnerabilidades y la actualización de componentes forman parte del SDLC.
- **Seguridad solo como barrera externa.** Los equipos integrados y los campeones detectan los problemas antes.

## Enfoque del examen

- Sitúa las actividades de seguridad en cada fase del SDLC.
- Compare cascada, espiral, ágil, DevOps y DevSecOps desde la perspectiva de la seguridad.
- Describa los niveles de CMMI, OWASP SAMM y la finalidad de los modelos de madurez.
- Describa las áreas de práctica del SSDF de NIST.
- Explique el papel de la gestión de cambios y de los equipos de producto integrados en el desarrollo seguro.

## Resumen

- La seguridad es lo más barato y lo más eficaz cuando se incorpora en cada fase del SDLC.
- La cascada usa puertas entre fases; la espiral analiza el riesgo en cada vuelta; lo ágil y DevSecOps automatizan e integran.
- CMMI, SAMM y BSIMM ayudan a medir y mejorar la madurez.
- El SSDF de NIST agrupa las prácticas en preparar, proteger, producir y responder.
- La gestión de cambios y la respuesta a vulnerabilidades prolongan la seguridad después de la publicación.
- Los equipos de producto integrados y los campeones de seguridad hacen que la seguridad forme parte del trabajo diario.
