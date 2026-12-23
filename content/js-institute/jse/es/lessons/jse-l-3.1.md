---
id: jse-l-3.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.1]
lang: es
title: "Operadores aritméticos y de asignación"
summary: "Los operadores aritméticos (suma, resta, multiplicación, división, resto y exponenciación), el incremento y el decremento en forma prefija y postfija, y los operadores de asignación con sus formas compuestas."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Expressions_and_operators
    title: "Expressions and operators (MDN)"
    checked: 2026-12-06
    expect: ["assignment", "precedence"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Remainder
    title: "Remainder (%) (MDN)"
    checked: 2026-12-06
    expect: ["remainder"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Exponentiation
    title: "Exponentiation (**) (MDN)"
    checked: 2026-12-06
    expect: ["exponent"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Increment
    title: "Increment (++) (MDN)"
    checked: 2026-12-06
    expect: ["increment"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Assignment
    title: "Assignment (=) (MDN)"
    checked: 2026-12-06
    expect: ["assignment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tarea: calculadora para dividir gastos muestra conteo desfasado e Infinity
El sitio de reservas necesita una calculadora para dividir cuentas: obtener un subtotal, sumar comisión, repartir el total entre amigos, decidir si el número de asientos es par o impar y llevar un contador de visitas. En la primera prueba surgen dos defectos. Primero, un mensaje imprime `Coming: 3` en lugar de `4` justo tras `friendsComing++`. Segundo, indicar un grupo de `0` personas muestra `Infinity` en vez de un error. Resolver ambos requiere conocer con precisión los operadores aritméticos, de incremento y de asignación compuesta.
:::

## Operadores aritméticos principales

Un **operador** realiza un cálculo sobre uno o más valores (**operandos**). Los operadores unarios actúan sobre un operando (`-x`, `+x`), mientras que los binarios actúan sobre dos (`a + b`).

| Operador | Nombre | Ejemplo | Resultado |
|---|---|---|---|
| `+` | Suma (o concatenación de texto) | `7 + 2` | `9` |
| `-` | Resta | `7-2` | `5` |
| `*` | Multiplicación | `7 * 2` | `14` |
| `/` | División | `7 / 2` | `3.5` |
| `%` | Resto (módulo) | `7 % 2` | `1` |
| `**` | Exponenciación | `2 ** 3` | `8` |

```js
console.log(7 + 2);
console.log(7 * 2);
console.log(7 / 2);
console.log(7 % 2);
console.log(2 ** 10);
console.log(10 % 3);
console.log(-7 % 3);
```

Salida: `9`, `14`, `3.5`, `1`, `1024`, `1` y `-1`.

JavaScript no tiene operador separado de división entera; `7 / 2` siempre devuelve `3.5`. Para obtener un entero, redondee explícitamente con `Math.floor()` (hacia menos infinito), `Math.ceil()` (hacia más infinito), `Math.round()` (entero más cercano) o `Math.trunc()` (corta los decimales hacia cero).

El operador de **resto** (`%`) devuelve lo que sobra tras dividir, conservando el **signo del operando izquierdo** (`-7 % 3` es `-1`). Sus usos más frecuentes son comprobar paridad (`n % 2 === 0` para pares) y envolver índices (`index % 5` queda entre `0` y `4`).

El operador de **exponenciación** (`**`) es **asociativo por la derecha**, de modo que `2 ** 3 ** 2` se agrupa como `2 ** (3 ** 2)` y evalúa a `512`, no `64`.

## División entre cero y comportamiento de redondeo

A diferencia de lenguajes que lanzan excepciones al dividir entre cero, JavaScript sigue las reglas IEEE 754:

```js
console.log(5 / 0);
console.log(-5 / 0);
console.log(0 / 0);
console.log("abc" * 2);
console.log(Math.floor(7 / 2));
console.log(Math.round(2.5));
console.log(Math.trunc(-2.7));
```

Salida: `Infinity`, `-Infinity`, `NaN`, `NaN`, `3`, `3` y `-2`. Cuando divida por una entrada del usuario, valide contra `0` antes o compruebe el resultado con `Number.isFinite()`.

El menos unario (`-x`) cambia el signo. El más unario (`+x`) convierte su operando a número (`+"5"` evalúa a `5`). Ambos tienen mayor precedencia que los operadores aritméticos binarios.

## Incremento y decremento prefijo frente a postfijo

`++` suma `1` a una variable numérica y `--` resta `1`. Ambas formas mutan la variable, pero devuelven valores distintos dentro de una expresión más grande:

- **Postfijo (`x++` / `x--`):** evalúa al valor **anterior** y después actualiza la variable.
- **Prefijo (`++x` / `--x`):** actualiza primero la variable y después evalúa al valor **nuevo**.

```js
let a = 5;
const b = a++;
console.log(a, b);
let c = 5;
const d = ++c;
console.log(c, d);
```

Salida: `6 5` y `6 6`. Usados como sentencia independiente (`visits++;` o `++visits;`), ambos producen el mismo efecto. Para facilitar la revisión de código, evite incrustar `++` o `--` dentro de expresiones complejas o llamadas a `console.log()`.

## Operadores de asignación y asignación compuesta

La asignación simple (`=`) guarda el valor derecho en la variable izquierda y evalúa al valor asignado. Es asociativa por la derecha (`a = b = 3` asigna `3` a ambas). Los **operadores de asignación compuesta** combinan una operación aritmética con la reasignación:

| Operador | Equivalente | Ejemplo (inicio `x = 10`) | `x` resultante |
|---|---|---|---|
| `+=` | `x = x + 5` | `x += 5` | `15` |
| `-=` | `x = x-5` | `x -= 5` | `5` |
| `*=` | `x = x * 5` | `x *= 5` | `50` |
| `/=` | `x = x / 5` | `x /= 5` | `2` |
| `%=` | `x = x % 3` | `x %= 3` | `1` |
| `**=` | `x = x ** 2` | `x **= 2` | `100` |

`+=` también concatena cadenas (`label += " EUR"`). Ningún operador de asignación compuesta puede aplicarse a una variable `const`, porque intenta reasignar y lanza un `TypeError`.

:::predict Prediga la salida: `let n = 4; console.log(n++ + ++n, n);`
Imprime `10 6`. `n++` evalúa a `4` e incrementa `n` a `5`. Luego `++n` incrementa `n` a `6` y evalúa a `6`. Sumar `4 + 6` da `10` y `n` termina valiendo `6`.
:::

## Recorrido práctico: construir la calculadora para dividir cuentas

Tomas guarda los precios en céntimos enteros para evitar errores decimales IEEE 754:

```js
const subtotalCents = 4500;
const feePercent = 5;
let totalCents = subtotalCents;
totalCents += subtotalCents * feePercent / 100;
console.log(totalCents);

const friends = 4;
const shareCents = Math.ceil(totalCents / friends);
console.log(shareCents);

const leftoverCents = shareCents * friends - totalCents;
console.log(leftoverCents);
```

Salida: `4725`, `1182` y `3`. Multiplicación y división se evalúan de izquierda a derecha antes de asignar con `+=`. Redondear cada parte hacia arriba garantiza cubrir la cuenta y reporta los `3` céntimos sobrantes en `leftoverCents`.

Después implementa la comprobación de paridad de asientos y el contador de visitas:

```js
const seats = 7;
console.log(seats % 2 === 0 ? "even" : "odd");

let visits = 0;
visits++;
visits++;
visits += 10;
console.log(visits);

let label = "Seats: ";
label += seats;
console.log(label);
```

Salida: `odd`, `12` y `Seats: 7`.

Finalmente reproduce y corrige el fallo postfijo de la incidencia:

```js
let friendsComing = 3;
console.log("Coming: " + friendsComing++);
console.log("Now: " + friendsComing);
```

Salida: `Coming: 3` y luego `Now: 4`. Mover `friendsComing++;` a su propia línea antes del registro garantiza que el conteo mostrado refleje la lista actualizada.

### Revisión de código: proteger casos numéricos límite

En revisiones de calculadoras, Tomas vigila dos detalles adicionales. Primero, `Math.trunc(-2.7)` devuelve `-2`, mientras que `Math.floor(-2.7)` devuelve `-3`; elegir la función incorrecta altera totales en devoluciones o créditos. Segundo, comprobar `if (friends <= 0)` antes de dividir impide que `Infinity` o `NaN` lleguen a correos o bases de datos.

También compruebe el tipo inicial del acumulador: iniciar `let total = "";` en lugar de `let total = 0;` convierte cada `+=` posterior en concatenación de cadenas, transformando `10` más `5` en `"105"` sin lanzar error.


### Revisión de incidencia: hacer auditable el reparto antes de enviarlo

El ticket de soporte indica que el total es correcto, pero el importe por persona queda un céntimo por encima y la página a veces muestra `Infinity`. Siga el cálculo con valores intermedios con nombre en vez de comprimirlo en una sola expresión. Primero determine qué promete el producto: en este caso, cada persona paga una cantidad entera de céntimos y el sobrante se informa, no se descarta en silencio. Después, rechace tamaños de grupo no válidos antes de dividir.

```js
function splitBill(subtotalCents, feePercent, friends) {
  if (!Number.isInteger(friends) || friends <= 0) return null;
  const feeCents = Math.round(subtotalCents * feePercent / 100);
  const totalCents = subtotalCents + feeCents;
  const shareCents = Math.ceil(totalCents / friends);
  return { totalCents, shareCents, extraCents: shareCents * friends - totalCents };
}
console.log(splitBill(4500, 5, 4));
console.log(splitBill(4500, 5, 0));
```

La primera llamada acepta el caso del ticket y produce `{ totalCents: 4725, shareCents: 1182, extraCents: 3 }`; la segunda rechaza un reparto entre cero personas con `null`, antes de que la división produzca `Infinity`. El redondeo explícito de la tarifa es una decisión del negocio porque un porcentaje puede dar fracciones de céntimo. `Math.round`, `Math.floor`, `Math.ceil` y `Math.trunc` difieren con valores negativos, por lo que el proceso de reembolso necesita una regla y pruebas propias.

Al revisar asignaciones compuestas, compruebe el tipo inicial y el punto de modificación. `totalCents += feeCents` se entiende bien si ambos operandos son números y la variable debe cambiar. `const totalCents = ...` es más seguro si el total no debe cambiar después. No esconda un cambio de estado en un mensaje como `"Coming: " + friendsComing++`; la expresión muestra el contador anterior. En una corrección clara, incremente en una línea y registre el estado nuevo después. Por último, pruebe casos aceptados, como cuatro personas, y casos rechazados, como cero, un número negativo y un número fraccionario. Así se detecta el error de límite que una prueba normal no encuentra.

:::warning Errores con operadores aritméticos
- **Suponer que `7 / 2` devuelve `3`.** En JavaScript la división siempre produce decimales (`3.5`). Use `Math.floor()` o `Math.trunc()` para enteros.
- **Confundir `%` con porcentaje.** `%` calcula el resto, no el porcentaje. Use `value * percent / 100`.
- **Esperar que dividir entre cero lance error.** Produce `Infinity`, `-Infinity` o `NaN`. Valide los divisores.
- **Mezclar `x++` dentro de registros o expresiones.** La forma postfija devuelve el valor anterior antes de incrementar.
- **Olvidar que `**` asocia por la derecha.** `2 ** 3 ** 2` equivale a `512`, no `64`.
:::

:::exam-lens Qué evalúa JSE-3.1 (aritmética y asignación)
Espere preguntas de evaluación sobre el signo del resto (`-7 % 3`), exponenciación asociativa por la derecha (`**`), valores devueltos por `++`/`--` prefijo y postfijo, expansión de asignaciones compuestas (`+=`, `%=`, `**=`) y resultados IEEE 754 de división entre cero (`Infinity`, `-Infinity`, `NaN`).
:::

## Repaso rápido

- Los operadores aritméticos principales son `+`, `-`, `*`, `/`, `%` y `**`.
- Dividir entre cero devuelve `Infinity` o `-Infinity`; `0 / 0` devuelve `NaN`.
- `x++` devuelve el valor anterior y actualiza `x`; `++x` actualiza primero y devuelve el valor nuevo.
- `%` conserva el signo del operando izquierdo; `**` se agrupa de derecha a izquierda.
- Las asignaciones compuestas (`+=`, `-=`, `*=`, `/=`, `%=`, `**=`) no pueden modificar enlaces `const`.
