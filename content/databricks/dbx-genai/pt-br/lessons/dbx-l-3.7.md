---
id: dbx-l-3.7
exam: dbx-genai
lang: pt-br
title: "Selecionar o melhor LLM a partir de atributos da aplicação"
summary: "['Atributos da aplicação definem a seleção de modelo antes de qualquer demonstração ser julgada.', 'Restrições rígidas eliminam candidatos antes de a pontuação de preferência começar.', 'Sondas devem ter formato da carga real para expor modos de falha.', 'O custo é medido por pedido concluído em tamanhos de prompt de produção.', 'O registro de seleção declara a troca que foi aceita.']"
---
## Cenário

Três modelos candidatos passam em uma demonstração casual. Um é forte em raciocínio longo em documentos, mas lento e caro por token. Um é rápido e barato, com seguimento de instruções mais fraco em formatos rígidos. Um apoia os idiomas necessários e chamada de ferramentas, mas tem contexto menor. A aplicação precisa de formatos confiáveis, respostas bilíngues, chamadas de ferramentas e latência interativa. O engenheiro deve selecionar o modelo a partir de atributos da aplicação, e não do charme da demonstração.

## O que você precisa saber

### Atributos vêm da aplicação, e não do ranking

A seleção de modelo começa pela lista de atributos que a aplicação impõe: necessidades de contexto de tamanhos de documento e prompt, cobertura de idiomas, suporte a chamada de ferramentas, confiabilidade de saída estruturada, orçamento de latência, custo por pedido e restrições de implantação como região ou tratamento de dados. Pontue cada candidato contra essa lista com testes extraídos da própria aplicação. Posição em ranking de tarefas não relacionadas é evidência fraca, porque a aplicação precisa de uma interseção particular de atributos. Enunciados de exame embutem a lista de atributos em fatos do cenário, como usuários bilíngues, análise posterior rígida ou orçamento de interação de dois segundos. Leia fatos como filtros primeiro e como preferências depois.

### Teste atributos com sondas em formato de aplicação

Cada atributo precisa de uma sonda da carga real. Confiabilidade de formato é sondada com o esquema real e entradas de borda do domínio um. Chamada de ferramentas é sondada com a lista real de ferramentas e falhas de validação de argumentos. Qualidade bilíngue é sondada com perguntas representativas em cada idioma. Latência é sondada em tamanhos realistas de prompt, porque um prompt curto de demonstração esconde o custo de evidência longa. O custo é calculado por pedido concluído da aplicação, incluindo novas tentativas e contexto recuperado, e não por mil tokens isolados. Um candidato que vence sondas genéricas e falha em sondas da aplicação perde, e enunciados que descrevem sucesso de demonstração seguido de falhas de formato em produção ensinam exatamente essa ordenação.

### Trocas são declaradas, e não desejadas para longe

Raciocínio forte em contexto longo a custo alto pode perder para um modelo menor com recuperação que mantém prompts curtos. Geração rápida e barata pode perder quando falhas rígidas de formato criam incidentes posteriores. O registro de seleção deve nomear a troca vencedora de atributos em uma frase, como confiabilidade de formato foi pesada acima de raciocínio bruto porque o contrato do parser é inflexível. Essa frase é o artefato de engenheiro sênior que o objetivo testa. Ela também diz a equipes futuras qual atributo reabriria a decisão se requisitos mudassem. Opções de exame costumam oferecer o modelo melhor no atributo mais ruidoso violando uma restrição rígida. Restrições rígidas eliminam primeiro.

### A disponibilidade na plataforma molda a lista curta

No Databricks, o candidato deve ser alcançável pelo caminho de serviço que a aplicação usa, seja uma opção Foundation Model API ou um modelo personalizado servido, com permissões e suporte de região correspondentes ao espaço de trabalho. Um modelo que não pode ser chamado do endpoint escolhido não é candidato, por mais forte que seu cartão pareça. Metadados e cartões de modelo, cobertos nas próximas lições, fornecem os atributos documentados que sondas então verificam. A seleção se move, portanto, de atributos da aplicação para metadados documentados, para sondas empíricas e para uma troca registrada. Pular a etapa de sondas repete o erro de demonstração que abriu o cenário.

## Como funciona na prática

O exemplo codifica filtros de atributos como um cartão de pontuação. Restrições rígidas removem candidatos antes de a pontuação ponderada começar, espelhando o hábito de seleção que esta lição ensina.

```python
ATTRIBUTES = ['bilingual', 'tool_calling', 'strict_format', 'interactive_latency']
CANDIDATES = {
    'model-a': {'bilingual': True, 'tool_calling': True, 'strict_format': True, 'interactive_latency': False},
    'model-b': {'bilingual': True, 'tool_calling': True, 'strict_format': True, 'interactive_latency': True},
}

def passes(model):
    return all(CANDIDATES[model].get(a, False) for a in ATTRIBUTES)
```

O modelo A falha no atributo de latência, então é eliminado antes de a pontuação de qualidade começar, por mais impressionante que sua demonstração de raciocínio tenha sido. O modelo B passa em cada atributo rígido e só então ganha comparação em sondas de custo e qualidade. Essa ordem, filtros rígidos antes de preferências, é a habilidade transferível. Em uma seleção real você adicionaria resultados medidos de sondas para confiabilidade de formato nos dois idiomas e precisão de argumentos de ferramentas, mais custo por pedido concluído em tamanhos de prompt de produção. O exame comprime essas medições em fatos de cenário. Seu trabalho é honrar os fatos como restrições e escolher o candidato que sobrevive a todos eles, e depois declarar a troca aceita nas preferências restantes. Leia falhas qualitativamente antes de recorrer a um modelo maior. Classifique uma amostra de respostas ruins em grupos como evidência ausente, evidência errada, formato ignorado, conteúdo inseguro e conteúdo correto no tom errado. Cada grupo aponta para um componente diferente, e apenas alguns grupos respondem à escolha de modelo. Essa etapa de classificação é lenta por uma hora e rápida pelo resto do projeto, porque impede a equipe de pagar por um modelo maior para corrigir um problema de dados. A velocidade de desenvolvimento nesta área esconde uma armadilha: é fácil mudar prompts, modelos e fragmentação na mesma tarde e atribuir o resultado à mudança que pareceu mais promissora. Resista a essa atribuição até uma execução controlada isolar a variável. Um notebook compartilhado de avaliação em que uma variável muda por execução, com resultados registrados ao lado das versões de conjunto de dados e pontuador, se paga na primeira regressão confusa. Equipes experientes tratam esse notebook como infraestrutura, e não como rascunho pessoal, e protegem seus conjuntos rotulados de edições casuais. A disciplina parece lenta por um dia e depois torna cada decisão posterior mais rápida, porque evidência substitui debate em revisões de desenho. O desenho de sondas deve incluir entradas em formato de falha para cada atributo, e não apenas em formato de sucesso. Sondas de formato rígido precisam de texto de origem malformado, sondas de chamada de ferramentas precisam de pedidos ambíguos e sondas bilíngues precisam de perguntas em que um modelo descuidado troca de idioma no meio da resposta. Um modelo que passa em sondas educadas e falha em incômodas falhará de modos em formato de produção, porque tráfego de produção é majoritariamente incômodo. Cartões de pontuação de atributos devem, portanto, relatar classes de falha de sondas ao lado de taxas de aprovação, para debates de seleção referenciarem comportamentos observados em vez de afirmações de fabricante. O exame codifica qualidade de sondas descrevendo entradas de demonstração em um enunciado. Sondas em formato de carga, incluindo incômodas, são o padrão de evidência que este objetivo ensina.

### Comparação

| Atributo da aplicação | Sonda da carga | Falha se ignorado |
| --- | --- | --- |
| Tamanho de contexto e prompt | Comprimentos reais de evidência pelo endpoint | Modelo forte que não cabe no fluxo |
| Cobertura de idiomas | Perguntas representativas por idioma | Respostas fluentes que degradam para um grupo de usuários |
| Chamada de ferramentas e formatos | Sondas de esquema e ferramentas com entradas de borda | Quebras de parser e argumentos inválidos de ferramentas |
| Latência e custo | Temporização de ponta a ponta e custo por pedido | Velocidade de demonstração que colapsa em tamanhos de prompt de produção |

Atributos rígidos eliminam candidatos. Preferências são comparadas apenas entre sobreviventes.

## Armadilhas comuns

- Selecionar por posição em ranking ou impressão de demonstração em vez de atributos da aplicação.
- Sondar com prompts de brinquedo que escondem falhas de contexto, idioma, formato e latência.
- Deixar um atributo preferido anular uma restrição rígida violada, como suporte a idiomas.
- Precificar por token isolado em vez de custo por pedido concluído da aplicação.
- Colocar em lista curta modelos que o caminho de serviço escolhido não consegue chamar do espaço de trabalho.

## Foco do exame

- Derive atributos rígidos de fatos da aplicação antes de comparar candidatos.
- Sonde formato, ferramentas, idioma, latência e custo com testes em formato de carga.
- Elimine por restrições rígidas e só então pese preferências.
- Registre a troca aceita em uma frase ligada aos pesos de atributos.

## Resumo

- Atributos da aplicação definem a seleção de modelo antes de qualquer demonstração ser julgada.
- Restrições rígidas eliminam candidatos antes de a pontuação de preferência começar.
- Sondas devem ter formato da carga real para expor modos de falha.
- O custo é medido por pedido concluído em tamanhos de prompt de produção.
- O registro de seleção declara a troca que foi aceita.
