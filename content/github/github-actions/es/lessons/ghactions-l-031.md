---
id: ghactions-l-031
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-6
lang: es
title: Coloque la configuración en el ámbito útil más específico
summary: Elija el ámbito de organización, repositorio o entorno para los secretos cifrados y las variables no confidenciales; luego revise quién
  puede utilizarlos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions
  checked: '2026-12-13'
  expect:
  - create secrets at the repository, environment, and organization levels
  - secrets are not passed to the runner when a workflow is triggered from a fork
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/variables
  title: Variables
  checked: '2026-12-13'
  expect:
  - non-sensitive configuration information
  - organization, repository, or environment level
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
Una empresa de software ejecuta flujos de trabajo en 24 repositorios. Todas las compilaciones necesitan la misma URL del registro de paquetes, pero solo dos repositorios de implementación deben recibir la credencial de producción. Las etapas de pruebas y producción también usan distintos puntos de conexión. El equipo de la plataforma necesita un diseño de ámbitos que reduzca la duplicación sin conceder a todos los repositorios acceso a las credenciales de implementación.
:::

## Lo que necesita saber

### Los secretos y las variables contienen distintos tipos de datos

Los secretos de GitHub Actions se destinan a valores confidenciales, como las credenciales. GitHub los almacena para que los flujos de trabajo puedan hacer referencia a ellos sin incluir el valor en el código fuente del flujo de trabajo. Un secreto no es un almacén de archivos cifrados de propósito general. Los flujos de trabajo deben pasarlo solo al paso que lo necesita y evitar imprimirlo. El enmascaramiento ayuda a prevenir que se muestre accidentalmente, pero no hace que un flujo de trabajo inseguro sea seguro. Un paso que puede leer una credencial puede enviarla a otro lugar, por lo que los permisos y el código de confianza siguen siendo importantes.

Las variables de configuración están pensadas para valores no confidenciales, como un punto de conexión de paquetes, una región de implementación o un ajuste de función. GitHub expone las variables de configuración personalizadas mediante el contexto `vars`. Las variables se pueden definir en el ámbito de organización, repositorio o entorno. De forma predeterminada, se muestran sin enmascarar en la salida de compilación. Si copiar un valor en un registro público pudiera causar daños, guárdelo como secreto.

Los dos sistemas pueden tener nombres similares, pero su propósito es distinto. Una variable comunica configuración. Un secreto protege una credencial u otro valor confidencial. Ninguno debe usarse como sustituto de los permisos del flujo de trabajo. Un token de implementación debe tener solo los permisos necesarios y estar disponible únicamente para el trabajo o paso pertinente.

### El ámbito controla la reutilización y la exposición

Un valor a nivel de organización resulta útil cuando varios repositorios necesitan el mismo ajuste. Los secretos de organización se pueden poner a disposición de todos los repositorios, de los repositorios privados o de repositorios seleccionados, según la política de la organización y los permisos de quien los invoque. Las variables de organización también pueden usar una política de acceso a repositorios. Un ajuste amplio reduce la administración repetida, pero aumenta la cantidad de repositorios que podrían usar el valor.

Un valor a nivel de repositorio pertenece a un repositorio y está disponible para los flujos de trabajo de ese repositorio. Úselo para una credencial o configuración específica del repositorio que no se deba compartir. El ámbito del repositorio limita el uso compartido accidental en toda la organización, aunque el valor sigue estando disponible para los flujos de trabajo de ese repositorio, según las reglas de GitHub.

Un valor a nivel de entorno pertenece a un entorno de implementación con nombre, como `staging` o `production`. El trabajo del flujo de trabajo debe declarar ese entorno para usar sus secretos y variables. Esto permite que un equipo asocie la configuración exclusiva de producción con un trabajo de implementación y use protecciones del entorno, como revisores obligatorios o restricciones de ramas de implementación. El valor no sustituye los ajustes de protección. Configure tanto el ámbito como los controles del entorno.

### Resuelva las superposiciones de forma deliberada

Si existe el mismo nombre de variable de configuración en varios niveles, prevalece el nivel más específico. El ámbito del repositorio prevalece sobre el de organización. El ámbito del entorno prevalece sobre ambos cuando el trabajo se ejecuta en ese entorno. Esto permite usar un valor predeterminado compartido con sustituciones específicas, pero también puede ocultar un valor obsoleto. Quien revise debe inspeccionar el contexto efectivo del trabajo de destino en vez de suponer que se usa el valor predeterminado de la organización.

La selección de secretos no es una estrategia de reserva. Seleccione el nivel que corresponda al límite de acceso previsto. La política de la organización determina qué repositorios pueden acceder a un secreto de organización. Los secretos de repositorio están vinculados al repositorio. Los secretos de entorno están vinculados a un entorno declarado y sujetos a su disponibilidad y protecciones. Mantenga nombres claros y elimine los valores antiguos cuando cambie la credencial o el modelo de implementación.

| Ámbito | Uso adecuado | Pregunta de revisión |
|---|---|---|
| Organización | Valores predeterminados no confidenciales compartidos o una credencial que varios repositorios comparten de forma deliberada | ¿La visibilidad del repositorio está limitada al conjunto necesario? |
| Repositorio | Un valor que usan los flujos de trabajo de un repositorio | ¿Puede algún flujo de trabajo de este repositorio acceder a él? |
| Entorno | Valores específicos de implementación para pruebas o producción | ¿El trabajo declara el entorno protegido previsto? |

Seleccione el ámbito identificando el grupo más pequeño de flujos de trabajo que necesita el valor. Un secreto de organización puede respaldar la automatización compartida, pero su amplia disponibilidad aumenta la cantidad de repositorios y mantenedores que deben incluirse en la revisión de confianza. Un secreto de repositorio es adecuado cuando un repositorio es responsable de la integración. Un secreto de entorno pertenece a un límite de implementación y puede retenerse hasta que se cumplan las reglas de protección de ese entorno. Las variables contienen configuración no confidencial, como un punto de conexión de servicio o una región de implementación; no deben usarse para ocultar credenciales. Cuando existen valores con el mismo nombre en varios ámbitos, haga visible la precedencia prevista en el flujo de trabajo y evite las sustituciones accidentales. Use nombres descriptivos y elimine las entradas que ya no tengan consumidores activos. Para una auditoría, registre el responsable, el propósito, el ámbito y el proceso de rotación o revisión. Así será posible reducir el acceso cuando cambien un repositorio, un equipo o las responsabilidades de implementación.

## Cómo funciona en la práctica

Para la URL del paquete, el equipo de la plataforma define una variable de organización llamada `PACKAGE_REGISTRY_URL` y la limita a los repositorios que compilan paquetes. Cada repositorio puede heredar el valor común. Si un repositorio usa un punto de conexión de migración, su variable de repositorio con el mismo nombre sustituye el valor compartido para ese repositorio.

La credencial de producción es distinta. El equipo crea un entorno `production` en cada repositorio de implementación, configura sus reglas de protección y añade un secreto de entorno `PROD_PUBLISH_TOKEN`. El trabajo de implementación especifica el entorno. El trabajo de compilación no lo hace. Así, la credencial no está disponible para pasos de compilación que no estén relacionados y la implementación de producción tiene su propio límite de aprobación.

```yaml
name: Publish
on:
  workflow_dispatch:

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - run: echo "Building package for ${{ vars.PACKAGE_REGISTRY_URL }}"

  publish:
    needs: build
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Publish approved package
        env:
          REGISTRY_URL: ${{ vars.PACKAGE_REGISTRY_URL }}
          PUBLISH_TOKEN: ${{ secrets.PROD_PUBLISH_TOKEN }}
        run: ./scripts/publish.sh
```

El ejemplo pasa los valores mediante variables de entorno de paso en lugar de incluirlos en una cadena de comandos. El código fuente del flujo de trabajo muestra qué paso recibe el token. Aun así, el script de publicación debe evitar registrar el token, y el repositorio debe restringir quién puede cambiar ese script o flujo de trabajo. Una solicitud de incorporación de cambios pública no debe poder alterar la ruta de implementación de confianza y obtener un secreto de producción.

Antes del despliegue, inventaríe cada repositorio y entorno que consume cada nombre. Confirme que la visibilidad de la organización esté seleccionada de forma adecuada, que las sustituciones de repositorio sean intencionales y que el trabajo de producción declare `environment: production`. Ejecute una implementación de pruebas e inspeccione el registro del flujo de trabajo para detectar credenciales que se hayan mostrado accidentalmente. Rote cualquier credencial que ya haya aparecido en registros o en el historial del código fuente.

:::predict Evidencia: `PACKAGE_REGISTRY_URL` es una variable de organización limitada a repositorios de paquetes, pero un repository de migración tiene un valor de nivel repository con el mismo nombre; el log de su job muestra el endpoint de migración. ¿Qué valor debe esperar el operador y qué debe documentarse?
Respuesta: en ese repository prevalece el valor de nivel repository. Documenta la sustitución prevista, su responsable y ámbito, y comprueba el context efectivo antes de cambiar el valor predeterminado de la organización.
:::

:::warning Errores comunes
- **Colocar una credencial en una variable.** Las variables normalmente son visibles en la salida. Guarde los valores confidenciales como secretos y restrinja los pasos que los reciben.
- **Compartir un secreto de organización con todos los repositorios de forma predeterminada.** Elija el acceso a repositorios seleccionados cuando solo un subconjunto necesite la credencial.
- **Suponer que un secreto de entorno está disponible para todos los trabajos.** El trabajo debe tener como destino el entorno, y sus reglas de protección pueden controlar el acceso.
- **Crear la misma variable en varios ámbitos sin documentar la precedencia.** El valor del ámbito más específico puede sustituir el valor predeterminado compartido. Elimine las sustituciones no deseadas.
- **Tratar un secreto enmascarado como si fuera inocuo exponerlo.** El enmascaramiento no impide que un flujo de trabajo transmita un valor o lo codifique en otro formato.
- **Usar un secreto para resolver un problema de autorización.** Un secreto proporciona un valor. Los permisos del flujo de trabajo y del token siguen definiendo qué acciones están autorizadas.
:::

:::exam-lens Enfoque del examen
- Elija el ámbito de organización para la reutilización controlada entre repositorios.
- Distinga las variables de configuración no confidenciales de los secretos confidenciales.
- Seleccione el ámbito de repositorio cuando un valor pertenezca a un repositorio.
- Seleccione el ámbito de entorno para valores específicos de implementación y vincule el trabajo al entorno.
- Evalúe las políticas de acceso a repositorios de la organización y la precedencia de las variables.
:::

## Resumen

- Use secretos para valores confidenciales y variables para configuración no confidencial.
- El ámbito de organización puede centralizar valores, pero requiere una política deliberada de acceso a repositorios.
- El ámbito de repositorio limita un valor a un repositorio.
- El ámbito de entorno vincula los valores de implementación a un entorno con nombre y a sus protecciones.
- Una variable de configuración de un ámbito más específico sustituye un valor con el mismo nombre en un ámbito más amplio.
- Limite los trabajos que reciben credenciales y revise el código que puede usarlas.
