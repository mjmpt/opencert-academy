---
id: cdl-l-4.3
exam: gcp-cdl
lang: pt-br
title: "O valor de negócio das APIs e o Apigee API Management"
summary: "O que é uma API, como as organizações criam novos negócios expondo e monetizando APIs públicas e o que o Apigee API Management acrescenta em segurança, controle e insight."
---

## Cenário

Uma empresa nacional de serviços meteorológicos vende previsões para emissoras de TV enviando arquivos por e-mail todas as manhãs. Companhias aéreas, fazendas e apps de entrega pedem sem parar dados de previsão ao vivo dentro dos próprios sistemas. O diretor de vendas quer cobrar por uso, a equipe de segurança se preocupa com raspagem de dados e abusos, e a engenharia teme que parceiros acessem diretamente o banco de dados de previsões e o deixem lento. O gerente de produto escreve o objetivo: "Transformar previsões em um produto que os parceiros conectam, com segurança, e que gera receita por chamada."

## O que você precisa saber

### O que é uma API

Uma **interface de programação de aplicações (API)** é uma forma definida para que um software peça dados ou ações a outro. A API diz o que você pode pedir, como pedir e o que volta. Um app de entregas poderia enviar `GET /forecast?lat=..&lon=..` e receber as próximas 24 horas de previsão em JSON.

A API esconde os sistemas internos. Os parceiros não precisam saber qual banco de dados ou serviço produz a previsão. Essa separação permite que o provedor mude seu back-end sem quebrar os parceiros, desde que o contrato da API continue o mesmo.

### Por que as APIs criam valor de negócio

As APIs transformam capacidades internas em produtos e conexões:

- **Nova receita**: cobrar dos parceiros pelo acesso, por chamada ou por assinatura. Isso é **monetização de APIs**.
- **Novos canais e parceiros**: outras empresas incorporam seu serviço aos apps delas, alcançando clientes que você não alcançaria sozinho.
- **Entregas internas mais rápidas**: equipes reutilizam APIs existentes em vez de construir a mesma integração de novo.
- **Ecossistemas**: uma API pública pode atrair desenvolvedores que criam produtos sobre sua plataforma.
- **Modernização**: APIs podem envolver sistemas legados, para que novos apps os usem sem mudar o código antigo.

Bancos expõem APIs de pagamento, varejistas expõem catálogos de produtos a marketplaces e empresas de logística expõem rastreamento. Em todos os casos, a API é como o negócio se conecta aos outros.

### Por que as APIs precisam de gestão

Abrir uma API para o mundo levanta perguntas. Quem está chamando? Quantas chamadas pode fazer? O que acontece se um parceiro mandar tráfego demais? Como cobrar? Como os desenvolvedores aprendem a usá-la? Uma **plataforma de gestão de APIs** responde a essas perguntas em um só lugar.

### Apigee API Management

O **Apigee** é a plataforma de gestão de APIs do Google Cloud. Ele fica entre os consumidores da API e seus serviços de back-end como um **proxy de API**, para que você acrescente controle sem mudar o back-end. Principais capacidades:

- **Segurança**: autenticar quem chama com chaves de API ou tokens OAuth, bloquear ameaças e proteger os back-ends.
- **Gestão de tráfego**: limites de taxa, cotas e spike arrest para que um parceiro não sobrecarregue o sistema; cache para reduzir a carga no back-end.
- **Analytics**: ver quem chama quais APIs, com que frequência, com que rapidez e com quais erros.
- **Portal do desenvolvedor**: um site onde parceiros descobrem APIs, leem a documentação, obtêm chaves e testam chamadas.
- **Monetização**: definir planos de tarifas e cobrar os desenvolvedores pelo uso das APIs.
- **Mediação e versionamento**: transformar requisições e respostas e rodar várias versões de uma API lado a lado.

| Sem gestão de APIs | Com Apigee |
|---|---|
| Parceiros se conectam diretamente aos back-ends | Parceiros chamam um proxy de API gerenciado |
| Sem limite por parceiro | Cotas e limites de taxa por app ou plano |
| Integração manual por e-mail | Portal do desenvolvedor com autoatendimento |
| Cobrança feita à mão | Planos de tarifas de monetização |
| Pouca visibilidade do uso | Dashboards de analytics de tráfego e erros |

### APIs públicas, de parceiros e privadas

Nem toda API é aberta ao mundo. As organizações normalmente têm três tipos:

- **APIs privadas (internas)** conectam os próprios sistemas e equipes da organização. Aceleram a reutilização.
- **APIs de parceiros** são compartilhadas com parceiros de negócio selecionados por meio de um acordo, como um fornecedor que consulta níveis de estoque.
- **APIs públicas** são abertas a desenvolvedores externos, muitas vezes com cadastro por autoatendimento, e podem ser monetizadas.

A mesma plataforma de gestão pode governar os três tipos, com segurança e limites diferentes para cada público.

### Modelos de monetização

Formas comuns de ganhar dinheiro com APIs incluem pagamento por chamada, planos de assinatura em níveis com uma cota mensal de chamadas, divisão de receita com parceiros que vendem pela API e planos freemium que dão uma pequena cota gratuita para atrair desenvolvedores. O modelo certo depende de como os parceiros extraem valor dos dados. Um nível gratuito reduz a barreira para testar a API; os níveis pagos capturam valor dos usuários intensivos.

### APIs e agentes de IA

Agentes de IA agem chamando ferramentas, e a maioria das ferramentas são APIs. Uma organização com APIs bem documentadas, protegidas e gerenciadas pode deixar que seus próprios agentes, e os agentes de parceiros, usem seus serviços com segurança. Gerenciar essas APIs com os mesmos controles (chaves, cotas, analytics) importa ainda mais quando quem chama é um agente automatizado.

## Como funciona na prática

O gerente de produto desenha o produto de API de previsão no Apigee.

```text
API product: forecast-api
  Proxy base path: /v1/forecast  -> back end: forecast service (internal)
  Security: API key per partner app; OAuth for premium plan
  Traffic:
    free plan     1,000 calls/day, spike arrest 10/sec
    pro plan      100,000 calls/day
    premium plan  custom, cached responses 5 min
  Monetization: pro and premium billed per 1,000 calls
  Developer portal: docs, sample code, sign-up, keys
  Analytics: calls by partner, latency, error rate, top endpoints
```

### Semana de lançamento

Um app agrícola se cadastra no portal do desenvolvedor, obtém uma chave gratuita e testa a API em uma tarde. Uma grande companhia aérea passa para o plano premium. Quando um raspador começa a chamar 500 vezes por segundo com uma chave gratuita, o spike arrest o bloqueia e o banco de dados de previsões nem percebe. O analytics mostra quais endpoints os parceiros mais usam, então a equipe sabe onde investir.

### O resultado para o negócio

Previsões que antes eram arquivos enviados por e-mail agora são um produto com receita por uso. Novos parceiros se integram sozinhos. O back-end está protegido, e a empresa sabe exatamente como seus dados são usados.

## Armadilhas comuns

- **Expor back-ends diretamente aos parceiros.** Coloque uma camada de gestão de APIs na frente para segurança e limites.
- **Tratar APIs apenas como questão técnica.** APIs são produtos com clientes, preços e roadmaps.
- **Não ter cotas por consumidor.** O pico de um parceiro pode deixar todos lentos.
- **Descuidar da experiência do desenvolvedor.** Sem boa documentação e um portal, os parceiros não adotam a API.
- **Quebrar o contrato.** Mude APIs por versionamento, para que os parceiros existentes continuem funcionando.

## Foco do exame

- Definir uma API e explicar como ela separa os consumidores dos sistemas de back-end.
- Descrever como expor e monetizar APIs públicas cria novas oportunidades de negócio.
- Descrever o valor de negócio do Apigee: segurança, controle de tráfego, analytics, portal do desenvolvedor e monetização.

## Resumo

- Uma API é um contrato sobre como um software pede dados ou ações a outro sistema.
- As APIs abrem nova receita, parceiros e ecossistemas, e aceleram a reutilização interna.
- A gestão de APIs acrescenta segurança, limites, analytics, integração e cobrança.
- O Apigee é a plataforma de gestão de APIs do Google Cloud, atuando como proxy na frente dos back-ends.
- A monetização transforma o uso de APIs em receita por meio de planos de tarifas.
