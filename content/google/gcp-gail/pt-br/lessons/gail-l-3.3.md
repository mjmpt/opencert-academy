---
id: gail-l-3.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.3
lang: pt-br
title: 'Grounding das respostas do modelo: Google Search, Agent Search e RAG'
summary: Como conectar respostas do Gemini a dados verificáveis da empresa, de terceiros e de fontes públicas usando Google Search, Agent Search
  e RAG Engine.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/overview
  title: Grounding overview
  checked: 2026-12-06
  expect:
  - Reduces model hallucinations
  - Anchors model responses
  - configurable managed RAG service
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
  title: Grounding with Google Search
  checked: 2026-12-06
  expect:
  - world knowledge
  - Google Search Suggestions
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
  title: Grounding with Agent Search
  checked: 2026-12-06
  expect:
  - Grounding with Agent Search
  - responses include grounding metadata
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
  title: Ground responses using RAG
  checked: 2026-12-06
  expect:
  - Grounding generation API
  - Check grounding API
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
Um banco testa um assistente de perguntas frequentes para gerentes de agência. A equipe de compliance identifica uma falha grave: perguntado sobre uma tarifa alterada três dias antes, o modelo inventa uma política de isenção plausível com base no treinamento estático. O piloto também falha com listas internas de hipotecas em PDFs e não mostra qual documento sustenta cada afirmação. A liderança suspende a implantação e pede uma estratégia de grounding que separe fatos públicos das políticas do banco e forneça links claros para auditoria.
:::

## O que você precisa saber

### O que é grounding e por que ele importa

Modelos de base geram respostas com padrões aprendidos no treinamento. Seu conhecimento tem uma data de corte e não abrange documentos privados da empresa por padrão. Em IA generativa, o embasamento (grounding) conecta a saída do modelo a fontes verificáveis. O acesso a dados específicos vincula a resposta aos fatos e reduz conteúdo inventado.

No Gemini Enterprise Agent Platform, grounding oferece três benefícios:

- **Menos alucinações.** O grounding reduz alucinações do modelo, que ocorrem quando ele produz conteúdo fluente, mas sem base factual.
- **Respostas fundamentadas.** As respostas permanecem ligadas às fontes de dados aprovadas, em vez de depender de padrões genéricos do treinamento.
- **Auditabilidade.** Respostas com grounding podem retornar evidências que incluem links e metadados para mostrar quais trechos das fontes sustentam afirmações específicas.

Quando um prompt usa com sucesso o grounding em um repositório de dados do Agent Search, a resposta inclui `groundingMetadata`. Esses metadados contêm `groundingChunks`, que são os itens de origem recuperados, e `groundingSupport`, que associa trechos da resposta aos índices dos chunks. Modelos mais antigos também retornavam pontuações de confiança de 0 a 1 para cada afirmação, mas essas pontuações não estão disponíveis no Gemini 2.5 e versões posteriores. Se a relevância das fontes for baixa ou as informações estiverem incompletas, os metadados de grounding podem ser omitidos e a resposta não terá grounding.

### Dados internos, dados de terceiros e dados públicos

Escolha a fonte de grounding conforme o local da informação confiável para o caso de uso.

- **Dados internos da empresa.** Políticas internas, catálogos de produtos, manuais de RH e sites de atendimento controlados pela organização. No Gemini Enterprise Agent Platform, esses dados podem ser conectados por Grounding with Agent Search ou Grounding with RAG Engine.
- **Dados de terceiros.** Índices de parceiros externos, índices Web especializados ou sistemas de busca existentes que não são administrados pelo índice público do Google. O Agent Platform oferece Grounding with Elasticsearch, Grounding with your search API, Grounding with Parallel web search, que usa um índice Web otimizado para LLMs, e Web Grounding for Enterprise, com um índice Web projetado para setores altamente regulados e com controles de compliance.
- **Dados públicos.** Informações amplas disponíveis publicamente e eventos atuais na Web aberta, ou contexto geográfico baseado em localização. Grounding with Google Search conecta o modelo ao conhecimento geral da Web, enquanto Grounding with Google Maps adiciona contexto geoespacial.

### Grounding with Google Search

Use Grounding with Google Search para conhecimento geral, ampla cobertura de assuntos ou informações públicas atuais. Ative-o no Agent Studio ou anexe a ferramenta Google Search na Gemini API. Para obter resultados ideais, a documentação recomenda temperatura `1.0`. É possível excluir domínios específicos e personalizar os resultados para a localização geográfica do usuário final usando coordenadas de latitude e longitude.

Três regras operacionais e de política se aplicam ao grounding com Google Search:

- **Google Search Suggestions.** Quando uma resposta inclui Search Suggestions, é necessário exibi-las em aplicativos de produção, a menos que as condições de omissão da página Service Specific Terms and Pricing se apliquem. A API retorna `webSearchQueries` e HTML e CSS compatíveis em `renderedContent`. Exiba a sugestão sem alterações, mantenha-a visível junto à resposta fundamentada e, quando o usuário tocar nela, encaminhe-o diretamente para a página de resultados da Pesquisa, sem telas intermediárias adicionais.
- **Controles do editor e cotas.** Grounding with Google Search não usa páginas da Web que proíbem `Google-Extended` em `robots.txt`. O serviço também tem um limite de um milhão de Grounding Prompts por dia, a menos que você peça um aumento ao suporte do Google Cloud.
- **Combinação de ferramentas e cobrança.** Na Gemini API, não é possível combinar ferramentas de pesquisa, como `googleSearch`, com ferramentas que não são de pesquisa, como chamadas de função ou a ferramenta de recuperação do RAG Engine, na mesma solicitação `generateContent`. Nos modelos Gemini 3, a cobrança ocorre para cada consulta que o Gemini gera e envia à Pesquisa. Um único prompt complexo pode gerar várias consultas.

### Agent Search, RAG Engine e APIs modulares de RAG

Para conteúdo privado da empresa, a prática recomendada é geração aumentada por recuperação (RAG). Um fluxo RAG pesquisa um índice de embeddings que representa o significado do texto original, recupera os trechos mais relevantes e os fornece ao modelo antes da geração.

O Google Cloud oferece dois caminhos gerenciados de RAG e componentes modulares:

- **Grounding with Agent Search.** Usa um mecanismo de pesquisa gerenciado pelo Google, criado em AI Applications. Você cria repositórios de dados a partir de padrões de URL de sites, com regras opcionais de inclusão e exclusão, ou de documentos não estruturados no Cloud Storage, como arquivos PDF, HTML e TXT. É possível configurar a frequência de sincronização e as opções de análise. Uma solicitação de grounding aceita até 10 fontes do Agent Search e pode ser combinada com Grounding with Google Search. O acesso exige a permissão `discoveryengine.servingConfigs.search`, concedida pelas funções IAM Discovery Engine Viewer ou Editor.
- **Grounding with RAG Engine.** É um serviço RAG gerenciado e configurável no Gemini Enterprise Agent Platform, para equipes que querem controlar diretamente os corpora e as opções de recuperação. No Agent Studio, selecione o corpus e defina Top-K Similarity, cujo padrão é 20.
- **APIs de RAG combináveis.** Com a Agent Search Builder API, as equipes montam pipelines de RAG personalizados usando componentes individuais: Grounding generation API, que conecta recuperação e geração; Document layout parser, que combina Document AI e Gemini para documentos complexos; Gemini Enterprise Agent Platform Vector Search, para armazenamento vetorial de alto desempenho; e Check grounding API, que compara a saída do RAG com os fatos recuperados para verificar se as afirmações têm grounding antes de retornar a resposta ao usuário.

| Opção de grounding | Fonte de dados | Modelo de gerenciamento | Melhor uso no negócio |
|---|---|---|---|
| Grounding with Google Search | Dados públicos da Web e conhecimento geral | Índice Web gerenciado pelo Google | Notícias de mercado, fatos públicos e eventos atuais |
| Grounding with Agent Search | Sites da empresa e documentos no Cloud Storage | Mecanismo de pesquisa e repositórios de dados gerenciados pelo Google | Políticas internas, perguntas frequentes de suporte e manuais de produtos |
| Grounding with RAG Engine | Corpora personalizados com recuperação ajustável | Serviço RAG gerenciado e configurável | Equipes que ajustam divisão em chunks e Top-K Similarity |
| Web Grounding for Enterprise | Índice Web regulado | Grounding Web orientado a compliance | Setores altamente regulados que precisam consultar a Web pública |
| Elasticsearch ou API de pesquisa | Índices existentes de terceiros ou da empresa | Índice gerenciado pelo cliente ou parceiro | Organizações que reutilizam infraestrutura de busca estabelecida |

## Como funciona na prática

O banco de varejo define um plano de roteamento para o assistente dos gerentes. Antes de enviar uma pergunta ao Gemini, o aplicativo classifica o tipo de consulta para que cada prompt use a fonte de grounding correta e atenda às regras de auditoria.

```text
Roteamento de consultas do consultor e trilha de verificação

1. Pergunta sobre política interna: "Qual é a regra atual de isenção da tarifa de transferência para contas Premier?"
   -> Fonte: fundamentação com Agent Search (data store: bank-retail-policies-prod)
   -> Verificação: confirme que groundingMetadata retorna groundingChunks e groundingSupport
   -> Saída: a resposta cita a seção 4.2 do PDF da política com um link clicável para a fonte

2. Pergunta sobre mercado público: "O banco central alterou as taxas de referência esta semana?"
   -> Fonte: fundamentação com Google Search (temperature = 1.0, exclude_domains = [])
   -> Verificação: renderize Search Suggestions de renderedContent sem alterações ao lado da resposta
   -> Saída: decisão atual sobre a taxa, com links da Web embutidos e um chip Search Suggestion

3. Rascunho de conformidade de alto risco: "Resuma nossa nova tabela de tarifas para a carta ao cliente."
   -> Fonte: corpus do RAG Engine (Top-K Similarity = 20) + verifique a grounding API
   -> Verificação: confira cada afirmação gerada com os trechos de política recuperados
   -> Saída: libere o rascunho ao consultor somente depois que a verificação de grounding confirmar o suporte
```

Para perguntas sobre regras internas e notícias, o banco usa Agent Search e Google Search. Chamadas de função ficam em outra etapa, pois a Gemini API não combina `googleSearch` com ferramentas não relacionadas à pesquisa na mesma solicitação.

:::predict Um consultor de agência precisa de uma taxa de referência publicada e de uma regra interna de desconto confidencial. De onde deve vir cada parte da resposta?
Consulte uma fonte pública autorizada e datada para a taxa de referência e recupere a regra interna aprovada de acordo com os direitos de acesso do consultor. Cite cada fato separadamente e não faça o cálculo se faltar qualquer dado de entrada.
:::

```oca-lab
{
  "id": "gail-3.3-review",
  "type": "branch",
  "title": "Revisar uma resposta fundamentada",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "As duas citações abrem, mas a página de referência trata do último trimestre. O que precisa mudar?",
      "choices": [
        {
          "label": "Obtenha uma fonte que cubra a data solicitada.",
          "verdict": "best",
          "outcome": "A taxa pode ser verificada no período relevante.",
          "explain": "Um link funcional só comprova disponibilidade.",
          "next": "second"
        },
        {
          "label": "Use o primeiro número da página.",
          "verdict": "avoid",
          "outcome": "A resposta pode aplicar uma taxa desatualizada.",
          "explain": "A posição nos resultados da busca não comprova a data de vigência."
        }
      ]
    },
    "second": {
      "prompt": "O consultor não tem acesso à regra de desconto. O que o assistente pode retornar?",
      "choices": [
        {
          "label": "Deduzir o desconto a partir de um exemplo de outra agência.",
          "verdict": "avoid",
          "outcome": "O resultado não tem uma regra aplicável como fundamento.",
          "explain": "Outra agência pode ter termos diferentes."
        },
        {
          "label": "Forneça a taxa de referência verificada e explique o requisito de acesso.",
          "verdict": "best",
          "outcome": "A parte pública continua sendo útil.",
          "explain": "O cálculo interno requer uma fonte autorizada."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Presumir que o grounding da Pesquisa funciona com qualquer ferramenta.** Combinar `googleSearch` com chamadas de função ou com a ferramenta de recuperação do RAG Engine em uma única chamada `generateContent` falha na Gemini API.
- **Ocultar Search Suggestions.** Omitir as Search Suggestions ou alterar seu estilo viola as regras de exibição em produção, a menos que o caso de uso se enquadre nas condições de Service Specific Terms and Pricing.
- **Pular a etapa Check grounding em saídas sensíveis.** Recuperar chunks, por si só, não garante que cada frase de um resumo permaneça fiel à fonte. A Check grounding API acrescenta uma etapa explícita de verificação.
- **Exceder o limite de 10 repositórios de dados.** Não há suporte para conectar mais de 10 repositórios do Agent Search a uma solicitação de grounding. Consolide coleções relacionadas de documentos em AI Applications.
- **Ignorar as permissões IAM nos repositórios de dados.** Usuários ou principais de serviço sem `discoveryengine.servingConfigs.search` não conseguem recuperar resultados com grounding do Agent Search.
:::

:::exam-lens Foco no exame
- Saiba como o grounding reduz alucinações, vincula as respostas a fontes aprovadas e permite auditoria por meio de `groundingMetadata`.
- Diferencie dados internos da empresa, usados com Agent Search e RAG Engine, índices de terceiros, usados com Elasticsearch, APIs de pesquisa personalizadas e Web Grounding for Enterprise, e dados públicos de interesse geral, usados com Google Search e Google Maps.
- Compare o RAG pré-configurado do Agent Search com o RAG configurável do RAG Engine e com APIs modulares, como Document layout parser, Vector Search, Grounding generation API e Check grounding API.
- Lembre-se das regras de grounding com Google Search: exibição obrigatória de Search Suggestions, temperatura recomendada de 1.0, limite diário de um milhão de prompts e restrições para combinar ferramentas.
:::

## Resumo

- Grounding conecta respostas de IA generativa a fontes verificáveis, reduz alucinações e fornece links para as fontes.
- Use Google Search para conhecimento público geral, Agent Search ou RAG Engine para documentos internos e Web Grounding for Enterprise ou APIs externas de pesquisa para necessidades especializadas de terceiros.
- Agent Search aceita até 10 repositórios de dados com sites ou arquivos não estruturados no Cloud Storage e pode ser combinado com grounding do Google Search.
- APIs modulares de RAG permitem combinar Document layout parser, Vector Search, Grounding generation API e Check grounding API para obter verificações mais rigorosas.
- Siga sempre as regras de produção para Search Suggestions, permissões IAM e combinações de ferramentas da Gemini API.
