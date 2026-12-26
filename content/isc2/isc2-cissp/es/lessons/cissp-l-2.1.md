---
id: cissp-l-2.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.1
lang: es
title: Identificar y clasificar la información y los activos
summary: Inventarios, esquemas de clasificación de datos, categorización de seguridad y quién decide la etiqueta.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/fips/199/final
  title: FIPS 199, Standards for Security Categorization (NIST)
  checked: 2026-11-23
  expect:
  - security categorization
- url: https://csrc.nist.gov/pubs/sp/800/60/v1/r1/final
  title: SP 800-60 Vol. 1 Rev. 1, Mapping Types of Information to Security Categories (NIST)
  checked: 2026-11-23
  expect:
  - information types
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (CIS)
  checked: 2026-11-23
  expect:
  - controls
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
Una firma de consultoría se fusiona con un competidor más pequeño. En un mes, el personal de ambos lados comparte documentos en cuatro herramientas distintas. Un socio envía por correo una lista de clientes a una dirección personal "porque la herramienta es lenta". Una analista junior no sabe si una hoja de cálculo con bandas salariales es pública, interna o restringida, porque las dos firmas usaban etiquetas diferentes. Al nuevo responsable de seguridad se le pide crear un único esquema que la gente pueda aplicar en segundos, que cubra toda la información y cada activo que la contiene, y que indique a los propietarios qué protección exige cada etiqueta.
:::

## Lo que necesita saber
### Por qué clasificar

La clasificación ordena la información y los activos según el daño que causaría su divulgación, alteración o pérdida, para que la protección sea proporcionada. Sin ella, o bien todo recibe la máxima protección (caro y lento), o bien nada la recibe (peligroso). La clasificación también respalda los deberes legales, porque las normas sobre datos personales, financieros o de salud dependen de qué sea el dato.

### Primero, identificar los activos

No puede clasificar lo que no ha encontrado. Construya un inventario de:

- Activos de información: bases de datos, documentos, código fuente, registros, copias de seguridad, propiedad intelectual.
- Sistemas y dispositivos que los tratan: servidores, portátiles, teléfonos, servicios en la nube, cuentas SaaS, IoT.
- Personas e instalaciones cuando sea pertinente.
- Software y licencias.

Cada activo necesita un **propietario** (una función de negocio responsable de él), una ubicación, un custodio que lo opera y una clasificación. Los CIS Controls empiezan por inventarios de activos y software de la empresa por esta razón.

### Esquemas de clasificación habituales

| Sector | Niveles de ejemplo (de menor a mayor) |
|---|---|
| Comercial | Público, Interno, Confidencial, Restringido |
| Gobierno de EE. UU. | No clasificado, Confidencial, Secreto, Alto secreto |
| Sanidad o finanzas | A menudo añaden categorías reguladas, como información de salud protegida o datos de titulares de tarjetas |
| Intercambio de información (Traffic Light Protocol) | Blanco o Claro, Verde, Ámbar, Rojo |

Mantenga pocos niveles, normalmente de tres a cinco. Más niveles significan más errores. Defina cada nivel con una descripción sencilla, ejemplos y reglas de manejo.

### Quién decide

El **propietario de los datos** decide la clasificación, porque entiende el valor para el negocio y los deberes legales. El **custodio** aplica los controles. Seguridad define el esquema y comprueba que funciona. Los usuarios manejan la información según la etiqueta.

### Cómo decidir el nivel

Considere:

- Deberes legales y regulatorios (datos personales, salud, pagos, control de exportaciones).
- Deberes contractuales (cláusulas de confidencialidad con clientes).
- Valor para el negocio y sensibilidad competitiva.
- Impacto de la pérdida de confidencialidad, integridad o disponibilidad.
- Antigüedad: el valor de los datos puede bajar con el tiempo, así que deben existir reglas de desclasificación.
- Agregación: un conjunto de datos puede ser más sensible que cualquier elemento individual.

La práctica federal de EE. UU. usa la FIPS 199 para valorar el impacto potencial (bajo, moderado, alto) de cada una de la confidencialidad, la integridad y la disponibilidad, y toma el más alto como categoría global. La NIST SP 800-60 ayuda a asociar los tipos de información con los niveles de impacto. Las organizaciones civiles pueden adoptar el mismo método sin las etiquetas gubernamentales.

### Clasificación de activos frente a información

Los sistemas heredan la clasificación más alta de la información que tratan. Un servidor que guarda datos públicos y restringidos se trata como restringido, salvo que los datos estén separados. Las copias de seguridad y las copias conservan la clasificación del origen.

### Categorización y criticidad

La clasificación mira la sensibilidad. La criticidad mira cuán importante es un activo para las operaciones. Un sitio web público puede tener baja confidencialidad pero alta criticidad para la disponibilidad. Ambas alimentan las decisiones de protección y las prioridades de recuperación.

### Etiquetado y marcado

Las etiquetas deben ser visibles y, siempre que sea posible, legibles por máquina: encabezados de documentos, metadatos de archivos, etiquetas en el asunto de los correos, etiquetas de columnas de bases de datos, etiquetas de recursos en la nube. Las herramientas de descubrimiento y etiquetado automático pueden escanear repositorios en busca de patrones como números de tarjeta o identificadores nacionales y sugerir etiquetas. Las reglas por defecto ayudan: la información sin etiqueta se trata como interna hasta que se revise.

### Revisión y reclasificación

Revise las etiquetas cuando cambie el uso de los datos, cuando cambie su valor o según un calendario. Rebajar la clasificación necesita la aprobación del propietario, y la desclasificación se documenta. Los errores en ambas direcciones cuestan dinero: sobreclasificar frena el trabajo, y subclasificar expone los datos.

## Cómo funciona en la práctica

### Construir el esquema de la firma fusionada

1. Inventaría los tipos de información: entregables de clientes, datos personales de clientes, finanzas internas, registros de RR. HH., material de marketing, código fuente de herramientas internas, modelos de precios.
2. Defina cuatro niveles con ejemplos.

| Nivel | Definición | Ejemplos |
|---|---|---|
| Público | Aprobado para su publicación | Folletos de marketing, informes publicados |
| Interno | Uso empresarial cotidiano, poco daño si se filtra | Procedimientos internos, notas de reuniones |
| Confidencial | Daño real si se divulga, compartido solo por necesidad | Entregables de clientes, bandas salariales, modelos de precios |
| Restringido | Daño grave o deberes legales | Datos personales de clientes, planes de fusión, credenciales |

3. Asigne propietarios por tipo de información y deje que confirmen los niveles.
4. Registre la entrada del inventario de activos.

```
ID del activo:   DOC-2026-0873
Descripción:     Hoja de bandas salariales, todos los consultores
Propietario:     Director de personas (Chief People Officer)
Custodio:        Equipo de sistemas de RR. HH.
Ubicación:       Unidad en la nube de RR. HH. /compensación
Clasificación:   Confidencial
Valoración de impacto: C: Moderado  I: Moderado  D: Bajo  -> global Moderado
Fecha de revisión:    2027-06-30
Etiqueta aplicada:    Encabezado + metadatos del archivo + etiqueta de carpeta
```

5. Etiquete los recursos de la nube y las unidades para que las reglas de prevención de pérdida de datos y los controles de acceso sigan la etiqueta.

### Responder la pregunta de la analista

Con el esquema en marcha, la analista abre la hoja de cálculo, ve la etiqueta Confidencial y un aviso que indica que solo puede compartirse con RR. HH. y con los jefes de departamento. La costumbre del socio de enviar una lista de clientes a una cuenta personal queda bloqueada por una regla de prevención de pérdida de datos vinculada a la etiqueta Restringido, y el evento abre una conversación de orientación.

### Medir la adopción

Mida el porcentaje de repositorios escaneados, de activos con propietario, de documentos etiquetados y de incidentes causados por datos mal etiquetados. Corrija los huecos en la formación o en las herramientas.

### Completar la entrada de inventario del libro de cálculo

Una vez que Recursos Humanos acepta la responsabilidad, el registro identifica el libro de cálculo, la ruta de la unidad compartida, el propósito comercial, la persona encargada de la custodia, los sistemas y las copias, y la fecha de revisión. La persona propietaria evalúa el impacto de la divulgación, la alteración y la disponibilidad, incluso si los datos salariales identificados están regulados o sujetos a restricciones contractuales. Después, la empresa asigna la clasificación según su propio esquema y sus reglas de manejo. Si el libro de cálculo se copió en herramientas de colaboración, esas ubicaciones se añaden al inventario y las copias heredan la misma clasificación. La conciliación periódica permite identificar versiones obsoletas y confirmar que los accesos sigan siendo adecuados.

:::predict La empresa fusionada encuentra un libro de cálculo de salarios en una unidad compartida. Incluye nombres de empleados y bandas salariales, y no consta ninguna persona propietaria del negocio. ¿Cuál es la siguiente medida adecuada?
Restrinja el acceso mientras identifica a la persona propietaria adecuada del área de Recursos Humanos y luego pídale que evalúe el impacto y asigne la clasificación. Registre el libro de cálculo, la ubicación, la persona propietaria y la persona encargada de la custodia en el inventario. El equipo de TI puede aplicar los controles elegidos, pero no debe inventar la sensibilidad para el negocio.
:::

:::warning Errores comunes
- **Demasiados niveles.** La gente deja de aplicarlos.
- **Dejar que TI decida la clasificación.** La decisión la toma el propietario del negocio.
- **Clasificar una vez y olvidarse.** El valor de los datos cambia.
- **Ignorar las agregaciones.** Combinar campos inofensivos puede crear perfiles sensibles.
- **No tener reglas de manejo por nivel.** Una etiqueta sin consecuencias es decoración.
- **Olvidar las copias y las copias de seguridad.** Tienen la misma sensibilidad.
:::

:::exam-lens Enfoque del examen
- Identifique al propietario de los datos como la persona que fija la clasificación, y al custodio como quien aplica los controles.
- Sitúa los activos en un nivel razonable según el deber legal, el valor y el impacto.
- Sabe que los sistemas toman la clasificación más alta de los datos que contienen.
- Reconoce los niveles de impacto de la FIPS 199 y el papel del inventario como primer paso.
- Elija prácticas de etiquetado y revisión que mantengan la clasificación exacta con el tiempo.
:::

## Resumen

- La clasificación ajusta la protección a la sensibilidad y al deber legal.
- El inventario y la propiedad van antes que el etiquetado.
- Mantenga un conjunto pequeño y bien definido de niveles con reglas de manejo claras.
- Los propietarios deciden, los custodios implementan, y seguridad gobierna el esquema.
- Los sistemas y las copias de seguridad heredan la clasificación más alta que contienen.
- Revise y reclasifique a medida que cambian el valor y el uso.
