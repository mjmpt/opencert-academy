---
id: itil-l-4.6
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.6]
lang: es
title: "El modelo de mejora continua"
summary: "Explicar el modelo de mejora continua y su papel en todo el sistema de valor."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["continual improvement model's step-by-step approach", "Continual improvement"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ciclo de fallos recurrentes en un operador minorista de telecomunicaciones
Un operador minorista de telecomunicaciones lanza cada otoño una gran campaña puntual de "excelencia del servicio". Los equipos corren para parchear la queja ejecutiva más ruidosa, declaran victoria el día de la puesta en marcha y se disuelven. Seis meses después regresan exactamente los mismos fallos de pago y aprovisionamiento porque nadie midió una línea base inicial, nadie comprobó si las métricas en vivo mejoraron de verdad y nadie asumió sostener el avance. Sustituir campañas anuales por **mejora continua** permanente exige aplicar el **modelo de mejora continua de ITIL** como un bucle cerrado y repetible en todo el sistema de valor.
:::

## Recorrer los siete pasos del modelo de mejora continua

El **modelo de mejora continua de ITIL** ofrece una secuencia estructurada y repetible que escala desde corregir una sola cola de mesa de servicio hasta una transformación empresarial:

```oca-walkthrough
{
  "id": "itil-l-4-6-ci-model",
  "mode": "flow",
  "platform": "ITIL (Version 5) Continual Improvement Model",
  "title": "El ciclo de siete pasos de mejora continua desde la visión hasta mantener el impulso",
  "caption": "La mejora parte de una visión estratégica y una línea base honesta, verifica avances reales frente a metas y fija los logros en los hábitos diarios antes de iniciar el ciclo siguiente.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "vis", "role": "Paso 1", "label": "¿Cuál es la visión?" },
    { "id": "now", "role": "Paso 2", "label": "¿Dónde estamos ahora?" },
    { "id": "tgt", "role": "Paso 3", "label": "¿Dónde queremos estar?" },
    { "id": "plan", "role": "Pasos 4-5", "label": "Planificar y actuar" },
    { "id": "chk", "role": "Pasos 6-7", "label": "Verificar y sostener" }
  ],
  "edges": [
    { "from": "vis", "to": "now", "label": "alinear metas" },
    { "from": "now", "to": "tgt", "label": "brecha base" },
    { "from": "tgt", "to": "plan", "label": "acciones con dueño" },
    { "from": "plan", "to": "chk", "label": "control vivo -> repetir" }
  ],
  "steps": [
    {
      "label": "1. Aclarar la intención estratégica (¿Cuál es la visión?)",
      "note": "Vincule la mejora directamente con la visión, misión, objetivos y valor para las partes interesadas, de modo que los ajustes locales no perjudiquen la estrategia general.",
      "activeNodes": ["vis"],
      "states": { "vis": "Visión alineada" },
      "badge": "Evita perseguir a ciegas la queja más ruidosa"
    },
    {
      "label": "2. Medir una línea base honesta (¿Dónde estamos ahora?)",
      "note": "Realice evaluaciones objetivas de línea base sobre resultados, coste, riesgo y experiencia actuales antes de cambiar nada; sin línea base no es posible demostrar avance.",
      "activeNodes": ["vis", "now"],
      "activeEdge": "vis->now",
      "states": { "now": "Línea base registrada" },
      "badge": "Sin línea base las opiniones no prueban mejora"
    },
    {
      "label": "3. Fijar estados objetivo medibles (¿Dónde queremos estar?)",
      "note": "Defina objetivos concretos y medibles (CSF y KPI) junto con un horizonte temporal realista que represente una mejora genuina de valor.",
      "activeNodes": ["now", "tgt"],
      "activeEdge": "now->tgt",
      "states": { "tgt": "Meta medible" },
      "badge": "Las metas son hipótesis explícitas para comprobar"
    },
    {
      "label": "4. Construir el plan y actuar (Pasos 4 y 5)",
      "note": "Priorice acciones concretas con propietarios designados y financiación, y ejecútelas iterativamente a través de prácticas normales de gobernanza y cambio.",
      "activeNodes": ["tgt", "plan"],
      "activeEdge": "tgt->plan",
      "states": { "plan": "Ejecución iterativa" },
      "badge": "La fecha de lanzamiento por sí sola no prueba mejora"
    },
    {
      "label": "5. Verificar resultados y mantener el impulso (Pasos 6 y 7)",
      "note": "Compare las métricas en vivo tras el cambio frente a la línea base (¿Llegamos allí?). Consolide avances verificados en procedimientos diarios o ajuste metas y acciones alimentando el siguiente ciclo (¿Cómo mantenemos el impulso?).",
      "activeNodes": ["plan", "chk"],
      "activeEdge": "plan->chk",
      "states": { "chk": "Verificado y sostenido" },
      "badge": "Cierra el ciclo para que no vuelvan viejos fallos"
    }
  ]
}
```

## Por qué importan la disciplina de línea base y la verificación honesta de metas

Dos puntos de control separan la mejora continua real del teatro anual de mejoras:

| Punto de control del modelo | Qué hacen los equipos disciplinados | Qué se rompe al omitirlo |
|---|---|---|
| **Paso 2: Línea base (`¿Dónde estamos ahora?`)** | Capturan métricas actuales fechadas y verificables (tiempo de restauración, tasa de defectos, quejas de clientes, coste) | Los equipos discuten sin fin tras el lanzamiento sobre si el desempeño mejoró realmente |
| **Paso 6: Verificar (`¿Llegamos allí?`)** | Miden el desempeño en producción tras el periodo de estabilización y comparan objetivamente con la línea base y la meta | Los equipos celebran la puesta en producción mientras los fallos al cliente continúan igual |
| **Paso 7: Impulso (`¿Cómo mantenemos el impulso?`)** | Integran los cambios verificados en procedimientos estándar, comparten logros y registran brechas pendientes en el **registro de mejora continua (CIR)** | Los viejos hábitos regresan en seis meses en cuanto se disuelve el equipo del proyecto |

En ocasiones el **Paso 6 (`¿Llegamos allí?`)** revela que la meta original era poco realista o quedó superada por nuevas condiciones del mercado. Revisar la meta de forma explícita con evidencia documentada constituye adaptación disciplinada, mientras que mover el listón en silencio sin registrar la comparación incumple el modelo.

### Recorrer los siete pasos con el fallo de pago del operador de telecomunicaciones

Para sustituir las campañas urgentes de otoño por progreso constante, la persona propietaria del servicio minorista de telecomunicaciones pasa un problema concreto, los fallos repetidos en cobro y aprovisionamiento de SIM, por cada paso del modelo de mejora continua:
1. **¿Cuál es la visión?**: alinear con la estrategia minorista de pedidos en autoservicio fiables para que los clientes activen sus tarjetas SIM sin saturar las líneas de soporte.
2. **¿Dónde estamos ahora?**: medir dos semanas de telemetría en vivo antes de tocar código: 11,4 % de tasa de fallo en cobro, 38 % de demoras de aprovisionamiento superiores a dos horas y 620 llamadas semanales de soporte debidas a códigos de error ambiguos.
3. **¿Dónde queremos estar?**: fijar una meta medible a 90 días: bajar los fallos de cobro por debajo del 3 %, mantener el aprovisionamiento en menos de 15 minutos para el 98 % de los pedidos y reducir a la mitad las llamadas de soporte sin elevar el riesgo de fraude.
4. **¿Cómo llegamos allí?**: priorizar tres acciones concretas en el **registro de mejora continua (CIR)** (corregir la validación de direcciones, aclarar los errores de reintento de pago y automatizar alertas de estado de aprovisionamiento), cada una con propietario designado y ventana de cambio.
5. **Actuar**: desplegar las tres correcciones de forma iterativa mediante ventanas estándar de habilitación del cambio, muestreando registros de errores tras cada entrega en lugar de esperar a un gran despliegue de otoño.
6. **¿Llegamos allí?**: medir el tráfico en vivo durante cuatro semanas tras el cambio. Los fallos de cobro bajan al 2,7 % y las llamadas de aprovisionamiento caen un 54 %, demostrando la mejora frente a la línea base fechada del Paso 2.
7. **¿Cómo mantenemos el impulso?**: actualizar la guía operativa de soporte de cobro y las pruebas automatizadas de regresión, compartir el resultado verificado con operaciones minoristas y promover el siguiente elemento de mayor impacto del CIR (fricción en la verificación de cambio de SIM).

## La mejora continua opera en todo el sistema de valor

La mejora continua no es un equipo aislado. Cada componente del sistema de valor de ITIL (gobernanza, actividades de la cadena de valor, prácticas de gestión y servicios) aporta evidencia a un **registro de mejora continua (CIR)** priorizado con propietarios designados y cadencia de revisión, garantizando avance incremental constante en lugar de estallidos esporádicos de crisis.

Para evitar que el **CIR** se convierta en una lista olvidada de deseos, realice una breve revisión quincenal comprobando tres preguntas sencillas:
- ¿Qué elementos activos del CIR avanzaron en este ciclo hacia su meta medible del Paso 3?
- ¿Qué cambios completados necesitan aún verificación del Paso 6 frente a su línea base del Paso 2 antes de cerrarse?
- ¿Qué tendencias emergentes de incidentes, hallazgos de auditoría o quejas de clientes merecen añadirse como nuevos elementos ordenados en el CIR?

### Evitar el regreso de las "campañas de mejora" de otoño

¿Por qué se desvanecen en seis meses las campañas episódicas de mejora? Porque los grupos temporales eluden la propiedad operativa normal, nunca actualizan las guías estándar y se disuelven justo después del día de lanzamiento. En cambio, consolidar el Paso 7 (**¿Cómo mantenemos el impulso?**) exige arraigar tres hábitos permanentes en la operación diaria:
1. **Estandarizar los cambios verificados en los procedimientos diarios**: cuando los fallos de cobro caen al 2,7 %, actualice las pruebas automatizadas de regresión CI/CD, los guiones de soporte y las reglas de validación con proveedores para que futuras entregas de código no reintroduzcan el antiguo fallo de validación de direcciones.
2. **Publicar abiertamente la evidencia antes y después**: compartir la línea base del Paso 2 junto al descenso verificado de llamadas en el Paso 6 genera credibilidad ante la dirección y anima al personal de primera línea a aportar ideas prácticas al CIR.
3. **Retirar con honestidad los elementos caducos del CIR**: si cambian las prioridades del mercado o una mejora resulta ineficaz en el Paso 6, cierre o redefina la entrada con justificación registrada en lugar de dejar elementos obsoletos atascando el registro.

### Conectar la mejora continua con las prácticas diarias de servicio

Advierta que la mejora continua nunca funciona como un taller trimestral desconectado. La gestión de incidentes aporta recuentos de fallos recurrentes, la gestión de problemas aporta tendencias de causa raíz, la habilitación del cambio aporta ventanas seguras de despliegue y la gestión de niveles de servicio aporta retroalimentación sobre la experiencia del consumidor. Juntas, esas entradas mantienen el **registro de mejora continua** anclado en evidencia operativa viva en lugar de conjeturas ejecutivas.

:::predict Anticipe antes de comprobar: un equipo de telecomunicaciones omite medir las tasas base de error de aprovisionamiento para ahorrar dos semanas, despliega una nueva pantalla de pedidos y declara una "gran mejora" porque el personal de tienda siente que el nuevo formulario parece más limpio. ¿Qué dos pasos del modelo de mejora continua se incumplieron?
**El Paso 2 (`¿Dónde estamos ahora?`, evaluación de línea base)** y el **Paso 6 (`¿Llegamos allí?`, verificación objetiva tras el cambio frente a la línea base y la meta).** Las impresiones subjetivas el día del lanzamiento no pueden demostrar una mejora medible sin evidencia comparativa de antes y después.
:::

:::exam-lens Puntos de decisión del objetivo itil-4.6 de ITIL Foundation (Version 5)
- Conozca los **siete pasos** del modelo de mejora continua en orden exacto:
  1. *¿Cuál es la visión?*
  2. *¿Dónde estamos ahora?*
  3. *¿Dónde queremos estar?*
  4. *¿Cómo llegamos allí?*
  5. *Actuar*
  6. *¿Llegamos allí?*
  7. *¿Cómo mantenemos el impulso?*
- Exija **evidencia de línea base** antes de los cambios y **comparación verificada de resultados en vivo** después de los cambios en lugar de celebraciones de lanzamiento.
- Emplee un **registro de mejora continua (CIR)** mantenido con propietarios designados y ritmo periódico de revisión para sostener los logros en todo el sistema de valor.

### Diferenciar opciones similares del examen en itil-4.6

Las preguntas de examen sobre el modelo de mejora continua evalúan el orden exacto de los pasos y la disciplina de la evidencia:
- Descarte opciones que salten directamente de una queja a la solución (`Actuar`) sin aclarar el encaje estratégico (**Paso 1**) ni medir una **línea base** objetiva (**Paso 2**).
- Descarte opciones que declaren completada la mejora el día de la puesta en producción o por impresiones subjetivas; exija medición posterior frente a la línea base inicial (**Paso 6: ¿Llegamos allí?**).
- Prefiera opciones que integren las mejoras verificadas en los estándares diarios y alimenten el siguiente ciclo mediante un **registro de mejora continua** priorizado (**Paso 7: ¿Cómo mantenemos el impulso?**).
:::
