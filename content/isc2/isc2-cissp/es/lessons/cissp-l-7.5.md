---
id: cissp-l-7.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.5
lang: es
title: Aplicar la protección de recursos
summary: 'Proteger los soportes y otros recursos durante toda su vida: inventario, etiquetado, manejo, transporte, almacenamiento y sanitización
  mediante borrado lógico, purga o destrucción, incluido el borrado criptográfico.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-11-25
  expect:
  - media sanitization
- url: https://csrc.nist.gov/glossary/term/cryptographic_erase
  title: Cryptographic erase (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - cryptographic erase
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
Un hospital sustituye 1.200 equipos de sobremesa y 80 cabinas de almacenamiento. La empresa de reciclaje ofrece la recogida gratuita. Más tarde, un periodista compra en internet tres discos usados y encuentra historiales de pacientes en uno de ellos, que se remonta a un equipo que había sido "borrado" eliminando archivos y reinstalando el sistema operativo. El hospital descubre además que las cintas de copia de seguridad se envían a un almacén externo con un mensajero corriente, en una caja sin cerradura. El delegado de protección de datos ordena una revisión de cómo se gestionan los soportes desde la compra hasta la eliminación. La protección de recursos trata precisamente de eso: saber dónde están los soportes que contienen datos, protegerlos mientras se usan y mientras se transportan, y hacer que los datos sean irrecuperables cuando el soporte sale de la organización.
:::

## Lo que necesita saber
### Qué se considera soporte

Un soporte es cualquier cosa que almacena datos: discos duros, unidades de estado sólido (SSD), memorias USB, tarjetas de memoria, cintas de copia de seguridad, discos ópticos, teléfonos y tabletas, impresoras y fotocopiadoras con almacenamiento interno, dispositivos de red con almacenamiento de configuración y papel. El almacenamiento en la nube también es un soporte, aunque no pueda tocarlo.

### Gestión de soportes

- **Inventario**: saber qué soportes existen, dónde están y quién es responsable de ellos, sobre todo los soportes extraíbles y de copia de seguridad.
- **Etiquetado**: marcar cada soporte con su clasificación para que quienes lo manejan conozcan las reglas, sin revelar el contenido sensible en la etiqueta.
- **Manejo**: reglas sobre quién puede usar, copiar o llevarse un soporte, ajustadas a la clasificación.
- **Almacenamiento**: lugar cerrado con llave y en condiciones ambientales adecuadas; las cintas de copia necesitan control de temperatura y humedad; las copias externas necesitan la misma protección.
- **Transporte**: contenedores precintados y con seguimiento, mensajeros aprobados y cifrado de los datos para que una caja perdida no sea una brecha.
- **Control de soportes extraíbles**: bloquear o restringir el almacenamiento USB en los equipos finales, y permitir solo dispositivos cifrados y aprobados cuando sea necesario.

### Técnicas de protección de soportes

El cifrado es la protección más útil para los soportes en uso, almacenados y en tránsito: cifrado de disco completo en portátiles y servidores, copias de seguridad cifradas y dispositivos extraíbles cifrados. Los controles físicos, como armarios cerrados, precintos que dejen constancia de manipulación y registros de acceso, añaden protección, y las comprobaciones de integridad, como los hashes, confirman que las copias de seguridad no han cambiado.

### Sanitización: borrado lógico, purga y destrucción

NIST SP 800-88 Rev. 1 define tres categorías de sanitización:

| Método | Qué hace | Protege frente a | Uso típico |
|---|---|---|---|
| **Borrado lógico (clear)** | Técnicas lógicas, como sobrescribir el almacenamiento direccionable por el usuario con comandos estándar | Recuperación simple y no invasiva con herramientas estándar | Soportes reutilizados dentro de la organización con la misma clasificación |
| **Purga (purge)** | Técnicas físicas o lógicas que hacen inviable la recuperación incluso con técnicas de laboratorio, como comandos de sanitización del dispositivo, desmagnetización de soportes magnéticos o borrado criptográfico | Recuperación en laboratorio con técnicas avanzadas | Soportes que salen del control de la organización o que se reutilizan con un nivel inferior |
| **Destrucción (destroy)** | Destrucción física: triturado, desintegración, pulverización, incineración | Cualquier recuperación; el soporte no puede reutilizarse | Datos muy sensibles, unidades averiadas, soportes que no pueden purgarse |

La elección depende de la sensibilidad de los datos, de si el soporte va a reutilizarse y de a dónde va. Borrar archivos o formatear una unidad **no** es sanitización; deja los datos recuperables.

### Aspectos específicos de cada soporte

- **La desmagnetización** borra los soportes magnéticos, como discos duros y cintas, con un campo magnético intenso. Normalmente inutiliza los discos duros. **No** funciona en SSD ni en memorias flash.
- **Los SSD y las memorias flash** usan nivelación de desgaste y áreas de reserva a las que la sobrescritura no llega de forma fiable. Use los comandos de sanitización del fabricante o el borrado criptográfico, o destruya el dispositivo.
- **El borrado criptográfico** elimina o reemplaza la clave de cifrado de una unidad con cifrado automático o de un volumen cifrado, dejando los datos como texto cifrado ilegible. Es rápido y eficaz, pero solo si todos los datos se cifraron con esa clave desde el principio y la clave se elimina de verdad.
- **La nube**: no puede sanitizar físicamente los discos del proveedor. Apóyese en el cifrado con claves que controla y destrúyalas, además de en las prácticas de sanitización documentadas por el proveedor.

### Verificación y registros

La sanitización debe **verificarse**, por ejemplo mediante una muestra de los soportes sanitizados, y **documentarse** con un certificado o registro que enumere los soportes, el método, la fecha, la persona y el resultado de la verificación. Cuando un proveedor sanitiza o destruye soportes, el contrato debe exigir esta evidencia, y los datos de alto riesgo pueden justificar presenciar la destrucción.

### Remanencia de datos

La **remanencia de datos** son los datos residuales que quedan en un soporte tras los intentos de borrarlos. Todo lo anterior existe para neutralizarla.

### Recursos más allá de los soportes

La protección de recursos también cubre otros activos que almacenan o procesan datos: el hardware en uso, las licencias y los sistemas que guardan las copias de seguridad. Los repositorios de copias merecen un cuidado especial, porque los atacantes los atacan primero en los ataques de ransomware. Mantenga al menos una copia sin conexión o inmutable, restrinja quién puede borrar copias y proteja las cuentas de administrador de copias con MFA resistente al phishing.

## Cómo funciona en la práctica

### La nueva política de soportes del hospital

```text
Equipos de sobremesa que se reutilizan dentro del hospital: borrado lógico (sobrescritura)
  + verificación de una muestra del 5 %
Equipos de sobremesa que salen del hospital: unidades purgadas (comando de sanitización o
  borrado criptográfico en las unidades con cifrado automático); las unidades averiadas se destruyen
  triturándolas
Cabinas de almacenamiento: borrado criptográfico de los volúmenes cifrados, después trituración
  de las unidades por un proveedor certificado; certificado de destrucción por número de serie;
  testigo para las cabinas que contuvieron historiales de pacientes
Cintas de copia de seguridad: cifradas; enviadas en cajas cerradas y con seguimiento por un mensajero
  avalado; inventario conciliado cada mes; desmagnetizadas y destruidas al final de su vida útil
Almacenamiento USB: bloqueado por defecto; solo dispositivos cifrados y aprobados para personal
  concreto
Fotocopiadoras e impresoras: unidades internas purgadas antes de la devolución del alquiler (en el contrato)
```

### Elegir un método, lógica rápida

```text
¿Saldrá el soporte de nuestro control?           no  -> El borrado lógico puede bastar (misma clasificación)
                                                  sí -> Purga o destrucción
¿Es magnético?                                    sí -> la desmagnetización es una opción de purga
¿Es SSD o memoria flash?                          sí -> comando de sanitización, borrado criptográfico o destrucción
¿Los datos son muy sensibles o el dispositivo está averiado?   sí -> Destrucción
```

:::predict Un hospital está retirando SSD cifrados, pero el registro de activos no permite confirmar si todos los volúmenes usaron la misma clave de cifrado administrada desde la instalación inicial. La empresa de reciclaje ofrece un certificado de borrado. ¿Qué método de disposición puede justificarse?
El hospital no debe confiar en el borrado criptográfico hasta poder establecer que todos los datos pertinentes se cifraron con la clave que se destruirá y que la clave puede eliminarse por completo. Debe mantener los dispositivos en almacenamiento controlado mientras verifica los registros de cifrado y claves. Si no dispone de esa evidencia, debe elegir un método de purga validado y compatible con el dispositivo, o destruir el medio según el proceso aprobado por el hospital. El certificado de la empresa de reciclaje debe identificar los dispositivos, el método, la fecha y el resultado de la verificación; una declaración genérica de que se borraron los dispositivos no demuestra que se aplicara un método adecuado. El hospital debe conciliar los números de serie con el inventario y conservar la evidencia junto con el registro de disposición. Esta decisión considera la sensibilidad de los datos, el tipo de dispositivo y la evidencia, en vez de tratar la promesa de un proveedor como prueba. Compare el certificado de la empresa de reciclaje con el número de serie y el método aprobado para ese dispositivo. Mantenga en almacenamiento controlado cualquier unidad de la que falte evidencia hasta resolver la discrepancia.
:::

```oca-lab
{
  "id": "cissp-75-media-disposition",
  "type": "branch",
  "title": "Elija una disposición justificable para el SSD",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Se retiró un SSD hospitalario cifrado, pero los registros no indican si todos los datos usaron la clave administrada. ¿Qué debe hacer el equipo?",
      "choices": [
        {
          "label": "Apruebe el borrado criptográfico porque el cifrado está activado en este momento.",
          "verdict": "avoid",
          "outcome": "Es posible que los datos anteriores o residuales queden fuera de la protección de esa clave.",
          "explain": "El estado actual no demuestra el historial completo de los datos."
        },
        {
          "label": "Manténgalo bajo control y verifique la cobertura del cifrado y de la clave antes de elegir la sanitización.",
          "verdict": "best",
          "outcome": "La decisión se basa en evidencia sobre los datos y la clave.",
          "explain": "El borrado criptográfico depende del cifrado completo y de la eliminación de la clave.",
          "next": "release"
        }
      ]
    },
    "release": {
      "prompt": "El hospital elige la destrucción porque no puede demostrar la cobertura de la clave. ¿Qué evidencia debe exigirle al proveedor?",
      "choices": [
        {
          "label": "Una factura general que indique que se procesó un lote.",
          "verdict": "avoid",
          "outcome": "No es posible confirmar los dispositivos individuales ni el método.",
          "explain": "Una declaración por lote no contiene la evidencia necesaria para la trazabilidad."
        },
        {
          "label": "Un registro por dispositivo con identificadores, método de destrucción, fecha y verificación.",
          "verdict": "best",
          "outcome": "El hospital puede conciliar cada activo con su disposición.",
          "explain": "Los registros específicos respaldan la rendición de cuentas y la auditoría."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar el borrado o el formateo como sanitización.** Los datos siguen siendo recuperables.
- **Desmagnetizar SSD.** No afecta al almacenamiento flash.
- **Sobrescribir SSD y darlos por limpios.** Las áreas de reserva conservan los datos; use métodos de purga.
- **Borrado criptográfico sobre datos que no estaban cifrados por completo.** Quedan restos sin cifrar.
- **No pedir certificado a los proveedores de eliminación.** No puede demostrar qué pasó con el soporte.
- **Olvidar fotocopiadoras, teléfonos y dispositivos de red.** También almacenan datos.
:::

:::exam-lens Enfoque del examen
- Describa la gestión de soportes: inventario, etiquetado, manejo, almacenamiento y transporte.
- Distingue el borrado lógico, la purga y la destrucción, y elige uno para un escenario.
- Sabe qué métodos funcionan en soportes magnéticos y cuáles en SSD y memorias flash.
- Explique el borrado criptográfico, la remanencia de datos y la necesidad de registros de verificación.
:::

## Resumen

- Los soportes incluyen discos, memorias flash, cintas, papel y dispositivos con almacenamiento interno.
- Inventaría, etiqueta, maneja, almacena y transporta los soportes según su clasificación.
- El cifrado protege los soportes durante toda su vida.
- NIST SP 800-88 define el borrado lógico, la purga y la destrucción; borrar o formatear no basta.
- La desmagnetización solo funciona en soportes magnéticos; los SSD necesitan comandos de sanitización, borrado criptográfico o destrucción.
- Verifique y documente cada sanitización.
