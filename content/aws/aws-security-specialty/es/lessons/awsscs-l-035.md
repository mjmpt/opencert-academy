---
id: awsscs-l-035
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.1
lang: es
title: Establezca límites entre cuentas en función de las responsabilidades de seguridad
summary: Organice las cuentas de AWS y los servicios delegados para que los equipos puedan operar de forma independiente bajo una gobernanza centralizada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_getting-started_concepts.html
  title: Terminology and concepts for AWS Organizations (AWS)
  checked: '2026-12-13'
  expect:
  - collection of AWS accounts
  - management account
  - organizational units
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What Is AWS Control Tower? (AWS)
  checked: '2026-12-13'
  expect:
  - multi-account environment
  - Account Factory
  - centralized governance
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
Un proveedor regional de servicios de salud pasó de tener una cuenta de AWS a tener doce. Los equipos de aplicaciones comparten recursos de producción con entornos de experimentación, el área de finanzas no puede atribuir los costos con claridad y el equipo de seguridad no dispone de un entorno aislado para ejecutar herramientas en toda la organización. La persona responsable de la nube debe establecer límites entre cuentas que permitan a los equipos implementar cambios mientras el personal central conserva el acceso de gobernanza y auditoría.
:::

## Lo que necesita saber

### Por qué las cuentas son límites de seguridad

Una cuenta de AWS es un contenedor de recursos de AWS y un límite administrativo y de facturación. Separar las cargas de trabajo en cuentas limita el alcance de muchos errores de configuración y permite aclarar la asignación de costos y la propiedad. Una cuenta no es una identidad de IAM. Una cuenta miembro puede contener varios usuarios y roles, mientras que una organización administra de forma centralizada cómo se agrupan y gobiernan las cuentas.

AWS Organizations organiza las cuentas en una jerarquía. La organización tiene una cuenta de administración y puede tener cuentas miembro y unidades organizativas (OU). Las OU agrupan cuentas para aplicar políticas. Una OU de seguridad puede contener cuentas que ejecutan herramientas de seguridad centralizadas. Las OU de cargas de trabajo pueden representar entornos de producción, desarrollo o unidades de negocio. Las OU anidadas heredan las políticas aplicables de sus antecesoras, por lo que un cambio en una OU principal puede afectar a todas las cuentas descendientes.

Use la cuenta de administración para la administración de la organización, la facturación y las tareas que requieren que la organización sea propietaria. Mantenga las cargas de trabajo de las aplicaciones fuera de ella. Tiene el control definitivo de la organización, y las herramientas para toda la organización, por lo general, deben tener una cuenta de seguridad independiente o un administrador delegado. La delegación permite que un servicio compatible opere desde una cuenta miembro sin convertirla en la cuenta de administración.

### Cómo elegir un modelo de gobernanza

AWS Organizations proporciona la jerarquía básica, la administración consolidada y los puntos de vinculación de políticas. El modo con todas las características habilitadas admite políticas de organización y la integración con otros servicios de AWS. La facturación consolidada por sí sola no proporciona esas funciones administrativas. Confirme que la organización tiene el conjunto de características requerido antes de diseñar controles basados en políticas de control de servicios o integraciones de servicios de confianza.

AWS Control Tower agrega una capa de orquestación de la zona de destino. Coordina servicios, incluidos Organizations, Service Catalog e IAM Identity Center, para establecer un entorno gobernado de varias cuentas. Account Factory proporciona una plantilla de cuenta configurable para aprovisionar cuentas de forma coherente. Los controles pueden ser preventivos, de detección o proactivos, y el panel ayuda a los administradores centrales a revisar las cuentas y los recursos que no cumplen los requisitos. Control Tower no reemplaza la jerarquía de cuentas subyacente. Proporciona flujos de trabajo y controles sobre ella.

Un administrador delegado es una cuenta miembro autorizada para administrar un servicio compatible específico para la organización. Elija una cuenta de seguridad dedicada para los servicios de seguridad cuando el servicio admita ese patrón. Mantenga limitado el alcance delegado, documente qué equipo es responsable de la integración y conserve el acceso para la respuesta a incidentes. La delegación reduce la dependencia habitual de la cuenta de administración, pero no elimina la necesidad de protegerla.

### Capas de políticas y sus límites

Las políticas de control de servicios (SCP) definen los permisos máximos disponibles para los usuarios y roles de IAM en las cuentas miembro. No conceden permisos. Un usuario aún necesita una política basada en identidad o en recursos que permita la acción solicitada. El resultado efectivo queda limitado tanto por los permisos concedidos en la cuenta como por las barreras de protección aplicables de la organización.

Las SCP se aplican a las cuentas miembro, incluidos sus usuarios raíz, pero no afectan a las identidades de la cuenta de administración. Esta excepción es un motivo para proteger cuidadosamente la cuenta de administración, no para alojar cargas de trabajo en ella. Una SCP vinculada a la raíz de la organización se aplica a las cuentas miembro de toda la jerarquía. Se pueden vincular políticas más específicas a OU o cuentas. Pruebe las restricciones amplias antes de aplicarlas en producción.

La jerarquía de cuentas debe seguir límites de seguridad y operativos estables. Evite crear una OU para cada proyecto temporal si basta con un número menor de perfiles de políticas. A la inversa, no coloque cuentas con controles sustancialmente distintos en la misma OU solo para simplificar el árbol. Asigne a cada OU una intención de política clara, como cargas de trabajo de producción, cargas de trabajo de entorno aislado o herramientas de seguridad.

### Comparación de patrones de cuentas

| Patrón | Uso adecuado | Consideración de gobernanza |
|---|---|---|
| Cuenta de administración | Propiedad y administración de la organización | Mantenga fuera las cargas de trabajo y los usuarios habituales; proteja las credenciales de alto impacto |
| Cuenta miembro de seguridad | Servicios de seguridad centralizados e investigaciones | Delegue solo la administración de servicios compatibles; conserve los registros de auditoría |
| OU de producción | Cuentas con controles de producción compartidos | Pruebe los controles heredados frente a los flujos de trabajo de implementación y recuperación |
| OU de entorno aislado | Experimentación de menor riesgo | Mantenga límites explícitos; no suponga que los datos del entorno aislado son inocuos |
| Cuenta de carga de trabajo independiente | Límite sólido de costos, acceso o alcance de impacto | Defina el registro y el acceso de referencia antes de incorporar cargas de trabajo |

## Cómo funciona en la práctica

El proveedor crea una cuenta de seguridad para su equipo central de detección, cuentas de producción independientes para los servicios de pacientes y una OU de entorno aislado para los experimentos. Antes de mover cuentas, el personal inventaría los servicios requeridos, los roles vinculados al servicio, la propiedad de facturación, los destinos de registros y el acceso entre cuentas. Elige nombres de OU que expresan la intención de los controles, en lugar de limitarse a reflejar la estructura de informes.

Un mapa de cuentas que se puede revisar podría tener este aspecto:

```text
Raíz de la organización
├── Unidad organizativa de seguridad
│   └── Cuenta de herramientas de seguridad
├── Unidad organizativa de producción
│   ├── Cuenta del portal de pacientes
│   └── Cuenta de siniestros
└── Unidad organizativa no productiva
    ├── Cuenta de desarrollo
    └── Cuenta de entorno aislado
```

Primero, cree o confirme la organización con todas las características habilitadas. A continuación, establezca las OU de seguridad y de cargas de trabajo. En un entorno de Control Tower, aprovisione las cuentas nuevas mediante Account Factory para que reciban la configuración de referencia de cuenta configurada y se incorporen a la gobernanza. AWS recomienda que las organizaciones administradas por Control Tower usen Account Factory o sus API para crear cuentas nuevas. Es posible que una cuenta creada directamente mediante Organizations no se incorpore automáticamente.

Antes de aplicar una SCP a una OU, recopile las acciones de API que usan las implementaciones y las operaciones. Use una cuenta de prueba o una OU piloto pequeña para comprobar si la política bloquea los flujos de trabajo requeridos. Mantenga separados los permisos: la SCP limita las acciones, mientras que las políticas de IAM conceden los permisos específicos que necesita cada rol. Un rol de implementación podría recibir permisos para actualizar una aplicación, mientras que la política de la OU impide deshabilitar un servicio requerido por la organización. Verifique ambos aspectos de esa decisión.

Un servicio de seguridad centralizado puede necesitar visibilidad en toda la organización. Habilite su acceso de confianza siguiendo el procedimiento de configuración documentado por el propio servicio, cuando esté disponible. Ese flujo puede inicializar los recursos y roles requeridos. Luego, designe la cuenta de seguridad como administrador delegado si el servicio lo admite. Registre la entidad de servicio, el equipo responsable, el registro de auditoría y el procedimiento de eliminación. Evite deshabilitar el acceso de confianza únicamente mediante Organizations cuando el servicio integrado proporcione su propio flujo de trabajo de limpieza.

Para una cuenta miembro existente, acuerde la OU de destino e inspeccione las políticas que heredará antes de moverla. Luego, mueva primero una cuenta de bajo riesgo, verifique las rutas de inicio de sesión, registro, implementación y respuesta a incidentes, y continúe en grupos pequeños. Mantenga un inventario de cuentas con el responsable, el propósito, la clasificación de datos, el entorno, la OU, los servicios delegados y el contacto de recuperación. Este inventario hace más segura la reestructuración posterior y facilita las investigaciones.

Al finalizar, pruebe desde la propia cuenta. Confirme que el personal central puede asumir los roles aprobados, que los responsables de las cargas de trabajo pueden completar las tareas previstas y que los registros llegan a su destino central. Compruebe los eventos de CloudTrail relacionados con la creación de cuentas y los cambios organizativos. Un movimiento de cuenta exitoso demuestra que la jerarquía cambió; no demuestra que todas las integraciones o procedimientos operativos sigan funcionando.

:::predict El proveedor necesita herramientas de seguridad aisladas y asignación de costos entre doce cuentas. ¿Dónde debería ubicar el responsable de la nube las operaciones de seguridad compartidas?
Usa una cuenta miembro de seguridad dedicada para las herramientas compartidas admitidas, con la gobernanza de la organización y el acceso de auditoría gestionados mediante roles explícitos.
:::

:::warning Errores comunes
- Alojar herramientas de seguridad compartidas en la cuenta de administración aumenta el impacto de los errores habituales. Use una cuenta miembro dedicada cuando sea compatible.
- Considerar una SCP como una política de permisos de autorización provoca que falten permisos. Adjunte también las concesiones requeridas de IAM.
- Suponer que las SCP restringen a los usuarios de la cuenta de administración es incorrecto. Proteja esa cuenta con controles de identidad y operativos independientes.
- Crear cuentas directamente en Organizations en un entorno de Control Tower puede dejarlas fuera de la incorporación a Control Tower. Use Account Factory o su API para aprovisionar cuentas bajo gobernanza.
- Aplicar una denegación en el nivel raíz sin una prueba piloto puede interrumpir servicios requeridos en toda la organización. Pruebe en una OU piloto e inspeccione primero el uso de los servicios.
- Crear OU solo según los departamentos puede mezclar controles de producción y desarrollo. Organice las OU según las necesidades de políticas y operaciones, y luego use etiquetas para los detalles de informes.
:::

:::exam-lens Enfoque del examen
- Seleccione una estructura de varias cuentas que separe la administración, las herramientas de seguridad y las cargas de trabajo.
- Distinga la jerarquía de cuentas de Organizations de la orquestación de zonas de destino de Control Tower.
- Reconozca la diferencia entre el límite máximo de permisos de una SCP y una concesión de permisos de IAM.
- Tenga en cuenta la herencia de OU al planificar dónde se aplicará una política.
- Aprovisione cuentas mediante el flujo de trabajo de gobernanza que usa la organización.
:::

## Resumen

- Las cuentas crean límites útiles de administración, facturación y aislamiento.
- Las OU agrupan cuentas para que las políticas compartidas sigan una jerarquía predecible.
- La cuenta de administración es propietaria de la organización y requiere una protección más estricta.
- Una cuenta miembro de seguridad puede alojar la administración delegada de servicios.
- Control Tower agrega flujos de trabajo de zona de destino, aprovisionamiento de cuentas, controles y supervisión.
- Las SCP limitan los permisos de las cuentas miembro, pero nunca conceden acceso por sí solas.
- Pruebe los cambios de organización en un entorno piloto y verifique tanto los servicios de seguridad como las operaciones de las cargas de trabajo.
