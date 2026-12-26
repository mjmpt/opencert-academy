---
id: gail-l-2.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.2
lang: pt-br
title: 'IA generativa no trabalho diário: Gemini Enterprise, Gemini Notebook for business e Workspace'
summary: Como Gemini para consumidores, edições Gemini Enterprise, Agent Gallery, Gemini Notebook for business e Gemini para Workspace e Cloud
  atendem públicos diferentes.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/enterprise/docs
  title: What is Gemini Enterprise?
  checked: 2026-12-06
  expect:
  - multimodal search interface
  - prebuilt connectors
- url: https://docs.cloud.google.com/gemini/enterprise/docs/editions
  title: Compare editions of Gemini Enterprise
  checked: 2026-12-06
  expect:
  - Consumer Gemini
  - Workforce Identity Federation
- url: https://docs.cloud.google.com/gemini/enterprise/docs/choose-product
  title: Gemini Notebook for business, Gemini Enterprise, or both?
  checked: 2026-12-06
  expect:
  - Gemini Notebook for business
  - Enterprise-wide search
- url: https://docs.cloud.google.com/gemini/enterprise/docs/agent-gallery
  title: Browse agents with Agent Gallery
  checked: 2026-12-06
  expect:
  - Agent Gallery
  - Workflow Builder
- url: https://docs.cloud.google.com/gemini/docs/overview
  title: Google Cloud with Gemini overview
  checked: 2026-12-06
  expect:
  - Gemini Cloud Assist
  - Gemini Code Assist
  - Gemini in BigQuery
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
Uma rede varejista de médio porte concluiu uma pesquisa interna e descobriu que funcionários colam contratos de fornecedores no site gratuito do Gemini para consumidores. Engenheiros pedem ajuda de IA no BigQuery e no editor de código. A equipe de merchandising quer um assistente que pesquise SharePoint, Jira Cloud e ServiceNow sem expor pastas executivas aos gerentes das lojas. A equipe jurídica precisa de um espaço isolado em que as respostas usem somente 30 PDFs de compliance aprovados. Em uma reunião de compras na segunda-feira, a liderança de TI pede um mapa claro das diferenças entre Gemini para consumidores, Gemini Enterprise, Gemini Notebook for business, Gemini for Google Workspace e Gemini for Google Cloud, além de uma recomendação de compra para cada equipe.
:::

## O que você precisa saber

### Gemini para consumidores e Gemini Enterprise

O aplicativo público Gemini na Web (`gemini.google.com`) e **Gemini Enterprise** atendem públicos diferentes:

- **Gemini para consumidores (`gemini.google.com`)** atende contas pessoais Google (`@gmail.com`). Aplicam-se os termos de consumidor. Conforme as configurações da conta, as interações podem ser analisadas e usadas para melhorar produtos e modelos do Google. O serviço se baseia principalmente na Google Search e em extensões pessoais. Não oferece perímetro VPC, Customer-Managed Encryption Keys (CMEK), registro de auditoria ou controles organizacionais. O suporte vem da Central de Ajuda dos aplicativos Gemini, sem SLAs do Google Cloud.
- **Gemini Enterprise** oferece pesquisa na intranet, assistente de IA e plataforma de agentes para organizações. Prompts, respostas e dados corporativos não são usados para treinar modelos de base e seguem os termos de privacidade empresarial do Google Cloud. Administradores gerenciam identidade e acesso com **IAM**, **Workforce Identity Federation (SSO)** e listas de controle de acesso (ACLs) dos sistemas de origem. As opções incluem **VPC Service Controls**, **CMEK**, **residência de dados** (`us`, `eu` ou `global`), **Access Transparency** e **Cloud Audit Logs**, com SLAs e atendimento do Google Cloud.

### Componentes e Agent Gallery no Gemini Enterprise

Gemini Enterprise conecta dados do Google e de serviços SaaS, como **Confluence**, **Jira Cloud**, **Microsoft SharePoint** e **ServiceNow**, em uma experiência multimodal de pesquisa e ações que respeita permissões:

- **Fontes de dados, data stores e apps.** Cada fonte conectada oferece tipos de entidade, como chamados, anexos, comentários e registros de trabalho do Jira. Gemini Enterprise cria um data store por entidade. Um **Gemini Enterprise app** conecta-se a vários data stores; associar vários ao mesmo app permite **blended search**.
- **Assistant, Actions e Skills.** O **assistant** responde a perguntas com base nos data stores e cita as fontes, resume PDFs ou imagens enviados, gera imagens e cria relatórios de pesquisa em fluxo. **Actions** alteram registros nos sistemas conectados, por exemplo, criam eventos do Google Calendar ou editam chamados do Jira Cloud. **Skills** são instruções reutilizáveis e prompts padronizados que equipes criam, salvam e compartilham sem código.
- **Agent Gallery e Workflow Builder.** A **Agent Gallery**, acessada por **Agents** no aplicativo Web, permite pesquisar, filtrar, fixar e executar agentes ou chamá-los em linha com `@agent_name`. Filtros incluem **All**, **Pinned**, **Made by Google**, como **Deep Research**, **Gemini Notebook for business** e **Co-Scientist**; **From your organization**; **Your agents**, criados no **Workflow Builder** como agentes de chat ou fluxos automatizados; e **Marketplace**, com agentes de parceiros do Google Cloud Marketplace que o usuário pode solicitar ao administrador.

### Edições Gemini Enterprise e Gemini Notebook for business

Gemini Enterprise tem cinco edições, conforme o porte da organização, configuração de TI e função do usuário:

- **Gemini Enterprise Business.** Aplicativo SaaS Web em `business.gemini.google` para 1 a 500 usuários, com 25 GiB de armazenamento compartilhado e indexação por usuário. Administradores não precisam do console do Google Cloud, números de projeto ou funções IAM no projeto.
- **Gemini Enterprise Standard e Plus.** Exigem pelo menos um usuário e oferecem armazenamento compartilhado de 30 GiB por usuário no Standard ou 75 GiB no Plus. Incluem acesso ao console do Google Cloud, criação e publicação de notebooks **Gemini Notebook for business**, agentes personalizados com código completo, ferramentas de desenvolvedor de IA e o ecossistema completo de conectores. **Plus** oferece acesso prioritário aos modelos Gemini mais recentes.
- **Gemini Enterprise Pay-as-you-go.** Começa com uma licença mínima e cobra armazenamento, indexação e uso por créditos pré-pagos ou fatura mensal, sem compra inicial de um conjunto de licenças.
- **Gemini Enterprise Frontline.** Destina-se a organizações com pelo menos 150 usuários Standard ou Plus e oferece 2 GiB compartilhados por usuário. Usuários podem instalar skills compartilhadas e executar agentes provisionados pelo administrador, mas não podem criar ou carregar skills personalizadas nem usar agentes Made by Google.

**Gemini Notebook for business**, incluído no Standard e Plus ou disponível separadamente, é um assistente de pesquisa e conhecimento com IA para documentos, sites e fontes selecionados. Ao contrário da pesquisa ampla do Gemini Enterprise nos sistemas corporativos, o Notebook limita perguntas e respostas às fontes selecionadas e cria artefatos com um clique, como FAQs, guias de estudo e cronogramas. Também transforma fontes escritas em podcasts de áudio interativos. Os produtos se complementam: usuários encontram documentos nos sistemas da empresa com Gemini Enterprise e os adicionam a um notebook selecionado.

### Gemini for Google Workspace e Gemini for Google Cloud

O Google também integra IA generativa às ferramentas de produtividade e engenharia em nuvem:

- **Google Workspace with Gemini** integra assistência de IA aos fluxos de colaboração do Workspace.
- **Gemini for Google Cloud** integra IA às ferramentas do Cloud para desenvolvedores, operadores e analistas:
- **Gemini Cloud Assist.** Ajuda a projetar, otimizar e operar aplicações na nuvem e a gerenciar configurações de segurança.
- **Gemini Code Assist.** Gera e depura código, escreve testes unitários, sugere otimizações e cria integrações com Salesforce, MySQL e Pub/Sub.
- **Gemini in BigQuery.** Apoia preparação e análise de dados com data canvas, data insights e geração de SQL ou Python.
- **Gemini in Colab Enterprise.** Oferece conclusão de código Python e a ferramenta Help me code em notebooks gerenciados.
- **Gemini in Looker** e **Gemini in Data Studio.** Permitem conversar com dados, criar visualizações e campos calculados, montar agentes de dados, gerar parâmetros LookML ou exportar visuais para Google Slides.

| Oferta | Compradores e usuários | Escopo dos dados e recurso principal | Governança e administração |
|---|---|---|---|
| Gemini para consumidores (`gemini.google.com`) | Pessoas físicas | Google Search e extensões pessoais | Conta `@gmail.com`, termos de consumidor, sem CMEK ou VPC-SC |
| Gemini Enterprise | Organizações que precisam de pesquisa, assistente e agentes | Pesquisa combinada em apps SaaS, Actions, Agent Gallery e Workflow Builder | SSO, IAM, ACLs de origem, VPC-SC, CMEK e Cloud Audit Logs; SaaS na edição Business |
| Gemini Notebook for business | Pesquisadores, equipes de projeto e criadores | Perguntas e respostas, FAQs, cronogramas e podcasts limitados às fontes do notebook | Controle de acesso aos dados, não usados para treinar modelos externos |
| Gemini for Google Cloud | Desenvolvedores Cloud, engenheiros de dados, analistas e operadores | Assistência integrada ao console, Code Assist, BigQuery, Colab Enterprise, Looker e Data Studio | Governança e compliance do projeto Google Cloud |

## Como funciona na prática

A equipe de compras transforma os resultados da pesquisa em um guia que encaminha cada departamento à ferramenta certa sem expor dados:

```text
FOLHA DE DECISÃO DE ROTEAMENTO DE COMPRADORES DO GRUPO VAREJISTA

1. Bloqueie a colagem de contratos da empresa em gemini.google.com de consumidor.
   Motivo: os termos para consumidores não oferecem ACLs empresariais, CMEK, VPC-SC nem garantias de não treinamento.

2. Merchandising e operações de loja -> Gemini Enterprise (Plus + Frontline)
   * Merchandising (Plus): conecta SharePoint, Jira Cloud e ServiceNow com aplicação de ACL.
   * Gerentes de loja (Frontline, base Standard/Plus de 150+): executam somente agents provisionados pelo administrador.

3. Pesquisa jurídica de conformidade -> Gemini Notebook for business (incluído no Plus)
   * Crie um notebook selecionado com os 30 PDFs de conformidade aprovados.
   * As respostas ficam restritas a esses 30 documentos; gere FAQs e cronogramas com um clique.

4. Equipes de dados e engenharia -> Gemini for Google Cloud
   * Analistas de BigQuery usam Gemini in BigQuery para preparação de dados com SQL e Python.
   * Desenvolvedores de aplicativos usam Gemini Code Assist e Gemini Cloud Assist.
```

Cada público recebe os recursos necessários dentro dos limites empresariais de privacidade, identidade e cobrança.

:::predict Um comprador precisa comparar três propostas aprovadas de fornecedores. Um rascunho bem elaborado inclui um preço de uma concorrência anterior. O que o comprador deve mudar primeiro?
Limite a comparação às três propostas atuais. Solicite a página de origem de cada preço e depois verifique moeda, quantidade e datas de validade antes de compartilhar a tabela.
:::

:::warning Erros comuns
- **Usar Gemini para consumidores com documentos internos.** Contas pessoais não oferecem IAM empresarial, ACLs de origem, CMEK, VPC Service Controls ou proteções de SLA do Google Cloud. As interações também podem ser analisadas conforme os termos de consumidor.
- **Confundir Gemini Enterprise e Gemini Notebook for business.** Use Gemini Enterprise quando funcionários não sabem em qual sistema está a resposta ou precisam de agentes que executem ações. Use Notebook quando as respostas devem ficar limitadas a fontes selecionadas.
- **Comprar licenças Frontline sem atender ao requisito.** Gemini Enterprise Frontline exige 150 ou mais usuários Standard ou Plus e impede que usuários carreguem skills personalizadas ou usem agentes Made by Google.
- **Exigir configuração completa do Cloud para pequenas empresas.** Organizações com 1 a 500 usuários que não queiram administrar projetos e IAM no nível do projeto podem usar **Gemini Enterprise Business**, aplicativo SaaS em `business.gemini.google`.
- **Tratar Gemini for Google Cloud como pesquisa na intranet.** Gemini Cloud Assist, Gemini Code Assist e Gemini in BigQuery aceleram tarefas técnicas em nuvem. Não substituem a pesquisa empresarial em SaaS nem as galerias de agentes.
:::

:::exam-lens Foco no exame
- Compare **Gemini para consumidores (`gemini.google.com`)** e **Gemini Enterprise** em privacidade, identidade (SSO e ACLs ou `@gmail.com`), segurança (VPC-SC, CMEK e registros de auditoria), grounding e SLAs.
- Conheça os componentes do **Gemini Enterprise**: data stores, blended search, assistant, actions, skills, Agent Gallery e Workflow Builder, além das edições Business, Standard, Plus, Pay-as-you-go e Frontline.
- Compare **Gemini Notebook for business**, com fontes selecionadas, respostas limitadas, artefatos rápidos e áudio interativo, à pesquisa ampla e às ações de agentes do **Gemini Enterprise**. Saiba como se complementam.
- Reconheça **Google Workspace with Gemini** e os produtos **Gemini for Google Cloud**: Gemini Cloud Assist, Gemini Code Assist, Gemini in BigQuery, Gemini in Colab Enterprise, Gemini in Looker e Gemini in Data Studio.
:::

## Resumo

- **Gemini para consumidores** atende pessoas sob termos de consumidor. **Gemini Enterprise** oferece pesquisa com permissões, assistente, actions e agentes com segurança e SLAs do Google Cloud.
- **Gemini Enterprise** conecta dados Google e SaaS por data stores de entidades, blended search, Actions, Skills e Agent Gallery.
- As cinco edições do **Gemini Enterprise** atendem portes, necessidades de governança e funções diferentes.
- **Gemini Notebook for business** pesquisa fontes escolhidas e cria cronogramas, FAQs e podcasts, complementando a descoberta ampla do Gemini Enterprise.
- **Google Workspace with Gemini** apoia tarefas diárias do Workspace. **Gemini for Google Cloud** integra ajuda a Cloud Assist, Code Assist, BigQuery, Colab Enterprise, Looker e Data Studio.
