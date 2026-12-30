---
id: ghs-l-2.4b
exam: github-advanced-security
lang: es
title: "Creación, prueba y gestión de patrones personalizados de secretos"
summary: "Construya patrones regex personalizados de alta precisión para tokens propietarios, refine la exactitud con contexto before/after y requisitos adicionales de coincidencia, valide mediante simulacros (dry runs) y promueva patrones a push protection."
---

:::brief Fuga de token interno de facturación omitida por detectores de socios
Su equipo de plataforma emite tokens de servicio internos con el formato `OCTO_LIVE_` seguido de 32 caracteres hexadecimales (por ejemplo, `OCTO_LIVE_9a4f...`). Como estos tokens son propietarios de su empresa y no los emite un proveedor de nube externo del programa de socios de GitHub, los patrones estándar de socios no los reconocen. La semana pasada un desarrollador pegó uno en un script compartido de despliegue, y un primer intento de regex (`[A-Za-z0-9_]{42}`) generó 1,800 falsos positivos en nombres de funciones y hashes de commits.
:::

## Niveles de alcance para patrones personalizados de secretos

Los patrones personalizados amplían Secret Protection hacia credenciales propietarias, claves internas de firma y cadenas de entorno propias. Puede definir patrones personalizados en tres niveles jerárquicos distintos (disponible en repositorios con **GitHub Secret Protection** habilitado):

- **Nivel de repositorio**: Creados por administradores de repositorio en **Settings** -> **Advanced Security** -> **Secret Protection** -> **Custom patterns**. Aplican estrictamente a ese único repositorio.
- **Nivel de organización**: Creados por Organization Owners o Security Managers en **Settings** -> **Advanced Security** -> **Global settings** (o **Custom patterns**) de la organización. Evalúan en todos los repositorios con Secret Protection de la organización.
- **Nivel de empresa**: Creados por Enterprise Administrators en las políticas empresariales de **Code security** / **Secret Protection**, imponiendo una detección uniforme en todas las organizaciones de la empresa.

Mantenga limpios los alcances de los patrones: defina tokens corporativos como `OCTO_LIVE_` una sola vez a nivel de **organización** o **empresa** en lugar de duplicar la regex en 120 repositorios. Reserve los patrones a nivel de repositorio para secretos heredados de una sola aplicación que generarían ruido en otros lugares.

## Anatomía de un patrón personalizado de alta precisión

Una expresión regular ingenua que busca cadenas alfanuméricas arbitrarias inunda a los equipos con alertas falsas. GitHub estructura los patrones personalizados en cuatro campos de coincidencia distintos para anclar el contexto y filtrar valores de marcador de posición sin escribir expresiones monolíticas frágiles:

| Campo del patrón | Propósito | Ejemplo para el token interno `OCTO_LIVE_` |
|---|---|---|
| **Pattern name** | Etiqueta legible mostrada en alertas, bloqueos `GH013` y salida de API | `Octo Internal Live Service Token` |
| **Secret format** | Expresión regular que coincide con el valor del secreto en sí | `OCTO_LIVE_[0-9a-f]{32}` |
| **Before secret** | Regex que coincide con el texto requerido justo antes del secreto (por defecto `\A\|[^A-Za-z0-9_]`) | `(?:OCTO_TOKEN\|api_key)\s*[:=]\s*["']?` |
| **After secret** | Regex que coincide con el texto requerido justo después del secreto (por defecto `\z\|[^A-Za-z0-9_]`) | `["']?(?:\s\|$\|;)` |
| **Additional match requirements** | Expresiones secundarias **Must match** o **Must not match** evaluadas contra el secreto candidato | Must not match: `^OCTO_LIVE_(?:0{32}\|deadbeef)` |

Separar **Before secret** y **After secret** de **Secret format** garantiza que el resaltado de la alerta y la coincidencia de línea de push protection aíslen con limpieza la credencial en sí. Usar **Additional match requirements** (`Must match` / `Must not match`) descarta cadenas predecibles de marcador de posición como `OCTO_LIVE_00000000000000000000000000000000` o ejemplos documentales como `OCTO_LIVE_example...` sin complicar la expresión principal.

:::exam-lens Cuantificadores acotados y seguridad de expresiones regulares
GitHub evalúa patrones personalizados con un motor regex lineal de alto rendimiento (estilo Hyperscan/RE2) sobre historiales completos de repositorios. Las repeticiones no acotadas (`.*` o `.+` dentro de formatos de secreto), lookaheads/lookbehinds arbitrarios o cuantificadores anidados ambiguos como `(a+)+` son rechazados o fallan la validación. Use siempre **cuantificadores acotados** (como `{32}` o `{16,64}`), clases explícitas de caracteres (`[0-9a-f]` en lugar de `.`) y grupos simples sin retroceso (backtracking).
:::

## Pruebas con dry runs y generación de regex con Copilot

Antes de publicar un patrón personalizado para generar alertas reales o bloquear pushes en toda una organización, ejecute un **dry run** (simulacro):

1. **Redacte la regex (opcionalmente con Copilot)**: En el formulario de Custom Patterns de GitHub, puede describir el formato del secreto en texto claro y aportar ejemplos de coincidencia para que Copilot genere una expresión regular inicial, revisando y ajustando después las clases de caracteres por su cuenta.
2. **Seleccione repositorios de prueba representativos**: Elija de 3 a 10 repositorios (incluyendo un monorrepositorio con alto tráfico, un repo con muchas pruebas y el repositorio del servicio que usa el token) y pulse **Save and dry run**.
3. **Inspeccione las coincidencias del dry run**: Los dry runs analizan commits históricos **sin crear alertas visibles ni notificar a los desarrolladores**. Revise las muestras devueltas: si ve UUID, hashes de compilación o marcadores de pruebas unitarias, ajuste **Before secret** o añada un filtro **Must not match** y vuelva a ejecutar el dry run.
4. **Publique primero solo en modo alertas y luego active push protection**: Cuando la precisión del dry run sea limpia, publique el patrón. Déjelo recopilar alertas unos días; si no aparecen falsos positivos ruidosos, habilite **Push protection** sobre ese patrón personalizado para que los commits futuros que contengan tokens `OCTO_LIVE_` se bloqueen antes de entrar.

:::warning Activar push protection en un patrón personalizado sin probar
Activar push protection de inmediato en un patrón personalizado nuevo y amplio puede detener los pushes de todos los desarrolladores de la organización cuando un fragmento de documentación o un hash coincide por accidente. Verifique siempre las tasas de falsos positivos mediante **dry run** primero, publique en modo alertas para confirmar la señal real y solo entonces incluya el patrón en push protection.
:::

## Laboratorio de código: creación de una especificación limpia de patrón personalizado

Complete la especificación YAML ilustrativa de patrón personalizado siguiente para el token interno `OCTO_LIVE_` de modo que use coincidencia hexadecimal acotada exacta, exija un prefijo realista de asignación, rechace tokens ficticios de solo ceros y active la validación con dry run antes de push protection.

```oca-lab
{
  "id": "ghs-l-2-4b-custom-pattern",
  "type": "code",
  "lang": "yaml",
  "file": "custom-pattern-spec.yaml",
  "title": "Diseñar un patrón personalizado de secretos en GitHub de alta precisión",
  "prompt": "Actualice custom-pattern-spec.yaml para coincidir con OCTO_LIVE_ seguido exactamente de 32 dígitos hexadecimales en minúscula, establezca before_secret para exigir una clave de asignación, excluya marcadores de solo ceros en must_not_match y establezca dry_run: true.",
  "trademark": "Especificación ilustrativa de patrón personalizado que modela los campos de GitHub Secret Protection. GitHub es una marca comercial de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "starter": "name: Octo Internal Live Service Token\nscope: organization\nsecret_format: TODO_REGEX\nbefore_secret: TODO_BEFORE\nafter_secret: \"[\\\"']?(?:\\\\s|$)\"\nadditional_match_requirements:\n  must_not_match: \"TODO_PLACEHOLDER\"\ndry_run: false\npush_protection: false\n",
  "hint": "Establezca secret_format en OCTO_LIVE_[0-9a-f]{32}, before_secret en (?:OCTO_TOKEN|api_key)\\s*[:=]\\s*[\"']?, must_not_match en ^OCTO_LIVE_0{32}$ y dry_run: true.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplace cada marcador TODO por un valor regex o booleano concreto."
    },
    {
      "match": "\\.\\*",
      "why": "Evite comodines .* sin acotar en secret_format; use una clase explícita de caracteres y el cuantificador {32}."
    }
  ],
  "tests": [
    {
      "name": "Usa secret_format hexadecimal en minúscula acotado a 32 caracteres",
      "mustMatch": "^secret_format: +[\"']?OCTO_LIVE_\\[0-9a-f\\]\\{32\\}[\"']? *\\r?$",
      "okMsg": "secret_format coincide con OCTO_LIVE_ más 32 caracteres hexadecimales en minúscula.",
      "failMsg": "Establezca secret_format: OCTO_LIVE_[0-9a-f]{32}"
    },
    {
      "name": "Ancla before_secret al contexto de asignación",
      "mustMatch": "^before_secret: +.*(?:OCTO_TOKEN|api_key).*[:=].*\\r?$",
      "okMsg": "before_secret reduce falsos positivos comprobando el contexto de asignación.",
      "failMsg": "Establezca before_secret para coincidir con OCTO_TOKEN o api_key seguido de : o =."
    },
    {
      "name": "Excluye tokens ficticios de solo ceros en must_not_match",
      "mustMatch": "^ {2}must_not_match: +[\"']?\\^?OCTO_LIVE_0\\{32\\}\\$?[\"']? *\\r?$",
      "okMsg": "must_not_match filtra los tokens ficticios de solo ceros.",
      "failMsg": "Establezca must_not_match en ^OCTO_LIVE_0{32}$."
    },
    {
      "name": "Habilita dry_run antes de activar push protection",
      "mustMatch": "^dry_run: +true *\\r?$",
      "okMsg": "dry_run está habilitado para poder revisar coincidencias históricas antes de emitir alertas.",
      "failMsg": "Establezca dry_run: true para validar primero contra repositorios de muestra."
    }
  ]
}
```

## Automatización de la inspección de patrones personalizados por API REST

Los administradores de organización pueden listar, inspeccionar y gestionar patrones personalizados a nivel de organización programáticamente usando `gh api`:

```bash
# List custom secret patterns defined for an organization
gh api orgs/octo-platform/secret-scanning/custom-patterns \
  --jq '.[] | {id: .id, name: .name, version: .version, push_protection_enabled: .push_protection_enabled}'

# Inspect a specific custom pattern definition and its match rules
gh api orgs/octo-platform/secret-scanning/custom-patterns/42 \
  --jq '{name: .name, secret_format: .secret_format, before_secret: .before_secret, push_protection_enabled: .push_protection_enabled}'
```

Rastrear `.version` y `.push_protection_enabled` en la automatización asegura que los equipos de seguridad sepan qué patrones están bloqueando pushes activamente frente a los que operan solo en modo alertas.

## Validación de la calidad de patrones personalizados entre repositorios

Trate los patrones personalizados de secretos como reglas de firewall en producción: pruebe la especificidad, mida el volumen de coincidencias y retire de forma limpia las expresiones reemplazadas. Antes de publicar una regla a nivel de organización o empresa, verifique tres comprobaciones en su muestra de pruebas. Primero, confirme que la expresión regular no pueda provocar retroceso catastrófico (ReDoS) sustituyendo cuantificadores no acotados como `.*` por clases de caracteres acotadas y longitudes explícitas. Segundo, pruebe al menos cinco cadenas positivas realistas junto con cinco casos negativos de aspecto similar (hashes de commits, UUID, líneas de registro enmascaradas y marcadores de documentación) para que las reglas `before_secret` y `must_not_match` mantengan el ruido cerca de cero. Tercero, registre un equipo propietario interno y una URL al manual de rotación para cada patrón personalizado, de modo que los desarrolladores que encuentren un bloqueo de push protection sepan de inmediato cómo revocar y reemplazar una credencial interna expuesta en lugar de intentar adivinar una excepción.

:::predict Prediga antes de comprobar: define un patrón personalizado de organización para `OCTO_LIVE_[0-9a-f]{32}` y lo publica tras un dry run limpio, sin activar el interruptor de push protection en ese patrón personalizado. Un desarrollador confirma un token coincidente en una rama nueva y ejecuta `git push`. ¿Qué ocurre?
El push **tiene éxito** porque push protection aún no está activada en ese patrón personalizado, y GitHub genera una **alerta de secret scanning** de forma asíncrona en la pestaña Security del repositorio. Para detener futuros commits que contengan tokens `OCTO_LIVE_` antes de que lleguen al repositorio, abra los ajustes del patrón personalizado y active **Push protection** para ese patrón.
:::

## Corrección de la brecha del token interno de facturación

Aplicar las buenas prácticas de patrones personalizados elimina tanto la fuga omitida como los 1,800 falsos positivos:

- **Sustituir la regex genérica por `OCTO_LIVE_[0-9a-f]{32}`** a nivel de **organización** para que todos los repositorios de servicio compartan una regla autorizada única.
- **Añadir contexto `before_secret` y `after_secret`** y una regla **`must_not_match`** para ceros ficticios (`^OCTO_LIVE_0{32}$`) y prefijos de prueba conocidos.
- **Validar con un dry run** en repositorios representativos, publicar primero en modo alertas para auditar fugas existentes, rotar cualquier token expuesto y después promover el patrón a **push protection**.
