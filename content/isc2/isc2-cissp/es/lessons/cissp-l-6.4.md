---
id: cissp-l-6.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.4
lang: es
title: Analizar los resultados de las pruebas y generar informes
summary: 'Convertir los resultados brutos de las pruebas en decisiones: validación de hallazgos, priorización según el riesgo, informes claros
  para cada público, seguimiento de la corrección, gestión de excepciones y divulgación ética.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-25
  expect:
  - information security testing
- url: https://csrc.nist.gov/glossary/term/vulnerability_assessment
  title: Vulnerability assessment (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - vulnerability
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
Una empresa de comercio electrónico recibe su informe anual de prueba de penetración: 180 páginas, 214 hallazgos, la mayoría calificados como "medios" por el escáner que usaron los evaluadores. El CIO lo reenvía al equipo de infraestructura con una sola frase: "Corrijan todo esto". Tres meses después, se han cerrado 30 hallazgos, sobre todo los fáciles, mientras que el único hallazgo que permitió a los evaluadores apoderarse de una cuenta de administrador de pagos sigue abierto porque requiere un cambio de código. El CISO decide que el problema no fue la prueba, sino lo que ocurrió después. Los resultados de las pruebas deben analizarse, priorizarse según el riesgo real, comunicarse a las personas adecuadas y seguirse hasta su cierre, y las excepciones deben gestionarse de forma formal.
:::

## Lo que necesita saber
### De los resultados brutos a los hallazgos

Las herramientas de prueba y los evaluadores producen resultados brutos: resultados de escáneres, capturas de pantalla, registros y notas. El análisis convierte todo eso en hallazgos validados.

1. **Validar**: confirme que cada resultado es real. Los escáneres informan de falsos positivos; una comprobación manual o una segunda herramienta confirma el problema.
2. **Eliminar duplicados y agrupar**: la misma falta de parche en 400 servidores es un solo hallazgo con 400 instancias, no 400 hallazgos.
3. **Encontrar las causas raíz**: muchos hallazgos suelen compartir una causa, como un proceso de parcheado inexistente o una imagen de construcción débil. Corregir la causa cierra muchos hallazgos y evita que aparezcan otros nuevos.
4. **Calificar el riesgo**: combine la gravedad técnica con el contexto.

### Priorizar según el riesgo

Una puntuación de gravedad, como CVSS, describe las características técnicas de una vulnerabilidad. El riesgo depende también del **contexto**:

- ¿El activo está expuesto a Internet o aislado?
- ¿Qué datos o función contiene?
- ¿Existe un exploit conocido o una explotación activa en el mundo real?
- ¿Los controles compensatorios reducen la probabilidad o el impacto?
- ¿El hallazgo forma parte de una **cadena de ataque**, como el camino de los evaluadores hasta la cuenta de administrador de pagos?

Un hallazgo "medio" en un sistema de pagos expuesto a Internet y con un exploit público puede merecer más urgencia que un hallazgo "crítico" en un servidor de laboratorio aislado.

### Redactar informes para cada público

| Público | Necesita | Contenido |
|---|---|---|
| Directivos y consejo | Riesgo de negocio y decisiones | Resumen breve, riesgos clave en términos de negocio, tendencias, decisiones solicitadas |
| Responsables y propietarios de sistemas | Qué corregir y para cuándo | Hallazgos priorizados, responsables, plazos, recursos necesarios |
| Equipos técnicos | Cómo reproducir y corregir | Evidencias, activos afectados, pasos para reproducir, guía de corrección, criterios de nueva prueba |

Un buen informe indica el alcance y el método, para que los lectores sepan qué no se probó. NIST SP 800-115 trata el informe como una fase propia, con recomendaciones de mitigación, y no solo como una lista de problemas.

### Corrección

Cada hallazgo recibe un **responsable**, una **fecha objetivo** fijada según el nivel de riesgo y un **estado**. La práctica habitual es un nivel de servicio según la gravedad, por ejemplo, los problemas críticos expuestos en días y los menos graves en semanas o meses, según lo defina la política. Después de una corrección, el hallazgo se **vuelve a probar** antes de cerrarlo. Métricas como el tiempo medio de corrección y el porcentaje corregido dentro del objetivo muestran si el proceso funciona.

### Gestión de excepciones

Algunos hallazgos no pueden corregirse en la fecha objetivo: sistemas heredados, dependencias de proveedores, restricciones de negocio. Un proceso de **excepción** (o aceptación de riesgo) registra:

- el hallazgo y la razón por la que no puede corregirse ahora;
- los controles compensatorios que reducen el riesgo;
- el riesgo residual y quién lo acepta (un responsable con autoridad para aceptar ese nivel de riesgo, no la persona que pide la excepción);
- una **fecha de caducidad**, tras la cual la excepción debe revisarse.

Las excepciones sin fecha de caducidad se convierten silenciosamente en riesgo permanente.

### Divulgación ética

A veces la prueba encuentra una vulnerabilidad en un **producto de terceros**, no en la configuración propia de la organización. La práctica ética es la **divulgación coordinada (responsable)**: informar en privado al proveedor, darle un plazo razonable para corregirlo y coordinar cualquier divulgación pública. Muchos proveedores publican una política de divulgación de vulnerabilidades o un contacto de seguridad. Los evaluadores también deben seguir las reglas de compromiso y la ley: los hallazgos y los datos de las pruebas son confidenciales y solo se comparten con las personas autorizadas a recibirlos.

## Cómo funciona en la práctica

### Rehacer el informe del comercio electrónico

```text
Brutos: 214 hallazgos del escáner y de los evaluadores
Paso 1 validar:         se eliminan 31 falsos positivos            -> 183
Paso 2 agrupar:         el mismo problema en muchos hosts se fusiona -> 47 hallazgos
Paso 3 causa raíz:      29 de 47 se deben a una imagen de servidor desactualizada
                        y a la falta de una ventana de parcheado para la capa web
Paso 4 calificar con contexto:
  F-01 cadena de ataque: restablecimiento de contraseña débil + falta de MFA en el portal
       de administración -> toma del control de la cuenta de pagos. Expuesto a Internet,
       datos de pago.  -> Crítico, 7 días
  F-02 TLS desactualizado en el servidor interno de informes, sin datos sensibles -> Bajo, 90 días
  ...
Correcciones de causa raíz: nueva imagen de construcción reforzada, ventana de parcheado mensual
```

### El resumen ejecutivo, en cuatro frases

"Los evaluadores pudieron apoderarse de una cuenta de administrador de pagos desde Internet en menos de un día, encadenando dos debilidades. Lo corregiremos en un plazo de siete días y añadiremos MFA resistente al phishing para todas las cuentas de administración. La mayoría de los demás hallazgos proceden de una imagen de servidor desactualizada, que sustituiremos este trimestre. Solicitamos la aprobación de dos semanas adicionales de tiempo de desarrollo."

### Un registro de excepción

```text
Hallazgo: F-17 sistema operativo sin soporte en el servidor de etiquetas del almacén
          (la app del proveedor no está certificada en sistemas operativos más nuevos)
Controles compensatorios: VLAN aislada, entrada solo desde el servidor de cola de impresión,
                          EDR, revisión diaria de registros
Riesgo residual: medio. Aceptado por: vicepresidente de Operaciones. Caduca: 2027-06-30
                 (actualización del proveedor prevista)
```

### Decidir si una excepción se puede justificar

El equipo de pagos no puede completar un cambio de código previsto antes de la fecha de corrección indicada porque el proveedor de la pasarela de pago debe certificar la versión. El hallazgo sigue abierto: la función administrativa afectada está expuesta a Internet y su impacto en el negocio es alto. La persona responsable del servicio propone una excepción. La persona analista de seguridad documenta la dependencia, la versión afectada y los controles temporales propuestos, entre ellos limitar la ruta administrativa a una vía de gestión aprobada y revisar sus registros de acceso. La persona autorizada para aceptar el riesgo del negocio evalúa la exposición restante y registra la decisión con una fecha de vencimiento vinculada al período de publicación del proveedor. La persona analista no cierra el hallazgo original solo porque se aprobó la excepción. El registro distingue la corrección de la aceptación temporal del riesgo, y la fecha de seguimiento activa una revisión si se retrasa la versión. Cuando se instala el cambio de código, el equipo vuelve a probar la condición original y cierra el hallazgo solo cuando la evidencia demuestra que se corrigió la debilidad. Así, el informe refleja con precisión tanto la exposición residual como la reparación verificada.

:::predict El hallazgo sobre la administración de pagos sigue abierto porque el proveedor debe certificar el cambio de código. La persona responsable del servicio propone restricciones temporales de acceso y una revisión de registros. ¿Qué hace que el registro de excepción sea aceptable?
Registre el motivo, el hallazgo afectado, los controles compensatorios y el riesgo residual. Obtenga la aceptación de un gerente autorizado para ese riesgo, fije una fecha de vencimiento y mantenga abierto el hallazgo hasta que una nueva prueba verifique la corrección final. La aprobación documenta una decisión con plazo limitado, pero no demuestra que se haya corregido el problema. El informe debe mostrar junto al estado la persona responsable de la excepción y la fecha de la próxima revisión. Esto permite a la gerencia distinguir el riesgo residual aceptado de los hallazgos que ya se volvieron a probar y se cerraron.
:::

:::warning Errores comunes
- **Reenviar los informes en bruto.** Los hallazgos sin validar ni agrupar abruman a los equipos y ocultan lo que importa.
- **Priorizar solo por la puntuación del escáner.** El contexto cambia el riesgo.
- **Corregir primero los elementos fáciles.** El progreso visible puede ocultar riesgos críticos abiertos.
- **Cerrar hallazgos sin nueva prueba.** Una corrección que no funcionó sigue siendo un hallazgo.
- **Excepciones sin caducidad ni aprobación adecuada.** Se convierten en riesgo permanente y sin responsable.
- **Publicar un fallo de terceros antes de que el proveedor pueda responder.** Use la divulgación coordinada.
:::

:::exam-lens Enfoque del examen
- Describa cómo validar, agrupar, buscar la causa raíz y priorizar los resultados de las pruebas.
- Redacte hallazgos y resúmenes adecuados para directivos, responsables y personal técnico.
- Explique el seguimiento de la corrección, la nueva prueba y los niveles de servicio.
- Describa la gestión de excepciones: controles compensatorios, aprobación responsable y caducidad.
- Explique la divulgación ética y coordinada de vulnerabilidades en productos de terceros.
:::

## Resumen

- Valide y agrupe los resultados brutos antes de informarlos.
- Priorice según el riesgo: gravedad más exposición, datos, explotabilidad y cadenas de ataque.
- Adapte los informes a directivos, responsables y equipos técnicos.
- Asigne responsables y fechas, vuelva a probar las correcciones y mida el tiempo de corrección.
- Las excepciones necesitan controles compensatorios, una aprobación responsable y una fecha de caducidad.
- Informe de los fallos de productos de terceros mediante divulgación coordinada.
