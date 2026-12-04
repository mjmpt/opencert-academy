---
id: clf-l-2.3
exam: clf-c02
lang: es
title: "Gestión de accesos: usuarios, roles y políticas de IAM, el usuario raíz e IAM Identity Center"
summary: "Quién puede hacer qué en una cuenta de AWS, por qué el usuario raíz se mantiene bajo llave, cómo funcionan las políticas, los roles y el mínimo privilegio, y dónde encajan IAM Identity Center y Secrets Manager."
---

## Escenario

Una agencia de marketing abrió su cuenta de AWS hace dos años con el correo electrónico del fundador. Todos siguen entrando como usuario raíz con una contraseña compartida. La clave de acceso de un script de informes nocturno está pegada en un documento compartido, y un contratista que se fue en primavera todavía conoce la contraseña. Un cliente ha programado una revisión de seguridad para el próximo mes. El nuevo gerente de TI recibe un ticket: "Arregle los accesos antes de la revisión. Nadie usa el usuario raíz, cada uno tiene su propio inicio de sesión, y el script deja de usar una clave guardada".

## Lo que necesita saber
### El usuario raíz

El correo electrónico y la contraseña que se usaron para crear la cuenta pertenecen al **usuario raíz (root user)**. Tiene acceso completo a todos los servicios y recursos de la cuenta, y las políticas de IAM de la cuenta no pueden limitarlo. Por ese poder, AWS recomienda:

- Proteger el usuario raíz con **MFA**. AWS exige MFA para los usuarios raíz, pero usted sigue registrando y protegiendo el dispositivo.
- No crear claves de acceso para el usuario raíz.
- Usarlo solo para las tareas que lo requieren, y usar otras identidades para el trabajo diario.

Las tareas que requieren el usuario raíz incluyen cambiar el correo electrónico o la contraseña del usuario raíz, cerrar la cuenta, restaurar permisos cuando el único administrador de IAM se ha bloqueado a sí mismo, y editar una política de bucket de S3 que deniega a todos los principales. La documentación de IAM mantiene la lista completa.

### Bloques básicos de IAM

**AWS Identity and Access Management (IAM)** controla quién puede iniciar sesión (autenticación) y qué puede hacer (autorización).

| Elemento | Qué es | Para qué se usa |
|---|---|---|
| **Usuario de IAM** | Una identidad con credenciales de largo plazo en una cuenta | Casos raros que no pueden usar federación o roles |
| **Grupo de IAM** | Un conjunto de usuarios que comparten políticas | Dar los mismos permisos a varios usuarios |
| **Rol de IAM** | Una identidad que asume alguien o algo, con credenciales temporales | Cargas de trabajo en AWS, acceso entre cuentas, personal federado |
| **Política de IAM** | Un documento JSON que permite o deniega acciones sobre recursos | Definir permisos |

### Cómo funcionan las políticas

Una política tiene declaraciones (statements). Cada declaración tiene un **Effect** (Allow o Deny), **Actions** (como `s3:GetObject`), **Resources** (como un bucket concreto) y **Conditions** opcionales. Las solicitudes se deniegan por defecto. Un Allow explícito concede acceso, y un Deny explícito siempre gana a un Allow.

Las **políticas administradas por AWS** las escribe y actualiza AWS para funciones de trabajo habituales. Las **políticas administradas por el cliente** son suyas y pueden ser más precisas. Empiece con políticas administradas para ponerse en marcha, y luego pase a políticas administradas por el cliente que concedan solo lo necesario.

### Buenas prácticas que el examen evalúa

- **Mínimo privilegio**: conceda solo los permisos que necesita una tarea, y después ajústelos con datos de acceso.
- **Credenciales temporales**: las personas inician sesión mediante federación, y las cargas de trabajo usan roles. Una instancia EC2 o una función de Lambda recibe un rol de IAM en lugar de una clave de acceso guardada.
- **MFA** para cada persona con acceso a la consola, y sobre todo para el usuario raíz.
- **Elimine lo que no se usa**: usuarios, roles, claves y permisos. IAM muestra la información de último uso para ayudarle.
- **Use condiciones** para añadir barreras de protección, como exigir MFA o una red concreta.

### IAM Identity Center

**AWS IAM Identity Center** es la forma recomendada de dar acceso a la plantilla a muchas cuentas y aplicaciones de AWS. Los usuarios inician sesión una vez, usando el directorio de Identity Center o un proveedor de identidades externo como Microsoft Entra ID u Okta. Los **conjuntos de permisos (permission sets)** definen qué puede hacer un usuario en cada cuenta, y Identity Center crea los roles correspondientes. Cuando alguien se va, desactivarlo en el proveedor de identidades elimina el acceso en todas partes.

### Secretos y claves

**AWS Secrets Manager** guarda secretos como contraseñas de bases de datos y claves de API, controla quién puede leerlos con IAM, y puede **rotarlos** automáticamente. **AWS Systems Manager Parameter Store** guarda valores de configuración y secretos más sencillos. Las aplicaciones obtienen el secreto en tiempo de ejecución, así que nunca está en el código ni en un documento compartido.

### Comparar formas de dar acceso

| Necesidad | Mejor opción |
|---|---|
| Acceso del personal a varias cuentas con un solo inicio de sesión | IAM Identity Center con conjuntos de permisos |
| Una instancia EC2 que lee de S3 | Rol de IAM adjunto a la instancia |
| Una cuenta de socio que lee un bucket | Rol de IAM entre cuentas o política de bucket |
| Una herramienta de terceros que no puede usar roles | Usuario de IAM con una política restringida y claves rotadas, como último recurso |

## Cómo funciona en la práctica

El gerente de TI planifica la solución como un solo cambio con cuatro pasos.

```text
Cambio: limpieza de accesos a AWS (cuenta de la agencia 111122223333)

Paso 1  Usuario raíz
        Cambiar la contraseña, registrar el dispositivo MFA, eliminar cualquier clave de acceso raíz
        Guardar los datos de recuperación en la caja fuerte de la empresa, no en un documento compartido
Paso 2  Inicio de sesión del personal
        Activar IAM Identity Center, conectar el proveedor de identidades de la empresa
        Conjuntos de permisos: AdminAccess (2 personas), PowerUser (desarrolladores), ReadOnly (gestores de cuentas)
Paso 3  Script de informes
        Mover el script a una función Lambda con un rol de IAM
        Política del rol: leer un bucket de S3, escribir en un bucket de informes
        Eliminar la clave de acceso antigua
Paso 4  Revisión
        Informe de credenciales de IAM, eliminar usuarios y claves sin uso
```

### Una política de mínimo privilegio para el script

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

El rol puede leer un bucket y escribir en otro. No se permite nada más, porque todo lo que no está permitido se deniega por defecto.

### Comprobar el resultado

El panel de IAM de la consola muestra recomendaciones de seguridad, como MFA para el usuario raíz. Desde la CLI:

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

El resumen cuenta usuarios, roles y dispositivos MFA. El informe de credenciales enumera a cada usuario con la antigüedad de su contraseña y de sus claves y su último uso, y ese informe va al paquete de evidencias para el cliente.

## Errores comunes

- **Usar el usuario raíz para el trabajo diario.** Las políticas de IAM no pueden limitar al usuario raíz. Protéjalo con MFA y úselo solo para tareas exclusivas del usuario raíz.
- **Guardar claves de acceso en instancias o en el código.** Adjunta un rol y deja que AWS entregue credenciales temporales.
- **Conceder AdministratorAccess para avanzar más rápido.** Empiece con el mínimo privilegio y añada permisos cuando surja una necesidad real.
- **Pensar que un Allow gana a un Deny.** Un Deny explícito siempre gana.
- **Crear usuarios de IAM en cada cuenta para cada persona.** Usa IAM Identity Center para el inicio de sesión centralizado entre cuentas.

## Enfoque del examen

- Explicar por qué el usuario raíz debe protegerse con MFA y reservarse para tareas exclusivas del usuario raíz.
- Distinguir usuarios, grupos, roles y políticas de IAM, y elegir un rol para las cargas de trabajo.
- Aplicar el mínimo privilegio y reconocer las reglas de denegación por defecto y de Deny explícito.
- Elegir IAM Identity Center para el inicio de sesión único del personal entre cuentas.
- Elegir Secrets Manager para guardar y rotar credenciales.

## Resumen

- El usuario raíz tiene acceso completo e ilimitado; protéjalo con MFA y evite usarlo a diario.
- Los usuarios, grupos, roles y políticas de IAM definen quién puede hacer qué; los roles dan credenciales temporales.
- Las solicitudes se deniegan por defecto, Allow concede, y un Deny explícito siempre gana.
- IAM Identity Center da al personal un solo inicio de sesión para muchas cuentas mediante conjuntos de permisos.
- Secrets Manager guarda y rota los secretos para que nunca estén en el código ni en documentos.
