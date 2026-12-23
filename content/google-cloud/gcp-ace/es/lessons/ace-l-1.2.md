---
id: ace-l-1.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.2]
lang: es
title: "Cuentas de facturación y vinculación de proyectos"
summary: "Entienda las cuentas de facturación, los perfiles de pago, los roles necesarios para vincular proyectos y cómo se asignan los costes a los proyectos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/billing/docs/concepts
    title: "Billing concepts (Google Cloud)"
    checked: 2026-11-23
    expect: ["billing account", "payments profile"]
  - url: https://cloud.google.com/billing/docs/how-to/modify-project
    title: "Enable, disable, or change billing for a project (Google Cloud)"
    checked: 2026-11-23
    expect: ["billing account"]
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Finanzas pregunta por qué un proyecto nuevo no puede crear ninguna VM: la consola indica que la facturación no está habilitada. En la misma reunión quieren saber qué departamento causó el pico del mes pasado y quién puede mover proyectos entre sus dos cuentas de facturación. Tiene que explicar cómo se relacionan las cuentas de facturación con los proyectos y quién puede cambiar esa relación.
:::

## Tipos de cuenta de facturación y vínculos
### Cuenta de facturación y perfil de pago

Una **cuenta de Cloud Billing** guarda el método de pago y recibe los cargos de los proyectos vinculados a ella. Es un recurso propio, no un proyecto. Está conectada a un **perfil de pago**, que almacena el nombre legal, la dirección y los instrumentos de pago. Un perfil de pago puede servir a varias cuentas de facturación, y una cuenta de facturación puede pagar muchos proyectos.

Para la mayoría de las personas hay dos tipos de cuenta de facturación. Una cuenta **de autoservicio** paga con tarjeta o débito directo y se factura automáticamente. Una cuenta **facturada** se paga mediante factura y se configura con el equipo comercial. El examen no suele pedirle que elija una en un escenario; le pregunta cómo funcionan los roles y los vínculos.

### Un proyecto, una cuenta de facturación

Un proyecto está vinculado a **como máximo una** cuenta de facturación a la vez, y una cuenta de facturación puede tener muchos proyectos. Sin vínculo (o con una cuenta cerrada), el proyecto puede seguir existiendo, pero los servicios de pago dejan de funcionar. Los recursos del nivel gratuito y el crédito de prueba gratuita también necesitan que el vínculo esté activo. Si la cuenta de facturación se cierra o se suspende, los proyectos vinculados a ella dejan de poder usar recursos de pago, y un recurso puede apagarse tras un periodo de gracia.

Puede cambiar el vínculo en cualquier momento, pero la persona que lo hace necesita permisos en ambos lados: permiso para cambiar la facturación del proyecto y permiso para vincular proyectos en la cuenta de facturación.

### Roles de facturación

| Rol | Ámbito | Permite |
|---|---|---|
| Billing Account Administrator (`roles/billing.admin`) | Cuenta de facturación | Gestionar todo, incluido IAM de la cuenta |
| Billing Account User (`roles/billing.user`) | Cuenta de facturación | Vincular proyectos a la cuenta |
| Billing Account Viewer (`roles/billing.viewer`) | Cuenta de facturación | Ver costes y uso |
| Project Billing Manager (`roles/billing.projectManager`) | Proyecto u organización | Vincular y desvincular la cuenta de facturación del proyecto |
| Billing Account Creator (`roles/billing.creator`) | Organización | Crear cuentas de facturación |

El dato clave para el examen: para asociar un proyecto a una cuenta de facturación necesita un rol con el permiso adecuado sobre el proyecto (como Project Billing Manager o Propietario) **y** Billing Account User o Administrator sobre la cuenta de facturación. Tener solo el rol de Propietario del proyecto no basta, porque el propietario del proyecto puede no ser de confianza para usar el método de pago de la empresa.

### Asignación de costes

Los cargos se registran a nombre del proyecto que usó el servicio y de la cuenta de facturación que pagó. Los informes se pueden agrupar por proyecto, servicio, SKU, ubicación y **etiquetas**. Las etiquetas son pares clave-valor que se asignan a los recursos, y pasan a los datos de facturación para que pueda repartir costes entre equipos dentro de un proyecto o entre varios.

## Vincular y auditar la facturación del proyecto

Resuelve la reunión con finanzas en cuatro pasos.

1. Mire qué cuenta de facturación usa un proyecto:

```bash
gcloud billing projects describe ecom-web-dev-4822
```

La salida muestra `billingAccountName` y `billingEnabled`. Si `billingEnabled` es false, el proyecto no tiene facturación activa.

2. Liste las cuentas de facturación que puede ver:

```bash
gcloud billing accounts list
```

3. Vincule el proyecto:

```bash
gcloud billing projects link ecom-web-dev-4822 --billing-account=0X0X0X-0X0X0X-0X0X0X
```

Una persona sin el rol Billing Account User en esa cuenta recibe un error de permiso que nombra `billing.resourceAssociations.create`. Conceder el rol sobre la cuenta de facturación lo soluciona:

```bash
gcloud billing accounts add-iam-policy-binding 0X0X0X-0X0X0X-0X0X0X \
  --member="group:platform-team@retail.example" --role="roles/billing.user"
```

4. Revise el coste por proyecto en los informes de la consola de Facturación o en los datos exportados (lección 1.2b).

En Terraform, un proyecto y su vínculo se declaran juntos:

```hcl
resource "google_project" "dev" {
  name            = "E-commerce web dev"
  project_id      = "ecom-web-dev-4822"
  folder_id       = var.dev_folder_id
  billing_account = var.billing_account_id
}
```

### Diseñar alrededor de la facturación

Algunas organizaciones usan una sola cuenta de facturación para toda la empresa, porque los informes de costes se consolidan y los descuentos por uso comprometido se comparten. Otras usan una por unidad de negocio cuando las facturas deben ser separadas o las paga una entidad legal distinta. Ambas opciones son válidas. Lo que importa para la administración es decidir quién tiene Billing Account User, y concederlo a un grupo controlado en lugar de a todo el que cree proyectos.

Cuando migre un proyecto entre cuentas de facturación, los recursos existentes siguen funcionando sin interrupción, y los cargos pasan a la nueva cuenta desde el momento del vínculo. El coste histórico se queda en la cuenta antigua.

### Un ejemplo de comprobación de permisos

Suponga que Dana es Project Owner de `ecom-web-dev-4822` y quiere pasarlo de la cuenta de facturación `retail-trial` a `retail-main`. Ejecuta el comando de vinculación y recibe un error de permiso. El error es correcto. Ser Owner del proyecto le da derecho a desvincularlo de `retail-trial`, pero nada en `retail-main` le permite asociar proyectos a esa cuenta. El administrador de la plataforma concede a su grupo `roles/billing.user` solo en `retail-main`, no en toda la organización, y entonces el comando funciona. Si Dana hubiera perdido el vínculo antiguo sin tener uno nuevo, el proyecto se habría quedado sin facturación y sus VM se habrían detenido tras el periodo de gracia. La secuencia segura es siempre: obtener el rol en la cuenta de destino, vincular a la cuenta de destino y después confirmar con `gcloud billing projects describe` que `billingEnabled` es true.

Las subcuentas, que usan los revendedores, existen pero quedan fuera del alcance de este examen. Lo que debe recordar es la forma: organización, cuenta de facturación y proyectos, con los roles de facturación concedidos sobre la cuenta de facturación y los roles a nivel de proyecto concedidos sobre el proyecto.

## Puntos críticos operativos

- **Suponer que Propietario del proyecto puede configurar la facturación.** Sin un rol de facturación en la cuenta, el vínculo falla.
- **Conceder Billing Account Administrator de forma amplia.** También controla IAM de la cuenta. Dé a la mayoría de las personas Billing Account User o Viewer.
- **Vincular un proyecto de prueba a una cuenta de la empresa por accidente.** Revise la cuenta del proyecto antes de crear recursos caros.
- **Esperar que el crédito de prueba gratuita lo cubra todo.** Tiene fecha de caducidad y un alcance de servicios. Lea las condiciones del crédito en la consola de facturación.
- **Cerrar una cuenta de facturación con proyectos todavía vinculados.** Esos proyectos pierden el acceso a servicios de pago. Muévalos antes.
- **No usar etiquetas.** Sin etiquetas, un proyecto único compartido por varios equipos no se puede repartir en los informes de costes.

:::predict Finanzas divide una cuenta de facturación en dos subcuentas para unidades de negocio distintas, pero conserva el mismo perfil de pagos principal. ¿Mover un proyecto existente a otra cuenta de facturación elimina las VM que están en ejecución?
No. Vincular el proyecto a una nueva cuenta de Cloud Billing activa cambia dónde se acumulan los cargos de uso futuro, pero no detiene las VM en ejecución ni elimina el almacenamiento. Solo deshabilitar la facturación por completo, o dejar el proyecto sin una cuenta de facturación activa, suspende los servicios facturables y puede provocar que se detengan.
:::

:::exam-lens Qué evalúa el examen
- Nombre los roles necesarios para vincular un proyecto a una cuenta de facturación y explique por qué intervienen dos permisos.
- Explique que un proyecto se vincula a una sola cuenta de facturación a la vez.
- Diagnostique "la facturación no está habilitada" como un vínculo que falta o que no está activo.
- Elija el rol de facturación de mínimo privilegio para el personal de finanzas, de plataforma y de auditoría.
- Use etiquetas y la estructura de proyectos para asignar costes.
:::
