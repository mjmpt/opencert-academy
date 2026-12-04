---
id: aif-l-4.1
exam: aif-c01
lang: pt-br
title: "IA responsável: características, ferramentas, riscos legais, conjuntos de dados e viés"
summary: "As características da IA responsável (viés, equidade, inclusividade, robustez, segurança, veracidade), as ferramentas que ajudam a aplicá-las, como o Amazon Bedrock Guardrails, a escolha sustentável de modelos, os riscos legais da IA generativa, as características dos conjuntos de dados, viés e variância, e como monitorar o viés."
---

## Cenário

Uma plataforma de recrutamento usa ML para ranquear candidatos a vagas e um assistente de IA generativa para escrever feedback aos candidatos que não foram pré-selecionados. Uma jornalista procura a empresa com uma análise: candidatos com mais de 50 anos aparecem com muito menos frequência nas primeiras posições do ranking, e uma candidata reprovada recebeu um feedback que mencionava uma "falta de graduação recente", o que não constava na candidatura dela. O diretor de riscos abre um incidente e pede ao líder de IA uma revisão completa de IA responsável: o que deu errado, qual é a exposição legal e quais controles a plataforma precisa.

## O que você precisa saber

### Características da IA responsável

O guia da prova lista as características que você precisa conhecer:

- **Viés**: desvio sistemático nos dados ou na saída do modelo que prejudica algumas pessoas ou casos.
- **Equidade**: os resultados não prejudicam grupos (por exemplo, por idade, gênero ou etnia) sem um motivo válido e ligado ao trabalho.
- **Inclusividade**: o sistema funciona para toda a gama de pessoas que o usam: idiomas, habilidades, sotaques, origens.
- **Robustez**: o sistema continua funcionando corretamente quando as entradas são ruidosas, incomuns ou levemente alteradas, e resiste à manipulação.
- **Segurança**: o sistema evita saídas nocivas e ações nocivas.
- **Veracidade**: as saídas são verdadeiras e precisas; o sistema não inventa fatos.

Outras dimensões frequentemente listadas junto a essas são explicabilidade, transparência, privacidade e segurança, governança e controlabilidade.

### Ferramentas que ajudam

- **Amazon Bedrock Guardrails** aplica salvaguardas configuráveis a prompts e respostas: filtros de conteúdo (ódio, insultos, conteúdo sexual, violência, má conduta, ataque a prompts), tópicos negados, filtros de palavras, filtros de informações sensíveis (bloquear ou mascarar dados pessoais), verificações de embasamento contextual (detectar respostas sem base ou irrelevantes) e verificações de Raciocínio Automatizado. Pode ser aplicado durante a invocação do modelo ou pela API ApplyGuardrail.
- **Amazon SageMaker Clarify** detecta viés em dados e modelos e explica previsões com atribuição de importância das características. A AWS informa que o Clarify não está mais aberto a novos clientes; clientes existentes continuam usando-o.
- **Amazon Augmented AI (Amazon A2I)** acrescenta fluxos de revisão humana para previsões de baixa confiança ou sensíveis.
- **Avaliações do Amazon Bedrock** podem incluir métricas como toxicidade e robustez na avaliação de modelos.

### Escolha responsável de modelos

Escolher um modelo também é uma decisão de responsabilidade. Considere o **impacto ambiental e a sustentabilidade**: modelos maiores consomem mais energia para treinar e executar. Se um modelo menor atinge o padrão de qualidade, ele usa menos recursos por solicitação. O Pilar de Sustentabilidade do AWS Well-Architected incentiva o dimensionamento adequado e o uso eficiente de serviços gerenciados. Considere também a documentação do provedor sobre dados de treinamento, testes de segurança e licenciamento.

### Riscos legais da IA generativa

| Risco | Exemplo |
|---|---|
| Alegações de violação de propriedade intelectual | Texto ou imagens gerados muito parecidos com obras protegidas por direitos autorais |
| Saídas enviesadas do modelo | Feedback ou decisões que discriminam um grupo protegido |
| Perda de confiança dos clientes | Reportagens públicas sobre saídas injustas ou erradas |
| Risco para o usuário final | Usuários agem com base em conselhos errados e sofrem dano |
| Alucinações | Afirmações falsas sobre pessoas ou fatos reais, que podem ser difamatórias ou enganosas |

### Características de bons conjuntos de dados

- **Inclusividade e diversidade**: os dados cobrem os grupos e as situações que o modelo vai encontrar.
- **Fontes de dados curadas**: origens conhecidas e confiáveis, com coleta documentada.
- **Conjuntos equilibrados**: nenhum grupo ou classe é tão raro que o modelo aprenda pouco sobre ele, nem tão dominante que distorça os resultados.
- **Representativos do mundo real**, e não simplesmente uma cópia de decisões passadas que já eram enviesadas.

### Viés e variância

- **Viés alto** (no sentido estatístico) significa que o modelo é simples demais e sofre de subajuste: ele erra para todos e costuma ser pior em padrões de minorias que nunca aprendeu.
- **Variância alta** significa que o modelo é sensível demais aos dados de treinamento e sofre de sobreajuste: vai bem nos dados de treinamento e mal em dados novos.
- Os dois podem **afetar grupos demográficos** de forma diferente. Um modelo treinado principalmente com um grupo pode ser preciso no conjunto geral e impreciso para os outros.

### Detectando e monitorando viés, confiabilidade e veracidade

- **Análise da qualidade dos rótulos**: verifique se os rótulos carregam vieses humanos passados, como decisões históricas de contratação.
- **Auditorias humanas**: especialistas revisam amostras de decisões e saídas em uma agenda definida.
- **Análise por subgrupo**: calcule métricas (taxa de seleção, precisão, revocação) separadamente por grupo e compare.
- **Monitoramento em produção**: acompanhe o desvio dessas métricas por subgrupo ao longo do tempo.

## Como funciona na prática

A revisão do líder de IA gera achados e ações.

```text
Revisão de IA responsável: incidente RISK-219

Achado 1: modelo de ranqueamento
  Análise por subgrupo (últimos 6 meses, 48.000 candidatos)
  Faixa etária     Candidatos  Pré-selecionados  Taxa de seleção
  Menos de 30      14.200      2.130             15,0%
  30 a 49          25.600      3.580             14,0%
  50 ou mais        8.200        490              6,0%
  Razão 50+ vs. grupo mais alto: 6,0 / 15,0 = 0,40 (muito abaixo da paridade)
  Causa raiz: rótulos = pré-seleções passadas dos recrutadores; característica "anos desde a graduação"
  Ação: remover características que funcionam como proxy de idade, treinar de novo com rótulos ligados à vaga,
        recalcular as métricas por subgrupo antes da liberação, auditoria humana trimestral

Achado 2: assistente de feedback
  Alucinação de "falta de graduação recente" (não constava na candidatura)
  Ação: basear o feedback somente nos critérios pontuados passados ao prompt
        Bedrock Guardrails: verificação de embasamento contextual nas respostas,
        tópico negado "idade, gênero, etnia, saúde",
        filtro de informações sensíveis mascara dados pessoais nos logs
        A2I com revisão humana de todo feedback durante a remediação de 60 dias

Achado 3: exposição legal
  Possível ação por discriminação, perda de confiança dos clientes
  Ação: revisão jurídica, notificar os clientes afetados, publicar declaração de equidade
```

### Por que os proxies importam

O modelo nunca viu uma coluna de "idade". Ele aprendeu a idade a partir de "anos desde a graduação", que se correlaciona com a idade. Remover um atributo protegido não basta; os proxies também precisam ser encontrados e testados. A análise por subgrupo foi o que revelou o problema.

### Verificando a correção

Depois do retreinamento, a equipe refaz a análise por subgrupo em um conjunto reservado antes da liberação. O critério de liberação exige que as taxas de seleção entre as faixas etárias fiquem dentro de um intervalo acordado, e que a precisão por grupo seja semelhante, para que a correção não simplesmente selecione mais pessoas ao acaso.

## Armadilhas comuns

- **Remover o atributo protegido e parar por aí.** Proxies como CEP ou ano de formatura podem carregar o mesmo viés.
- **Usar decisões humanas passadas como rótulos sem checá-las.** O modelo aprende o viés antigo.
- **Medir apenas a acurácia geral.** Calcule as métricas por subgrupo.
- **Confiar nos prompts para a segurança.** Use filtros e verificações de embasamento do Guardrails, além de revisão humana para saídas de alto impacto.
- **Ignorar o tamanho e a energia do modelo.** Um modelo menor que atende à necessidade é a escolha mais responsável.

## Foco do exame

- Defina viés, equidade, inclusividade, robustez, segurança e veracidade.
- Identifique ferramentas como Amazon Bedrock Guardrails, SageMaker Clarify e A2I, e o que cada uma faz.
- Reconheça os riscos legais da IA generativa: alegações de propriedade intelectual, saídas enviesadas, perda de confiança, risco para o usuário final e alucinações.
- Descreva boas características de conjuntos de dados e os efeitos de viés e variância sobre grupos.
- Descreva formas de detectar e monitorar viés: análise da qualidade dos rótulos, auditorias humanas e análise por subgrupo.

## Resumo

- A IA responsável cobre equidade, inclusividade, robustez, segurança, veracidade e mais.
- O Bedrock Guardrails filtra conteúdo nocivo, tópicos negados e dados pessoais, e verifica o embasamento.
- Os conjuntos de dados devem ser diversos, curados, equilibrados e representativos.
- Erros de viés e variância podem atingir alguns grupos com mais força; a análise por subgrupo os revela.
- Os riscos legais incluem alegações de propriedade intelectual, discriminação e dano por alucinações; a revisão humana os limita.
