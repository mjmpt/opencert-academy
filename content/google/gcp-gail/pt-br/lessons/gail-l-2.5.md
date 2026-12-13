---
id: gail-l-2.5
exam: gcp-gail
lang: pt-br
title: "Como conectar agentes a ferramentas, APIs e memória"
summary: "Como agentes usam function calling, exemplos do Agent Garden, Memory Bank, APIs do Google Cloud e Agent Studio em comparação com Google AI Studio."
---

## Cenário

Uma seguradora revisa o orçamento trimestral de IA depois que duas equipes criaram protótipos concorrentes para sinistros. Uma usou Google AI Studio com uma chave de API pessoal e pediu ao modelo que deduzisse limites de apólices pela memória. A outra criou um agente na Gemini Enterprise Agent Platform que analisa fotos de acidentes, transcreve chamadas gravadas com reguladores de sinistros, interpreta orçamentos de reparo em PDF, consulta um banco de sinistros e lembra as preferências de contato dos segurados entre visitas. A equipe de segurança quer saber como o segundo agente evita pagamentos não aprovados. Finanças pergunta por que migrar protótipos de Google AI Studio para Agent Studio antes de disponibilizá-los aos clientes.

## O que você precisa saber

### Como agentes usam function calling e repositórios de dados

Um modelo de linguagem isolado gera texto a partir do prompt e dos dados de treinamento. Na Gemini Enterprise Agent Platform, agentes de IA raciocinam e usam ferramentas externas para automatizar fluxos, pesquisar vários sistemas e executar ações controladas. Dois mecanismos conectam o agente a sistemas externos: function calling e servidores Model Context Protocol (MCP).

Function calling, também chamado de uso de ferramentas, fornece ao modelo definições estruturadas de ferramentas externas no formato OpenAPI. Diante de um prompt, o modelo decide se precisa de uma ferramenta e retorna dados estruturados com o nome da função e seus argumentos, sem executar código diretamente. O aplicativo ou runtime do agente executa a função e envia o resultado de volta em uma mensagem `functionResponse`; então o modelo conclui a resposta. Os principais usos são:

- **Buscar dados.** Obter fatos atuais, como conversão de moeda, clima ou trechos de uma base de conhecimento, ou converter linguagem natural em consultas SQL ao BigQuery.
- **Executar ações.** Enviar formulários, atribuir chamados de suporte, atualizar o estado de aplicativos ou transferir uma conversa.

Agentes também se conectam a APIs externas, repositórios privados e caixas de ferramentas de banco de dados pelo Agent Garden e servidores MCP. Como devem respeitar controles de acesso, a Gemini Enterprise Agent Platform combina ferramentas com **Agent Identity**, **Agent Registry** e **Agent Gateway**. Agent Registry é um catálogo central pesquisável de agentes próprios, do Google e de terceiros, além de servidores MCP, nomes de ferramentas MCP e conexões OAuth 2.0 gerenciadas. Agent Identity dá a cada agente implantado um ID exclusivo no formato SPIFFE, para administradores concederem permissões IAM diretamente a buckets do Cloud Storage ou conjuntos de dados do BigQuery. Agent Gateway intercepta chamadas de saída de ferramentas e agentes para aplicar políticas de acesso e inspeção do Model Armor.

### Exemplos de agentes pré-criados no Agent Garden

As equipes não precisam criar cada fluxo de agentes do zero. **Agent Garden** é uma biblioteca selecionada da Gemini Enterprise Agent Platform com exemplos prontos para padrões comuns de IA, como geração aumentada por recuperação (RAG), suporte ao cliente e síntese de pesquisas. Cada exemplo inclui lógica pré-configurada para integração com RAG Engine, Vector Search na Gemini Enterprise Agent Platform e modelos Gemini, além de código no GitHub para personalização.

No console da Agent Platform, a equipe escolhe um exemplo, define projeto, região e modelo e seleciona uma das opções de implantação:

- **Deploy with Agents CLI.** Caminho rápido para uma instância do Agent Runtime, adequado para estudo, prototipagem e testes.
- **Deploy E2E implementation with Application Design Center.** Configuração visual com pouco código e templates como Agent Platform with governance, indicada para produção em escala, com rastreamento de custos FinOps, controle de versões, conformidade e pipelines de CI/CD.
- **Deploy and register to Gemini Enterprise with Agents CLI.** Implanta o agente no Agent Runtime e o registra no Gemini Enterprise, onde usuários da empresa podem encontrá-lo e executá-lo sob governança central.

Depois da implantação, a equipe testa o agente em uma interface de chat, abre o painel de depuração para inspecionar raciocínio e chamadas de ferramentas e usa o menu Tools para conectar repositórios privados ou APIs externas.

### Sessões de curto prazo e Agent Platform Memory Bank

Agentes empresariais falham quando tratam cada conversa como nova ou tentam incluir anos de histórico em um único prompt. A Gemini Enterprise Agent Platform separa estado de curto e longo prazo em dois serviços complementares:

- **Agent Platform Sessions.** Mantém o histórico cronológico de mensagens, respostas e ações de ferramentas (`SessionEvents`) em uma conversa, associado a um ID de usuário.
- **Agent Platform Memory Bank.** Extrai, consolida e armazena dinamicamente memórias de várias sessões. Assim, o agente retém preferências, chamados anteriores e fatos atualizados sem aumentar excessivamente o contexto.

Ao contrário do RAG sobre um repositório estático, o Memory Bank evolui com novas conversas. Oferece busca por similaridade associada a uma identidade, regras de extração personalizáveis, expiração automática por time-to-live (TTL) e condições IAM. Como as memórias persistem, é preciso prevenir **memory poisoning**, em que dados falsos ou maliciosos gravados na memória prejudicam conversas futuras. As defesas recomendadas incluem inspeção do Model Armor, red teaming, execução em sandbox para ações críticas, Customer-Managed Encryption Keys (CMEK), implantação regional para residência de dados e VPC Service Controls.

### Serviços de IA e APIs de dados pré-criados do Google Cloud

Agentes combinam o raciocínio Gemini com serviços especializados e APIs de IA pré-criadas. Em vez de pedir a um modelo geral que transcreva gravações longas ou interprete formulários fiscais, o agente chama APIs específicas e guarda os resultados em serviços gerenciados:

- **Cloud Storage e bancos de dados.** Agentes armazenam áudios, PDFs e outros arquivos em buckets e consultam dados operacionais ou conjuntos de dados do BigQuery com permissões IAM e caixas de ferramentas de banco de dados.
- **Cloud Speech-to-Text.** Integra reconhecimento de fala do Google; o agente envia áudio em streaming, curto ou longo e recebe uma transcrição.
- **Document AI.** Converte documentos não estruturados em campos, tabelas e pares chave-valor estruturados. A equipe escolhe processadores como Enterprise Document OCR, Form Parser, Gemini layout parser para chunks com contexto ou extratores, classificadores e divisores personalizados. Os resultados podem seguir para Cloud Storage, BigQuery e Agent Search.
- **Cloud Natural Language API.** Fornece entendimento de linguagem natural pré-criado para análise de sentimento e entidades, sentimento de entidades, classificação de conteúdo e sintaxe.

### Escolher entre Google AI Studio e Agent Studio

Google AI Studio é uma interface de navegador para a Gemini API (`generativelanguage.googleapis.com`) que usa uma Conta do Google pessoal e chave de API. É útil para experimentos individuais iniciais, mas não oferece SLAs empresariais, certificações de conformidade, capacidade dedicada ou ferramentas MLOps. Além disso, no nível gratuito da Gemini API, prompts e respostas podem ser usados para aprimorar os produtos do Google.

| Dimensão | Google AI Studio (Gemini API) | Agent Studio na Gemini Enterprise Agent Platform |
|---|---|---|
| Endpoint e cadastro | `generativelanguage.googleapis.com` com uma Conta do Google | `aiplatform.googleapis.com` com faturamento do Google Cloud |
| Autenticação e segurança | Chave de API ou OAuth | Contas de serviço IAM, OAuth e Virtual Private Cloud |
| Conformidade e SLAs | Sem SLA ou certificações HIPAA e SOC2 | Suporte empresarial 24/7, SLAs, HIPAA, SOC2, residência de dados, CMEK |
| Acesso a modelos e capacidade | Modelos Google em endpoint global | Modelos Google e de terceiros no Model Garden; Provisioned Throughput |
| Privacidade dos dados | Dados da camada gratuita podem aprimorar produtos Google; os da camada paga não | Prompts, respostas e dados não são usados para aprimorar produtos Google |
| Ciclo de vida e MLOps | Recursos padrão, sem conjunto MLOps | MLOps completo: ajuste, avaliação, Model Monitoring e Model Registry |

Na migração para Agent Studio, habilite as APIs necessárias do Google Cloud, incluindo Gemini Enterprise Agent Platform API, Cloud Storage API, Cloud Logging API, Cloud Monitoring API e Cloud Trace API. Converta prompts baixados para JSON, envie conjuntos de dados de ajuste ao Cloud Storage, treine novamente modelos personalizados na Agent Platform e exclua chaves de API sem uso.

## Como funciona na prática

A equipe de sinistros encaminha cada solicitação por um fluxo controlado de ferramentas antes de gravar dados no banco:

```text
1. Intake (Cloud Storage + Cloud Speech-to-Text + Document AI)
   * Policyholder uploads repair invoice PDF and recorded call audio to Cloud Storage.
   * Agent calls Document AI Form Parser -> extracts line items, vendor, and total.
   * Agent calls Cloud Speech-to-Text -> transcribes audio call to text.
   * Agent calls Cloud Natural Language API -> scores sentiment and detects entities.

2. Context and Memory (Memory Bank + BigQuery via Function Calling)
   * Agent calls Memory Bank RetrieveMemories (scoped to policyholder user ID).
   * Model selects get_policy_coverage(policy_id="POL-4419") using OpenAPI schema.
   * Agent Gateway verifies SPIFFE Agent Identity and Model Armor policy.
   * Runtime queries BigQuery claims table and returns coverage limits in functionResponse.

3. Governed Action (Human Confirmation + Memory Update)
   * Proposed action updates claim status in database -> requires user or adjuster confirmation.
   * After approval, Memory Bank GenerateMemories records preferred contact channel for future sessions.
```

Esse fluxo mantém arquivos sensíveis dentro do perímetro controlado do Google Cloud, encaminha chamadas externas pelo Agent Gateway e separa consultas de leitura das ações que alteram estado.

## Erros comuns

- **Ativar muitas ferramentas ao mesmo tempo.** Dezenas de funções sobrepostas prejudicam a seleção. Mantenha um conjunto focado, idealmente de 10 a 20 ferramentas relevantes, ou escolha-as conforme a conversa.
- **Executar gravações de alto impacto sem validação.** Atualizar um banco ou enviar um pedido sem confirmação do usuário pode gerar erros caros quando os argumentos do modelo estiverem incorretos.
- **Descrever funções e parâmetros de forma vaga.** O modelo depende dos nomes e descrições do schema e de tipos claros, como enums e inteiros, para selecionar ferramentas e fornecer entradas válidas.
- **Manter aplicativos de produção no nível gratuito do Google AI Studio.** Chaves pessoais sacrificam SLAs, conformidade HIPAA e SOC2, controles VPC e compromissos empresariais de privacidade.
- **Ignorar os controles do Memory Bank.** Guardar informações entre sessões sem isolamento regional, TTL e inspeção pelo Model Armor expõe conversas futuras a memory poisoning e violações de conformidade.

## Foco no exame

- Saiba que function calling conecta modelos a sistemas externos para buscar dados e executar ações, enquanto Agent Registry e Agent Gateway governam servidores MCP e o tráfego de ferramentas.
- Reconheça o Agent Garden como origem de exemplos pré-criados, com RAG, caixas de ferramentas de banco de dados e opções empresariais do Application Design Center.
- Diferencie Agent Platform Sessions (histórico de uma conversa) de Agent Platform Memory Bank (personalização de longo prazo entre sessões).
- Associe APIs pré-criadas do Google Cloud às tarefas: Cloud Speech-to-Text para áudio, Document AI para converter documentos em dados estruturados e Cloud Natural Language API para sentimento e entidades.
- Saiba quando migrar do Google AI Studio para Agent Studio: SLAs empresariais, IAM, conformidade HIPAA e SOC2, mais modelos no Model Garden, Provisioned Throughput e MLOps completo.

## Resumo

- Agentes interagem com sistemas externos por function calling definido em OpenAPI, servidores MCP e repositórios privados, com governança de Agent Identity, Agent Registry e Agent Gateway.
- Agent Garden acelera o desenvolvimento com exemplos prontos e permite prototipagem pela CLI ou implantação governada com Application Design Center.
- Agent Platform Sessions mantém o histórico da conversa atual; Agent Platform Memory Bank consolida informações entre sessões com proteções IAM e Model Armor.
- Cloud Storage, BigQuery, Cloud Speech-to-Text, Document AI e Cloud Natural Language API fornecem recursos especializados sem treinamento de ML personalizado.
- Google AI Studio serve a protótipos individuais; Agent Studio na Gemini Enterprise Agent Platform acrescenta segurança empresarial, SLAs, conformidade, capacidade dedicada e MLOps.
