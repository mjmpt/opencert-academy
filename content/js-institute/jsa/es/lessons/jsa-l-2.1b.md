---
id: jsa-l-2.1b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-2.1
lang: es
title: Accesores de clase, estáticos y diseño de superficie privada
summary: Añada pares de accesores y miembros estáticos a las clases, elija qué pertenece a las instancias y qué a la clase, y coloque bien los
  auxiliares compartidos.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/static
  title: Static methods and fields (MDN)
  checked: 2026-12-09
  expect:
  - static
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
  title: Classes (MDN)
  checked: 2026-12-09
  expect:
  - class
  - constructor
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/Public_class_fields
  title: Public class fields (MDN)
  checked: 2026-12-09
  expect:
  - class fields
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
Un tipo monetario necesita una propiedad de visualización formateada, siempre acorde con su importe y moneda, más un auxiliar de factoría que crea un valor cero sin repetir argumentos del constructor en todas partes. El primer borrador pone el auxiliar como método de instancia, lo que obliga a crear una instancia ficticia. Un segundo borrador define un getter con el mismo nombre que un campo de datos y crea un conflicto. El ticket exige accesores para vistas calculadas, estáticos para auxiliares de nivel de clase y una regla de decisión entre propiedad de instancia y de clase.
:::

## Lo que necesita saber

### Ideas centrales

**Accesores de clase**: Los pares getter y setter declarados en el cuerpo de una clase se vuelven propiedades accesoras en el prototype, y las instancias comparten las funciones accesoras. Un getter calcula desde campos de la instancia en cada lectura y mantiene vigentes las vistas derivadas. Los nombres de accesor no deben colisionar con nombres de campos de datos en la misma superficie de instancia, o el campo de datos ocultará al accesor del prototype. Mantenga los nombres de accesor distintos de los nombres de los campos de datos de respaldo.

**Estáticos en la clase**: Los métodos y campos estáticos pertenecen a la propia función constructora de la clase, no a las instancias. Una factoría estática como Money.zero() se puede llamar así sin instancia. Dentro de un método estático, this se refiere a la clase cuando se llama como Class.method(), lo que admite patrones de factoría polimórficos en subclases. Coloque en estáticos los auxiliares que no necesiten estado de instancia.

**Campos privados**: Los campos privados declarados con prefijo de almohadilla se instalan por instancia y solo son accesibles dentro del cuerpo de la clase. Acceder desde fuera lanza error, y acceder mediante un receptor sin la ranura privada también lo lanza. El estado privado conviene para invariantes que deben guardar los accesores. Use campos privados con # para el estado que el código externo no deba tocar directamente.

### Cómo encajan las piezas

**Propiedad de instancia frente a de clase**: Una prueba útil de propiedad pregunta si el valor describe un objeto o todo el tipo. Los importes por objeto van en instancias, mientras que contadores, factorías y constantes compartidos van como estáticos. Poner mal un miembro obliga a instancias ficticias o filtra estado por objeto a la clase compartida. Pregunte si el miembro describe una instancia o todas las instancias.

**Herencia estática**: Las subclases heredan miembros estáticos por la cadena de prototypes de clase, así que una subclase puede llamar auxiliares estáticos heredados. El valor this dentro de un estático heredado llamado en la subclase es la subclase, lo que permite a las factorías crear instancias de subclase. La ubicación estática interactúa así con el diseño de herencia, en lugar de quedar aparte. Recuerde que los estáticos se heredan por la cadena de subclases.

**Campos de respaldo de accesores**: Un patrón común guarda los datos en un campo con otro nombre y los expone mediante un par getter y setter validado. El setter puede rechazar escrituras inválidas antes de asignar y proteger invariantes. La separación de nombres entre almacenamiento y superficie evita trampas de recursión y hace funcionar el patrón. Guarde en un campo privado o separado y exponga una superficie accesora protegida.

| Tipo de miembro | Acceso mediante | this dentro | Uso |
|---|---|---|---|
| Método de instancia | instancia | receptor instancia | comportamiento por objeto |
| Accesor | propiedad de instancia | receptor instancia | vistas calculadas o protegidas |
| Método estático | nombre de la clase | receptor clase | factorías y auxiliares compartidos |
| Campo privado | solo dentro de la clase | instancia propietaria | estado encapsulado |

### Comprobar su comprensión

Clasifique una lista larga de miembros antes de escribir código: un importe formateado, un código de moneda guardado por instancia, un contador de conversiones compartido por todas las instancias, una factoría con argumentos predeterminados y un setter de importe validado. Para cada elemento indique el propietario, la vía de acceso y el receptor que verá la implementación. El importe formateado es un accesor de instancia, la moneda es dato de instancia, el contador es campo estático, la factoría es estática y el setter es un accesor de instancia que protege almacenamiento privado. Escribir antes esa tabla de clasificación evita los errores típicos de borrador: factorías con instancia ficticia y nombres de accesor que colisionan con campos de datos. La misma tabla es una técnica sólida para el examen cuando las opciones mezclan ubicación estática y de instancia.

## Cómo funciona en la práctica

El getter display calcula desde los centavos privados, y la factoría estática zero crea una instancia sin que quien llama repita el argumento del constructor.

```js
class Money {
  #cents = 0;
  constructor(cents) { this.#cents = cents; }
  get display() { return "$" + (this.#cents/100).toFixed(2); }
  static zero() { return new Money(0); }
}
const price = new Money(1250);
console.log(price.display, Money.zero().display);
```

Leer price.display invoca el getter del prototype con price como receptor y devuelve $12.50 desde el valor privado en centavos. Money.zero() corre como estático con la clase de receptor y devuelve una instancia nueva cuyo display es $0.00. La llamada a la factoría no necesita instancia, y ningún código externo puede asignar #cents directamente porque la ranura privada es propia de la clase. Las preguntas del examen colocan miembros en estos cuatro ámbitos y preguntan qué vía de acceso funciona, qué receptor ve un miembro y qué colisiones de nombre ocultan accesores. Ordenar antes cada miembro por propiedad vuelve mecánicas esas preguntas.

### Diagnóstico resuelto: el accesor es visible, pero el estado de respaldo es privado

Quien llama lee `price.display` y recibe `$12.50`, pero un intento de leer `price.#cents` falla durante el análisis sintáctico. Ese fallo es el esperado: un nombre privado forma parte de la sintaxis de la clase y no se puede referenciar fuera del cuerpo de la clase que lo declara. El getter es la superficie pública de lectura y se ejecuta con `price` como receptor, por lo que puede acceder al campo privado y calcular el importe formateado actual. La fábrica estática `Money.zero()` es otra superficie: se llama a través de la clase y devuelve una instancia nueva. Al revisar el error, distinga una referencia ilegal a un nombre privado de la ausencia de un getter, y separe los miembros estáticos de la clase de los campos de instancia. Mantenga el valor privado y pruebe el comportamiento público mediante el accesor admitido.

:::predict `price.display` devuelve 12 dólares y 50 centavos, pero añadir `console.log(price.#cents)` fuera de `Money` provoca un error de sintaxis. ¿Cuál es el diagnóstico y la verificación correctos?
El nombre privado no se puede referenciar fuera del cuerpo de la clase que lo declara. Mantenga `#cents` encapsulado y compruebe el valor mediante `display`, que se ejecuta como getter con `price` de receptor. Llame a `Money.zero()` a través de la clase para probar por separado el comportamiento de la fábrica estática.
:::

```oca-lab
{
  "id": "jsa-l-2-1b-keep-private-state-encapsulated",
  "type": "branch",
  "title": "Mantener el estado privado detrás del accesor",
  "prompt": "Diagnostique un error de quien llama sin exponer el campo privado.",
  "trademark": "Ejercicio ilustrativo de JavaScript basado en el lenguaje ECMAScript.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Dada la clase `Money` de la lección, `new Money(1250).display` devuelve 12 dólares y 50 centavos, pero `price.#cents` fuera de la clase causa un error de sintaxis. ¿Cuál es la corrección adecuada?",
      "choices": [
        {"label": "Mantener privado el campo y leer el valor mediante `price.display`.", "verdict": "best", "outcome": "El getter público formatea los centavos privados con la instancia como receptor.", "explain": "Un nombre privado no puede referenciarse fuera del cuerpo de la clase que lo declara.", "next": "second"},
        {"label": "Cambiar `#cents` por `cents` para que quienes llaman lo inspeccionen directamente.", "verdict": "avoid", "outcome": "El estado de implementación se vuelve público y se pueden romper invariantes.", "explain": "Use el accesor como superficie de lectura admitida."},
        {"label": "Cambiar el getter a método estático y llamarlo sin una instancia.", "verdict": "avoid", "outcome": "Un método estático no recibe como receptor una ranura privada de instancia.", "explain": "El valor formateado pertenece a una instancia de Money."}
      ]
    },
    "second": {
      "prompt": "Quien llama también necesita un objeto Money con valor cero. ¿Qué llamada usa la fábrica estática en el nivel que le corresponde?",
      "choices": [
        {"label": "Llamar a `Money.zero()` e inspeccionar el getter `display` de la instancia devuelta.", "verdict": "best", "outcome": "La fábrica pertenece a la clase y devuelve una instancia nueva para el accesor público.", "explain": "Los miembros estáticos se acceden mediante la clase; los getters de instancia, mediante instancias."},
        {"label": "Llamar a `price.zero()` y luego leer `price.#cents`.", "verdict": "avoid", "outcome": "La fábrica es estática y el campo privado sigue siendo inaccesible fuera de la clase.", "explain": "Distinga la propiedad de la clase y la de la instancia."},
        {"label": "Asignar `Money.cents = 0` y esperar que cambien las instancias existentes.", "verdict": "avoid", "outcome": "Esto crea o cambia una propiedad de clase, no el estado privado de cada instancia.", "explain": "Una propiedad estática no sustituye los datos privados de instancia."}
      ]
    }
  }
}
```

:::warning Errores comunes
- **Llamar un auxiliar estático mediante una instancia.** Los estáticos viven en la clase, así que el acceso por instancia no los encuentra como ayudantes propios.
- **Nombrar un campo de datos con el nombre del accesor.** La propiedad propia de datos oculta al accesor del prototype y rompe las lecturas calculadas.
- **Esperar que los campos privados sean propiedades ordinarias.** Los campos con # no son claves enumerables y rechazan el acceso externo.
- **Poner estado por instancia en estáticos.** Todas las instancias compartirían y sobrescribirían la misma ranura.
- **Crear instancias ficticias para auxiliares de nivel de clase.** Los estáticos existen precisamente para evitar ese patrón.
:::

:::exam-lens Enfoque del examen
- Elija un miembro estático cuando un auxiliar no necesite instancia y deba llamarse en la clase.
- Prediga colisiones entre campos de datos y accesores del prototype con el mismo nombre.
- Indique el receptor dentro de métodos estáticos y accesores de instancia.
- Explique qué impiden los campos privados con # frente a las propiedades ordinarias.
:::

## Resumen

- **Accesores de clase**: Mantenga los nombres de accesor distintos de los nombres de los campos de datos de respaldo.
- **Estáticos en la clase**: Coloque en estáticos los auxiliares que no necesiten estado de instancia.
- **Campos privados**: Use campos privados con # para el estado que el código externo no deba tocar directamente.
- **Propiedad de instancia frente a de clase**: Pregunte si el miembro describe una instancia o todas las instancias.
- **Herencia estática**: Recuerde que los estáticos se heredan por la cadena de subclases.
- **Campos de respaldo de accesores**: Guarde en un campo privado o separado y exponga una superficie accesora protegida.
