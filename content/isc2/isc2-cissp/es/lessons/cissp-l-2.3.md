---
id: cissp-l-2.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.3
lang: es
title: Aprovisionar información y activos de forma segura
summary: Propiedad, inventario y configuración segura cuando la información y los activos se entregan y se usan.
origin: ai-draft
sources:
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (CIS)
  checked: 2026-11-23
  expect:
  - controls
- url: https://csrc.nist.gov/glossary/term/baseline_configuration
  title: Baseline configuration (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - baseline
- url: https://csrc.nist.gov/glossary/term/hardening
  title: Hardening (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - hardening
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
Una cadena minorista abre 40 tiendas en un año. Cada tienda nueva recibe terminales de punto de venta, un router, un punto de acceso inalámbrico y una tableta para los encargados. Las tiendas las configura quien esté disponible: algunas con contraseñas por defecto, otras con el acceso remoto abierto para el instalador y otras que no aparecen en la lista de activos. Una auditoría de la marca de tarjetas encuentra un terminal con la contraseña por defecto del fabricante y un router que nadie conocía. Al mismo tiempo, el equipo de nube levanta entornos de desarrollo en varias cuentas sin etiquetas ni propietarios. Al responsable de seguridad se le pide definir cómo se aprovisiona de forma segura cualquier activo nuevo, físico, virtual, de datos o de servicio, desde el principio.
:::

## Lo que necesita saber
### Qué significa "aprovisionar de forma segura"

El aprovisionamiento es el trabajo de obtener, crear, configurar y entregar un activo para su uso. El aprovisionamiento seguro garantiza que el activo esté autorizado, inventariado, tenga propietario, esté endurecido, clasificado y monitorizado desde el primer día. También cubre la información: crear un nuevo conjunto de datos, copiar datos a un sistema nuevo o incorporar una nueva aplicación SaaS.

### Etapas y controles

| Etapa | Control |
|---|---|
| Solicitud y aprobación | Caso de negocio, propietario nombrado, clasificación de los datos declarada, revisión de riesgos para servicios nuevos |
| Compras | Requisitos de seguridad en las especificaciones de compra, proveedores aprobados, comprobación de la integridad de la cadena de suministro |
| Recepción | Inspeccionar el embalaje, verificar los números de serie, registrar en el inventario, almacenar con seguridad |
| Construcción | Usar imágenes y plantillas de confianza, aplicar la línea base endurecida, eliminar cuentas por defecto, parchear, activar el registro y la protección de endpoints |
| Identidad y acceso | Cuentas únicas, mínimo privilegio, MFA para la administración, secretos guardados en una bóveda |
| Red | Colocar en el segmento correcto, aplicar reglas de cortafuegos, documentar la conectividad |
| Registro | Añadir al inventario de activos, a la base de datos de gestión de configuración (CMDB) y a la monitorización |
| Aceptación | Verificar la configuración frente a la línea base, ejecutar un escaneo de vulnerabilidades, aceptar por escrito |
| Entrega | El propietario y el custodio confirman sus responsabilidades |

Los CIS Critical Security Controls empiezan por el inventario de activos y software de la empresa, y por la configuración segura, por la misma razón: los controles posteriores dependen de saber qué existe y de partir de un estado seguro.

### Propiedad y responsabilidad

Cada activo tiene un propietario que acepta la responsabilidad sobre él. El propietario es una función de negocio. El personal de operaciones son los custodios. Los activos de información pueden tener un propietario de datos distinto. Cuando la propiedad no está clara, los controles se degradan. En cuanto a la información, el propietario decide la clasificación, las reglas de acceso y la retención. En cuanto a los dispositivos, el propietario suele ser la unidad que los usa.

### Configuración segura y líneas base

Use líneas base endurecidas para cada plataforma: elimine el software y los servicios innecesarios, cambie las credenciales por defecto, establezca una autenticación sólida, restrinja la administración remota, aplique el registro y la sincronización horaria, y configure el cifrado. Los puntos de referencia del sector (CIS Benchmarks) y las guías de los fabricantes son puntos de partida. Automatice la línea base mediante imágenes, infraestructura como código y herramientas de gestión de configuración. Versione las plantillas.

### Aprovisionamiento seguro en la nube

- Use cuentas o suscripciones por entorno, con barreras (políticas a nivel de organización) que bloqueen los ajustes arriesgados.
- Exija etiquetas para el propietario, la clasificación de datos y el centro de costes.
- Aprovisione mediante código (infraestructura como código) revisado como si fuera software.
- Guarde los secretos en una bóveda gestionada, no en el código.
- Use acceso basado en roles y acceso justo a tiempo.
- Active el registro y el escaneo automático en la creación.

### Aprovisionar información

Al crear o mover datos, decida su clasificación, su ubicación, quién puede acceder, cómo se protegen en tránsito y en reposo, cuánto tiempo se conservan y cómo se controlan las copias. Los datos de prueba no deben ser una copia de datos personales de producción, salvo que estén enmascarados o el entorno de prueba tenga las mismas protecciones. Los datos copiados a herramientas de análisis o de IA heredan su clasificación original.

### Aprovisionar servicios y personas

Las nuevas aplicaciones SaaS pasan por una revisión de seguridad: datos que tratan, opciones de autenticación (inicio de sesión único, MFA), registro, ubicación, certificaciones y condiciones de salida. El shadow IT se reduce haciendo que la vía aprobada sea rápida. Las cuentas nuevas para personal y contratistas siguen el proceso de incorporación.

### Verificación

El aprovisionamiento no está completo hasta que una comprobación demuestre que el activo coincide con la línea base. El escaneo automatizado de cumplimiento compara el estado real con la plantilla y genera excepciones. La conciliación periódica compara el inventario con el descubrimiento de red y con los datos de compras para encontrar activos no gestionados.

## Cómo funciona en la práctica

### Un kit de aprovisionamiento de tiendas para la cadena

1. Compras solo compra modelos aprobados, con firmware firmado y soporte de por vida.
2. Un equipo central construye los terminales a partir de una imagen firmada y configura certificados específicos de cada dispositivo antes del envío.
3. Los routers se preconfiguran con una contraseña de administrador única guardada en la bóveda, con la gestión remota desactivada y una VPN a la sede.
4. Los números de serie del kit se registran en el inventario y se vinculan con un ID de tienda.
5. Al instalarlo, el responsable de la tienda firma el recibo y el equipo de monitorización confirma que los dispositivos aparecen.
6. Un escaneo se ejecuta la primera noche, y cualquier desviación abre un ticket.

Un registro de inventario muestra los datos necesarios.

```
Activo:          POS-ST041-03
Tipo:            Terminal de pago, modelo T-500
Serie:           T5-88421907
Propietario:     Director de operaciones de venta minorista
Custodio:        Equipo de sistemas de tienda
Ubicación:       Tienda 41, caja 3
Línea base:      Línea base POS v3.2 (endurecida, P2PE activado)
Red:             VLAN 30 (entorno de titulares de tarjetas)
Estado:          En servicio; primer escaneo superado el 2026-11-14
Retirar antes de: 2031-11 (fin del soporte del fabricante)
```

### Entornos de desarrollo en la nube

Añada una política de barrera que impida crear recursos sin las etiquetas de propietario y de clasificación, que bloquee por defecto el almacenamiento público y que exija enviar el registro a una cuenta central. Los desarrolladores siguen lanzando entornos en minutos, pero cada uno es localizable y tiene una persona responsable.

```
Política (conceptual):
  denegar creación si falta tag.owner
  denegar creación si falta tag.data_class
  denegar acceso público al almacenamiento salvo excepción aprobada
  exigir envío de registros a la cuenta central de seguridad
```

### Tratar un router desconocido

El descubrimiento de red encuentra el router no reconocido. El equipo identifica la tienda, confirma que lo instaló un contratista, cambia las credenciales, aplica la línea base, lo añade al inventario y registra una acción correctiva en el contrato con el instalador.

### Registro de aceptación del router de la tienda

La persona responsable de la tienda confirma la solicitud aprobada y el número de serie físico. El equipo de sistemas asigna a la persona propietaria de operaciones minoristas, registra el dispositivo y su ubicación, aplica la línea base versionada del router y guarda la credencial administrativa única en la bóveda aprobada. Antes de habilitar la conectividad de producción, el equipo verifica el acceso de gestión, el registro de eventos, la ubicación de red y el estado de la línea base. Después, la supervisión informa sobre el dispositivo usando el mismo identificador de inventario. Cualquier comprobación fallida se convierte en una excepción con una persona responsable y una fecha límite, no en una promesa informal de corregirla más adelante.

:::predict Aparece un router nuevo de una tienda en la detección, pero no tiene registro de inventario, persona propietaria identificada ni línea base aprobada. ¿Debe operaciones conectarlo a la red de producción?
No. Manténgalo aislado, identifique a quien lo solicitó y a la persona propietaria, confirme la aprobación y el modelo, registre su número de serie, aplique la línea base de seguridad aprobada y verifique la configuración antes de aceptarlo. Después, documente su ubicación de red y supervisión. La detección es una señal para investigar, no una autorización para usar un dispositivo desconocido.
:::

:::warning Errores comunes
- **Saltarse el inventario.** Los activos desconocidos no se pueden parchear ni monitorizar.
- **Credenciales por defecto.** Son lo primero que prueban los atacantes.
- **Sin propietario nombrado.** Nadie se siente responsable, así que nadie mantiene.
- **Copiar datos de producción a pruebas.** Los datos sensibles en entornos más débiles generan brechas.
- **Aprovisionar sin verificar.** Una línea base que nunca se comprueba es solo una intención.
- **Tratar la nube como algo aparte.** Se aplican las mismas reglas con otras herramientas.
:::

:::exam-lens Enfoque del examen
- Identifique los pasos que hacen seguro el aprovisionamiento: aprobación, inventario, propiedad, línea base, acceso, verificación.
- Conoce los papeles de propietario y custodio para activos y datos.
- Seleccione acciones de endurecimiento y reconozca que los ajustes por defecto son arriesgados.
- Aplique los controles de aprovisionamiento a la nube y a SaaS, además de al hardware.
- Elija respuestas que automaticen y verifiquen, en lugar de depender de la memoria manual.
:::

## Resumen

- El aprovisionamiento seguro hace que cada activo nuevo esté autorizado, tenga propietario, esté clasificado, endurecido y monitorizado.
- El inventario y la propiedad son la base de los controles posteriores.
- Las líneas base endurecidas y la automatización reducen los errores y la deriva.
- La información necesita protección desde el momento en que se crea o se copia.
- Verifique frente a la línea base y concilie el inventario con regularidad.
- Haga que la vía aprobada sea la vía rápida, para limitar el shadow IT.
