---
id: dbx-l-6.8
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.8
lang: pt-br
title: Usar o AI Gateway para acompanhar implantações de LLM e agentes
summary: As funções do AI Gateway acompanham uso, payloads e limites de volume por serviço. Tabelas de uso atribuem tokens a serviços, chamadores
  e cargas. Tabelas de inferência preservam payloads governados para investigação de incidentes. A limitação de taxa contém explosões e trabalhos
  descontrolados por classe de identidade. A documentação atual de gateway decide tabelas e comportamentos exatos por espaço de trabalho.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-gateway/overview-serving-endpoints
  title: AI Gateway for serving endpoints (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Guardrails
  - inference tables
- url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
  title: Governance for model serving endpoints (Databricks docs)
  checked: 2026-12-10
  expect:
  - Enable inference tables
  - Rate limits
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
Vários endpoints LLM e um agente agora servem o espaço de trabalho por caminhos governados. A liderança não consegue responder perguntas básicas: quantos tokens cada serviço consumiu, quais chamadores impulsionaram picos, como pedidos e respostas pareceram durante um incidente e quais serviços violaram expectativas de taxa. O engenheiro deve usar recursos de acompanhamento do AI Gateway em tabelas de inferência, tabelas de uso e limitação de taxa para tornar implantações observáveis e limitadas.
:::

## O que você precisa saber

### O AI Gateway é a camada governada de acompanhamento para modelos servidos

O AI Gateway, em suas formas atuais de Unity Gateway e formas legadas de governança de endpoints, anexa acompanhamento, registro, guardrails e controles de taxa a serviços de modelo e agente. O vocabulário do exame centra-se em tabelas de inferência, tabelas de uso e limitação de taxa como os três comportamentos de acompanhamento a dominar. A documentação atual divide esses recursos entre gerações de gateway, então o hábito profissional é verificar qual forma um espaço de trabalho usa mantendo as três funções conceitualmente separadas. Enunciados de exame nomeiam a função necessária, como atribuição de tokens ou investigação de payload, e a resposta correta habilita essa função de gateway no caminho governado do serviço.

### Tabelas de uso atribuem volume, tokens e chamadores

O acompanhamento de uso registra contagens de tokens e volumes de pedidos por endpoint e dimensões de chamador em tabelas governadas de sistema, respondendo perguntas de atribuição que financeiro e operações fazem. Quem impulsionou o pico, qual endpoint consumiu o orçamento e se o crescimento é tráfego ou inchaço de prompt se resolve de registros de uso, e não de estimativas. Tabelas de uso de endpoint no gateway legado e tabelas de uso de gateway nas formas atuais servem a esse papel sob seus respectivos esquemas. O desenho declara dimensões retidas, acesso restrito a papéis autorizados e cadência de revisão. Enunciados que perguntam qual serviço gastou os tokens apontam para acompanhamento de uso especificamente, e não para inspeção de payload.

### Tabelas de inferência preservam payloads para investigação

O registro de payload em tabelas de inferência armazena registros de pedidos e respostas em tabelas Delta do Unity Catalog para serviços onde o recurso está habilitado, apoiando diagnóstico de incidentes, revisão amostral de qualidade e retenção de conformidade. A documentação atual de gateway registra comportamentos de tamanho de payload e considerações de retenção que o desenho deve ler, e não presumir. A disciplina de privacidade vale com força aqui, porque payloads carregam prompts e respostas. Mascaramento, períodos de retenção e permissões de leitura fazem parte da habilitação. Enunciados de exame que perguntam o que um serviço realmente disse durante um incidente apontam para tabelas de inferência. Agregados de uso não podem responder perguntas de payload, e tabelas de payload não podem responder perguntas de atribuição com eficiência. Nomeie a tabela certa por pergunta.

### A limitação de taxa limita cada serviço pelo gateway

Limites de taxa nas camadas de gateway e endpoint limitam consultas ou tokens por minuto para serviços, usuários ou grupos, contendo abuso, trabalhos descontrolados e novas tentativas descontroladas, como as lições de custo do domínio seis cobriram. Limites são configurados por classe de serviço com expectativas de explosão declaradas, e violações roteiam a donos por sinais de monitoramento. Cotas de espaço de trabalho para modelos gerenciados ficam ao lado de limites configurados como um teto separado que o desenho lê da documentação atual. O hábito avaliado é um plano de acompanhamento por serviço: atribuição de uso ligada, registro de payload onde justificado com retenção, limites definidos por classe de identidade e propriedade de revisão. Questões de gateway no exame nomeiam uma função de cada vez. Responda com essa função habilitada corretamente, em vez de um slogan genérico de observabilidade.

## Como funciona na prática

O exemplo separa as três funções de gateway sobre as quais a liderança perguntou. Cada função responde a uma pergunta diferente, então decisões de habilitação são por serviço, e não decoração global.

```python
GATEWAY_PLAN = [
    {'function': 'usage tables', 'answers': 'who spent tokens on which service'},
    {'function': 'inference tables', 'answers': 'what requests and responses occurred'},
    {'function': 'rate limiting', 'answers': 'how bursts and abuse are bounded per identity'},
]
```

Mapeie perguntas da liderança a linhas. Atribuição de tokens por serviço e chamador se resolve de registros de uso. Perguntas de payload de incidente se resolvem de tabelas de inferência sob disciplina de retenção. Contenção de picos se resolve de limites de taxa delimitados por classe de identidade. Um serviço que habilita apenas uma linha responde apenas uma pergunta da liderança, por mais moderno que seu dashboard pareça. A documentação atual importa para nomes exatos de tabelas, geração de gateway e comportamentos de payload em um dado espaço de trabalho. O exame testa lógica de seleção de função que sobrevive a essas mudanças de nome. Quando um enunciado pergunta como acompanhar uma implantação, nomeie a função de gateway correspondente à pergunta, seus dados governados e seu dono. Essa precisão é o objetivo.

A habilitação de gateway deve ser inventariada por serviço com exclusões explícitas justificadas. Alguns serviços internos de baixo risco podem razoavelmente pular registro de payload mantendo atribuição de uso e limites, desde que a decisão e seu dono estejam registrados. Lacunas não inventariadas, em que ninguém sabe se um serviço registra alguma coisa, são o risco real. Mantenha um registro de serviços mapeando cada endpoint e agente às suas funções de gateway, colocações de tabelas, retenção e classes de limite, revisado quando serviços lançam ou aposentam. Enunciados de exame às vezes descrevem um serviço governado ao lado de um endpoint sombra sem acompanhamento. O hábito do registro traz serviços sombra à tona durante revisão, em vez de durante o incidente que os expõe.

### Comparação

| Função de gateway | Pergunta que responde | Dever de desenho |
| --- | --- | --- |
| Tabelas de uso | Quais serviços e chamadores consumiram tokens | Retenha dimensões, restrinja leitores, cadência de revisão |
| Tabelas de inferência | Quais payloads foram enviados e retornados | Retenção, mascaramento, limites de payload, permissões de leitura |
| Limitação de taxa | Como volume é limitado por identidade | Limites por classe, tratamento de explosões, propriedade de violações |

Uso, payload e limites são três funções. Cada uma responde a uma pergunta diferente de acompanhamento.

Duas equipes compartilham um endpoint. Após um lançamento, o uso dobra, mas nenhuma delas relata mais usuários. Compare a quantidade de solicitações e o volume de tokens usando os campos de atribuição aprovados. Verifique se uma equipe adicionou novas tentativas ou alterou o prompt. Se ambas usarem a mesma identidade e não houver atribuição separada, declare essa limitação antes de alocar os custos. Teste a atribuição com tráfego conhecido de cada equipe.

:::predict A liderança pergunta quais chamadores causaram um pico de tokens e quais solicitações e respostas apareceram durante um incidente. Que evidências do AI Gateway respondem a cada parte?
Use registros de uso para volume de tokens e atribuição aos chamadores e registros de carga útil para o conteúdo das solicitações e respostas quando a governança permitir. Restrinja o acesso e a retenção. Capturas de tela de cargas úteis não substituem os totais de uso, e agregados de uso não revelam detalhes do conteúdo.
:::

:::warning Armadilhas comuns
- Responder perguntas de payload em incidente apenas com agregados de uso.
- Reter payloads de inferência indefinidamente sem mascaramento ou disciplina de leitores.
- Definir um único limite global de taxa em vez de limites por classe de identidade.
- Presumir nomes de tabelas de gateway e comportamentos de payload sem ler a documentação atual.
- Habilitar recursos de acompanhamento sem dono revisando atribuição ou violações.
:::

:::exam-lens Foco do exame
- Combine cada pergunta de acompanhamento com tabelas de uso, tabelas de inferência ou limitação de taxa.
- Governe retenção, mascaramento e acesso de payload quando o registro de inferência está ligado.
- Delimite limites de taxa por serviço e identidade com propriedade de violações.
- Verifique forma atual de gateway e comportamentos de tabelas na documentação do espaço de trabalho.
:::

## Resumo

- As funções do AI Gateway acompanham uso, payloads e limites de volume por serviço.
- Tabelas de uso atribuem tokens a serviços, chamadores e cargas.
- Tabelas de inferência preservam payloads governados para investigação de incidentes.
- A limitação de taxa contém explosões e trabalhos descontrolados por classe de identidade.
- A documentação atual de gateway decide tabelas e comportamentos exatos por espaço de trabalho.
