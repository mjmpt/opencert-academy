---
id: itil-l-4.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: es
title: "Actividades y métricas de la cadena de valor"
summary: "Explicar las métricas de la cadena de valor que demuestran flujo, resultado y mejora."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cuello de botella de 40 días en la concesión de hipotecas
Una entidad hipotecaria evalúa a cada departamento interno según su producción local: el personal de admisión cuenta solicitudes registradas, los analistas de riesgo cuentan expedientes revisados y los agentes telefónicos cuentan llamadas atendidas. Todos los equipos cumplen su objetivo mensual en verde, pero los compradores siguen esperando **40 días naturales** por una oferta hipotecaria, los expedientes incompletos rebotan una y otra vez entre equipos y los solicitantes abandonan sus peticiones tras semanas de silencio. Medir correctamente una cadena de valor requiere **métricas de flujo de extremo a extremo, calidad, resultado, coste y experiencia leídas en pares equilibrados**.
:::

## Por qué las métricas de flujo de extremo a extremo revelan lo que ocultan los KPI locales

Sumar los tiempos locales de procesamiento casi siempre oculta el verdadero cuello de botella en el trabajo intelectual: el **tiempo de espera entre traspasos** suele superar con creces al tiempo activo de trabajo dentro de cada equipo.

| Familia de métricas | Métrica específica | Qué mide | Señal en la entidad hipotecaria |
|---|---|---|---|
| **Flujo** | **Tiempo de flujo integral** y **demora en traspasos** | Total de días transcurridos desde la entrada de la solicitud hasta la oferta, separando la espera en cola del trabajo activo | 40 días transcurridos, de los cuales 31 días corresponden a esperas entre equipos |
| **Calidad** | **Exactitud a la primera** | Porcentaje de expedientes que superan cada traspaso con limpieza, sin rebotes ni retrabajo | Alta tasa de devolución por faltas de justificantes de ingresos detectadas solo en riesgos |
| **Resultado y coste** | **Tasa de finalización** y **coste por oferta exitosa** | Coste total real (incluidas llamadas de seguimiento y retrabajo) dividido por ofertas completadas | Un procesamiento económico por paso oculta un enorme esfuerzo desperdiciado en expedientes fallidos o abandonados |
| **Experiencia** | **Tasa de abandono** y **quejas por silencio** | Evidencia conductual de cómo viven realmente la espera los solicitantes | Los solicitantes desisten en silencio durante vacíos de información de 14 días en análisis de riesgos |

## Conectar las medidas de equipo hacia arriba mediante árboles de métricas

Una métrica de actividad aislada (como "llamadas atendidas por hora") invita a manipular el indicador: los agentes despachan con prisa al solicitante sin resolver su duda, elevando el volumen de llamadas mientras aumentan las rellamadas y el abandono.

Construya un **árbol de métricas** que trace cada indicador de equipo directamente hacia arriba hasta un resultado del consumidor:
- La calidad de entrada del equipo (precisión de la lista de control de admisión) reduce los rebotes desde análisis de riesgos, lo que acorta el tiempo de flujo integral, eleva las **ofertas hipotecarias puntuales** y rebaja el **coste por oferta exitosa**.
- Las notificaciones claras de hitos desde análisis de riesgos hacia los solicitantes eliminan los silencios de 14 días, reducen las llamadas repetidas de consulta y evitan abandonos a mitad de solicitud.
- Si una métrica de equipo propuesta no puede conectarse lógicamente hacia arriba con un resultado del consumidor, mide movimiento, no valor.

Observe por qué sustituir "llamadas atendidas por hora" por un árbol de métricas cambia de inmediato la conducta diaria en los equipos. Cuando el personal de admisión sabe que su métrica compartida conecta con la **tasa de aprobación a la primera en riesgos**, detecta los justificantes de ingresos que faltan antes de pasar el expediente, en lugar de empujar carpetas incompletas al otro lado de la mesa para cumplir una cuota diaria de registros.

## Revisar siempre las métricas en pares equilibrados con responsables designados

Los indicadores únicos estrella distorsionan inevitablemente el comportamiento. Una gobernanza madura revisa **pares compensatorios** juntos con una cadencia fija y una persona responsable designada por cada métrica:
- **Velocidad** emparejada con **calidad** (tiempo de flujo integral junto a exactitud a la primera).
- **Coste** emparejado con **resultado** (gasto por paso de proceso junto a coste total por oferta exitosa).
- **Capacidad de proceso** emparejada con **experiencia** (expedientes tramitados junto a abandono de solicitantes y llamadas repetidas de estado).

Al revisar la traza hipotecaria mensual, financie primero la corrección de la **mayor espera en traspaso o bucle de retrabajo**, en lugar de contratar personal extra en un equipo local ya veloz. Incorporar cuatro analistas de riesgos adicionales cuando 31 de los 40 días se consumen esperando en colas de admisión y rebotes aporta una mejora casi nula al consumidor mientras encarece cada oferta completada.

```text
Cuadro de mando equilibrado de la cadena de valor hipotecaria (revisión mensual):
- Flujo: días de extremo a extremo (objetivo <= 15d) | proporción de espera en traspasos (objetivo < 35%)
- Calidad: recepción correcta al primer intento -> tasa de aprobación de evaluación crediticia (objetivo >= 90%)
- Resultado: coste por oferta completada (incluye retrabajo y llamadas de seguimiento)
- Experiencia: tasa de abandono de solicitudes y periodos sin actualizaciones > 3 días hábiles
```

### Auditar el cuadro de mando hipotecario en la revisión mensual de la cadena de valor

Durante la revisión mensual de la cadena de valor, la persona propietaria del flujo hipotecario verifica tres vínculos operativos en lugar de celebrar casillas verdes aisladas por departamento:
1. **Descomposición espera frente a trabajo**: tome una muestra de veinte ofertas cerradas y separe las horas activas de tramitación de los días en cola entre admisión, riesgos y cierre legal. Cualquier cola que supere el 35 % del tiempo total transcurrido recibe prioridad inmediata.
2. **Contabilidad del coste de retrabajo**: incluya las horas del centro de llamadas reclamando documentación y las revisiones repetidas de expedientes devueltos dentro del **coste por oferta completada**, de modo que métricas baratas por paso no oculten el desperdicio aguas abajo.
3. **Propiedad de la acción**: confirme que cada par compensatorio en rojo o ámbar cuenta con una persona responsable designada, un experimento financiado y una fecha objetivo, en lugar de quedar como mero comentario pasivo.

### Frenar la manipulación de métricas entre admisión, riesgos y agentes telefónicos

Observe qué ocurre cuando la dirección implanta pares de métricas equilibrados en toda la cadena de valor hipotecaria:
- Antes, los agentes telefónicos cortaban las llamadas rápido para cumplir una cuota de "tiempo medio de atención", haciendo que los clientes inquietos llamaran tres veces la misma semana. Emparejar el volumen de llamadas con la **tasa de rellamadas de estado** y los **vacíos sin actualización superiores a 3 días hábiles** premia de inmediato dar respuestas completas y tranquilizadoras en la primera llamada.
- Antes, admisión pasaba solicitudes incompletas para cumplir cuotas diarias de registro, inundando a riesgos con carpetas inutilizables. Emparejar el volumen de admisión con la **tasa de aprobación a la primera** desplaza el esfuerzo hacia detectar documentos faltantes en la entrada, recortando la espera total del solicitante de 40 días hacia el objetivo de 15 días sin contratar más analistas de riesgos.
- Antes, riesgos solo medía "expedientes tocados al día", ocultando las devoluciones. Emparejar el recuento de revisiones con el **coste por oferta completada** expone el coste del retrabajo y mantiene cada paso orientado a ofertas hipotecarias cerradas y exactas.

En cada caso, asignar un único propietario designado por métrica impide que los cuadros equilibrados se conviertan en gráficos sin responsable. Cuando la **tasa de aprobación a la primera** cae por debajo del 90 %, el responsable de admisión asume probar un aviso de comprobación más claro antes de la siguiente revisión mensual, en vez de discutir sobre la rapidez de riesgos.

### Diferenciar opciones similares del examen en itil-4.4b

Las preguntas de examen sobre métricas de la cadena de valor evalúan si usted detecta KPI locales engañosos y diseña una gobernanza de flujo equilibrada:
- Prefiera el **tiempo de flujo integral transcurrido** (separando la espera en cola del trabajo activo) y la **exactitud a la primera** frente a la suma de estimaciones internas de procesamiento por equipo.
- Descarte objetivos de métrica única (como llamadas por hora, tickets cerrados o solicitudes registradas) en favor de **pares equilibrados** que combinen velocidad, calidad, coste por resultado y experiencia del consumidor.
- Trace los KPI locales hacia arriba mediante un **árbol de métricas** hasta los resultados del consumidor e invierta en la **restricción medida de cola o retrabajo**, no en un paso local ya veloz.

:::predict Anticipe antes de comprobar: análisis de riesgos contrata a cuatro analistas adicionales y reduce su revisión interna activa de 2 días a 1 día, pero el plazo total hipotecario apenas baja de 40 días a 39 días. ¿Qué métrica habría evitado financiar el cuello de botella equivocado?
**El tiempo de flujo integral desglosado por demora en traspasos y tasa de retrabajo.** Como más de 30 días se consumían esperando en colas de traspaso y devolviendo expedientes incompletos entre admisión y riesgos, añadir capacidad a un paso local de 2 días apenas redujo la espera de 40 días del consumidor.
:::

:::warning Trampas de diseño de métricas en cadenas de valor
- **Sumar tiempos locales de tarea como velocidad total**: la espera en cola entre departamentos desaparece salvo que mida el tiempo real transcurrido.
- **Dirigir mediante un único KPI titular**: cualquier cifra única sin contrapeso acaba manipulándose a costa de la calidad, el coste o la confianza del usuario.
- **Financiar contrataciones locales antes de mapear traspasos**: añadir plantilla en un paso que no es cuello de botella eleva el coste sin acelerar resultados para el consumidor.
- **Revisar métricas sin propietarios designados ni disparadores de acción**: los gráficos sin responsable se vuelven comentario mensual en lugar de motor de mejora.
:::

:::exam-lens Puntos de decisión del objetivo itil-4.4 sobre métricas de ITIL Foundation (Version 5)
- Mida el **tiempo de flujo integral**, la **demora en traspasos** y la **exactitud a la primera** para sacar a la luz colas y retrabajo ocultos.
- Empareje siempre **capacidad/velocidad** con **calidad, resultado, coste por resultado exitoso y experiencia** para evitar la manipulación de indicadores.
- Trace los KPI locales de equipo hacia arriba mediante un **árbol de métricas** hasta resultados del consumidor y asigne **propietarios designados** a cada métrica.
:::
