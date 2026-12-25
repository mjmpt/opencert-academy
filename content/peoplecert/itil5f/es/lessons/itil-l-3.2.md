---
id: itil-l-3.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.2]
lang: es
title: "Actividades de descubrir y diseñar"
summary: "Explique cómo descubrir la demanda y diseñar productos y servicios ajustados a resultados."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Expediente previo a contratación del portal municipal de permisos
Un ayuntamiento quiere unificar seis sitios web antiguos de licencias, cuatro buzones compartidos de correo y una línea telefónica saturada en un único portal ciudadano de permisos. Un proveedor de software presenta un presupuesto atractivo en 48 horas, pero Asesoría Jurídica advierte que los plazos legales de aprobación varían notablemente según el tipo de licencia y los administrativos de ventanilla informan de fuertes picos de demanda tras las elecciones locales. Antes de firmar ningún contrato de compra, las actividades de **Descubrir** y **Diseñar** deben demostrar la demanda real, calificar la calidad de las evidencias y fijar restricciones y exclusiones de alcance.
:::

## Descubrir: demostrar el problema, la demanda y la solidez de las evidencias

**Descubrir** responde «¿qué problema real del consumidor merece resolverse, para quién y bajo qué restricciones?» antes de que nadie presupueste software o escoja proveedor. Un descubrimiento sólido recopila evidencias operativas firmes en lugar de apoyarse en una sola anécdota llamativa de dirección:

- **Volumen de demanda y fallos**: 12 meses de recuentos de solicitudes, picos estacionales, abandonos en la cola telefónica y tasas de retrabajo por categoría de permiso.
- **Soluciones alternativas observadas en primera línea**: acompañamiento a administrativos durante semanas pico para detectar excepciones legales ocultas y hojas informales de seguimiento.
- **Restricciones duras**: plazos legales, normativa de accesibilidad, reglas de retención de datos y límites realistas de plantilla.

De forma crucial, un descubrimiento disciplinado **califica la calidad de las evidencias** e indica qué sigue siendo incierto. El diseño compromete firmeza donde la evidencia es sólida (plazos legales verificados por Asesoría Jurídica) y mantiene opciones flexibles donde persiste incertidumbre (con qué rapidez pasarán los ciudadanos del teléfono a formularios web). Asignar grados de confianza, como Alta para deberes legales verificados, Media para mezcla histórica de canales y Baja para previsiones futuras de adopción, impide que conjeturas sin probar se solidifiquen como alcance contractual fijo.

Observe por qué saltarse Descubrir genera retrabajo costoso en el proyecto del portal municipal:
- Un proveedor que presupuesta en 48 horas tarifa pantallas estándar de camino feliz mientras ignora seis temporizadores legales distintos entre permisos de obra, eventos y estacionamiento.
- Sin acompañar a los administrativos durante picos poselectorales, los diseñadores omiten comprobaciones manuales de excepción sobre expedientes patrimoniales incompletos.
- Sin probar pronto lectores de pantalla, los defectos de accesibilidad afloran solo en aceptación final cuando cambiar diseños cuesta diez veces más.

## Diseñar: dar forma a toda la oferta, no solo a bocetos de pantalla

**Diseñar** traduce los hallazgos validados de descubrimiento en un plano accionable que abarca las cuatro dimensiones. Las pantallas de interfaz son solo una fracción del diseño; un registro completo de decisión de diseño define:

| Área de diseño | Qué cierra antes de la contratación | Fallo tardío que previene |
|---|---|---|
| **Resultados y exclusiones de alcance** | Familias exactas de permisos incluidas, exclusiones explícitas y resultados objetivo para residentes | Expansión descontrolada del alcance a mitad de construcción |
| **Restricciones legales y de accesibilidad** | Temporizadores legales obligatorios, registros de auditoría y conformidad con tecnología de apoyo | Lanzar un portal vistoso que incumple plazos legales o suspende auditorías de accesibilidad |
| **Modelo operativo y roles** | Traspasos de administrativos en primera línea, propietarios de escalado, turnos pico y límites de proveedor | Construir software que nadie tiene personal ni formación para operar |
| **Prototipos de rutas difíciles** | Prototipos ligeros probados con residentes reales y administrativos en los dos flujos más complejos | Descubrir casos límite inviables solo tras gastar todo el presupuesto de desarrollo |

### Prototipar primero las rutas más difíciles

Los equipos suelen desperdiciar las primeras semanas de diseño puliendo pantallas de acceso y perfiles estándar mientras dejan para el final las excepciones legales complejas. Un diseño sólido invierte ese orden: construya prototipos clicables sencillos de los dos flujos más difíciles, en concreto permisos multiactor de eventos con normas solapadas de ruido y renovaciones comerciales de cartelería tras elecciones, y observe a ciudadanos reales y administrativos recorrerlos con lectores de pantalla activos. Ver a cinco usuarios atascarse en una pregunta legal ambigua revela más verdad de diseño en dos tardes que una especificación de 60 páginas revisada en abstracto.

## Mantener abierto Descubrir después de aprobar el diseño

Descubrir no se cierra de golpe en el instante en que se aprueba un documento de diseño. Los primeros prototipos, restricciones técnicas de proveedores y primeros tickets en vivo revelan inevitablemente detalles de demanda omitidos en entrevistas iniciales. Tratar el descubrimiento como un **canal continuo de retroalimentación** permite ajustar barato mientras los cambios son pequeños, en lugar de defender supuestos defectuosos hasta que fracasa el lanzamiento.

Asimismo, involucre **pronto** a residentes, personal de atención, asesores jurídicos y especialistas en accesibilidad y conserve las evidencias discrepantes en el registro de decisión. Consultar a los grupos afectados *después* de firmar la compra convierte la participación en diseño en un anuncio unilateral.

```text
Registro de decisiones de Discover y Design previo a la adquisición:
- Evidencias de Discovery: volúmenes de permisos de 12 meses, causas de fallos y perfil de demanda punta tras las elecciones
- Confianza en la evidencia: alta para los plazos legales (verificados por Legal); media para la tasa de migración a canales online
- Límites de Design: permisos de construcción, eventos y estacionamiento IN; apelaciones patrimoniales OUT (fase 2)
- Prueba del prototipo: los 2 flujos de permisos más complejos probados con residentes, funcionarios y lectores de pantalla
- Puerta hacia Acquire: Service Owner asignado, modelo operativo, aprobación de accesibilidad y riesgos pendientes registrados
```

### Superar la puerta previa a contratación hacia Adquirir y Construir

Antes de que el ayuntamiento publique una licitación formal o firme cualquier contrato de construcción, el propietario del servicio verifica cuatro elementos concretos de preparación frente al registro anterior:
1. **Límite verificado de alcance**: Los permisos de obra, eventos y estacionamiento quedan dentro del alcance con sus plazos legales documentados, mientras que las apelaciones patrimoniales figuran explícitamente en la lista de exclusión de la fase dos.
2. **Supuestos graduados por evidencia**: Toda estimación incierta de volumen (como el porcentaje previsto de usuarios telefónicos que migrarán a web) lleva una calificación de confianza Media y un margen flexible de licencias o soporte.
3. **Modelo operativo firmado**: Supervisores de ventanilla, responsables de cumplimiento legal y equipos de soporte han confirmado cobertura de plantilla en semanas pico y traspasos de excepciones.
4. **Registro de disensos y riesgos**: Las objeciones pendientes de administrativos o evaluadores de accesibilidad quedan anotadas con propietarios designados en lugar de maquillarse para aprovechar el descuento comercial del viernes.

### Conectar decisiones de Descubrir y Diseñar con resultados medibles

Antes de cruzar la puerta hacia Adquirir y Construir, el equipo del portal municipal traduce las decisiones de diseño en métricas base concretas para que construcción y transición sepan qué aspecto tiene el éxito:
- **Cumplimiento de plazos legales**: Cero vencimientos legales incumplidos en licencias de obra, eventos y estacionamiento durante picos de demanda poselectorales.
- **Integridad de solicitudes a la primera**: Reducción de envíos incompletos de ciudadanos (actualmente causantes de retrabajo en ventanilla) gracias a avisos claros probados en prototipos.
- **Verificación de acceso asistivo**: Confirmación de finalización de tareas mediante lector de pantalla y solo teclado en los dos flujos más complejos antes de redactar pliegos definitivos de compra.

### Diferenciar opciones similares del examen en itil-3.2

Las preguntas sobre Descubrir y Diseñar evalúan disciplina de secuencia y claridad de alcance. Aplique tres filtros al comparar opciones:
- Sitúe **Descubrir** (evidencias de demanda, soluciones alternativas, restricciones legales, graduación de evidencias) estrictamente antes de presupuestos fijos o compromiso de proveedor.
- Rechace respuestas que traten **Diseñar** únicamente como pantallas de interfaz; busque roles operativos, reglas legales/de accesibilidad, medidas y **exclusiones explícitas de alcance**.
- Prefiera respuestas que involucren a residentes, personal de ventanilla y especialistas **antes** de firmar contratos y mantengan abiertos los bucles de descubrimiento durante la operación.

:::predict Anticipe antes de comprobar: un proveedor ofrece un 20 % de descuento si el ayuntamiento firma este viernes un contrato de portal de alcance fijo antes de acompañar a administrativos de ventanilla o comprobar plazos legales específicos por permiso. ¿Por qué debe el patrocinador pausar la compra?
**Presupuestar y firmar una construcción antes de Descubrir y Diseñar ata al ayuntamiento al precio de un problema sin verificar.** Los plazos legales ocultos, mandatos de accesibilidad y restricciones de plantilla en semanas pico aflorarán a mitad de obra como costosas órdenes de cambio o como un portal que incumple la ley el primer día.
:::

:::warning Trampas frecuentes de Descubrir y Diseñar
- **Saltar directo a presupuestos de proveedor**: un precio exacto para el alcance equivocado sigue siendo dinero malgastado.
- **Equiparar diseño con estética de interfaz**: las pantallas por sí solas no sustituyen cumplimiento legal, roles, capacidad operativa y exclusiones.
- **Tratar una anécdota llamativa como demanda validada**: califique la solidez de la evidencia y registre explícitamente lo que se desconoce.
- **Omitir exclusiones explícitas de alcance**: sin límites escritos, cada parte interesada da por incluido su caso especial.
- **Consultar al personal operativo tras firmar el contrato**: la consulta tardía anuncia decisiones en lugar de detectar fallos a bajo coste.
:::

:::exam-lens Puntos de control del objetivo itil-3.2 de ITIL Foundation (Version 5)
- Sitúe las **evidencias de demanda, volumen, soluciones alternativas y restricciones (Descubrir)** estrictamente antes de fijar precio o seleccionar proveedor.
- Evalúe la integridad del **Diseño** en resultados, roles operativos, restricciones legales y de accesibilidad, medidas y **exclusiones explícitas**, no solo en pantallas.
- Involucre pronto a consumidores, personal de primera línea y especialistas, prototipe primero los flujos más difíciles y mantenga abierto el retorno de descubrimiento hacia construcción y operación.
:::
