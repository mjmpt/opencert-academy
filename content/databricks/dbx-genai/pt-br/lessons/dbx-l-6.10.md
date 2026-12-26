---
id: dbx-l-6.10
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.10
lang: pt-br
title: Incorporar feedback de especialistas para melhorar o desempenho de agentes
summary: Feedback de especialistas melhora agentes apenas como casos rotulados de conjunto de dados. Classes de defeito roteiam correções a componentes
  donos e a seus donos. Discordância entre especialistas sinaliza decisões ausentes de política ou fonte. Portões de lançamento sobre casos de
  especialistas provam correções e param recorrência. O monitoramento colhe novas falhas de especialistas para o mesmo ciclo.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
  title: Set up production monitoring (Databricks docs)
  checked: 2026-12-10
  expect:
  - production monitoring
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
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
Especialistas no assunto revisam respostas ao vivo semanalmente e deixam comentários em um documento compartilhado que engenheiros leem quando há tempo. Os mesmos erros factuais recorrem por meses, e correções saem por intuição de desenvolvedor. A equipe deve incorporar feedback de especialistas sistematicamente em conjuntos de dados, pontuadores, prompts e correções de fonte, com donos e verificações de regressão por classe de feedback.
:::

## O que você precisa saber

### Feedback de especialistas vira evidência rotulada, e não comentários

A revisão de especialistas cria valor quando cada comentário é convertido em um caso rotulado: a pergunta, a evidência recuperada, a resposta e trajetória do agente, o veredito do especialista e o comportamento correto esperado. Esse registro entra no conjunto de dados de avaliação com sua classe, como lacuna de fonte, falha de fragmentação, falha de prompt ou discordância entre especialistas. Comentários lidos por cima em um documento compartilhado não podem bloquear lançamentos, reproduzir falhas nem provar correções. Enunciados de exame que descrevem erros recorrentes apesar de revisão de especialistas apontam para esta etapa ausente de conversão. O hábito avaliado é transformar comentários em casos de conjunto de dados com donos por classe e depois reexecutar esses casos após cada correção.

### Roteie cada classe de feedback à sua correção dona

Achados de especialistas se classificam por dono do componente. Um documento de fonte errado roteia para admissão de fontes. Contexto governante ausente roteia para fragmentação. Evidência correta mal usada roteia para instruções de prompt. Achados de tom e formato roteiam para camadas de apresentação. Achados de segurança roteiam para guardrails com prioridade de bloqueio de lançamento. O roteamento evita os dois modos de falha de ciclos de especialistas: desenvolvedores corrigindo sua camada favorita independentemente da evidência, e especialistas relitigando classes resolvidas. O rastreador de lições mostra casos abertos por dono e classe, para a forma do backlog ficar visível em revisões. Enunciados plantam uma classe por cláusula de incidente. Combine o dono da correção com a cláusula e o ciclo vira plano de trabalho, em vez de discussão.

### Discordância entre especialistas é informação de desenho

Quando especialistas discordam da resposta esperada, o conjunto de dados registra a discordância com justificativa, em vez de forçar uma votação silenciosa por maioria. Discordância frequentemente revela uma decisão de política ausente, uma fonte ambígua ou dois públicos válidos precisando de respostas diferentes. Resolvê-la produz uma decisão de desenho, como precedência de fonte autorizada do domínio dois, que então atualiza fontes, prompts ou verdade de referência. Fazer média da discordância corrompe rótulos e reintroduz a discussão no lançamento. Cenários de exame que mencionam vereditos conflitantes de especialistas esperam justificativa registrada e uma decisão de propriedade, e não cara ou coroa. Trate discordância como defeito de requisito encontrado cedo.

### Feche o ciclo bloqueando lançamentos com casos de especialistas

A incorporação de feedback se prova quando casos rotulados de especialistas entram no conjunto de dados do portão de lançamento e correções devem passá-los antes da promoção. Amostras de monitoramento em produção continuam colhendo novas falhas revisadas por especialistas para o mesmo ciclo. Métricas mostram recorrência por classe, para a liderança ver se correções de fonte ou de prompt estão de fato reduzindo defeitos encontrados por especialistas. Sem bloqueio, feedback incorporado decai para caixa de sugestões. O exame espera este ciclo fechado declarado com clareza: capturar como casos rotulados, rotear por dono, resolver discordâncias como decisões de desenho e bloquear o próximo lançamento com o conjunto acumulado. Qualquer coisa menos é teatro de coleta de comentários.

## Como funciona na prática

O exemplo codifica um registro de caso de especialista que uma equipe guardaria ao lado do conjunto de dados de avaliação. Campos de classe e dono são o que convertem um comentário em correção roteável.

```python
def sme_case(question, answer, verdict, defect_class):
    owners = {
        'source gap': 'data preparation',
        'prompt misuse': 'prompt owner',
        'chunking': 'data preparation',
        'safety': 'governance owner',
    }
    return {
        'question': question,
        'answer': answer,
        'verdict': verdict,
        'class': defect_class,
        'owner': owners[defect_class],
    }
```

O formato do registro é a sistematização. Veredito sem pergunta e evidência não pode reproduzir a falha. Classe de defeito sem dono não pode rotear a correção. Dono sem portão de lançamento não pode provar que a recorrência parou. Estenda o registro com identificadores recuperados e expectativas de trajetória da avaliação de agentes do domínio seis, e casos de especialistas se tornam indistinguíveis em qualidade de casos de conjunto de dados projetados, que é o objetivo. Revise o backlog por classe a cada ciclo e a alocação de pessoal segue evidência, como um zelador de fontes quando lacunas de fonte dominam. No exame, escolha a opção que industrializa feedback de especialistas em casos rotulados, com dono e portão. Coleta de comentários sem roteamento ou bloqueio é o defeito do cenário reformulado.

O planejamento da capacidade de especialistas fecha o ciclo de forma sustentável. Horas de especialistas são o recurso mais escasso do sistema de feedback, então a amostragem deve visar áreas de alto risco e alta discordância, em vez de revisão uniforme de cada resposta. Publique expectativas de prazo e backlog por classe de defeito e escale classes cuja recorrência permanece plana apesar das correções. Proteja o tempo de especialistas pré-rotulando com pontuadores e apresentando apenas casos que precisam de julgamento. Cenários de exame às vezes codificam sobrecarga de especialistas como motivo para o feedback decair. O desenho profissional respeita a capacidade de especialistas como entrada orçamentada, mantendo o ciclo vivo após o lançamento.

### Comparação

| Etapa de feedback de especialistas | Artefato produzido | Prova de que funcionou |
| --- | --- | --- |
| Capturar | Caso rotulado com evidência e veredito | Falha reproduzível apenas pelo registro |
| Classificar e rotear | Classe de defeito com dono nomeado | Correção chega ao componente dono |
| Resolver discordância | Justificativa registrada e decisão de desenho | Fontes ou verdade de referência atualizadas explicitamente |
| Bloquear e monitorar | Casos no conjunto de lançamento, recorrência acompanhada | Classe recorrente para de bloquear promoção |

Comentários de especialistas viram melhorias apenas como casos rotulados, com dono e portão, de conjunto de dados.

Um especialista marca uma resposta como incorreta porque ela aplica a política de reembolso atual a um pedido antigo. Peça ao especialista que identifique a data de vigência relevante e o trecho que sustenta a resposta esperada. Preserve a data do pedido em um caso de teste sanitizado. Acrescente outro pedido feito logo após a alteração da política. Se uma correção proposta simplesmente obrigar todas as respostas a usar a regra antiga, o segundo exemplo revelará a regressão. Revise ambas as respostas com o especialista antes de aceitar a alteração.

:::predict Especialistas deixam comentários semanais, mas os mesmos erros factuais se repetem e os engenheiros corrigem problemas por intuição. Que processo de feedback tornaria essas revisões práticas?
Converta comentários em exemplos rotulados com o prompt, as evidências recuperadas, a resposta, a classe do defeito e o responsável. Agrupe erros recorrentes, atualize o componente pertinente e execute uma avaliação de regressão no conjunto corrigido. Acompanhe a resolução e verifique se o erro volta a aparecer em rastros reais.
:::

:::warning Armadilhas comuns
- Coletar comentários de especialistas em documentos que ninguém converte em casos de conjunto de dados.
- Corrigir a camada favorita independentemente da evidência da classe de defeito.
- Fazer média da discordância entre especialistas e corromper rótulos de verdade de referência.
- Lançar correções sem execução de regressão sobre os casos acumulados de especialistas.
- Deixar a mesma classe de defeito recorrer por meses sem acompanhamento por dono.
:::

:::exam-lens Foco do exame
- Converta comentários de especialistas em casos rotulados com evidência, veredito e classe.
- Roteie cada classe ao seu componente dono e a um dono nomeado.
- Registre justificativa de discordância entre especialistas como decisões de desenho a resolver.
- Bloqueie lançamentos com casos acumulados de especialistas e acompanhe recorrência por classe.
:::

## Resumo

- Feedback de especialistas melhora agentes apenas como casos rotulados de conjunto de dados.
- Classes de defeito roteiam correções a componentes donos e a seus donos.
- Discordância entre especialistas sinaliza decisões ausentes de política ou fonte.
- Portões de lançamento sobre casos de especialistas provam correções e param recorrência.
- O monitoramento colhe novas falhas de especialistas para o mesmo ciclo.
