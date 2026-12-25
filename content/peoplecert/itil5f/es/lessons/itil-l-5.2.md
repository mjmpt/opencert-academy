---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: es
title: "Mapeo y gestión de flujos de valor"
summary: "Explicar el propósito del mapeo y la gestión, la relación entre ambos y los elementos de un mapa útil."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de esperas en camillas al alta hospitalaria
Tras un invierno de graves esperas en camillas de urgencias, un equipo hospitalario dibujó su flujo de alta de pacientes en una pizarra de sala mostrando doce casillas y tres flechas. Nadie registró los minutos reales de trabajo, los minutos de espera en cola, los responsables por paso ni la frecuencia con que farmacia devolvía los informes de alta a planta por falta de firmas de dosificación. Dos meses después la pizarra estaba obsoleta y los cuellos de botella se habían desplazado. Convertir un póster estático en un motor operativo exige combinar el **mapeo de flujos de valor** con la **gestión continua de flujos de valor**.
:::

## El mapeo diagnostica; la gestión sostiene

La relación entre el **mapeo de flujos de valor (VSM)** y la **gestión de flujos de valor** es directa y complementaria:
- El **mapeo de flujos de valor** genera visibilidad medida y de extremo a extremo del **estado actual** (dónde espera, rebota o se detiene el trabajo) y define un **estado futuro** respaldado por evidencia dirigido a la restricción real.
- La **gestión de flujos de valor** es la disciplina continua de gobernanza semanal o mensual que revisa métricas vivas de flujo, elimina bloqueos, sigue los cuellos de botella que migran y actualiza el mapa conforme cambian la demanda, el personal y el desempeño de proveedores.

Mapear una vez sin gestión continua deja a los equipos corrigiendo el cuello de botella del trimestre pasado mientras las esperas migran aguas abajo. En el alta hospitalaria, eliminar el 38 % de devoluciones de farmacia recorta drásticamente la cola farmacéutica, lo que deja al descubierto de inmediato que la coordinación externa de transporte sanitario, antes oculta tras las demoras de farmacia, se ha convertido en la nueva restricción vinculante que retiene las camas de urgencias. Solo la **gestión continua de flujos de valor** detecta ese desplazamiento en días en lugar de esperar a la crisis del próximo invierno.

### Recopilar evidencia real del estado actual sin frenar las plantas clínicas

Los equipos hospitalarios suelen resistirse al mapeo porque imaginan meses de consultores con cronómetro. En realidad, un mapeo eficaz toma una muestra de **20 a 30 altas completadas recientes** directamente de las marcas horarias de la historia clínica electrónica, farmacia y transporte, complementada con un recorrido de 45 minutos junto a una enfermera de planta, un farmacéutico y un coordinador de transporte. Muestrear altas reales en franjas pico (como mañanas de lunes y tardes de viernes) evita que los promedios tranquilos de domingo noche oculten las colas que retienen a los pacientes en urgencias.

```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Flujo de valor de alta hospitalaria: visibilizar esperas ocultas y bucles de retrabajo",
  "caption": "Separar el tiempo de trabajo del tiempo de espera en cola y el retrabajo por devoluciones revela la verdadera restricción del alta para que la gestión semanal corrija el paso exacto.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "trig", "role": "Desencadenante", "label": "Orden de alta" },
    { "id": "ward", "role": "Paso 1 (Planta)", "label": "Informe de alta" },
    { "id": "pharm", "role": "Paso 2 (Farmacia)", "label": "Dispensación médica" },
    { "id": "trans", "role": "Paso 3 (Proveedor)", "label": "Transporte sanitario" },
    { "id": "bed", "role": "Resultado", "label": "Cama liberada" }
  ],
  "edges": [
    { "from": "trig", "to": "ward", "label": "espera 25m" },
    { "from": "ward", "to": "pharm", "label": "38% devoluciones" },
    { "from": "pharm", "to": "trans", "label": "espera 95m" },
    { "from": "trans", "to": "bed", "label": "limpia y libre" }
  ],
  "steps": [
    {
      "label": "1. Anclar el mapa al desencadenante y al estado actual medido",
      "note": "Recorra 20 altas recientes usando marcas horarias reales del sistema en lugar de conjeturas. Registre por separado los minutos de trabajo activo y los minutos de espera en cola en cada paso.",
      "activeNodes": ["trig", "ward"],
      "activeEdge": "trig->ward",
      "states": { "trig": "Firma clínica", "ward": "Trabajo 15m / Espera 25m" },
      "badge": "Casillas sin tiempos medidos son opiniones, no un mapa"
    },
    {
      "label": "2. Exponer la restricción medida y el bucle de retrabajo",
      "note": "La medición revela que el 38 % de los informes de planta rebotan desde Farmacia por falta de firmas, rellenando colas y añadiendo más de 95 minutos de demora posterior.",
      "activeNodes": ["ward", "pharm"],
      "activeEdge": "ward->pharm",
      "states": { "pharm": "Bucle de retrabajo hallado" },
      "badge": "Corregir la completitud en planta recorta rápido colas en farmacia"
    },
    {
      "label": "3. Incluir proveedores externos y traspasos habilitadores",
      "note": "La programación externa de transporte sanitario se mapea con su propio responsable y tiempo de espera para que los cuellos de botella externos sigan visibles junto a las plantas internas.",
      "activeNodes": ["pharm", "trans"],
      "activeEdge": "pharm->trans",
      "states": { "trans": "SLA de proveedor medido" },
      "badge": "Dejar fuera a proveedores oculta esperas reales del consumidor"
    },
    {
      "label": "4. Gestionar semanalmente el estado futuro conforme migran las restricciones",
      "note": "La persona propietaria del flujo revisa semanalmente el tiempo total de flujo, la tasa de devoluciones y las camas liberadas, actualizando el mapa cuando el cuello de botella pasa de Farmacia a Transporte.",
      "activeNodes": ["trans", "bed"],
      "activeEdge": "trans->bed",
      "states": { "bed": "Revisión VSM semanal" },
      "badge": "El mapeo diagnostica una vez; la gestión mantiene la mejora"
    }
  ]
}
```

## Elementos esenciales de un mapa de flujo de valor útil para actuar

Un boceto de sala con casillas anónimas no puede orientar la inversión. Un mapa accionable registra seis elementos concretos vinculados a fuentes de datos fechadas:

| Elemento del mapa | Qué debe capturarse | Decisión que respalda |
|---|---|---|
| **Desencadenante y resultado** | Evento exacto de inicio (orden clínica de alta) y resultado para el consumidor (alta segura + cama liberada) | Define con limpieza los límites de extremo a extremo |
| **Pasos y propietarios designados** | Cada paso interno, paso habilitador y paso de proveedor externo con un propietario responsable | Muestra exactamente quién puede modificar un paso defectuoso |
| **Tiempo de trabajo frente a espera** | Minutos activos de proceso separados de los minutos de espera en cola (incluidas franjas pico, no solo promedios tranquilos) | Expone dónde se acumula realmente el tiempo de flujo transcurrido |
| **Traspasos y bucles de retrabajo** | Recuentos de devoluciones, porcentaje completo y exacto (`%C&A`) y motivos principales de rechazo | Señala dónde los datos faltantes rellenan colas anteriores |
| **Fuente de datos y fecha** | Fuente de registro del sistema y fecha del muestreo | Evita actuar sobre estimaciones caducadas de hace seis meses |
| **Métricas de resultado y flujo** | Tiempo total de flujo, capacidad (altas al día), tasa de retrabajo y salvaguarda de calidad (vigilancia de reingresos) | Verifica si los cambios de estado futuro mejoraron de verdad el valor |

## Diseñar el estado futuro desde la realidad medida

Diseñe el **estado futuro** atacando la mayor espera o bucle de retrabajo medido mediante cambios pequeños y reversibles (como una comprobación obligatoria de completitud en planta antes del traspaso a Farmacia), en lugar de lanzar un rediseño disruptivo de doce meses en todo el hospital. Designe a una persona **propietaria del flujo de valor** para vigilar si la restricción se desplaza hacia otro punto tras aterrizar la primera mejora.

### Dirigir la reunión semanal de gestión del flujo de valor en el hospital

Una vez entra en vigor el control de completitud en planta, la persona propietaria del flujo celebra una reunión breve semanal de 20 minutos con los responsables de Planta, Farmacia y Transporte Sanitario revisando cuatro cifras en un tablero compartido:

```text
Cuadro semanal de VSM de altas hospitalarias:
- Tiempo de flujo: orden de alta del profesional clínico -> cama liberada (línea base 265m -> actual 175m)
- Retrabajo (%C&A): unidad -> tasa de transferencia limpia a Farmacia (línea base 62% -> actual 91%)
- Espera desplazada: Farmacia -> espera de Transporte (sube a 95m durante el cambio de turno de 16:00)
- Salvaguarda de seguridad: tasa de reingreso no planificado a 7 días estable (sin altas prematuras)
```

Observe cómo la **salvaguarda de seguridad** (tasa de reingreso no planificado a 7 días) protege la calidad clínica frente a altas apresuradas solo para maquillar minutos de liberación de camas. Al mismo tiempo, vigilar la **espera migratoria** saca a la luz de inmediato el atasco de recogidas de transporte en el cambio de turno de las 16:00 para que la persona propietaria y el proveedor externo reajusten franjas la semana siguiente.

### Evitar los tres errores más graves al mapear flujos de valor

Incluso equipos clínicos o de TI bienintencionados arruinan el mapeo de flujos de valor cuando descuidan la disciplina de datos u omiten traspasos previos:
- **Mapear la política ideal en lugar de la conducta real**: dibujar en un póster cómo *debería* funcionar el alta oculta las llamadas informales, las comprobaciones duplicadas de medicación y las firmas ausentes que consumen 95 minutos por paciente. Trace siempre marcas horarias reales de las últimas 20 a 30 altas completadas.
- **Mezclar periodos pico y valle en un solo promedio**: promediar altas tranquilas de las 03:00 con los picos de cambio de turno de las 16:00 oculta exactamente la saturación de cola que llena las camillas de urgencias. Mida explícitamente los tiempos de flujo en ventana pico junto a las medianas globales.
- **Dejar fuera del mapa a proveedores externos**: cuando el transporte sanitario o la autenticación externa en la nube quedan fuera del diagrama como una caja negra, los equipos no ven ni pueden negociar las esperas en fronteras organizativas. Incluya todo equipo habilitador interno y proveedor externo con un responsable designado y fuente de SLA.

### Ejecutar un experimento de estado futuro en bucle cerrado

En lugar de reescribir la política de alta de todo el hospital a la vez, la persona propietaria del flujo pilota la comprobación obligatoria de completitud del informe en la Planta B durante diez días hábiles. Enfermería y farmacia revisan a diario el `%C&A` y los minutos de espera; en cuanto las devoluciones de farmacia bajan del 10 %, el equipo estandariza la lista en las demás plantas y concentra su atención en la cola de recogida de transporte de las 16:00. Cada actualización del mapa registra la fecha de muestreo y la fuente de datos para que la dirección clínica sepa siempre si las cifras reflejan el pico invernal reciente o una línea base antigua. Comparar cada semana frente a esa línea base fechada demuestra si la comprobación de la Planta B acortó de verdad las esperas sin elevar los reingresos.

### Diferenciar opciones similares del examen en itil-5.2

Los escenarios sobre mapeo y gestión de flujos de valor evalúan qué distingue un mapa accionable y una gobernanza viva del flujo de simples murales estáticos:
- Distinga el **mapeo de flujos de valor** (crear visibilidad medida del estado actual y futuro) de la **gestión de flujos de valor** (cadencia continua que sigue métricas de flujo, salvaguardas de calidad y cuellos de botella que migran).
- Descarte respuestas basadas en diagramas de casillas sin medir, promedios de horas tranquilas o mapas que omitan proveedores externos, pasos habilitadores, bucles de retrabajo `%C&A` o fuentes de datos fechadas.
- Prefiera respuestas que separen el **tiempo activo de trabajo** del **tiempo de espera en cola**, ataquen iterativamente la mayor restricción medida y combinen métricas de velocidad con salvaguardas de calidad y seguridad bajo una persona **propietaria del flujo de valor** designada.

:::predict Anticipe antes de comprobar: ¿por qué el mapeo de flujos de valor exige registrar por separado el **tiempo activo de trabajo** y el **tiempo de espera en cola** en cada paso?
Porque en casi todos los flujos de trabajo de TI y servicios, **la espera en colas de traspaso representa la mayor parte del tiempo total transcurrido**. Mezclar trabajo y espera en una sola cifra oculta las colas inactivas y engaña a los gestores para que intenten acelerar la escritura activa en lugar de eliminar esperas de traspaso y bucles de retrabajo.
:::

:::exam-lens Puntos de decisión del objetivo itil-5.2 de ITIL Foundation (Version 5)
- Distinga el **mapeo de flujos de valor** (crear visibilidad medida del estado actual y futuro) de la **gestión de flujos de valor** (cadencia continua que revisa métricas de flujo y resuelve restricciones que migran).
- Recuerde todos los elementos esenciales del mapa: **desencadenante**, **pasos y responsables** (incluidos pasos habilitadores y proveedores), **tiempos de trabajo frente a espera**, **traspasos y bucles de retrabajo**, **fuentes de datos fechadas** y **métricas de resultado**.
- Base los cambios de estado futuro en **restricciones medidas en franja pico** probadas iterativamente, no en bocetos estáticos de pizarra ni en promedios de horas tranquilas.
:::
