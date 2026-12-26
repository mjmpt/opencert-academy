---
id: aif-l-2.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: pt-br
title: 'Conceitos de IA agêntica: ferramentas, MCP, memória, padrões multiagente e orquestração'
summary: O que torna um sistema agêntico, como os agentes usam ferramentas e o Model Context Protocol, como funciona a memória e os padrões comuns
  de multiagentes e de fluxo de trabalho na AWS.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - model context protocol
  - multi-agent
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
  title: Add memory to your Amazon Bedrock AgentCore agent
  checked: 2026-11-24
  expect:
  - short-term memory
  - long-term memory
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: Amazon Bedrock AgentCore Gateway
  checked: 2026-11-24
  expect:
  - gateway
  - model context protocol
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
  title: Strands Agents (AWS Prescriptive Guidance)
  checked: 2026-11-24
  expect:
  - strands agents
  - model-driven
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Multi-agent collaboration (Amazon Bedrock Agents)
  checked: 2026-11-24
  expect:
  - supervisor agent
  - collaborator agent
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
O chatbot de atendimento de uma empresa de viagens responde bem às perguntas, mas toda alteração em uma reserva ainda precisa de um atendente humano. O dono do produto quer um assistente que consiga consultar uma reserva, verificar a disponibilidade de assentos, remarcar um voo, aplicar a diferença de tarifa e enviar por e-mail o novo itinerário, tudo dentro de uma única conversa. O responsável por segurança está preocupado: "Se ele pode remarcar voos, o que impede que remarque o voo errado, ou todos?" A equipe de arquitetura precisa explicar como funciona a IA agêntica, quais partes ela exige e como os serviços da AWS se encaixam, antes de qualquer construção começar.
:::

## O que você precisa saber

### O que torna um sistema agêntico

Um chatbot responde. Um **agente** age. Um sistema agêntico usa um modelo de fundação como motor de raciocínio, em um ciclo:

1. Ler o objetivo e o contexto atual.
2. **Planejar** o próximo passo.
3. **Chamar uma ferramenta** (uma API, uma consulta a banco de dados, uma função de código).
4. **Observar** o resultado.
5. Decidir se o objetivo foi atingido ou o que fazer em seguida.

O modelo escolhe qual ferramenta chamar e com quais parâmetros. O código ao redor executa a ferramenta e devolve o resultado ao modelo. Esse ciclo às vezes é chamado de laço do agente. O Strands Agents, um SDK de código aberto lançado pela AWS, descreve a sua abordagem como orientada pelo modelo: o modelo faz o raciocínio, e o framework executa o laço.

### Uso de ferramentas

Uma **ferramenta** é qualquer função que o agente pode chamar, descrita por um nome, uma descrição e um esquema de entrada. Exemplos para o assistente de viagens: `get_booking(booking_id)`, `search_flights(origin, destination, date)`, `change_booking(booking_id, flight_id)`, `send_email(to, body)`. As descrições das ferramentas são importantes: o modelo decide qual usar a partir delas. Ferramentas somente leitura têm baixo risco. Ferramentas que alteram dados ou gastam dinheiro precisam de controles.

### Model Context Protocol (MCP)

O **Model Context Protocol (MCP)** é um protocolo aberto que padroniza como agentes se conectam a ferramentas e fontes de dados externas. Um **servidor MCP** expõe ferramentas e recursos; um **cliente MCP** dentro da aplicação do agente descobre e chama essas ferramentas. Sem um padrão, cada framework de agentes precisa de uma cola personalizada para cada sistema. Com o MCP, uma ferramenta escrita uma vez pode ser usada por qualquer agente compatível com MCP. O **Amazon Bedrock AgentCore Gateway** pode transformar APIs existentes e funções AWS Lambda em ferramentas compatíveis com MCP, e conectar-se a servidores MCP já existentes.

### Gerenciamento de memória

FMs não têm estado: cada chamada começa do zero. Agentes precisam de memória.

| Tipo de memória | Escopo | Exemplo |
|---|---|---|
| Memória de curto prazo | Turno a turno, dentro de uma sessão | O cliente disse "o voo das 14:00" três mensagens atrás |
| Memória de longo prazo | Persiste entre sessões | O cliente prefere assento no corredor e viaja com uma criança |

A **AgentCore Memory** oferece as duas: memória de curto prazo para conversas com vários turnos e memória de longo prazo que extrai e mantém fatos e preferências importantes entre sessões. A memória precisa de cuidado: pode conter dados pessoais, então exige controle de acesso e regras de retenção.

### Sistemas multiagente

Tarefas complexas costumam ser divididas entre vários agentes especializados, em vez de um único agente com dezenas de ferramentas.

| Padrão | Como funciona | Indicado quando |
|---|---|---|
| Supervisor (hierárquico) | Um agente supervisor divide a tarefa e encaminha partes a agentes colaboradores | Subdomínios claros, como reservas, pagamentos e fidelidade |
| Fluxo sequencial / grafo | Agentes rodam em uma ordem ou grafo definido, cada um passando a saída ao seguinte | Processos repetíveis com etapas conhecidas |
| Enxame / colaboração entre pares | Agentes compartilham contexto e se transferem tarefas entre si conforme necessário | Problemas abertos que exigem especialidades diferentes |

O Amazon Bedrock Agents documentou o modelo de agente supervisor e agentes colaboradores. O Strands Agents lista padrões multiagente integrados, como enxame, grafo e fluxo de trabalho.

### Comunicação entre multiagentes

Agentes se comunicam passando mensagens: uma descrição da tarefa, resultados intermediários e estado compartilhado. No padrão supervisor, a comunicação passa pelo supervisor. Em um enxame, os agentes podem transferir tarefas diretamente. Padrões como o MCP (agente para ferramenta) e protocolos de agente para agente ajudam agentes e frameworks diferentes a trabalharem juntos. Cada salto adicional acrescenta latência e tokens, então mantenha as equipes de agentes do tamanho mínimo que a tarefa permitir.

### Orquestração de fluxos de trabalho

A **orquestração** decide a ordem das etapas, trata erros e novas tentativas, e impõe pontos de controle, como a aprovação humana. Algumas etapas são melhor deixadas ao raciocínio do modelo; outras devem ser fixas no código. Uma etapa de pagamento, por exemplo, deve sempre vir depois de uma etapa de confirmação, independentemente do que o modelo planejar.

### Onde os serviços da AWS se encaixam

- **Amazon Bedrock AgentCore**: uma plataforma para implantar e operar agentes com segurança e em escala, com qualquer framework e modelo. Seus serviços incluem Runtime (hospedagem sem servidor com isolamento de sessão), Memory, Gateway (ferramentas e MCP), Identity, Policy, Observability e Evaluations.
- **Strands Agents**: um SDK de código aberto para escrever agentes em código, com suporte a MCP e integrações com a AWS.
- **Amazon Bedrock Agents**: o recurso anterior de agentes gerenciados, agora chamado Agents Classic. A AWS não aceita mais novos cadastros e direciona novas construções para o AgentCore e o Strands Agents. Usuários existentes podem continuar.

## Como funciona na prática

A equipe de arquitetura esboça o assistente de remarcação.

```text
Assistente de remarcação: esboço de desenho (ARCH-907)

Framework     Strands Agents (Python), implantado no AgentCore Runtime
Modelo        FM do Amazon Bedrock
Agentes       supervisor          -> encaminha a solicitação
              booking_agent       -> get_booking, search_flights, change_booking
              payment_agent       -> quote_fare_difference, charge_card
              comms_agent         -> send_email
Ferramentas   API REST de reservas existente + função Lambda de pagamento -> expostas como ferramentas MCP pelo AgentCore Gateway
Memória       Curto prazo: conversa atual
              Longo prazo: preferência de assento, rotas frequentes (opt-in, retenção de 12 meses)
Controles     change_booking e charge_card exigem confirmação explícita do cliente
              Policy: o agente só pode alterar reservas do cliente autenticado
              No máximo uma remarcação por conversa; limite de valor por cobrança
Observabilidade Rastrear cada chamada de ferramenta (quem, o quê, parâmetros, resultado)
```

### Um exemplo de execução

```text
Cliente: Você pode mudar meu voo de sexta para sábado de manhã?
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD sex 18:05
booking_agent: search_flights(LHR, MAD, sáb) -> 07:40, 10:15
Agente: Encontrei 07:40 e 10:15 no sábado. A diferença de tarifa para o 10:15 é 35,00. Devo alterar?
Cliente: Sim, 10:15.
supervisor -> payment_agent: quote_fare_difference -> 35,00, charge_card (confirmado) -> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(novo itinerário) -> OK
```

### Respondendo ao responsável por segurança

O agente só pode chamar as ferramentas que recebe. Essas ferramentas são restritas às reservas do cliente autenticado, as alterações exigem confirmação, e uma política fora do modelo bloqueia qualquer outra coisa. Cada chamada é rastreada. O modelo raciocina, mas controles determinísticos decidem o que ele tem permissão de fazer.

:::predict O assistente de remarcação encontrou dois voos no sábado e uma diferença de tarifa, mas o cliente ainda não escolheu um voo nem aprovou a cobrança. O que o agente deve fazer em seguida?
Ele deve apresentar as opções e o valor, depois aguardar a confirmação explícita antes de acionar qualquer ferramenta de alteração ou pagamento. O acesso às ferramentas deve continuar restrito à reserva do cliente conectado, com políticas e rastreamento aplicados fora do modelo. Um plano bem formulado não significa autorização do cliente.
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "Controlar a alteração de uma reserva",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "O cliente pede para mudar o voo de sexta-feira. A consulta da reserva retorna dois assentos disponíveis no sábado e valores diferentes de tarifa. O que o assistente deve fazer antes de alterar a reserva?",
      "choices": [
        {
          "label": "Escolha o voo mais cedo e envie a alteração da reserva agora.",
          "verdict": "avoid",
          "outcome": "O assistente altera uma reserva sem a aprovação do cliente.",
          "explain": "O modelo não deve interpretar um pedido geral como aprovação de um voo e uma tarifa específicos."
        },
        {
          "label": "Mostre os dois voos disponíveis e as diferenças de tarifa, depois peça ao cliente que escolha.",
          "verdict": "best",
          "outcome": "O cliente recebe os dados necessários para fazer uma escolha consciente.",
          "explain": "Uma busca somente para leitura pode orientar a próxima etapa sem alterar a reserva.",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "O cliente escolhe o voo das 10:15, mas ainda não aprovou a diferença de tarifa informada. O que deve acontecer antes de as ferramentas de pagamento e reserva serem executadas?",
      "choices": [
        {
          "label": "Trate a escolha do voo como autorização para cobrar a diferença de tarifa.",
          "verdict": "avoid",
          "outcome": "Uma cobrança poderia ser feita sem aprovação explícita do valor.",
          "explain": "Escolher um voo não confirma a etapa separada de pagamento."
        },
        {
          "label": "Informe o valor exato da diferença de tarifa e aguarde a confirmação explícita antes de qualquer alteração ou cobrança.",
          "verdict": "best",
          "outcome": "O valor autorizado e a alteração da reserva podem ser verificados antes da execução.",
          "explain": "A confirmação condiciona o uso das ferramentas que causam alterações, enquanto as políticas continuam limitando a reserva e a cobrança."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Dar ferramentas amplas a um agente "por precaução".** Cada ferramenta é uma superfície de ataque. Dê o conjunto mínimo, restrito ao usuário.
- **Confiar só no prompt para a segurança.** Instruções podem ser ignoradas ou manipuladas. Imponha limites no código e em uma política fora do modelo.
- **Tratar o MCP como um modelo.** O MCP é um protocolo para conectar agentes a ferramentas e dados, não um modelo de IA.
- **Guardar tudo na memória de longo prazo.** Mantenha apenas o que ajuda o usuário, com consentimento e limites de retenção.
- **Montar uma equipe grande de multiagentes para uma tarefa simples.** Cada transferência acrescenta tokens, latência e pontos de falha.
:::

:::exam-lens Foco do exame
- Explique o ciclo do agente: planejar, chamar ferramentas, observar e repetir.
- Descreva o MCP e seu papel na conexão de agentes a sistemas externos.
- Compare memória de curto e de longo prazo para agentes.
- Reconheça os padrões multiagente (supervisor, fluxo de trabalho, enxame) e quando usá-los.
- Identifique o AgentCore, o Strands Agents e seus papéis na construção de agentes na AWS.
:::

## Resumo

- Agentes usam um FM para planejar e chamar ferramentas em um ciclo até atingir um objetivo.
- O MCP padroniza como agentes descobrem e chamam ferramentas e fontes de dados.
- A memória de curto prazo guarda a sessão atual; a de longo prazo mantém fatos entre sessões.
- Sistemas multiagente dividem o trabalho entre especialistas sob um supervisor, um fluxo de trabalho ou um enxame.
- O Bedrock AgentCore executa agentes com memória, gateway, identidade, política e observabilidade; o Strands Agents é o SDK de código aberto.
