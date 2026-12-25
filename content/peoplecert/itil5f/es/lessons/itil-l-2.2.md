---
id: itil-l-2.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-2.2]
lang: es
title: "Factores internos y externos a través de las dimensiones"
summary: "Analice los factores internos y externos que influyen en las cuatro dimensiones."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["four dimensions", "Organizations and People"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de planificación para soporte vespertino bancario
Un banco regional quiere lanzar soporte vespertino ampliado para cuentas de pequeñas empresas después de que un competidor introdujera alta instantánea desde el móvil. Internamente, el banco afronta escasez de personal en turno de tarde, pantallas heredadas de verificación de identidad y una política de riesgo redactada estrictamente para horario comercial de sucursal. Externamente, entran en vigor nuevas normas bancarias para pymes, un proveedor central de software subió las cuotas anuales un 18 % y los empresarios esperan servicio móvil prioritario. Antes de financiar el despliegue, la dirección debe separar **factores internos** de **factores externos** y mapear cada presión directamente sobre las **cuatro dimensiones**.
:::

## Separar factores internos de factores externos

Las cuatro dimensiones no operan en el vacío. Tanto las restricciones internas como las fuerzas externas (a menudo examinadas mediante **PESTLE**: factores Políticos, Económicos, Sociales, Tecnológicos, Legales y Ambientales) reconfiguran de manera continua el coste, el riesgo y el diseño del servicio.

| Clasificación | Origen y control | Ejemplos en el escenario bancario | Respuesta de gestión correcta |
|---|---|---|---|
| **Factor interno** | Se origina dentro de la organización; es controlable por un propietario interno responsable (aunque cambiarlo resulte lento políticamente) | Escasez de personal vespertino, verificación de identidad heredada, política de riesgo limitada a horario de sucursal | Asignar un propietario interno, financiar un cambio o contingencia concreta y supervisar su cierre |
| **Factor externo** | Presiona desde fuera de la organización; no puede ordenarse directamente | Nueva regulación bancaria pyme, lanzamiento móvil competidor, subida del 18 % del proveedor, expectativa móvil | Adaptar diseño del servicio, renegociar condiciones con socios, cubrir capacidad o ajustar alcance |

Preste atención a una frontera sutil de clasificación: **separe el detonante externo de la respuesta interna**. Una subida de tarifas del proveedor o una nueva ley bancaria es un **factor externo**; rediseñar aprobaciones internas o reorganizar turnos para absorberlo es una **respuesta interna** con un propietario interno designado.

Observe por qué esta distinción cambia la rendición de cuentas en la práctica. Cuando un directivo llama «restricción externa» a una política interna lenta de riesgo, los equipos la tratan como intocable y cancelan el soporte de tarde. Clasificar la política correctamente como **interna** nombra al responsable de Riesgos como propietario y abre opciones concretas: límites acotados de transacción vespertina, controles automáticos antifraude y autoridad de aprobación actualizada. A la inversa, cuando un equipo trata una nueva normativa bancaria nacional como algo negociable en un comité interno, desperdicia semanas antes de que Asesoría Jurídica imponga plazos legales obligatorios.

Examinar las categorías **PESTLE** ayuda a detectar presiones externas antes del lanzamiento:
- **Político y Legal**: Nuevas protecciones bancarias para pymes, deberes de retención de auditoría y plazos legales de respuesta a disputas.
- **Económico**: Alza anual del 18 % en licencias del proveedor central y tarifas ajustadas del mercado laboral vespertino.
- **Social y Tecnológico**: Propietarios de pequeñas empresas trabajando fuera de horario que esperan alta móvil instantánea y estado en vivo.
- **Ambiental**: Menor necesidad de desplazarse en coche a sucursales físicas para verificaciones rutinarias de tarde.

## Mapear factores sobre las cuatro dimensiones

Listar tendencias externas en una presentación no logra nada hasta mapear cada presión sobre la dimensión o dimensiones y la métrica de resultado que amenaza:

| Factor | Origen | Dimensión principal presionada | Decisión interna financiada |
|---|---|---|---|
| Escasez de personal vespertino | Interno | **Organizaciones y Personas** | Financiar cobertura rotatoria de tarde y formación cruzada de especialistas de sucursal |
| Verificación heredada de identidad | Interno | **Información y Tecnología** | Automatizar verificación de identidad por API vespertina para evitar detenciones |
| Política de riesgo en horario de sucursal | Interno | **Flujos de valor y Procesos** | Actualizar reglas de aprobación de riesgo para umbrales de horario ampliado |
| Nueva regulación pyme | Externo (Legal) | **Flujos de valor y Procesos** + **Organizaciones y Personas** | Integrar avisos obligatorios de cumplimiento en guiones de alta |
| Subida del 18 % del proveedor central | Externo (Económico) | **Socios y Suministradores** | Revisar niveles de contrato, recortar módulos sin uso y negociar tope plurianual |
| Lanzamiento móvil de competidor | Externo (Social / Tech) | **Flujos de valor y Procesos** + **Información y Tecnología** | Priorizar velocidad de alta móvil y confirmación clara de estado |

## Mantener un registro vivo de factores en lugar de un taller único

Los mercados externos, la regulación y las condiciones laborales cambian cada trimestre. Un cartel PESTLE creado una sola vez al arrancar el proyecto queda obsoleto en meses y obliga a reaccionar en modo crisis.

Una gobernanza madura mantiene un **registro ligero de factores** ligado a la planificación trimestral:
- Cada factor relevante indica su **origen** (interno frente a externo), **fecha de evidencia** (aviso regulatorio, carta del proveedor) y **dimensión presionada**.
- Cada factor tiene un **propietario de seguimiento** y un **disparador de revisión** (por ejemplo, renovación del proveedor menos 120 días o publicación de borrador normativo).
- Los factores que no pueden cambiarse de inmediato llevan un **registro explícito de contingencia o aceptación de riesgo** en vez de optimismo silencioso.

```text
Extracto del registro de factores de la banca nocturna:
- Factores internos: cobertura de personal (responsable de Operaciones), verificación de ID heredada (responsable técnico), horario de política (responsable de Riesgos)
- Factores externos supervisados: aviso normativo (Legal, revisión Q3), renovación del proveedor +18% (responsable de proveedores, T-120d)
- Regla: la fecha de lanzamiento queda condicionada hasta financiar las respuestas internas de las cuatro dimensiones
```

### Validar la preparación antes de abrir el soporte vespertino

Antes de fijar una fecha pública de apertura para el soporte vespertino ampliado, el responsable de planificación audita el registro de factores con cuatro comprobaciones:
1. **Confirmación de propietarios**: Confirme que cada restricción interna (turno vespertino, API automatizada de identidad, política revisada de riesgo vespertino) tiene propietario designado, horas financiadas y fecha verificada de cierre.
2. **Alineación con plazos externos**: Verifique con Legal que los avisos obligatorios de cumplimiento coinciden exactamente con la fecha de entrada en vigor de la nueva normativa pyme.
3. **Revisión de margen con proveedor**: Confirme si la revisión de niveles contractuales del gestor de proveedores compensa el alza del 18 % antes de que el volumen vespertino aumente el consumo de licencias.
4. **Disparador continuo de vigilancia**: Programe la siguiente revisión trimestral de factores y mantenga activa la alerta T-120 días de renovación para que cambios externos nunca sorprendan a la operación.

### Trazar impactos en cascada cuando chocan factores externos e internos

Las presiones externas rara vez golpean una sola dimensión aislada. Cuando los empresarios exigen alta móvil instantánea (**factor externo Social/Tecnológico**) justo cuando una nueva ley bancaria endurece la prueba de identidad (**factor externo Legal**), ambas fuerzas externas chocan directamente con las pantallas heredadas de verificación (**Información y Tecnología**) y las reglas de aprobación de sucursal (**Flujos de valor y Procesos**). Mapear juntas ambas presiones garantiza que el banco no lance una pantalla rápida que incumpla controles legales ni mantenga aprobaciones lentas que empujen a las pymes hacia la competencia.

### Diferenciar opciones similares del examen en itil-2.2

Los escenarios sobre factores internos y externos evalúan precisión de clasificación y disciplina de propiedad:
- Clasifique cultura organizativa, sistemas heredados, falta de personal y políticas internas como **factores internos** (controlables dentro de la organización, aunque tarden en cambiar).
- Clasifique leyes, reguladores, competidores, precios de mercado y tendencias macro laborales o tecnológicas como **factores externos** (fuerzas PESTLE que exigen adaptación en vez de mando directo).
- Elija respuestas que mapeen cada factor material sobre las **cuatro dimensiones** afectadas, asignen un propietario de respuesta interna y mantengan una cadencia viva de revisión frente a una diapositiva única inicial.

:::predict Anticipe antes de comprobar: un gerente de operaciones dice «nuestra anticuada política de riesgo de horario de sucursal es una restricción externa que no podemos cambiar antes de lanzar la banca vespertina». ¿Cómo debe clasificar esa política el responsable de planificación?
**Como un factor interno.** Aunque una política interna parezca lenta o rígida políticamente, está redactada y gobernada dentro de la organización, lo que significa que un propietario interno de riesgo puede revisarla, modificarla o conceder excepciones acotadas para operaciones vespertinas (a diferencia de una ley externa dictada por reguladores).
:::

:::warning Errores frecuentes de análisis de factores en revisiones de gobernanza
- **Etiquetar hábitos internos difíciles como «externos»**: sistemas heredados y políticas internas antiguas tienen propietarios internos capaces de cambiarlos.
- **Tratar regulación o precios de mercado como controlables**: las organizaciones se adaptan a factores externos mediante respuestas internas con dueño; no dan órdenes a reguladores ni competidores.
- **Listar tendencias PESTLE sin impacto en dimensiones**: tendencias sin mapear producen comentarios en lugar de decisiones concretas de plantilla, flujo, tecnología o proveedores.
- **Analizar el entorno una sola vez al lanzar**: sin un disparador recurrente de revisión, los cambios regulatorios y de proveedor llegan como emergencias.
:::

:::exam-lens Puntos de control del objetivo itil-2.2 de ITIL Foundation (Version 5)
- Clasifique con precisión los factores como **internos** (controlables dentro de la organización) frente a **externos** (fuerzas PESTLE que presionan desde fuera).
- Distinga un **factor externo** (como una subida de tarifa del proveedor o una nueva ley) de la **respuesta interna** (rediseñar flujos, financiar personal, renegociar términos).
- Prefiera respuestas que mapeen cada factor relevante directamente sobre las **cuatro dimensiones** afectadas, un propietario responsable y una cadencia recurrente de revisión.
:::
