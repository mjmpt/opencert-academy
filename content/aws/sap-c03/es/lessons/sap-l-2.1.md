---
id: sap-l-2.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.1
lang: es
title: 'Diseño de arquitecturas de seguridad de identidad: principales, federación y mínimo privilegio'
summary: Las personas se federan, las cargas asumen roles, las claves son excepciones. Las credenciales temporales caducan y limitan el daño de
  una fuga. Los conjuntos de permisos asignan puestos a cuentas de forma central. Los límites impiden que administradoras delegadas acuñen derechos
  excesivos. El acceso sin uso hallado por Access Analyzer debe retirarse, no archivarse.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles (AWS)
  checked: 2026-12-10
  expect:
  - iam roles
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
  title: AWS multi-factor authentication in IAM (AWS)
  checked: 2026-12-10
  expect:
  - multi-factor authentication
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html
  title: Access keys for IAM users (AWS)
  checked: 2026-12-10
  expect:
  - access keys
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
Una empresa con 300 personas y 20 cuentas de AWS aún usa una clave de acceso compartida de administradora por proyecto, guardada en una wiki. Antiguas personas contratistas conservan claves funcionales meses después de marcharse, y una persona desarrolladora que puede crear roles puede conceder a un rol derechos completos de administración. La dirección exige inicio único para personas, credenciales de corta duración para cargas, y permisos limitados a cada puesto. Usted necesita una arquitectura de identidad que elimine claves permanentes y evite la escalada de privilegios.
:::

## Lo que necesita saber

### Principales y credenciales temporales

Cada solicitud a AWS la realiza un principal: el usuario raíz, un usuario de IAM, una sesión de rol de IAM, o una identidad federada asignada a un rol. El usuario raíz existe una vez por cuenta, puede hacer cualquier cosa incluido cerrar la cuenta, y debe llevar MFA sin claves de acceso, usado solo para las pocas tareas reservadas a él. Los usuarios de IAM son identidades de larga duración con contraseñas o claves de acceso. Siguen siendo necesarios para algunas rutas heredadas, pero son el tipo de identidad con más probabilidad de filtrarse, porque una clave copiada a un portátil o repositorio concede acceso hasta que alguien recuerda rotarla o retirarla. Los roles de IAM llevan permisos sin credenciales permanentes, así que una carga o una persona asume un rol y recibe credenciales que caducan.

Las credenciales temporales cambian el cálculo de riesgo. Una credencial de sesión filtrada caduca en minutos u horas en lugar de funcionar hasta una revocación manual. Los roles pueden limitarse por carga, por tarea y por entorno, lo que vuelve práctico el mínimo privilegio. Para cómputo, los perfiles de instancia adjuntan roles a instancias EC2, los roles de tarea limitan tareas ECS, y los roles de ejecución de Lambda limitan funciones. Para personas, la federación mediante IAM Identity Center o un proveedor externo de identidad entrega sesiones de rol tras autenticación corporativa y MFA, y elimina la necesidad de usuarios de IAM por cuenta. La regla de arquitectura es simple de enunciar y difícil de adaptar a posteriori: las personas entran mediante federación, las cargas corren mediante roles, las claves de larga duración son excepciones con responsables y fechas de rotación.

### Federación e inicio único

IAM Identity Center es el servicio de AWS para inicio central entre cuentas en una AWS Organization. Las personas usuarias se autentican mediante el propio Identity Center o mediante un proveedor externo conectado como Microsoft Entra ID u Okta, con MFA impuesto por el proveedor. El acceso se concede mediante conjuntos de permisos adjuntos a un principal para cuentas concretas, y cada inicio produce una sesión de rol solo con esos permisos. Desactivar a una persona usuaria en el proveedor elimina el acceso en todas partes a la vez, lo que resuelve el problema de antiguas personas contratistas en el escenario. Los conjuntos de permisos se versionan y pueden gestionarse como código, y los grupos del proveedor pueden asignarse a conjuntos de permisos en lugar de listas mantenidas a mano cuenta por cuenta.

La federación para cargas sigue el mismo instinto mediante políticas de confianza. Un flujo de GitHub Actions, una cuenta de servicio de Kubernetes o una aplicación local pueden asumir un rol cuando la identidad externa presenta afirmaciones verificables, bajo condiciones como repositorio, rama o clúster. La política de confianza, no una clave guardada, es la credencial. Los tokens web de identidad de corta duración y los servicios de metadatos de instancia son fuentes de tales afirmaciones. Cuando un sistema heredado realmente no puede federarse, aísele con un solo usuario de IAM estrecho, niegue el inicio interactivo en consola, rote claves automáticamente, y registre un plan de caducidad. Las respuestas de examen que guardan claves en código, imágenes o archivos de entorno fallan el objetivo de identidad por completo.

### El mínimo privilegio como bucle de diseño

El mínimo privilegio significa que un principal recibe solo los permisos que su tarea exige, para los recursos que exige, bajo las condiciones aplicables. Se logra iterativamente: parta de una política administrada por función laboral, instrumente el uso real con generación de políticas de IAM Access Analyzer desde el historial de CloudTrail y datos de último uso, retire permisos no usados, y añada condiciones como organización origen, presencia de MFA, Region o etiquetas de recursos. Los límites de permisos fijan lo que una persona administradora delegada puede conceder, lo que resuelve el escenario donde quien crea roles podía acuñar administradoras: quien crea solo puede adjuntar políticas dentro del límite, y el propio límite exige separación de funciones para modificarse.

Las rutas de escalada de privilegios necesitan revisión deliberada. Crear un rol y adjuntar una política potente, actualizar una versión de política, pasar un rol a un servicio, o modificar una política de confianza pueden convertirse cada una en pasos de escalada al combinarse. Contrólelas con políticas de límite, deniegue acciones sensibles de IAM en cuentas de carga, centralice la administración de IAM en una cuenta de seguridad, y alarme ante cambios de políticas mediante reglas de eventos de CloudTrail. El endurecimiento del raíz, la imposición de MFA para principales humanos, la eliminación de credenciales sin uso y las revisiones trimestrales de acceso son controles base. El examen espera que las respuestas de mínimo privilegio nombren el mecanismo, la condición de alcance y el bucle de revisión, no solo repetir la frase.

## Cómo funciona en la práctica

Retire las claves compartidas y reemita el acceso mediante conjuntos de permisos de Identity Center. El bloque de comandos simula una política de principal antes de concederla, que es el orden seguro para cambios de mínimo privilegio.

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:role/DeployOrders \
  --action-names dynamodb:PutItem,s3:PutObject \
  --resource-arns arn:aws:dynamodb:us-east-1:111122223333:table/orders,arn:aws:s3:::deploy-artifacts/orders/app.zip
```

Paso 1: haga inventario de cada usuario de IAM con claves, cada clave raíz, y cada confianza de rol que permite principales externas amplias. Desactive de inmediato las claves de personas que se marcharon, y fije una fecha de retirada para cada clave restante con una persona responsable nombrada.

Paso 2: conecte Identity Center al proveedor corporativo, imponga MFA en el proveedor, y defina conjuntos de permisos por puesto y cuenta, como DeveloperReadOnly en sandbox y Deployer en producción sin administradora de consola por defecto.

Paso 3: sustituya claves de cargas por roles. Adjunte perfiles de instancia y roles de tarea con políticas limitadas a las tablas, buckets y colas exactas que la carga usa, y luego elimine las claves de almacenes de configuración y rote cualquier credencial que alguna vez se compartió.

Paso 4: aplique un límite de permisos a quienes crean roles por delegación para que los roles creados nunca superen el límite. Active hallazgos de Access Analyzer para acceso externo y permisos sin usar, y revíselos cada mes con tickets de retirada, no solo informes.

### Comparación

| Tipo de identidad | Úselo para | Vida de la credencial |
| --- | --- | --- |
| Usuario raíz | Solo tareas reservadas de la cuenta, con MFA | Sin claves, solo break glass guardado en bóveda |
| Persona federada mediante Identity Center | Acceso del personal entre cuentas | La sesión caduca, MFA del proveedor impuesto |
| Sesión de rol de IAM | Cargas en EC2, ECS, Lambda y sistemas CI | Las credenciales temporales rotan automáticamente |
| Usuario de IAM con claves | Excepción heredada con responsable y caducidad | Larga duración, rote y supervise o retire |

:::predict La cuenta del contratista está deshabilitada en el proveedor de identidad corporativo, pero una antigua clave de acceso de IAM todavía aparece en el inventario de la cuenta. ¿Qué debe hacer el administrador y cómo debería funcionar el acceso futuro del personal?
Deshabilita y elimina la clave del contratista. Después, confirma que CloudTrail y los informes de credenciales no muestran usos pendientes que requieran una excepción. Dirige al personal mediante conjuntos de permisos de IAM Identity Center asignados a grupos de trabajo, con MFA aplicado por el proveedor de identidad. Las cargas de trabajo deben asumir roles con permisos limitados y recibir credenciales temporales. Un límite de permisos de rol debe restringir la creación delegada de roles, y solo otro equipo de confianza debe poder cambiar ese límite. Así se cierran las dos brechas observadas: la baja del personal queda centralizada y la creación de un rol deja de otorgar autoridad sin restricciones. Tras la migración, revisa los datos de último uso y la actividad de las políticas para eliminar los permisos que el trabajo no necesita.
:::

```oca-lab
{
  "id": "sap-c03-identity-key-offboarding",
  "type": "branch",
  "title": "Cierra la brecha en las bajas y limita los roles delegados",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El proveedor de identidad corporativo muestra que un contratista está deshabilitado, pero una clave de acceso de IAM de esa persona sigue activa en el inventario de la cuenta. ¿Qué debe hacer primero el administrador?",
      "choices": [
        {
          "label": "Deshabilita la clave ahora, conserva la evidencia de uso, comprueba si existe alguna dependencia aprobada y elimínala al terminar la comprobación.",
          "verdict": "best",
          "outcome": "El antiguo contratista ya no puede usar la clave activa, mientras el equipo registra si alguna carga de trabajo legítima aún depende de ella.",
          "explain": "Deshabilitar una cuenta en el proveedor de identidad no desactiva una clave de acceso de IAM independiente. Deshabilita la clave, investiga la evidencia de CloudTrail y del uso de credenciales, y elimina la credencial después de resolver cualquier dependencia documentada.",
          "next": "second"
        },
        {
          "label": "Deja activa la clave hasta la próxima rotación rutinaria porque la cuenta del proveedor de identidad ya está deshabilitada.",
          "verdict": "avoid",
          "outcome": "La persona dada de baja todavía tiene una credencial utilizable que no queda afectada por la acción de deshabilitarla en el proveedor de identidad.",
          "explain": "Las claves de acceso de IAM se autentican directamente en AWS y pueden seguir utilizándose después de deshabilitar la identidad federada. La clave requiere una medida de control propia e inmediata y una eliminación basada en evidencia."
        }
      ]
    },
    "second": {
      "prompt": "Un equipo puede crear roles de aplicación y el diseño exige un límite de permisos para restringirlos. ¿Quién debería poder cambiar el propio límite?",
      "choices": [
        {
          "label": "Permite que cada creador de roles edite o quite el límite cuando una implementación necesite más permisos.",
          "verdict": "avoid",
          "outcome": "Un creador delegado de roles podría quitar el tope que debería limitar los permisos que puede conceder.",
          "explain": "Si la misma identidad principal puede cambiar el límite, la protección no restringe la creación delegada de roles. Deja los cambios del límite a un rol de seguridad de confianza independiente y revísalos."
        },
        {
          "label": "Deja los cambios del límite a otro equipo de confianza y verifica que los roles recién creados no superen el tope aprobado.",
          "verdict": "best",
          "outcome": "El equipo de aplicaciones puede crear roles sujetos a límites, mientras otra autoridad controla los cambios de esa protección.",
          "explain": "Un límite de permisos restringe el máximo de permisos que puede recibir un rol. Separar la autoridad sobre el límite mantiene esa restricción, y la revisión confirma que el rol implementado aún la cumple."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Compartir una clave de administradora por proyecto en una wiki, que sobrevive a cambios de personal y no puede atribuirse.
- Permitir que quien crea roles adjunte cualquier política, lo que convierte la creación de roles en creación de administradoras.
- Guardar claves de acceso en código, imágenes de contenedor o user data de instancia.
- Conceder una política laboral amplia y no revisar nunca los datos de último uso para podarla.
- Federar el inicio pero conceder un conjunto de permisos de administradora a cada grupo por defecto.
:::

:::exam-lens Enfoque del examen
- Mantenga el usuario raíz sin claves, protegido con MFA y reservado para tareas break glass.
- Federe a las personas mediante Identity Center con conjuntos de permisos por cuenta y puesto.
- Ejecute cargas con roles, credenciales temporales y políticas de confianza limitadas.
- Logre el mínimo privilegio con Access Analyzer, condiciones, límites y bucles de revisión.
- Controle las acciones de escalada en torno a creación de roles y adjunción de políticas.
:::

## Resumen

- Las personas se federan, las cargas asumen roles, las claves son excepciones.
- Las credenciales temporales caducan y limitan el daño de una fuga.
- Los conjuntos de permisos asignan puestos a cuentas de forma central.
- Los límites impiden que administradoras delegadas acuñen derechos excesivos.
- El acceso sin uso hallado por Access Analyzer debe retirarse, no archivarse.
