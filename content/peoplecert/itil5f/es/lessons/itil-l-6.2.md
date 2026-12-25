---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: es
title: "Gobernanza y capacidad de IA"
summary: "Explicar la gobernanza de la IA y utilizar la evaluación de capacidad para ampliar de forma responsable el uso de la IA dentro del sistema de valor."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de riesgos de IA en un banco minorista
Tres divisiones de un banco regional adoptaron asistentes de IA con rapidez y sin supervisión compartida. En noventa días, operaciones de clientes envió cartas de préstamo redactadas por IA sin revisar, compras pegó contratos confidenciales con proveedores en una herramienta pública no aprobada y marketing proclamó grandes ahorros de tiempo sin ninguna pista de auditoría. La dirección de riesgos rechaza tanto una prohibición total de la IA como el descontrol, e integra en su lugar la **gobernanza de IA** y la **evaluación de capacidad de IA de ITIL** directamente en el sistema de valor de ITIL existente.
:::

## La gobernanza de IA opera dentro del sistema de valor, nunca aislada

La **gobernanza de IA** es el sistema de responsabilidades, políticas, niveles de riesgo, reglas de datos y evidencia de verificación que dirige cómo se selecciona, despliega, supervisa y retira la IA en productos y servicios. De manera crucial, **la gobernanza de IA no opera en aislamiento**:

| Lugar en el sistema de valor | Papel en la gobernanza de IA | Ejemplo operativo en el banco |
|---|---|---|
| **Principios rectores** | Mantiene la IA alineada con el valor, la visibilidad, la sencillez y el apetito de riesgo | Enfocarse en resultados verificados para el cliente y no en la moda |
| **Gobernanza** | Fija niveles de riesgo, fronteras de privacidad de datos, umbrales de aprobación y rendición de cuentas | Los borradores internos de bajo riesgo avanzan rápido; las salidas reguladas o hacia clientes exigen aprobación obligatoria |
| **Cadena de valor y prácticas** | Aplica controles dentro de flujos vivos, contratos con proveedores, revisiones de seguridad y registros de incidentes | Gestión de proveedores revisa términos del proveedor del modelo; seguridad de la información impone flujos aprobados de datos; gestión de incidentes registra errores de IA |
| **Mejora continua** | Muestrea la calidad viva de las salidas, financia brechas de capacidad y retira usos con bajo desempeño | La revisión trimestral del registro de casos de uso amplía los usos probados y detiene los imprecisos |

Distribuir los controles entre la gobernanza y las prácticas existentes impide que la gobernanza de IA se convierta en un comité central saturado que el personal esquiva con herramientas en la sombra. Observe cómo tres prácticas de ITIL absorben de inmediato los riesgos detectados en el banco en noventa días sin inventar una burocracia paralela:
- La **gestión de la seguridad de la información** define puntos finales empresariales aprobados y reglas de anonimización para que compras nunca pegue contratos confidenciales en asistentes públicos de consumo.
- La **gestión de proveedores** evalúa a los proveedores externos de modelos en retención de datos, exclusión de entrenamiento, cifrado y cláusulas de salida antes de que ningún equipo contrate con tarjetas departamentales.
- La **gestión de incidentes y problemas** registra cartas inventadas a clientes o puntuaciones sesgadas como defectos reales de servicio con responsables de causa raíz, en lugar de minimizarlos como rarezas del modelo.

Cuando los controles de IA residen dentro de prácticas normales de servicio, los equipos siguen un único camino familiar de gobernanza desde la propuesta hasta la retirada.

## Laboratorio de decisiones interactivo: escalar la IA con seguridad mediante evidencia de capacidad

Tome dos decisiones consecutivas de gobernanza de riesgos para la dirección de riesgos del banco con el fin de sustituir experimentos descontrolados de IA por capacidad fiable y por niveles.

```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Establecer gobernanza por niveles de IA y preparación de capacidad",
  "prompt": "Tome dos decisiones consecutivas de gobernanza para controlar el riesgo de la IA sin frenar el valor legítimo para el negocio.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Paso 1: Tras descubrir que un equipo pegó contratos de proveedores en una herramienta pública no aprobada y otro envió cartas de IA sin revisar a clientes, ¿qué modelo de gobernanza debe implantar la dirección de riesgos?",
      "choices": [
        {
          "label": "Crear un registro central de casos de uso de IA con niveles explícitos de riesgo (borradores internos de bajo riesgo frente a salidas reguladas o de cliente de alto riesgo), reglas aprobadas de datos, propietarios designados y revisiones muestrales dentro de las prácticas existentes del sistema de valor",
          "outcome": "Gobernanza de IA equilibrada y habilitadora",
          "verdict": "best",
          "explain": "La gobernanza por niveles protege datos regulados y clientes mientras deja avanzar rápido las ayudas internas de bajo riesgo, evitando tanto la exposición temeraria como los rodeos con IA en la sombra.",
          "next": "g2"
        },
        {
          "label": "Imponer una prohibición indefinida en toda la empresa sobre todas las herramientas de IA hasta que un nuevo departamento aislado de IA apruebe manualmente cada prompt individual",
          "outcome": "Genera IA en la sombra y bloquea valor",
          "verdict": "avoid",
          "explain": "Las prohibiciones totales y los cuellos de botella de microaprobación central empujan a los equipos hacia herramientas personales no aprobadas mientras frenan mejoras seguras y verificables de productividad."
        }
      ]
    },
    "g2": {
      "prompt": "Paso 2: Una unidad de negocio pide escalar su asistente de IA al asesoramiento hipotecario regulado el próximo mes. Una evaluación de capacidad de IA de ITIL muestra herramientas sólidas y dirección entusiasta, pero baja calidad de datos y cero muestreo de precisión. ¿Qué debe regir la decisión de escalar?",
      "choices": [
        {
          "label": "Aprobar el escalado inmediato porque las pruebas de referencia del proveedor muestran un 96 % de precisión y la dirección apoya el proyecto",
          "outcome": "Escala por encima del eslabón más débil de capacidad",
          "verdict": "avoid",
          "explain": "Las cifras de referencia del proveedor nunca sustituyen a la propia calidad de datos ni al muestreo interno de precisión. Escalar sobre datos débiles multiplica los fallos de cumplimiento regulatorio."
        },
        {
          "label": "Pausar el escalado al asesoramiento regulado, financiar primero la corrección de los elementos evaluados más débiles (calidad de datos y muestreo de salidas) y ampliar el alcance solo cuando la evidencia en vivo confirme un desempeño seguro",
          "outcome": "Progresión de capacidad guiada por evidencia",
          "verdict": "best",
          "explain": "El modelo de capacidad de IA de ITIL marca el ritmo de adopción reforzando primero el eslabón evaluado más débil (rendición de cuentas, datos, herramientas, competencias o medición) antes de expandirse a casos de mayor riesgo."
        }
      ]
    }
  }
}
```

## Usar el modelo de capacidad de IA de ITIL para dosificar la inversión

El **modelo de capacidad de IA de ITIL** evalúa si una unidad puede operar realmente la IA con seguridad dentro de flujos de valor vivos a lo largo de cinco pilares prácticos:
1. **Liderazgo y rendición de cuentas**: ¿cuenta cada caso de uso de IA con una persona propietaria de negocio designada, un nivel de riesgo y autoridad clara para pausarlo o retirarlo?
2. **Calidad de datos y reglas de acceso**: ¿están limpias, actualizadas, controladas en acceso y libres de fugas sensibles las fuentes de entrenamiento y recuperación?
3. **Herramientas controladas**: ¿están evaluados los modelos aprobados por gestión de proveedores y seguridad de la información con registro activo de prompts y salidas?
4. **Personal capacitado**: ¿sabe el personal operativo verificar borradores de IA, detectar alucinaciones y escalar conductas inesperadas?
5. **Medición de resultados y riesgo**: ¿muestrea el equipo la precisión real de las salidas, el coste de errores y el impacto en clientes en lugar de fiarse de cifras comerciales del proveedor?

Recuerde la regla de ritmo: **su pilar de capacidad más débil marca la velocidad segura de escalado**, nunca la demostración más llamativa de la herramienta. Mantenga un **registro auditable de casos de uso de IA** revisado trimestralmente para ampliar el alcance donde la evidencia muestreada responde y retirar ayudas que no sostienen la calidad.

### Mantener trimestralmente el registro de casos de uso de IA del banco

```text
Registro de casos de uso de IA del banco regional (revisión de gobernanza Q2):
- UC-01 Resumen de operaciones internas: Nivel bajo | Responsable: líder de Operaciones | Precisión 96% -> Ampliar acceso
- UC-02 Revisión de cláusulas de compras: Nivel medio | Responsable: líder Legal | Punto de acceso aprobado aplicado -> Supervisar
- UC-03 Cartas de préstamo para clientes: Nivel alto | Responsable: director de Crédito | Aprobación humana obligatoria activa
- UC-04 Asistente de asesoramiento hipotecario: En espera | Datos deficientes + cero muestreo -> Corregir datos antes de escalar
```

Cada revisión trimestral comprueba la precisión muestreada, el número de incidentes y el estado de cumplimiento de datos de cada entrada. Las herramientas de bajo riesgo y alto desempeño se amplían con fluidez, mientras que propuestas prematuras de alto riesgo como UC-04 permanecen retenidas hasta superar la verificación de calidad de datos y controles muestrales.

### Ajustar los niveles de riesgo a deberes concretos de aprobación y supervisión

La gobernanza por niveles de IA mantiene en marcha las ganancias de productividad de bajo riesgo sin exponer las operaciones bancarias reguladas:
- **Nivel bajo (borradores internos, búsqueda, resúmenes)**: preaprobado dentro de puntos finales empresariales validados con registro de prompts y muestreo mensual de precisión. El personal puede adoptarlo tras completar una breve verificación de manejo de datos de 20 minutos.
- **Nivel medio (apoyo interno a decisiones, revisión de contratos con proveedores)**: exige verificación de fronteras de datos por seguridad de la información, revisión contractual por gestión de proveedores y verificación humana obligatoria antes de que ninguna acción pase a registros oficiales.
- **Nivel alto (cartas hacia clientes, elegibilidad crediticia, asesoramiento hipotecario regulado)**: exige aprobación formal del propietario del servicio, pruebas documentadas de sesgos y alucinaciones, aprobación humana previa en toda comunicación al cliente y un procedimiento de respaldo inmediato si cae la calidad del modelo.

Advierta por qué la clasificación por niveles supera ambos extremos: las prohibiciones totales empujan a los equipos activos hacia herramientas personales no revisadas, mientras que el autoservicio uniforme deja entrar cartas hipotecarias sin validar en buzones regulados de clientes.

### Convertir las brechas de capacidad en trabajo de mejora financiado

Cuando la evaluación de capacidad de IA de ITIL detecta entusiasmo directivo junto a datos deficientes y ausencia de muestreo de precisión (como en UC-04), el banco traduce esas brechas en paquetes de trabajo financiados dentro de mejora continua en lugar de aprobar un despliegue prematuro. Los responsables de datos depuran y etiquetan los repositorios normativos hipotecarios, riesgos define una prueba de referencia de 50 casos contrastados y soporte registra los errores asistidos por IA bajo gestión de incidentes. Solo cuando la precisión interna en vivo y el cumplimiento se mantienen durante dos ciclos de prueba, el consejo de gobernanza autoriza un piloto limitado para UC-04.

### Retirar con limpieza los casos de uso de IA con bajo desempeño

La gobernanza de IA también abarca la **retirada ordenada** cuando un asistente deja de aportar valor neto. Si el muestreo semanal de calidad revela que un asistente genera alucinaciones frecuentes o consume más minutos humanos de revisión de los que ahorra, la persona propietaria designada registra la decisión de retirada en el **registro de casos de uso de IA**, revoca el acceso al punto final mediante seguridad de la información, avisa al personal operativo y archiva los registros de prompts para conservación de auditoría. Tratar la retirada como higiene normal del ciclo de vida impide que experimentos abandonados acumulen exposición silenciosa de seguridad y cumplimiento.

### Diferenciar opciones similares del examen en itil-6.2

Las preguntas de examen sobre gobernanza y capacidad de IA evalúan la integración en el sistema de valor y el ritmo disciplinado de despliegue:
- Descarte opciones que establezcan **silos aislados de gobernanza de IA** o prohibiciones indefinidas generalizadas que fomenten el uso en la sombra.
- Prefiera opciones que integren la **gobernanza de IA dentro de las prácticas existentes del sistema de valor** (gobernanza, gestión de proveedores, seguridad de la información, incidentes y problemas, mejora continua) con **niveles de riesgo** y un **registro de casos de uso de IA**.
- Al escalar una capacidad de IA, marque siempre el paso fortaleciendo el **pilar de capacidad evaluado más débil** con evidencia interna en vivo y no con afirmaciones comerciales del proveedor.

:::predict Anticipe antes de comprobar: ¿por qué deben gobernarse los proveedores externos de modelos de IA a través de las prácticas existentes de **gestión de proveedores** y **seguridad de la información** en lugar de altas informales con tarjeta corporativa de equipo?
Porque los proveedores de modelos tratan datos organizativos, implican condiciones de disponibilidad y precio e introducen obligaciones de retención de datos y cumplimiento idénticas a las de cualquier proveedor tecnológico estratégico. Gobernarlos dentro de prácticas ITIL existentes asegura contratos, fronteras de datos y rutas de incidentes exigibles antes de introducir registros sensibles en la herramienta.
:::

:::exam-lens Puntos de decisión del objetivo itil-6.2 de ITIL Foundation (Version 5)
- Recuerde que la **gobernanza de IA se integra en el sistema de valor de ITIL existente** (políticas en gobernanza, ejecución en cadena de valor y prácticas, revisiones de calidad en mejora continua); nunca opera aislada.
- Emplee **niveles de riesgo** y un **registro de casos de uso de IA** (propietario, datos, nivel de riesgo, precisión muestreada, criterios de retirada) en lugar de prohibiciones totales o permisos sin control.
- Aplique el **modelo de capacidad de IA de ITIL** antes de escalar: identifique y refuerce el **elemento de capacidad más débil** usando evidencia interna real, nunca demostraciones del proveedor por sí solas.
:::
