---
id: pmp-l-prc-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: es
title: "Planificar y optimizar la calidad: requisitos y procesos"
summary: "Recopile requisitos de calidad, planifique procesos y herramientas, y ejecute el plan de calidad."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario del proyecto
Un proveedor de dispositivos médicos lanza un tablero de informes alimentado por instrumentos de laboratorio. A los hospitales les importan sobre todo las banderas de precisión de resultados y las pistas de auditoría. A los reguladores les importan los registros de calibración y el historial de cambios. A los médicos les importa el tiempo de respuesta desde la muestra hasta el informe legible. La primera entrega supera pruebas funcionales, pero dos hospitales la rechazan: las banderas usan una convención de color errónea y la pista de auditoría no reconstruye quién modificó un resultado. El líder de calidad debe recopilar requisitos por parte interesada, planificar procesos y herramientas que detecten estas fallas antes de la aceptación hospitalaria y ejecutar el plan como sistema vivo y no como fase final de pruebas.
:::

## Requisitos de calidad y procesos adecuados al propósito

### Los requisitos de calidad se recogen por separado de cada parte interesada

**Los requisitos de calidad se recogen por separado de cada parte interesada**: los requisitos de calidad definen las características que debe cumplir un entregable y las normas aplicables, recopilados por grupo porque cada uno evalúa atributos distintos. Los hospitales exigen banderas de precisión en su convención de color y pistas de auditoría completas. Los reguladores exigen trazabilidad de calibración y registros controlados de cambios. Los médicos exigen tiempos de respuesta dentro de minutos definidos. Unificar todo en una meta genérica de satisfacción habría ocultado cada causa de rechazo. Cada requisito registra fuente, norma o cláusula aplicable, medida y punto de aceptación, transformando la calidad de aspiración vaga en criterios ejecutables.

Evalúe los requisitos comprobando si cada uno registra fuente interesada, norma aplicable y criterio medible.

### La calidad se planifica en los procesos, no se prueba solo al final

**La calidad se planifica en los procesos, no se prueba solo al final**: planificar la calidad selecciona procesos y herramientas para prevenir defectos y detectarlos con eficiencia: revisiones de diseño para convenciones de color, verificación automatizada de pistas de auditoría, puertas de calibración ligadas a la versión y muestreo para tiempos de respuesta. Ambos fallos del tablero eran detectables pronto mediante proceso, a una fracción del costo del rechazo hospitalario. La prevención consume tiempo de análisis; la detección consume tiempo de ejecución; el fallo consume confianza hospitalaria y multas contractuales. El plan asigna esfuerzo donde baja el costo total de calidad.

Evalúe el plan comprobando si cada requisito importante se asigna a un proceso de prevención o detección antes del fin de construcción.

### Herramientas y técnicas coinciden con el modo de falla

**Herramientas y técnicas coinciden con el modo de falla**: las herramientas de calidad se eligen según la falla que atienden. Las hojas de verificación cuantifican errores de bandera por clínica. El análisis de causa y efecto estructura por qué falló la reconstrucción de auditoría. Los gráficos de control rastrean la variación del tiempo de respuesta por hora. Los diagramas de flujo muestran el camino de modificación para evidenciar el paso faltante. El líder documenta el porqué de cada elección: esta herramienta, para este requisito, generando esta evidencia en esta puerta. Sus salidas alimentan decisiones operativas concretas en lugar de archivarse.

Evalúe la selección comprobando si cada herramienta nombra un modo de falla y la decisión que informa su salida.

### Ejecutar el plan produce evidencia en las puertas

**Ejecutar el plan produce evidencia en las puertas**: ejecutar significa aplicar los procesos planificados y generar evidencia fechada en cada puerta: actas de revisión con acciones cerradas, pruebas de reconstrucción de auditoría y firmas de calibración ligadas a versiones. Las revisiones continuas durante la construcción detectan desviaciones pronto y las verificaciones regulatorias contrastan cláusulas vigentes. La reemisión del tablero supera la aceptación hospitalaria porque la evidencia llega con la versión y no como promesa. Cuando un hospital consulta una modificación meses después, la pista responde en minutos.

Evalúe la ejecución comprobando si existe evidencia de puerta por requisito, fechada y vinculada a la versión aprobada.

## Construcción de calidad integrada en lugar de inspección tardía

Planifique la calidad del tablero mediante requisitos por parte interesada, procesos, herramientas y evidencia de puerta.

1. Recopile requisitos de calidad por grupo interesado con fuente, norma, medida y punto de aceptación.
2. Mapee cada requisito a procesos de prevención y detección considerando el costo por etapa.
3. Seleccione herramientas por modo de falla y registre la decisión que informará su salida.
4. Integre evidencia de puerta al lanzamiento: revisiones cerradas, pruebas de reconstrucción y firmas de calibración.
5. Ejecute la revisión de banderas y la prueba de reconstrucción sobre la versión actual registrando hallazgos.
6. Reemita a los hospitales con el paquete de evidencia vinculado a la versión exacta para aceptación.

```text
evidencia de puerta del plan de calidad (extracto)
convención de banderas: revisión de diseño firmada, 2 fallos de color corregidos antes de construir
pista de auditoría: prueba de reconstrucción 40 de 40 modificaciones rastreadas, versión 2.1
calibración: registro de puerta por instrumento, lanzamiento bloqueado hasta completar
tiempo de respuesta: gráfico de control por hora, variación vinculada a dotación nocturna
aceptación: hospitales aceptan entrega con paquete de evidencia
```

La evidencia demuestra calidad ejecutada durante la construcción y no afirmada después. La revisión detectó el color en diseño, donde corregir cuesta horas y no un rechazo. La prueba de reconstrucción comprueba la auditoría con conteo y no con opinión. Vincular la evidencia a la versión 2.1 permite responder consultas futuras contra la compilación exacta.

| Requisito | Proceso | Evidencia de puerta |
|---|---|---|
| Convención de banderas | Revisión de diseño | Revisión firmada, fallos cerrados |
| Pista de auditoría | Prueba de reconstrucción | 40 de 40 rastreadas |
| Calibración | Puerta de lanzamiento | Firma por instrumento |

## Trampas prácticas durante la entrega

- **Calidad como prueba final.** Defectos detectables en diseño se vuelven rechazos hospitalarios al máximo costo.
- **Metas de calidad combinadas.** Un deseo único de satisfacción oculta criterios concretos que hacen fallar la aceptación.
- **Elegir herramientas por moda.** Gráficos sin modo de falla ni decisión se vuelven simples archivos.
- **Evidencia prometida para después.** Afirmaciones de puerta sin registros fechados ni versión colapsan ante la primera consulta.
- **Revisiones sin cierre.** Hallazgos registrados e ignorados enseñan que las puertas son teatro.

:::predict Un equipo detecta docenas de defectos críticos durante las pruebas finales de aceptación justo antes del arranque, retrasando el lanzamiento tres semanas. ¿Qué cambio de calidad evita repetirlo?
Pase de la **inspección tardía** a la **prevención integrada**: criterios claros de aceptación, pruebas automatizadas unitarias y de integración, revisiones entre pares, puertas de integración continua y auditorías continuas de calidad que confirmen que los procesos se cumplen.
:::

:::warning Grado no es calidad
Un **grado** bajo (un conjunto básico de funciones para usuarios de bajo presupuesto) es totalmente aceptable cuando se acuerda al inicio; una **calidad** baja (errores, caídas, requisitos incumplidos) nunca es aceptable en ningún nivel de grado.
:::

### Integración de la calidad en entregas iterativas

En proyectos ágiles e híbridos, mantenga explícita e innegociable la **Definición de Terminado** en cada sprint. Las comprobaciones automatizadas de regresión, revisiones entre pares, escaneos de seguridad y pruebas de accesibilidad detectan defectos mientras corregirlos sigue siendo barato.

### Convierta los dos hallazgos de rechazo hospitalario en puertas de lanzamiento

El líder de calidad debe convertir primero los rechazos en requisitos verificables de forma independiente. El requisito de banderas debe nombrar la convención aprobada de color, definir el significado de cada estado e identificar cualquier representación impresa o de accesibilidad que deba seguir siendo inequívoca. Médicos y representantes hospitalarios deben aprobar pantalla e informe de muestra antes de implementar. El requisito de auditoría debe definir qué modificaciones se registran, identidad del usuario, marca de tiempo, valor previo y quién consulta el historial. Las obligaciones regulatorias de calibración e historial permanecen como requisitos separados con fuente trazable.

Trace cada requisito hacia su proceso, prueba, propietario y evidencia. Una revisión de diseño comprueba los colores antes de programar. Una cuenta de prueba realiza una modificación controlada y verifica que la pista reconstruya actor, fecha, valor previo, nuevo valor y motivo. Las verificaciones de calibración usan el registro vigente de cada instrumento y bloquean la versión si falta alguno. El tiempo de respuesta se mide desde la muestra acordada hasta el informe legible con reglas fijadas antes. Si dos hospitales usan convenciones distintas, el líder resuelve el requisito con las partes interesadas en vez de adivinar.

El extracto ofrece una puerta útil: 40 de 40 modificaciones rastreadas en la versión 2.1 y registro de calibración por instrumento. Eso respalda la aceptación solo si las pruebas cubren los caminos exigidos y se vinculan a esa versión exacta. El líder conserva resultados aprobados y fallidos, revisor, fecha, compilación y desviaciones aprobadas para que otro revisor reproduzca la decisión.

Antes de reemitir, ejecute el conjunto acordado de aceptación con representantes hospitalarios o sus delegados autorizados. La puerta debe fallar si una bandera obligatoria está mal mapeada, si una modificación no se reconstruye o si falta evidencia de calibración. Un gráfico de control nocturno no exime un límite contractual individual; si el turno nocturno es la causa, asigne una acción y repita la medición tras corregir. La aceptación sigue a un paquete completo ligado a la compilación, no a una promesa posterior.

:::exam-lens Lo que evalúa el ECO de julio de 2026
- Recopilar requisitos de calidad por parte interesada con normas y criterios medibles.
- Planificar procesos de prevención y detección ajustados al costo de defectos por etapa.
- Seleccionar herramientas por modo de falla, vinculadas a la decisión que informan.
- Ejecutar con evidencia fechada de puerta ligada a la versión aprobada.
:::
