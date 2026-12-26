---
id: sap-l-2.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.2
lang: es
title: 'Certificados, secretos y cifrado en tránsito: ACM, Secrets Manager y TLS'
summary: ACM elimina la renovación manual de certificados en recursos de AWS. Secrets Manager rota credenciales y las aplicaciones las obtienen
  en tiempo de ejecución. La rotación solo funciona cuando los clientes refrescan credenciales de forma fiable. El cifrado en tránsito debe cubrir
  segmentos internos, no solo el borde. Parameter Store encaja en configuración; Secrets Manager encaja en credenciales rotativas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager (AWS)
  checked: 2026-12-10
  expect:
  - certificate manager
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront (AWS)
  checked: 2026-12-10
  expect:
  - cloudfront
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
Un portal de clientes termina TLS con un archivo de certificado copiado a cada servidor web. Un certificado caducado causó una interrupción el trimestre pasado, las contraseñas de base de datos residen en un archivo de propiedades dentro del paquete de despliegue, y una API interna aún acepta llamadas HTTP entre servicios. Usted necesita diseños de ciclo de vida de certificados, rotación de secretos y cifrado en tránsito que eliminen el tratamiento manual de archivos.
:::

## Lo que necesita saber

### Gestión de certificados con ACM

AWS Certificate Manager aprovisiona, gestiona y renueva certificados TLS públicos para recursos de AWS como balanceadores de carga y distribuciones CloudFront. La validación de dominio prueba el control del dominio, tras lo cual ACM renueva automáticamente mientras la validación permanezca. Los certificados privados pueden emitirse desde una autoridad certificadora privada de ACM para necesidades internas de PKI. Los certificados importados siguen siendo una opción para casos que ACM no puede satisfacer. La ventaja operativa es eliminar archivos de certificado por servidor: adjunte el certificado administrado al listener del balanceador una vez, y la renovación ocurre sin redesplegar la flota. Las alarmas de caducidad en certificados no administrados siguen perteneciendo a la supervisión para cualquier endpoint importado o local.

El diseño TLS se extiende más allá de poseer el certificado. Los listeners eligen versiones mínimas de protocolo y políticas de cifra, redirigen HTTP a HTTPS donde corresponde, y terminan en el balanceador o pasan de largo según necesidades de inspección. Las integraciones de WAF y CloudFront suponen que TLS termina en puntos administrados del borde con certificados ACM en la misma Region para balanceadores o en us-east-1 para CloudFront. Los diseños híbridos pueden necesitar emisión con ACM Private CA a servidores locales para que los nombres internos también reciban ciclos de vida administrados. La respuesta de examen empareja la renovación administrada de ACM con la política de seguridad del listener, en lugar de prescribir el tratamiento manual de certificados en instancias.

Las operaciones de certificados y secretos fallan más a menudo en sus bordes que en el servicio principal. Un certificado administrado de ACM se renueva automáticamente solo mientras la validación de dominio siga satisfecha, así que un cambio DNS que retire el registro de validación durante una migración puede romper la renovación meses después sin ninguna alarma inmediata a menos que la supervisión de caducidad cubra certificados importados y administrados por igual. Los certificados internos se comportan de forma distinta otra vez, porque la emisión con CA privada y la instalación en servidores siguen siendo pasos operativos que necesitan responsables e inventario. Los casos borde de la rotación de secretos reflejan este patrón: una Lambda de rotación que actualiza la contraseña de la base de datos pero no puede actualizar un segundo consumidor como una herramienta de informes deja esa herramienta fallando la autenticación a horario, lo que parece un error de aplicación hasta leer los registros de rotación. Ambos patrones argumentan a favor de tratar la automatización del ciclo de vida como un sistema de producción supervisado con paneles para renovación cercana, fallos de rotación y anomalías de recuperación, probado en staging con los mismos clientes que usa producción. El examen premia respuestas que nombran la ruta de supervisión y pruebas en torno a la automatización, no solo la compra del servicio administrado.

### Gestión y rotación de secretos

Secrets Manager guarda credenciales como contraseñas de bases de datos, claves de API y tokens OAuth como objetos secretos cifrados bajo KMS, con políticas de rotación que actualizan el secreto en una programación y pueden ejecutar una función Lambda de rotación para cambiar la credencial subyacente y probar la nueva. Las aplicaciones recuperan secretos en tiempo de ejecución con un rol de IAM limitado, así que las contraseñas salen de paquetes de despliegue, imágenes de contenedor y wikis. Parameter Store en Systems Manager es el servicio hermano para valores de configuración y cadenas seguras, lo que encaja en ajustes que no son credenciales rotativas. La elección de diseño es el ciclo de vida de la credencial: los secretos rotativos con integración de servicio favorecen Secrets Manager, la configuración simple con jerarquía y versionado puede favorecer Parameter Store.

El diseño de rotación debe incluir clientes. Una contraseña de base de datos rotada ayuda solo si cada consumidor recupera el valor nuevo o la Lambda de rotación actualiza clientes de forma coordinada. Las conexiones agrupadas con la contraseña vieja fallan tras la rotación a menos que la aplicación refresque credenciales en una programación o ante un fallo de autenticación. Los secretos necesitan políticas de acceso por rol de aplicación, auditoría de recuperación en CloudTrail, y etiquetas de preparación de versiones mientras la rotación se completa. Guardar una contraseña de producción en una plantilla de CloudFormation, un archivo de entorno de contenedor o un repositorio Git derrota el servicio por completo, por fuerte que sea el cifrado en el almacén.

### El cifrado en tránsito como propiedad de extremo a extremo

El cifrado en tránsito protege datos entre endpoints. TLS con certificados validados cubre cliente a balanceador y HTTPS de servicio a servicio. Las llamadas internas entre niveles deben usar HTTPS con certificados verificados cuando el modelo de amenazas incluye observación de red dentro de la VPC, como VPC compartidas y preocupaciones de elusión de inspección. Los VPC endpoints mantienen el tráfico a servicios de AWS en la red de AWS, y PrivateLink añade control por política de endpoint. Las rutas Direct Connect y VPN protegen enlaces híbridos por privacidad o IPsec respectivamente. El diseño indica dónde existe texto claro, aunque sea brevemente, como tras terminar TLS en un balanceador antes de una llamada al backend, porque una persona revisora de cumplimiento preguntará exactamente eso.

Un patrón práctico termina TLS en el Application Load Balancer, luego usa HTTPS del balanceador a destinos con certificados emitidos para nombres internos, o restringe grupos de destinos para que el segmento en texto claro quede dentro del perímetro de seguridad del nivel privado con aceptación documentada. Para movimiento de datos, DataSync y Storage Gateway cifran transferencias, las URL firmadas de S3 protegen el acceso a objetos, y el cifrado en sobre de KMS cubre el almacenamiento. La supervisión vigila la caducidad de certificados importados, errores de handshake TLS, y anomalías de recuperación de secretos. El punto profesional es la superposición de capas: ACM elimina el dolor operativo de certificados, Secrets Manager elimina archivos de credenciales, y la política TLS vuelve verificable el cifrado en tránsito en lugar de supuesto.

## Cómo funciona en la práctica

Mueva los certificados del portal a ACM en el balanceador y las contraseñas de base de datos a Secrets Manager con rotación. El bloque de comandos crea un secreto con rotación activada para la persona usuaria de base de datos financiera.

```bash
aws secretsmanager create-secret --name finance/prod/db --description "Finance production database credential" --generate-string IncludeSpace=false,SecretStringTemplate='{"username":"finance_app"}' --region us-east-1
```

Paso 1: solicite certificados administrados en ACM para los dominios del portal, complete la validación de dominio mediante DNS, y adjunte el certificado al listener HTTPS del balanceador con una política TLS moderna y redirección HTTP a HTTPS.

Paso 2: mueva la contraseña de base de datos a Secrets Manager bajo la clave KMS financiera. Conceda al rol de la aplicación secretsmanager:GetSecretValue solo sobre ese secreto, retire la contraseña del archivo de propiedades del paquete de despliegue, y rote la credencial expuesta.

Paso 3: configure la rotación con su función Lambda para integración con RDS, pruebe el comportamiento de refresco de credenciales de la aplicación, y alarme ante fallos de rotación y volumen inusual de recuperación.

Paso 4: cierre la ruta interna en texto claro. Las llamadas internas de servicio pasan a HTTPS con certificados internos verificados, y el segmento restante de terminación se documenta con sus controles de red, para que el relato de cifrado en tránsito quede completo.

### Comparación

| Necesidad | Patrón administrado | Evite |
| --- | --- | --- |
| Ciclo de vida de certificado TLS público | Certificado ACM en el listener del balanceador | Archivos de certificado copiados por servidor |
| Almacenamiento de credencial de base de datos | Secrets Manager con rotación programada | Contraseñas en paquetes de despliegue o código |
| Valores de configuración | Cadenas seguras de Systems Manager Parameter Store | Secretos reutilizados como volcados planos de configuración |
| Cifrado interno de servicios | HTTPS con certificados validados y políticas estrechas | Seguridad supuesta del texto claro dentro de la VPC |
| Protección de enlace híbrido | VPN IPsec o ruta privada Direct Connect | Tráfico sensible por rutas de internet en texto claro |

:::predict La cuenta central de inspección de salida informa que sus dispositivos funcionan correctamente, pero la tabla de rutas de una subred de cargas de trabajo envía el tráfico nuevo directamente a una puerta de enlace NAT. ¿Por dónde debería empezar la persona operadora?
Empieza por la tabla de rutas de la carga de trabajo y rastrea la ruta real al destino. Que los dispositivos funcionen correctamente no demuestra que la subred use la ruta de inspección. Compara la tabla de rutas, la puerta de enlace o el enlace de tránsito y la ruta de retorno. Después, corrige el enrutamiento de forma controlada y con una reversión aprobada. Confirma que el tráfico de retorno sea simétrico y examina los registros de flujo tras el cambio. Conserva la puerta de enlace NAT solo cuando su función documentada sea necesaria y asegúrate de que no pueda eludir el límite de inspección previsto. La evidencia debe identificar la subred de origen, la clase de destino, el siguiente salto y la ruta observada, para que el equipo pueda demostrar que la arquitectura aplica el diseño de salida aprobado.
:::

:::warning Errores comunes
- Renovar certificados a mano en cada servidor hasta que una caducidad causa una interrupción.
- Mantener contraseñas de base de datos en paquetes de despliegue tras introducir un almacén de secretos.
- Rotar un secreto sin diseñar cómo las conexiones agrupadas de clientes aprenden el valor nuevo.
- Terminar TLS en el borde y llamar cifrada a toda la ruta mientras las llamadas internas permanecen en texto claro.
- Conceder secretsmanager:GetSecretValue amplio sobre todos los secretos a cada rol de aplicación.
:::

:::exam-lens Enfoque del examen
- Use certificados administrados de ACM en balanceadores y distribuciones, con políticas TLS modernas.
- Guarde credenciales en Secrets Manager con protección KMS y rotación probada.
- Limite la recuperación de secretos por rol de IAM a un secreto por aplicación.
- Diseñe cifrado en tránsito para cada segmento, incluidas llamadas internas.
- Supervise la caducidad de certificados importados y los fallos de rotación.
:::

## Resumen

- ACM elimina la renovación manual de certificados en recursos de AWS.
- Secrets Manager rota credenciales y las aplicaciones las obtienen en tiempo de ejecución.
- La rotación solo funciona cuando los clientes refrescan credenciales de forma fiable.
- El cifrado en tránsito debe cubrir segmentos internos, no solo el borde.
- Parameter Store encaja en configuración; Secrets Manager encaja en credenciales rotativas.
