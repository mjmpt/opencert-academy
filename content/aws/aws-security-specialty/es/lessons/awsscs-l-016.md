---
id: awsscs-l-016
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: es
title: Coloque controles perimetrales en el límite de las solicitudes
summary: Elija y asocie protecciones de AWS WAF en el perímetro público de una aplicación y, después, valide su efecto sin interrumpir el tráfico
  legítimo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - fine-grained control over all of the HTTP(S) web requests
  - test and tune them in a staging or testing environment
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: '2026-12-13'
  expect:
  - worldwide network of data centers called edge locations
  - specify origin servers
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
Un minorista regional ofrece su tienda en línea mediante Amazon CloudFront, con un Application Load Balancer como origen. Durante una promoción, aumentan considerablemente los intentos de relleno de credenciales y las sondas de inyección, mientras que el servicio de atención al cliente informa que algunas solicitudes normales de pago ya están fallando. El ingeniero de seguridad debe aplicar controles de solicitudes en el perímetro público, preservar la ruta al origen y demostrar que las reglas nuevas no bloquearán a compradores legítimos.
:::

## Lo que necesita saber

### Definir el límite

Amazon CloudFront acepta solicitudes de los espectadores en ubicaciones de borde y obtiene contenido de un origen configurado cuando no dispone de una copia almacenada en caché que pueda usar. Un paquete de protección, también llamado lista de control de acceso web o ACL web, aplica reglas de AWS WAF a solicitudes HTTP o HTTPS de recursos compatibles. Las distribuciones de CloudFront son recursos compatibles. La ACL web puede evaluar atributos de las solicitudes, como la IP de origen, el país, cadenas, expresiones regulares y el tamaño de los componentes de la solicitud. Una regla expresa tanto una condición de coincidencia como una acción. Esto separa la lógica de detección de la decisión de permitir, bloquear, contar o usar una acción de desafío.

El perímetro es útil porque una solicitud puede evaluarse antes de llegar al origen de la aplicación. Eso no hace que el origen sea privado por sí mismo. Si el balanceador de carga sigue siendo accesible directamente, un cliente puede omitir CloudFront y su asociación con WAF. Restrinja el acceso directo al origen mediante un control de arquitectura adecuado y verifique que las comprobaciones de estado y las rutas administrativas aprobadas sigan funcionando. No confíe en que el nombre de host de la distribución sea difícil de descubrir.

### Elegir el alcance del recurso

Al crear una ACL web, seleccione el tipo de recurso y el alcance que correspondan a la implementación. Los recursos con alcance de CloudFront se administran mediante el contexto global de CloudFront, mientras que los recursos regionales, como un Application Load Balancer, usan la región del recurso. Una discrepancia de alcance puede hacer que una ACL no esté disponible para asociarla, aunque sus reglas parezcan correctas. A continuación, se asocia una ACL web con el recurso protegido. Los grupos de reglas reutilizables permiten que un equipo mantenga una lógica compartida, mientras que las reglas del nivel de la ACL pueden implementar excepciones específicas de la aplicación.

La acción predeterminada es importante. Si ninguna regla termina la evaluación, la acción predeterminada determina el resultado. Una acción predeterminada permisiva con reglas de bloqueo específicas es habitual en un sitio público existente, pero requiere criterios de coincidencia seleccionados cuidadosamente. Una acción predeterminada restrictiva puede reducir la exposición, pero podría denegar rutas o clientes esenciales si las reglas de permiso están incompletas. Modele toda la ruta de las solicitudes, incluidos los recursos estáticos, las API, las devoluciones de llamada y las sondas de supervisión, antes de cambiar la acción predeterminada.

### Ajustar antes de aplicar

AWS recomienda probar los cambios en un entorno de ensayo o de pruebas y, después, ejecutar las reglas de producción en modo de recuento antes de habilitar el bloqueo. El modo de recuento revela las coincidencias y permite que la solicitud continúe. Compare las coincidencias con los registros de la aplicación y los flujos de negocio conocidos. Un grupo de reglas administrado puede identificar patrones comunes, pero una coincidencia podría ser un falso positivo para una solicitud válida de la aplicación. Tras investigar, pueden ser adecuados enunciados de reducción del alcance, exclusiones o una regla más específica. Evite desactivar un grupo de protección completo para corregir un único falso positivo limitado.

Las actualizaciones de configuración de WAF no necesariamente se hacen visibles en todas partes al mismo tiempo. AWS documenta que la propagación puede tardar de segundos a minutos, periodo durante el cual distintas ubicaciones pueden aplicar temporalmente versiones diferentes. Por lo tanto, un plan de cambios debe incluir observación después de la implementación, y quienes respondan a incidentes no deben suponer que una reversión inmediata ya llegó a todas las ubicaciones de borde. Registre la hora del cambio, la versión de la regla, los identificadores de solicitudes observados y las rutas afectadas.

### Distinguir las protecciones perimetrales

AWS WAF es un control de inspección y filtrado de solicitudes para el tráfico HTTP(S). CloudFront es una red de entrega de contenido y un punto de entrada para aplicaciones. AWS Shield proporciona protección contra ataques de denegación de servicio distribuido. Estos servicios pueden complementarse, pero responden a preguntas diferentes. Una regla de WAF que bloquea un URI malicioso no sustituye la planificación de capacidad ni la respuesta ante ataques DDoS. La caché de una CDN puede reducir la carga del origen para el contenido almacenable en caché, pero no hace que la lógica dinámica de la aplicación sea inmune al abuso.

| Control | Función principal | Pregunta operativa |
|---|---|---|
| CloudFront | Enrutar y servir contenido mediante ubicaciones de borde | ¿Qué origen y comportamiento de caché atienden esta solicitud? |
| ACL web de AWS WAF | Detectar atributos de solicitudes HTTP(S) y ejecutar las acciones configuradas | ¿Qué solicitudes se deben contar, someter a un desafío, permitir o bloquear? |
| AWS Shield | Protección DDoS para recursos de AWS compatibles | ¿Cómo se mitiga el impacto de ataques volumétricos o a nivel de protocolo? |
| Restricción de acceso al origen | Limitar el acceso directo al origen de la aplicación | ¿Pueden los clientes omitir la ruta perimetral prevista? |

## Cómo funciona en la práctica

El ingeniero comienza con una distribución de ensayo que reproduce los comportamientos de producción. Identifica la distribución de CloudFront, confirma su origen y los nombres de dominio alternativos, y crea una ACL web con alcance de CloudFront. Añade un grupo de reglas administrado y una regla limitada basada en tasas para una ruta de inicio de sesión confidencial. Durante la evaluación inicial, las acciones se establecen en contar. El equipo envía solicitudes representativas mediante el nombre de host de ensayo, incluidas las rutas de pago, inicio de sesión, API y contenido estático.

A continuación, el ingeniero compara las solicitudes de muestra y los registros de WAF con los registros de acceso de la aplicación. Observa una coincidencia de regla en un campo JSON de pago que usa la aplicación. En lugar de desactivar todo el grupo, documenta el campo y ajusta el alcance de inspección o añade una excepción cuidadosamente delimitada. La excepción no debe abarcar el punto de conexión de inicio de sesión ni rutas no relacionadas. El equipo repite la validación en el entorno de ensayo y revisa el conjunto de coincidencias resultante.

Para producción, asocia la ACL probada con la distribución, inicialmente mantiene las detecciones nuevas en modo de recuento y observa un ciclo de negocio representativo. Si los recuentos corresponden únicamente a tráfico malicioso conocido, el equipo cambia las acciones específicas a bloquear durante una ventana programada. Supervisa las tasas de error, los informes de clientes, las métricas de WAF y los registros del origen. El ticket del cambio registra la acción anterior y la nueva, las rutas probadas, el procedimiento de reversión y el tiempo necesario para la propagación.

Una revisión de infraestructura como código debe hacer explícitos el alcance y la asociación. El siguiente fragmento es ilustrativo, no una ACL completa lista para implementar. El recurso usa el alcance de CloudFront y hace referencia al ARN de una ACL definida previamente.

```hcl
resource "aws_wafv2_web_acl_association" "storefront" {
  resource_arn = aws_cloudfront_distribution.storefront.arn
  web_acl_arn  = aws_wafv2_web_acl.edge.arn
}
```

La sintaxis del proveedor y del recurso puede cambiar, así que valide el esquema exacto del recurso con la versión del proveedor de AWS que se utilice. La revisión de seguridad también debe inspeccionar las reglas de la ACL web, la acción predeterminada, el alcance, la configuración de registro y las restricciones del origen. La asociación por sí sola no demuestra que una regla sea eficaz ni segura.

:::predict Las solicitudes de pago ya están fallando durante la promoción, y la regla de WAF propuesta coincide tanto con sondeos como con algunas solicitudes normales. ¿Debe el equipo cambiar la regla directamente a bloqueo?
No. Mantenga la regla candidata en modo de conteo o en otro estado de evaluación que no bloquee, mientras revisa solicitudes de muestra y registros para detectar coincidencias legítimas de pago. Confirme el alcance y la asociación de la ACL, identifique la condición exacta de coincidencia y pruebe solicitudes representativas de clientes. Ajuste o excluya la condición solo cuando las pruebas respalden el cambio; luego impleméntelo mediante el proceso de cambios y supervise las solicitudes bloqueadas y el estado del servicio. El origen es un límite independiente, así que verifique su restricción por separado del ajuste de la regla perimetral.
:::

:::warning Errores comunes
- **Asociar un alcance incorrecto.** Compruebe si el servicio protegido requiere alcance de CloudFront o regional antes de crear la ACL.
- **Bloquear tras la primera observación.** Use el entorno de ensayo y el modo de recuento en producción para encontrar falsos positivos antes de aplicar el bloqueo.
- **Suponer que la asociación protege el origen.** Pruebe si el balanceador de carga acepta solicitudes públicas directas y restrinja las rutas que permiten omitir el perímetro.
- **Usar una excepción amplia para un falso positivo.** Limite las exclusiones a la regla, ruta o componente de solicitud específicos que se investigaron.
- **Esperar una propagación global instantánea.** Supervise durante el intervalo de propagación documentado y verifique el comportamiento desde las ubicaciones pertinentes.
- **Tratar WAF como protección DDoS completa.** Adapte el control a la amenaza e incluya consideraciones sobre Shield y la capacidad del origen cuando corresponda.
:::

:::exam-lens Enfoque del examen
- Seleccione una ACL web cuando los controles deban inspeccionar atributos de solicitudes HTTP(S) y actuar sobre ellos.
- Haga coincidir el alcance de la ACL de CloudFront o regional con el recurso protegido.
- Use el modo de recuento y pruebas representativas para reducir el riesgo de falsos positivos.
- Distinga la entrega de CloudFront, el filtrado de solicitudes de WAF y la protección DDoS de Shield.
- Verifique que no se pueda omitir los controles perimetrales previstos mediante un origen expuesto.
:::

## Resumen

- CloudFront enruta las solicitudes de los espectadores mediante ubicaciones de borde y recupera contenido de los orígenes configurados.
- Las ACL web de AWS WAF aplican reglas de coincidencia de solicitudes a recursos compatibles, incluido CloudFront.
- Pruebe las reglas nuevas en el entorno de ensayo y en modo de recuento antes de habilitar el bloqueo en producción.
- El alcance, la acción predeterminada, la asociación y la accesibilidad del origen afectan el resultado de seguridad.
- La propagación puede tardar de segundos a minutos, así que observe los cambios después de la implementación.
