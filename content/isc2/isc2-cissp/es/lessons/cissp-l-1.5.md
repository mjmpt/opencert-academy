---
id: cissp-l-1.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.5
lang: es
title: 'Tipos de investigación: administrativa, penal, civil, regulatoria y estándares del sector'
summary: Los cinco tipos de investigación, su carga de la prueba, quién los dirige y cómo cambia el tipo la forma de manejar las pruebas.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-23
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - chain of custody
- url: https://csrc.nist.gov/glossary/term/digital_forensics
  title: Digital forensics (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - forensics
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
Un gerente de finanzas de una empresa manufacturera es sospechoso de aprobar pagos a un proveedor fantasma. El director financiero quiere respuestas para el viernes. Recursos Humanos quiere saber si debe suspenderlo. El auditor interno pide acceso a su buzón. El director jurídico advierte que, si la empresa quiere demandar o pasar el caso a la policía, cualquier prueba recogida sin cuidado puede ser descartada. Mientras tanto, un regulador sin relación con el caso ha pedido, mediante una solicitud formal, registros de otro sistema. Cuatro investigaciones distintas, cuatro niveles de prueba y cuatro públicos diferentes. La responsable de seguridad tiene que saber qué tipo de investigación está apoyando antes de que nadie toque un teclado.
:::

## Lo que necesita saber
### Por qué importa el tipo de investigación

El tipo determina quién dirige, qué autoridad se necesita, qué nivel de prueba se aplica, cuán estricto debe ser el manejo de las pruebas y cuál puede ser el resultado. El personal de seguridad suele apoyar la investigación con el trabajo técnico. Rara vez la dirige.

### Los tipos principales

| Tipo | Lo dirige | Propósito | Nivel de prueba | Resultado típico |
|---|---|---|---|---|
| Administrativa (interna) | RR. HH., dirección, auditoría interna | Hacer cumplir la política y las normas laborales | Creencia razonable, normalmente el nivel más bajo | Amonestación, despido, cambio de política |
| Penal | Fuerzas de seguridad, fiscales | Probar un delito | Más allá de toda duda razonable | Acusación, multas, prisión |
| Civil | Las partes y sus abogados | Resolver disputas, reclamar daños | Preponderancia de la prueba (más probable que no) | Indemnización, medida cautelar |
| Regulatoria | Un regulador o autoridad de supervisión | Comprobar el cumplimiento de una ley o norma | Lo fija la regulación | Multas, órdenes, auditorías |
| Estándares del sector | Organismo de estándares o evaluador de la marca de tarjetas | Comprobar la conformidad con un estándar como PCI DSS | Lo fijan el estándar y el contrato | Pérdida de la certificación, sanciones, cargos |

Las reglas sobre pruebas se vuelven más estrictas a medida que aumenta lo que está en juego. Un caso penal exige el manejo más riguroso, porque lo que se pone en juego es la libertad.

### Descubrimiento electrónico

En los litigios civiles, cada parte puede tener que encontrar y entregar la información electrónica pertinente. Esto se llama eDiscovery. Un proceso típico identifica las fuentes, las preserva, las recoge, las procesa, las revisa y las entrega. Una **retención legal** (legal hold) suspende la eliminación normal de los datos que pueden ser relevantes. Los responsables de seguridad ayudan congelando los trabajos de retención, conservando las copias de seguridad y los registros, y documentando lo que se ha conservado.

### Principios de la prueba

La buena evidencia digital es:

- **Auténtica**: es lo que dice ser.
- **Exacta y completa**: no ha sido alterada y cuenta toda la historia, no una parte seleccionada.
- **Fiable y admisible**: se ha recogido de una forma que un tribunal acepta.
- **Pertinente**: guarda relación con el asunto.

Los pasos de manejo siguen un patrón: identificar, preservar, recoger, examinar, analizar e informar. La preservación va primero. Trabaje con copias forenses, no con los originales, y verifique las copias con hash. Lleve un registro de **cadena de custodia** que muestre quién tuvo la prueba, cuándo, dónde se guardó y qué se hizo con ella. Los huecos en la cadena dañan su credibilidad.

### Orden de volatilidad

Recoja primero la prueba más frágil: registros y caché de la CPU, memoria (RAM), estado de la red y procesos en ejecución, luego el disco, después los registros y las copias de seguridad, y por último los archivos. Desconectar la corriente puede destruir el contenido de la memoria, pero dejar en marcha un sistema comprometido puede permitir más daños, así que la decisión se toma con el responsable del incidente y con el área legal.

### Reglas sobre quién puede recoger pruebas y dónde

- Los empleados pueden tener una privacidad limitada en el trabajo. Un aviso de advertencia y una política de uso aceptable firmada hacen legítima la monitorización y la búsqueda.
- La búsqueda en dispositivos personales (BYOD) es más delicada y necesita una política clara y, a menudo, consentimiento.
- Fuera de Estados Unidos, las normas de privacidad y de comités de empresa pueden limitar lo que se puede examinar sin aviso.
- La incautación de pruebas para casos penales la hacen las fuerzas de seguridad con orden judicial o un proceso legal. El personal de seguridad conserva y entrega.

### Roles en una investigación

El abogado dirige la estrategia legal, lo que puede acogerse a la confidencialidad del trabajo profesional (privilegio). El investigador o perito forense recoge y analiza. RR. HH. gestiona las decisiones laborales. La dirección recibe los resultados. Mantenga el círculo reducido y los hechos confidenciales.

## Cómo funciona en la práctica

### Decidir el tipo para el caso del gerente de finanzas

1. Empiece con una investigación administrativa bajo la dirección de RR. HH. y del área legal, porque se sospechan infracciones de política.
2. Preserve todo lo que más adelante pueda importar en un caso penal o civil. La primera recogida ya debe cumplir el estándar más estricto, porque después no se puede repetir.
3. Cuando aparezcan indicios de fraude, el abogado decide si se deriva a la policía. Las fuerzas de seguridad pueden hacerse cargo del aspecto penal.
4. Si la empresa planea recuperar fondos, una acción civil usa las mismas pruebas con un nivel de prueba más bajo.

### Un registro mínimo de manejo de pruebas

```
ID de la prueba:      EV-2026-0412-03
Descripción:          Portátil SN 8H2K1, gerente de finanzas, encendido, bloqueado
Recogida por:         A. Rivera (forense), testigo: M. Chen (RR. HH.)
Recogida el:          2026-11-20 14:05 UTC, sala 3.14
Acción:               Captura de memoria, luego imagen completa del disco en una unidad con bloqueo de escritura
Hash (SHA-256):       registrado en el expediente antes y después de la imagen
Almacenamiento:       Caja de pruebas 2, la clave la tiene el responsable del caso
Traslados:            2026-11-20 16:30 al laboratorio forense (firmado por L. Okoye)
```

El hash registrado en la recogida permite a cualquiera demostrar más tarde que la imagen no ha cambiado. Los traslados firmados forman la cadena de custodia.

### Lista de control para la recogida

- Fotografía la escena y anota los números de serie.
- Capture primero los datos volátiles, con herramientas de confianza, y documente cada comando.
- Use bloqueadores de escritura en los discos.
- Calcule el hash de los originales y de las copias, y repítalo en cada traslado.
- Nunca analice el original. Trabaje con una copia.
- Registre cada acción con fecha, hora y persona.

### Atender la solicitud del regulador

Una solicitud regulatoria tiene un plazo y un alcance definidos. Confirme la autoridad con el abogado, recoja solo lo que esté dentro del alcance, entregue en el formato pedido y guarde una copia de lo entregado. No aporte datos no relacionados por iniciativa propia.

### Aplicar el límite de la evidencia

La dirección de Finanzas pide a la persona analista que copie un buzón de correo completo antes de que el asesor jurídico haya definido las fechas o las personas pertinentes. La persona analista debe proteger el buzón contra la eliminación rutinaria, anotar la hora y el origen de la preservación, y pedir al asesor jurídico que apruebe una recopilación delimitada. Un registro contemporáneo debe identificar quién recopiló los datos, el método, cada transferencia y cada persona que accedió a la copia de trabajo. Recursos Humanos puede recibir el material seleccionado para su investigación de políticas, mientras que el regulador recibe solo los registros que responden a su solicitud formal. Si sigue adelante la remisión penal, la empresa debe coordinarse con el asesor jurídico y los investigadores, en vez de permitir que varios equipos alteren el mismo original. Esta secuencia protege la disponibilidad y la trazabilidad, y mantiene cada investigación dentro de sus atribuciones.

:::predict El regulador solicita registros del buzón mientras Recursos Humanos evalúa medidas disciplinarias. ¿Quién debe dirigir cada investigación y cómo debe responder la persona analista de seguridad?
El equipo autorizado del regulador dirige la investigación regulatoria, mientras que Recursos Humanos dirige la revisión laboral. La persona analista confirma con el asesor jurídico el alcance y la autoridad de la solicitud, preserva los registros pertinentes, documenta la recopilación y el acceso, y entrega únicamente el material aprobado. No combina las investigaciones ni determina la culpabilidad.
:::

:::warning Errores comunes
- **Empezar sin saber el tipo de investigación.** El tipo controla la autoridad, los estándares de prueba y quién puede saber.
- **Examinar el soporte original.** Arrancar un portátil incautado cambia las marcas de tiempo y puede destruir pruebas.
- **Cadena de custodia débil.** Un traspaso sin registrar puede dejar inútil una buena prueba.
- **Recoger demasiado tarde.** El borrado automático y la rotación de registros eliminan datos. Aplique una retención legal pronto.
- **Ignorar las reglas de privacidad.** Leer correo personal o buscar en un teléfono personal sin autoridad puede generar responsabilidad.
- **Tratar al personal de seguridad como si fuera la policía.** El personal conserva y apoya. Las fuerzas de seguridad realizan las investigaciones y las incautaciones penales.
:::

:::exam-lens Enfoque del examen
- Elija el tipo de investigación correcto y el nivel de prueba a partir de un escenario.
- Sabe que los casos penales exigen el manejo de pruebas más estricto y el nivel de prueba más alto.
- Aplique los fundamentos forenses: preservar primero, trabajar con copias, calcular hash, cadena de custodia, orden de volatilidad.
- Reconoce la retención legal y el eDiscovery como tareas de litigio civil.
- Elija respuestas que incluyan al abogado y a RR. HH. y que protejan la admisibilidad.
:::

## Resumen

- Las investigaciones administrativas, penales, civiles, regulatorias y de estándares del sector se diferencian en quién las dirige, en el nivel de prueba y en el resultado.
- Trate cada recogida como si pudiera llegar a un tribunal, porque no se puede repetir.
- Use bloqueadores de escritura, hash, copias y una cadena de custodia documentada.
- Recoja primero los datos volátiles y siga el orden de volatilidad.
- La retención legal detiene el borrado normal cuando es probable un litigio.
- El abogado y RR. HH. dirigen la investigación. La seguridad la apoya.
