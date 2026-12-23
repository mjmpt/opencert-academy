---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: es
title: "Proteger aplicaciones en el borde: AWS WAF, Shield, CloudFront y autorización de API"
summary: "Elija un control de borde, verifique un despliegue escalonado de AWS WAF y mantenga la autorización de la aplicación vinculada a los permisos del llamador."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un cambio de protección de pago bloquea a clientes legítimos
Una empresa de entradas añade un grupo de reglas de AWS WAF antes de su próxima venta. Una prueba en preproducción marca una solicitud de compra legítima. El punto de entrada público de CloudFront debe seguir enrutando las solicitudes válidas, y los detalles privados de los pedidos deben seguir accesibles solo para el cliente autenticado correcto. El ticket de cambio necesita evidencia independiente para el filtro, la ruta de origen y la autorización del cliente.
:::

## Decida qué control gestiona cada solicitud

| Requisito | Servicio o control | Verificación |
|---|---|---|
| Inspeccionar y aplicar políticas a solicitudes HTTP | Paquete de protección de AWS WAF, también llamado web ACL | Reglas observadas, ámbito, prioridad, acción y recurso asociado previsto |
| Mitigar clases de eventos de denegación de servicio distribuida | AWS Shield | Cobertura del endpoint protegido y cualquier ámbito de protección Advanced seleccionado |
| Almacenar contenido reutilizable en caché y enrutar solicitudes al origen | CloudFront | Comportamiento, restricción de acceso al origen y respuesta al cliente |
| Autenticar usuarios y emitir tokens de aplicación | Amazon Cognito user pool u otro proveedor de identidad compatible | Inicio de sesión, emisor, audiencia y alcance de token previsto |
| Aplicar el permiso del llamador para el pedido específico | Autorizador de API Gateway y autorización de la aplicación | Pruebas positivas y negativas de la operación protegida |

AWS WAF evalúa las solicitudes web enviadas a un recurso compatible asociado. Un paquete de protección puede contener AWS Managed Rules, reglas personalizadas y reglas basadas en frecuencia. La prioridad y la acción de cada regla afectan al resultado. Si el equipo tiene una distribución de CloudFront y un endpoint Regional separado, confirme qué recurso está asociado a su paquete de protección previsto. Pruebe la ruta real de la solicitud. La restricción de acceso al origen de CloudFront y las reglas de WAF en el borde abordan controles distintos. Configure el origen para aceptar la ruta de conexión prevista y verifíquelo como parte del despliegue. Para un origen ALB, use una restricción de origen documentada por AWS adecuada para la arquitectura en lugar de suponer que los clientes usarán siempre la dirección de CloudFront.

AWS Shield Standard ofrece protecciones básicas automáticas para los servicios de AWS compatibles. AWS Shield Advanced atiende requisitos adicionales de protección DDoS para recursos cubiertos cuando se configura adecuadamente. Compruebe las condiciones del servicio y los activos protegidos reales antes de depender de una protección o capacidad de respuesta concreta. Un evento volumétrico distribuido y una regla de autorización de API mal configurada requieren evidencia y responsables distintos.

## Introduzca el filtrado por etapas

Comience con tráfico válido habitual de preproducción que represente compras, inicios de sesión, búsqueda en catálogo y solicitudes esperadas de socios. Revise la [guía de pruebas de AWS WAF](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html) e inspeccione las nuevas reglas en modo de conteo antes de aplicarlas. Incluya la revisión de despliegue en producción recomendada por AWS una vez comprendido el comportamiento en preproducción. El modo de conteo muestra coincidencias sin la acción de bloqueo de esa regla. Otra regla de terminación aún puede decidir la solicitud. Revise coincidencias, códigos de estado, latencia y el efecto exacto del cambio antes de habilitar una acción de bloqueo.

Las reglas basadas en frecuencia agregan solicitudes según criterios configurados, ventana de evaluación, límite de solicitudes y acción. Decida qué representa la agregación para el sitio. Por ejemplo, muchos clientes reales pueden compartir una dirección corporativa de internet, de modo que un umbral basado solo en la dirección que parece aceptable en una prueba individual puede sorprender a un cliente empresarial. Cuente las solicitudes típicas en ventanas de compra a partir de muestras aprobadas y revise si superan el umbral propuesto. Elija la combinación de protecciones que cumpla los requisitos de despliegue y registre el motivo.

Mantenga una reversión controlada al último conjunto de reglas aprobado y verifique qué reglas existentes deben seguir aplicándose tras revertir. Una prueba que solo comprueba el código de estado esperado puede pasar por alto una redirección o un fallo devuelto por el origen. Registre si la respuesta provino del control de borde, del autorizador de API o del servicio de negocio. Compare el resultado visible para el cliente con sus señales de observabilidad correspondientes.

## Inspeccione la configuración en etapas con la AWS CLI documentada

La [referencia get-web-acl de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html) usa el nombre, el ID, el ámbito y la Región para localizar un paquete de protección de WAF. Para un paquete con ámbito CloudFront, use `CLOUDFRONT` y `us-east-1` en la llamada de la CLI. Para una asociación Regional, use su Región y `REGIONAL`. Esta versión de solo lectura supone que ya dispone de un paquete de formación. Sustituya el nombre y el ID de ejemplo.

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

Registre si la regla prevista usa una acción de conteo o de aplicación. Al inspeccionar un grupo de reglas administrado, compruebe tanto la anulación del grupo como cualquier anulación de acción de regla individual en la configuración completa. La proyección anterior muestra el ajuste a nivel de grupo. Confirme qué distribución o recurso Regional usa el paquete inspeccionado. Si el paquete es correcto pero la asociación de destino apunta a otro, la etapa prevista del despliegue no está activa en la ruta probada. Use marcas de tiempo coincidentes entre las métricas de WAF y el servicio protegido para comparar cambios.

## Autorice al cliente por separado del filtrado de solicitudes

Para una HTTP API de API Gateway, un autorizador JWT puede comprobar el emisor, la audiencia y los claims de token relevantes de un proveedor de identidad. Configure los alcances de autorización requeridos en la ruta protegida cuando corresponda. Para la API de detalles de pedidos, un cliente autenticado correctamente solo tiene permiso para recuperar su propio pedido. La aplicación debe hacer cumplir esa decisión de propiedad específica del recurso. Pruebe un cliente válido que recupera su pedido sintético, un cliente autenticado de prueba que solicita un pedido que no le pertenece y una solicitud sin la autenticación requerida. Guarde los resultados de las pruebas sin registrar tokens ni datos sensibles de pedidos.

Mantenga explícitos los comportamientos de pago, catálogo y cuenta protegida. Almacene en caché recursos públicos versionados cuando corresponda y configure respuestas privadas para evitar compartir datos específicos de clientes. Pruebe que el estado de autorización esperado llegue a la aplicación cuando intervienen comportamientos de caché y opciones de solicitud al origen. Una prueba positiva es una compra sintética real y una vista de cuenta bajo los controles actualizados. Una prueba negativa confirma que una identidad de prueba fuera de alcance no puede ver los datos. Ejecute ambas en el ejercicio controlado de publicación antes de habilitar reglas de bloqueo y tras el siguiente ajuste de configuración.

:::exam-lens Elija el control que toma la decisión solicitada
WAF filtra solicitudes web, Shield aborda la protección DDoS y CloudFront atiende el borde y la ruta de origen. Un autorizador de tokens comprueba el acceso a la ruta de API, mientras que la aplicación sigue decidiendo a qué registros puede acceder el cliente autenticado.
:::

## Elija un umbral de promoción y un disparador de reversión

Antes de introducir una nueva regla de WAF, capture las solicitudes permitidas por ruta, el estado de respuesta y el número de coincidencias de WAF. Mantenga el mismo ámbito Regional o CloudFront para observación y aplicación. Revise las coincidencias durante un intervalo activo y otro tranquilo. Incluya una solicitud de compra desde navegador y una solicitud entre servicios que use un cliente aprobado. Un falso positivo en la ruta de confirmación de pedido puede considerarse un incidente comercial grave incluso si la tasa general de errores permanece estable.

Entregue al responsable del cambio una lista de comprobación breve. Confirme el nombre y la prioridad de la regla, revise solicitudes muestreadas aplicando el manejo adecuado de datos sensibles, registre la hora de publicación e identifique quién puede restaurar el comportamiento revisado de conteo. Tras la promoción, compare el conteo de WAF con las respuestas en el borde y los registros de la aplicación. Si una solicitud válida empieza a fallar, identifique primero qué capa la rechazó. Ajuste el ámbito estrecho de la regla tras reproducir el caso en un entorno de formación y repita luego las pruebas de solicitudes permitidas antes de volver a promover.
