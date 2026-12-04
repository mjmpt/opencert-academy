---
id: aif-l-2.2
exam: aif-c01
lang: pt-br
title: "O que a IA generativa faz bem, onde falha, e como escolher e medir um modelo"
summary: "As vantagens e desvantagens da IA generativa (alucinações, interpretabilidade, imprecisão, não determinismo), os fatores para escolher um modelo e as métricas de negócio que mostram valor."
---

## Cenário

A diretoria de um varejista online aprovou um orçamento de IA generativa para o ano. Três equipes apresentam na mesma reunião. O marketing quer descrições de produto para 50.000 itens do catálogo em seis idiomas. O jurídico quer uma ferramenta que informe ao cliente exatamente o direito de reembolso segundo a lei de defesa do consumidor. O atendimento quer um assistente de chat para perguntas do tipo "onde está meu pedido". O CFO pergunta ao chefe de IA: "Quais destes vão realmente funcionar, o que pode dar errado, qual modelo cada um deve usar, e como vamos saber se valeu a pena?"

## O que você precisa saber

### Vantagens da IA generativa

- **Adaptabilidade**: um único FM pode resumir, traduzir, classificar, extrair e escrever, muitas vezes apenas mudando o prompt. Não é preciso um modelo separado para cada tarefa.
- **Responsividade**: responde em segundos, a qualquer hora, e escala para muitos usuários ao mesmo tempo.
- **Capacidade conversacional**: os usuários perguntam em linguagem natural e fazem perguntas de acompanhamento, sem precisar aprender uma linguagem de consulta.
- **Geração de conteúdo**: rascunhos, descrições, código, imagens e resumos saem rapidamente, então as pessoas editam em vez de começar de uma página em branco.
- **Baixa barreira de entrada**: modelos pré-treinados por API permitem que uma equipe pequena crie um protótipo em dias.

### Desvantagens e limitações

- **Alucinações**: o modelo produz texto fluente e confiante, mas falso, como uma política, uma citação ou um recurso de produto inventados. Ele prevê tokens plausíveis; não verifica fatos.
- **Imprecisão**: mesmo sem inventar nada, as respostas podem estar desatualizadas (o conhecimento para no corte de treinamento), incompletas ou erradas em detalhes.
- **Não determinismo**: o mesmo prompt pode gerar respostas diferentes em execuções diferentes, especialmente com temperatura mais alta. Isso torna os testes e as auditorias mais difíceis.
- **Interpretabilidade**: é difícil explicar por que um modelo grande gerou determinada saída. Bilhões de parâmetros não se traduzem em motivos legíveis por humanos.
- **Outros limites**: viés herdado dos dados de treinamento, sensibilidade à redação do prompt, custo e latência de modelos grandes, e os limites da janela de contexto.

Basear as respostas em fontes confiáveis (recuperação), reduzir a temperatura, validar as saídas e manter um humano no processo reduzem esses riscos, mas não os eliminam.

### Associando casos de uso aos pontos fortes

| Caso de uso | Adequação | Motivo |
|---|---|---|
| Descrições de produto em seis idiomas | Boa | Geração de conteúdo e tradução; um revisor faz checagens por amostragem; pequenos erros são corrigíveis |
| Direito exato de reembolso pela lei | Ruim como está | Exige uma resposta exata e auditável; o risco de alucinação é um risco jurídico. Use regras para a decisão e a IA generativa apenas para explicar o resultado |
| Chat "onde está meu pedido" | Boa, com embasamento | Conversacional; a resposta precisa vir do sistema de pedidos por meio de uma ferramenta ou recuperação, não da memória do modelo |

### Fatores para escolher um modelo

- **Tipo de modelo e modalidade**: texto, imagem, embeddings, multimodal.
- **Capacidades**: qualidade de raciocínio, idiomas, uso de ferramentas, tamanho da janela de contexto.
- **Requisitos de desempenho**: qualidade no seu próprio conjunto de testes, e não apenas em benchmarks públicos.
- **Latência**: tempo até o primeiro token e tempo total de resposta; modelos menores costumam ser mais rápidos.
- **Custo**: preço por token de entrada e de saída, ou por imagem; o volume importa.
- **Restrições**: tamanho máximo de entrada e de saída, disponibilidade por Região, cotas.
- **Conformidade**: residência de dados, termos de licença, termos do provedor, certificações exigidas.
- **Complexidade e tamanho do modelo**: maior nem sempre é melhor; um modelo menor pode atingir o padrão por uma fração do custo.
- **Personalização**: se o modelo pode ser ajustado com fine-tuning quando os prompts não bastam.

### Valor de negócio e métricas

O guia da prova lista métricas para mostrar valor:

- **Eficiência**: tempo economizado por tarefa, chamados atendidos por atendente.
- **Precisão**: parcela das respostas consideradas corretas por revisores ou verificações.
- **Taxa de conversão**: parcela dos visitantes que compram depois de ler as novas descrições ou de usar o assistente.
- **Receita média por usuário (ARPU)**: receita dividida pelos usuários ativos.
- **Valor do tempo de vida do cliente (CLV)**: receita total esperada de um cliente durante o relacionamento.
- **Retorno sobre o investimento (ROI)**: benefício menos custo, dividido pelo custo.
- **Desempenho entre domínios**: quão bem um modelo atende a várias tarefas ou departamentos, diluindo o custo.

## Como funciona na prática

O chefe de IA responde ao CFO com uma avaliação de uma página.

```text
Propostas de IA generativa: avaliação (reunião executiva, T1)

1. Descrições de produto (marketing)
   Veredito: APROVAR
   Modelo: modelo de texto de porte médio, forte em multilíngue, inferência em lote para reduzir custo
   Controles: modelo de estilo, amostra de 5% de revisão humana, lista de alegações proibidas
   Métricas: horas economizadas por 1.000 itens, taxa de conversão nas páginas atualizadas vs. controle

2. Direito de reembolso (jurídico)
   Veredito: REPROJETAR
   Lógica da decisão: motor de regras (lei exata), não o modelo
   Papel da IA generativa: explicar o resultado do motor de regras em linguagem simples, baseada nesse resultado
   Métricas: taxa de reclamações, escalonamentos jurídicos

3. Chat de status de pedido (atendimento)
   Veredito: APROVAR com embasamento
   Modelo: modelo pequeno e rápido com uso de ferramentas
   Embasamento: o status do pedido sempre é consultado na API de pedidos, nunca gerado
   Controles: temperatura baixa, verificação de embasamento contextual, transferência para humano
   Métricas: taxa de contenção, satisfação do cliente, custo por conversa
```

### Testando o não determinismo antes do lançamento

Para o chat de status de pedido, a equipe envia as mesmas 100 perguntas de teste cinco vezes cada. Com temperatura 0,8, as respostas variam na redação e, às vezes, nos fatos. Com temperatura baixa, a redação varia pouco, e todos os dados do pedido coincidem com a API, porque o modelo apenas reformula o que a ferramenta devolveu. A equipe mantém a configuração baixa e acrescenta uma verificação que bloqueia qualquer resposta cujo número de pedido ou data não coincida com o resultado da ferramenta.

### Medindo o retorno

O marketing faz um teste A/B: metade das páginas do catálogo recebe as novas descrições, e a outra metade mantém as antigas. Depois de quatro semanas, a conversão das páginas novas é comparada com a do grupo de controle. O lado dos custos inclui tokens do modelo, tempo dos revisores e engenharia. Isso gera um número de ROI que o CFO pode conferir, em vez de uma afirmação genérica de que "a IA ajudou".

## Armadilhas comuns

- **Usar IA generativa para decisões exatas e auditáveis.** Deixe regras ou sistemas clássicos decidirem; deixe a IA generativa explicar.
- **Confiar em texto fluente.** Fluência não é precisão. Embase as respostas e valide os fatos.
- **Testar uma vez só.** Saídas não determinísticas exigem execuções repetidas e um conjunto de testes.
- **Escolher o maior modelo por padrão.** Meça qualidade, latência e custo nos seus próprios dados; um modelo menor muitas vezes vence.
- **Medir apenas métricas técnicas.** A liderança financia resultados: conversão, eficiência, receita e ROI.

## Foco do exame

- Liste as vantagens da IA generativa: adaptabilidade, responsividade, conversação e geração de conteúdo.
- Identifique as desvantagens: alucinações, interpretabilidade, imprecisão e não determinismo, e como reduzi-las.
- Escolha um modelo considerando tipo, capacidade, desempenho, latência, custo, restrições, conformidade e complexidade.
- Escolha métricas de negócio como eficiência, precisão, taxa de conversão, ARPU, CLV e ROI.

## Resumo

- A IA generativa é flexível, rápida e conversacional, e pode gerar rascunhos de conteúdo em escala.
- Ela pode alucinar, estar errada, variar entre execuções e resistir a explicações.
- Associe-a a tarefas em que uma resposta revisada ou embasada é aceitável; use regras para resultados exatos.
- Selecione modelos pela qualidade, latência, custo e conformidade medidos, e não apenas pelo tamanho.
- Comprove o valor com métricas de negócio como conversão, eficiência e ROI.
