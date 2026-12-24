---
id: pmp-l-prc-2b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-2]
lang: pt-br
title: "Desenvolver e gerenciar escopo: decomposição e controle"
summary: "Divida o escopo em pacotes gerenciáveis e controle o escopo até a aceitação."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário do projeto
A linha de base de escopo do prontuário está assinada, mas o planejamento de entrega trava. Só o módulo de anotações contém registro de triagem, apoio à prescrição e geração de cartas, estimado por três equipes com três totais diferentes. Gerentes de clínica não sabem o que estará pronto no primeiro go-live porque o escopo vive em parágrafos, não em entregáveis. O gerente do projeto precisa quebrar o escopo acordado em uma estrutura analítica (EAP) com dicionário, alinhar os pacotes de trabalho com donos e estimativas e estabelecer um controle que verifique o escopo entregue frente à linha de base na aceitação.
:::

## Decomposição de escopo e controle de mudanças

### Decomposição converte prosa de escopo em entregáveis

**Decomposição converte prosa de escopo em entregáveis**: uma estrutura analítica do projeto (EAP) divide o escopo acordado em componentes gerenciáveis orientados a entregáveis até cada peça poder ser estimada, atribuída e verificada. Cadastro se decompõe em correspondência de pacientes, captura de consentimento e check-in da visita. Anotações se decompõe nas três subfunções que as equipes estimaram distinto, expondo de imediato que geração de cartas depende de modelos excluídos de encaminhamento. A decomposição respeita a linha de base: peças fora do escopo ficam fora, por mais convenientes que pareçam. Orientação a entregáveis importa porque atividades sozinhas escondem saídas faltantes. Um ramo terminando em substantivo aceitável pelo patrocinador é verificável; um ramo terminando em verbo como "desenhar" é teatro de progresso até a saída aparecer.

Avalie a decomposição verificando se todo item inferior nomeia um entregável aceitável ou mensurável como pronto.

### O dicionário elimina ambiguidade de cada pacote

**O dicionário elimina ambiguidade de cada pacote**: cada elemento da EAP traz uma entrada no dicionário: descrição, entregáveis, responsável, estimativas, premissas e critérios de aceitação. A entrada para anotações clínicas define quais tipos de nota, quais alertas de prescrição e quais modelos entram, encerrando a disputa de três totais ao dar o mesmo limite aos estimadores. Disciplina de dicionário também atribui responsabilidade, encerrando o padrão em que todos contribuem e ninguém entrega. Quando surgem dúvidas de escopo no meio da construção, o dicionário responde primeiro e reuniões depois. Entradas concisas porém completas exigem equilíbrio: curtas demais deixam ambiguidade; longas demais colapsam na primeira mudança.

Avalie o dicionário verificando se dois estimadores lendo a mesma entrada geram estimativas compatíveis.

### A consolidação liga pacotes a custo, cronograma e aceitação

**A consolidação liga pacotes a custo, cronograma e aceitação**: pacotes de trabalho sobem para contas de controle com orçamento, marcos de cronograma e verificações de qualidade, ligando escopo ao plano integrado da lição anterior. O orçamento do pacote de anotações entra na conta de fluxo clínico cujo marco governa o primeiro go-live. A consolidação expõe lacunas: pacote com custo sem marco, ou marco sem pacote dono, revela erro de decomposição enquanto corrigir ainda é barato. Critérios de aceitação também sobem, para que a aceitação do patrocinador na conta de controle se apoie em critérios já testados pelas equipes. Assim escopo, gasto e comprovação viram uma estrutura única.

Avalie a consolidação verificando se todo pacote vincula para cima a orçamento, marco e critérios de aceitação.

### O controle de escopo verifica a entrega frente à linha de base

**O controle de escopo verifica a entrega frente à linha de base**: controlar significa comparar o trabalho entregue ao escopo acordado em pontos definidos, não apenas na aceitação final. Revisões de pacote nos portões clínicos confirmam que cada entregável existe, funciona e atende aos critérios do dicionário. Lacunas viram trabalho corretivo dentro do escopo ou solicitações de mudança fora dele, precificadas e decididas. A dependência de cartas aparece aqui: modelos estão na lista de exclusões, então anotações entra em operação com cartas digitadas da clínica e encaminhamento vira opção precificada de fase dois. O controle evita substituição silenciosa de entregáveis apenas parecidos descobertos no go-live.

Avalie o controle verificando se a aceitação de pacotes ocorre nos portões contra critérios do dicionário antes de o go-live depender deles.

## Prevenção do aumento silencioso de escopo

Decomponha o escopo do prontuário em pacotes, redija o dicionário e execute a primeira revisão de controle em portão.

1. Decomponha o escopo acordado em componentes orientados a entregáveis até pacotes estimáveis, atribuíveis e verificáveis.
2. Escreva uma entrada de dicionário por pacote: entregáveis, responsável, estimativa, premissas e critérios de aceitação.
3. Consolide pacotes em contas de controle com orçamento, marcos e portões de qualidade buscando totais órfãos.
4. Resolva a disputa de estimativa de anotações reestimando sobre o limite único do dicionário.
5. Execute revisões de portão comparando pacotes entregues ao dicionário e classificando lacunas como correção ou mudança.
6. Precifique a funcionalidade excluída de cartas de encaminhamento como opção de fase dois com impacto de custo e prazo.

```text
consolidação da EAP (extrato)
1.1 cadastro: correspondência, consentimento, check-in, dono operações clínicas, marco semana 20
1.2 anotações clínicas: triagem, apoio à prescrição, cartas digitadas, dono líder clínico
dicionário fixa fronteira, estimativa revisada de 3 totais para 1
conta de controle 1: orçamento 1.4m, portão aceitação de anotações semana 26
dependência excluída: modelos de encaminhamento fora, opção fase 2 precificada 180k
```

A EAP expõe a dependência oculta entre anotações e modelos excluídos antes de comprometer a construção. Um limite único do dicionário substitui três estimativas incompatíveis, o retorno prático da decomposição. A conta de controle amarra escopo, dinheiro e um portão datado, mostrando o que aceitar anotações compromete no orçamento. A opção precificada de fase dois mantém a funcionalidade excluída viva com transparência sem contrabando de escopo.

| Pacote | Entregável | Teste de aceitação |
|---|---|---|
| Check-in de cadastro | Fluxo ativo de check-in | Tempo de fila medido na clínica |
| Apoio à prescrição | Conjunto ativo de alertas | Log de alertas revisado por clínicos |
| Cartas digitadas | Carta a partir das anotações | Amostras de cartas aprovadas |

## Erros comuns a evitar

- **Decompor por atividade.** Ramos com verbos relatam esforço enquanto entregáveis nunca aparecem.
- **EAP sem dicionário.** Pacotes ambíguos reproduzem a briga de estimativas em todos os níveis.
- **Pacotes sem vínculo superior.** Orçamentos ou marcos órfãos denunciam erro de decomposição.
- **Aceitação só no final.** Substituições descobertas no go-live custam múltiplos de achados em portões.
- **Contrabandear itens excluídos.** Dependências em itens fora do escopo devem aparecer como mudanças ou opções.

```oca-lab
{
  "id": "pmp-l-prc-2b-scope-creep",
  "type": "branch",
  "title": "Responda a um pedido de escopo não aprovado",
  "prompt": "Escolha a ação disciplinada que protege a linha de base de escopo.",
  "trademark": "Simulação de cenário ilustrativa baseada no PMP Examination Content Outline (atualização de julho de 2026). PMP e PMI são marcas registradas da Project Management Institute, Inc. A OpenCert Academy não é afiliada nem endossada pelo PMI.",
  "start": "sc1",
  "nodes": {
    "sc1": {
      "prompt": "Durante testes, um chefe de departamento pede diretamente a um dev um novo formato de exportação ausente da EAP aprovada. O que o gerente deve fazer?",
      "choices": [
        {
          "label": "Registrar solicitação formal de mudança e avaliar impactos em prazo, custo, qualidade e risco",
          "next": "sc2",
          "verdict": "best",
          "outcome": "Linha de base de escopo protegida",
          "explain": "Avalie toda mudança pós-linha de base no controle integrado antes de alterar trabalho."
        },
        {
          "label": "Aprovar verbalmente pois o dev disse que leva só um dia",
          "verdict": "avoid",
          "outcome": "Estimula aumento silencioso de escopo",
          "explain": "Adições laterais não avaliadas acumulam atrasos e testes sem verba."
        }
      ]
    },
    "sc2": {
      "prompt": "O Comitê de Controle de Mudanças aprova o novo formato. O que deve acontecer antes de os devs começarem a codificar?",
      "choices": [
        {
          "label": "Atualizar linha de base de escopo, EAP, cronograma e custo e notificar partes afetadas",
          "verdict": "best",
          "outcome": "Execução sincronizada",
          "explain": "Atualizar linhas de base garante medição contra a nova verdade aprovada."
        },
        {
          "label": "Mandar começar já e arrumar os documentos no encerramento",
          "verdict": "avoid",
          "outcome": "Gera desvio de linha de base",
          "explain": "Linhas de base desatualizadas invalidam valor agregado e relatórios."
        }
      ]
    }
  }
}
```

:::predict Em uma revisão de sprint, um dev demonstra orgulhoso um filtro extra não pedido feito de madrugada "para encantar o cliente". Como o gerente deve responder?
Reconheça a iniciativa em privado e explique por que **gold plating** não aprovado consome verba, adiciona carga de testes e manutenção e pula a priorização do produto. Encaminhe ideias futuras ao Dono do Produto ou controle de mudanças.
:::

:::warning Consulte o Dicionário da EAP antes de aceitar trabalho
Um rótulo curto na EAP pode esconder grandes diferenças de esforço. Mantenha entradas concisas especificando trabalho incluído, excluído, critérios de aceitação e responsável de cada entregável principal.
:::

### Educação das partes interessadas sobre proteção de escopo

Apresentar o controle de mudanças como proteção de valor em vez de burocracia conquista cooperação de partes ocupadas. Explique claramente como avaliar cada adição proposta frente a prazo, custo, qualidade e sustentabilidade permite trocar trabalho de menor valor conscientemente em vez de sobrecarregar a equipe em silêncio.

### Feche o primeiro portão de pacote frente à linha de base

O gerente do projeto detém a EAP, o dicionário e o registro de controle de escopo. O responsável de operações clínicas aceita cadastro e check-in; o líder clínico aceita anotações e apoio à prescrição; o patrocinador aceita financiamento da conta de controle e eventuais mudanças propostas. Donos de pacote entregam evidência de teste antes de cada portão. O pacote de anotações não passa apenas com demo: precisa atender ao limite do dicionário para triagem, apoio à prescrição e cartas digitadas, mantendo excluídos os modelos de encaminhamento. As três equipes reestimam sobre a mesma entrada e o gerente registra uma única estimativa conciliada na conta de controle.

No marco de cadastro da semana 20, operações clínicas registra teste do fluxo de check-in e tempo de fila medido. Na aceitação de anotações da semana 26, o líder clínico revisa log de alertas e amostras de cartas frente ao dicionário. O pacote de aceitação vincula cada pacote a responsável, estimativa, orçamento da conta de controle, marco e resultado de teste. A conta permanece dentro de 1.4m e nenhum pacote fecha sem teste ou decisão exigida. Modelos de encaminhamento seguem como opção de fase dois avaliada em 180k sob decisão do patrocinador, nunca absorvidos como escopo silencioso.

:::exam-lens O que o ECO de julho de 2026 avalia
- Decompor escopo em pacotes orientados a entregáveis, estimáveis e atribuíveis.
- Escrever entradas de dicionário eliminando ambiguidade em estimativas e aceite.
- Consolidar pacotes em contas de controle com verba, marcos e portões de qualidade.
- Verificar entregas nos portões contra a linha de base roteando lacunas corretamente.
:::
