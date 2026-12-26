---
id: dbx-l-4.13
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.13
lang: pt-br
title: Integrar servidores MCP gerenciados, externos e personalizados por necessidades da aplicação
summary: Integrações MCP são decisões de classe de hospedagem por capacidade. Servidores gerenciados cobrem ferramentas nativas da plataforma
  com acesso governado. Servidores externos precisam de disciplina de conexão, credenciais e lista de permissão. Servidores personalizados ganham
  seu custo apenas para capacidades genuinamente internas. Cada integração declara identidade, escopo de ferramentas e comportamento de falha.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/mcp-tools
  title: MCP servers for agents (Databricks docs)
  checked: 2026-12-10
  expect:
  - Model Context Protocol
  - MCP
- url: https://docs.databricks.com/aws/en/agents/
  title: Develop agents on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - Agent Bricks
  - MLflow Tracing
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
Um agente precisa de três capacidades: funções governadas Unity Catalog, um serviço hospedado GitHub e uma API interna artesanal de tickets que só a equipe pode expor. A equipe debate construir três servidores do zero. O engenheiro deve combinar cada necessidade a um arranjo MCP gerenciado, externo ou personalizado e declarar o dever de hospedagem e autenticação que cada escolha cria.
:::

## O que você precisa saber

### MCP padroniza como agentes alcançam ferramentas

Model Context Protocol permite a um agente descobrir e chamar ferramentas por uma interface comum de servidor, sejam essas ferramentas consultando dados, buscando documentos ou invocando serviços. Para o projetista da aplicação, o protocolo importa menos que escolhas de hospedagem e propriedade atrás de cada servidor. Servidores gerenciados são operados pelo Databricks para capacidades comuns. Servidores externos são operados por terceiros e conectados por caminhos governados. Servidores personalizados são construídos e hospedados pela equipe, por exemplo como Databricks Apps expondo APIs internas como ferramentas. Combinar necessidade com classe de hospedagem é a decisão avaliada neste objetivo, e enunciados nomeiam as classes por suas pistas de propriedade.

### Servidores gerenciados minimizam trabalho de hospedagem e credenciais

Servidores MCP fornecidos pelo Databricks para capacidades como Genie Agents, AI Search, funções Unity Catalog e acesso a dados SQL permitem ao agente usar ferramentas governadas da plataforma sem a equipe hospedar nada. Autenticação viaja por mecanismos de identidade da plataforma, e ferramentas herdam governança do espaço de trabalho. Escolher caminhos gerenciados para necessidades nativas da plataforma evita reinventar mal acesso governado. Enunciados de exame que descrevem uma equipe planejando hospedar um servidor para uma capacidade que o espaço de trabalho já fornece gerenciada apontam para esse desperdício. A resposta disciplinada consome a oferta gerenciada e gasta esforço em seleção e descrições de ferramentas, em vez disso.

### Servidores externos trazem capacidade de terceiros com deveres de conexão

Servidores MCP externos, hospedados pelo provedor ou registrados por serviços e conexões MCP do Unity Catalog, estendem o agente a sistemas externos. A equipe é dona de configuração de conexão, tratamento de credenciais por conexões governadas, listas de permissão de ferramentas e monitoramento de uma dependência que não opera. Decisões de confiança pertencem ao desenho: quais ferramentas externas podem ser chamadas, com quais dados, sob identidade de quem. Enunciados que mencionam um serviço hospedado de terceiro descrevem esta classe e esperam raciocínio de conexão e privilégio mínimo. Entregar dados irrestritos de chamadores a um servidor externo porque invocação é fácil falha no teste de governança que o exame planta dentro de desenhos de outro modo convenientes.

### Servidores personalizados expõem sistemas internos como ferramentas governadas

APIs internas artesanais se tornam ferramentas MCP hospedando um servidor personalizado, comumente um Databricks App que envolve o serviço interno, registra ferramentas com descrições claras e esquemas de argumentos e impõe autenticação por chamador. A equipe é dona de disponibilidade, validação de argumentos e registro de auditoria dessas ferramentas. Hospedagem personalizada se justifica quando a capacidade é genuinamente interna, como a API de tickets no cenário. Ela é injustificada para capacidades comoditizadas disponíveis gerenciadas ou externamente. Declare por capacidade: classe de hospedagem, caminho de identidade, ferramentas permitidas e comportamento de falha quando o servidor está fora. Essa tabela é o desenho de integração que este objetivo avalia.

## Como funciona na prática

O exemplo classifica as três capacidades do cenário por classe de hospedagem. A linha de classificação orienta deveres de hospedagem, autenticação e propriedade para cada integração.

```python
INTEGRATIONS = [
    {'capability': 'catalog functions', 'class': 'managed'},
    {'capability': 'hosted source service', 'class': 'external'},
    {'capability': 'internal ticketing api', 'class': 'custom app server'},
]
```

Trabalhe a classificação antes de discutir código. Funções de catálogo são nativas da plataforma, então caminhos MCP gerenciados fornecem acesso governado com a menor nova hospedagem. O serviço de origem hospedado é operado por seu provedor, então a equipe registra conexões, delimita credenciais e permite apenas as ferramentas de que o agente precisa. A API de tickets não existe em nenhum outro lugar, então um servidor personalizado hospedado como aplicativo ganha seu custo de manutenção, com validação de argumentos e autenticação por chamador pertencentes à equipe. Cada classe falha de modo diferente quando negligenciada: caminhos gerenciados derivam com mudanças da plataforma, caminhos externos com mudanças do provedor, caminhos personalizados com lacunas de manutenção da equipe. Nomear classe, identidade, escopo de ferramentas e comportamento de falha por integração é o padrão completo de resposta para este objetivo.

Descrições de ferramentas para servidores MCP precisam da mesma disciplina de propriedade que subagentes supervisores. Cada ferramenta exposta deve declarar seu propósito, argumentos aceitáveis, efeitos colaterais e condições de recusa em linguagem sobre a qual o agente chamador possa rotear. Descrições vagas de ferramentas causam os mesmos sintomas de roteamento errado que descrições vagas de subagentes, uma camada abaixo. Revise descrições de ferramentas sempre que a API subjacente mudar e teste o roteamento com pedidos representativos de agentes por ferramenta. Cenários de exame que descrevem agentes chamando a ferramenta interna errada frequentemente remontam à qualidade de descrição, e não à capacidade do modelo. Ferramentas gerenciadas e externas herdam descrições do provedor, então o dever de revisão da equipe muda para selecionar e delimitar, em vez de reescrevê-las.

### Comparação

| Classe de hospedagem | Operado por | Equipe é dona de |
| --- | --- | --- |
| Gerenciado | Databricks, para capacidades da plataforma | Seleção de ferramentas, descrições e política de chamada |
| Externo | Provedor terceiro, conectado por caminhos governados | Conexões, credenciais, listas de permissão de ferramentas, monitoramento |
| Personalizado | A equipe, comumente um Databricks App | Hospedagem, validação de argumentos, autenticação e registros de auditoria |

Classe de hospedagem segue propriedade de capacidade. Necessidades comoditizadas da plataforma não devem virar servidores personalizados.

Uma equipe quer que seu assistente consulte um catálogo governado e um serviço de agendamento de parceiro. Comece registrando as operações realmente necessárias. Ler descrições do catálogo e enviar uma alteração de agendamento têm consequências diferentes. Verifique se uma integração gerenciada compatível já oferece a consulta aprovada ao catálogo. Para o serviço do parceiro, estabeleça quem opera o servidor, qual identidade o acessa e como as falhas são relatadas. Considere código personalizado somente diante de uma lacuna de capacidade documentada e com um responsável de manutenção identificado. Teste separadamente a operação de leitura e uma alteração recusada. O responsável pelo serviço deve conseguir rastrear qual ferramenta tratou cada solicitação e confirmar que uma alteração rejeitada deixou o agendamento intacto.

:::predict Um agente precisa de funções do Unity Catalog, GitHub hospedado e uma API interna personalizada de chamados. A equipe precisa criar os três servidores MCP?
Não. Use a opção gerenciada para as funções compatíveis do Unity Catalog, um servidor externo para o GitHub hospedado e um servidor personalizado para a API interna. Verifique as permissões, a responsabilidade e os contratos das ferramentas em cada caso.
:::

```oca-lab
{
  "id": "dbx-genai-4-13-mcp-selection",
  "type": "branch",
  "title": "Associe a responsabilidade pelo servidor MCP à capacidade",
  "start": "catalog",
  "nodes": {
    "catalog": {
      "prompt": "O agente precisa de funções governadas do Unity Catalog. A equipe propõe escrever um servidor MCP personalizado, embora uma opção gerenciada ofereça suporte à capacidade necessária. O que a equipe de plataforma deve avaliar?",
      "choices": [
        {
          "label": "Use a opção MCP gerenciada para a capacidade compatível do catálogo e verifique seu contrato de acesso.",
          "verdict": "best",
          "outcome": "A integração gerenciada compatível evita responsabilidade desnecessária pelo servidor",
          "explain": "A capacidade já está disponível por uma opção gerenciada. A equipe deve verificar as permissões e o contrato, em vez de recriá-la sem necessidade.",
          "next": "ticket"
        },
        {
          "label": "Crie todos os servidores do zero para que todas as integrações usem código idêntico.",
          "verdict": "avoid",
          "outcome": "A equipe assume trabalho evitável de implementação e manutenção",
          "explain": "Um único estilo de implementação não é obrigatório. Escolha o tipo de servidor de acordo com a capacidade, a responsabilidade e a necessidade da aplicação."
        }
      ]
    },
    "ticket": {
      "prompt": "O mesmo agente precisa de um serviço GitHub hospedado e de uma API personalizada interna de chamados que só a equipe pode expor. Que opções de servidor são adequadas?",
      "choices": [
        {
          "label": "Use o servidor Unity Catalog gerenciado para os dois serviços sem verificar o suporte às ferramentas.",
          "verdict": "avoid",
          "outcome": "O servidor escolhido talvez não exponha nenhuma das capacidades necessárias",
          "explain": "O suporte do servidor gerenciado é específico para cada capacidade. Verifique o contrato e use servidores externos ou personalizados quando a aplicação exigir."
        },
        {
          "label": "Conecte o serviço hospedado por meio do servidor MCP externo dele e crie um servidor personalizado para a API interna.",
          "verdict": "best",
          "outcome": "Cada capacidade tem um servidor com o responsável adequado",
          "explain": "A integração hospedada e a API interna personalizada têm responsabilidades diferentes. Associar o tipo de servidor à capacidade evita reconstruir o serviço hospedado e mantém o controle da API privada."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Construir servidores personalizados para capacidades que a plataforma já fornece gerenciadas.
- Conectar servidores externos com exposição irrestrita de dados e nenhuma lista de permissão de ferramentas.
- Embutir credenciais externas em código de agente, em vez de conexões governadas.
- Expor APIs internas como ferramentas sem validação de argumentos nem autenticação por chamador.
- Ignorar comportamento de falha quando uma classe de servidor está indisponível durante execuções de agente.
:::

:::exam-lens Foco do exame
- Classifique cada capacidade necessária como gerenciada, externa ou personalizada, por propriedade.
- Consuma ferramentas gerenciadas da plataforma sem hospedagem personalizada desnecessária.
- Governe conexões externas com credenciais delimitadas e listas de permissão de ferramentas.
- Seja dono de hospedagem, validação, autenticação e registro de auditoria para servidores MCP personalizados.
:::

## Resumo

- Integrações MCP são decisões de classe de hospedagem por capacidade.
- Servidores gerenciados cobrem ferramentas nativas da plataforma com acesso governado.
- Servidores externos precisam de disciplina de conexão, credenciais e lista de permissão.
- Servidores personalizados ganham seu custo apenas para capacidades genuinamente internas.
- Cada integração declara identidade, escopo de ferramentas e comportamento de falha.
