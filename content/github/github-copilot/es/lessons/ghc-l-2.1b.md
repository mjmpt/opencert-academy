---
id: ghc-l-2.1b
exam: github-copilot
lang: es
title: "Configuración de exclusiones de contenido en el IDE y ajustes del repositorio"
summary: "Configure exclusiones de contenido de repositorio y organización usando patrones fnmatch, verifique indicadores de estado del IDE y comprenda los límites de exclusión."
---

## Escenario

Un equipo de ingeniería de servicios financieros almacena anulaciones de estado de Terraform de producción, mapeos de cumplimiento específicos de clientes y configuraciones heredadas de firma dentro de un repositorio propiedad de la organización. Seguridad exige que GitHub Copilot nunca lea esos archivos al generar autocompletados en línea, respuestas de chat o revisiones de código en pull requests. Un desarrollador pregunta si basta con crear un archivo `.copilotignore` en el repositorio, y otro informa que Copilot sigue mostrando sugerencias de tipos derivadas de un archivo excluido en VS Code. Debe configurar las exclusiones correctamente y explicar cómo funcionan en el IDE.

## Lo que necesita saber

### Dónde se configuran las exclusiones de contenido y quién las controla

La exclusión de contenido es una función de **Copilot Business** y **Copilot Enterprise** (no disponible en planes individuales Free, Pro, Pro+ o Max). Las exclusiones se configuran en GitHub.com en lugar de en un archivo oculto improvisado en el repositorio:

- **Exclusiones a nivel de repositorio**: Configuradas por administradores de repositorio en **Repository Settings > Copilot > Content exclusion**. Las exclusiones de repositorio se aplican únicamente a repositorios propiedad de una organización con Copilot habilitado, nunca a repositorios personales, y afectan a todo usuario de Copilot que trabaje en ese repositorio.
- **Exclusiones a nivel de organización**: Configuradas por propietarios de organización en **Organization Settings > Copilot > Content exclusion**. Las reglas de organización se aplican a todo usuario que reciba un puesto de Copilot de esa organización, incluso entre distintos repositorios donde trabaje. Las exclusiones heredadas de organización o empresa aparecen en cuadros grises de solo lectura en la página Content exclusion del repositorio y no pueden ser eliminadas por administradores de repositorio.

Dado que las exclusiones utilizan patrones de ruta estilo `fnmatch` (sin distinción entre mayúsculas y minúsculas) almacenados en la configuración de GitHub, los equipos las gestionan de forma centralizada con visibilidad de auditoría en lugar de depender de que los desarrolladores mantengan archivos locales de omisión. Los cambios pueden tardar aproximadamente hasta 30 minutos en propagarse a las sesiones activas del IDE.

### Cómo se comportan las exclusiones de contenido dentro del IDE

Cuando un desarrollador abre un archivo que coincide con una regla de exclusión de contenido en un IDE compatible (VS Code, Visual Studio, IDE de JetBrains, Xcode, Eclipse o al usar Copilot CLI, la aplicación de Copilot o Copilot en la nube):

1. **Se suprimen las sugerencias en línea** mientras edita el archivo excluido.
2. **El contenido excluido se retiene fuera del contexto** para sugerencias en línea en *otros* archivos abiertos (normalmente Copilot lee pestañas abiertas adyacentes para contexto; las pestañas excluidas se omiten).
3. **Copilot Chat y los agentes excluyen el archivo** de las respuestas y de las lecturas basadas en herramientas dentro de las herramientas de Copilot controladas por GitHub.
4. **Copilot code review omite el archivo** durante las revisiones de pull requests en GitHub.com.
5. **Indicador visual en el IDE**: El icono de Copilot en la barra de estado muestra una barra diagonal encima siempre que el archivo activo esté excluido. Al pasar el cursor sobre el icono aparece un mensaje emergente que explica qué regla de repositorio u organización causó la exclusión.

Tenga en cuenta que algunos editores heredados o ligeros como Vim/Neovim y Azure Data Studio no admiten la aplicación de exclusiones de contenido.

### Límites y limitaciones cruciales

El examen GH-300 evalúa específicamente lo que las exclusiones de contenido *no pueden* garantizar:

- **No son un límite de seguridad del sistema de archivos**: La exclusión de contenido es una salvaguarda de aplicación dentro de los clientes Copilot controlados por GitHub, no un control de acceso del sistema operativo ni una bóveda de secretos. Los usuarios que no deban leer un archivo deben restringirse mediante permisos de repositorio o permisos del sistema operativo.
- **Fuga semántica indirecta del IDE**: El servidor de lenguaje de un IDE (IntelliSense, Pylance, servidor de TypeScript) puede extraer tipos de símbolos, docstrings o firmas al pasar el cursor de un archivo excluido y mostrarlos indirectamente como metadatos cuando el desarrollador trabaja en un archivo no excluido.
- **Servidores MCP y herramientas de terceros**: No se garantiza que los servidores de Model Context Protocol de terceros ni los clientes que no sean de GitHub respeten las exclusiones de contenido de GitHub Copilot.
- **Acceso indirecto mediante comandos o scripts de agentes**: Cuando un agente del IDE, Copilot CLI o la aplicación de Copilot ejecuta comandos de shell, Copilot bloquea las lecturas directas de herramientas y verifica rutas de archivo identificables en los comandos antes de la ejecución, pero scripts complejos o comandos encadenados con tuberías aún podrían leer archivos locales indirectamente a menos que el aislamiento del sistema operativo o la estructura del repositorio separen los secretos.

| Alcance / aspecto | Exclusión a nivel de repositorio | Exclusión a nivel de organización |
| --- | --- | --- |
| Configurada por | Administrador de repositorio | Propietario de organización |
| Se aplica a | Repositorio propiedad de la org para todos los usuarios de Copilot en él | Todos los usuarios con puesto de Copilot de la organización |
| ¿Cubre repositorios personales? | No (incluso si el usuario tiene puesto asignado por la org) | Sí, para usuarios cuyo puesto proviene de esa org |
| ¿Puede anularla el admin de repo? | Sí, para reglas definidas en el repositorio | No; las reglas heredadas de org son de solo lectura en el repo |
| Requisito de plan | Copilot Business o Copilot Enterprise | Copilot Business o Copilot Enterprise |

## Cómo funciona en la práctica

Para proteger las rutas sensibles del equipo financiero, configure exclusiones usando notación `fnmatch` en la configuración de GitHub en lugar de un archivo local de omisión no compatible.

En **Repository Settings > Copilot > Content exclusion**, introduzca un patrón entre comillas por línea en **Paths to exclude in this repository** (los comentarios comienzan con `#`):

```yaml
# Exclude all Terraform state and override files anywhere in the repo
- "*.tfstate"
- "*.tfstate.*"
- "override.tf"

# Exclude everything under /infra/secrets/ and /compliance/mappings/
- "/infra/secrets/**"
- "/compliance/mappings/**"

# Exclude any file whose name starts with secret
- "secret*"
```

Espere la sincronización de políticas (o recargue la ventana del IDE / reinicie la sesión de Copilot) y verifique la aplicación en VS Code o JetBrains:

1. Abra `/infra/secrets/prod.tfvars`.
2. Inspeccione la barra de estado inferior: confirme que el icono de Copilot muestra una barra diagonal.
3. Pase el cursor sobre el icono tachado para verificar que el mensaje emergente nombra la política de exclusión del repositorio o de la organización.
4. Abra un archivo no excluido como `src/billing.ts` junto a la pestaña excluida y pruebe un prompt en Chat preguntando por valores dentro de `prod.tfvars` para confirmar que Copilot no puede acceder al contenido de ese archivo.

Si existen credenciales sensibles en archivos `.env` o almacenes de claves, combine las exclusiones de contenido con `.gitignore`, la protección de push de GitHub y gestores de secretos para que los datos sensibles nunca entren en el control de versiones.

## Errores comunes

- **Crear un archivo `.copilotignore` esperando aplicación por parte de GitHub**: La exclusión de contenido de GitHub Copilot se configura en los ajustes de repositorio, organización o empresa de GitHub, no mediante un archivo improvisado `.copilotignore`.
- **Intentar configurar exclusiones de repositorio en un repositorio personal**: La exclusión de contenido a nivel de repositorio solo funciona en repositorios propiedad de una organización con Copilot habilitado.
- **Asumir que los archivos excluidos bloquean servidores MCP de terceros**: Las herramientas MCP de terceros se ejecutan fuera de las garantías de exclusión de contenido de GitHub; restrinja los registros y servidores MCP por separado.
- **Dejar secretos en un archivo excluido en disco mientras se ejecutan agentes con acceso amplio al shell**: Un comando de shell ejecutado por un agente podría inspeccionar directorios locales indirectamente salvo que esté aislado o fuera del espacio de trabajo.
- **Olvidar que los servidores de lenguaje del IDE siguen analizando archivos excluidos**: Las definiciones de tipos y los metadatos al pasar el cursor de un archivo excluido pueden filtrarse indirectamente cuando son referenciados por archivos no excluidos.

## Enfoque del examen

- Sepa que la exclusión de contenido requiere Copilot Business o Copilot Enterprise y se configura en los ajustes de GitHub usando patrones `fnmatch` sin distinción entre mayúsculas y minúsculas.
- Distinga las exclusiones a nivel de repositorio (repositorios propiedad de la org, todos los usuarios de Copilot en ese repo) de las exclusiones a nivel de organización (todos los titulares de puestos de Copilot asignados por la org, no anulables por administradores de repositorio).
- Identifique los cuatro efectos de la exclusión (sin autocompletados en línea en el archivo, excluido del contexto de otros archivos, excluido de lecturas de herramientas de chat y agentes, omitido por Copilot code review) y el indicador de barra diagonal en la barra de estado del IDE.
- Explique por qué las exclusiones de contenido no son un límite de seguridad del sistema operativo o de archivos (información indirecta de tipos/hover del IDE, servidores MCP de terceros, editores no compatibles como Vim/Neovim).

## Resumen

- Las exclusiones de contenido indican a GitHub Copilot que ignore los archivos coincidentes en sugerencias en línea, contexto entre archivos, chat, agentes y Copilot code review.
- Las reglas usan patrones de ruta `fnmatch` sin distinción de mayúsculas y minúsculas en ajustes de repositorio u organización en planes Copilot Business y Enterprise.
- Los IDE compatibles muestran una barra diagonal sobre el icono de estado de Copilot y muestran la política que rige al pasar el cursor.
- La exclusión de contenido es una salvaguarda y no un límite de seguridad; combínela con permisos de repositorio, gestores de secretos y gobernanza de MCP.
