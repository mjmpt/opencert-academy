---
id: awsscs-l-006
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: es
title: Conservar las pruebas de los registros y demostrar la integridad de la entrega
summary: Cree un archivo de registros defendible separando los controles de entrega, acceso, validación de integridad, cifrado y retención.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS)
  checked: '2026-12-13'
  expect:
  - This file is called a digest file.
  - validate the integrity of CloudTrail log files
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
  title: Locking objects with S3 Object Lock (AWS)
  checked: '2026-12-13'
  expect:
  - write-once-read-many (WORM) model
  - retention period
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/encrypting-cloudtrail-log-files-with-aws-kms.html
  title: Encrypting CloudTrail log files with AWS KMS keys (SSE-KMS) (AWS)
  checked: '2026-12-13'
  expect:
  - SSE-KMS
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
Un equipo de pagos sujeto a regulación recibe un hallazgo de auditoría: su bucket central de CloudTrail contiene años de eventos, pero los administradores con permisos amplios de S3 pueden eliminar objetos, y nadie puede demostrar si los archivos entregados cambiaron después de su llegada. El equipo tiene una cuenta de seguridad independiente, un rastro de la organización y una política de retención aprobada por el departamento jurídico. La remediación debe conservar las pruebas sin obligar a que cada consulta de respuesta a incidentes espere a un especialista, y debe evitar interrumpir la entrega del rastro al reforzar los controles de acceso.

El responsable de seguridad divide el problema en preguntas distintas. ¿Se generan y entregan los eventos? ¿Puede un revisor detectar alteraciones? ¿Puede un operador o administrador comprometido eliminar las pruebas retenidas? ¿Quién puede leer el archivo y quién puede descifrarlo? Estos controles se superponen, pero ninguno demuestra todo lo anterior. Una escritura exitosa demuestra la entrega en ese momento. El cifrado protege la confidencialidad. La retención de objetos limita la eliminación. La validación de archivos de registro de CloudTrail proporciona pruebas de integridad para los archivos de registro de CloudTrail entregados y los archivos de resumen. Un diseño defendible especifica qué control responde a cada pregunta y prueba las interacciones antes de la implementación.
:::

## Lo que necesita saber

### La entrega y la integridad son aspectos distintos

CloudTrail puede validar la integridad de los archivos de registro entregados a S3. Cuando la validación está habilitada para un rastro, CloudTrail entrega archivos de resumen que hacen referencia a los archivos de registro y contienen hashes utilizados para detectar cambios o eliminaciones. La cadena de resúmenes permite a un investigador validar archivos durante un período, incluso comprobar si la secuencia de resúmenes está intacta. Esto constituye evidencia sobre los archivos entregados, pero no demuestra que todos los servicios de AWS hayan emitido todos los eventos que esperaba una empresa. Los selectores de eventos, el comportamiento de los servicios, los permisos, la configuración del rastro y el estado de la entrega siguen siendo importantes.

Es necesario proteger un resumen junto con los archivos de registro que describe. Si un atacante puede eliminar tanto el objeto de registro como el material de resumen correspondiente, el archivo no puede proporcionar las mismas pruebas. Restrinja los cambios en la configuración del rastro, la política del bucket, las reglas de ciclo de vida, las claves de cifrado y la configuración de validación. Mantenga un registro del rastro esperado y su destino. Genere alertas sobre cambios en la entrega o la configuración para que un investigador pueda distinguir un sistema inactivo de una canalización averiada.

### La retención debe ajustarse a los requisitos de las pruebas

Amazon S3 Object Lock proporciona un modelo WORM para los objetos. En el modo de gobernanza, los usuarios con permisos específicos pueden eludir la retención; en el modo de cumplimiento, un objeto protegido no se puede sobrescribir ni eliminar durante su período de retención, ni siquiera por el usuario raíz de la cuenta. Estos modos tienen consecuencias operativas distintas. El modo de cumplimiento debe adoptarse después de una revisión jurídica y operativa deliberada, porque un período de retención incorrecto puede impedir eliminar datos incluso si cambia la política.

Object Lock no sustituye al control de acceso, al cifrado ni a la validación de integridad. No demuestra que un objeto haya sido creado por el rastro esperado, y la retención por sí sola no establece que su contenido coincida con el original. A la inversa, la validación puede detectar cambios, pero no impide que alguien con permisos suficientes elimine un objeto. Aplique defensa en profundidad: permisos de escritura con alcance limitado, administración del archivo separada, objetos retenidos y validación de resúmenes.

### El cifrado y el control de acceso tienen dependencias

CloudTrail puede cifrar los archivos de registro entregados con SSE-KMS mediante una clave de KMS administrada por el cliente. Esa elección añade requisitos relacionados con la política de la clave y las concesiones para la ruta de entrega y los lectores. Si CloudTrail no puede usar la clave, la entrega puede fallar. Si los investigadores no tienen permiso para descifrar, pueden ver el objeto, pero no su contenido. Considere los cambios en la política de la clave como parte de los cambios en la canalización de registros y pruebe la entrega y la recuperación con los roles reales.

La política del bucket de S3 debe permitir que el servicio de CloudTrail escriba solo en las rutas previstas de cuenta y rastro, y debe denegar las escrituras sin cifrar cuando corresponda al diseño. Evite un principal amplio que pueda sobrescribir o eliminar objetos del archivo. Mantenga separado el rol de administración del rastro del rol de lectura del archivo. La documentación de CloudTrail describe los permisos necesarios para el bucket y ofrece ejemplos de políticas; adáptelos a la cuenta y al prefijo de la organización, en lugar de copiar sin revisión un ejemplo de alcance amplio.

### Elija los controles según el tipo de fallo que abordan

| Control | Pregunta principal que responde | Limitación importante |
|---|---|---|
| Estado de entrega de CloudTrail y alertas | ¿Están llegando los archivos de registro? | La llegada no demuestra que se haya registrado toda la actividad prevista |
| Validación de archivos de registro | ¿Pasan las comprobaciones de integridad los archivos entregados y los resúmenes? | Detecta problemas de integridad, pero no impide la eliminación |
| S3 Object Lock | ¿Se puede eliminar o sobrescribir un objeto retenido durante el período de retención? | No demuestra el origen ni la corrección del contenido |
| SSE-KMS | ¿Quién puede descifrar los datos de registro archivados? | El acceso a la clave puede impedir tanto la entrega como la investigación |
| Políticas del bucket y de la clave | ¿Qué principales pueden escribir, leer, cambiar o descifrar? | Un error en la política puede interrumpir la entrega o conceder acceso no previsto |

## Cómo funciona en la práctica

Primero, el equipo de seguridad registra el ARN del rastro, la región de origen, el estado de organización, el bucket de S3, el prefijo, la configuración de validación, la clave de cifrado y la cobertura prevista de cuentas. Verifica que el rastro de la organización esté configurado para incluir las regiones requeridas y que la incorporación de cuentas miembro no deje inadvertidamente ninguna brecha. Después habilita la validación de archivos de registro y confirma que los archivos de resumen aparezcan en el destino previsto. El equipo documenta quién puede modificar el rastro y quién puede cambiar el bucket, el ciclo de vida, Object Lock y las políticas de claves.

Para realizar una comprobación de integridad, un analista autorizado usa el comando de validación de CloudTrail de AWS CLI en un intervalo de tiempo acotado. La sintaxis acepta un ARN de rastro y horas de inicio y finalización opcionales. El analista selecciona el rastro y el período correctos a partir del registro del incidente y, a continuación, revisa el resultado del comando, en lugar de considerar que la mera ejecución del comando equivale al éxito:

```sh
aws cloudtrail validate-logs \
  --trail-arn arn:aws:cloudtrail:us-east-1:111122223333:trail/org-security \
  --start-time 2026-12-01T00:00:00Z \
  --end-time 2026-12-02T00:00:00Z
```

El ARN y las marcas de tiempo reales deben coincidir con el entorno y la investigación. La validación depende de que los archivos de resumen estén disponibles. La ausencia de un resumen o un error de validación es una señal para investigar, no un motivo para descartar las pruebas. Registre en el expediente del caso el comando, el intervalo seleccionado, el resultado, el operador y cualquier archivo que falte. Para que el proceso sea repetible, automatice la validación de intervalos acotados y genere alertas ante fallos, conservando una vía de revisión humana para períodos ambiguos.

Antes de habilitar Object Lock en el archivo de producción, el equipo prueba la configuración del bucket y la retención prevista en un bucket que no sea de producción. Elige el modo de gobernanza o el de cumplimiento según los requisitos legales y documenta el rol que puede eludir la retención de gobernanza. Confirma que el período de retención se ajuste a la política y prueba que la entrega de registros prevista pueda crear objetos. También comprueba que la configuración del ciclo de vida y el comportamiento de replicación coincidan con el diseño del archivo. El diseño de retención debe probarse antes de colocar pruebas bajo un período largo e irreversible.

La política de la clave se prueba desde ambos lados. Tras configurar SSE-KMS, se comprueba una entrega representativa del rastro. A continuación, un rol de investigador enumera y recupera una muestra autorizada y la descifra, mientras que se deniega el acceso a un rol no autorizado. Un administrador de claves puede administrar la clave sin obtener automáticamente amplios derechos de lectura del archivo, y un lector del archivo no adquiere permiso para modificar el rastro. El equipo registra cómo gestionará la desactivación de claves, la rotación, las modificaciones de políticas y el acceso durante incidentes, para que un cambio rutinario no vuelva ilegibles de forma inesperada las pruebas históricas.

En cuanto a la supervisión operativa, las alarmas cubren los errores de entrega y los cambios en el rastro, la política del bucket de S3, la política de la clave de KMS y la configuración de retención. En un ejercicio periódico, se selecciona un intervalo de muestra, se validan sus archivos de CloudTrail, se recupera una muestra como investigador, se comprueba que se aplique el control de retención y se confirma que los resultados queden registrados en el registro de auditoría. Esto prueba el flujo de trabajo y sus dependencias, en lugar de limitarse a comprobar que existe un bucket.

:::predict El bucket de seguridad recibe archivos de CloudTrail, pero los administradores generales de S3 pueden eliminarlos y las personas revisoras no pueden demostrar su integridad. ¿Qué controles distintos debe validar el equipo?
Confirme que la validación de archivos de registro de CloudTrail esté habilitada y que se puedan comprobar los archivos digest; use un control de retención aprobado que limite la eliminación y revise el acceso de mínimo privilegio a S3 y KMS. Pruebe que la entrega del rastro siga funcionando después de los cambios en las políticas, porque la integridad, la retención, la confidencialidad y la entrega responden a riesgos distintos.
:::

:::warning Errores comunes
- **Tratar la validación como prevención.** La validación puede revelar modificaciones o material faltante. No impide que un principal autorizado elimine un objeto si este no tiene protección de retención. Añada retención y permisos restrictivos.
- **Tratar la retención como autenticidad.** Object Lock conserva un objeto según el modo y el período configurados. Valide los archivos de CloudTrail y proteja el proceso que configura el rastro y el archivo.
- **Endurecer la política del bucket sin probar la entrega.** Una condición o ruta de recurso que excluya el rastro puede detener la llegada de nuevos registros. Pruebe con el rastro real y supervise el estado de entrega después de los cambios.
- **Cifrar sin probar la ruta de KMS.** Una política de clave puede bloquear las escrituras de CloudTrail o las lecturas de los responsables de respuesta. Verifique ambas operaciones con las identidades previstas antes de la implementación.
- **Suponer que una validación exitosa demuestra que la telemetría está completa.** La validación comprueba la integridad de los registros entregados. Compruebe por separado la cobertura de eventos, los selectores, la incorporación de cuentas y regiones, y el estado de entrega.
:::

:::exam-lens Enfoque del examen
- Distinga la validación de integridad, la retención inmutable, el cifrado y el control de acceso según los riesgos que aborda cada uno.
- Seleccione controles para el archivo de registros que conserven las pruebas entre cuentas y mantengan funcional la entrega.
- Identifique cómo afectan los permisos de la clave de KMS tanto a la entrega de CloudTrail como a la investigación.
- Explique por qué los archivos de resumen y la configuración protegida del archivo son importantes para una revisión de integridad posterior.
:::

## Resumen

- La validación de archivos de registro de CloudTrail usa archivos de resumen para comprobar la integridad de los archivos de registro entregados.
- La validación de integridad detecta cambios; no impide la eliminación.
- S3 Object Lock aplica un modelo de retención WORM con modos de gobernanza y cumplimiento.
- SSE-KMS protege la confidencialidad, pero introduce dependencias de políticas de clave para escritores y lectores.
- Pruebe conjuntamente la entrega, la validación, la retención, la recuperación y las alertas antes de confiar en el archivo.
