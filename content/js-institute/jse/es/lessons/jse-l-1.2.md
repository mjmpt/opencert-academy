---
id: jse-l-1.2
exam: jse
lang: es
title: "Ejecutar scripts en una página y en la consola"
summary: "Cómo ejecutar un primer script: en la consola del navegador, en un elemento script de una página, desde un archivo externo con defer y desde una terminal con Node.js, y cómo leer la salida de console.log."
---

## Escenario

El responsable del equipo pide a Tomás, un empleado nuevo, que añada un mensaje de "bienvenido de nuevo" a la página principal del sitio de reservas. Él nunca ha escrito JavaScript. Necesita una configuración funcional en menos de una hora: un editor de texto, un navegador y una forma de ver qué hace su código. También quiere saber dónde probar ideas pequeñas con rapidez, sin modificar la página real cada vez.

Esta lección recorre el entorno sencillo que necesita cualquier principiante: la consola del navegador para pruebas rápidas, un elemento `script` dentro de una página HTML, un archivo de script externo cargado con `defer` y Node.js para ejecutar un archivo desde una terminal. También muestra cómo leer la salida impresa con `console.log`.

## Lo que necesita saber

### Las herramientas que necesita

Una configuración básica de JavaScript tiene solo tres partes.

1. Un **editor de texto** para escribir el código. Sirve cualquier editor que guarde texto plano. Los editores pensados para código añaden color y pistas de errores.
2. Un **navegador**. Incluye un motor de JavaScript y herramientas para desarrolladores.
3. De forma opcional, **Node.js**, para ejecutar archivos de script desde una terminal sin navegador.

No necesita instalar un compilador ni ejecutar un paso de compilación, porque el motor lee el código fuente directamente.

### La consola del navegador

Todos los navegadores principales tienen herramientas para desarrolladores. En la mayoría de los sistemas se abren con la tecla F12, o desde el menú de la página. Una de las pestañas es la **consola**. Usted escribe una línea de JavaScript en el indicador, pulsa Intro y el motor la ejecuta de inmediato. La consola también muestra los mensajes que imprimen los propios scripts de la página, además de los mensajes de error.

La consola es el lugar más rápido para probar una idea, como `2 + 3` o `"abc".length`. También muestra el resultado de la última expresión que escribió. Nada se guarda: al recargar la página, la línea que escribió desaparece.

### console.log

La forma estándar de ver un valor desde un script en ejecución es `console.log()`. Imprime sus argumentos en la consola, separados por espacios. La consola del navegador los muestra en las herramientas para desarrolladores. Node.js los imprime en la terminal.

```js
console.log("Hello");
console.log("Total:", 3 * 4);
console.log(10, true, "text");
```

Las tres llamadas imprimen:

```text
Hello
Total: 12
10 true text
```

Tenga en cuenta que `console.log` es el objeto `console` con su método `log`. No es lo mismo que `alert`, que abre un cuadro de diálogo. Para depurar se prefiere `console.log`, porque no interrumpe la página.

### Scripts dentro de una página

Para ejecutar código como parte de una página web, colóquelo en un elemento `<script>` dentro del HTML. El navegador lee el HTML de arriba abajo. Cuando llega al script, ejecuta el código.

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

Al código escrito directamente entre las etiquetas se le llama **script en línea** (inline script). Es adecuado para experimentos pequeños. En proyectos reales, los scripts viven en archivos separados.

### Archivos de script externos

Un **script externo** es un archivo con la extensión `.js`. El HTML lo referencia mediante el atributo `src` del elemento `script`.

```html
<script src="app.js"></script>
```

Los archivos externos separan el HTML del código, pueden reutilizarse en muchas páginas y el navegador puede guardarlos en caché. Un elemento que tiene un atributo `src` no debe contener además código en línea, así que use el elemento con `src` o con código en línea, pero no con ambos.

### Dónde va la etiqueta script, y defer

La posición de un script importa, porque el navegador construye la página mientras la lee. Si un script que necesita los elementos de la página se ejecuta antes de que existan, no podrá encontrarlos. MDN propone dos formas de evitarlo: colocar el script al final del body, o añadir el atributo `defer` a un script en el head. Un script **diferido** (deferred) se descarga mientras se analiza el HTML y se ejecuta cuando todo el documento ya se ha analizado. La página de aprendizaje de MDN recomienda `defer` para los scripts externos, o `async` si el script no necesita que el HTML esté listo.

|| Enfoque | Cuándo se ejecuta el script | Uso típico |
||---|---|---|
|| `<script>` en línea en el body | Cuando el analizador llega a él | Pruebas pequeñas |
|| `<script src="app.js">` en el head, sin atributo | Inmediatamente, bloquea el análisis | Poco frecuente, páginas antiguas |
|| `<script src="app.js" defer>` | Después de analizar el HTML, en orden | Opción normal para el código de la página |
|| `<script src="app.js" async>` | En cuanto se descarga | Scripts independientes |

### Ejecutar un archivo con Node.js

Con Node.js instalado, guarde el código en un archivo y ejecútelo desde una terminal. No interviene ninguna página.

```text
$ node hello.js
```

Node.js ejecuta el archivo, imprime la salida de `console.log` en la terminal y termina cuando el script acaba. Si escribe `node` sin nombre de archivo, se abre un indicador interactivo que funciona igual que la consola del navegador.

## Cómo funciona en la práctica

Tomás crea una carpeta con dos archivos. El primero es `index.html`.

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

El segundo es `app.js`, en la misma carpeta.

```js
const visitor = "Tomas";
console.log("Welcome back, " + visitor);
console.log("Items in cart:", 0);
```

Abre `index.html` en el navegador, pulsa F12 y selecciona la pestaña Console. La consola muestra:

```text
Welcome back, Tomas
Items in cart: 0
```

Para confirmar el orden de trabajo, realiza tres experimentos.

1. Elimina `defer` y el script sigue imprimiendo, porque todavía no toca los elementos de la página. Lo vuelve a poner, ya que los pasos siguientes necesitarán esos elementos.
2. Escribe mal `console` como `consol`. La consola muestra un `ReferenceError`, y el nombre del archivo y el número de línea aparecen junto al mensaje, para que pueda abrir la línea correcta.
3. Escribe `console.log("Tomas".length)` en el indicador de la consola. Imprime `5`, el número de caracteres del texto.

Por último, ejecuta el mismo archivo fuera del navegador para comparar entornos.

```text
$ node app.js
Welcome back, Tomas
Items in cart: 0
```

Ambos entornos imprimen el mismo texto porque el código usa solo características del lenguaje y `console.log`, que existen en los dos. Si hubiera usado `alert`, Node.js habría fallado, porque `alert` pertenece al navegador.

## Errores comunes

- **Abrir la página pero no la consola.** Los errores no se muestran en la página. Abra la consola de las herramientas para desarrolladores para verlos.
- **Escribir código entre `<script src="...">` y `</script>`.** Un elemento con `src` no debe contener código en línea. Use dos elementos separados.
- **Un script que no encuentra los elementos de la página.** El script se ejecutó antes de que existiera el HTML. Use `defer` o mueva el script al final del body.
- **Escribir mal el nombre del archivo en `src`.** La página se carga, pero el script no, y la pestaña Network muestra una petición fallida. Revise la ruta y las mayúsculas y minúsculas.
- **Esperar que los experimentos en la consola se conserven.** Lo escrito en la consola se pierde al recargar. Guarde en un archivo el código que quiera conservar.
- **Usar `alert` para depurar.** Detiene la página hasta que se cierra, y no existe en Node.js. Use `console.log`.

## Enfoque del examen

- Nombre las formas de ejecutar un script: consola, elemento `script` en línea, archivo externo con `src` y Node.js desde una terminal.
- Lea la salida de algunas llamadas a `console.log`, incluidas las que tienen más de un argumento.
- Explique qué hace `defer` y por qué importa la posición del script.
- Sepa que `console.log` escribe en la consola, mientras que `alert` muestra un cuadro de diálogo.
- Indique qué puede ejecutarse en ambos entornos y qué es exclusivo del navegador.

## Resumen

- Necesita un editor y un navegador. Node.js es opcional para ejecutar archivos fuera de una página.
- La consola del navegador ejecuta líneas sueltas de inmediato y muestra mensajes y errores.
- `console.log()` imprime sus argumentos, separados por espacios.
- Los scripts en línea van entre etiquetas `<script>`. Los scripts externos usan `src` y no deben tener código en línea.
- `defer` ejecuta un script externo después de analizar el HTML, en orden.
- `node file.js` ejecuta un archivo de script en una terminal.
