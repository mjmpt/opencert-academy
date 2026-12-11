---
id: itil-l-6.1
exam: itil5f
lang: pt-br
title: "IA e o ciclo de vida de produto e serviço"
summary: "Defina IA, maturidade de IA, GenAI e IA agêntica, e explique como a IA apoia o trabalho do ciclo de vida e a automação."
---

## Cenário

Um varejista pilota um copiloto de suporte que resume incidentes, rascunha artigos de conhecimento e sugere causas prováveis a partir de registros passados. Resultados iniciais elevam a qualidade da primeira resposta, mas a mesma ferramenta também escreve respostas erradas confiantes em chamados quando os registros subjacentes são fracos. O responsável pelo serviço cria regras sobre onde a IA pode rascunhar, onde pode agir e onde uma pessoa deve decidir. A lição é prática: a IA apoia atividades do ciclo de vida em lugares específicos, e o valor depende da qualidade dos dados, do desenho da supervisão e da maturidade de uso, e não apenas do modelo.

## O que você precisa saber

### Termos centrais de IA usados no ITIL (Version 5)

Inteligência artificial (AI) abrange sistemas que executam tarefas que mudam com o contexto, como classificar um chamado, prever uma falha ou resumir um registro. IA generativa (GenAI) produz conteúdo novo, como texto, código ou resumos, a partir de padrões nos dados de treinamento. IA agêntica (agentic AI) vai além: agentes planejam ações em múltiplas etapas, invocam ferramentas e perseguem um objetivo com direção humana limitada por etapa. A maturidade de IA descreve com que confiabilidade uma organização usa essas capacidades, da experimentação ao uso rotineiro governado. Manter os quatro termos separados impede que cenários atribuam ação autônoma a um gerador de rascunhos.

Associe o termo à capacidade no cenário. Rascunhar texto é generativo. Encadear invocações de ferramentas rumo a um objetivo é agêntico. Confiabilidade do uso rotineiro é maturidade.

### Onde a IA apoia atividades do ciclo de vida

A IA pode apoiar a descoberta agrupando demanda e identificando padrões emergentes em chamados e retorno. No desenho, ela pode resumir opções e modelar impactos. Durante construção e transição, pode rascunhar conteúdo, testes e notas de lançamento para revisão humana. Na operação, pode fazer triagem, correlacionar eventos e prever degradação antes que os consumidores notem. Entrega e suporte ganham com copilotos que montam contexto para agentes. Cada apoio mantém um humano nomeado responsável pela decisão que afeta consumidores, contratos ou registros.

Para cada atividade do ciclo de vida, nomeie o apoio de IA e a decisão humana que permanece. Apoios preparam evidência e rascunhos. Pessoas são donas de compromissos e exceções.

### Automação com guardrails, não abdicação

A IA alavancada na cadeia de valor funciona melhor dentro de guardrails desenhados: fontes de dados aprovadas, limiares de confiança, filas de revisão para saída de baixa confiança e trilhas de auditoria de prompts, fontes e ações. A automação deve começar onde erros são baratos e reversíveis, como resumir, e depois se estender à medida que a evidência cresce. O caso do varejista escreveu resumos errados em registros porque rascunhos entravam em chamados oficiais sem limiares de revisão. Guardrails converteram a mesma ferramenta de um passivo em um apoio medido, com verificações amostrais de qualidade.

Prefira opções que combinem automação com limiares, revisão e auditoria. Rejeite opções que removem a supervisão humana de decisões que afetam consumidores.

### A maturidade de IA cresce pelo uso rotineiro governado

Uso imaturo de IA experimenta ferramenta por ferramenta sem regras compartilhadas de dados, sem medidas de qualidade e sem responsável. O uso em maturação padroniza ferramentas aprovadas, treina a equipe, mede precisão e tempo economizado e alimenta erros de volta à qualidade dos dados e dos prompts. Em maturidade mais alta, apoios de IA fazem parte de fluxos de valor normais, com responsáveis, métricas e rotas de incidente quando o próprio apoio falha. A maturidade é, portanto, uma propriedade organizacional, e não uma versão de modelo. Comprar um modelo mais forte não pula o trabalho de governança e de dados.

Julgue afirmações de maturidade pela evidência de padrões, medidas e responsabilidade. Um sucesso de piloto isolado não prova uso rotineiro maduro.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para o copiloto de suporte do varejo e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Defina guardrails para um copiloto de suporte nas atividades do ciclo de vida em uma operação de serviço de varejo.

1. Inventarie onde o copiloto rascunha, resume, classifica ou age, atividade por atividade.
2. Defina limiares de confiança: aceite automaticamente somente saída reversível de baixo risco e encaminhe o restante para revisão.
3. Exija links de fonte em cada rascunho para que agentes possam verificar ou descartar a sugestão rapidamente.
4. Amostre a saída revisada semanalmente quanto à precisão e registre erros frente a causas de qualidade de dados.
5. Estenda a automação etapa por etapa à medida que precisão amostral e economia de tempo se sustentem.
6. Dê ao copiloto um responsável, uma rota de incidente e um interruptor de desligamento pertencente a uma pessoa nomeada.

```text
assist: ticket summary draft (source linked)
auto-accept: low risk, high confidence, reversible
review queue: low confidence or consumer affecting
measure: accuracy sample, minutes saved, error causes
guardrail: owner, audit log, kill switch
```

O padrão para lembrar é apoio, limiar e evidência. A IA conquista escopo mais amplo pelo desempenho medido dentro de guardrails, atividade por atividade. Esse padrão também protege a cadeia de valor: operar e dar suporte ganham velocidade com resumo e triagem, enquanto a responsabilidade permanece com pessoas nomeadas para decisões que mudam registros, compromissos ou resultados do consumidor.

| Atividade do ciclo de vida | Exemplo de apoio de IA | Controle humano que permanece |
|---|---|---|
| Descobrir | Agrupar demanda e identificar padrões emergentes de falha | Escolher quais padrões se tornam trabalho financiado |
| Desenhar e construir | Rascunhar especificações, testes e notas de lançamento | Aprovar conteúdo antes que se torne oficial |
| Operar e dar suporte | Triagem, correlação de eventos, resumo de registros | Ser dono de decisões e exceções do consumidor |

## Armadilhas comuns

- **Atribuir decisões a rascunhos.** A saída generativa propõe. Pessoas responsáveis dispõem.
- **Automatizar antes de medir.** Automação não medida escala erros com a mesma eficiência que vitórias.
- **Pular links de fonte.** Rascunhos inverificáveis tornam os agentes mais lentos e envenenam registros.
- **Chamar um piloto de uso maduro.** Maturidade precisa de padrões, medidas e responsáveis, e não de demonstrações.
- **Permitir que agentes escrevam registros oficiais sem verificação.** Trilhas de auditoria e limiares evitam corrupção silenciosa.

## Foco do exame

- Defina AI, GenAI, IA agêntica e maturidade de IA sem misturar seus escopos.
- Coloque um apoio de IA na atividade certa do ciclo de vida e nomeie a decisão humana restante.
- Selecione guardrails: limiares, filas de revisão, links de fonte e trilhas de auditoria.
- Julgue a maturidade pelo uso rotineiro governado e por resultados medidos, e não por compras de ferramentas.

## Resumo

- O copiloto de suporte do varejo: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Termos centrais de IA usados no ITIL (Version 5)**: Inteligência artificial abrange sistemas que executam tarefas que mudam com o contexto, como classificar um chamado, prever uma falha ou resumir um registro.
- **Onde a IA apoia atividades do ciclo de vida**: A IA pode apoiar a descoberta agrupando demanda e identificando padrões emergentes em chamados e retorno.
- **Automação com guardrails, não abdicação**: A IA alavancada na cadeia de valor funciona melhor dentro de guardrails desenhados: fontes de dados aprovadas, limiares de confiança, filas de revisão para saída de baixa confiança e trilhas de auditoria de prompts, fontes e ações.
- **A maturidade de IA cresce pelo uso rotineiro governado**: Uso imaturo de IA experimenta ferramenta por ferramenta sem regras compartilhadas de dados, sem medidas de qualidade e sem responsável.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
