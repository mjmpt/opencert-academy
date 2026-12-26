---
id: gail-l-4.3b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.3
- gail-4.2
lang: pt-br
title: 'Governança diária de IA generativa: filtros, revisão humana e verificações de implantação'
summary: Como combinar filtros de segurança, supervisão humana, governança do Agent Identity e avaliação contínua em uma lista operacional repetível.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/safety-overview
  title: Safety in Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Multi-layered approach
  - Continuous safety evaluation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/configure-safety-filters
  title: Safety and content filters
  checked: 2026-12-06
  expect:
  - Jailbreak classifier
  - Citation filter
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/safety
  title: Safety (Responsible AI)
  checked: 2026-12-06
  expect:
  - Brand safety risks
  - Gemini as a Filter
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/agent-identity-overview
  title: Agent Identity overview
  checked: 2026-12-06
  expect:
  - Identity and permission lifecycle
  - audit logs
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
Seis semanas após lançar um assistente de RH e um agente de suporte, a equipe de operações detecta três problemas. Após uma mudança no prompt, o agente recomendou um concorrente. Regras rígidas bloquearam duas respostas legítimas sobre políticas de RH. Um projeto reutilizou a configuração de outro agente e herdou permissões antigas. A diretoria pede ao responsável pela governança rotinas diárias de moderação, revisão humana e compartilhamento de agentes, além de uma lista de verificação para cada implantação.
:::

## O que você precisa saber

### Filtros de segurança em camadas e políticas de moderação de conteúdo

Aplicativos de IA em produção enfrentam quatro categorias distintas de risco: **riscos de conteúdo** (palavrões, violência e sexualização), **riscos à marca** (tom incompatível, endosso de concorrentes e dano à reputação), **riscos de alinhamento** (saídas irrelevantes ou imprecisas) e **riscos de segurança e privacidade** (vazamento de dados sensíveis, injeção de prompt e jailbreak). Como um único controle não resolve os quatro, o Agent Platform recomenda uma abordagem em camadas:

- **Filtros padrão do modelo e não configuráveis.** Oferecem proteção básica contra CSAM e reprodução de conteúdo protegido por direitos autorais em fluxos de baixo risco, embora atacantes motivados ainda possam tentar jailbreaks.
- **Instruções do sistema junto com filtros de conteúdo configuráveis.** Instruções do sistema orientam a voz da marca e proíbem temas fora dos limites, como comparações com concorrentes ou política. Filtros configuráveis bloqueiam discurso de ódio, assédio, conteúdo sexualmente explícito e conteúdo perigoso em limites ajustáveis. Lembre-se: eles verificam respostas geradas, não prompts de usuários, e ficam `OFF` por padrão a partir de `gemini-3.5-flash`.
- **Sensitive Data Protection (API DLP) e Model Armor.** DLP mascara, remove ou tokeniza dados sensíveis nas entradas e saídas e aplica listas personalizadas de palavras bloqueadas. Model Armor inspeciona prompts e respostas contra injeção de prompt, jailbreak, malware e exposição de dados sensíveis.
- **Gemini as a Filter.** Para avaliar riscos sutis à marca, desalinhamento de agentes, deriva do modelo ou entradas multimodais, como texto, imagens, vídeo e áudio, a equipe pode fazer uma segunda chamada a um modelo rápido e econômico, como Gemini Flash ou Gemini Flash-Lite, para verificar a segurança segundo políticas próprias. Isso aumenta custo e latência, então reserve o recurso para fluxos voltados a usuários e de alta exposição.

### Revisão humana e avaliação contínua de segurança

Filtros automatizados às vezes geram falsos positivos, bloqueando conteúdo seguro, ou falsos negativos, deixando passar danos sutis. A governança diária exige ciclos de revisão humana e testes contínuos, não apenas regras estáticas:

- **Calibre limites e encaminhe casos.** Revise exemplos de falsos positivos e negativos com responsáveis pelo domínio antes de tornar os limites mais rígidos ou mais flexíveis. Encaminhe casos de alto impacto ou incertos para revisão humana.
- **Execute avaliações contínuas de segurança.** Táticas de ameaça e versões de modelos mudam. Portanto, programe avaliações de desenvolvimento e garantia, red teaming, avaliações externas e testes de benchmark. O serviço de avaliação de IA generativa do Agent Platform ajuda a medir segurança de conteúdo e da marca, relevância, viés e equidade, veracidade e resistência a ataques adversariais, incorporando os resultados a melhorias iterativas.

### Compartilhamento, governança e desativação de agentes

Quando equipes criam e compartilham agentes entre departamentos, a governança precisa abranger identidades, acesso a ferramentas e mudanças no ciclo de vida:

- **Catalogue e inspecione agentes compartilhados.** Agent Identity trabalha com **Agent Registry**, que cataloga ferramentas e destinos aprovados, e **Agent Gateway**, que aplica políticas de acesso e inspeciona o tráfego de rede.
- **Separe autoridade do agente e do usuário.** Com Agent Identity e Agent Identity auth manager, administradores controlam quais aplicativos de terceiros o agente acessa por OAuth ou chaves de API, consultam acesso delegado por usuários finais, revogam permissões delegadas e rastreiam nos registros de auditoria tanto o SPIFFE ID do agente quanto o usuário que iniciou a ação.
- **Aplique limites rígidos.** Combine políticas IAM allow e Deny com Principal Access Boundary (PAB) e VPC Service Controls para restringir agentes aos recursos designados.
- **Gerencie o ciclo de permissões em atualizações e exclusões.** Excluir um agente não remove automaticamente vínculos IAM referentes ao principal; eles permanecem como concessões inativas e devem ser removidos durante a desativação. Da mesma forma, excluir e implantar novamente um agente, mesmo com o mesmo nome de exibição e código, cria novo ID de recurso e novo principal SPIFFE. Os vínculos IAM anteriores não são transferidos e as permissões devem ser concedidas novamente com o menor privilégio.

### Lista prática de verificação para implantação de Responsible AI

Antes de promover um prompt, atualização de modelo ou agente de IA generativa para produção, as equipes verificam seis requisitos: avaliação de riscos e uso aceitável; qualidade dos dados e configuração de DLP e privacidade; instruções do sistema com limites de filtro de segurança testados; limites do Model Armor e Agent Identity; escalonamento com participação humana para saídas de alto impacto; e avaliação contínua programada após o lançamento.

| Camada de segurança ou governança | Protege contra | Compromisso ou limite | Papel operacional diário |
|---|---|---|---|
| Filtros padrão não configuráveis | CSAM e reprodução de conteúdo protegido por direitos autorais | Sozinhos, não aplicam regras da marca nem impedem jailbreaks | Proteção básica em todas as chamadas Gemini |
| Filtros configuráveis + instruções do sistema | Danos predefinidos e temas incompatíveis com a marca | Filtros examinam apenas respostas e podem gerar falsos positivos | Proteção principal em apps internos e externos |
| Sensitive Data Protection (API DLP) | Vazamento de PII e palavras personalizadas proibidas | Adiciona latência e pode bloquear demais se as listas forem amplas | Inspeção de entrada e saída em fluxos com dados sensíveis |
| Model Armor | Injeção de prompt, jailbreak, vazamentos e malware | Serviço pago que adiciona latência de inspeção no gateway | Política empresarial do gateway de entrada e saída |
| Gemini as a Filter | Riscos sutis à marca, deriva e danos multimodais | Custo e latência de uma chamada adicional ao modelo | Assistentes e agentes de alto risco voltados a usuários |

## Como funciona na prática

A pessoa responsável pela governança publica uma lista padrão de implantação e operações que cada unidade de negócio deve concluir antes de implantar ou atualizar um agente no Gemini Enterprise Agent Platform.

```text
Lista de verificação diária para implantação de IA responsável (conjunto de RH e suporte)

[Etapa 1: prontidão de risco e dados]
- Classifique os riscos do caso de uso (conteúdo, marca, alinhamento, segurança/privacidade)
- Verifique se as fontes de fundamentação estão atualizadas; habilite a verificação DLP se houver PII

[Etapa 2: alinhamento de moderação e proteções]
- Defina instruções de sistema para o tom da marca e tópicos restritos (sem endosso a concorrentes)
- Configure os limites dos filtros de conteúdo (teste consultas benignas de RH para limitar falsos positivos)
- Habilite Model Armor no Agent Gateway para triagem de entrada e saída
- Adicione Gemini como um Filter (Flash-Lite) somente para fluxos de suporte externos voltados ao cliente

[Etapa 3: compartilhamento de agentes e ciclo de vida da identidade]
- Atribua uma Agent Identity dedicada (sem contas de serviço compartilhadas); aplique a política PAB
- Registre ferramentas aprovadas no Agent Registry; verifique se os logs de auditoria capturam usuário + ID SPIFFE
- Regra de desativação: remova as associações IAM inativas ao aposentar ou substituir um agente

[Etapa 4: revisão humana e operações contínuas]
- Defina um caminho de escalonamento humano para decisões de baixa confiança ou sensíveis à política
- Agende testes recorrentes de red team e execuções do serviço de avaliação de Gen AI após cada atualização
```

:::predict Um novo filtro bloqueia respostas inadequadas, mas encaminha dúvidas rotineiras sobre licença para uma fila de revisão que agora demora três dias. Que evidência deve orientar o próximo lançamento?
Amostre respostas bloqueadas e liberadas, meça bloqueios incorretos e riscos não detectados e compare o tempo de revisão com a meta de serviço. Teste qualquer ajuste em um grupo limitado, com responsável pelo rollback, antes de ampliar o acesso.
:::

:::warning Erros comuns
- **Supor que os filtros configuráveis bloqueiam por padrão nos modelos novos.** Em `gemini-3.5-flash` e posteriores, filtros de conteúdo configuráveis ficam `OFF` inicialmente, a menos que sejam configurados explicitamente.
- **Manter vínculos IAM antigos após retirar ou reimplantar um agente.** Vínculos antigos persistem como concessões inativas. Agentes reimplantados recebem novos IDs e precisam de novas concessões de menor privilégio.
- **Usar Gemini as a Filter em todos os casos sem considerar custo e latência.** Uma segunda chamada ao modelo em cada turno aumenta o gasto e o tempo de resposta. Use-a quando verificações multimodais ou de nuances justificarem o custo adicional.
- **Confiar apenas em instruções do sistema contra atacantes motivados.** Sem camadas independentes, como filtros configuráveis e Model Armor, modelos ainda podem ser enganados por injeções de prompt ou jailbreaks.
- **Pular avaliações após mudanças de prompt ou modelo.** A avaliação contínua é essencial, pois pequenas alterações podem criar deriva de segurança da marca ou falsos positivos.
:::

:::exam-lens Foco no exame
- Relacione as quatro áreas de risco, conteúdo, segurança da marca, alinhamento e segurança/privacidade, às camadas do Agent Platform: filtros padrão, instruções do sistema, filtros configuráveis, DLP, Model Armor e Gemini as a Filter.
- Saiba os compromissos operacionais de cada camada, incluindo latência, custo, falsos positivos e negativos e cobertura de prompts versus respostas.
- Entenda como Agent Identity, Agent Registry, Agent Gateway, registros de auditoria e limpeza do ciclo de vida IAM governam compartilhamento e desativação de agentes.
- Saiba o papel da supervisão humana e dos tipos de avaliação contínua, desenvolvimento, garantia, red teaming, avaliações externas e testes de benchmark, na governança diária.
:::

## Resumo

- A governança diária de IA exige defesa em camadas para riscos de conteúdo, segurança da marca, alinhamento, segurança e privacidade.
- Combine instruções do sistema e filtros configuráveis com Sensitive Data Protection, Model Armor e verificações seletivas de Gemini as a Filter, considerando risco e limites de latência.
- Governe agentes compartilhados com identidades SPIFFE dedicadas, Agent Registry, Agent Gateway, registros de auditoria e limpeza rigorosa de IAM ao substituir ou retirar agentes.
- Combine revisão humana com red teaming programado e avaliações do serviço de IA generativa para detectar cedo deriva, vieses e falsos positivos.
- Use uma lista repetível para garantir que cada implantação ou atualização de prompt cumpra os padrões de segurança e Responsible AI.
