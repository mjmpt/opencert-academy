---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: es
title: "Planificar y gestionar finanzas: controlar gastos y pronosticar"
summary: "Monitoree desviaciones financieras, trabaje con gobernanza y pronostique el costo final con valor ganado."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario del proyecto
Dieciocho meses después de iniciar el proyecto del laboratorio, el informe mensual muestra problemas. El trabajo previsto en este periodo debía costar 100000, ganó realmente un valor de 85000 y se gastaron 95000. El presupuesto total al completar es 400000 para el alcance medido. Se materializó el riesgo de suelo y variaron los precios de equipos. El comité financiero pregunta si el proyecto necesita más fondos, quién los libera y si el desempeño se recuperará o debe pronosticarse con honestidad. El gerente debe monitorear la desviación mediante gobernanza, gestionar reservas según sus reglas y presentar un pronóstico accionable.
:::

## Control de gastos y pronóstico de finalización

### El análisis de desviaciones separa efectos de costo, cronograma y alcance

**El análisis de desviaciones separa efectos de costo, cronograma y alcance**: monitorear desviaciones financieras comienza descomponiendo sus causas. La desviación de costo compara valor ganado con costo real: 85000 ganado menos 95000 gastado da menos 10000, es decir, el trabajo realizado costó más de lo ganado. La desviación de cronograma compara ganado con planificado: 85000 menos 100000 da menos 15000, menos trabajo completado del previsto. Ambas cuentan historias distintas. Sobregasto con avance completo sugiere problemas de precio o eficiencia; menor gasto con bajo avance sugiere retraso. Aquí ambas son negativas: el problema de suelo frenó la obra y encareció el trabajo, exigiendo respuestas distintas para costo y cronograma.

Evalúe el análisis comprobando si las desviaciones de costo y cronograma se calculan por separado nombrando sus causas.

### Los índices convierten desviaciones en señales comparables

**Los índices convierten desviaciones en señales comparables**: el índice de desempeño de costo divide valor ganado por costo real: 85000 entre 95000 iguala 0.895, ganando cerca de 0.89 por cada unidad gastada. El índice de desempeño de cronograma divide ganado por planificado: 85000 entre 100000 iguala 0.850. Índices menores que uno confirman el problema en formato comparable entre periodos. La tendencia importa tanto como el nivel: tres meses de CPI cercano a 0.89 establecen un patrón improbable de corregirse solo, justificando pronosticar con eficiencia actual. Gobernanza recibe los índices junto a las causas detrás de ellos.

Evalúe el informe de índices comprobando si CPI y SPI se calculan, grafican en tendencia y explican con causas.

### El pronóstico aplica honestamente el desempeño al trabajo restante

**El pronóstico aplica honestamente el desempeño al trabajo restante**: estimar el costo final proyecta la eficiencia actual al trabajo restante. La estimación al completar (EAC) por índice de costo es BAC dividido por CPI: 400000 entre (85000/95000) da aproximadamente 447059. La estimación para completar (ETC) es EAC menos el gasto a la fecha: 447059 menos 95000 son unos 352059. La desviación al completar (VAC) es 400000 menos 447059, cerca de menos 47059, el sobrecosto proyectado a eficiencia actual. El pronóstico declara claramente su supuesto: el trabajo futuro sigue al CPI observado. Si el riesgo de suelo terminó y el trabajo restante tiene otro perfil, construya un ETC ascendente documentado y calcule EAC como costo real más ese ETC. Valore alcance restante aceptado, órdenes abiertas, ajustes, pruebas y cierre. Compare ambos métodos y explique cuál representa mejor el trabajo restante. Todo cambio de línea base sigue exigiendo aprobación por control de cambios.

Evalúe el pronóstico comprobando si EAC, ETC y VAC se calculan declarando el supuesto de eficiencia.

### Reservas y gobernanza convierten pronósticos en decisiones

**Reservas y gobernanza convierten pronósticos en decisiones**: monitoreado por gobernanza, el pronóstico activa decisiones de reserva según las reglas. El riesgo valorado de suelo usa contingencia retenida para ese fin, liberada por la junta del proyecto con registro de desviación adjunto. El sobrecosto restante más allá de la contingencia pasa al comité financiero como decisión de reserva de gestión, reducción de alcance o refinanciamiento. El gerente presenta juntos índices, pronóstico, saldos de reserva y opciones valoradas. El control financiero concluye en una decisión gobernada y no en un gráfico rojo sin consecuencias.

Evalúe el cierre comprobando si liberaciones de reserva y decisiones de financiamiento se registran contra el pronóstico que las motivó.

## Interpretación de desviaciones con valor ganado

Presente al comité financiero desviación, índices, pronóstico y decisión de reserva del laboratorio.

1. Calcule desviaciones de costo y cronograma por separado para el periodo y nombre las causas compuestas.
2. Calcule CPI y SPI, trace su tendencia de tres meses y adjunte causas al paquete del comité.
3. Pronostique EAC, ETC y VAC con eficiencia actual declarando el supuesto en el documento.
4. Presente saldos de contingencia y reserva de gestión con sus reglas de liberación junto al pronóstico.
5. Ofrezca opciones gobernadas: liberar reservas, reducir alcance, resecuenciar por eficiencia o refinanciar, todas valoradas.
6. Registre la decisión del comité y actualice la línea base y el plan de seguimiento.

```text
paquete comité financiero (extracto, mes 18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
decisión solicitada: liberar contingencia por riesgo de suelo, decisión del comité sobre residual
```

El paquete ofrece aritmética auditable en minutos. Separar desviaciones muestra al problema de suelo frenando y encareciendo a la vez, orientando remediación real. El pronóstico a eficiencia demostrada sigue siendo honesto mientras permite al comité evaluar si el riesgo restante justifica otro supuesto. Los saldos de reserva junto al pronóstico convierten la reunión en gobernanza: contingencia para el riesgo valorado materializado y decisión del comité para el resto.

| Señal | Valor | Significado |
|---|---|---|
| Desviación de costo | -10000 | Ganado menor que gastado |
| CPI | 0.895 | Menor que 1, costo ineficiente |
| Sobrecosto proyectado | Cerca de 47059 | VAC a eficiencia actual |

## Errores frecuentes que conviene evitar

- **Un solo número rojo mezclado.** Una desviación sin desagregar oculta si debe corregir costo, cronograma o ambos.
- **Promediar tendencias.** Un índice de un solo mes sin tendencia invita a pronósticos basados en esperanza.
- **Pronosticar a eficiencia planificada.** Suponer recuperación instantánea subestima el sobrecosto hasta agotar reservas.
- **Gastar reservas informalmente.** Liberaciones sin registro de gobernanza destruyen la lógica de reservas.
- **Informar sin decisión.** Gráficos rojos sin opciones hacen perder tiempo al comité.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Ciclo de seguimiento de valor ganado y pronóstico de costos",
  "caption": "Comparación del desempeño planificado, ganado y real para pronosticar el costo total del proyecto.",
  "trademark": "Simulación de escenario ilustrativa basada en el Esquema de Contenido del Examen PMP (actualización de julio de 2026). PMP y PMI son marcas registradas de Project Management Institute, Inc. OpenCert Academy no está afiliada ni respaldada por PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Línea base de costo",
      "sub": "PV y BAC"
    },
    {
      "id": "ev",
      "label": "Medir trabajo",
      "sub": "EV frente a AC"
    },
    {
      "id": "var",
      "label": "Índices de desviación",
      "sub": "CPI y SPI"
    },
    {
      "id": "fc",
      "label": "Pronosticar y actuar",
      "sub": "EAC, VAC y cambios"
    }
  ],
  "steps": [
    {
      "label": "1. Línea base presupuestaria",
      "note": "Rastree el Valor Planificado (PV) distribuido en el tiempo cuya suma equivale al Presupuesto al Completar (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Capturar reales",
      "note": "Compare el Valor Ganado (EV del trabajo completado) contra el Costo Real (AC) pagado.",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Analizar índices",
      "note": "CPI = EV/AC (< 1 indica sobre presupuesto); SPI = EV/PV (< 1 indica atraso de cronograma).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Volver a pronosticar",
      "note": "Calcule la Estimación al Completar (EAC) y proponga acciones correctivas antes de agotar reservas.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict A mitad de proyecto, `EV = $400k`, `AC = $500k` y `PV = $400k`. ¿Qué indican `CPI` y `SPI`?
`CPI = EV / AC = 0.80` (sobre presupuesto: se gana \$0.80 de valor por cada \$1.00 gastado) y `SPI = EV / PV = 1.00` (en cronograma). Concentre la acción correctiva en eficiencia de costos y recalcule de inmediato la **EAC**.
:::

:::warning No suponga que los sobrecostos tempranos se corrigen solos
Un CPI acumulado bajo es una señal de alerta, no una regla universal sobre cuándo se recuperará el desempeño. Artículos de la biblioteca del PMI comentan observaciones históricas sobre la estabilización del CPI acumulado, pero no garantizan que este laboratorio siga ese patrón. Compare varios periodos consistentes, verifique la fecha de corte e inspeccione el trabajo restante antes de elegir un pronóstico. Una factura única de excavación puede afectar un periodo; ineficiencia laboral repetida en paquetes comparables apunta a otra conclusión.
:::

### Combinación del valor ganado con la realidad operativa

Métricas cuantitativas como `CPI`, `SPI` y `EAC` señalan desviaciones con rapidez, pero los números solos nunca explican la causa raíz. Combine tendencias de desviación con aportes del equipo, estado de proveedores y registros de alcance para que las intervenciones corrijan cuellos de botella reales en lugar de ocultar síntomas.

Al evaluar opciones en un escenario, identifique primero si el equipo opera en entorno predictivo, adaptativo o híbrido y qué umbral de gobernanza aplica. Luego compare cada acción candidata contra líneas base documentadas, acuerdos con partes interesadas y evidencia verificada para elegir el paso proactivo y ético que protege el valor. Documente decisión, propietario responsable y fecha de seguimiento en el artefacto correspondiente del proyecto.

:::exam-lens Lo que evalúa el ECO de julio de 2026
- Descomponer desviaciones en efectos de costo y cronograma con sus causas.
- Calcular y seguir la tendencia de CPI y SPI con explicaciones para gobernanza.
- Pronosticar EAC, ETC y VAC sobre supuestos de eficiencia declarados.
- Enrutar liberaciones de reserva y decisiones de financiamiento por gobernanza con registros.
:::

## Notas sobre las fuentes

La [visión general de valor ganado del PMI](https://www.pmi.org/blog/earned-value-management) define las medidas comunes y presenta EAC como proyección a eficiencia actual. El [artículo de práctica de valor ganado del PMI](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) aborda medición del avance, supuestos de pronóstico y observaciones históricas del CPI. Trate esas observaciones históricas como contexto para investigar, no como garantía para este proyecto.
