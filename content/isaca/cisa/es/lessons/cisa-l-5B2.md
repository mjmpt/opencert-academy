---
id: cisa-l-5B2
exam: cisa
lang: es
title: Analizar métodos de ataque a sistemas de información
summary: Varias cuentas de clientes muestran restablecimientos inusuales tras comprometerse el correo de un proveedor, pero
  respuesta solo revisa alertas de malware en laptops internas.
---
:::brief Caso operativo
Varias cuentas de clientes muestran restablecimientos de contraseña inusuales tras comprometerse el correo de un proveedor. El equipo de incidentes se concentra en alertas de malware de laptops y no mapeó acceso del proveedor a flujos de identidad de clientes. Se deben evaluar rutas plausibles y evidencia necesaria.
:::

## Piense en rutas de ataque, no etiquetas aisladas

Los ataques usan personas, procesos, tecnología y confianza para alcanzar un objetivo. El auditor entiende métodos pertinentes para evaluar riesgo y probar controles, no para enseñar pasos de explotación. Identifica cómo se exponen activos, qué salvaguardas deben limitar o detectar actividad y si la organización responde.

Comience con activos, fuentes de amenaza, vulnerabilidades e impacto. Un atacante puede buscar dinero, interrupción, espionaje o acceso no autorizado. Puede ser actor externo, empleado, grupo criminal, proveedor comprometido o automatización. La vulnerabilidad puede ser técnica, de proceso o conducta. El análisis vincula esos elementos en una ruta plausible y consecuencia comercial.

El caso del correo exige ampliar perspectiva más allá de malware en terminales. Una cuenta comprometida puede habilitar solicitudes de restablecimiento, ingeniería social o abuso de flujos confiables. Mapee permisos, verificación de identidad, comunicaciones y recuperación de cuenta. Determine qué evidencia indicaría si el correo participó.

## Reconozca categorías de métodos

Ataques a credenciales buscan autenticación mediante robo, reutilización, phishing, ingeniería social o abuso de recuperación. Evalúe comprobación de identidad, autenticación multifactor, límites, monitoreo, aprobación de recuperación y aviso. Un inicio fuerte puede quedar anulado por restablecimiento débil o canal de soporte demasiado confiable.

Malware y código malicioso pueden llegar por archivos, descargas, software comprometido o medios extraíbles. Evalúe prevención, controles de aplicaciones, parches, detección de terminal, monitoreo y respuesta. No toda intrusión usa malware; ataques de nube e identidad pueden usar interfaces legítimas y credenciales válidas.

Explotar vulnerabilidades puede implicar software sin parches, configuración insegura, servicios expuestos o falla de componente de proveedor. Revise descubrimiento, corrección basada en riesgo, pruebas, salvaguardas y excepciones. Una puntuación no determina prioridad comercial: importan exposición, explotación posible, datos y criticidad.

La ingeniería social manipula para revelar información, aprobar acciones o eludir controles. Evalúe verificación, procedimientos de pago o restablecimiento, capacitación, devolución de llamada y escalamiento. Uso indebido interno puede implicar acceso legítimo con propósito no autorizado; por eso importan acceso y monitoreo.

Métodos de denegación pueden apuntar a capacidad, dependencias, proveedores o procesos. Revise resiliencia, límites, alternativas, coordinación y comunicación. La cadena de suministro puede afectar software, servicios, actualizaciones o procesos confiables. Mapee dependencias y límites de aseguramiento.

## Relacione métodos con evidencia

Formule hipótesis comprobable. Para restablecimientos inusuales identifique cuentas, canales, tiempos, señales de identidad, aprobadores, ubicaciones y actividad posterior. Preserve registros según procedimientos. Compare correo del proveedor, tickets, autenticación, avisos y cambios de acceso.

Separe hechos de supuestos. La coincidencia temporal con compromiso del proveedor no prueba causalidad. Determine si registros están completos y atribuyen acciones. Si se usó identidad compartida, quizá no se pueda atribuir. Declare la limitación y recomiende trazabilidad si importa.

Evalúe controles frente a ruta plausible. ¿Se verificó al solicitante por canal independiente? ¿Se marcaron restablecimientos inusuales? ¿El proveedor podía acceder a identidad? ¿Se protegieron cuentas afectadas? Relacione cada pregunta con política, riesgo y evidencia.

| Elemento de ruta | Evidencia | Pregunta de control |
| --- | --- | --- |
| Punto de entrada | Acceso del proveedor, correo, terminal | ¿Se gobiernan y monitorean identidades externas? |
| Cambio de identidad | Solicitud e historial de aprobación | ¿Se verifica identidad independientemente? |
| Acceso o privilegio | Cambios de roles y cuentas | ¿Se revisan cambios de alto impacto? |
| Detección | Alertas y triage | ¿Se investigan patrones inusuales? |
| Impacto y recuperación | Informes y correcciones | ¿Se contiene exposición y restaura servicio? |

## Evalúe salvaguardas informadas por amenazas

Los controles deben atender escenarios plausibles y no ser una lista desconectada. Compare evaluaciones, inteligencia, arquitectura, acceso, monitoreo, capacitación, proveedores y respuesta. Determine cómo se actualizan controles cuando cambian métodos o dependencias.

La inteligencia ayuda a priorizar, pero puede ser genérica. Examine relevancia para activos y exposición. Suscribirse a una fuente no demuestra uso. Revise ejemplos donde una señal llevó a decisión, detección, parche o comunicación.

Evalúe si respondedores tienen guías y autoridad para distintos ataques. Comprometer credenciales puede requerir contener cuenta, revocar sesión, proteger clientes, coordinar proveedor y preservar evidencia. Respuesta a malware no cubre todo evento de identidad o cadena. Los ejercicios prueban funciones y flujo entre áreas.

## Forme juicio de auditoría

El auditor no predice cada acción. Evalúa si se identifican métodos plausibles, exposición, salvaguardas pertinentes, detección y respuesta. Examine diseño y operación, y verifique afirmaciones con registros y pruebas controladas.

En este caso, concéntrese en proveedor y flujo de restablecimiento y determine si se confirma o descarta abuso. Si falta evidencia, concluya brecha de registro o proceso, no una infracción afirmada. Recomiende verificación independiente, alcance de cuenta, correlación y ejercicios coordinados.

## Use escenarios para validar supuestos defensivos

Un ejercicio de mesa puede probar si equipos reconocen una ruta entre límites de confianza. Presente compromiso de cuenta de proveedor, restablecimiento inesperado y transacción posterior. Pregunte qué evidencia buscan, quién actúa y cuándo escalan. Observe si se concentran en una alerta o correlacionan identidad, correo, aplicación y proveedor.

No revele credenciales reales ni ejecute acciones no controladas en producción. Defina objetivo y límites, use cuentas sintéticas y registre decisiones. Después compare respuesta con guías y asigne mejoras. Puede revelar brecha aunque no se encuentre actividad maliciosa.

## Distinga evidencia técnica de atribución

Conductas similares pueden venir de actores distintos o procesos normales. Una IP, agente de usuario o familia de malware no identifica por sí sola quién actuó o por qué. Corrobore señales con registros de cuentas, terminales, proveedor y negocio. Documente confianza y alternativas. Las decisiones de contención deben considerar incertidumbre y posible daño.

:::exam-lens Siga amenaza, debilidad y efecto comercial
Evalúe rutas plausibles, vulnerabilidades, controles, detección, evidencia y respuesta. Relacione métodos técnicos o humanos con activos y resultados comerciales en riesgo.
:::
