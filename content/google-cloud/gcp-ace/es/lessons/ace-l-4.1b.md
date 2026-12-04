---
id: ace-l-4.1b
exam: gcp-ace
lang: es
title: "Condiciones de IAM, políticas de denegación, auditoría y controles a nivel de organización"
summary: "Añada condiciones y límites de tiempo, bloquea permisos con políticas de denegación, audita los cambios de acceso y use la política de organización y VPC Service Controls como barreras adicionales."
---

## Escenario

Una consultora necesita acceso a los registros de producción durante exactamente dos semanas. El equipo de seguridad quiere garantizar que nadie, ni siquiera un Propietario de proyecto, pueda borrar el bucket central de auditoría. Un grupo de soporte solo debe poder reiniciar las VM que llevan la etiqueta `tier=web`. Tras una concesión equivocada el mes pasado, también necesita una forma de ver todos los cambios de IAM de los últimos 30 días. Use condiciones, políticas de denegación y registros de auditoría.

## Lo que necesita saber
### Condiciones de IAM

Una **condición de IAM** es una expresión asociada a una vinculación de rol. El rol se aplica solo cuando la condición se evalúa como verdadera. Las expresiones usan el Common Expression Language (CEL) y pueden comprobar:

| Atributo | Ejemplo de uso |
|---|---|
| `request.time` | Acceso que empieza o caduca en una fecha, o solo en horario laboral |
| `resource.name` | Limitar a recursos con un prefijo de nombre |
| `resource.type` | Limitar a un tipo de recurso |
| `resource.service` | Limitar a un servicio |
| Etiquetas de recurso (tags) | Limitar a recursos que llevan una etiqueta dada (`resource.matchTag`) |

Las condiciones se admiten en muchos servicios y tipos de rol, pero no en todos. Los roles básicos no admiten condiciones en todos los recursos. La versión de la política debe ser 3 para llevar condiciones, algo que los comandos de gcloud establecen automáticamente cuando añada vinculaciones condicionales.

### Etiquetas (tags) y labels

Los **labels** son metadatos clave-valor que sirven para filtrar e informar de costes. **No** son una frontera de seguridad y no se pueden usar en condiciones de IAM. Los **tags** son recursos separados que se asocian a la jerarquía de la organización, las carpetas o los proyectos. Los tags participan en las condiciones de IAM y en las políticas de organización, por eso son la herramienta adecuada para "solo VM etiquetadas como web". Use tags para el control de acceso y labels para el coste y la organización.

### Políticas de denegación

Una **política de denegación de IAM** enumera permisos que los principales no pueden usar, sea lo que sea lo que digan las políticas de permiso. La denegación se evalúa **antes** que el permiso, así que una denegación gana. Puede acotar una regla de denegación con condiciones y añadir **excepciones** para principales concretos. Las políticas de denegación se asocian a organizaciones, carpetas y proyectos, y se gestionan con `gcloud iam policies`. Úselas como barreras: bloquear el borrado de buckets de auditoría, bloquear la desactivación de servicios de seguridad, o bloquear la creación de recursos expuestos al exterior salvo para un grupo de emergencia. Las políticas de límites de acceso de principales añaden otra capa al limitar a qué recursos puede acceder nunca un conjunto de principales.

### Evaluar el acceso

Para una petición, IAM comprueba, en orden: la política de organización (para reglas de configuración), las políticas de denegación, los límites de acceso de principales y las políticas de permiso con sus condiciones. El acceso se concede solo si ninguna denegación coincide y sí coincide un permiso. La regla mental es **primero denegar, después permitir**.

### Auditar IAM

Los **registros de auditoría de Actividad de administración** registran cada cambio de política (`SetIamPolicy`) con el autor, la hora y la política antigua y nueva. Los registros de Data Access, si están activos, registran lecturas de datos de IAM. Use alertas basadas en registros para los cambios sensibles, como nuevas concesiones de Propietario o la creación de claves de cuentas de servicio. **Policy Analyzer** busca quién tiene acceso a qué, incluido el acceso heredado y la pertenencia a grupos. **Security Command Center** puede marcar permisos de IAM demasiado amplios.

### Revisar el acceso con regularidad

Las condiciones y las políticas de denegación son potentes, así que revíselas como cualquier otro acceso. Las herramientas de Policy Intelligence, como el recomendador de IAM, sugieren quitar roles que los principales no han usado, y Policy Troubleshooter explica por qué un principal tiene o no tiene un permiso. Programe una revisión trimestral de los roles de alto privilegio y de cada política de denegación, y registre los cambios en el registro de cambios.

## Cómo funciona en la práctica

Conceda a la consultora acceso de visualización de registros durante dos semanas. La condición hace que la vinculación caduque automáticamente:

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="user:consultant@partner.example" --role="roles/logging.viewer" \
  --condition='expression=request.time < timestamp("2026-12-07T00:00:00Z"),title=consultant-until-dec7,description=Temporary access for audit support'
```

Limite el grupo de soporte a las VM con la etiqueta `tier=web`. Primero la clave y el valor de la etiqueta existen en la organización, y después la vinculación usa una condición:

```bash
gcloud resource-manager tags keys create tier --parent=organizations/ORG_ID
gcloud resource-manager tags values create web --parent=ORG_ID/tier

gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="group:support@retail.example" --role="roles/compute.instanceAdmin.v1" \
  --condition='expression=resource.matchTag("ORG_ID/tier","web"),title=web-vms-only'
```

Cree una política de denegación que impida a todos salvo al grupo de seguridad borrar buckets cuyo nombre empiece por `retail-audit-`:

```bash
cat > deny-audit.json <<'EOF'
{
  "displayName": "Protect audit buckets",
  "rules": [{
    "denyRule": {
      "deniedPrincipals": ["principalSet://goog/public:all"],
      "exceptionPrincipals": ["principalSet://goog/group/security-admins@retail.example"],
      "deniedPermissions": ["storage.googleapis.com/buckets.delete"],
      "denialCondition": {
        "expression": "resource.matchTag('ORG_ID/protect','audit')",
        "title": "audit buckets"
      }
    }
  }]
}
EOF
gcloud iam policies create protect-audit --attachment-point=cloudresourcemanager.googleapis.com/organizations/ORG_ID \
  --kind=denypolicies --policy-file=deny-audit.json
```

Las cadenas exactas de principal y de permiso siguen la documentación de políticas de denegación, así que comprueba en la referencia de permisos de IAM el nombre correcto del permiso antes de aplicarla.

Revise todos los cambios de IAM de los últimos 30 días:

```bash
gcloud logging read 'protoPayload.methodName="SetIamPolicy" AND timestamp>="2026-10-24T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=50 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Pregunte a Policy Analyzer quién puede borrar el bucket de auditoría:

```bash
gcloud asset analyze-iam-policy --organization=ORG_ID \
  --full-resource-name=//storage.googleapis.com/projects/_/buckets/retail-audit-archive \
  --permissions=storage.buckets.delete
```

### Superponer los controles

| Capa | Pregunta que responde |
|---|---|
| Política de permiso con condiciones | Quién puede hacer qué, cuándo y sobre qué recursos |
| Política de denegación | Qué está prohibido pase lo que pase |
| Política de organización | Qué configuraciones pueden existir |
| VPC Service Controls | Desde qué perímetro pueden salir los datos |
| Registros de auditoría | Qué ha ocurrido realmente |

VPC Service Controls (una lección del curso PCA) crea un **perímetro** alrededor de servicios como BigQuery y Cloud Storage para que los datos no puedan copiarse a proyectos fuera de él, incluso para usuarios con IAM válido.

## Errores comunes

- **Usar etiquetas de labels en las condiciones de IAM.** No se admiten. Use tags.
- **Olvidar que la denegación anula el permiso.** Una excepción debe enumerarse de forma explícita.
- **Condiciones en servicios no compatibles.** La vinculación fallará o no se aplicará como espera. Compruebe los tipos de recurso admitidos.
- **Acceso temporal sin caducidad.** Se convierte en permanente por descuido. Use `request.time`.
- **Sin alerta sobre `SetIamPolicy`.** Las concesiones peligrosas pasan desapercibidas.
- **Bloquearse a usted mismo con una denegación demasiado amplia.** Mantenga una excepción de emergencia y pruebe con un alcance pequeño.

## Enfoque del examen

- Añada una condición limitada en tiempo o por recurso a una vinculación de rol.
- Explique denegar primero, después permitir, y cuándo las políticas de denegación son la herramienta adecuada.
- Distingue los tags (seguridad) de los labels (organización y coste).
- Audite los cambios de IAM con los registros de Actividad de administración y Policy Analyzer.
- Superpone la política de organización y los perímetros sobre IAM.

## Resumen

- Las condiciones acotan un rol por tiempo, nombre de recurso, tipo o etiqueta (tag).
- Las políticas de denegación anulan el permiso y aplican barreras con excepciones.
- Los tags pueden controlar el acceso; los labels no.
- Los registros de Actividad de administración registran cada cambio de IAM y pueden alimentar alertas.
- Policy Analyzer muestra el acceso efectivo en toda la jerarquía.
- Combine IAM con la política de organización y los perímetros para una defensa en profundidad.
