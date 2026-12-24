---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: es
title: "Economía de la nube: costo fijo frente a variable, licencias y dimensionamiento"
summary: "Qué cambia en el presupuesto después de mudarse a AWS, qué costos desaparecen, cómo afectan las decisiones de licencias a la factura y por qué el dimensionamiento, la automatización y los servicios administrados ahorran dinero."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Reto de TCO a cinco años del director financiero
Una fabricante compara la renovación local con una arquitectura AWS. Finanzas exige incluir licencias, energía, operación, almacenamiento y transferencia, no solo el precio de cómputo.
:::

## Escenario

Una empresa manufacturera compara dos presupuestos a cinco años. El presupuesto en instalaciones propias incluye la renovación de servidores, una nueva matriz de almacenamiento, energía, refrigeración, espacio en bastidor y dos ingenieros que pasan media semana en hardware. La estimación de AWS, hecha con la calculadora de precios, tiene una línea mensual para cómputo, almacenamiento y transferencia de datos. La directora financiera ve que la estimación de AWS parece más barata, pero sospecha que deja cosas fuera, y también se pregunta si las licencias de base de datos que ya tiene la empresa pueden trasladarse. Le pregunta al gerente de TI qué cifras son comparables, qué oculta cada lado y cómo evitar que la factura de AWS crezca después de la mudanza.

## Lo que necesita saber
### Costo fijo y costo variable

- **Costo fijo (en instalaciones propias)**: compra el hardware por adelantado y lo paga tanto si lo usa como si no. Dimensiona para el pico esperado más un margen, así que durante la mayor parte del año parte de la capacidad está inactiva.
- **Costo variable (AWS)**: paga por segundo, hora, solicitud o GB por lo que usa. Si el uso baja, la factura baja.

Los costos fijos suelen ser **gastos de capital (CapEx)**: activos comprados y amortizados durante varios años. Los costos de la nube suelen ser **gastos operativos (OpEx)**: se pagan según se usan, con cargo al presupuesto operativo. El cambio altera la forma en que finanzas planifica, porque la factura ahora se mueve con el negocio.

### Qué impulsa la factura de AWS

El documento técnico How AWS Pricing Works enumera tres impulsores fundamentales del costo: **cómputo**, **almacenamiento** y **transferencia de datos saliente**. La transferencia de datos entrante desde internet, en general, no se cobra. Los datos enviados hacia internet se cobran por GB. La mayoría de los demás cargos son variantes de estos tres, como las solicitudes a una API o el rendimiento aprovisionado de una base de datos.

### Costo total de propiedad

Una comparación justa analiza el **costo total de propiedad (TCO)**. En las instalaciones propias, muchos costos nunca aparecen en la cotización de servidores:

| Concepto de costo | En instalaciones propias | En AWS |
|---|---|---|
| Hardware de servidores y almacenamiento | Comprado por adelantado, renovado cada pocos años | Incluido en el precio por hora o por GB |
| Espacio del centro de datos, energía, refrigeración | Alquiler y facturas de servicios | Incluido |
| Seguridad física | Vigilantes, credenciales, cámaras | Incluida (responsabilidad de AWS) |
| Contratos de mantenimiento de hardware | Anuales | No es necesario |
| Tiempo del personal en montaje, cableado, cambio de discos | Real, pero a menudo oculto | Pasa a trabajo de mayor valor |
| Licencias de software | Se compran por separado | Trae su propia licencia o la licencia está incluida |
| Parcheo del sistema operativo, trabajo sobre aplicaciones | Su personal | Sigue siendo suyo en EC2; menos con servicios administrados |

El tiempo del personal es la línea que más a menudo se omite. Si dos ingenieros pasan media semana en hardware, eso equivale a un salario completo que la estimación de AWS no muestra como ahorro, a menos que alguien lo anote.

### Estrategias de licenciamiento

- **Traer su propia licencia (BYOL)**: usa en AWS licencias que ya posee, si los términos de la licencia lo permiten. Algunas licencias están ligadas a sockets o núcleos físicos. Los **Dedicated Hosts** le dan un servidor físico solo para su uso, con visibilidad de sockets y núcleos, lo que ayuda a cumplir esos términos.
- **Licencia incluida**: el precio por hora ya incluye la licencia, por ejemplo Windows Server en Amazon EC2 o algunos motores de base de datos en Amazon RDS. Deja de llevar la cuenta de licencias, y paga solo mientras el recurso está en ejecución.

Cuál sale más barata depende de las licencias que ya tenga y de sus términos. El examen espera que sepa que ambas opciones existen y por qué los Dedicated Hosts importan para BYOL.

### Dimensionamiento correcto

El **dimensionamiento correcto (right-sizing)** significa ajustar el tamaño y el tipo de recurso a la carga de trabajo real. Un servidor con un 8 por ciento de CPU promedio en una instancia grande desperdicia la mayor parte de lo que paga. En la nube puede cambiar el tipo de instancia con una detención y un inicio, así que el dimensionamiento correcto es una tarea rutinaria y no un proyecto de hardware. AWS Compute Optimizer y las recomendaciones de AWS Cost Explorer muestran instancias más grandes de lo que necesita su carga.

### Automatización y servicios administrados

- **La automatización** ahorra dinero al apagar las cosas cuando nadie las usa. Los entornos de desarrollo que se detienen a las 7 p. m. y se inician a las 7 a. m. funcionan alrededor de la mitad de las horas de la semana.
- **La infraestructura como código** con AWS CloudFormation le permite borrar un entorno de pruebas completo después de un proyecto y reconstruirlo más tarde, para no pagarlo mientras tanto.
- **Los servicios administrados**, como Amazon RDS, Amazon ECS sobre AWS Fargate o AWS Lambda, quitan a su equipo el parcheo, las copias de seguridad y la administración de servidores. El precio por hora puede ser más alto que el de una instancia EC2 simple, pero el costo total suele ser menor cuando se cuenta el tiempo del personal.

## Cómo funciona en la práctica


```text
Resumen de TCO a 5 años del fabricante (unidades de planificación):
- Total local (hardware + almacenamiento + energía/espacio + contratos + personal de hardware): 1,200
- Total AWS dimensionado correctamente (cómputo estable + desarrollo detenido por la noche + almacenamiento + salida de datos + RDS): 850
- Acciones clave: perfilar utilización durante 4 semanas, comprobar BYOL frente a licencia incluida de RDS, revisar Compute Optimizer cada mes
```


El gerente de TI rehace la comparación para que ambos lados cuenten lo mismo.

### Pasos que mantienen honesta la cifra de AWS

1. **Medir antes de dimensionar.** El equipo recoge cuatro semanas de datos de CPU y memoria de los servidores actuales. La mayoría funciona por debajo del 20 por ciento, así que la estimación de AWS usa tipos de instancia más pequeños que una copia uno a uno.
2. **Separar el uso constante del variable.** Los servidores del ERP funcionan cada hora y son buenos candidatos para un Savings Plan más adelante. Los servidores de prueba reciben un calendario de detención.
3. **Decidir el licenciamiento por producto.** Las licencias de base de datos son por núcleo, así que el equipo compara BYOL en Dedicated Hosts contra Amazon RDS con licencia incluida. Las licencias del sistema operativo pasan a licencia incluida.
4. **Contar los datos salientes.** La empresa envía planos a sus proveedores todos los días, así que la estimación incluye la transferencia de datos saliente, que un primer borrador había dejado fuera.
5. **Revisar cada mes.** Después de la mudanza, Cost Explorer y Compute Optimizer se revisan cada mes, y cada recurso inactivo tiene un responsable que lo explica o lo elimina.

:::predict Prevé antes de comprobar: licencias de base de datos están vinculadas estrictamente a sockets y núcleos físicos. ¿Qué opción de compra EC2 permite evaluar BYOL conforme a esos términos?
Evalúa **Dedicated Hosts**, que ofrecen visibilidad del host físico, sockets y núcleos. Confirma los términos de licencia; Dedicated Instances no ofrecen el mismo control.
:::

:::warning Errores de economía de nube
No compares solo el precio de una instancia. Incluye operación, almacenamiento, transferencia, soporte, licencias y el trabajo de mantener cada alternativa.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-1.4
Explica costo fijo y variable, TCO, BYOL y dimensionamiento. Valida estimaciones con perfiles de utilización observados.
:::

## Errores comunes

- **Comparar una cotización de servidores con una estimación de AWS.** Compara el costo total de propiedad: espacio, energía, mantenimiento y tiempo del personal pertenecen al lado de las instalaciones propias.
- **Copiar los tamaños de servidor uno a uno.** Los servidores en instalaciones propias se dimensionan para el pico y el crecimiento; mida el uso real y dimensione bien.
- **Olvidar la transferencia de datos saliente.** La entrante, en general, es gratuita; la saliente hacia internet es un impulsor de costo.
- **Suponer que BYOL siempre es más barato.** Algunas licencias requieren Dedicated Hosts o tienen términos de nube; la licencia incluida puede ser más simple y más barata.
- **Dejar entornos de no producción encendidos toda la noche.** Programar y borrar los entornos sin uso es uno de los ahorros más fáciles.

## Enfoque del examen

- Explicar la diferencia entre costo fijo y variable y el paso de CapEx a OpEx.
- Identificar qué costos desaparecen o se trasladan después de una migración, incluidos los costos de personal de centro de datos y de hardware.
- Conocer los tres impulsores principales del costo: cómputo, almacenamiento y transferencia de datos saliente.
- Reconocer BYOL, la licencia incluida y el papel de los Dedicated Hosts para licencias por socket o por núcleo.
- Describir cómo el dimensionamiento correcto, los calendarios, la infraestructura como código y los servicios administrados reducen el costo.

## Resumen

- En las instalaciones propias predomina un costo fijo y por adelantado; AWS es un costo variable de pago por uso.
- El cómputo, el almacenamiento y la transferencia de datos saliente impulsan la mayor parte de una factura de AWS.
- Una comparación justa cuenta el costo total de propiedad, incluido el tiempo del personal.
- BYOL y la licencia incluida son dos opciones; los Dedicated Hosts respaldan las licencias por socket.
- El dimensionamiento correcto, los calendarios, la infraestructura como código y los servicios administrados mantienen la factura ajustada al uso real.
