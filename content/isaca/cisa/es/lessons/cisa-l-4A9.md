---
id: cisa-l-4A9
exam: cisa
lang: es
title: Evaluar gestión de registros operativos de extremo a extremo
summary: Un banco conserva registros de servidores un año, pero aplicaciones e identidad usan horarios distintos y equipos
  separados. Una investigación no puede atribuir un cambio al límite de cliente.
---
:::brief Caso operativo
Un banco conserva registros de servidores, pero los registros de aplicación e identidad usan horarios distintos y responsables separados. Una investigación no puede establecer qué cuenta cambió un límite de cliente.
:::

## Los registros respaldan operación, seguridad y auditoría

Los registros operativos recogen eventos de sistemas, aplicaciones, identidad, redes, bases de datos, trabajos y proveedores. Ayudan a resolver problemas, detectar abuso, verificar cambios y reconstruir actividad. El programa debe definir qué registrar, dónde enviar registros, quién accede, cuánto tiempo se conservan y cómo se investigan alertas.

El banco conserva registros de servidores, pero aplicación e identidad usan horarios distintos y responsables separados. No se puede correlacionar el cambio del límite de cliente. La auditoría debe evaluar cobertura de eventos, marcas de tiempo, identificadores, integridad, retención, acceso y respuesta operativa a través de los límites del servicio.

:::brief Hay un actor, pero no coincide el evento de identidad
El registro de aplicación muestra que la cuenta 781 cambió el límite a las 09:14. El proveedor de identidad registra acceso de esa cuenta a las 09:22. Los equipos usan relojes distintos y la cuenta de aplicación es compartida. La evidencia no identifica confiablemente quién hizo el cambio. El diseño necesita tiempos consistentes e identidades atribuibles.
:::

## Defina eventos importantes

El registro debe seguir riesgo y proceso comercial. Los eventos pertinentes pueden incluir autenticación, cambios de privilegios y configuración, acceso a registros sensibles, aprobaciones de transacción, procesamiento fallido, alertas de seguridad y actividad administrativa. La organización debe identificar qué eventos respaldan objetivos y obligaciones.

Registrar muy poco crea puntos ciegos. Registrar todo sin propósito puede aumentar costos, exposición de privacidad y ruido. Defina eventos, campos, fuentes y uso esperado. Para cambiar un límite, el registro podría necesitar actor, objetivo, valores anterior y nuevo, hora, aprobación, sistema de origen y resultado.

Revise si las fuentes cubren el proceso completo. Si un proveedor de nube registra acceso administrativo pero la organización no puede obtenerlo, la responsabilidad compartida está incompleta. Si un trabajo por lotes actualiza valores, sus eventos deben relacionarse con solicitud inicial y registros resultantes.

## Proteja integridad y acceso de registros

Los registros pueden contener información sensible y evidencia de fallas. Limite acceso y modificación. Cuando sea práctico, separe operaciones comunes de administración de registros. Proteja contra eliminación accidental o alteración no autorizada. El programa debe registrar quién accede o cambia configuración de registro.

Compruebe dónde se almacenan y cómo se transfieren. Un repositorio central mejora correlación, pero crea un servicio y objetivo de acceso críticos. Determine si se cifran cuando corresponde, si se hace cumplir retención y si las fallas de recolección generan alertas.

Evite incluir secretos o datos personales innecesarios. Revise campos y redacción. Seguridad puede necesitar identificadores de cuenta, pero no contenido completo de registros sensibles. Retención y acceso deben seguir propósito y requisitos.

| Control de registros | Pregunta de auditoría | Evidencia |
| --- | --- | --- |
| Selección de eventos | ¿Los datos respaldan objetivos comerciales y de seguridad? | Norma, análisis, muestras de eventos |
| Tiempo e identidad | ¿Se pueden correlacionar eventos con persona y secuencia? | Configuración de tiempo, mapeo, cuentas |
| Recolección | ¿Llegan confiablemente fuentes importantes? | Estado de agentes, métricas, conciliación de fuentes |
| Integridad | ¿Se pueden alterar o borrar registros sin detectar? | Roles, almacenamiento protegido, registros administrativos |
| Retención | ¿Se conservan durante plazo y propósito requeridos? | Ajustes, borrados, excepciones aprobadas |
| Monitoreo | ¿Llegan alertas a responsables y generan acciones? | Reglas, tickets, investigaciones |

## Correlacione registros entre sistemas

La correlación depende de marcas de tiempo, identificadores y contexto consistentes. Los sistemas pueden usar zonas horarias, precisión o fuentes de reloj distintas. Defina cómo sincronizar y representar tiempo. Conserve hora original y normalización aplicada al analizar.

La identidad puede variar entre sistemas. Una persona puede usar identidad federada, cuenta local, cuenta de servicio o identidad del proveedor. Mantenga mapeos que preserven atribución. Las cuentas compartidas dificultan saber quién actuó. Si son inevitables, use registros adicionales y revisión compensatoria.

Pruebe un evento real a través de fuentes. Rastree acceso, autorización, acción de aplicación, actualización de base de datos y notificación. Compare tiempos e identificadores. Si falta un vínculo, determine si otra fuente confiable lo completa. Una colección de registros no es una cronología hasta poder conectar eventos.

## Monitoree, alerte e investigue

La gestión de registros incluye revisión y respuesta, no solo almacenamiento. Defina condiciones de alerta, destinatarios, gravedad, tiempos de respuesta y escalamiento. Los umbrales deben equilibrar detección con volumen. Una cola de alertas no revisadas no es monitoreo eficaz.

Muestree alertas e investigue si se clasificaron, asignaron, resolvieron y vincularon con incidentes o cambios. Compruebe si falsos positivos llevan a ajustar reglas y si eventos omitidos se investigan después de incidentes. Las medidas deben mostrar cobertura, fallas de ingesta, backlog, respuesta y problemas repetidos.

Operaciones necesita registros para salud del servicio. Seguridad puede necesitar otras fuentes y retención. La gobernanza coordina necesidades sin dar acceso innecesario. Un dueño de servicio debe saber cómo obtener registros durante un incidente.

## Evalúe retención y capacidad

La retención debe reflejar necesidades comerciales, operativas, de seguridad y legales. Identifique tipos de registro que necesitan plazos distintos. Elimine registros al terminar el plazo aprobado salvo que aplique una retención justificada. Una regla general de un año puede ser demasiado larga para algunos datos y corta para otra evidencia.

La planificación de capacidad debe considerar volumen, picos, sistemas nuevos y retención. Si se llena almacenamiento, el sistema puede descartar registros o dejar de recogerlos. Monitoree ingesta y crecimiento. Compruebe que haya alertas antes de que la capacidad amenace cobertura.

## Analice el cambio de límite de cliente

El auditor selecciona un cambio de límite y rastrea eventos de identidad, aplicación, base de datos y aprobación. El equipo revisa configuración de reloj, mapeo de cuentas, integridad y si administradores pueden modificar registros. Confirma que el evento de aplicación incluya valores anteriores y nuevos y que se pueda relacionar con aprobación.

Los registros usan relojes distintos y una cuenta compartida. El informe debe indicar que atribución y secuencia no son confiables en este proceso. No debe afirmar sin evidencia que una persona hizo el cambio. Las recomendaciones pueden incluir tiempos consistentes, cuentas individuales, mejores campos de evento y correlación probada.

## Qué evalúa este objetivo

Busque cobertura de eventos basada en riesgo, recolección confiable, integridad protegida, tiempos e identidades consistentes, retención útil y seguimiento de alertas. Los registros respaldan una conclusión solo cuando la organización puede confiar en ellos y correlacionarlos.

:::exam-lens Siga un evento a través de sus fuentes
Elija la respuesta que revisa cobertura, identidad, tiempo, integridad e investigación. La duración de almacenamiento por sí sola no demuestra un programa eficaz de gestión de registros.
:::
