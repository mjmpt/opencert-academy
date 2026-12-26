---
id: jsa-l-1.3b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-1.3
lang: es
title: Accesores, descriptores de propiedad y control de mutabilidad
summary: Defina getters y setters, inspeccione descriptores y controle lo escribible, lo enumerable y lo configurable con defineProperty, freeze
  y seal.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/defineProperty
  title: Object.defineProperty() (MDN)
  checked: 2026-12-09
  expect:
  - Object.defineProperty
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/getOwnPropertyDescriptor
  title: Object.getOwnPropertyDescriptor() (MDN)
  checked: 2026-12-09
  expect:
  - Object.getOwnPropertyDescriptor
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/freeze
  title: Object.freeze() (MDN)
  checked: 2026-12-09
  expect:
  - Object.freeze
  - frozen
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un objeto de producto debe exponer un precio total calculado que refleje siempre el precio base y la tasa actuales. Una propiedad almacenada simple queda obsoleta cuando cambia cualquiera de esos datos. El equipo también necesita un campo code legible pero no sobrescribible, y un objeto de ajustes que rechace campos nuevos y aún permita editar los existentes. El ticket exige accesores para lecturas calculadas, descriptores para controlar atributos y una elección clara entre freeze, seal y definiciones puntuales de propiedad.
:::

## Lo que necesita saber

### Ideas centrales

**Getters y setters**: Una propiedad accesora define funciones get y set en lugar de un valor almacenado, así que leer calcula un resultado y escribir ejecuta lógica propia. Un getter para un precio calculado se mantiene así vigente cuando cambian sus entradas, y un setter puede validar o normalizar valores entrantes antes de guardarlos en otro lugar. Los accesores se definen por propiedad, no por objeto, lo que mantiene fino el control. Use accesores cuando leer deba calcular o escribir deba validar.

**Descriptores de datos**: Un descriptor de datos describe un valor almacenado junto con los atributos writable, enumerable y configurable. Object.defineProperty usa ese descriptor para controlar si se permite asignar, si la enumeración incluye la propiedad y si puede redefinirse o eliminarse. Los predeterminados de defineProperty difieren de los de un literal, así que los atributos deben declararse explícitos. Indique writable, enumerable y configurable explícitamente en los descriptores.

**Descriptores de accesores**: Un descriptor de accesores guarda funciones get y set más los atributos enumerable y configurable, sin marca writable ni valor almacenado. Mezclar atributos de datos y de accesores en una definición es un error, lo que convierte el tipo de descriptor en una elección deliberada. Leer el descriptor con getOwnPropertyDescriptor muestra qué tipo usa una propiedad. Separe los descriptores de datos de los de accesores al definir propiedades.

### Cómo encajan las piezas

**Freeze, seal y preventExtensions**: Object.freeze impide añadir, quitar y cambiar propiedades, y además vuelve no configurables las existentes; Object.seal permite cambiar propiedades escribibles existentes, pero impide añadir y quitar. Object.preventExtensions solo bloquea adiciones y deja los demás atributos. Los tres son superficiales, así que los objetos anidados siguen mutables salvo tratamiento aparte. Elija freeze para ningún cambio, seal para editar sin adiciones y preventExtensions solo contra adiciones.

**Consistencia de lecturas calculadas**: Un getter que deriva un valor de campos actuales garantiza consistencia, porque cada lectura recalcula desde entradas vivas. El costo es recomputar en cada acceso, lo que importa en derivaciones caras. Guardar en caché dentro de un setter o un campo de respaldo es una optimización para añadir solo tras asegurar la corrección. Prefiera un getter por corrección, y optimice luego solo con necesidad medida.

**Inspección de descriptores**: Object.getOwnPropertyDescriptor devuelve el registro de atributos de una propiedad propia, con el valor o las funciones accesores más las tres marcas. Inspeccionar convierte preguntas de mutabilidad en hechos legibles, en lugar de asignaciones de prueba en modo descuidado. En modo estricto una escritura prohibida lanza error, así que los descriptores también predicen el fallo. Inspeccione los descriptores antes de predecir si una escritura o eliminación tendrá éxito.

| Control | Añadir propiedad | Cambiar valor | Quitar propiedad |
|---|---|---|---|
| Literal ordinario | permitido | permitido | permitido |
| freeze | bloqueado | bloqueado | bloqueado |
| seal | bloqueado | permitido si es escribible | bloqueado |
| preventExtensions | bloqueado | permitido si es escribible | permitido si es configurable |

### Comprobar su comprensión

Un ejercicio provechoso: defina el mismo total calculado de tres maneras, como propiedad almacenada sincronizada a mano, como getter y como getter con enumerable en false. Cambie el precio base tras cada definición y registre qué devuelve una lectura y qué imprime la enumeración. La versión almacenada queda obsoleta; el getter enumerable se mantiene vigente y visible; el getter no enumerable se mantiene vigente pero se oculta en los informes. Ese trío separa frescura del valor y visibilidad, dos asuntos fáciles de mezclar. Un segundo ejercicio aplica freeze y seal a un objeto de ajustes e intenta luego cada tipo de operación, registrando qué intentos lanzan error en modo estricto y cuáles fallan en silencio en modo descuidado.



## Cómo funciona en la práctica

Un getter calcula el total desde campos vivos, una propiedad de datos se vuelve no escribible y la inspección del descriptor imprime la marca writable guardada.

```js
const item = { base: 80, rate: 0.1 };
Object.defineProperty(item, "total", {
  get() { return this.base + this.base*this.rate; },
  enumerable: true,
  configurable: true
});
item.base = 100;
console.log(item.total);
const locked = {};
Object.defineProperty(locked, "code", { value: "X1", writable: false });
console.log(Object.getOwnPropertyDescriptor(locked, "code").writable);
```

Cambiar base de 80 a 100 lleva la siguiente lectura del total a 110 sin sincronización manual, porque el getter recomputa desde los campos actuales en cada acceso. La propiedad code se define con writable en false y la lectura del descriptor confirma esa marca, así que una asignación posterior en modo estricto lanzaría error en lugar de tener éxito en silencio. Enumerable en true en el accesor mantiene total visible para la enumeración, decisión separada de la configurabilidad. Las preguntas del examen combinan estos hechos preguntando si una propiedad calculada se actualiza, si la enumeración la incluye y si una escritura está permitida, y cada respuesta procede de un atributo distinto del descriptor.


### Diagnóstico práctico: el total mostrado no debe quedar obsoleto

El precio base de un producto cambia de 80 a 100, pero el total almacenado sigue en 88. La tasa de impuestos continúa en 0.1. El total se calculó y almacenó una vez, por lo que los cambios posteriores a sus entradas no lo recalcularon. Un getter puede calcularlo desde los campos actuales en cada lectura. Por separado, la inspección de un descriptor muestra writable: false para code, lo que significa que no se permite la asignación; que un intento fallido genere una excepción depende del modo estricto.

El ejemplo informa 110 después de actualizar el valor base y luego lee la bandera del descriptor en vez de depender de un fallo silencioso de asignación. El getter es enumerable y configurable porque esos atributos se indicaron explícitamente. Un descriptor de datos y uno de acceso son formas distintas: la propiedad de datos tiene un valor y la bandera writable, mientras que el getter tiene get y no dispone de writable. Mezclar esas formas en una sola llamada a defineProperty provoca un error.

Cuando los ajustes deben rechazar propiedades nuevas pero permitir modificar las existentes, Object.seal encaja con ese requisito; Object.freeze también impide cambiar valores y Object.preventExtensions solo bloquea adiciones. Los tres son superficiales, por lo que un objeto anidado aún puede mutar salvo que también se proteja por separado. En el servicio de productos, pruebe los cambios de base y tasa, inspeccione los descriptores y ensaye operaciones permitidas y prohibidas en un caso controlado con modo estricto. Elija el control de mutabilidad mínimo que cumpla el contrato.

```js
const item = { base: 80, rate: 0.1 };
Object.defineProperty(item, "total", {
  get() { return this.base + this.base * this.rate; },
  enumerable: true,
  configurable: true
});
item.base = 100;
const locked = {};
Object.defineProperty(locked, "code", { value: "X1", writable: false });
console.log(item.total);
console.log(Object.getOwnPropertyDescriptor(locked, "code").writable);
```

```text
110
false
```

La inspección del descriptor debe formar parte del registro de soporte cuando una asignación falla de forma inesperada. Anote si la propiedad propia es de datos o de acceso, junto con los valores writable, enumerable y configurable. Evite probar un objeto de producción intentando un cambio prohibido, porque los llamadores estrictos y no estrictos pueden mostrar síntomas distintos. Reproduzca el descriptor en un caso local pequeño y luego aplique el control de mutabilidad apropiado al diseño real del objeto.

:::predict Evidencia: después de cambiar base de 80 a 100, el total almacenado sigue en 88 y la tasa es 0.1. ¿Qué debería usar la lectura?
Use un getter que calcule con base y rate actuales; devuelve 110. Inspeccione por separado los atributos del descriptor para saber si se permiten escrituras o enumeración.
:::

:::warning Errores comunes
- **Guardar valores derivados sin mecanismo de sincronía.** Los totales almacenados quedan obsoletos al cambiar entradas; los getters recomputan al leer.
- **Omitir atributos del descriptor con defineProperty.** Los predeterminados pasan a false y pueden ocultar una propiedad o bloquearla sin esperarlo.
- **Mezclar campos de descriptores de datos y de accesores.** Un descriptor es de un tipo o del otro; mezclar marcas lanza un TypeError.
- **Esperar que freeze proteja objetos anidados.** Freeze es superficial: lo anidado sigue editable salvo que se congele también.
- **Confundir seal con freeze.** Seal aún permite cambiar valores escribibles; freeze no permite ninguno.
:::

:::exam-lens Enfoque del examen
- Prediga el resultado de un getter tras cambiar los campos subyacentes.
- Lea un descriptor e indique el resultado writable, enumerable y configurable para operaciones posteriores.
- Elija freeze, seal o preventExtensions según las operaciones que un escenario aún deba permitir.
- Explique por qué los predeterminados de atributos de defineProperty deben declararse explícitamente.
:::

## Resumen

- **Getters y setters**: Use accesores cuando leer deba calcular o escribir deba validar.
- **Descriptores de datos**: Indique writable, enumerable y configurable explícitamente en los descriptores.
- **Descriptores de accesores**: Separe los descriptores de datos de los de accesores al definir propiedades.
- **Freeze, seal y preventExtensions**: Elija freeze para ningún cambio, seal para editar sin adiciones y preventExtensions solo contra adiciones.
- **Consistencia de lecturas calculadas**: Prefiera un getter por corrección, y optimice luego solo con necesidad medida.
- **Inspección de descriptores**: Inspeccione los descriptores antes de predecir si una escritura o eliminación tendrá éxito.
