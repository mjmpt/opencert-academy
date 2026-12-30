---
id: ghs-l-2.3
exam: github-advanced-security
lang: es
title: "Ciclo de vida, remediación y flujos de descarte de alertas de Secret Protection"
summary: "Ejecute la respuesta a incidentes de secretos de extremo a extremo desde la revocación de credenciales hasta la limpieza del historial de Git, elija motivos precisos de resolución de alertas e impulse el cierre del backlog con Security campaigns."
---

:::brief Escalado de fuga de credenciales del lunes por la mañana
Un ingeniero de operaciones de seguridad descubre dos alertas abiertas de secret scanning en un repositorio compartido de analítica. La alerta #41 señala una clave de acceso de AWS IAM en estado `active` confirmada hace cuatro meses en `main` y presente todavía en tres ramas de lanzamiento. La alerta #42 señala un secreto cliente de OAuth de muestra dentro de `tests/fixtures/oauth_sample.json`. El líder de ingeniería pregunta si borrar ambos archivos en una nueva pull request limpiará automáticamente ambas alertas y cumplirá los requisitos de auditoría.
:::

## Por qué la remediación de secretos empieza con la revocación, no con commits de Git

Una vez que un secreto entra a un repositorio remoto de Git, borrar la línea en un commit posterior **no** neutraliza la fuga. Cualquier persona con acceso de lectura al repositorio (o cualquier runner de CI, fork, réplica o clon local de desarrollador que haya descargado la rama) ya posee el objeto de commit que contiene la credencial en texto claro. Incluso reescribir el historial de Git con `git filter-repo` no puede borrar copias ya clonadas en estaciones de trabajo ni capturadas en cachés de pull requests.

Por lo tanto, la respuesta ante incidentes de Secret Protection sigue una secuencia operativa estricta:

1. **Confirmar validez e inspeccionar todas las ubicaciones**: Abra la alerta para verificar su **estado de validez** (`active`, `inactive` o `unknown`) y expanda **locations** para ver cada SHA de commit, rama, issue, pull request o página wiki que contiene la credencial.
2. **Revocar y rotar primero en el proveedor emisor**: Desactive o elimine la clave comprometida en AWS IAM, Azure, GitHub, Stripe o el servidor de autenticación interno, y emita una credencial de reemplazo almacenada en un gestor de secretos o en **GitHub Actions secrets**.
3. **Auditar registros de acceso del proveedor**: Compruebe si la credencial filtrada se usó desde direcciones IP o agentes de usuario inesperados durante la ventana de exposición.
4. **Retirar del código actual y opcionalmente purgar el historial de Git**: Elimine cualquier referencia restante de las ramas activas. Si el cumplimiento o la política de la empresa exige retirar el objeto del historial del repositorio, ejecute `git filter-repo` y haga force-push de las ramas reescritas, coordine después que el equipo vuelva a clonar y contacte al soporte de GitHub si deben limpiarse referencias cacheadas de pull requests.
5. **Resolver la alerta en GitHub con el motivo preciso**: Actualice el estado de la alerta a `resolved` con el motivo de resolución correspondiente (`revoked`, `false_positive`, `wont_fix` o `used_in_tests`).

## Elección del estado de resolución y motivo de descarte correctos

GitHub rastrea dos estados para las alertas de Secret Protection: **`open`** y **`resolved`**. A diferencia de las alertas de Dependabot o code scanning, las alertas de Secret Protection nunca pasan a `fixed` automáticamente cuando cambia el código en `main`. Cada alerta resuelta lleva uno de cuatro motivos de resolución, registrados de forma permanente en la línea de tiempo del repositorio y en el registro de auditoría de la organización:

| Motivo de resolución | Significado y caso de uso legítimo | Seguimiento operativo y de auditoría |
|---|---|---|
| **`revoked`** | El secreto era real y ha sido desactivado o rotado en el proveedor emisor | Verifique que la validez muestre `inactive` (cuando sea compatible) y confirme la revisión de logs |
| **`used_in_tests`** | La cadena detectada es un simulacro sintético, credencial ficticia o fixture solo para pruebas sin acceso a entornos reales | Asegúrese de que el fixture use valores claramente no productivos; evalúe excluir la carpeta de fixtures mediante `secret_scanning.yml` |
| **`false_positive`** | La cadena coincidió por casualidad con un patrón regex (como un hash, UUID o ejemplo documental) y no es un secreto | Informe a los responsables de patrones para refinar patrones personalizados o exclusiones |
| **`wont_fix`** | La organización acepta el riesgo o no puede rotar un identificador estático heredado | Exige aprobación documentada de excepción; evite usarlo para credenciales activas |

:::exam-lens Comportamiento de reapertura y gobernanza de descarte
En GH-500, recuerde dos matices sobre las alertas resueltas. Primero, si una organización habilita **alert dismissal requests** o restringe el descarte mediante permisos granulares (`Dismiss secret scanning alerts`), los desarrolladores habituales no pueden cerrar alertas de forma unilateral; deben enviar una solicitud de descarte para revisión por parte de un security manager o aprobador designado. Segundo, si alguien resuelve una alerta de manera prematura y exactamente el mismo secreto vuelve a enviarse en un **nuevo** commit o ubicación sin estar excluido, los equipos pueden reabrir la alerta o revisar las nuevas ubicaciones registradas según la configuración, mientras las alertas `revoked` existentes permanecen auditables en Security Overview.
:::

## Coordinación de reducción de backlog con Security campaigns

Cuando una gran organización habilita Secret Protection en cientos de repositorios existentes, los equipos suelen encontrarse con una acumulación inicial de cientos de alertas históricas. Corregir alertas repositorio por repositorio usando hojas de cálculo es lento y difícil de rastrear. Las **Security campaigns** permiten a los security managers agrupar alertas relacionadas (ya sean alertas de code scanning o de secret scanning) en una iniciativa de remediación enfocada con una fecha límite clara:

- **Enfoque de campaña**: Las campañas de seguridad separan las **campañas de código** (agrupando alertas de CodeQL por regla o severidad) de las **campañas de secretos** (agrupando alertas de secret scanning para rotar credenciales expuestas dentro del SLA).
- **Visibilidad para desarrolladores**: Crear una campaña notifica a los responsables del repositorio y muestra el banner de la campaña directamente dentro de la pestaña **Security** del repositorio y las vistas de alertas, reflejando el progreso hacia la fecha límite.
- **Límites de rol**: Los organization owners y **security managers** crean y gestionan campañas entre repositorios, mientras que los equipos de cada repositorio ejecutan las correcciones y cierran o envían solicitudes de resolución para las alertas asignadas.

:::warning Nunca reescriba el historial de Git antes de rotar
Ejecutar `git filter-repo` y hacer force-push antes de revocar la clave en el proveedor desperdicia minutos críticos de respuesta mientras la clave filtrada sigue siendo utilizable, y corre el riesgo de romper pull requests abiertas entre clones distribuidos mientras un atacante aún puede autenticarse con el token antiguo. Siempre **revoque primero**, verifique la continuidad del servicio con la credencial nueva y solo después limpie el historial de Git si es necesario.
:::

## Gestión de alertas de secretos mediante GitHub CLI

Las canalizaciones de automatización de seguridad inspeccionan detalles de alertas, verifican su validez y cierran alertas programáticamente una vez que finaliza el flujo de rotación de credenciales:

```bash
# Inspect details of alert #41 including secret type, validity, and resolution state
gh api repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  --jq '{number: .number, state: .state, validity: .validity, type: .secret_type, push_protection_bypassed: .push_protection_bypassed}'

# Resolve alert #41 as revoked after AWS IAM key deactivation
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  -f state=resolved \
  -f resolution=revoked \
  -f 'resolution_comment=IAM access key deactivated in AWS account 111122223333; CloudTrail verified clean.'

# Resolve alert #42 as used_in_tests for synthetic OAuth fixture
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/42 \
  -f state=resolved \
  -f resolution=used_in_tests \
  -f 'resolution_comment=Verified synthetic fixture in tests/fixtures/oauth_sample.json; never issued in IdP.'
```

Observe el campo `resolution_comment`: añadir identificadores de ticket, notas de verificación de cuentas en la nube o marcas de tiempo de rotación crea evidencia clara para los auditores de SOC 2 e ISO 27001 que inspeccionan alertas cerradas.

:::predict Prediga antes de comprobar: un desarrollador cierra la Alerta #41 (clave de AWS IAM `active`) en GitHub como `revoked` desde la interfaz web, pero olvida desactivar la clave en AWS IAM. Si vuelven a ejecutarse los validity checks automáticos o un responsable pulsa **Check validity**, ¿qué informará GitHub?
GitHub consulta el endpoint de validación de socio de AWS y sigue informando **`active`** porque marcar una alerta como `revoked` en GitHub **no** revoca la credencial dentro de AWS IAM (salvo que el proveedor revoque automáticamente credenciales filtradas en repositorios públicos mediante notificación de socio). El equipo debe desactivar la clave directamente dentro de AWS.
:::

## Laboratorio de decisión: triaje de alertas mixtas de secret scanning

Recorra el árbol de decisión de incidentes siguiente para gestionar tanto la Alerta #41 como la Alerta #42 en la secuencia correcta sin dejar credenciales expuestas ni clasificar mal los hallazgos.

```oca-lab
{
  "id": "ghs-l-2-3-secret-incident",
  "type": "branch",
  "title": "Triaje de respuesta a incidentes de secret scanning",
  "prompt": "Decida la secuencia adecuada de respuesta para una clave activa de AWS en el historial de Git y un secreto sintético de OAuth en fixtures de pruebas.",
  "trademark": "Flujo ilustrativo de respuesta a incidentes basado en la documentación de GitHub. GitHub es una marca comercial de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "start": "alert-41-first",
  "nodes": {
    "alert-41-first": {
      "prompt": "La alerta #41 informa una clave de AWS IAM activa confirmada hace cuatro meses en tres ramas. ¿Cuál es su PRIMERA acción?",
      "choices": [
        {
          "label": "Ejecutar git filter-repo para purgar el commit de main y tres ramas de lanzamiento antes de tocar AWS IAM.",
          "verdict": "avoid",
          "outcome": "La credencial activa sigue siendo explotable durante la reescritura del historial",
          "explain": "Pueden existir copias en clones o cachés, y reescribir el historial lleva tiempo mientras la clave sigue siendo válida en AWS."
        },
        {
          "label": "Desactivar y rotar la clave en AWS IAM, inspeccionar registros de CloudTrail, luego retirar referencias y resolver la Alerta #41 como revoked.",
          "verdict": "best",
          "outcome": "Exposición neutralizada de inmediato",
          "explain": "Revocar en el proveedor corta el acceso no autorizado al instante; después se limpia código o historial y se cierra la alerta como revoked.",
          "next": "alert-42-next"
        }
      ]
    },
    "alert-42-next": {
      "prompt": "La alerta #42 señala un secreto ficticio de OAuth en tests/fixtures/oauth_sample.json que no tiene correspondencia en ningún proveedor de identidad. ¿Cómo debe tratar la Alerta #42?",
      "choices": [
        {
          "label": "Verificar que es estrictamente sintético, resolver la Alerta #42 como used_in_tests con un comentario y evaluar excluir tests/fixtures/ en .github/secret_scanning.yml si los fixtures se repiten.",
          "verdict": "best",
          "outcome": "Clasificación precisa y reducción de ruido",
          "explain": "Resolver como used_in_tests preserva la exactitud de auditoría, y secret_scanning.yml evita ruido repetido en rutas aprobadas de fixtures ficticios."
        },
        {
          "label": "Cerrar la alerta como false_positive para que el contador del panel de seguridad baje a cero.",
          "verdict": "avoid",
          "outcome": "Registro de auditoría inexacto",
          "explain": "El patrón coincidió con una credencial de prueba con formato válido en lugar de una cadena que no es un secreto; used_in_tests es el motivo de resolución preciso."
        }
      ]
    }
  }
}
```

## Resolución del escalado del lunes

Para responder con claridad al líder de ingeniería:

- **Borrar archivos en una nueva PR no cierra la Alerta #41 ni la Alerta #42**: GitHub mantiene abiertas las alertas de secret scanning porque los commits históricos aún conservan los valores.
- **Alerta #41 (clave de AWS `active`)**: Rote y desactive primero la clave dentro de AWS IAM, revise los registros de CloudTrail, reemplace el secreto por una variable de entorno o secreto de Actions, limpie el historial de Git si la política de la empresa lo exige y resuelva la alerta como **`revoked`**.
- **Alerta #42 (fixture de prueba)**: Confirme que el valor es estrictamente sintético, resuelva la alerta como **`used_in_tests`** y excluya `tests/fixtures/**` mediante `.github/secret_scanning.yml` si los equipos mantienen allí intencionadamente fixtures de prueba sin validez real.
