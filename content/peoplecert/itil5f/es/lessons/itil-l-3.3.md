---
id: itil-l-3.3
exam: itil5f
lang: es
title: Actividades de adquisición y construcción
summary: Explicar la adquisición y construcción de ofertas, incluidas las opciones
  de crear, comprar y colaborar con un socio.
---

## Escenario

Un grupo logístico debe sustituir las herramientas de planificación de rutas de sus centros. Un proveedor ofrece un producto estándar que se adapta poco a las normas locales, un equipo interno propone crear una solución a medida y un socio regional sugiere adaptar su plataforma para tres centros. Finanzas ve tres precios y operaciones, tres perfiles de riesgo. La persona patrocinadora quiere una regla de decisión que valore el ajuste a los resultados, el coste total, la rapidez, las competencias y el coste de salida antes de firmar nada. La etapa del ciclo de vida es la de adquisición y construcción, y el registro debe justificar la decisión.

## Lo que necesita saber

### Adquirir o construir es una decisión de valor

Las actividades de adquisición y construcción crean u obtienen los elementos de la oferta necesarios para alcanzar los resultados: software, dispositivos, servicios de proveedores, configuración, datos y documentación. La decisión compara el ajuste a los resultados, el coste total durante la vida útil, el tiempo hasta obtener valor, el riesgo, las competencias necesarias y la posibilidad de abandonar o cambiar más adelante. El precio de la licencia por sí solo resulta engañoso, porque los costes de soporte, integración, formación y sustitución suelen ser los más importantes. En las preguntas del examen, quien lee con atención detecta esos costes, aunque estén a simple vista.

Interprete cada mención a un coste como parte de la decisión. La formación, la integración y las condiciones de salida deben figurar junto al precio principal en la tabla comparativa.

### La configuración preserva el ajuste estándar

Al comprar un producto estándar, la configuración adapta los parámetros, los flujos de trabajo y los datos a las necesidades locales sin reescribir el núcleo. Una personalización excesiva puede eliminar las vías de actualización y el valor del soporte del proveedor. El registro de diseño debe indicar qué normas locales son realmente importantes, qué hábitos pueden cambiar y en qué aspectos el producto debe seguir siendo estándar. Esta disciplina mantiene económicas las decisiones de adquisición en toda la organización.

Priorice la configuración para las variaciones locales, salvo que una norma legal o un requisito esencial para los resultados exija cambios más profundos. Las opciones que lo personalizan todo suelen indicar riesgos de coste y soporte.

### Los resultados de la construcción deben demostrar que todo está listo para la transición

El trabajo de construcción produce más que un servicio configurado. También produce evidencias de pruebas, puntos de integración para la supervisión, procedimientos de despliegue y reversión, y documentación operativa en la que se apoyará la transición. Cuando los equipos de construcción tratan estos elementos como simples trámites, la transición recibe una oferta sin validar y descubre las carencias una vez en producción. Por tanto, las actividades de adquisición y construcción incluyen criterios de salida explícitos, acordados con la transición, de modo que la preparación se demuestra con artefactos y no se afirma en una reunión.

Evalúe si la construcción está completa por los artefactos de transición: reversión probada, paneles, manuales operativos y preparación del soporte, no solo listas de funciones.

### El trabajo de construcción debe contemplar la operatividad desde el principio

La construcción incluye programación, configuración, pruebas, documentación, material formativo y preparación operativa. La operatividad significa que existen la supervisión, los procedimientos de soporte, el control de acceso, las copias de seguridad y los procedimientos conocidos para gestionar fallos antes de la transición. Una construcción que no se puede soportar genera incidentes desde el día de su lanzamiento. Por tanto, el enfoque del ciclo de vida evalúa los resultados de la construcción según la carga operativa que generan, no solo por la integridad de sus funciones.

Pregúntese qué recibe el equipo de soporte en la entrega. Los manuales operativos, las métricas y el personal formado son entregables de la construcción, no detalles que puedan dejarse para después de la transición.

La verificación requiere una observación reciente, no confiar en la memoria del cambio que acaba de realizarse. Vuelva a abrir el registro del ticket de la decisión de adquisición de la herramienta de planificación de rutas y compare los valores anteriores, la acción realizada y los valores posteriores en los mismos campos. Compruebe también que los cambios persisten, además del resultado inmediato: un parámetro guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden pasar una revisión rápida y fallar en la siguiente auditoría o ante el siguiente incidente. Compruebe también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que el responsable y los recuentos actuales de pasos sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tiene responsable. Registre la fuente exacta consultada, la fecha y el campo que demostró el resultado correcto, para que una persona revisora pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en evidencia, y el examen premia la evidencia cuando dos opciones parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Compare las tres opciones de planificación de rutas en un único registro de decisión que inspire confianza tanto a finanzas como a operaciones.

1. Puntúe cada opción según las reglas de resultados, incluidas las diferencias entre centros y los límites legales de conducción.
2. Calcule el coste total durante la vida útil prevista: licencia o construcción, integración, formación, soporte y salida.
3. Evalúe hasta qué punto la personalización del producto estándar afectaría a las actualizaciones y al soporte.
4. Analice las competencias que se necesitan internamente y las que aportarán los socios, y calcule el coste de las medidas de contratación o formación.
5. Pruebe la opción mejor valorada en un centro y mida los resultados, la experiencia y la carga de soporte.
6. Firme solo cuando el registro incluya la preparación para la transición, la operatividad y las condiciones de salida.

```text
options: standard product, custom build, partner platform
cost span: licence/build, integration, training, support, exit
fit test: local rules, legal limits, depot variation
operability: monitoring, run books, trained support
decision proof: pilot outcome and support load
```

El registro sustituye la comparación de precios por una evaluación del ciclo de vida. La licencia más barata puede dejar de serlo al incluir los costes de integración y salida. La opción del socio recibe una evaluación justa porque se explicitan el alcance de la adaptación y las condiciones de soporte. Para operaciones, las evidencias del proyecto piloto son más fiables que las demostraciones del proveedor.

| Opción | Ventaja | Coste oculto que debe calcularse |
|---|---|---|
| Adquirir un producto estándar | Rapidez y soporte del proveedor | Carencias de ajuste y condiciones de salida |
| Construir a medida | Ajuste exacto a las normas | Competencias, soporte y mantenimiento a largo plazo |
| Adaptar con un socio | Conocimiento local | Dependencia y derechos de cambio |

## Errores habituales

- **Comparar solo el precio de la licencia.** El valor depende del coste total durante la vida útil, no de la primera factura.
- **Personalizar en exceso un producto estándar.** Los cambios profundos hacen peligrar las actualizaciones y el soporte.
- **Tratar la construcción como si fuera solo programación.** Los entregables de operatividad evitan sorpresas durante la transición.
- **Saltarse el proyecto piloto.** La realidad de cada centro revela problemas de ajuste que el material comercial oculta.
- **Ignorar el coste de salida.** Las condiciones de dependencia determinan cada negociación y sustitución futuras.

## Aspectos clave para el examen

- Compare las opciones de crear, comprar y colaborar con un socio según el ajuste, el coste total, el riesgo, la rapidez y la salida.
- Calcule los costes de integración, formación, soporte y salida junto al coste principal.
- Preserve el valor del producto estándar mediante una configuración disciplinada.
- Exija evidencias de operatividad antes de aprobar la transición.

## Resumen

- En la decisión de adquisición de la herramienta de planificación de rutas, empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **Adquirir o construir es una decisión de valor**: Las actividades de adquisición y construcción crean u obtienen los elementos de la oferta necesarios para alcanzar los resultados: software, dispositivos, servicios de proveedores, configuración, datos y documentación.
- **La configuración preserva el ajuste estándar**: Al comprar un producto estándar, la configuración adapta los parámetros, los flujos de trabajo y los datos a las necesidades locales sin reescribir el núcleo.
- **Los resultados de la construcción deben demostrar que todo está listo para la transición**: El trabajo de construcción produce más que un servicio configurado.
- **El trabajo de construcción debe contemplar la operatividad desde el principio**: La construcción incluye programación, configuración, pruebas, documentación, material formativo y preparación operativa.
- Cierre el ticket solo cuando una comprobación reciente confirme el objetivo y la evidencia esté registrada.
