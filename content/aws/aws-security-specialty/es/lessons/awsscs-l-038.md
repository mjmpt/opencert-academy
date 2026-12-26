---
id: awsscs-l-038
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: es
title: Aplicar reglas de implementación antes de que cambien los recursos
summary: Combine la validación de plantillas y los controles en tiempo de implementación para detectar temprano las configuraciones inseguras
  y bloquearlas en el punto de aplicación.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cloudformation-guard.html
  title: Validate templates with Guard
  checked: '2026-12-13'
  expect:
  - policy-as-code tool
  - policy-as-code tool
- url: https://docs.aws.amazon.com/cloudformation-cli/latest/hooks-userguide/creating-and-managing-hooks.html
  title: Creating and managing CloudFormation Hooks
  checked: '2026-12-13'
  expect:
  - evaluate your CloudFormation resources before allowing stack creation, modification, or deletion
  - Set the Hook mode to either warn users about non-compliance or prevent non-compliant operations
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: SCS-C03, in use beginning 2025-12-02
---

:::brief Escenario
Un equipo de servicios financieros descubre que las plantillas de infraestructura tienen configuraciones incoherentes de cifrado y acceso público. La canalización de compilación comprueba la sintaxis, pero un desarrollador aún puede enviar una plantilla válida que cree un recurso de almacenamiento expuesto. El responsable de seguridad quiere ofrecer comentarios rápidos durante el desarrollo y contar con un control central que evalúe las operaciones de las pilas incluso cuando un equipo usa una canalización diferente.
:::

## Lo que necesita saber

### Separe los comentarios de la aplicación de controles

La implementación segura requiere controles en más de un punto. Una comprobación local o de CI detecta errores cerca de quien los creó y puede ofrecer una explicación útil en una solicitud de incorporación de cambios. Un control en el límite de la operación de CloudFormation evalúa el recurso cuando se crea, actualiza o elimina una pila. Estas capas abordan distintos modos de fallo: una comprobación temprana agiliza la corrección, mientras que un punto de aplicación reduce la dependencia de que todos los equipos adopten el mismo flujo de trabajo.

AWS CloudFormation Guard es una herramienta de políticas como código. Una regla de Guard describe configuraciones obligatorias o prohibidas y evalúa datos JSON o YAML. Puede validar plantillas de CloudFormation, conjuntos de cambios y otros documentos de configuración compatibles. Una regla puede comprobar que un recurso tenga una configuración de cifrado o que una regla de red no exponga ampliamente un puerto administrativo. Guard evalúa los datos que recibe; no realiza por sí mismo llamadas a la API de AWS ni garantiza que no se pueda eludir la comprobación durante una implementación.

Guard puede ejecutarse en un editor, como enlace previo a la confirmación o en una compilación automatizada. El trabajo de CI debe fallar ante una infracción de políticas y hacer que el resultado sea visible para quienes revisan los cambios. Las reglas necesitan pruebas y responsables. Si una excepción es legítima, represéntela mediante una condición específica y revisada, junto con una fecha de vencimiento o un proceso de seguimiento. Una excepción amplia que permita silenciosamente todos los recursos anula el propósito del control.

### Guard y CloudFormation Hooks

CloudFormation Hooks proporcionan evaluación antes de que CloudFormation permita crear, modificar o eliminar pilas. Un Guard Hook utiliza reglas de Guard como lógica de evaluación. Otras opciones de Hook incluyen controles proactivos del catálogo de controles de AWS Control Tower, controles de protección de datos y continuidad del negocio, Lambda Hooks y Hooks personalizados. Seleccione el mecanismo según el origen del control y la responsabilidad operativa.

Los Hooks se pueden configurar para emitir advertencias o impedir operaciones que no cumplan las políticas. El modo de advertencia permite observar y ajustar antes de aplicar controles, pero no bloquea un cambio arriesgado. Una implementación deliberada puede comenzar con advertencias, revisar los hallazgos y los falsos positivos y, luego, pasar tipos de recursos seleccionados al modo de bloqueo. El alcance de la aplicación es importante: especifique qué tipos de recursos, pilas y acciones se evalúan, y verifique que el Hook esté activo en cada cuenta y Región donde deba aplicarse la política.

Según la configuración, Guard Hooks pueden evaluar tipos de recursos, plantillas de pilas completas, conjuntos de cambios o recursos de Cloud Control API. Se pueden aplicar a acciones de creación, actualización y eliminación. Esto los hace útiles para controles que deben abarcar más de una canalización de creación. Sin embargo, un Hook no sustituye la autorización de IAM, las políticas de control de servicios ni la supervisión en tiempo de ejecución. Evalúa la configuración dentro del alcance y la política definidos. No responde a todas las preguntas sobre identidad, acceso a datos o desviación posterior de la configuración.

### Redacte reglas precisas y fáciles de mantener

Una regla debe expresar un control en términos que el equipo pueda verificar. «Todos los buckets deben ser seguros» es demasiado impreciso. Una regla útil identifica el tipo de recurso y la propiedad o condición que expresa el control previsto. Use reglas con nombre para comprobaciones reutilizables y manténgalas lo bastante sencillas como para revisarlas. AWS señala que las reglas complejas pueden ser difíciles de mantener y probar.

Pruebe con ejemplos conformes y no conformes. Incluya casos límite, como un recurso cuyo cifrado usa una clave administrada por el cliente, o una política de almacenamiento que concede acceso a una entidad principal de servicio específica. No escriba una regla que suponga que una propiedad siempre está presente si las plantillas pueden omitirla válidamente y depender del valor predeterminado del servicio. Confirme la especificación del recurso de AWS y el comportamiento del servicio antes de definir la semántica de la política.

## Cómo funciona en la práctica

El equipo define una política que exige la configuración de cifrado aprobada para los recursos de almacenamiento seleccionados. Quienes crean las plantillas ejecutan Guard localmente y CI ejecuta las mismas reglas versionadas contra las plantillas antes de la fusión. La canalización publica resultados legibles por máquina y exige que la comprobación de políticas se apruebe. Las pruebas de reglas incluyen un ejemplo conforme y casos de cifrado ausente, una configuración más débil y una excepción válida.

Por separado, el equipo de seguridad de la nube configura un Guard Hook para los tipos de recursos pertinentes en las cuentas de producción. Comienza en modo de advertencia mientras el equipo mide los hallazgos. El equipo examina cada advertencia, corrige las plantillas y acota las excepciones necesarias. Una vez cumplidos los criterios de implementación, el Hook pasa al modo de bloqueo. Una operación de pila que no supere la evaluación del Hook se investiga mediante el resultado del Hook y el evento de implementación; los operadores no eluden el control implementando por una segunda vía.

Una regla representativa podría expresar la intención de la siguiente manera. La sintaxis precisa de Guard depende de las propiedades del recurso y de la versión de la regla, así que valide la regla con la CLI de Guard instalada y pruebe las plantillas antes de usarla:

```guard
let storage = Resources.*[ Type == "AWS::S3::Bucket" ]

rule storage_requires_encryption when %storage !empty {
    %storage.Properties.BucketEncryption exists
}
```

Esta comprobación sencilla solo afirma que existe la propiedad de cifrado. Es posible que la política de producción deba inspeccionar el algoritmo configurado, la referencia a la clave, las excepciones y las interacciones con los recursos existentes. Una regla sintácticamente válida aún puede ser débil desde el punto de vista semántico. Mantenga las pruebas de las reglas junto a estas y exija revisión cuando cambie cualquiera de las dos.

| Control | Cuándo evalúa | Valor principal | Limitación principal |
|---|---|---|---|
| Guard en CI | Antes de la fusión o la implementación | Comentarios rápidos y pruebas de políticas repetibles | Solo cubre los flujos de trabajo que lo ejecutan |
| Guard Hook | En operaciones compatibles de CloudFormation o Cloud Control | Advertencia o prevención centralizada en el momento de la operación | Se aplica solo al alcance y las acciones configurados |
| IAM y políticas de la organización | Cuando se autoriza una solicitud a la API | Limita quién puede realizar determinadas clases de acciones | No valida todas las propiedades de los recursos |
| Evaluación de AWS Config | Sobre la configuración registrada de los recursos | Detecta e informa el estado de conformidad | Por lo general, evalúa después de que existe la configuración |

Un flujo de trabajo maduro realiza un seguimiento tanto del estado de las políticas como de la cobertura de implementación. Un resultado correcto de CI no demuestra que el Hook de producción esté activo. Una advertencia del Hook no demuestra que todas las plantillas se comprueben en el control de código fuente. Registre la versión de la regla, la configuración del Hook, las cuentas y Regiones de destino, el modo y la persona responsable de las excepciones. Durante una revisión de controles, compare esos registros con las vías de implementación reales y el inventario de cuentas.

:::predict Una plantilla supera las comprobaciones locales de sintaxis de Guard, pero los equipos pueden desplegar mediante distintas canalizaciones. ¿Qué permite tomar una decisión central durante la operación?
Usa un CloudFormation Hook configurado adecuadamente para evaluar las operaciones de la pila y confirma el modo de aplicación y la cobertura de las operaciones pertinentes.
:::

:::warning Errores comunes
- **Tratar la validación de Guard como prevención de implementaciones.** Una comprobación de la CLI solo bloquea una operación si la canalización respeta su resultado; use un Hook para evaluar en el momento de la operación.
- **Dejar un Hook indefinidamente en modo de advertencia.** Las advertencias son evidencia, no aplicación de controles. Defina un criterio de transición y un responsable.
- **Escribir reglas imprecisas o demasiado amplias.** Pruebe propiedades específicas de los recursos y excepciones válidas para evitar tanto falsos negativos como bloqueos innecesarios de cambios.
- **Suponer que la cobertura del Hook es global.** Confirme los tipos de recursos, las acciones, las cuentas, las Regiones y los filtros de pilas en la configuración real.
- **Usar comprobaciones de políticas en lugar de controles de acceso.** Guard y Hooks no sustituyen IAM, las barreras de protección de la organización ni la detección en tiempo de ejecución.
- **Ignorar el mantenimiento de las reglas.** Versione las reglas, pruebe los cambios y documente quién aprueba las excepciones para que el control siga siendo comprensible.
:::

:::exam-lens Enfoque del examen
- Distinga la validación de plantillas en una canalización de desarrollo de la evaluación durante las operaciones de las pilas.
- Elija Guard para comprobaciones de políticas como código sobre configuraciones JSON o YAML.
- Reconozca que los Hooks pueden emitir advertencias o impedir operaciones que no cumplan las políticas.
- Evalúe el alcance del control, incluidos los tipos de recursos, las acciones y las ubicaciones de implementación.
- Combine la política de implementación con controles de identidad y supervisión posterior a la implementación.
:::

## Resumen

- Guard comprueba la configuración frente a reglas de políticas explícitas y puede ejecutarse antes de una implementación.
- CloudFormation Hooks evalúa las operaciones configuradas y puede emitir advertencias o bloquearlas.
- La aplicación depende del modo y el alcance del Hook, que deben revisarse en todas las cuentas y Regiones.
- Las reglas necesitan pruebas, responsables definidos y excepciones específicas.
- Las comprobaciones de políticas complementan la autorización de IAM y la supervisión del cumplimiento.
