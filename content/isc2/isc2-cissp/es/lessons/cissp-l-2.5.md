---
id: cissp-l-2.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.5
lang: es
title: Garantizar la retención adecuada de activos, el fin de vida y el fin de soporte
summary: Calendarios de retención y qué hacer cuando el hardware y el software llegan al fin de vida o al fin de soporte.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-11-23
  expect:
  - media sanitization
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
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
Un gobierno municipal gestiona un sistema de licencias en un sistema operativo de servidor cuyo fabricante dejó de dar soporte hace dos años. El proveedor de la aplicación dice que actualizar costaría más que el presupuesto anual del departamento, así que el equipo de TI mantiene el servidor en una VLAN aislada y confía en que todo salga bien. Por otro lado, un responsable de archivo quiere triturar los expedientes de licencias en papel de más de cinco años para ahorrar espacio, pero la ley de archivos del estado dice que algunas licencias deben conservarse treinta años y las auditorías fiscales pueden remontarse siete. Al responsable de seguridad se le pide una política de retención y ciclo de vida que cubra los registros de datos y el hardware y el software que llegan al final de su vida útil.
:::

## Lo que necesita saber
### Dos significados de retención y uno de vida útil

El tema une tres ideas.

1. **Retención de datos**: cuánto tiempo deben o pueden conservarse los datos.
2. **Retención de activos**: cuánto tiempo siguen en servicio y con soporte el hardware y el software.
3. **Fin de vida (EOL) y fin de soporte (EOS)**: cuándo el fabricante deja de vender, actualizar o parchear un producto.

### Retención de la información

Los periodos de retención dependen de:

- **Ley y regulación**: normas fiscales, laborales, sanitarias, financieras, de prevención del blanqueo y sectoriales que fijan periodos mínimos.
- **Ley de privacidad**: los datos personales no deben conservarse más tiempo del necesario para su finalidad, lo que fija un máximo.
- **Contratos**: condiciones de clientes o socios.
- **Necesidad del negocio**: valor operativo e histórico.
- **Litigios**: las retenciones legales prevalecen sobre la destrucción normal.

El resultado es un **calendario de retención**: para cada tipo de registro, un periodo, un desencadenante (como el cierre de un expediente o el fin de la relación laboral), una regla de almacenamiento y un método de eliminación. Los calendarios los aprueban el área jurídica y el propietario del negocio, se revisan con regularidad y se aplican también a las copias de seguridad y a los archivos.

Tanto conservar demasiado poco como demasiado tiempo conlleva riesgos. Borrar pronto puede incumplir deberes legales o perder pruebas. Conservar demasiado aumenta el impacto de una brecha y el coste de los procesos de descubrimiento de pruebas.

### Gestión documental

Los registros son la información que se conserva como prueba de una actividad. La gestión documental define los estándares de creación, la clasificación, el almacenamiento, la recuperación, la retención y la disposición final. La seguridad respalda la integridad (los registros no pueden alterarse), la disponibilidad durante todo el periodo de retención y la confidencialidad.

La retención a largo plazo plantea problemas técnicos. Los soportes se degradan, los formatos de archivo quedan obsoletos y las claves de cifrado deben seguir disponibles. Planifique migraciones periódicas a soportes y formatos actuales, el archivado de las claves y pruebas de legibilidad.

### Copias de seguridad y archivos

Las copias de seguridad sirven para recuperar. Los archivos sirven para la conservación a largo plazo. Mezclarlos causa problemas. La retención de copias de seguridad debe ajustarse a las necesidades de recuperación y a las normas legales. Cuando la ley exige borrar datos personales, documenta cómo caducan las copias y cómo se vuelven a purgar los datos restaurados.

### Fin de vida y fin de soporte

| Término | Significado | Riesgo |
|---|---|---|
| Fin de venta | El fabricante deja de vender el producto | Las piezas de repuesto son más difíciles de encontrar |
| Fin de vida | El fabricante deja de desarrollar el producto | No hay nuevas funciones |
| Fin de soporte o fin de servicio | El fabricante deja de dar parches y ayuda | Las nuevas vulnerabilidades quedan abiertas y el cumplimiento puede fallar |
| Soporte extendido | Continuación de pago de los parches | Caro, pero da tiempo |

El software sin soporte no puede parchearse, así que cada nueva vulnerabilidad se queda para siempre. Los auditores y las marcas de tarjetas suelen tratar los sistemas sin soporte como hallazgos. El hardware al final de su vida útil tiene más probabilidades de fallar, y las piezas de repuesto pueden no estar disponibles.

### Gestionar el fin de vida y el fin de soporte

- Registre las fechas del ciclo de vida de cada activo en el inventario.
- Planifique la sustitución antes de que termine el soporte y presupuéstela.
- Cuando no sea posible sustituirlo, usa controles compensatorios: aislamiento de red, acceso estricto, lista de aplicaciones permitidas, parcheo virtual con un sistema de prevención de intrusiones, monitorización reforzada y una aceptación de riesgo documentada con fecha de fin.
- Compre teniendo en cuenta la duración del soporte. Pida a los proveedores compromisos de ciclo de vida.
- Considere el software de código abierto y los servicios en la nube que trasladan la responsabilidad del ciclo de vida al proveedor, reconociendo al mismo tiempo las nuevas dependencias.

### Eliminación segura al final de la vida útil

Cuando se retiran los activos, sanitiza o destruye los soportes que contengan datos, retira las licencias, actualiza el inventario, revoca los certificados y las credenciales vinculados al dispositivo, y conserva los registros. La reacondicionación, la donación y la reventa requieren una sanitización especialmente sólida.

### Preocupaciones sobre la conservación digital

Para los registros que deben durar décadas, protéjalos frente a la degradación de los bits con sumas de comprobación y verificaciones periódicas, mantenga documentación sobre los formatos y guarde copias en ubicaciones separadas. Los algoritmos criptográficos pueden debilitarse con el tiempo, así que los registros firmados pueden necesitar volver a firmarse o recibir un sello de tiempo.

## Cómo funciona en la práctica

### Construir el calendario de retención del municipio

| Tipo de registro | Retención mínima | Desencadenante | Máximo / eliminación | Base |
|---|---|---|---|---|
| Expediente de licencia de obra | 30 años | Cierre de la licencia | Traspaso al archivo del estado | Ley de archivos del estado |
| Datos de pago de solicitantes | 7 años | Fecha de la transacción | Borrado seguro | Periodo de auditoría fiscal |
| Correos de quejas ciudadanas | 3 años | Cierre del caso | Borrado | Política, límite de privacidad |
| Registros de seguridad | 1 año en línea, 3 años en archivo | Fecha del registro | Borrado | Política y necesidades de auditoría |
| Expedientes de empleados | 7 años | Fin de la relación laboral | Borrado seguro | Derecho laboral |

El plan de trituración del responsable de archivo se revisa frente a la tabla antes de destruir nada. Antes se hace una comprobación de retenciones legales.

### Tratar el servidor sin soporte

1. Registre los hechos: sistema operativo fuera de soporte desde 2024, dependencia de la aplicación, coste de la actualización.
2. Evalúa el riesgo: el servidor contiene datos personales de solicitantes, tiene un puerto de administración expuesto internamente y no puede parchearse.
3. Elija el tratamiento: sustituirlo en un plazo de 12 meses y usar controles compensatorios hasta entonces.

```
Registro de aceptación de riesgo
Sistema:        Servidor de licencias PERM-01
Problema:       SO fuera de soporte desde 2024-10-31
Impacto:        Medio-alto (datos de solicitantes, servicio público)
Compensatorio:  VLAN aislada, lista permitida de 3 equipos cliente,
                prevención de intrusiones en el host, copia diaria probada mensualmente,
                monitorización de los inicios de sesión de administrador
Propietario:    Director de Urbanismo
Aprobado por:   CIO y comité de riesgos
Caduca:         2027-10-31; proyecto de sustitución financiado en el presupuesto FY27
```

El registro tiene un propietario, un plazo y controles compensatorios, lo que convierte un problema sin gestionar en uno gestionado.

### Seguir las fechas del ciclo de vida

Un campo de fecha de fin de soporte en el inventario permite un informe de los activos que caducan en los próximos 12, 24 y 36 meses. Finanzas recibe este informe para presupuestar.

:::predict Evidencia: El soporte del proveedor para un servidor termina el próximo trimestre, su reemplazo está demorado y hay un parche crítico disponible. ¿Qué debería hacer ahora el propietario del activo?
Verificar y probar el parche crítico en un sistema representativo y luego programar su implementación con un plan de reversión. Mientras se demora el reemplazo, el propietario del activo debe documentar la fecha límite de soporte, el aprobador responsable, los controles compensatorios y un plan de retiro con fecha. El aislamiento por sí solo no restablece el soporte del proveedor ni vuelve aceptable una excepción sin documentar.
:::

### Ejemplo resuelto: Aplicar la decisión

Registrar la fecha de fin de soporte y la exposición al parche, identificar al propietario del servicio y establecer una decisión de riesgo con plazo definido. El propietario debe verificar el parche en un sistema representativo, programar su implementación y conservar una vía de reversión probada. Si el reemplazo no puede llegar antes de que termine el soporte, documentar la necesidad empresarial, los controles compensatorios, el aprobador responsable y una fecha firme de retiro. Limitar la conectividad de red a los pares necesarios, quitar servicios innecesarios, revisar el acceso administrativo y aumentar la supervisión durante la excepción. Estos controles reducen la exposición, pero no restablecen el soporte del proveedor. El área de compras debe recibir la fecha de reemplazo con tiempo suficiente para organizar el presupuesto y la capacidad de migración. El inventario debe vincular la excepción con el identificador del dispositivo, la versión del software, el estado del parche, la fecha límite de soporte y el registro del cambio. Después de la implementación, operaciones comprueba el estado del servicio y confirma la versión informada. Al retirar el activo, el equipo verifica la migración de datos, lo elimina de los sistemas de supervisión e identidad y sanea sus medios según el proceso aprobado por la organización. Una excepción sin propietario ni fecha de vencimiento no es un plan de ciclo de vida.



```oca-lab
{
  "id": "cissp-branch-2-5-md",
  "type": "branch",
  "title": "Limitar la excepción del servidor sin soporte",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El reemplazo del servidor se demora y el soporte del sistema actual termina el próximo trimestre. ¿Qué debe incluir la excepción?",
      "choices": [
        {
          "label": "Mantenerlo en funcionamiento sin registrar la fecha límite de soporte.",
          "verdict": "avoid",
          "outcome": "El servicio continúa en una versión sin soporte, sin propietario aprobado ni vencimiento.",
          "explain": "Una VLAN desconectada no proporciona parches del proveedor ni una decisión de riesgo auditable."
        },
        {
          "label": "Indicar un propietario, una fecha límite, la exposición, los controles compensatorios y la fecha de retiro.",
          "verdict": "best",
          "outcome": "La excepción identifica a un propietario, evidencia, controles y una fecha límite de retiro.",
          "explain": "Una excepción acotada permite auditar la exposición y la salida prevista.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Se programó un parche. ¿Qué permite cerrar el cambio?",
      "choices": [
        {
          "label": "Dar por hecho que la implementación tuvo éxito porque nadie informó un problema.",
          "verdict": "avoid",
          "outcome": "La versión sin soporte puede seguir activa y el inventario podría ser incorrecto.",
          "explain": "Cerrar el cambio solo después de comprobar la evidencia de implementación y el estado del servicio."
        },
        {
          "label": "Verificar la versión implementada y el estado del servicio, y luego actualizar el inventario.",
          "verdict": "best",
          "outcome": "Se verificaron la versión implementada, el estado del servicio y el inventario.",
          "explain": "Una comprobación posterior al cambio demuestra que el parche llegó al activo previsto y que el servicio sigue funcionando."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Un único periodo de retención para todo.** Distintos registros tienen distintos motivos legales.
- **Ignorar la retención máxima de la ley de privacidad.** Conservar datos indefinidamente puede ser una infracción.
- **Operar sistemas sin soporte sin un plan.** Una excepción no documentada es un riesgo sin gestionar.
- **Dejar que las copias de seguridad sobrevivan al calendario.** Las copias antiguas pueden reintroducir datos borrados.
- **No tener un proceso de retención legal.** El borrado rutinario puede destruir pruebas.
- **Olvidar que los datos de larga duración necesitan formatos legibles y claves.**
:::

:::exam-lens Enfoque del examen
- Construya una decisión de retención a partir de la ley, el contrato, los límites de privacidad y la necesidad del negocio.
- Conoce la diferencia entre EOL y EOS y por qué los sistemas sin soporte son arriesgados.
- Elija controles compensatorios cuando la sustitución no es posible de inmediato.
- Incluya las copias de seguridad, los archivos y las retenciones legales en el razonamiento sobre la retención.
- Elija respuestas que registren la aceptación del riesgo con propietario y fecha de caducidad.
:::

## Resumen

- La retención es un equilibrio entre los deberes mínimos y los límites máximos de privacidad.
- Un calendario de retención indica el periodo, el desencadenante, el almacenamiento y la eliminación de cada tipo de registro.
- EOS significa sin parches, así que cada nueva vulnerabilidad queda abierta.
- Registre las fechas del ciclo de vida y planifique la sustitución antes de que termine el soporte.
- Use controles compensatorios y aceptaciones de riesgo con caducidad cuando la sustitución debe esperar.
- Dé de baja los activos retirados con una sanitización verificada y registros actualizados.
