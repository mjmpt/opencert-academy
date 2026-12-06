---
id: jse-l-4.1
exam: jse
lang: es
title: "Decisiones con if, else if, else y el operador condicional"
summary: "Cómo elegir entre acciones con if, else if y else, cómo se evalúan las condiciones, y cómo el operador condicional (ternario) y las llaves de bloque mantienen el código claro."
---

## Escenario

El sitio de reservas debe mostrar un precio de entrada que depende de la edad: gratis para menores de 5 años, precio infantil de 5 a 17 años, precio de adulto de 18 a 64 años y precio de persona mayor desde los 65 años. También debe imprimir un mensaje sobre la previsión del tiempo y una etiqueta "Open" o "Closed". Tomás escribe el cálculo de precios con varias sentencias `if` separadas, y la página muestra dos precios para un cliente de 70 años. La solución es una cadena de `else if`. La misma lección cubre la forma corta del ternario para la etiqueta de abierto y cerrado.

## Lo que necesita saber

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

|| Necesidad | Uso |
||---|---|
|| Ejecutar código solo si algo es verdadero | `if` |
|| Dos caminos de código | `if ... else` |
|| Varios resultados excluyentes | `if ... else if ... else` |
|| Elegir un valor para una variable | `condition ? a : b` |

## Cómo funciona en la práctica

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

## Errores comunes

- **Usar sentencias `if` separadas para casos excluyentes.** Varias pueden ser verdaderas a la vez. Use `else if`.
- **Colocar las comprobaciones en el orden incorrecto.** Gana la primera condición verdadera, así que el orden cambia el resultado.
- **Omitir las llaves.** Solo la primera línea pertenece al `if`. Use siempre llaves.
- **Escribir `=` en lugar de `===`.** Asigna, y el resultado es truthy. El bloque siempre se ejecuta.
- **Error de un paso en el límite.** `age > 18` y `age >= 18` difieren para 18. Pruebe los valores límite.
- **Anidar ternarios.** Son difíciles de leer. Cambie a `if`.

## Enfoque del examen

- Siga qué rama de una cadena `if` / `else if` / `else` se ejecuta para una entrada dada.
- Prediga el efecto de una llave que falta y de `=` dentro de una condición.
- Use valores truthy y falsy como condiciones.
- Reescriba un `if` / `else` simple como expresión condicional, y viceversa.
- Elija `<` o `<=` y `>` o `>=` para valores límite.

## Resumen

- `if` ejecuta un bloque cuando la condición es truthy, y `else` se ejecuta cuando no lo es.
- Una cadena `else if` ejecuta la primera rama verdadera y omite el resto.
- Escriba siempre llaves alrededor de los bloques.
- `=` asigna y `===` compara. Confundirlos es un error frecuente.
- `condition ? a : b` devuelve uno de dos valores y es adecuado para elecciones cortas.
- Pruebe los valores límite de cada rango.
