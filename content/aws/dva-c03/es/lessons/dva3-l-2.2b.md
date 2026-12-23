---
id: dva3-l-2.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: es
title: 'Gestión de datos sensibles en el código: Secrets Manager, Parameter Store y AppConfig'
summary: 'Mantenga contraseñas, claves de API y configuración fuera del código fuente: AWS Secrets Manager con rotación, SecureString de Systems Manager Parameter Store, AWS AppConfig y la caché de secretos en Lambda.'
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager?
  checked: 2026-12-13
  expect:
  - secret
  - rotation
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: 2026-12-13
  expect:
  - rotation
  - lambda
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
  title: AWS Systems Manager Parameter Store
  checked: 2026-12-13
  expect:
  - securestring
  - parameter
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/parameter-store-advanced-parameters.html
  title: Managing parameter tiers (Parameter Store)
  checked: 2026-12-13
  expect:
  - advanced
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/retrieving-secrets_lambda.html
  title: Use AWS Secrets Manager secrets in AWS Lambda functions
  checked: 2026-12-13
  expect:
  - extension
  - cache
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-13
  expect:
  - feature flag
  - rollback
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/mask-sensitive-log-data.html
  title: Help protect sensitive log data with masking (CloudWatch Logs)
  checked: 2026-12-13
  expect:
  - audit and mask sensitive data
  - logs:Unmask
  - not masked
---

:::brief La rotación de contraseña de BD rompe workers con secretos en caché
Una revisión de seguridad de un servicio de pagos encuentra tres problemas. La contraseña de la base de datos está en un archivo `config.py` dentro del repositorio. Una clave de API de un tercero está en una variable de entorno de Lambda en texto plano, y no ha cambiado en dos años. Un interruptor de funcionalidad que activa un nuevo flujo de pago es una sentencia `if` escrita en el código, así que desactivarlo durante un incidente exige un despliegue completo. El ticket pide sacar los secretos del código, rotar automáticamente la contraseña de la base de datos y poder cambiar el interruptor de funcionalidad sin publicar una nueva versión. Esta lección cubre los tres servicios de AWS que resuelven esos hallazgos y cómo un desarrollador lee de ellos de forma segura.
:::

## Comparar Secrets Manager, Parameter Store y AppConfig

### Qué se considera dato sensible

Los datos sensibles en el código de una aplicación incluyen las credenciales de bases de datos, las claves de API y los secretos de cliente de OAuth, las claves de firma, las cadenas de conexión con contraseñas incrustadas y los datos personales que maneja la aplicación (nombres, correos electrónicos, datos de tarjetas). El objetivo para el desarrollador tiene tres partes: mantener los secretos fuera del código fuente y de los artefactos de compilación, recuperarlos en tiempo de ejecución con el mínimo privilegio y proteger los valores sensibles en los registros y las salidas (enmascarado y saneamiento). Un secreto que está en el historial de Git permanece ahí aunque un commit posterior lo borre, así que la solución ante un secreto filtrado es siempre la **rotación**, no solo el borrado.

### AWS Secrets Manager

Secrets Manager almacena secretos (textos o pares clave-valor en JSON), los cifra con una clave de AWS KMS, controla el acceso con IAM y políticas de recursos y registra cada lectura en AWS CloudTrail. Sus principales funciones para desarrolladores son:

- **Rotación**: Secrets Manager puede rotar un secreto según un calendario. Para las credenciales de Amazon RDS, Aurora, Redshift y DocumentDB existen opciones de rotación administradas. Para otros secretos, la rotación ejecuta una **función Lambda de rotación** que usted escribe o toma de las plantillas de AWS. La función sigue cuatro pasos: crear una nueva versión del secreto, configurarla en la base de datos o servicio, probarla y terminar moviendo la etiqueta `AWSCURRENT` a la nueva versión.
- **Versiones y etiquetas de fase**: cada secreto tiene versiones. `AWSCURRENT` marca la versión que deben usar los clientes, `AWSPREVIOUS` la anterior y `AWSPENDING` la que se está rotando. Los clientes que siempre piden `AWSCURRENT` obtienen el nuevo valor sin cambiar el código.
- **El acceso entre cuentas** funciona con una política de recursos sobre el secreto y una clave de KMS administrada por el cliente cuya política de clave permita la otra cuenta (la clave administrada por AWS no se puede compartir).
- **Recuperación**: `GetSecretValue` desde el SDK. Para evitar una llamada a la API por cada solicitud, guarda el valor en caché: las bibliotecas de caché de los SDK de AWS o la **extensión de Lambda AWS Parameters and Secrets**, que se ejecuta dentro del entorno de ejecución de Lambda y sirve los valores en caché por un endpoint HTTP local.

### Systems Manager Parameter Store

Parameter Store guarda valores de configuración en una jerarquía, por ejemplo `/payments/prod/db/host`. Los tipos de parámetro son `String`, `StringList` y `SecureString`. Un valor **SecureString** se cifra con una clave de KMS, y se lee descifrado con `GetParameter --with-decryption`, lo que requiere los permisos `ssm:GetParameter` y `kms:Decrypt`. Los parámetros tienen dos niveles: **Estándar** (sin cargo adicional, valores más pequeños) y **Avanzado** (valores más grandes, políticas de parámetro como la caducidad y un cargo por parámetro). Parameter Store no tiene rotación integrada. Los equipos suelen guardar la configuración que no es secreta en Parameter Store y los secretos que necesitan rotación en Secrets Manager. Las plantillas de CloudFormation pueden referenciar ambos mediante referencias dinámicas (`{{resolve:ssm:<parameter-name>}}` y `{{resolve:secretsmanager:<secret-name>}}`), lo que mantiene los valores fuera del texto de la plantilla.

### AWS AppConfig

AWS AppConfig, una capacidad de Systems Manager, despliega **configuración de aplicaciones e indicadores de funcionalidad** (feature flags) en aplicaciones en ejecución sin un despliegue de código. Crea una aplicación, un entorno (por ejemplo `prod`) y un perfil de configuración (indicadores de funcionalidad o JSON o YAML de formato libre). Una **estrategia de despliegue** controla la velocidad con la que la nueva configuración llega a los clientes (por ejemplo, lineal durante 10 minutos con un periodo de estabilización), y AppConfig puede revertir automáticamente si salta una alarma de CloudWatch durante el despliegue. Los validadores (un esquema JSON o una función Lambda) rechazan una configuración incorrecta antes de que se despliegue. Las aplicaciones obtienen la configuración mediante la API de datos de AppConfig o, en Lambda, mediante la extensión de Lambda de AppConfig, que la guarda en caché.

### Cómo elegir entre ellos

| Necesidad | Mejor opción | Motivo |
|---|---|---|
| Contraseña de base de datos que debe rotar | Secrets Manager | Rotación integrada con Lambda, etiquetas de fase |
| Clave de API de un tercero compartida por varios servicios | Secrets Manager | Política de recursos, acceso entre cuentas, registro de auditoría |
| Ajustes que no son secretos (nombres de host, nombres de tablas) | Parameter Store String | Jerarquía, sin cargo adicional en el nivel Estándar |
| Valor secreto sin necesidad de rotación y de bajo coste | Parameter Store SecureString | Cifrado con KMS, control con IAM |
| Indicadores de funcionalidad e interruptores en tiempo de ejecución | AWS AppConfig | Despliegue gradual, validación, reversión por alarma |
| Valor que solo se necesita al desplegar una plantilla | Referencia dinámica de CloudFormation | El valor nunca se guarda en la plantilla |

### Variables de entorno y sus límites

Las variables de entorno de Lambda se cifran en reposo con una clave de KMS, pero cualquiera con permiso para ver la configuración de la función puede leerlas, y aparecen en las herramientas que vuelcan los ajustes de las funciones. Son válidas para configuración que no es secreta, como el nombre de una tabla. Para un secreto, guarde una **referencia** (el nombre o el ARN del secreto) en la variable de entorno y obtenga el valor en tiempo de ejecución.

### Mantener los datos sensibles fuera de los registros

Los registros estructurados ayudan a depurar, pero una línea de log que imprime una solicitud completa puede filtrar tokens, contraseñas o datos personales. Enmascare los campos antes de registrarlos (por ejemplo, conserve solo los últimos cuatro dígitos de una tarjeta), nunca registre el encabezado `Authorization` y use las **políticas de protección de datos** de CloudWatch Logs para detectar y enmascarar patrones de datos sensibles en los grupos de registros. No devuelva trazas de error con secretos a los clientes de la API.

### Enmascarar datos sensibles en los logs

Trate los logs como otro almacén de datos. Elimine los datos personales y de salud que no sean necesarios antes de registrarlos. Las políticas de protección de datos de CloudWatch Logs pueden auditar y enmascarar identificadores administrados o personalizados seleccionados en los eventos ingeridos. El enmascaramiento se aplica en los puntos de salida compatibles; los principales con `logs:Unmask` pueden ver el original. La política no enmascara eventos ingeridos antes de configurarla y la detección depende de los identificadores y patrones elegidos. Mantenga la minimización en la aplicación y el control de acceso.

- Aplicación: omitir o redactar campos antes del registro
- CloudWatch Logs: auditar y enmascarar identificadores seleccionados al ingerir
- IAM: limitar logs:Unmask a responsables autorizados

## Cachear secretos con cuidado y refrescar ante fallos de autenticación

El equipo corrige cada hallazgo.

**1. Mover la contraseña de la base de datos a Secrets Manager con rotación.**

```bash
aws secretsmanager create-secret \
  --name payments/prod/db \
  --secret-string '{"username":"app","password":"<generated>","host":"payments.cluster-abc.eu-west-1.rds.amazonaws.com"}'

aws secretsmanager rotate-secret \
  --secret-id payments/prod/db \
  --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:rds-rotation \
  --rotation-rules '{"ScheduleExpression":"rate(30 days)"}'
```

El rol de ejecución de la función recibe solo este permiso (más `kms:Decrypt` sobre la clave si es administrada por el cliente):

```json
{
  "Effect": "Allow",
  "Action": "secretsmanager:GetSecretValue",
  "Resource": "arn:aws:secretsmanager:eu-west-1:111122223333:secret:payments/prod/db-*"
}
```

**2. Leerlo desde Lambda con caché.** Con la extensión de Lambda AWS Parameters and Secrets añadida como capa, la función lee desde el endpoint local y la extensión renueva la caché según su tiempo de vida (TTL):

```python
import json, os, urllib.request

PORT = os.environ.get("PARAMETERS_SECRETS_EXTENSION_HTTP_PORT", "2773")
URL = f"http://localhost:{PORT}/secretsmanager/get?secretId=payments/prod/db"

def get_db_secret():
    req = urllib.request.Request(URL)
    req.add_header("X-Aws-Parameters-Secrets-Token", os.environ["AWS_SESSION_TOKEN"])
    with urllib.request.urlopen(req) as r:
        return json.loads(json.loads(r.read())["SecretString"])
```

Sin la extensión, la misma idea funciona con el SDK: llame a `get_secret_value` una vez fuera del manejador (handler) y vuelva a leerlo si falla la autenticación, para que una rotación no rompa la función en ejecución.

**3. Sustituir la variable con la clave de API en texto plano.** La clave pasa a Secrets Manager. La variable de entorno de Lambda ahora solo contiene `API_KEY_SECRET=payments/prod/partner-key`. La clave antigua se revoca en el proveedor externo, porque quedó expuesta.

**4. Mover el interruptor de funcionalidad a AppConfig.** Un perfil de indicadores de funcionalidad `checkout` contiene `{"newFlow": {"enabled": false}}`. El equipo despliega el cambio a `true` con una estrategia lineal y una alarma de CloudWatch sobre la tasa de errores del pago. Si salta la alarma, AppConfig revierte el indicador sin una publicación de código.

**5. Ajustes que no son secretos.** Los nombres de tablas y la URL base de la API del socio pasan a Parameter Store bajo `/payments/prod/`, y se leen una vez en el arranque en frío con `get_parameters_by_path`.

:::predict ¿Qué servicio AWS ofrece rotación automática integrada y gestión entre cuentas para secretos?
AWS Secrets Manager ofrece flujos de rotación integrados (mediante Lambda) junto con cifrado KMS y políticas de recursos.
:::

:::warning Evitar secretos en texto claro dentro de variables de entorno sin revisión
- **Borrar un secreto filtrado del código sin rotarlo.** Sigue en el historial del repositorio y en los artefactos de compilación antiguos. Rote primero y limpie después.
- **Recuperar el secreto en cada solicitud.** Añade latencia, coste y riesgo de limitación de tasa (throttling). Guárdelo en caché con la caché del SDK o la extensión de Lambda y vuelva a leerlo si falla.
- **Conceder `secretsmanager:*` sobre `*`.** Limita el rol al ARN del secreto y a `GetSecretValue`. Añada `kms:Decrypt` solo para la clave que lo protege.
- **Compartir un secreto entre cuentas con la clave administrada por AWS.** El acceso entre cuentas requiere una clave de KMS administrada por el cliente.
- **Leer un SecureString sin descifrar.** La llamada devuelve el texto cifrado a menos que pase `WithDecryption`, y el rol también necesita `kms:Decrypt`.
- **Registrar eventos completos.** Los tokens y los datos personales acaban en CloudWatch Logs. Enmascare los campos y use políticas de protección de datos.
:::

:::exam-lens Elegir Secrets Manager frente a Parameter Store y AppConfig
- Elija Secrets Manager cuando el escenario mencione rotación, credenciales de RDS o secretos entre cuentas; elija Parameter Store para configuración jerárquica y valores SecureString de bajo coste.
- Elija AppConfig para indicadores de funcionalidad y cambios de configuración sin volver a desplegar, con despliegue gradual y reversión.
- Sabe cómo lee una función Lambda los secretos de forma eficiente (caché, extensión) y qué permisos de IAM y de KMS necesita.
- Reconoce que las variables de entorno son adecuadas para ajustes que no son secretos, y que los secretos en el código o en las variables deben trasladarse y rotarse.
- Sabe mantener los datos sensibles fuera de los registros y de las respuestas.

Puntos clave:

- Los secretos pertenecen a Secrets Manager o a Parameter Store SecureString, nunca al código, a las plantillas ni a variables de entorno en texto plano.
- Secrets Manager añade rotación mediante una función Lambda, etiquetas de fase y el uso compartido entre cuentas con una clave administrada por el cliente.
- Parameter Store guarda configuración jerárquica en los niveles Estándar o Avanzado; SecureString usa KMS.
- AppConfig despliega indicadores de funcionalidad y configuración de forma gradual, con validación y reversión basada en alarmas.
- Guarde los secretos en caché en tiempo de ejecución y conceda solo `GetSecretValue` y `kms:Decrypt` sobre los recursos concretos.
- Enmascare los valores sensibles en los registros y rote todo lo que se haya filtrado.
:::
