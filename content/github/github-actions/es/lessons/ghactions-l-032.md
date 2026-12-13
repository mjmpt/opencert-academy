---
exam: github-actions
lang: es
id: ghactions-l-032
title: Consuma y administre la configuración del flujo de trabajo de forma segura
summary: Haga referencia a secretos y variables en los contextos del flujo de trabajo, limite su uso y adminístrelos con puntos
  de conexión REST API autenticados.
---

## Escenario

Un flujo de trabajo de lanzamiento implementa un paquete firmado en un entorno del repositorio. El equipo migró de un token del repositorio a un secreto del entorno de producción y ahora quiere automatizar el inventario de secretos en toda una organización. Un cambio reciente en el flujo de trabajo también imprimió un token sin establecer como una cadena vacía, por lo que los responsables del mantenimiento necesitan comprender el acceso al contexto, la disponibilidad y las limitaciones de la API antes de cambiar la canalización.

## Lo que necesita saber

### Haga referencia a los valores en el contexto correcto

Los flujos de trabajo hacen referencia a secretos con el contexto `secrets` y a variables de configuración con el contexto `vars`. El valor se puede asignar a una entrada de acción o a una variable de entorno. Pasar un valor mediante una variable de entorno mantiene la expresión separada del texto del comando de shell y facilita identificar el paso receptor durante la revisión. Esto no sanea un script inseguro ni elimina la capacidad del proceso receptor para divulgar el valor.

Use el alcance práctico más reducido. Un token que solo necesita el comando de publicación no debe colocarse en el ámbito del flujo de trabajo o del trabajo si los pasos no relacionados no lo necesitan. Mantenga el valor fuera de los argumentos de línea de comandos, donde los listados de procesos o los registros podrían exponerlo. No lo escriba en un artefacto generado, una caché, un resumen del trabajo ni una salida de depuración. Un secreto es una credencial, no una configuración ordinaria.

GitHub no proporciona secretos a los flujos de trabajo activados desde repositorios bifurcados de la misma manera que a los flujos de trabajo de repositorios de confianza. Un flujo de trabajo no debe dar por sentado que un secreto existe solo porque la expresión sea sintácticamente válida. Cuando un secreto no está establecido o no está disponible, su expresión se evalúa como una cadena vacía. Valide la configuración requerida sin imprimirla y detenga el proceso antes de que un comando de implementación pueda continuar con una credencial vacía.

### Comprenda el momento de evaluación de los contextos y las condiciones

GitHub evalúa expresiones en los campos del flujo de trabajo y expone valores a los pasos del ejecutor según las reglas de contexto de cada campo. Un valor usado en un paso `run` se puede asignar mediante `env` y luego consumirse como una variable de shell. Evite colocar texto no confiable del evento directamente en el código fuente del shell. Los secretos no deben usarse para almacenar entradas de usuario, y los valores de entrada deben validarse por separado.

Las variables admiten valores no confidenciales y se puede acceder a ellas con `vars.NAME`. La precedencia de las variables de configuración depende del ámbito. Las variables del nivel del entorno están disponibles para el ejecutor después de que el trabajo comienza a ejecutarse, por lo que no reemplazan valores de campos del flujo de trabajo que se evalúan antes. En el caso de flujos de trabajo reutilizables, se usan las variables del repositorio del invocador; las variables definidas solo en el repositorio del flujo de trabajo llamado no quedan disponibles automáticamente para el invocador. Compruebe dónde se ejecuta el flujo de trabajo y qué contexto proporciona el valor.

### Administre el inventario mediante REST

La Actions REST API de GitHub admite enumerar, crear, actualizar y eliminar secretos en los ámbitos de organización, repositorio y entorno. Las respuestas de enumeración proporcionan metadatos, como nombres y marcas de tiempo, no el secreto original en texto sin cifrar. Para actualizar un secreto de organización se requiere un valor cifrado y un identificador de clave, además de una opción de visibilidad. La API utiliza el cifrado de clave pública LibSodium para los valores secretos. Los puntos de conexión de secretos de entorno y de repositorio también requieren datos de cifrado.

Estas API administran la configuración; no revelan un secreto almacenado para realizar copias de seguridad. Si un sistema de automatización necesita rotar una credencial, debe obtener la nueva credencial de su fuente aprobada, cifrarla con la clave pública de GitHub y enviar una actualización. Una respuesta correcta no demuestra que el flujo de trabajo previsto pueda usar el valor. Valide el acceso mediante un flujo de trabajo controlado que compruebe su presencia sin imprimir el secreto.

Para los secretos de organización, la visibilidad puede ser `all`, `private` o `selected`. Con `selected`, proporcione los identificadores de los repositorios autorizados a acceder al secreto. Un proceso de inventario también debe revisar la lista de repositorios seleccionada, porque enumerar solo los nombres de los secretos no establece los límites de exposición. Las llamadas a la API requieren un token con la autorización adecuada. Otorgue únicamente los permisos de API necesarios para el ámbito y la operación específicos.

| Operación | Qué puede establecer la API | Qué no puede establecer por sí sola |
|---|---|---|
| Enumerar secretos | Nombres y metadatos de los secretos accesibles | El valor almacenado en texto sin cifrar |
| Actualizar un secreto | Que se aceptó un nuevo valor cifrado para un ámbito | Que un flujo de trabajo sea seguro para recibirlo |
| Establecer la visibilidad de la organización | Qué modo de acceso a repositorios se solicitó | Que el código del flujo de trabajo de cada repositorio autorizado sea confiable |
| Enumerar variables | Nombres y valores de configuración disponibles para el invocador | Si es seguro publicar un valor en los registros |

## Cómo funciona en la práctica

El flujo de trabajo de lanzamiento apunta a un entorno protegido y pasa su token solo al paso de publicación. Comprueba si falta el token sin incluir el valor en la salida. El comando de implementación recibe el token en el entorno de su proceso. Antes de habilitar el flujo de trabajo de lanzamiento, el equipo revisa el script, los permisos del trabajo y las reglas del entorno.

```yaml
jobs:
  release:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Publish signed package
        env:
          RELEASE_TOKEN: ${{ secrets.RELEASE_TOKEN }}
          PACKAGE_NAME: ${{ vars.PACKAGE_NAME }}
        shell: bash
        run: |
          if [[ -z "$RELEASE_TOKEN" ]]; then
            echo "Required release credential is unavailable" >&2
            exit 1
          fi
          ./scripts/publish "$PACKAGE_NAME"
```

El script debe leer la credencial de su entorno o de una interfaz de credenciales compatible. No debe imprimir el contenido del entorno. Una comprobación de valor vacío detecta que falta configuración, pero no demuestra que un token sea válido. Un lanzamiento controlado o una comprobación de estado de la API puede confirmar que la credencial funciona sin mostrarla.

Para el inventario, un administrador puede usar una solicitud autenticada para enumerar los metadatos de los secretos de la organización. Una automatización que actualiza un secreto primero recupera la clave pública de la organización, cifra el nuevo valor con el método LibSodium documentado y envía el valor cifrado y el ID de la clave. La solicitud de actualización también establece la visibilidad de los repositorios. Almacene la credencial de automatización en un ejecutor seguro o en un servicio externo de credenciales, no en el repositorio que se administra. Registre el nombre del secreto, el ámbito, los repositorios autorizados, el propietario y la fecha de rotación en un inventario con acceso controlado, pero nunca registre el valor.

Después de cambiar el ámbito, revise un flujo de trabajo de prueba en un repositorio autorizado y en otro que no debería tener acceso. Confirme que el paso de implementación recibe un valor solo en el entorno previsto. Mantenga las credenciales fuera de los registros del flujo de trabajo y elimine el acceso cuando se archive un repositorio o deje de implementar.

## Errores comunes

- **Imprimir un secreto para confirmar que existe.** Compruebe solo si está vacío y nunca imprima el valor ni variantes transformadas.
- **Suponer que una actualización correcta de la API demuestra el acceso en tiempo de ejecución.** Verifíquelo mediante un flujo de trabajo mínimo en el repositorio y el ámbito previstos.
- **Esperar que las operaciones REST de enumeración devuelvan valores de secretos.** Las respuestas de la API exponen metadatos, no texto sin cifrar recuperable.
- **Usar un secreto de organización con visibilidad amplia por conveniencia.** Use el acceso a repositorios seleccionados cuando solo repositorios específicos lo requieran.
- **Pasar una credencial a cada paso de un trabajo.** Limite su alcance al paso que la necesita y reduzca el código que puede leerla.
- **Tratar una expresión sin establecer como una credencial utilizable.** Un secreto no disponible puede evaluarse como una cadena vacía. Valide que esté presente cuando sea obligatorio y detenga el proceso de forma segura.

## Enfoque del examen

- Use los contextos `secrets` y `vars` para sus respectivos tipos de valor.
- Reconozca que los secretos no disponibles pueden evaluarse como cadenas vacías y que tienen restricciones en los flujos de trabajo activados desde bifurcaciones.
- Describa el proceso de actualización cifrada de la API REST de secretos y el comportamiento de enumeración que solo muestra metadatos.
- Elija deliberadamente la visibilidad de la organización y el acceso a repositorios seleccionados.
- Verifique el uso en tiempo de ejecución sin imprimir credenciales.

## Resumen

- Haga referencia a los valores confidenciales con `secrets` y a los ajustes no confidenciales con `vars`.
- Pase las credenciales solo al paso que las necesita y evite registrarlas.
- Compruebe la disponibilidad antes de la implementación, porque un secreto sin establecer puede estar vacío.
- Las actualizaciones de secretos mediante la API REST usan valores cifrados y una clave pública; los resultados de enumeración no revelan texto sin cifrar.
- Los secretos de organización se pueden limitar a repositorios seleccionados.
- Valide el resultado con un flujo de trabajo controlado y una revisión de acceso.
