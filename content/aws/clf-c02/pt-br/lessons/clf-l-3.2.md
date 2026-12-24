---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: pt-br
title: "Infraestrutura global da AWS: Regiões, Zonas de Disponibilidade e locais de borda"
summary: "Como escolher uma Região, usar Zonas de Disponibilidade para alta disponibilidade e decidir quando usar edge locations, Local Zones, Wavelength ou Outposts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decisão de infraestrutura de um banco digital alemão
Um banco online alemão planeja um novo portal de clientes na AWS. O jurídico diz que os dados dos clientes devem permanecer na União Europeia. A diretoria quer que o portal continue funcionando se um datacenter tiver um incêndio ou uma falta de energia. A equipe de marketing informa que clientes no Brasil, onde o banco tem uma pequena operação, esperam vários segundos para as imagens e os extratos carregarem. O arquiteto tem três decisões para registrar antes da revisão de projeto: qual Região, quantas Zonas de Disponibilidade e como acelerar o conteúdo para usuários distantes sem tirar os dados da UE.
:::

## O que você precisa saber

### Regiões

Uma **Região** é um local físico no mundo onde a AWS tem um conjunto de datacenters, como Europa (Frankfurt), código `eu-central-1`. Cada Região é projetada para ser isolada das outras, o que limita o efeito de uma falha. Os dados armazenados em uma Região permanecem ali, a menos que você escolha copiá-los ou movê-los. A maioria dos serviços é regional: uma instância EC2, um banco RDS ou uma VPC vive em uma única Região.

### Como escolher uma Região

A orientação da AWS lista quatro fatores principais. Avalie-os nesta ordem:

1. **Conformidade e residência de dados.** Leis, reguladores ou contratos podem exigir que os dados fiquem em um país ou área. Este filtro vem primeiro, porque elimina opções.
2. **Latência.** Escolha uma Região próxima à maioria dos usuários.
3. **Disponibilidade de serviços e recursos.** Serviços e recursos novos não chegam a todas as Regiões ao mesmo tempo. Confirme que o que você precisa existe ali.
4. **Preço.** O mesmo serviço pode custar valores diferentes em Regiões diferentes.

### Zonas de Disponibilidade

Uma **Zona de Disponibilidade (AZ)** é um ou mais datacenters distintos, com energia, rede e conectividade redundantes, dentro de uma Região. Cada Região tem várias AZs. Elas são separadas fisicamente, muitas vezes por muitos quilômetros, então um incêndio, uma enchente ou um evento de energia em uma delas não afeta as outras. As AZs de uma Região são ligadas por uma rede de alta largura de banda e baixa latência, então uma aplicação pode rodar por elas como um único sistema. Colocar cópias de uma aplicação em **duas ou mais AZs** é a forma padrão de obter alta disponibilidade.

Nomes de AZ como `eu-central-1a` são mapeados para zonas físicas de forma diferente em cada conta. A AWS também publica os **IDs de AZ**, como `euc1-az1`, que são os mesmos para todos. A regra depende da Região e da data de criação da conta. Nas Regiões com mapeamento legado independente, contas criadas antes de novembro de 2025 podem associar `us-east-1a` a zonas físicas diferentes. Nessas mesmas Regiões, contas criadas a partir de novembro de 2025 recebem o mesmo mapeamento de nomes. Nas demais Regiões, o mapeamento é uniforme. Assim, não conclua que `eu-central-1a` tem mapeamento independente só porque isso pode ocorrer em outra Região. Para confirmar o posicionamento compartilhado entre contas, compare IDs de AZ, não apenas letras finais. A consulta de `describe-availability-zones` abaixo mostra o nome visível na conta e o ID estável; registre os dois no chamado de arquitetura.

### Locais de borda e Amazon CloudFront

Os **locais de borda** são sites da AWS em muito mais cidades do que existem Regiões. O **Amazon CloudFront**, a rede de distribuição de conteúdo (CDN), armazena em cache imagens, vídeos, arquivos e páginas web nos locais de borda, para que os usuários os recebam de um site próximo. Requisições que não estão no cache voltam para a **origem**, como um bucket S3 ou um balanceador de carga na Região do banco. O DNS do Route 53 e o AWS Global Accelerator também usam a rede de borda.

### Infraestrutura mais perto dos usuários ou no local

| Opção | O que é | Caso de uso |
|---|---|---|
| **AWS Local Zones** | Computação, armazenamento e outros serviços da AWS instalados em uma grande área metropolitana, perto dos usuários | Latência de um dígito em milissegundos para mídia, jogos ou aplicações em tempo real naquela cidade |
| **AWS Wavelength** | Infraestrutura da AWS dentro das redes 5G de operadoras de telecomunicações | Latência ultrabaixa para dispositivos móveis e conectados |
| **AWS Outposts** | Racks ou servidores gerenciados pela AWS instalados no seu próprio datacenter | Cargas de trabalho que precisam ficar no local, mas usam as APIs e os serviços da AWS |

### Padrões de alta disponibilidade

| Padrão | Protege contra | Custo e esforço |
|---|---|---|
| **Uma AZ** | Nada além da falha de uma instância | Menor; adequado para teste |
| **Multi-AZ** | Falha de um datacenter ou de uma zona | Moderado; o padrão para produção |
| **Multi-Região** | Um evento que atinge a Região inteira; também atende usuários em outros continentes | Maior; exige projeto de replicação de dados e failover |

## Como funciona na prática

O arquiteto escreve o registro de decisão de infraestrutura.

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

### Verificando as zonas da Região

A tabela lista o nome e o ID de cada zona. O arquiteto usa os IDs no projeto para que outras equipes possam identificar as mesmas zonas físicas. No chamado, anote a conta, a Região, a data de criação e os IDs observados nas duas contas antes da revisão.

### Testando o projeto contra a pergunta da diretoria

Se um datacenter de uma AZ falhar, o balanceador de carga deixa de enviar tráfego para as instâncias ali, o Auto Scaling lança substitutas nas AZs restantes, e o RDS faz failover para o standby. Os clientes podem notar uma breve pausa durante o failover do banco, e depois o portal continua.

### Corrigindo as imagens lentas no Brasil

O CloudFront entrega as imagens em cache de um local de borda na América do Sul. A primeira requisição em uma cidade vai para Frankfurt; as seguintes vêm da borda. Os dados dos clientes não são armazenados em cache e permanecem na UE, então a exigência legal é cumprida enquanto o problema de carregamento lento desaparece.

:::predict Preveja antes de conferir: um hospital precisa manter telemetria sensível fisicamente dentro do próprio prédio e ainda provisionar EC2 e EBS pelas APIs padrão da AWS. Uma operadora também precisa de latência muito baixa dentro da rede 5G. Quais extensões se encaixam?
**AWS Outposts** para infraestrutura gerenciada da AWS instalada no datacenter do hospital e **AWS Wavelength** para computação dentro da rede 5G da operadora.
:::

:::warning Armadilhas comuns

- **Escolher uma Região pela latência antes da conformidade.** As regras de residência de dados vêm primeiro; elas eliminam opções.
- **Confundir Zonas de Disponibilidade com locais de borda.** As AZs rodam as suas cargas de trabalho dentro de uma Região. Os locais de borda armazenam conteúdo em cache e rodam serviços de borda.
- **Achar que uma única AZ basta para produção.** Uma AZ única é um ponto único de falha no nível do datacenter.
- **Presumir que todo serviço existe em toda Região.** Confirme a disponibilidade antes de se comprometer.
- **Escolher o Outposts para baixa latência dentro de uma cidade.** O Outposts coloca a AWS no seu datacenter; as Local Zones colocam a AWS perto de uma área metropolitana.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Descreva Regiões, Zonas de Disponibilidade e locais de borda e como eles se relacionam.
- Escolha uma Região usando conformidade, latência, disponibilidade de serviços e preço.
- Explique como várias AZs dão alta disponibilidade e quando o multi-Região se justifica.
- Saiba que o CloudFront usa locais de borda para armazenar conteúdo em cache perto dos usuários.
- Associe Local Zones, Wavelength e Outposts aos seus casos de uso.
:::

## Resumo

- Uma Região é uma área geográfica isolada com várias Zonas de Disponibilidade.
- As Zonas de Disponibilidade são grupos separados de datacenters, com energia e rede próprias, ligados por redes rápidas.
- Escolha uma Região pela conformidade primeiro, depois latência, disponibilidade de serviços e preço.
- Rode a produção em pelo menos duas AZs; use o multi-Região para eventos em nível de Região ou usuários globais.
- Os locais de borda do CloudFront armazenam conteúdo perto dos usuários; Local Zones, Wavelength e Outposts levam a AWS para mais perto de onde ela é necessária.
