---
id: cism-l-4.b1
exam: cism
lang: es
title: Coordine incidentes con herramientas y guías
summary: Use sistemas de incidentes para conservar cronología, asignar acciones y respaldar decisiones responsables.
---
## Use herramientas para apoyar un flujo gestionado

Las herramientas de incidentes ayudan a reunir alertas, coordinar tareas, proteger evidencia y registrar decisiones. Sistemas de eventos, endpoint, casos o colaboración apoyan respuesta, pero no reemplazan autoridad, criterio empresarial ni proceso claro.

El compromiso está repartido entre chat, endpoint y tickets. Hace falta un caso oficial que enlace evidencia, acciones, dueños y aprobaciones. Otros sistemas pueden seguir en uso, pero referencian identificador y preservan el rastro. Un chat que dice “aprobado” no aclara después qué acción cubría.

Empiece por el flujo. Determine qué necesita el equipo, dónde se guarda, quién accede, cómo se asigna trabajo y cómo se escala. Luego elija herramientas. Comprar orquestación antes de entender proceso automatiza confusión.

## Establezca registro del caso

Capture identificador, fuente, hora, activos, categoría, severidad, hechos, hipótesis, roles, acciones, aprobaciones y enlaces de evidencia. Mantenga contenido pertinente. Proteja datos sensibles y limite acceso. Defina retención con responsables legales y de registros.

Use tiempos consistentes. Sistemas pueden tener zona u hora distinta. Registre hora fuente y normalice para analizar. La diferencia del escenario puede distorsionar secuencia. Revise sincronización y anote incertidumbre.

Enlace registros en vez de copiar datos sensibles. Un ticket apunta a almacén protegido. Adjunte o resuma chat con decisión y participantes. Conserve contexto para reconstruir respuesta sin copias fuera de control.

## Diseñe guías para decisiones

Una guía ofrece secuencia repetible para escenario: condiciones de entrada, comprobaciones, roles, evidencia, contención, comunicación, escalamiento y cierre. Debe permitir criterio ante hechos distintos. Un guion rígido causa daño si no coinciden sus supuestos.

Para cuenta comprometida, valide identidad, examine accesos, conserve registros, contacte dueño, determine alcance y elija contención. No desactive automáticamente toda cuenta con señal parecida si interrumpe servicio crítico. Defina acciones preautorizadas y límites.

| Parte | Ejemplo | Pregunta de control |
| --- | --- | --- |
| Activador | Evidencia creíble de uso indebido | ¿Quién abre el caso? |
| Evidencia | Registros de identidad y aplicación | ¿Cómo se protege y referencia? |
| Decisión | Restringir o suspender cuenta | ¿Quién autoriza y cuál es el efecto? |
| Comunicación | Avisar a servicio y legal | ¿Qué hechos están confirmados? |
| Cierre | Verificar baja y monitorear | ¿Qué demuestra contención? |

## Integre herramientas sin perder control

Integraciones correlacionan alertas, abren casos, completan contexto y asignan tareas. Defina fuentes, permisos, errores y auditoría. Pruebe si preservan hora, identidad y referencias. Un fallo de integración debe llegar a un responsable.

Automatización puede ejecutar acciones preaprobadas. Las de alto impacto requieren umbral y supervisión. Si se aísla un endpoint, defina criterios, excepciones, reversión y aviso. Pruebe falsos positivos y consecuencias. Mantenga decisiones humanas cuando se requiere criterio de riesgo, salvo autorización acotada de gobierno.

Limite privilegio. Analistas necesitan acceso para investigar, no a sistemas ajenos. Separe administración y trabajo de casos. Revise quién puede cambiar registros, cerrar casos o editar guías. Preserve auditoría de acciones relevantes.

## Mantenga cronología confiable

La cronología une observación, decisión, acción y resultado. Incluya origen, hora, actor, caso y confianza. Distinga alerta de conclusión. Ante conflicto, conserve ambos registros e investigue; no sobrescriba.

El líder mantiene resumen actual: hechos, incertidumbre, impacto, contención, decisiones pendientes y siguiente actualización. Evita preguntas repetidas y apoya comunicación. No exponga datos personales innecesarios.

Después, revise herramientas. ¿Llegó alerta al equipo? ¿Estaban completos los casos? ¿La automatización actuó de forma segura? ¿Había acceso a evidencia? Use resultados para actualizar permisos, integraciones, guías y formación.

## Aplique el enfoque del examen

Identifique primero necesidad de proceso. Herramientas deben apoyar evidencia, cronología, dueños y decisiones. Una plataforma no corrige autoridad confusa ni guías incompletas.

La mejor respuesta crea flujo trazable, prueba integraciones, limita acceso y define supervisión humana de automatización relevante. Mantiene registros consistentes para investigación y revisión.

:::brief Cronología del caso
El líder crea un registro y enlaza evidencia de endpoint por identificador. El equipo normaliza horas, registra aprobador y sigue restricción y verificación de cuenta. La revisión actualiza registro y escalamiento de la guía.
:::

## Defina acceso y retención

Los registros pueden incluir detalles personales, vulnerabilidades y evidencia de investigación. Limite acceso a roles con necesidad. Separe permiso para investigar de permiso para modificar o cerrar el caso. Revise accesos después y retire acceso temporal al terminar.

Retenga según requisitos legales, contractuales y de registros. Conserve evidencia el tiempo necesario, no copias sensibles sin propósito. Si una herramienta exporta datos, identifique copia y dueño. Pruebe borrado y archivo.

Administradores no deben cambiar evidencia sin rastro. Registre cambios de configuración, permisos y casos. Un revisor separado puede examinar cambios relevantes. Esto protege confianza en cronología y evita alteración accidental o deliberada.

Planee exportaciones y transferencias antes de la investigación. Un archivo descargado para análisis necesita destino aprobado, control de acceso y limpieza al terminar. El responsable confirma que la copia temporal no queda en un equipo o carpeta compartida fuera de política.

## Ejemplo práctico: caso de compromiso de identidad

Una alerta indica que una cuenta privilegiada inició sesión desde una ubicación inusual poco antes de un cambio en producción. La persona que responde abre un caso, conserva los registros de identidad y de la aplicación, y enlaza el repositorio protegido de evidencia en vez de copiar datos sensibles al chat. La hipótesis inicial es una cuenta comprometida, pero el ticket de cambio muestra una ventana de mantenimiento aprobada.

El responsable del caso pide al administrador de identidad que verifique la autenticación, al dueño de la aplicación que identifique el cambio y al líder del incidente que evalúe si la contención podría interrumpir un servicio crítico. La cronología se normaliza a UTC y registra el origen de cada hora. La cuenta permanece activa solo el tiempo necesario para validar una ruta alternativa de administración previamente aprobada.

La evidencia muestra una sesión válida iniciada antes del cambio aprobado y otra sesión desde un dispositivo no administrado. El responsable revoca la segunda sesión, rota el secreto expuesto y conserva los registros originales. Rechaza un paso del procedimiento que deshabilitaría todas las cuentas administrativas porque excede el alcance confirmado.

El caso se cierra solo después de comprobar que se retiró el acceso, revisar el cambio y confirmar que no hubo sesiones relacionadas. El registro conserva la decisión, la aprobación, las referencias a evidencia y la incertidumbre restante.
