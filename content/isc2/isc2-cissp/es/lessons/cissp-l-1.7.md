---
id: cissp-l-1.7
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.7
lang: es
title: 'Requisitos de continuidad del negocio: alcance, análisis de impacto en el negocio, MTD, RTO y RPO'
summary: Cómo iniciar un programa de continuidad, realizar un análisis de impacto en el negocio (BIA) y convertir sus resultados en objetivos
  de recuperación.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
  title: SP 800-34 Rev. 1, Contingency Planning Guide (NIST)
  checked: 2026-11-23
  expect:
  - contingency planning
  - business impact analysis
- url: https://csrc.nist.gov/glossary/term/business_impact_analysis
  title: Business impact analysis, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - business impact analysis
- url: https://csrc.nist.gov/glossary/term/maximum_tolerable_downtime
  title: Maximum tolerable downtime, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - maximum tolerable downtime
- url: https://csrc.nist.gov/glossary/term/recovery_time_objective
  title: Recovery time objective (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - recovery time objective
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
Un minorista en línea perdió su centro de datos principal por una inundación durante cinco días el año pasado. La interrupción costó ventas, activó cláusulas de penalización con los socios de entrega y dañó la confianza. Ahora el consejo pide un plan de continuidad, pero nadie sabe decir cuánto tiempo puede estar fuera de servicio cada proceso, qué sistemas vuelven primero ni cuántos datos puede permitirse perder la empresa. Se le pide al responsable de seguridad que dirija la fase inicial: fijar el alcance, realizar un análisis de impacto en el negocio y convertir sus resultados en requisitos de continuidad medibles.
:::

## Lo que necesita saber
### Términos que se confunden

- **Continuidad del negocio (BC)**: mantener en marcha las funciones críticas del negocio, o restaurarlas rápido, durante y después de una interrupción.
- **Plan de continuidad del negocio (BCP)**: el enfoque documentado del lado del negocio, que incluye personas, instalaciones, proveedores y procesos.
- **Recuperación ante desastres (DR)**: restaurar los servicios de TI y los datos tras un desastre. Es un subconjunto de la BC.
- **Continuidad de las operaciones (COOP)**: el término gubernamental para una planificación similar.
- **Gestión de crisis**: decisiones de liderazgo y comunicación durante un gran evento.

### El proceso de planificación

La norma NIST SP 800-34 describe un proceso de planificación de contingencias. Un flujo paralelo aparece en la ISO 22301. Los pasos son:

1. **Política y gobernanza**: la dirección se compromete, asigna funciones y aprueba el alcance.
2. **Alcance y equipo de planificación**: elegir unidades de negocio, ubicaciones y servicios, y formar un equipo entre negocio, TI, instalaciones, legal, RR. HH. y comunicación.
3. **Análisis de impacto en el negocio (BIA)**.
4. **Selección de la estrategia de recuperación**.
5. **Desarrollo del plan**.
6. **Formación, pruebas y ejercicios**.
7. **Mantenimiento**: actualizar tras los cambios.

### Análisis de impacto en el negocio

El BIA identifica los procesos críticos y mide qué ocurre cuando se detienen. Para cada proceso reúna:

- Las dependencias: personas, aplicaciones, datos, proveedores, instalaciones, servicios públicos.
- El impacto a lo largo del tiempo: pérdida económica, sanciones legales, efectos sobre la seguridad, reputación, pérdida de clientes.
- Los límites de tiempo que importan.

Los resultados clave son los objetivos de tiempo y de pérdida de datos.

| Término | Significado | Quién lo fija |
|---|---|---|
| Tiempo máximo tolerable de interrupción (MTD), también llamado periodo máximo tolerable de interrupción (MTPD) | La interrupción más larga antes de que se vea amenazada la supervivencia de la organización o sus objetivos clave | Los propietarios del negocio, a partir del análisis de impacto |
| Objetivo de tiempo de recuperación (RTO) | El tiempo objetivo para restaurar un proceso o sistema tras una interrupción | Se fija por debajo del MTD |
| Objetivo de punto de recuperación (RPO) | La pérdida máxima de datos aceptable, medida como el tiempo hasta la última copia buena | Los propietarios del negocio |
| Tiempo de recuperación del trabajo (WRT) | Tiempo para verificar los datos y reanudar el trabajo normal cuando los sistemas vuelven | Operaciones |
| Objetivo mínimo de continuidad del negocio (MBCO) | El nivel mínimo de servicio aceptable durante la recuperación | Los propietarios del negocio |

Una relación básica: RTO más WRT debe caber dentro del MTD. Si el MTD es de 24 horas, un RTO de 20 horas y un WRT de 8 horas superan el límite.

### Priorizar

Ordene los procesos por impacto y por el MTD más corto. Los críticos se restauran primero. Las dependencias importan: un sistema de pedidos necesita la base de datos, el servicio de identidad, la red y la pasarela de pago. Restaurar en el orden equivocado desperdicia tiempo. Anote también los puntos únicos de fallo y los proveedores críticos.

### La evaluación de riesgos como entrada

El BIA indica qué importa. La evaluación de riesgos indica qué podría pasar. Juntas dan forma a la elección de estrategias. Las amenazas habituales incluyen los fenómenos naturales, la pérdida de energía, los ciberataques, el fallo de proveedores, las pandemias y el error humano.

### Requisitos, no soluciones

Los requisitos de continuidad son enunciados como "los pedidos deben aceptarse en un plazo de cuatro horas tras una interrupción, con no más de 15 minutos de transacciones perdidas". Cómo cumplirlos (centro de respaldo en caliente, conmutación por error a otra región de la nube, solución manual temporal) se decide en la fase de estrategia, que se trata en el dominio de Operaciones de Seguridad. En esta fase, el trabajo consiste en que los requisitos estén bien definidos y acordados.

### Funciones

Los directivos patrocinan el programa y aprueban los presupuestos. Un coordinador de BC dirige la planificación. Los propietarios de los procesos aportan la información de impacto y firman los objetivos. TI aporta datos sobre la capacidad de recuperación. Legal asesora sobre las obligaciones. Comunicación prepara los mensajes para el personal, los clientes y los reguladores.

## Cómo funciona en la práctica

### Realizar un BIA para el minorista

1. Entreviste a los propietarios de los procesos con un cuestionario breve: qué hacen, quién depende de ello, qué pasa a 1 hora, 4 horas, 24 horas, 3 días y una semana.
2. Registre las dependencias y las soluciones manuales.
3. Estime la pérdida en cada intervalo de tiempo.
4. Acuerda el MTD, el RTO y el RPO de cada proceso.
5. Consolida y pide a la dirección que apruebe.

Un resultado podría verse así.

| Proceso | Pérdida a 4 h | Pérdida a 24 h | MTD | RTO | RPO | Dependencias clave |
|---|---|---|---|---|---|---|
| Recepción de pedidos web | 120.000 | 900.000 | 24 h | 4 h | 15 min | Base de datos de pedidos, pasarela de pago, servicio de identidad |
| Preparación de almacén | 40.000 | 450.000 | 48 h | 12 h | 1 h | Sistema de almacén, escáneres portátiles |
| Nóminas | 0 | 5.000 | 7 días | 3 días | 24 h | Sistema de RR. HH., conexión bancaria |
| Sitio de marketing | 2.000 | 10.000 | 7 días | 2 días | 24 h | Alojamiento web |

Las unidades monetarias son solo ilustrativas. Lo importante es la forma: los pedidos tienen los objetivos más cortos, así que reciben la estrategia de recuperación más cara.

### Comprobar la aritmética de la línea temporal

```
Proceso:     Recepción de pedidos web
MTD:         24 h
RTO:         4 h  (sistemas restaurados)
WRT:         3 h  (conciliar pedidos, probar, reabrir)
Comprobación: 4 h + 3 h = 7 h, que está por debajo de 24 h. El margen es aceptable.
RPO 15 min:  requiere replicación o envío de registros al menos cada 15 min
```

Un RPO de 15 minutos hace que la copia nocturna en cinta deje de ser la única protección. Apunte hacia la replicación.

### Enlazar con el trabajo posterior

Los objetivos aprobados alimentan la elección de estrategias de recuperación, el plan de recuperación ante desastres, los acuerdos con proveedores (los acuerdos de nivel de servicio deben coincidir con el RTO) y el programa de pruebas. Revise el BIA cada año y cuando cambien los procesos.

### Convertir el impacto en un requisito de recuperación

La persona responsable de reclamaciones traza el flujo de pagos, su personal, datos, proveedores y servicios de soporte. El límite de seis horas es una tolerancia del negocio, por lo que se convierte en un RTO de seis horas como máximo. El límite de quince minutos para las transacciones se convierte en un RPO de quince minutos como máximo. Después, el equipo comprueba las dependencias: el servicio de pagos puede estar listo mientras que la identidad, la conectividad de red o un socio de liquidación aún no lo están. Un ejercicio de recuperación debe medir todo el proceso de negocio, registrar el tiempo real de restauración y el punto de recuperación de los datos, y asignar acciones correctivas si no se cumple alguno de los objetivos.

:::predict El equipo de reclamaciones puede tolerar como máximo seis horas sin su servicio de pagos y puede recrear como máximo quince minutos de transacciones. ¿Qué objetivos de recuperación debe registrar el equipo?
Establezca el RTO en seis horas o menos y el RPO en quince minutos o menos. Confirme que la persona propietaria del negocio acepta ambos objetivos y que el diseño de recuperación puede cumplirlos. Estos valores describen límites distintos: el tiempo transcurrido hasta la restauración y la antigüedad de los datos recuperables.
:::

:::warning Errores comunes
- **Saltarse el BIA y comprar tecnología primero.** Acaba con un centro de respaldo en caliente para el sistema de nóminas y nada para la línea de pedidos.
- **Confundir el RTO con el MTD.** El RTO es un objetivo fijado por debajo del MTD para dejar margen.
- **Dejar que TI fije los objetivos.** El negocio es dueño del impacto y de la tolerancia. TI asesora sobre la viabilidad.
- **Ignorar las dependencias.** Una aplicación restaurada sin servicio de identidad ni DNS sigue caída.
- **Olvidar a las personas y las instalaciones.** Un plan que restaura servidores pero no tiene espacio ni personal para usarlos fracasa.
- **Tratar el plan como terminado.** Los cambios en el negocio hacen que los BIA antiguos sean incorrectos.
:::

:::exam-lens Enfoque del examen
- Defina BC, DR, BIA, MTD, RTO, RPO y WRT, y haga cálculos con ellos.
- Sabe que el BIA va antes de la selección de estrategias y que los propietarios del negocio fijan los objetivos.
- Priorice los procesos según el impacto y el tiempo máximo tolerable de interrupción más corto, teniendo en cuenta las dependencias.
- Reconoce el compromiso de la dirección y el alcance como primeros pasos.
- Elija respuestas que vinculen los requisitos con el impacto en el negocio, no con preferencias tecnológicas.
:::

## Resumen

- La planificación de continuidad empieza con el compromiso de la dirección, el alcance y un equipo multidisciplinar.
- El BIA encuentra los procesos críticos, sus dependencias y el efecto de la interrupción a lo largo del tiempo.
- El MTD es el límite, el RTO el objetivo de restauración por debajo de él, el RPO la pérdida de datos permitida y el WRT el trabajo posterior a la restauración.
- Los propietarios del negocio aprueban los objetivos y TI muestra qué es viable.
- Primero van los requisitos. Después vienen las estrategias de recuperación y los planes de DR.
- Revise y pruebe los requisitos de continuidad con un calendario regular.
