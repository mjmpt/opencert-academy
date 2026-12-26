---
id: gail-l-3.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.1
lang: pt-br
title: Superar limitações de modelos de base com grounding, tuning e controles de segurança
summary: Limitações comuns da IA generativa e como o Google Cloud combina grounding, RAG, design de prompts, fine-tuning, filtros, Model Armor
  e supervisão humana.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/responsible-ai
  title: Responsible AI
  checked: 2026-12-06
  expect:
  - Bias amplification
  - Limited domain expertise
  - Edge cases
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/overview
  title: Grounding overview
  checked: 2026-12-06
  expect:
  - Reduces model hallucinations
  - Web Grounding for Enterprise
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
  title: Introduction to tuning
  checked: 2026-12-06
  expect:
  - Supervised fine-tuning
  - Preference tuning
  - Parameter-efficient tuning
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/safety-overview
  title: Safety in Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Model Armor
  - Gemini as a Filter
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
Uma rede regional de saúde lançou um chatbot interno para responder a perguntas dos funcionários sobre licenças médicas e atualizações de codificação clínica. Em duas semanas, a área de RH identificou erros graves. O modelo inventou uma regra antiga de licença parental, respondeu de forma inconsistente a perguntas em espanhol e repetiu linguagem preconceituosa de um trecho de pesquisa colado sem revisão no prompt. Antes de reabrir o piloto, você precisa explicar essas falhas de modelos de base e propor uma arquitetura prática de mitigação com controles do Google Cloud.
:::

## O que você precisa saber

### Limitações comuns dos modelos de base

Modelos de base aprendem padrões em grandes conjuntos de dados. Isso gera fluência ampla, mas também falhas previsíveis em ambientes empresariais. Conhecer esses limites ajuda a escolher proteções antes da implantação:

- **Limite de conhecimento.** Um modelo pré-treinado conhece apenas informações presentes nos dados até o treinamento. Não verifica sozinho mudanças recentes de políticas, preços atuais ou eventos.
- **Alucinações.** Sem contexto verificado, o modelo pode produzir texto fluente e confiante, porém incorreto, irrelevante ou sem sentido.
- **Dependência e qualidade dos dados.** A precisão, estrutura e parcialidade dos prompts e documentos moldam a saída. Entradas ruins ou mal estruturadas resultam em respostas ruins.
- **Amplificação de vieses e desigualdade.** Modelos podem reforçar preconceitos dos dados de treinamento. Como benchmarks e avaliações de justiça tendem a focar inglês, a qualidade pode variar em outros idiomas e dialetos pouco representados.
- **Casos extremos e pouca especialização.** Situações raras podem levar a excesso de confiança ou interpretação incorreta. Sem conhecimento específico, respostas sobre áreas técnicas podem ser superficiais.
- **Limites de tokens de entrada e saída.** Cada modelo tem um máximo. Ultrapassá-lo pode comprometer classificadores de segurança, confiabilidade e proteção.

### Grounding e RAG para precisão factual

Grounding conecta as respostas a fontes verificáveis, em vez de depender só da memória pré-treinada. Na Gemini Enterprise Agent Platform, fundamenta respostas em fatos externos, reduz alucinações, ancora respostas em dados empresariais e permite auditoria por links de suporte às fontes.

O Google Cloud oferece opções conforme a localização dos fatos confiáveis:

- **Grounding with Google Search e Google Maps.** Conecta modelos a conhecimento geral, atualidades públicas ou contexto geográfico.
- **Web Grounding for Enterprise e Parallel web search.** Oferecem índice Web com controles para setores regulados ou índice otimizado para LLMs com fatos atuais.
- **Grounding with Agent Search na Gemini Enterprise Agent Platform.** Usa geração aumentada por recuperação (RAG) em dados de sites ou documentos do Agent Search.
- **Grounding with RAG Engine na Gemini Enterprise Agent Platform.** É um serviço RAG gerenciado e configurável para documentos privados, com opções de Elasticsearch ou API de pesquisa própria.

RAG muda a resposta no momento da consulta sem retreinar os pesos do modelo. Recuperar trechos relevantes e atuais para o prompt trata diretamente limites de conhecimento e falta de fatos empresariais.

### Design de prompts ou fine-tuning

Se o problema for formato, tom ou raciocínio especializado, e não fatos atuais ausentes, a equipe escolhe entre prompt engineering e tuning de modelo. Prompts exigem pouca configuração e funcionam bem quando há poucos exemplos rotulados ou é preciso prototipar rápido. Instruções, restrições e exemplos claros resolvem muitos problemas de formato e comportamento.

Se isso não bastar, **model tuning** adapta modelos Gemini com conjuntos de dados da tarefa. Pode aumentar a precisão e robustez em tarefas especializadas, alinhar sintaxe e regras do domínio e reduzir latência e custo de inferência, pois instruções few-shot longas não precisam ser repetidas. A Agent Platform oferece dois níveis de recursos e três métodos:

- **Parameter-efficient tuning e full fine-tuning.** O tuning eficiente em parâmetros (adapter tuning) atualiza poucos parâmetros com menor custo e rapidez; o fine-tuning completo atualiza todos para tarefas complexas, com maior custo de computação e serviço.
- **Supervised fine-tuning (SFT).** Usa centenas ou milhares de pares rotulados para ensinar formato, classificação, sentimento, extração de entidades ou estilo do domínio.
- **Preference tuning.** Usa pares de exemplos escolhidos e rejeitados por pessoas para alinhar qualidades subjetivas, como utilidade e tom de conversa.
- **Reinforcement learning fine-tuning (RLFT).** Explora trajetórias de raciocínio e otimiza um adaptador LoRA com funções de recompensa, como correspondência textual, Gemini autorater, execução de código Python ou verificadores no Cloud Run, para raciocínio em várias etapas e tarefas verificáveis.

### Camadas de segurança e supervisão humana

Nenhum filtro detecta todos os riscos. A Gemini Enterprise Agent Platform recomenda várias camadas para riscos de conteúdo, segurança da marca, alinhamento e ameaças como prompt injection e vazamento de dados.

| Mitigação | Problema principal | Dados ou configuração | Limite ou custo |
|---|---|---|---|
| Grounding e RAG | Conhecimento desatualizado, alucinações, fatos privados ausentes | Índice Web verificável ou documentos empresariais indexados | A qualidade depende da relevância recuperada |
| Design de prompts e system instructions | Formato incerto, tom da marca, ambiguidade | Instruções, restrições e exemplos opcionais | Ataques podem induzir o modelo a ignorar instruções |
| Fine-tuning (SFT, Preference, RLFT) | Pouco conhecimento do domínio, sintaxe estrita, raciocínio complexo | Dados rotulados ou pares de preferência de qualidade | Exige esforço inicial e não substitui busca de fatos atuais |
| Filtros, DLP e Model Armor | Conteúdo nocivo, prompt injection, jailbreaks, vazamento de PII | Limites, detectores infoType e políticas | Adiciona latência e configurações estritas podem bloquear texto legítimo |
| Revisão humana (HITL) | Casos extremos de alto risco, justiça subjetiva, aprovações | Revisores e regras de encaminhamento | Reduz a velocidade e requer pessoas treinadas |

Para defesa em profundidade, o Google Cloud combina proteções básicas não configuráveis contra CSAM e reprodução de conteúdo protegido com limites configuráveis (`BLOCK_LOW_AND_ABOVE`, `BLOCK_MEDIUM_AND_ABOVE`, `BLOCK_ONLY_HIGH`), **Model Armor** contra prompt injection e jailbreaks, **DLP API** para ocultar dados sensíveis na entrada e saída, **Gemini as a Filter** (um modelo rápido, como Gemini Flash, verifica políticas, marca e alucinações) e **C2PA Content Credentials** em modelos de imagem compatíveis para indicar procedência. Decisões que afetam direitos, como elegibilidade a cuidados médicos ou empréstimos, exigem supervisão humana significativa junto às verificações automatizadas. Ao exibir Markdown ou HTML do modelo no navegador, também higienize a saída, aplique Content Security Policy e proteja os links.

## Como funciona na prática

A rede de saúde substitui o piloto sem grounding por um fluxo em camadas antes de reabrir o acesso:

```text
Pergunta do funcionário: "Qual é a política atualizada de licença parental de 2026 para funcionários de meio período?"

Camada 1: proteção de entrada (DLP API + Model Armor)
  -> Verifique o prompt quanto a padrões de jailbreak e mascare SSN ou IDs de saúde de funcionários.

Camada 2: grounding (RAG Engine no Gemini Enterprise Agent Platform)
  -> Recupere trechos do Manual de políticas de RH de 2026; anexe links de origem para auditoria.
  -> Elimina a dependência de dados desatualizados do limite de treinamento.

Camada 3: geração guiada (instruções do sistema + filtros de segurança configuráveis)
  -> Aplique tom neutro e fiel à política e responda no idioma do funcionário.
  -> Defina limites de segurança e mantenha as entradas dentro dos limites de tokens compatíveis.

Camada 4: verificação da saída e escalonamento HITL
  -> Gemini as a Filter compara a resposta à política de RH recuperada para detectar alucinações.
  -> Se a confiança for baixa ou o caso envolver uma exceção incomum de licença (caso de borda),
     encaminhe o rascunho e as seções de política citadas a um especialista de RH para revisão humana.
```

Cada camada trata uma causa: DLP e Model Armor bloqueiam injeção e vazamento, RAG corrige informação desatualizada, system instructions aumentam a consistência entre idiomas e a revisão humana cuida de casos extremos de alto risco.

:::predict Um manual mudou ontem. O modelo ainda cita a antiga franquia de licença apesar de vários exemplos novos que mostram o tom desejado. O que o suporte deve inspecionar primeiro?
Rastreie o trecho recuperado, a edição e a data de vigência. Remova material substituído da coleção ativa e teste novamente a mesma pergunta. Exemplos de tom não fornecem uma regra ausente.
:::

```oca-lab
{
  "id": "gail-3.1-review",
  "type": "branch",
  "title": "Investigar uma política obsoleta",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O manual atual foi indexado. A recuperação retorna o suplemento regional antigo. O que deve ser verificado?",
      "choices": [
        {
          "label": "Peça uma resposta mais curta.",
          "verdict": "avoid",
          "outcome": "A franquia antiga continua na fonte.",
          "explain": "Um limite de comprimento altera a apresentação."
        },
        {
          "label": "Compare a região e os metadados de validade com a solicitação do funcionário.",
          "verdict": "best",
          "outcome": "A equipe consegue reproduzir a seleção incorreta.",
          "explain": "Um documento pode ser relevante, mas não aplicável.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Nenhum suplemento aprovado cobre a localidade deste funcionário. O que o assistente deve fazer?",
      "choices": [
        {
          "label": "Aplicar a franquia da região mais próxima.",
          "verdict": "avoid",
          "outcome": "A resposta cria um benefício sem respaldo.",
          "explain": "Proximidade geográfica não determina o escopo da política."
        },
        {
          "label": "Encaminhe a pergunta ao responsável pela política.",
          "verdict": "best",
          "outcome": "O funcionário recebe um caminho para uma resposta oficial.",
          "explain": "As evidências disponíveis não estabelecem a elegibilidade local."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar fine-tuning para inserir fatos que mudam rapidamente.** Fine-tuning ensina estilo, formato e padrões do domínio. Para políticas e preços atuais e auditáveis, use RAG ou grounding.
- **Supor que system instructions impedem prompt injection.** Elas orientam o modelo, mas ataques ainda são possíveis. Ative camadas independentes como Model Armor e filtros configuráveis.
- **Avaliar justiça apenas em inglês.** Teste implantações multilíngues em cada idioma e dialeto suportado.
- **Exceder limites de tokens em entradas longas.** Ultrapassar limites pode contornar classificadores e prejudicar o raciocínio.
- **Automatizar decisões de alto impacto sem revisão.** Casos extremos em saúde, finanças ou RH precisam de verificação humana antes de qualquer ação.
:::

:::exam-lens Foco no exame
- Relacione limites de modelos de base (conhecimento desatualizado, alucinações, qualidade dos dados, vieses, casos extremos e pouca especialização) às respectivas mitigações.
- Saiba escolher design de prompts (rápido, poucos dados), fine-tuning (SFT para tarefas rotuladas, Preference para tom, RLFT para raciocínio) ou grounding e RAG (fatos atuais verificáveis e citações).
- Reconheça opções do Google Cloud: Grounding with Google Search, Agent Search, RAG Engine e Web Grounding for Enterprise.
- Lembre as camadas: filtros padrão e configuráveis, system instructions, Model Armor, DLP API, Gemini as a Filter e C2PA Content Credentials.
- Identifique a necessidade de intervenção humana quando saídas automatizadas envolvem casos extremos ou afetam direitos individuais.
:::

## Resumo

- Modelos de base têm limites de conhecimento, alucinações, sensibilidade à qualidade dos dados, vieses, qualidade multilíngue desigual e erros em casos extremos.
- Grounding e RAG ancoram respostas em fontes verificáveis da Web ou da empresa e fornecem links de auditoria.
- Prompt engineering acelera a iteração; fine-tuning (SFT, Preference, RLFT) adapta comportamento a tarefas especializadas e pode reduzir prompts.
- A segurança em camadas combina instruções e filtros configuráveis com Model Armor, remoção de dados sensíveis com DLP, Gemini as a Filter e testes contínuos.
- Supervisão humana significativa continua necessária para casos extremos e decisões que afetam direitos individuais.
