---
id: cisa-l-5A7
exam: cisa
lang: es
title: Evaluar gobernanza de infraestructura de clave pública
summary: Un certificado del portal de clientes vence durante la renovación y otro certificado interno se emite al servicio
  incorrecto porque solicitante y aprobador son la misma persona.
---
:::brief Caso operativo
El certificado de un portal de clientes vence durante una transferencia de renovación. Otro certificado interno se emitió al servicio incorrecto porque solicitante y aprobador eran la misma persona. Clientes reciben errores de conexión y operaciones no sabe qué sistemas están afectados.
:::

## Entienda funciones y confianza de PKI

La infraestructura de clave pública (PKI) respalda ciclo de vida y uso de certificados de clave pública y material criptográfico relacionado. Según su diseño, ayuda a establecer identidad, proteger comunicaciones o respaldar firmas. El certificado vincula una clave pública con identidad o atributos bajo reglas definidas. La confianza depende del emisor, validación, estado, protección de clave y comportamiento del sistema que confía.

Mapee el ecosistema de certificados. Identifique autoridades internas y externas, procesos de registro, inventarios, aplicaciones, dispositivos, usuarios y sistemas que confían. Incluya servicios automatizados y certificados de proveedores. Determine tipos que respaldan servicios públicos, autenticación, firma de código, correo, dispositivos o comunicaciones internas.

La caída del portal muestra por qué el inventario debe relacionar certificados con dueños y responsables de renovación. Una lista de números de serie sin sistema, propósito, responsable y vencimiento no respalda continuidad. La emisión incorrecta plantea otro asunto: si validación y aprobación evitaron vincular identidad incorrecta.

## Revise emisión y validación de identidad

Las solicitudes deben autenticarse y autorizarse. Examine cómo se verifica solicitante, identidad de sujeto o servicio, propósito y atributos. Determine si el emisor sigue políticas y si otra persona revisa solicitudes sensibles.

Muestree certificados desde solicitud por aprobación hasta despliegue. Compare sujeto, propósito, usos, vigencia y sistema objetivo con requisitos. Revise solicitudes rechazadas, reemitidas, revocadas y excepcionales. Un certificado técnicamente válido puede no corresponder si representa servicio equivocado o concede confianza no prevista.

Examine interfaces de inscripción y automatización. La automatización reduce errores manuales, pero identidades de servicio y plantillas mal configuradas pueden emitir certificados demasiado amplios. Revise cambios, permisos, registros y salvaguardas. Verifique que registros de emisión estén protegidos y disponibles para búsqueda.

## Gobierne claves, certificados y revocación

Las claves privadas necesitan protección acorde a su uso. Identifique generación, almacenamiento, acceso, copia, respaldo y destrucción. Revise si protección de hardware o software corresponde al riesgo y si administradores pueden exportar material. Separar administración de claves de aprobación puede reducir abuso.

Renovación y vencimiento necesitan responsables, alertas, escalamiento y procedimientos probados. Determine si las notificaciones llegan a dueños y operaciones. Inspeccione manejo de certificados perdidos, comprometidos, mal emitidos o innecesarios. Las decisiones de revocación deben comunicarse a sistemas dependientes de forma oportuna.

Evalúe cómo las aplicaciones verifican vigencia y estado. Una autoridad puede publicar información, pero el cliente puede no recuperarla o aplicarla. Revise configuración y evidencia de sistemas críticos. Considere estado en caché, servicio de validación no disponible y comportamiento ante interrupción. Un registro «revocado» no demuestra que la revocación sea efectiva.

## Pruebe dependencias y ciclo de vida

Rastree certificado del portal por inventario, dueño, autoridad, renovación, despliegue, monitoreo y conexión de usuarios. Identifique DNS, balanceadores, API, aplicaciones móviles y almacenes externos de confianza. Determine si identidad del certificado coincide con los puntos que usan las personas.

Una transferencia de renovación puede fallar por alerta ignorada, clave generada en sistema incorrecto, aprobación tardía o despliegue parcial. Examine cronología y control fallido. Verifique la configuración después y pruebe ruta de usuario. No atribuya incidente a un operador si registros demuestran una brecha de proceso.

Evalúe reglas para cambios planeados y urgentes. Un certificado se reemplaza por cambios de aplicación, sospecha de compromiso o reestructuración. Compruebe retiro de certificados obsoletos y si dueños identifican dependencias antes de revocar. Quitar certificado sin analizarlas puede interrumpir servicio; conservar una clave comprometida expone seguridad.

| Control de PKI | Evidencia para examinar | Inquietud de auditoría |
| --- | --- | --- |
| Validación de identidad | Solicitud y aprobación | Solicitante aprueba su propia identidad de servicio |
| Inventario | Dueño, propósito, sistema, vencimiento | Se desconocen dependencias al renovar |
| Protección de clave | Almacenamiento, acceso, respaldo | Clave privada exportable ampliamente |
| Estado | Comportamiento de revocación y validación | Sistema ignora falla al obtener estado |
| Monitoreo | Alertas y escalamiento | Aviso de vencimiento no tiene responsable |

## Evalúe aseguramiento y gobernanza

Revise política, prácticas de certificados, procedimientos, contratos y aseguramiento periódico. Confirme que la gerencia entiende modelo de confianza e impacto de compromiso de autoridad. Evalúe respuesta a clave comprometida o emisión incorrecta: contención, comunicación, reemplazo y revisión posterior.

Use varios tipos de evidencia. El inventario muestra alcance registrado; verificaciones de configuración muestran despliegue; registros de emisión muestran proceso e incidentes revelan debilidades. Compare fuentes para detectar registros faltantes u obsoletos. Muestree servicios públicos críticos y casos internos con dueños distintos.

Para el escenario, determine causa de vencimiento, alcance de emisión equivocada y si aprobación funcionó. Distinga error único de debilidad general de ciclo. Las recomendaciones pueden aclarar propiedad, separar aprobaciones, probar alertas y conciliar inventario con servicios desplegados.

## Compruebe propiedad y señales de renovación

El monitoreo debe relacionar alerta técnica con dueño y acción. Muestree certificados próximos a vencer y rastree aviso, acuse, solicitud, aprobación, despliegue y verificación. Confirme que umbrales den tiempo para proveedores y cambios. Un aviso enviado a un buzón retirado no es eficaz.

Para certificados externos, revise división de tareas. Determine quién valida identidad, controla clave, renueva, despliega y responde a compromiso. Verifique vigencia de contactos y rutas técnicas. Compare un certificado de inventario con un servicio real para detectar registros obsoletos o despliegues no documentados.

## Investigue comportamiento de revocación

Seleccione un certificado revocado o retirado y determine cómo supieron los sistemas dependientes que ya no debían confiar. Revise recuperación de estado y efecto de caché. Compruebe que servicios dependientes no sigan aceptando credencial anterior después del bloqueo previsto.

:::exam-lens Siga confianza desde solicitud hasta sistema dependiente
Evalúe validación, emisión, custodia, inventario, renovación, revocación, monitoreo y respuesta. PKI requiere vinculación correcta y gestión continua de certificados.
:::
