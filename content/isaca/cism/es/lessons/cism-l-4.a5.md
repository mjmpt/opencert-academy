---
id: cism-l-4.a5
exam: cism
lang: es
title: Clasifique incidentes y diríjalos al equipo adecuado
summary: Defina categorías, severidad, evidencia y escalamiento que los equipos puedan aplicar.
---
## Use categorías compartidas para coordinar respuesta

La clasificación ofrece un lenguaje común para describir eventos y dirigir acciones. Las categorías pueden separar acceso no autorizado, malware, exposición de datos, interrupción o infracción de política. La severidad indica impacto y urgencia. Juntas ayudan a determinar dueños, escalamiento, comunicación y manejo de evidencia.

Los equipos clasificaron igual patrón de forma distinta. Antes de culpar, confirme que usaron la misma evidencia, contexto de activos y criterios. Una alerta de poca confianza puede requerir investigación. Una cuenta comprometida con efecto en servicio crítico puede necesitar coordinación inmediata.

El sistema debe apoyar decisiones. Si las etiquetas no cambian quién actúa, rapidez ni datos recogidos, agregan complejidad sin valor. Defina propósito de categorías y niveles.

## Defina criterios de severidad

La severidad puede considerar impacto al servicio, sensibilidad de datos, población, privilegios, actividad, duración y dificultad de recuperación. Los criterios deben ser claros y usables. La puntuación del proveedor puede informar, pero no determinar automáticamente la severidad.

Defina ejemplos y límites. Un inicio sospechoso puede requerir investigación. Compromiso confirmado de cuenta privilegiada puede activar liderazgo y dueño de servicio. Una caída extendida puede exigir continuidad aunque no se confirme hostilidad. Los criterios apoyan seguridad y negocio.

| Criterio | Pregunta | Evidencia |
| --- | --- | --- |
| Impacto | ¿Qué proceso está afectado? | Dueño, estado y acumulación |
| Exposición | ¿Qué datos podrían leerse o cambiarse? | Registros, clasificación y alcance |
| Alcance | ¿Cuántas identidades, sistemas o usuarios? | Inventarios e identidad |
| Urgencia | ¿Sigue el daño o puede crecer? | Actividad, persistencia y plazos |
| Confianza | ¿Qué está confirmado y qué es hipótesis? | Telemetría correlacionada y notas |

No espere certeza perfecta antes de escalar un evento creíble y de alto impacto. La clasificación cambia con la evidencia. Marque provisional la etiqueta inicial cuando aplique. Registre por qué se reclasifica para que la revisión posterior entienda la decisión.

## Cree una ruta clara

Para cada categoría y severidad, señale rol receptor, plazo de respuesta, datos requeridos y ruta de escalamiento. Analistas deben saber cuándo involucrar servicio, legal, privacidad, comunicaciones o ejecutivo. Si no está disponible un equipo, defina ruta alterna.

El sistema de casos debe registrar hora, origen, activo, conducta, confianza, severidad inicial, acciones y dueño. Evite datos sensibles innecesarios. Vincule alertas relacionadas. Varios eventos menores pueden mostrar un problema mayor.

Ante desacuerdo, use proceso definido. El líder de incidentes o autoridad designada revisa evidencia y aplica criterios. La disputa no debe retrasar contención ante amenaza creíble a servicio crítico. Registre decisión temporal y vuelva a evaluarla según cambien hechos.

## Separe eventos, incidentes y crisis

Un evento es una ocurrencia observable. Un incidente cumple criterios de respuesta. Una crisis puede requerir coordinación ejecutiva por impacto amplio. Las organizaciones usan términos distintos, por eso deben definirlos.

Una alerta puede ser falsa, anomalía benigna o evidencia. Investigue sin llamar incidente mayor a cada alerta. En cambio, un evento que afecta seguridad, datos sensibles o disponibilidad crítica quizá requiera escalamiento antes de conocer todo el alcance.

No confunda clasificación con aviso legal. Un incidente grave quizá no active una obligación y uno menor puede cruzar un umbral contractual. Asesores legales y de privacidad evalúan deberes con hechos y plazos.

## Compruebe consistencia y calidad

Revise muestra entre equipos. Compare etiquetas iniciales, evidencia, tiempos de escalamiento y hallazgos posteriores. Si casos similares difieren, determine si faltan criterios, práctica o contexto del sistema.

Mida reclasificaciones, retrasos y campos faltantes. Menos incidentes graves no significa mejora automáticamente. Quizá hay subclasificación. Combine medidas con revisión de casos e impacto empresarial.

Actualice taxonomía si cambia tecnología, amenaza u obligación. Nuevo servicio puede requerir categoría de proveedor o identidad. Mantenga nombres y campos consistentes. Retire etiquetas obsoletas y comunique cambios.

## Aplique el enfoque del examen

Si equipos difieren, establezca criterios comunes con impacto, alcance, urgencia, evidencia y confianza. Defina quién cambia severidad y cómo llega al responsable adecuado. Revise clasificación conforme avancen los hechos.

No dependa solo de puntuación de proveedor ni espere certeza completa para escalar actividad creíble de alto impacto. Separe categoría de aviso legal y asegure acción responsable.

:::brief Calibración
El líder revisa evidencia de ambos equipos, aplica criterios y marca la severidad inicial provisional. Dirige el evento a dueños de identidad y servicio. Al descubrir alcance, cambia categoría y registra motivo y ruta de aviso.
:::

## Calibre categorías entre herramientas y regiones

Herramientas usan etiquetas predeterminadas distintas. Una puede decir crítico y taxonomía empresarial decir alto. Relacione etiquetas locales con definiciones comunes y conserve valor de origen. Así se comparan informes sin fingir equivalencia.

Haga calibraciones con analistas, dueños de servicio y líderes. Presente caso y pida clasificación según criterios. Compare evidencia usada. Si una definición depende de clientes, privilegios o tipo de dato, incluya ejemplos y límites. Revise taxonomía si equipos interpretan la misma regla de forma distinta.

Revise el vínculo con obligaciones. Severidad puede activar escalamiento interno, pero avisos legales o contractuales dependen de hechos particulares. El registro dirige esas preguntas a responsables calificados. La categoría ayuda, pero no sustituye evaluación.

## Registre decisiones provisionales

La clasificación cambia al llegar evidencia. Conserve categoría inicial, responsable y motivo. Cuando se cambie severidad, registre qué hechos variaron y qué escalamiento o comunicación sigue. Esto mantiene rastro y explica por qué se aceleró o redujo respuesta.

La taxonomía no debe ser tan compleja que se busque un manual durante una crisis. Use pocas categorías principales y criterios claros, con subcategorías si ayudan al análisis. Revísela con quienes la usan, incluidos equipos regionales y dueños de servicio.

Al revisar casos cerrados, compare también si la evidencia respaldaba la severidad inicial. Una etiqueta alta puede ser correcta aunque la investigación descarte una intrusión, si la decisión se tomó ante impacto plausible y datos disponibles entonces. El análisis retrospectivo evalúa la calidad de la decisión con la información que existía, no con conocimiento posterior.
