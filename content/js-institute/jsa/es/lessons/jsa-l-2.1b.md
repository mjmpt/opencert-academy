---
id: jsa-l-2.1b
exam: jsa
lang: es
title: "Accesores de clase, estáticos y diseño de superficie privada"
summary: "Añada pares de accesores y miembros estáticos a las clases, elija qué pertenece a las instancias y qué a la clase, y coloque bien los auxiliares compartidos."
---

## Escenario

Un tipo monetario necesita una propiedad de visualización formateada, siempre acorde con su importe y moneda, más un auxiliar de factoría que crea un valor cero sin repetir argumentos del constructor en todas partes. El primer borrador pone el auxiliar como método de instancia, lo que obliga a crear una instancia ficticia. Un segundo borrador define un getter con el mismo nombre que un campo de datos y crea un conflicto. El ticket exige accesores para vistas calculadas, estáticos para auxiliares de nivel de clase y una regla de decisión entre propiedad de instancia y de clase.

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

Compruebe desde quien llama, no desde la definición. Una función puede parecer correcta al declararla y fallar cuando quien llama la extrae, la pasa como callback o la invoca con otro receptor. Ejecute el mismo código por otra vía de llamada siempre que una lección trate contexto, herencia o finalización asíncrona, porque esos temas se definen por cómo se invoca, no por cómo se escribe.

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

## Errores comunes

- **Llamar un auxiliar estático mediante una instancia.** Los estáticos viven en la clase, así que el acceso por instancia no los encuentra como ayudantes propios.
- **Nombrar un campo de datos con el nombre del accesor.** La propiedad propia de datos oculta al accesor del prototype y rompe las lecturas calculadas.
- **Esperar que los campos privados sean propiedades ordinarias.** Los campos con # no son claves enumerables y rechazan el acceso externo.
- **Poner estado por instancia en estáticos.** Todas las instancias compartirían y sobrescribirían la misma ranura.
- **Crear instancias ficticias para auxiliares de nivel de clase.** Los estáticos existen precisamente para evitar ese patrón.

## Enfoque del examen

- Elija un miembro estático cuando un auxiliar no necesite instancia y deba llamarse en la clase.
- Prediga colisiones entre campos de datos y accesores del prototype con el mismo nombre.
- Indique el receptor dentro de métodos estáticos y accesores de instancia.
- Explique qué impiden los campos privados con # frente a las propiedades ordinarias.

## Resumen

- **Accesores de clase**: Mantenga los nombres de accesor distintos de los nombres de los campos de datos de respaldo.
- **Estáticos en la clase**: Coloque en estáticos los auxiliares que no necesiten estado de instancia.
- **Campos privados**: Use campos privados con # para el estado que el código externo no deba tocar directamente.
- **Propiedad de instancia frente a de clase**: Pregunte si el miembro describe una instancia o todas las instancias.
- **Herencia estática**: Recuerde que los estáticos se heredan por la cadena de subclases.
- **Campos de respaldo de accesores**: Guarde en un campo privado o separado y exponga una superficie accesora protegida.
