---
id: itil-l-3.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
lang: es
title: "Actividades de adquirir y construir"
summary: "Explique cómo adquirir y construir ofertas, incluidas las decisiones de hacer, comprar o asociarse."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decisión de sustitución de software de flota logística
Una empresa logística regional debe sustituir su antiguo software de planificación de rutas en doce delegaciones. Finanzas analiza tres propuestas muy distintas: una herramienta SaaS estándar con la cuota de licencia más baja el primer año, un desarrollo interno desde cero y una plataforma regional de socio adaptada para tres delegaciones especializadas de cadena de frío. Elegir bien en **Adquirir y Construir** exige evaluar el coste total del ciclo de vida (integración, formación, soporte y condiciones de salida), proteger las actualizaciones del producto estándar mediante disciplina de configuración y demostrar **operabilidad** antes de Transición.
:::

## Comparar Hacer, Comprar y Asociarse sobre el valor total del ciclo de vida

El precio inicial de licencia o el coste de desarrollo muestra solo una parte de la historia financiera y operativa. Una suscripción SaaS que parece un 40 % más barata el primer año suele convertirse en la opción más cara en el tercer año al sumar conectores a medida, formación por delegación, cargos de cambio del proveedor y penalizaciones contractuales de salida. Toda decisión de Adquirir o Construir debe ponderar seis factores en conjunto durante la vida útil de la oferta:
1. **Ajuste al resultado**: ¿Con qué limpieza soporta la opción las restricciones de ruta, normas térmicas y exactitud de despacho de las doce delegaciones?
2. **Coste total del ciclo de vida**: Sume licencias o desarrollo, migración de datos, integración por API, formación del personal, nóminas continuas de soporte y **coste de salida o sustitución contractual** en un horizonte realista de tres a cinco años.
3. **Tiempo hasta el valor**: ¿Con qué rapidez logran las delegaciones mejoras medibles de ruta sin esperar dieciocho meses por un desarrollo propio?
4. **Riesgo operativo y de entrega**: ¿Qué sucede si se marchan desarrolladores internos clave, o si el proveedor SaaS sube precios o retira una función normativa regional?
5. **Competencias internas requeridas**: ¿Posee realmente la empresa las capacidades de ingeniería de producto, parcheo de seguridad y soporte 24/7 necesarias para sostener una aplicación propia a largo plazo?
6. **Flexibilidad de actualización y salida**: ¿Puede la empresa adoptar actualizaciones de seguridad y funcionalidad sin trabas y exportar su historial de rutas sin tarifas prohibitivas si cambia más adelante?

| Opción de aprovisionamiento | Fortaleza principal | Coste oculto de ciclo de vida a valorar antes | Disciplina de gobernanza requerida |
|---|---|---|---|
| **Adquirir (Comprar estándar)** | Menor tiempo hasta el valor, hoja de ruta y soporte del fabricante | Esfuerzo de integración, brechas de ajuste, migración de datos y bloqueo de salida contractual | Preferir **configuración** frente a personalización profunda para conservar actualizaciones |
| **Construir (Hacer internamente)** | Ajuste exacto a normas legales o ventajas competitivas únicas | Nómina continua de ingeniería, parches de seguridad, guardias y riesgo de rotación | Construir **operabilidad** (supervisión, guías operativas, reversión, control de acceso) junto al código |
| **Asociarse (Coadaptar)** | Conocimiento de dominio y entrega regional compartida | Dependencia del socio, derechos compartidos de propiedad/cambio y plazos contractuales de preaviso | Definir límites claros de adaptación, gobernanza conjunta y cláusulas limpias de salida |

### Disciplinar la configuración frente a la personalización en herramientas adquiridas

Cuando las delegaciones piden cambios sobre un producto SaaS estándar, distinga **configuración** (usar ajustes integrados del fabricante, reglas de negocio y campos soportados) de **personalización** (reescribir código nuclear o mantener bifurcaciones a medida). La configuración preserva las actualizaciones automáticas del fabricante y los SLA estándar de soporte. La personalización profunda rompe las rutas de actualización, obliga a costosas pruebas de regresión ante cada parche de seguridad y ata al comprador a contratos exclusivos de mantenimiento. Reserve extensiones a medida estrictamente para mandatos legales verificados o diferenciadores competitivos reales, y simplifique hábitos heredados de delegación para encajar en el estándar siempre que el resultado permanezca intacto.

## Laboratorio interactivo de decisión: elegir y controlar el paso del software de rutas

Trabaje dos decisiones consecutivas de gobernanza en Adquirir y Construir para el despliegue logístico de doce delegaciones.

```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Gobernar la decisión de hacer, comprar o asociarse para planificación de rutas",
  "prompt": "Tome dos decisiones consecutivas en Adquirir y Construir que protejan el valor total del ciclo de vida y la preparación operativa.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Paso 1: El proveedor SaaS estándar ofrece la cuota de licencia más baja el primer año, pero los jefes de delegación exigen reescribir 14 módulos centrales del fabricante para imitar cada particularidad de sus antiguas hojas de cálculo. ¿Qué debe recomendar el propietario del servicio?",
      "choices": [
        {
          "label": "Comparar el coste total del ciclo de vida (integración, formación, soporte y salida) entre opciones, adaptar el producto estándar mediante configuración solo para reglas legales o de resultado reales y pilotar en una delegación antes del despliegue global",
          "outcome": "Protege el ajuste estándar y el valor del ciclo de vida",
          "verdict": "best",
          "explain": "La configuración conserva el soporte del fabricante y las futuras actualizaciones manteniendo honesto el coste total de ciclo de vida. Un piloto en una delegación expone brechas operativas antes de comprometer a toda la flota.",
          "next": "a2"
        },
        {
          "label": "Firmar de inmediato la licencia SaaS más barata del primer año y pagar al fabricante para personalizar a fondo los 14 flujos heredados",
          "outcome": "Destruye la ruta de actualización y oculta costes de ciclo de vida",
          "verdict": "avoid",
          "explain": "Personalizar en profundidad un producto estándar rompe futuras actualizaciones, dispara tarifas continuas de soporte y anula la ventaja económica de comprar estándar."
        }
      ]
    },
    "a2": {
      "prompt": "Paso 2: Desarrollo termina todas las funciones de optimización de rutas dos semanas antes, pero aún no se han construido ni probado las alertas de supervisión, las guías operativas de delegación ni los procedimientos de reversión. Ingeniería pide pasar directamente a Transición el lunes. ¿Cómo debe decidir usted?",
      "choices": [
        {
          "label": "Aprobar Transición de inmediato puesto que todas las funciones superaron pruebas unitarias y Soporte podrá redactar guías tras el lanzamiento",
          "outcome": "Entrega un servicio inoperable a Transición",
          "verdict": "avoid",
          "explain": "Una construcción funcionalmente completa sin supervisión, guías operativas, controles de acceso ni reversión probada convierte el día de lanzamiento en una fábrica de incidentes."
        },
        {
          "label": "Retener la puerta de salida hasta verificar los artefactos de operabilidad (paneles de supervisión, reversión probada, guías de soporte y traspaso formado al centro de servicio) junto con las funciones",
          "outcome": "Exige operabilidad integrada",
          "verdict": "best",
          "explain": "Los entregables de Adquirir y Construir incluyen desde el inicio artefactos de operabilidad y preparación para Transición, no solo código operativo o pantallas configuradas."
        }
      ]
    }
  }
}
```

## La operabilidad como entregable innegociable de Construcción

Ya sea comprando, construyendo o asociándose, **Construir nunca termina cuando compila el código**. La operabilidad debe diseñarse y probarse dentro de Adquirir y Construir antes de iniciar Transición:
- **Telemetría y alertas**: Comprobaciones automáticas de salud, umbrales de latencia y alertas de fallo en flujos de despacho visibles en paneles operativos compartidos.
- **Despliegue y reversión probados**: Pasos de vuelta atrás documentados y ensayados en preproducción para revertir en minutos una tabla de rutas defectuosa sin dejar paradas doce delegaciones.
- **Pruebas de seguridad, acceso y recuperación**: Controles de acceso por rol por delegación, simulacros verificados de copia/restauración y guías de errores conocidos listas para analistas de primera línea.
- **Traspaso formado a soporte**: Personal del centro de servicio y coordinadores de delegación entrenados en fallos frecuentes de despacho antes de abrir el primer piloto en vivo.

### Controlar el despliegue en doce delegaciones con un piloto en una sola delegación

En lugar de atarse a un contrato corporativo para doce delegaciones basado en promesas comerciales, el propietario del servicio logístico estructura Adquirir y Construir en torno a una puerta medible de salida:

```text
Registro de salida de Acquire y Build (plataforma de planificación de rutas):
- Combinación de aprovisionamiento: núcleo SaaS estándar configurado para 9 depósitos y módulo de cadena de frío del socio para 3 depósitos
- Coste del ciclo de vida: TCO de 3 años modelado (licencias + integración API + formación + cláusula de exportación de datos al salir)
- Personalización: descartadas 12 de las 14 particularidades heredadas de las hojas de cálculo; configuradas 2 reglas legales de cadena de frío
- Operabilidad: umbrales de alerta, rollback probado (< 15 min) y runbooks de los depósitos verificados en el piloto
- Regla de paso: Transition para varios depósitos solo comienza cuando un piloto de 14 días supera las comprobaciones de operabilidad y el SLA de despacho
```

Si el piloto en una delegación detecta falta de alertas GPS o gestión confusa de excepciones térmicas, se corrige barato dentro de Construir antes de que dependan once delegaciones más.

### Gestionar dependencias de socios y cláusulas de salida antes de firmar

Cuando la organización se asocia con un proveedor regional para capacidades especializadas, como adaptar rutas de cadena de frío en tres de las doce delegaciones, la gobernanza de Adquirir y Construir debe cerrar límites comerciales y operativos antes de integrar código:
- **Límite del alcance de adaptación**: Especifique qué reglas de frío se configuran dentro del módulo del socio frente a qué se programa a medida, y confirme quién mantiene esas extensiones cuando cambian las API de la plataforma base.
- **Protocolo compartido de incidentes y cambios**: Defina tiempos de respuesta y propiedad conjunta de triaje cuando falla una alerta térmica entre el planificador SaaS central y el módulo de frío del socio.
- **Salida limpia y portabilidad de datos**: Exija formatos estándar de exportación del historial de rutas, ventanas documentadas de obsolescencia de API y tarifas fijas de apoyo en transición para evitar un bloqueo prohibitivo si cambia de proveedor en el año cuatro.

### Verificar la operabilidad integrada mediante un simulacro real

Las listas en papel por sí solas no demuestran operabilidad. Antes de salir de Adquirir y Construir, el equipo logístico ejecuta un simulacro práctico de fallo en entorno de pruebas: simula la importación corrupta de horarios de una delegación, confirma que la telemetría automática lanza una alerta en menos de cinco minutos, verifica que el analista de soporte localiza la guía exacta de error conocido, comprueba que los registros de auditoría de acceso anotan limpiamente la acción del operador y ejecuta la reversión a la tabla previa en menos de quince minutos. Superar esa prueba real asegura que Transición recibe un servicio operable y soportable, no un conjunto sin probar de funciones.

### Diferenciar opciones similares del examen en itil-3.3

Las preguntas sobre Adquirir y Construir evalúan realismo financiero, disciplina de actualización y operabilidad integrada. Aplique tres reglas para elegir la opción correcta:
- Rechace opciones que comparen propuestas únicamente por **cuota del primer año** o **horas iniciales de desarrollo**; exija **coste total del ciclo de vida**, incluyendo integración, soporte continuo, formación y condiciones de salida.
- Prefiera **configuración estándar** (y simplificación de hábitos heredados) frente a personalización profunda de productos comerciales para proteger soporte del fabricante y actualizaciones.
- Rechace respuestas que pasen código a Transición antes de verificar **artefactos de operabilidad** (supervisión, reversión probada, controles de seguridad, guías operativas y soporte formado).

:::predict Anticipe antes de comprobar: ¿por qué advierte firmemente ITIL contra la personalización profunda de un producto comercial adquirido cuando una configuración estándar más una ligera adaptación del proceso lograrían el mismo resultado de negocio?
Porque **la personalización profunda rompe las rutas estándar de actualización**, multiplica el coste de pruebas de regresión en cada parche del proveedor y debilita el soporte estándar del fabricante, convirtiendo una compra económica en una deuda permanente de mantenimiento.
:::

:::exam-lens Puntos de control del objetivo itil-3.3 de ITIL Foundation (Version 5)
- Evalúe decisiones de **Hacer, Comprar y Asociarse** por **coste total del ciclo de vida** (licencia/desarrollo, integración, formación, soporte y **condiciones de salida**), ajuste, rapidez, competencias y riesgo, nunca solo por precio del primer año.
- Favorezca la **configuración** frente a la personalización pesada para proteger actualizaciones estándar del producto y soporte del proveedor.
- Trate los **artefactos de operabilidad** (supervisión, reversión probada, guías operativas, seguridad y soporte formado) como **criterios obligatorios de salida de Adquirir y Construir** antes de iniciar Transición.
:::
