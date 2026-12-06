---
id: jse-l-3.1c
exam: jse
lang: es
title: "Operadores lógicos y precedencia de operadores"
summary: "Los operadores lógicos AND, OR, NOT y coalescencia nula, la evaluación en cortocircuito y los valores que devuelven, y el orden en que se ejecutan los operadores, con paréntesis de agrupación."
---

## Escenario

Una regla de descuento del sitio de reservas dice: "Los miembros reciben un descuento, o cualquiera que reserve más de cuatro asientos, pero nunca cuando la promoción está cerrada." Tomas escribe la condición en una sola línea y la prueba. Los clientes que no deberían recibir nada obtienen un descuento, y un cliente con una cantidad por defecto de cero ve "10 seats" por una expresión por defecto mal escrita. Ambos errores tienen que ver con los **operadores lógicos** y con el **orden** en que el motor ejecuta los operadores. Necesita aprender ambos temas, y saber cuándo añadir paréntesis.

## Lo que necesita saber

### AND, OR y NOT

Los tres operadores lógicos combinan condiciones booleanas.

|| Operador | Nombre | Resultado |
||---|---|---|
|| `&&` | AND | `true` solo si ambos lados son verdaderos |
|| `\|\|` | OR | `true` si al menos un lado es verdadero |
|| `!` | NOT | El valor opuesto |

```js
const isMember = true;
const seats = 2;
console.log(isMember && seats > 4);
console.log(isMember || seats > 4);
console.log(!isMember);
console.log(!(seats > 4));
```

La salida es `false`, `true`, `false` y `true`. Una tabla de verdad para dos entradas: AND es `true` solo para verdadero y verdadero. OR es `false` solo para falso y falso.

### Devuelven valores, no solo booleanos

Los operadores `&&` y `||` no siempre devuelven `true` o `false`. Devuelven **uno de los dos valores de sus operandos**. La regla: `&&` devuelve el primer operando si es falsy, y en caso contrario el segundo. `||` devuelve el primer operando si es truthy, y en caso contrario el segundo.

```js
console.log("a" && "b");
console.log("" && "b");
console.log("a" || "b");
console.log("" || "b");
console.log(0 || null);
console.log(!"text");
console.log(!!"text");
```

La salida es `b`, una línea vacía, `a`, `b`, `null`, `false` y `true`. El operador `!` siempre devuelve un booleano. La doble negación `!!` convierte cualquier valor en su forma booleana.

### Evaluación en cortocircuito

Tanto `&&` como `||` se detienen en cuanto se conoce la respuesta, y **no evalúan el lado derecho** después de eso. Esto se llama **evaluación en cortocircuito**. Con `&&`, un lado izquierdo falsy termina la evaluación. Con `||`, un lado izquierdo truthy la termina.

```js
let calls = 0;
function check() {
  calls++;
  return true;
}
console.log(false && check());
console.log(true || check());
console.log(calls);
console.log(true && check());
console.log(calls);
```

La salida es `false`, `true`, `0`, `true` y `1`. La función solo se llamó en la última expresión. El cortocircuito se usa para protegerse de errores: `user && user.name` lee el nombre solo cuando `user` existe.

### Valores por defecto con || y ??

Un uso habitual de `||` es un valor por defecto: `const qty = input || 1`. Tiene un defecto: sustituye todos los valores **falsy**, incluidos `0` y la cadena vacía, que pueden ser válidos. El operador de **coalescencia nula** `??` sustituye solo `null` y `undefined`.

```js
const input = 0;
console.log(input || 10);
console.log(input ?? 10);
console.log(null ?? "default");
console.log(undefined ?? "default");
console.log("" ?? "default");
```

La salida es `10`, `0`, `default`, `default` y una línea vacía. Este es el segundo error del escenario: una cantidad de cero se sustituía por un valor por defecto con `||`. Con `??`, el cero se conserva.

### Precedencia de operadores

La **precedencia** decide qué operador se ejecuta primero cuando una expresión tiene varios. Los operadores de mayor precedencia se ejecutan antes que los de menor precedencia. La **asociatividad** decide el orden entre operadores del mismo nivel: la mayoría van de izquierda a derecha, pero algunos, como `**` y `=`, van de derecha a izquierda. Los paréntesis `( )` anulan ambas reglas.

De mayor a menor, los grupos que necesita son:

|| Nivel | Operadores |
||---|---|
|| 1 | Agrupación `( )` |
|| 2 | Acceso a miembros `.`, llamada `f()` |
|| 3 | Unarios: `!`, `-x`, `+x`, `typeof`, `++x` |
|| 4 | `**` (de derecha a izquierda) |
|| 5 | `*` `/` `%` |
|| 6 | `+` `-` |
|| 7 | `<` `<=` `>` `>=` |
|| 8 | `==` `!=` `===` `!==` |
|| 9 | `&&` |
|| 10 | `\|\|` y `??` |
|| 11 | Ternario `?:` |
|| 12 | Asignación `=` `+=` y así sucesivamente (de derecha a izquierda) |

```js
console.log(2 + 3 * 4);
console.log((2 + 3) * 4);
console.log(2 ** 3 ** 2);
console.log(10 - 4 - 3);
console.log(true || false && false);
console.log((true || false) && false);
console.log(1 + 2 > 2 && "yes");
```

La salida es `14`, `20`, `512`, `3`, `true`, `false` y `yes`. La multiplicación tiene más prioridad que la suma. La exponenciación se agrupa desde la derecha. La resta se agrupa desde la izquierda, así que `10-4-3` es `(10-4)-3`. AND tiene más prioridad que OR, así que `true || false && false` es `true || (false && false)`.

JavaScript también prohíbe mezclar `??` con `&&` o `||` sin paréntesis. Escribir `a ?? b || c` es un `SyntaxError`.

## Cómo funciona en la práctica

Tomas escribe la regla de descuento y después revisa cada caso.

```js
function hasDiscount(isMember, seats, promoOpen) {
  return promoOpen && (isMember || seats > 4);
}
console.log(hasDiscount(true, 2, true));
console.log(hasDiscount(false, 5, true));
console.log(hasDiscount(false, 2, true));
console.log(hasDiscount(true, 6, false));
```

La salida es `true`, `true`, `false` y `false`. Los paréntesis son necesarios. Sin ellos, `promoOpen && isMember || seats > 4` significa `(promoOpen && isMember) || seats > 4`, y un grupo de cinco asientos recibiría el descuento aunque la promoción esté cerrada. Ese fue el error número uno.

Para el segundo error, reescribe el valor por defecto del número de asientos.

```js
function seatsLabel(requested) {
  const seats = requested ?? 1;
  return seats + " seat(s)";
}
console.log(seatsLabel(0));
console.log(seatsLabel(undefined));
console.log(seatsLabel(null));
console.log(seatsLabel(3));
```

La salida es `0 seat(s)`, `1 seat(s)`, `1 seat(s)` y `3 seat(s)`. Si el cero es un número válido de asientos es una cuestión de producto, y el código ahora muestra que se decidió de forma deliberada. Si el cero no debe permitirse, una comprobación aparte lo indica.

Por último, protege una lectura de propiedad con `&&` y con el encadenamiento opcional.

```js
const booking = { guest: { name: "Ada" } };
const missing = {};
console.log(booking.guest && booking.guest.name);
console.log(missing.guest && missing.guest.name);
console.log(missing.guest?.name);
```

La salida es `Ada`, `undefined` y `undefined`. Sin la protección, `missing.guest.name` lanzaría un `TypeError`.

## Errores comunes

- **Olvidar que AND tiene más prioridad que OR.** `a || b && c` significa `a || (b && c)`. Añada paréntesis.
- **Usar `||` para valores por defecto cuando el cero o la cadena vacía son válidos.** Use `??`.
- **Esperar un booleano de `&&` o `||`.** Devuelven uno de los operandos.
- **Confiar en que una llamada a función en el operando derecho se ejecutará.** Puede que nunca se ejecute, por el cortocircuito.
- **Mezclar `??` con `&&` o `||` sin paréntesis.** Es un error de sintaxis.
- **Leer `!a == b` como `!(a == b)`.** El `!` se aplica primero. Añada paréntesis.

## Enfoque del examen

- Evalúe expresiones con `&&`, `||` y `!`, incluido el valor devuelto, no solo la veracidad.
- Explique la evaluación en cortocircuito y qué omite.
- Elija entre `||` y `??` para valores por defecto.
- Aplique precedencia y asociatividad para calcular un resultado, y sepa dónde añadir paréntesis.
- Conozca el orden: unarios, exponenciación, multiplicativos, aditivos, relacionales, igualdad, AND, OR, asignación.

## Resumen

- `&&` es AND, `||` es OR y `!` es NOT. `&&` y `||` devuelven uno de sus operandos.
- La evaluación se detiene en cuanto se conoce el resultado (cortocircuito).
- `??` sustituye solo `null` y `undefined`, así que conserva `0` y `""`.
- La precedencia ejecuta primero los operadores de mayor nivel. `&&` va antes que `||`, y `*` antes que `+`.
- `**` y la asignación agrupan de derecha a izquierda, la mayoría de los demás de izquierda a derecha.
- Use paréntesis para que el orden previsto quede claro.
