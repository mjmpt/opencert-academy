---
id: cdl-l-4.2b
exam: gcp-cdl
lang: pt-br
title: "Desenvolvimento moderno de aplicações e produtos para nuvem híbrida e multicloud"
summary: "Por que microsserviços e serviços gerenciados aceleram as entregas e cortam custos, e quais produtos do Google Cloud funcionam em ambientes híbridos e multicloud (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
---

## Cenário

Um banco europeu lança seu app de mobile banking quatro vezes por ano. Cada versão é um pacote grande, então uma correção pequena espera meses, e um bug pode travar tudo. O banco também mantém os dados centrais de clientes nos próprios datacenters por causa de uma regra nacional, e uma empresa de cartões adquirida recentemente guarda seus dados em outro provedor de nuvem. A nota de estratégia do CTO diz: "Lançar toda semana, manter os dados sensíveis onde devem ficar e analisar dados de todos os nossos ambientes sem ficar copiando de um lado para o outro."

## O que você precisa saber

### O valor de negócio do desenvolvimento moderno de aplicações

O guia do exame lista os benefícios do desenvolvimento moderno de aplicações. Cada um corresponde a um resultado de negócio.

- **Arquiteturas flexíveis como microsserviços**: o app é dividido em serviços pequenos (contas, pagamentos, notificações) que as equipes alteram e lançam de forma independente. Uma correção nas notificações não espera mais a equipe de pagamentos.
- **Implantação acelerada com serviços gerenciados**: as equipes usam bancos de dados gerenciados, plataformas serverless e pipelines de CI/CD em vez de construir e operar os próprios. Menos configuração, lançamentos mais rápidos.
- **Otimização de custos**: pagar pelo que cada serviço usa, escalar cada parte separadamente e evitar comprar capacidade para o pico.
- **Mais escalabilidade e resiliência**: um serviço ocupado escala sem escalar o app inteiro; um serviço com falha não derruba os outros.
- **Mais eficiência operacional**: automação, contêineres padrão e plataformas gerenciadas reduzem trabalho manual e erros.

| Abordagem tradicional | Abordagem moderna | Efeito no negócio |
|---|---|---|
| Uma grande versão por trimestre | Versões pequenas e frequentes por serviço | Chegada mais rápida ao mercado |
| Servidores e bancos operados pela equipe | Serviços gerenciados e serverless | Menos trabalho operacional |
| Escalar o app inteiro para o pico | Escalar cada serviço sob demanda | Custo menor |
| Uma falha para tudo | Falhas isoladas por serviço | Maior disponibilidade |

### Por que produtos híbridos e multicloud importam

Muitas organizações não podem colocar tudo em uma única nuvem pública. Regras podem exigir que alguns dados fiquem no local. Fusões trazem outras nuvens. Algumas equipes preferem um serviço de outro provedor. O Google Cloud oferece produtos feitos para funcionar entre esses ambientes, para que a organização use um único conjunto de ferramentas e habilidades em todos eles.

### Produtos que o exame cita

- **GKE Enterprise**: estende o GKE para que as organizações gerenciem clusters Kubernetes de forma consistente no Google Cloud, no local e em outras nuvens, com política, segurança e gestão de frota centralizadas. O banco pode rodar os mesmos serviços conteinerizados no seu datacenter e no Google Cloud.
- **AlloyDB Omni**: uma edição do AlloyDB para download, compatível com PostgreSQL, que roda em qualquer lugar: no local, na borda, em outras nuvens ou em um notebook. Serve a um PostgreSQL escalável e de alto desempenho que precisa rodar no local por motivos regulatórios ou de soberania de dados. O banco de dados central de clientes pode usá-lo dentro do datacenter do banco.
- **BigQuery Omni**: permite usar o BigQuery para analisar dados guardados no Amazon S3 ou no Azure Blob Storage, sem movê-los antes para o Google Cloud. Os dados da empresa de cartões ficam no provedor atual, e os analistas os consultam com o mesmo SQL do BigQuery.
- **Cloud SQL**: MySQL, PostgreSQL e SQL Server gerenciados. Como roda motores padrão, aplicações e dados podem se mover entre ambientes, e aplicações em arranjos híbridos podem se conectar a ele por conectividade privada.
- **Looker**: conecta-se a muitos bancos de dados e warehouses SQL, no Google Cloud e em outras nuvens, e coloca por cima um único modelo semântico governado. Os usuários de negócio veem métricas consistentes, não importa onde os dados estejam.

| Produto | Funciona em | Uso de negócio |
|---|---|---|
| GKE Enterprise | Google Cloud, local, outras nuvens | Uma forma de rodar e governar contêineres em todo lugar |
| AlloyDB Omni | Onde você puder rodá-lo | Desempenho de PostgreSQL onde os dados precisam ficar |
| BigQuery Omni | Armazenamento na AWS e no Azure | Analisar dados no lugar, entre nuvens |
| Cloud SQL | Motores padrão, conectividade híbrida | Bancos relacionais gerenciados e portáveis |
| Looker | Muitos bancos de dados e nuvens | Um conjunto de métricas governadas entre fontes |

### Contêineres como unidade portável

Híbrido e multicloud funcionam melhor quando a unidade da aplicação é portável. Uma imagem de contêiner construída uma vez roda igual no GKE no Google Cloud, em clusters GKE no local gerenciados como parte do GKE Enterprise e em Kubernetes em outros ambientes. Isso reduz o número de formas diferentes de construir, testar e implantar. Combinado com padrões abertos como SQL e PostgreSQL, também reduz a dependência de fornecedor: o banco poderia mover um serviço ou um banco de dados depois sem reescrevê-lo.

## Como funciona na prática

A equipe de arquitetura do CTO publica uma visão de destino.

```text
Mobile app (microservices on GKE)
  accounts-svc       GKE in Google Cloud     weekly releases
  payments-svc       GKE in Google Cloud     scales on payday
  notifications-svc  Cloud Run               scales to zero at night
Core customer data (must stay in country, on premises)
  AlloyDB Omni in bank datacenter
  on-prem clusters managed as part of the same GKE Enterprise fleet
Card business (other cloud provider)
  data stays in its object storage
  BigQuery Omni queries it in place
Reporting
  Looker model over BigQuery, BigQuery Omni and AlloyDB
  one definition of "active customer" for all business units
```

### O que muda para o banco

Os lançamentos passam de trimestrais para semanais, porque cada serviço é lançado sozinho. A carga do dia de pagamento escala apenas o serviço de pagamentos. Os dados sensíveis nunca saem do país, e ainda assim a mesma plataforma de contêineres e as mesmas políticas valem no local e na nuvem. Os analistas param de copiar arquivos entre nuvens; consultam os dados onde estão.

### De olho na complexidade

Híbrido e multicloud acrescentam trabalho de rede, identidade e habilidades. O banco financia uma equipe de plataforma para cuidar da frota do GKE Enterprise e das políticas compartilhadas, para que as equipes de produto foquem em recursos.

## Armadilhas comuns

- **Dividir em microsserviços sem automação.** Muitos serviços exigem CI/CD, monitoramento e responsáveis claros, senão atrasam você.
- **Copiar dados entre nuvens por hábito.** O BigQuery Omni os analisa onde estão.
- **Achar que dados regulados não podem usar bancos modernos.** O AlloyDB Omni roda no local.
- **Tratar o híbrido como caos temporário.** Com ferramentas consistentes como o GKE Enterprise, ele pode ser um desenho estável.
- **Esquecer a governança entre fontes.** O modelo semântico do Looker mantém as métricas consistentes entre bancos de dados e nuvens.

## Foco do exame

- Descrever o valor de negócio do desenvolvimento moderno de aplicações: microsserviços, serviços gerenciados, custo, escala, resiliência e eficiência.
- Reconhecer GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL e Looker como produtos para uso híbrido e multicloud.
- Associar um requisito híbrido ou multicloud ao produto certo.

## Resumo

- Microsserviços e serviços gerenciados aceleram lançamentos e reduzem trabalho operacional.
- Cada serviço escala e falha sozinho, o que economiza custo e melhora a disponibilidade.
- O GKE Enterprise gerencia o Kubernetes de forma consistente entre ambientes.
- O AlloyDB Omni roda o AlloyDB compatível com PostgreSQL em qualquer lugar.
- O BigQuery Omni analisa dados na AWS e no Azure sem movê-los.
- O Looker dá uma visão governada única sobre muitas fontes de dados.
