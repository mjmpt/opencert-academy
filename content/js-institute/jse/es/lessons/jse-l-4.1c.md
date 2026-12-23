---
id: jse-l-4.1c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: es
title: "Bucles: while, do...while, for, break y continue"
summary: "Cómo repetir código con while, do...while y for, cómo funcionan los contadores y las condiciones de los bucles, cómo break y continue modifican un bucle, y cómo evitar bucles infinitos y errores de un paso."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Loops_and_iteration
    title: "Loops and iteration (MDN)"
    checked: 2026-12-06
    expect: ["for statement", "do...while"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/while
    title: "while (MDN)"
    checked: 2026-12-06
    expect: ["while"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/do...while
    title: "do...while (MDN)"
    checked: 2026-12-06
    expect: ["do...while"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for
    title: "for (MDN)"
    checked: 2026-12-06
    expect: ["for"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/continue
    title: "continue (MDN)"
    checked: 2026-12-06
    expect: ["continue"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: un bucle infinito congela la pestaña del calendario de reservas
El sitio de reservas debe imprimir una lista de los próximos siete días para el widget de calendario, sumar los precios de un carrito, pedir al usuario un número de asientos válido hasta que la respuesta sea aceptable, y encontrar el primer espectáculo agotado en una lista. Cada tarea repite el mismo código varias veces, y por eso hace falta un **bucle**. Tomás elige `for` para el calendario, `while` para la suma, `do...while` para el prompt y `break` para la búsqueda. En su primer intento, un bucle nunca termina y congela la pestaña del navegador. La lección explica los bucles y cómo mantenerlos bajo control.
:::

## Repetir tareas con `while`, `do...while` y `for`

### Por qué usar bucles

Un **bucle** repite un bloque de código mientras se cumpla una condición. Cada pasada por el bloque es una **iteración**. Los bucles evitan copiar código, y funcionan con listas de cualquier tamaño.

### while

El bucle `while` comprueba la condición **antes** de cada iteración. Si la condición es falsy al principio, el cuerpo nunca se ejecuta.

```js
let count = 3;
while (count > 0) {
  console.log("count is " + count);
  count--;
}
console.log("done");
```

La salida es `count is 3`, `count is 2`, `count is 1` y `done`. El cuerpo debe cambiar algo de lo que depende la condición, aquí `count--`. Si no lo hace, el bucle es **infinito**. Un bucle como `while (true)` se ejecuta para siempre, a menos que el cuerpo use `break` o `return`.

### do...while

El bucle `do...while` ejecuta el cuerpo **primero** y comprueba la condición **después**. Siempre se ejecuta al menos una vez.

```js
let tries = 0;
do {
  tries++;
  console.log("try " + tries);
} while (tries < 1);
```

La salida es `try 1`. Un bucle `while (tries < 1)` daría la misma salida aquí, pero no se ejecutaría en absoluto si `tries` empezara en 1. El uso típico es una entrada que debe pedirse al menos una vez, como un prompt que se repite hasta que la respuesta es válida. Observe el punto y coma después del paréntesis de cierre de `while`.

```js
let value = 10;
do {
  console.log("body ran once with " + value);
} while (value < 5);
```

La salida es `body ran once with 10`, aunque la condición sea falsa desde el principio.

### for

El bucle `for` reúne las tres partes de control de un bucle con contador en una sola línea, separadas por punto y coma.

```js
for (let i = 0; i < 3; i++) {
  console.log("i is " + i);
}
```

Las partes son: la **inicialización** (`let i = 0`), que se ejecuta una vez antes del bucle; la **condición** (`i < 3`), que se comprueba antes de cada iteración; y la **actualización** (`i++`), que se ejecuta después de cada iteración. La salida es `i is 0`, `i is 1` y `i is 2`. Declare el contador con `let`, para que exista solo dentro del bucle. Cualquiera de las tres partes puede dejarse vacía, pero los puntos y coma deben mantenerse.

Un bucle `for` es la herramienta natural para recorrer un array por índice, y para contar hacia atrás o de paso en paso.

```js
const names = ["Ada", "Grace", "Linus"];
for (let i = 0; i < names.length; i++) {
  console.log(i + ": " + names[i]);
}
for (let n = 10; n > 0; n -= 4) {
  console.log(n);
}
```

La salida es `0: Ada`, `1: Grace`, `2: Linus`, y después `10`, `6` y `2`. La condición `i < names.length` se detiene un paso antes de la longitud, porque el último índice es `length-1`. Usar `<=` leería un índice que no existe y daría `undefined`.

### break

La sentencia `break` termina de inmediato el bucle **más cercano**. Lo siguiente que se ejecuta es el código que va después del bucle. Es la forma de detener una búsqueda cuando se encuentra el elemento.

```js
const shows = ["Hamlet", "Cats", "Chess", "Cats"];
let firstIndex = -1;
for (let i = 0; i < shows.length; i++) {
  if (shows[i] === "Cats") {
    firstIndex = i;
    break;
  }
}
console.log(firstIndex);
```

La salida es `1`. El bucle se detuvo en la primera coincidencia y no revisó los elementos posteriores.

### continue

La sentencia `continue` omite el resto de la **iteración actual** y continúa con la siguiente. En un bucle `for`, la parte de actualización sigue ejecutándose.

```js
for (let i = 1; i <= 5; i++) {
  if (i % 2 === 0) {
    continue;
  }
  console.log(i);
}
```

La salida es `1`, `3` y `5`. Se omitieron los números pares. En un bucle `while`, `continue` vuelve a la condición, así que la actualización debe ir antes, o el bucle quizá nunca termine.

### Bucles anidados

Un bucle dentro de otro ejecuta su ciclo completo en cada iteración del bucle externo. Un `break` termina solo el bucle interno. Dos bucles de tres iteraciones cada uno dan nueve ejecuciones del cuerpo interno.

```js
for (let row = 1; row <= 2; row++) {
  let line = "";
  for (let col = 1; col <= 3; col++) {
    line += row * col + " ";
  }
  console.log(line.trim());
}
```

La salida es `1 2 3` y `2 4 6`.

| Bucle | Comprueba la condición | Se ejecuta al menos una vez | Ideal para |
|---|---|---|---|
| `while` | Antes de cada pasada | No | Número desconocido de pasadas |
| `do...while` | Después de cada pasada | Sí | Entrada que debe pedirse una vez |
| `for` | Antes de cada pasada | No | Conteos, bucles por índice |

:::predict Prediga la salida: `let x = 10; do { x++; } while (x < 5); console.log(x);`
Imprime `11`. Un bucle `do...while` ejecuta su cuerpo una vez antes de comprobar la condición, así que `x` incrementa de `10` a `11` antes de que `11 < 5` detenga el bucle.
:::

## Laboratorio de código: corrija el bucle desfasado y añada salida anticipada

Corrija la condición para detenerse antes de `stock.length` (evitando leer `undefined` fuera de límites), declare `i` con `let` y salga pronto con `break` al encontrar el primer horario agotado (`0`).

```oca-lab
{
  "id": "jse-l-4-1c-loop-guard",
  "type": "code",
  "lang": "javascript",
  "file": "first-sold-out.js",
  "title": "Corregir condición desfasada, ámbito del contador y break temprano",
  "prompt": "Cambie var i por let i, corrija i <= stock.length a i < stock.length y añada break; tras asignar soldOutAt = i.",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "const stock = [5, 3, 0, 7, 0];\nlet soldOutAt = -1;\nfor (var i = 0; i <= stock.length; i++) {\n  if (stock[i] === 0) {\n    soldOutAt = i;\n  }\n}\nconsole.log(soldOutAt);",
  "hint": "Use let i = 0; i < stock.length; i++ y añada break; justo después de soldOutAt = i;.",
  "diagnostics": [
    { "match": "i\\s*<=\\s*stock\\.length", "why": "Error de un paso: stock[stock.length] es undefined. Use i < stock.length." },
    { "match": "for\\s*\\(\\s*var\\s+i", "why": "var filtra el contador fuera del bucle. Use let i." }
  ],
  "tests": [
    {
      "name": "Declarar contador con let y parar antes de length",
      "mustMatch": "for\\s*\\(\\s*let\\s+i\\s*=\\s*0\\s*;\\s*i\\s*<\\s*stock\\.length",
      "okMsg": "El contador tiene ámbito de bloque y permanece dentro de los límites válidos del arreglo.",
      "failMsg": "Escriba for (let i = 0; i < stock.length; i++)."
    },
    {
      "name": "Salir del bucle en la primera coincidencia con break",
      "mustMatch": "soldOutAt\\s*=\\s*i\\s*;\\s*break\\s*;",
      "okMsg": "El bucle se detiene en el índice 2 en vez de sobrescribirlo con el índice 4.",
      "failMsg": "Añada break; inmediatamente después de soldOutAt = i;."
    }
  ]
}
```

## Recorrido práctico: calendario, total del carrito, búsqueda y reintentos

Tomás completa las cuatro tareas. Primero el calendario y el total del carrito.

```js
const days = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
let calendar = "";
for (let i = 0; i < days.length; i++) {
  calendar += days[i] + (i < days.length-1 ? ", " : "");
}
console.log(calendar);

const prices = [12, 8, 15];
let total = 0;
let index = 0;
while (index < prices.length) {
  total += prices[index];
  index++;
}
console.log(total);
```

La salida es `Mon, Tue, Wed, Thu, Fri, Sat, Sun` y `35`. En el bucle `while`, `index++` es lo que termina el bucle. Su primer intento omitía esa línea, y el bucle nunca terminaba: la condición seguía siendo verdadera, y la pestaña se congelaba. La solución fue añadir la actualización, y desde entonces revisa cada bucle buscando la línea que lo acerca a su final.

Luego, la búsqueda del primer espectáculo agotado y un bucle que omite datos incorrectos.

```js
const stock = [5, 3, 0, 7, 0];
let soldOutAt = -1;
for (let i = 0; i < stock.length; i++) {
  if (stock[i] === 0) {
    soldOutAt = i;
    break;
  }
}
console.log(soldOutAt);

const raw = ["4", "x", "6", "", "2"];
let sum = 0;
for (let i = 0; i < raw.length; i++) {
  const n = Number(raw[i]);
  if (Number.isNaN(n) || raw[i] === "") {
    continue;
  }
  sum += n;
}
console.log(sum);
```

La salida es `2` y `12`. La búsqueda se detiene en el índice 2. El bucle de suma omite `"x"` y la cadena vacía, y solo suma `4`, `6` y `2`.

El bucle con `do...while` pide el dato hasta que la respuesta es aceptable. El código se ejecuta en un navegador.

```js
let seats;
do {
  seats = Number(prompt("How many seats (1 to 10)?"));
} while (Number.isNaN(seats) || seats < 1 || seats > 10);
console.log("Seats chosen: " + seats);
```

El cuadro de diálogo aparece al menos una vez, y vuelve a aparecer mientras el número esté fuera de rango. La herramienta se ha publicado, y el calendario, el total, la búsqueda y el prompt funcionan correctamente.

:::warning Errores comunes con bucles
- **Olvidar la actualización.** `while (i < 5)` sin `i++` nunca termina. Compruebe que cada bucle avanza hacia su final.
- **Error de un paso en la condición.** Use `i < array.length`, no `<=`, en los bucles por índice.
- **Usar `continue` en un `while` antes de la actualización.** El bucle puede quedarse con el mismo valor para siempre.
- **Declarar el contador de `for` con `var`.** Sigue siendo visible después del bucle. Use `let`.
- **Esperar que `break` salga de bucles anidados.** Solo termina el más cercano.
- **Olvidar que `do...while` siempre se ejecuta una vez.** Use `while` si el cuerpo debe omitirse para algunas entradas.
:::

:::exam-lens Qué evalúa JSE-4.1 (bucles)
- Siga un bucle y dé su salida, incluido el valor final del contador.
- Elija el bucle adecuado para una tarea descrita.
- Prediga el efecto de `break` y `continue`.
- Detecte un bucle infinito y un error de un paso.
- Sepa que `do...while` ejecuta su cuerpo al menos una vez.
:::

## Repaso rápido

- `while` comprueba primero, `do...while` comprueba al final, y `for` combina inicio, prueba y actualización.
- Un bucle necesita una forma de terminar: cambiar la condición o usar `break` o `return`.
- `break` sale del bucle más cercano. `continue` salta a la siguiente iteración.
- Recorra arrays con `i < array.length`.
- Declare los contadores con `let`.
- Pruebe el primer caso, el último y el caso vacío de cada bucle.
