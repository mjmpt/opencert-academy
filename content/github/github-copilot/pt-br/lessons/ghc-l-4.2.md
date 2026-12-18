---
id: ghc-l-4.2
exam: github-copilot
lang: pt-br
title: "Princípios de engenharia de prompt para precisão e desempenho"
summary: Aplique princípios fundamentais de engenharia de prompt, incluindo especificidade, decomposição, restrições positivas, definição de papel e seleção de modelo para otimizar o desempenho do Copilot.
---

## Cenário

Uma equipe de engenharia percebe que o Copilot Chat frequentemente fornece explicações lentas e extensas ou ignora requisitos sutis de desempenho e tratamento de erros em tarefas de migração de banco de dados. Um desenvolvedor escreve prompts cheios de regras negativas ("não use loops lentos, não escreva código bagunçado, não omita erros"), enquanto outro usa um modelo de raciocínio pesado para cada verificação simples de sintaxe, esgotando os créditos mensais de IA cedo na sprint. Você precisa aplicar princípios fundamentais de engenharia de prompt que melhorem tanto a precisão da saída quanto a eficiência de execução.

## O que você precisa saber

### Princípios fundamentais de engenharia de prompt

A engenharia de prompt é o design sistemático de entradas para que o GitHub Copilot produza respostas precisas, concisas e verificáveis com o mínimo de idas e vindas (e menos tokens ou créditos de IA desperdiçados):

1. **Clareza e especificidade**: Substitua adjetivos subjetivos ("rápido", "limpo", "seguro") por critérios concretos de engenharia ("use busca O(1) em dicionário", "valide entradas com Zod", "retorne HTTP 422 em falha de validação").
2. **Decomposição de tarefas (dividir para conquistar)**: Prompts grandes com múltiplas preocupações sobrecarregam a atenção e aumentam as taxas de erro. Divida um recurso em estágios sequenciais: projetar estruturas de dados, gerar lógica principal, adicionar tratamento de erros de casos extremos e depois escrever testes.
3. **Enquadramento positivo em vez de proibições apenas negativas**: Dizer a um LLM apenas o que *não* fazer ("não use recursão", "não use bibliotecas obsoletas") ainda deixa dezenas de escolhas indesejadas. Declare positivamente o que ele *deve* usar ("implemente iterativamente usando uma pilha e `collections.deque` da biblioteca padrão do Python").
4. **Definição de papel e persona**: Atribuir uma persona de engenharia focada ("Atue como um DBA PostgreSQL sênior revisando esta migração quanto à contenção de bloqueios e segurança sem tempo de inatividade") direciona o Copilot para casos extremos, terminologia e rigor de revisão adequados ao domínio.
5. **Formato de saída explícito e ganchos de verificação**: Especifique se você deseja um diff unificado, uma lista numerada de verificação, uma única função TypeScript sem texto explicativo ou testes de unidade prontos para colar, reduzindo o inchaço da resposta e o desperdício de tokens.

### Selecionando o modelo e o esforço certos para desempenho

No GitHub Copilot, a escolha do modelo impacta diretamente **velocidade, custo (créditos de IA) e qualidade da resposta**:

- **Modelos leves / de baixa latência**: Melhores para conclusões em linha, perguntas rápidas de sintaxe, geração de boilerplate e edições diretas em um único arquivo em que a resposta abaixo de um segundo importa.
- **Modelos de raciocínio complexo**: Melhores para planejamento arquitetural entre vários arquivos, depuração sutil de concorrência, auditorias de segurança ou refatorações complexas em que um raciocínio em cadeia mais profundo evita erros caros.
- **Auto model selection / Copilot Fusion**: Permite que o Copilot selecione ou roteie entre modelos automaticamente com base nas características da tarefa e nos modelos permitidos pelo administrador, evitando suposições manuais enquanto respeita os limites do plano e da política.

Combinar prompts concisos e bem delimitados com um modelo apropriado reduz o consumo de tokens por turno, acelera as respostas e prolonga as cotas mensais de créditos de IA em toda a equipe.

| Princípio | Hábito fraco de prompt | Prática de prompt elaborado | Benefício de desempenho / qualidade |
| --- | --- | --- | --- |
| Especificidade | "Otimize esta consulta de banco de dados" | "Elimine a consulta N+1 fazendo join entre `orders` e `items` com um índice em `order_id`" | SQL direto e preciso sem adivinhação |
| Decomposição | "Construa autenticação completa, RBAC e UI de auditoria" | Etapa 1: middleware de sessão -> Etapa 2: guarda RBAC -> Etapa 3: testes de unidade | Menos alucinações; incrementos testáveis |
| Enquadramento positivo | "Não use APIs de DOM inseguras nem JS antigo" | "Use `textContent` e módulos ES2022 com tipos estritos em TypeScript" | Implementação alvo sem ambiguidade |
| Definição de papel | "Verifique esta migração" | "Atue como um DBA PostgreSQL verificando riscos de bloqueio de tabela durante deploy sem inatividade" | Expõe riscos de bloqueio e backfill imediatamente |
| Restrições de saída | Pergunta aberta sem restrição | "Retorne apenas um diff unificado e 3 comandos de verificação em lista" | Resposta mais curta, menor uso de tokens e créditos |

## Como funciona na prática

Aplique esses cinco princípios juntos para elaborar um prompt de alto desempenho para revisar e otimizar um script de backfill de banco de dados.

Em vez de um prompt negativo vago ("Não bloqueie tabelas de produção nem deixe isso lento"), escreva um prompt estruturado com persona, restrições positivas, escopo decomposto e formatação compacta de saída:

```text
Act as a senior PostgreSQL engineer focused on zero-downtime production migrations.

Task: Refactor #file:migrations/2026_backfill_invoices.sql to backfill `tenant_uuid` on the 40M-row `invoices` table safely.

Requirements:
1. Update rows in batches of 5,000 ordered by primary key `id`, committing between batches.
2. Add a `CONCURRENTLY` index creation statement for `idx_invoices_tenant_uuid` outside any transaction block.
3. Include a brief 100ms sleep between batches to limit replication lag.

Output format:
- Provide the updated SQL script in one code block.
- Follow with a 3-bullet verification checklist (lock impact, idempotency, rollback plan).
```

Confira por que isso funciona bem em todas as métricas:

- **Precisão em única passagem**: Especificações positivas (`batches of 5,000`, `CONCURRENTLY`, pausa de `100ms`) eliminam de 3 a 4 turnos de esclarecimento posterior.
- **Resposta no tamanho certo**: Pedir um bloco SQL mais 3 itens mantém a saída do modelo compacta, economizando tanto tempo de leitura quanto orçamento de tokens.
- **Acompanhamento iterativo**: Depois que o script SQL estiver correto, a etapa 2 no fluxo decomposto pede ao Copilot para escrever uma pequena consulta de verificação de idempotência ou wrapper de execução simulada em vez de compactar ambos em um único prompt.

Por fim, armazene prompts elaborados recorrentes em `.github/prompts/*.prompt.md` para que toda a equipe reutilize modelos refinados em vez de reinventar a redação do prompt em cada tíquete. Combinar um papel claro, restrições de destino positivas, etapas decompostas e um formato de saída explícito reduz rotineiramente os turnos de acompanhamento pela metade, melhora a precisão em migrações complexas e preserva créditos mensais de IA para trabalhos mais difíceis de depuração. Ao avaliar se um prompt teve bom desempenho, verifique se o Copilot atendeu a todas as restrições na primeira passagem sem inventar abstrações não solicitadas nem violar convenções do repositório.

## Armadilhas comuns

- **Usar apenas instruções negativas ("não use X")**: Dizer a um LLM o que evitar sem dizer o que usar convida antipadrões alternativos e desperdiça tokens.
- **Gastar modelos de raciocínio de alto custo em perguntas triviais de formatação ou sintaxe**: Reserve modelos de raciocínio pesado para planejamento, depuração entre vários arquivos e arquitetura; use seleção automática ou modelos mais rápidos para codificação rotineira.
- **Pedir cinco entregas em um prompt enorme**: Acumular design de esquema, código de API, marcação de frontend e testes em um turno degrada a atenção em cada parte individual.
- **Deixar o formato de saída sem restrição**: Sem orientação de formato, as respostas do chat costumam incluir tutoriais repetitivos redundantes que inflam o uso de tokens e empurram o código principal para baixo.
- **Ignorar o reuso de prompts da equipe**: Resolver um problema difícil de prompt uma vez no chat privado sem salvá-lo em `.github/prompts/` obriga colegas de equipe a repetir créditos de tentativa e erro.

## Foco do exame

- Aplicar os **princípios fundamentais de engenharia de prompt**: clareza/especificidade, decomposição em tarefas menores, enquadramento positivo de instruções, definição de papel/persona e restrições explícitas de saída.
- Entender como a **seleção de modelo** (baixa latência versus raciocínio complexo versus Auto/Copilot Fusion) equilibra velocidade de resposta, precisão e consumo de créditos de IA.
- Reconhecer por que elaborar prompts concisos e de alto sinal reduz idas e vindas e melhora a precisão na primeira passagem.

## Resumo

- A engenharia de prompt eficaz substitui desejos vagos e regras apenas negativas por requisitos específicos, formulados positivamente, e formatos claros de saída.
- Decompor tarefas complexas de engenharia em etapas sequenciais evita sobrecarga de contexto e produz código mais confiável.
- A definição de papel direciona o Copilot para prioridades específicas do domínio, como segurança de bloqueios em banco de dados ou endurecimento de segurança.
- Associar a complexidade da tarefa ao modelo certo (baixa latência, raciocínio ou Auto) otimiza tanto a latência quanto a eficiência de créditos de IA.
