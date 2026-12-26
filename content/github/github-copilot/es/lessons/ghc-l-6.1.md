---
id: ghc-l-6.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: es
title: Gestión de configuración de privacidad, exclusiones de contenido y configuración del editor
summary: Configure las políticas de privacidad de GitHub Copilot, las exclusiones de contenido y los ajustes del editor IDE en cuentas personales
  y de organización.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot settings
  - suggestions matching public code
  - organization or enterprise
- url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
  title: Excluding content from GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - content exclusion
  - fnmatch
  - organization settings
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - configure advanced settings
  - disable completions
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
Un equipo de ingeniería combina colaboradores individuales que usaban Copilot Free en proyectos paralelos con desarrolladores empresariales que reciben licencias de Copilot Business desde la organización de la empresa. Seguridad solicita una línea base documentada única que muestre qué ajustes de privacidad residen en cuentas personales de GitHub frente a políticas de la organización, cómo excluir directorios confidenciales de Copilot en todos los repositorios y qué ajustes locales del editor IDE pueden ajustar los desarrolladores con seguridad sin debilitar el cumplimiento.
:::

## Lo que necesita saber

### Ajustes de privacidad: cuentas individuales frente a Business y Enterprise

El lugar donde se gestionan los ajustes de privacidad depende de cómo reciba el desarrollador el acceso a Copilot:

- **Planes individuales (Free, Student, Pro, Pro+, Max)**: Los suscriptores gestionan sus preferencias bajo su perfil de GitHub (**Profile picture > Copilot settings**). Eligen si permiten o bloquean sugerencias coincidentes con código público, si habilitan o deshabilitan el agente en la nube de Copilot en repositorios personales y si GitHub puede usar prompts y sugerencias para mejorar el modelo (opción de exclusión voluntaria disponible en ajustes personales).
- **Licencias asignadas por una organización (Copilot Business y Copilot Enterprise)**: Una vez que una organización asigna una licencia de Copilot a un usuario, **los ajustes personales para funcionalidades controladas por política quedan anulados y bloqueados** por las políticas de la organización o empresa. Por ejemplo, un desarrollador con una licencia asignada por una organización Enterprise Cloud no puede anular **Suggestions matching public code** desde la página de su cuenta personal. Además, las licencias Business y Enterprise nunca utilizan prompts ni completaciones para entrenar los modelos fundacionales de GitHub, y los administradores controlan por separado **Opt in to user feedback collection** y **Opt in to preview features**.

### Configuración de exclusiones de contenido a nivel de repositorio y organización

La exclusión de contenido impide que Copilot lea o sugiera completaciones dentro de archivos y directorios confidenciales (solo en Copilot Business y Enterprise):

- **Exclusiones a nivel de organización**: Configuradas por los propietarios de la organización en **Organization Settings > Copilot > Content exclusion**. Cada usuario que tenga una licencia de esa organización hereda esas reglas en los repositorios donde trabaja, y los administradores de repositorio las ven como cuadros grises de solo lectura.
- **Exclusiones a nivel de repositorio**: Configuradas por administradores de repositorio en **Repository Settings > Copilot > Content exclusion** (solo en repositorios propiedad de la organización con Copilot habilitado). Las reglas afectan a cualquier usuario de Copilot que trabaje en ese repositorio.
- **Sintaxis de patrones**: Las reglas usan coincidencia de rutas `fnmatch` sin distinción entre mayúsculas y minúsculas (una ruta entrecomillada por línea, con `#` para comentarios), como `"/secrets/**"`, `"*.env"` o `"credentials.*"`.

### Ajustes del editor que rigen el comportamiento local

Incluso bajo políticas empresariales estrictas, los desarrolladores configuran la ergonomía local del IDE sin debilitar los límites de privacidad:

- **Habilitación por lenguaje**: Deshabilite las completaciones en línea para tipos de archivo concretos (como `markdown`, `plaintext` o `dotenv`) desde el icono de la barra de estado del IDE o los ajustes del editor (`github.copilot.enable` en VS Code; **Settings > Tools > GitHub Copilot** en JetBrains).
- **Visualización de sugerencias en línea y atajos de teclado**: Ajuste cómo aparece el texto fantasma, active o desactive Next Edit Suggestions o reasigne atajos para aceptar y descartar (`Tab`, `Esc`, aceptación parcial por palabra o línea).
- **Ajustes de proxy y certificados personalizados**: En redes corporativas que usan proxies con inspección TLS, los desarrolladores o despliegues de configuración gestionada configuran las URL del proxy HTTP y los certificados de CA en el IDE para que las conexiones cifradas de Copilot sigan verificándose en lugar de deshabilitar las comprobaciones de certificados.

| Ajuste o control | Configurado por | Alcance | ¿Bloqueado por org Business/Enterprise? |
| --- | --- | --- | --- |
| Coincidencia con código público (`Allow` / `Block`) | Usuario individual o admin de org/empresa | Usuario o toda la org | Sí; org/empresa anula lo personal |
| Exclusión de telemetría / entrenamiento del modelo | Suscriptor individual | Cuenta personal | No hace falta; Business/Enterprise excluye entrenamiento |
| Aceptación de comentarios y funciones en vista previa | Propietario de org o empresa | Usuarios de org o empresa | Controlado únicamente por administradores |
| Exclusiones de contenido (rutas `fnmatch`) | Admin de repo o propietario de org | Repo de org o titulares de licencia de org | Reglas de org bloqueadas; admins de repo pueden añadir reglas más estrictas |
| Alternancia de completaciones por lenguaje y atajos | Desarrollador en el IDE | Editor local | Ergonomía local (salvo superficie IDE deshabilitada por política) |

## Cómo funciona en la práctica

Implemente una línea base limpia de privacidad y editor para un nuevo repositorio de organización.

Primero, en GitHub.com, configure los valores predeterminados de privacidad a nivel de organización en **Organization Settings > Copilot > Policies**:

1. Establezca **Suggestions matching public code** en **Blocked**.
2. Deje **Opt in to user feedback collection** deshabilitado si la política interna de seguridad prohíbe compartir muestras de prompts y respuestas.
3. En **Organization Settings > Copilot > Content exclusion**, excluya patrones comunes de secretos y cumplimiento en todos los repositorios:

```yaml
# Organization-wide Copilot content exclusions
- "*.pem"
- "*.key"
- "*.p12"
- "**/.env*"
- "/compliance/pii-schemas/**"
```

Segundo, añada exclusiones específicas del repositorio en **Repository Settings > Copilot > Content exclusion** para rutas exclusivas de un servicio (por ejemplo, `"/config/billing-keys.json"`). Observe que los patrones heredados de la organización aparecen automáticamente en cuadros grises de solo lectura encima del cuadro del repositorio.

Tercero, distribuya un fragmento recomendado de `.vscode/settings.json` (o ajustes gestionados empresariales) para ergonomía del IDE sin debilitar la seguridad:

```json
{
  "github.copilot.enable": {
    "*": true,
    "plaintext": false,
    "markdown": true,
    "scminput": false
  },
  "github.copilot.editor.enableAutoCompletions": true
}
```

Confirme con una cuenta de desarrollador que los ajustes personales de Copilot en GitHub.com muestran el filtrado de código público bloqueado por la organización y que al abrir `.env.production` dentro de VS Code aparece la barra diagonal sobre el icono de estado de Copilot. Confirme también que los desarrolladores que ejecutan Copilot en IDE de JetBrains o en Visual Studio aplican las preferencias por lenguaje equivalentes y los certificados de CA del proxy para que ningún equipo recurra a indicadores inseguros de omisión SSL. Registrar esta configuración base en su lista de incorporación evita que los titulares individuales de licencias se desvíen de los estándares organizativos de privacidad al configurar estaciones de trabajo nuevas o cambiar de editor.

### Diagnóstico guiado: distinguir la política de la preferencia del editor

Usa el alcance para diagnosticar un resultado inesperado. Un miembro del equipo informa que *.env figura en una exclusión de contenido de la organización, pero otra persona puede solicitar sugerencias en un archivo Markdown. Esto no demuestra que la exclusión haya fallado: el patrón apunta a archivos de entorno, no a Markdown, y los ajustes locales por lenguaje controlan si aparecen complementos en línea para ese tipo de archivo. Antes de cambiar la política, confirma la ruta exacta, la regla que debería coincidir, el contexto del asiento y el repositorio y el indicador de estado del editor.

Trata los controles de privacidad y los controles de comodidad por separado. Una exclusión de la organización es un límite heredado para el contexto cubierto del asiento y el repositorio. Un interruptor local por lenguaje cambia si el editor muestra complementos para ese lenguaje. Una preferencia de usuario no demuestra que las rutas sensibles estén excluidas, y no se debe debilitar una exclusión coincidente antes de que su propietario confirme el alcance previsto. Comprueba los ajustes y la información emergente del indicador de estado; luego prueba con una ruta inocua que deba coincidir y otra que no.

Al incorporar un segundo editor, compara el comportamiento efectivo en lugar de suponer que un fragmento de configuración tiene el mismo soporte en todos los productos. Registra qué política se controla de forma centralizada, qué preferencia es local y cómo puede verificar cada una la persona desarrolladora. Incluye la ruta de ejemplo, la coincidencia esperada y el indicador de estado observado. Así se podrá revisar un cambio posterior de política sin copiar código fuente sensible en un ticket de soporte.

:::predict Evidencia: la política de la organización excluye *.env; una persona ve sugerencias en README.md sin una barra de exclusión y solo tiene desactivados localmente los complementos en línea de Markdown. ¿Se ha demostrado que la exclusión de la organización está fallando?
No. README.md no coincide con la regla *.env y el interruptor de Markdown es una preferencia local independiente. Verifica la política con un archivo de entorno dentro del alcance e inspecciona por separado el ajuste local de lenguaje antes de concluir que falló alguno de los controles.
:::

:::warning Errores comunes
- **Asumir que la exclusión personal en GitHub del desarrollador rige en su portátil de trabajo**: Si el desarrollador inicia sesión en una cuenta personal de Copilot Free/Pro en lugar de una licencia de la organización, no se aplican las exclusiones de contenido ni las políticas corporativas.
- **Deshabilitar la verificación de certificados TLS en los ajustes de proxy del IDE**: Configurar `http.proxyStrictSSL: false` para eludir un error de proxy corporativo debilita la seguridad del transporte; instale en su lugar el certificado de CA raíz corporativo adecuadamente.
- **Esperar que las exclusiones de contenido de repositorio protejan repositorios personales**: La exclusión de contenido a nivel de repositorio solo existe en repositorios propiedad de la organización.
- **Escribir exclusiones sensibles a mayúsculas esperando que `*.ENV` quede sin excluir**: Los patrones `fnmatch` de exclusión de contenido en GitHub Copilot no distinguen entre mayúsculas y minúsculas.
- **Desactivar Copilot globalmente en el IDE solo para frenar completaciones ruidosas en Markdown**: Use ajustes por lenguaje (`"plaintext": false`, `"markdown": false`) en lugar de deshabilitar lenguajes de código de forma global.
:::

:::exam-lens Enfoque del examen
- Distinga los controles de privacidad gestionados por **suscriptores individuales** de las políticas aplicadas y bloqueadas por las organizaciones de **Copilot Business** y **Copilot Enterprise**.
- Sepa dónde se configuran las **exclusiones de contenido** (ajustes de organización frente a ajustes de repositorio propiedad de la organización), que usan patrones `fnmatch` sin distinción de mayúsculas y cómo se heredan en solo lectura las reglas de la organización en los repositorios.
- Reconozca los **ajustes seguros del editor IDE** (interruptores de completación por lenguaje, asignación de atajos, Next Edit Suggestions, ajustes de proxy y CA).
- Comprenda por qué la asignación de licencia cancela planes personales y aplica la postura de privacidad organizativa.
:::

## Resumen

- Los suscriptores individuales controlan personalmente el filtrado de código público y la exclusión de entrenamiento, mientras que las licencias Business y Enterprise heredan políticas bloqueadas de organización/empresa y excluyen el entrenamiento por defecto.
- Las exclusiones de contenido utilizan patrones `fnmatch` sin distinción de mayúsculas a nivel de organización o de repositorio propiedad de la organización.
- Los desarrolladores personalizan ajustes locales del IDE (interruptores por lenguaje, atajos, preferencias de visualización, configuración de proxy) sin anular las salvaguardas organizativas.
- Combinar licencias corporativas, exclusiones de contenido y certificados de proxy verificados mantiene tanto la productividad del desarrollador como el cumplimiento de privacidad.
