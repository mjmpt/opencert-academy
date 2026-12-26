---
id: gail-l-2.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.3
lang: pt-br
title: Transformar a experiência do cliente com Agent Search, grounding com Google Search e Gemini for CX
summary: Veja como Agent Search, grounding com Google Search e os produtos Gemini for customer experience melhoram a descoberta de produtos, o
  suporte conversacional e a orientação de agentes humanos.
origin: ai-draft
sources:
- url: https://cloud.google.com/gemini/customer-experience
  title: Gemini for customer experience
  checked: 2026-12-13
  expect:
  - Customer Experience Agent Studio
  - AI Commerce Search
  - Customer Experience Insights
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
  title: Grounding with Agent Search
  checked: 2026-12-13
  expect:
  - Grounding with Agent Search
  - Grounding metadata
  - Grounding chunks
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
  title: Grounding with Google Search
  checked: 2026-12-13
  expect:
  - Grounding with Google Search
  - Google Search Suggestions
  - Inline citations
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Após um trimestre de vendas intensas no fim do ano, um varejista omnicanal recebe reclamações: a busca da loja virtual retorna resultados irrelevantes e não responde a perguntas complexas; clientes no telefone e no chat esperam e repetem o histórico ao serem transferidos. Supervisores passam semanas analisando transcrições para entender o aumento de reembolsos em uma região. Como responsável pela experiência do cliente, você combina serviços de grounding do Google Cloud e **Gemini for customer experience** para melhorar a descoberta, automatizar o suporte contínuo, orientar atendentes e revelar tendências atuais.
:::

## O que você precisa saber

### Fundamentar respostas ao cliente com Agent Search

Sem grounding, modelos de linguagem podem inventar políticas ou usar garantias desatualizadas. **Grounding with Agent Search** conecta modelos Gemini compatíveis às páginas do seu site ou a documentos não estruturados, como PDF, HTML e TXT no Cloud Storage, para implementar geração aumentada por recuperação (RAG).

Conheça os principais fatos de implementação de **Grounding with Agent Search**:

- **Fontes de dados e configuração.** Administradores habilitam **AI Applications** no console do Google Cloud, nos locais `global`, `eu` e `us`, e criam repositórios com padrões de URL e regras de inclusão e exclusão, indexação avançada opcional ou pastas do Cloud Storage com sincronização e análise configuráveis.
- **Escala e combinação.** Uma solicitação aceita até **10 fontes de dados do Agent Search** e pode ser combinada com **Grounding with Google Search**. O acesso é controlado por permissões do IAM (`discoveryengine.servingConfigs.search`) concedidas pelas funções `Discovery Engine Viewer` ou `Discovery Engine Editor`.
- **Citações verificáveis.** Respostas fundamentadas retornam `groundingMetadata`, com `retrievalQueries`, `groundingChunks` (URIs e títulos) e `groundingSupport` (trechos gerados associados a índices de chunks), para exibição de citações em linha. Relevância baixa ou respostas incompletas podem omitir a metadata. Pontuações de confiança de grounding support não estão disponíveis no Gemini 2.5 e versões posteriores.

### Grounding com Google Search para conhecimento geral e fatos atuais da Web

O **Agent Search** fundamenta respostas no catálogo e na central de ajuda. **Grounding with Google Search** conecta Gemini à Web pública, ao conhecimento geral e a informações atuais. Também inclui **Grounding with Google Image Search**, em Preview, que fornece contexto visual a modelos de geração de imagens.

Implantar **Grounding with Google Search** em aplicativos voltados ao cliente traz regras operacionais e de conformidade específicas:

- **Requisitos de exibição de Search Suggestions.** Se a resposta incluir **Google Search Suggestions**, antes chamadas de Search Entry Points, aplicativos em produção devem exibir os chips, salvo isenção nos Service Specific Terms e Pricing. Use o HTML e CSS fornecidos (`renderedContent`), mantenha a largura da resposta e a compatibilidade com os modos claro e escuro e direcione o toque à página de resultados, sem telas intermediárias ou resultados concorrentes.
- **Configuração e limites.** O Google recomenda temperatura `1.0`. O limite padrão é **um milhão de Grounding Prompts por dia**. Há localização por latitude e longitude (`latLng`), exclusão de domínios (`exclude_domains`) e respeito às opções de editores em `Google-Extended` no `robots.txt`.
- **Combinação de ferramentas e cobrança do Gemini 3.** A Gemini API não permite combinar pesquisa (`googleSearch`) e outras ferramentas, como chamadas de função ou recuperação do RAG Engine, na solicitação `generateContent`. Várias ferramentas são aceitas quando todas são de pesquisa. No **Gemini 3**, a cobrança ocorre por consulta enviada à Pesquisa, portanto um prompt complexo pode gerar várias consultas faturáveis.

### Gemini for customer experience: comércio, suporte e orientação

**Gemini for customer experience** (**Gemini for CX**) reúne pesquisa, compras e atendimento pós-venda. Oferece áudio nativo para voz natural em tempo real, vários idiomas e sotaques, além dos protocolos **Universal Commerce Protocol (UCP)** e **Agent Payments Protocol (AP2)**. Os produtos cobrem o ciclo de vida do cliente:

- **AI Commerce Search.** Substitui buscas por palavra-chave por LLMs ajustados para comércio que entendem a intenção, personalizam resultados e recomendações e geram resumos e respostas em várias interações para aumentar conversões e receita por visitante.
- **Shopping agent (em Preview).** É um assistente multimodal que ajuda da descoberta ao checkout: verifica disponibilidade, monta carrinhos complexos, aplica programas de fidelidade e promoções e executa ações consentidas.
- **Customer Experience Agent Studio.** Sua tela de arrastar e soltar permite que funcionários criem, testem e implantem agentes multimodais de suporte contínuo em poucos dias, com pouca engenharia. A conexão direta com o **Shopping agent** preserva o histórico de compras durante o atendimento.
- **Agent Assist.** Oferece orientação em tempo real, próximas ações e simulações personalizadas por meio de **AI Coach** e **AI Trainer**, ajudando representantes a resolver problemas com rapidez e precisão e reduzindo esgotamento e rotatividade.
- **Customer Experience Insights.** Analisa conversas e identifica tendências de serviço em linguagem natural para controle de qualidade em tempo real.
- **Food Ordering agent.** Para restaurantes, processa pedidos multilíngues e multimodais em dispositivos móveis, na Web, por telefone, quiosques e sistemas para veículos, mantendo a voz da marca.

| Recurso ou produto | Principal ponto de contato com o cliente | Mecanismo principal de dados ou IA | Principal resultado para o negócio |
|---|---|---|---|
| **Grounding with Agent Search** | Centrais de ajuda na Web e aplicativos de perguntas e respostas, internos ou externos | RAG com até 10 repositórios de dados de sites ou documentos do Cloud Storage | Respostas factuais e citadas com base em conteúdo proprietário |
| **Grounding with Google Search** | Consultas abertas, acontecimentos atuais e contexto visual | Pesquisa pública Google Web e Image Search com Search Suggestions | Conhecimento geral atualizado com citações em linha |
| **AI Commerce Search** e **Shopping agent** | Descoberta de produtos e checkout em lojas digitais | LLMs ajustados para comércio, raciocínio multimodal, UCP e AP2 | Mais conversões, conclusão de carrinhos e receita por visitante |
| **Customer Experience Agent Studio** | Suporte ao cliente por voz e chat, 24 horas por dia | Tela de fluxo de trabalho por arrastar e soltar, áudio nativo em tempo real e contexto compartilhado com o Shopping agent | Resolução de autoatendimento mais rápida sem repetição do histórico |
| **Agent Assist** e **Customer Experience Insights** | Atendentes ativos no contact center e controle de qualidade de serviço | Orientação em tempo real pelo AI Coach, simulações do AI Trainer e análise de tendências em linguagem natural | Atendimento mais rápido, menos esgotamento dos atendentes e controle de qualidade baseado em dados |

## Como funciona na prática

A equipe de experiência do cliente do varejista planeja uma implementação conectada para pesquisa na loja virtual, suporte de autoatendimento e operações ao vivo do contact center:

```text
ARQUITETURA DE EXPERIÊNCIA DE VAREJO OMNICANAL

1. Descoberta e checkout na loja virtual
   * AI Commerce Search substitui a barra de busca por palavras-chave para entender a intenção de catálogo.
   * Shopping agent (preview) orienta a montagem de carrinho com vários itens e promoções de fidelidade.
   * O widget de perguntas e respostas sobre ajuda e garantia usa Grounding with Agent Search (PDFs de política + URLs do site)
     e exibe citações inline de groundingMetadata.

2. Suporte de autoatendimento 24/7
   * Customer Experience Agent Studio implanta fluxos de suporte por voz e chat.
   * Agents de suporte consultam o contexto histórico diretamente no Shopping agent.

3. Representantes ao vivo e garantia de qualidade
   * Escalonamentos complexos são transferidos a representantes usando Agent Assist (AI Coach + AI Trainer).
   * Customer Experience Insights monitora todas as transcrições para sinalizar aumentos regionais de reembolso.
```

Ao combinar o grounding do **Agent Search** com políticas, **AI Commerce Search**, **Customer Experience Agent Studio**, **Agent Assist** e **Customer Experience Insights**, o varejista resolve falhas na busca da loja virtual, elimina transferências repetitivas e dá aos supervisores visibilidade em tempo real sobre tendências de reembolso.

:::predict Um cliente pergunta o horário da loja hoje e o estado de um reembolso privado. Uma busca pública na Web pode fundamentar toda a resposta?
Consulte uma fonte pública atual para o horário da loja. Para o reembolso, verifique a identidade e consulte o serviço de pedidos autorizado. Se o serviço estiver indisponível, informe que o estado é desconhecido.
:::

:::warning Erros comuns
- **Combinar grounding com Google Search e chamadas de função na mesma chamada de API.** A Gemini API rejeita solicitações que misturam `googleSearch` com ferramentas que não sejam de pesquisa, como chamadas de função ou RAG Engine, na mesma chamada `generateContent`. Use ferramentas não relacionadas à pesquisa em solicitações ou etapas de orquestração separadas.
- **Remover Search Suggestions das respostas fundamentadas.** Quando Grounding with Google Search retorna Search Suggestions, deixar de exibir os chips conforme especificado, com estilo sem alterações, largura correspondente e acesso direto à página de resultados da Pesquisa, viola os requisitos, exceto quando há uma isenção aplicável.
- **Manter a temperatura voltada ao cliente nos valores baixos padrão para grounding com Google Search.** Para resultados ideais de Grounding with Google Search, o Google recomenda temperatura `1.0`, em vez de uma configuração excessivamente restritiva.
- **Tratar a busca da loja virtual e as perguntas sobre políticas como sistemas isolados.** Quando **Customer Experience Agent Studio** se conecta diretamente ao **Shopping agent** e aos repositórios de dados com grounding de políticas, os clientes não precisam repetir informações do carrinho ou do pedido durante o suporte.
- **Ignorar a cobrança por consulta do grounding de Pesquisa no Gemini 3.** Um único prompt complexo pode levar o Gemini 3 a emitir várias consultas faturáveis à Pesquisa do Google. Por isso, acompanhe o desenho dos prompts e o número de consultas geradas quando o tráfego for alto.
:::

:::exam-lens Foco no exame
- Saiba quando escolher **Grounding with Agent Search** (até 10 repositórios de dados proprietários de sites ou documentos no Cloud Storage, controle pelo IAM e citações em linha) ou **Grounding with Google Search** (conhecimento público da Web, até 1 milhão de prompts por dia, requisitos de exibição de Search Suggestions e temperatura `1.0`).
- Conheça a restrição da **Gemini API** que impede combinar `googleSearch` com ferramentas que não sejam de pesquisa na mesma chamada `generateContent`, além do modelo de cobrança do **Gemini 3** por consulta de pesquisa gerada.
- Identifique os produtos **Gemini for customer experience** (**Gemini for CX**) descritos na documentação do Google Cloud: **AI Commerce Search**, **Shopping agent**, **Customer Experience Agent Studio**, **Agent Assist** (**AI Coach** e **AI Trainer**), **Customer Experience Insights** e **Food Ordering agent**.
- Entenda como a conexão entre **Customer Experience Agent Studio** e **Shopping agent** preserva o histórico do cliente durante as etapas de descoberta e suporte.
:::

## Resumo

- **Grounding with Agent Search** fundamenta respostas do Gemini em até 10 repositórios de dados empresariais de sites ou documentos, com citações em linha verificáveis e controle de acesso pelo IAM.
- **Grounding with Google Search** fornece aos modelos contexto atual da Web pública e de imagens, sujeito a requisitos de exibição de Search Suggestions, limites diários de prompts e restrições para combinar ferramentas.
- **AI Commerce Search** e **Shopping agent** melhoram a descoberta de produtos na loja virtual, a montagem de carrinhos e a conversão no checkout.
- **Customer Experience Agent Studio** permite implantar rapidamente agentes de suporte por voz e chat disponíveis 24 horas por dia, que compartilham o contexto histórico com os fluxos de compras.
- **Agent Assist** orienta representantes ao vivo com **AI Coach** e **AI Trainer**, enquanto **Customer Experience Insights** transforma conversas com clientes em análises de serviço em tempo real.
