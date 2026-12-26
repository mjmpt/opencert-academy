---
id: dbx-l-3.13
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.13
lang: pt-br
title: Habilitar sistemas multiagente a recuperar dados por Genie e APIs conversacionais
summary: Especialistas Genie atendem perguntas governadas de dados dentro de um sistema multiagente. Interfaces conversacionais são contratos
  de ferramenta entre supervisor e especialista. Contexto resolvido viaja com cada pergunta delegada. A delegação deve preservar direitos de quem
  chama sobre tabelas governadas. Descrições e regras de combinação decidem roteamento e tratamento de discordância.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/genie/
  title: Genie (Databricks docs)
  checked: 2026-12-10
  expect:
  - Genie
- url: https://docs.databricks.com/aws/en/agents/agent-bricks/multi-agent-supervisor
  title: Supervisor Agent for multi-agent systems (Databricks docs)
  checked: 2026-12-10
  expect:
  - Supervisor Agent
  - MCP servers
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
Um agente supervisor deve responder perguntas que precisam tanto de evidência em documentos quanto de dados estruturados de negócio. Especialistas em documentos tratam manuais, enquanto um especialista baseado em Genie responde perguntas sobre tabelas governadas em linguagem natural. Usuários reclamam que o supervisor ou adivinha fatos de tabela a partir de documentos ou ignora completamente o especialista de dados. O engenheiro deve ligar o especialista de dados por sua interface conversacional com delegação e permissões claras.
:::

## O que você precisa saber

### Especialistas Genie respondem perguntas de dados conversacionalmente

O Genie fornece uma interface em linguagem natural sobre dados governados, para um usuário ou um agente supervisor poder fazer uma pergunta de negócio e receber uma resposta fundamentada em tabelas que o espaço de trabalho permite. Em um desenho multiagente, esse especialista atende perguntas de dados estruturados, assim como um especialista em documentos atende manuais. O supervisor delega por descrição, como ensinado no domínio um, e o especialista Genie retorna uma resposta que o supervisor pode citar ou repassar. Enunciados de exame descrevem esta ligação quando uma resposta combinada precisa de números de tabelas mais redação de documentos. A habilidade avaliada é desenho de delegação, e não escrever SQL à mão dentro do prompt do supervisor.

### APIs conversacionais são contratos de ferramenta para o supervisor

Seja o especialista alcançado por uma interface de conversa Genie, um endpoint de agente ou um endpoint de serviço com API estilo responses, o supervisor enxerga um contrato de ferramenta: uma pergunta entra, uma resposta fundamentada com sua base volta. A entrada deve carregar o contexto resolvido do domínio 3.4, como produto, região e período, ou o especialista responderá uma pergunta mais vaga do que a que o usuário fez. A saída deve preservar valores e qualquer proveniência que o especialista fornece, para a resposta final não parafrasear números em erros. Enunciados que mencionam números adivinhados ao lado de texto correto de documento apontam para uma delegação ausente de dados estruturados, por mais fluente que o supervisor soe.

### Permissões viajam com a delegação

Um supervisor que pode fazer perguntas a um especialista de dados em nome de usuários não deve ampliar o que esses usuários podem ver. Acesso a Genie e tabelas é governado no Unity Catalog, e o desenho de delegação deve respeitar direitos de quem chama pelo caminho do especialista. Passar uma identidade privilegiada em cada chamada de especialista derrota a governança em nível de tabela e vaza agregados restritos. O desenho declara sob permissões de quem cada delegação executa e testa com um usuário restrito. Cenários de exame sobre um usuário recebendo números de uma região à qual não tem acesso testam este caminho de permissão de delegação, e não redação de prompt. Roteie permissões corretamente e a resposta combinada permanece útil e lícita.

### Descrições decidem roteamento entre especialistas em documentos e em dados

O supervisor roteia por descrições de especialistas, então a descrição do especialista Genie deve atender perguntas estruturadas em linguagem de negócio reconhecível, enquanto o especialista em documentos recusa explicitamente perguntas de fatos de tabela. Instruções de combinação devem declarar como tratar discordância entre uma afirmação de documento e um valor de tabela, favorecendo a fonte de dados governada para números. Teste o roteamento com perguntas de cada domínio e com perguntas mistas que precisam de ambos. Sintomas de roteamento errado viram então correções de descrição, como na lição dividida do Agent Bricks. O exame espera esta ligação em três partes: propriedade de especialista por descrição, contratos que carregam contexto e delegação correta em permissões sob um coordenador.

## Como funciona na prática

O exemplo registra dois especialistas com descrições de propriedade e mostra o supervisor passando contexto resolvido ao especialista de dados. Nomes de endpoints são marcadores de configuração para os serviços do espaço de trabalho em uso.

```python
SPECIALISTS = {
    'documents': 'Owns manual and policy wording questions. Returns cited passages.',
    'business_data': 'Owns figures and facts from governed tables via Genie. '
                      'Returns values with the basis used.',
}

def ask_data(question, context):
    payload = {'question': question, 'context': context}
    return payload  # sent to the Genie specialist conversational interface
```

As descrições fazem o trabalho de roteamento antes de qualquer modelo ser chamado. Uma pergunta de números corresponde à propriedade business_data, uma de redação corresponde a documentos e uma mista aciona ambas as delegações sob as instruções de combinação. O payload mostra contexto viajando com a pergunta, para o especialista responder à pergunta de negócio resolvida, e não a um fragmento cheio de pronomes. Permissões são aplicadas dentro do caminho do especialista, preservando governança Unity Catalog sobre as tabelas. No exame, quando um supervisor adivinha números enquanto trechos precisos estão ao lado, a peça ausente é quase sempre esta ligação do especialista de dados com propriedade, contexto e direitos declarados explicitamente.

Perguntas mistas merecem sua própria classe de teste em avaliação multiagente. Uma pergunta que precisa de um número de tabelas mais uma cláusula de manuais falha se qualquer delegação descartar contexto ou se regras de combinação tratarem discordância mal. Construa essas perguntas deliberadamente, com campos de contexto resolvido anexados, e afirme valores, citações e comportamento de precedência separadamente. Precisão de roteamento em perguntas de domínio único pode esconder falha completa em mistas, que são as perguntas que executivos realmente fazem. Enunciados de exame frequentemente combinam ambas as necessidades em uma frase. Candidatos que testam delegações mistas explicitamente, com verificações de permissão por especialista, respondem a esses enunciados com desenhos que funcionam além da demonstração.

### Comparação

| Elemento de ligação | Comportamento do supervisor | Falha quando ausente |
| --- | --- | --- |
| Descrições de propriedade de especialistas | Roteia números ao especialista de dados | Supervisor adivinha números a partir de documentos |
| Payload que carrega contexto | Campos resolvidos viajam com a pergunta | Especialista responde pergunta mais vaga do que a feita |
| Delegação correta em permissões | Direitos de quem chama governam acesso a tabelas | Números restritos vazam pelo supervisor |
| Instruções de combinação | Dados governados vencem discordâncias de números | Afirmações contraditórias de documento e tabela mescladas às cegas |

Evidência em documentos e fatos governados de tabela são trabalhos diferentes de especialistas sob um coordenador.

Uma gerente regional pede a receita do trimestre passado e a política que define uma devolução. Envie a pergunta sobre receita ao serviço de dados governado com a região e o período pretendidos. Recupere a política da fonte documental. Antes de apresentar a resposta, verifique se a política se aplica ao período informado e identifique cada fonte separadamente.

:::predict Um supervisor combina evidências de manuais com uma resposta do Genie, mas o especialista de tabelas recebe apenas “e no mês passado?” e uma identidade privilegiada retorna um total regional restrito. Quais dois controles de delegação faltam?
Passe à pergunta o contexto resolvido de produto, região e período, e imponha os direitos do solicitante no caminho do especialista Genie pelo Unity Catalog. Preserve valores e proveniência retornados pelo especialista para a combinação. Não confie no texto do prompt do supervisor para substituir controles de acesso.
:::

```oca-lab
{
  "id": "dbx-genai-3-13-genie-delegation",
  "type": "branch",
  "title": "Delegue com segurança perguntas sobre dados governados",
  "start": "context",
  "nodes": {
    "context": {
      "prompt": "Um usuário pede o total da região premium no mês passado. O supervisor resolve período e produto, mas envia apenas “e no mês passado?” ao especialista Genie. O que o contrato da ferramenta deve transportar?",
      "choices": [
        {
          "label": "Passe o período, produto e região resolvidos junto com a pergunta e preserve o valor e a proveniência retornados.",
          "verdict": "best",
          "outcome": "O especialista responde à pergunta de negócio pretendida",
          "explain": "O contexto resolvido evita uma consulta vaga. Preservar valores e base permite que o supervisor combine os resultados sem alterar o número.",
          "next": "permissions"
        },
        {
          "label": "Envie apenas o fragmento e peça ao supervisor para inferir os filtros ausentes a partir do texto do manual.",
          "verdict": "avoid",
          "outcome": "O especialista de dados recebe um pedido sem especificação suficiente",
          "explain": "O texto do documento não fornece com segurança filtros de tabela como período ou região. Passe explicitamente o contexto estruturado."
        }
      ]
    },
    "permissions": {
      "prompt": "O especialista retorna um valor regional usando uma identidade com mais acesso ao Unity Catalog do que o solicitante. O que a equipe deve mudar?",
      "choices": [
        {
          "label": "Mantenha a identidade privilegiada e confie que o prompt do supervisor não mencionará valores restritos.",
          "verdict": "avoid",
          "outcome": "Um controle de acesso é substituído por uma instrução de linguagem",
          "explain": "O texto do prompt não impõe a autorização do Unity Catalog. Restrinja o acesso dentro do caminho do especialista."
        },
        {
          "label": "Faça o caminho do especialista respeitar os direitos do solicitante e teste com um usuário restrito.",
          "verdict": "best",
          "outcome": "A delegação preserva os limites de dados do usuário",
          "explain": "Uma identidade privilegiada do especialista pode expor agregados restritos. O projeto de delegação precisa definir e testar o caminho de permissões."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Deixar o supervisor inventar números de tabela em vez de delegar ao especialista Genie.
- Rotear por descrições vagas para perguntas de dados caírem no especialista em documentos.
- Enviar perguntas nuas sem contexto resolvido ao especialista de dados.
- Delegar sob uma identidade privilegiada que amplia o acesso de quem chama a tabelas.
- Mesclar discordâncias entre documento e tabela sem regra declarada de precedência.
:::

:::exam-lens Foco do exame
- Delegue perguntas de dados estruturados a um especialista Genie por sua interface conversacional.
- Carregue contexto resolvido no payload do especialista e preserve valores retornados.
- Aplique permissões de quem chama por delegação a tabelas governadas.
- Escreva descrições de propriedade e regras de combinação para perguntas mistas.
:::

## Resumo

- Especialistas Genie atendem perguntas governadas de dados dentro de um sistema multiagente.
- Interfaces conversacionais são contratos de ferramenta entre supervisor e especialista.
- Contexto resolvido viaja com cada pergunta delegada.
- A delegação deve preservar direitos de quem chama sobre tabelas governadas.
- Descrições e regras de combinação decidem roteamento e tratamento de discordância.
