---
id: aif-l-1.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: pt-br
title: Casos práticos de uso de IA, quando não usar IA e como escolher a técnica de ML
summary: Onde a IA agrega valor, quando uma regra ou um relatório vence um modelo, e como associar uma pergunta de negócio a regressão, classificação
  ou agrupamento.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - regression, classification, clustering
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
  title: Metrics and validation (Amazon SageMaker Autopilot)
  checked: 2026-11-24
  expect:
  - regression
  - binary classification
  - multiclass classification
- url: https://docs.aws.amazon.com/personalize/latest/dg/what-is-personalize.html
  title: What is Amazon Personalize?
  checked: 2026-11-24
  expect:
  - personalize
  - recommendations
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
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
Uma empresa de logística tem um backlog de "ideias de IA" com doze itens depois de um workshop de estratégia. O CIO pede à equipe de arquitetura que faça a triagem antes da próxima reunião de direção. Alguns itens se encaixam bem: prever quantas encomendas cada depósito vai receber na semana que vem, sinalizar encomendas danificadas a partir de imagens de câmeras na esteira, agrupar clientes pelo comportamento de envio. Outros são duvidosos: "usar IA para calcular o IVA das faturas", "usar IA para decidir qual motorista pode legalmente dirigir hoje à noite" e "usar IA para o relatório mensal de receita". A equipe precisa de uma forma clara de dizer sim, não ou "use algo mais simples", e, para cada sim, qual técnica de ML se aplica.
:::

## O que você precisa saber

### Onde IA e ML agregam valor

O guia da prova cita três grandes tipos de valor:

- **Apoiar decisões humanas.** O modelo ranqueia, pontua ou sugere, e uma pessoa decide. Um analista de sinistros vê um escore de risco de fraude; um médico vê uma região destacada em um exame de imagem.
- **Escalabilidade.** Um modelo pode revisar cada transação, cada imagem ou cada chamado de suporte, a qualquer hora, o que nenhuma equipe consegue fazer à mão.
- **Automação.** Tarefas repetitivas de julgamento, como encaminhar e-mails para a fila certa ou extrair campos de formulários, podem rodar sem uma pessoa nos casos rotineiros.

A IA se encaixa melhor quando o problema tem um **padrão escondido nos dados**, as regras são numerosas ou vagas demais para escrever à mão, existem **dados bons** suficientes, e uma resposta probabilística que acerta na maioria das vezes é aceitável.

### Quando IA não é a ferramenta certa

- **É preciso um resultado específico e exato.** O IVA é definido por lei como uma fórmula. Um motor de regras ou um cálculo simples dá a resposta exata sempre. Um modelo dá uma previsão que costuma ser próxima, o que não basta.
- **As regras são conhecidas e estáveis.** As regras de jornada de motoristas são regras escritas. Codifique-as; não treine um modelo para tentar adivinhá-las.
- **O custo supera o benefício.** Um modelo exige coleta de dados, rotulagem, treinamento, hospedagem, monitoramento e retreinamento. Se o ganho para o negócio é pequeno, uma **análise de custo-benefício** dirá não.
- **Não há dados suficientes, ou os dados são ruins.** Um modelo treinado com vinte exemplos ou com um histórico enviesado não vai ajudar.
- **A explicabilidade total é obrigatória e o modelo não consegue fornecê-la.** Algumas decisões reguladas exigem um motivo claro que uma pessoa possa conferir.
- **Um relatório responde à pergunta.** A receita mensal é uma soma sobre dados conhecidos. Um painel ou uma consulta SQL resolvem isso, sem nenhuma previsão envolvida.

### As três técnicas centrais

| Técnica | Saída | Tipo de aprendizado | Exemplo de pergunta |
|---|---|---|---|
| Regressão | Um número em escala contínua | Supervisionado | Quantas encomendas o depósito 7 vai receber na próxima segunda? |
| Classificação | Uma categoria (binária ou multiclasse) | Supervisionado | Esta encomenda está danificada ou íntegra? Qual das cinco filas deve receber este e-mail? |
| Agrupamento | Grupos de itens semelhantes, sem rótulos dados | Não supervisionado | Que grupos naturais existem entre nossos clientes corporativos? |

- **Regressão** prevê uma quantidade: um preço, um volume de demanda, um prazo de entrega. **Previsão** é uma regressão sobre dados de série temporal.
- **Classificação** prevê um rótulo. A classificação **binária** tem duas classes (fraude ou não fraude). A **multiclasse** tem mais de duas (qual categoria de produto).
- **Agrupamento** reúne registros por semelhança sem que os grupos sejam informados de antemão. O marketing então nomeia e usa os grupos.

### Aplicações do mundo real para reconhecer

- **Visão computacional**: detecção de defeitos em linha de produção, leitura de placas de veículos, contagem de pessoas em uma loja.
- **NLP**: sentimento de avaliações, extração de nomes e datas de contratos, classificação de chamados de suporte.
- **Reconhecimento de fala**: transformar gravações de ligações em texto para busca e conformidade.
- **Sistemas de recomendação**: "clientes que compraram isto também compraram", próximo vídeo a assistir. O Amazon Personalize é o serviço gerenciado da AWS para isso.
- **Detecção de fraude**: pontuação de pagamentos, sinistros de seguros ou cadastros de contas.
- **Previsão**: demanda, escalas de pessoal, carga de energia.
- **Bases de conhecimento**: responder perguntas a partir de documentos da empresa com um modelo de IA generativa baseado nesses documentos.
- **IA agêntica**: um assistente que completa uma tarefa de várias etapas, como remarcar uma entrega, chamando sistemas em nome do usuário.

## Como funciona na prática

A equipe de arquitetura monta uma tabela de triagem para a reunião de direção.

```text
Triagem do backlog de IA (reunião de direção, semana 47)

ID  Ideia                              Veredito     Técnica / alternativa
01  Encomendas por depósito na semana  SIM          Regressão (previsão de série temporal)
02  Encomenda danificada por câmera    SIM          Classificação (visão computacional)
03  Agrupar clientes por comportamento SIM          Agrupamento (não supervisionado)
04  Calcular IVA em faturas            NÃO          Motor de regras: fórmula legal exata
05  Motorista legalmente apto hoje     NÃO          Motor de regras sobre as normas de jornada
06  Relatório mensal de receita        NÃO          Consulta SQL + painel
07  Encaminhar e-mails de suporte      SIM          Classificação multiclasse (NLP)
08  Prever prazo de entrega por encomenda SIM       Regressão
09  Sugerir serviços extras no caixa   SIM          Sistema de recomendação
10  Assistente de chat para rastreio   SIM          IA generativa baseada na API de rastreio
11  Identificar uso incomum de cartão de combustível SIM Detecção de anomalias / classificação
12  Substituir os despachantes totalmente NÃO AGORA Começar com apoio à decisão e medir
```

### Como a equipe decidiu

Para cada ideia, eles fizeram quatro perguntas, nesta ordem. A resposta é definida por uma regra exata ou uma fórmula? Se sim, nada de ML. Existem dados históricos suficientes com os rótulos necessários? Se não, comece coletando dados. Uma resposta probabilística é aceitável, com uma pessoa ou um plano de contingência para erros? Se não, repense. O ganho esperado cobre o custo total de construir e operar o modelo? Só então escolheram a técnica pelo formato da saída: um número significa regressão, uma categoria significa classificação, grupos desconhecidos significam agrupamento.

### Uma verificação rápida de custo-benefício para a ideia 02

```text
Encomendas danificadas não detectadas hoje:  cerca de 1.200 por mês
Custo médio de reclamação por encomenda:     40 (unidades monetárias)
Perda mensal:                                48.000
Custo estimado do modelo (câmeras amortizadas, hospedagem, monitoramento): 9.000 por mês
Taxa de detecção esperada no piloto:         70 por cento -> economiza cerca de 33.600
Benefício líquido mensal:                    cerca de 24.600 -> seguir para o piloto
```

Números assim são estimativas, mas anotá-los transforma "IA parece boa" em uma decisão que o comitê pode testar depois do piloto.

### Exemplo resolvido: priorize a fila pelo grau de incerteza e pela consequência

Para cada item da fila, registre a saída solicitada, a fonte de referência oficial e o custo de uma resposta incorreta. Uma estimativa do volume de encomendas pode aceitar uma faixa de previsão se os responsáveis pelo depósito puderem ajustar a equipe; um classificador de imagens pode encaminhar danos prováveis para inspeção, desde que os casos incertos continuem disponíveis para revisão. O agrupamento de clientes pode ser útil para exploração, mas a equipe precisa de um responsável de negócio que interprete os grupos antes de qualquer ação. Já o cálculo de impostos e a elegibilidade de motoristas têm regras oficiais que devem ser aplicadas de modo consistente, enquanto a receita mensal é calculada a partir das transações registradas. Essas tarefas não se beneficiam de padrões probabilísticos quando uma consulta ou regra exata pode fornecer a resposta. Em seguida, verifique se há dados históricos representativos e suficientemente limpos e se a empresa consegue medir um benefício que justifique os custos de coleta, rotulagem, hospedagem e monitoramento. Para as ideias aprovadas, escolha uma técnica adequada ao objetivo: uma quantidade contínua, uma categoria conhecida ou grupos de similaridade sem rótulos. Registre uma alternativa para casos de baixa confiança e identifique quem revisará as exceções. Esta planilha ajuda a equipe de arquitetura a recusar usos inadequados com justificativas, em vez de tratar toda sugestão de uma oficina como um projeto de modelo.

### Nota de revisão: torne a decisão mensurável

Antes de aprovar qualquer candidato, definam uma referência inicial e uma condição para interromper o trabalho. Para as previsões de encomendas, comparem o erro com o método de planejamento atual do depósito e meçam se a equipe consegue usar o resultado a tempo. Para a detecção de danos, avaliem a precisão e a revocação em imagens que representem a iluminação, os ângulos das câmeras e as condições das encomendas que as esteiras realmente produzem; encaminhem os casos incertos para inspeção. Para os segmentos de clientes, verifiquem se os grupos são estáveis o bastante para serem interpretados e se um responsável de marketing consegue explicar um uso adequado. Estimem também o esforço de rotulagem e revisão contínua, além dos custos de inferência. Se a amostra histórica não incluir picos sazonais ou contiver decisões enviesadas, a equipe deve coletar evidências melhores antes do treinamento. Assim, a discussão de arquitetura se apoia em um resultado de negócio que pode ser testado, em vez de se apoiar apenas na presença de um modelo no projeto.

:::predict A fila inclui previsão do volume de encomendas, detecção de danos por câmera, agrupamento de clientes, cálculo exato de IVA, elegibilidade legal de motoristas e um relatório mensal de receita. Quais itens devem seguir como candidatos a ML?
Avalie previsão, classificação de imagens e agrupamento de clientes como candidatos, se a qualidade dos dados e o benefício mensurável forem adequados. Use regras ou cálculos exatos para o IVA e a elegibilidade de motoristas, e uma consulta ou painel para a receita. Associe as técnicas candidatas, respectivamente, à regressão, à classificação e ao agrupamento não supervisionado.
:::
```oca-lab
{
  "id": "aif-c01-backlog-triage",
  "type": "branch",
  "title": "Priorize uma fila de IA com base no objetivo e nas evidências",
  "start": "exact",
  "nodes": {
    "exact": {
      "prompt": "A fila de logística inclui cálculo de IVA e elegibilidade de motoristas. O que a equipe de arquitetura deve fazer primeiro?",
      "choices": [
        {
          "label": "Use regras exatas para o IVA e a elegibilidade de motoristas, e reserve a análise de ML para tarefas com padrões nos dados e benefício mensurável.",
          "verdict": "best",
          "outcome": "A fila evita respostas probabilísticas quando a decisão deve seguir regras oficiais.",
          "explain": "Um modelo não é adequado quando uma regra estável ou um cálculo exato fornece o resultado necessário. Separe esses itens antes de escolher candidatos a ML.",
          "next": "candidate"
        },
        {
          "label": "Treine um classificador com faturas e decisões antigas sobre motoristas para substituir as regras atuais.",
          "verdict": "avoid",
          "outcome": "A proposta pode reproduzir inconsistências históricas em vez de aplicar exatamente as regras vigentes.",
          "explain": "A existência de rótulos históricos não transforma um requisito baseado em regras em um problema de previsão. Mantenha determinísticas as decisões exatas e verifique se os demais casos de uso realmente envolvem padrões."
        }
      ]
    },
    "candidate": {
      "prompt": "A equipe considera prever a quantidade de encomendas de cada depósito na próxima semana. Qual técnica e critério de aceitação são adequados?",
      "choices": [
        {
          "label": "Use agrupamento e trate o rótulo de cada grupo como a quantidade exata de encomendas prevista.",
          "verdict": "avoid",
          "outcome": "Grupos de similaridade não fornecem diretamente uma previsão numérica para cada depósito.",
          "explain": "O agrupamento encontra grupos sem rótulos; não prevê a quantidade contínua de encomendas. Escolha o método de acordo com o objetivo e avalie o resultado."
        },
        {
          "label": "Avalie uma regressão supervisionada com quantidades históricas representativas e meça o erro da previsão em relação a uma referência de planejamento.",
          "verdict": "best",
          "outcome": "A equipe pode avaliar se uma previsão numérica melhora o planejamento dos depósitos o suficiente para justificar sua operação.",
          "explain": "A quantidade de encomendas é contínua, portanto a regressão é uma opção adequada. Compare-a com uma referência e avalie o valor para o negócio antes da implantação."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Usar ML onde existe uma fórmula.** Impostos, juros e limites legais exigem respostas exatas. Use regras.
- **Confundir regressão com classificação.** Se a saída é um número em uma escala, é regressão, mesmo que você arredonde depois.
- **Tratar agrupamento como classificação.** O agrupamento não tem rótulos de antemão. Se você já conhece as categorias e tem exemplos rotulados, é classificação.
- **Pular a análise de custo-benefício.** Um modelo que economiza menos do que custa para rodar é um projeto fracassado, por mais preciso que seja.
- **Prometer automação total no primeiro dia.** Comece apoiando decisões humanas, meça a taxa de erro e só então automatize os casos rotineiros.
:::

:::exam-lens Foco do exame
- Reconheça quando IA e ML agregam valor: apoio à decisão, escala e automação.
- Reconheça quando não agregam: resultados exatos exigidos, regras conhecidas, dados ruins, custo acima do benefício.
- Escolha regressão, classificação ou agrupamento pelo formato da resposta e por existirem ou não rótulos.
- Associe aplicações nomeadas (visão, NLP, fala, recomendações, fraude, previsão, bases de conhecimento, agentes) a problemas de exemplo.
:::

## Resumo

- IA ajuda as pessoas a decidir, amplia a revisão para todos os dados e automatiza julgamentos rotineiros.
- Se a resposta precisa ser exata ou as regras são conhecidas, use regras ou um relatório, não um modelo.
- Regressão prevê números, classificação prevê categorias, agrupamento encontra grupos sem rótulo.
- Previsão é regressão sobre o tempo; recomendações, pontuação de fraude e visão são padrões aplicados comuns.
- Sempre compare o custo total de um modelo com o benefício para o negócio antes de construí-lo.
