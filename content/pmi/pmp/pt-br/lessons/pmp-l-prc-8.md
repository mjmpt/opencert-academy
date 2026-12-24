---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: pt-br
title: "Planejar e gerenciar cronograma: construir e criar linha de base"
summary: "Prepare o cronograma conforme a abordagem escolhida, estime tarefas e defina a linha de base do plano."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário do projeto
Uma autoridade portuária planeja ampliar um terminal envolvendo obras civis, compra de guindastes e novo sistema operacional. Obras civis seguem janelas climáticas e tábuas de maré. Fabricação de guindastes está planejada em 30 semanas. Software atua em incrementos ágeis, mas precisa integrar em datas fixas de comissionamento. O gerente precisa construir um cronograma único respeitando a espinha dorsal preditiva, estimar tarefas com evidência, coordenar com operações portuárias e o projeto vizinho de dragagem, e definir linha de base para medir desvios com honestidade.
:::

## Construção e linha de base do cronograma do projeto

### Preparação do cronograma acompanha a abordagem de desenvolvimento

**Preparação do cronograma acompanha a abordagem de desenvolvimento**: comece pelo ritmo de cada componente. Obras civis recebem rede preditiva ancorada em marés e clima. Guindastes recebem marcos de compra contados a partir da fabricação. Software recebe planos de iteração ligados a datas de integração sem fingir escopo fixo com trimestres de antecedência. Coerência híbrida mora nas junções: um único artefato carrega os três ritmos, detalhado no curto prazo e em marcos no longo prazo.

Avalie a preparação verificando se o ritmo de cada componente combina com sua abordagem e as junções alinham com datas centrais.

### Estimativa usa benchmarks, histórico e três pontos

**Estimativa usa benchmarks, histórico e três pontos**: combine durações, dependências, marcos e story points quando aplicável, apoiados em histórico e benchmarks. A montagem dos guindastes usa dois terminais comparáveis e estimativa de três pontos onde há incerteza: otimista 10, mais provável 14 e pessimista 18 semanas resultam em (10 + 4×14 + 18) / 6 = 14 semanas. Taxas históricas de parada por maré ajustam durações civis. Registrar a base permite distinguir erro de estimativa, atraso de execução e mudança de escopo.

Avalie estimativas verificando se base, fonte histórica e valores de três pontos constam nas tarefas relevantes.

### Dependências e coordenação expõem as restrições reais

**Dependências e coordenação expõem as restrições reais**: sequencie incluindo dependências externas: entrega do canal pelo projeto de dragagem, fechamentos de berço de operações e desvios municipais de utilidades. A montagem espera tanto o envio do guindaste quanto o reforço paralelo do cais. A linha de base coloca ambos na semana 36. Um atraso em qualquer ramo pode adiar o início da montagem, então atribua responsável a cada um e monitore ambos.

Avalie a rede verificando se dependências externas têm responsáveis e datas confirmadas por eles.

### Linha de base congela a referência contra a qual se mede variação

**Linha de base congela a referência contra a qual se mede variação**: registrar datas aprovadas após acordo sobre marcos e propriedade de folgas cria a referência de desempenho. A linha de base versionada vai para operações e projeto vizinho, acompanhada de plano de gestão do cronograma definindo cadência de atualização, limites de variação e rotas de mudança.

Avalie a linha de base verificando se datas aprovadas são versionadas, compartilhadas e controladas por mudanças.

## Mapeamento de caminho crítico e marcos

Construa e defina a linha de base do cronograma de expansão cobrindo obras civis, guindastes e incrementos de software.

1. Planeje o ritmo de cada componente por abordagem, detalhado no curto prazo e por marcos no longo.
2. Estime tarefas-chave por benchmarks e histórico usando três pontos em alta incerteza.
3. Sequencie dependências incluindo dragagem, fechamentos de berço e desvios com datas confirmadas.
4. Trace a cadeia dos guindastes achando o predecessor determinante para concentrar contingência.
5. Acorde marcos e propriedade de folgas, depois defina linha de base e versão.
6. Publique o plano de gestão do cronograma: cadência, limites e rota de mudança.

```text
extrato da linha de base do cronograma
obras civis do berço: rede preditiva, janelas de maré, marco semana 40
guindastes: fabricação termina semana 30, envio termina semana 36
reforço paralelo do cais: pronto semana 36
montagem semanas 36 a 42, depois comissionamento até semana 44
portão de comissionamento: semana 48, compartilhado com operações portuárias
software: incrementos a cada 3 semanas, evento de integração semana 44
exemplo três pontos: (10 + 4x14 + 18) / 6 = 14 semanas
versão linha de base 1.0, projeto vizinho de dragagem notificado
```

O extrato mostra planejamento híbrido em um único artefato. Software segue ágil no curto prazo enquanto sua integração trava na cadeia dos guindastes. O cálculo de três pontos fica auditável e notificar dragagem na linha de base transforma coordenação em dependência gerenciada.

| Componente | Ritmo | Âncora-chave |
|---|---|---|
| Obras civis | Rede preditiva | Marco de maré semana 40 |
| Guindastes | Marcos de compra | Envio e cais prontos semana 36 |
| Software | Incrementos de 3 semanas | Integração semana 44 |

## Armadilhas de entrega a observar

- **Detalhe uniforme em tudo.** Software distante superplanejado e obra climática pouco protegida.
- **Estimativas sem base.** Variação sem diagnóstico desperdiça conversas de recuperação.
- **Dependências externas presumidas.** Datas não confirmadas viram surpresas críticas.
- **Contingência espalhada igual.** Predecessores determinantes merecem proteção prioritária.
- **Sem linha de base.** Atraso vira opinião por falta de referência fixa.

:::predict A tarefa C tem 6 dias de **folga total** e 2 dias de **folga livre**. Ela atrasa 4 dias. A data final do projeto muda?
Não. Como o atraso de 4 dias cabe nos 6 dias de **folga total** da tarefa C, a data final do projeto não muda, embora ultrapasse os 2 dias de **folga livre** e atrase sua sucessora imediata em 2 dias.
:::

:::warning Vigie também caminhos quase críticos
Um caminho com apenas 1 ou 2 dias de folga pode virar o novo caminho crítico após um pequeno atraso de fornecedor. Monitore atividades de folga zero e quase críticas todo ciclo.
:::

### Checagem de dependências e amortecedores do cronograma

Antes de publicar a linha de base, desafie durações otimistas com histórico e estimativas de três pontos onde houver incerteza. Confirme que antecipações, atrasos, marcos externos e janelas regulatórias constem explicitamente no diagrama de rede.

### Feche a decisão de folga sem mover a data errada

O planejador detém o cálculo de rede e o dono da atividade confirma o término real. Registre os seis dias de folga total separados dos dois dias de folga livre antes de aprovar recuperação. Um atraso de quatro dias consome toda a folga livre, atrasando a sucessora imediata em dois dias, mas sobram dois dias de folga total sem mover a data final do projeto sob as premissas da rede. Essa distinção também aparece no caso do terminal na lição 8b, em que os 10 dias úteis de folga relativa do envio e os 10 dias de margem até o portão são medidas distintas.

:::exam-lens O que o ECO de julho de 2026 avalia
- Preparar ritmos de cronograma por abordagem alinhando junções em artefato único.
- Estimar por histórico e benchmarks registrando valores de três pontos.
- Confirmar dependências externas com responsáveis e datas antes da linha de base.
- Definir linha de base de marcos sob controle de mudanças com plano de gestão.
:::
