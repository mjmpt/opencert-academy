---
id: ace-l-4.2b
exam: gcp-ace
lang: es
title: "Suplantación, Workload Identity Federation y autenticación sin claves"
summary: "Sustituya las claves de cuentas de servicio por suplantación y Workload Identity Federation para CI/CD, otras nubes y Pods de GKE."
---

## Escenario

Un pipeline de GitHub Actions despliega en Google Cloud usando una clave de cuenta de servicio guardada como secreto del repositorio. La clave tiene dos años y tiene Editor en producción. Otro equipo ejecuta un servicio en AWS que necesita leer un bucket de Cloud Storage, y un ingeniero de plataforma quiere ejecutar Terraform como cuenta de servicio de despliegue sin tener nunca su clave. Pasa los tres casos a autenticación sin claves.

## Lo que necesita saber
### Por qué sin claves

Una clave es una contraseña de larga duración para una máquina. Cualquiera que tenga el archivo es la cuenta de servicio, desde cualquier lugar, sin segundo factor y, a menudo, sin caducidad. Las alternativas dan **credenciales de corta duración** que se emiten después de demostrar la identidad, y que caducan en minutos o en una hora. Las credenciales que caducan son credenciales que no se pueden robar en silencio y reutilizar meses después.

### Suplantación de cuentas de servicio

La **suplantación** permite que un principal actúe como una cuenta de servicio pidiendo un token de acceso de corta duración para ella. La persona que llama necesita `roles/iam.serviceAccountTokenCreator` sobre la cuenta de servicio de destino (o permisos concretos como `iam.serviceAccounts.getAccessToken`). Los registros de auditoría muestran tanto la persona que llama como la cuenta de servicio, lo que ayuda a la rendición de cuentas. Es la forma recomendada para que las personas ejecuten tareas privilegiadas: su usuario tiene casi ningún permiso permanente, y suplanta una cuenta de despliegue solo cuando hace falta.

Ventajas: no hay clave que filtrar, la identidad propia de la persona queda registrada, el acceso puede limitarse con condiciones de IAM, y revocar el rol Token Creator elimina el acceso al instante. Un concepto relacionado son las **cadenas de delegación**, donde una cuenta de servicio suplanta a otra, algo que se usa con moderación.

### Workload Identity Federation

**Workload Identity Federation** permite que las cargas de trabajo fuera de Google Cloud se autentiquen con credenciales de su propio proveedor de identidad, y las intercambien por tokens de Google de corta duración. Un **pool de identidades de carga de trabajo** contiene las identidades externas, y un **proveedor** dentro del pool confía en una fuente de identidad: AWS, Azure, un proveedor OIDC (GitHub, GitLab, Kubernetes) o un proveedor SAML. El **mapeo de atributos** copia las afirmaciones del token externo a atributos de Google, y una **condición de atributo** limita qué identidades externas se aceptan, como solo un repositorio y una rama concretos de GitHub. La identidad federada recibe después roles directamente sobre los recursos, o suplanta a una cuenta de servicio.

### Workload Identity Federation para GKE

Dentro de GKE, la misma idea permite que una cuenta de servicio de Kubernetes represente a un principal de IAM. Los Pods obtienen acceso a las API de Google sin archivos de clave. Los roles de IAM se conceden a un identificador de principal que nombra el proyecto, el namespace y la cuenta de servicio de Kubernetes. Los clústeres Autopilot lo tienen habilitado; en los clústeres Standard lo habilita en el clúster y en los pools de nodos.

### Workforce Identity Federation

A diferencia de lo anterior, **Workforce Identity Federation** permite que personas de un IdP externo, como Microsoft Entra ID u Okta, inicien sesión en Google Cloud sin cuentas de Google. Mencionarlo aquí mantiene separados los dos nombres: la federación de cargas de trabajo es para máquinas, la federación de personal es para personas.

### Comprobar qué identidad usa una carga de trabajo

Cuando una carga de trabajo recibe "permission denied", primero confirma con qué identidad se ejecuta. En Compute Engine, los detalles de la instancia muestran la cuenta de servicio asociada; en Cloud Run, los ajustes de la revisión del servicio la muestran; en GKE con Workload Identity Federation, revisa la asignación de la cuenta de servicio de Kubernetes. Después usa Policy Troubleshooter para ese principal y ese permiso. Muchas incidencias de acceso vienen de una carga que usa una identidad predeterminada en lugar de la prevista.

## Cómo funciona en la práctica

Ejecute Terraform como cuenta de despliegue mediante suplantación, sin clave:

```bash
gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --member="group:platform-engineers@retail.example" \
  --role="roles/iam.serviceAccountTokenCreator"

gcloud auth application-default login
export GOOGLE_IMPERSONATE_SERVICE_ACCOUNT=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
terraform plan
```

O por comando: `gcloud storage ls --impersonate-service-account=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com`.

Configure la federación para GitHub Actions. Cree el pool y el proveedor, restrínjalo a un único repositorio y permita que esa identidad suplante a la cuenta de despliegue:

```bash
gcloud iam workload-identity-pools create github-pool --location=global --display-name="GitHub"

gcloud iam workload-identity-pools providers create-oidc github-provider \
  --location=global --workload-identity-pool=github-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository=='retail/infra'"

gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/attribute.repository/retail/infra"
```

El flujo de trabajo se autentica entonces con el nombre del proveedor y la cuenta de servicio, sin ningún secreto guardado:

```yaml
permissions:
  id-token: write
  contents: read
steps:
  - uses: google-github-actions/auth@v2
    with:
      workload_identity_provider: projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/providers/github-provider
      service_account: tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
```

Conceda a una carga de trabajo de AWS acceso de lectura a un bucket creando un proveedor de AWS en un pool y una vinculación que permita que el rol de AWS correspondiente suplante a una cuenta de servicio lectora. Genere el archivo de configuración de credenciales para el cliente:

```bash
gcloud iam workload-identity-pools create-cred-config \
  projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/aws-pool/providers/aws-provider \
  --service-account=reader@ecom-data-dev-4823.iam.gserviceaccount.com \
  --aws --output-file=aws-wif-config.json
```

El archivo no contiene ningún secreto, solo instrucciones sobre cómo intercambiar la credencial de AWS. Para los Pods de GKE, conceda un rol directamente a la identidad de Kubernetes:

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --role="roles/storage.objectViewer" \
  --member="principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/ecom-web-prod-4821.svc.id.goog/subject/ns/shop/sa/catalog"
```

Por último, elimina la clave antigua y bloquea las nuevas con la política de organización de la lección 4.2.

### Elegir el método

| Situación | Método |
|---|---|
| Una persona necesita más permisos durante poco tiempo | Suplantación |
| CI/CD en GitHub, GitLab, Azure, AWS | Workload Identity Federation |
| Pod en GKE | Workload Identity Federation for GKE |
| Personas de otro IdP | Workforce Identity Federation |
| Herramienta heredada que solo acepta una clave | Último recurso, de corta duración y monitorizada |

Registre en el ticket la identidad que encontró y el permiso que faltaba, para que la solución pueda repetirse en otros entornos como staging y producción.

Después cierra el ticket con la solución.

## Errores comunes

- **Federación sin condición de atributo.** Cualquier repositorio del mismo emisor podría pedir tokens. Restringe por repositorio, rama o sujeto.
- **Dar Token Creator a todo el mundo.** Equivale a los permisos de la cuenta de servicio. Conceda de forma estrecha.
- **Confundir los roles.** `serviceAccountUser` es para asociar o ejecutar como; `serviceAccountTokenCreator` es para suplantar.
- **Dejar activa la clave antigua tras la migración.** Elimínela y confirme que nadie la usa.
- **Usar el nombre del pool en lugar del número de proyecto.** Los identificadores de principal usan el número de proyecto.
- **Tiempo de vida largo de los tokens federados.** Mantenga los valores predeterminados y sesiones cortas.

## Enfoque del examen

- Sustituya las claves de cuentas de servicio por suplantación o federación.
- Conoce el rol necesario para suplantar y el rol necesario para asociar.
- Configure Workload Identity Federation con una condición de atributo.
- Elija la federación de personal o de cargas de trabajo según quién o qué se autentica.
- Use Workload Identity Federation de GKE para los Pods.

## Resumen

- Las claves son secretos de larga duración; los tokens de corta duración son más seguros.
- La suplantación usa Token Creator y deja un rastro de auditoría de quien realmente llama.
- Workload Identity Federation intercambia credenciales externas por tokens de Google.
- Las condiciones de atributo limitan quién puede usar un proveedor de federación.
- Los Pods de GKE pueden autenticarse con identidades de Kubernetes y sin archivos de clave.
- Elimine las claves antiguas y evite las nuevas con la política de organización.
