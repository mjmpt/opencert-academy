---
id: cissp-l-3.10
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.10
lang: es
title: Gestionar el ciclo de vida de los sistemas de información
summary: Trabajo de seguridad en cada etapa del ciclo de vida, desde las necesidades de las partes interesadas y los requisitos hasta el diseño,
  la construcción, la verificación, la transición, la operación y la retirada, vinculado a la ingeniería de sistemas del NIST y al Marco de Gestión
  de Riesgos.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/160/v1/r1/final
  title: SP 800-160 Vol. 1 Rev. 1, Engineering Trustworthy Secure Systems (NIST)
  checked: 2026-11-25
  expect:
  - systems security engineering
- url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
  title: SP 800-37 Rev. 2, Risk Management Framework (NIST)
  checked: 2026-11-25
  expect:
  - risk management framework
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
Un sistema de tramitación de siniestros construido hace diez años sigue funcionando en el centro de datos de una aseguradora regional. Nadie encuentra sus requisitos de seguridad originales. Cuatro de sus cuentas de administrador pertenecen a personas que se marcharon hace años. Su sistema operativo está fuera de soporte, y el negocio quiere trasladar los datos a una nueva plataforma en la nube en el plazo de un año. El nuevo CISO hace una pregunta sencilla en la reunión de dirección: "¿En qué momento de la vida de este sistema decidimos qué significaba 'suficientemente seguro', y quién lo comprobó?" La respuesta honesta es "nunca". Esta lección recorre el ciclo de vida del sistema de información y muestra el trabajo de seguridad que corresponde a cada etapa, para que el próximo sistema no acabe igual.
:::

## Lo que necesita saber
### Por qué una visión del ciclo de vida

Los problemas de seguridad que son baratos de corregir en los requisitos se vuelven caros en el diseño, muy caros en producción y a veces imposibles de corregir una vez que los datos se han expuesto. Una visión del ciclo de vida sitúa tareas de seguridad en cada etapa, con responsables claros y evidencias. La NIST SP 800-160, volumen 1, trata esto como **ingeniería de seguridad de sistemas**: la seguridad forma parte de la ingeniería del sistema, no es un añadido. El **Marco de Gestión de Riesgos** de la NIST SP 800-37 aporta los pasos de gobernanza que corren en paralelo.

### Etapa 1: necesidades y requisitos de las partes interesadas

El ciclo de vida empieza por entender para qué sirve el sistema y quién se preocupa por él: propietarios del negocio, usuarios, equipos de legal y privacidad, reguladores, operaciones. El trabajo de seguridad aquí:

- identificar los datos y su clasificación, incluidos los datos personales;
- identificar las leyes, regulaciones y contratos aplicables;
- establecer la **tolerancia al riesgo** de la organización para este sistema;
- definir las necesidades de protección de la confidencialidad, la integridad y la disponibilidad.

### Etapa 2: análisis de requisitos

Las necesidades se convierten en **requisitos de seguridad** específicos y comprobables. "El sistema debe ser seguro" no puede probarse. "Todo acceso de administrador requiere MFA resistente al phishing y se registra en el SIEM central" sí puede probarse. Los requisitos cubren las funciones (qué características de seguridad deben existir), la garantía (cuántas evidencias se necesitan de que funcionan) y las restricciones (qué no debe ocurrir nunca).

### Etapa 3: arquitectura y diseño

Los diseñadores aplican los principios de diseño seguro: mínimo privilegio, defensa en profundidad, fallo seguro, separación de funciones, superficie de ataque mínima, valores seguros por defecto. El **modelado de amenazas** busca cómo podría atacarse el diseño. Los controles se seleccionan para cumplir los requisitos, a menudo desde un catálogo como la NIST SP 800-53. Las decisiones de diseño y los riesgos aceptados se documentan.

### Etapa 4: desarrollo e implementación

Los equipos de construcción siguen estándares de codificación segura, endurecen las configuraciones según las líneas base, gestionan bien los secretos y ejecutan pruebas de seguridad durante el desarrollo. Los componentes de terceros se revisan en busca de vulnerabilidades y de licencias.

### Etapa 5: integración

Se unen los componentes: aplicaciones, bases de datos, sistemas de identidad, servicios externos. El trabajo de seguridad comprueba que las interfaces aplican autenticación y autorización, que la confianza entre componentes está limitada y que las interconexiones con otras organizaciones están cubiertas por acuerdos.

### Etapa 6: verificación y validación

| Actividad | Pregunta que responde | Ejemplos |
|---|---|---|
| **Verificación** | ¿Construimos el sistema bien, tal como se especificó? | Pruebas de requisitos, revisión de código, comprobaciones de configuración |
| **Validación** | ¿Construimos el sistema adecuado para su propósito? | Pruebas de aceptación con usuarios, escenarios de misión, revisión de riesgos |

Ambas producen evidencias para la decisión de poner el sistema en servicio.

### Etapa 7: transición y despliegue

El sistema pasa a producción. Los datos se migran de forma segura, se retiran los datos de prueba y las cuentas de prueba, el personal de operaciones recibe los manuales de procedimiento y se entrega la documentación. En entornos gubernamentales, el paso de **autorizar** del RMF produce una autorización para operar (ATO), en la que un alto responsable acepta el riesgo restante.

### Etapa 8: operación y mantenimiento

La mayor parte de la vida de un sistema transcurre aquí. El trabajo de seguridad incluye los parches, el escaneo de vulnerabilidades, el registro y la monitorización, la gestión de configuración y de cambios, las revisiones de acceso y la reevaluación periódica. El paso de **monitorizar** del RMF mantiene actualizado el panorama de riesgos, y los cambios importantes pueden desencadenar una nueva evaluación.

### Etapa 9: retirada y eliminación

Cuando un sistema se retira, el trabajo de seguridad incluye:

- migrar o archivar los datos según las reglas de retención;
- revocar cuentas, claves de API y certificados;
- eliminar reglas de cortafuegos, entradas de DNS e integraciones;
- sanitizar o destruir los soportes;
- actualizar el inventario de activos y los registros del sistema.

### Cómo encajan los pasos del RMF

| Paso del RMF (SP 800-37) | Etapas del ciclo de vida donde encaja |
|---|---|
| Preparar | Antes y durante las necesidades y los requisitos |
| Categorizar | Necesidades y requisitos |
| Seleccionar | Requisitos y diseño |
| Implementar | Desarrollo e integración |
| Evaluar | Verificación y validación |
| Autorizar | Transición |
| Monitorizar | Operación, hasta la retirada |

## Cómo funciona en la práctica

### Corregir el sistema de siniestros y la nueva plataforma

El CISO divide el trabajo en dos líneas.

```text
Línea 1: el sistema antiguo de siniestros (operación y retirada)
  * desactivar hoy las cuatro cuentas de administrador huérfanas; revisar todas las cuentas cada mes
  * controles compensatorios para el sistema operativo sin soporte: aislarlo en su propio
    segmento, restringir el acceso entrante a la capa de aplicación, reforzar la monitorización
  * planificar la retirada: archivo de datos según el calendario de retención, revocación de
    certificados, eliminación de reglas de cortafuegos, sanitización de soportes, actualización del inventario

Línea 2: la nueva plataforma en la nube (inicio de un nuevo ciclo de vida)
  * taller con las partes interesadas: clases de datos, normativas, tolerancia al riesgo
  * requisitos de seguridad escritos y comprobables, firmados por el propietario del negocio
  * modelo de amenazas del diseño antes de construir
  * evidencias de verificación y validación antes de la puesta en producción
  * responsable nombrado para operaciones, con revisiones de acceso y objetivos de parcheo
```

### Un requisito que se puede probar

```text
REQ-SEC-014: Cada cambio en un importe de siniestro se registra con usuario, hora, valor
anterior y valor nuevo. Los registros se conservan siete años y los administradores de la
aplicación no pueden modificarlos.
Verificación: una prueba automatizada cambia un siniestro y comprueba la entrada del registro.
Validación: los auditores de siniestros confirman que el registro responde a sus necesidades de investigación.
```

:::predict Evidencia: Una versión supera sus pruebas funcionales, pero el registro de auditoría no identifica al administrador que modificó un registro regulado. ¿Está listo el sistema para su aprobación?
Retener la aprobación hasta que el cambio del registro regulado pueda atribuirse en el registro de auditoría o hasta que un propietario de riesgo autorizado acepte una excepción documentada. Probar con un registro sintético y una cuenta de prueba identificada, y confirmar que el evento registra actor, hora, registro, acción y resultado en almacenamiento central protegido. Superar las pruebas funcionales no cierra esta brecha de control.
:::

### Ejemplo resuelto: Aplicar la decisión

No. La evidencia muestra que no se cumple un requisito de seguridad, por lo que el equipo debe retener la aprobación hasta corregir el registro o hasta que un propietario de riesgo autorizado acepte una excepción documentada. Seguir el requisito hasta el diseño, la implementación y el caso de prueba. Confirmar que el evento contiene una identidad atribuible, la hora, el registro afectado, la acción y el resultado, y que el acceso al registro está controlado. Una prueba útil usa una cuenta de prueba designada y un registro sintético, y luego comprueba el evento en el repositorio central. La prueba también debe confirmar que los administradores habituales de la aplicación no pueden reescribir la evidencia conservada. La validación pregunta si el registro resultante sirve para la tarea de investigación concreta del auditor. La verificación pregunta si la implementación cumple el requisito declarado. Mantener diferenciadas ambas afirmaciones. Si un servicio de identidad compartido proporciona el nombre del actor, documentar esa dependencia y probar qué ocurre si falla. La decisión de versión debe indicar los hallazgos abiertos, los activos afectados, las medidas compensatorias, el aprobador responsable y la fecha de vencimiento. Después de corregirlo, repetir la prueba y adjuntar el resultado al registro del cambio. Superar pruebas funcionales generales no sustituye la evidencia de que funciona un control específico.

:::warning Errores comunes
- **Añadir seguridad al final.** Los requisitos fijados después del diseño obligan a rehacer trabajo caro o a aplicar controles compensatorios débiles.
- **Escribir requisitos no comprobables.** "Seguro" o "robusto" no pueden verificarse; escriba enunciados medibles.
- **Confundir verificación y validación.** La verificación comprueba la construcción frente a la especificación; la validación comprueba la idoneidad para el propósito.
- **Tratar el paso a producción como la meta.** La operación es la etapa más larga y necesita trabajo de seguridad continuo.
- **Retirar el hardware, pero no las cuentas ni los certificados.** Las credenciales y las reglas sobrantes sobreviven al sistema.
- **Perder la propiedad.** Cada sistema necesita un responsable nombrado durante toda su vida.
:::

:::exam-lens Enfoque del examen
- Sitúa las actividades de seguridad en la etapa correcta del ciclo de vida.
- Distingue la verificación de la validación.
- Relacione los pasos del RMF con las etapas del ciclo de vida, incluida la autorización antes de la operación.
- Describa lo que deben cubrir la retirada y la eliminación seguras.
:::

## Resumen

- La seguridad forma parte de todas las etapas, desde las necesidades de las partes interesadas hasta la eliminación.
- Los requisitos deben ser específicos y comprobables, y fijarse antes del diseño.
- El diseño aplica principios seguros, modelado de amenazas y controles seleccionados.
- La verificación pregunta "¿construido bien?"; la validación pregunta "¿es el sistema correcto?".
- La operación necesita parches, monitorización, control de cambios y reevaluación.
- La retirada cubre datos, cuentas, certificados, reglas, soportes y registros.
