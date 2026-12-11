---
id: jsa-l-3.4
exam: jsa
lang: es
title: "Extender objetos incorporados y riesgos implicados"
summary: "Reconozca los efectos de modificar prototypes de objetos incorporados, sopese la extensión frente a envoltorios locales y evite romper la enumeración y las bibliotecas."
---

## Escenario

Un equipo considera añadir un método auxiliar a todos los arreglos mediante Array.prototype, para que el código de aplicación pueda llamarlo directamente. La propuesta promete comodidad, pero una biblioteca compartida itera después un arreglo con for in y encuentra inesperadamente el nombre del auxiliar. Una segunda propuesta parchea el manejo de trim de String.prototype para una pantalla heredada. La revisión de diseño pregunta cuándo es aceptable extender un incorporado, qué se rompe en enumeración y compatibilidad, y qué alternativas locales logran el mismo resultado con seguridad.

## Lo que necesita saber

### Ideas centrales

**Mutación compartida del prototype**: Los constructores incorporados poseen objetos prototype compartidos por cada instancia, así que añadir una propiedad a Array.prototype cambia el comportamiento de todos los arreglos del realm. El cambio es global dentro de ese realm, no limitado a un módulo o función. El código de bibliotecas, las pruebas y los scripts de usuario heredan la modificación, lo acepten o no. Describa las ediciones de prototypes incorporados como cambios compartidos de todo el realm.

**Visibilidad en la enumeración**: Los métodos añadidos por asignación a un prototype son enumerables por defecto, y los bucles for in sobre instancias pueden encontrar los nombres nuevos. Las definiciones estilo clase y defineProperty pueden instalar auxiliares no enumerables ocultos a la enumeración. La elección de visibilidad determina si el código de iteración se rompe inesperadamente tras la extensión. Instale los auxiliares no enumerables cuando la extensión sea inevitable.

**Riesgo de colisión y nombres**: Los nombres añadidos a prototypes compartidos pueden colisionar con adiciones futuras del lenguaje o con auxiliares instalados por otras bibliotecas. Un futuro método incorporado con el mismo nombre cambia en silencio qué implementación recibe el código de aplicación. Nombres de auxiliar con prefijo o espacio de nombres reducen la probabilidad de colisión, sin eliminar el acoplamiento global. Prefiera nombres distintivos y espere riesgo de colisión en realms compartidos.

### Cómo encajan las piezas

**Alternativas locales**: Las funciones auxiliares simples, los objetos envoltorio y los tipos subclase logran la mayoría de los objetivos de extensión sin mutación global. Una función local trimCode(texto) limita el comportamiento a quienes la importan. Extender Array mediante extends es posible para colecciones especializadas, con advertencias sobre el comportamiento de species y los métodos de creación de arreglos. Recurra a auxiliares locales o subclases antes de tocar prototypes incorporados.

**Compatibilidad entre realms**: Cada realm, como un iframe o un contexto worker, lleva sus propios prototypes incorporados, así que una extensión instalada en un realm no aparece en otro. El código que supone disponibilidad universal tras parchear falla cuando los valores cruzan fronteras de realm. Las comprobaciones instanceof enfrentan límites similares de identidad de realm. Recuerde que parchear prototypes es por realm, no universal.

**Mantenimiento y dirección de estándares**: La práctica moderna del lenguaje desaconseja parchear incorporados, porque bibliotecas y estándares futuros suponen una superficie limpia. Los polyfills para funciones de estándar acordadas siguen procesos definidos, mientras que los auxiliares de comodidad de aplicación pertenecen a módulos de aplicación. El estándar de revisión es justificar cualquier cambio de superficie compartida como un polyfill estilo estándar, en lugar de un atajo de comodidad. Trate la modificación de incorporados como excepción revisada, no como estilo de codificación.

| Enfoque | Alcance | Riesgo principal |
|---|---|---|
| Añadir a Array.prototype | todos los arreglos del realm | enumeración y colisiones |
| Auxiliar no enumerable | todos los arreglos del realm | sigue habiendo acoplamiento global |
| Función local | módulos que importan | ninguno más allá de las importaciones |
| Subclase extends Array | instancias de la subclase | advertencias de species y creación |

### Comprobar su comprensión

Demuestre la fuga de enumeración en un script de prueba añadiendo un auxiliar enumerable a Array.prototype, recorriendo un arreglo simple con for in y registrando la clave extra. Retire después el auxiliar y repita el bucle para confirmar que la superficie vuelve a ser solo índices. Esa observación de antes y después hace tangible el alcance global, como la prosa no puede. Después reescriba un hipotético sitio de llamada parcheado usando una función auxiliar local y compare los requisitos de importación de ambas versiones. La versión local nombra su dependencia en la frontera del módulo, mientras que la parcheada oculta la dependencia en el orden de mutación global, lo que explica por qué las revisiones prefieren auxiliares explícitos en bases de código mantenibles y por qué las opciones del examen favorecen soluciones locales.

Prefiera leer los valores con las mismas operaciones que usará el examen: acceso a propiedades, iteración, llamadas explícitas a métodos en instancias y salida de consola de typeof o de resultados de Object.keys. Cuando un resultado sorprenda, reduzca el fragmento hasta que quede un solo mecanismo, como búsqueda en el prototype, coerción o enlace del receptor. Los experimentos pequeños con una sola pieza móvil resuelven estas preguntas más rápido que releer una definición.

## Cómo funciona en la práctica

Una función auxiliar local devuelve el último elemento o null sin tocar Array.prototype, y el bucle for in muestra solo claves de índice porque nada enumerable se añadió al prototype.

```js
// local helper preferred
const lastOrNull = (arr) => (arr.length ? arr[arr.length-1] : null);
const values = [1, 2, 3];
console.log(lastOrNull(values), lastOrNull([]));
for (const key in values) {
  console.log("key", key);
}
```

El auxiliar devuelve 3 para el arreglo poblado y null para el vacío, y cubre el caso límite explícitamente en el sitio de llamada. El bucle imprime solo las claves de índice 0, 1 y 2, lo que demuestra la superficie limpia de enumeración que conservan los auxiliares locales. Si lastOrNull se hubiera asignado a Array.prototype por asignación predeterminada, los nombres enumerables de auxiliar podrían filtrarse a bucles así y sorprender a código ajeno que observa el comportamiento de arreglos. Los escenarios del examen piden rechazar el parche de incorporados para auxiliares de aplicación y predecir el daño a la enumeración cuando se describe un parche, así que nombrar alcance, visibilidad y riesgo de colisión da la respuesta completa en cada caso.

## Errores comunes

- **Parchear Array.prototype por comodidad de aplicación.** El cambio abarca todo el realm y acopla código ajeno a un auxiliar de un equipo.
- **Añadir auxiliares enumerables a prototypes compartidos.** Los bucles for in sobre instancias pueden encontrar nombres de auxiliar y romper lógica posterior.
- **Elegir nombres genéricos para auxiliares.** Las colisiones con bibliotecas o futuros incorporados redirigen llamadas en silencio.
- **Suponer que parchear cruza fronteras de realm.** Iframes y workers llevan prototypes incorporados separados.
- **Recurrir a ediciones de prototype antes que a auxiliares locales.** Una función simple importada cubre la mayoría de los casos con alcance explícito y sin riesgo global.

## Enfoque del examen

- Indique el alcance de todo el realm al añadir propiedades a prototypes incorporados.
- Prediga el daño a la enumeración de auxiliares enumerables instalados por asignación.
- Nombre los riesgos de colisión y compatibilidad de modificar una superficie compartida.
- Elija funciones locales, envoltorios o subclases en lugar de parchear incorporados para auxiliares de aplicación.

## Resumen

- **Mutación compartida del prototype**: Describa las ediciones de prototypes incorporados como cambios compartidos de todo el realm.
- **Visibilidad en la enumeración**: Instale los auxiliares no enumerables cuando la extensión sea inevitable.
- **Riesgo de colisión y nombres**: Prefiera nombres distintivos y espere riesgo de colisión en realms compartidos.
- **Alternativas locales**: Recurra a auxiliares locales o subclases antes de tocar prototypes incorporados.
- **Compatibilidad entre realms**: Recuerde que parchear prototypes es por realm, no universal.
- **Mantenimiento y dirección de estándares**: Trate la modificación de incorporados como excepción revisada, no como estilo de codificación.
