---
id: aif-l-1.1
exam: aif-c01
lang: pt-br
title: "IA, ML, deep learning, IA generativa e IA agêntica: os termos centrais"
summary: "Como os principais termos de IA se encaixam, o que são modelos, algoritmos, treinamento e inferência, os tipos de dados e de aprendizado e as quatro formas de executar inferência na AWS."
---

## Cenário

A diretora de operações de um banco varejista ouve "IA", "ML", "GenAI" e "agentes" em todas as apresentações de fornecedores. Ela tem três pedidos de projeto na mesa para o próximo ciclo de planejamento. O primeiro é um escore de fraude para pagamentos com cartão, verificado enquanto o cliente espera no caixa. O segundo é uma ferramenta que rascunha respostas a e-mails de clientes para os atendentes aprovarem. O terceiro é um assistente que pode aumentar ou reduzir sozinho o limite do cartão de um cliente depois de um chat. Antes de assinar qualquer coisa, ela abre um chamado com a equipe de nuvem: "Me diga qual destes é IA, qual é ML, qual é IA generativa e como cada um rodaria em produção." Esta lição dá à equipe de nuvem o vocabulário para responder a esse chamado.

## O que você precisa saber

### Como os termos se encaixam

Os termos principais formam um conjunto de círculos aninhados. Cada círculo interno é um caso especial do círculo que o envolve.

- **Inteligência artificial (IA)** é o termo mais amplo. Ela cobre qualquer técnica que permita a uma máquina executar tarefas que normalmente exigem inteligência humana: reconhecer fala, identificar objetos em uma foto, fazer uma recomendação, planejar uma rota. Um mecanismo de regras escrito à mão também pode ser chamado de IA.
- **Aprendizado de máquina (ML)** é um subconjunto da IA. Em vez de uma pessoa escrever cada regra, um modelo **aprende padrões a partir de dados**. Você mostra milhares de pagamentos de cartão passados marcados como fraude ou não fraude, e ele aprende como a fraude tende a parecer.
- **Deep learning** é um subconjunto do ML que usa **redes neurais** com muitas camadas. Cada camada aprende uma característica mais abstrata do que a anterior. O deep learning sustenta a **visão computacional** moderna (entender imagens e vídeos) e o **processamento de linguagem natural (NLP)** (entender e produzir linguagem humana).
- **IA generativa (GenAI)** é deep learning usado para **criar conteúdo novo**: texto, imagens, áudio, vídeo ou código. Os **grandes modelos de linguagem (LLMs)** são modelos generativos de texto. Eles são treinados com volumes muito grandes de dados e podem responder perguntas, resumir e escrever.
- **IA agêntica** se apoia na IA generativa. Um **agente** usa um modelo para planejar etapas rumo a um objetivo, chamar ferramentas ou APIs, analisar os resultados e decidir o próximo passo, com certa autonomia.

Aplicando ao chamado da diretora: o escore de fraude é ML clássico. O rascunhador de respostas é IA generativa. O assistente de limite de cartão é IA agêntica, e ele precisa dos controles mais rígidos, porque executa ações e não apenas produz texto.

### Modelo, algoritmo, treinamento e inferência

- Um **algoritmo** é o método de aprendizado, como regressão linear, árvore de decisão ou uma arquitetura de rede neural.
- Um **modelo** é o que se obtém depois de executar esse algoritmo sobre dados de treinamento. É um arquivo de parâmetros aprendidos que pode fazer previsões.
- **Treinamento** é o processo de construir o modelo a partir dos dados. Costuma ser caro e feito de vez em quando.
- **Inferência** é usar o modelo treinado com dados novos para obter uma previsão ou uma resposta gerada. Acontece toda vez que um usuário envia uma solicitação.

Uma armadilha comum da prova é tratar inferência como treinamento. A inferência nunca altera o modelo; ela apenas o usa.

### Ajuste, viés e equidade

- **Overfitting (sobreajuste)**: o modelo vai muito bem nos dados de treinamento, mas mal em dados novos. Ele memorizou ruído em vez de aprender o padrão geral. Sinais: acurácia alta no treinamento, acurácia baixa na validação.
- **Underfitting (subajuste)**: o modelo vai mal tanto no treinamento quanto em dados novos. Ele é simples demais ou não foi treinado o suficiente.
- Um **bom ajuste** fica entre os dois: ele generaliza para dados que não viu.
- **Viés** tem dois significados. Em estatística, é um erro sistemático, muitas vezes ligado ao subajuste. Em IA responsável, significa tratamento injusto de um grupo de pessoas. **Equidade** significa que os resultados não prejudicam um grupo sem um motivo válido.

### Tipos de dados

| Tipo de dado | Exemplo no banco | Observações |
|---|---|---|
| Rotulado | Pagamentos passados marcados como fraude ou não fraude | Necessário para aprendizado supervisionado |
| Não rotulado | Histórico bruto de transações do cliente | Usado para agrupamento e pré-treinamento |
| Estruturado / tabular | Linhas e colunas em uma tabela de pagamentos | O ML clássico lida bem com isso |
| Série temporal | Saques diários por caixa eletrônico | A ordem no tempo importa, usado para previsão |
| Não estruturado: texto | E-mails de clientes, registros de chat | PLN e LLMs |
| Não estruturado: imagem | Cheques digitalizados, fotos de documentos | Visão computacional |

### Tipos de aprendizado

- **Aprendizado supervisionado** aprende a partir de exemplos rotulados. O modelo de fraude é supervisionado: cada linha de treinamento tem a resposta certa.
- **Aprendizado não supervisionado** encontra estrutura em dados não rotulados, como agrupar clientes em segmentos por padrão de gastos, ou sinalizar registros incomuns.
- **Aprendizado por reforço** aprende por tentativa e erro. Um agente executa ações em um ambiente, recebe recompensas ou penalidades e aprende uma política que maximiza a recompensa ao longo do tempo. Robôs, jogos e alguns sistemas de recomendação usam essa abordagem. Uma ideia relacionada, o aprendizado por reforço com feedback humano, é usada para alinhar LLMs às preferências humanas.

### Quatro formas de executar inferência

O Amazon SageMaker AI documenta quatro opções principais de implantação. A prova cobra as mesmas quatro.

| Opção | Como funciona | Indicada quando |
|---|---|---|
| Inferência em tempo real | Um endpoint persistente responde cada solicitação em milissegundos | Tráfego constante, é preciso baixa latência (verificação de fraude no caixa) |
| Inferência sem servidor | A AWS provisiona e escala o processamento para você, e reduz a zero quando ocioso | Tráfego intermitente ou imprevisível que tolera um início a frio |
| Inferência assíncrona | As solicitações entram em fila, e os resultados vão para o Amazon S3 depois | Cargas grandes ou processamento longo, quando não é preciso quase tempo real |
| Transformação em lote | Executa o modelo sobre um conjunto de dados inteiro, sem endpoint persistente | Pontuar milhões de registros durante a noite |

## Como funciona na prática

A equipe de nuvem responde ao chamado da diretora com uma classificação curta e um plano de implantação para cada projeto.

```text
Chamado CHG-4471: classificar pedidos de IA

1. Escore de fraude em cartão
   Categoria: aprendizado de máquina (supervisionado, classificação binária)
   Dados: rotulados, tabulares (valor, estabelecimento, país, horário)
   Inferência: endpoint em tempo real, meta abaixo de 100 ms por chamada
   Retreinamento: mensal, com os últimos 12 meses de pagamentos rotulados

2. Rascunhador de respostas a e-mails
   Categoria: IA generativa (LLM)
   Dados: texto não estruturado (e-mail do cliente + documentos de política)
   Inferência: chamadas sob demanda a um modelo de fundação, um humano aprova cada rascunho
   Risco: detalhes de política inventados -> basear as respostas nos documentos de política

3. Assistente de limite de cartão
   Categoria: IA agêntica (LLM + ferramentas)
   Ferramentas: ler a conta, API de alteração de limite
   Controle: a alteração de limite exige uma etapa de aprovação humana
   Inferência: sob demanda, mais um log de auditoria de cada chamada de ferramenta

4. Lista noturna de cancelamento (pedido extra do marketing)
   Categoria: aprendizado de máquina (supervisionado)
   Inferência: transformação em lote sobre todos os clientes, resultados no S3 às 02:00
```

### Por que cada escolha de inferência

O escore de fraude precisa responder enquanto o terminal do cartão espera, e o tráfego é constante o dia todo, então um endpoint em tempo real é a escolha natural. A lista de cancelamento não precisa de respostas em segundos. Executá-la como um job em lote evita pagar por um endpoint que fica ocioso 23 horas por dia. Se o marketing quiser pontuação sob demanda algumas vezes ao dia, a inferência sem servidor evitaria o custo ocioso e ainda responderia a solicitações individuais. Se a equipe um dia pontuar documentos digitalizados grandes que levam minutos cada um, a inferência assíncrona permitiria que quem chama envie o job e pegue o resultado depois, no Amazon S3.

### Explicando para a diretora

A equipe acrescenta uma linha à resposta: os três projetos são de IA. Dois usam aprendizado de máquina de alguma forma. Só o segundo e o terceiro são generativos, e só o terceiro age por conta própria. Essa ordem também segue o risco: quanto mais autonomia, mais controles.

## Armadilhas comuns

- **Chamar todo projeto de IA de "GenAI".** Um escore de fraude ou uma previsão de demanda é ML clássico. IA generativa é sobre criar conteúdo.
- **Confundir treinamento com inferência.** O treinamento constrói o modelo; a inferência o usa. As decisões de custo e de escala são diferentes para cada um.
- **Escolher um endpoint em tempo real para jobs noturnos.** A transformação em lote pontua um conjunto de dados inteiro sem deixar nenhum endpoint ligado.
- **Esperar que a inferência sem servidor não tenha início a frio.** Ela escala a zero, então a primeira solicitação depois de um período ocioso pode ser mais lenta.
- **Usar dados não rotulados em uma tarefa supervisionada.** O aprendizado supervisionado precisa da resposta certa em cada exemplo de treinamento. Sem rótulos, é preciso rotular antes ou usar um método não supervisionado.
- **Ler acurácia alta no treinamento como sucesso.** Verifique o desempenho em dados de teste separados para detectar overfitting.

## Foco do exame

- Coloque IA, ML, deep learning, IA generativa e IA agêntica na ordem certa e diferencie-os por uma descrição curta.
- Defina modelo, algoritmo, treinamento, inferência, overfitting, underfitting, viés e equidade.
- Classifique dados como rotulados ou não rotulados, estruturados ou não estruturados, e reconheça dados tabulares, de série temporal, de imagem e de texto.
- Associe um problema a aprendizado supervisionado, não supervisionado ou por reforço.
- Escolha inferência em tempo real, sem servidor, assíncrona ou em lote a partir de latência, tráfego e tamanho da carga.

## Resumo

- IA contém ML, ML contém deep learning, e a IA generativa e a IA agêntica se apoiam em deep learning.
- Um modelo é o resultado treinado de um algoritmo; a inferência é usá-lo sobre dados novos.
- Overfitting memoriza os dados de treinamento; underfitting é simples demais; o objetivo é um modelo que generalize.
- O aprendizado supervisionado precisa de rótulos, o não supervisionado encontra estrutura, o aprendizado por reforço aprende com recompensas.
- Tempo real para latência baixa e constante, sem servidor para tráfego irregular, assíncrona para jobs grandes ou lentos, lote para conjuntos de dados inteiros.
