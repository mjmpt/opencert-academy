---
id: aif-l-3.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.3
lang: pt-br
title: Treinamento e ajuste fino de modelos de fundação, e preparação dos dados
summary: Pré-treinamento, ajuste fino, pré-treinamento contínuo, destilação e ajuste fino por reforço, os métodos de ajuste fino (ajuste por instruções,
  adaptação de domínio, aprendizado por transferência), e como curar, governar, dimensionar e rotular dados, incluindo RLHF.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - fine-tuning
  - reinforcement fine-tuning
  - distillation
  - labeled
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Model distillation (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/how-it-works-training.html
  title: Train a model with Amazon SageMaker AI
  checked: 2026-11-24
  expect:
  - training
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - instruction tuning
  - transfer learning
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
Um escritório de advocacia usa um modelo de fundação genérico para rascunhar primeiras versões de cartas a clientes. Os sócios gostam da velocidade, mas não do resultado: as cartas não seguem a estrutura do escritório, usam ortografia americana para clientes britânicos e deixam de fora as ressalvas padrão da casa. Prompts com exemplos longos ajudam, mas tornam cada chamada lenta e cara. O líder de gestão do conhecimento propõe personalizar um modelo e pede um plano à equipe de TI: "Que tipo de treinamento precisamos, quais dados devemos preparar e que governança se aplica, dado que os dados são correspondência de clientes?"
:::

## O que você precisa saber

### Elementos-chave do treinamento de um FM

- **Pré-treinamento**: treinar um modelo do zero com um conjunto de dados muito grande, amplo e em grande parte não rotulado (texto da web, livros, código), para que ele aprenda a linguagem em geral. Exige computação enorme e é feito pelos provedores de modelos, não pela maioria dos clientes.
- **Ajuste fino (fine-tuning)**: pegar um modelo pré-treinado e treiná-lo mais, com um conjunto de dados menor, específico da tarefa e geralmente **rotulado**, formado por pares de prompt e resposta. Os pesos do modelo mudam para que ele tenha melhor desempenho nessa tarefa.
- **Pré-treinamento contínuo** (também chamado de pré-treinamento contínuo): treinar o modelo pré-treinado com grandes volumes de texto de domínio **não rotulado**, como acórdãos jurídicos ou literatura médica, para que ele aprenda o vocabulário e o conhecimento daquele domínio.
- **Destilação**: transferir o conhecimento de um grande modelo **professor** para um modelo **aluno** menor. O Amazon Bedrock gera respostas do professor para os seus prompts e faz o ajuste fino do aluno com elas, resultando em um modelo mais rápido e barato para aquele caso de uso.

O Amazon Bedrock lista atualmente como métodos de personalização o ajuste fino supervisionado, o ajuste fino por reforço e a destilação. O ajuste fino por reforço aprende com as pontuações devolvidas por funções de recompensa que você define, em vez de aprender com respostas rotuladas fixas.

### Métodos de ajuste fino

| Método | Ideia | Exemplo |
|---|---|---|
| Ajuste por instruções | Treinar com muitos exemplos de instruções e respostas ideais, para que o modelo siga instruções de um jeito definido | "Redija uma carta confirmando..." -> carta no estilo do escritório |
| Adaptação de domínio | Adaptar o modelo à linguagem e às convenções de uma área | Termos jurídicos, ortografia britânica, estilo de citação |
| Aprendizado por transferência | Reaproveitar o que um modelo aprendeu em uma tarefa como ponto de partida para outra | Partir de um modelo geral e adaptá-lo à redação de cartas |
| Pré-treinamento contínuo | Alimentar texto de domínio não rotulado para aprofundar o conhecimento da área | Milhares de acórdãos anonimizados |

O ajuste fino em si é uma forma de aprendizado por transferência: o conhecimento geral é transferido, e os novos dados moldam o comportamento.

### Preparando os dados para o ajuste fino

O guia da prova cita os aspectos-chave:

- **Curadoria de dados**: selecione exemplos relevantes e de alta qualidade. Remova duplicatas, erros, modelos desatualizados e tudo o que você não quer que o modelo copie. Qualidade vence quantidade.
- **Governança**: confirme que você tem direito de usar os dados, remova ou mascare informações pessoais e confidenciais, registre a origem dos dados, controle quem pode acessá-los e siga as regras de retenção.
- **Tamanho**: exemplos suficientes para cobrir a variedade da tarefa. Algumas centenas a alguns milhares de bons pares são uma faixa comum de partida para o ajuste fino; o pré-treinamento contínuo exige muito mais texto. Confira os limites documentados do modelo.
- **Rotulagem**: no ajuste fino supervisionado, cada exemplo precisa de uma resposta correta. Especialistas escrevem ou aprovam essas respostas. Ferramentas como o SageMaker Ground Truth podem gerenciar o trabalho de rotulagem.
- **Representatividade**: os dados devem refletir pedidos reais: todos os tipos de carta, tipos de cliente e casos limite. Se 90 por cento dos exemplos forem de um só tipo de carta, o modelo será fraco nos demais.
- **Divisões**: mantenha os exemplos de validação e de teste separados dos dados de treinamento.

### Aprendizado por reforço com feedback humano (RLHF)

O **RLHF** alinha um modelo às preferências humanas. Pessoas comparam ou ranqueiam várias respostas do modelo para o mesmo prompt. Esses rankings treinam um modelo de recompensa, e o FM é então otimizado para produzir respostas que o modelo de recompensa pontua alto. Os provedores de modelos usam RLHF para tornar os modelos mais úteis e seguros. Para os clientes, a mesma ideia aparece como a coleta de dados de preferência humana, ou como ajuste fino por reforço baseado em recompensas.

### Custo e esforço comparados

| Abordagem | Dados necessários | Custo relativo |
|---|---|---|
| Prompting com exemplos | Alguns exemplos | O menor, mas acrescenta tokens a cada chamada |
| Ajuste fino | Centenas a milhares de pares rotulados | Moderado: treinamento por token processado, armazenamento do modelo, hospedagem |
| Destilação | Prompts (o professor escreve as respostas) | Treinamento moderado, depois inferência mais barata |
| Pré-treinamento contínuo | Grande corpus de domínio não rotulado | Alto |
| Pré-treinamento | Corpus amplo e enorme | O mais alto |

O Amazon Bedrock cobra o treinamento dos modelos por tokens processados (tokens dos dados de treinamento multiplicados pelas épocas), mais o armazenamento mensal do modelo personalizado.

## Como funciona na prática

A equipe de TI escreve o plano de personalização.

```text
Modelo de redação de cartas: plano de personalização (KM-77)

Objetivo    Cartas na estrutura do escritório, ortografia britânica, ressalvas padrão
Método      Ajuste fino supervisionado (ajuste por instruções) sobre um modelo base do Bedrock
Por que não Pré-treinamento contínuo: o problema é estilo e formato, não conhecimento de domínio
            RAG: ressalvas e estrutura são comportamento; o RAG fica reservado para os fatos do caso, depois

Dados
  Fonte        12.000 cartas enviadas (2022-2026), exportação do DMS
  Curadoria    manter só as cartas aprovadas pelos sócios -> 3.100
               remover duplicatas e modelos substituídos -> 2.400
  Governança   nomes de clientes, endereços e números de processo mascarados por script + checagem manual
               aprovação jurídica para usar a correspondência no treinamento
               bucket de treinamento criptografado com KMS, acesso: 3 engenheiros nomeados
  Formato      JSONL, um registro por linha: {"prompt": "...", "completion": "..."}
  Rótulos      prompt = instrução escrita pelos associados; completion = carta aprovada
  Equilíbrio   8 tipos de carta, de 250 a 350 exemplos cada
  Divisão      2.000 treino / 200 validação / 200 teste (o teste fica intocado)

Avaliação    os sócios avaliam 100 cartas de teste: estrutura, ortografia, ressalvas, precisão
Implantação  modelo personalizado; capacidade de inferência conforme as regras do Bedrock para modelos personalizados
```

### Como é um registro de treinamento

```text
{"prompt": "Draft a letter to the client confirming receipt of the signed lease and
 explaining the next step (registration). Client is a UK individual.",
 "completion": "Dear [CLIENT NAME],\n\nThank you for returning the signed lease, which
 we received on [DATE]. ... This letter does not constitute advice on matters outside
 the scope of our engagement.\n\nYours sincerely,\n[FEE EARNER]"}
```

### O que os sócios viram

Depois do ajuste fino, 91 de 100 cartas de teste seguiam a estrutura do escritório e incluíam as ressalvas corretas, contra 54 do modelo base com um prompt curto. Os prompts ficaram muito mais curtos, porque o estilo não precisava mais de exemplos longos em cada chamada, o que reduziu os tokens de entrada por carta.

:::predict A equipe do escritório de advocacia deve ajustar o modelo para que ele memorize os prazos atuais de protocolo?
Evidência: os exemplos propostos ensinam a estrutura das cartas e onde inserir ressalvas, enquanto o escritório também lida com detalhes de casos e prazos legais que mudam. Mantenha os fatos variáveis em uma fonte de recuperação aprovada ou no contexto do caso revisado, e use o ajuste fino apenas para reforçar comportamentos estáveis de resposta, como estrutura e tom. Antes do treinamento, confirme que cada exemplo está autorizado, atualizado em relação ao comportamento ensinado, rotulado corretamente e representa os tipos de carta. Reserve exemplos separados para avaliação. Após o treinamento, compare o modelo ajustado com o modelo base usando os mesmos prompts e critérios de análise. Uma pontuação alta em exemplos usados no treinamento não demonstra que o modelo tratará corretamente um caso novo. A equipe jurídica continua responsável por revisar as alegações de conteúdo antes de enviar uma carta.
:::

:::warning Armadilhas comuns
- **Fazer ajuste fino para acrescentar fatos que mudam.** Leis e detalhes de casos mudam; use RAG para fatos e ajuste fino para comportamento.
- **Treinar com dados não revisados.** O modelo copia erros e modelos antigos. Cure primeiro.
- **Pular a governança.** Dados de clientes ou dados pessoais em conjuntos de treinamento exigem base legal, mascaramento e controle de acesso.
- **Exemplos desbalanceados.** Um modelo treinado principalmente com um tipo de carta tem desempenho ruim nos demais.
- **Confundir pré-treinamento contínuo com ajuste fino.** O pré-treinamento contínuo usa texto de domínio não rotulado; o ajuste fino usa pares rotulados de prompt e resposta.
:::

:::exam-lens Foco do exame
- Diferencie pré-treinamento, ajuste fino, pré-treinamento contínuo e destilação.
- Descreva o ajuste por instruções, a adaptação de domínio e o aprendizado por transferência.
- Explique a preparação de dados: curadoria, governança, tamanho, rotulagem e representatividade.
- Descreva o RLHF e por que ele alinha modelos às preferências humanas.
:::

## Resumo

- O pré-treinamento cria a capacidade geral; o ajuste fino adapta o comportamento com exemplos rotulados.
- O pré-treinamento contínuo acrescenta conhecimento de domínio a partir de texto não rotulado; a destilação faz um modelo menor agir como um maior.
- Bons dados para ajuste fino são curados, governados, rotulados, equilibrados e representativos.
- O RLHF usa rankings humanos para treinar um sinal de recompensa que molda o comportamento do modelo.
- O treinamento é cobrado por tokens processados, e modelos personalizados acrescentam custo de armazenamento e hospedagem.
