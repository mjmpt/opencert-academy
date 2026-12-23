---
id: jse-l-1.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-1.2]
lang: es
title: "Ejecutar scripts en una página y en la consola"
summary: "Cómo ejecutar un primer script: en la consola del navegador, en un elemento script de una página, desde un archivo externo con defer y desde una terminal con Node.js, y cómo leer la salida de console.log."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/script
    title: "The script element (MDN)"
    checked: 2026-12-06
    expect: ["defer", "src"]
  - url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting/What_is_JavaScript
    title: "What is JavaScript? (MDN)"
    checked: 2026-12-06
    expect: ["defer", "console"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/console/log_static
    title: "console: log() static method (MDN)"
    checked: 2026-12-06
    expect: ["log"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tarea de incorporación: primer script de bienvenida en el sitio de reservas
El líder del equipo pide a Tomas, un nuevo desarrollador, que agregue un mensaje de bienvenida a la página de inicio del sitio de reservas. Nunca ha escrito JavaScript y necesita un flujo limpio: un editor de texto plano, un navegador con herramientas de desarrollo y una forma de probar experimentos pequeños rápidamente sin modificar las plantillas de producción en cada prueba.
:::

## Configuración mínima de JavaScript

Una configuración práctica para comenzar requiere solo tres piezas de software:

1. Un **editor de texto** que guarde archivos UTF-8 planos (con extensiones `.html` y `.js`). Los editores de código añaden resaltado de sintaxis y coincidencia de llaves.
2. Un **navegador web**, que incluye tanto un motor JavaScript como herramientas de desarrollo integradas.
3. De forma opcional, **Node.js**, para ejecutar archivos `.js` directamente desde una terminal sin cargar una página HTML.

No hace falta instalar un compilador ni configurar un flujo de compilación para empezar a practicar la sintaxis básica de JavaScript.

## Usar la consola del navegador para pruebas rápidas

Todo navegador moderno incluye herramientas de desarrollo, normalmente abiertas con `F12` o desde el menú. Dentro de la pestaña **Console**, usted puede escribir una expresión como `2 + 3` o `"abc".length`, pulsar Enter y ver el resultado de inmediato. La consola también muestra los mensajes de registro y los errores en tiempo de ejecución generados por los scripts de la página actual.

La entrada en la consola es temporal. Al recargar la página se borra todo lo que escribió de forma interactiva, así que guarde en un archivo `.js` cualquier código que desee conservar.

### Registrar valores con `console.log()`

La forma estándar de inspeccionar valores en ejecución desde un script es `console.log()`. Acepta uno o más argumentos y los imprime separados por espacios tanto en las herramientas de desarrollo del navegador como en terminales con Node.js.

```js
console.log("Hello");
console.log("Total:", 3 * 4);
console.log(10, true, "text");
```

Al ejecutar esas tres sentencias se imprime:

```text
Hello
Total: 12
10 true text
```

`console.log` es un método del objeto `console`. A diferencia de `alert()`, nunca bloquea la interacción de la página con un cuadro de diálogo modal y funciona igual en navegadores y en Node.js. Eso lo convierte en la herramienta principal para inspección rápida y resolución de problemas.

## Insertar scripts en páginas HTML

Para ejecutar JavaScript como parte de una página web, colóquelo dentro de un elemento `<script>`. El navegador lee el HTML de arriba abajo y ejecuta los scripts según su posición y atributos.

### Elementos script en línea

Un **script en línea** coloca código fuente JavaScript directamente entre las etiquetas `<script>` y `</script>`:

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Booking site</title>
</head>
<body>
  <h1 id="title">Welcome</h1>
  <script>
    console.log("page script runs");
  </script>
</body>
</html>
```

Los scripts en línea resultan prácticos para experimentos breves o pequeñas demostraciones. En aplicaciones reales, mantener el código en archivos `.js` separados mejora el mantenimiento, el almacenamiento en caché y la reutilización.

### Scripts externos y el atributo `defer`

Un **script externo** almacena JavaScript en un archivo `.js` separado enlazado mediante el atributo `src`:

```html
<script src="app.js" defer></script>
```

Nunca coloque código JavaScript en línea dentro de un elemento `<script>` que también especifique `src`. Los navegadores ignoran el contenido en línea cuando `src` está presente.

El momento de ejecución importa porque el navegador construye el DOM mientras analiza el HTML. Si un script intenta consultar un elemento como `<h1 id="title">` antes de que el analizador haya leído esa línea, el elemento todavía no existirá. MDN recomienda dos patrones limpios: colocar la etiqueta `<script>` al final de `<body>`, o colocarla en `<head>` con el atributo `defer`. Un script con **`defer`** se descarga en paralelo con el análisis del HTML y se ejecuta en el orden del documento solo después de que todo el HTML haya sido analizado.

| Patrón de script | Cuándo se ejecuta | Caso de uso típico |
|---|---|---|
| `<script>` en línea en `<body>` | De inmediato al llegar el analizador | Demostraciones breves y pruebas rápidas |
| `<script src="app.js">` en `<head>` (sin atributo) | De inmediato, pausando el análisis HTML | Solo páginas heredadas |
| `<script src="app.js" defer>` | Tras completar el análisis HTML, respetando el orden | Opción predeterminada para scripts de página |
| `<script src="app.js" async>` | En cuanto termina la descarga, sin orden garantizado | Analítica independiente o widgets de terceros |

:::predict Prediga el fallo: una página coloca `<script src="app.js"></script>` dentro de `<head>` sin `defer`, y `app.js` intenta actualizar `<h1 id="title">` en `<body>`. ¿Qué sucede?
El script se ejecuta de inmediato mientras el navegador aún analiza `<head>`. Como `<h1 id="title">` todavía no ha sido analizado, el script no puede encontrar el elemento y falla (a menudo devolviendo `null` o lanzando un `TypeError` al modificar una propiedad sobre `null`).
:::

## Ejecutar scripts desde una terminal con Node.js

Cuando practica lógica central de JavaScript (bucles, funciones, formato de cadenas, matemáticas), no necesita ningún archivo HTML. Guarde el archivo como `app.js` y ejecútelo en una terminal:

```text
$ node app.js
```

Node.js ejecuta el archivo de arriba abajo, imprime la salida de `console.log()` en la salida estándar y termina al finalizar. Ejecutar `node` sin nombre de archivo abre el REPL interactivo (Read-Eval-Print Loop), que se comporta de forma muy parecida a la consola del navegador.

## Recorrido práctico: Tomas crea su primer proyecto de dos archivos

Tomas crea una carpeta con `index.html` y `app.js`. El archivo HTML enlaza el script externo con `defer`:

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Booking site</title>
  <script src="app.js" defer></script>
</head>
<body>
  <h1>Booking site</h1>
</body>
</html>
```

El archivo `app.js` imprime un saludo y el resumen del carrito:

```js
const visitor = "Tomas";
console.log("Welcome back, " + visitor);
console.log("Items in cart:", 0);
```

Cuando Tomas abre `index.html` en el navegador y cambia a la pestaña Console (`F12`), ve:

```text
Welcome back, Tomas
Items in cart: 0
```

Después verifica tres hábitos comunes de depuración:

1. Escribe intencionadamente `consol` en lugar de `console`. El navegador muestra un `ReferenceError` junto con el nombre del archivo y el número de línea exacto para ir directo a la errata.
2. Prueba `"Tomas".length` directamente en la consola y ve `5` impreso de inmediato.
3. Ejecuta `node app.js` en su terminal y confirma que aparecen exactamente las mismas dos líneas. Como el script solo usa características estándar de ECMAScript y `console.log()`, se ejecuta de forma idéntica en ambos entornos.

Si Tomas hubiera usado `alert("Welcome back")` en lugar de `console.log()`, el navegador habría pausado el renderizado con una ventana emergente y Node.js habría fallado con un `ReferenceError` porque `alert` es una API exclusiva del navegador.

:::warning Evite estos errores de configuración
- **Olvidar abrir la pestaña Console.** Los errores de JavaScript no aparecen en la página visible; revise siempre la pestaña Console cuando un script parezca no hacer nada.
- **Combinar `src` con código en línea.** Use `<script src="app.js">` o `<script>...</script>`, nunca ambos en la misma etiqueta.
- **Nombre de archivo o mayúsculas erróneas en `src`.** En servidores web Linux, `App.js` y `app.js` son archivos diferentes. Revise la pestaña Network por respuestas `404`.
- **Usar `alert()` para depurar.** Interrumpe al usuario y falla por completo en Node.js.
:::

:::exam-lens Qué evalúa JSE-1.2
Espere preguntas sobre las cuatro formas de ejecutar JavaScript (consola del navegador, `<script>` en línea, archivo `.js` externo con `src` y CLI de Node.js), predecir la salida de `console.log()` con múltiples argumentos, explicar cómo `defer` evita errores de sincronización con el DOM y diferenciar `console.log()` de `alert()`.
:::

## Repaso rápido

- Abra las herramientas de desarrollo (`F12`) y use la pestaña Console para pruebas rápidas no persistentes y mensajes de error.
- Use `console.log()` con uno o más argumentos separados por comas para imprimir valores separados por espacios.
- Cargue scripts externos con `<script src="app.js" defer></script>` para que la descarga sea paralela y la ejecución espere al final del análisis HTML.
- Ejecute archivos `.js` independientes en la terminal con `node file.js`, o escriba `node` para abrir el REPL interactivo.
