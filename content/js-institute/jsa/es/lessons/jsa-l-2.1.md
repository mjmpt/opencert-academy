---
id: jsa-l-2.1
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-2.1
lang: es
title: Declarar clases con constructores, campos y métodos
summary: Declare clases con constructores y campos públicos, defina métodos de instancia y cree instancias correctamente con new.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/class
  title: Class declarations (MDN)
  checked: 2026-12-09
  expect:
  - class declarations
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/Constructor
  title: Constructor (MDN)
  checked: 2026-12-09
  expect:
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
Un módulo de facturación pasa de funciones constructoras a clases para que las reglas de validación se vean en una sola declaración. El primer borrador declara un constructor que fija un saldo, un método deposit y un campo para el titular. Las instancias creadas sin new fallan en ejecución, lo que el equipo trata al principio como defecto de la clase. Un segundo borrador inicializa un campo en el constructor y como campo de clase a la vez, y el valor final depende del orden de declaración. El ticket exige una declaración de clase limpia, con tiempos de inicialización predecibles.
:::

## Lo que necesita saber

### Ideas centrales

**Declaraciones de clase**: Una declaración de clase introduce una función constructora con nombre, con un prototype para sus métodos y una estructura interna definida. Las clases se evalúan en modo estricto y no se elevan como las declaraciones de función, así que usar una clase antes de su declaración en orden de código falla. La forma declarativa se lee como un plano, aunque se construye con la misma maquinaria de prototypes que las funciones constructoras. Indique que las clases son constructoras en modo estricto y no se elevan.

**Constructores en clases**: Un constructor de clase llamado explícitamente constructor se ejecuta cuando new crea una instancia, después de aplicarse las reglas de orden de los campos. Asigna campos mediante this y puede validar parámetros antes de asignar. Una clase sin constructor explícito recibe uno predeterminado, que reenvía argumentos al padre en clases derivadas o no hace nada en clases base. Nombre el constructor como el paso de preparación por instancia para las llamadas con new.

**Campos públicos de clase**: Los campos públicos declarados en el cuerpo de una clase se instalan como propiedades propias en cada instancia durante la construcción. Sus inicializadores corren en orden de declaración en el punto que especifica el lenguaje, y pueden sobrescribir asignaciones del constructor cuando ambos fijan el mismo nombre. El momento de los campos es así parte del contrato de orden, no un detalle menor. Coloque los inicializadores de campo con deliberación, porque corren durante la construcción en orden.

### Cómo encajan las piezas

**Métodos de instancia**: Los métodos declarados en el cuerpo de una clase viven en el prototype, los comparten las instancias y reciben this del receptor de la llamada. Son no enumerables, a diferencia de los métodos añadidos por asignación en estilos antiguos. Llamar un método mediante una instancia sigue la misma regla de receptor que los métodos de objeto, incluidos los fallos al extraer sin bind. Describa los métodos de clase como funciones del prototype compartidas, enlazadas por la forma de llamada.

**Crear instancias con new**: Los constructores de clase lanzan error cuando se llaman sin new, lo que evita las escrituras globales accidentales de las funciones constructoras simples. La expresión new crea la instancia, ejecuta los campos y la lógica del constructor, y produce la instancia. Esa imposición es una ventaja práctica de las clases en código moderno, más allá de la legibilidad. Cree siempre instancias de clase mediante new y espere que las llamadas simples lancen error.

**Expresiones de clase**: Una expresión de clase asignada a una variable crea un valor de clase anónimo o con nombre opcional, usable de las mismas formas. Conviene para factorías que generan una clase desde parámetros. El valor resultante se comporta como una clase declarada una vez creada, incluidos métodos del prototype y la imposición de new. Use expresiones de clase cuando haya que fabricar un valor de clase.

| Miembro de clase | Dónde vive | Se ejecuta cuando |
|---|---|---|
| campo | propiedad propia por instancia | durante la construcción |
| Cuerpo del constructor | asignaciones a this | durante la invocación con new |
| método | prototype, compartido | al llamar |
| Miembro estático | en la propia clase | al acceder por la clase |

### Comprobar su comprensión

Un ejercicio fiable de laboratorio: declare una clase con un inicializador de campo que registra una línea, un constructor que registra otra y un método que registra una tercera. Cree una instancia, llame después el método y empareje cada línea con su fase. Las líneas de construcción aparecen durante new, antes de toda llamada a método, y la del método solo al invocarlo. Después fije la misma propiedad desde el campo y desde el constructor, y prediga el superviviente antes de ejecutar el cambio. Ese ejercicio cubre la trampa de orden más probada en declaraciones de clase. Terminar con un intento de llamada simple muestra el TypeError que distingue a los constructores de clase de los antiguos constructores de función en las preguntas de escenario.

## Cómo funciona en la práctica

El campo holder se inicializa primero, el constructor asigna después el titular y el saldo suministrados, y deposit actualiza la instancia mediante this.

```js
class Account {
  holder = "unassigned";
  constructor(holder, balance) {
    this.holder = holder;
    this.balance = balance;
  }
  deposit(amount) { this.balance += amount; return this.balance; }
}
const acct = new Account("Ada", 50);
console.log(acct.deposit(25), acct.holder);
```

La llamada a deposit devuelve 75 porque el método corre con acct como receptor y suma a su campo balance propio. La lectura de holder devuelve Ada, lo que muestra que la asignación del constructor venció al inicializador de campo asignado antes durante la construcción. Invertir ese orden en el fuente cambiaría qué valor sobrevive, por lo que el momento de los campos pertenece a las listas de revisión. Crear una instancia sin new lanzaría un TypeError en lugar de producir un objeto usable, protección que falta en las funciones constructoras simples. Los escenarios del examen exploran orden de declaración, inicialización de campos, comportamiento del receptor del método y el requisito de new como hechos separados dentro de una clase breve.

### Diagnóstico resuelto: el orden de construcción explica el saldo mostrado

Un informe de soporte muestra una instancia de `Account` con un saldo distinto del valor predeterminado del campo de clase. El constructor recibe `50`, lo asigna a `this.balance` y después quien llama ejecuta `deposit(25)`. El resultado visible es `75`, mientras que el titular es el argumento del constructor, `Ada`. Siga la instancia en orden: el inicializador del campo crea primero la propiedad propia, la asignación del constructor reemplaza después ese valor y el método del prototipo actualiza la misma instancia. No se trata de un saldo compartido en el prototipo, porque cada `new Account(...)` obtiene sus propios campos. Si se extrae un método y se llama como función independiente, su receptor puede ser distinto; compruebe la forma de llamada antes de culpar al constructor. Una revisión útil registra el valor inicial del campo, los argumentos del constructor y el receptor en la llamada al método.

:::predict La traza de `new Account("Ada", 50)` seguida de `deposit(25)` imprime `75 Ada`, aunque el campo de clase inicia `holder` como `"unassigned"`. ¿Qué pasos de construcción explican el resultado?
El inicializador del campo se ejecuta durante la construcción y, después, el constructor asigna `"Ada"` a `holder` y `50` a `balance`. Más tarde, `deposit` se ejecuta con la instancia como receptor y eleva el saldo a `75`. La asignación del constructor es la escritura posterior de `holder`.
:::

:::warning Errores comunes
- **Llamar una clase sin new.** Los constructores de clase lanzan error en llamadas simples; crear instancias exige el operador new.
- **Fijar un campo en dos lugares sin conocer el orden.** Inicializadores de campo y asignaciones del constructor corren en momentos definidos, y gana el efecto posterior.
- **Esperar que las declaraciones de clase se eleven como funciones.** Las clases están en zona muerta temporal antes de su declaración y lanzan error si se usan pronto.
- **Extraer métodos de clase esperando conservar el receptor.** Los métodos ordinarios del prototype aún dependen del receptor de la llamada.
- **Confundir un valor de clase con una instancia.** La declaración crea una función constructora; new crea las instancias con datos.
:::

:::exam-lens Enfoque del examen
- Trace el orden de inicialización de campos en relación con asignaciones del constructor para la misma propiedad.
- Indique que los métodos de clase viven en el prototype y no son enumerables.
- Prediga el error cuando se llama una clase sin new.
- Explique qué hace un constructor predeterminado en una clase base y en una derivada.
:::

## Resumen

- **Declaraciones de clase**: Indique que las clases son constructoras en modo estricto y no se elevan.
- **Constructores en clases**: Nombre el constructor como el paso de preparación por instancia para las llamadas con new.
- **Campos públicos de clase**: Coloque los inicializadores de campo con deliberación, porque corren durante la construcción en orden.
- **Métodos de instancia**: Describa los métodos de clase como funciones del prototype compartidas, enlazadas por la forma de llamada.
- **Crear instancias con new**: Cree siempre instancias de clase mediante new y espere que las llamadas simples lancen error.
- **Expresiones de clase**: Use expresiones de clase cuando haya que fabricar un valor de clase.
