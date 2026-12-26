---
id: cissp-l-5.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.3
lang: es
title: Identidad federada con un servicio de terceros
summary: Cómo funciona la federación entre un proveedor de identidad y una parte que confía, en qué se diferencian SAML, OAuth 2.0 y OpenID Connect,
  los modelos de despliegue local, en la nube e híbrido, el aprovisionamiento con SCIM y los riesgos que hay que gestionar.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/c/4/final
  title: SP 800-63C-4, Federation and Assertions (NIST)
  checked: 2026-11-25
  expect:
  - federation
- url: https://csrc.nist.gov/glossary/term/security_assertion_markup_language
  title: Security Assertion Markup Language (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - assertion
- url: https://datatracker.ietf.org/doc/html/rfc6749
  title: RFC 6749, The OAuth 2.0 Authorization Framework (IETF)
  checked: 2026-11-25
  expect:
  - oauth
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
Una empresa manufacturera traslada su sistema de RR. HH. a un proveedor SaaS. El proveedor ofrece por defecto nombres de usuario y contraseñas locales. A la directora de RR. HH. le gusta la idea porque "funciona desde el primer día". El CISO no está de acuerdo: 4.000 empleados tendrían otra contraseña más, el SaaS no vería la MFA del proveedor de identidad corporativo y, cuando alguien se fuera, su cuenta del SaaS de RR. HH. seguiría activa hasta que alguien se acordara de borrarla. El documento de decisión tiene que explicar la federación, elegir el protocolo adecuado y describir cómo se crearán y eliminarán las cuentas de forma automática.
:::

## Lo que necesita saber
### Qué es la federación

La **identidad federada** es una relación de confianza entre organizaciones o sistemas. Una parte, el **proveedor de identidad (IdP)**, autentica al usuario. La otra parte, el **proveedor de servicios (SP)** o **parte que confía (RP)**, acepta una declaración del IdP, llamada **aserción** o token, en lugar de autenticar ella misma al usuario. NIST SP 800-63C-4 describe la federación y las aserciones, incluidos los **niveles de garantía de federación (FAL)**, que crecen a medida que se protege mejor la aserción.

Ventajas: un único conjunto de credenciales, la MFA del IdP se aplica en todas partes, y desactivar la cuenta en el IdP bloquea los nuevos inicios de sesión en todos los servicios federados. Costes: la dependencia del IdP y una configuración cuidadosa de la confianza.

### La relación de confianza

Antes de que cualquier usuario inicie sesión, el IdP y el SP intercambian **metadatos**: identificadores de entidad, puntos de conexión y certificados de firma. El SP solo aceptará aserciones firmadas con la clave del IdP. Cuando un certificado caduca o se rota, ambas partes deben actualizarse, o los inicios de sesión fallan.

### SAML 2.0

El **Security Assertion Markup Language** usa aserciones XML firmadas por el IdP. En el flujo habitual del navegador, el usuario va al SP, es redirigido al IdP, inicia sesión y vuelve con una aserción firmada que el SP valida. SAML está muy extendido en aplicaciones web empresariales y SaaS. Es un estándar maduro, pero menos adecuado para apps móviles y API.

### OAuth 2.0

**OAuth 2.0** (RFC 6749) es un marco de **autorización**. Permite que una aplicación cliente obtenga un **token de acceso** para llamar a una API en nombre de un propietario de recursos, sin recibir la contraseña de ese propietario. Los roles son el propietario del recurso, el cliente, el servidor de autorización y el servidor de recursos. Los **scopes** limitan lo que permite un token. Por sí solo, OAuth no indica al cliente quién es el usuario; usarlo como mecanismo de inicio de sesión sin una capa de identidad lleva a errores de seguridad.

### OpenID Connect

**OpenID Connect (OIDC)** añade una capa de identidad a OAuth 2.0. El servidor de autorización, que actúa como proveedor OpenID, emite un **token de ID** que indica quién es el usuario y cómo se autenticó. OIDC es habitual en aplicaciones web, móviles y en la nube modernas.

| Protocolo | Finalidad principal | Formato del token | Uso típico |
|---|---|---|---|
| SAML 2.0 | Autenticación e intercambio de atributos (SSO) | Aserción XML firmada | SSO empresarial web hacia SaaS |
| OAuth 2.0 | Autorización delegada para API | Token de acceso (el formato no lo fija el marco) | Apps que llaman a API en nombre de un usuario |
| OpenID Connect | Autenticación sobre OAuth 2.0 | Token de ID (JWT) más token de acceso | Inicio de sesión web y móvil moderno |

### Modelos de despliegue

- **Local**: el IdP funciona en el centro de datos de la organización, a menudo vinculado al directorio interno, y federa hacia fuera con los servicios en la nube.
- **Nube**: el IdP es un servicio de identidad en la nube; el directorio y la federación se gestionan como servicio.
- **Híbrido**: el directorio interno se sincroniza con un IdP en la nube, o ambos funcionan en paralelo durante la migración. El modelo híbrido es habitual y exige un control cuidadoso del enlace de sincronización, porque conecta dos dominios de confianza.

### Aprovisionamiento con SCIM

La federación gestiona el inicio de sesión, pero muchas aplicaciones SaaS siguen necesitando un registro de cuenta. **SCIM** (System for Cross-domain Identity Management) automatiza la creación, las actualizaciones y la desactivación de cuentas desde el IdP hacia el SaaS. El **aprovisionamiento just-in-time** crea la cuenta en el primer inicio de sesión a partir de los atributos de la aserción, pero normalmente no puede eliminarla después. SCIM cierra esa brecha.

### Riesgos

- Un IdP comprometido abre todos los servicios conectados; protéjalo con MFA resistente al phishing para los administradores, monitorización y un control de cambios estricto.
- Los tokens robados o las cookies de sesión pueden reutilizarse; use tokens de vida corta y vincúlelos cuando el servicio lo permita.
- Una confianza mal configurada, como aceptar aserciones sin firma o con una audiencia incorrecta, permite a los atacantes falsificar inicios de sesión.
- Phishing de consentimiento en OAuth: los usuarios conceden a una app maliciosa scopes amplios; restringe qué apps pueden aprobar los usuarios.

### Elegir entre SAML y OIDC

Cuando un proveedor admite ambos, la elección suele depender del tipo de aplicación. Las aplicaciones empresariales basadas en navegador funcionan bien con cualquiera de los dos, y SAML suele ser la opción por defecto en productos SaaS más antiguos. Las apps móviles, las aplicaciones de una sola página y los servicios que también llaman a API encajan mejor con OIDC, porque el mismo servidor de autorización emite tokens de ID para el inicio de sesión y tokens de acceso para las llamadas a la API. Con cualquier protocolo, las comprobaciones de seguridad son las mismas: tokens firmados, una audiencia correcta, vidas cortas y un proveedor de identidad protegido.

## Cómo funciona en la práctica

### La decisión sobre el SaaS de RR. HH.

```text
Protocolo:    SAML 2.0 (el proveedor lo admite; OIDC no está disponible en este producto)
IdP:          IdP corporativo en la nube con MFA resistente al phishing
Atributos:    ID de empleado, correo, departamento (no más de lo que necesita el SaaS)
Aprovisionamiento: SCIM desde el IdP; contraseñas locales del SaaS de RR. HH. desactivadas
Bajas:        cuenta desactivada en el IdP -> SCIM desactiva la cuenta del SaaS en minutos
Emergencia:   un administrador local de acceso de emergencia (break-glass) en el SaaS,
              contraseña en el gestor de contraseñas, alerta cada vez que se use
Revisión:     seguimiento de la caducidad del certificado de firma; revisión anual de
              la configuración de confianza
```

### Un inicio de sesión paso a paso

1. Una persona empleada abre la URL del SaaS de RR. HH.
2. El SaaS redirige el navegador al IdP corporativo con una petición SAML.
3. El IdP autentica a la persona con MFA y aplica las reglas de acceso condicional.
4. El IdP devuelve una aserción firmada para la audiencia del SaaS de RR. HH.
5. El SaaS valida la firma, la audiencia y la hora, y después inicia una sesión.

:::predict Un proveedor de SaaS cambia su integración SAML después de actualizar el producto, y el primer inicio de sesión de prueba presenta una aserción firmada para la audiencia de otra aplicación. ¿Debe el servicio aceptar la aserción?
No. El servicio debe rechazarla porque la audiencia no identifica a esta aplicación SaaS, aunque la aserción tenga una firma válida. La persona responsable de la aplicación debe pausar el despliegue, comparar los identificadores de entidad configurados con los valores de integración documentados por el proveedor y probar con una cuenta sin permisos administrativos. Verifique la validación de la firma, el emisor, la audiencia, el destino, las marcas de tiempo y el identificador de sujeto previsto antes de habilitar el cambio para el personal. Confirme que la aserción incluya solo los atributos que la aplicación necesita. Una prueba que simplemente llega a una página de inicio no basta si no comprueba la identidad y el resultado del acceso. Mantenga disponible la configuración anterior para una reversión controlada y registre quién aprobó el cambio. Después del despliegue, revise los fallos de inicio de sesión y la creación inesperada de cuentas. La federación delega la autenticación en el proveedor de identidad, pero la aplicación que confía en él todavía debe validar correctamente la aserción y aplicar sus propias reglas de autorización.
:::

```oca-lab
{
  "id": "cissp-5-3-fed-branch-v1",
  "type": "branch",
  "title": "Revisar un cambio de federación",
  "start": "audience",
  "nodes": {
    "audience": {
      "prompt": "Después de una actualización, una aserción SAML firmada identifica a otra audiencia SaaS. ¿Qué debería hacer la persona responsable de la aplicación?",
      "choices": [
        {
          "label": "Rechazar la aserción y verificar la audiencia configurada antes del despliegue.",
          "verdict": "best",
          "outcome": "Se bloquea el inicio de sesión con audiencia discrepante mientras se valida.",
          "explain": "Una firma válida no hace aceptable una aserción destinada a otro servicio.",
          "next": "attributes"
        },
        {
          "label": "Aceptarla porque la firma es válida.",
          "verdict": "avoid",
          "outcome": "El servicio podría aceptar una aserción destinada a otra audiencia.",
          "explain": "La validación de la firma y la de la audiencia cumplen funciones distintas."
        }
      ]
    },
    "attributes": {
      "prompt": "Se corrige la audiencia. La aserción también incluye campos de nómina y domicilio que el SaaS no utiliza. ¿Cuál es la siguiente medida de revisión?",
      "choices": [
        {
          "label": "Quitar los atributos innecesarios y probar el inicio de sesión con una cuenta de pocos privilegios.",
          "verdict": "best",
          "outcome": "La integración usa menos datos y confirma el resultado de acceso previsto.",
          "explain": "Una prueba controlada comprueba tanto la correspondencia de identidad como la minimización de datos."
        },
        {
          "label": "Conservar los campos adicionales por si hacen falta para funciones futuras.",
          "verdict": "avoid",
          "outcome": "Los datos personales innecesarios siguen cruzando el límite de confianza.",
          "explain": "Los atributos deben limitarse a las necesidades documentadas de la aplicación."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar OAuth solo como autenticación.** OAuth sirve para la autorización; para el inicio de sesión usa OIDC.
- **Federar el inicio de sesión sin desaprovisionar.** Sin SCIM u otro proceso, las cuentas siguen activas en el SaaS.
- **Dejar activas las contraseñas locales tras la federación.** Los usuarios y los atacantes se saltan el IdP.
- **Enviar demasiados atributos.** Comparte solo lo que necesita el servicio.
- **Olvidar la rotación de certificados.** Los certificados de firma caducados rompen el inicio de sesión para todos.
- **Proteger poco el IdP.** Se convierte en la llave de todos los servicios conectados.
:::

:::exam-lens Enfoque del examen
- Explique los papeles del proveedor de identidad y de la parte que confía en la federación.
- Compare SAML, OAuth 2.0 y OpenID Connect y elija uno para un escenario.
- Describa los modelos de federación local, en la nube e híbrido.
- Explique cómo el aprovisionamiento SCIM complementa el inicio de sesión federado.
- Identifique los riesgos de la federación y sus controles.
:::

## Resumen

- La federación permite a una parte que confía aceptar la aserción firmada de un proveedor de identidad.
- SAML es un SSO empresarial basado en XML; OAuth 2.0 delega la autorización; OIDC añade la autenticación.
- La federación puede ser local, en la nube o híbrida; el modelo híbrido vincula dos dominios de confianza.
- SCIM automatiza la creación y la eliminación de cuentas en el servicio.
- Desactive las contraseñas locales y mantenga una cuenta de emergencia monitorizada.
- Proteja el IdP y sus claves de firma como activos críticos.
