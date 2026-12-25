---
id: itil-l-3.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
lang: pt-br
title: "Atividades de adquirir e construir"
summary: "Explique adquirir e construir ofertas, incluindo escolhas de fazer, comprar e estabelecer parceria."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decisão de substituição da frota logística
Um grupo de logística precisa substituir ferramentas de planejamento de rotas em vários depósitos. Um fabricante oferece um produto padrão com regras locais fracas, uma equipe interna propõe uma construção sob medida e um parceiro regional sugere adaptar sua plataforma para três depósitos. O financeiro vê três preços, as operações veem três perfis de risco e o patrocinador quer uma regra de decisão que pondere adequação ao resultado, custo total, velocidade, habilidades e custo de saída antes que alguém assine. O estágio do ciclo de vida é adquirir e construir, e o registro precisa provar a escolha.
:::

## O que você precisa saber

### Adquirir ou construir é uma decisão de valor

As atividades de adquirir e construir criam ou obtêm os elementos da oferta necessários para o resultado: software, dispositivos, serviços de fornecedores, configuração, dados e documentação. A decisão compara adequação ao resultado, custo total ao longo da vida útil, tempo até o valor, risco, habilidades exigidas e capacidade de sair ou mudar depois. O preço da licença isolado engana porque suporte, integração, treinamento e custo de substituição frequentemente dominam. Cenários de exame escondem esses custos à vista de quem lê com cuidado.

Leia cada menção a custo como parte da decisão. Treinamento, integração e termos de saída pertencem ao lado do preço principal na tabela de comparação.

### Configuração protege a adequação padrão

Ao comprar um produto padrão, a configuração adapta configurações, fluxos de trabalho e dados às necessidades locais sem reescrever o núcleo. Personalização excessiva pode destruir caminhos de atualização e o valor do suporte do fornecedor. O registro de desenho deve declarar quais regras locais realmente importam, quais hábitos podem mudar e onde o produto deve permanecer padrão. Essa disciplina mantém decisões de aquisição econômicas em toda a frota.

Prefira configuração para variação local, a menos que uma regra legal ou crítica para o resultado exija mudança mais profunda. Opções que personalizam tudo geralmente sinalizam risco de custo e de suporte.

### Resultados da construção devem provar prontidão para a transição

O trabalho de construção produz mais do que um serviço configurado. Ele produz evidência de teste, pontos de monitoramento, procedimentos de implantação e reversão e documentação operacional dos quais a transição dependerá. Quando equipes de construção tratam esses artefatos como burocracia, a transição herda uma oferta não provada e descobre lacunas em produção. As atividades de adquirir e construir, portanto, carregam critérios explícitos de saída compartilhados com a transição, para que a prontidão seja demonstrada por artefatos em vez de afirmada em uma reunião.

Julgue a completude da construção pelos artefatos de transição: reversão testada, painéis, manuais de operação e prontidão de suporte, e não apenas listas de funcionalidades.

### O trabalho de construção precisa de operabilidade desde o início

Construir inclui codificação, configuração, teste, documentação, material de treinamento e prontidão operacional. Operabilidade significa que monitoramento, procedimentos de suporte, controle de acesso, backup e tratamento de falhas conhecidas existem antes da transição. Uma construção que não pode ser sustentada se torna um gerador de incidentes com data de lançamento. O pensamento de ciclo de vida, portanto, julga os resultados da construção pelo ônus operacional que eles criam, e não apenas pela completude de funcionalidades.

Pergunte o que a equipe de suporte recebe na transferência. Manuais de operação, medidas e equipe treinada são entregáveis da construção, e não detalhes posteriores da transição.


## Como funciona na prática

Compare as três opções de planejamento de rotas usando um único registro de decisão em que financeiro e operações confiem.

1. Pontue cada opção frente às regras de resultado, incluindo diferenças entre depósitos e limites legais de direção.
2. Some o custo ao longo da vida esperada: licença ou construção, integração, treinamento, suporte e saída.
3. Teste a profundidade de personalização frente às consequências de atualização e suporte para o produto padrão.
4. Avalie as habilidades necessárias internamente e de parceiros, com ações de contratação ou treinamento precificadas.
5. Faça um piloto da opção líder em um depósito e meça resultado, experiência e carga de suporte.
6. Assine somente depois que prontidão de transição, operabilidade e termos de saída estiverem no mesmo registro.

```text
Critérios de saída da aquisição e construção do planejador de rotas
- Fornecimento: núcleo SaaS configurado para 9 depósitos e módulo de cadeia fria de um parceiro para 3 depósitos.
- Custo total em 3 anos: licenças, integração por API, treinamento e cláusula de exportação de dados na saída.
- Adaptação: retirar 12 das 14 particularidades das planilhas e configurar as 2 regras legais da cadeia fria.
- Operação: validar limites dos alertas, reversão em menos de 15 minutos e procedimentos dos depósitos no piloto.
- Transição para vários depósitos: exigir 14 dias de piloto que comprovem a operação e o SLA de expedição.
```

No fim do piloto, compare o horário real de saída dos veículos com o SLA de expedição. Uma demonstração do fornecedor mostra como configurar uma rota, mas só o ensaio no depósito comprova se o despachante consegue retomar o trabalho após uma reversão. Anexe os horários e o resultado do ensaio à decisão de ampliar o uso.

| Escolha | Força | Custo oculto a precificar |
|---|---|---|
| Adquirir padrão | Velocidade e suporte do fornecedor | Lacunas de adequação e termos de saída |
| Construir sob medida | Adequação exata às regras | Habilidades, suporte, cuidado de longo prazo |
| Adaptar com parceiro | Especialização local | Dependência e direitos de mudança |


## Exercício interativo

```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Governar a escolha entre fazer, comprar ou estabelecer parceria",
  "prompt": "Tome duas decisões de aquisição e construção que protejam valor no ciclo de vida e prontidão operacional.",
  "trademark": "Exercício ilustrativo de gerenciamento de serviços. ITIL é marca registrada da PeopleCert. OpenCert Academy não é afiliada nem endossada pela PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Etapa 1: o SaaS pronto tem a menor licença no primeiro ano, mas os gerentes de depósito precisam de rastreio de peças reguladas e alertas de rota, ausentes na configuração padrão. Qual passo vem primeiro?",
      "choices": [
        {
          "label": "Comparar fazer, comprar e parceria pela necessidade validada, custo total, risco, integração e suporte durante o ciclo de vida.",
          "outcome": "Decisão de aquisição baseada no ciclo de vida",
          "verdict": "best",
          "explain": "A licença inicial não representa custo total nem prova que a oferta atende os resultados e controles exigidos.",
          "next": "a2"
        },
        {
          "label": "Comprar agora pelo menor preço e personalizar profundamente depois.",
          "outcome": "Compra apressada com risco de customização",
          "verdict": "avoid",
          "explain": "A escolha ignora adequação, manutenção, integração e custo futuro antes de comprometer a organização."
        }
      ]
    },
    "a2": {
      "prompt": "Etapa 2: o desenvolvimento termina recursos de roteamento duas semanas antes, mas alertas, runbooks e ensaios de recuperação ainda faltam. Pode iniciar a transição?",
      "choices": [
        {
          "label": "Sim. A equipe de operações pode descobrir os alertas e a recuperação depois do lançamento.",
          "outcome": "Transferência incompleta",
          "verdict": "avoid",
          "explain": "A organização transfere riscos conhecidos para a operação e consumidores sem evidência de prontidão."
        },
        {
          "label": "Não. Concluir evidência de operabilidade e prontidão de suporte antes da passagem para uso real.",
          "outcome": "Construção pronta para operar",
          "verdict": "best",
          "explain": "Concluir funcionalidades não comprova que o produto pode ser operado e suportado com segurança."
        }
      ]
    }
  }
}
```

:::predict Antes de conferir: por que evitar personalização extensa de um produto pronto quando uma configuração padrão e pequenos ajustes de processo atendem ao mesmo resultado?
A personalização aumenta custo de manutenção, dependência do fornecedor e esforço de atualização. Prefira a configuração padrão quando ela atende o resultado, e valide custo e operabilidade ao longo do ciclo de vida.
:::

:::exam-lens ITIL Foundation (Version 5), objetivo itil-3.3
- Compare opções de fazer, comprar e parceria quanto a adequação, custo total, risco, velocidade e saída.
- Precifique integração, treinamento, suporte e saída ao lado do custo principal.
- Proteja o valor do produto padrão por disciplina de configuração.
- Exija evidência de operabilidade antes da aprovação da transição.
:::

## Resumo

- **Adquirir ou construir é uma decisão de valor**: As atividades de adquirir e construir criam ou obtêm os elementos da oferta necessários para o resultado: software, dispositivos, serviços de fornecedores, configuração, dados e documentação.
- **Configuração protege a adequação padrão**: Ao comprar um produto padrão, a configuração adapta configurações, fluxos de trabalho e dados às necessidades locais sem reescrever o núcleo.
- **Resultados da construção devem provar prontidão para a transição**: O trabalho de construção produz mais do que um serviço configurado.
- **O trabalho de construção precisa de operabilidade desde o início**: Construir inclui codificação, configuração, teste, documentação, material de treinamento e prontidão operacional.
