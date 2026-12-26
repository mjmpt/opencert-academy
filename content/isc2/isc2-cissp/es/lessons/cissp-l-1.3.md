---
id: cissp-l-1.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.3
lang: es
title: 'Gobierno de la seguridad: alineación, roles, diligencia debida y cuidado debido, marcos'
summary: Cómo el gobierno de la seguridad se vincula con los objetivos del negocio, quién rinde cuentas, la diferencia entre cuidado debido y
  diligencia debida, y dónde encajan los marcos de control.
origin: ai-draft
sources:
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-23
  expect:
  - cybersecurity framework
- url: https://csrc.nist.gov/pubs/sp/800/39/final
  title: SP 800-39, Managing Information Security Risk (NIST)
  checked: 2026-11-23
  expect:
  - managing information security risk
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
Una empresa de logística de tamaño mediano es comprada por un grupo más grande. Los nuevos propietarios piden una declaración de una página que indique quién responde de la seguridad, cómo se vincula el programa con los objetivos del negocio y qué marco sigue la empresa. La situación actual es informal: el responsable de TI es el "dueño" de la seguridad, nadie informa a la junta, los presupuestos se fijan una vez al año sin relación con el riesgo, y tres unidades de negocio usan herramientas distintas. El nuevo responsable de seguridad tiene 90 días para proponer una estructura de gobierno que la junta pueda entender, financiar y auditar.
:::

## Lo que necesita saber
### Gobierno frente a gestión

El gobierno fija la dirección y comprueba que se siga. La gestión ejecuta la dirección. La junta y los altos directivos gobiernan: fijan objetivos, el apetito de riesgo y la rendición de cuentas, y reciben garantías. Los responsables de seguridad dirigen el programa dentro de esos límites. Un recurso de memoria útil: el gobierno pregunta "¿estamos haciendo las cosas correctas?", y la gestión pregunta "¿estamos haciendo bien las cosas?".

### Alinear la seguridad con el negocio

La seguridad existe para apoyar la misión, no para maximizar la seguridad. Eso significa:

- Los objetivos se derivan de la estrategia. Un hospital persigue la seguridad y la privacidad de los pacientes. Un minorista persigue la confianza en los pagos y la disponibilidad.
- La estrategia de seguridad está documentada, aprobada por la alta dirección y revisada según un calendario.
- Los presupuestos y las prioridades siguen al riesgo y al valor para el negocio, con una declaración explícita del apetito y la tolerancia al riesgo por parte de la dirección.
- Las métricas hablan el idioma del negocio, como las horas de caída evitadas o las auditorías cerradas, y no solo recuentos de paquetes bloqueados.

Los planes estratégicos, tácticos y operativos se anidan. Los planes estratégicos cubren de tres a cinco años, los tácticos cubren proyectos de uno a dos años, y los operativos cubren las rutinas diarias.

### Roles y responsabilidades

| Rol | Responsabilidad principal |
|---|---|
| Consejo de administración | Supervisión, aprueba el apetito de riesgo, recibe garantías |
| Alta dirección (CEO, CFO) | Responsabilidad última, financia el programa, es dueña del riesgo empresarial |
| CISO o equivalente | Dirige el programa de seguridad, asesora a la dirección, informa sobre el riesgo |
| Comité directivo | Grupo transversal que prioriza y resuelve conflictos |
| Propietario de los datos o del activo | Decide la clasificación y las reglas de acceso de su información |
| Custodio | Implanta y opera los controles día a día |
| Usuarios | Siguen la política e informan de los problemas |
| Auditoría interna | Garantía independiente sobre los controles y el gobierno |

La rendición de cuentas se mantiene en la alta dirección aunque las tareas se deleguen. La responsabilidad puede delegarse; la rendición de cuentas, no.

### Cuidado debido y diligencia debida

Estos dos términos aparecen a menudo en el examen.

- **La diligencia debida** consiste en investigar y comprender los riesgos antes de actuar: estudiar a un proveedor, evaluar un sistema, revisar el panorama de amenazas.
- **El cuidado debido** consiste en actuar sobre ese conocimiento de forma razonable y prudente: aplicar los parches, hacer cumplir la política, formar a las personas.

En versión corta: la diligencia debida es pensar y el cuidado debido es actuar. Fallar en cualquiera de los dos puede ser negligencia. El estándar de la "persona prudente" pregunta qué habría hecho un profesional razonable con el mismo rol en la misma situación.

### Marcos y normas

Los marcos dan estructura para no inventar un programa desde cero. Difieren en su finalidad.

| Marco o norma | Para qué se usa |
|---|---|
| ISO/IEC 27001 y 27002 | Sistema de gestión de la seguridad de la información y catálogo de controles; permite la certificación |
| NIST Cybersecurity Framework 2.0 | Funciones basadas en resultados (Gobernar, Identificar, Proteger, Detectar, Responder, Recuperar) para organizar y comunicar un programa |
| NIST SP 800-53 | Catálogo detallado de controles, muy usado en el gobierno de Estados Unidos |
| COBIT | Objetivos de gobierno y gestión de TI |
| ITIL | Prácticas de gestión de servicios de TI |
| CIS Critical Security Controls | Salvaguardas prácticas priorizadas |

Elija uno como marco principal y relacione los demás con él. Las organizaciones adaptan los controles a su propio contexto en lugar de adoptar todos los elementos.

### Estructuras de decisión y supervisión

La política fija las reglas. Un comité directivo decide los conflictos. Las vías de escalado están escritas. Los informes periódicos a la junta cubren la postura de riesgo, los incidentes, los hallazgos de auditoría y el avance del programa. Las auditorías independientes comprueban que la estructura declarada coincide con la realidad.

## Cómo funciona en la práctica

### El plan de 90 días para el grupo logístico

1. **Días 1 a 15: entender.** Entrevistar a los directivos, listar activos y procesos de negocio, reunir las políticas actuales, los incidentes pasados y los informes de auditoría, e identificar obligaciones como los contratos con clientes y la legislación de protección de datos.
2. **Días 15 a 30: elegir un marco.** Seleccionar ISO/IEC 27001 para el sistema de gestión y usar las funciones Gobernar, Identificar, Proteger, Detectar, Responder y Recuperar del NIST CSF como lenguaje de informe. Dejar constancia del razonamiento.
3. **Días 30 a 60: redactar el gobierno.** Escribir una carta de seguridad que nombre al CISO, defina un comité directivo, asigne propietarios de datos por unidad de negocio, establezca el apetito de riesgo para su aprobación y fije las líneas de informe al comité de riesgos de la junta.
4. **Días 60 a 90: operar.** Publicar el conjunto de políticas, celebrar la primera reunión del comité directivo, poner en marcha un registro de riesgos y acordar tres métricas.

Un resumen del gobierno para la junta puede caber en una tabla.

| Elemento | Decisión |
|---|---|
| Directivo responsable | CEO, delegado en el COO para las operaciones |
| Responsable del programa | CISO, informa trimestralmente al comité de riesgos de la junta |
| Comité directivo | CISO, CIO, COO, CFO, jurídico, RR. HH., responsables de unidad |
| Marco principal | ISO/IEC 27001 con informes según el NIST CSF 2.0 |
| Ciclo de revisión | Políticas cada año, estrategia cada tres años, registro de riesgos cada trimestre |
| Métricas | Tiempo medio para parchear fallos críticos, porcentaje de personal formado, hallazgos de auditoría abiertos fuera de plazo |

### Demostrar cuidado debido en una revisión de incidentes

Tras una brecha causada por un servidor sin parchear, los reguladores preguntan: ¿ejerció la empresa diligencia debida y cuidado debido? La evidencia: un análisis de vulnerabilidades (diligencia) detectó la falla 40 días antes, el ticket seguía abierto y nadie aplicó el parche (falta de cuidado). Una solución de gobierno es una regla según la cual los fallos críticos tienen un plazo definido, un responsable y una escalada si se incumple.

:::predict Evidencia: después de una adquisición, las unidades de negocio usan herramientas de seguridad distintas, los presupuestos no guardan relación con el riesgo y ningún informe de seguridad llega al consejo de administración. ¿Quién debe marcar el rumbo y qué debe presentar la dirección de Seguridad?
El consejo de administración y la alta dirección deben fijar los objetivos, la tolerancia al riesgo y las responsabilidades. La dirección de Seguridad debe proponer un programa alineado con los objetivos de negocio, asignar las responsabilidades operativas e informar medidas significativas de riesgo y garantía para la supervisión de la dirección. Un marco puede organizar el trabajo, pero elegir uno no establece por sí mismo la gobernanza. La dirección debe mostrar cómo las prioridades respaldan la misión logística, dónde corresponden las decisiones y cómo sabrán los líderes si funcionan los controles acordados. Así, el consejo dispone de una base para financiar y revisar el programa sin trasladar su responsabilidad de gobernanza al equipo de TI.
:::

:::warning Errores comunes
- **Situar la seguridad solo dentro de TI.** El programa necesita autoridad y visibilidad en todas las unidades de negocio, y a menudo una línea de informe a una función de riesgos o de auditoría independiente de las operaciones.
- **Confundir rendición de cuentas con responsabilidad.** El CISO puede dirigir el programa, pero el equipo directivo sigue siendo responsable.
- **Escribir la estrategia sin aportaciones del negocio.** Una estrategia que ignora los objetivos de ingresos no obtendrá financiación.
- **Mezclar cuidado debido y diligencia debida.** Una es investigación y la otra es acción.
- **Adoptar un marco por completo.** Adapte los controles al riesgo y al contexto, y documente las razones de las exclusiones.
- **Medir solo la actividad técnica.** Las juntas quieren medidas de riesgo y de resultados.
:::

:::exam-lens Enfoque del examen
- Elija la respuesta que vincula la seguridad con los objetivos del negocio y que sitúa la rendición de cuentas en la alta dirección.
- Distingue el cuidado debido de la diligencia debida y reconoce el estándar de la persona prudente.
- Asocie los roles (propietario, custodio, comité directivo, auditor) con sus deberes.
- Conoce para qué sirven los principales marcos, y que los marcos se adaptan, no se copian.
- Reconoce que el gobierno fija la dirección, la supervisión y el apetito, mientras que la gestión implanta.
:::

## Resumen

- El gobierno dirige y supervisa; la gestión ejecuta dentro del apetito aprobado.
- La estrategia de seguridad sigue a la estrategia de negocio y se anida en planes tácticos y operativos.
- La alta dirección sigue siendo responsable aunque delegue las tareas.
- La diligencia debida es investigar el riesgo; el cuidado debido es actuar con prudencia sobre lo aprendido.
- Marcos como ISO/IEC 27001, el NIST CSF 2.0 y los CIS Controls dan estructura y necesitan adaptación.
- Los comités directivos, las vías de escalado escritas y la auditoría independiente hacen real el gobierno.
