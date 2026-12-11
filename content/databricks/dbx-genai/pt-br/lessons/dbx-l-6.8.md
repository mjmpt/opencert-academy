---
id: dbx-l-6.8
exam: dbx-genai
lang: pt-br
title: "Usar o AI Gateway para acompanhar implantações de LLM e agentes"
summary: "['As funções do AI Gateway acompanham uso, payloads e limites de volume por serviço.', 'Tabelas de uso atribuem tokens a serviços, chamadores e cargas.', 'Tabelas de inferência preservam payloads governados para investigação de incidentes.', 'A limitação de taxa contém explosões e trabalhos descontrolados por classe de identidade.', 'A documentação atual de gateway decide tabelas e comportamentos exatos por espaço de trabalho.']"
---
## Cenário

Vários endpoints LLM e um agente agora servem o espaço de trabalho por caminhos governados. A liderança não consegue responder perguntas básicas: quantos tokens cada serviço consumiu, quais chamadores impulsionaram picos, como pedidos e respostas pareceram durante um incidente e quais serviços violaram expectativas de taxa. O engenheiro deve usar recursos de acompanhamento do AI Gateway em tabelas de inferência, tabelas de uso e limitação de taxa para tornar implantações observáveis e limitadas.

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

Mapeie perguntas da liderança a linhas. Atribuição de tokens por serviço e chamador se resolve de registros de uso. Perguntas de payload de incidente se resolvem de tabelas de inferência sob disciplina de retenção. Contenção de picos se resolve de limites de taxa delimitados por classe de identidade. Um serviço que habilita apenas uma linha responde apenas uma pergunta da liderança, por mais moderno que seu dashboard pareça. A documentação atual importa para nomes exatos de tabelas, geração de gateway e comportamentos de payload em um dado espaço de trabalho. O exame testa lógica de seleção de função que sobrevive a essas mudanças de nome. Quando um enunciado pergunta como acompanhar uma implantação, nomeie a função de gateway correspondente à pergunta, seus dados governados e seu dono. Essa precisão é o objetivo. Mantenha avaliação e monitoramento conectados usando os mesmos pontuadores e o mesmo formato de trace nas duas fases. Então uma queda de qualidade em produção pode ser comparada diretamente com o resultado offline que justificou o lançamento, e uma mudança de pontuador não cria duas definições diferentes de bom. Quando um enunciado contrasta um experimento antes do lançamento com análise de tráfego ao vivo, essa continuidade costuma ser a distinção pretendida, e as opções erradas trocam as duas fases. Revisões de monitoramento devem começar das decisões tomadas, e não dos gráficos admirados. Para cada alerta que disparou, registre se levou a rollback, investigação, adição a conjunto de dados ou nenhuma ação, e por quê. Sinais que nunca mudam uma decisão são candidatos a remoção ou ajuste de limite, porque consomem atenção de que quebras reais precisam. Sinais que disparam repetidamente sem donos são achados de pessoal, e não de ferramentas. Esta revisão centrada em decisões mantém dashboards honestos enquanto tráfego e recursos evoluem. Ela também cria o histórico de tendências que permite a uma equipe defender orçamentos de alerta. Em resumo, audite o sistema de monitoramento com o mesmo rigor que ele aplica ao serviço monitorado. A habilitação de gateway deve ser inventariada por serviço com exclusões explícitas justificadas. Alguns serviços internos de baixo risco podem razoavelmente pular registro de payload mantendo atribuição de uso e limites, desde que a decisão e seu dono estejam registrados. Lacunas não inventariadas, em que ninguém sabe se um serviço registra alguma coisa, são o risco real. Mantenha um registro de serviços mapeando cada endpoint e agente às suas funções de gateway, colocações de tabelas, retenção e classes de limite, revisado quando serviços lançam ou aposentam. Enunciados de exame às vezes descrevem um serviço governado ao lado de um endpoint sombra sem acompanhamento. O hábito do registro traz serviços sombra à tona durante revisão, em vez de durante o incidente que os expõe.

### Comparação

| Função de gateway | Pergunta que responde | Dever de desenho |
| --- | --- | --- |
| Tabelas de uso | Quais serviços e chamadores consumiram tokens | Retenha dimensões, restrinja leitores, cadência de revisão |
| Tabelas de inferência | Quais payloads foram enviados e retornados | Retenção, mascaramento, limites de payload, permissões de leitura |
| Limitação de taxa | Como volume é limitado por identidade | Limites por classe, tratamento de explosões, propriedade de violações |

Uso, payload e limites são três funções. Cada uma responde a uma pergunta diferente de acompanhamento.

## Armadilhas comuns

- Responder perguntas de payload em incidente apenas com agregados de uso.
- Reter payloads de inferência indefinidamente sem mascaramento ou disciplina de leitores.
- Definir um único limite global de taxa em vez de limites por classe de identidade.
- Presumir nomes de tabelas de gateway e comportamentos de payload sem ler a documentação atual.
- Habilitar recursos de acompanhamento sem dono revisando atribuição ou violações.

## Foco do exame

- Combine cada pergunta de acompanhamento com tabelas de uso, tabelas de inferência ou limitação de taxa.
- Governe retenção, mascaramento e acesso de payload quando o registro de inferência está ligado.
- Delimite limites de taxa por serviço e identidade com propriedade de violações.
- Verifique forma atual de gateway e comportamentos de tabelas na documentação do espaço de trabalho.

## Resumo

- As funções do AI Gateway acompanham uso, payloads e limites de volume por serviço.
- Tabelas de uso atribuem tokens a serviços, chamadores e cargas.
- Tabelas de inferência preservam payloads governados para investigação de incidentes.
- A limitação de taxa contém explosões e trabalhos descontrolados por classe de identidade.
- A documentação atual de gateway decide tabelas e comportamentos exatos por espaço de trabalho.
