---
id: gail-l-3.1
exam: gcp-gail
lang: pt-br
title: "Superar limitações de modelos de base com grounding, tuning e controles de segurança"
summary: "Limitações comuns da IA generativa e como o Google Cloud combina grounding, RAG, design de prompts, fine-tuning, filtros, Model Armor e supervisão humana."
---

## Cenário

Uma rede regional de saúde lançou um chatbot interno para responder a perguntas dos funcionários sobre licenças médicas e atualizações de codificação clínica. Em duas semanas, a área de RH identificou erros graves. O modelo inventou uma regra antiga de licença parental, respondeu de forma inconsistente a perguntas em espanhol e repetiu linguagem preconceituosa de um trecho de pesquisa colado sem revisão no prompt. Antes de reabrir o piloto, você precisa explicar essas falhas de modelos de base e propor uma arquitetura prática de mitigação com controles do Google Cloud.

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
Employee Question: "What is our updated 2026 parental leave policy for part-time staff?"

Layer 1: Input Protection (DLP API + Model Armor)
  -> Screen prompt for jailbreak patterns and redact any employee SSN or health IDs.

Layer 2: Grounding (RAG Engine on Gemini Enterprise Agent Platform)
  -> Retrieve 2026 HR Policy Handbook chunks; attach source links for auditability.
  -> Eliminates reliance on outdated training cutoff data.

Layer 3: Guided Generation (System Instructions + Configurable Safety Filters)
  -> Enforce neutral, policy-faithful tone and respond in the employee's language.
  -> Set safety thresholds and keep inputs inside supported token limits.

Layer 4: Output Verification and HITL Escalation
  -> Gemini as a Filter checks answer against retrieved HR policy for hallucinations.
  -> If confidence is low or case involves an unusual leave exception (edge case),
     route draft and cited policy sections to an HR specialist for human review.
```

Cada camada trata uma causa: DLP e Model Armor bloqueiam injeção e vazamento, RAG corrige informação desatualizada, system instructions aumentam a consistência entre idiomas e a revisão humana cuida de casos extremos de alto risco.

## Erros comuns

- **Usar fine-tuning para inserir fatos que mudam rapidamente.** Fine-tuning ensina estilo, formato e padrões do domínio. Para políticas e preços atuais e auditáveis, use RAG ou grounding.
- **Supor que system instructions impedem prompt injection.** Elas orientam o modelo, mas ataques ainda são possíveis. Ative camadas independentes como Model Armor e filtros configuráveis.
- **Avaliar justiça apenas em inglês.** Teste implantações multilíngues em cada idioma e dialeto suportado.
- **Exceder limites de tokens em entradas longas.** Ultrapassar limites pode contornar classificadores e prejudicar o raciocínio.
- **Automatizar decisões de alto impacto sem revisão.** Casos extremos em saúde, finanças ou RH precisam de verificação humana antes de qualquer ação.

## Foco no exame

- Relacione limites de modelos de base (conhecimento desatualizado, alucinações, qualidade dos dados, vieses, casos extremos e pouca especialização) às respectivas mitigações.
- Saiba escolher design de prompts (rápido, poucos dados), fine-tuning (SFT para tarefas rotuladas, Preference para tom, RLFT para raciocínio) ou grounding e RAG (fatos atuais verificáveis e citações).
- Reconheça opções do Google Cloud: Grounding with Google Search, Agent Search, RAG Engine e Web Grounding for Enterprise.
- Lembre as camadas: filtros padrão e configuráveis, system instructions, Model Armor, DLP API, Gemini as a Filter e C2PA Content Credentials.
- Identifique a necessidade de intervenção humana quando saídas automatizadas envolvem casos extremos ou afetam direitos individuais.

## Resumo

- Modelos de base têm limites de conhecimento, alucinações, sensibilidade à qualidade dos dados, vieses, qualidade multilíngue desigual e erros em casos extremos.
- Grounding e RAG ancoram respostas em fontes verificáveis da Web ou da empresa e fornecem links de auditoria.
- Prompt engineering acelera a iteração; fine-tuning (SFT, Preference, RLFT) adapta comportamento a tarefas especializadas e pode reduzir prompts.
- A segurança em camadas combina instruções e filtros configuráveis com Model Armor, remoção de dados sensíveis com DLP, Gemini as a Filter e testes contínuos.
- Supervisão humana significativa continua necessária para casos extremos e decisões que afetam direitos individuais.
