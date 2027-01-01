---
id: crisc-l-2A2
exam: crisc
lang: es
title: "Modelado de amenazas y lectura del panorama de amenazas"
summary: "Muestra cómo modelar amenazas contra un sistema o flujo de datos específico, cómo usar bases de conocimiento de adversarios como MITRE ATT&CK y cómo mantener una revisión del panorama de amenazas vinculada a decisiones."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---
:::brief El modelo de amenazas del portal de Meridian Water Authority

Meridian Water Authority presta servicio a 380,000 hogares. Está lanzando un portal de clientes que permite a los residentes ver el consumo, actualizar datos bancarios y reportar fugas mediante una aplicación móvil. Una prueba de penetración del sitio de staging encontró dos problemas de baja gravedad y la junta del proyecto lo considera aseguramiento. El gerente de riesgos señala que la prueba examinó la aplicación después de construida y nadie ha examinado cómo el portal se conecta con la plataforma de facturación y el proveedor de identidad. La junta pide un modelo de amenazas antes de confirmar la fecha de lanzamiento.

:::

## El modelado de amenazas empieza con alcance y límites

NIST SP 800-154 trata el modelado de amenazas como un tipo de evaluación de riesgos. Examina cómo se comportan atacantes y defensores en torno a una entidad lógica específica, ya sea un solo dato, una aplicación, una máquina host, un sistema o un entorno más amplio. Esa lista es una advertencia contra modelar "la organización" de una sola vez. Elija un límite que pueda dibujar y defender.

Para Meridian, la entidad lógica es el portal y los datos que toca: datos de identidad de residentes, historial de consumo, datos de cuentas bancarias y tokens de pago. El modelo empieza con un diagrama de flujo de datos. Muestre dónde entran los datos, dónde se almacenan, qué servicios los leen y dónde salen hacia la plataforma de facturación. Marque cada límite de confianza donde cambia el nivel de control o de confianza.

El modelado de amenazas centrado en datos parte de los datos: pregunte qué datos importarían si se divulgaran, alteraran o no estuvieran disponibles, y luego trace sus rutas.

## Un modelo trabajado para el portal de Meridian

Trabaje el portal en cuatro pasos.

1. Dibuje los flujos de datos y marque los límites de confianza. Incluya la aplicación móvil, la pasarela de API, la base de datos del portal, el adaptador de facturación, el proveedor de identidad y el procesador de pagos.
2. Para cada flujo, pregunte qué intentaría hacer un atacante con los datos. Las preguntas comunes son suplantación, alteración, divulgación, denegación, repudio y escalamiento de privilegios.
3. Registre los controles que ya existen en el flujo, como validación de tokens, cifrado, limitación de velocidad o registro de eventos.
4. Convierta cada brecha en una declaración de amenaza con un actor, una ruta y una consecuencia, y luego decida si tratarla, monitorearla o aceptarla.

La tabla muestra un resultado recortado para tres flujos.

| Flujo | Amenaza | Control existente | Brecha y decisión |
|---|---|---|---|
| Aplicación de residentes a pasarela de API | Token de sesión robado usado desde otro dispositivo | Expiración de token después de 30 minutos | Sin vinculación de dispositivo; añadir comprobación de anomalías en cambios de datos bancarios |
| API del portal a adaptador de facturación | Solicitud inyectada cambia la cuenta de otro residente | Validación de entrada en el número de cuenta | El adaptador confía en la identidad del llamador; añadir solicitud firmada y registro de auditoría |
| Portal a procesador de pagos | Datos de tarjeta interceptados en tránsito | TLS entre servicios | Tokenización no confirmada; exigir evidencia del proveedor antes del lanzamiento |

La prueba de penetración encontró dos problemas de baja gravedad en la interfaz de usuario. El modelo encontró una brecha de confianza entre el portal y el adaptador de facturación que ningún escáner reportaría.

## Usar ATT&CK para probar el modelo contra comportamiento real de adversarios

MITRE ATT&CK cataloga las tácticas y técnicas que usan los adversarios, extraídas de observaciones de actividad real. Su valor para un modelo de amenazas no es una lista de verificación más larga. Es una forma de preguntar cómo se movería un actor motivado por las rutas ya dibujadas. Empiece por el actor y el activo, luego elija las técnicas que encajan con la ruta. No empiece por cada técnica de la matriz.

Para Meridian, tres rutas merecen atención. Un atacante podría obtener las credenciales de un residente mediante una página de phishing que copia el inicio de sesión del portal. Un atacante podría usar un token de API válido para enumerar números de cuenta si la pasarela no limita las solicitudes. Un atacante podría moverse desde una cuenta de proveedor comprometida hacia el adaptador de facturación si el proveedor tiene acceso remoto. Cada ruta se asigna a técnicas de ATT&CK y produce una pregunta sobre telemetría: ¿vería la organización el inicio de sesión desde un dispositivo nuevo, el patrón de enumeración o la sesión del proveedor?

El resultado es una lista corta de brechas de detección y control. ATT&CK describe comportamiento observado de adversarios, y la organización sigue juzgando si es plausible para su sector y sus controles.

## El panorama de amenazas es un filtro, no un feed de noticias

Una revisión del panorama de amenazas recoge lo que ocurre fuera de la organización: campañas contra el sector, nueva explotación de productos en uso, cambios en el riesgo de proveedores e informes creíbles sobre grupos de adversarios. La revisión solo es útil si filtra por relevancia. Una empresa de agua sin aplicaciones web públicas no necesita una sesión informativa sobre técnicas de web shell salvo que sus proveedores operen aplicaciones web para ella.

Construya el filtro a partir de los hechos de la propia organización: tecnologías y versiones en uso, proveedores con datos o acceso, geografías y reguladores aplicables, y amenazas ya vistas en los registros de incidentes. Lea los informes externos frente a esos hechos. Un informe que coincide con la tecnología pero describe un actor sin interés en el sector tiene menor prioridad que uno que coincide con ambos.

Fije una cadencia de revisión y dispare revisiones cuando algo cambie: un nuevo servicio, una fusión, un cambio importante de proveedor o un incidente en el sector. Registre la fecha, las fuentes y los supuestos.

## Del modelo a los escenarios de riesgo y las decisiones

Un modelo de amenazas produce más que un diagrama. Produce declaraciones de amenaza que pueden convertirse en escenarios de riesgo. Un escenario añade el proceso de negocio, la consecuencia probable y la estimación de frecuencia e impacto. El modelo da la ruta; el escenario da el contexto de decisión.

Mantenga los dos artefactos vinculados. Cuando se implementa un nuevo control, la declaración de amenaza registra que la ruta está bloqueada o monitoreada. Cuando cambia la arquitectura, el modelo se revisa antes de aprobar el cambio. La entrada del registro de riesgos puede entonces citar la versión del modelo y las amenazas que cubre.

NIST SP 800-154 trata el modelado de amenazas como parte de la evaluación de riesgos, no como su reemplazo. Un modelo que nunca llega a una calificación, una elección de control o un plan de monitoreo se quedó corto.

## Fallas comunes en el modelado de amenazas

La primera falla es la ampliación descontrolada del alcance. Un equipo intenta modelar cada sistema y produce un diagrama que nadie revisa. Elija un servicio, un flujo de datos o un cambio.

La segunda falla es tratar el modelo como un entregable único. Un modelo describe una arquitectura en un momento dado. Cuando aparece una nueva API de socio o un servicio en la nube, los límites de confianza cambian y el modelo antiguo engaña.

La tercera falla es confundir el modelo con una prueba de penetración o un escaneo de vulnerabilidades. Esas actividades buscan debilidades que existen ahora. El modelo examina cómo un actor podría combinar debilidades y funciones legítimas en una ruta. Un modelo que vive en la presentación de un consultor no se actualizará, así que asígnelo al equipo dueño del servicio.

:::predict Un equipo construye un modelo de amenazas enumerando cada técnica de una base de conocimiento de adversarios y marcando cada una como aplicable. El modelo tiene 90 páginas y ninguna decisión de control ha cambiado. ¿Qué salió mal?

El equipo trató la base de conocimiento como una lista de verificación en lugar de una referencia. ATT&CK describe tácticas y técnicas observadas de adversarios; no dice cuáles aplican a un sistema específico. Un modelo útil parte de los flujos de datos y límites de confianza del sistema y luego usa la base de conocimiento para probar rutas plausibles. El equipo debe recortar la lista a las rutas que coinciden con su arquitectura y preguntar qué controles o monitoreo las detectarían.

:::

:::exam-lens Separar el modelado de amenazas de los escaneos y las pruebas

El modelado de amenazas no es un escaneo de vulnerabilidades, una prueba de penetración ni una evaluación genérica de riesgos, y este objetivo se centra en mantener esas prácticas distintas. Un escenario puede describir una revisión de diseño de sistema, una sesión informativa del panorama de amenazas o un modelo que quedó obsoleto. El método es definir la entidad, mapear flujos de datos y límites de confianza, usar conocimiento de adversarios para probar rutas plausibles y actualizar el modelo cuando cambia el entorno. Las confusiones comunes incluyen tratar una amenaza como una vulnerabilidad, tratar ATT&CK como un marco de controles y suponer que una prueba de penetración es un modelo de amenazas. Otra confusión es filtrar el panorama de amenazas por titulares del sector en vez de por la propia tecnología y exposición de la organización.

:::

:::warning Un modelo sin límite

Un modelo de amenazas que intenta cubrir toda la empresa produce un diagrama demasiado amplio para cuestionarlo y demasiado vago para actualizarlo. Elija una entidad lógica con un responsable claro y un conjunto claro de flujos de datos. Si el diagrama no tiene límite de confianza, no puede mostrar dónde obtiene un atacante un punto de apoyo. Si no tiene responsable, no se revisará cuando cambie la arquitectura.

:::

## De vuelta a la revisión de lanzamiento de Meridian

El plan de lanzamiento tiene cuatro acciones. La pasarela agrega una comprobación de anomalías para sesiones desde dispositivos nuevos y para cambios en datos bancarios. También limita la enumeración de cuentas y alerta sobre patrones inusuales. El adaptador de facturación valida solicitudes firmadas y conserva un registro de auditoría. El procesador de pagos debe aportar evidencia de tokenización antes de que el portal maneje datos de tarjeta reales.

La junta del proyecto mantiene la fecha de lanzamiento solo con estas cuatro condiciones adjuntas. El registro de riesgos nombra la versión del modelo, las brechas y los responsables de resolverlas.
