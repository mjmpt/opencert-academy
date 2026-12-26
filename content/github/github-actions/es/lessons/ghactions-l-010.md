---
id: ghactions-l-010
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-10
lang: es
title: Elegir cachés y artefactos para los datos del flujo de trabajo
summary: Elija el almacenamiento en caché para las entradas reutilizables, los artefactos para las salidas y la configuración de retención para
  el historial de ejecuciones.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching
  expect:
  - Artifacts versus dependency caching
  - files you frequently use
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts
  expect:
  - persist data after a job has completed
  - workflow artifacts
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/remove-workflow-artifacts
  title: Removing workflow artifacts
  expect:
  - custom retention period
  - By default, GitHub stores build logs and artifacts for 90 days
  checked: '2026-12-13'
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
Un equipo de plataforma de datos dedica varios minutos a descargar las mismas dependencias de paquetes en cada solicitud de incorporación de cambios. La compilación también debe pasar un paquete de pruebas compilado de un trabajo a otro trabajo de integración, y los auditores necesitan que el paquete final esté disponible después de la ejecución. La persona responsable del flujo de trabajo debe elegir qué archivos incluir en una caché y cuáles conservar como artefactos, y luego establecer un período de retención que se ajuste a la política de registros.
:::

## Lo que necesita saber

### Almacene en caché entradas reutilizables que puedan volver a generarse

Una caché de dependencias agiliza las ejecuciones posteriores del flujo de trabajo al conservar archivos que son costosos de descargar o volver a compilar y que no cambian con frecuencia. Las descargas del administrador de paquetes son una opción habitual. El flujo de trabajo debe seguir ejecutándose correctamente si la caché no está disponible: el trabajo debe poder descargar o regenerar los archivos. Un acierto de caché es una optimización, no una entrada obligatoria para la compilación.

Una clave de caché identifica el contenido y el contexto que espera un flujo de trabajo. Incluya los datos del archivo de bloqueo de dependencias para que un conjunto de dependencias modificado use una clave diferente. Una clave de restauración puede permitir usar una caché relacionada cuando la clave exacta no está disponible, pero la compilación debe validar o actualizar el contenido restaurado. No almacene en caché credenciales, tokens, claves privadas ni otros valores confidenciales. Trate el contenido restaurado de la caché como una entrada que puede estar desactualizada o no ser confiable, especialmente cuando los flujos de trabajo aceptan contribuciones externas a la rama de confianza.

### Conserve las salidas mediante artefactos

Un artefacto es una salida generada por una ejecución del flujo de trabajo. Los artefactos pueden permanecer disponibles una vez finalizado el trabajo que los produjo y pueden compartirse con otro trabajo. Entre sus usos habituales se incluyen binarios compilados, informes de pruebas, capturas de pantalla, registros y resultados de cobertura. Use un artefacto cuando un trabajo posterior necesite exactamente la salida producida antes, o cuando una persona necesite descargar un resultado después de que finalice el flujo de trabajo.

Los artefactos tienen un ciclo de vida. La configuración del repositorio, la organización o la empresa controla los límites de retención, y una carga individual puede solicitar un período de retención más corto cuando la acción lo admita. El período efectivo no puede superar los límites establecidos. Una vez que un artefacto vence o se elimina, no se convierte en una alternativa de caché. Si un requisito legal o de auditoría exige almacenamiento duradero, disponga un destino de archivo aprobado en lugar de depender de un artefacto temporal del flujo de trabajo.

### Compare según el propósito y el ciclo de vida

| Necesidad | Caché | Artefacto |
|---|---|---|
| Reutilizar descargas de paquetes en ejecuciones posteriores | Adecuado | No es el propósito previsto |
| Transferir una salida de compilación entre trabajos | No es fiable como contrato de transferencia | Adecuado |
| Descargar un informe después de la ejecución | No está previsto para salidas de la ejecución | Adecuado |
| Recuperarse cuando el almacenamiento está vacío | Volver a generarlo desde el código fuente o mediante el administrador de paquetes | Producirlo de nuevo al volver a ejecutar el flujo de trabajo |
| Establecer un período de retención por salida | La política de caché rige el ciclo de vida de la caché | La acción de carga puede establecer la retención del artefacto |

Tanto las cachés como los artefactos almacenan archivos, pero tienen semánticas distintas. La caché es una aceleración prescindible. El artefacto es un resultado identificado de una ejecución. Un flujo de trabajo que necesita un resultado de compilación debe cargar y descargar un artefacto en lugar de confiar en que un trabajo posterior encuentre una entrada de caché con la clave correcta.

### La retención es una decisión de política

La retención de artefactos y registros se puede configurar en los niveles de repositorio, organización y empresa. GitHub documenta un período de retención predeterminado y límites configurables que varían según la visibilidad del repositorio y la política aplicable. Un flujo de trabajo puede solicitar una retención específica para un artefacto, pero sigue sujeto al máximo del repositorio o de la organización. Seleccione un período lo bastante largo para el proceso de revisión o publicación y que no exceda lo permitido por la política de gestión de datos.

La retención de caché es independiente de la retención de artefactos. Las cachés se administran como entradas reutilizables y pueden desalojarse si hay presión sobre el almacenamiento. No prometa que una caché seguirá disponible durante un período concreto de investigación. Si una persona operadora necesita conservar evidencia, almacénela como artefacto del flujo de trabajo con una configuración de retención deliberada o transfiérala a un sistema de registros aprobado.

Elija una clave de caché según las entradas que determinan el material almacenado en caché. Una caché de dependencias suele incluir el sistema operativo y un hash del archivo de bloqueo, para que un conjunto de dependencias modificado no reutilice silenciosamente un directorio incompatible. Añada una clave de restauración solo cuando una caché cercana sea segura como punto de partida y el administrador de paquetes pueda conciliarla. Un fallo de caché debe seguir siendo una ruta normal: el trabajo debe instalar o compilar lo que necesita y completarse correctamente. Los artefactos tienen un ciclo de vida distinto. Asígneles nombres que permitan a quien revisa relacionar el archivo cargado con el trabajo y la ejecución que lo produjeron, y establezca la retención según las necesidades de auditoría o transferencia. Evite usar un artefacto como sustituto del almacenamiento en caché de dependencias entre ejecuciones no relacionadas, o usar una caché como única copia de una salida de publicación. En una canalización con varios trabajos, documente qué trabajo produce un artefacto y qué trabajo posterior lo descarga. Esto facilita localizar los fallos y justificar las decisiones de limpieza.

## Cómo funciona en la práctica

El equipo almacena en caché el directorio del administrador de paquetes y usa el sistema operativo y el hash del archivo de bloqueo en la clave. Luego carga el paquete de pruebas compilado como artefacto, lo descarga en el trabajo de integración y carga un informe de pruebas para su revisión. Los archivos de dependencias pueden volver a generarse; el paquete es una salida específica de la ejecución que debe corresponder a la revisión del código fuente sometida a pruebas.

```yaml
- name: Cache npm downloads
  uses: actions/cache@v4
  with:
    path: ~/.npm
    key: npm-${{ runner.os }}-${{ hashFiles('package-lock.json') }}
    restore-keys: |
      npm-${{ runner.os }}-

- name: Upload compiled bundle
  uses: actions/upload-artifact@v4
  with:
    name: tested-bundle
    path: dist/
    retention-days: 14
```

En el trabajo posterior, `actions/download-artifact` recupera el artefacto identificado de la ejecución del flujo de trabajo. El paso de integración usa ese directorio y registra la salida de sus pruebas como un artefacto independiente. La persona responsable de la publicación confirma que el máximo configurado para el repositorio permite el período solicitado de catorce días. Si se necesita el artefacto de la ejecución durante más tiempo, el equipo lo transfiere al sistema designado para publicaciones o registros.

La clave de caché incluye el hash del archivo de bloqueo porque una actualización de dependencias cambia lo que se debe reutilizar. La clave alternativa solo es útil si el administrador de paquetes puede conciliar de forma segura una caché de descargas anterior. Un fallo de caché es normal y no debe bloquear la compilación. Nunca haga que la corrección del despliegue dependa de una entrada que podría haberse desalojado.

En una solicitud de incorporación de cambios que ejecuta modificaciones no confiables, revise qué restaura y escribe el trabajo. Un flujo de trabajo con bajo nivel de confianza no debe guardar contenido de caché controlado por un atacante que luego vaya a considerar confiable un trabajo de publicación con mayores privilegios. Mantenga las salidas confidenciales fuera de las cachés, evite compartir cachés como medio para transportar secretos y use artefactos para transferencias explícitas entre ejecuciones. Asigne nombres claros a los artefactos para que quien los consuma pueda asociarlos con el trabajo que los produjo y el contenido previsto.

:::predict Evidencia: la clave de dependency cache incluye el sistema operativo y el hash del lockfile, mientras que el bundle probado `dist/` se carga con `retention-days: 14`. Un job de integración posterior necesita exactamente ese bundle probado. ¿Qué elemento almacenado sirve de transferencia y qué limita su disponibilidad?
Respuesta: el artifact `dist/` sirve de transferencia porque es una salida específica de la ejecución. Su retención solicitada de catorce días está sujeta a los límites del repository o de la organización; la dependency cache solo acelera y permite reutilizar datos.
:::

:::warning Errores habituales
- **Usar una caché para pasar un binario obligatorio.** Cargue y descargue un artefacto para que la transferencia quede vinculada a la ejecución.
- **Suponer que siempre existe una caché.** Mantenga una ruta normal para descargar dependencias cuando no haya una entrada de caché.
- **Almacenar secretos o credenciales en caché.** Guarde los secretos en las funciones de gestión de secretos de GitHub, nunca en rutas de caché.
- **Establecer la retención sin comprobar los límites de la política.** Confirme primero los límites del repositorio y de la organización.
- **Usar artefactos como archivo a largo plazo.** Traslade los registros duraderos al archivo aprobado antes de que venzan.
- **Confiar en contenido restaurado desde un flujo de trabajo no confiable.** Limite las escrituras en caché y examine los límites de confianza.
:::

:::exam-lens Enfoque del examen
- Elija una caché para las dependencias reutilizables y un artefacto para las salidas de los trabajos o los resultados descargables.
- Explique por qué un flujo de trabajo correcto debe gestionar los fallos de caché.
- Identifique cómo una carga puede solicitar la retención de un artefacto y cómo la política del repositorio la limita.
- Mantenga la información confidencial fuera de las cachés y elija los mecanismos de transferencia según su ciclo de vida.
:::

## Resumen

- Las cachés aceleran el trabajo repetido y pueden regenerarse cuando no están disponibles.
- Los artefactos conservan las salidas de una ejecución y pueden transferir datos entre trabajos.
- El ciclo de vida de las cachés y la retención de artefactos son controles independientes.
- Las solicitudes de retención siguen sujetas a la política del repositorio y de la organización.
- Use un archivo aprobado cuando los registros deban conservarse más allá del período de retención de los artefactos del flujo de trabajo.
