---
id: dbx-l-4.13
exam: dbx-genai
lang: pt-br
title: "Integrar servidores MCP gerenciados, externos e personalizados por necessidades da aplicação"
summary: "['Integrações MCP são decisões de classe de hospedagem por capacidade.', 'Servidores gerenciados cobrem ferramentas nativas da plataforma com acesso governado.', 'Servidores externos precisam de disciplina de conexão, credenciais e lista de permissão.', 'Servidores personalizados ganham seu custo apenas para capacidades genuinamente internas.', 'Cada integração declara identidade, escopo de ferramentas e comportamento de falha.']"
---
## Cenário

Um agente precisa de três capacidades: funções governadas Unity Catalog, um serviço hospedado GitHub e uma API interna artesanal de tickets que só a equipe pode expor. A equipe debate construir três servidores do zero. O engenheiro deve combinar cada necessidade a um arranjo MCP gerenciado, externo ou personalizado e declarar o dever de hospedagem e autenticação que cada escolha cria.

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

Trabalhe a classificação antes de discutir código. Funções de catálogo são nativas da plataforma, então caminhos MCP gerenciados fornecem acesso governado com a menor nova hospedagem. O serviço de origem hospedado é operado por seu provedor, então a equipe registra conexões, delimita credenciais e permite apenas as ferramentas de que o agente precisa. A API de tickets não existe em nenhum outro lugar, então um servidor personalizado hospedado como aplicativo ganha seu custo de manutenção, com validação de argumentos e autenticação por chamador pertencentes à equipe. Cada classe falha de modo diferente quando negligenciada: caminhos gerenciados derivam com mudanças da plataforma, caminhos externos com mudanças do provedor, caminhos personalizados com lacunas de manutenção da equipe. Nomear classe, identidade, escopo de ferramentas e comportamento de falha por integração é o padrão completo de resposta para este objetivo. A promoção entre ambientes deve mover um artefato registrado, e não uma cópia reconstruída. Registre uma vez, avalie a versão registrada e promova essa mesma versão mantendo prompt e índice com que ela foi avaliada. Uma reconstrução durante a promoção pode mudar silenciosamente uma dependência e invalidar a avaliação que justificou o lançamento. Se um enunciado oferece escolha entre reconstruir e promover, promover é a resposta disciplinada neste domínio. Revisões de implantação devem ensaiar as operações tediosas antes do lançamento empolgante. Teste rollback da versão do modelo, do alias de prompt e do vínculo de índice separadamente e depois teste reverter o conjunto coerente junto. Confirme que registros da versão anterior permanecem consultáveis após rollback, porque análise de incidentes precisa dos dois lados do limite. Verifique que permissões ainda negam usuários restritos no caminho revertido, pois concessões emergenciais de acesso feitas durante o lançamento têm hábito de virar permanentes. Uma equipe que ensaiou esses movimentos restaura o serviço em minutos. Uma equipe que os ensaia pela primeira vez durante um incidente visível a executivos os aprenderá a preço cheio. Descrições de ferramentas para servidores MCP precisam da mesma disciplina de propriedade que subagentes supervisores. Cada ferramenta exposta deve declarar seu propósito, argumentos aceitáveis, efeitos colaterais e condições de recusa em linguagem sobre a qual o agente chamador possa rotear. Descrições vagas de ferramentas causam os mesmos sintomas de roteamento errado que descrições vagas de subagentes, uma camada abaixo. Revise descrições de ferramentas sempre que a API subjacente mudar e teste o roteamento com pedidos representativos de agentes por ferramenta. Cenários de exame que descrevem agentes chamando a ferramenta interna errada frequentemente remontam à qualidade de descrição, e não à capacidade do modelo. Ferramentas gerenciadas e externas herdam descrições do provedor, então o dever de revisão da equipe muda para selecionar e delimitar, em vez de reescrevê-las.

### Comparação

| Classe de hospedagem | Operado por | Equipe é dona de |
| --- | --- | --- |
| Gerenciado | Databricks, para capacidades da plataforma | Seleção de ferramentas, descrições e política de chamada |
| Externo | Provedor terceiro, conectado por caminhos governados | Conexões, credenciais, listas de permissão de ferramentas, monitoramento |
| Personalizado | A equipe, comumente um Databricks App | Hospedagem, validação de argumentos, autenticação e registros de auditoria |

Classe de hospedagem segue propriedade de capacidade. Necessidades comoditizadas da plataforma não devem virar servidores personalizados.

## Armadilhas comuns

- Construir servidores personalizados para capacidades que a plataforma já fornece gerenciadas.
- Conectar servidores externos com exposição irrestrita de dados e nenhuma lista de permissão de ferramentas.
- Embutir credenciais externas em código de agente, em vez de conexões governadas.
- Expor APIs internas como ferramentas sem validação de argumentos nem autenticação por chamador.
- Ignorar comportamento de falha quando uma classe de servidor está indisponível durante execuções de agente.

## Foco do exame

- Classifique cada capacidade necessária como gerenciada, externa ou personalizada, por propriedade.
- Consuma ferramentas gerenciadas da plataforma sem hospedagem personalizada desnecessária.
- Governe conexões externas com credenciais delimitadas e listas de permissão de ferramentas.
- Seja dono de hospedagem, validação, autenticação e registro de auditoria para servidores MCP personalizados.

## Resumo

- Integrações MCP são decisões de classe de hospedagem por capacidade.
- Servidores gerenciados cobrem ferramentas nativas da plataforma com acesso governado.
- Servidores externos precisam de disciplina de conexão, credenciais e lista de permissão.
- Servidores personalizados ganham seu custo apenas para capacidades genuinamente internas.
- Cada integração declara identidade, escopo de ferramentas e comportamento de falha.
