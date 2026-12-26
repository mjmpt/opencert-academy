---
id: awsscs-l-018
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: es
title: Proteja los orígenes y controle las tasas de solicitudes abusivas
summary: Combine los controles de tasa en el borde con las restricciones de acceso al origen para que los clientes públicos no puedan omitir el
  punto de inspección previsto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - exceed a specified number of requests in a single minute
  - you can associate it with your resources to begin providing protection for them
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: '2026-12-13'
  expect:
  - origin server stores the original, definitive version
  - keeping objects private and controlling who accesses them
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una empresa de venta de entradas observa ráfagas automatizadas dirigidas a su API de búsqueda durante la venta de entradas para un evento popular. CloudFront sirve el nombre de host público, AWS WAF está asociado a la distribución y un Application Load Balancer todavía tiene un nombre DNS público. El equipo de seguridad necesita reducir la presión de solicitudes abusivas y garantizar que los clientes no puedan llegar al origen sin pasar por los controles del borde.
:::

## Lo que necesita saber

### Los controles de tasa controlan solicitudes

AWS WAF admite reglas que cuentan o bloquean las solicitudes que cumplen los criterios de coincidencia y superan una tasa de solicitudes especificada en un minuto. Una regla basada en tasa resulta útil para detectar comportamientos de gran volumen dirigidos a toda una aplicación o a una ruta más específica. El umbral de tasa es un parámetro de control, no una definición universal de abuso. Una página de búsqueda muy concurrida puede tener una tasa normal distinta de la de un punto de conexión de inicio de sesión. Establezca los umbrales a partir del tráfico observado, el comportamiento empresarial y los requisitos de respuesta a incidentes.

Los criterios de agregación determinan qué considera la regla como solicitante. Si el tráfico se agrupa de forma demasiado amplia, muchos usuarios detrás de una infraestructura de red compartida pueden tratarse conjuntamente. Si la agrupación es demasiado específica, un cliente abusivo podría distribuir su actividad entre muchas identidades o formas de solicitud. Seleccione los criterios según la arquitectura y la fuente de identidad de cliente confiable. No confíe en un encabezado de reenvío proporcionado por el cliente, a menos que el borde lo sobrescriba o valide según lo previsto.

La limitación de tasa no es autenticación, autorización ni una mitigación completa de DDoS. Puede ayudar a gestionar patrones de solicitudes en la capa de aplicación, pero el tráfico distribuido sofisticado puede variar las direcciones de origen, y los ataques grandes en la capa de red requieren protecciones DDoS y una arquitectura de servicio adecuadas. Una acción de bloqueo puede afectar a usuarios reales, así que pruebe en modo de recuento y examine los clientes y las rutas que se verían afectados.

### Mantenga el origen detrás del borde

CloudFront utiliza un origen como fuente definitiva cuando el contenido no está disponible en una caché perimetral adecuada. Si se puede acceder directamente a ese origen, un cliente puede enviarle tráfico sin pasar por CloudFront ni por el WAF asociado. En ese caso, la ACL perimetral solo cubre una de las rutas hacia la aplicación. El diseño de seguridad debe verificar que el origen acepte solicitudes únicamente a través de la distribución prevista o desde fuentes aprobadas explícitamente.

Para un origen de Amazon S3, los controles de contenido privado y los mecanismos de acceso al origen de CloudFront pueden limitar el acceso directo a los objetos. Para un origen personalizado, como un balanceador de carga, restrinja la accesibilidad entrante y valide la ruta de solicitud al origen. El diseño exacto depende de si el servicio está orientado a Internet, de cómo funcionan las comprobaciones de estado y de qué rutas administrativas deben seguir disponibles. Evite controles que confíen en un valor de encabezado público reutilizable como única prueba de que el origen es CloudFront, ya que los clientes pueden falsificar encabezados comunes a menos que el diseño proteja ese secreto y lo rote.

### Comprenda el almacenamiento en caché y las rutas dinámicas

El almacenamiento en caché de CloudFront puede reducir las solicitudes que llegan a un origen, pero el comportamiento de caché debe corresponder a los datos y a la semántica de la aplicación. Los recursos estáticos públicos suelen poder almacenarse en caché. Las respuestas personalizadas, las API autenticadas y los registros que cambian rápidamente pueden necesitar políticas de caché distintas o no almacenarse en caché. Una regla de WAF evalúa las solicitudes en el recurso protegido; una respuesta de la caché no la sustituye. No suponga que una respuesta almacenada en caché significa que la solicitud nunca fue evaluada por los controles del borde.

Proteger solo una ruta de alto tráfico puede dejar expuestas otras rutas. Haga un inventario de los nombres de host, los comportamientos, las rutas de API, los orígenes alternativos y los registros que apuntan directamente al origen. Considere si una segunda distribución o un nombre de host heredado omite la ACL prevista. Un cambio de DNS por sí solo no cierra un origen que sigue siendo accesible públicamente.

| Elemento de diseño | Propósito de seguridad | Validación |
|---|---|---|
| Regla de WAF basada en tasa | Detectar o limitar tasas altas de solicitudes que cumplen criterios definidos | Compare las coincidencias en modo de recuento con el tráfico máximo normal |
| Asociación de CloudFront | Aplicar la ACL web seleccionada a la distribución | Confirme la distribución y el ámbito previstos |
| Restricción de acceso al origen | Impedir que el tráfico directo omita el borde | Intente acceder directamente al origen de forma controlada desde una fuente de prueba aprobada |
| Comportamiento de caché | Reducir la carga del origen para el contenido adecuado | Confirme que las respuestas privadas o dinámicas no se compartan de forma incorrecta |
| Protecciones de Shield | Abordar amenazas DDoS que van más allá de una sola regla de aplicación | Confirme que el servicio y el plan de respuesta se ajusten al modelo de amenazas |

## Cómo funciona en la práctica

Primero, el ingeniero de seguridad enumera la distribución de la tienda, los comportamientos de la API, el balanceador de carga y los registros DNS que resuelven directamente al origen. Revisa el grupo de seguridad del balanceador de carga y la ruta del listener; luego, realiza una prueba controlada desde una red aprobada para determinar si el acceso directo funciona. No hace pruebas contra otros inquilinos de producción que no estén relacionados. Si existe accesibilidad directa, planifica una restricción del origen que permita el tráfico procedente de CloudFront y las comprobaciones de estado requeridas, a la vez que elimina el acceso público general.

Para la regla de tasa de la API, el equipo empieza con una acción de recuento y un umbral basado en el tráfico máximo conocido. Limita la regla a la ruta de búsqueda y a los métodos pertinentes, y evalúa la agregación según una identidad de cliente validada. Compara las coincidencias de WAF con las métricas de la aplicación y el comportamiento de los clientes. Si el tráfico legítimo del evento supera el umbral, ajusta el ámbito o el plan de capacidad en lugar de aumentar el umbral sin análisis. Después, prueba la regla revisada en el entorno de pruebas y en modo de recuento en producción.

Antes de aplicar la regla, el equipo verifica todas las rutas alternativas: el dominio principal, el nombre de host de la API, el nombre de host antiguo, el nombre DNS del origen y las comprobaciones operativas de estado. Utiliza registros para confirmar qué ruta gestionó cada solicitud. Una vez implementada la restricción del origen, el equipo de seguridad comprueba que el tráfico de la distribución siga funcionando y que las solicitudes directas fallen según lo previsto. La supervisión abarca los recuentos de solicitudes bloqueadas, los errores del origen y la latencia de la aplicación. El registro del cambio documenta los pasos para revertir tanto la ACL como la política de red del origen.

Una secuencia operativa es la siguiente:

1. Haga un inventario de cada nombre de host público, distribución, comportamiento y origen.
2. Verifique que cada ruta de solicitud admitida use la distribución y la ACL previstas.
3. Restrinja el acceso directo al origen con controles adecuados para su tipo.
4. Observe las coincidencias de la regla de tasa en modo de recuento durante un tráfico representativo.
5. Pruebe los flujos de trabajo de los clientes y las comprobaciones de estado aprobadas antes de activar los bloqueos.
6. Supervise las decisiones del borde y el estado del origen después de la propagación.

La secuencia importa porque una restricción agresiva del origen puede provocar una interrupción incluso cuando el WAF está configurado correctamente. A su vez, un WAF bien ajustado no resulta eficaz ante solicitudes que entran por una ruta del origen sin protección. Gestione los cambios de la ACL y de la política del origen de forma coordinada, con responsables y criterios de reversión claros.

:::predict El tráfico de búsqueda aumenta bruscamente, pero el ALB aún tiene un nombre DNS público que evita CloudFront. ¿Debe el equipo confiar únicamente en una regla de límite de solicitudes de WAF?
No. Primero establezca una ruta que restrinja el acceso directo al origen a la distribución de CloudFront prevista; luego verifique tanto la ruta pública del perímetro como el comportamiento del acceso directo al origen. Una regla de límite de solicitudes puede reducir la presión de solicitudes coincidentes en la ACL web asociada, pero no cierra una ruta independiente al ALB. Establezca un umbral específico para esa ruta a partir del tráfico normal observado, evalúelo antes de bloquear y supervise las solicitudes legítimas de búsqueda y la carga del origen después de aplicarlo.
:::

:::warning Errores comunes
- **Tratar un umbral de tasa como universal.** Establezca las tasas normales por ruta y comportamiento del cliente antes de aplicar bloqueos.
- **Confiar en encabezados arbitrarios de reenvío de IP del cliente.** Utilice únicamente valores de identidad establecidos por una ruta de proxy confiable.
- **Dejar el origen accesible públicamente.** Pruebe el acceso directo al origen y restrinja el acceso que omite el borde.
- **Suponer que eliminar un registro DNS cierra el acceso.** Verifique por separado la accesibilidad de red y los listeners del origen.
- **Almacenar contenido personalizado en caché como si fuera público.** Revise las claves de caché, los encabezados y el comportamiento para las respuestas autenticadas o dinámicas.
- **Usar los controles de tasa de WAF como único plan contra DDoS.** Combine los controles de aplicación con protección DDoS adecuada y una respuesta de capacidad apropiada.
:::

:::exam-lens Enfoque del examen
- Utilice una regla de WAF basada en tasa para contar o bloquear las solicitudes coincidentes que superen una tasa definida.
- Evalúe los criterios de agregación y el riesgo de falsos positivos para clientes que comparten infraestructura.
- Asegúrese de que el acceso al origen no pueda omitir CloudFront ni su ACL web.
- Distinga el filtrado de solicitudes de aplicación del almacenamiento en caché y la mitigación de DDoS.
- Valide todos los nombres de host y las rutas al origen durante un cambio de seguridad.
:::

## Resumen

- Las reglas basadas en tasa abordan tasas altas de solicitudes que cumplen criterios especificados.
- Los umbrales y las opciones de agregación deben ajustarse al tráfico real de la aplicación.
- Los orígenes de CloudFront siguen siendo un límite de seguridad independiente que debe restringirse.
- El comportamiento de caché debe reflejar si las respuestas son públicas, personalizadas o dinámicas.
- Pruebe las rutas del borde y las de acceso directo al origen; después, supervise tras la implementación.
