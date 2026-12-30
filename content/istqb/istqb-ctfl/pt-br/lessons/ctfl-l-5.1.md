---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: pt-br
title: "Planejamento de teste, contribuições em iterações e critérios de entrada ou saída"
summary: "Estruture um plano de teste abrangendo escopo, cronograma, riscos e abordagem; explique como os testadores agregam valor no planejamento de release e de iteração; e compare critérios de entrada (Definição de Preparado) com critérios de saída (Definição de Pronto)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral do Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "O Guia do Scrum"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Impasse de prontidão de lançamento em uma operadora ferroviária regional
Uma operadora de trens suburbanos planeja uma atualização trimestral do seu aplicativo móvel de bilhetagem, adicionando teto tarifário por aproximação (*tap-to-ride*) e validação offline de bilhetes. Três semanas antes da virada prevista, o líder de desenvolvimento declara o congelamento de funcionalidades concluído e pede aprovação formal de QA para publicar em produção. O líder de teste recusa, apontando que o hardware validador de tarifas de homologação chegou apenas dois dias antes, três histórias centrais de API ainda não têm critérios de aceitação acordados e a automação de regressão para sincronização offline ainda não foi executada. Ambas as equipes trabalharam duro, mas nenhuma compartilhava um plano escrito definindo o que precisava ser verdadeiro antes de os testes começarem ou antes de os testes de release poderem terminar.
:::

## Por que um plano de teste existe antes do início da execução

Um **plano de teste** registra os objetivos de teste, os recursos disponíveis, o cronograma, os riscos e a abordagem geral para um projeto de teste ou release. Colocá-lo no papel força a equipe a encarar cedo questões práticas difíceis, enquanto ainda há tempo para contratar especialistas, provisionar hardware, negociar escopo ou ajustar marcos.

No ISTQB CTFL v4.0 (objetivo de aprendizagem FL-5.1.1, K2), um plano de teste cumpre quatro propósitos centrais:

1. **Registra os meios e o cronograma para atingir os objetivos de teste.** Em vez de depender de acordos verbais de corredor, a equipe documenta quais atividades rodam em cada fase, quem é responsável por elas e quando ambientes ou dados precisam estar prontos.
2. **Demonstra que os testes estão alinhados à política e à estratégia.** Organizações costumam manter uma política de teste e uma estratégia de teste de alto nível entre múltiplos produtos. Um plano de teste de projeto mostra como essa iniciativa específica segue tais padrões ou documenta e justifica explicitamente qualquer desvio (por exemplo, dispensar uma matriz formal de compatibilidade porque o app visa apenas uma revisão de hardware de quiosque).
3. **Coordena expectativas entre stakeholders.** Gerentes de produto, desenvolvedores, profissionais de conformidade, engenheiros de operações e fabricantes externos interpretam "testado" de maneiras diferentes, a menos que o plano traduza os objetivos de teste em entregáveis concretos, marcos e cadências de reporte.
4. **Verifica se as atividades de teste conseguem atender aos critérios acordados.** Ao conectar os níveis de teste planejados, metas de cobertura e alocação de equipe diretamente aos critérios de entrada e saída, o plano fornece uma checagem realista sobre se o cronograma realmente sustenta o nível de qualidade esperado.

Observe que o *processo* de elaborar o plano costuma gerar tanto valor quanto o documento finalizado. Em um programa Waterfall, o plano de teste pode ser um único documento em linha de base seguindo um modelo alinhado à ISO/IEC/IEEE 29119-3. Em uma equipe de entrega Ágil, o planejamento é mais leve e contínuo: partes do plano vivem em uma wiki compartilhada, quadro de release ou configuração de pipeline de CI, atualizadas à medida que a equipe aprende mais sobre o produto e seus riscos. Em qualquer caso, o raciocínio por trás do plano não pode ser pulado.

## Anatomia de um plano de teste completo

Embora as equipes adaptem profundidade e formato ao contexto, um plano de teste abrangente costuma abordar sete áreas. Usá-las como lista de verificação evita pontos cegos, como orçar horas de execução de teste e esquecer a anonimização de dados de teste ou o tempo de atualização do ambiente.

| Seção do plano de teste | Perguntas que responde | Exemplo concreto (app móvel de bilhetagem) |
|---|---|---|
| **Contexto de teste** | O que está no escopo, o que está fora do escopo, quais são os objetivos de teste e o que serve como base de teste? | No escopo: teto tarifário por aproximação e validação offline de QR; fora do escopo: firmware da catraca da estação; base de teste: especificação tarifária v3.2 e notas de PCI DSS. |
| **Premissas e restrições** | O que precisa ser verdadeiro para o plano funcionar e quais limites rígidos restringem a execução? | Assume que terminais validadores de homologação espelham o firmware de produção; restrito a uma janela de seis semanas antes da mudança de grade horária de outono. |
| **Stakeholders** | Quem está envolvido, quais papéis exercem e há necessidade de treinamento ou contratação? | Nomeia o líder de QA, engenheiros iOS/Android, arquiteto de segurança de transporte e dois testadores contratados de acessibilidade que precisam de treinamento em leitor de tela. |
| **Comunicação** | Com que frequência o status circula, por quais canais e usando quais modelos? | Triagem diária de defeitos às 09:30 no chat, painel automatizado de CI para testes de fumaça (*smoke tests*), e-mail semanal de resumo de progresso aos diretores de operações. |
| **Registro de riscos** | Quais riscos de produto e riscos de projeto ameaçam a qualidade, o cronograma ou a conformidade? | Risco de produto: cobrança dupla de passageiros após queda de sinal celular; risco de projeto: entrega atrasada de cartões de teste NFC certificados pelo fabricante. |
| **Abordagem de teste** | Quais níveis de teste, tipos, técnicas, entregáveis, nível de independência, critérios de entrada/saída, métricas, dados de teste e ambientes são necessários? | Verificações de contrato de API na CI, partição de equivalência e análise de valor limite em tetos tarifários, teste de penetração independente, perfis sintéticos de passageiros. |
| **Orçamento e cronograma** | Quanto esforço e verba estão alocados e quando ocorrem os principais marcos? | 480 horas de testador, cota de US$ 14.000 em fazenda de dispositivos em nuvem, janela de UAT travada de 12 a 19 de outubro. |

A seção **abordagem de teste** é o núcleo operacional do plano. Ela conecta a estratégia de teste organizacional (diretrizes gerais sobre automação, independência e ferramentas) aos riscos específicos da release atual. É também o lugar exato para registrar **desvios** da política ou estratégia de teste, junto com quem os aprovou.

:::predict Imagine que uma equipe decida manter seu plano de teste como uma página curta e viva no Confluence em vez de um PDF assinado de 40 páginas. Isso ainda se qualifica como um plano de teste válido segundo o CTFL v4.0?
Sim. Um plano de teste é definido por seu conteúdo e propósito, não por formato de arquivo ou número de páginas. Desde que capture objetivos, escopo, abordagem, riscos, critérios, papéis, comunicação e cronograma, um documento leve e vivo (ou um quadro estruturado vinculado às configurações de CI) funciona muito bem em contextos iterativos e DevOps.
:::

## Como os testadores agregam valor no planejamento de release e de iteração

Em SDLCs iterativos e ágeis, o planejamento acontece em dois horizontes aninhados (FL-5.1.2, K1): o **planejamento de release** olha várias iterações à frente rumo a um incremento entregável ou grande marco, enquanto o **planejamento de iteração** se concentra firmemente no que a equipe se comprometerá a entregar em uma única sprint ou iteração seguinte.

Os testadores nunca devem esperar o planejamento terminar para receber uma lista de tíquetes. Esperar transforma o teste em gargalo e esconde ambiguidades até o código já existir. Levar conhecimento de teste diretamente para ambos os horizontes de planejamento antecipa a prevenção de defeitos (*shift left*):

- **Durante o planejamento de release**, os testadores ajudam a moldar o Product Backlog em histórias de usuário claras e testáveis e critérios de aceitação concretos. Eles colaboram com product owners e arquitetos para expor cedo riscos de produto e de projeto em alto nível, contribuem com estimativas de esforço de teste associadas aos próximos itens do backlog, ajudam a definir a abordagem geral de teste da release e mapeiam atividades que cruzam iterações, como linhas de base de desempenho, revisões de segurança ou aprovações regulatórias.
- **Durante o planejamento de iteração**, os testadores examinam histórias individuais com muito mais detalhe. Eles realizam análise de risco granular em cada história candidata, questionam redações não testáveis (como "checkout rápido" ou "mensagens de erro intuitivas"), decompõem histórias em tarefas explícitas de engenharia e teste (preparação de dados, verificações automatizadas, cartas exploratórias, auditorias de acessibilidade), estimam o esforço de teste de cada tarefa e esclarecem requisitos funcionais e não funcionais antes de a codificação começar.

Considere a história de teto tarifário do app ferroviário. No planejamento de release, o testador pergunta se o teto diário reinicia à meia-noite no horário local ou às 03:00 na virada do dia operacional do transporte. Responder a essa pergunta no horizonte de release evita um retrabalho arquitetural três sprints depois. No planejamento de iteração, o testador divide essa história em tarefas concretas: escrever verificações unitárias e de limite em torno de 02:59:59 e 03:00:00, preparar sequências sintéticas de aproximações cruzando transições de horário de verão e verificar a reconciliação offline quando dois registros chegam fora de ordem.

## Critérios de entrada e critérios de saída: guardando a qualidade nas duas pontas

Todo nível e atividade de teste funciona melhor quando delimitado por **critérios de entrada** e **critérios de saída** explícitos (FL-5.1.3, K2). Os critérios de entrada determinam as pré-condições necessárias para iniciar uma atividade com responsabilidade; os critérios de saída determinam as condições que precisam ser satisfeitas antes de declará-la concluída.

| Dimensão | Critérios de entrada | Critérios de saída |
|---|---|---|
| **Pergunta central** | Estamos prontos para iniciar esta atividade de teste sem desperdiçar esforço? | Reunimos evidências suficientes para encerrar esta atividade de teste com responsabilidade? |
| **Equivalente ágil** | **Definição de Preparado (*Definition of Ready*, DoR)** aplicada a histórias de usuário que entram em desenvolvimento ou teste | **Definição de Pronto (*Definition of Done*, DoD)** definindo barras objetivas de qualidade para um incremento publicável |
| **Foco** | Prontidão de insumos, pessoas, ferramentas, dados, ambientes e estabilidade inicial da build | Rigor dos testes, nível de risco residual, situação dos defeitos e conclusão dos entregáveis |
| **Exemplos típicos** | Requisitos ou histórias testáveis aprovados; ambiente de teste provisionado; dados de teste anonimizados carregados; suíte de fumaça verde; casos de teste revisados | Meta de cobertura de requisitos ou código atingida; zero defeitos críticos abertos; todas as revisões estáticas planejadas concluídas; suíte de regressão automatizada e aprovada; todos os defeitos encontrados registrados |
| **Consequência se ignorados** | O trabalho trava com frequência, defeitos se acumulam em retrabalho, os testes custam mais e o cronograma escorrega de forma imprevisível | Riscos não verificados vazam para o próximo nível de teste ou para clientes em produção, gerando hotfixes caros ou indisponibilidades |

As equipes costumam escrever critérios de saída usando dois estilos complementares:

- **Medidas de rigor (*thoroughness*)** acompanham limites numéricos, como cobertura de instruções ou de ramos alcançada, densidade de defeitos remanescente abaixo de um teto, máximo permitido de defeitos não resolvidos por severidade ou percentual de casos de teste falhos corrigidos.
- **Critérios binários (sim ou não)** acompanham marcos objetivos de conclusão, como se todos os casos de teste planejados foram executados, se as revisões estáticas ocorreram, se todas as anomalias descobertas foram registradas no rastreador de defeitos ou se as verificações automatizadas de regressão passaram na CI.

Observe uma regra sutil do syllabus CTFL: **esgotar o tempo ou o orçamento também pode atuar como um critério de saída válido.** Ninguém gosta de interromper testes mais cedo porque uma data regulatória chegou ou a verba acabou. No entanto, encerrar os testes sob essas condições é profissionalmente aceitável *apenas* quando os stakeholders revisam explicitamente as lacunas de cobertura remanescentes e os defeitos não resolvidos, compreendem o risco residual e aceitam formalmente o risco de prosseguir sem mais testes.

:::warning Evite tratar a Definição de Preparado como um muro burocrático rígido
No Scrum e em frameworks iterativos semelhantes, a **Definição de Pronto (DoD)** é um compromisso formal que protege a qualidade do Incremento, enquanto a **Definição de Preparado (DoR)** é uma lista de verificação compartilhada útil durante o refinamento do backlog. Se uma equipe se recusa a colaborar em uma história urgente apenas porque uma caixa de seleção está em branco, os critérios de entrada prejudicam o fluxo. Use os critérios de entrada para expor riscos e iniciar conversas rápidas, não para se esconder atrás de regras de processo.
:::

## Aplicando critérios de entrada e saída ao impasse do app ferroviário

Retornar ao impasse do lançamento do trem suburbano deixa claro o valor prático do planejamento de teste. Se ambas as equipes tivessem acordado um plano de teste leve para a release seis semanas antes, três fatos teriam aparecido automaticamente:

1. **Os critérios de entrada do teste de sistema não haviam sido atendidos.** Critérios de aceitação ausentes em três histórias de API significavam que a base de teste estava incompleta, e o atraso na entrega do hardware validador NFC deixava a pré-condição de ambiente em vermelho. Em vez de fingir que os testes estavam "em dia", a equipe teria sinalizado um risco de projeto imediatamente.
2. **Os critérios de saída diferenciavam claramente conclusão de testes e congelamento de código.** O desenvolvimento finalizar o congelamento de código cumpre uma condição de *entrada* para o teste de regressão de sistema, não uma condição de *saída* para publicação em produção.
3. **A decisão de risco pertence aos stakeholders.** Se a liderança insistir em manter a data da virada apesar da regressão incompleta da sincronização offline, o líder de teste registra os critérios de saída não atendidos, quantifica o risco de cobrança dupla dos passageiros e pede ao product owner e ao diretor de operações que adiem a release ou assinem explicitamente a aceitação desse risco residual.

:::exam-lens Como o CTFL v4.0 cobra as seções 5.1.1 a 5.1.3
Espere questões situacionais perguntando qual seção de um plano de teste guarda determinado artefato (por exemplo, desvios da estratégia de teste organizacional pertencem à **abordagem de teste**, enquanto atraso de hardware do fabricante pertence ao **registro de riscos** ou às **premissas e restrições**). Espere também comparações K2 distinguindo **planejamento de release** (horizonte longo, Product Backlog, abordagem geral de teste) de **planejamento de iteração** (única sprint, testabilidade da história, quebra em tarefas), e distinguindo **Definição de Preparado (DoR)** (critérios de entrada) de **Definição de Pronto (DoD)** (critérios de saída). Quando uma questão perguntar se os testes podem parar antes de atingir 100% dos critérios de saída, procure a opção que afirma que o esgotamento de tempo ou orçamento pode encerrar os testes *desde que os stakeholders revisem e aceitem o risco*.
:::
