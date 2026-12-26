---
id: cissp-l-7.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.3
lang: es
title: Realizar la gestión de configuración
summary: 'Gestión de configuración centrada en la seguridad: inventarios, aprovisionamiento desde imágenes aprobadas, líneas base seguras, detección
  de desviaciones de configuración, automatización con infraestructura como código y la relación con el control de cambios.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
  title: SP 800-128, Guide for Security-Focused Configuration Management (NIST)
  checked: 2026-11-25
  expect:
  - configuration management
- url: https://csrc.nist.gov/glossary/term/baseline_configuration
  title: Baseline configuration (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - baseline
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
Un ataque de ransomware en una cadena de tiendas se extiende con más rapidez a través de 60 servidores de tienda que cada uno se construyó a mano a lo largo de ocho años. Algunos tienen el escritorio remoto abierto a Internet, otros tienen contraseñas antiguas de administrador local, y no hay dos configurados igual. Durante la recuperación, el equipo descubre que ni siquiera puede enumerar qué software se ejecutaba en cada servidor. El CIO pide un plan para que la próxima reconstrucción tarde horas, no semanas, y para que un ajuste peligroso no pueda reaparecer en silencio. La respuesta es la gestión de configuración centrada en la seguridad.
:::

## Lo que necesita saber
### Qué es la gestión de configuración

La **gestión de configuración (CM)** es el conjunto de actividades que establecen y mantienen la integridad de los sistemas controlando su configuración a lo largo de todo el ciclo de vida. NIST SP 800-128 describe la **gestión de configuración centrada en la seguridad**, que añade objetivos de seguridad a la disciplina clásica de TI: ajustes seguros conocidos, cambios controlados y detección de cambios no autorizados.

### Inventario: saber qué tiene

La CM empieza con un **inventario** preciso de hardware, software, recursos en la nube y sus propietarios, que a menudo se mantiene en una **base de datos de gestión de configuración (CMDB)**. Cada elemento es un **elemento de configuración (CI)** con atributos como la versión, la ubicación, el propietario y las relaciones con otros elementos. Sin inventario, no puede parchear, monitorizar ni reconstruir de forma fiable.

### Líneas base

Una **línea base de configuración** es un conjunto documentado, revisado y aprobado de especificaciones de un sistema, que sirve de base para las construcciones, los cambios y las auditorías. Una línea base de seguridad define ajustes como:

- servicios y puertos habilitados, y todo lo demás deshabilitado;
- cuentas locales, y ajustes de contraseñas y de bloqueo;
- ajustes de registro y de tiempo;
- herramientas de seguridad instaladas (EDR, cortafuegos del host);
- ajustes de cifrado y protocolos aprobados.

Las organizaciones suelen partir de estándares de endurecimiento publicados y adaptarlos. Las líneas base tienen versiones y cambian a través del proceso de cambios como cualquier otra configuración.

### Aprovisionamiento

Los sistemas deben construirse a partir de **imágenes o plantillas aprobadas** que ya incluyan la línea base, en lugar de hacerse a mano. En la infraestructura en la nube y virtual, el aprovisionamiento se hace cada vez más mediante código. El aprovisionamiento también incluye registrar el nuevo sistema en el inventario y en las herramientas de monitorización.

### Automatización e infraestructura como código

La **infraestructura como código (IaC)** define servidores, redes y recursos de nube en archivos de texto que las herramientas aplican automáticamente. Las **herramientas de gestión de configuración** aplican y hacen cumplir los ajustes en los sistemas en funcionamiento. Ventajas:

- coherencia: todos los sistemas se construyen de la misma manera;
- rapidez: reconstruir en horas a partir del código;
- revisión: los cambios pasan por control de versiones y revisión entre pares;
- evidencias: el propio código documenta la configuración.

Riesgos: los errores se propagan rápido, y el pipeline y sus credenciales se convierten en objetivos de alto valor. El código necesita revisión, pruebas y gestión de secretos.

### Detección y aplicación de desviaciones

La **desviación de configuración** es la separación gradual de un sistema en funcionamiento respecto a su línea base, por ajustes manuales, cambios de emergencia o ataques. Los controles comparan la configuración real con la línea base según un calendario y, o bien generan una alerta, o bien restauran automáticamente el estado aprobado. Una desviación inesperada también puede ser señal de un compromiso.

### CM y gestión de cambios

La gestión de configuración y la gestión de cambios trabajan juntas. La gestión de cambios decide **si** puede producirse un cambio y registra la aprobación. La gestión de configuración registra **cómo** es la configuración antes y después, y detecta los cambios que se saltaron la aprobación.

| Elemento | Pregunta que responde |
|---|---|
| Inventario / CMDB | ¿Qué tenemos y quién es el propietario? |
| Línea base | ¿Cómo debería ser? |
| Aprovisionamiento desde imágenes o código | ¿Cómo lo construimos siempre igual? |
| Detección de desviaciones | ¿Sigue pareciéndose a la línea base? |
| Gestión de cambios | ¿Quién aprobó modificarlo? |

### Gestión de configuración en la nube

Las plataformas en la nube hacen la gestión de configuración más fácil y más urgente a la vez. Más fácil, porque cada recurso se crea a través de una API, de modo que las plantillas y las políticas pueden definirlo y comprobarlo. Más urgente, porque un solo ajuste erróneo, como un bucket de almacenamiento hecho público, surte efecto en segundos y puede exponer datos a toda Internet. Las herramientas de gestión de la postura de seguridad en la nube comparan los ajustes reales de la nube con la línea base de la organización y con estándares comunes, e informan de las desviaciones. Los motores de políticas de la plataforma en la nube también pueden bloquear recursos no conformes en el momento de su creación, lo que convierte la línea base en una barrera de protección y no en un simple informe.

### Excepciones a la línea base

Algunos sistemas no pueden cumplir todos los ajustes de la línea base, a menudo porque una aplicación de un proveedor necesita un protocolo antiguo o un servicio concreto. Regístrelos como desviaciones documentadas: qué ajuste, por qué, el control compensatorio, el propietario y una fecha de revisión. Las desviaciones no documentadas se parecen exactamente a una desviación o a una manipulación, así que hacen perder tiempo en la investigación y ocultan problemas reales.

### Quién es responsable de la gestión de configuración

La gestión de configuración necesita roles claros. Un comité de control de configuración o el comité asesor de cambios aprueba los cambios en la línea base, los propietarios de sistemas mantienen sus elementos de configuración al día y los equipos de operaciones gestionan las herramientas. Seguridad define los ajustes de seguridad de la línea base y revisa los informes de desviaciones.

## Cómo funciona en la práctica

### El plan de la cadena minorista

```text
1. Inventario: descubrimiento basado en agentes en todos los servidores de tienda -> CMDB con
   propietario, lista de software, versión del SO. Servidores desconocidos encontrados: 7.
2. Línea base v1.0 para servidores de tienda: sin escritorio remoto entrante desde Internet,
   contraseñas de administrador local únicas gestionadas por la bóveda, EDR, cortafuegos del
   host, registro en el SIEM, solo aplicaciones aprobadas de tienda.
3. Imagen de referencia (golden image) creada a partir de la línea base; plantillas de IaC
   para la red de tiendas.
4. Reconstrucción de las tiendas por oleadas a partir de la imagen (dos tiendas por noche).
5. La herramienta de configuración comprueba cada 4 horas; una desviación -> alerta + reversión
   automática para los ajustes críticos de seguridad (cortafuegos, acceso remoto, estado del EDR).
6. Los cambios en la línea base solo se hacen a través del comité de cambios; el historial de
   versiones se guarda en git.
```

### Medir el progreso

| Medida | Antes | Después de 6 meses |
|---|---|---|
| Servidores en el inventario con propietario | Desconocido | 100 % |
| Servidores que coinciden con la línea base | 0 % | 96 % |
| Tiempo para reconstruir un servidor de tienda | Días | 3 horas |
| Eventos de desviación al mes | No medido | 14, la mayoría revertidos automáticamente |

:::predict Un servidor difiere de su configuración de referencia aprobada después de un cambio de emergencia. El responsable del servicio dice que el ajuste es necesario, pero no encuentra el registro de aprobación. ¿Qué debería registrar a continuación la gestión de la configuración?
El responsable debe documentar el ajuste observado, el servicio afectado, la justificación empresarial, el riesgo, los controles compensatorios, la persona que lo aprobó y la fecha de vencimiento o revisión. El equipo no debe sobrescribir el ajuste en silencio ni tratar la ausencia de una solicitud como prueba de actividad maliciosa. La gestión de cambios determina si la excepción está autorizada; la gestión de la configuración conserva el estado en ejecución y lo compara con el estado aprobado. Si el ajuste no es seguro, el responsable del servicio y la autoridad de cambios deben planificar una ventana segura para corregirlo. La supervisión debe conservar la evidencia que reveló la desviación y alertar si la excepción vuelve a cambiar. Un límite de tiempo evita que una adaptación de emergencia se convierta en una configuración de referencia permanente y sin documentar. Cuando se apruebe el cambio, actualice la configuración de referencia y verifique el estado resultante del sistema comparándolo con ella.
:::

:::warning Errores comunes
- **No tener inventario.** No puede proteger ni reconstruir lo que no puede enumerar.
- **Líneas base que nadie mantiene.** Una línea base de cinco años aplica riesgos antiguos.
- **Sistemas construidos a mano.** Cada uno es único y difícil de recuperar.
- **Ignorar las desviaciones.** Pequeños cambios manuales se acumulan hasta crear estados desconocidos y puertas traseras ocultas.
- **Considerar los pipelines de IaC de bajo riesgo.** Controlan todo; protéjalos como si fueran producción.
- **Confundir la CM con la gestión de cambios.** Una registra y hace cumplir la configuración; la otra aprueba los cambios.
:::

:::exam-lens Enfoque del examen
- Explique el inventario, los elementos de configuración y la CMDB.
- Describa las líneas base de configuración y cómo se crean y mantienen.
- Explique el aprovisionamiento desde imágenes y la automatización con infraestructura como código.
- Describa la desviación de configuración y su detección.
- Relacione la gestión de configuración con la gestión de cambios.
:::

## Resumen

- La gestión de configuración mantiene la integridad de los sistemas controlando la configuración a lo largo del ciclo de vida.
- Un inventario preciso es la base.
- Las líneas base definen los ajustes seguros aprobados y tienen versiones.
- Construya los sistemas a partir de imágenes o código, no a mano.
- Detecte las desviaciones y restaure la línea base; una desviación inesperada puede indicar un compromiso.
- La gestión de cambios aprueba los cambios; la gestión de configuración los registra y los hace cumplir.
