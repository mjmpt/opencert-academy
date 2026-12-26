---
id: dbx-l-4.7
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.7
lang: pt-br
title: Servir aplicações LLM por Foundation Model APIs
summary: Foundation Model APIs servem modelos gerenciados por endpoints governados. Artefatos personalizados servem pelo Model Serving sob propriedade
  da equipe. Cadeias híbridas combinam lógica própria de recuperação com geração gerenciada. Sondas de seleção ainda decidem qual modelo gerenciado
  fica à frente do endpoint. Permissões e sinais de uso governam endpoints gerenciados como qualquer recurso.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
  title: Databricks Foundation Model APIs (Databricks docs)
  checked: 2026-12-10
  expect:
  - Foundation Model APIs
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/
  title: Model Serving (Databricks docs)
  checked: 2026-12-10
  expect:
  - Model Serving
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
Um pequeno assistente interno precisa rapidamente de um modelo de chat capaz, sem operar sua própria implantação de modelo. A equipe também opera um resumidor personalizado que deve executar código específico. O engenheiro deve decidir quais cargas pertencem a Foundation Model APIs por endpoints Model Serving e quais pertencem a serviço de modelo personalizado, e declarar como chamadores autenticam e são governados em cada caso.
:::

## O que você precisa saber

### Foundation Model APIs servem modelos gerenciados por endpoints

APIs Foundation Model do Databricks expõem modelos de fundação gerenciados por endpoints estilo Model Serving que chamadores invocam com autenticação da plataforma. A equipe consome capacidade de modelo sem empacotar pesos nem operar infraestrutura de serviço. Essa troca serve a tarefas gerenciadas de chat, embedding e similares, onde o modelo oferecido pela plataforma passa nas sondas da aplicação do domínio três. A aplicação ainda é dona de prompts, recuperação, guardrails e avaliação. Serviço gerenciado remove operações de modelo, e não responsabilidade pela aplicação. Enunciados de exame que descrevem uma equipe precisando de um modelo capaz imediatamente, sem história de treinamento personalizado, apontam para este caminho de consumo, e não para construir uma pilha de serviço.

### Serviço personalizado existe para artefatos que a equipe é dona

Modelos treinados ou empacotados pela equipe, incluindo cadeias pyfunc deste domínio, servem pelo Model Serving como endpoints personalizados construídos a partir de artefatos registrados. A equipe é então dona de empacotamento, dependências, comportamento de escala e promoção de versão desse artefato. A pergunta decisiva é propriedade do comportamento do modelo. Se a inteligência é um modelo de fabricante atrás de prompts e recuperação, APIs gerenciadas servem. Se a inteligência é código e pesos que a equipe produziu, serviço personalizado serve. Desenhos mistos são comuns: uma cadeia pyfunc personalizada que internamente chama um endpoint gerenciado de fundação para geração. Nomeie o dono em cada camada e a escolha de serviço decorre.

### Governança de quem chama viaja com endpoints gerenciados

Endpoints gerenciados ainda são recursos governados da plataforma. Chamadores precisam de permissão de consulta, o uso é atribuível por mecanismos de registro e gateway do domínio seis e guardrails podem anexar na camada de serviço. Comportamento de taxa e cota pertence à discussão de oferta da plataforma e configuração de endpoint, declarado a partir da documentação atual, e não presumido. O desenho deve nomear o endpoint que a aplicação chama, quem pode chamá-lo e quais sinais de uso serão monitorados. Enunciados que descrevem chamadas diretas não gerenciadas a fabricantes a partir de notebooks, com chaves em código, contrastam com este caminho governado de endpoint. O exame espera endpoints da plataforma mais disciplina de permissão e observabilidade.

### Sondas de escolha de modelo ainda valem para modelos gerenciados

Usar uma API gerenciada não isenta a equipe da seleção do domínio três. Sondas de atributos para formato, idioma, ferramentas, latência e custo por pedido concluído ainda decidem qual modelo gerenciado o endpoint deve ficar à frente. Disponibilidade de modelo e nomenclatura de endpoint são configuração que a implantação registra com a versão da aplicação. Quando um modelo gerenciado é substituído por um endpoint mais novo, a aplicação retesta sondas, em vez de presumir equivalência. Opções de exame que tratam qualquer endpoint de fundação acessível como intercambiável ignoram a disciplina de sondas. Consumo gerenciado muda quem opera inferência, nunca quem é dono da evidência de seleção.

## Como funciona na prática

O exemplo chama um formato de pedido estilo chat contra um endpoint nomeado em forma de pseudocódigo, marcando onde código cliente da plataforma liga o endpoint. Bibliotecas cliente exatas variam por idioma e versão de SDK.

```python
ENDPOINT = 'team-chat-model'  # managed foundation endpoint chosen by probes

def ask(question):
    request = {
        'messages': [
            {'role': 'user', 'content': question},
        ]
    }
    return request  # submitted through the platform endpoint client in deployment
```

O ponto didático é o limite. A aplicação constrói um pedido padrão de chat, envia a um endpoint governado nomeado e recebe uma conclusão que a cadeia então valida. Autenticação, verificações de permissão e registro de uso acontecem na camada da plataforma para esse endpoint. Lógica personalizada de cadeia, como recuperação antes da chamada, permanece no artefato da equipe. Quando você revisa uma proposta, pergunte quais comportamentos de modelo são gerenciados e quais são código próprio e depois verifique sondas, permissões e sinais de uso para a parte gerenciada. Enunciados de exame borram este limite para testar se você consegue desenhá-lo. Desenhe-o por propriedade e a decisão de serviço fica direta.

A seleção de endpoint gerenciado deve ser revisitada quando ofertas da plataforma mudam. Catálogos de modelos de fundação ganham entradas mais fortes ou mais baratas ao longo do tempo, e endpoints à frente deles mudam nomes e limites. Agende reexecuções periódicas de sondas para o modelo gerenciado atrás de um endpoint de produção, comparando desafiantes no painel da aplicação do domínio três. Trocar modelos gerenciados vira então uma promoção de configuração por avaliação, e não uma reconstrução disruptiva de artefatos próprios. Enunciados de exame ocasionalmente apresentam uma opção gerenciada mais nova ao lado de uma escolha entrincheirada. O hábito correto é reconsideração baseada em evidência com sondas, evitando churn por ganhos marginais que não sobrevivem a medição em formato de produção.

### Comparação

| Dono da carga | Caminho de serviço | O que a equipe opera |
| --- | --- | --- |
| Modelo de fundação gerenciado | Endpoint Foundation Model API | Prompts, recuperação, sondas e governança |
| Modelo treinado ou empacotado pela equipe | Endpoint personalizado Model Serving | Artefato, dependências e promoção de versão |
| Cadeia híbrida | Endpoint personalizado chamando um modelo gerenciado | Lógica de recuperação mais chamada gerenciada de geração |
| Experimento em notebook | Cliente direto de um notebook | Nada ainda, isto não é uma implantação |

APIs gerenciadas removem operações de modelo. Elas nunca removem propriedade da aplicação sobre seleção e governança.

Um cliente migra de um notebook interativo para uma aplicação agendada. As solicitações agora são maiores porque a aplicação inclui todo o histórico da conversa. Compare os tamanhos reais das solicitações e os tempos de resposta com a amostra do notebook. Registre o endpoint selecionado, o estado retornado e as informações de uso sem reter conteúdo de mensagens confidenciais. Teste um histórico limitado que mantenha os fatos necessários para uma pergunta de acompanhamento. Verifique se a solicitação mais curta ainda resolve referências a mensagens anteriores. Uma redução no tamanho de entrada só é útil se a resposta resultante atender aos mesmos requisitos da tarefa. Meça o efeito tanto no custo quanto no tempo de espera dos usuários.

:::predict Um assistente interno precisa rapidamente de um modelo de chat hospedado; um resumidor personalizado precisa executar código específico. Qual carga de trabalho se encaixa nas Foundation Model APIs?
Use Foundation Model APIs para o assistente se o modelo disponível atender aos requisitos. Mantenha o resumidor personalizado em uma implantação que execute o código necessário. Compare a adequação à tarefa, o controle, a latência e a responsabilidade.
:::

:::warning Armadilhas comuns
- Construir infraestrutura de serviço para uma tarefa de modelo gerenciado que a plataforma já oferece.
- Chamar provedores externos com chaves literais, em vez de endpoints governados da plataforma.
- Presumir que acesso gerenciado isenta a equipe de sondas de atributos e avaliação.
- Classificar erroneamente um artefato treinado personalizado como carga de endpoint gerenciado.
- Esquecer permissões de consulta e sinais de uso para endpoints gerenciados.
:::

:::exam-lens Foco do exame
- Roteie tarefas gerenciadas de fundação por endpoints Foundation Model API.
- Sirva artefatos próprios da equipe por endpoints personalizados Model Serving.
- Declare propriedade por camada em desenhos híbridos que combinam ambos os caminhos.
- Mantenha disciplina de sonda, permissão e uso para consumo gerenciado.
:::

## Resumo

- Foundation Model APIs servem modelos gerenciados por endpoints governados.
- Artefatos personalizados servem pelo Model Serving sob propriedade da equipe.
- Cadeias híbridas combinam lógica própria de recuperação com geração gerenciada.
- Sondas de seleção ainda decidem qual modelo gerenciado fica à frente do endpoint.
- Permissões e sinais de uso governam endpoints gerenciados como qualquer recurso.
