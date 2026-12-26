---
id: awsscs-l-039
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: es
title: Evaluar el cumplimiento de los recursos con AWS Config
summary: Use las reglas y los paquetes de conformidad de AWS Config para evaluar la configuración de los recursos frente a los requisitos de seguridad.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/evaluate-config.html
  title: Evaluating resources with AWS Config rules
  checked: '2026-12-13'
  expect:
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
- url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
  title: Conformance packs
  checked: '2026-12-13'
  expect:
  - conformance pack
  - AWS Config rules and remediation actions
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
Una empresa regional de servicios de salud recibe un hallazgo de auditoría que indica que varios buckets de S3 permiten el acceso público. El equipo de seguridad necesita una forma repetible de identificar los recursos afectados, distinguir las infracciones actuales de la falta de evidencias y mostrar cuándo se cumplió el control. Una hoja de cálculo exportada una vez por trimestre no permite determinar si un bucket cambió después de la exportación.
:::

## Lo que debe saber

### El cumplimiento es un resultado de evaluación, no una puntuación general de seguridad

AWS Config registra elementos de configuración para los tipos de recursos compatibles y los evalúa con respecto a reglas. Una regla expresa una propiedad deseada, como exigir el cifrado o prohibir el acceso público de lectura. Su resultado se aplica a un recurso y una regla determinados. `COMPLIANT` significa que la configuración evaluada cumple esa regla. `NON_COMPLIANT` significa que no la cumple. `NOT_APPLICABLE` significa que la regla no se aplica a ese recurso. `INSUFFICIENT_DATA` significa que Config no puede determinar el resultado con la información disponible. Tratar los dos últimos estados como aprobados oculta las deficiencias de evidencia.

Una regla puede estar administrada por AWS o ser una regla personalizada creada por usted. Las reglas administradas exponen parámetros definidos por AWS. Las reglas personalizadas usan Lambda o el lenguaje de políticas Guard, según el tipo de regla. Elija la regla más sencilla que represente con precisión el control. Una regla denominada `encrypted-volumes` no demuestra que compruebe la clave de cifrado requerida ni todos los tipos de volúmenes. Antes de usar su resultado como evidencia de auditoría, lea su alcance, activador y parámetros.

### El momento de la evaluación afecta lo que significa el resultado

Un cambio de configuración puede activar una evaluación, y algunas reglas pueden ejecutarse periódicamente. Una evaluación periódica resulta útil para detectar recursos que no han cambiado, pero que aun así deben comprobarse. La evaluación activada por cambios puede ofrecer una respuesta más rápida después de que llegue un elemento de configuración pertinente. Ninguno de estos mecanismos implica que el resultado sea instantáneo. El registro y la evaluación llevan tiempo, y el responsable del control debe definir un retraso de evidencia aceptable.

Las reglas de Config evalúan la configuración de los recursos. No demuestran que una aplicación se comporte de forma segura, que una persona haya seguido un proceso de aprobación ni que no haya vulnerabilidades. El resultado conforme de una regla es evidencia de una propiedad declarada en un punto de su historial de evaluación. Combínelo con otras evidencias cuando un requisito se refiera a la identidad, el comportamiento en tiempo de ejecución, la clasificación de datos o los procesos operativos.

### El alcance forma parte del control

Los tipos y el alcance de los recursos de una regla determinan qué evalúa. Una regla para buckets de S3 no dice nada sobre un tipo de recurso no registrado. En los servicios regionales, debe prestar atención a la región de AWS. Un requisito para toda la organización puede necesitar una regla implementada en cada cuenta y región pertinentes, con resultados agregados de forma centralizada. La vista central solo será tan completa como las cuentas de origen, las regiones, la configuración de registro y la configuración de agregación.

Los paquetes de conformidad agrupan reglas y acciones de corrección opcionales en un paquete que se puede implementar. Pueden proporcionar una base coherente en todas las cuentas y regiones. No eliminan la necesidad de inspeccionar la aplicabilidad y los parámetros de cada regla incluida. Aunque un paquete se implemente correctamente, puede seguir indicando incumplimientos, incluir recursos fuera de su alcance o carecer de datos porque un registrador no está capturando los tipos de recursos necesarios.

### Separe la detección de la corrección

Una regla informa si una configuración coincide con un requisito. La corrección es una acción independiente que puede ser manual o automatizada. La corrección automática puede ser adecuada para una configuración reversible y definida de forma precisa. También puede interrumpir una carga de trabajo si modifica un recurso sin entender su propósito. Para controles de gran impacto, comience con notificaciones y asigne un responsable documentado. En el caso de hallazgos deterministas y de bajo riesgo, pruebe la corrección en una cuenta que no sea de producción y conserve el registro del cambio.

Cuando sea compatible, una regla también se puede evaluar en modo de detección o proactivo. La evaluación de detección usa los recursos registrados para identificar configuraciones actuales. La evaluación proactiva comprueba una configuración de recurso propuesta antes de su implementación, cuando el servicio y la regla pertinentes admiten ese flujo de trabajo. No dé por sentado que todas las reglas administradas admiten la evaluación proactiva. Elija el modo según el punto de control y confirme los tipos de recursos compatibles.

## Cómo funciona en la práctica

El equipo de seguridad define un requisito: los buckets de S3 no deben permitir el acceso público de lectura. Primero comprueba que AWS Config esté registrando el tipo de recurso pertinente en cada cuenta y región dentro del alcance. Luego implementa una regla administrada adecuada, cuyos parámetros revisa según la definición de acceso público de la organización. Antes de implementarla, debe verificar el identificador exacto de la regla y las opciones de parámetros en la referencia actual de reglas de Config.

La secuencia operativa es la siguiente:

1. Defina el alcance de cuentas y regiones a partir del requisito de auditoría.
2. Confirme que AWS Config esté habilitado y registre los tipos de recursos que requiere la regla.
3. Seleccione una regla administrada o una regla personalizada probada cuya lógica coincida con la declaración del control.
4. Configure los parámetros de la regla y documente su significado.
5. Espere a que se realice la evaluación y luego inspeccione el cumplimiento por regla y recurso.
6. Investigue los recursos `NON_COMPLIANT` y resuelva por separado los hallazgos `INSUFFICIENT_DATA`.
7. Registre la hora de evaluación, la versión o los parámetros de la regla, los identificadores de los recursos afectados, el responsable y la evidencia de corrección.
8. Vuelva a evaluar después del cambio y conserve el nuevo resultado.

Un paquete de conformidad puede agrupar controles relacionados, como almacenamiento cifrado, exposición de red aprobada y registro obligatorio. La implementación debe tener control de versiones o registrarse de otro modo para que los revisores puedan relacionar un resultado con la base que lo generó. Si el paquete cambia, anote la fecha del cambio y determine si las evidencias anteriores siguen siendo comparables. Comparar solo las cantidades puede inducir a error cuando las reglas, los parámetros o el alcance cambiaron entre períodos.

| Enfoque de evaluación | Cuándo resulta útil | Pregunta sobre la evidencia |
|---|---|---|
| Regla administrada de Config | Una regla integrada expresa la propiedad requerida | ¿Coinciden sus parámetros y el alcance de recursos con el control? |
| Regla personalizada de Lambda | El control necesita una lógica que las reglas administradas no proporcionan | ¿Se ha probado el código, se mantiene y sigue el principio de privilegio mínimo? |
| Regla basada en Guard | Una expresión de estilo de política se ajusta a la configuración del recurso | ¿Se confirmaron los tipos de recursos compatibles y el modo de evaluación? |
| Paquete de conformidad | Se deben implementar varios controles de forma coherente | ¿Qué cuentas, regiones, versiones de reglas y parámetros se incluyen? |
| Revisión manual | La evidencia depende de un contexto que una regla no puede conocer | ¿Quién realizó la revisión y qué artefactos la respaldan? |

:::predict La regla de acceso público de S3 informa NON_COMPLIANT para dos buckets e INSUFFICIENT_DATA para un tercero. ¿Qué debería indicar el informe de auditoría?
Informa dos incumplimientos evaluados y una brecha de evidencia sin resolver. No cuentes el tercer bucket como conforme hasta que el registro y la evaluación generen evidencia utilizable.
:::

```oca-lab
{
  "id": "awsscs-039-config-evidence-branch",
  "type": "branch",
  "title": "Resolver la evidencia de cumplimiento",
  "start": "status",
  "nodes": {
    "status": {
      "prompt": "La regla de acceso público detecta dos buckets no conformes y uno con datos insuficientes. ¿Cómo debería clasificar los resultados el analista?",
      "choices": [
        {
          "label": "Cuenta los tres como conformes hasta que responda un responsable.",
          "verdict": "avoid",
          "outcome": "El informe oculta tanto los incumplimientos como la falta de evidencia.",
          "explain": "La falta de evaluación no permite declarar cumplimiento."
        },
        {
          "label": "Registra por separado dos incumplimientos y una brecha de evidencia.",
          "verdict": "best",
          "outcome": "El informe conserva los estados evaluados y desconocidos.",
          "explain": "Los datos insuficientes no demuestran que la configuración cumpla.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "Se corrige la configuración del grabador para el bucket desconocido. ¿Qué cierra la brecha de evidencia?",
      "choices": [
        {
          "label": "Espera a que se complete la evaluación y luego registra su estado y marca de tiempo.",
          "verdict": "best",
          "outcome": "El informe usa un resultado concreto de la evaluación.",
          "explain": "La evidencia requiere que la regla se evalúe una vez que el registro esté disponible."
        },
        {
          "label": "Reutiliza el estado de la hoja de cálculo del trimestre anterior.",
          "verdict": "avoid",
          "outcome": "El estado actual del recurso sigue sin verificarse.",
          "explain": "Una exportación desactualizada no demuestra la configuración más reciente."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar `INSUFFICIENT_DATA` como conforme.** Resuelva la falta de evidencia de registro o evaluación e informe la deficiencia hasta que haya un resultado.
- **Suponer que una regla cubre todas las cuentas y regiones.** Verifique el alcance de la implementación y del registro frente al inventario de controles.
- **Usar el nombre de una regla como prueba de su comportamiento.** Inspeccione su lógica, parámetros, tipos de recursos y activador.
- **Modificar automáticamente recursos de producción al detectarlos por primera vez.** Pruebe la acción y evalúe el impacto en la carga de trabajo antes de habilitar la corrección automática.
- **Comparar porcentajes de cumplimiento entre bases que han cambiado.** Registre el alcance y las versiones de las reglas para que los informes de tendencias usen poblaciones comparables.
:::

:::exam-lens Enfoque del examen
- Seleccione AWS Config cuando un requisito exija evaluar configuraciones de recursos registradas con respecto a reglas.
- Distinga el resultado de una regla de una evaluación general de seguridad o de una prueba del comportamiento de una aplicación.
- Reconozca el significado de los resultados conforme, no conforme, no aplicable y con datos insuficientes.
- Use paquetes de conformidad para agrupar e implementar reglas de Config relacionadas de forma coherente.
- Separe la evaluación de la corrección y tenga en cuenta el alcance, las regiones y el retraso de evidencia.
:::

## Resumen

- Las reglas de AWS Config evalúan la configuración de los recursos con respecto a requisitos definidos.
- Cada resultado corresponde a una regla, un recurso y un contexto de evaluación.
- La falta de evidencia no equivale a una aprobación; investigue los datos insuficientes y los recursos fuera del alcance.
- Los paquetes de conformidad ayudan a implementar controles relacionados de forma coherente en todos los entornos.
- La corrección es independiente de la evaluación y requiere revisar su impacto.
- Conserve el alcance, los parámetros, las marcas de tiempo, los responsables y los resultados de seguimiento como evidencia de auditoría.
