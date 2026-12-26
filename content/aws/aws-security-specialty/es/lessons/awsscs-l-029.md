---
id: awsscs-l-029
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: es
title: Exija TLS en los límites de los servicios públicos
summary: Seleccione y valide controles TLS en los límites de Amazon S3 y Application Load Balancer.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
  title: Security policies for your Application Load Balancer
  checked: '2026-12-13'
  expect:
  - An HTTPS listener requires a security policy
  - An HTTPS listener requires a security policy.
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
Un equipo de análisis de datos sanitarios recibe cargas de archivos de socios en Amazon S3 y ofrece un portal administrativo a través de un Application Load Balancer (ALB). Una auditoría detecta que una integración todavía envía solicitudes HTTP y que el ALB tiene políticas TLS incoherentes entre entornos. El equipo debe rechazar las solicitudes de S3 sin cifrar y usar una política de escucha definida deliberadamente, a la vez que conserva una vía controlada para los clientes antiguos.
:::

## Lo que necesita saber

### TLS protege una conexión, no todas las rutas automáticamente

Transport Layer Security (TLS) cifra el tráfico entre dos extremos y ayuda a protegerlo contra la interceptación y la modificación durante el tránsito. Amazon S3 acepta HTTP y HTTPS. HTTP transmite texto sin cifrar, por lo que enviar un objeto confidencial por HTTP expone su contenido a los observadores de la red. HTTPS usa TLS. AWS documenta la compatibilidad con TLS 1.2 y TLS 1.3 en los puntos de conexión de la API de S3, con la excepción indicada de que TLS 1.3 no se admite en Multi-Region Access Points. El cliente y el punto de conexión negocian un protocolo y un cifrado compatibles con ambos. Un punto de conexión seguro no obliga a todos los clientes a usarlo: una aplicación puede seguir eligiendo una URL HTTP, a menos que una política de recursos bloquee esa solicitud.

Un modelo de control útil incluye tres verificaciones. Primero, elija un punto de conexión compatible con TLS. Segundo, exija las propiedades de transporte que correspondan a la política de la organización. Tercero, observe las conexiones reales y corrija los clientes incompatibles. Una URL segura en el código fuente es útil, pero no demuestra que todos los llamantes la usen. La aplicación de políticas protege el recurso incluso cuando un cliente está mal configurado.

### Condiciones de la política del bucket

S3 admite la clave de condición global `aws:SecureTransport`, que evalúa si la solicitud usó HTTPS. Una política de bucket puede denegar explícitamente las solicitudes cuando ese valor es false. Esto verifica la seguridad del transporte sin restringir la versión específica de TLS. Si la política exige una versión mínima del protocolo, la clave de condición de S3 `s3:TlsVersion` permite realizar una comparación numérica. Estos controles responden a preguntas distintas: SecureTransport determina si se usa TLS; TlsVersion determina qué versión se negoció.

La denegación explícita es útil desde el punto de vista operativo porque prevalece sobre un permiso que de otro modo coincidiría. Aplique la instrucción tanto al ARN del bucket como al patrón ARN de sus objetos para cubrir, según lo previsto, las operaciones a nivel de bucket y de objeto. Valide el alcance de la política y pruebe los clientes esperados en un bucket que no sea de producción. Una política accidental que deniegue todas las solicitudes puede interrumpir la ingesta y la recuperación, por lo que debe mantener una vía de recuperación mediante administración autorizada.

### Política del listener y compatibilidad de clientes

Un listener HTTPS de ALB requiere una política de seguridad. Una política define los protocolos y cifrados admitidos para la negociación TLS entre el cliente y el balanceador de carga. El cliente y el listener negocian a partir de los conjuntos que admiten. La consola y los métodos de implementación de infraestructura pueden seleccionar valores predeterminados distintos si omite la política, así que revise explícitamente la política en la configuración en lugar de suponer que todos los entornos recibieron el mismo valor predeterminado. AWS no admite políticas de seguridad personalizadas para Application Load Balancers; elija una política administrada compatible.

Una política restrictiva puede cumplir un requisito de cumplimiento, pero rechazar clientes antiguos. Use los registros de conexión o de acceso de ALB para identificar los detalles del protocolo negociado y, a continuación, inventaríe los clientes antes de endurecer la política. La decisión debe tener en cuenta el protocolo mínimo requerido, la compatibilidad de los clientes y el estándar de la organización. Mantenga diferenciados en el diseño los tramos frontend y backend. Seleccionar una política de listener controla la negociación frontend; las conexiones backend siguen el comportamiento documentado por AWS según la política de listener seleccionada y no se pueden elegir de forma independiente del mismo modo.

| Control | Qué verifica | Uso operativo |
|---|---|---|
| `aws:SecureTransport` | Solicitud HTTPS frente a solicitud no HTTPS | Denegar solicitudes S3 en texto sin cifrar |
| `s3:TlsVersion` | Versión TLS negociada | Exigir una versión mínima del protocolo |
| Política de seguridad de ALB | Protocolos y cifrados para la negociación del listener | Estandarizar la compatibilidad de HTTPS entrante |
| Registros de conexión o de acceso | Protocolo realmente negociado | Identificar clientes antes de cambiar una política |

## Cómo funciona en la práctica

Para el bucket de carga, incluya una denegación explícita en la política del bucket. Conserve los permisos existentes de privilegio mínimo y agregue la denegación como una instrucción separada. Por ejemplo, la lógica de la política es:

```json
{
  "Effect": "Deny",
  "Principal": "*",
  "Action": "s3:*",
  "Resource": ["arn:aws:s3:::partner-ingest", "arn:aws:s3:::partner-ingest/*"],
  "Condition": {"Bool": {"aws:SecureTransport": "false"}}
}
```

Esta instrucción bloquea HTTP independientemente de un permiso más amplio. En una prueba controlada, envíe una solicitud HTTPS con el rol habitual de la aplicación y confirme que se realice correctamente. Luego pruebe una solicitud HTTP con la misma identidad y confirme que se deniegue. Evite incluir credenciales reales en el historial de comandos o en la salida de tickets. Si se necesita una versión mínima, use la clave de condición documentada `s3:TlsVersion` y verifique el umbral elegido con cada cliente compatible antes de implementarlo en producción.

Para el portal, defina el listener HTTPS de ALB y establezca explícitamente una política de seguridad aprobada en la plantilla de implementación. Consulte los protocolos de las políticas compatibles con la API de ELB al evaluar las opciones:

```sh
aws elbv2 describe-ssl-policies \
  --names ELBSecurityPolicy-TLS13-1-2-Res-2021-06
```

El comando devuelve información sobre los protocolos y cifrados de la política. Compare esos datos con la referencia de cumplimiento y el inventario de clientes de la aplicación. Habilite los registros pertinentes antes de un cambio gradual. Comience con un listener de prueba o un entorno de bajo riesgo, verifique que las conexiones de los clientes compatibles se realicen correctamente e inspeccione los informes de fallos de negociación. Un fallo puede deberse a la compatibilidad de protocolos del cliente, a la configuración de confianza o a la ruta de red; por eso, correlacione la hora y el origen antes de atribuirlo a la política.

Durante la ventana de cambio, implemente la política de manera coherente en cada entorno, verifique la configuración del listener después de la implementación y realice una solicitud TLS real desde un cliente aprobado. Confirme también que el nombre de host del certificado y la cadena de confianza se validen; el cifrado TLS sin una validación correcta de identidad no demuestra que el cliente haya llegado al servicio previsto. Supervise los errores de la aplicación y los resultados de la negociación. Mantenga disponible la configuración anterior para la reversión, sujeta a la aprobación de seguridad.

:::predict Verificación de evidencia: La política de S3 rechaza HTTP, mientras que los registros de ALB muestran que los clientes negocian protocolos distintos en dos entornos. ¿Qué debe comprobar el equipo antes de estandarizar los listeners?
Mantenga el rechazo de HTTP de S3 y haga por separado un inventario de los protocolos negociados por los clientes de ALB usando la evidencia de conexión disponible. Elija una política de seguridad administrada y aprobada para el listener que cumpla el requisito mínimo, pruebe gradualmente los clientes compatibles y verifique en cada entorno la política configurada y la validación correcta de la identidad TLS.
:::

```oca-lab
{
  "id": "awsscs-029-tls-rollout",
  "type": "branch",
  "title": "Revisar una implementación gradual de políticas TLS",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "S3 rechaza las solicitudes sin cifrar, pero los clientes de ALB negocian protocolos distintos entre entornos. ¿Qué debe hacer el equipo antes de implementarlo?",
      "choices": [
        {
          "label": "Usar evidencia de conexión para inventariar los clientes y luego elegir e implementar por etapas una política aprobada para el listener.",
          "verdict": "best",
          "outcome": "El equipo puede comprobar la compatibilidad y aplicar una política uniforme con evidencia.",
          "explain": "Un cambio gradual identifica a los clientes que podrían fallar con la política de protocolo elegida.",
          "next": "second"
        },
        {
          "label": "Usar la negociación exitosa de un entorno para aprobar todos los clientes.",
          "verdict": "avoid",
          "outcome": "Otros clientes aprobados podrían fallar durante la implementación.",
          "explain": "Los clientes de los dos entornos negocian protocolos distintos. Valide cada cliente requerido con la política propuesta para el listener."
        }
      ]
    },
    "second": {
      "prompt": "Un cliente aprobado falla después del cambio en el listener. ¿Qué debe verificar primero quien opera el sistema?",
      "choices": [
        {
          "label": "Revertir permanentemente todos los listeners antes de examinar la conexión fallida.",
          "verdict": "avoid",
          "outcome": "El problema de compatibilidad sigue sin explicación.",
          "explain": "Una reversión de emergencia puede restablecer el servicio, pero una decisión permanente requiere evidencia sobre el cliente que falla y la política."
        },
        {
          "label": "Comprobar la compatibilidad de protocolos negociados, la validación del certificado y la política del listener que se implementó realmente.",
          "verdict": "best",
          "outcome": "Quien opera puede aislar la evidencia de compatibilidad o configuración antes de decidir cómo corregirlo.",
          "explain": "Un error de negociación puede tener varias causas, así que verifique el cliente y la configuración implementada del listener."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que se fuerza HTTPS porque el punto de conexión lo admite.** Agregue una denegación de política para las solicitudes en texto sin cifrar.
- **Confundir la exigencia de seguridad del transporte con las versiones mínimas del protocolo.** Use `aws:SecureTransport` para exigir solo HTTPS y `s3:TlsVersion` para establecer un umbral de versión.
- **Confiar en un valor predeterminado implícito de ALB.** Establezca y revise explícitamente la política del listener en todos los métodos de implementación.
- **Cambiar la política antes de identificar a los clientes.** Use pruebas de conexión y una implementación gradual para detectar brechas de compatibilidad.
- **Tratar frontend y backend como una sola negociación TLS.** Revise cada tramo y el comportamiento backend documentado de ALB.
:::

:::exam-lens Enfoque del examen
- Elija entre exigir solo HTTPS y establecer una condición para una versión mínima de TLS.
- Identifique la función de una política de seguridad de ALB en la negociación de protocolos y cifrados.
- Use pruebas de conexión para gestionar la compatibilidad antes de endurecer una política.
- Distinga la protección entre el cliente y el balanceador de carga de los controles entre servicios.
:::

## Resumen

- S3 admite HTTP y HTTPS, por lo que una política de recursos puede exigir el cifrado durante el tránsito.
- `aws:SecureTransport` verifica el uso de HTTPS; `s3:TlsVersion` verifica una versión negociada.
- Los listeners HTTPS de ALB requieren una política de seguridad que determina los protocolos y cifrados admitidos.
- Los registros revelan el comportamiento de los clientes y respaldan una migración gradual de políticas.
- Valide la identidad, el alcance, la compatibilidad y la reversión antes de un cambio en producción.

Un registro de revisión útil incluye el nombre de la política elegida, el motivo por el que cumple la referencia, los grupos de clientes probados y las pruebas revisadas después de la implementación. Registre las excepciones con un responsable y una fecha de vencimiento o reevaluación. Esto evita que una autorización temporal por compatibilidad se convierta en una degradación permanente sin documentar. Cuando un cliente no pueda admitir la política requerida, aísle la excepción y planifique su corrección en lugar de debilitar todos los listeners. Revise el inventario cuando cambien las aplicaciones o las integraciones con socios.
