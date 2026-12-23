---
id: jse-l-6.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-6.1]
lang: es
title: "Tipos de error y excepciones"
summary: "Cómo distinguir un SyntaxError, un ReferenceError, un TypeError y un RangeError, cómo funcionan try, catch y finally, qué contiene el objeto de error, y cómo lanzar y relanzar un error."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/try...catch
    title: "try...catch (MDN)"
    checked: 2026-12-06
    expect: ["try", "catch", "finally"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Error
    title: "Error (MDN)"
    checked: 2026-12-06
    expect: ["Error", "message", "name"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/SyntaxError
    title: "SyntaxError (MDN)"
    checked: 2026-12-06
    expect: ["SyntaxError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/ReferenceError
    title: "ReferenceError (MDN)"
    checked: 2026-12-06
    expect: ["ReferenceError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/TypeError
    title: "TypeError (MDN)"
    checked: 2026-12-06
    expect: ["TypeError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RangeError
    title: "RangeError (MDN)"
    checked: 2026-12-06
    expect: ["RangeError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/throw
    title: "throw (MDN)"
    checked: 2026-12-06
    expect: ["throw", "exception"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: página en blanco por `TypeError` y `SyntaxError` no capturados
Llega un ticket de error para el sitio de reservas: "la página está en blanco y la consola muestra un TypeError". Tomás abre el archivo y encuentra `const seat = null;` seguido de `seat.id`. El asiento nunca se cargó, así que la lectura de la propiedad falla y todo el script se detiene. Su primera idea es envolver el archivo en `try...catch`, pero también había escrito un paréntesis que falta en otro lugar, y la página sigue en blanco aunque el `try` esté puesto. Dos problemas distintos se mezclan en un mismo ticket: un error que el motor lanza mientras se ejecuta el código, y un error que el motor encuentra antes de que se ejecute cualquier código. Esta lección los separa y muestra cómo tratar el primero.
:::

## Tipos de error, `try...catch...finally` y `throw`

### Los errores de sintaxis detienen todo el script

Un **error de sintaxis** significa que el código no cumple las reglas del lenguaje. El motor lee primero todo el script, y si encuentra un error informa un `SyntaxError` y **no se ejecuta nada**, ni siquiera las líneas anteriores al error.

```js
function total(a, b) {
  return a + b;
console.log(total(2, 3));
```

Este bloque lanza un `SyntaxError`, porque falta la llave de cierre de la función. No aparece ninguna salida. Un error de sintaxis se encuentra antes de ejecutar el código, así que ningún `try...catch` puede capturarlo. La solución es leer el mensaje y el número de línea que muestra la consola, y corregir el código.

### Los tres errores en tiempo de ejecución

Un **ReferenceError** significa que un nombre no existe, o existe pero todavía no se puede usar.

```js
console.log(missingName);
```

Esto lanza `ReferenceError: missingName is not defined`. El segundo caso es la **zona muerta temporal** de la lección 5.2: un nombre `let` o `const` no es utilizable antes de su línea.

```js
console.log(greeting);
let greeting = "hello";
```

Esto lanza `ReferenceError: Cannot access 'greeting' before initialization`. Ambos errores tienen el mismo nombre, así que lea el mensaje para distinguirlos.

Un **TypeError** significa que el valor es de un tipo incorrecto para lo que el código le pide. Tres causas comunes:

```js
const seat = null;
console.log(seat.id);
```

Esto lanza `TypeError: Cannot read properties of null (reading 'id')`. Leer una propiedad de `null` o de `undefined` es el TypeError más frecuente en una página.

```js
const fn = 42;
fn();
```

Esto lanza `TypeError: fn is not a function`, porque un número no se puede llamar. Lo mismo ocurre cuando se llamó a un callback en lugar de pasarlo, como mostró la lección 5.2b.

```js
const limit = 5;
limit = 10;
```

Esto lanza `TypeError: Assignment to constant variable.`, porque a un nombre `const` no se le puede dar un nuevo valor.

Un **RangeError** significa que un valor está fuera del rango que permite la operación.

```js
const list = new Array(-1);
```

Esto lanza `RangeError: Invalid array length`, porque una longitud no puede ser negativa.

```js
const n = 2;
console.log(n.toFixed(101));
```

Esto lanza `RangeError: toFixed() digits argument must be between 0 and 100`, porque el método acepta como máximo 100 dígitos.

### try, catch y finally

Una sentencia **try...catch** ejecuta el código del bloque `try`. Si ese código lanza un error, el motor salta al bloque `catch` con el error. Si no se lanza nada, el bloque `catch` se omite. El bloque `finally`, opcional, se ejecuta en ambos casos, y también cuando el bloque `try` devuelve un valor. `Error` es el constructor base, así que `TypeError`, `ReferenceError` y `RangeError` llegan todos al mismo bloque `catch`, y usted los distingue con `err.name`.

```js
function readCount(text) {
  try {
    const n = Number(text);
    if (Number.isNaN(n)) {
      throw new Error("not a number: " + text);
    }
    return n;
  } catch (err) {
    console.log("caught " + err.name + ": " + err.message);
    return 0;
  } finally {
    console.log("cleanup ran");
  }
}
console.log(readCount("abc"));
console.log(readCount("12"));
```

La salida es `caught Error: not a number: abc`, `cleanup ran`, `0`, `cleanup ran` y `12`. El bloque `finally` se ejecutó después de la llamada fallida y después de la correcta, aunque el bloque `try` devolvió un valor en ambos casos. Observe que el valor que imprime quien llama aparece después de las líneas dentro de la función, porque la función solo devuelve el valor cuando el bloque `finally` ha terminado. Use `finally` para el trabajo que debe ocurrir siempre, como cerrar una conexión.

### El objeto de error

El valor que el motor entrega a `catch` es un **objeto de error**. Su `name` indica el tipo, y su `message` describe el problema.

```js
const fn = 42;
try {
  fn();
} catch (err) {
  console.log(err.name);
  console.log(err.message);
}
```

La salida es `TypeError` y `fn is not a function`. El objeto de error también tiene una propiedad `stack`, que contiene la lista de llamadas que llevaron al error; la lección 6.1b la usa al depurar. Pruebe el `name` cuando deba reaccionar de forma distinta ante errores distintos. No pruebe el `message`, porque su redacción exacta cambia entre motores y entre versiones.

### throw, relanzar y el parámetro opcional de catch

La sentencia `throw` lanza un error usted mismo. Por convención, lanza un `Error` nuevo, para que el objeto contenga un nombre, un mensaje y una traza de pila.

```js
function loadSeat(id) {
  try {
    if (id === "") {
      throw new Error("empty seat id");
    }
    return id;
  } catch (err) {
    console.log("logged: " + err.message);
    throw err;
  }
}
try {
  loadSeat("");
} catch (err) {
  console.log("outer got: " + err.name);
}
```

La salida es `logged: empty seat id` y `outer got: Error`. La función registró el problema y luego lo **relanzó**, para que quien la llamó pudiera seguir gestionándolo. Relance cuando no pueda resolver el error usted mismo: registre lo que sabe y luego use `throw err`. No lance una cadena de texto simple, porque una cadena no tiene `name` ni traza de pila.

El parámetro de `catch` es opcional. Cuando no necesita el objeto de error, escriba `catch` sin paréntesis.

```js
try {
  null.id;
} catch {
  console.log("caught with no binding");
}
```

La salida es `caught with no binding`.

### Los cuatro tipos de un vistazo

| Error | Cuándo ocurre | Ejemplo |
|---|---|---|
| `SyntaxError` | el código no se puede analizar, así que no se ejecuta nada | un `)` o `}` que falta |
| `ReferenceError` | un nombre no existe o se usa antes de su línea | `console.log(missing)` |
| `TypeError` | un valor no es del tipo esperado | `null.id`, llamar a un número, asignar a un `const` |
| `RangeError` | un valor está fuera del rango permitido | `new Array(-1)`, `toFixed(101)` |

```oca-walkthrough
{
  "id": "jse-l-6-1-try-catch-flow",
  "mode": "flow",
  "platform": "Manejo de excepciones ECMAScript",
  "title": "Flujo de control a través de try, catch y finally",
  "caption": "Cómo los errores de ejecución saltan de try a catch mientras finally se ejecuta siempre antes de regresar al llamador.",
  "trademark": "Diagrama ilustrativo de flujo de control. JavaScript es una marca registrada de Oracle Corporation. ECMAScript es un estándar de Ecma International.",
  "nodes": [
    { "id": "try", "role": "Bloque protegido", "label": "try { ... }" },
    { "id": "catch", "role": "Manejador", "label": "catch (err) { ... }" },
    { "id": "finally", "role": "Limpieza", "label": "finally { ... }" },
    { "id": "after", "role": "Llamador", "label": "Retornar / continuar" }
  ],
  "edges": [
    { "from": "try", "to": "catch", "label": "al lanzar" },
    { "from": "try", "to": "finally", "label": "sin error" },
    { "from": "catch", "to": "finally", "label": "tras manejar" },
    { "from": "finally", "to": "after", "label": "salir" }
  ],
  "steps": [
    {
      "label": "1. Error en tiempo de ejecución lanzado dentro de try",
      "note": "La ejecución normal dentro de try se detiene de inmediato. Recuerde que SyntaxError ocurre durante el análisis, así que try...catch no puede capturarlo.",
      "activeNodes": ["try", "catch"],
      "activeEdge": "try->catch",
      "states": { "catch": "recibe objeto err" },
      "badge": "Compruebe err.name en vez de err.message"
    },
    {
      "label": "2. finally se ejecuta tenga éxito o falle try",
      "note": "Incluso si try o catch ejecutan return o relanzan err, finally se ejecuta primero para limpieza o registro.",
      "activeNodes": ["catch", "finally"],
      "activeEdge": "catch->finally",
      "states": { "finally": "siempre se ejecuta" },
      "badge": "Ideal para liberar recursos"
    },
    {
      "label": "3. El control vuelve o relanza hacia quien llamó",
      "note": "Si catch manejó el error, la ejecución continúa. Si catch relanzó err, la propagación sigue hacia arriba al terminar finally.",
      "activeNodes": ["finally", "after"],
      "activeEdge": "finally->after",
      "states": { "after": "reanudado" },
      "badge": "finally no suprime errores relanzados"
    }
  ]
}
```

:::predict Prediga el orden de salida: un bloque `try` ejecuta `return 1;` y su bloque `finally` ejecuta `console.log("clean");`. ¿Se imprime `"clean"` antes de que el llamador reciba `1`?
Sí. El bloque `finally` se ejecuta incondicionalmente antes de que la función devuelva `1` a quien la llamó.
:::

## Recorrido práctico: clasificar errores y proteger lecturas del mapa de asientos

Tomás resuelve el ticket en dos pasos. Primero averigua el tipo de cada fallo, porque el tipo le indica dónde mirar.

```js
function show(label, action) {
  try {
    action();
  } catch (err) {
    console.log(label + ": " + err.name);
  }
}
show("seat", () => null.id);
show("callback", () => {
  const fn = 42;
  fn();
});
show("length", () => new Array(-1));
show("digits", () => (2).toFixed(101));
```

La salida es `seat: TypeError`, `callback: TypeError`, `length: RangeError` y `digits: RangeError`. El auxiliar ejecuta cada acción e imprime solo el tipo, que basta para clasificar los fallos en grupos.

Después envuelve la parte del código que lee el mapa de asientos, para que una función defectuosa no detenga toda la página.

```js
function seatCount(map) {
  try {
    if (map === null) {
      throw new Error("seat map is null");
    }
    return map.rows.length;
  } catch (err) {
    console.log("seatCount failed: " + err.message);
    return 0;
  } finally {
    console.log("seatCount done");
  }
}
console.log(seatCount(null));
console.log(seatCount({ rows: [1, 2, 3] }));
```

La salida es `seatCount failed: seat map is null`, `seatCount done`, `0`, `seatCount done` y `3`. La página muestra ahora `0` para una función defectuosa en lugar de detenerse. El bloque `finally` está ahí para la línea de registro que debe aparecer en cada llamada. Tomás mantiene la regla de la revisión: capture lo que pueda manejar, regístrelo, y relance lo que no pueda.

:::warning Errores comunes en el manejo de excepciones
- **Intentar capturar un error de sintaxis.** Un error de sintaxis se encuentra antes de ejecutar el código, así que ningún bloque `catch` lo ve. Corrija el código.
- **Capturar y no hacer nada.** Un `catch` vacío oculta el error y la página muestra un valor incorrecto. Registre el error o reláncelo.
- **Lanzar una cadena de texto.** `throw "bad"` no tiene `name` ni traza de pila. Lance `new Error("bad")`.
- **Probar el mensaje en lugar del nombre.** Los mensajes cambian entre motores y versiones. Pruebe `err.name`.
- **Esperar que `finally` cancele el error.** `finally` se ejecuta, pero un error relanzado sigue su camino hacia quien llama.
- **Envolver cada línea en `try`.** Oculta errores y ralentiza el código. Envuelva solo la parte que realmente puede fallar.
:::

:::exam-lens Qué evalúa JSE-6.1 (errores y excepciones)
- Nombre los cuatro tipos de error y dé un ejemplo de cada uno.
- Indique que un `SyntaxError` detiene todo el script antes de ejecutarse.
- Escriba `try...catch...finally` y prediga el orden de la salida.
- Lea `err.name` y `err.message` del error capturado.
- Lance un `Error` usted mismo y relance uno que no pueda manejar.
- Use el parámetro opcional de catch cuando no necesite el objeto de error.
:::

## Repaso rápido

- Un `SyntaxError` significa que el código no se analiza, y no se ejecuta nada del script.
- Un `ReferenceError` significa que falta un nombre o que se usa antes de su línea `let` o `const`.
- Un `TypeError` significa que el valor es de un tipo incorrecto: una propiedad de `null`, una llamada a un número, una asignación a un `const`.
- Un `RangeError` significa que el valor está fuera del rango permitido, como una longitud de array negativa.
- `try` ejecuta el código arriesgado, `catch` gestiona el error, y `finally` se ejecuta siempre.
- El objeto de error tiene un `name` y un `message`; pruebe el nombre, no el mensaje.
- `throw new Error("...")` lanza su propio error, y relanzar pasa a quien llama un error que usted no puede manejar.
