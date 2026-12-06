---
id: jse-l-3.1
exam: jse
lang: es
title: "Operadores aritméticos y de asignación"
summary: "Los operadores aritméticos (suma, resta, multiplicación, división, resto y exponenciación), el incremento y el decremento en forma prefija y postfija, y los operadores de asignación con sus formas compuestas."
---

## Escenario

El sitio de reservas necesita una pequeña calculadora de precios. Tomas debe calcular un subtotal, añadir una tarifa de servicio, dividir el total entre amigos, decidir si el número de asientos es impar o par para un plano de asientos, y llevar un contador de visitas a la página. Cada una de estas tareas es una operación aritmética o de asignación sencilla. El ticket parece fácil, pero la primera prueba muestra que `friends++` da un número inesperado en un mensaje, y que `total / 0` no provoca un fallo. Para corregir ambas cosas, Tomas necesita una idea precisa de lo que hace cada operador.

## Lo que necesita saber

### Operadores y operandos

Un **operador** es un símbolo que realiza una operación. Los valores sobre los que actúa son sus **operandos**. Un operador con dos operandos, como `a + b`, es **binario**. Un operador con un solo operando, como `-a`, es **unario**. Una expresión formada por operadores y operandos produce un valor.

### Los operadores aritméticos

|| Operador | Nombre | Ejemplo | Resultado |
||---|---|---|---|
|| `+` | Suma (y unión de cadenas) | `7 + 2` | `9` |
|| `-` | Resta | `7-2` | `5` |
|| `*` | Multiplicación | `7 * 2` | `14` |
|| `/` | División | `7 / 2` | `3.5` |
|| `%` | Resto | `7 % 2` | `1` |
|| `**` | Exponenciación | `2 ** 3` | `8` |

```js
console.log(7 + 2);
console.log(7 * 2);
console.log(7 / 2);
console.log(7 % 2);
console.log(2 ** 10);
console.log(10 % 3);
console.log(-7 % 3);
```

La salida es `9`, `14`, `3.5`, `1`, `1024`, `1` y `-1`. La división siempre devuelve un resultado decimal cuando los números no se dividen exactamente, porque JavaScript no tiene una división entera aparte. Para obtener un resultado entero, redondee con `Math.floor()` (redondeo hacia abajo), `Math.ceil()` (redondeo hacia arriba), `Math.round()` (al más cercano) o `Math.trunc()` (eliminar los decimales).

El operador de **resto** `%` devuelve lo que queda después de la división. Su signo sigue al **primer** operando, así que `-7 % 3` es `-1`. El uso típico es la prueba de par e impar: `n % 2 === 0` es verdadero para los números pares. También se usa para dar la vuelta a un contador, por ejemplo `index % 5` siempre está entre 0 y 4.

El operador de **exponenciación** `**` eleva el operando izquierdo a la potencia del derecho. `2 ** 3` significa 2 por 2 por 2. Agrupa de derecha a izquierda, así que `2 ** 3 ** 2` es `2 ** 9`, que es `512`.

### Resultados especiales

Dividir entre cero no provoca un error en JavaScript. Produce `Infinity` (o `-Infinity`), y `0 / 0` produce `NaN`. Una operación aritmética sobre un valor que no puede ser un número también da `NaN`.

```js
console.log(5 / 0);
console.log(-5 / 0);
console.log(0 / 0);
console.log("abc" * 2);
console.log(Math.floor(7 / 2));
console.log(Math.round(2.5));
console.log(Math.trunc(-2.7));
```

La salida es `Infinity`, `-Infinity`, `NaN`, `NaN`, `3`, `3` y `-2`. Si un resultado se va a mostrar a un usuario, compruébelo antes con `Number.isFinite()`.

### Menos unario y más unario

El menos unario cambia el signo: `-x`. El más unario convierte su operando en número: `+"5"` es `5`. Ambos tienen mayor prioridad que los operadores binarios.

### Incremento y decremento

El operador `++` suma uno a una variable, y `--` resta uno. Cada uno tiene dos formas.

- **Postfija** (`x++`): la expresión devuelve el valor **anterior**, y después cambia la variable.
- **Prefija** (`++x`): primero cambia la variable, y la expresión devuelve el valor **nuevo**.

```js
let a = 5;
const b = a++;
console.log(a, b);
let c = 5;
const d = ++c;
console.log(c, d);
```

La salida es `6 5` y `6 6`. Después de cualquiera de las dos formas, la variable en sí contiene el valor nuevo. La diferencia solo importa si usa el valor de la expresión. Una línea que dice solo `visits++;` se comporta igual que `++visits;`. Como la diferencia es fácil de leer mal, muchos equipos usan los operadores solo como sentencias separadas.

### Operadores de asignación

La asignación básica `=` guarda el valor de la derecha en la variable de la izquierda. También devuelve el valor asignado, y agrupa de derecha a izquierda, así que `a = b = 3` asigna ambas. Los operadores de **asignación compuesta** combinan una operación con una asignación.

|| Operador | Equivale a | Ejemplo (inicio `x = 10`) | Nuevo `x` |
||---|---|---|---|
|| `+=` | `x = x + 5` | `x += 5` | `15` |
|| `-=` | `x = x-5` | `x -= 5` | `5` |
|| `*=` | `x = x * 5` | `x *= 5` | `50` |
|| `/=` | `x = x / 5` | `x /= 5` | `2` |
|| `%=` | `x = x % 3` | `x %= 3` | `1` |
|| `**=` | `x = x ** 2` | `x **= 2` | `100` |

El operador `+=` también une cadenas: `message += " more"` añade texto al final. No se puede usar una asignación compuesta sobre un `const`, porque asigna un valor.

## Cómo funciona en la práctica

Tomas escribe la calculadora. Los precios se guardan en céntimos enteros para que no aparezcan errores decimales, y los porcentajes se aplican con aritmética entera.

```js
const subtotalCents = 4500;
const feePercent = 5;
let totalCents = subtotalCents;
totalCents += subtotalCents * feePercent / 100;
console.log(totalCents);

const friends = 4;
const shareCents = Math.ceil(totalCents / friends);
console.log(shareCents);

const leftoverCents = shareCents * friends-totalCents;
console.log(leftoverCents);
```

La salida es `4725`, `1182` y `3`. La tarifa de servicio del 5 por ciento añade 225 céntimos. El total se divide entre cuatro y se redondea hacia arriba, así que cada amigo paga 1182 céntimos, y el grupo paga tres céntimos de más, que el código muestra como `leftoverCents`. La multiplicación y la división en `subtotalCents * feePercent / 100` se ejecutan de izquierda a derecha y antes del `+=`.

Después añade la lógica de asientos y el contador de visitas.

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

La salida es `odd`, `12` y `Seats: 7`. La prueba con `%` muestra que siete es impar, el contador llega a 12, y `+=` con una cadena une el número como texto.

Su primer error era esta línea, que ahora entiende.

```js
let friendsComing = 3;
console.log("Coming: " + friendsComing++);
console.log("Now: " + friendsComing);
```

La salida es `Coming: 3` y `Now: 4`. La forma postfija devolvió el valor anterior dentro del texto. Cambia el código para que el contador aumente en su propia línea, y el mensaje use el valor final. La calculadora se entrega con una prueba que cubre la división entre cero, porque un tamaño de grupo igual a cero produciría `Infinity` en la página.

## Errores comunes

- **Esperar división entera.** `7 / 2` es `3.5`. Use `Math.floor()` o `Math.trunc()` cuando necesite un número entero.
- **Leer `%` como porcentaje.** Es el resto. Un porcentaje es `value * percent / 100`.
- **Usar `x++` dentro de una expresión más grande sin pensarlo.** Devuelve el valor anterior. Use `++x` o una línea separada.
- **Olvidar que dividir entre cero no falla.** El resultado es `Infinity` o `NaN`, y puede llegar a la página.
- **Usar `+=` sobre una cadena cuando quería un número.** El código del estilo `"5" += 1` produce texto. Convierta primero.
- **Suponer que `-7 % 3` es positivo.** El signo sigue al operando izquierdo.

## Enfoque del examen

- Calcule resultados de expresiones aritméticas, incluidos `%`, `**` y la división entre cero.
- Distinga la forma prefija de la postfija y prediga tanto la variable como el valor de la expresión.
- Desarrolle asignaciones compuestas como `+=` y `*=`.
- Conozca los resultados `Infinity`, `-Infinity` y `NaN`.
- Use `%` para comprobar si un número es par o impar.

## Resumen

- Los operadores aritméticos son `+`, `-`, `*`, `/`, `%` y `**`. La división da decimales, y `%` da un resto.
- Dividir entre cero da `Infinity`, y `0 / 0` da `NaN`.
- `x++` devuelve el valor anterior, `++x` devuelve el nuevo, y ambos cambian la variable.
- Las asignaciones compuestas como `+=` combinan una operación y una asignación.
- `**` agrupa de derecha a izquierda, y `+=` también une cadenas.
- Redondee con `Math.floor`, `Math.ceil`, `Math.round` o `Math.trunc` para obtener números enteros.
