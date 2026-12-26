---
id: ghactions-l-034
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-2
lang: es
title: Evaluar las acciones de Marketplace antes de adoptarlas
summary: Evalúe el origen, el mantenimiento, los permisos y la referencia de lanzamiento de una acción antes de permitir que se incorpore a un
  flujo de trabajo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - significant risk in sourcing actions from third-party repositories
  - always audit the source code
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - use a commit's full SHA value
  - verify it is from the action's repository
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Actions require a metadata file
  - The preferred format is action.yml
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
Un equipo de plataforma está estandarizando los flujos de trabajo de lanzamiento en cuarenta repositorios. Una acción de Marketplace promete firmar artefactos, pero el equipo no ha usado antes a su publicador. La acción solicita un token del repositorio y ejecuta código en el mismo ejecutor que maneja los archivos de lanzamiento. El equipo necesita una decisión de revisión repetible antes de aprobar una adopción amplia.
:::

## Lo que necesita saber

### Una ficha de Marketplace es un punto de descubrimiento

GitHub Marketplace ayuda a los usuarios a encontrar acciones, pero una ficha no es una certificación de seguridad. Una insignia de creador verificado puede ayudar a establecer la identidad del publicador, pero no demuestra que todos los lanzamientos sean seguros, que la acción reciba mantenimiento o que su código gestione los secretos correctamente. Revise el repositorio vinculado y la revisión exacta del código que ejecutará un flujo de trabajo.

Empiece por la procedencia. Confirme el propietario del repositorio, la ubicación del código fuente, los responsables de mantenimiento, el historial de lanzamientos y si la referencia del lanzamiento apunta al repositorio esperado y no a una bifurcación. Lea el archivo de metadatos para comprender el tipo de acción, las entradas, las salidas y el entorno de ejecución. Para las acciones personalizadas, GitHub requiere metadatos en `action.yml` o `action.yaml`; los metadatos describen la ejecución de la acción. No demuestran que la implementación sea segura, así que inspeccione también la ruta del código.

### Comprenda a qué puede acceder la acción

Una acción se ejecuta como parte de un trabajo de flujo de trabajo y puede interactuar con el espacio de trabajo, las variables de entorno, las credenciales y otros pasos del trabajo. Una acción comprometida puede exponer secretos o usar el token del trabajo para realizar cambios en el repositorio. Revise qué lee y escribe la acción, a qué hosts se conecta, si registra valores de entrada y si descarga código adicional de forma dinámica. Preste especial atención a las acciones que se ejecutan antes o después de un paso que coloca material confidencial en el espacio de trabajo.

Los permisos son un control del flujo de trabajo. Especifique los permisos `GITHUB_TOKEN` mínimos para el trabajo o el flujo de trabajo, y no suponga que una marca de confianza necesita acceso amplio de escritura. Si una acción solo necesita leer el contenido del repositorio, no debería recibir permisos para publicar paquetes ni administrar el repositorio. Separe las implementaciones confidenciales en un trabajo que solo contenga las acciones y los secretos que ese trabajo requiere.

### Seleccione una referencia que corresponda a la revisión

Una referencia de rama o etiqueta puede cambiar. Un SHA de confirmación completo fija un flujo de trabajo a un objeto Git exacto, por lo que el código no cambia solo porque se reasigne una etiqueta. Verifique que el SHA pertenezca al repositorio de la acción previsto y corresponda al lanzamiento que inspeccionó. Un SHA abreviado no es suficiente para este fin.

Fijar un SHA también tiene un costo de mantenimiento. No pasa automáticamente a las correcciones posteriores, así que asigne a alguien la responsabilidad de vigilar los avisos y actualizar deliberadamente el SHA revisado. GitHub señala que las alertas de Dependabot para acciones de GitHub vulnerables se basan en referencias de versiones semánticas, por lo que los equipos deben sopesar los procesos de detección y actualización al elegir referencias. Cuando estén disponibles, los archivos de bloqueo de dependencias del flujo de trabajo pueden registrar confirmaciones exactas de acciones, verificar la identidad del origen y cubrir dependencias transitivas de acciones. Siga el control de dependencias aprobado por la organización.

### Política de Marketplace y confianza continua

Las organizaciones pueden restringir qué acciones se permiten. Un proceso de revisión puede permitir repositorios o publicadores específicos, exigir aprobación para acciones no verificadas y denegar las que no cumplan la política. La política debe estar alineada con un inventario de las acciones que realmente se usan. No confunda la lista de permitidos con la revisión del código fuente: una acción permitida puede cambiar posteriormente si la referencia del flujo de trabajo se actualiza automáticamente, y un lanzamiento de confianza aún puede tener comportamientos inseguros.

La confianza no es permanente. Vigile el repositorio de la acción para detectar avisos de seguridad, lanzamientos, cambios de propiedad y actualizaciones de dependencias. Establezca un plan de respuesta para retirar una acción o actualizar su revisión fijada. Para las acciones reutilizadas ampliamente, centralice la referencia revisada en un flujo de trabajo reutilizable o en un catálogo interno controlado, y asegúrese de que el componente central tenga una persona responsable claramente identificada y una vía de actualización.

Una ficha de Marketplace es el punto de partida para evaluar una acción, no una prueba de que sea segura para un repositorio concreto. Lea sus metadatos y su código fuente, identifique a la persona responsable del mantenimiento y compruebe si los lanzamientos y los informes de seguridad se gestionan de manera constante. Inspeccione las entradas, el acceso a la red, los scripts y los permisos solicitados por la acción. Una acción se ejecuta dentro de un trabajo de flujo de trabajo y puede interactuar con el token y los archivos disponibles para ese trabajo, así que colóquela en un trabajo que solo tenga el acceso que necesita. Prefiera un SHA de confirmación completo cuando el flujo de trabajo requiera una implementación revisada y fija. Una etiqueta de versión es más fácil de leer, pero puede cambiar, así que el equipo necesita una política de actualización y verificación. Para un paso de implementación crítico, conserve el registro de revisión y pruebe primero una actualización en un flujo de trabajo de menor riesgo. Vuelva a evaluar la acción cuando cambien su propiedad, proceso de lanzamiento, conjunto de dependencias o permisos necesarios. Así, la adopción se convierte en una decisión continua sobre la cadena de suministro, en lugar de una elección puntual del catálogo.

## Cómo funciona en la práctica

Para la acción de firma propuesta, el equipo de plataforma primero lee su descripción en Marketplace y sigue el enlace al repositorio de origen. Verifica que la etiqueta de lanzamiento y la confirmación existan en ese repositorio, inspecciona los metadatos y la implementación, y la prueba sin credenciales de producción. Comprueba si se conecta únicamente a los puntos de conexión esperados y si genera registros que podrían revelar material de firma. Luego decide los permisos y las entradas exactos que debe proporcionar el flujo de trabajo.

Una referencia de flujo de trabajo debe usar el SHA completo revisado, por ejemplo:

```yaml
permissions:
  contents: read
jobs:
  sign:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@8f4b7f84864484a7bf31766abe9204da3cbe65b3
      - uses: acme-artifacts/signer@0123456789abcdef0123456789abcdef01234567
        with:
          input-directory: dist
```

El SHA mostrado para el firmante hipotético ilustra el formato de longitud completa, no una recomendación real de un proveedor. Antes de adoptarlo, sustitúyalo únicamente por una confirmación verificada del repositorio previsto. El ejemplo concede un permiso OIDC para mostrar que los permisos son específicos del trabajo, pero un diseño de firma real debe solicitar solo las capacidades necesarias para su mecanismo de firma. Una política de flujo de trabajo también debe restringir qué repositorios pueden llamar a la acción.

El registro de revisión debe identificar el repositorio de la acción, la confirmación revisada, las notas del lanzamiento, las entradas, los permisos, el comportamiento de red y la persona responsable de las actualizaciones. Pruebe las rutas de error y cancelación. Confirme que la salida de depuración no imprima tokens ni cargas firmadas. Valide el comportamiento en un repositorio temporal con credenciales que no sean de producción y luego solicite al responsable de seguridad que apruebe la entrada de la política. Si el publicador de la acción cambia de propietario o la revisión fijada recibe un aviso pertinente, suspenda su uso hasta realizar otra revisión.

### Compare las señales de confianza

| Señal o control | Qué aporta | Qué no demuestra |
|---|---|---|
| Insignia de creador verificado | Señal de identidad del publicador proporcionada por GitHub | Implementación segura o lanzamientos futuros seguros |
| Popularidad en Marketplace | Evidencia de que los usuarios la descubrieron o adoptaron | Calidad del código, compromiso de mantenimiento o ausencia de compromiso |
| Etiqueta de lanzamiento | Selección de lanzamiento legible para las personas | Identidad inmutable del código si la etiqueta puede cambiar |
| SHA de confirmación completo | Selección de una revisión exacta al verificarla con el repositorio de origen | Actualizaciones de seguridad automáticas o revisión de descargas transitivas |
| Auditoría del código fuente | Revisión del comportamiento en una revisión elegida | Comportamiento futuro si el flujo de trabajo usa otra referencia más adelante |
| Política de permitidos de la organización | Limita qué acciones pueden ejecutarse | Garantía de que todas las acciones permitidas sigan siendo seguras |

:::predict Evidencia: la ficha de la action de firma muestra una insignia de creador verificado, pero la referencia del workflow es una etiqueta móvil y el job de la action tiene `contents: write`; el source revisado solo necesita lectura del repository y OIDC. ¿Qué debe cambiar el equipo de plataforma antes de adoptarla?
Respuesta: verifica y fija el SHA completo de commit inspeccionado, reduce los permisos a las capacidades que necesita el flujo de firma y asigna una persona responsable de futuras actualizaciones. La insignia no demuestra que la implementación sea segura.
:::

```oca-lab
{
  "id": "ghactions-l-034-action-review",
  "type": "branch",
  "title": "Revisar una action antes de usarla ampliamente",
  "prompt": "Usa la evidencia sintética del repository y workflow para decidir si la action está preparada para una política de organización.",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "La ficha de Marketplace es popular y muestra un creador verificado, pero el propietario del repository source difiere del propietario de la referencia del workflow. El job propuesto también tiene `contents: write`. ¿Qué deben hacer quienes revisan?",
      "choices": [
        {
          "label": "Pausa la adopción, verifica el repository previsto y el source exacto del release, inspecciona el comportamiento de la implementación y reduce los permisos a lo necesario según la revisión.",
          "verdict": "best",
          "outcome": "El equipo resuelve las dudas sobre procedencia y autoridad antes de otorgar confianza.",
          "explain": "Las señales de Marketplace no sustituyen la revisión del source y los permisos.",
          "next": "reference"
        },
        {
          "label": "Permite la action en todos los repositorios porque su popularidad y la insignia demuestran que el código es seguro.",
          "verdict": "avoid",
          "outcome": "Se concede una política amplia sin establecer la identidad del código que se ejecutará.",
          "explain": "Ni la popularidad ni una insignia de creador verificado certifican la implementación."
        }
      ]
    },
    "reference": {
      "prompt": "La persona publicadora confirma el repository previsto y el equipo revisó el commit `0123456789abcdef0123456789abcdef01234567`. ¿Cómo debe referenciarlo y mantenerlo el workflow release?",
      "choices": [
        {
          "label": "Sustituye el SHA por una etiqueta major móvil y supone que seguirá siendo idéntica al código revisado.",
          "verdict": "avoid",
          "outcome": "El workflow podría ejecutar código distinto de la revisión evaluada.",
          "explain": "Las etiquetas pueden cambiar; verifica cada actualización frente al source y la política."
        },
        {
          "label": "Usa el SHA completo de commit verificado y asigna a alguien que supervise avisos y revise las actualizaciones deliberadas.",
          "verdict": "best",
          "outcome": "El workflow selecciona la revisión evaluada y conserva un proceso de actualización.",
          "explain": "Un SHA fijo es estable, pero no recibe automáticamente correcciones posteriores."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Tratar la presencia en Marketplace como un respaldo.** Siga el enlace al código fuente y revise por su cuenta la implementación y los permisos.
- **Confiar en una insignia de verificación como si fuera una auditoría del código.** Úsela como una señal de identidad y luego inspeccione el repositorio, el lanzamiento y el comportamiento.
- **Fijar el SHA de una bifurcación sin verificarlo.** Confirme que la confirmación pertenezca al repositorio de origen previsto y corresponda al lanzamiento revisado.
- **Usar un SHA completo y olvidar las actualizaciones.** Asigne a alguien la responsabilidad de vigilar los avisos y actualizar las referencias fijadas mediante un cambio revisado.
- **Conceder permisos amplios al token para simplificar la configuración.** Determine el conjunto mínimo de permisos y aísle los trabajos que necesiten acceso confidencial.
- **Permitir una acción e ignorar sus dependencias.** Inspeccione las descargas en tiempo de ejecución y los componentes transitivos, o use un control que bloquee y verifique esas dependencias.
:::

:::exam-lens Enfoque del examen
- Distinga una señal de identidad de la evidencia sobre el comportamiento de la implementación.
- Explique por qué las acciones de terceros pueden acceder al contexto y las credenciales del trabajo.
- Elija un SHA de longitud completa verificado con el código fuente cuando se requiera una referencia inmutable.
- Identifique la responsabilidad de actualizar y vigilar los avisos que conlleva fijar una referencia.
- Aplique las políticas de acciones de la organización junto con la revisión del código, los permisos y el mantenimiento.
:::

## Resumen

- Una ficha de Marketplace ayuda a encontrar una acción, pero no certifica que sea segura.
- Revise el repositorio, los metadatos, la implementación, las prácticas de lanzamiento y los permisos.
- El código de terceros puede afectar el espacio de trabajo y las credenciales del trabajo, así que reduzca el acceso al mínimo.
- Un SHA de confirmación completo selecciona una revisión exacta ya revisada cuando se verifica con el repositorio correcto.
- Fijar una referencia requiere mantenimiento deliberado para adoptar las correcciones de seguridad.
- Combine la revisión del código fuente, el principio de privilegio mínimo, los controles de políticas y la responsabilidad continua.
