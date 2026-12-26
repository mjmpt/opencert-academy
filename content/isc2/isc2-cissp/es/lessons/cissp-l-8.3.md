---
id: cissp-l-8.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.3
lang: es
title: Evaluar la eficacia de la seguridad del software
summary: 'Cómo juzgar si funciona la seguridad del software: verificación frente a estándares como OWASP ASVS, auditoría y registro de cambios,
  análisis de riesgos y tratamiento, y métricas que muestran la mejora a lo largo del tiempo.'
origin: ai-draft
sources:
- url: https://owasp.org/www-project-application-security-verification-standard/
  title: Application Security Verification Standard (OWASP ASVS)
  checked: 2026-11-25
  expect:
  - verification standard
- url: https://csrc.nist.gov/pubs/sp/800/218/final
  title: SP 800-218, Secure Software Development Framework (SSDF) (NIST)
  checked: 2026-11-25
  expect:
  - secure software development framework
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
Una agencia pública externaliza el desarrollo de un portal de prestaciones ciudadanas. El proveedor afirma que la aplicación es "segura desde el diseño" y que supera sus propios escaneos. Se pide al CISO de la agencia que dé su aprobación antes del lanzamiento. Ella no quiere confiar en garantías. Necesita pruebas: qué requisitos de seguridad cumple el portal, cómo se controlan y registran los cambios en el código, qué riesgos siguen abiertos y quién los ha aceptado. Además, quiere medidas que muestren, tras el lanzamiento, si la seguridad del software mejora o empeora. Esta lección explica cómo evaluar la eficacia de la seguridad del software.
:::

## Lo que necesita saber
### Eficacia, no actividad

Ejecutar escáneres y celebrar revisiones son actividades. La eficacia significa que el software resiste realmente los ataques y que las debilidades se encuentran y se corrigen a tiempo. Una evaluación busca pruebas de que se cumplen los requisitos de seguridad, de que los procesos detectan los problemas y de que las personas adecuadas entienden y aceptan el riesgo residual.

### Verificación frente a un estándar

Un **estándar de verificación** convierte "seguro" en una lista de requisitos comprobables. El **OWASP Application Security Verification Standard (ASVS)** ofrece requisitos para aplicaciones y servicios web, agrupados por áreas como autenticación, gestión de sesiones, control de acceso, validación de entradas, criptografía, gestión de errores y registro, y protección de datos. Define **niveles** de rigor crecientes: el más bajo para una garantía básica, un nivel intermedio para la mayoría de las aplicaciones que manejan datos sensibles, y el más alto para las aplicaciones críticas. Una organización elige el nivel según el riesgo y usa los requisitos como criterios de aceptación y como plan de pruebas.

### Fuentes de evidencia

| Evidencia | Qué muestra |
|---|---|
| Trazabilidad de los requisitos de seguridad | Cada requisito está vinculado al diseño, al código y a las pruebas |
| Resultados de pruebas (SAST, DAST, SCA, prueba de penetración) | Debilidades conocidas encontradas y su estado |
| Registros de revisión de código | Cambios revisados por personas cualificadas |
| Modelos de amenazas | Riesgos considerados en el diseño y cómo se trataron |
| Datos de gestión de vulnerabilidades | Tiempo de corrección, hallazgos abiertos por gravedad |
| Declaraciones de los proveedores frente a las prácticas del SSDF | Madurez de los procesos del proveedor |

El SSDF de NIST se usa a menudo para preguntar a los proveedores cómo desarrollan software: cómo protegen el código, cómo revisan los cambios, cómo prueban y cómo responden a las vulnerabilidades.

### Auditoría y registro de cambios

La eficacia del software depende de un cambio controlado. Los evaluadores comprueban:

- que cada cambio en el código y en la configuración queda registrado en el control de versiones con el autor, la hora y el motivo;
- que los cambios se revisan y se aprueban antes de publicarse, con separación entre quien escribe y quien aprueba;
- que los despliegues quedan registrados y vinculados a los cambios aprobados y a compilaciones concretas;
- que no se puede cambiar producción fuera del pipeline, o que esos cambios se detectan e investigan.

Las propias aplicaciones deben registrar los sucesos relevantes para la seguridad, como los inicios de sesión, los fallos de autorización, los cambios en datos sensibles y las acciones de administración, de modo que apoyen la investigación sin registrar secretos ni datos personales en exceso.

### Análisis de riesgos y tratamiento

Los resultados de la evaluación alimentan el **análisis de riesgos**: para cada debilidad, ¿qué probabilidad hay de que se explote y cuál sería el impacto? Las opciones son **mitigar** (corregir el código, añadir un control), **transferir** (contrato o seguro, cuando proceda), **evitar** (eliminar la función) o **aceptar** (con aprobación documentada de un responsable autorizado). Los riesgos que siguen abiertos en la publicación se enumeran con responsables y fechas de revisión.

### Métricas a lo largo del tiempo

Las métricas útiles de seguridad del software incluyen:

- la densidad de vulnerabilidades (hallazgos por tamaño del código o por versión);
- el tiempo de corrección por gravedad;
- el porcentaje de publicaciones que superan los controles de seguridad sin excepciones;
- la recurrencia: el mismo tipo de debilidad que vuelve a aparecer;
- la cobertura de las pruebas de seguridad en las aplicaciones y en el código.

Importan más las tendencias que los valores aislados.

### Quién realiza la evaluación

La independencia importa al juzgar la eficacia. Los desarrolladores que prueban su propio código tienden a probar lo que esperaban construir, no lo que intentaría un atacante. Funciona bien un enfoque por capas: los desarrolladores ejecutan pruebas unitarias y SAST en el pipeline, un equipo interno de seguridad de aplicaciones realiza revisiones de diseño y pruebas dirigidas, y un tester o auditor independiente hace la evaluación final de las publicaciones de alto riesgo. Cada capa informa en un formato que la siguiente puede usar, para que los hallazgos no se pierdan entre equipos.

### De los hallazgos a las decisiones

Una evaluación termina con una decisión, no solo con un informe. Cada hallazgo recibe una gravedad, un responsable y una fecha objetivo. Los hallazgos que no pueden corregirse antes de la publicación pasan por una aceptación formal del riesgo por parte de alguien con autoridad para aceptarlo, con un control compensatorio y una fecha de revisión registrados. Un hallazgo aceptado sin responsable ni fecha no se gestiona; simplemente se olvida. Seguir la antigüedad de los hallazgos abiertos y el número de riesgos aceptados por sistema permite a la dirección saber si el proceso funciona o si el riesgo se acumula en silencio.

## Cómo funciona en la práctica

### La aprobación del portal de prestaciones

```text
Estándar:  nivel intermedio de ASVS elegido (el portal maneja datos personales y financieros)
Evidencias solicitadas al proveedor:
  * trazabilidad de requisito a prueba para todos los elementos de ASVS en el alcance
  * informes de SAST, SCA y DAST con hallazgos abiertos y fechas de corrección
  * informe de prueba de penetración independiente (tester designado por la agencia)
  * registros del control de versiones y del pipeline que muestren la revisión antes de cada fusión
  * autodeclaración frente al SSDF con documentos de respaldo
Resultados:
  * 92 % de los requisitos de ASVS verificados; 6 parcialmente cumplidos, 2 no cumplidos
  * no cumplidos: notificación de bloqueo de cuenta; registro de auditoría de exportaciones de datos
    por parte de administradores
  * prueba de penetración: un hallazgo alto (IDOR en la descarga de documentos), corregido y vuelto a probar
Decisión de riesgo:
  * 2 elementos no cumplidos: corregir antes del lanzamiento (registro de exportaciones de admin) o aceptar
    con monitorización compensatoria durante 60 días (notificación de bloqueo), aceptado por el director
    del programa, con fecha de revisión fijada
Métricas tras el lanzamiento: informe mensual de hallazgos abiertos, tiempo de corrección y tipos recurrentes
```

### Una muestra de auditoría de cambios

El equipo del CISO toma una muestra de 25 fusiones en la rama principal y confirma que cada una tuvo un revisor distinto al autor, las comprobaciones superadas y un ticket vinculado. Una fusión se saltó la revisión durante una caída; queda registrada como cambio de emergencia y se revisa después.

:::predict El portal de beneficios informa que se ejecutaron todos los análisis de seguridad, pero la muestra de evaluación encuentra hallazgos graves sin resolver, sin persona responsable ni evidencia de nuevas pruebas. ¿Qué conclusión está respaldada?
La evidencia respalda que se realizaron análisis, pero no que los hallazgos se hayan gestionado eficazmente. Registre las brechas, asigne responsables y fechas límite, evalúe el riesgo residual y exija evidencia de nuevas pruebas después de las correcciones. Informe por separado la actividad de análisis, la corrección y los resultados verificados.
:::

Una evaluación debe distinguir la evidencia del diseño de los controles de la evidencia de su eficacia operativa. Una regla escrita puede exigir una revisión independiente, pero los registros de fusiones muestreados muestran si las revisiones realmente ocurrieron y si se gestionaron las excepciones. Del mismo modo, un informe del escáner puede mostrar hallazgos en un momento determinado, mientras que los tickets de corrección y los resultados de nuevas pruebas muestran cómo respondió la organización. Defina la población y el método de muestreo para que otra persona revisora pueda reproducir la evaluación. Registre las fechas de la evidencia, porque un informe anterior a una publicación importante quizá ya no describa el servicio actual. Los hallazgos deben indicar la situación, la evidencia que la respalda, el impacto y la persona responsable. Las recomendaciones deben ser prácticas y estar vinculadas con una decisión de tratamiento del riesgo. Un requisito cumplido parcialmente puede necesitar más evidencia, una acción correctiva o la aceptación formal del riesgo residual. Las métricas ayudan a comparar períodos, pero el equipo debe interpretar los cambios de alcance y gravedad antes de sacar conclusiones. Un aumento puede reflejar una mejor detección, mientras que una disminución puede deberse a falta de cobertura. El informe de evaluación debe explicar la base de sus conclusiones.

:::warning Errores comunes
- **Aceptar las afirmaciones del proveedor sin pruebas.** Pida trazabilidad, resultados de pruebas y registros.
- **Contar escaneos en lugar de resultados.** Mida las correcciones, el tiempo y la recurrencia.
- **No tener un estándar definido.** Sin requisitos comprobables, "seguro" no puede verificarse.
- **Ignorar las pruebas del control de cambios.** Los cambios no controlados deshacen la seguridad probada.
- **Registrar secretos o demasiados datos personales.** Los registros se convierten entonces en un riesgo en sí mismos.
- **Aceptación del riesgo por la persona equivocada.** El responsable que da cuenta debe aceptar el riesgo residual.
:::

:::exam-lens Enfoque del examen
- Explique cómo un estándar de verificación como ASVS apoya la evaluación.
- Identifique las evidencias que demuestran que la seguridad del software es eficaz.
- Describa la auditoría y el registro de los cambios en el código y en la configuración.
- Aplique el análisis de riesgos y su tratamiento a los hallazgos de software.
- Elija métricas que muestren las tendencias de seguridad del software.
:::

## Resumen

- La eficacia significa resistencia real a los ataques y corrección a tiempo, no actividad.
- ASVS ofrece requisitos comprobables en niveles elegidos según el riesgo.
- Las evidencias incluyen trazabilidad, resultados de pruebas, revisión de código y registros de cambios.
- Cada cambio se registra, se revisa, se aprueba y se vincula a un despliegue.
- Los riesgos residuales los tratan o los aceptan responsables con fechas de revisión.
- Siga en el tiempo la densidad de vulnerabilidades, el tiempo de corrección, las tasas de superación de controles y la recurrencia.
