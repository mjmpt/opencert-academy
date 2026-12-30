---
id: ghs-l-4.3
exam: github-advanced-security
lang: es
title: "Analizar resultados de code scanning, rutas de flujo de datos, ciclo de vida de alertas y Autofix"
summary: "Interpreta rutas de flujo de datos de CodeQL y clasificaciones de gravedad, gestiona estados del ciclo de vida de alertas y descartes en pull requests, y aplica Copilot Autofix de forma segura."
---

:::brief Clasificación en pull request durante una congelación de lanzamiento
Un equipo SaaS abre un pull request refactorizando un endpoint de descarga de archivos en Node.js dos horas antes del corte de una versión. La comprobación **Code scanning results / CodeQL** falla con una alerta de Path Injection de gravedad High (`js/path-injection`), además de una alerta ReDoS de gravedad Medium (`js/polynomial-redos`). El desarrollador cree que la ruta de archivo es segura porque una función auxiliar interna valida la extensión del archivo y quiere descartar la alerta para desbloquear la fusión. Revisar la traza completa de flujo de datos y la sugerencia de Autofix revela por qué la comprobación detectó una evasión real.
:::

## Interpretar metadatos de alertas, gravedad y categorías

Cada alerta de code scanning en la pestaña **Security > Code scanning** (o en línea en un pull request) agrupa metadatos de regla, contexto de ubicación y calificaciones de gravedad para que los revisores puedan evaluar el impacto sin abrir un IDE.

Cada alerta muestra:

- **Nombre e ID de regla**: Por ejemplo, `Uncontrolled data used in path expression` (`js/path-injection`), vinculado a etiquetas CWE como `CWE-22` o `CWE-73`.
- **Gravedad de alerta y puntuación `security-severity`**: Las consultas de seguridad de CodeQL incluyen una puntuación numérica `security-severity` derivada de CVSS (`0.1` a `10.0`) que se asigna a **Critical** (`9.0` a `10.0`), **High** (`7.0` a `8.9`), **Medium** (`4.0` a `6.9`) y **Low** (`0.1` a `3.9`). Las consultas de calidad de código no relacionadas con seguridad (de `security-and-quality`) se asignan a niveles de problema de workflow (**Error**, **Warning**, **Note**) en lugar de gravedades de seguridad CVSS.
- **Categoría y herramienta**: Identifica qué analizador y qué `category` de workflow (por ejemplo, `CodeQL /language:javascript-typescript` o `Trivy`) notificó el hallazgo, junto con la rama donde la alerta está activa.

Cuando están activas las **reglas de protección de análisis de código (code scanning protection rulesets)** o la configuración de rama del repositorio, las alertas que alcanzan el umbral configurado (como **Security alerts: High or higher** o **All alerts**) hacen que la comprobación `Code scanning results` del pull request falle y bloquee la fusión hasta corregirse o descartarse formalmente.

## Rastrar información del análisis de flujo de datos

La vista de diagnóstico más valiosa de CodeQL es **Show paths** en alertas de seguimiento de contaminación (taint tracking). En lugar de mostrar solo la línea donde se ejecuta una función peligrosa, CodeQL renderiza un **grafo de flujo de datos** paso a paso a través de archivos y funciones auxiliares:

1. **Fuente (Source)**: Donde la entrada no confiable entra en la aplicación, como `req.query.reportId` en un controlador de ruta Express.
2. **Pasos intermedios (propagadores)**: Asignaciones de variables, envolturas de propiedades de objetos, interpolaciones de cadenas o valores de retorno auxiliares que transportan la contaminación entre módulos sin neutralizarla.
3. **Sumidero (Sink)**: La API sensible donde los datos contaminados desencadenan un exploit, como `res.sendFile(fullPath)` o `fs.readFileSync(target)`.

```javascript
// Source: req.query.file (line 14 in routes/export.js)
function buildExportPath(fileName) {
  if (!fileName.endsWith(".csv")) {
    throw new Error("Invalid format");
  }
  // Propagator: path.join resolves "../" segments without confining to baseDir
  return path.join("/srv/exports", fileName);
}

// Sink: res.sendFile receives "../../etc/passwd?.csv" or "../../secrets.csv"
app.get("/download", (req, res) => {
  const safeName = buildExportPath(req.query.file);
  res.sendFile(safeName);
});
```

En el escenario de congelación de lanzamiento, hacer clic en **Show paths** muestra de inmediato por qué la comprobación `.endsWith(".csv")` no detuvo la alerta: un atacante que envía `../../config/keys.csv` supera la comprobación de extensión, y `path.join("/srv/exports", "../../config/keys.csv")` sale de `/srv/exports` hacia `/config/keys.csv`. Dado que CodeQL modela `path.resolve` + `startsWith(baseDir + path.sep)` (o comprobaciones de contención con `fs.realpathSync`) como **sanitizadores** reconocidos, solo agregar una comprobación canónica de prefijo rompe la ruta de contaminación y resuelve la alerta.

:::exam-lens Leer rutas de flujo de datos en la clasificación
Cuando un escenario del examen pregunta cómo puede confirmar un desarrollador si una alerta de inyección o salto de ruta de CodeQL es un verdadero positivo frente a un falso positivo a través de múltiples funciones auxiliares, la capacidad clave es inspeccionar **Show paths** (la traza de flujo de datos de fuente a sumidero). Revisar solo la línea del sumidero oculta la validación previa o la falta de sanitización.
:::

## Ciclo de vida de alertas, estados y descarte responsable

GitHub rastrea cada alerta de code scanning a través de tres estados de ciclo de vida:

| Estado | Cómo entra la alerta en este estado | Efecto en comprobaciones de PR y reaparición |
|---|---|---|
| **`open`** | Detectada en una rama analizada o pull request | Bloquea la fusión del PR si la gravedad coincide con el umbral del ruleset |
| **`fixed`** | Un análisis posterior en la misma rama/categoría ya no detecta la alerta (o el código se elimina) | Cerrada automáticamente por GitHub; despeja la comprobación bloqueante |
| **`dismissed`** | Cerrada manualmente por un usuario autorizado con un motivo documentado (o aprobada bajo descarte delegado) | Despeja la comprobación del PR para esa huella de alerta; permanece oculta en el filtro predeterminado `open` salvo que se reabra |

GitHub exige seleccionar uno de tres motivos de descarte siempre que se descarta una alerta:

1. **`False positive`**: La alerta no representa una vulnerabilidad real (por ejemplo, una función sanitizadora personalizada neutraliza la entrada antes del sumidero y CodeQL aún no modela ese sanitizador propio).
2. **`Won't fix` (o riesgo aceptable / no usado en contexto de producción)**: El comportamiento es intencional o está mitigado por controles compensatorios, y el equipo acepta formalmente el riesgo.
3. **`Used in tests`**: El patrón marcado existe estrictamente en datos de prueba, servidores simulados o bancos de rendimiento que nunca se envían a producción.

Descartar una alerta en un pull request la suprime en la vista de alertas de esa rama y, si el **descarte delegado de alertas (delegated alert dismissal)** está habilitado en el repositorio o la organización, un desarrollador con acceso de escritura solo puede enviar una *solicitud de descarte* que un Security Manager o revisor designado debe aprobar antes de que la comprobación del PR pase a verde. Si alguien borra accidentalmente la corrección de la alerta más adelante o reintroduce exactamente el mismo hallazgo después de marcarse como `fixed`, GitHub **reabre** la alerta (o crea una nueva si la huella cambió) en el siguiente análisis.

:::warning Descartar alertas sin verificación de causa raíz
Marcar un verdadero positivo como `False positive` únicamente para despejar una comprobación roja en un pull request deja la vulnerabilidad subyacente en producción y la elimina de los paneles predeterminados de alertas `open` en Security Overview. Verifica siempre la traza de flujo de datos, corrige los verdaderos positivos en el código y registra un comentario explícito de justificación en `dismissed_comment` siempre que descartes una alerta como `Used in tests` o `Won't fix`.
:::

## Acelerar la remediación con Copilot Autofix y Agentic Autofix

Cuando CodeQL genera una alerta en un lenguaje compatible, **Copilot Autofix** utiliza el contexto de flujo de datos de CodeQL junto con razonamiento de modelos de lenguaje grandes para generar una remediación concreta directamente dentro de la conversación del pull request o la vista de alerta.

Cada sugerencia de Autofix incluye:

- **Una explicación en lenguaje sencillo** que describe por qué la vulnerabilidad es explotable y cómo la edición de código propuesta bloquea la ruta de ataque.
- **Una vista previa de diff multiarchivo** que muestra ediciones exactas por línea (por ejemplo, cambiar concatenación de cadenas por consultas SQL parametrizadas o agregar comprobaciones canónicas de contención `path.resolve`) en la fuente, funciones auxiliares intermedias o importaciones de dependencias (`package.json`, `pom.xml`) si se necesita una biblioteca auxiliar.
- **Controles de un clic `Commit suggestion` o `Edit`** para que el desarrollador revise el parche, ajuste nombres de variables o manejo de errores si es necesario, confirme en la rama del PR y deje que la siguiente ejecución de CodeQL verifique que la alerta pase a `fixed`.

Para remediar deuda acumulada fuera de pull requests activos, **Agentic Autofix** amplía este flujo: un ingeniero o Security Manager puede asignar una o más alertas abiertas de CodeQL (a menudo agrupadas dentro de una **campaña de seguridad**) a Copilot, que analiza el contexto del repositorio, valida pruebas/compilaciones cuando están disponibles y abre un pull request en borrador con la remediación propuesta para revisión humana.

:::predict Predice antes de comprobar: Copilot Autofix propone un commit en el PR #88 que agrega validación de contención con `path.resolve`. Haces clic en **Commit suggestion**. ¿La alerta de CodeQL pasa inmediatamente a `fixed` en el instante en que se integra el commit?
**No.** Confirmar un parche de Autofix actualiza la rama y activa una nueva ejecución de workflow del pull request. La alerta pasa a `fixed` (y despeja la comprobación del pull request) solo después de que **CodeQL termine de reanalizar** el commit actualizado y confirme que la ruta de vulnerabilidad desapareció. Además, Copilot Autofix puede introducir ocasionalmente regresiones lógicas sutiles o pasar por alto casos límite de reglas de negocio, por lo que los desarrolladores siempre deben revisar el diff y ejecutar pruebas unitarias antes de fusionar.
:::

Volviendo al pull request de la congelación de lanzamiento, el ingeniero inspecciona **Show paths**, comprueba que `path.join` sigue permitiendo saltos `../` tras la comprobación `.csv`, rechaza el descarte prematuro, aplica y revisa la comprobación de contención `path.resolve` de Copilot Autofix y observa cómo el análisis posterior de CodeQL marca `js/path-injection` como resuelta para que el lanzamiento salga limpiamente.
