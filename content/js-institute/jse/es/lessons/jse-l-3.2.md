---
id: jse-l-3.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.2]
lang: es
title: "Interacción con el usuario mediante alert, confirm y prompt"
summary: "Cómo los cuadros de diálogo del navegador alert, confirm y prompt muestran mensajes y recogen datos, qué devuelve cada uno (undefined, un booleano, una cadena o null), y cómo validar y convertir la respuesta."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/alert
    title: "Window: alert() method (MDN)"
    checked: 2026-12-06
    expect: ["alert"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/confirm
    title: "Window: confirm() method (MDN)"
    checked: 2026-12-06
    expect: ["confirm"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/prompt
    title: "Window: prompt() method (MDN)"
    checked: 2026-12-06
    expect: ["prompt", "null"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: herramienta interna de cancelación falla al pulsar Cancelar
Una herramienta interna en el navegador solicita al personal el nombre del cliente, pide confirmar la cancelación y muestra un aviso final mediante los cuadros integrados (`alert`, `confirm` y `prompt`). Cada vez que alguien pulsa Cancelar en el cuadro de nombre, el script falla con `TypeError: Cannot read properties of null`. Cuando escriben una cantidad de asientos, sumar `1` concatena `"11"` en lugar de `2`. Conocer los tipos exactos devueltos por los tres cuadros resuelve ambos fallos.
:::

## Cuadros modales, bloqueantes y exclusivos del navegador

`alert`, `confirm` y `prompt` son métodos del objeto `window` del navegador. **No** existen en Node.js: invocar cualquiera en el servidor lanza un `ReferenceError`.

Los tres cuadros son **modales** y **bloqueantes**. JavaScript pausa la ejecución en esa línea hasta que el usuario cierra el cuadro, y la interacción con la página queda congelada mientras permanece abierto. Las páginas públicas de producción los evitan en favor de formularios HTML y ventanas propias, pero debe conocer su comportamiento exacto y valores de retorno para JSE-40-01.

| Cuadro | Botones | Valor devuelto | Propósito |
|---|---|---|---|
| `alert(message)` | OK | `undefined` | Mostrar un aviso |
| `confirm(message)` | OK, Cancel | `true` o `false` | Confirmar sí o no |
| `prompt(message, defaultValue)` | OK, Cancel, caja de texto | `string` o `null` | Recoger entrada de texto |

## `alert(message)`: aviso sin valor de retorno

`alert()` muestra un mensaje y un botón OK, y devuelve `undefined`. Los argumentos que no son cadenas se convierten a texto antes de mostrarse (`alert(42)` muestra `"42"`):

```js
alert("Booking saved");
const result = alert("Booking saved");
console.log(result);
```

Tras cerrar ambos cuadros, la consola imprime `undefined`.

## `confirm(message)`: decisión booleana

`confirm()` presenta los botones OK y Cancel. Pulsar OK devuelve `true`; pulsar Cancel o cerrar el cuadro devuelve `false`:

```js
const sure = confirm("Cancel this booking?");
if (sure) {
  console.log("Cancelled");
} else {
  console.log("Kept");
}
```

Como `confirm()` devuelve un booleano real, pase su resultado directamente a una condición `if`.

## `prompt(message, defaultValue)`: cadena o `null`

`prompt()` muestra un campo de texto junto con botones OK y Cancel. Un segundo argumento opcional rellena el campo de antemano. Su valor de retorno sigue tres casos estrictos:

| Acción del usuario | Valor devuelto |
|---|---|
| Escribe texto y pulsa OK | Ese texto como **`string`** |
| Deja el campo vacío y pulsa OK | Cadena vacía **`""`** |
| Pulsa Cancel o cierra el cuadro | **`null`** |

De aquí salen dos reglas esenciales: primero, `prompt()` **siempre** devuelve una cadena al pulsar OK (aunque escriban dígitos), así que convierta números con `Number()`. Segundo, compruebe `answer === null` **antes** de llamar a `.trim()` o leer `.length`, ya que invocar métodos sobre `null` lanza un `TypeError`.

```js
const answer = prompt("How many seats?", "1");
console.log(typeof answer);
const seats = Number(answer);
console.log(seats + 1);
```

Si el usuario acepta el valor inicial `"1"`, la salida es `string` y `2`. Sin `Number()`, `"1" + 1` evaluaría a `"11"`.

:::predict Prediga el resultado: un usuario deja `prompt("Enter code")` completamente vacío y pulsa OK. ¿El valor devuelto es `null`, `undefined` o `""`?
Es `""` (una cadena vacía). `prompt()` devuelve `null` únicamente cuando el usuario pulsa Cancel o cierra el cuadro sin confirmar.
:::

## Validar entradas de `prompt()` de forma limpia

Un asistente defensivo comprueba los cuatro resultados posibles en orden: Cancel (`null`), texto en blanco (`""`), texto no numérico (`NaN`) y número válido:

```js
function askSeats() {
  const answer = prompt("How many seats?");
  if (answer === null) {
    return "cancelled";
  }
  const text = answer.trim();
  if (text === "") {
    return "empty";
  }
  const seats = Number(text);
  if (Number.isNaN(seats)) {
    return "not a number";
  }
  return seats;
}
```

Cada rama maneja una acción distinta del usuario sin lanzar `TypeError` ni propagar `NaN`.

## Recorrido práctico: herramienta interna de cancelación corregida

Tomas corrige el fallo comprobando `name === null` a la izquierda de `||` para que la evaluación en cortocircuito omita `name.trim()` al pulsar Cancel:

```js
const name = prompt("Customer name?");
if (name === null || name.trim() === "") {
  alert("No name given. Nothing was changed.");
} else {
  const cancel = confirm("Cancel the booking for " + name.trim() + "?");
  if (cancel) {
    alert("Booking cancelled for " + name.trim());
  } else {
    alert("Booking kept for " + name.trim());
  }
}
```

Para calcular el precio de los asientos, verifica `typeof seats === "number"` antes de multiplicar:

```js
const seats = askSeats();
if (typeof seats === "number") {
  const total = seats * 12.5;
  alert("Total: " + total + " EUR");
} else {
  alert("Please try again: " + seats);
}
```

Si alguien escribe `4`, el cuadro muestra `Total: 50 EUR`. Si escribe `"four"`, `askSeats()` devuelve `"not a number"` y se muestra `Please try again: not a number`.

### Nota de diseño y trazado de cada acción de `prompt()`

Como `alert`, `confirm` y `prompt` congelan la pestaña del navegador y no se pueden estilizar ni automatizar fácilmente, los equipos modernos los reservan para prototipos rápidos. Observe que el orden de las comprobaciones en `if (name === null || name.trim() === "")` es decisivo: invertirlo fallaría al instante cuando el usuario pulsa Cancel.

### Trazar paso a paso cada acción del usuario en `prompt()`

Para preguntas del examen, siga cada acción por separado:

- **Escribir `"42"` y pulsar OK:** devuelve cadena `"42"` (`typeof` es `"string"`).
- **Escribir `"   "` y pulsar OK:** devuelve `"   "`; `trim()` la vuelve `""` antes de `Number()`.
- **Vaciar el campo y pulsar OK:** devuelve `""` (falsy, pero ni `null` ni `undefined`).
- **Pulsar Cancel o Escape:** devuelve `null`; llamar a `.trim()` o leer `.length` lanza `TypeError`.

### Probar la lógica de los cuadros en Node.js

Separar la lógica de validación en una función pura que reciba una cadena hace posible probar todos esos casos en Node.js con `null`, `""`, `"   "`, `"abc"` y `"4"` sin simular objetos del navegador.


### Probar la lógica de decisión en Node sin fingir que existen los cuadros

El navegador proporciona `prompt()`, pero Node no. Mantenga pequeña la llamada dependiente del entorno y pase su resultado a una función pura que pueda probarse en el servidor o en una prueba unitaria. La función separa de forma intencionada la cancelación, el texto vacío, los números no válidos y las cantidades positivas válidas de asientos.

```js
function parseSeats(answer) {
  if (answer === null) return { status: "cancelled" };
  const text = answer.trim();
  if (text === "") return { status: "empty" };
  const seats = Number(text);
  if (!Number.isInteger(seats) || seats <= 0) return { status: "invalid" };
  return { status: "ok", seats };
}
for (const answer of [null, "", "   ", "abc", "4", "0"]) {
  console.log(answer, parseSeats(answer));
}
```

Los resultados esperados son `cancelled` al pulsar Cancel, `empty` tanto para una entrada vacía como para una entrada de espacios, `invalid` para `"abc"` y `"0"`, y `{ status: "ok", seats: 4 }` para `"4"`. Si se acepta el cuadro con el campo vacío, devuelve `""`, no `null`; Cancel devuelve `null`. El orden importa: llamar a `.trim()` antes de comprobar el valor nulo lanza `TypeError`. Aceptar solo enteros positivos es una regla del producto para este ejemplo de asientos, no una característica especial de `prompt()`. Si cero asientos tiene un significado válido en otra función, la condición de validación debe seguir esa política.

Un adaptador pequeño del navegador puede llamar al cuadro y pasar su resultado: `const result = parseSeats(prompt("How many seats?"));`. En una página real, prefiera un formulario para que la persona pueda corregir la entrada sin cerrar repetidamente un cuadro bloqueante. Sin embargo, para una incidencia de compatibilidad, siga las tres API por separado: `alert()` devuelve `undefined`, `confirm()` devuelve un booleano y `prompt()` devuelve una cadena o `null`. No pruebe estos métodos del navegador en Node; pruebe allí la decisión pura de análisis y verifique manualmente el adaptador en un navegador. Esta separación permite probar rechazos reales sin inventar un objeto global `window`.

:::warning Errores con cuadros de diálogo del navegador
- **Asumir que `prompt()` devuelve un número si escriben dígitos.** Siempre devuelve cadena (o `null` al cancelar).
- **Llamar a `answer.trim()` antes de comprobar `answer === null`.** Pulsar Cancel lanza `TypeError`.
- **Confundir `""` con `null`.** OK vacío devuelve `""`; Cancel devuelve `null`.
- **Llamar a estos cuadros en Node.js.** Lanza `ReferenceError` porque `window` no existe fuera del navegador.
- **Guardar el retorno de `alert()`.** Siempre es `undefined`.
:::

:::exam-lens Qué evalúa JSE-3.2
Espere preguntas sobre el valor exacto devuelto por `alert()` (`undefined`), `confirm()` (`true`/`false`) y `prompt()` (`string`, `""` o `null`), por qué las entradas numéricas requieren `Number()`, cómo el cortocircuito con `null` evita `TypeError`, y el hecho de que estos cuadros son bloqueantes y exclusivos del navegador.
:::

## Repaso rápido

- `alert`, `confirm` y `prompt` pertenecen al objeto `window` del navegador y bloquean la ejecución hasta cerrarse.
- `alert()` devuelve `undefined`; `confirm()` devuelve un booleano; `prompt()` devuelve una cadena (incluida `""`) o `null` al cancelar.
- Compruebe siempre `=== null` antes de llamar métodos de cadena sobre el resultado de `prompt()`.
- Convierta respuestas numéricas de `prompt()` con `Number()` y valide con `Number.isNaN()`.
