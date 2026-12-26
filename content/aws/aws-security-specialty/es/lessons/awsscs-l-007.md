---
id: awsscs-l-007
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: es
title: Rastree eventos faltantes a través de una ruta de entrega de CloudTrail
summary: Use el estado del trail y los diagnósticos del destino para localizar el enlace que falló en una ruta de entrega de eventos de auditoría.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Troubleshoot security monitoring, logging, and alerting solutions
  - Analyze the functionality, permissions, and configuration of resources
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-troubleshooting.html
  title: Troubleshooting issues with an organization trail (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - LatestDeliveryError
  - LatestCloudWatchLogsDeliveryError
  - fix the bucket policy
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
Una aseguradora regional informa que su cuenta central de seguridad no tiene eventos de administración recientes de una cuenta miembro recién incorporada. El trail de la organización está habilitado y las cuentas más antiguas aún entregan eventos. El analista de guardia debe distinguir entre un fallo del destino y un problema de inscripción en la Región o de políticas de la organización antes de cambiar los controles de acceso.
:::

## Lo que necesita saber

### Siga la ruta del evento

La solución de problemas comienza por identificar dónde debería aparecer la evidencia. Un trail de CloudTrail puede entregar archivos de registro a un bucket de S3 y también puede entregar eventos a CloudWatch Logs. Se trata de destinos independientes, con permisos y campos de estado propios. Que la entrega a S3 esté en buen estado no demuestra que la entrega a CloudWatch Logs también lo esté, y la existencia de un grupo de registros de CloudWatch no demuestra que todas las cuentas de la organización estén aportando eventos.

El objetivo de detección de SCS-C03 incluye explícitamente analizar la funcionalidad, los permisos y la configuración de los recursos, así como remediar la falta de registros. La página de tareas de AWS enumera como ejemplos el registro de Lambda, el registro de API Gateway, las comprobaciones de estado y el registro de CloudFront. El mismo método disciplinado se aplica a distintas fuentes: confirme que el productor esté activo, inspeccione su destino y su rol, verifique la política del destino y, luego, compruebe si la cuenta o la Región esperada está dentro del alcance.

Para un trail de la organización, primero inspeccione sus detalles y ejecute `get-trail-status`. `LatestDeliveryError` informa de un error de entrega al destino de S3. `LatestCloudWatchLogsDeliveryError` informa de un error de entrega al destino de CloudWatch Logs. Estos campos permiten acotar el dominio del fallo. Es posible que un tiempo de espera agotado no aparezca como `LatestDeliveryError` de S3, por lo que la ausencia de ese campo no demuestra que todas las entregas se hayan completado. Examine conjuntamente el estado real del trail, el historial de eventos, la hora de entrega y el contenido del destino.

### Distinga los fallos del destino de los problemas de cobertura

Cuando una cuenta miembro no tiene eventos, compruebe si la Región de origen del trail es de suscripción opcional. AWS documenta que un trail de organización multirregional cuya Región de origen es de suscripción opcional no recibe actividad de las cuentas miembro que no hayan habilitado esa Región. Se trata de un problema de alcance e inscripción, no de la política del bucket de S3. Inspeccione también las políticas basadas en recursos de la organización. Una denegación explícita puede prevalecer sobre los permisos otorgados mediante el rol vinculado al servicio de CloudTrail, por lo que un rol que parece correcto aún puede estar bloqueado en el límite de la organización.

Cuando falten archivos en S3, inspeccione los detalles del trail para buscar advertencias de entrega y compruebe la política del bucket. CloudTrail debe tener permiso para escribir en el bucket designado. AWS también documenta que un trail mal configurado puede reintentar la entrega durante 30 días, por lo que dejar un destino defectuoso sin atender puede tener consecuencias operativas. Corrija la política del destino o designe un bucket adecuado y, luego, valide las nuevas entregas en vez de suponer que las brechas anteriores se completarán de inmediato.

Si la entrega a S3 funciona, pero CloudWatch Logs está vacío, compruebe la política del rol de CloudWatch Logs y el error de entrega a CloudWatch informado por el trail. No repare la política del bucket si el fallo está en la ruta independiente de Logs. A la inversa, si falta solo una cuenta miembro, verifique la inscripción de esa cuenta en la Región y la política de la organización antes de ampliar una política central del destino. La solución de problemas con cambios mínimos limita la corrección al límite que falla.

### Preserve la evidencia durante la reparación

Registre la fuente de eventos, la cuenta, la Región, el intervalo de tiempo, el ARN del trail y el destino esperados. Compárelos con las horas de la última entrega correcta y los campos de error. Una discrepancia en la marca de tiempo puede indicar que la ventana de búsqueda o la Región son incorrectas, en lugar de señalar un fallo de la canalización. Una nota útil del incidente identifica tanto el comando de diagnóstico como el valor observado, porque quien intervenga después debe poder distinguir entre un campo vacío y un comando que nunca se ejecutó.

## Cómo funciona en la práctica

Para la cuenta reportada, el analista comprueba el trail en su Región de origen y, luego, ejecuta:

```bash
aws cloudtrail get-trail-status --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-audit --region us-east-1
```

El comando devuelve el estado de entrega del trail configurado. El analista registra `LatestDeliveryError`, `LatestCloudWatchLogsDeliveryError` y las horas de entrega más recientes. Si S3 presenta un error, inspeccione la política del bucket y los detalles del trail. Si el campo de CloudWatch presenta un error, inspeccione la política del rol de Logs. Si ambas rutas de destino parecen estar en buen estado, pero falta la cuenta miembro, verifique que la cuenta se haya suscrito a la Región de origen del trail y que ninguna política de recursos de la organización entre en conflicto con el rol vinculado al servicio.

Una secuencia segura de reparación es:

1. Confirme el nombre del trail, la Región de origen y el ID de la cuenta miembro.
2. Consulte el estado antes de modificar cualquier política.
3. Asocie el campo de estado que falla con su destino.
4. Compruebe la política específica o la inscripción en la Región que corresponda a esa ruta.
5. Corrija el defecto y, luego, verifique que un evento nuevo llegue al destino esperado.
6. Conserve las marcas de tiempo y el resultado del estado en el registro del incidente.

No considere la edición de una política de IAM como primer paso genérico. Una cuenta miembro que no aparece porque no ha habilitado una Región de suscripción opcional seguirá sin aparecer después de un cambio en la política del bucket. Del mismo modo, una denegación explícita a nivel de la organización no se corrige otorgando más permisos a un rol de entrega no relacionado. Identifique el enlace que falló antes de editar los controles.

### Comparación de diagnósticos

| Síntoma | Primer diagnóstico | Límite probable |
|---|---|---|
| `LatestDeliveryError` tiene un valor | Detalles del trail y política del bucket de S3 | Acceso de escritura al destino de S3 |
| `LatestCloudWatchLogsDeliveryError` tiene un valor | Detalles del trail y política del rol de CloudWatch Logs | Autorización del destino de Logs |
| Falta una cuenta miembro | Región de origen e inscripción de la cuenta en la Región | Alcance de cobertura de la organización |
| La política parece permisiva, pero falla la actividad de la organización | Interacción entre la política de recursos de la organización y el rol vinculado al servicio | Denegación explícita o política de la organización |
| No hay errores, pero el intervalo de tiempo esperado está vacío | Confirme la hora del evento, la Región y el estado de entrega | Alcance de búsqueda o evidencia retrasada |

### Revisión de diagnóstico: comparar un miembro que funciona con la cuenta nueva

Use la misma categoría de evento y Región para ambas cuentas, de modo que la comparación aísle el cambio de inscripción. Confirme que la cuenta nueva siga siendo miembro de la organización, que el rastro de organización la incluya y que se apliquen los parámetros necesarios para los eventos de administración. Luego compruebe si el rastro informa de un fallo de entrega y si la política del bucket central permite escribir al rastro de organización esperado. La falta de un objeto puede deberse a una brecha de cobertura o a un problema del destino, así que no modifique la política del bucket antes de conocer el estado de entrega del rastro. Verifique que el evento se haya generado en una Región cubierta por el rastro y que el intervalo de tiempo incluya el evento. Antes de corregir una causa, conserve en el ticket la configuración del rastro, el estado de la cuenta y los detalles del error de entrega. Después del cambio, verifique que aparezca un evento nuevo de forma centralizada y que los demás miembros sigan entregando datos. Esta comparación controlada reduce el riesgo de resolver el síntoma otorgando acceso de escritura amplio al destino o cambiando innecesariamente la configuración de toda la organización.

:::predict Las cuentas antiguas de la organización entregan eventos de administración, pero una cuenta recién inscrita no tiene registros recientes en la cuenta de seguridad. ¿Qué comprobaciones distinguen una brecha de cobertura de un fallo de entrega?
Compruebe la cobertura del rastro de organización y de la Región para la cuenta miembro; luego inspeccione el último estado de entrega del rastro y los permisos del destino en la cuenta de seguridad. Compare un evento conocido y la llegada del objeto con los de un miembro que funciona; conserve la evidencia de la configuración actual antes de aplicar una corrección específica.
:::
```oca-lab
{
  "id": "awsscs-007-member-trail-diagnosis",
  "type": "branch",
  "title": "Distinguir la cobertura del rastro para una cuenta nueva de la entrega",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "Una cuenta recién inscrita no tiene eventos de administración centrales recientes, pero los miembros antiguos siguen entregándolos. ¿Qué debe comparar la persona analista de guardia?",
      "choices": [
        {
          "label": "Otorgue a la cuenta nueva acceso amplio al bucket de seguridad antes de comprobar el estado del rastro.",
          "verdict": "avoid",
          "outcome": "Se cambia un permiso amplio sin evidencia de que el destino haya rechazado la entrega.",
          "explain": "Es posible que la cuenta no esté cubierta o que la Región pertinente quede fuera del alcance. Conserve la evidencia actual e identifique primero el límite donde ocurre el fallo."
        },
        {
          "label": "Compruebe el estado de miembro, la cobertura del rastro de organización y el alcance de la Región; luego compare el último estado de entrega de la cuenta con el de un miembro que funciona.",
          "verdict": "best",
          "outcome": "La persona analista puede determinar si la cuenta está fuera del rastro o si sus registros fallan durante la entrega.",
          "explain": "Tanto la cobertura como la entrega pueden explicar la ausencia de objetos. Comparar la misma configuración y el estado con los de un miembro que funciona permite acotar la causa.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "El rastro cubre al miembro y la Región, pero el estado de entrega informa de una denegación de la política del bucket. ¿Qué debe hacerse a continuación?",
      "choices": [
        {
          "label": "Cambie la configuración de Regiones de toda la organización porque el error del bucket menciona la entrega.",
          "verdict": "avoid",
          "outcome": "El cambio afecta al alcance aunque el fallo registrado esté en el destino.",
          "explain": "Use el error para elegir la corrección. Una denegación de la política del bucket requiere un ajuste limitado en el destino, no un cambio de cobertura sin relación."
        },
        {
          "label": "Aplique una corrección específica a quien escribe mediante el rastro de organización y confirme que un evento de administración nuevo llegue de forma centralizada.",
          "verdict": "best",
          "outcome": "La política corregida se valida con evidencia nueva de la cuenta miembro que antes faltaba.",
          "explain": "Un error de entrega apunta al límite del destino. Corrija solo la condición necesaria para quien escribe y verifique la llegada de un objeto nuevo y la continuidad de la entrega."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Cambiar la política de S3 para cada evento faltante.** Distinga el estado de S3 del estado de CloudWatch Logs y de la cobertura de las cuentas.
- **Suponer que multirregional significa que todas las Regiones están habilitadas.** Compruebe la inscripción en las Regiones de suscripción opcional para la Región de origen del trail.
- **Tratar un rol vinculado al servicio como inmune a una denegación explícita.** Inspeccione las políticas de recursos de la organización cuando los permisos del rol parezcan adecuados.
- **Interpretar un campo de error vacío como prueba de entrega.** Correlacione el estado, las marcas de tiempo, los detalles del trail y los datos del destino.
- **Reemplazar un bucket antes de conservar el diagnóstico.** Capture primero el error y la configuración del trail y, luego, realice la corrección específica.
- **Cerrar el incidente después de cambiar únicamente la política.** Confirme que un evento nuevo llegue al destino previsto.
:::

:::exam-lens Enfoque del examen
- Use `get-trail-status` para identificar qué canal de entrega informa de un error.
- Distinga los permisos del bucket de S3 de los permisos del rol de CloudWatch Logs.
- Compruebe la inscripción en las Regiones de suscripción opcional cuando falte actividad del trail de la organización para una cuenta miembro.
- Considere las políticas de recursos de la organización que pueden entrar en conflicto con el rol vinculado al servicio de CloudTrail.
- Valide la recuperación con un evento nuevo y evidencia en el destino.
:::

## Resumen

- Las rutas de entrega de CloudTrail a S3 y CloudWatch Logs tienen diagnósticos distintos.
- `LatestDeliveryError` señala un problema de entrega a S3; el campo de CloudWatch Logs identifica su ruta independiente.
- Un trail de la organización puede omitir una cuenta miembro debido a la inscripción en la Región o a la política de la organización.
- Una nueva entrega correcta aporta evidencia de recuperación más sólida que un cambio de política por sí solo.
