---
id: sap-l-1.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.3
lang: es
title: 'Integración de nube híbrida: conectividad, identidad y operaciones consistentes'
summary: VPN es rápida y usa internet; Direct Connect es privada y predecible. Un centro con transit gateway escala muchas VPC y sitios con tablas
  de rutas segmentadas. Los enlaces híbridos transportan tráfico; no conceden confianza por sí solos. Las personas se federan mediante Identity
  Center; las cargas usan roles. Cada carga necesita un comportamiento definido cuando el enlace falla.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
  title: What is Direct Connect (AWS)
  checked: 2026-12-10
  expect:
  - direct connect
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/what-is-vpn.html
  title: AWS Site-to-Site VPN (AWS)
  checked: 2026-12-10
  expect:
  - site-to-site vpn
- url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
  title: What is AWS Outposts (AWS)
  checked: 2026-12-10
  expect:
  - outposts
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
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
Un grupo manufacturero mantiene sistemas de control de fábrica en sus instalaciones porque necesitan operación local durante interrupciones de internet. Los sistemas financieros ya corren en AWS, y la empresa quiere que las aplicaciones de planta usen analítica en la nube sin mover el tráfico de control, que compartan una única experiencia de inicio de sesión y que apliquen la misma disciplina de registro y parcheo en ambos lados. Usted necesita un diseño híbrido con decisiones deliberadas de conectividad, identidad y operaciones.
:::

## Lo que necesita saber

### Elecciones de conectividad para enlaces híbridos

AWS Site-to-Site VPN conecta un router en instalaciones locales con un virtual private gateway o un transit gateway sobre internet público usando IPsec. Puede establecerse rápido y encaja en sitios de sucursal y rutas de respaldo, con rendimiento y latencia limitados por la conexión a internet. AWS Direct Connect ofrece una conexión física privada desde una instalación o un proveedor de colocation hacia AWS, con rendimiento y opciones de ancho de banda más predecibles a costa de tiempo de aprovisionamiento y cargos por puerto. El tráfico de Direct Connect no usa internet público, y un Direct Connect gateway puede extender una conexión a varias VPC en varias Regions. Muchos diseños usan Direct Connect como ruta principal estable y VPN como respaldo o para sitios que no justifican un circuito físico.

El enrutamiento decide cómo se comporta la red híbrida al crecer. Una sola VPC con un virtual private gateway basta para un sitio. Un transit gateway añade un centro que adjunta muchas VPC, conexiones VPN y Direct Connect gateways, con tablas de rutas que segmentan producción, desarrollo y servicios compartidos. BGP entre el router local y AWS propaga prefijos alcanzables y admite conmutación por fallo. El diseño de prefijos debe planificarse antes de construir enlaces híbridos, porque rangos CIDR solapados en instalaciones locales y en AWS bloquean diseños de peering y transit hasta renumerar todo. El examen trata conectividad, enrutamiento y planificación CIDR como una sola decisión de diseño, no como tres compras independientes.

### Identidad que funciona en ambos lados

Las personas necesitan una historia de identidad coherente. IAM Identity Center puede conectarse a un proveedor de identidad externo para que el personal inicie sesión en AWS con las mismas credenciales y MFA que usa en otros lugares, y los conjuntos de permisos asignan roles laborales a cuentas de AWS. La identidad de cargas es distinta: una aplicación local que llama AWS debe usar roles de IAM con credenciales temporales obtenidas mediante una ruta controlada, no una clave de acceso de larga duración copiada a un servidor de fábrica. Cuando Active Directory sigue siendo autoritativo en instalaciones locales, las opciones de integración de directorio como AWS Managed AD o la federación de identidad mantienen el significado de la pertenencia a grupos en AWS sin duplicar cada cuenta a mano.

Los límites de confianza necesitan diseño explícito. Un enlace híbrido es una ruta de red, no una concesión de confianza. Los security groups, las network ACL y las tablas de rutas solo deben permitir los flujos que el diseño pretende, por ejemplo historiales de planta que replican a S3 y personas operadoras que llegan a un jump host, negando el movimiento general este oeste entre sistemas de fábrica y cargas en la nube. La conectividad privada mediante VPC endpoints mantiene el tráfico de servicios fuera de la ruta de internet, y la resolución DNS para nombres híbridos necesita reglas de Route 53 Resolver para que las zonas alojadas privadas se resuelvan de forma consistente desde ambos lados. Identidad, segmentación de red y DNS son los tres controles que el examen espera en una respuesta híbrida, junto al propio enlace.

### Operaciones consistentes a través del límite

Las operaciones híbridas fallan cuando el lado nube es observable y el lado local es un punto ciego, o al contrario. CloudTrail, Config y CloudWatch cubren cuentas de AWS, mientras el entorno local necesita envío equivalente de registros, sincronización horaria e informes de parcheo hacia la misma vista operativa cuando sea posible. Systems Manager puede gestionar instancias híbridas mediante una activación híbrida, aplicando políticas de parcheo, recolección de inventario y runbooks de Automation con las mismas definiciones usadas en AWS. La gestión de configuración y infrastructure as code deben describir ambos lados donde la herramienta lo permita, para que la reconstrucción de un sitio siga plantillas revisadas en lugar de conocimiento tribal.

Las decisiones de ubicación siguen latencia, resiliencia y gravedad de datos. Los bucles de control que deben funcionar durante una interrupción WAN permanecen en instalaciones locales, posiblemente en racks de AWS Outposts que ejecutan servicios de AWS localmente bajo gestión de AWS. Analítica, cómputo en ráfaga y almacenamiento de respaldo pasan a la nube donde la elasticidad ayuda. Los datos que cambian con frecuencia y se leen localmente permanecen locales con replicación a la nube para durabilidad. El diseño registra para cada carga por qué se ubica donde se ubica, qué ocurre cuando el enlace falla y cómo se supervisa en ambos estados. Una arquitectura híbrida sin comportamiento ante fallo del enlace es solo un diagrama, no un diseño.

## Cómo funciona en la práctica

Parta del centro transit gateway y adjunte el sitio de fábrica con Direct Connect como principal y VPN como respaldo. El bloque de comandos crea el gateway y una conexión VPN site to site.

```bash
aws ec2 create-transit-gateway --description "hybrid-hub" --region us-east-1
aws ec2 create-vpn-connection \
  --type ipsec.1 \
  --customer-gateway-id cgw-0123456789abcdef0 \
  --vpn-gateway-id vgw-0123456789abcdef0 \
  --options StaticRoutesOnly=false
```

Paso 1: asigne rangos CIDR no solapados para redes locales y cada VPC de AWS, y regístrelos antes de cualquier peering o adjunto transit. Los rangos solapados son el error híbrido más caro de corregir después.

Paso 2: contrate Direct Connect para la planta principal mediante un proveedor de colocation o una ubicación de Direct Connect, y construya la Site-to-Site VPN como respaldo siempre disponible con BGP para que las rutas conmuten sin cambios manuales. Adjunte ambas al transit gateway en la cuenta de red y propague los prefijos locales solo a las tablas de rutas correctas.

Paso 3: conecte IAM Identity Center al proveedor de identidad corporativo y asigne conjuntos de permisos por cuenta. Los jump hosts de fábrica y las personas operadoras inician sesión mediante el mismo proveedor con MFA. Las cargas que deben llamar AWS desde instalaciones locales usan roles y credenciales de corta duración mediante la ruta aprobada.

Paso 4: envíe registros e inventario desde ambos lados a la cuenta central. Configure reenvío de Route 53 Resolver para dominios locales, pruebe la resolución de nombres desde un servidor de planta y desde una instancia en la nube, y ensaye un fallo del enlace retirando la ruta principal en una ventana de mantenimiento.

### Comparación

| Elección | Mejor encaje | Límite que debe recordar |
| --- | --- | --- |
| Site-to-Site VPN | Establecimiento rápido, sitios de sucursal, ruta de respaldo | Rendimiento limitado por la ruta de internet |
| Direct Connect | Volumen alto estable, rendimiento predecible | Tiempo de aprovisionamiento y coste de puerto físico |
| Centro transit gateway | Muchas VPC y sitios con enrutamiento segmentado | El diseño de tablas de rutas se vuelve la política de red |
| Outposts u operación local | Cargas que deben funcionar durante interrupciones WAN | Planificación de capacidad y subconjunto de servicios |
| Federación con Identity Center | Un único inicio de sesión para personas entre cuentas | Los conjuntos de permisos aún necesitan diseño de mínimo privilegio |

### Revisión resuelta: demostrar el límite híbrido antes de trasladar cargas de trabajo

El requisito de la fábrica es mantener la continuidad local durante una interrupción de la WAN, así que no diseñes como si todas las funciones de la planta pudieran depender de la conectividad con AWS. Primero inventaría los rangos CIDR de la planta y la VPC, incluidos los rangos futuros reservados, y confirma que no se superpongan. Después decide qué tráfico puede cruzar el límite: las exportaciones de análisis y las solicitudes de aplicación aprobadas pueden usar la ruta híbrida, mientras que el tráfico de control permanece local. Una ruta principal de Direct Connect puede atender el tráfico continuo cuando su aprovisionamiento y costo sean adecuados. Una Site-to-Site VPN puede ofrecer una ruta de respaldo independiente; ensaya el comportamiento del enrutamiento en vez de darlo por sentado. Valida la resolución de nombres en ambas direcciones para los dominios que usan realmente las aplicaciones. La federación debe ofrecer a las personas una vía central de inicio de sesión con conjuntos de permisos limitados por función, mientras que los servicios locales que deban seguir funcionando sin conexión conservan un procedimiento operativo local documentado. Por último, envía los registros de red, identidad, inventario y aplicaciones a la vista operativa central acordada y ensaya la pérdida del enlace. La evidencia debe demostrar que el servicio de control de la planta sigue disponible localmente, que el análisis en la nube se reanuda al restablecerse el enlace y que los operadores pueden identificar la interrupción sin ampliar el acceso como solución provisional.

:::predict Dos rangos CIDR de la planta se superponen con un rango VPC planificado, y el sistema de control de la fábrica debe seguir funcionando cuando la WAN no esté disponible. ¿Qué debe resolver primero la revisión de arquitectura?
Resuelve la superposición de direcciones antes de crear conexiones entre redes o rutas de tránsito, y mantén local la carga de trabajo de control crítica durante interrupciones. Define un plan sin superposiciones; después, prueba la ruta de análisis aprobada por el enlace principal y su respaldo. Verifica también que la operación local continúe durante un ensayo real de pérdida del enlace.
:::

:::warning Errores comunes
- Construir enlaces híbridos antes de corregir solapes CIDR, y descubrir después que peering y adjuntos transit rechazan los rangos.
- Tratar el enlace privado como límite de confianza y permitir tráfico amplio de fábrica a nube por defecto.
- Copiar claves de acceso de larga duración a servidores locales en lugar de usar roles con credenciales temporales.
- Supervisar solo el lado AWS, así la primera señal de un problema del sitio es una alarma en la nube sin contexto local.
- Ubicar cargas de control sensibles a latencia en la nube sin comportamiento definido para una interrupción WAN.
:::

:::exam-lens Enfoque del examen
- Elija VPN por rapidez y respaldo, Direct Connect por ancho de banda estable y predecible, transit gateway por escala.
- Planifique rangos CIDR no solapados antes de conectar nada.
- Federe la identidad humana mediante Identity Center y dé a las cargas roles con credenciales temporales.
- Segmente el tráfico híbrido deliberadamente y resuelva el DNS híbrido de forma consistente.
- Opere ambos lados con registro, parcheo compartidos y un comportamiento ensayado ante fallo del enlace.
:::

## Resumen

- VPN es rápida y usa internet; Direct Connect es privada y predecible.
- Un centro con transit gateway escala muchas VPC y sitios con tablas de rutas segmentadas.
- Los enlaces híbridos transportan tráfico; no conceden confianza por sí solos.
- Las personas se federan mediante Identity Center; las cargas usan roles.
- Cada carga necesita un comportamiento definido cuando el enlace falla.
