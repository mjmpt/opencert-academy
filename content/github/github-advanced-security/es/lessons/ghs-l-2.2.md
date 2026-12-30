---
id: ghs-l-2.2
exam: github-advanced-security
lang: es
title: "Prevención de exposición de secretos con push protection y validity checks"
summary: "Bloquee credenciales codificadas antes de que lleguen a repositorios remotos mediante push protection, comprenda qué dispara bloqueos entre CLI y ediciones web, y priorice fugas activas con comprobaciones de validez de socios."
---

:::brief Rechazo de push por la tarde en la rama de lanzamiento
A las 15:10, un ingeniero de backend ejecuta `git push origin feature/webhook-sync` y GitHub rechaza el push con `GH013: Repository rule violations found` y una URL que apunta a un secreto detectado en `config/webhooks.json`. El ingeniero se plantea hacer clic en el enlace de omisión para entregar más rápido, mientras el responsable de seguridad observa dos alertas de secretos más antiguas en el mismo repositorio marcadas como `active` frente a `inactive`. Comprender con exactitud cuándo bloquea push protection, cuándo las omisiones crean alertas y qué prueban los validity checks mantiene la credencial fuera del historial de Git.
:::

## Cómo detiene fugas push protection antes de que aterricen

**Push protection** traslada la detección de secretos desde las alertas posteriores al merge hasta la prevención previa a la recepción. Cuando está habilitada en un repositorio (o habilitada a nivel de usuario para pushes hacia repositorios públicos), GitHub inspecciona cada objeto push entrante antes de actualizar las referencias de rama o etiqueta. Si un commit contiene un secreto admitido, GitHub aborta el push e imprime:

- El **tipo de secreto** (como un personal access token de GitHub, una clave de acceso de AWS o una clave de Stripe).
- El **SHA del commit**, la **ruta del archivo** y el **número de línea** exactos dentro de la carga del push.
- Instrucciones de remediación que explican cómo retirar el secreto y enmendar o hacer rebase del commit, además de una **URL única de omisión (bypass)** (regida por las reglas de omisión del repositorio o delegated bypass).

Push protection evalúa commits en tres puntos de entrada:

1. **Pushes de Git CLI o IDE** sobre HTTPS o SSH (`git push`).
2. **Ediciones en la interfaz web de GitHub**, creaciones de archivos y cargas de archivos.
3. **Commits impulsados por API** y pushes de herramientas automatizadas, salvo que el actor cuente con una exención explícita de delegated bypass.

Dado que los commits rechazados nunca actualizan referencias remotas, no se genera ninguna alerta de secret scanning cuando el desarrollador retira el token localmente y vuelve a hacer push. Quitar un token de un único commit o enmendar `HEAD` antes de hacer push elimina por completo el trabajo de rotar claves.

## Qué patrones puede bloquear push protection

No todos los patrones de secretos se ejecutan por defecto en push protection. Como bloquear un push interrumpe de inmediato al desarrollador, GitHub limita push protection a patrones de alta precisión y baja tasa de falsos positivos, o a patrones incluidos explícitamente en modo bloqueo:

| Control | Momento | Tipos de secretos evaluados | Acción al coincidir un secreto |
|---|---|---|---|
| **Push protection (patrones de socios)** | Pre-recepción (antes de completar el push) | Tokens de socios compatibles en el programa de socios de GitHub | Bloquea el push; el usuario debe retirar el secreto o solicitar o ejecutar una omisión |
| **Push protection (patrones genéricos)** | Pre-recepción (cuando el análisis genérico y push protection están habilitados) | Secretos estructurados no de proveedor (claves privadas, cadenas de conexión a BD) | Bloquea el push cuando está habilitado en la configuración del repositorio o de la organización |
| **Push protection (patrones personalizados)** | Pre-recepción (solo si se habilita explícitamente por patrón personalizado) | Reglas regex de organización, repositorio o empresa | Solo alertas por defecto; bloquea el push una vez que el autor promueve el patrón a push protection |
| **Secret scanning histórico** | Asíncrono (post-push o reanálisis) | Todos los patrones habilitados de socios, genéricos, IA y personalizados | Genera alerta abierta en la pestaña Security; no revierte el push |
| **Validity checks** | Comprobación bajo demanda o automática de socio | Tokens de socios compatibles (p. ej., GitHub, AWS, Azure, Slack, Google) | Consulta la API del socio para informar estado `active`, `inactive` o `unknown` |

:::exam-lens Qué ocurre con commits que no son HEAD en un push de varios commits
Suponga que un desarrollador confirma una clave secreta de Stripe en el commit `A`, advierte el error, borra la clave en el commit `B` y luego ejecuta `git push` enviando tanto `A` como `B` juntos. Push protection analiza **cada commit del push**, no solo el árbol final en `B`. GitHub bloquea todo el push porque el commit `A` entraría al historial de Git del repositorio. El desarrollador debe hacer squash o rebase interactivo (`git rebase -i`) para eliminar el secreto del commit `A` antes de hacer push.
:::

## Uso de validity checks para agilizar el triaje

Cuando el análisis histórico de secret scanning descubre docenas de alertas, los equipos tienen dificultades para distinguir credenciales de producción vivas de claves rotadas tres años atrás. Los **validity checks** resuelven este problema de priorización verificando si una credencial de socio detectada sigue vigente contra el endpoint de validación del proveedor emisor sin que los desarrolladores prueben credenciales manualmente en scripts de producción.

GitHub informa tres estados de validez en alertas de secretos compatibles:

- **`active`**: El proveedor confirmó que la credencial es válida y utilizable actualmente. Trate las alertas `active` como incidentes P0 o P1 inmediatos que exigen revocación de clave e inspección de registros de acceso.
- **`inactive`**: El proveedor confirmó que la credencial fue revocada, expiró o está deshabilitada. Aunque igualmente debe documentar y cerrar la alerta (por lo general como `revoked` tras confirmar que ninguna clave de reemplazo comparte el mismo patrón), las claves inactivas no presentan riesgo de explotación activa.
- **`unknown`**: GitHub no pudo verificar la validez, ya sea porque el socio aún no participa en validity checks, porque el patrón es genérico o personalizado sin endpoint de validación o por un error transitorio del proveedor.

Los administradores pueden habilitar **comprobaciones automáticas de validez** a nivel de repositorio u organización (para que GitHub verifique los tokens compatibles automáticamente al detectarlos) y también hacer clic en **Check validity** (o llamar a la API REST) para revalidar bajo demanda tras rotar un secreto en el proveedor de nube.

:::warning Confiar en `unknown` como seguro u omitir push protection a la ligera
Un estado de validez `unknown` nunca significa que un secreto sea inofensivo; los tokens internos personalizados y las contraseñas genéricas de bases de datos siempre muestran `unknown` porque GitHub carece de un endpoint externo para verificarlos. Del mismo modo, si un desarrollador omite push protection usando **"It's used in tests"** o **"I'll fix it later"**, GitHub deja pasar el push **y crea de inmediato una alerta** (o registra el evento de omisión en Security Overview y el registro de auditoría) para que los equipos de seguridad mantengan visibilidad.
:::

## Corrección limpia de un push bloqueado y consulta de validez por CLI

Cuando push protection bloquea un push local, nunca use una omisión solo para ahorrar dos minutos. En su lugar, retire la credencial de los commits afectados, mueva el valor a una variable de entorno o a un secreto de GitHub Actions y vuelva a hacer push. La secuencia de terminal siguiente muestra un bloqueo real `GH013`, la limpieza de historial en el commit no enviado y la consulta de validez de alertas mediante `gh api`:

```text
remote: error: GH013: Repository rule violations found for refs/heads/feature/webhook-sync.
remote: Review all findings at https://github.com/octo-fintech/billing/security/secret-scanning/unblock-secret/...
remote:
remote:       [GitHub Personal Access Token]
remote:        locations:
remote:          - commit: 9f4c21a8e7b1d302...
remote:            path: config/webhooks.json:14
```

Para remediar localmente antes de que el secreto llegue a GitHub:

```bash
# 1. Remove the secret from config/webhooks.json (use env var reference instead)
# 2. If the secret was in the latest unpushed commit, amend it; if earlier, rebase interactively
git add config/webhooks.json
git commit --amend --no-edit
git push origin feature/webhook-sync

# 3. After enabling validity checks, list all open alerts that are confirmed active
gh api "repos/octo-fintech/billing/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, type: .secret_type_display_name, validity: .validity, created: .created_at}'

# 4. Trigger an on-demand validity check via API after rotating a specific alert's token
gh api --method POST repos/octo-fintech/billing/secret-scanning/alerts/18/check-validity
```

Tenga en cuenta que `git commit --amend` funciona solo cuando el secreto reside en el commit más reciente aún no enviado. Si el secreto apareció dos commits atrás dentro de una serie no enviada de tres commits, `git rebase -i origin/main` le permite editar (`edit`) ese commit concreto, quitar el secreto y reproducir los commits restantes limpiamente.

:::predict Prediga antes de comprobar: push protection bloquea un push que contiene un secreto en `tests/mock_auth.py`. El desarrollador abre la URL de omisión y elige **It's used in tests**. ¿Crea GitHub una alerta de secret scanning o la suprime?
GitHub **crea una alerta de secret scanning** (cerrada/resuelta o rastreada según el motivo de omisión y los ajustes del repositorio) y registra la omisión en el **registro de auditoría** y en las métricas de omisión de Security Overview. Elegir **"I'll fix it later"** abre de inmediato una alerta de secret scanning en estado **open** para que los revisores de seguridad puedan hacer seguimiento de la remediación. Solo retirar el secreto antes de hacer push evita crear un registro de secreto en el historial de Git.
:::

## Cierre del incidente de push de la tarde

De vuelta en `feature/webhook-sync`, el ingeniero de backend **no** debe hacer clic en el enlace de omisión para un token real de webhook:

- **Enmendar o hacer rebase localmente**: Retirar el token de `config/webhooks.json`, sustituirlo por una variable de entorno en tiempo de ejecución, enmendar el commit `9f4c21a8e7b1d302` y hacer push limpiamente. Ninguna credencial llega a GitHub, por lo que no hace falta rotación.
- **Clasificar las dos alertas existentes por validez**: Ejecutar un validity check bajo demanda o automático sobre las alertas más antiguas del repositorio. Revocar de inmediato la credencial `active` en su proveedor, verificar que la alerta `inactive` ya fue deshabilitada y resolver ambas alertas con motivos de cierre precisos.
