---
id: sap-l-2.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.2
lang: es
title: 'Cifrado y gestión de claves con AWS KMS: claves, grants y cifrado en sobre'
summary: Las claves KMS cifran claves de datos; las claves de datos cifran datos. La política de clave más la política de IAM deciden juntas el
  acceso de descifrado. La rotación automática recifra claves de datos sin cambios en la aplicación. Desactivar una clave vuelve sus datos no
  disponibles hasta reactivarla. Las claves separadas preservan límites de entorno y clasificación.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
  title: AWS KMS concepts (AWS)
  checked: 2026-12-10
  expect:
  - kms keys
- url: https://docs.aws.amazon.com/cloudhsm/latest/userguide/overview.html
  title: AWS CloudHSM (AWS)
  checked: 2026-12-10
  expect:
  - cloudhsm
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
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
Un sistema financiero guarda tokens adyacentes a tarjetas en RDS y archivos en S3. El ajuste de cifrado por defecto existe en algunos recursos pero no en otros, el equipo de aplicación comparte una clave KMS entre desarrollo y producción, y una persona auditora pregunta quién puede descifrar, cómo rotan las claves y qué ocurre si una clave se desactiva durante un incidente. Usted necesita un diseño de gestión de claves que separe entornos, imponga el mínimo privilegio sobre claves y explique el cifrado en sobre.
:::

## Lo que necesita saber

### Claves KMS y las políticas que las controlan

AWS KMS crea y controla claves criptográficas para cifrado en sobre y operaciones de firma. Una clave KMS se identifica por un ARN y un ID de clave, tiene una política de clave que es el control primario de acceso a la clave, y se usa mediante grants que delegan operaciones criptográficas limitadas a servicios y principales. Las claves administradas por AWS las crean servicios con un propósito. Las claves administradas por el cliente dan control sobre política, rotación, alias y uso compartido entre cuentas. Una clave en uso no puede eliminarse a la ligera: programar la eliminación de una clave y desactivarla son acciones gobernadas, y desactivar una clave vuelve los datos cifrados bajo ella no disponibles hasta reactivarla, lo que es una palanca de disponibilidad y una preocupación de ransomware que debe protegerse en consecuencia.

El diseño de políticas de clave sigue el mínimo privilegio con una sentencia de habilitación para el raíz de la cuenta para que la clave nunca quede inutilizable por errores de política, luego concesiones explícitas por servicio o rol consumidor. El uso entre cuentas exige tanto la política de clave como políticas de IAM que permitan kms:Decrypt o la operación concreta sobre la clave. Los grants son más estrechos que las sentencias de política de clave y pueden llevar restricciones y condiciones de retirada, lo que encaja en integraciones de servicios como RDS, EBS, S3 y Secrets Manager que delegan cifrado en KMS en su nombre. CloudTrail registra cada llamada a KMS, así que el uso de claves es auditable, y las cuotas y tasas de solicitudes de KMS deben considerarse en diseños de cifrado de alto volumen.

El comportamiento ante incidentes en torno a claves merece ensayo antes de que una auditoría halle los huecos. Desactivar una clave protege datos solo cuando el plan de respuesta entiende que cada servicio que usa esa clave pierde acceso criptográfico a la vez, incluidas copias cuyos datos clave fueron envueltos bajo ella. La secuencia de incidente más segura aísla primero los principales afectados mediante controles de IAM y red, preserva un estado de clave correcto conocido para recuperación, y solo entonces considera desactivar la clave con la persona propietaria de datos aceptando el impacto en disponibilidad. La eliminación de claves es aún más estricta: una clave no puede usarse durante la ventana de eliminación pendiente, y tras la eliminación las claves de datos envueltas bajo ella son irrecuperables por diseño. La destrucción criptográfica usa exactamente esa irreversibilidad para conjuntos cuyo periodo de retención terminó, razón por la cual la autoridad de eliminación de claves pertenece a un rol de seguridad separado con aprobación y alarmas. Los grants también necesitan cuidado de ciclo de vida, porque un grant creado para una migración puede perdurar tras terminar la migración y preservar en silencio rutas de descifrado que nadie revisa. Las revisiones periódicas de grants y políticas de clave mediante análisis de CloudTrail cierran ese bucle.

### Cifrado en sobre y separación de claves

El cifrado en sobre cifra datos con una clave de datos, luego cifra esa clave de datos con una clave KMS. La clave de datos nunca sale del límite criptográfico en texto claro excepto dentro del servicio llamante, y rotar o cambiar el acceso a los envoltorios maestros exige recifrar solo claves de datos en lugar de cada objeto. S3, RDS, EBS y servicios similares implementan patrones de sobre por usted cuando se activa el cifrado en reposo. La rotación automática de claves para claves KMS administradas por el cliente crea material nuevo cada año y recifra claves de datos, lo que reduce la ventana de exposición sin cambios en la aplicación. Las políticas de clave, los grants y CloudTrail juntos prueban quién pudo descifrar en cualquier momento.

El diseño de separación refleja el diseño de cuentas. Use claves separadas administradas por el cliente por entorno y por clasificación de datos, con alias que nombren el propósito, para que una filtración de una clave de desarrollo no pueda descifrar tokens de producción. Una sola clave compartida entre entornos colapsa el límite que la persona auditora está evaluando. Las claves externas mediante clústeres CloudHSM o un almacén externo de claves dan control dedicado de hardware, aislamiento multitenant en un clúster compartido, y propiedades de custodia del cliente que algunas regulaciones exigen, a coste operativo de gestión del clúster. El examen distingue la comodidad administrada por AWS, el control administrado por el cliente y la custodia con CloudHSM, y espera que las personas candidatas asignen requisitos de custodia a la opción en lugar de usar por defecto una clave compartida por defecto.

### Decisiones de cifrado entre servicios

Las respuestas de cifrado en reposo son específicas por servicio. Los buckets S3 pueden usar SSE-S3 con claves administradas por Amazon o SSE-KMS con claves administradas por el cliente para auditoría del uso de claves y control por política de clave, y las bucket keys reducen el coste de solicitudes a KMS a escala. El cifrado de RDS se elige al crear una instancia DB y las copias heredan opciones con restricciones. Los volúmenes EBS llevan ajustes de cifrado de sus snapshots y AMI origen. Secrets Manager cifra secretos con KMS al rotar. El diseño registra, por almacén de datos, el ajuste de algoritmo, la identidad de clave, quién puede descifrar, y cómo la desactivación de la clave afectaría la disponibilidad.

El cifrado en tránsito es una capa separada: TLS para conexiones de clientes, validación de certificados, y desactivación de endpoints en texto claro donde la política lo exige. Un recurso cifrado en reposo pero legible por llamadas internas en texto claro puede fallar aún un diseño de cumplimiento. La gestión de claves también se cruza con copias: un snapshot restaurado necesita una clave disponible en la cuenta y Region destino, y las copias entre cuentas o entre Regions exigen grants de clave y planificación de replicación. Estos vínculos operativos son donde las respuestas profesionales ganan puntos, porque una elección de clave que rompe restauración o replicación en otra cuenta es un diseño fallido.

## Cómo funciona en la práctica

Cree claves separadas administradas por el cliente por entorno y conceda al servicio financiero solo las operaciones que necesita. El bloque de comandos crea una clave, activa la rotación automática, y le pone un alias.

```bash
aws kms create-key --description "finance-prod-data" --enable-key-rotation --region us-east-1
aws kms create-alias --alias-name alias/finance-prod --target-key-id 1234abcd-12ab-34cd-56ef-1234567890ab --region us-east-1
```

Paso 1: haga inventario de cada almacén de datos, registre su modo de cifrado, persona propietaria de la clave y principales de descifrado. Sustituya claves compartidas de desarrollo y producción por claves administradas por el cliente por entorno para los almacenes que guardan datos sensibles.

Paso 2: escriba políticas de clave con una sentencia de habilitación del raíz, concesiones explícitas de descifrado solo para el rol del servicio financiero, y denegaciones para desactivar claves y programar eliminación fuera del rol de la cuenta de seguridad. Añada políticas de IAM en el lado llamante para casos entre cuentas.

Paso 3: active la rotación automática, asigne alias a claves según propósito, y alarme ante picos de KMS AccessDenied y ante cambios en políticas de clave. Pruebe los roles de servicio de descifrado tras cada cambio de política en staging.

Paso 4: ensaye la ruta de incidente. Desactive la clave de staging en un game day, observe el comportamiento de la aplicación y las alarmas, luego reactivela y registre los pasos de recuperación para que un incidente con una clave de producción sea un procedimiento, no improvisación.

### Comparación

| Opción de clave | Control que gana | Mejor encaje |
| --- | --- | --- |
| Clave administrada por AWS | Mínima administración, creada por el servicio | Cifrado por defecto donde no se exige auditar el uso de claves |
| Clave KMS administrada por el cliente | Política de clave, rotación, alias, grants entre cuentas | Datos regulados que necesitan control demostrable de descifrado |
| Clave de clúster CloudHSM | Custodia dedicada de hardware en su cuenta | Mandatos de custodia y control personalizado de claves |
| Almacén externo de claves | Material de clave externo con interfaz KMS | Custodia ligada a un entorno externo de HSM |
| Clave compartida entre entornos | Nada útil | Evítela: colapsa la separación de entornos |

:::predict La aplicación necesita una conexión privada a un servicio de AWS y la solicitud de cambio propone una nueva puerta de enlace NAT y una ruta pública. ¿Qué diseño debería evaluar la persona revisora?
Evalúa primero un punto de conexión VPC del servicio, ya que puede ofrecer acceso privado al servicio sin enviar ese tráfico por una puerta de enlace de Internet ni por una ruta NAT. Comprueba si el servicio y el tipo de punto de conexión admiten las operaciones requeridas. Después, limita la política del punto de conexión y el grupo de seguridad o la tabla de rutas a la aplicación. Incluye la resolución de DNS y la accesibilidad del punto de conexión en el plan de validación. Puede que aún se necesite una puerta de enlace NAT para destinos salientes aprobados, pero añadirla no hace necesaria una ruta pública para la conexión al servicio. Antes de aprobar el cambio, la revisión debe verificar las rutas efectivas, la política del punto de conexión, las reglas del grupo de seguridad y los registros de flujo de la subred de la aplicación.
:::

```oca-lab
{
  "id": "sap-c03-private-kms-access",
  "type": "branch",
  "title": "Mantén privado y restringido el acceso a KMS",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una aplicación necesita llamar a AWS KMS desde una subred privada. El cambio propone una puerta de enlace NAT y una ruta pública para ese tráfico. ¿Qué diseño debería aprobar la persona revisora?",
      "choices": [
        {
          "label": "Evalúa un punto de conexión VPC de interfaz para KMS, limítalo a la aplicación y prueba la resolución privada de nombres y la accesibilidad.",
          "verdict": "best",
          "outcome": "La aplicación puede acceder a KMS mediante una ruta privada al servicio sin añadir una ruta pública para esas llamadas.",
          "explain": "Un punto de conexión de interfaz proporciona conectividad privada con el servicio compatible. Su política y su grupo de seguridad también deben limitarse según el principio de privilegio mínimo, y el equipo debe verificar DNS y la accesibilidad efectiva.",
          "next": "second"
        },
        {
          "label": "Envía las solicitudes a KMS por la nueva puerta de enlace NAT y añade una ruta pública desde la subred de la aplicación.",
          "verdict": "avoid",
          "outcome": "El tráfico de KMS usaría la ruta de salida propuesta aunque el requisito sea el acceso privado al servicio.",
          "explain": "Una puerta de enlace NAT ofrece conectividad saliente; no convierte la ruta en privada. En su lugar, evalúa un punto de conexión VPC de interfaz para KMS y valida su DNS privado, grupo de seguridad, política del punto de conexión y accesibilidad mediante las rutas."
        }
      ]
    },
    "second": {
      "prompt": "Se puede acceder al punto de conexión, pero el rol de la aplicación recibe AccessDenied al llamar a Decrypt en la clave de producción. ¿Qué debería revisar la persona responsable de la clave?",
      "choices": [
        {
          "label": "Comprueba la política de la clave y la autorización de IAM del rol para la operación requerida sobre esa clave específica.",
          "verdict": "best",
          "outcome": "La revisión comprueba tanto el control de la clave como la autorización de quien llama para la operación denegada.",
          "explain": "La política de la clave es el control de acceso principal para una clave de KMS. En el uso entre cuentas, tanto la política de la clave como la política de IAM de quien llama deben permitir la operación específica. Ampliar permisos que no guardan relación no permitiría diagnosticar esta denegación."
        },
        {
          "label": "Asigna kms:* al rol de la aplicación y vuelve a intentarlo sin revisar la política de la clave.",
          "verdict": "avoid",
          "outcome": "El rol obtiene permisos amplios de KMS, mientras que la denegación del lado de la clave puede seguir igual.",
          "explain": "Una acción amplia de IAM no sustituye la política de la clave ni explica qué comprobación de autorización denegó Decrypt. Antes de cambiar el acceso, revisa la clave, la operación y las políticas de quien llama."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Compartir una clave KMS entre desarrollo y producción para datos sensibles.
- Conceder kms:* a roles de aplicación cuando solo se necesitan GenerateDataKey y Decrypt sobre una clave.
- Desactivar una clave de producción como primera respuesta a ransomware sin entender los efectos de no disponibilidad del cifrado.
- Cifrar en reposo e ignorar el texto claro en tránsito o en llamadas internas de servicios.
- Crear copias entre cuentas sin planificar la disponibilidad de claves en la cuenta destino.
:::

:::exam-lens Enfoque del examen
- Use cifrado en sobre y permita que los servicios generen claves de datos bajo claves KMS.
- Controle claves con políticas de clave y grants estrechos por rol de servicio.
- Separe claves por entorno y clasificación de datos, con rotación activada.
- Asigne necesidades de custodia a opciones administradas, administradas por el cliente o CloudHSM.
- Planifique disponibilidad de claves para rutas de restauración, replicación y recuperación ante incidentes.
:::

## Resumen

- Las claves KMS cifran claves de datos; las claves de datos cifran datos.
- La política de clave más la política de IAM deciden juntas el acceso de descifrado.
- La rotación automática recifra claves de datos sin cambios en la aplicación.
- Desactivar una clave vuelve sus datos no disponibles hasta reactivarla.
- Las claves separadas preservan límites de entorno y clasificación.
