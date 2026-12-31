---
id: cisa-l-5A9
exam: cisa
lang: es
title: Evaluar seguridad móvil, inalámbrica e IoT
summary: Un sensor de campo usa red inalámbrica y una credencial compartida antigua. Su dueño desconoce si el proveedor aún
  actualiza el equipo o si se puede aislar.
---
:::brief Caso operativo
Un sensor de campo usa conectividad inalámbrica y una credencial compartida antigua. Su dueño no confirma si el proveedor aún ofrece actualizaciones ni si se puede aislar. El sensor apoya un proceso comercial, pero no aparece en inventario central de terminales.
:::

## Entienda riesgos de dispositivos y redes

Los dispositivos móviles, inalámbricos e Internet de las cosas (IoT) amplían sistemas más allá de escritorios y servidores administrados. Pueden ser portátiles, estar expuestos físicamente, depender de proveedores, conectarse de manera intermitente o ser difíciles de actualizar. Su seguridad depende de dispositivo, aplicación, red, gestión, datos y entorno físico.

Identifique población y propósito. Incluya teléfonos, tabletas, equipos de campo, sensores, cámaras, controladores, dispositivos ponibles y productos conectados que procesen o transmitan datos organizacionales. Determine quién es dueño, dónde operan, a qué se conectan y qué actividad depende. Dispositivos desconocidos pueden eludir parches y monitoreo.

El sensor falta del inventario. Rastreé compras, despliegue, registro en red, soporte y flujo de datos. Determine si puede afectar seguridad física, operaciones, datos de clientes u otros sistemas. Su tamaño no significa riesgo bajo si puede alterar mediciones o servir de puente a una red confiable.

## Evalúe gestión de dispositivos móviles

Revise inscripción, propiedad, configuración, aplicaciones, cifrado, autenticación, acceso remoto, actualizaciones y respuesta ante pérdida. Distinga dispositivos propios de la organización y personales porque expectativas de privacidad y gestión pueden variar. Confirme que usuarios conocen reglas y excepciones se documentan.

La gestión debe identificar conformidad y permitir acciones proporcionales. Compruebe detección de equipos obsoletos, sin soporte, modificados o sin perfil de gestión. Determine cambios de acceso tras pérdida, salida de empleado o fin de contrato.

Evalúe separación de datos personales y organizacionales. Revise alcance y aprobación de borrado remoto, respaldos, almacenamiento local y soporte. Los controles deben reducir exposición y respetar requisitos laborales y de privacidad. Tener instalada una aplicación no demuestra que el dispositivo esté administrado.

## Revise acceso inalámbrico y segmentación

Mapee redes, puntos de acceso, autenticación, invitados, rutas administrativas y conexiones cableadas. Confirme separación de redes comerciales, visitantes, operación tecnológica y dispositivos cuando exige el análisis. Pruebe rutas representativas o revise evidencia técnica.

Revise aprovisionamiento, cambio y revocación de credenciales e identidades. Las credenciales compartidas dificultan atribución y retiro selectivo. Determine si dispositivos antiguos admiten autenticación más fuerte o tienen restricciones compensatorias y monitoreo. Un nombre oculto o ubicación remota no aporta seguridad significativa por sí solo.

El monitoreo inalámbrico puede detectar puntos no autorizados, conexiones inusuales e incumplimientos. Determine quién revisa y qué respuesta existe. En campo puede haber poco ancho de banda o conexiones intermitentes. Comprenda brechas de monitoreo central y aplique salvaguardas prácticas.

## Evalúe ciclo y soporte del proveedor IoT

Los dispositivos IoT suelen durar años y tener mecanismos limitados de actualización. Revise requisitos de compra, configuración segura, entrega de actualizaciones, avisos de vulnerabilidad, fin de soporte y reemplazo. Confirme responsable de firmware y cómo se prueban y despliegan actualizaciones.

Examine identidad del dispositivo, valores predeterminados, credenciales, interfaces, puertos, servicios y administración remota. Determine si cada dispositivo tiene identidad única y funciones innecesarias deshabilitadas. Inspeccione configuración real o evidencia confiable, no solo folletos.

Dependencias de proveedor pueden incluir tableros, aplicaciones, servidores de actualización, procesamiento y soporte remoto. Revise contrato y arquitectura en uso de datos, aviso de incidentes, acceso, retención y terminación. El servicio puede ser punto único de falla o ruta a sistemas internos. Evalúe monitoreo y retiro de acceso.

| Inquietud del dispositivo | Evidencia | Pregunta de auditoría |
| --- | --- | --- |
| Inventario | Compras, red y gestión | ¿El dueño conoce todo dispositivo conectado? |
| Identidad | Credenciales y aprovisionamiento | ¿Se atribuye actividad a un equipo? |
| Actualizaciones | Avisos y despliegues | ¿Qué ocurre al terminar soporte? |
| Ruta de red | Reglas y pruebas | ¿Alcanza sistemas no relacionados? |
| Respuesta | Aislamiento y reemplazo | ¿Se contiene dispositivo comprometido? |

## Pruebe el escenario del sensor

Rastree identidad, segmento de red, destinos, sensibilidad de datos y función. Revise credenciales y soporte de actualización. Compruebe si registros muestran cambios y si se puede aislar sin interrupción insegura.

Si no se actualiza, determine si gerencia aceptó riesgo y aplicó restricciones, gateway monitoreado o plan de reemplazo. Verifique controles activos. Una excepción escrita sin fecha o responsable no resuelve exposición.

Evalúe validación de datos antes de que influyan en decisiones. Un dispositivo transmite valores plausibles pero manipulados. Cuando corresponda, compare lecturas con mantenimiento y acciones posteriores. Asegúrese de que respuesta preserve evidencia y restaure mediciones confiables.

## Llegue a una conclusión basada en riesgo

Combine inventario, configuración, red inalámbrica, gestión, proveedor y evidencia operativa. Distinga limitaciones técnicas de fallas de control y decisiones gerenciales. Informe si propiedad y soporte están claros, si acceso está limitado y si monitoreo y respuesta actúan a tiempo.

Las recomendaciones pueden asignar propiedad, reemplazar credenciales compartidas, restringir red, confirmar soporte y definir aislamiento y reemplazo. El seguimiento debe probar dispositivo y conexiones reales y confirmar que el dueño entiende riesgo residual.

## Planifique fin de vida del dispositivo

Evalúe soporte durante compras y operación. Registre compromisos de proveedor, ruta de actualización, vida esperada y disparador de reemplazo. Defina cómo conoce el dueño el fin de soporte de modelo o firmware. Para equipos no actualizables, documente aceptación, restricciones, monitoreo y plan financiado de retiro o reemplazo.

Pruebe aislamiento sin causar interrupción insegura. Identifique quién desconecta, qué proceso depende y cómo se comprueba que los datos siguen confiables al reconectar. El ejercicio de recuperación debe incluir proveedor y medidas alternativas o trabajo manual cuando una falla pueda afectar seguridad o producción.

:::exam-lens Incluya terminales no tradicionales
Evalúe gestión móvil, red inalámbrica, identidad, soporte de ciclo, proveedores, monitoreo y contención. Un dispositivo pertenece al límite de seguridad si procesa datos o conecta un servicio comercial.
:::
