---
id: jsa-l-1.2
exam: jsa
lang: es
title: "Enumerar claves, valores y entradas de forma segura"
summary: "Liste las claves, los valores y las entradas enumerables propias con Object.keys, Object.values, Object.entries y bucles for in."
---

## Escenario

Un script de informes debe imprimir cada ajuste de un objeto de usuario, con su nombre y su valor, sin imprimir nombres auxiliares heredados del prototype. El primer intento usa for in e imprime nombres inesperados de la cadena. Un segundo intento usa Object.keys, pero pierde qué valor corresponde a cada clave cuando registra los valores por separado. El ticket pide un patrón fiable de enumeración, una explicación de las propiedades enumerables propias y una advertencia sobre el orden con claves enteras.

## Lo que necesita saber

### Ideas centrales

**Propiedades enumerables propias**: Las herramientas de enumeración informan generalmente de las propiedades propias y enumerables con claves de cadena, las que exponen normalmente los objetos con forma de datos. Las no enumerables y las con clave de símbolo siguen reglas distintas y la familia de Object.keys las omite. Saber qué propiedades son enumerables explica por qué algunos datos almacenados nunca aparecen en un informe. Nombre las propiedades enumerables propias como el conjunto predeterminado de enumeración.

**Object.keys y Object.values**: Object.keys devuelve un arreglo de claves de cadena enumerables propias y Object.values devuelve los valores correspondientes en el mismo orden. Juntos describen el contenido del objeto, aunque emparejar dos llamadas separadas es menos directo que usar entradas. Las claves enteras se ordenan primero numéricamente, seguidas por las de cadena en orden de inserción. Use claves para los nombres y valores para los contenidos, y tenga en cuenta el orden entero.

**Object.entries y desestructuración**: Object.entries devuelve pares de clave y valor como arreglos de dos elementos, que encajan con la desestructuración de arreglos en un bucle. Así cada nombre permanece unido a su valor en una sola pasada, sin desajustes si los valores cambian entre llamadas. Las entradas son la opción habitual para imprimir ambos lados juntos. Use entradas cuando nombres y valores deban ir emparejados en una pasada.

### Cómo encajan las piezas

**Bucles for in**: Un bucle for in itera nombres enumerables, incluidos los heredados, y puede imprimir nombres del prototype que Object.keys omitiría. Proteger cada iteración con hasOwn restaura el comportamiento solo propio. Sin protección, la enumeración de objetos planos sorprende a quien espera solo campos de datos. Proteja los bucles for in con hasOwn cuando solo deban imprimirse los campos proporcionados.

**Propiedades con clave de símbolo**: Object.keys, Object.values y Object.entries omiten las propiedades con clave de símbolo porque informan solo de claves de cadena. Estas siguen alcanzables por acceso directo con el símbolo. Los informes con los métodos de Object describen así solo la superficie de claves de cadena, por diseño deliberado. Recuerde que las claves de símbolo necesitan acceso directo o Object.getOwnPropertySymbols.

**Orden de enumeración**: Las claves con índice entero aparecen en orden numérico ascendente, luego las demás claves de cadena en orden de inserción, y los símbolos en su propio listado. Esa predictibilidad parcial ayuda a los informes, pero no es un orden de inserción completo entre tipos de clave mezclados. Si el código necesita el orden exacto de los datos, debe conservar un arreglo explícito de nombres. Indique la regla de enteros primero al predecir la salida.

| Método | Devuelve | Incluye heredadas |
|---|---|---|
| Object.keys | cadenas de clave | no |
| Object.values | valores | no |
| Object.entries | pares clave valor | no |
| for in | cadenas de clave | sí, salvo que se proteja |

### Comprobar su comprensión

Un ejercicio sólido consiste en predecir la salida de enumeración de un literal escrito en un orden incómodo, como una clave de cadena, una numérica y otra de cadena. Escriba la predicción antes de ejecutar el código, incluida la posición de la clave numérica, y compare después. Repita el ejercicio con una propiedad del prototype añadida mediante Object.create, para que for in vea un nombre heredado y Object.keys no. Registrar ambas salidas enseña qué herramienta responde a qué pregunta. En código profesional, ese hábito evita mezclar datos proporcionados con auxiliares heredados en los informes, y explica por qué se prefieren las entradas cuando nombres y valores deben ir juntos en una pasada.

Mantenga el hábito de llevar un cuaderno breve de laboratorio en este curso: registre el fragmento, el valor predicho, el valor real y una frase que nombre la regla que explica cualquier diferencia. Ese hábito convierte una salida sorprendente en una regla con nombre, que es exactamente la habilidad que miden las preguntas de escenario. Revise las diferencias al día siguiente con un fragmento nuevo construido solo desde la regla, para que la regla se recuerde en lugar de simplemente reconocerse en la página.

## Cómo funciona en la práctica

El script imprime primero las entradas emparejadas, compara después los arreglos separados de claves y valores, y muestra finalmente el patrón protegido de for in para los campos propios únicamente.

```js
const user = { name: "Ada", level: 3, "2": "second" };
for (const [key, value] of Object.entries(user)) {
  console.log(key, value);
}
console.log(Object.keys(user), Object.values(user));
for (const key in user) {
  if (Object.hasOwn(user, key)) console.log("own", key);
}
```

El bucle de entradas imprime cada nombre junto a su valor en una pasada, con la clave entera "2" ordenada antes que las claves de cadena name y level. Las llamadas separadas a claves y valores devuelven arreglos coincidentes en el mismo orden, lo que permite verificar la regla de emparejamiento. El bucle for in protegido imprime solo claves propias y muestra la protección con hasOwn que excluye los nombres heredados enumerables. Sin protección, los nombres heredados del prototype entrarían en un informe de datos proporcionados. El examen pone a prueba exactamente esa protección, la desestructuración de entradas y el orden con enteros primero.

## Errores comunes

- **Usar for in sin protección para informes de datos.** Los nombres heredados enumerables pueden aparecer en una salida destinada a los campos proporcionados.
- **Emparejar claves y valores de instantáneas separadas.** Los valores pueden cambiar entre llamadas; las entradas mantienen cada par unido.
- **Esperar inserción simple en las claves enteras.** Las numéricas van primero en orden ascendente, sin importar su posición en el literal.
- **Suponer que las claves de símbolo salen en Object.keys.** Los métodos habituales informan solo de claves de cadena.
- **Tratar el orden de enumeración como promesa para todos los tipos de clave.** Solo el orden parcial documentado es fiable.

## Enfoque del examen

- Elija Object.entries cuando un informe deba imprimir cada clave junto a su valor en una sola pasada.
- Proteja un bucle for in con hasOwn cuando la enumeración deba limitarse a las propiedades propias.
- Prediga el orden de las claves con forma entera en relación con las claves de cadena en la salida de enumeración.
- Indique qué propiedades omite Object.keys, incluidas las entradas heredadas y las entradas con clave de símbolo.

## Resumen

- **Propiedades enumerables propias**: Nombre las propiedades enumerables propias como el conjunto de enumeración predeterminado.
- **Object.keys y Object.values**: Use claves para los nombres y valores para los contenidos, y tenga en cuenta el orden de las claves enteras.
- **Object.entries y desestructuración**: Use entradas cuando nombres y valores deban ir emparejados.
- **Bucles for in**: Proteja los bucles for in con hasOwn cuando solo deban imprimirse los campos proporcionados.
- **Propiedades con clave de símbolo**: Recuerde que las claves de símbolo necesitan acceso directo o Object.getOwnPropertySymbols.
- **Orden de enumeración**: Indique la regla de ordenación con los enteros primero cuando prediga la salida de enumeración.
