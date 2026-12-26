---
id: cissp-l-2.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.2
lang: es
title: Establecer requisitos de manejo de información y activos
summary: Reglas de marcado, etiquetado, almacenamiento, transferencia y destrucción que se derivan de la clasificación.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/security_label
  title: Security label (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - label
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-11-23
  expect:
  - media sanitization
- url: https://csrc.nist.gov/glossary/term/media_sanitization
  title: Media sanitization (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - sanitization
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
Un despacho de abogados envía a un mensajero con un portátil cifrado a la sede de un cliente. El mensajero lo deja en un tren. En otro incidente, una auxiliar jurídica imprime documentos de un acuerdo y los deja en una impresora compartida durante la noche, y un contratista de mantenimiento tira una caja de expedientes antiguos a la basura general. Los tres hechos afectan a información que estaba bien etiquetada, pero se manejó mal. El esquema de clasificación del despacho existe, pero nadie había escrito qué significa cada etiqueta para el almacenamiento, el transporte, el intercambio, la impresión y la eliminación. Al responsable de seguridad se le pide definir esos requisitos de manejo y hacer que sean fáciles de seguir.
:::

## Lo que necesita saber
### De la etiqueta a las reglas

La clasificación indica lo sensible que es la información. Los requisitos de manejo indican lo que las personas y los sistemas deben hacer en cada etapa por causa de esa etiqueta. Un buen conjunto responde: quién puede acceder, dónde puede almacenarse, cómo debe protegerse en tránsito y en reposo, quién puede copiarla o imprimirla, cómo se comparte, cuánto tiempo se conserva y cómo se destruye.

### Etapas del manejo

| Etapa | Preguntas que responde la regla |
|---|---|
| Creación y marcado | ¿Debe etiquetarse? ¿Quién fija la etiqueta? |
| Almacenamiento | Ubicaciones aprobadas, cifrado obligatorio, cierre físico, copias de seguridad |
| Acceso | Quién cumple los requisitos, vía de aprobación, registro |
| Uso | Privacidad de la pantalla, sin uso en dispositivos personales, sin conversar en lugares públicos |
| Transmisión | Canales aprobados, cifrado, transferencia segura de archivos, comprobación de destinatarios |
| Copia e impresión | Permitidas o prohibidas, liberación segura de impresión, marcas de agua |
| Transporte de soportes | Embalaje con evidencia de manipulación, mensajería rastreada, entrega entre dos personas |
| Intercambio con terceros | Contrato, NDA, condiciones de tratamiento de datos, mínimo necesario |
| Archivo y retención | Periodo de conservación, condiciones de almacenamiento |
| Eliminación | Método de sanitización, verificación, certificado de destrucción |

### Ejemplo de matriz de manejo

| Control | Público | Interno | Confidencial | Restringido |
|---|---|---|---|---|
| Etiquete obligatoria | No | Opcional | Sí | Sí, más aviso |
| Cifrado de almacenamiento | No | Recomendado | Obligatorio | Obligatorio con claves gestionadas |
| Correo fuera de la empresa | Permitido | Permitido a contactos de negocio | Solo cifrado, a destinatarios nombrados | Prohibido salvo por portal aprobado |
| Impresión | Libre | Libre | Liberación segura | Prohibida o registrada |
| Soportes extraíbles | Permitidos | Solo los aprobados por la empresa | Solo cifrados | Prohibidos |
| Eliminación | Normal | Destructora de papel | Destructora de corte cruzado, borrado | Destrucción presenciada, certificado |

Matrices como esta convierten la política en algo que el personal puede seguir de un vistazo.

### Protección de soportes y sanitización

Los soportes son cualquier cosa que pueda contener datos: discos, cintas, memorias USB, teléfonos, impresoras con almacenamiento, papel y volúmenes en la nube. La norma NIST SP 800-88 describe los niveles de sanitización:

| Método | Qué hace | Cuándo encaja |
|---|---|---|
| Borrado (clear) | Sobrescribe el almacenamiento accesible por el usuario con comandos estándar, y protege contra la recuperación simple | Soportes que se reutilizarán dentro de la organización con una sensibilidad parecida |
| Purga (purge) | Hace inviable la recuperación incluso con técnicas de laboratorio, por ejemplo, borrado criptográfico, borrado de bloques o desmagnetización para soportes magnéticos | Soportes que salen del control de la organización o que se reutilizan con menor sensibilidad |
| Destrucción (destroy) | Destrucción física como triturado, desintegración o incineración | Máxima sensibilidad, soportes averiados o sin soporte |

La elección depende de la sensibilidad de los datos, del tipo de soporte y de si el soporte va a salir de su control. Los SSD y la memoria flash se comportan de forma distinta a los discos magnéticos, así que una sobrescritura ingenua puede dejar datos en bloques reasignados. El borrado criptográfico, que destruye la clave de cifrado de un dispositivo cifrado, es eficaz si el cifrado estaba activo y las claves se gestionaron bien. Verifique siempre el resultado y guarde un registro.

### Remanencia de datos

La remanencia son los datos residuales que quedan después de borrar. Borrar un archivo solo elimina un puntero. Formatear no siempre borra. Por eso las reglas de eliminación necesitan métodos de sanitización aprobados y verificación.

### Manejo en la nube y con terceros

Las reglas de manejo se extienden a los servicios en la nube y a los proveedores. Los contratos indican dónde viven los datos, quién puede acceder, cómo se devuelven y cómo se borran al terminar. Los clientes mantienen la responsabilidad sobre la clasificación y sobre la elección de servicios que cumplan los requisitos de la etiqueta.

### Hacer que las reglas sean utilizables

Las reglas deben ser breves, estar vinculadas a la etiqueta y estar respaldadas por herramientas: cifrado por defecto, prevención de pérdida de datos (DLP), impresión segura, portales de intercambio aprobados y caducidad automática de los enlaces externos. El camino más fácil debe ser el camino conforme.

## Cómo funciona en la práctica

### Corregir los tres incidentes del despacho

| Incidente | Requisito que faltaba | Nueva regla | Apoyo |
|---|---|---|---|
| Portátil perdido en un tren | Reglas de transporte y cifrado | Los datos Confidenciales o Restringidos solo en dispositivos cifrados y gestionados; no dejar los dispositivos sin vigilancia; notificar la pérdida en una hora | Cifrado de disco completo, borrado remoto, sesión informativa para viajes |
| Impresiones dejadas toda la noche | Impresión segura | Liberación segura de impresión para Confidencial y superior | Impresoras con liberación por tarjeta, revisión diaria |
| Papel en la basura general | Requisitos de eliminación | Contenedores cerrados y destrucción de corte cruzado por un proveedor verificado, certificado en la recogida | Cláusulas contractuales, registro de recogidas |

### Decisión de sanitización para discos que se retiran

```
Soporte:          SSD de servidor, con datos de expedientes de clientes (Restringido)
¿Sale de la org?: Sí, se devuelve a la empresa de arrendamiento
Cifrado:          Cifrado completo del dispositivo con claves en el KMS de la empresa
Decisión:         Purga mediante borrado criptográfico (destruir la clave), y después
                  el comando de borrado seguro que admite el fabricante
Verificación:     Intentar leer bloques de muestra; registrar el resultado
Registro:         ID del activo, fecha, método, operador, testigo, certificado
```

Si el disco estuviera averiado y no pudiera ejecutar comandos, el método sería la destrucción, con un certificado del proveedor.

### Evaluar un proceso de manejo

Pruébelo con una muestra: elija diez documentos Confidenciales y siga su ciclo de vida. ¿Dónde se almacenaron, quién tuvo acceso, cómo se compartieron y qué pasó con las copias antiguas? Registre los huecos y corrija el proceso o las herramientas.

:::predict Una unidad SSD retirada contenía archivos de clientes y va a salir del control de la empresa. El registro del activo indica que el cifrado estaba activado, pero falta el historial de claves. ¿Qué decisión de saneamiento es justificable?
No dependa del borrado criptográfico sin pruebas de que el cifrado y la gestión de claves fueron eficaces. Retenga la unidad SSD hasta aplicar un método aprobado y adecuado para el medio y su sensibilidad; recurra a un proveedor cualificado si hace falta y conserve los registros de verificación y destrucción. Que un comando se haya ejecutado correctamente no es prueba suficiente cuando se desconoce si se cumplía el requisito previo.
:::
```oca-lab
{
  "id": "cissp-2-2-media-exit",
  "type": "branch",
  "title": "Elegir un proceso justificable para retirar un medio",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Se va a retirar una unidad SSD con datos de clientes, pero el registro del activo no puede confirmar el cifrado ni el control de claves. ¿Qué medida puede justificarse?",
      "choices": [
        {
          "label": "Seleccione un método de saneamiento aprobado para el medio y su sensibilidad; después, verifíquelo y documéntelo.",
          "verdict": "best",
          "outcome": "La decisión de retirada no depende de una suposición no verificada sobre el cifrado.",
          "explain": "El borrado criptográfico exige tener confianza en el cifrado y la gestión de claves.",
          "next": "second"
        },
        {
          "label": "Elimine los archivos y devuelva la unidad SSD al proveedor.",
          "verdict": "avoid",
          "outcome": "Podrían quedar datos recuperables en el dispositivo.",
          "explain": "Eliminar archivos no equivale a un saneamiento verificado del medio."
        }
      ]
    },
    "second": {
      "prompt": "El servicio de saneamiento seleccionado entrega un certificado de finalización, pero no incluye el número de serie del dispositivo. ¿Qué debe hacer la persona custodio?",
      "choices": [
        {
          "label": "Concilie el certificado con el activo y obtenga evidencia que identifique el dispositivo procesado.",
          "verdict": "best",
          "outcome": "El registro puede demostrar qué medio se saneó y cuándo.",
          "explain": "La evidencia debe vincular el método aprobado con el activo específico."
        },
        {
          "label": "Cierre el registro del activo porque se emitió un certificado.",
          "verdict": "avoid",
          "outcome": "El certificado no demuestra que se haya procesado esta unidad SSD.",
          "explain": "Un registro sin vínculo con el activo no verifica su disposición."
        }
      ]
    }
  }
}
```
### Completar el registro de eliminación

La persona encargada de la custodia vincula la orden de trabajo con el identificador del activo SSD, el número de serie, la clasificación de los datos, el método aprobado, la persona que realizó el trabajo y la fecha. El proveedor entrega un certificado que identifica el mismo dispositivo y método. La persona encargada de la custodia comprueba el resultado frente al requisito de verificación de la empresa, registra cualquier excepción y cierra el activo solo cuando la evidencia está completa. Si no se puede procesar ni verificar el medio, permanece bajo control hasta que se organice una alternativa aprobada. Así, la empresa dispone de un registro de disposición trazable, en vez de una afirmación de eliminación basada únicamente en una factura del proveedor.

:::warning Errores comunes
- **Etiquetas sin reglas.** La gente necesita saber qué debe hacer de otra manera.
- **Reglas que nadie puede seguir.** Si el camino seguro es lento, el personal toma atajos.
- **Confiar en borrar o formatear.** Use una sanitización aprobada y verifique.
- **Olvidar fotocopiadoras, impresoras y teléfonos.** También guardan datos.
- **Usar el mismo método para cada soporte.** Los SSD, las cintas y el papel necesitan métodos distintos.
- **Sin evidencias.** Guarde los certificados y los registros de destrucción.
:::

:::exam-lens Enfoque del examen
- Seleccione requisitos de manejo adecuados para un nivel de clasificación y una etapa del ciclo de vida.
- Elija entre borrado, purga y destrucción según la sensibilidad y según si el soporte sale de su control.
- Reconoce la remanencia de datos y por qué borrar no es sanitizar.
- Sabe que el borrado criptográfico depende de un cifrado correcto y de la destrucción de la clave.
- Elija controles que hagan que el manejo seguro sea la opción fácil.
:::

## Resumen

- Los requisitos de manejo convierten las etiquetas de clasificación en reglas concretas.
- Las reglas cubren el almacenamiento, el acceso, la transferencia, la copia, el transporte, el intercambio y la eliminación.
- Una matriz por etiqueta hace que las reglas sean visibles y comprobables.
- La norma NIST SP 800-88 define borrado, purga y destrucción.
- Verifique y registre la sanitización, sobre todo en soportes que salen de su control.
- Respalde las reglas con herramientas, para que la ruta segura sea también la ruta fácil.
