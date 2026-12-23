---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: es
title: "Diseño multinivel, caché, aceleración en el borde y réplicas de lectura"
summary: "Elija una ruta de lectura en el borde, la aplicación o la base de datos según latencia, frescura y el riesgo de compartir la respuesta equivocada."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un lanzamiento de producto sobrecarga la ruta de lectura de la tienda
Un minorista sirve fotos de productos, estimaciones de inventario y una página de pedidos con sesión iniciada desde una misma capa de aplicación. Un lanzamiento internacional aumenta la latencia y llena el pool de conexiones de la base de datos. El ticket de cambio pide acelerar las lecturas del catálogo público preservando el inventario más reciente al pagar y manteniendo cada página de pedido acotada a su cliente.
:::

## Elija dónde las solicitudes repetidas pueden compartir trabajo

Una caché en el borde puede devolver un objeto cerca del usuario sin ir al origen. Coloque imágenes públicas versionadas del catálogo en un comportamiento de CloudFront con una política de caché y un origen adecuados. Una caché de aplicación, como Amazon ElastiCache, puede reutilizar un resultado de base de datos o un cálculo costoso ante solicitudes repetidas del backend. Una réplica de lectura de instancia de base de datos RDS puede ejecutar consultas sobre una copia de la base de datos. Esos mecanismos descargan distintos tipos de trabajo del origen. Pregunte si necesita reutilizar la respuesta HTTP pública, el objeto calculado o la consulta completa.

| Solicitud | Ruta de lectura | Decisión de frescura o uso compartido |
|---|---|---|
| Una imagen de catálogo con versión en su ruta | CloudFront con origen S3 | Los clientes pueden compartir exactamente los mismos bytes hasta que se publique una nueva versión |
| Detalles públicos de producto que toleran ligera obsolescencia | Caché de aplicación en ElastiCache | Invalide o deje expirar un TTL configurado tras un cambio en el catálogo |
| Un informe interno que analiza muchos pedidos | Réplica de lectura de RDS | Marque la hora del informe y confirme que el retraso de replicación es aceptable |
| Confirmar inventario y crear un pedido | Almacén transaccional principal | Use el stock actual y registre la reserva de forma atómica |
| Ver el pedido del cliente autenticado | Solicitud autenticada a la aplicación | Mantenga la autorización en la aplicación y use un comportamiento con caché deshabilitada |

Las capas independientes pueden escalar por separado. Por ejemplo, una flota pequeña de procesos de aplicación puede atender menos solicitudes cuando CloudFront almacena en caché las imágenes. Un informe interno puede ejecutarse en una réplica de lectura sin compartir la capacidad de consultas del escritor. La solicitud para reservar inventario sigue yendo por la ruta transaccional. Una lectura desde caché es una mala base para vender un artículo si ese valor puede seguir apareciendo disponible después de reservarse la última unidad.

## Diseñe juntas la clave de caché de CloudFront y la solicitud al origen

Una política de caché de CloudFront define qué valores de la solicitud participan en la clave de caché y el tiempo de vida permitido del objeto. Una política de solicitud al origen puede reenviar valores adicionales al origen sin usarlos para distinguir respuestas en caché. Si un parámetro de consulta de país cambia la respuesta del catálogo, inclúyalo en la clave de caché para ese comportamiento o use rutas separadas por país. Si un parámetro de campaña de marketing no cambia la página, excluirlo de la clave evita almacenar muchas copias idénticas. Compruebe las opciones de cadenas de consulta, encabezados y cookies frente a la respuesta real del origen.

Para el estado de pedidos con sesión iniciada, use un comportamiento con caché deshabilitada y configure el reenvío requerido al origen para la autenticación. Deshabilitar la caché no configura el reenvío por sí solo. Compruebe la política de solicitud al origen del comportamiento y verifique que la aplicación reciba realmente la información de autenticación necesaria. Compruebe también la coincidencia de rutas para que la ruta protegida use el comportamiento previsto. Si el origen devuelve una respuesta privada, asegúrese de que ninguna otra caché compartida en la ruta pueda reutilizarla entre usuarios. Un TTL mínimo positivo en una política de caché puede hacer que CloudFront almacene objetos incluso cuando el origen solicita no almacenar en caché. Use una política cuyos límites y comportamiento coincidan con la aplicación.

AWS documenta el ID de la política administrada [CachingDisabled](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled). Inspeccione esa política real del fabricante usando el comando de solo lectura [get-cache-policy](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html). Use credenciales configuradas de AWS CLI v2 con permiso para leer la política. Esto recupera la definición con independencia de qué comportamiento de distribución la use.

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

Los tres valores de TTL de esta política son cero. Examine la configuración de comportamiento de la distribución por separado para confirmar el ID de política real y el origen de destino. En un entorno aislado, solicite un recurso versionado del catálogo varias veces mediante la misma distribución de CloudFront y compare el estado de caché en el borde con el recuento de solicitudes al origen. Los registros o métricas del origen dan una segunda observación cuando las solicitudes pasan por distintas ubicaciones. Use dos usuarios sintéticos para comprobar la página de pedidos. Verifique que cada uno reciba solo sus propios registros y que se rechace el intento de pedir el pedido de otra persona. No conserve encabezados de autenticación ni valores de cookies en registros compartidos del ejercicio.

## Acote el costo de una caché de aplicación fría

La [guía de caché de ElastiCache Memcached](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) muestra un ejemplo en pseudocódigo de carga diferida (lazy loading). Esta adaptación consulta texto público de producto por mercado e ID. La duración en caché es un valor de formación que el negocio puede ajustar según su requisito de frescura del catálogo público. Supone que la aplicación ya decidió qué elementos pueden compartirse públicamente.

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

Un fallo de caché cuesta tanto una búsqueda en caché como una consulta a la base de datos y puede añadir una escritura en caché. Si los productos rara vez se solicitan dos veces dentro de su TTL, habrá poca reutilización. Una caché fría provoca muchos fallos al reemplazar un nodo o publicar una nueva versión de claves. Limite las lecturas concurrentes a la base de datos y evite que todo un catálogo activo expire exactamente en el mismo instante. Cuando cambie la descripción de un producto, actualice o invalide el registro en caché y defina qué implica un fallo breve en esa actualización. Incluya temporizadores y tasas de fallo observables en lugar de suponer que una invalidación nunca puede fallar.

Pruebe un producto común y otro poco solicitado. Primero lea cada uno con la caché de formación vacía. Repita las lecturas y compare el número de consultas a la base de datos. Luego cambie la descripción del producto común en origen, compruebe su vida restante en caché e inspeccione la respuesta tras la actualización o invalidación elegida. Si el negocio acepta un retraso de dos minutos en el catálogo, el equipo puede estimar si el TTL configurado y el resto de la ruta cumplen esa ventana. Compruebe ambos mercados al invalidar un producto porque cada mercado puede tener una clave distinta.

## Mantenga visible la frescura al descargar consultas de base de datos

Una réplica de lectura de instancia de base de datos RDS recibe cambios de forma asíncrona. Úsela para informes y otras lecturas que toleren retraso. Un cliente que acaba de enviar un pedido puede necesitar leer desde el escritor para ver la confirmación de inmediato, aunque otras lecturas vayan a una réplica. Vigile el retraso de la réplica y la antigüedad del registro visible para el usuario. Para un panel, muestre una marca de tiempo de actualización y defina el retraso máximo permitido. Elija qué respuesta dar si el retraso lo supera, como posponer un informe o mostrar el último resultado completado con su marca de tiempo.

Un cambio de rendimiento exitoso debe informar tanto latencia como exactitud. Registre el recuento de solicitudes al origen, la tasa de aciertos de caché de aplicación, la latencia de escritura en base de datos y el retraso de la réplica antes y después del despliegue en entorno aislado. Luego actualice un producto y haga un pedido sintético mientras observa el catálogo público, la página de pedido con sesión iniciada y el informe. La evidencia resultante permite explicar qué capa atendió cada solicitud y cuándo se hizo visible un cambio.

:::exam-lens Ajuste el requisito de frescura a la capa que responde
CloudFront evita viajes al origen para respuestas HTTP reutilizables. ElastiCache evita cálculos o consultas repetidas en la aplicación. Una réplica de lectura de RDS atiende consultas de lectura desde una copia replicada de forma asíncrona. Use la ruta de escritura para tomar la decisión de inventario actual y verifique el comportamiento personalizado por separado del almacenamiento en caché público.
:::
