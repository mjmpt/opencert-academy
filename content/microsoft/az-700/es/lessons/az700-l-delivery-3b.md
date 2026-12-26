---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: es
title: Asegurar los orígenes de Front Door con Private Link
summary: Use Private Link de Front Door Premium para los orígenes admitidos, complete la aprobación, verifique TLS y el estado de salud, y evite
  la omisión directa del origen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
El equipo de seguridad aprueba Front Door para un portal de clientes solo si la aplicación web no tiene una ruta de entrada pública. El nombre de host actual de App Service acepta solicitudes directas, lo que permitiría a quien llama omitir la directiva de Front Door. El equipo seleccionó Front Door Premium y le pide conectar el origen mediante Private Link y demostrar que la conexión privada está aprobada y que el nombre de host público no puede usarse para eludir el perímetro.
:::

## Lo que necesita saber

### Un origen privado cambia el límite de confianza

Un punto de conexión público de Front Door y un origen privado atienden lados distintos de la conexión. Los clientes siguen llegando a Front Door a través de su perímetro público. Front Door Premium establece una conexión privada con un origen admitido mediante Azure Private Link. El origen no necesita aceptar tráfico público arbitrario de la aplicación para que funcione la ruta de Front Door. Esto puede reducir la superficie de ataque expuesta y mantener el tráfico del origen en la red troncal de Microsoft, pero no sustituye la autenticación ni la autorización de la aplicación.

La integración del origen es un flujo de trabajo entre proveedor y consumidor. Front Door solicita una conexión de Private Link para el origen. El recurso de destino recibe una solicitud de conexión de punto de conexión privado que debe llegar al estado aprobado. Hasta que se completen la aprobación y el aprovisionamiento, la ruta puede informar errores de origen aunque la configuración del perfil y de la ruta parezca correcta. La aprobación es una decisión de seguridad explícita. El propietario del servicio debe verificar el perfil solicitante y el recurso antes de aceptar una solicitud inesperada.

La compatibilidad con Private Link depende del tipo de origen y de la disponibilidad regional. La configuración del grupo de orígenes identifica la ubicación de Private Link y los detalles del recurso de destino necesarios para la integración admitida. No copie una configuración de un tipo de recurso no relacionado. Confirme la documentación actual de Front Door para el destino exacto de App Service, Storage u otro destino admitido, así como sus restricciones regionales. Un punto de conexión privado conectado a un servicio en otro contexto no equivale automáticamente a la conexión de origen administrada de Front Door.

### Configure el origen de forma deliberada

Un origen de Front Door tiene un nombre de host de backend y un encabezado de host de origen. El nombre de host identifica dónde establece la conexión Front Door. El encabezado de host indica a la aplicación qué sitio o inquilino debe gestionar la solicitud. La validación del nombre del sujeto TLS comprueba que el certificado del origen coincida con el host esperado. Estos valores suelen coincidir, pero el enrutamiento personalizado de la aplicación puede requerir otro encabezado de host. Registre ambos valores en el plan de cambio y pruébelos con el propietario de la aplicación.

Al habilitar Private Link para un origen, seleccione el destino y la región admitidos, guarde la configuración y espere a que la solicitud de conexión correspondiente aparezca en el destino. Un administrador con los permisos necesarios sobre el recurso la revisa y la aprueba. Front Door aprovisiona entonces la ruta privada administrada. Considere la secuencia asíncrona. Guardar la configuración del origen no demuestra que la conexión esté aprobada, y una conexión aprobada no demuestra que la aplicación responda correctamente.

Los sondeos de estado del origen deben llegar al backend a través de la ruta de origen configurada. Un sondeo que use un encabezado de host o una ruta que la aplicación rechace puede marcar el origen como no saludable. En cambio, una respuesta genérica de una página predeterminada puede dar un falso positivo. Cree una ruta de preparación que devuelva deliberadamente un estado de éxito solo cuando la instancia pueda atender la carga de trabajo prevista. Si la aplicación tiene dependencias regionales, evite que el fallo de una dependencia regional marque como no saludables todos los orígenes, salvo que esa sea la señal de conmutación por error prevista.

### Proteja contra la omisión

Private Link protege la ruta de Front Door al origen, pero la configuración de acceso a la red pública del origen sigue formando parte del diseño. Para un origen de App Service, configure las restricciones de acceso o los controles de red admitidos para que quienes realizan solicitudes no puedan usar el nombre de host público de la aplicación como ruta alternativa. Valídelo con una solicitud desde una red ajena a Front Door. El resultado esperado debe ajustarse a la directiva, normalmente con una conexión directa denegada. No pruebe deshabilitando todo el acceso al origen antes de que se apruebe la conexión administrada de Front Door, ya que eso puede causar una interrupción falsa durante la configuración.

Mantenga claras las funciones de DNS. El DNS público del nombre de host del cliente apunta a Front Door. Es posible que el nombre de host de App Service siga resolviéndose públicamente aunque el acceso a la aplicación esté restringido. La resolución de nombres no concede acceso. La validación de seguridad debe probar tanto la resolución como el intento de conexión. Para un origen privado, valide el estado de salud de Front Door y el comportamiento de la aplicación a través del nombre de host del cliente, y luego pruebe el acceso directo al origen desde un cliente externo.

Use una implementación por etapas. Cree el perfil y el origen de Front Door en un entorno que no sea de producción, inicie y apruebe la conexión, verifique el estado de salud del origen y pruebe la ruta pública. Después, aplique las restricciones del origen y repita las pruebas positivas y negativas. Durante el cambio a producción, supervise la aprobación de la conexión, el estado de salud, el estado de TLS y los registros de la aplicación. Mantenga un plan de reversión que restablezca la ruta o la directiva anterior del origen sin dejar indefinidamente abierto un origen público amplio.

### Compare las opciones de protección del origen

| Requisito | Opción | Qué establece |
| --- | --- | --- |
| El origen puede seguir siendo público, pero debe aceptar solo tráfico de Front Door | Controles de restricción del origen admitido | Filtra solicitudes directas mediante el enfoque de Front Door documentado |
| El origen necesita una conexión de red privada desde Front Door | Origen de Private Link Premium | Usa una conexión privada aprobada para los tipos de origen admitidos |
| TLS del backend debe validar la identidad del servicio | Protocolo HTTPS del origen y validación del certificado | Protege y autentica el tramo hasta el origen |
| La aplicación tiene varias regiones | Grupo de orígenes con sondeos y prioridad o ponderación | Controla la elegibilidad según el estado de salud y la distribución o conmutación por error |
| La aplicación debe rechazar solicitudes directas | Controles de acceso a la red del origen más una prueba negativa | Impide que un nombre de host público omita el punto de entrada previsto |

## Cómo funciona en la práctica

Un ticket de cambio abarca `app-prod` en West Europe. La aplicación sirve `portal.contoso.example` a través de Front Door. El perfil de Front Door es Premium porque el requisito de seguridad especifica acceso privado al origen. El ingeniero crea un grupo de orígenes y configura el origen de App Service mediante el destino de Private Link documentado y una región de Private Link admitida. El ingeniero habilita HTTPS hacia el backend y registra el encabezado de host de origen que usa la aplicación.

El propietario del perfil guarda el origen. El propietario de App Service revisa la conexión de punto de conexión privado pendiente en el recurso de destino y confirma que la solicitud corresponde al perfil de Front Door y al entorno aprobados. El propietario la aprueba. El ingeniero de red espera a que se estabilicen el estado de la conexión y el aprovisionamiento del origen, y luego comprueba el estado de salud del grupo de orígenes. Si falla, el ingeniero compara el protocolo, la ruta y el encabezado de host configurados para el sondeo, así como su respuesta, con una prueba directa de preparación de la aplicación. No relaja las restricciones de acceso como primer paso de diagnóstico.

A continuación, el ingeniero configura la ruta del cliente y asocia el dominio personalizado validado. El registro DNS público dirige el tráfico del cliente a Front Door. Se requiere HTTPS desde el cliente hasta Front Door y desde Front Door hasta el origen. El ingeniero prueba la ruta normal y un intento deliberado de acceso directo al origen desde una red externa controlada. La solicitud directa debe denegarse, mientras que la solicitud a través de Front Door devuelve la página esperada y registra en los registros de la aplicación la solicitud reenviada.

Una pequeña matriz de solicitudes ayuda a evitar una aprobación ambigua:

```text
Prueba 1: https://portal.contoso.example/ a través de Front Door -> se espera 200
Prueba 2: nombre de host público de App Service desde un cliente externo -> se espera denegación
Prueba 3: sondeo de estado del origen de Front Door -> se espera que esté en buen estado
Prueba 4: solicitud HTTP al nombre de host del cliente -> se espera una redirección HTTPS
```

El informe de pruebas incluye la marca de tiempo, la red de origen, el nombre de host, el estado y el estado de salud de Front Door. Un código de estado por sí solo no basta si una página de error con la marca de la empresa oculta un fallo del origen. Compare los encabezados de respuesta y los registros de la aplicación. Si falla la prueba 1 y la prueba 3 indica un estado no saludable, investigue la conectividad del origen, la aprobación, la configuración del sondeo y TLS. Si la prueba 3 indica un estado saludable, pero la prueba 1 devuelve el sitio incorrecto, investigue el encabezado de host y la asociación del dominio de la ruta. Si la prueba 2 tiene éxito de forma inesperada, la restricción del origen está incompleta aunque la ruta principal del cliente funcione.

Durante una interrupción, compruebe si la conexión sigue aprobada y aprovisionada antes de volver a crear recursos. Volver a crear un origen puede generar otra conexión pendiente y dejar aprobaciones obsoletas. Mantenga la identidad del origen aprobado en el registro del cambio y use el estado de conexión del servicio como evidencia. Evite eliminar una conexión funcional durante la respuesta a un incidente, salvo que el plan de respuesta lo requiera.

:::predict La conexión de Private Link de Front Door está aprobada y la comprobación del origen está en buen estado, pero una prueba externa al nombre de host público de App Service sigue mostrando la página de la aplicación. ¿Está protegido el origen según lo previsto?
No. Que la ruta de Front Door esté en buen estado no demuestra que se haya bloqueado el acceso directo al origen. Revise las restricciones de acceso de App Service o los controles de red compatibles. Después, repita una solicitud válida mediante el nombre de host del cliente y una solicitud fallida desde una red externa. Conserve ambos resultados junto con el origen, la hora, el host y el estado del origen. Mantenga la autenticación de la aplicación, porque una ruta privada al origen no controla la autorización de los usuarios.
:::

:::warning Errores comunes
- Suponer que guardar la configuración del origen de Front Door significa que ya está conectado. Espere la aprobación de la conexión de destino y el estado de aprovisionamiento.
- Tratar Private Link como un firewall de aplicaciones. Mantenga los controles de identidad y autorización de la aplicación.
- Dejar abierta una ruta de origen público después de que funcione la ruta privada. Pruebe el acceso directo desde fuera de la ruta de Front Door.
- Confundir el nombre de host del origen, el nombre del certificado y el encabezado HTTP de host. Valide TLS y el enrutamiento de la aplicación por separado.
- Elegir una ruta de estado de salud que la aplicación no sirve con el encabezado de host real. Pruebe la solicitud del sondeo tal como está configurada.
- Usar una región o un tipo de origen sin comprobar la compatibilidad actual. Confirme la integración documentada antes de la ventana de cambio.
:::

:::exam-lens Enfoque del examen
- Reconocer Front Door Premium como el nivel pertinente para los escenarios de origen con Private Link admitidos.
- Seguir la secuencia asíncrona de solicitud, aprobación y aprovisionamiento de un origen privado.
- Diferenciar el nombre de host del origen, el encabezado de host, el comportamiento del sondeo y la validación del certificado TLS.
- Proteger el origen contra la omisión directa y conservar la ruta de Front Door.
- Diagnosticar orígenes no saludables comprobando la aprobación de la conexión, los sondeos de estado, la asociación de la ruta y TLS del backend.
:::

## Resumen

- Private Link de Front Door proporciona una ruta privada desde el perímetro hasta un origen admitido.
- El recurso de destino debe aprobar la conexión antes de que la ruta pueda depender de ella.
- La conectividad privada no sustituye la autenticación de la aplicación ni las restricciones de acceso al origen.
- Valide por separado el nombre de host del origen, el encabezado de host, el sondeo y la configuración de TLS.
- Pruebe la ruta esperada de Front Door y una solicitud no autorizada de acceso directo al origen.
