---
id: jsa-l-3.1b
exam: jsa
lang: es
title: "Arreglos con métodos funcionales, más Sets y Maps"
summary: "Transforme y agregue arreglos con map, filter y reduce, elimine duplicados con Set y guarde datos por clave con Map en orden de inserción."
---

## Escenario

Un informe de ventas debe quedarse solo con facturas pagadas, calcular cada total con impuestos y sumar el resultado. Los bucles anidados funcionan, pero son difíciles de revisar, y una primera reescritura funcional muta el arreglo fuente al filtrar. Una lista separada de clientes contiene duplicados que deben colapsar manteniendo intactos los nombres, y el código de búsqueda escanea repetidamente un arreglo de objetos por identificador. El ticket pide un proceso funcional sobre arreglos, un Set para unicidad y un Map para acceso por clave con iteración predecible.

## Lo que necesita saber

### Ideas centrales

**Transformaciones con map**: El map de arreglos construye un arreglo nuevo aplicando un callback a cada elemento y recogiendo los valores devueltos. No modifica el arreglo receptor, lo que hace revisables los procesos, porque cada etapa produce un valor nuevo. Los callbacks reciben argumentos de valor, índice y arreglo, en ese orden. Use map para derivar un arreglo nuevo sin mutar la fuente.

**Selección con filter**: El filter de arreglos conserva los elementos para los que el callback devuelve un valor veraz, y produce un arreglo nuevo más corto. Los callbacks de selección expresan directamente predicados como el estado pagado o umbrales de importe. Como map, filter deja intacta la fuente, así que las etapas se componen sin mutación oculta. Use filter para seleccionar elementos según un predicado declarado.

**Agregación con reduce**: El reduce de arreglos pliega elementos en un solo valor acumulador usando un callback y un valor inicial. La suma es el caso común, aunque reduce también construye objetos y estructuras agrupadas cuando el acumulador empieza vacío. Un valor inicial explícito define el comportamiento con arreglos vacíos y evita la acumulación accidental de cadena desde el primer elemento. Suministre un valor inicial de acumulador e indique el tipo del resultado plegado.

### Cómo encajan las piezas

**find, some y every**: Find devuelve el primer elemento coincidente o undefined, some informa de si algún elemento coincide, y every informa de si todos coinciden. Cada uno responde a una pregunta distinta, así que elegir entre ellos consiste en emparejar la redacción de la pregunta. Se detienen pronto cuando la respuesta está decidida, a diferencia de las transformaciones completas. Empareje find, some y every con preguntas de primero, alguno y todos.

**Unicidad y pertenencia con Set**: Un Set guarda valores únicos con igualdad SameValueZero, así que los duplicados colapsan durante la construcción o la adición. Las pruebas de pertenencia con has corren en tiempo constante medio, en lugar de un escaneo lineal. La iteración sigue el orden de inserción de los valores añadidos primero al conjunto. Use Set para deduplicar y para preguntas rápidas de pertenencia.

**Almacenamiento por clave con Map**: Un Map guarda pares de clave y valor con claves de cualquier tipo, y conserva el orden de inserción al iterar. A diferencia de los objetos planos, las claves numéricas y de cadena permanecen distintas: get devuelve undefined para claves ausentes, mientras has distingue valores undefined guardados. Los Maps convienen para búsquedas derivadas de datos donde los escaneos se repetirían. Use Map cuando varíen los tipos de clave o deba conservarse el orden de inserción.

| Método o tipo | Devuelve | Muta la fuente |
|---|---|---|
| map | arreglo nuevo transformado | no |
| filter | arreglo nuevo seleccionado | no |
| reduce | un valor acumulador | no |
| Set has | pertenencia booleana | no |
| Map get | valor guardado o undefined | no |

### Comprobar su comprensión

Reescriba un informe con bucles anidados dos veces, primero con sentencias separadas de filter, map y reduce, después con las mismas operaciones encadenadas en una expresión. Compare legibilidad y valores intermedios registrando cada etapa en la versión separada. La versión separada revela qué etapa mezclaba el bucle original, normalmente selección y transformación. Un segundo ejercicio construye un Map desde objetos de un arreglo y realiza búsquedas con clave numérica, clave de cadena y clave ausente, registrando por separado los resultados de has y get. Ese contraste entre has y get para valores undefined guardados es una trampa frecuente del examen, y observarlo una vez evita confusiones posteriores en código de validación.

Mantenga el hábito de llevar un cuaderno breve de laboratorio: registre el fragmento, el valor predicho, el valor real y una frase que nombre la regla que explique cualquier diferencia. Ese hábito convierte una salida sorprendente en una regla con nombre, la habilidad exacta que miden las preguntas de escenario. Revise las diferencias al día siguiente con un fragmento nuevo construido solo desde la regla, para que esta se recuerde en lugar de solo reconocerse en la página.

## Cómo funciona en la práctica

El proceso filtra las facturas pagadas, mapea los importes con impuestos, reduce a un total, deduplica nombres mediante un Set e indexa facturas en un Map por identificador numérico.

```js
const invoices = [
  { id: 1, paid: true, amount: 100 },
  { id: 2, paid: false, amount: 50 },
  { id: 3, paid: true, amount: 25 }
];
const taxed = invoices.filter((i) => i.paid).map((i) => i.amount*1.2);
const total = taxed.reduce((sum, v) => sum+v, 0);
const names = ["Ada", "Ada", "Lin"];
const unique = [...new Set(names)];
const byId = new Map(invoices.map((i) => [i.id, i]));
console.log(total, unique, byId.get(3).amount, byId.has(9));
```

Filtrar conserva los importes 100 y 25, mapear aplica el factor impositivo y produce 120 y 30, y reducir con un cero inicial da 150. Expandir un Set de nombres a un arreglo deduplica manteniendo el orden de primera inserción, y da Ada y Lin. El Map guarda las claves numéricas como números, así que get(3) devuelve la tercera factura mientras una búsqueda con clave de cadena fallaría, y has(9) informa false para el identificador ausente. Las preguntas del examen prueban orden del proceso, efectos del acumulador inicial, porciones de argumentos del callback y la diferencia de rigor de tipos entre claves de Map y claves de objeto en un patrón compacto de escenario.

## Errores comunes

- **Mutar el arreglo fuente dentro de callbacks de map o filter.** Los métodos funcionales devuelven arreglos nuevos, y la mutación oculta de la fuente rompe el razonamiento del proceso.
- **Omitir el valor inicial de reduce.** El primer elemento se vuelve el acumulador, lo que cambia tipos y rompe el manejo de arreglos vacíos.
- **Usar find para preguntas de alguno o todos.** Cada método responde a una pregunta de cuantificador distinta y devuelve un tipo de resultado distinto.
- **Esperar que la deduplicación con Set ordene valores.** Los Sets conservan el orden de inserción de la primera aparición, así que la salida sigue el orden de entrada.
- **Buscar claves numéricas de Map con cadenas.** Las claves de Map conservan su tipo: la clave 3 y la clave "3" son entradas distintas.

## Enfoque del examen

- Ordene las etapas de filter, map y reduce, y prediga el valor agregado final.
- Indique el efecto del valor inicial de reduce sobre arreglos vacíos y sobre el tipo del acumulador.
- Elija find, some o every según la redacción de primero, alguno o todos en un escenario.
- Deduplique con Set y busque claves tipadas con Map, separando has de get.

## Resumen

- **Transformaciones con map**: Use map para derivar un arreglo nuevo sin mutar la fuente.
- **Selección con filter**: Use filter para seleccionar elementos según un predicado declarado.
- **Agregación con reduce**: Suministre un valor inicial de acumulador e indique el tipo del resultado plegado.
- **find, some y every**: Empareje find, some y every con preguntas de primero, alguno y todos.
- **Unicidad y pertenencia con Set**: Use Set para deduplicar y para preguntas rápidas de pertenencia.
- **Almacenamiento por clave con Map**: Use Map cuando varíen los tipos de clave o deba conservarse el orden de inserción.
