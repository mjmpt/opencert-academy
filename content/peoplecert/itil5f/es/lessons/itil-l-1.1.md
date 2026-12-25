---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: es
title: "Conceptos de gestión de productos y servicios"
summary: "Defina producto, servicio y gestión de productos y servicios en términos operativos sencillos."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Caso de revisión de gobernanza ejecutiva
El responsable de un centro de servicio abre una revisión trimestral después de que tres departamentos describan la misma plataforma de nóminas de formas incompatibles. Ingeniería la denomina producto porque desarrolla y publica código. Soporte la denomina servicio porque el personal depende de ella en cada ciclo de pago. Finanzas pregunta por qué las licencias de software figuran en un presupuesto mientras que los turnos de guardia figuran en otro. Su objetivo es establecer un vocabulario operativo común que conecte lo que se construye, el valor que experimentan los consumidores y quién responde por las decisiones del ciclo de vida desde la creación hasta la retirada.
:::

## Separar producto, servicio, resultado y recursos

En ITIL Foundation (Version 5), la gestión de productos y servicios digitales se apoya en una comprensión compartida de cómo se define y entrega el valor entre equipos:

- **Producto**: una oferta tangible o digital que una organización pone a disposición, como una aplicación de nóminas, un entorno gestionado en la nube o un portátil corporativo. Un producto es una configuración de recursos creada o adquirida para ofrecerla a los consumidores. Por sí solo, un binario de software sin configurar o una cuenta en la nube sin aprovisionar permanece inactivo sin aportar resultados diarios al negocio.
- **Servicio**: un medio para entregar valor a los consumidores facilitando los resultados que desean lograr sin exigirles asumir ni gestionar todos los costes y riesgos operativos subyacentes (por ejemplo, soporte del ciclo de pago, administración de accesos, operación del alojamiento y recuperación ante incidentes). El consumidor confía en el servicio para que el personal de nóminas se concentre en la exactitud de los pagos y la normativa fiscal en lugar de parchear bases de datos o gestionar conmutaciones por error.
- **Resultado**: el logro tangible que realmente importa al consumidor (empleados pagados con puntualidad y exactitud el día de cobro, declaraciones fiscales presentadas sin errores y registros de auditoría disponibles bajo demanda). Los resultados pertenecen a los objetivos de negocio del consumidor, mientras que la disponibilidad técnica o las funcionalidades desplegadas son **salidas** producidas por el proveedor.
- **Recursos**: insumos finitos consumidos o aplicados durante la gestión, entre ellos personas, presupuesto, instalaciones, proveedores e información precisa. Cada cambio, turno de soporte y renovación de licencia consume parte de ese fondo limitado, de modo que las restricciones de capacidad y financiación deben orientar las decisiones del ciclo de vida desde el primer día.

Muchas ofertas reales combinan bienes y servicios. Un portátil es un bien físico, mientras que la carga de imagen, los parches de seguridad, la sustitución en garantía y el soporte del centro de servicio son los servicios asociados que mantienen productivo al empleado. Del mismo modo, la plataforma de nóminas combina un producto de software (motor de cálculo, tablas fiscales, pantallas de informes) con servicios continuos (pruebas de publicación, aprovisionamiento de identidades, supervisión del ciclo de pago y recuperación urgente ante incidentes). Separar lo que se construye de lo que lo mantiene utilizable evita que Ingeniería y Soporte hablen sin entenderse.

| Capa de gobernanza | Ejemplo en la plataforma de nóminas | Pregunta clave de gestión |
|---|---|---|
| Producto | Aplicación de nóminas, módulo de informes, entorno alojado | ¿Qué configuración exacta se construyó o adquirió? |
| Servicio | Soporte del ciclo de pago, provisión de accesos, recuperación ante incidentes | ¿Qué capacidad continua protege al consumidor en cada ciclo? |
| Resultado | Personal pagado correctamente y a tiempo | ¿Qué valor se interrumpe si esto falla? |
| Recurso | Horas de ingeniería especializada, tarifas de proveedor, calidad de datos de RR. HH. | ¿Qué insumos escasos limitan la prestación y generan coste? |

### Conectar las decisiones de construcción, los costes operativos y el riesgo del consumidor

Cuando Ingeniería evalúa una funcionalidad de nóminas únicamente como una publicación de producto, resulta fácil pasar por alto el trabajo oculto de soporte. Suponga que Ingeniería lanza una nueva pantalla de exportación fiscal sin validación automática ni mensajes de error claros. La lista de lanzamiento aparece en verde porque el código compila y supera las pruebas unitarias. Sin embargo, en cada cierre mensual, los administrativos de nóminas sufren fallos crípticos al exportar, abren 40 tickets urgentes y dedican 30 horas de personal a conciliar ficheros CSV manualmente. Esas 30 horas y el retraso en las presentaciones forman parte del coste y del riesgo reales de la oferta.

Financiar conjuntamente licencias y soporte bajo una sola visión del ciclo de vida obliga a los equipos a sopesar los atajos de construcción frente al esfuerzo operativo posterior. Invertir dos días adicionales en validación de entradas y guías operativas durante la construcción puede ahorrar cientos de horas de soporte en los próximos tres años. Por el contrario, mantener vivo un módulo de nóminas antiguo solo porque su licencia ya está pagada ignora el aumento de horas de ingeniería, el riesgo de incumplimiento y el desgaste del equipo necesarios para sostenerlo en cada pago.

## Gestión integral del ciclo de vida y creación medible de valor

La gestión de productos y servicios abarca todo el ciclo de vida: decidir qué desarrollar o adquirir, diseñarlo y realizar su transición, operarlo y darle soporte en uso real, medir su desempeño, mejorarlo de forma continua y retirarlo o sustituirlo cuando su valor disminuye. Tratar el día de lanzamiento como la línea de meta deja a la oferta sin financiación clara para actualizaciones, cumplimiento de seguridad o retirada ordenada.

Para gobernar todo el ciclo de vida con rigor, cada etapa responde una pregunta concreta de gestión antes de avanzar:
1. **Concepto y financiación**: ¿Qué resultado para el consumidor justifica dedicar aquí personal y dinero escasos, y qué alternativas se descartaron?
2. **Diseño y construcción o adquisición**: ¿Incluye el diseño la operabilidad (supervisión, control de acceso, copias de seguridad, guías operativas) junto con las funciones técnicas?
3. **Transición y operación en vivo**: ¿Están formados los equipos de soporte, verificados los flujos de datos y activos los disparadores de escalado antes de que los consumidores dependan de la oferta?
4. **Medición y mejora continua**: ¿Confirman la puntualidad del resultado, el coste por ciclo de pago, el riesgo operativo y la experiencia de usuario que el valor se mantiene?
5. **Retirada o sustitución**: Cuando la carga de mantenimiento, el riesgo de proveedor o las brechas normativas superan los beneficios, ¿cómo se archivarán los registros históricos de nóminas y cómo migrarán los usuarios sin disrupciones?

```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "Cómo conecta la gestión de productos y servicios las decisiones de desarrollo con el valor continuo",
  "caption": "La creación de valor exige resultados medibles y una propiedad clara desde el concepto hasta la retirada, no solo en el lanzamiento.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "plan", "role": "Decidir", "label": "Alcance y recursos" },
    { "id": "build", "role": "Crear", "label": "Publicación del producto" },
    { "id": "run", "role": "Operar", "label": "Entrega del servicio" },
    { "id": "eval", "role": "Gobernar", "label": "Medir y retirar" }
  ],
  "edges": [
    { "from": "plan", "to": "build", "label": "presupuesto y propietario" },
    { "from": "build", "to": "run", "label": "transición" },
    { "from": "run", "to": "eval", "label": "métricas de resultado" }
  ],
  "steps": [
    {
      "label": "1. Definir de inicio resultado, propietario y recursos escasos",
      "note": "Documente personal, costes de proveedor y resultados esperados antes de construir para evitar planes que asuman disponibilidad ilimitada.",
      "activeNodes": ["plan"],
      "states": { "plan": "Propietario y presupuesto definidos" },
      "badge": "Evita traspasos de soporte sin financiación"
    },
    {
      "label": "2. Entregar el producto y realizar la transición al servicio en vivo",
      "note": "Una construcción barata sin supervisión ni guías operativas genera años de soporte costoso tras el lanzamiento.",
      "activeNodes": ["build", "run"],
      "activeEdge": "build->run",
      "states": { "build": "Aplicación publicada", "run": "Soporte activo" },
      "badge": "El producto solo cobra valor dentro del servicio continuo"
    },
    {
      "label": "3. Medir resultados y decidir continuar, mejorar o retirar",
      "note": "Utilice desempeño medible (coste, riesgo, experiencia de usuario y resultado) para gobernar la oferta durante toda su vida útil.",
      "activeNodes": ["run", "eval"],
      "activeEdge": "run->eval",
      "states": { "eval": "Revisión trimestral" },
      "badge": "El valor se demuestra por resultados, no por aplausos al lanzar o volumen de uso"
    }
  ]
}
```

## Escenario interactivo de decisión: gobernar la revisión de nóminas

Avance por la reunión trimestral de gobernanza. Seleccione la acción de gestión que mejor alinee producto, servicio, recursos y responsabilidad sobre el ciclo de vida.

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Resolver la división de propiedad entre producto y servicio de nóminas",
  "prompt": "Tome dos decisiones consecutivas de gobernanza para establecer valor medible y propiedad clara del ciclo de vida.",
  "trademark": "Illustrative management scenario. ITIL is a registered trademark of PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Paso 1: Ingeniería sostiene que, como la aplicación de nóminas se lanzó en fecha y con cero defectos de publicación, su labor de gestión terminó. Soporte registra 40 tickets urgentes en cada ciclo de pago. ¿Qué debe proponer el responsable del centro de servicio?",
      "choices": [
        {
          "label": "Definir un registro de servicio compartido que vincule publicaciones del producto, soporte continuo, recursos escasos y el resultado de día de pago bajo una persona propietaria designada",
          "outcome": "Gobernanza sólida del ciclo de vida",
          "verdict": "best",
          "explain": "La gestión de productos y servicios abarca conjuntamente desarrollo, operación, mejora y retirada. Vincular las publicaciones al coste de soporte continuo y al resultado del consumidor elimina la brecha entre construir y operar.",
          "next": "n2"
        },
        {
          "label": "Aprobar un silo presupuestario separado para que Ingeniería mida métricas de lanzamiento y Soporte mida recuentos de tickets de forma independiente",
          "outcome": "Refuerza los silos organizativos",
          "verdict": "avoid",
          "explain": "Separar las métricas de construcción de los resultados operativos oculta el coste real de lanzamientos baratos que generan abundante soporte recurrente."
        }
      ]
    },
    "n2": {
      "prompt": "Paso 2: Seis meses después, el volumen de uso es alto porque todo el personal debe iniciar sesión para ver su nómina, pero las soluciones manuales consumen 30 horas de plantilla al mes y ponen en riesgo las presentaciones legales. Finanzas pregunta si la plataforma entrega buen valor. ¿Cómo debe responder el propietario?",
      "choices": [
        {
          "label": "Informar de que el alto volumen de inicios de sesión demuestra gran valor y aplazar cambios hasta el próximo año",
          "outcome": "Confunde uso obligatorio con valor",
          "verdict": "avoid",
          "explain": "La popularidad o el uso obligatorio no demuestran valor. El aumento del coste operativo, el esfuerzo manual y el riesgo de incumplimiento revelan un valor en declive."
        },
        {
          "label": "Presentar evidencias medibles de resultado, coste, riesgo y horas de personal para activar una decisión de mejora o sustitución",
          "outcome": "Decisión del ciclo de vida basada en evidencias",
          "verdict": "best",
          "explain": "ITIL Version 5 destaca el desempeño medible y la toma de decisiones informada sobre coste, riesgo, experiencia y sostenibilidad para decidir si continuar, mejorar o retirar."
        }
      ]
    }
  }
}
```

## Estructurar un registro de gestión compartido

Para alinear a Ingeniería, Soporte y Finanzas en una misma oferta, mantenga un registro breve y auditable en lugar de una presentación extensa:

```text
oferta: plataforma de nómina
producto: aplicación de nómina, módulo de informes, entorno de alojamiento
servicio: soporte de ciclos de nómina, administración de accesos, recuperación ante incidentes
resultado: empleados reciben el pago correcto en la fecha de pago
recursos: rotación de soporte de 0.5 FTE, tarifa de licencia del proveedor, calidad del flujo de RR. HH.
responsable de decisión: responsable del servicio de nómina
próxima revisión del ciclo de vida: fin del trimestre
```

Este registro único permite que Finanzas supervise licencias y personal de forma conjunta, da a Soporte claridad sobre el resultado que protegen sus guardias y designa quién tiene autoridad para invertir en correcciones o retirar la oferta cuando el riesgo supera al valor.

### Ejecutar la revisión trimestral de nóminas con evidencias verificables

Durante la revisión trimestral de gobernanza, el propietario del servicio de nóminas contrasta el registro compartido frente a cuatro comprobaciones concretas en lugar de basarse en impresiones optimistas:

1. **Verificación del resultado**: Compruebe si todos los ciclos de pago programados cerraron con exactitud el día de cobro y si las declaraciones legales cumplieron los plazos sin ajustes manuales de emergencia.
2. **Conciliación de recursos y costes**: Sume las cuotas de licencia del proveedor, el gasto de alojamiento en la nube, las horas del turno de soporte (0,5 FTE) y las 30 horas mensuales de conciliación manual de los administrativos para conocer el coste real por ciclo de pago.
3. **Inspección de riesgo y resiliencia**: Revise los cuasi incidentes, las dependencias sin parchear y los puntos únicos de fallo por falta de conocimiento dentro del turno de guardia.
4. **Revisión de experiencia y soluciones alternativas**: Entreviste directamente al personal de nóminas para detectar hojas de cálculo paralelas o quejas repetidas en el centro de servicio que los gráficos de disponibilidad ocultan.

Si el esfuerzo manual permanece por encima del umbral durante dos trimestres consecutivos o aumenta el riesgo normativo, el propietario del servicio emplea estas evidencias para financiar automatización específica o programar una sustitución ordenada, anotando la decisión, el impacto presupuestario y la próxima fecha de revisión en el registro compartido.

### Diferenciar opciones similares del examen en itil-1.1

Los escenarios de examen sobre este objetivo suelen comprobar si usted distingue **salidas** de **resultados** y **proyectos aislados de lanzamiento** de **gestión integral del ciclo de vida**. Cuando dos opciones parezcan constructivas, compárelas con tres filtros:
- Si una opción se centra en terminar el código en plazo y la otra vincula las decisiones de desarrollo con la capacidad real de soporte y el resultado del día de pago, elija la opción de ciclo de vida.
- Si una opción usa inicios de sesión, velocidad de entrega o un 99,95 % de disponibilidad del servidor como prueba de valor y la otra pondera el logro del resultado frente a coste, riesgo y experiencia, elija la opción de valor medible.
- Si una opción trata las horas de ingeniería interna como gratuitas porque los salarios ya se pagan y la otra contabiliza el tiempo de plantilla como recurso finito, elija la opción consciente de los recursos.

:::predict Anticipe antes de comprobar: una aplicación registra un 99,95 % de disponibilidad y 10.000 inicios de sesión diarios, pero exige soluciones manuales constantes para evitar errores de facturación. ¿Demuestra la alta disponibilidad que el servicio aporta buen valor?
No. La disponibilidad mide una salida técnica del producto y el volumen de acceso puede reflejar simplemente uso obligatorio. El valor depende de si el consumidor logra el resultado deseado con un coste, un riesgo y una experiencia aceptables.
:::

:::warning Antipatrones frecuentes de auditoría y examen en la gobernanza del servicio
- **Equiparar producto con servicio**: un binario sano puede fracasar como servicio si fallan el soporte, el aprovisionamiento de accesos o la recuperación.
- **Detener la responsabilidad en la puesta en producción**: la gestión del ciclo de vida continúa durante la operación, la mejora y la retirada final.
- **Omitir los recursos escasos**: los planes que ignoran capacidad del equipo, tarifas de proveedores o calidad de datos fallan bajo carga operativa.
- **Confundir volumen de uso con valor**: los usuarios cautivos generan mucho tráfico incluso cuando la oferta resulta costosa y propensa a errores.
- **Dejar la propiedad de las decisiones diluida entre comités**: colaborar es útil, pero una persona propietaria designada debe responder por continuar, cambiar o retirar la oferta.
:::

:::exam-lens Puntos de decisión del objetivo itil-1.1 de ITIL Foundation (Version 5)
- Clasifique los ejemplos con precisión en producto, servicio, resultado y recurso antes de elegir una respuesta.
- Favorezca las respuestas que reflejan gestión integral del ciclo de vida (del concepto a la retirada) frente a hitos puntuales de lanzamiento.
- Reconozca que la toma de decisiones informada se basa en desempeño medible sobre resultado, coste, riesgo y experiencia, no en popularidad.
- Prefiera las opciones que contabilizan explícitamente recursos finitos y una propiedad de decisión designada.
:::
