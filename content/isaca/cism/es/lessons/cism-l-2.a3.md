---
id: cism-l-2.a3
exam: cism
lang: es
title: Evalúe riesgo de información con contexto empresarial consistente
summary: Combine activos, escenarios, impacto, probabilidad y supuestos para decidir.
---
## Parta de una decisión definida

La evaluación de riesgo apoya una decisión: qué servicio mejorar, si lanzar cambio o si un control reduce exposición lo suficiente. Sin propósito, puede volverse una colección de puntajes sin uso administrativo.

El comité hospitalario prioriza tratamiento. No basta poner tres sistemas en un mapa de calor. El portal afecta acceso de pacientes, nómina afecta compensación y radiología apoya decisiones clínicas. Las consecuencias difieren. Dueños describen efectos en servicio, personas, obligaciones y recuperación.

Defina alcance y horizonte. Identifique sistemas, procesos, datos, interfaces, ubicaciones y dependencias incluidas. Declare exclusiones. Aclare si evalúa operación actual, cambio planeado o escenario futuro. No se comparan resultados si un equipo evaluó servicio completo y otro solo un servidor.

## Construya un escenario de riesgo

Describa evento o condición, activos afectados y consecuencia. «Ciberataque» es muy amplio. «Atacante usa identidad de soporte comprometida para alterar el portal, retrasar acceso y exponer registros» ofrece ruta analizable.

Identifique fuentes y eventos de amenaza, vulnerabilidades, controles y efectos. No suponga que una amenaza se vuelve incidente solo por existir. Revise exposición y si salvaguardas previenen, detectan o reducen impacto. Incluya identidad, proveedor, red y procedimientos.

Para radiología, un escenario puede combinar fallo de almacenamiento con recuperación no probada. Otro puede ser alteración no autorizada del flujo de imágenes. Requieren controles y dueños distintos. Un puntaje único dificulta asignar acción.

## Estime probabilidad e impacto con supuestos

Probabilidad e impacto son estimaciones. El método define escalas y evidencia. Probabilidad puede considerar capacidad de amenaza, exposición, frecuencia y control. Impacto incluye atención, retraso, pérdida financiera, consecuencias legales, confianza o seguridad. No use escala numérica sin definir niveles.

| Dimensión | Pregunta | Evidencia posible |
| --- | --- | --- |
| Amenaza y exposición | ¿La ruta es alcanzable o externa? | Arquitectura, logs y proveedor |
| Vulnerabilidad | ¿Qué permite el escenario? | Pruebas, configuración y recorrido |
| Controles | ¿Qué reduce probabilidad o efecto? | Registros, alertas y restauraciones |
| Impacto | ¿Qué resultado empresarial se afecta? | Dueños y dependencias |
| Incertidumbre | ¿Qué supuestos faltan verificar? | Evidencia abierta y límites de prueba |

Use criterios comunes entre servicios, pero no fuerce supuestos idénticos. Un hospital puede aplicar la misma escala de impacto y explicar por qué radiología afecta atención distinta a nómina.

Evite falsa precisión. Si evidencia no sostiene porcentaje, use categoría cualitativa definida y declare confianza. Puntaje 17 no es más exacto que «alto» si entradas son conjetura. Explique base, fuente, fecha e incertidumbre. Sensibilidad muestra cómo cambia decisión si se modifica supuesto.

## Evalúe controles y riesgo residual

Relacione controles con escenario. Pueden reducir probabilidad, impacto o ambos. Existencia no prueba eficacia. Compruebe diseño para ruta relevante, implementación en alcance y operación esperada. Separe evidencia de control y conclusión de riesgo.

MFA en portal puede reducir ciertos accesos indebidos, pero no cubre disponibilidad, cambios privilegiados o acceso de proveedor. Un trabajo de copia de radiología no demuestra restauración en plazo de negocio. Vincule cada salvaguarda con escenario y anote brechas.

Riesgo residual queda después de controles actuales. Compárelo con apetito y tolerancia. Dueño decide aceptar o tratar. Analista aporta evidencia y opciones. Un puntaje no aprueba ni rechaza automáticamente.

## Compare prioridades sin ocultar incertidumbre

Priorice por impacto, probabilidad, urgencia, dependencias y respuesta disponible. Servicio de alto impacto merece atención aunque probabilidad sea incierta. Un plazo regulatorio cambia urgencia. Debilidad de identidad compartida afecta varios servicios. Explique orden, no se limite a color.

La vista de cartera muestra escenario, servicio, controles, riesgo residual, confianza, dueño y tratamiento. Incluya dependencias: una iniciativa puede cubrir varios riesgos o crear cuello de botella. Si métodos difieren, normalice entradas antes de comparar. No promedie escalas incompatibles.

Considere costo de demora y tratamiento. Salvaguarda temporal reduce exposición mientras se planea rediseño. Otra puede ser ineficaz si no atiende causa. Toda medida temporal tiene dueño y fecha de revisión. Registro muestra respuesta provisional y estado objetivo.

## Valide con dueños y evidencia

No evalúe solo en hoja de cálculo. Confirme escenario e impacto con operadores. Pregunte si mapa está vigente, si control funciona en fallo realista y si consecuencia refleja prioridades. Dueño técnico conoce dependencias; líder clínico entiende impacto. Ambos aportan.

Resuelva desacuerdo con evidencia y definiciones. Si se califica «improbable» porque no hubo reportes, compruebe detección. Si se califica «grave» por peor caso hipotético, revise plausibilidad. Se busca evaluación sustentada, no consenso forzado.

Registre cambios. Si falla restauración, actualice control. Si abre nueva sede, revise alcance. Si proveedor cambia soporte, reevalúe límite. Vuelva a analizar al cambiar hechos, no solo anualmente.

Una evaluación también debe mostrar cómo se combinan riesgos. Un proveedor compartido puede ser dependencia de portal y nómina. Una falla común puede aumentar impacto agregado aunque cada servicio tenga controles separados. Describa esa concentración y evite sumar puntuaciones como si fueran pérdidas independientes. La dirección necesita saber si una decisión protege varios servicios, crea un punto común o requiere coordinación entre dueños.

Revise calidad de datos usados para probabilidad. El historial puede reflejar solo eventos que se detectaron y reportaron. Si el monitoreo no cubre una ruta o los equipos no escalan incidentes, «cero eventos» no es evidencia fuerte. Compare fuentes, identifique sesgo de observación y declare qué parte de la conclusión depende de juicio experto. A veces una incertidumbre alta justifica una prueba concreta antes de elegir tratamiento.

Use un registro de decisiones para que el resultado no quede solo en el taller. Anote fecha, participantes, definiciones, evidencia y cambios de calificación. Si el escenario se revisa después de nueva prueba, conserve la comparación para explicar qué dato cambió la decisión.

## Informe para decidir

El informe debe ser breve y utilizable. Presente escenario, servicios, evidencia, incertidumbre, brechas, opciones, dueño y decisión requerida. Defina siglas. Mantenga detalle técnico en anexo.

Separe exposición de estado de acción. «80 por ciento remediado» dice poco si falta trabajo en ruta crítica. Informe si se cumple objetivo de control y evidencia. Si excede delegación, indique quién decide y para cuándo.

## Aplique el enfoque del examen

Empiece con contexto y escenario específico. Identifique activos, amenazas, debilidades, controles, impacto y supuestos. Use criterios coherentes, valide con dueños y muestre incertidumbre. Compare residual con apetito y derive decisión al dueño correcto.

Una evaluación útil explica por qué importa el riesgo y qué acción existe. Mapa de calor, conteo de escáner o puntaje sin contexto no sustituyen escenario y decisión accountable. No afirme más precisión que la evidencia.

:::brief Reunión de prioridad
El comité recibe tres escenarios con escalas comunes. Radiología recibe primero fondos porque falló restauración y su dependencia clínica es alta. El portal mantiene salvaguarda temporal mientras rediseña identidad. Cada dueño tiene disparador ligado a nueva evidencia.
:::
