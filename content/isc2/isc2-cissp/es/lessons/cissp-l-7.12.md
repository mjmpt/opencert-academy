---
id: cissp-l-7.12
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.12
lang: es
title: Probar los planes de recuperación ante desastres
summary: 'Por qué y cómo probar los planes de DR: revisión de lectura, recorrido guiado o mesa de discusión, simulación, pruebas paralelas y de
  interrupción completa, cómo elegir entre ellas y cómo medir y mejorar los resultados.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/84/final
  title: SP 800-84, Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities (NIST)
  checked: 2026-11-25
  expect:
  - exercise
- url: https://csrc.nist.gov/glossary/term/tabletop_exercise
  title: Tabletop exercise (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - tabletop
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
Una agencia de viajes en línea afirma en su plan de DR que su plataforma de reservas puede conmutar a una segunda región de la nube en dos horas. El plan lleva tres años escrito y nunca se ha probado más allá de una revisión del documento. Un nuevo CTO pide pruebas antes de la temporada alta. El responsable de operaciones propone apagar la región principal un sábado para ver qué pasa. El CISO y el responsable de continuidad del negocio se oponen: un traspaso completo sin ninguna prueba previa podría convertir una prueba en una caída real en el peor momento. Proponen un programa de pruebas que genere confianza paso a paso, desde la revisión del documento hasta una conmutación completa. Esta lección cubre esos tipos de prueba y cómo elegir entre ellos.
:::

## Lo que necesita saber
### Por qué probar

Un plan de DR que no se ha probado es un conjunto de suposiciones. Las pruebas muestran si el plan es exacto, si las personas conocen sus roles, si la tecnología funciona y si se pueden cumplir los objetivos de RTO y RPO. También forman al personal. NIST SP 800-84 describe los programas de pruebas, formación y ejercicios para los planes de TI y los trata como un ciclo continuo, no como un evento único.

### Tipos de prueba

| Tipo de prueba | Qué ocurre | Interrupción | Confianza que aporta |
|---|---|---|---|
| Revisión de lectura (lista de comprobación) | Los responsables del plan y los miembros de los equipos revisan el plan y comprueban contactos, pasos y recursos | Ninguna | Detecta contenido desactualizado o que falta |
| Recorrido guiado o mesa de discusión | Los miembros del equipo se reúnen y recorren un escenario paso a paso, guiados por un facilitador | Ninguna | Prueba la comprensión, los roles y las decisiones |
| Simulación | Se representa un escenario realista; los equipos ejecutan acciones hasta el punto de no cambiar realmente la producción | Baja | Prueba procedimientos, herramientas y coordinación |
| Paralela | Los sistemas se levantan en el sitio alternativo y funcionan junto a la producción, que sigue activa | Baja a moderada | Demuestra que el sitio de recuperación y los datos funcionan de verdad |
| Interrupción completa (conmutación) | La producción se apaga y las operaciones pasan al sitio alternativo | Alta | La prueba más sólida; riesgo real de caída |

### Ejercicios de mesa y funcionales

NIST SP 800-84 describe un **ejercicio de mesa** como un ejercicio basado en la discusión, en el que el personal se reúne para hablar de sus roles y de sus respuestas ante un escenario. Los **ejercicios funcionales** permiten al personal desempeñar sus tareas en un entorno operativo simulado. Ambos son útiles: los ejercicios de mesa son baratos y sirven bien para las decisiones y las comunicaciones; las pruebas funcionales comprueban que los procedimientos y los sistemas funcionan de verdad.

### Elegir una prueba

La elección depende de la madurez del plan, del riesgo que el negocio acepta y de lo que hay que demostrar.

- Los planes nuevos o modificados empiezan con revisiones de lectura y ejercicios de mesa.
- Cuando el plan es estable, las simulaciones y las pruebas paralelas demuestran la tecnología.
- Las pruebas de interrupción completa se reservan para planes maduros, programadas con cuidado, con aprobación de la dirección y con una marcha atrás probada.
- Los distintos componentes pueden probarse por separado: una prueba de restauración para una base de datos, una prueba de conmutación para una aplicación, una prueba del árbol de llamadas para las comunicaciones.

### Planificar una prueba

Un plan de prueba establece los objetivos (por ejemplo, "restaurar la base de datos de reservas dentro del RPO de 15 minutos"), el alcance, el escenario, los participantes, el calendario, los criterios de éxito, las medidas de seguridad y la marcha atrás, los observadores y la forma de registrar los resultados. La dirección aprueba las pruebas que conllevan riesgo.

### Medir y mejorar

Durante la prueba, los observadores registran tiempos, problemas y desviaciones respecto al plan. Después, un **informe posterior a la acción** compara los resultados con los objetivos, enumera las carencias y asigna acciones de mejora con responsables y fechas. El plan se actualiza, y la siguiente prueba comprueba que las correcciones funcionan.

### Cuándo probar

Pruebe con un intervalo regular, por ejemplo, al menos una vez al año para los sistemas críticos, y después de cambios importantes: sistemas nuevos, sitios nuevos, reorganizaciones o cambios significativos en la infraestructura. Los resultados alimentan los datos de procesos de seguridad que se informan a la dirección.

### Quién participa

Una prueba útil implica a las personas que actuarían en un suceso real, no solo al equipo de TI. Los responsables del negocio confirman que los sistemas recuperados realmente respaldan su trabajo, el personal de comunicación practica sus mensajes y los proveedores que prestan parte del servicio se unen cuando los contratos lo permiten. Los observadores independientes, a menudo de la auditoría interna o de la oficina de continuidad del negocio, registran lo que ocurrió sin participar, lo que mantiene honesto el informe posterior a la acción.

## Cómo funciona en la práctica

### El programa de pruebas de la agencia de viajes

```text
Mes 1  Revisión de lectura: los responsables actualizan contactos, runbooks, datos de las cuentas de nube
       Encontrado: un runbook usa un nombre de base de datos antiguo; dos contactos han salido de la empresa
Mes 2  Mesa de discusión: escenario "caída de la región principal a las 10:00 de un sábado de temporada alta"
       Encontrado: no está claro quién declara; marketing seguiría enviando correos promocionales
Mes 3  Simulación: los equipos ejecutan los runbooks en una copia de staging de la región de DR
       Resultado: capa de aplicación en marcha en 70 min; la restauración de la base de datos tardó 3 h
       (objetivo 2 h)
       Corrección: pasar de la restauración de copias nocturnas a replicación continua
Mes 4  Paralela: la región de DR funciona con los datos replicados; se prueban reservas sintéticas
       Resultado: RTO 85 min, RPO 2 min; a la lista de permitidos del proveedor de pagos le faltaban las IP de DR
Mes 6  Interrupción completa (aprobada, en una ventana de bajo tráfico, con plan de marcha atrás listo):
       el tráfico de la región de producción se traslada a DR durante 4 h; se procesan reservas reales
       Resultado: RTO 52 min; falló un trabajo de informes; corregido en el plan v3.1
```

### Ejemplo de criterios de éxito

```text
Objetivo 1: la API de reservas disponible en la región de DR en un plazo de 2 h desde la declaración
Objetivo 2: pérdida de datos de reservas no superior a 15 minutos
Objetivo 3: clientes avisados en un plazo de 30 min con la plantilla aprobada
Objetivo 4: todos los controles de seguridad (WAF, registro, MFA) activos en la región de DR
```

### Seleccione una prueba que demuestre la afirmación que aún no se ha verificado

El plan de la agencia de viajes indica que la conmutación regional por error tarda menos de dos horas. Una revisión documental confirma que los nombres de contacto y los datos de las cuentas en la nube están actualizados, pero no mide la recuperación. A continuación, el equipo realiza una simulación en una copia de preparación y registra que la aplicación se inicia en 70 minutos, mientras que la restauración de la base de datos tarda tres horas. El resultado no alcanza el objetivo, así que el equipo asigna una modificación del método de recuperación y programa una segunda simulación. Cuando la simulación cumple los criterios de tiempo, una prueba en paralelo puede verificar que el entorno alternativo acepte los datos replicados mientras producción sigue activa. Antes de cualquier interrupción completa, la dirección revisa el alcance, el impacto en los clientes, los criterios de éxito y los pasos para revertir los cambios. Los observadores registran la hora de declaración, la disponibilidad del servicio, el punto de datos y la validación del negocio. El informe posterior al ejercicio identifica cada brecha, responsable y fecha límite. Una prueba posterior comprueba si el cambio funcionó. Cada paso responde a una pregunta distinta, por lo que el equipo no considera que un procedimiento operativo actualizado o un inicio correcto en preparación demuestren que un cambio de operación en producción sea seguro. El observador también registra las decisiones y las demoras de comunicación, ya que el ejercicio evalúa a las personas y la coordinación, además de la recuperación técnica. El informe debe distinguir entre un objetivo incumplido durante el ejercicio y una prueba detenida antes de tiempo por seguridad. Esta distinción orienta la corrección y determina qué debe demostrar el próximo ejercicio.

:::predict La simulación de preparación de la agencia de viajes inicia la aplicación en 70 minutos, pero la restauración de la base de datos tarda tres horas, frente a un objetivo de dos horas. ¿Qué debería recomendar a continuación la persona responsable de la prueba?
Registre el objetivo incumplido, asigne a una persona responsable de modificar el método de recuperación y repita la simulación con los mismos criterios. Cuando el procedimiento sea estable, utilice una prueba en paralelo para demostrar que el entorno alternativo funciona. Considere una interrupción completa solo con aprobación, un plan de reversión definido y medidas claras de éxito.
:::

:::warning Errores comunes
- **Empezar con una prueba de interrupción completa.** Genera confianza primero con pruebas de menor riesgo.
- **Probar solo sobre el papel.** Los ejercicios de mesa no demuestran que los sistemas puedan restaurarse.
- **No tener criterios de éxito.** Sin objetivos, cualquier prueba puede darse por buena.
- **Probar sin aprobación de la dirección.** Las pruebas arriesgadas necesitan aprobación explícita y marcha atrás.
- **No corregir los hallazgos.** El valor de una prueba está en las mejoras que siguen.
- **Probar una sola vez.** Los sistemas y las personas cambian; pruebe con regularidad y después de cambios importantes.
:::

:::exam-lens Enfoque del examen
- Ordene los tipos de prueba de DR de menos a más disruptivos.
- Elija un tipo de prueba según la madurez del plan y la tolerancia al riesgo del negocio.
- Distingue la mesa de discusión (basada en la conversación) de las pruebas funcionales o paralelas.
- Describa la planificación de pruebas, los criterios de éxito y el informe posterior a la acción.
:::

## Resumen

- Un plan de DR sin probar es un conjunto de suposiciones; las pruebas demuestran y forman.
- Las revisiones de lectura y los ejercicios de mesa no causan interrupción y encuentran carencias del plan y de los roles.
- Las simulaciones y las pruebas paralelas demuestran los procedimientos y la tecnología de recuperación.
- Las pruebas de interrupción completa dan la prueba más sólida, pero conllevan un riesgo real.
- Cada prueba necesita objetivos, criterios de éxito, aprobación y un informe posterior a la acción.
- Pruebe con regularidad y después de cambios importantes, y siga las correcciones hasta su cierre.
