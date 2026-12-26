---
id: ghactions-l-012
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-12
lang: es
title: Informar los resultados del flujo de trabajo y proteger los entornos de implementación
summary: Publique resúmenes de trabajos y distintivos de estado útiles; después, proteja las credenciales de implementación mediante reglas de
  protección del entorno.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Adding a job summary
  - GITHUB_STEP_SUMMARY
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/add-a-status-badge
  title: Adding a workflow status badge (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A status badge shows whether a workflow is currently failing or passing
- url: https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments
  title: Managing environments for deployment (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A job that references an environment must follow any protection rules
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
El equipo de aplicaciones de un minorista implementa en producción después de que una compilación de lanzamiento finaliza correctamente. El equipo de operaciones quiere un informe de pruebas conciso visible en la página de ejecución, un distintivo del repositorio que refleje el flujo de trabajo principal y una aprobación humana obligatoria antes de que estén disponibles las credenciales de producción. Actualmente, la ejecución contiene registros extensos, el distintivo del README sigue la rama equivocada y el trabajo de implementación usa un secreto del repositorio sin una barrera de entorno.
:::

## Lo que necesita saber

### Los resúmenes de trabajos ayudan a interpretar una ejecución

Un resumen de trabajo es Markdown que un paso escribe en el archivo `GITHUB_STEP_SUMMARY` proporcionado por el ejecutor. GitHub muestra el resumen resultante en la página de ejecución del flujo de trabajo. Un flujo de trabajo puede usarlo para indicar un recuento breve de pruebas, incluir un enlace a un artefacto con un informe, señalar un destino de implementación o explicar claramente que se omitió un trabajo. Complementa los registros. Los registros contienen detalles de la ejecución; el resumen debe comunicar al lector el resultado importante y el siguiente paso sin obligarlo a buscar entre todos los comandos.

El archivo de resumen se limita al trabajo actual. Si varios pasos de ese trabajo agregan Markdown, GitHub combina las aportaciones del trabajo. Cada trabajo independiente tiene su propio resumen. No espere que un trabajo escriba directamente en el resumen de otro. Si un informe final debe combinar resultados de trabajos independientes, pase los valores pequeños necesarios mediante salidas de trabajos o transfiera archivos mediante artefactos; luego, haga que un trabajo de informes escriba su propio resumen.

Markdown facilita la creación de encabezados, tablas, enlaces y listas. Procure que el contenido generado sea confiable. Si los valores provienen de un nombre de rama, un título de incidencia u otro texto no confiable, trátelos como datos y escape o depure los caracteres especiales de Markdown. El resumen se muestra a las personas que consultan la ejecución, así que el contenido no confiable puede inducirlas a error incluso si no puede ejecutarse como un comando de shell. Evite imprimir secretos o metadatos de compilación confidenciales en un resumen visible.

### Los distintivos de estado muestran el estado del flujo de trabajo

Un distintivo de estado de flujo de trabajo es un enlace a una imagen que informa el estado de un flujo de trabajo. Suele colocarse en el README de un repositorio. De manera predeterminada, el distintivo refleja la rama predeterminada. La URL del distintivo puede incluir un parámetro `branch` para seleccionar otra rama y un parámetro `event` para filtrar por evento desencadenante. Esta distinción importa cuando un README debe comunicar el estado de la rama de producción protegida, en lugar del de una rama de características o de una ejecución del flujo de trabajo desencadenada por otro evento.

Un distintivo informa el estado del flujo de trabajo. No demuestra que se haya implementado una versión, que una persona la haya revisado ni que haya pasado una prueba específica, a menos que el propio flujo de trabajo incluya esas barreras. Un distintivo verde solo es tan significativo como los trabajos obligatorios para que el flujo de trabajo finalice correctamente. Si una condición excluye un trabajo de implementación o este no forma parte del flujo de trabajo pertinente, el distintivo puede seguir en verde aunque producción no haya cambiado.

En un repositorio privado, el distintivo no es accesible externamente. Insertarlo en un sitio público no hará público el estado del flujo de trabajo privado. Elija el archivo de flujo de trabajo y la rama correctos en la interfaz de Actions del repositorio, o construya cuidadosamente la URL documentada del distintivo. Confirme los filtros de rama y evento en lugar de confiar solo en la etiqueta visual del distintivo.

### Los entornos aplican reglas de implementación

Un entorno es un destino de implementación con nombre, como `staging` o `production`. Un trabajo lo especifica mediante la clave `environment`. Los administradores del repositorio pueden configurar reglas de protección, como revisores obligatorios o un tiempo de espera cuando sea compatible, y asociar secretos y variables específicos del entorno. Un trabajo que hace referencia a un entorno debe satisfacer sus reglas de protección antes de ejecutarse o acceder a los secretos de ese entorno.

Esta relación hace que la referencia al entorno tenga importancia operativa. El mero hecho de llamar `deploy-production` a un trabajo no hace que se apliquen las reglas de producción. El trabajo debe hacer referencia al entorno configurado. Del mismo modo, un secreto almacenado en el ámbito del repositorio no queda protegido automáticamente por la regla de revisores de un entorno de producción. Almacene las credenciales de implementación en el entorno si solo deben estar disponibles para un trabajo después de que se satisfagan las reglas de ese entorno. Otorgue únicamente los permisos que necesite la implementación.

La configuración de los entornos y la disponibilidad de funciones dependen de la visibilidad y el plan del repositorio. Consulte la documentación actual de GitHub y la configuración del repositorio al elegir los controles. Un archivo de flujo de trabajo puede declarar que un trabajo usa `production`, pero un administrador configura el entorno y sus reglas en la configuración del repositorio. Si el entorno no está configurado según lo previsto, una referencia en YAML por sí sola no crea identidades de revisores ni una política de aprobación.

### Incorpore informes y barreras al diseño del flujo de trabajo

Un flujo de trabajo de lanzamiento útil separa la validación de la implementación. Los trabajos de pruebas generan resultados. Un paso de informes los resume. El trabajo de implementación en producción depende de que la validación sea satisfactoria y hace referencia al entorno protegido. A continuación, el revisor obligatorio actúa sobre una implementación pendiente antes de que el trabajo continúe y acceda a los secretos del entorno. Así, el equipo puede distinguir las evidencias automatizadas de la autorización para implementar.

| Necesidad | Función de GitHub Actions | Qué comunica o controla |
|---|---|---|
| Leer resultados sin buscar en los registros sin procesar | Resumen de trabajo | Vista general en Markdown de un trabajo en la página de ejecución |
| Mostrar si un flujo de trabajo se completa correctamente | Distintivo de estado | Estado del flujo de trabajo, con filtros opcionales por rama o evento |
| Exigir comprobaciones para la implementación | Reglas de protección del entorno | Si un trabajo puede continuar y acceder a los secretos del entorno |
| Reutilizar un archivo de lanzamiento de un trabajo de compilación | Artefacto | El archivo en sí, independiente del texto del resumen o de la aprobación |

## Cómo funciona en la práctica

El trabajo de pruebas puede agregar un breve informe en Markdown. Luego, un trabajo de implementación se dirige a un entorno del repositorio. Un administrador configura los revisores obligatorios del entorno en la configuración. Este fragmento ilustra el lado del flujo de trabajo de esa relación:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - name: Run tests
        run: ./scripts/test.sh
      - name: Summarize test result
        if: always()
        run: |
          {
            echo "## Validation"
            echo "Tests completed. Review the test step for detailed output."
          } >> "$GITHUB_STEP_SUMMARY"

  deploy:
    needs: test
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Deploy approved release
        run: ./scripts/deploy.sh
```

El paso del resumen usa `if: always()` para poder escribir un resumen incluso si falla el comando de pruebas. El texto del resumen no debe afirmar que todo se completó correctamente de forma incondicional; en un flujo de trabajo real, inspeccione el estado del trabajo o capture un informe de pruebas antes de elegir el mensaje. El trabajo de implementación depende del trabajo de pruebas y especifica el entorno. Las reglas de protección configuradas para el entorno controlan cuándo puede continuar la implementación. La referencia en el flujo de trabajo no define por sí sola quiénes son los revisores.

Un distintivo del README puede apuntar al archivo del flujo de trabajo y especificar la rama cuyo estado importa:

```markdown
![Production workflow](https://github.com/OWNER/REPOSITORY/actions/workflows/release.yml/badge.svg?branch=main)
```

Reemplace el propietario, el repositorio y el nombre de archivo del flujo de trabajo por los valores reales del repositorio. Añada un filtro de evento solo si el README debe informar de ejecuciones de un evento concreto. Pruebe la URL final del distintivo con la sesión cerrada si el público previsto es general. Si el repositorio es privado, los lectores externos no pueden obtener la imagen del distintivo.

Cuando un resumen necesite resultados de varios trabajos, haga que esos trabajos expongan salidas concisas o carguen informes legibles por máquina. Un trabajo final de informes puede depender de ellos, descargar los informes, calcular los totales y agregar una tabla consolidada en Markdown. Defina claramente el significado del estado del trabajo de informes: debe fallar si faltan informes obligatorios, en lugar de publicar un resumen aparentemente completo a partir de datos parciales.


### Diseñe una página de ejecución útil

Un informe debe responder rápidamente algunas preguntas operativas: qué revisión se comprobó, qué comprobaciones se ejecutaron, si se superó cada comprobación obligatoria y dónde puede consultar los detalles un operador. El resumen no debe duplicar cada línea del registro. Incluya enlaces estables a artefactos o informes de pruebas cuando los lectores puedan necesitar las evidencias sin procesar. Una tabla funciona bien cuando los trabajos tienen resultados con nombre, pero no debe dar a entender que se superó un trabajo omitido. Distinga las comprobaciones omitidas, fallidas y satisfactorias en el texto.

La condición `always()` es útil para tareas de limpieza e informes porque permite ejecutar esos pasos después de que falle un paso anterior. No significa que el comando del propio paso de informes no pueda fallar. Mantenga sencillo el comando de informes y evite ocultar el resultado de las pruebas con `continue-on-error`, a menos que el flujo de trabajo registre y aplique el resultado por separado. Si falla el paso de pruebas, normalmente el trabajo sigue marcado como fallido aunque se complete correctamente el paso que escribe el resumen. Ese suele ser el comportamiento deseado: el resumen legible está disponible y, al mismo tiempo, la ejecución sigue bloqueando los trabajos de implementación dependientes.

Para agregar datos, defina una interfaz entre los trabajos. Cada trabajo de pruebas puede emitir una pequeña salida de estado y cargar su informe detallado. Un trabajo final puede requerir todos los trabajos pertinentes mediante `needs`, descargar sus artefactos y crear una sola tabla. Sea explícito con respecto a los trabajos condicionales: un trabajo omitido por una condición puede no significar lo mismo que uno que se ejecutó y se completó correctamente. Configure la lógica de agregación para gestionar los casos de omisión previstos y fallar cuando falten evidencias necesarias para un lanzamiento. Esto es especialmente importante cuando las matrices generan varios informes con nombres de archivo similares.

Un distintivo de estado también debe tener un público y una interpretación definidos. Es posible que un responsable de mantenimiento quiera ver el estado de la ejecución más reciente del flujo de trabajo en la rama predeterminada. Un colaborador quizá quiera ver el estado de una rama de lanzamiento específica. El parámetro de consulta `branch` hace visible esta selección en la URL. El parámetro `event` permite distinguir las ejecuciones por envío de cambios de las ejecuciones programadas o manuales. Cuando sea posible, use la interfaz de Actions para generar la URL del distintivo y luego revise sus parámetros como parte de la revisión del README. Si cambia el nombre del archivo del flujo de trabajo, actualice la URL porque la ruta identifica el flujo de trabajo.

### Revise la configuración del entorno como una combinación de configuración y ajustes

La protección del entorno se divide entre la configuración del flujo de trabajo y los ajustes del repositorio. El flujo de trabajo indica a qué entorno se dirige el trabajo. Los administradores del repositorio definen el entorno, los revisores, las reglas de rama para las implementaciones, los tiempos de espera y los secretos cuando esas funciones están disponibles. Revise ambos aspectos durante una comprobación de preparación para el lanzamiento. Una línea correcta `environment: production` no compensa la falta de ajustes o una configuración demasiado amplia.

El límite de aprobación solo es útil si el trabajo protegido es el que realiza la operación confidencial. Un trabajo anterior no debe recibir credenciales de producción y realizar la implementación antes de que un trabajo posterior espere la aprobación. Mantenga el comando de implementación y las referencias a los secretos de entorno dentro del trabajo que se dirige a ese entorno. Evite copiar un secreto de producción en una salida o un artefacto, porque eso lo saca del límite de acceso previsto. Para aplicar el principio de privilegios mínimos, otorgue al trabajo únicamente los permisos del token y los secretos del entorno que necesite esa implementación.

Una vez satisfecha una regla del entorno, el trabajo puede continuar y acceder a los secretos de ese entorno. Esto permite que un revisor inspeccione la ejecución propuesta antes de la acción confidencial. No sustituye la revisión de código, las comprobaciones de estado obligatorias ni la correcta limitación del alcance de las credenciales. Esos controles corresponden a decisiones distintas: si el código fuente es aceptable, si la validación automatizada se completó correctamente y si una persona autorizada permite la implementación en el destino.

:::predict Evidencia: un job del workflow incluye un environment llamado `production`, el resumen de ejecución muestra que espera aprobación y una insignia informa del estado del workflow. ¿Qué evidencia establece que interviene el gate de aprobación y qué establece por sí sola la insignia?
Respuesta: la configuración del job y su estado de ejecución establecen que interviene el gate de aprobación del environment. La insignia informa del estado del workflow, pero no explica por sí misma la política de aprobación ni demuestra que el despliegue haya terminado.
:::

:::warning Errores comunes
- **Escribir en un archivo normal en vez de en la ruta del resumen.** Un archivo Markdown en el espacio de trabajo no se muestra automáticamente en la página de ejecución. Agregue contenido a `GITHUB_STEP_SUMMARY`.
- **Tratar los resúmenes como almacenamiento compartido para todo el flujo de trabajo.** Cada trabajo tiene su propio resumen. Cuando se necesite una vista unificada, consolide los datos mediante un trabajo de informes.
- **Suponer que un distintivo verde demuestra que hubo una implementación.** El distintivo refleja el estado del flujo de trabajo seleccionado. Compruebe qué trabajos y qué rama representa.
- **Dejar el distintivo en la rama predeterminada sin querer.** El README podría mostrar el estado de la rama equivocada. Establezca y verifique el filtro de rama.
- **Confiar en el nombre de un trabajo para exigir una aprobación.** La protección se aplica cuando el trabajo hace referencia a un entorno configurado con reglas.
- **Almacenar credenciales de producción en el ámbito del repositorio.** Los secretos específicos del entorno están sujetos a la protección del entorno antes de que el trabajo que hace referencia a este pueda acceder a ellos.
:::

:::exam-lens Temas del examen
- Identifique el archivo del ejecutor que se usa para agregar un resumen de trabajo y distíngalo de los registros y los artefactos.
- Explique qué rama y qué evento representa un distintivo de estado.
- Reconozca que las reglas de protección del entorno controlan el acceso de un trabajo que hace referencia a ese entorno.
- Coloque los secretos de implementación en producción y las aprobaciones en el límite del entorno correspondiente.
:::

## Resumen

- `GITHUB_STEP_SUMMARY` permite que los pasos agreguen Markdown al resumen de ejecución del trabajo actual.
- Un distintivo de estado informa del estado del flujo de trabajo seleccionado y, de forma predeterminada, utiliza la rama predeterminada, salvo que se aplique un filtro.
- Un distintivo aporta evidencias sobre el estado del flujo de trabajo, pero no demuestra que haya habido un lanzamiento o una aprobación.
- Un trabajo de implementación debe hacer referencia a un entorno configurado para aplicar sus reglas de protección y usar sus secretos.
- Combine las evidencias de las pruebas, un resumen conciso, dependencias explícitas y un entorno de implementación protegido.
