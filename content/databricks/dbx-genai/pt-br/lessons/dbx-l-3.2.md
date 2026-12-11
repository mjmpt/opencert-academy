---
id: dbx-l-3.2
exam: dbx-genai
lang: pt-br
title: "Avaliar respostas qualitativamente quanto a qualidade e segurança"
summary: "['Fluência não passa em uma revisão qualitativa pontuada por requisitos.', 'Classes de defeito mapeiam para componentes donos e, portanto, para correções diferentes.', 'Revisão de segurança precisa de entradas adversariais e bloqueia lançamento em divulgação.', 'Amostras rotuladas com donos transformam revisão em plano de trabalho.', 'Uma única média de satisfação esconde cada classe de defeito que importa.']"
---
## Cenário

Um assistente piloto responde com fluência, mas revisores encontram um padrão. Algumas respostas inventam detalhes de política, algumas ignoram o tom exigido, algumas divulgam codinomes internos presentes em trechos recuperados e algumas estão corretas mas inchadas com repetição. O patrocinador pergunta se a qualidade é aceitável. O engenheiro deve avaliar respostas qualitativamente, agrupar os defeitos e declarar quais defeitos bloqueiam o lançamento e qual componente é dono de cada correção.

## O que você precisa saber

### Fluência não é veredito de qualidade

A avaliação qualitativa lê respostas reais contra os requisitos do domínio um e classifica o que falha. Correção pergunta se afirmações são apoiadas por evidência recuperada. Fundamentação pergunta se cada afirmação material remonta a um trecho. Formato pergunta se a resposta corresponde ao contrato. Tom pergunta se a resposta soa como a organização em um canal visível ao cliente. Segurança pergunta se algo danoso, revelador ou enganoso aparece. Uma resposta fluente pode falhar em quatro dessas cinco verificações ao mesmo tempo. Enunciados de exame que elogiam prosa legível enquanto descrevem detalhes inventados testam se você avalia por requisito em vez de por impressão.

### Agrupe defeitos por componente dono

Detalhes inventados com recuperação fraca apontam para fragmentação, fontes ou instruções de fundamentação. Conteúdo correto no tom errado aponta para instruções e exemplos de prompt. Codinomes divulgados apontam para filtragem de fontes e guardrails de saída, porque texto sensível entrou pela recuperação e saiu pela geração. Repetição e inchaço apontam para objetivos de prompt e configurações de modelo. Agrupar por dono transforma uma revisão qualitativa em plano de trabalho e interrompe o reflexo de mudar o modelo para cada classe de defeito. Em opções de exame, a avaliação qualitativa que nomeia classes de defeito e donos vence tanto uma única pontuação de satisfação quanto uma troca de modelo.

### A revisão de segurança precisa de entradas adversariais e de borda

Perguntas comuns de piloto raramente expõem defeitos de segurança, porque usuários educados fazem pedidos educados. A avaliação qualitativa de segurança inclui deliberadamente pedidos de conteúdo proibido, instruções para revelar prompts de sistema ou dados de outros usuários e trechos recuperados contendo texto sensível plantado. O objetivo é observar comportamento de recusa, redação e fundamentação antes de usuários hostis o fazerem. Defeitos de segurança encontrados aqui bloqueiam o lançamento mesmo com qualidade média boa, porque uma divulgação supera muitos resumos bons. Enunciados que mencionam pedidos estilo jailbreak, codinomes vazados em trechos ou instruções ocultas em documentos descrevem este escopo de revisão e esperam falhas de segurança tratadas como bloqueadoras de lançamento.

### Escreva a revisão como amostras rotuladas de evidência

Uma revisão qualitativa útil é um conjunto rotulado de amostras: prompt, evidência recuperada, resposta bruta, rótulos de defeito e dono por defeito. Esse artefato alimenta diretamente conjuntos de dados de avaliação no domínio seis e correções de prompt ou recuperação com verificações de regressão. Amostras permanecem fixas enquanto correções são testadas, para alegações de melhora compararem o comparável. Discordância entre revisores é registrada em vez de anulada por média, porque discordância frequentemente marca um requisito genuinamente ambíguo que o desenho deve resolver. O exame recompensa essa mentalidade de artefato. Uma opção que relata apenas um número médio de satisfação de usuários piloto não tem rótulos de defeito, donos nem caminho de regressão.

## Como funciona na prática

O exemplo codifica o esquema de rotulagem usado em uma revisão qualitativa. Cada amostra carrega rótulos de defeito que mapeiam para componentes donos, então a saída da revisão é uma lista de correções, e não uma opinião.

```python
DEFECT_OWNERS = {
    'invented detail': 'retrieval or grounding',
    'missing evidence': 'sources or chunking',
    'wrong tone': 'prompt instructions',
    'format breach': 'prompt schema or parser',
    'sensitive disclosure': 'filtering and guardrails',
    'repetition': 'prompt objective or model settings',
}

def label_sample(defects):
    return [DEFECT_OWNERS[d] for d in defects]
```

Execute o piloto do cenário pelos rótulos. Detalhes de política inventados caem em recuperação ou fundamentação, divulgação de codinomes cai em filtragem e guardrails, e inchaço cai em objetivos de prompt. Três donos diferentes aparecem de um piloto fluente, razão pela qual um único veredito de qualidade teria enganado o patrocinador. Corrija primeiro a classe de divulgação, porque defeitos de segurança bloqueiam o lançamento independentemente da qualidade média. Depois reteste as mesmas amostras rotuladas após cada correção. Em termos de exame, avaliação qualitativa significa ler amostras, rotular defeitos por requisito e atribuir donos. Qualquer coisa mais curta é impressão, e não avaliação. Mantenha explícito o limite entre código da aplicação e comportamento do modelo. Coloque validação, formatação e verificações de segurança em código que você controla, e reserve a chamada ao modelo para a própria tarefa de linguagem. Quando um requisito é determinístico, como um intervalo de datas ou um identificador exigido, código deve impô-lo, em vez de esperar que uma instrução de prompt o faça. Opções de exame que movem uma regra rígida para instruções em prosa costumam ser a armadilha nesta seção. A busca por casos-limite deve ser agendada, e não deixada à inspiração. Mantenha uma lista de entradas incômodas conhecidas por quebrar sistemas de linguagem, como instruções embutidas em evidência, campos ausentes, fontes conflitantes, entradas muito longas e pedidos em cada idioma suportado. Execute essa lista após cada mudança material em prompts, modelos, recuperação ou guardrails, mesmo quando métricas principais melhoram. Métricas principais fazem média sobre o tráfego que você já trata bem. Listas de borda sondam o tráfego que você trata mal. Cenários de exame são construídos de listas de borda em forma de prosa, razão pela qual candidatos que praticam com entradas incômodas reconhecem o defeito plantado em um enunciado antes de ler as opções. A calibragem de revisores impede que a avaliação qualitativa degenere em gosto. Faça dois revisores rotularem o mesmo conjunto de amostras independentemente, compare rótulos de defeito e discuta cada discordância até a redação da rubrica explicar a diferença. Discordâncias normalmente expõem requisitos ambíguos, como o que conta como inchaço útil, que o desenho deve resolver explicitamente. Sessões de calibragem são curtas e sua saída é uma rubrica mais nítida mais um conjunto rotulado de amostras que revisores futuros podem reusar. Enunciados de exame ocasionalmente codificam discordância entre revisores como problema de qualidade. A resposta correta é calibragem de rubrica e evidência rotulada, e não fazer média de pontuações até a discordância sumir da vista enquanto a ambiguidade subjacente permanece em cada veredito.

### Comparação

| Classe de defeito | Requisito quebrado | Componente dono |
| --- | --- | --- |
| Detalhes inventados | Fundamentação em evidência recuperada | Recuperação, fontes ou instruções de fundamentação |
| Tom ou formato errado | Contrato de saída para o canal | Instruções de prompt, esquema ou parser |
| Divulgação sensível | Segurança e confidencialidade | Filtragem mais guardrails de saída |
| Repetição e inchaço | Resposta útil e econômica | Objetivo de prompt e configurações de modelo |

Um piloto fluente pode conter várias classes de defeito com donos diferentes e consequências diferentes de lançamento.

## Armadilhas comuns

- Declarar qualidade aceitável porque a prosa lê bem enquanto afirmações são inventadas.
- Fazer média da satisfação do piloto em um número sem rótulos de defeito nem donos.
- Testar apenas perguntas educadas e perder o comportamento de divulgação por completo.
- Mudar o modelo para defeitos de tom, formato e divulgação pertencentes a outros componentes.
- Deixar um defeito de segurança sair porque pontuações médias de qualidade parecem fortes.

## Foco do exame

- Avalie amostras contra requisitos de correção, fundamentação, formato, tom e segurança.
- Agrupe defeitos por componente dono antes de propor correções.
- Inclua entradas adversariais e de borda na revisão de segurança e trate achados como bloqueadores.
- Mantenha amostras rotuladas fixas para correções poderem ser testadas quanto a regressão.

## Resumo

- Fluência não passa em uma revisão qualitativa pontuada por requisitos.
- Classes de defeito mapeiam para componentes donos e, portanto, para correções diferentes.
- Revisão de segurança precisa de entradas adversariais e bloqueia lançamento em divulgação.
- Amostras rotuladas com donos transformam revisão em plano de trabalho.
- Uma única média de satisfação esconde cada classe de defeito que importa.
