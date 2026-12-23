---
id: jse-l-4.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: es
title: "Decisiones con if, else if, else y el operador condicional"
summary: "Cómo elegir entre acciones con if, else if y else, cómo se evalúan las condiciones, y cómo el operador condicional (ternario) y las llaves de bloque mantienen el código claro."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/if...else
    title: "if...else (MDN)"
    checked: 2026-12-23
    expect: ["if"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Control_flow_and_error_handling
    title: "Control flow and error handling (MDN)"
    checked: 2026-12-23
    expect: ["if...else", "switch"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Conditional_operator
    title: "Conditional operator (MDN)"
    checked: 2026-12-23
    expect: ["condition"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/isFinite
    title: "Number.isFinite() (MDN)"
    checked: 2026-12-23
    expect: ["non-numbers always return false"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: cliente de 70 años ve dos precios de entrada
El sitio de reservas debe mostrar un precio de entrada que depende de la edad: gratis para menores de 5 años, precio infantil de 5 a 17 años, precio de adulto de 18 a 64 años y precio de persona mayor desde los 65 años. También debe imprimir un mensaje sobre la previsión del tiempo y una etiqueta "Open" o "Closed". Tomás escribe el cálculo de precios con varias sentencias `if` separadas, y la página muestra dos precios para un cliente de 70 años. La solución es una cadena de `else if`. La misma lección cubre la forma corta del ternario para la etiqueta de abierto y cerrado.
:::

## Ramificación con `if`, `else if` y `else`

### La sentencia if

Una **sentencia `if`** ejecuta un bloque de código solo cuando la condición es truthy. La condición va entre paréntesis, y el código va entre llaves.

```js
const stock = 3;
if (stock > 0) {
  console.log("In stock");
}
console.log("Done");
```

La salida es `In stock` y `Done`. Si `stock` fuera `0`, solo se imprimiría `Done`. La condición puede ser cualquier expresión. El motor la convierte a booleano según las reglas de truthy y falsy, así que `if (name)` es falso para una cadena vacía.

### else

Un bloque `else` se ejecuta cuando la condición es falsy. Se ejecuta exactamente uno de los dos bloques.

```js
const age = 20;
if (age >= 18) {
  console.log("adult");
} else {
  console.log("minor");
}
```

La salida es `adult`.

### Cadenas de else if

Cuando hay más de dos resultados, encadene las comprobaciones con `else if`. El motor evalúa las condiciones **de arriba abajo** y ejecuta el bloque de la **primera** que sea verdadera. Después omite el resto de la cadena. Un `else` final gestiona todos los casos restantes.

```js
function ticketType(age) {
  if (age < 5) {
    return "free";
  } else if (age < 18) {
    return "child";
  } else if (age < 65) {
    return "adult";
  } else {
    return "senior";
  }
}
console.log(ticketType(3));
console.log(ticketType(5));
console.log(ticketType(17));
console.log(ticketType(18));
console.log(ticketType(70));
```

La salida es `free`, `child`, `child`, `adult` y `senior`. El orden de las comprobaciones es importante: como gana la primera comprobación verdadera, cada comprobación posterior solo necesita el límite inferior. El error del escenario venía de sentencias `if` separadas. Una persona de 70 años cumplía a la vez `age >= 18` y `age >= 65`, así que se imprimían dos precios.

### Use siempre llaves

Un `if` sin llaves controla solo la siguiente sentencia. Esto es válido, pero frágil.

```js
const logged = false;
if (logged)
  console.log("Welcome");
  console.log("Always printed");
```

La salida es `Always printed`, aunque la indentación sugiera que esa línea pertenece al `if`. Añadir una segunda línea a un `if` sin llaves es un error clásico. Use llaves, incluso para una sola línea.

### Condiciones: formas habituales

- Una comparación: `if (age >= 18)`.
- Una combinación: `if (isMember && age >= 18)`.
- Una prueba de valor: `if (name)` es verdadera para cualquier texto no vacío.
- Una negación: `if (!list.length)` es verdadera para una lista vacía.

Un error muy frecuente es escribir `=` en lugar de `===` en una condición. La sentencia `if (x = 5)` **asigna** 5 a `x`, y el resultado `5` es truthy, así que el bloque siempre se ejecuta.

```js
let x = 0;
if (x = 5) {
  console.log("always runs, x is " + x);
}
```

La salida es `always runs, x is 5`.

### Anidamiento y salida anticipada

Puede colocar un `if` dentro de otro. El anidamiento profundo es difícil de leer. En las funciones, a menudo puede usar primero un `return` para el caso fallido y mantener el camino principal sin niveles de sangría.

```js
function discount(isMember, seats) {
  if (!isMember) {
    return 0;
  }
  if (seats > 4) {
    return 20;
  }
  return 10;
}
console.log(discount(false, 6));
console.log(discount(true, 6));
console.log(discount(true, 2));
```

La salida es `0`, `20` y `10`.

### El operador condicional (ternario)

El **operador condicional** es el único operador con tres operandos: `condition ? valueIfTrue : valueIfFalse`. Es una expresión, así que devuelve un valor que puede guardar o imprimir.

```js
const hour = 14;
const label = hour >= 9 && hour < 17 ? "Open" : "Closed";
console.log(label);
console.log(`We are ${hour < 12 ? "morning" : "afternoon"}`);
```

La salida es `Open` y `We are afternoon`. Úselo para elecciones cortas de un valor. Para varios resultados o varias sentencias, use `if`. Un ternario dentro de otro ternario funciona, pero es difícil de leer.

| Necesidad | Uso |
|---|---|
| Ejecutar código solo si algo es verdadero | `if` |
| Dos caminos de código | `if ... else` |
| Varios resultados excluyentes | `if ... else if ... else` |
| Elegir un valor para una variable | `condition ? a : b` |

:::predict Prediga la salida: `let status = 0; if (status = 2) { console.log("ok", status); }`
Imprime `ok 2`. Escribir un solo `=` realiza una asignación en vez de comparación, guarda `2` en `status` y evalúa a `2` (truthy), así que la rama siempre se ejecuta.
:::

## Recorrido práctico: reescribir precios con pruebas límite

Tomás reescribe el cálculo de precios con una cadena y pone los números en constantes, para que los límites sean fáciles de cambiar.

```js
const CHILD_PRICE = 8;
const ADULT_PRICE = 15;
const SENIOR_PRICE = 11;

function priceFor(age) {
  if (Number.isNaN(age) || age < 0) {
    return "invalid age";
  } else if (age < 5) {
    return 0;
  } else if (age < 18) {
    return CHILD_PRICE;
  } else if (age < 65) {
    return ADULT_PRICE;
  }
  return SENIOR_PRICE;
}
console.log(priceFor(4));
console.log(priceFor(10));
console.log(priceFor(40));
console.log(priceFor(70));
console.log(priceFor(-1));
console.log(priceFor(NaN));
```

La salida es `0`, `8`, `15`, `11`, `invalid age` y `invalid age`. La primera rama protege contra datos incorrectos, así que las demás ramas pueden confiar en el número. Cada cliente obtiene exactamente un precio.

Después añade la etiqueta de apertura con el operador condicional, y un aviso cuando el stock es bajo.

```js
const hour = 18;
const stock = 2;
const status = hour >= 9 && hour < 17 ? "Open" : "Closed";
console.log(status);

if (stock === 0) {
  console.log("Sold out");
} else if (stock < 5) {
  console.log("Only " + stock + " left");
} else {
  console.log("Plenty left");
}
```

La salida es `Closed` y `Only 2 left`. El código de prueba cubre los valores límite 4, 5, 17, 18, 64 y 65, porque los errores en las condiciones suelen ser un error de un paso en el límite: `<` frente a `<=`. La pull request está aprobada, y desaparece el precio duplicado de la página.

### Notas de revisión sobre legibilidad y cláusulas de guarda

Al revisar lógica condicional, verifique tres puntos rápidamente. Primero, asegúrese de que las ramas mutuamente excluyentes usen `else if` en lugar de sentencias `if` independientes. Segundo, mantenga cláusulas de guarda para entradas inválidas (`Number.isNaN(age) || age < 0`) al principio de la función. Tercero, coloque llaves `{ ... }` en todo bloque `if`, incluso para una sola línea, para evitar fallos silenciosos al añadir una segunda sentencia más adelante.

### Validar las entradas antes de elegir una rama

Una cadena `else if` bien ordenada también necesita un contrato de entrada. Un campo de formulario llega como texto, aunque parezca una edad. Los operadores relacionales pueden convertir una cadena numérica como `"17"`, mientras que una cadena no válida se comporta de otra manera que un número. `Number.isFinite()` comprueba el tipo y que el número sea finito. Devuelve `false` para texto, `NaN` e infinito positivo o negativo, así que la guarda puede rechazar esos datos antes de evaluar los intervalos.

El ejemplo añade una cadena no válida y un valor infinito a los casos de edad. Ambos entran en la primera guarda. Un número válido llega a una sola rama de precio. Normalmente, el cliente debe analizar el formulario y comunicar los errores antes de llamar a esta función de negocio. Aun así, la función protege su propio contrato porque también puede llamarse desde pruebas, un trabajo de importación u otro módulo.

```js
function checkedPriceFor(age) {
  if (!Number.isFinite(age) || age < 0) {
    return "invalid age";
  } else if (age < 5) {
    return 0;
  } else if (age < 18) {
    return 8;
  } else if (age < 65) {
    return 15;
  }
  return 11;
}
console.log(checkedPriceFor(17));
console.log(checkedPriceFor("17"));
console.log(checkedPriceFor(Infinity));
```

La salida es `8`, `invalid age` e `invalid age`. `Number.isFinite()` no convierte la cadena a `17`. Es intencionado: análisis y validación son pasos distintos, de modo que la función no acepta en silencio una entrada mal formada. Si el analizador del formulario convierte el campo deliberadamente, quien llama puede pasar el número resultante después de comprobar el resultado de la conversión.

Para cada rama, anote los valores que deben entrar antes de escribir las comparaciones. Aquí, las edades desde cero hasta antes de cinco son gratuitas; de cinco a diecisiete se aplica el precio infantil; de dieciocho a sesenta y cuatro, el precio adulto; y desde sesenta y cinco, el precio sénior. Después, pruebe un valor anterior, igual y posterior a cada límite. Así se detecta tanto un umbral mal colocado como un `if` independiente que imprime un segundo precio. La cadena `else if` es apropiada porque los intervalos son excluyentes. Use `if` independientes solo cuando las acciones puedan ocurrir juntas, como registrar los mensajes «miembro» y «poco inventario».

:::warning Errores comunes en condicionales
- **Usar sentencias `if` separadas para casos excluyentes.** Varias pueden ser verdaderas a la vez. Use `else if`.
- **Colocar las comprobaciones en el orden incorrecto.** Gana la primera condición verdadera, así que el orden cambia el resultado.
- **Omitir las llaves.** Solo la primera línea pertenece al `if`. Use siempre llaves.
- **Escribir `=` en lugar de `===`.** Asigna, y el resultado es truthy. El bloque siempre se ejecuta.
- **Error de un paso en el límite.** `age > 18` y `age >= 18` difieren para 18. Pruebe los valores límite.
- **Anidar ternarios.** Son difíciles de leer. Cambie a `if`.
:::

:::exam-lens Qué evalúa JSE-4.1 (condicionales)
- Siga qué rama de una cadena `if` / `else if` / `else` se ejecuta para una entrada dada.
- Prediga el efecto de una llave que falta y de `=` dentro de una condición.
- Use valores truthy y falsy como condiciones.
- Reescriba un `if` / `else` simple como expresión condicional, y viceversa.
- Elija `<` o `<=` y `>` o `>=` para valores límite.
:::

## Repaso rápido

- `if` ejecuta un bloque cuando la condición es truthy, y `else` se ejecuta cuando no lo es.
- Una cadena `else if` ejecuta la primera rama verdadera y omite el resto.
- Escriba siempre llaves alrededor de los bloques.
- `=` asigna y `===` compara. Confundirlos es un error frecuente.
- `condition ? a : b` devuelve uno de dos valores y es adecuado para elecciones cortas.
- Pruebe los valores límite de cada rango.
