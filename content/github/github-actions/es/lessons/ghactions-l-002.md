---
exam: github-actions
lang: es
id: ghactions-l-002
title: Pasar entradas tipadas y secretos a flujos de trabajo reutilizables
summary: Defina las entradas de dispatch y los contratos de flujos de trabajo reutilizables que mantengan explícitas la configuración
  de lanzamiento y las credenciales.
---

## Escenario

Una empresa de software tiene seis repositorios de productos que publican el mismo formato de paquete firmado. Cada repositorio necesita un flujo de trabajo de lanzamiento manual, pero el equipo de seguridad quiere mantener los pasos de firma en un flujo de trabajo central. Quien realiza la llamada debe pasar un canal de lanzamiento y una credencial de firma sin copiar la implementación en cada repositorio. Un lanzamiento fallido debe poder rastrearse hasta los valores seleccionados por quien realiza la llamada y el contrato del flujo de trabajo llamado.

## Lo que necesita saber

### Las entradas manuales son una interfaz de usuario

Un flujo de trabajo puede declarar entradas `workflow_dispatch` para que una persona o un operador de automatización las proporcione durante la ejecución. La definición de la entrada puede especificar una descripción, si es obligatoria, un valor predeterminado y un tipo. Las entradas de selección restringen la interfaz de usuario a los valores enumerados. Los valores booleanos y numéricos expresan datos que no son texto con mayor precisión que una cadena sin validar. Las entradas ayudan a explicar la operación prevista, pero no demuestran que quien realiza la llamada esté autorizado para llevarla a cabo.

Cuando se ejecuta un flujo de trabajo iniciado manualmente, expone las entradas mediante el contexto `inputs`. Para mantener la compatibilidad con versiones anteriores, también existe el contexto `github.event.inputs`, pero los valores booleanos se representan como cadenas a través de ese contexto anterior. Prefiera el contexto `inputs` cuando importe el tipo declarado. Valide los valores en el punto donde afecten a una implementación, una ruta de archivo o un comando. No inserte directamente una entrada de formato libre en la sintaxis del shell.

### Un flujo de trabajo reutilizable tiene un contrato

Un flujo de trabajo reutilizable es un archivo YAML de flujo de trabajo que declara `workflow_call` bajo `on`. Se encuentra directamente en `.github/workflows`; no se admiten subdirectorios para los archivos de flujos de trabajo reutilizables. El flujo de trabajo llamado declara las entradas y los secretos que acepta. Las entradas tienen tipos y se pueden marcar como obligatorias. Quien realiza la llamada lo invoca como un trabajo con `uses`, en lugar de llamarlo como un paso.

Quien realiza la llamada pasa la configuración ordinaria mediante `with`. Pasa los secretos mediante `secrets`, ya sea indicando cada secreto por nombre o, en los contextos de organización o empresa compatibles, usando `inherit`. Pasar los secretos por nombre hace explícita la interfaz y ayuda a quien revisa a ver qué credenciales cruzan el límite entre flujos de trabajo. Un secreto que quien realiza la llamada omita puede resolverse como un valor vacío, por lo que importan tanto la declaración de obligatoriedad como la validación en tiempo de ejecución. La declaración `required` comprueba si se pasó un valor; no garantiza que el secreto almacenado esté definido.

Un flujo de trabajo reutilizable puede usar secretos de entorno al establecer un entorno en un trabajo del flujo de trabajo llamado. Quien realiza la llamada no puede adjuntar la palabra clave `environment` al trabajo que llama al flujo de trabajo reutilizable. Esto importa cuando un entorno proporciona un secreto con el mismo nombre que un secreto de organización o de repositorio: el valor de nivel de entorno tiene prioridad en el trabajo que selecciona ese entorno. Mantenga visible el entorno propietario en el flujo de trabajo llamado para que quienes revisan puedan entender qué reglas de protección se aplican.

Pase secretos solo al flujo de trabajo que los necesite. Evite `secrets: inherit` cuando sea suficiente una interfaz pequeña con secretos nombrados. La herencia es conveniente para flujos de trabajo estrictamente controlados dentro de una organización, pero hace menos evidente en el punto de llamada el conjunto de credenciales disponibles. Reutilizar un flujo de trabajo permite reutilizar código; no crea automáticamente un límite de confianza. Cualquier persona que pueda modificar el flujo de trabajo llamado puede afectar el uso de sus entradas y secretos.

| Datos | Declarar en el flujo de trabajo llamado | Pasar desde quien realiza la llamada | Uso habitual |
|---|---|---|---|
| Entrada de cadena | `type: string` | `with` | Canal de lanzamiento o nombre de artefacto |
| Entrada booleana | `type: boolean` | `with` | Habilitar una comprobación opcional controlada |
| Entrada numérica | `type: number` | `with` | Número acotado de reintentos o componente de versión |
| Secreto | Bajo `workflow_call.secrets` | `secrets` | Token de firma o credencial de implementación |
| Secreto de entorno | Seleccionar el entorno en el trabajo llamado | Pasar solo si quien realiza la llamada es propietario del valor | Credencial regida por las reglas del entorno |

### Mantenga estables los contratos

Trate la declaración del flujo de trabajo reutilizable como una API. Asigne a las entradas nombres que describan su significado, documente los valores permitidos y evite usar una misma entrada para comportamientos no relacionados. Los cambios en las entradas obligatorias pueden interrumpir a todos quienes realizan llamadas. Cuando cambie un contrato, busque los repositorios dependientes, actualice deliberadamente a quienes realizan las llamadas y considere un período de compatibilidad. Fije un flujo de trabajo reutilizable remoto en una referencia estable adecuada para su proceso de control de cambios. Una referencia a una rama en movimiento puede cambiar el comportamiento sin que quien realiza la llamada lo edite.

Trate cada entrada declarada como parte de una interfaz con versiones. Asígnele un nombre claro, tipo, descripción, estado de obligatoriedad y un valor predeterminado conservador cuando sea seguro omitirla. Las entradas booleanas y de selección reducen la ambigüedad frente a una cadena sin restricciones, pero no sustituyen la validación en el flujo de trabajo que las consume. Quien realiza la llamada puede pasar un valor sintácticamente válido que aun así sea inseguro para un destino de implementación. Las entradas de flujos de trabajo reutilizables se declaran bajo `workflow_call`; quienes realizan las llamadas las proporcionan mediante `with`. Los secretos usan una asignación aparte y solo deben pasarse cuando el flujo de trabajo llamado los requiera. Evite reenviar todo un contexto de secretos sin revisar el contrato. Si un cambio en el flujo de trabajo cambia el nombre de una entrada o su significado, actualice a quienes realizan las llamadas al mismo tiempo o introduzca una transición compatible. Durante la revisión, compare la declaración, los valores de quienes realizan las llamadas y los permisos del trabajo receptor para que la interfaz siga siendo clara y acotada.

## Cómo funciona en la práctica

El flujo de trabajo de lanzamiento acepta un canal restringido y llama a un flujo de trabajo central. El archivo central declara la entrada y el secreto que necesita. En producción, quien realiza la llamada debe pasar un secreto almacenado en el ámbito adecuado del repositorio o de la organización, mientras que el trabajo de implementación llamado selecciona el entorno protegido.

```yaml
name: Release package
on:
  workflow_dispatch:
    inputs:
      channel:
        description: Release channel
        required: true
        type: choice
        options: [candidate, stable]
jobs:
  publish:
    uses: acme/automation/.github/workflows/publish.yml@v2
    with:
      channel: ${{ inputs.channel }}
    secrets:
      signing_key: ${{ secrets.PACKAGE_SIGNING_KEY }}
```

El flujo de trabajo llamado podría declarar:

```yaml
name: Publish package
on:
  workflow_call:
    inputs:
      channel:
        required: true
        type: string
    secrets:
      signing_key:
        required: true
jobs:
  sign:
    runs-on: ubuntu-latest
    environment: package-production
    steps:
      - name: Validate release channel
        env:
          CHANNEL: ${{ inputs.channel }}
        run: |
          case "$CHANNEL" in
            candidate|stable) ;;
            *) echo "Unsupported channel" >&2; exit 1 ;;
          esac
      - name: Sign release
        env:
          SIGNING_KEY: ${{ secrets.signing_key }}
        run: ./scripts/sign-and-publish.sh
```

El flujo de trabajo llamado vuelve a validar el canal porque puede tener otras personas que lo llamen además de este punto de entrada manual. El secreto llega al paso de firma mediante una variable de entorno, en vez de incorporarse a una cadena de comando. El entorno del trabajo llamado aplica sus reglas de protección y los valores específicos del entorno. En una canalización real, el programa de firma debe evitar imprimir el secreto y debe consumirlo mediante un mecanismo seguro compatible.

Antes de habilitar el flujo de trabajo, revise el acceso a ambos repositorios y a la referencia remota. Confirme que el flujo de trabajo reutilizable esté disponible en la versión seleccionada y que quien realiza la llamada tenga permiso para usarlo según la política de la organización. Valide que el secreto obligatorio exista en el ámbito previsto. Ejecute una prueba que no sea de producción con una credencial inocua e inspeccione los registros para detectar exposiciones accidentales de valores. El ejemplo muestra una etiqueta de versión para mayor claridad; un control más estricto de la cadena de suministro puede fijar la referencia en el SHA de un commit completo.

Cuando falle una llamada, diagnostique el contrato en este orden. Compruebe que el archivo llamado declare `workflow_call`, que `uses` apunte a la ruta y la referencia correctas del repositorio, y que cada entrada obligatoria tenga el tipo declarado. Luego compruebe si se pasaron los secretos con el nombre esperado. Por último, inspeccione los permisos del trabajo y la protección del entorno. Esta secuencia permite distinguir los problemas de sintaxis de los valores ausentes y los bloqueos de políticas.

## Errores habituales

- **Llamar a un flujo de trabajo reutilizable como si fuera un paso.** Se invoca como un trabajo con `uses` y acepta `with` y `secrets` en el nivel del trabajo.
- **Pasar todos los secretos por costumbre.** Indique solo las credenciales que requiere el flujo de trabajo, salvo que la herencia esté justificada y controlada.
- **Suponer que `required: true` garantiza un secreto no vacío.** Verifica la declaración en el límite de la llamada, no el valor en el almacén de secretos.
- **Interpolar una entrada de formato libre en una línea del shell.** Valide los valores permitidos y pase los datos mediante variables de entorno entre comillas.
- **Colocar el archivo reutilizable en un directorio anidado.** Guárdelo directamente bajo `.github/workflows`.

## Enfoque del examen

- Identifique los lados de declaración e invocación de un flujo de trabajo reutilizable.
- Haga coincidir los tipos de entrada y pase los valores con `with`.
- Pase los secretos deliberadamente y explique el efecto de los secretos heredados.
- Reconozca que la protección del entorno corresponde a un trabajo del flujo de trabajo llamado.
- Rastree los fallos hasta una declaración ausente, una incompatibilidad de tipos, un secreto ausente o una regla de protección.

## Resumen

- `workflow_dispatch` presenta las entradas proporcionadas por el operador para una ejecución manual.
- Un flujo de trabajo reutilizable declara `workflow_call` y se invoca como un trabajo.
- Las entradas y los secretos tienen contratos separados y se pasan con palabras clave diferentes.
- Las declaraciones de secretos obligatorios no demuestran que el valor almacenado no esté vacío.
- Valide las entradas, minimice la exposición de credenciales y revise la confiabilidad de la referencia llamada.
