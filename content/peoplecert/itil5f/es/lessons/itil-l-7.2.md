---
id: itil-l-7.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.2]
lang: es
title: "ITIL con PRINCE2 y la gestión de proyectos"
summary: "Explicar por qué importa la gestión de proyectos en ITIL y cómo PRINCE2 complementa el ciclo de vida de productos y servicios."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks", "What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decepción tras la puesta en marcha de gestión de expedientes
Un ayuntamiento ejecuta durante nueve meses la renovación de su sistema de gestión de expedientes como un proyecto de presupuesto cerrado. El proyecto cumple cada hito en plazo y presupuesto, cierra su junta de proyecto y se disuelve. Tres meses más tarde, operaciones de primera línea sufre flujos que chocan con los turnos del personal, soporte carece de formación recortada al final para mantenerse "en coste" y nadie sabe confirmar si se materializaron los ahorros previstos del caso de negocio. El proyecto triunfó en salidas, pero el servicio fracasó en resultados porque la **gestión de proyectos (PRINCE2)** y la **gestión de servicios (ITIL)** estuvieron desconectadas en la costura de entrega.
:::

## Por qué la gestión de proyectos y PRINCE2 complementan a ITIL

Las grandes ofertas nuevas, sustituciones de plataforma y renovaciones normativas complejas rara vez se ejecutan únicamente mediante operaciones diarias rutinarias. Exigen una **organización temporal de proyecto** con financiación acotada, hitos claros y control formal de riesgos, que es exactamente lo que aporta **PRINCE2** junto al ciclo de vida continuo de productos y servicios de **ITIL**:

| Costura del ciclo de vida | Enfoque de PRINCE2 (gestión de proyectos) | Enfoque de ITIL (gestión de productos y servicios) | Por qué ambos son necesarios |
|---|---|---|---|
| **Inicio y caso de negocio** | Acta temporal de proyecto, viabilidad del caso de negocio, roles (dirigir, gestionar, entregar) y **tolerancias** (coste, tiempo, alcance, calidad, riesgo, beneficios) | **Descubrir** demanda del consumidor, medir línea base del servicio actual y definir **resultados medibles de servicio** | Ancla la financiación del proyecto en métricas reales de línea base y resultados posteriores al lanzamiento |
| **Entrega controlada** | **Gestión por fases**, **gestión por excepción** dentro de tolerancias y revisiones de continuidad entre fases | Actividades de **Diseñar, Adquirir/Construir y Transición**, incluidas preparación operativa, guías operativas, formación y cobertura de proveedores | Frena el desvío de alcance a mitad de camino evitando que se recorten entregables de operabilidad para ahorrar presupuesto |
| **Traspaso y cierre** | **Cierre de proyecto**: transferencia formal de salidas, documentación, riesgos abiertos y lecciones aprendidas | **Aceptación del propietario del servicio**, soporte en vida temprana, gestión de incidentes y problemas y operación continua | Evita que salidas huérfanas caigan sin preparación sobre equipos de soporte no preparados |
| **Materialización del valor** | Traspaso de la propiedad del **plan de revisión de beneficios** posterior al proyecto | Medición en vivo de resultados, experiencia y coste frente a línea base, alimentando la **mejora continua** | Demuestra si el valor prometido llegó de verdad meses después de cerrarse el proyecto temporal |

## Proteger la costura de entrega más allá de la puesta en producción

El punto de fallo más frecuente entre los equipos de proyecto y los equipos de servicio ocurre justo en el **cierre del proyecto**:
- Un proyecto concluye cuando sus **salidas** (software configurado, datos migrados, guías operativas, personal formado) son aceptadas en uso en vivo.
- El **valor y los beneficios** surgen solo *después* del cierre, cuando los usuarios reales operan el servicio modificado durante meses bajo prácticas de ITIL.

Recortar en el mes ocho la formación del personal, la monitorización o las guías de soporte para mantener el proyecto "en verde de presupuesto" traslada costes ocultos mucho mayores a operaciones durante años. Tratar los **entregables de preparación operativa como productos obligatorios de fin de fase de PRINCE2**, cofirmados por la persona receptora **propietaria del servicio**, cierra esa brecha de forma permanente.

### Cómo las tolerancias y puertas de fase de PRINCE2 evitan recortes de operabilidad

Observe cómo la **gestión por excepción de PRINCE2** y la **rendición de cuentas del ciclo de vida de ITIL** se refuerzan mutuamente dentro de la renovación municipal de gestión de expedientes:
- Durante el inicio, el **caso de negocio** del proyecto se apoya en la línea base de **Descubrir** de ITIL (tiempo medio actual de tramitación de expedientes, horas extra del personal y tasa de errores de retrabajo) en lugar de estimaciones optimistas del proveedor.
- A lo largo de la entrega, los **límites de fase** exigen que la persona **propietaria del servicio** receptora inspeccione los productos de preparación operativa (encaje con los turnos de trabajo, personal de soporte formado, procedimientos probados de reversión y datos migrados conciliados) antes de aprobar el paso hacia la fase final de corte.
- Cuando las presiones de coste en el mes ocho amenazan el presupuesto de formación, las **tolerancias de PRINCE2** prohíben suprimir en silencio la capacitación para aparentar estar "dentro de presupuesto"; cualquier reducción de alcance o calidad más allá de la tolerancia activa un **informe de excepción** explícito a la junta de proyecto, donde se ponderan abiertamente tanto el ahorro de construcción como las consecuencias operativas de varios años.
- Al **cerrar un proyecto**, la transferencia formal entrega riesgos residuales, errores conocidos y el **plan de revisión de beneficios** al propietario del servicio para verificar el valor real a los 90 y 180 días.

```text
Punto de conexión de gobernanza integrada PRINCE2 e ITIL (actualización de gestión de casos):
- Business case: línea base del tiempo y coste actuales del ciclo de casos; vincular el caso del proyecto con resultados del servicio en producción
- Puertas de etapa: exigir formación, runbooks de soporte y compatibilidad con los turnos como productos obligatorios de cada puerta
- Tolerancias: los umbrales de coste/tiempo/alcance activan la escalación de excepción antes de reducir la operabilidad
- Cierre del proyecto: traspaso formal del servicio, registro de riesgos abierto y Benefits Review Plan al Service Owner
- Tras el cierre: revisión de beneficios a 90 y 180 días frente a la línea base; lecciones enviadas a Continual Improvement
```

### Auditar la revisión de beneficios a 90 días tras el cierre

Tres meses después de disolverse la junta del proyecto municipal de gestión de expedientes, la persona **propietaria del servicio** y el patrocinador de negocio realizan la revisión programada de beneficios a 90 días frente a la línea base previa al proyecto:
1. **Comparación de resultados**: contrastar el tiempo vivo actual de tramitación y las tasas de error frente a la línea base registrada al iniciar el proyecto, comprobando si los ahorros prometidos llegaron realmente.
2. **Comprobación de coste operativo y estabilidad**: auditar si las colas de tickets de soporte, la fricción con los turnos y las horas extra se mantuvieron dentro de los presupuestos operativos previstos en lugar de dispararse tras el cierre.
3. **Traspaso a mejora continua**: canalizar las fricciones operativas detectadas durante el soporte en vida temprana y la revisión a 90 días directamente hacia el **registro de mejora continua (CIR)** de ITIL con propietarios designados.

### Evitar la trampa del "servicio huérfano" tras el proyecto

Cuando los equipos temporales de proyecto se disuelven de inmediato tras el lanzamiento, la mayor víctima rara vez es el código base; es la rendición de cuentas operativa. Seis meses después de la puesta en marcha llega un cambio normativo de formularios, vence una licencia de base de datos o cambian los turnos de atención al público, y nadie sabe a quién corresponde financiar o actualizar el sistema. Conectar directamente el **cierre de proyecto de PRINCE2** con la **propiedad del servicio de ITIL** garantiza que las partidas presupuestarias, los contratos con proveedores, los errores conocidos abiertos y los puntos de vigilancia del soporte temprano pasen limpiamente a un propietario permanente del servicio antes de firmar el cierre final.

### Diferenciar opciones similares del examen en itil-7.2

Las preguntas de examen sobre ITIL con PRINCE2 y gestión de proyectos evalúan cómo enlaza la entrega temporal del proyecto con la propiedad permanente del servicio:
- Reconozca que **ITIL y PRINCE2 se complementan**: PRINCE2 aporta gobernanza estructurada de proyecto temporal (**justificación por caso de negocio**, **gestión por fases**, **tolerancias**, **roles de dirigir, gestionar y entregar**), mientras que ITIL gobierna el ciclo de vida continuo de productos y servicios.
- Descarte respuestas que afirmen que **el valor se materializa el día del cierre del proyecto** o que permitan recortar en silencio formación, guías operativas o pruebas de reversión para respetar tolerancias presupuestarias del proyecto.
- Prefiera respuestas que exijan la **aprobación del propietario del servicio sobre la preparación operativa en las puertas de fase**, un **traspaso formal de cierre** (riesgos abiertos, documentación, plan de revisión de beneficios) y **revisiones de beneficios posteriores al lanzamiento** frente a una línea base previa al proyecto.

:::predict Anticipe antes de comprobar: un jefe de proyecto PRINCE2 entrega una nueva plataforma de nóminas de RR. HH. dos semanas antes y un 5 % por debajo del presupuesto, pero aplazó la formación de la mesa de servicio y eliminó las pruebas de reversión para cumplir la fecha. ¿Puede la organización declarar materializado todo el valor al cierre del proyecto?
**No.** Entregar salidas de software a tiempo y por debajo de presupuesto solo demuestra la entrega de salidas del proyecto. Sin una preparación operativa aceptada por el propietario del servicio y una **revisión de beneficios** posterior al lanzamiento que pruebe resultados en vivo frente a la línea base inicial, el valor no se ha materializado y recortar la operabilidad traslada el riesgo directamente a la operación diaria.
:::

:::warning Fallos frecuentes en la costura entre proyecto y servicio
- **Declarar materializado el valor el día de la puesta en producción**: los proyectos entregan salidas; la operación continua del servicio materializa y demuestra beneficios con el tiempo.
- **Recortar formación o guías operativas para mantenerse dentro del presupuesto del proyecto**: sacrificar la operabilidad ahorra céntimos en construcción y cuesta miles en años de incidentes.
- **Ejecutar la gobernanza de proyectos y servicios en mundos separados**: una lógica de inversión compartida debe sopesar juntos el coste de construcción y el coste operativo plurianual.
- **Olvidar capturar una línea base previa al proyecto**: sin medidas anteriores, las revisiones posteriores al cierre no pueden demostrar si mejoraron los resultados.
:::

:::exam-lens Puntos de decisión del objetivo itil-7.2 de ITIL Foundation (Version 5)
- Reconozca que **ITIL trabaja junto a PRINCE2** y los marcos de gestión de proyectos: los proyectos entregan cambios acotados con seguridad, mientras ITIL gobierna el ciclo de vida continuo de productos y servicios.
- Conozca las fortalezas centrales de **PRINCE2**: **justificación por caso de negocio**, **gestión por fases**, **gestión por excepción mediante tolerancias** y **roles claros de dirigir, gestionar y entregar**.
- Mire siempre más allá del cierre del proyecto buscando **traspaso operativo formal a un propietario de servicio designado**, **productos de preparación operativa**, **revisión de beneficios tras el lanzamiento frente a línea base** y **lecciones operativas alimentando la mejora continua**.
:::
