---
id: awsscs-l-036
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.1
lang: es
title: Aprovisione cuentas con controles de organización probados
summary: Aplique la provisión de cuentas, las políticas de la organización y las integraciones de servicios confiables sin interrumpir las operaciones
  requeridas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_accounts_create.html
  title: Creating a member account in an organization with AWS Organizations (AWS)
  checked: '2026-12-13'
  expect:
  - OrganizationAccountAccessRole
  - Member accounts can only be created in the root
  - Policies attached to the root immediately apply
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs) (AWS)
  checked: '2026-12-13'
  expect:
  - do not grant permissions
  - maximum available permissions
  - thoroughly testing the impact
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_integrate_services.html
  title: Using AWS Organizations with other AWS services (AWS)
  checked: '2026-12-13'
  expect:
  - trusted access
  - service-linked role
  - using only the trusted service's console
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
Una empresa de logística está abriendo una nueva cuenta de producción para un servicio de seguimiento de envíos. El equipo de plataforma necesita una base de cuenta repetible, el equipo de seguridad requiere visibilidad a nivel de organización y el equipo de servicio necesita suficiente acceso para implementar. Una implementación apresurada de SCP bloqueó anteriormente a un rol de implementación e impidió que leyera un valor de configuración requerido, por lo que la nueva cuenta debe aprovisionarse y probarse teniendo presentes los controles heredados.
:::

## Lo que necesita saber

### El proceso de creación de cuentas

AWS Organizations puede crear cuentas miembro desde la cuenta de administración. AWS crea automáticamente el `OrganizationAccountAccessRole` en una cuenta nueva, a menos que se especifique un nombre de rol diferente. Este rol permite que los usuarios y roles de la cuenta de administración ejerzan control administrativo en la cuenta miembro, sujeto a las SCP aplicables. La cuenta se crea primero en la raíz de la organización y después se puede mover a una OU.

Las políticas adjuntas a la raíz se aplican de inmediato a la nueva cuenta miembro. Por eso, la ubicación de la cuenta y la revisión de las políticas heredadas forman parte del aprovisionamiento, no de una tarea de limpieza posterior. Si AWS Control Tower administra la organización, AWS recomienda crear cuentas miembro mediante Account Factory o las API de Control Tower. Crear una cuenta directamente con Organizations no la inscribe automáticamente en Control Tower.

La provisión de cuentas es el proceso de convertir una solicitud aprobada en una cuenta configurada. La solicitud identifica al propietario, el propósito, el entorno, la clasificación de datos, el centro de costos y las dependencias del servicio. Una plantilla estandariza los contactos, los roles de base, las etiquetas y la ubicación de la OU. Registre las excepciones con un propietario y una fecha de revisión.

### Los controles son límites máximos, no concesiones

Una SCP define las acciones máximas disponibles para los usuarios y roles de IAM en las cuentas miembro. No puede conceder una acción. Un rol de implementación necesita una política de IAM que permita sus tareas de implementación, y las SCP de la organización deben dejar disponibles esas acciones. Si una OU principal bloquea una acción, un administrador a nivel de cuenta no puede restaurarla con una política de identidad que conceda acceso amplio.

Esto significa que la solución de problemas requiere revisar ambas capas de políticas. Un evento de acceso denegado puede deberse a una política de identidad, una política de recursos, un límite de permisos, una política de sesión o una restricción de la organización. Inspeccione la acción, el principal, la cuenta y la ruta de las políticas. No responda adjuntando AdministratorAccess hasta saber qué capa es responsable. Una SCP es un límite para toda la organización, no un sustituto del diseño de roles de aplicación.

En los diseños de lista de denegación, una política puede denegar explícitamente las acciones que deben seguir prohibidas. En los diseños de lista de permisos, las acciones permitidas deben estar presentes en la ruta de políticas aplicable. En cualquiera de los modelos, inspeccione el efecto combinado en la raíz, las OU principales, las OU secundarias y la cuenta. Una denegación heredada desde un nivel superior no se puede cancelar con una política secundaria más permisiva. Analice por separado el comportamiento de la cuenta de administración, porque las SCP no afectan a sus identidades.

### Acceso confiable y administración delegada

El acceso confiable permite que un servicio de AWS compatible realice tareas documentadas en una organización y sus cuentas en nombre de la organización. El servicio puede crear roles vinculados a servicios según sea necesario. Se trata de una integración de servicios, no de una concesión de acceso arbitrario a todos los usuarios del servicio. Los permisos y la documentación del servicio integrado definen sus operaciones.

Cuando esté disponible, habilite o deshabilite el acceso confiable desde la consola, la CLI o la API del servicio integrado. Esa ruta específica del servicio puede inicializar recursos o limpiarlos. Deshabilitar el acceso confiable directamente en Organizations puede impedir operaciones en cuentas nuevas y detener parte de la agregación, mientras deja atrás la configuración histórica o los recursos existentes. Comprenda los efectos antes de cambiar una integración durante la respuesta a incidentes o la retirada de un servicio.

Un administrador delegado es una cuenta miembro asignada para administrar un servicio compatible para la organización. Esto separa la administración del servicio de la cuenta de administración. No elimina la necesidad de permisos de IAM estrictamente delimitados, registros de auditoría ni una ruta de recuperación probada. Confirme que el servicio sea compatible y que se cumplan los requisitos previos antes de designar una cuenta de seguridad como administrador delegado.

### Compare los controles y componentes de aprovisionamiento

| Componente | Propósito | Lo que no hace |
|---|---|---|
| Account Factory | Aprovisionar e inscribir cuentas mediante plantillas configuradas | Sustituir la revisión de las necesidades de acceso específicas de la carga de trabajo |
| SCP | Establecer los permisos máximos para las identidades de cuentas miembro | Conceder permisos a usuarios o roles de IAM |
| Política de IAM | Conceder permisos de identidad dentro de su ámbito | Anular una restricción aplicable de SCP |
| Acceso confiable | Permitir que un servicio compatible realice tareas documentadas de la organización | Convertir en administradores a todos los usuarios del servicio |
| Administrador delegado | Asignar una cuenta miembro para administrar un servicio compatible | Convertirse en la cuenta de administración de la organización |

## Cómo funciona en la práctica

El equipo de plataforma logística envía una solicitud de cuenta. El arquitecto de seguridad comprueba que la organización use todas las características, confirma la OU de producción y sus políticas actuales, y verifica que las integraciones de servicios solicitadas estén aprobadas. La plantilla de cuenta proporciona los datos de contacto estándar, las etiquetas del propietario, los roles de base y la OU prevista. Una excepción aprobada, como el acceso temporal a una región adicional, se registra por separado con una fecha de vencimiento y un propietario responsable.

Antes del aprovisionamiento, el equipo enumera las operaciones esperadas: implementar la aplicación, leer un parámetro, escribir registros y asumir el rol de respuesta a incidentes. Identifica los permisos de IAM necesarios para cada rol y los compara con los controles de organización efectivos. El equipo prueba las políticas pertinentes en una cuenta piloto. Para un cambio amplio de SCP, AWS recomienda usar una OU de prueba o mover cuentas en grupos pequeños y comprobar el uso del servicio antes de ampliar el cambio.

En una organización de Control Tower, el administrador de la nube usa Account Factory para crear la cuenta. La cuenta se aprovisiona bajo la raíz de la organización y luego se asocia a la OU configurada mediante el flujo de trabajo de Control Tower. La cuenta nueva recibe los controles de gobernanza configurados por la landing zone. El equipo revisa el panel de Control Tower para verificar la cuenta y los controles preventivos y de detección habilitados.

En una organización que usa Organizations directamente, un administrador autorizado crea la cuenta desde la cuenta de administración y registra el rol de acceso generado. La cuenta hereda inicialmente las políticas de la raíz; luego, el administrador la mueve a la OU de destino. El equipo revisa el evento de CloudTrail y confirma que la cuenta aparezca en la organización. Mover una cuenta no elimina la necesidad de probar el acceso y las integraciones después de que cambien las políticas heredadas.

Una tabla de revisión de políticas puede registrar la ruta de permisos prevista:

| Rol | Concesión requerida | Comprobación de la organización | Evidencia de prueba |
|---|---|---|---|
| Rol de implementación | Actualizar recursos de aplicación aprobados | No hay una denegación heredada en las API requeridas | Implementación de la canalización en una cuenta piloto |
| Rol de tiempo de ejecución | Leer la configuración indicada y escribir registros | Las acciones de registro siguen disponibles | Estado de la aplicación y llegada de registros centrales |
| Rol de incidentes | Leer evidencia y aislar recursos de la carga de trabajo | Las acciones de emergencia no están bloqueadas accidentalmente | Ejercicio de simulación controlado |

Después de crear la cuenta, valide la visibilidad centralizada. Configure el servicio de seguridad compatible mediante su propio flujo de incorporación, habilite el acceso confiable si es necesario y designe al administrador delegado si es compatible. Compruebe la creación de roles vinculados a servicios y el estado del servicio en las cuentas miembro. Documente al propietario de la integración y el proceso de eliminación documentado por el proveedor. Evite eliminar manualmente los roles generados como atajo; primero averigüe qué integración los administra.

Por último, pruebe con identidades representativas. Confirme que el rol de implementación pueda realizar la acción limitada prevista y que no pueda exceder sus límites previstos. Confirme que el rol de incidentes siga siendo utilizable y que los registros requeridos lleguen a la cuenta central. Revise las llamadas denegadas para detectar un control heredado inesperado. Mantenga juntos la plantilla aprobada, la versión de la política, los resultados de las pruebas y el propietario de la cuenta, de modo que quienes investiguen después puedan determinar qué se pretendía al momento de crearla.

:::predict Una cuenta nueva de producción hereda una SCP que antes impedía que un rol de despliegue leyera un valor de configuración necesario. ¿Qué debe incluir el control de entrada en producción?
Revisa las políticas heredadas y las concesiones IAM necesarias, y luego prueba la configuración base de la cuenta y el rol de despliegue en la unidad organizativa de destino antes de lanzar la carga de trabajo.
:::

:::warning Errores comunes
- Suponer que una cuenta nueva comienza sin restricciones de la organización pasa por alto las políticas adjuntas a la raíz. Revise la ruta heredada antes de crearla.
- Crear una cuenta mediante Organizations en un entorno de Control Tower puede dejarla sin inscribir. Use Account Factory o la API de Control Tower compatible.
- Agregar una concesión amplia de IAM no supera una restricción de SCP. Identifique y ajuste la capa de política correcta mediante una revisión.
- Quitar FullAWSAccess sin reemplazarlo en un diseño de lista de permisos puede bloquear todas las acciones de las cuentas miembro. Modele la ruta completa de políticas antes de adjuntarlas.
- Deshabilitar el acceso confiable directamente mediante Organizations puede omitir la limpieza del servicio. Use el flujo de deshabilitación propio del servicio cuando esté disponible.
- Tratar un resultado satisfactorio del aprovisionamiento de la cuenta como prueba de que está lista pasa por alto fallos operativos y de registro. Pruebe las rutas de la carga de trabajo, seguridad y recuperación.
:::

:::exam-lens Enfoque del examen
- Elija un flujo de trabajo centralizado de aprovisionamiento de cuentas que coincida con el modelo de gobernanza de la organización.
- Prediga el efecto de las políticas heredadas de la raíz y de las OU en una nueva cuenta miembro.
- Diagnostique la diferencia entre la falta de concesiones de IAM y una restricción de SCP.
- Explique a alto nivel qué permiten el acceso confiable y los roles vinculados a servicios.
- Planifique una implementación segura que pruebe las políticas de la organización antes de adjuntarlas de forma generalizada.
:::

## Resumen

- Las cuentas miembro se crean en la raíz de la organización y luego se pueden mover a OU.
- Las políticas de la raíz se aplican de inmediato, así que compruebe los controles heredados durante el aprovisionamiento.
- Use Account Factory o las API de Control Tower en una organización administrada por Control Tower.
- Las SCP limitan los permisos de las cuentas miembro y nunca proporcionan las concesiones que necesita un rol.
- El acceso confiable habilita una integración de servicios documentada que puede crear roles vinculados a servicios.
- Prefiera el flujo de trabajo propio del servicio integrado para habilitar o deshabilitar el acceso confiable.
- Valide el acceso a la cuenta, el registro, la integración de seguridad y la recuperación antes de declarar que la cuenta está lista.
