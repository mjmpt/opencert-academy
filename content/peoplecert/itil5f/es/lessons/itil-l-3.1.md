---
id: itil-l-3.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
lang: es
title: "El ciclo de vida de productos y servicios"
summary: "Explique el ciclo de vida, sus etapas y su uso iterativo en decisiones de gestión."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión del ciclo de vida de una plataforma de transporte
Una autoridad de transporte público opera una plataforma de información al viajero que comenzó hace cinco años como piloto urbano. Hoy, horarios de autobús en tiempo real, avisos de incidencias, enlaces de billetes y notas de accesibilidad provienen de cuatro proveedores distintos, pero nadie sabe qué etapa del ciclo de vida gobierna cada capacidad. Actualizar horarios exige publicaciones semanales rápidas, mientras que accesibilidad y contratos de suministro exigen aseguramiento riguroso. Sin un **ciclo de vida de productos y servicios** compartido y bucles claros de iteración, cada publicación rutinaria se convierte en crisis improvisada.
:::

## Cómo funciona iterativamente el ciclo de vida de productos y servicios

En ITIL Foundation (Version 5), el **ciclo de vida de productos y servicios** abarca cada etapa desde descubrir una necesidad del consumidor hasta diseño, adquisición/construcción, transición, operación/entrega/soporte, mejora continua y retirada final. De manera crucial, el ciclo de vida **no es una cinta transportadora rígida de un solo sentido**: la retroalimentación operativa en vivo regresa de forma iterativa hacia descubrimiento, diseño y construcción.

```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Etapas iterativas a lo largo del ciclo de vida de productos y servicios",
  "caption": "Las etapas se solapan e iteran según retroalimentación operativa y riesgo en vez de ejecutarse una sola vez en línea recta rígida.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "disc", "role": "Etapa 1", "label": "Descubrir y Diseñar" },
    { "id": "build", "role": "Etapa 2", "label": "Adquirir y Construir" },
    { "id": "trans", "role": "Etapa 3", "label": "Transición" },
    { "id": "ops", "role": "Etapa 4", "label": "Operar, Entregar y Soportar" },
    { "id": "ret", "role": "Etapa 5", "label": "Mejorar o Retirar" }
  ],
  "edges": [
    { "from": "disc", "to": "build", "label": "alcance validado" },
    { "from": "build", "to": "trans", "label": "versión operable" },
    { "from": "trans", "to": "ops", "label": "puerta de preparación" },
    { "from": "ops", "to": "ret", "label": "evidencia en vivo" }
  ],
  "steps": [
    {
      "label": "1. Descubrir demanda real y acotar restricciones",
      "note": "Valide demanda de viajeros, leyes de accesibilidad y alcance presupuestario antes de comprometer gasto de ingeniería o compras.",
      "activeNodes": ["disc"],
      "states": { "disc": "Demanda y diseño fijados" },
      "badge": "Medidas de etapa incorrectas generan aprobaciones incorrectas"
    },
    {
      "label": "2. Adquirir o construir incrementos operables",
      "note": "Construya actualizaciones de horarios o contrate módulos de socios con supervisión, guías operativas y criterios de reversión desde el día uno.",
      "activeNodes": ["disc", "build"],
      "activeEdge": "disc->build",
      "states": { "build": "Incremento construido" },
      "badge": "Los proyectos terminan; la responsabilidad del ciclo de vida continúa"
    },
    {
      "label": "3. Realizar transición segura al uso en vivo",
      "note": "Ajuste la velocidad de aseguramiento al riesgo: controles automáticos rápidos para horarios semanales reversibles; puertas de preparación profundas para accesibilidad o contratos.",
      "activeNodes": ["build", "trans", "ops"],
      "activeEdge": "trans->ops",
      "states": { "trans": "Puerta superada", "ops": "Servicio en vivo" },
      "badge": "La velocidad de iteración corresponde a reversibilidad y riesgo"
    },
    {
      "label": "4. Usar retroalimentación viva para iterar o retirar canales duplicados",
      "note": "La evidencia operativa vuelve a Descubrir/Diseñar para mejoras o activa la retirada planificada de canales antiguos solapados.",
      "activeNodes": ["ops", "ret"],
      "activeEdge": "ops->ret",
      "states": { "ret": "Iterar o retirar" },
      "badge": "Retirar canales redundantes reduce coste y confusión del usuario"
    }
  ]
}
```

## Ajustar la cadencia de iteración al riesgo y a la reversibilidad

Iterar no significa saltarse la gobernanza ni apresurar cambios de alto riesgo sin pruebas. Significa seleccionar la duración de ciclo, profundidad de evidencias y vía de aprobación adecuadas para cada clase de trabajo dentro de un marco continuo de servicio. En la revisión de la plataforma de transporte, forzar las actualizaciones semanales de horarios por la misma junta de compras de ocho semanas usada para sustituir un proveedor de billetes desperdicia capacidad de gobernanza y retrasa información al viajero. Igualmente peligroso, publicar un cambio mayor de accesibilidad sin pruebas de lector de pantalla expone a la autoridad a incumplimiento legal y excluye usuarios.

Tres criterios prácticos determinan la velocidad de iteración adecuada para cualquier cambio del ciclo de vida:
1. **Reversibilidad**: ¿Puede el equipo revertir una importación de horarios en cinco minutos sin corromper registros de viajeros, o modifica el cambio hardware físico o contratos vinculantes?
2. **Consecuencia del fallo**: ¿Confunde un error brevemente un aviso en una parada, o rompe el cumplimiento legal de accesibilidad o detiene el cobro de tarifas en toda la red?
3. **Velocidad de retroalimentación**: ¿Con qué rapidez revela el uso en vivo si el cambio ayudó? Los clics en alertas de viajeros llegan en horas, mientras que patrones de fiabilidad de proveedor tardan semanas en comprobarse.

Ajustar el peso de gobernanza a estos tres criterios mantiene ágiles las actualizaciones rápidas y reserva puertas profundas de preparación para cambios de alto impacto.

| Etapa del ciclo de vida | Decisión típica | Evidencia central requerida | Ejemplo de cadencia de iteración |
|---|---|---|---|
| **Descubrir y Diseñar** | ¿Es real la demanda? ¿Qué resultado y límites encajan? | Datos de uso, deberes legales, viabilidad, exclusiones | Revisada continuamente conforme llegan tendencias de soporte vivo |
| **Adquirir y Construir** | ¿Hacer, comprar o asociarse? ¿Es operable? | Coste total de ciclo de vida, pruebas, guías operativas, plan de reversión | Construcciones pequeñas semanales para flujos reversibles de horarios |
| **Transición** | ¿Están listos personas, datos, soporte y socios? | Puertas de preparación, datos conciliados, centro formado | Controles automáticos ligeros para cambios bajos; puerta completa para cambios críticos |
| **Operar, Entregar y Soportar** | ¿Logran los viajeros el resultado a diario? | Puntualidad de resultados, exactitud de alertas, tendencias de incidentes | Supervisión diaria con retorno estructurado hacia diseño |
| **Mejorar y Retirar** | ¿Refinar, sustituir o dar de baja? | Evidencia de valor frente a coste/riesgo, plan de aviso a consumidores | Retirada programada de canales antiguos duplicados de alerta |

## La propiedad del ciclo de vida sobrevive a los proyectos temporales

Los proyectos tienen fecha fija de cierre; los productos y servicios siguen operando durante años. Cuando un equipo de proyecto se disuelve justo tras la puesta en producción y entrega un servicio sin documentar a operaciones, surgen **servicios huérfanos**: nadie es dueño de dependencias envejecidas, soluciones alternativas acumuladas ni de la eventual retirada. En la autoridad de transporte, cuatro proveedores distintos acumularon canales solapados de alertas precisamente porque proyectos previos cerraron sin transferir la responsabilidad continua a una persona propietaria designada.

Asignar un **propietario del servicio** responsable a través de todas las etapas garantiza continuidad desde el concepto inicial, pasando por años de publicaciones iterativas, hasta la retirada ordenada.

### Gobernar la plataforma de transporte a través de las cinco etapas

Para terminar con las publicaciones improvisadas en crisis, el propietario del servicio de transporte establece un mapa ligero de ciclo de vida que cubre cada flujo activo y proveedor:

```text
Registro de gobernanza del ciclo de vida de la plataforma de transporte:
- Service Owner: responsable del servicio de información al pasajero (responsabilidad transversal entre proveedores)
- Ciclo rápido (semanal): fuentes de horarios -> comprobación automatizada del esquema y rollback -> Transition -> producción
- Ciclo con aprobación (cambio importante): cambios de accesibilidad o de contrato del proveedor -> Discover/Design -> control completo de preparación
- Ciclo de feedback: temas de soporte y registros de alertas perdidas revisados cada dos semanas e incorporados al backlog de diseño
- Acción de retirada: fuente duplicada de alertas SMS heredada programada para su desmantelamiento en Q3 tras avisar a los usuarios
```

Cada revisión trimestral verifica dos indicadores concretos de salud: si las publicaciones semanales de horarios permanecieron dentro de controles automáticos de seguridad sin reversiones de emergencia, y si los canales heredados solapados cerraron realmente en fecha en lugar de seguir consumiendo cuotas de proveedor.

### Evitar la doble trampa de planes congelados y velocidad sin gobierno

Los equipos que adoptan un ciclo de vida iterativo caen a menudo en uno de dos errores opuestos:
- **Cascada disfrazada de gobernanza de ciclo de vida**: Tratar Descubrir, Diseñar, Adquirir/Construir, Transición y Operar como una cinta única provoca que hallazgos operativos detectados seis meses tras el lanzamiento nunca regresen con limpieza al backlog de diseño. En su lugar, el personal de campo improvisa soluciones en torno a formatos obsoletos.
- **Velocidad sin control disfrazada de agilidad**: Saltarse pruebas de preparación en Transición y validaciones de accesibilidad porque «publicamos cada semana» convierte iteraciones rápidas en interrupciones recurrentes para los viajeros. La reversibilidad y las consecuencias deben dictar el rigor del aseguramiento: validación automática de esquema y reversión en cinco minutos cubren datos semanales de horarios, mientras que auditorías de accesibilidad, alineación multi-proveedor y cambios contractuales requieren puertas completas de preparación.

### Gestionar la retirada planificada como etapa de pleno derecho

Mantener activos canales antiguos duplicados es una de las fugas de valor más silenciosas en operaciones digitales. En la autoridad de transporte, conservar un antiguo flujo de alertas SMS junto a la plataforma unificada obliga a operaciones a actualizar dos fuentes en cada temporal, duplica facturas de mantenimiento de proveedor y confunde a los viajeros cuando dos canales muestran horas distintas de llegada. La retirada planificada trata la baja con la misma disciplina que el lanzamiento: comprobar métricas de migración de viajeros, publicar avisos previos de cierre, archivar registros de cumplimiento, extinguir licencias de proveedor, confirmar que los informes posteriores ya no consultan puntos finales retirados y verificar que no quedan dependencias huérfanas.

### Diferenciar opciones similares del examen en itil-3.1

Los escenarios sobre el ciclo de vida contraponen procesos lineales rígidos frente a gobernanza iterativa ajustada al riesgo:
- Rechace respuestas que traten el ciclo de vida como una línea recta única donde Descubrir y Diseñar terminan para siempre el día del lanzamiento.
- Rechace respuestas que impongan juntas pesadas idénticas a actualizaciones rutinarias reversibles o que omitan aseguramiento en cambios regulatorios de alto riesgo.
- Prefiera respuestas que mantengan **propiedad designada del ciclo de vida** más allá de los proyectos iniciales, devuelvan retroalimentación operativa viva al diseño y gobiernen la **retirada ordenada** cuando cae el valor.

:::predict Anticipe antes de comprobar: un gestor de transporte propone pasar cada actualización semanal de horarios de autobús por la exactamente misma junta de gobernanza de 8 semanas exigida para sustituir un proveedor multimillonario de billetes. ¿Qué principio del ciclo de vida se está vulnerando?
**Ajustar la velocidad de iteración al riesgo y a la reversibilidad.** Las actualizaciones semanales de horarios son frecuentes, de bajo riesgo y fácilmente reversibles, por lo que pertenecen a un bucle iterativo rápido y estandarizado. El aseguramiento pesado de varias semanas debe reservarse para cambios de alto riesgo y difícil reversión como accesibilidad mayor o contratos de suministro.
:::

:::warning Conceptos erróneos habituales sobre el ciclo de vida
- **Tratar el ciclo de vida como cascada de una sola pasada**: la evidencia operativa en vivo regresa habitualmente a descubrimiento, diseño y construcción.
- **Ejecutar cada cambio a una velocidad fija**: cambios regulatorios de alto riesgo exigen mayor aseguramiento que actualizaciones rutinarias reversibles.
- **Disolver la propiedad cuando cierra el proyecto de lanzamiento**: los servicios huérfanos acumulan costes ocultos de soporte y nunca se retiran limpiamente.
- **Ignorar la retirada**: dejar activos canales antiguos duplicados malgasta presupuesto de proveedores y confunde a los viajeros.
:::

:::exam-lens Puntos de control del objetivo itil-3.1 de ITIL Foundation (Version 5)
- Ubique cada escenario en la **etapa exacta del ciclo de vida** (Descubrir, Diseñar, Adquirir/Construir, Transición, Operar/Entregar/Soportar, Mejorar/Retirar) antes de elegir medidas o aprobaciones.
- Comprenda la **progresión iterativa**: las etapas se repiten en ciclos guiados por retroalimentación dimensionados según **riesgo, rapidez de respuesta y coste de reversión**.
- Mantenga **propiedad nominativa del ciclo de vida** y **criterios explícitos de retirada** vinculados a la oferta mucho después de cerrarse los proyectos iniciales.
:::
