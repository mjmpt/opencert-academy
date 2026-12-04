---
id: cdl-l-3.2
exam: gcp-cdl
lang: pt-br
title: "Escolhendo a IA do Google Cloud: considerações estratégicas, APIs pré-treinadas, Gemini e AI Hypercomputer"
summary: "Como ponderar velocidade, esforço, diferenciação, habilidades e flexibilidade ao escolher uma abordagem de IA, qual API pré-treinada ou modelo serve a um caso de uso e o que o AI Hypercomputer oferece."
---

## Cenário

Uma empresa de logística tem quatro ideias de IA no quadro de inovação. O atendimento quer transcrever e traduzir ligações de motoristas em cinco idiomas. A equipe do armazém quer ler etiquetas de pacotes danificados a partir de fotos. O marketing quer um chatbot que escreva atualizações de entrega em tom amigável. A equipe de preços quer um modelo treinado com dez anos de seus próprios dados de rotas para cotar preços, o que vê como sua principal vantagem competitiva. O CTO tem uma pequena equipe de ML e pergunta: "Quais destas compramos prontas, quais construímos, e sobre o quê?"

## O que você precisa saber

### Considerações estratégicas

O guia do exame lista cinco fatores para ponderar ao escolher uma solução de IA do Google Cloud:

- **Velocidade de implementação**: com que rapidez você precisa de resultados. APIs pré-treinadas funcionam em dias.
- **Esforço de desenvolvimento**: quanto trabalho a equipe precisa fazer para construir, treinar e manter.
- **Potencial de diferenciação do negócio**: se a IA dá uma vantagem única. Ler a etiqueta de um pacote não é único; um modelo de preços treinado com seus próprios dados pode ser.
- **Exigência de conhecimento técnico**: quais habilidades você tem. Uma equipe sem engenheiros de ML deve começar com opções prontas.
- **Escolha e flexibilidade**: liberdade para escolher modelos (do Google, de parceiros ou abertos), ferramentas e opções de implantação, e para mudar depois.

O padrão geral: quanto mais uma capacidade de IA diferencia o negócio, mais vale personalizá-la com seus próprios dados. Tarefas comuns, que não diferenciam, são melhor compradas prontas.

| Abordagem | Velocidade | Esforço | Diferenciação | Conhecimento necessário |
|---|---|---|---|---|
| API pré-treinada | A mais rápida | O menor | Baixa | Desenvolvedores |
| Modelo de fundação (como o Gemini) com prompts e grounding | Rápida | Baixo a médio | Média | Desenvolvedores, alguma habilidade em IA |
| Modelo personalizado com pouco código (AutoML) | Média | Médio | Alta | Analistas, algum ML |
| Treinamento totalmente personalizado | A mais lenta | O maior | A maior | Engenheiros de ML, cientistas de dados |

### APIs pré-treinadas

APIs pré-treinadas são modelos que o Google já treinou. Você envia dados e recebe resultados, sem treinamento.

- **Vision API**: detecta rótulos, objetos, rostos, logotipos e pontos turísticos em imagens, e lê texto impresso e manuscrito (reconhecimento óptico de caracteres).
- **Cloud Translation API**: traduz texto entre muitos idiomas.
- **Speech-to-Text API**: converte áudio falado em texto, como transcrições de ligações.
- **Agent Platform API**: dá acesso programático aos modelos e recursos da Gemini Enterprise Agent Platform, incluindo o Gemini.

### Gemini e modelos de fundação

O **Gemini** é a família de modelos de fundação multimodais do Google. Ele entende e gera texto, código e imagens, e raciocina entre eles. Pela Gemini Enterprise Agent Platform, as organizações chamam o Gemini e outros modelos do Google, de parceiros e abertos, ancoram respostas nos próprios dados e constroem agentes. Um chatbot amigável de atualizações de entrega é um caso clássico de modelo de fundação: sem treinamento, apenas bons prompts e grounding nos dados de entrega.

### Associando casos de uso

| Caso de uso | Melhor opção |
|---|---|
| Ler texto de fotos de pacotes | Vision API |
| Traduzir mensagens de motoristas | Cloud Translation API |
| Transcrever ligações | Speech-to-Text API |
| Escrever mensagens amigáveis, resumir, responder perguntas | Gemini pela Agent Platform |
| Prever preços a partir dos seus dados de rotas | Modelo personalizado na Agent Platform ou BigQuery ML |

### AI Hypercomputer

O **AI Hypercomputer** é o sistema integrado de supercomputação para IA do Google Cloud. O guia cita seus componentes principais:

- **Hardware otimizado para desempenho**: GPUs e as **TPUs** (Tensor Processing Units) do próprio Google, chips projetados para a matemática das redes neurais.
- **Software de ponta e padrões abertos**: suporte a frameworks abertos como JAX, PyTorch e TensorFlow, e a orquestração aberta como Kubernetes pelo GKE.
- **Modelos de consumo flexíveis**: formas de controlar custos, como uso sob demanda, descontos por uso contínuo, Spot VMs e o Dynamic Workload Scheduler para obter capacidade escassa de GPU e TPU para um job.

O benefício de negócio é melhor desempenho e eficiência no treinamento e na execução de IA, sem construir seu próprio datacenter de IA. A maioria das organizações usa o AI Hypercomputer indiretamente, por serviços gerenciados; equipes que treinam modelos grandes o usam diretamente.

### Grounding e níveis de personalização

Entre "usar como está" e "treinar o seu" há passos intermediários. O grounding conecta um modelo de fundação aos seus dados no momento da resposta, para que as respostas usem fatos atuais da empresa sem retreinar. O ajuste (tuning) adapta um modelo com um conjunto menor de exemplos seus, para que siga mais de perto seu estilo ou domínio. Cada passo acrescenta esforço e controle. A maioria das organizações começa com prompts e grounding, mede os resultados e só passa para tuning ou modelos personalizados quando o passo mais simples não basta.

## Como funciona na prática

O CTO organiza as quatro ideias em uma grade simples.

```text
Idea                     Differentiates?  Choice                          Time
Call transcripts + MT    no               Speech-to-Text + Translation    2 weeks
Parcel label reading     no               Vision API (text detection)     2 weeks
Shipment update chatbot  somewhat         Gemini on Agent Platform,       1 month
                                          grounded in shipment database
Route pricing model      yes (core edge)  custom model on Agent Platform  1 quarter
                                          trained on 10 years of routes,
                                          GPUs via AI Hypercomputer
```

### Por que essa ordem

As duas primeiras são problemas resolvidos. Construí-las desperdiçaria a pequena equipe de ML. O chatbot não precisa de treinamento; desenho de prompts e grounding nos dados da empresa dão bons resultados rápido. O modelo de preços é onde a empresa se diferencia dos concorrentes, então vale o esforço personalizado. O tempo da equipe de ML vai para ele.

### De olho no custo

Para as rodadas de treinamento do modelo de preços, a equipe usa Spot VMs em jobs que podem recomeçar e planeja rodadas maiores pelo Dynamic Workload Scheduler quando há falta de GPUs. Isso mantém o experimento dentro do orçamento.

## Armadilhas comuns

- **Construir modelos personalizados para tarefas comuns.** Use APIs pré-treinadas para rótulos, texto, tradução e fala.
- **Treinar um modelo quando um modelo de fundação bastaria.** Prompts e grounding muitas vezes atendem à necessidade mais rápido.
- **Ignorar as habilidades.** Uma equipe sem engenheiros de ML não deve começar com treinamento totalmente personalizado.
- **Tratar o AI Hypercomputer como um produto único a comprar.** É um sistema integrado de hardware, software e modelos de consumo.
- **Prender-se a um único modelo.** Escolha e flexibilidade permitem trocar de modelo quando surgem melhores.

## Foco do exame

- Ponderar velocidade de implementação, esforço de desenvolvimento, diferenciação, conhecimento e flexibilidade.
- Associar Vision, Translation, Speech-to-Text, a Agent Platform API e o Gemini a casos de uso.
- Explicar quando comprar IA pré-treinada e quando construir modelos personalizados com seus próprios dados.
- Citar os componentes do AI Hypercomputer: GPUs e TPUs, software aberto, consumo flexível.

## Resumo

- Compre IA pronta para tarefas comuns; personalize onde o negócio é único.
- Vision lê imagens, Translation traduz, Speech-to-Text transcreve.
- O Gemini é a família de modelos de fundação multimodais do Google, usada pela Agent Platform.
- O AI Hypercomputer combina GPUs, TPUs, software aberto e consumo flexível.
- Habilidades, prazo e diferenciação decidem o nível certo de personalização.
