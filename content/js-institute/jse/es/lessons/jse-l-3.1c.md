---
id: jse-l-3.1c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.1]
lang: es
title: "Operadores lógicos y precedencia de operadores"
summary: "Los operadores lógicos AND, OR, NOT y coalescencia nula, la evaluación en cortocircuito y los valores que devuelven, y el orden en que se ejecutan los operadores, con paréntesis de agrupación."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Logical_AND
    title: "Logical AND (&&) (MDN)"
    checked: 2026-12-06
    expect: ["&&"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Logical_OR
    title: "Logical OR (MDN)"
    checked: 2026-12-06
    expect: ["short-circuit"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Nullish_coalescing
    title: "Nullish coalescing operator (??) (MDN)"
    checked: 2026-12-06
    expect: ["??"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Operator_precedence
    title: "Operator precedence (MDN)"
    checked: 2026-12-06
    expect: ["precedence", "associativity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: promoción cerrada sigue aplicando descuento y 0 asientos pasan a 1
Una regla de descuento indica: "Aplique descuento solo cuando la promoción esté abierta y además el usuario sea miembro o la reserva supere cuatro asientos". Tras desplegar, los no miembros que reservan cinco asientos siguen recibiendo descuento con la promoción cerrada. Un segundo error transforma un pedido de `0` asientos en `1` por culpa de un valor por defecto con `||`. Ambos fallos nacen del **comportamiento de operadores lógicos** y la **precedencia de operadores**.
:::

## Operadores lógicos AND (`&&`), OR (`||`) y NOT (`!`)

| Operador | Nombre | Comportamiento |
|---|---|---|
| `&&` | AND lógico | Devuelve el primer operando falsy, o si no el segundo |
| `||` | OR lógico | Devuelve el primer operando truthy, o si no el segundo |
| `!` | NOT lógico | Devuelve siempre el booleano opuesto a la veracidad del operando |

A diferencia de otros lenguajes, `&&` y `||` en JavaScript devuelven **uno de sus valores operando**, no necesariamente un booleano:

```js
console.log("a" && "b");
console.log("" && "b");
console.log("a" || "b");
console.log("" || "b");
console.log(0 || null);
console.log(!"text");
console.log(!!"text");
```

Salida: `b`, cadena vacía, `a`, `b`, `null`, `false` y `true`. Use `!!value` cuando desee obtener explícitamente un booleano.

## Evaluación en cortocircuito

Tanto `&&` como `||` detienen la evaluación en cuanto se conoce el resultado, omitiendo el lado derecho:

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

Salida: `false`, `true`, `0`, `true` y `1`. `check()` solo se ejecutó en la última expresión. Los desarrolladores aprovechan el cortocircuito para proteger lecturas de propiedades (`user && user.name`).

## Valores por defecto con `||` frente a coalescencia nula (`??`)

Usar `||` para asignar valores por defecto reemplaza **todo valor falsy**, incluidos `0`, `""` y `false` válidos. El **operador de coalescencia nula (`??`)** reemplaza **únicamente `null` y `undefined`**:

```js
const input = 0;
console.log(input || 10);
console.log(input ?? 10);
console.log(null ?? "default");
console.log(undefined ?? "default");
console.log("" ?? "default");
```

Salida: `10`, `0`, `default`, `default` y cadena vacía. Use `??` siempre que `0` o `""` sean valores válidos. Recuerde que mezclar `??` directamente con `&&` o `||` sin paréntesis produce un **`SyntaxError`**.

## Precedencia y asociatividad de operadores

La **precedencia** decide qué operador se ejecuta primero; la **asociatividad** resuelve empates entre operadores del mismo nivel (la mayoría va de izquierda a derecha, mientras que `**` y las asignaciones van de derecha a izquierda). Los paréntesis `( )` prevalecen sobre ambos.

| Prioridad | Operadores |
|---|---|
| 1 (máxima) | Agrupación `( )` |
| 2 | Acceso a miembro `.`, llamada `f()` |
| 3 | Unarios: `!`, `-x`, `+x`, `typeof`, `++x` |
| 4 | `**` (derecha a izquierda) |
| 5 | `*` `/` `%` |
| 6 | `+` `-` |
| 7 | `<` `<=` `>` `>=` |
| 8 | `==` `!=` `===` `!==` |
| 9 | `&&` |
| 10 | `\|\|` y `??` |
| 11 | Condicional `?:` |
| 12 (mínima) | Asignación `=`, `+=`, etc. (derecha a izquierda) |

```js
console.log(2 + 3 * 4);
console.log((2 + 3) * 4);
console.log(2 ** 3 ** 2);
console.log(10 - 4 - 3);
console.log(true || false && false);
console.log((true || false) && false);
console.log(1 + 2 > 2 && "yes");
```

Salida: `14`, `20`, `512`, `3`, `true`, `false` y `yes`. Como `&&` tiene mayor precedencia que `||`, `promoOpen && isMember || seats > 4` se analizó como `(promoOpen && isMember) || seats > 4`, concediendo descuento si `seats > 4` aunque `promoOpen` fuera `false`.

:::predict Prediga la salida: `console.log(null ?? "fallback", 0 || 5, 0 ?? 5, false || "next");`
Imprime `fallback 5 0 next`. `??` trata solo `null`/`undefined` como ausentes (conservando `0`), mientras que `||` trata todo valor falsy (`0` y `false`) como ausente.
:::

## Laboratorio de código: corrija precedencia y valor por defecto nulo

Corrija ambos defectos en el fragmento: agrupe la condición de descuento con paréntesis para que `promoOpen` controle ambas alternativas y cambie `requested || 1` por `requested ?? 1` para preservar `0`.

```oca-lab
{
  "id": "jse-l-3-1c-logic-precedence",
  "type": "code",
  "lang": "javascript",
  "file": "discount.js",
  "title": "Corregir agrupación lógica y valor por defecto nulo",
  "prompt": "Agregue paréntesis alrededor de (isMember || seats > 4) en hasDiscount() y reemplace requested || 1 por requested ?? 1 en seatsLabel().",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "function hasDiscount(isMember, seats, promoOpen) {\n  return promoOpen && isMember || seats > 4;\n}\nfunction seatsLabel(requested) {\n  const seats = requested || 1;\n  return seats + \" seat(s)\";\n}",
  "hint": "Cambie la línea 2 a: return promoOpen && (isMember || seats > 4); y la línea 5 a: const seats = requested ?? 1;",
  "diagnostics": [
    {
      "match": "promoOpen\\s*&&\\s*isMember\\s*\\|\\|",
      "why": "&& tiene mayor precedencia que ||, así que seats > 4 omite promoOpen. Envuelva (isMember || seats > 4) entre paréntesis."
    },
    {
      "match": "requested\\s*\\|\\|\\s*1",
      "why": "Usar || sobrescribe el 0 válido con 1. Use coalescencia nula requested ?? 1 en su lugar."
    }
  ],
  "tests": [
    {
      "name": "Agrupar OR entre paréntesis",
      "mustMatch": "^[ \\t]*return\\s+promoOpen\\s*&&\\s*\\(\\s*isMember\\s*\\|\\|\\s*seats\\s*>\\s*4\\s*\\)[ \\t]*;?[ \\t]*(?://[^\\n]*)?$",
      "okMsg": "promoOpen ahora controla correctamente los descuentos de miembro y grupo.",
      "failMsg": "Envuelva (isMember || seats > 4) entre paréntesis tras promoOpen &&."
    },
    {
      "name": "Conservar 0 con coalescencia nula ??",
      "mustMatch": "^[ \\t]*(?:const|let)\\s+seats\\s*=\\s*requested\\s*\\?\\?\\s*1[ \\t]*;?[ \\t]*(?://[^\\n]*)?$",
      "okMsg": "Se conserva 0 asientos mientras null/undefined pasan a 1.",
      "failMsg": "Reemplace requested || 1 por requested ?? 1."
    }
  ]
}
```

## Recorrido práctico: regla de descuento corregida y lecturas protegidas

Tomas verifica las cuatro combinaciones de la regla de descuento y el asistente `seatsLabel`:

```js
function hasDiscount(isMember, seats, promoOpen) {
  return promoOpen && (isMember || seats > 4);
}
console.log(hasDiscount(true, 2, true));
console.log(hasDiscount(false, 5, true));
console.log(hasDiscount(false, 2, true));
console.log(hasDiscount(true, 6, false));
```

Salida: `true`, `true`, `false` y `false`.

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

Salida: `0 seat(s)`, `1 seat(s)`, `1 seat(s)` y `3 seat(s)`.

Finalmente compara la protección con cortocircuito `&&` frente al encadenamiento opcional (`?.`):

```js
const booking = { guest: { name: "Ada" } };
const missing = {};
console.log(booking.guest && booking.guest.name);
console.log(missing.guest && missing.guest.name);
console.log(missing.guest?.name);
```

Salida: `Ada`, `undefined` y `undefined`. Ambas evitan un `TypeError` cuando falta `guest`.

### Trazar paso a paso expresiones con cortocircuito

En preguntas de examen que mezclan `&&`, `||`, `??` y `!`, siga siempre este orden: paréntesis internos primero, unarios (`!`, `typeof`, `+`/`-`), aritmética (`**`, `*`/`/`/`%`, `+`/`-`), relacionales (`<`/`>`/`<=`/`>=`), igualdad (`===`/`!==`/`==`/`!=`), `&&`, y por último `||` y `??`. Vigile qué operandos derechos se omiten por cortocircuito.

### Leer con seguridad condiciones lógicas de código real

Observe la diferencia sutil entre `user && user.name` y `user?.name`. Cuando `user` es `null` o `undefined`, ambas expresiones evitan de forma segura un `TypeError`. Sin embargo, si `user` es `""` (cadena vacía) o `0`, `user && user.name` devuelve directamente `""` o `0` por el cortocircuito, mientras que `user?.name` solo comprueba `null` y `undefined` (valores nullish) y devuelve `undefined`. Del mismo modo, `requested ?? 1` protege `0`, `false` y `""` frente al valor predeterminado, mientras que `requested || 1` reemplaza todo valor falsy.

Siempre que una condición combine más de dos operadores o mezcle `&&` con `||`, agrupe los grupos lógicos con paréntesis explícitos. La claridad para quien revise después vale más que ahorrar dos caracteres.

En código heredado, al simplificar expresiones negadas, aplique las **leyes de De Morgan**: `!(a && b)` equivale a `!a || !b`, y `!(a || b)` equivale a `!a && !b`. Olvidar invertir `&&` a `||` al introducir `!` causa errores de control de acceso. Cuando combine `&&` y `||`, añada siempre paréntesis explícitos para que el siguiente revisor no tenga que adivinar la intención.


### Revisión de incidencia: probar la regla del negocio como tabla de decisiones

El fallo de la promoción se revisa mejor con cuatro filas. Una promoción cerrada debe rechazar a todas las personas. Si está abierta, se acepta a miembros o a grupos de más de cuatro y se rechaza a quienes no son miembros y reservan cuatro asientos o menos. Pruebe ambos lados de cada condición, incluido el límite de cuatro plazas; una sola prueba positiva no mostraría que la expresión anterior permitía que un grupo grande evitara la comprobación de promoción cerrada.

```js
function hasDiscount(isMember, seats, promoOpen) {
  return promoOpen && (isMember || seats > 4);
}
for (const row of [
  [true, 2, true],
  [false, 5, true],
  [false, 4, true],
  [true, 6, false],
]) {
  console.log(row, hasDiscount(...row));
}
function seatsLabel(requested) {
  const seats = requested ?? 1;
  return seats + " seat(s)";
}
console.log(seatsLabel(0), seatsLabel(null), seatsLabel(undefined));
```

Los casos de descuento aceptados son los dos primeros (`true`); se rechazan el grupo de cuatro que no es miembro y la promoción cerrada (`false`). Las etiquetas de asientos son `0 seat(s)`, `1 seat(s)` y `1 seat(s)`: `??` conserva el cero válido y aplica un valor predeterminado a los dos valores nulos. Esto concreta las comprobaciones estructurales del laboratorio. La primera prueba exige paréntesis para que la promoción habilite toda la decisión de miembro o grupo. La segunda exige `??` para no reemplazar una solicitud real de cero. Una coincidencia de expresión regular confirma que se escribió la forma prevista; estos casos de comportamiento explican su motivo.

El cortocircuito también afecta a los efectos secundarios. Si el lado derecho registra un evento de análisis o llama a una función que cambia el estado, `promoOpen && recordDiscount()` omite la llamada cuando la promoción está cerrada. Siempre que sea posible, deje los efectos secundarios fuera de las condiciones y pruebe que los casos rechazados no los activan. La misma disciplina ayuda al acceder a propiedades: `user && user.name` es seguro cuando `user` es nulo, pero devuelve otros valores falsy sin modificarlos. El encadenamiento opcional (`user?.name`) comunica de manera más directa que se comprueba una propiedad ausente. Añada paréntesis cuando combine `&&` y `||`, y nunca mezcle `??` sin agrupar con esos operadores porque el código no se puede analizar.

:::warning Trampas de operadores lógicos y precedencia
- **Olvidar que `&&` tiene mayor precedencia que `||`.** Añada paréntesis siempre que los mezcle.
- **Usar `||` para valores por defecto cuando `0` o `""` son válidos.** Prefiera `??`.
- **Mezclar `??` con `&&` o `||` sin paréntesis.** Provoca un `SyntaxError` en análisis.
- **Asumir que los efectos secundarios del lado derecho siempre se ejecutan.** El cortocircuito omite la derecha si ya se conoce el resultado.
- **Malinterpretar `!a == b`.** El `!` unario actúa antes que `==`; escriba `!(a == b)` o `a !== b`.
:::

:::exam-lens Qué evalúa JSE-3.1 (operadores lógicos y precedencia)
Espere preguntas que devuelvan el *valor real del operando* de `&&` y `||` (no solo booleanos), sigan efectos secundarios omitidos por cortocircuito, elijan `??` frente a `||` para `0` y `""`, detecten `??` mezclado sin paréntesis con `&&`/`||`, y apliquen la tabla de precedencia.
:::

## Repaso rápido

- `&&` devuelve el primer operando falsy (si no, el segundo); `||` devuelve el primer operando truthy (si no, el segundo).
- El cortocircuito omite el lado derecho cuando el resultado ya quedó determinado.
- `??` reemplaza solo `null` y `undefined`, conservando `0`, `false` y `""`.
- `&&` tiene mayor precedencia que `||`; `*`/`/` preceden a `+`/`-`. Use paréntesis ante cualquier duda.
