---
id: jse-l-2.2d
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: es
title: "Objetos"
summary: "Literales de objeto, propiedades, acceso con punto y con corchetes, añadir, cambiar y eliminar propiedades, métodos, el operador in, Object.keys y los objetos como referencias."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-06
    expect: ["properties", "key"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/keys
    title: "Object.keys() (MDN)"
    checked: 2026-12-06
    expect: ["Object.keys"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
    title: "Grammar and types (MDN)"
    checked: 2026-12-06
    expect: ["typeof", "undefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tarea: registro de perfil de cliente y mutación accidental entre pantallas
Tomas debe guardar cuatro datos de cada cliente del sitio de reservas: nombre, correo electrónico, edad y estado de suscripción al boletín. Pasar cuatro variables sueltas entre funciones ya causó un error cuando dos argumentos llegaron intercambiados. Su líder le indica agruparlos en un literal de objeto. Poco después aparece otra incidencia: editar el plan en la ventana de actualización cambia también la pantalla principal del perfil.
:::

## Literales de objeto y propiedades clave-valor

Un **objeto** es una colección no ordenada de **propiedades**, donde cada propiedad asigna una **clave** (cadena o símbolo) a un **valor** de cualquier tipo: primitivos, arreglos, objetos anidados o funciones. La forma más habitual de crear un objeto es un **literal de objeto** entre llaves:

```js
const customer = {
  name: "Ada",
  email: "ada@example.com",
  age: 36,
  subscribed: true
};
console.log(customer);
console.log(typeof customer);
```

Salida: `{ name: 'Ada', email: 'ada@example.com', age: 36, subscribed: true }` y después `object`.

## Notación de punto frente a notación de corchetes

JavaScript ofrece dos formas de leer o escribir una propiedad:

- **Notación de punto** (`customer.name`): concisa y preferida cuando la clave es un identificador válido y conocido.
- **Notación de corchetes** (`customer["home city"]` o `customer[field]`): obligatoria cuando la clave contiene espacios, guiones, empieza por dígito o está almacenada en una variable.

```js
const customer = { name: "Ada", "home city": "London" };
const field = "name";
console.log(customer.name);
console.log(customer[field]);
console.log(customer["home city"]);
console.log(customer.phone);
```

Salida: `Ada`, `Ada`, `London` y `undefined`. Leer una propiedad inexistente devuelve `undefined` en lugar de lanzar error.

## Añadir, actualizar, eliminar e inspeccionar propiedades

Los objetos son mutables incluso cuando se declaran con `const`, porque `const` bloquea solo el enlace de la variable, no las propiedades internas del objeto. Asigne a una clave existente para actualizarla, asigne a una clave nueva para crearla y use el operador `delete` para eliminarla:

```js
const customer = { name: "Ada", age: 36 };
customer.age = 37;
customer.country = "UK";
delete customer.name;
console.log(customer);
```

Salida: `{ age: 37, country: 'UK' }`.

Para comprobar si una clave existe sin confundir "ausente" con "presente con valor `undefined`", utilice el operador `in`. Para listar claves o valores propios enumerables como arreglos, use `Object.keys()` y `Object.values()`:

```js
const customer = { name: "Ada", phone: undefined };
console.log("name" in customer);
console.log("phone" in customer);
console.log("email" in customer);
console.log(Object.keys(customer));
console.log(Object.values(customer));
```

Salida: `true`, `true`, `false`, `[ 'name', 'phone' ]` y `[ 'Ada', undefined ]`.

| Tarea | Sintaxis | Comportamiento |
|---|---|---|
| Leer clave conocida | `obj.key` | Valor o `undefined` |
| Leer clave dinámica o con espacios | `obj[keyVar]` / `obj["a b"]` | Evalúa la expresión entre corchetes |
| Añadir o actualizar propiedad | `obj.key = value` | Muta el objeto en el sitio |
| Eliminar propiedad | `delete obj.key` | Elimina la clave del objeto |
| Probar existencia de clave | `"key" in obj` | `true` incluso si el valor es `undefined` |
| Listar claves propias | `Object.keys(obj)` | Devuelve un arreglo de cadenas |

## Métodos, `this` y estructuras anidadas

Una propiedad cuyo valor es una función se denomina **método**. Cuando se invoca mediante notación de punto (`customer.greet()`), `this` dentro de un método regular hace referencia al objeto anterior al punto:

```js
const customer = {
  name: "Ada",
  greet() {
    return "Hello, " + this.name;
  }
};
console.log(customer.greet());
```

Salida: `Hello, Ada`.

Los objetos suelen anidar otros objetos y arreglos. Encadene accesos con punto y corchetes para llegar a valores internos:

```js
const order = {
  id: 7,
  customer: { name: "Ada" },
  items: ["pen", "book"]
};
console.log(order.customer.name);
console.log(order.items[1]);
console.log(order.items.length);
```

Salida: `Ada`, `book` y `2`. Intentar leer `order.payment.method` cuando `order.payment` es `undefined` lanza un `TypeError`. Use encadenamiento opcional (`order.payment?.method`) para detenerse y devolver `undefined` de forma segura.

## Los objetos se pasan y comparan por referencia

Al igual que los arreglos, los objetos se asignan **por referencia**. Escribir `const b = a` crea un segundo alias que apunta exactamente al mismo objeto. Comparar dos literales de objeto distintos con `===` devuelve `false` incluso si sus claves y valores coinciden:

```js
const a = { n: 1 };
const b = a;
b.n = 2;
console.log(a.n);
console.log(a === { n: 2 });
```

Salida: `2` y `false`. Para crear una **copia superficial** cuando una ventana o asistente necesite editar campos de forma independiente, use propagación (spread): `const copy = { ...original };`. Recuerde que la copia superficial duplica solo las propiedades de primer nivel; los objetos anidados siguen compartiéndose por referencia.

:::predict Prediga la salida: `const user = { name: "Ada" }; const key = "name"; console.log(user.key, user[key]);`
Imprime `undefined Ada`. La notación de punto `user.key` busca una propiedad llamada literalmente `"key"`, que no existe. La notación de corchetes `user[key]` evalúa la variable `key` a `"name"` y devuelve `"Ada"`.
:::

## Recorrido práctico: resolver ambas incidencias del perfil

Primero, Tomas construye el registro de cliente con un método de formato y actualiza sus propiedades:

```js
const customer = {
  name: "Ada",
  email: "ada@example.com",
  age: 36,
  subscribed: true,
  label() {
    return `${this.name} <${this.email}>`;
  }
};

customer.subscribed = false;
customer.plan = "basic";
console.log(customer.label());
console.log(customer.plan);
console.log(customer.phone);
console.log(Object.keys(customer).length);
```

Salida: `Ada <ada@example.com>`, `basic`, `undefined` y `6`. Las seis claves propias son `name`, `email`, `age`, `subscribed`, `label` y `plan`.

Después genera un resumen de diagnóstico para soporte utilizando `Object.keys()` y acceso por corchetes:

```js
const customer = { name: "Ada", age: 36, plan: "basic" };
const parts = [];
for (const key of Object.keys(customer)) {
  parts.push(`${key}=${customer[key]}`);
}
console.log(parts.join(", "));
```

Salida: `name=Ada, age=36, plan=basic`.

Finalmente, corrige la mutación entre pantallas pasando una copia superficial a la ventana de actualización en vez del objeto activo:

```js
const original = { name: "Ada", plan: "basic" };
const copy = { ...original };
copy.plan = "premium";
console.log(original.plan);
console.log(copy.plan);
```

Salida: `basic` y `premium`. Cancelar la ventana ahora deja intacto a `original` hasta que el usuario confirme los cambios.

### Revisión de código: mayúsculas en claves, ramas anidadas y `delete`

Otros tres errores de objetos aparecen con frecuencia en revisiones iniciales. Primero, las claves distinguen mayúsculas y minúsculas: `customer.Name` devuelve `undefined` cuando la clave almacenada es `name`. Segundo, la copia con spread (`{ ...order }`) solo copia propiedades de primer nivel: editar `order.address.city` en la copia cambia también `original.address.city`.

Tercero, observe la diferencia entre `obj.key !== undefined` y `"key" in obj`. Si un registro almacena `{ phone: undefined }`, `"phone" in customer` devuelve `true` y `Object.keys(customer)` incluye `"phone"`, mientras que `customer.phone === undefined` no distingue entre una clave ausente y una presente con valor `undefined`. Finalmente, `delete` elimina la clave por completo (reduciendo `Object.keys()` y haciendo que `in` sea `false`), mientras que asignar `obj.key = undefined` conserva la clave.

:::warning Errores comunes con objetos
- **Usar notación de punto con una clave en variable.** `obj.key` busca la clave literal `"key"`. Use siempre `obj[key]`.
- **Acceder a propiedades profundas de un objeto ausente.** `order.payment.method` lanza un `TypeError` si falta `payment`. Proteja con `if` o encadenamiento opcional `?.`.
- **Suponer que `const` hace inmutable un objeto.** Las propiedades aún pueden añadirse, modificarse o eliminarse.
- **Comparar objetos con `===`.** Dos objetos distintos con propiedades idénticas nunca son estrictamente iguales.
- **Asignar `const copy = original`.** Eso crea un alias de referencia, no un clon. Use `{ ...original }` para una copia superficial.
:::

:::exam-lens Qué evalúa JSE-2.2 (objetos)
Espere preguntas sobre notación de punto frente a corchetes (claves dinámicas y con espacios), añadir/modificar/eliminar propiedades en un objeto `const`, diferenciar `"key" in obj` de `obj.key !== undefined`, salida de `Object.keys()`, `this` dentro de métodos, y alias frente a copia superficial.
:::

## Repaso rápido

- Los literales de objeto almacenan pares `key: value` entre llaves `{ ... }`.
- Use punto (`obj.prop`) para claves identificadoras conocidas y corchetes (`obj[varName]`) para claves dinámicas o especiales.
- Leer una propiedad ausente devuelve `undefined`; leer una propiedad de `undefined` lanza `TypeError`.
- `"key" in obj` comprueba existencia incluso si el valor es `undefined`; `Object.keys(obj)` devuelve un arreglo con las claves propias.
- Los objetos se comparten por referencia; `{ ...obj }` crea una copia superficial.
