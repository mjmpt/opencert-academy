---
id: ghactions-l-040
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-8
lang: es
title: Verifique la procedencia del artefacto antes de la implementación
summary: Cree una atestación del artefacto y exija una identidad verificable antes de aceptar un artefacto de lanzamiento.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds
  title: Using artifact attestations to establish provenance for builds (GitHub)
  checked: '2026-12-13'
  expect:
  - Artifact attestations enable you to increase the supply chain security of your builds by establishing where and how your software was built
  - gh attestation verify
- url: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds#generating-artifact-attestations-for-binaries
  title: Generating artifact attestations for binaries (GitHub)
  checked: '2026-12-13'
  expect:
  - 'uses: actions/attest@v4'
  - 'id-token: write'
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
Un proveedor de software entrega una utilidad de línea de comandos a un banco regional para instalarla en servidores controlados. Una suma de comprobación confirma que el archivo descargado coincide con el resumen publicado por el proveedor, pero el banco no puede saber qué flujo de trabajo del repositorio lo produjo. El equipo de lanzamiento quiere un vínculo verificable entre el artefacto, su repositorio de origen y el proceso de compilación antes de aprobar la implementación.
:::

## Lo que necesita saber

### La integridad y la procedencia responden a preguntas distintas

Un resumen como SHA-256 puede detectar si los bytes cambiaron con respecto a un resumen de confianza. No identifica quién compiló esos bytes ni qué revisión del código fuente se utilizó. Si un atacante reemplaza tanto el artefacto como el resumen en el mismo canal no confiable, compararlos no establece confianza. La procedencia del artefacto aborda otra pregunta: ¿qué identidad de flujo de trabajo y contexto de origen están asociados con este artefacto?

Las atestaciones de artefactos de GitHub proporcionan declaraciones firmadas sobre la procedencia de la compilación o las propiedades del artefacto. El flujo de trabajo puede generar una atestación para un binario, una imagen de contenedor o un artefacto compatible. Un verificador comprueba la atestación y puede restringir el repositorio esperado u otros atributos de identidad. Así, la procedencia se convierte en evidencia que una política de implementación puede evaluar. Aun así, no demuestra que el código fuente sea correcto, que las dependencias sean seguras o que la compilación no haya sufrido cambios maliciosos. Estas cuestiones requieren revisión del código fuente, controles de dependencias y procedimientos de lanzamiento protegidos.

### Permisos del flujo de trabajo y sujeto

La generación de atestaciones requiere que el flujo de trabajo obtenga un token de identidad y escriba la atestación. Conceda únicamente los permisos que necesita el trabajo, por lo general `id-token: write` y `attestations: write` para el flujo de trabajo pertinente. Estos permisos no justifican conceder acceso amplio de escritura al repositorio. Configure los permisos con el alcance práctico más reducido y utilice un trabajo o flujo de trabajo separado cuando eso aclare los límites.

La atestación debe describir el artefacto que realmente se distribuirá. Un error frecuente consiste en atestar un archivo y luego volver a compilar o empaquetar un archivo distinto para el lanzamiento. Compile una sola vez, identifique la ruta del artefacto resultante, cree la atestación para ese sujeto y publique esos mismos bytes. Si un administrador de paquetes o proceso de lanzamiento transforma el archivo, ateste el producto final distribuible o documente y verifique la relación entre el artefacto de origen y el paquete.

La procedencia de la compilación incluye la identidad y el contexto de compilación. La verificación debe comprobar más que la validez matemática de la firma. Restrinja el repositorio, el flujo de trabajo y el evento o la revisión de origen que espera la implementación. Una atestación válida de un repositorio público no relacionado sigue sin estar relacionada con el lanzamiento aprobado por el banco. La política del verificador debe especificar qué identidades son aceptables y fallar de forma cerrada cuando falte la evidencia requerida.

### Verificación y toma de decisiones

La CLI de GitHub proporciona `gh attestation verify` para verificar un artefacto con respecto a las atestaciones. Un comando puede indicar el artefacto y el repositorio esperado. El resultado satisfactorio del comando debe interpretarse según las opciones de verificación y la salida de la versión de la CLI instalada. Incorpore la verificación a un trabajo de implementación protegido, antes de habilitar credenciales o acceso a producción. Una comprobación manual realizada después de la implementación no impide que bytes no confiables lleguen al entorno.

Una atestación es un eslabón de una cadena de evidencia. Una ruta de lanzamiento sólida protege la rama de origen, revisa los cambios del flujo de trabajo, limita quién puede aprobar un entorno, fija las acciones externas y restringe las credenciales de implementación. Entonces, la declaración de procedencia puede ayudar al destinatario a confirmar que el candidato provino del proceso automatizado esperado. Si la identidad del flujo de trabajo cambia inesperadamente, considérelo una infracción de la política de lanzamiento, incluso cuando se conoce el hash del binario.

Una atestación solo es útil cuando el proceso de lanzamiento la crea para el sujeto previsto y un proceso de implementación la verifica. Identifique el binario o la imagen exactos que produjo la compilación y pase ese sujeto al paso de atestación. Conceda al trabajo únicamente los permisos necesarios para publicar la procedencia, incluido el permiso del token de identidad cuando sea necesario. Mantenga separados los trabajos de compilación e implementación cuando esa separación ayude a restringir el acceso. Durante la verificación, compruebe que el sujeto atestado sea el artefacto que se implementará, que la identidad del firmante coincida con el repositorio y el flujo de trabajo esperados, y que la política de procedencia acepte la revisión de origen. Una firma válida por sí sola no demuestra que el origen fuera confiable ni que el artefacto superara todas las comprobaciones requeridas. Configure la puerta de implementación para que falle de forma cerrada si no puede recuperar o validar la declaración. Documente cómo investigan los operadores una atestación ausente, una discrepancia del sujeto o un firmante inesperado, sin sustituir manualmente el artefacto por otro.

## Cómo funciona en la práctica

Un equipo compila el binario en un flujo de trabajo de lanzamiento, concede al trabajo de atestación solo los permisos necesarios y carga el archivo como artefacto del flujo de trabajo o recurso del lanzamiento. El paso pertinente puede estructurarse así, con la versión de la acción configurada con un SHA completo del commit revisado:

```yaml
permissions:
  contents: read
  id-token: write
  attestations: write

steps:
  - name: Build release binary
    run: go build -o dist/agent ./cmd/agent
  - name: Attest build provenance
    uses: actions/attest-build-provenance@<reviewed-full-commit-sha>
    with:
      subject-path: dist/agent
```

El valor entre corchetes angulares es explicativo. Sustitúyalo por un SHA completo del commit revisado que cumpla la política del repositorio. El trabajo de compilación no debe exponer claves de firma de larga duración. La acción de atestación utiliza el mecanismo de identidad compatible con el flujo de trabajo, y los permisos del flujo de trabajo deben permitir su funcionamiento. Conserve los registros de compilación y atestación junto con el registro del lanzamiento.

Una puerta de implementación recupera el archivo candidato exacto y luego lo verifica con respecto al repositorio esperado:

```sh
gh attestation verify dist/agent -R acme/platform-agent
```

El ejemplo supone que la organización y el repositorio son `acme/platform-agent`; ajústelo al origen real. La puerta debe detenerse si falla la verificación o si los campos de identidad requeridos no coinciden. Evite escribir un analizador personalizado que considere satisfactorio cualquier resultado no vacío del verificador. Utilice el código de salida de la CLI y las restricciones de verificación documentadas, y registre el resumen del artefacto, la revisión de origen, la ejecución del flujo de trabajo y el resultado de la verificación en el registro de implementación.

Si falla una comprobación, conserve el artefacto y la salida del verificador para investigarlos. Determine si se modificó el archivo, falta la atestación, la restricción de identidad es incorrecta o el artefacto se descargó de otra ejecución. No omita la puerta solo porque coincida una suma de comprobación. Si un lanzamiento legítimo se compiló con un flujo de trabajo nuevo, actualice mediante revisión de código la política de identidad de implementación y vuelva a ejecutar la verificación con ese artefacto.

| Evidencia | Pregunta principal que responde | Limitación |
|---|---|---|
| Resumen criptográfico | ¿Estos bytes no han cambiado con respecto a la fuente del resumen? | No establece quién los compiló |
| Atestación del artefacto | ¿Qué declaraciones firmadas de procedencia o afirmaciones acompañan al artefacto? | No demuestra la calidad del código fuente ni que su comportamiento sea benigno |
| Aprobación de implementación protegida | ¿Quién autorizó que continuara una implementación? | No verifica de forma independiente el origen del artefacto |
| Revisión del código fuente y comprobaciones de dependencias | ¿Se revisaron y evaluaron las entradas de compilación? | No puede garantizar que no exista ningún defecto |

### Diagnóstico práctico: verificar los bytes exactos que se desplegarán

Un checksum y una attestation responden a preguntas distintas. El digest puede mostrar si los bytes candidatos coinciden con un digest de confianza, mientras que la attestation proporciona claims de procedencia firmados sobre el artifact y el contexto de build. Ninguno demuestra por sí solo que el source sea correcto o seguro. En el escenario bancario, identifica el archivo exacto producido por el workflow release y verifica que el gate de despliegue comprueba ese mismo subject y la identidad prevista del repository.

Si la verificación informa de una discrepancia de subject, detente antes del despliegue y determina si el candidato se transformó, se volvió a empaquetar o se descargó de otra ejecución. No omitas el gate porque coincida un checksum. Registra el digest del artifact, la revisión del source, la ejecución del workflow y el resultado del verificador para poder rastrear el release. Si cambió una identidad legítima del workflow, actualiza la identidad aceptada mediante una política revisada y vuelve a verificar el candidato real.

:::predict Evidencia: el banco descarga dist/agent desde una ejecución de release, pero gh attestation verify informa que el subject atestado es otro archivo de otra ejecución. El checksum del archivo descargado coincide con un digest de las notas de release. ¿Debe continuar el despliegue?
No. La coincidencia del digest no demuestra que el artifact proceda del build esperado y el subject de attestation no coincide con el candidato. Mantén cerrado el gate de despliegue, identifica el artifact y la ejecución exactos, y verifica una attestation de los bytes y la identidad de repository que realmente se desplegarán.
:::

:::warning Errores frecuentes
- **Tratar una suma de comprobación como prueba de origen.** Valide la identidad de procedencia además de la integridad de los bytes.
- **Atestar un archivo previo al empaquetado e implementar una recompilación posterior.** Ateste el producto distribuible real o verifique cada transformación.
- **Conceder permisos amplios al token para que funcione la atestación.** Limite los permisos del token a las necesidades del trabajo de atestación.
- **Aceptar cualquier firma válida.** Restrinja la verificación al repositorio y la identidad de compilación esperados.
- **Comprobar la procedencia después de la implementación.** Coloque la verificación en la puerta de implementación, antes de exponer las credenciales de producción.
- **Suponer que la procedencia garantiza código seguro.** Mantenga la revisión del código fuente, la evaluación de dependencias y la protección del flujo de trabajo.
:::

:::exam-lens Enfoque del examen
- Distinga las comprobaciones de integridad del artefacto de la procedencia firmada de la compilación.
- Identifique los permisos que necesita un flujo de trabajo de atestación y limite su alcance.
- Seleccione una puerta de verificación que compruebe la identidad del repositorio esperado.
- Explique por qué el artefacto exacto que se implementará debe ser el sujeto atestado.
:::

## Resumen

- Una suma de comprobación detecta cambios en los bytes con respecto a un resumen de confianza, pero no identifica a quien los compiló.
- Las atestaciones asocian artefactos con declaraciones firmadas de procedencia.
- La verificación debe restringir la identidad de origen y del flujo de trabajo esperadas.
- Genere y verifique evidencia para el artefacto exacto que se implementará.
- La procedencia complementa los controles de seguridad del código fuente, las dependencias y los flujos de trabajo.
